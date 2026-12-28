//go:build !arm64 && !amd64

package p154

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p153"
	"math"
	"unsafe"
)

func Fn204(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, i, v, j, w, x, k, l, n, o, y, z, d, f, g, A int32
	var B, C, h, D, E, F, G, p, H, q, I, r, s, c, J, K int32
	var b, t, L, N, O, P, u int32
	var Q, R, S int64
	e = 0
	i = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != i {
		goto e
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 7 {
		goto f
	}
	k = 9
	l = 6
	n = 1
	o = l0 + 48
g:
	Fn9525(m, k, n, 0, l, o)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	return
f:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	f = Fn11250(m, d, 8808426, 13)
	a = m.M
	if f == 0 {
		goto a
	}
	g = Fn11250(m, d, 8816709, 8)
	a = m.M
	if g == 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if A != 4 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(B-4) < 4294967293 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if C != 6 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	D = *(*int32)(unsafe.Add(a, uint32(h)+12))
	E = Fn27955(m, h+16)
	a = m.M
	if D != E {
		goto a
	}
	F = Fn198(m, z-24, h, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	if F != 0 {
		goto h
	}
a:
	p = 0
	Fn11869(m, p, 8491567, p)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	return
e:
	j = 1
	Fn9524(m, j, j)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		k = i
		l = e
		n = e
		o = 0
		goto g
	}
c:
	return
h:
	q = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if q != 0 {
		goto i
	}
j:
	return
i:
	I = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = e
	s = q
	c = I
k:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if J&4 != 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b = K
	t = c + 24
m:
	if b == 0 {
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch L {
	case 0, 10:
		goto b
	default:
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch N - 8 {
	case 0:
		goto n
	default:
	case 5:
		goto o
	}
d:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn159(m, O, b, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
b:
	u = s - 1
	if u != 0 {
		r = b
		s = u
		c = t
		goto k
	}
	goto j
l:
	b = r
	t = c + 16
	goto m
n:
	S = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if S == 7308901816747256180 {
		goto b
	}
	goto d
o:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+16))
	R = *(*int64)(unsafe.Add(a, uint32(b+21)))
	if Q^7308901816747256180|(R^7309475735945965167) != 0 {
		goto d
	}
	goto b
	goto b
}
func Fn215(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, t, g, u, v, h, i, j, k, w, x, d, y, l, z int32
	var n, o, c, A, B, b, p, C, D, q, E, r, F, G, H, I int32
	var J, s int32
	var K, L, N, O int64
	e = 0
	f = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != f {
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 7 {
		goto e
	}
	h = 9
	i = 6
	j = 1
	k = l0 + 48
f:
	Fn9525(m, h, j, 0, i, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	return
e:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Fn212(m, x-16, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if l != 0 {
		goto g
	}
h:
	return
d:
	g = 1
	Fn9524(m, g, g)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		h = f
		i = e
		j = e
		k = 0
		goto f
	}
c:
	return
g:
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	n = e
	o = l
	c = z
i:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if A&4 != 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b = B
	p = c + 24
k:
	if b == 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch C {
	case 0, 10:
		goto a
	default:
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch D - 1 {
	case 0:
		goto l
	default:
	case 3:
		goto m
	case 5:
		goto n
	case 10:
		goto o
	}
b:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn159(m, I, b, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
a:
	s = o - 1
	if s != 0 {
		n = b
		o = s
		c = p
		goto i
	}
	goto h
j:
	b = n
	p = c + 16
	goto k
m:
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if H == 1937334628 {
		goto a
	}
	goto b
n:
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(b+20))))
	if F^1702260329|(G^29810) != 0 {
		goto b
	}
	goto a
l:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	r = E - 100
	if 21 < uint32(r) {
		goto b
	}
	if int32(1)<<(uint(r)%32)&2130485 == 0 {
		goto b
	}
	goto a
o:
	K = *(*int64)(unsafe.Add(a, uint32(b)+16))
	q = b + 19
	L = *(*int64)(unsafe.Add(a, uint32(q)))
	if K^8247343671183434084|(L^7453010373645655909) == 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+16))
	O = *(*int64)(unsafe.Add(a, uint32(q)))
	if N^8247343671317328486|(O^7453010373645655917) != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn575(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, b, f, p, e, q, r, j, s, t, u, v, w, k, x, y int32
	var l, z, n, h, A, i, B, c, C, D, g int32
	var o, E, F, G, H int64
	d = m.G0
	b = d + -64
	m.G0 = b
	if l3 != 0 {
		goto c
	}
	f = 8992970
d:
	if l4 != 0 {
		goto e
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	q = Fn9626(m, l2, e, e, e, d+-24, d+-4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	if w == 0 {
		goto g
	}
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if y == 25637016 {
		goto i
	}
j:
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if h != 0 {
		goto k
	}
l:
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if i != 0 {
		goto m
	}
n:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	if l3 != 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = D
	G = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = H
p:
	g = 0
b:
	m.G0 = b - -64
	return g
c:
	f = 8992931
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	Fn9216(m, l0, 0, 2, 1, 41, 8531655, b)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		g = -1
		goto b
	}
a:
	return 0
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if j != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	Fn11871(m, 8724887, d+-48)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = -1
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	Fn11871(m, 8579007, d+-32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9438(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = -1
	goto b
g:
	k = Fn9493(m, 1, 44)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+100)) = k
	goto h
i:
	l = Fn9469(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+40))
	base.MemoryCopy(m, l, n, int32(156))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	goto j
k:
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = A + 1
	goto l
m:
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = B + 1
	goto n
o:
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = C
	E = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = F
	goto p
}
func Fn661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var g, y, b, h, z, A, l, B, i, C, n, D, o, e, p, c int32
	var E, F, G, q, f, r, s, t, j, H, I, u, d, k, J, K int32
	var v, L, N, O, P, Q, R, w, S, x, T int32
	_, _ = L, O
	g = 0
	y = m.G0
	b = y - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if l5 != 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l6)+24))
	i = Fn11256(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	n = *(*int32)(unsafe.Add(a, uint32(l6)+20))
	if n == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l6)+16))
	o = n
	e = g
	p = g
	c = D
f:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+8)))
	if E&4 != 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+20))
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	q = e
	f = F
	r = G
	s = c + 24
h:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if t != 6 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	u = I
	d = 0
j:
	k = Fn662(m, l1, l2, l3, l4, u, l7, b+28, l8)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if k == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	K = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if K&64 != 0 {
		goto k
	}
	v = 262
l:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	if f != 0 {
		goto m
	}
	O = Fn11299(m, i, r, b+8)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
d:
	if d == 0 {
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if Q&64 != 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	w = R - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		goto c
	}
	Fn9438(m, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
c:
	x = o - 1
	if x != 0 {
		o = x
		e = q
		p = f
		c = s
		goto f
	}
b:
	T = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.G0 = b + 32
	return T
e:
	h = Fn662(m, l1, l2, l3, l4, l5, l7, b+28, l8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if h != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto b
a:
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	A = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if A&64 != 0 {
		goto o
	}
	l = 262
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	goto b
o:
	l = 6
	goto p
g:
	q = e + 1
	f = p
	r = e
	s = c + 16
	goto h
i:
	if t == 0 {
		goto c
	}
	j = Fn11641(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	u = j
	d = j
	goto j
k:
	v = 6
	goto l
m:
	L = Fn11284(m, i, f, b+8)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var c, t, u, v, w, x, y, z, j, A, B, f, b, k, l, g int32
	var C, D, n, d, e, E, F, G, H, I, h, J, K, o, L, p int32
	var N, q, O, i, r, s int32
	if l0 != 0 {
		goto e
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	if y&64 == 0 {
		goto f
	}
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if j == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = B
	b = l4
	k = j
i:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if l != 6 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	n = D
	d = 0
k:
	e = Fn640(m, n, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if e == 0 {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = F + 1
	G = Fn687(m, e, b, l2, l3, l5, l6, l7)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = I - 1
	h = G
m:
	if d == 0 {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if J&64 != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	o = K - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto b
	}
	Fn9438(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if p&64 != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	q = N - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q != 0 {
		goto c
	}
	if p&128 != 0 {
		goto n
	}
	Fn9438(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	if h == 0 {
		goto d
	}
	i = h
o:
	r = k - 1
	if r != 0 {
		f = f + (A<<1&8 ^ 24)
		b = i
		k = r
		goto i
	}
	s = i
p:
	return s
d:
	s = 0
	goto p
e:
	c = Fn640(m, l0, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = u + 1
	v = Fn687(m, c, l4, l2, l3, l5, l6, l7)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = *(*int32)(unsafe.Add(a, uint32(c)+24))
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = x - 1
		return v
	}
a:
	return 0
f:
	z = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = z + 1
	goto g
h:
	return l4
j:
	if l == 0 {
		goto q
	}
	g = Fn11641(m, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if g != 0 {
		n = g
		d = g
		goto k
	}
	return b
q:
	i = b
	goto o
l:
	h = 0
	goto m
n:
	Fn27978(m, b)
	a = m.M
	goto c
}
func Fn1023(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, t, F, h, G, i, b, H, n, j, I, u, J, o, p, v int32
	var w, x, k, y, l, z, K, d, q, A, B, c, e, L, C, N int32
	var O, r, P, Q, R, S, s, f, g, T, D, U, V int32
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != 1 {
		goto d
	}
	i = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H == 8 {
		goto e
	}
	r = b
f:
	if r == 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Fn9525(m, 3, 1, Q+16, 0, i)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return
d:
	t = 1
	Fn9524(m, t, t)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = 0
	Fn9525(m, 1, h, h, h, h)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		return
	}
a:
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = V
	return
i:
	if uint32(q) <= 101 {
		goto j
	}
	s = 8589576
k:
	f = Fn27955(m, s)
	a = m.M
	g = Fn9485(m, f&-8+24)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	D = g + 16
	if f != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(f+D))) = uint8(U)
	return
e:
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if b == 0 {
		d = n
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if j == b {
		d = n
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if I&1 != 0 {
		goto n
	}
	x = j
o:
	k = *(*int32)(unsafe.Add(a, uint32(x)+8))
	y = base.B2i32(k == b)
	if k == b {
		l = y
		goto b
	}
	if k != 0 {
		x = k
		goto o
	}
	l = y
b:
	z = l
p:
	if z == 0 {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	d = K
c:
	q = *(*int32)(unsafe.Add(a, uint32(d-52)))
	if q == 0 {
		goto h
	}
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(d-56))) = uint8(A)
	B = d - 312
	c = Fn27955(m, B)
	a = m.M
	if c == A {
		goto i
	}
	e = Fn9485(m, c&-8+24)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	C = e + 16
	if c != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(c+C))) = uint8(N)
	return
q:
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	r = O
	goto f
n:
	u = *(*int32)(unsafe.Add(a, uint32(j)+272))
	if u == 0 {
		goto t
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)+288))
	o = J
	p = u - 1
u:
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	w = base.B2i32(v == b)
	if v == b {
		l = w
		goto b
	}
	if p != 0 {
		o = o + 4
		p = p - 1
		goto u
	}
	l = w
	goto b
t:
	z = 0
	goto p
r:
	base.MemoryCopy(m, C, B, c)
	goto s
g:
	Fn9525(m, 9, 1, 0, 18, i)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return
j:
	S = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[2])))
	s = S
	goto k
l:
	base.MemoryCopy(m, D, s, f)
	goto m
}
func Fn1098(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Q, b, R, S, T, i, s, U, V, W, t, u, c, v, w, d int32
	var e, x, y, j, X, z, A, Y, B, Z, f, p, C, D, E, g int32
	var h, k, F, G, H, I, aa, ab, q, l, ac, J, K, ad, ae, L int32
	var af, ag, ah, N, n, r, O, ai, aj, o, ak, al, am, P, an, ao int32
	var ap, aq, ar, as int32
	Q = m.G0
	b = Q - 48
	m.G0 = b
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 40
	S = Fn9560(m, R, 8532389, b+16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == -1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if s == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+40))
	if u != 0 {
		goto i
	}
	c = 9355702
j:
	v = 0
	if c == v {
		goto k
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if w == 0 {
		goto l
	}
	d = c
	e = w
	x = v
m:
	y = d + 1
	if 0 <= base.I32_extend8_s(e) {
		f = y
		goto d
	}
	j = -1
	X = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	if -65 < X {
		g = j
		goto c
	}
	z = d + 2
	A = 224
	if e&A != A {
		f = z
		goto d
	}
	Y = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	if -65 < Y {
		g = j
		goto c
	}
	B = 240
	if e&B == B {
		goto n
	}
	f = d + 3
d:
	p = x + 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if C != 0 {
		d = f
		e = C
		x = p
		goto m
	}
	D = 0
	if D < p {
		goto o
	}
	E = D
p:
	g = E
c:
	h = g
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)+40))
	F = 0
	if base.B2i32(F <= k)&base.B2i32(k <= h) == F {
		goto q
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if 0 <= q {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(i-12)))
	if l != 0 {
		goto r
	}
s:
	if l != 0 {
		goto t
	}
u:
	K = 9908232
v:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(K)+9)))
	Fn1201(m, 1, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 48
	return
a:
	return
h:
	U = *(*int32)(unsafe.Add(a, uint32(i)+16))
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	Fn11869(m, 0, 9034556, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
i:
	c = u
	goto j
k:
	h = -1
	goto e
l:
	h = 0
	goto e
n:
	if e&248 != 240 {
		g = j
		goto c
	}
	Z = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	if -65 < Z {
		g = j
		goto c
	}
	f = d + 4
	goto d
o:
	E = p
	goto p
q:
	G = *(*int32)(unsafe.Add(a, uint32(i-12)))
	if G != 0 {
		goto w
	}
x:
	I = 9908232
y:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(I)+9)))
	Fn1201(m, 1, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
w:
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if H != 0 {
		I = H
		goto y
	}
	goto x
f:
	L = 0
	if k == L {
		goto z
	}
	af = Fn12641(m, c, 0, k)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+40))
	N = af
	n = ah
A:
	if n < h {
		goto B
	}
	o = L
C:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+44))
	al = Fn12636(m, N, ak)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	P = Fn12636(m, al, o)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn12473(m, t, P)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if o != 0 {
		goto D
	}
g:
	ar = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[ar].(func(*base.Module, int32))(m, P)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
r:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l)+24)))
	if ac == 2 {
		goto f
	}
	goto s
t:
	J = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if J != 0 {
		K = J
		goto v
	}
	goto u
z:
	N = 0
	n = 0
	goto A
B:
	r = h - n
	if uint32(q) < uint32(r) {
		goto E
	}
	O = r
F:
	ai = Fn12641(m, c, O+n, r)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	o = ai
	goto C
E:
	O = q
	goto F
D:
	ap = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[ap].(func(*base.Module, int32))(m, o)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn1203(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, v, b, w, x, y, z, A, B, C, D, E, h, F, i, G int32
	var e, H, I, J, K, j, d, L, k, f, l, n, o, p, N, O int32
	var P, Q, R, S, T, q, U, g, r, s, t, u, V, W, X, Y int32
	var Z int32
	c = 0
	v = m.G0
	b = v - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 40
	x = Fn9560(m, w, 8509483, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == -1 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if z == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+36))
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	D = *(*int32)(unsafe.Add(a, uint32(b)+40))
	E = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = *(*int32)(unsafe.Add(a, uint32(b)+32))
	F = Fn27963(m, h, 9209737)
	a = m.M
	if F != 0 {
		goto e
	}
	e = Fn12507(m, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if e == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if j != 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+32))
	S = Fn12622(m, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	q = S
h:
	Fn12496(m, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	g = q
i:
	r = 0
	if D != 0 {
		goto j
	}
	s = r
k:
	if B != 0 {
		goto l
	}
	t = 0
m:
	u = Fn12412(m, r, g, s, t)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[W].(func(*base.Module, int32))(m, g)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if u == 0 {
		goto n
	}
	Fn1506(m, u, l1, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
d:
	Fn9538(m, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
e:
	i = 0
	Fn8924(m, i, 2, 8541739, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+32))
	J = Fn12622(m, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = J
	goto i
g:
	d = Fn12622(m, j)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if k == 0 {
		goto c
	}
	f = d
	l = k
o:
	if 58 == l {
		goto p
	}
	n = f + 1
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if o != 0 {
		f = n
		l = o
		goto o
	}
c:
	p = 0
q:
	if p == 0 {
		q = d
		goto h
	}
	Fn1201(m, 14, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn12496(m, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[P].(func(*base.Module, int32))(m, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
p:
	p = f
	goto q
j:
	s = E
	goto k
l:
	t = C
	goto m
n:
	Fn1201(m, 11, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1397(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var N, b, O, p, P, c, Q, d, R, S, e, T, q, U, j, k int32
	var r, s, t, f, u, g, v, V, l, w, x, W, X, Y, y, z int32
	var Z, aa, ab, h, i, A, B, C, D, E, ac, ad, ae, af, F, G int32
	var ag, H, n, ah, I, J, ai, K, aj, ak, o, al, L, am, an, ao int32
	N = m.G0
	b = N - 32
	m.G0 = b
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if O != 1 {
		goto i
	}
	d = l0 + 48
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if R == 8 {
		goto j
	}
	if l2 != 0 {
		goto e
	}
	Fn9525(m, 9, 1, 0, 18, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
i:
	p = 1
	Fn9524(m, p, p)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = 0
	Fn9525(m, 1, c, c, c, c)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		goto b
	}
a:
	return
e:
	an = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn9525(m, 3, 1, an+16, 0, d)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = l - 16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(y-16)))
	if z == 0 {
		goto l
	}
	h = *(*int32)(unsafe.Add(a, uint32(x)))
	i = *(*int32)(unsafe.Add(a, uint32(z)))
	A = l - 12
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B != 0 {
		goto m
	}
n:
	D = 9908232
o:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+9)))
	ac = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ac != 0 {
		goto p
	}
q:
	Fn1201(m, 8, E)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	if l2 == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	e = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if e == l2 {
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if T&1 != 0 {
		goto r
	}
	t = e
s:
	f = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = base.B2i32(f == l2)
	if f == l2 {
		g = u
		goto d
	}
	if f != 0 {
		t = f
		goto s
	}
	g = u
d:
	v = g
t:
	if v != 0 {
		goto c
	}
	goto e
r:
	q = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if q == 0 {
		goto u
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+288))
	j = U
	k = q - 1
v:
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	s = base.B2i32(r == l2)
	if r == l2 {
		g = s
		goto d
	}
	if k != 0 {
		j = j + 4
		k = k - 1
		goto v
	}
	g = s
	goto d
u:
	v = 0
	goto t
k:
	W = *(*int32)(unsafe.Add(a, uint32(l)+16))
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	Fn11869(m, 0, 9034556, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
l:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aa
	Fn11869(m, 0, 9034556, b+16)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
m:
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if C != 0 {
		D = C
		goto o
	}
	goto n
w:
	af = *(*int32)(unsafe.Add(a, uint32(h)+4))
	F = af - 5
	if uint32(F) <= 13 {
		goto x
	}
y:
	ag = *(*int32)(unsafe.Add(a, uint32(h)+32))
	H = base.B2i32(ag == 0)
z:
	if H == 0 {
		goto A
	}
B:
	Fn1201(m, 7, E)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
p:
	ad = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if ad == h {
		goto w
	}
	goto q
f:
	Fn12449(m, i)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(A)))
	if o == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)+8))
	L = al + 1
	if L == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = L
g:
	Fn1506(m, i, l1, w)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
x:
	G = 1
	if int32(base.Ui32(int32(16035))>>(uint(F)%32))&G != 0 {
		H = G
		goto z
	}
	goto y
A:
	n = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if n == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)+4))
	I = ah - 5
	if uint32(I) <= 13 {
		goto C
	}
h:
	ai = *(*int32)(unsafe.Add(a, uint32(n)+32))
	K = base.B2i32(ai == 0)
D:
	if K == 0 {
		goto f
	}
	goto B
C:
	J = 1
	if int32(base.Ui32(int32(16035))>>(uint(I)%32))&J != 0 {
		K = J
		goto D
	}
	goto h
	goto h
}
func Fn1704(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var c, A, b float64
	var B, C, j, D, E, d, k, F, l, G, e, n, o, f, p, q int32
	var r, s, H, g, t, u, h, v, w, x, y, I, J, i, z, K int32
	var L float32
	c = float64(0)
	switch l1 - 1 {
	case 0:
		goto b
	default:
		b = c
	case 2:
		goto c
	case 3:
		goto d
	case 4:
		goto e
	case 5:
		goto f
	case 7:
		goto g
	case 8:
		goto h
	case 9:
		goto i
	case 10:
		goto j
	case 11:
		goto k
	}
a:
	return b
k:
	A = *(*float64)(unsafe.Add(a, uint32(l0)))
	b = A
	goto a
j:
	L = *(*float32)(unsafe.Add(a, uint32(l0)))
	return base.F64_promote_f32(L)
h:
	if l2 != 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	return base.F64_convert_i32_u(K)
g:
	y = 0
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0+base.B2i32(l2 != y)))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0+base.B2i32(l2 == y)))))
	return base.F64_convert_i32_s(base.I32_extend16_s(I | J<<8))
i:
	if l2 == 0 {
		goto m
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = 8
	u = int32(uint32((g^base.I32_rotr(g, int32(16)))&-16711936)>>(uint(t)%32)) ^ base.I32_rotr(g, t)
	if u == 0 {
		b = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = 8
	w = u
	x = int32(uint32((h^base.I32_rotr(h, int32(16)))&-16711936)>>(uint(v)%32)) ^ base.I32_rotr(h, v)
n:
	return base.F64_div(base.F64_convert_i32_u(x), base.F64_convert_i32_s(w))
e:
	if l2 == 0 {
		goto o
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = 8
	o = int32(uint32((e^base.I32_rotr(e, int32(16)))&-16711936)>>(uint(n)%32)) ^ base.I32_rotr(e, n)
	if o == 0 {
		b = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = 8
	q = o
	r = int32(uint32((f^base.I32_rotr(f, int32(16)))&-16711936)>>(uint(p)%32)) ^ base.I32_rotr(f, p)
p:
	return base.F64_div(base.F64_convert_i32_u(r), base.F64_convert_i32_u(q))
d:
	if l2 != 0 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	return base.F64_convert_i32_u(F)
c:
	j = 0
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0+base.B2i32(l2 != j)))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0+base.B2i32(l2 == j)))))
	return base.F64_convert_i32_u(D | E<<8)
b:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	return base.F64_convert_i32_u(C)
f:
	B = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	return base.F64_convert_i32_s(B)
q:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = 8
	return base.F64_convert_i32_u(int32(uint32((d^base.I32_rotr(d, int32(16)))&-16711936)>>(uint(k)%32)) ^ base.I32_rotr(d, k))
o:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l == 0 {
		b = c
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = l
	r = G
	goto p
m:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if s == 0 {
		b = c
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = s
	x = H
	goto n
l:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = 8
	return base.F64_convert_i32_u(int32(uint32((i^base.I32_rotr(i, int32(16)))&-16711936)>>(uint(z)%32)) ^ base.I32_rotr(i, z))
}
func Fn1715(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, i, r, s, t, u, v, w, x, y, z, j, k, A, B, C int32
	var D, E, F, G, c, P, Q, b, H, l, I, d, n, R, J, S int32
	var K, f, o, p, L, N, g, T, O, U, h, V, q, W int32
	e = 0
	if l1 != 0 {
		goto b
	}
	G = 24
c:
	c = Fn9485(m, G)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	Q = 126
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	b = c + 16
	H = 1
	if l1 != 0 {
		goto e
	}
	g = H
f:
	T = 126
	*(*uint8)(unsafe.Add(a, uint32(g+b))) = uint8(T)
	O = g + 1
	if l2&8 != 0 {
		goto g
	}
	h = O
h:
	if l2&1024 != 0 {
		goto i
	}
	q = h
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(q+b))) = uint8(W)
	return c
b:
	if l1 != 1 {
		goto k
	}
	A = e
	B = e
l:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0+A))))
	if C != 0 {
		goto m
	}
	D = 4
n:
	if C == 126 {
		goto o
	}
	E = D
p:
	F = B + E
q:
	G = (F+4)&-8 + 24
	goto c
k:
	i = e
	r = e
r:
	s = l0 + i
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if t != 0 {
		goto s
	}
	u = 4
t:
	if t == 126 {
		goto u
	}
	v = u
v:
	w = 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(s+w))))
	if x != 0 {
		goto w
	}
	y = 4
x:
	if x == 126 {
		goto y
	}
	z = y
z:
	j = r + v + z
	k = i + 2
	if l1&-2 != k {
		i = k
		r = j
		goto r
	}
	if l1&1 == 0 {
		F = j
		goto q
	}
	A = k
	B = j
	goto l
s:
	u = 1
	goto t
u:
	v = 2
	goto v
w:
	y = w
	goto x
y:
	z = 2
	goto z
m:
	D = 1
	goto n
o:
	E = 2
	goto p
d:
	return 0
e:
	l = l0
	I = l1
	d = H
A:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if n != 0 {
		goto B
	}
	J = d + b
	S = 30812
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(S)
	K = 48
	*(*uint8)(unsafe.Add(a, uint32(J+2))) = uint8(K)
	f = d + 3
	o = K
a:
	*(*uint8)(unsafe.Add(a, uint32(f+b))) = uint8(o)
	p = 1
	L = f + p
	N = I - p
	if N != 0 {
		l = l + p
		I = N
		d = L
		goto A
	}
	g = L
	goto f
B:
	if n != 126 {
		f = d
		o = n
		goto a
	}
	R = 92
	*(*uint8)(unsafe.Add(a, uint32(d+b))) = uint8(R)
	f = d + 1
	o = 126
	goto a
g:
	U = 105
	*(*uint8)(unsafe.Add(a, uint32(O+b))) = uint8(U)
	h = g + 2
	goto h
i:
	V = 109
	*(*uint8)(unsafe.Add(a, uint32(h+b))) = uint8(V)
	q = h + 1
	goto j
}
func Fn1948(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ai, c, aj, ak, al, D, am, an, b, E, ao, F, ap, q, G, i int32
	var j, e, aq, ar, r, k, as, at, au, av, H, I, f, J, l, K int32
	var n, o, L, aw, g, s, t, ax, N, u, h, O, v, w, ay, P int32
	var d, x, y, p, z, az, aA, Q, aB, R, aC, S, aD, T, U, V int32
	var W, X, Y, A, Z, aa, B, ab, ac, ad, aE, ae, C, af, ag, ah int32
	ai = m.G0
	c = ai - 16
	m.G0 = c
	aj = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	ak = Fn9560(m, 1, 9067766, c)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != -1 {
		goto c
	}
d:
	m.G0 = c + 16
	return
a:
	return
c:
	D = 0
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	b = *(*int32)(unsafe.Add(a, uint32(an-8)))
	if b == D {
		ag = D
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < E {
		goto f
	}
g:
	ag = 1
e:
	if ag == 1 {
		goto h
	}
	ah = 2
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ah
	goto d
f:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if ao != 0 {
		goto j
	}
	F = 1343
k:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = ap
	G = E
	i = 0
l:
	if 0 < q {
		goto m
	}
	ae = q
	C = G
n:
	af = i + 1
	if af < C {
		q = ae
		G = C
		i = af
		goto l
	}
	goto g
j:
	F = 1342
	goto k
m:
	j = 0
o:
	e = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, b, j, i)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if ar != 0 {
		goto p
	}
	k = e << 2
	as = *(*int32)(unsafe.Add(a, uint32(b+6200+k)))
	at = *(*int32)(unsafe.Add(a, uint32(k+(b+2064))))
	au = *(*int32)(unsafe.Add(a, uint32(k+(b+1040))))
	av = *(*int32)(unsafe.Add(a, uint32(k+(b+16))))
	H = at
	I = au
	f = as
	J = av
q:
	l = 255 - J
	K = 255
	n = K - I
	o = K - H
	L = 0
	aw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if aw == L {
		goto r
	}
	v = n<<8 + l<<16 + o + f<<24
s:
	if v == -1 {
		goto t
	}
	ab = v
u:
	Fn2115(m, b, j, i, ab)
	a = m.M
	ac = j + 1
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ac < ad {
		j = ac
		goto o
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ae = ad
	C = aE
	goto n
p:
	r = 255
	H = e & r
	I = int32(uint32(e)>>8) & r
	f = int32(uint32(e)>>24) & 127
	J = int32(uint32(e)>>16) & r
	goto q
r:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < g {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 1
	u = g
x:
	h = b + u<<2
	*(*int32)(unsafe.Add(a, uint32(h+1040))) = n
	*(*int32)(unsafe.Add(a, uint32(h+16))) = l
	*(*int32)(unsafe.Add(a, uint32(h+2064))) = o
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(h+3088))) = 0
	O = u
y:
	v = O
	goto s
v:
	s = b + 3088
	t = L
z:
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if ax != 0 {
		goto A
	}
	N = t + 1
	if g != N {
		s = s + 4
		t = N
		goto z
	}
	if g == 256 {
		O = -1
		goto y
	}
	goto w
A:
	u = t
	goto x
t:
	w = 0
	ay = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if ay == w {
		goto B
	}
	B = n<<8 + l<<16 + o + f<<24
b:
	ab = B
	goto u
C:
	d = b + 6200
	x = 1
	y = -1
	p = w
	z = w
D:
	az = *(*int32)(unsafe.Add(a, uint32(d-3112)))
	if az == 0 {
		goto E
	}
	Y = x
	A = y
	Z = p
F:
	aa = z + 1
	if P != aa {
		d = d + 4
		x = Y
		y = A
		p = Z
		z = aa
		goto D
	}
	B = A
	goto b
B:
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < P {
		goto C
	}
	B = -1
	goto b
E:
	aA = *(*int32)(unsafe.Add(a, uint32(d-5160)))
	Q = aA - n
	aB = *(*int32)(unsafe.Add(a, uint32(d-6184)))
	R = aB - l
	aC = *(*int32)(unsafe.Add(a, uint32(d-4136)))
	S = aC - o
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	T = aD - f
	U = Q*Q + R*R + S*S + T*T
	V = x | base.B2i32(U < p)
	if V != 0 {
		goto G
	}
	W = p
H:
	if V != 0 {
		goto I
	}
	X = y
J:
	Y = 0
	A = X
	Z = W
	goto F
G:
	W = U
	goto H
I:
	X = z
	goto J
h:
	ah = 3
	goto i
}
func Fn2327(m *base.Module, l0 int32) int32 {
	a := m.M
	var ah, ai, e, aj, ak, b, al, h, am, t, i, o, an, u, ao, ap int32
	var v, j, w, aq, f, g, x, ar, p, y, z, as, A, at, B, C int32
	var D, k, E, l, F, G, H, I, J, K, c, d, L, N, O, P int32
	var Q, R, S, T, U, au, av, aw, ax, ay, q, az, V, n, W, aA int32
	var X, Y, Z, aB, aC, r, aD, aE, aF, aa, aG, aH, aI, aJ, aK, ab int32
	var s, aL, aM, ac, aN, aO, ad, aP, ae, aQ, af, aR int32
	var ag, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int64
	_ = aw
	ah = m.G0
	m.G0 = ah - 32
	ai = m.G0
	if ai < 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b = Fn9485(m, (aj-int32(uint32(ak^-1)>>30)&1)<<4 - -64)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	h = b + 16
	Fn11593(m, h, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = t
	i = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if i == t {
		goto c
	}
	o = b + 48
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	if an&2 == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+176))
	if u == 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, _consts[7]))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+u)))
	v = ap
f:
	j = *(*int32)(unsafe.Add(a, uint32(v)))
	w = j + i<<4
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aq != 1 {
		goto g
	}
	D = i & 3
	if D != 0 {
		goto h
	}
	J = o
	K = j
i:
	if uint32((i-1)&268435455) < 3 {
		goto c
	}
	c = J
	d = K
j:
	aU = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aV
	L = 24
	aW = *(*int64)(unsafe.Add(a, uint32(d+L)))
	*(*int64)(unsafe.Add(a, uint32(c+L))) = aW
	N = 16
	aX = *(*int64)(unsafe.Add(a, uint32(d+N)))
	*(*int64)(unsafe.Add(a, uint32(c+N))) = aX
	O = 40
	aY = *(*int64)(unsafe.Add(a, uint32(d+O)))
	*(*int64)(unsafe.Add(a, uint32(c+O))) = aY
	P = 32
	aZ = *(*int64)(unsafe.Add(a, uint32(d+P)))
	*(*int64)(unsafe.Add(a, uint32(c+P))) = aZ
	Q = 48
	a0 = *(*int64)(unsafe.Add(a, uint32(d+Q)))
	*(*int64)(unsafe.Add(a, uint32(c+Q))) = a0
	R = 56
	a1 = *(*int64)(unsafe.Add(a, uint32(d+R)))
	*(*int64)(unsafe.Add(a, uint32(c+R))) = a1
	S = -64
	T = d - S
	if T != w {
		c = c - S
		d = T
		goto j
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 25536216
	U = l0 - 12
	au = *(*int32)(unsafe.Add(a, uint32(U)))
	if au == 0 {
		goto k
	}
	Fn11599(m, h, l0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0-16)))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	az = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = az
	V = *(*int32)(unsafe.Add(a, uint32(q)+40))
	n = *(*int32)(unsafe.Add(a, uint32(q)+48))
	if n != 0 {
		goto l
	}
	aB = Fn9493(m, 1, V)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	r = aB
m:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	m.T0[aE].(func(*base.Module, int32, int32))(m, r, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	aG = *(*int32)(unsafe.Add(a, uint32(U)))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	aJ = m.T0[aI].(func(*base.Module, int32, int32, int32) int32)(m, aa, aG, aH)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	if aJ != 0 {
		goto n
	}
	aO = *(*int32)(unsafe.Add(a, uint32(ab)+36))
	ad = Fn9493(m, 1, aO)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l0-4)))
	if ae == 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	af = *(*int32)(unsafe.Add(a, uint32(aQ)+36))
	if af == 0 {
		goto b
	}
	base.MemoryCopy(m, ad, ae, af)
b:
	aR = m.G0
	m.G0 = aR + 32
	return h
e:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	v = e + 32
	goto f
g:
	f = o
	g = j
o:
	x = 4
	ar = *(*int32)(unsafe.Add(a, uint32(g+x)))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	y = 8
	z = *(*int32)(unsafe.Add(a, uint32(g+y)))
	*(*int32)(unsafe.Add(a, uint32(f+y))) = z
	*(*int32)(unsafe.Add(a, uint32(f+x))) = ar
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	if z&65280 != 0 {
		goto p
	}
q:
	A = 12
	at = *(*int32)(unsafe.Add(a, uint32(g+A)))
	*(*int32)(unsafe.Add(a, uint32(f+A))) = at
	B = 16
	C = g + B
	if C != w {
		f = f + B
		g = C
		goto o
	}
	goto c
p:
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = as + 1
	goto q
h:
	k = o
	E = D
	l = j
r:
	aS = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(k))) = aT
	F = 16
	G = k + F
	H = l + F
	I = E - 1
	if I != 0 {
		k = G
		E = I
		l = H
		goto r
	}
	J = G
	K = H
	goto i
k:
	av = *(*int32)(unsafe.Add(a, _consts[8]))
	aw = Fn9980(m, av, 8435205, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
l:
	W = Fn9493(m, 1, n+V)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	X = 1
	Y = n - W&(n-X)
	Z = W + Y
	*(*uint8)(unsafe.Add(a, uint32(Z-X))) = uint8(Y)
	r = Z
	goto m
n:
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(ab)+48))
	if aL != 0 {
		goto s
	}
	ac = s
t:
	Fn9438(m, ac)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	goto b
s:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(s-1))))
	ac = s - aM
	goto t
}
func Fn2440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, l, f, n, o, p, q, d, r, s, t, u, v, h, w int32
	var x, y, z, A, B, C, D, e, g, E, F, G, H, I, J, K int32
	var L, N, i, O, P, Q, R, S, T, j, U, V, c int32
	var W, X int64
	_, _ = w, G
	k = m.G0
	b = k - 48
	m.G0 = b
	if l3 != 0 {
		goto d
	}
e:
	if l1 != 0 {
		goto f
	}
g:
	if l2 != 0 {
		goto h
	}
i:
	f = l0 - 8
	if l1 != 0 {
		goto j
	}
k:
	e = 0
	if l2 == e {
		c = e
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)+212))
	if N == 0 {
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)+216))
	j = Fn2439(m, T, f, 1, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	if j != 0 {
		c = e
		goto b
	}
	Fn2377(m, l3, 1, 8816898)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	c = -1
b:
	m.G0 = b + 48
	return c
d:
	l = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if 0 < l {
		c = -1
		goto b
	}
	goto e
f:
	*(*int64)(unsafe.Add(a, uint32(l1))) = 9221120237041090560
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto i
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = Fn11250(m, n+44, 8627230, 12)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = 0
	Fn10032(m, p, l0, q, b+24, d, d, d, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	switch s {
	case 0:
		goto c
	default:
	case 4:
		goto n
	}
	Fn11796(m, b+24)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	h = 16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v + h
	w = Fn11843(m, b+44, 0, 8459445, b+h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn2377(m, l3, 5, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		goto c
	}
a:
	return 0
n:
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	W = *(*int64)(unsafe.Add(a, uint32(D)+48))
	X = base.I64_div_s(W, int64(1000))
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_add(base.F64_mul(base.F64_convert_i32_s(C), float64(1000)), base.F64_convert_i64_s(X))
	goto k
l:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 16
	G = Fn11843(m, b+44, 0, 8893879, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn2377(m, l3, 1, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn9438(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto c
m:
	i = Fn24693(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+48))
	R = m.T0[Q].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = R
	c = e
	goto b
}
func Fn2450(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, u, v, o, l, j, w, x, e, y, z, A, f, B, C int32
	var D, n, p, E, k, F, G, H, I, c, J, K, L, N, O, P int32
	var Q, R, q, d, S, T, U, g, V, W, X, Y, Z, h, i, aa int32
	var r, ab, s int32
	t = m.G0
	b = t - 144
	m.G0 = b
	if uint32(l2) <= 2 {
		goto d
	}
e:
	m.G0 = b + 144
	return
d:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = 127
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(v)
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	l = u - 56
	j = *(*int32)(unsafe.Add(a, uint32(l)))
	if j == o {
		goto f
	}
	n = b + 15
	p = b + 8
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	if E <= 0 {
		goto g
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < c {
		goto h
	}
i:
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	V = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if V != 0 {
		goto j
	}
	Fn11797(m, g+8)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 4
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Z
k:
	h = int32(*(*int8)(unsafe.Add(a, uint32(b)+15)))
	i = Fn9485(m, h&-8+24)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	r = i + 16
	if h != 0 {
		goto l
	}
m:
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(r+h))) = uint8(ab)
	s = i
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	goto e
f:
	Fn2451(m, l, 27, 8479352, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 26
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(x)
	e = *(*int32)(unsafe.Add(a, uint32(l3)))
	y = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if y != 0 {
		goto o
	}
	Fn11797(m, e+8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 27
p:
	f = Fn9459(m)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = 4294967296
		*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
		C = 0
		*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(C)
		D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
		*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(D)
		s = f
		goto n
	}
a:
	return
o:
	Fn9634(m, e, 27)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto p
g:
	k = int32(*(*int8)(unsafe.Add(a, uint32(j)+61)))
	if k <= 0 {
		goto q
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if G < k {
		goto r
	}
	if k != 0 {
		goto s
	}
t:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(j)+61)))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(I)
	goto c
q:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(F)
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(p))) = 8
	goto c
s:
	H = *(*int32)(unsafe.Add(a, uint32(j)+20))
	base.MemoryCopy(m, b+16, H, k)
	goto t
h:
	if uint32(c) <= 31 {
		goto u
	}
	if uint32(c+128) <= 8 {
		goto v
	}
	if uint32(c-65536) <= 34 {
		goto w
	}
	if uint32(c-65792) <= 32 {
		goto x
	}
	if uint32(c-66048) <= 13 {
		goto y
	}
	if uint32(c-66304) <= 21 {
		goto z
	}
	if uint32(c-66560) <= 8 {
		goto A
	}
	if c&-2 == 66816 {
		goto B
	}
	q = 9005711
C:
	d = q
b:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	Fn2451(m, l, c, 8576972, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(T)
	U = 26
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(U)
	goto i
u:
	J = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[9])))
	d = J
	goto b
v:
	K = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[10])))
	d = K
	goto b
w:
	L = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[11])))
	d = L
	goto b
x:
	N = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[12])))
	d = N
	goto b
y:
	O = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[13])))
	d = O
	goto b
z:
	P = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[14])))
	d = P
	goto b
A:
	Q = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[15])))
	d = Q
	goto b
B:
	R = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[16])))
	q = R
	goto C
j:
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9634(m, g, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto k
l:
	base.MemoryCopy(m, r, b+16, h)
	goto m
}
func Fn2558(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var R, b, S, T, U, V, W, d, X, x, Y, h, y, z, Z, j int32
	var k, aa, e, A, l, B, ab, n, i, o, C, c, ac, D, p, ad int32
	var f, ae, q, r, E, F, s, G, t, H, I, J, K, L, g, N int32
	var O, af, ag, ah, ai, aj, u, P, ak, al, am, an, ao, v, ap, aq int32
	var ar, as, Q, at, au, av, aw, ax, ay, az, w, aA, aB int32
	_, _, _, _, _ = T, af, ai, ay, aA
	R = m.G0
	b = R - 128
	m.G0 = b
	S = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+68)) = uint16(S)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 24307284
	T = Fn26653(m, b - -64, l0+4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	if V&1 != 0 {
		goto e
	}
	d = Fn26638(m, b, 9025016, 3)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if x&1 != 0 {
		goto f
	}
	h = b - -64
	y = 0
	z = 3
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = base.I32_extend16_s(x)
	if j&2 != 0 {
		goto g
	}
	k = Z
h:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j < 0 {
		goto i
	}
	e = j >> 5
j:
	A = 0
	if A < e {
		goto k
	}
	l = A
l:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	if B&1 != 0 {
		g = 255
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)+8))
	n = base.I32_extend16_s(B)
	if n < 0 {
		goto m
	}
	i = n >> 5
n:
	if y < i {
		goto o
	}
	o = i
p:
	C = i - o
	if z < C {
		goto q
	}
	c = C
r:
	if k == 0 {
		goto s
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)+16))
	D = e & (e >> 31) << 1
	p = k + D
	if l < 0 {
		goto t
	}
	f = l
u:
	ae = base.B2i32(c < f)
	q = base.B2i32(f < c) - ae
	if c < f {
		goto v
	}
	r = f
w:
	if r <= 0 {
		g = q
		goto b
	}
	if n&2 != 0 {
		goto x
	}
	E = ac
y:
	F = o<<1 + E
	if F == p {
		g = q
		goto b
	}
	s = F
	G = r + 1
	t = p
z:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if H == I {
		goto A
	}
	g = int32(uint32(H-I)>>15) | 1
b:
	N = base.I32_extend8_s(g)
B:
	O = N
C:
	af = Fn26647(m, d)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if O == 0 {
		goto D
	}
	v = Fn2391(m, b - -64, l1+4)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if v == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	as = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if as&64 != 0 {
		goto F
	}
	Q = 262
G:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Q
	at = *(*int32)(unsafe.Add(a, _consts[17]))
	au = Fn9570(m, l2, at, 1, b, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn11796(m, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if au != -1 {
		w = l2
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, _consts[18]))
	ay = Fn9980(m, ax, 8646552, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
d:
	w = 0
c:
	aA = Fn26647(m, b - -64)
	a = m.M
	aB = m.ExcPending
	if aB == 0 {
		m.G0 = b + 128
		return w
	}
a:
	return 0
e:
	Fn2377(m, l1, 1, 8893191)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto d
f:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	O = (Y ^ -1) & 1
	goto C
g:
	k = d + 6
	goto h
i:
	e = aa
	goto j
k:
	l = e
	goto l
m:
	i = ab
	goto n
o:
	o = y
	goto p
q:
	c = z
	goto r
s:
	N = base.I32_extend8_s(base.B2i32(c != 0))
	goto B
t:
	ad = Fn26892(m, p+D)
	a = m.M
	f = ad
	goto u
v:
	r = c
	goto w
x:
	E = h + 6
	goto y
A:
	J = 2
	K = 1
	L = G - K
	if K < L {
		s = s + J
		G = L
		t = t + J
		goto z
	}
	g = q
	goto b
D:
	ah = *(*int32)(unsafe.Add(a, _consts[17]))
	ai = Fn9569(m, l2, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	P = 1
	*(*int32)(unsafe.Add(a, uint32(u-20))) = P
	*(*uint8)(unsafe.Add(a, uint32(u-24))) = uint8(P)
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+32))
	am = m.T0[al].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = base.I32_div_s(am, int32(1000))
	*(*int64)(unsafe.Add(a, uint32(u-16))) = base.I64_extend_i32_s(ao)
	w = l2
	goto c
E:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn2377(m, l1, aq, 9164013)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto d
F:
	Q = 6
	goto G
}
func Fn2835(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, j, z, A, B, f, C, D, g, n, l, h, E, e, F, o int32
	var i, G, H, I, J, K, c, d, b, L, p, N, O, k, P, Q int32
	var R, S, T, q, U, V, r, W, X, s, Y, Z, aa, t, ab, ac int32
	var u, ad, v, ae, af, ag, w, ah, x, ai int32
	y = m.G0
	j = y - 16
	m.G0 = j
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = *(*int32)(unsafe.Add(a, _consts[19]))
	B = *(*int32)(unsafe.Add(a, uint32(A)+252))
	f = m.T0[B].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn11599(m, f, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	if g != 0 {
		goto e
	}
	x = 0
	Fn11869(m, x, 8604740, x)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
c:
	m.G0 = j + 16
	return f
a:
	return 0
e:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = n
	l = f - 8
	h = j + 12
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if E <= n {
		goto f
	}
g:
	d = 0
d:
	if d != 0 {
		goto h
	}
	s = 0
i:
	t = s
j:
	*(*int32)(unsafe.Add(a, uint32(l))) = t
	ab = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ab <= 0 {
		goto c
	}
	Fn11595(m, f)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	if u != 0 {
		goto k
	}
l:
	v = f - 4
	ae = *(*int32)(unsafe.Add(a, uint32(v)))
	Fn2369(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	Fn2371(m, f-16)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	w = 0
	Fn11869(m, w, 8604711, w)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto c
m:
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	m.T0[Z].(func(*base.Module, int32))(m, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if g == 0 {
		goto n
	}
	e = 3
	F = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if F != 944111087 {
		c = e
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if o == 0 {
		d = g
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(o)))
	if i == 0 {
		c = e
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if G != 944111087 {
		c = e
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if H != 2 {
		c = e
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	if I != 0 {
		c = e
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(i)+6)))
	if J != 0 {
		c = e
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i)+7)))
	if K == 0 {
		d = g
		goto d
	}
	c = e
b:
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	goto g
n:
	c = 1
	goto b
h:
	b = Fn25405(m, 28)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if b == 0 {
		goto o
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 23942452
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 281471625854447
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if N <= p {
		goto p
	}
q:
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < X {
		goto m
	}
	s = b
	goto i
o:
	*(*int32)(unsafe.Add(a, uint32(h))) = 7
	t = 0
	goto j
p:
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if k != 0 {
		goto r
	}
s:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	R = Fn26544(m, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R
	T = *(*int32)(unsafe.Add(a, uint32(d)+20))
	q = Fn25416(m, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	V = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if q != 0 {
		goto t
	}
	r = 0
u:
	if r == 0 {
		goto v
	}
w:
	W = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = W
	goto q
r:
	P = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = P + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	goto s
t:
	r = V
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(h))) = 7
	goto w
k:
	Fn25026(m, u)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	goto l
}
func Fn3022(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, v, w, d, x, y, o, z, A, B, C, D, E, F, G, e int32
	var H, I, J, K, L, N, f, p, O, P, q, g, Q, R, S, T int32
	var r, U, h, V, W, i, s, X, Y, j, k, l, Z, t, aa, u int32
	var n, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, b int32
	_, _ = C, am
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d = Fn2981(m, w, 12)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	o = Fn3064(m, l0, l1, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = o
	if o != 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
d:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if G != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = Fn3066(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if g == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+56))
	if r == 10 {
		goto j
	}
	i = g
	s = r
k:
	if s != 1 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if X != 2 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = Y
	k = 20854864
	l = 1
l:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[20]))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[20]))))
	if t != u {
		goto m
	}
	n = 1
	if l != 0 {
		j = j + n
		k = k + n
		l = l - n
		goto l
	}
m:
	if base.B2i32(t == u) == 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn3110(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	ad = Fn3066(m, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto n
	}
	ag = Fn3070(m, l0, 20854868, 2109, q, 24)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = 2107
	b = 1
b:
	return b
a:
	return 0
f:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	goto d
g:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	C = Fn2984(m, B, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto d
h:
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	e = Fn3066(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if e == 0 {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if J == 28 {
		goto e
	}
	K = Fn3112(m, l0, e, 8514665)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto e
	}
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	b = 1
	goto b
p:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	b = 1
	goto b
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+51)) = uint8(p)
	O = *(*int32)(unsafe.Add(a, uint32(f)+28))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = P
	b = p
	goto b
i:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+52))
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = S
	b = 1
	goto b
q:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+52))
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = as
	b = 1
	goto b
c:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = 2106
	b = 1
	goto b
j:
	Fn3067(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	h = Fn3066(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if h == 0 {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)+56))
	i = h
	s = W
	goto k
n:
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	b = 1
	goto b
o:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(q)+4))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+28))
	am = Fn2984(m, aj, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	b = 1
	goto b
}
func Fn3385(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, q, g, i, r, s, j, t, u, v, k, w, x, b, y, z int32
	var A, B, C, D, l, E, F, G, n, H, I, c, J, K, L, N int32
	var O, h, o, d, P int32
	var e, f int64
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < 0 {
		goto c
	}
	if l1 != l2 {
		goto d
	}
	o = l1
e:
	d = o
a:
	P = m.G0
	m.G0 = P + 32
	return d
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = l1
f:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if i != 0 {
		goto g
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if B == 1 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, N, g, 45)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
i:
	h = g + 1
	if h != l2 {
		g = h
		goto f
	}
	o = h
	goto e
g:
	if i != 62 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2511
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if r&16 == 0 {
		goto j
	}
k:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j)+44)))
	if t&1 != 0 {
		goto l
	}
	k = j
m:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, l0, k, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b
	if b == 0 {
		goto n
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	A = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = A
	d = g + 1
	goto a
j:
	Fn3365(m, l0)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto k
	}
b:
	return 0
l:
	Fn3366(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	k = v
	goto m
n:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if z == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		d = l2
		goto a
	}
	d = l2
	goto a
h:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if C&16 == 0 {
		goto o
	}
p:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l)+44)))
	if E&1 != 0 {
		goto q
	}
	n = l
r:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, l0, n, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	if c == 0 {
		goto s
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	L = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = L
	d = l2
	goto a
o:
	Fn3365(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto p
q:
	Fn3366(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	n = G
	goto r
s:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if K == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		d = l2
		goto a
	}
	d = l2
	goto a
}
func Fn3580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var L, b, N, O, P, Q, R, S, T, U, V, p, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, q, aj, ak, al, am, r, an int32
	var ao, ap, g, d, s, f, t, u, c, aq, ar, v, as, w, at, k int32
	var x, h, au, av, y, z, A, B, aw, ax, ay, az, C, aA, aB, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, aV int32
	var e, l, aW, D, n, E, F, G, i, H, I, J, j, o, K, aX int64
	var aY int64
	L = m.G0
	b = L - 128
	m.G0 = b
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = Fn8205(m, N, O, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto b
	}
	R = Fn8205(m, 9158226, 1, l2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if T != 0 {
		goto g
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if ay != 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if uint32(az) < 2 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aA != 47 {
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if aB != 47 {
		goto c
	}
	aC = Fn8205(m, 9224809, 2, l2)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		goto b
	}
c:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	aG = Fn8205(m, aE, aF, l2)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if aI != 0 {
		goto h
	}
d:
	if l3 != 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if aP == 0 {
		goto b
	}
	aQ = Fn8205(m, 9272416, 1, l2)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	aU = Fn8205(m, aS, aT, l2)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
	}
b:
	m.G0 = b + 128
	return
a:
	return
g:
	U = Fn8205(m, 9215177, 2, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if p == 0 {
		goto i
	}
j:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Y = Fn8205(m, X, p, l2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if aa != 0 {
		goto k
	}
l:
	ah = Fn8205(m, 9136402, 1, l2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto b
	}
m:
	q = l1 + 12
	if l0 != 0 {
		goto n
	}
	al = Fn3582(m, q, l2)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	r = al
o:
	if r != 0 {
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+50)))
	if an != 1 {
		goto c
	}
	ao = Fn8205(m, 9158226, 1, l2)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto b
	}
	e = int64(*(*uint16)(unsafe.Add(a, uint32(l1)+48)))
	g = 128
	if e != 0 {
		goto p
	}
	as = 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(as)
	B = 1
q:
	aw = Fn8205(m, b, B, l2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto c
	}
	goto b
i:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if W == 0 {
		goto m
	}
	goto j
k:
	ab = Fn8205(m, 9158226, 1, l2)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	af = Fn8205(m, ad, ae, l2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto b
	}
	goto l
n:
	aj = Fn3581(m, l0, q, l2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	r = aj
	goto o
e:
	B = A
	goto q
f:
	if c != d+v {
		goto r
	}
s:
	A = c
	goto e
t:
	w = c - 1
	H = 10
	I = base.I64_div_u_s(i, H)
	at = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(i-I*H))+uint32(_consts[21]))))
	*(*uint8)(unsafe.Add(a, uint32(b+w))) = uint8(at)
	k = w
	J = I
	goto f
p:
	d = base.I32_wrap_i64(int64(uint64(e) >> 63))
	s = d
	l = e
u:
	f = s + 1
	aW = base.I64_div_s(l, int64(10))
	if 19 <= uint64(l+9) {
		s = f
		l = aW
		goto u
	}
	D = e >> 63
	n = e ^ D - D
	if uint32(g) < uint32(f) {
		goto v
	}
	c = f
	i = n
w:
	if e < 0 {
		goto x
	}
y:
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(b+c))) = uint8(ar)
	if c == d {
		A = d
		goto e
	}
	v = 1
	if (c-d)&v != 0 {
		goto t
	}
	k = c
	J = i
	goto f
v:
	if g != f {
		goto z
	}
	G = n
A:
	c = g
	i = G
	goto w
z:
	E = n
	t = g
B:
	F = base.I64_div_u_s(E, int64(10))
	u = t + 1
	if f != u {
		E = F
		t = u
		goto B
	}
	G = F
	goto A
x:
	aq = 45
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aq)
	goto y
r:
	j = J
	x = d - k
	h = b + k - 2
C:
	o = 10
	K = base.I64_div_u_s(j, o)
	aX = base.I64_rem_u_s(K, o)
	au = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(aX))+uint32(_consts[21]))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(au)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(j-K*o))+uint32(_consts[21]))))
	*(*uint8)(unsafe.Add(a, uint32(h+1))) = uint8(av)
	y = 2
	aY = base.I64_div_u_s(j, int64(100))
	z = x + y
	if z != 0 {
		j = aY
		x = z
		h = h - y
		goto C
	}
	goto s
h:
	aJ = Fn8205(m, 9138219, 1, l2)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	aN = Fn8205(m, aL, aM, l2)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn3608(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, h, i, j, A, d, k, l, n, B, o, p, C, q, r int32
	var s, t, D, E, e, c, F, u, G, H, f, v, I, J, K, w int32
	var L, N, g, O, P, Q, x, R, S, T, y, U, V int32
	z = m.G0
	b = z - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(h) {
		goto h
	}
	if h == 0 {
		goto d
	}
	d = l0 + 48
	k = 0
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if l == 6 {
		goto i
	}
	n = 0
	switch l - 1 {
	case 0:
		e = n
		c = k
		goto c
	default:
	case 6:
		goto j
	}
	o = 1
	p = Fn9542(m, d, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if p != 0 {
		g = p
		goto e
	}
	q = 9
	r = o
	s = d
	t = 27
k:
	Fn9525(m, q, r, 0, t, s)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if x == 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, _consts[22]))
	if y != 0 {
		goto m
	}
g:
	*(*int32)(unsafe.Add(a, _consts[23])) = x
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[22])) = V
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
e:
	O = *(*int32)(unsafe.Add(a, uint32(g)+12))
	P = Fn3610(m, g+16, O, b+12, b+8, 0, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto b
	}
	goto f
n:
	if c == 0 {
		g = e
		goto e
	}
	L = Fn3609(m, c, b+12, b+8, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != -1 {
		goto f
	}
	goto b
d:
	F = *(*int32)(unsafe.Add(a, _consts[22]))
	u = *(*int32)(unsafe.Add(a, _consts[23]))
	G = Fn11253(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	if u == 0 {
		goto b
	}
	f = F
	v = u
o:
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	Fn9592(m, l1, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	w = v - 1
	if w != 0 {
		f = f + 4
		v = w
		goto o
	}
	goto b
c:
	if e|c != 0 {
		goto n
	}
	goto d
i:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	e = E
	c = k
	goto c
h:
	i = 1
	j = 0
	Fn9524(m, j, i)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		q = i
		r = j
		s = 0
		t = 0
		goto k
	}
a:
	return
j:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	e = n
	c = B
	goto c
l:
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9438(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn9533(m, 1, 8762317, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
m:
	Fn9438(m, y)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn4043(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, u, v, w, l, x, y, z, c, e, A, B, C, D, E int32
	var F, G, f, H, I, J, K, L, N, O, P, n, o, p, g, h int32
	var d, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, q, i int32
	var r, j, s, k int32
	_ = Y
	t = m.G0
	b = t - 80
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	w = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 76
	if v == 8 {
		goto c
	}
	l = 0
d:
	x = Fn9561(m, u, l, 9067766, b+48)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == -1 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(z)))
	e = *(*int32)(unsafe.Add(a, uint32(c-8)))
	if e == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(D) <= 1 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if H == 0 {
		goto g
	}
	L = Fn11253(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = L
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	n = *(*int32)(unsafe.Add(a, uint32(P)+128))
	o = b + 72
	if o != 0 {
		goto h
	}
	p = n + 548
i:
	g = *(*int32)(unsafe.Add(a, uint32(n+524)))
	*(*int32)(unsafe.Add(a, uint32(p))) = g
	if g != 0 {
		goto j
	}
	h = 0
k:
	if h == 0 {
		goto b
	}
	d = h
l:
	Q = Fn11253(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn9572(m, b+56, 8633510, 5, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn9577(m, b+56, 8788324, 8, d+4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn9577(m, b+56, 8592375, 5, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = Fn11300(m, X, b+56)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+128))
	q = b + 72
	if q != 0 {
		goto m
	}
	i = ac + 548
n:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if r == 0 {
		goto o
	}
	j = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto p
	}
	s = 0
q:
	k = s
r:
	if k != 0 {
		d = k
		goto l
	}
b:
	m.G0 = b + 80
	return
c:
	l = l0 + 16
	goto d
a:
	return
e:
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	Fn11869(m, 0, 8914978, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
f:
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	Fn11869(m, 0, 8893983, b+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
g:
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	Fn11869(m, 0, 8893983, b+32)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
h:
	p = o
	goto i
j:
	h = g + 8
	goto k
m:
	i = q
	goto n
o:
	k = 0
	goto r
p:
	s = j + 8
	goto q
}
func Fn4055(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, q, f, r, s, t, d, e, u, v, w, x, y int32
	var z, A, c, g, B, C, D, h, E, F, G, H, I, J, K, i int32
	var L, N, O, P, Q, j, R, S, T, U, V, k, W, X, Y, Z int32
	var aa, l, ab, ac, ad, ae, af int32
	n = m.G0
	b = n - 80
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	q = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 68
	if p == 8 {
		goto d
	}
	f = 0
e:
	r = Fn9561(m, o, f, 8556645, b+48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(t)))
	e = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if e == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(x) <= 1 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == 0 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	F = *(*int32)(unsafe.Add(a, uint32(h)+856))
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, h, E)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 80
	return
d:
	f = l0 + 16
	goto e
a:
	return
f:
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	Fn11869(m, 0, 8914978, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
g:
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	Fn11869(m, 0, 8893983, b+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
h:
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	Fn11869(m, 0, 8893983, b+32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
i:
	J = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if J&1 == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(i)+856))
	N = *(*int32)(unsafe.Add(a, uint32(L)+68))
	O = m.T0[N].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(j)+856))
	S = *(*int32)(unsafe.Add(a, uint32(R)+76))
	T = m.T0[S].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(k)+856))
	X = *(*int32)(unsafe.Add(a, uint32(W)+68))
	Y = m.T0[X].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(l)+856))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+72))
	ad = m.T0[ac].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn4094(m, T, Y, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn4240(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, A, b, h, o, i, j, p, q, k, B, r, C, D, E, s int32
	var F, G, t, u, e, v, f, g, H, I, J, K, L, w, x, l int32
	var y, z, N, n, O, P, Q, R, c int32
	var S int64
	_, _ = D, F
	d = 0
	A = m.G0
	b = A - 352
	m.G0 = b
	h = d
	o = d
	i = d
	j = d
	p = -1
d:
	if p != 1 {
		goto e
	}
	e = h
	v = o
	f = i
	g = j
f:
	if v != 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = e
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	J = m.T0[I].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, e, l0, 2, b+192, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = f
	*(*int32)(unsafe.Add(a, _consts[27])) = g
	if J != 0 {
		c = -1
		goto a
	}
	base.MemoryCopy(m, l1, b+192, int32(144))
h:
	c = 0
a:
	m.G0 = b + 352
	return c
g:
	*(*int32)(unsafe.Add(a, _consts[26])) = f
	*(*int32)(unsafe.Add(a, _consts[27])) = g
	c = -1
	goto a
b:
	L = int32(m.ExcTag)
	S = int64(m.ExcVals[0])
	m.ExcPending = 0
	if L == 0 {
		goto i
	}
	m.ExcPending = 1
j:
	return 0
e:
	q = -1
	if l0 == 0 {
		c = q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = h
	k = Fn9259(m, l0, 0, 64)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if k == 0 {
		c = q
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	if r != 0 {
		goto k
	}
l:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = 1
	goto h
m:
	D = 25636284
	E = *(*int32)(unsafe.Add(a, _consts[27]))
	s = 0
	*(*int32)(unsafe.Add(a, _consts[27])) = s
	F = 25636280
	G = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = b + 16
	t = b + 16
	u = b + 12
	if u == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	e = k
	v = s
	f = G
	g = E
	goto f
k:
	C = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if C != 0 {
		goto m
	}
	goto l
n:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	w = int32(S)
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(w+4)))
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	y = b + 12
	z = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if z == 0 {
		goto c
	}
	if y == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if N == y {
		goto o
	}
	n = 0
p:
	if n != 0 {
		goto q
	}
	Fn12098(m, l, x)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	n = z
	goto p
q:
	O = *(*int32)(unsafe.Add(a, uint32(b)+348))
	P = *(*int32)(unsafe.Add(a, uint32(b)+344))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+340))
	h = O
	o = x
	i = Q
	j = P
	p = n
	goto d
}
func Fn4267(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, o, H, I, J, K, L, N, O, p, q, r, s, t, P int32
	var Q, R, S, T, U, u, V, v, f, g, W, w, x, d, X, h int32
	var Y, i, j, k, y, z, A, l, B, n, C, D, E, Z, F, aa int32
	var c int32
	var G int64
	e = m.G0
	b = e + -64
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, _consts[28]))
	H = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if uint32(H) <= uint32(l0) {
		goto g
	}
h:
	J = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if J == 0 {
		goto i
	}
j:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u == 0 {
		goto k
	}
	f = u
l:
	g = *(*int32)(unsafe.Add(a, _consts[28]))
	W = *(*int32)(unsafe.Add(a, uint32(g)+120))
	w = *(*int32)(unsafe.Add(a, uint32(g+W&f)+144))
	if w == 0 {
		c = l0
		goto a
	}
	x = w
m:
	d = g + 120 + x<<3
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if X != f {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h != Y {
		goto d
	}
	i = 0
	if h == i {
		n = i
		goto e
	}
	j = d + 16
	k = l0 + 16
	y = h
n:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if z == A {
		goto o
	}
	n = z - A
e:
	if n == 0 {
		D = d
		goto f
	}
d:
	C = *(*int32)(unsafe.Add(a, uint32(d-4)))
	if C != 0 {
		x = C
		goto m
	}
	c = l0
a:
	m.G0 = b - -64
	return c
f:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if E&64 != 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = Z - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
	if F != 0 {
		goto b
	}
	if E&128 != 0 {
		goto p
	}
	Fn9438(m, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
b:
	c = D
	goto a
q:
	if l0 != 0 {
		D = l0
		goto f
	}
	c = 0
	goto a
g:
	I = *(*int32)(unsafe.Add(a, uint32(o)+132))
	if uint32(l0) < uint32(I) {
		goto q
	}
	goto h
i:
	K = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if K != 1 {
		c = l0
		goto a
	}
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e + -32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	L = *(*int32)(unsafe.Add(a, _consts[31]))
	N = Fn12022(m, L, 8, e+-48)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	if N == -1 {
		goto r
	}
	U = 1
	*(*uint8)(unsafe.Add(a, _consts[29])) = uint8(U)
	goto j
c:
	return 0
r:
	p = *(*int32)(unsafe.Add(a, _consts[32]))
	q = *(*int32)(unsafe.Add(a, _consts[33]))
	if q == 0 {
		goto s
	}
	s = q
t:
	if uint32(p) <= 76 {
		goto u
	}
	t = 0
v:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[34]))))
	Q = *(*int32)(unsafe.Add(a, uint32(s)+20))
	R = Fn27816(m, P+24457136, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	S = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	Fn4139(m, 4, 9241902, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	c = l0
	goto a
s:
	r = 25709480
	*(*int32)(unsafe.Add(a, _consts[33])) = r
	s = r
	goto t
u:
	t = p
	goto v
k:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = Fn11766(m, l0+16, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	f = v
	goto l
o:
	l = 1
	B = y - l
	if B != 0 {
		j = j + l
		k = k + l
		y = B
		goto n
	}
	n = i
	goto e
p:
	Fn27978(m, l0)
	a = m.M
	goto b
}
func Fn4512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, h, e, i, b, d, j, k, l, n, f, o, p, q, r, s int32
	var g, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	e = Fn20103(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	if l1 != 0 {
		goto e
	}
	b = l0 + 32
f:
	if e != 0 {
		goto g
	}
	u = int32(*(*uint16)(unsafe.Add(a, _consts[35])))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(u)
	v = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	return
a:
	return
e:
	b = l1 + 8
	goto f
b:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	if I == 0 {
		goto h
	}
c:
	return
i:
	G = int32(*(*uint16)(unsafe.Add(a, _consts[37])))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(G)
	H = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	goto b
j:
	E = int32(*(*uint16)(unsafe.Add(a, _consts[39])))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(E)
	F = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	goto b
k:
	C = int32(*(*uint16)(unsafe.Add(a, _consts[41])))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(C)
	D = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	goto b
l:
	A = int32(*(*uint16)(unsafe.Add(a, _consts[43])))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(A)
	B = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	goto b
m:
	y = int32(*(*uint16)(unsafe.Add(a, _consts[45])))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(y)
	z = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	goto b
n:
	w = int32(*(*uint16)(unsafe.Add(a, _consts[47])))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(w)
	x = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	goto b
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if d == 0 {
		goto d
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if j&1 != 0 {
		goto o
	}
	Fn9438(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
d:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	f = Fn19928(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if l&1 != 0 {
		goto p
	}
	r = Fn9494(m, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = r
q:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch t - 9 {
	case 0:
		goto m
	default:
		goto i
	case 3:
		goto n
	case 9:
		goto k
	case 10:
		goto j
	case 13:
		goto l
	}
o:
	Fn27978(m, d)
	a = m.M
	goto d
p:
	p = Fn9515(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = p
	goto q
h:
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn4324(m, J, K, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4600(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, l, G, d, H, e, c, I, J, f, K, s, L, n, o int32
	var t, u, v, g, w, h, x, N, p, O, y, z, q, A, P, B int32
	var C, Q, R, S, T, U, i, r, V, D, W, X, E, Y, Z, j int32
	var k, aa, ab, ac int32
	F = m.G0
	b = F - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l-4) <= 4294967292 {
		goto g
	}
	e = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[49]))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 8 {
		goto h
	}
	p = c
i:
	if p != 0 {
		goto j
	}
	Fn9525(m, 9, 1, 0, 18, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
g:
	Fn9524(m, 1, 3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = 0
	Fn9525(m, 1, d, d, d, d)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		goto b
	}
a:
	return
c:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ab = Fn4601(m, l1, e, aa, j, k)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	if l != 3 {
		j = i
		k = z
		goto c
	}
	r = l0 + 80
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if V == 4 {
		goto k
	}
	W = Fn9548(m, r, b+8, 3)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = i
	k = Z
	goto c
j:
	T = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Fn9525(m, 3, 1, T+16, 0, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
d:
	y = 1
	z = 2
	if l == y {
		j = y
		k = z
		goto c
	}
	q = l0 - -64
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if A != 4 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	B = P
	C = 0
n:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	i = C
	goto f
h:
	if c == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if f == c {
		goto d
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if K&1 != 0 {
		goto o
	}
	v = f
p:
	g = *(*int32)(unsafe.Add(a, uint32(v)+8))
	w = base.B2i32(g == c)
	if g == c {
		h = w
		goto e
	}
	if g != 0 {
		v = g
		goto p
	}
	h = w
e:
	x = h
q:
	if x != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, _consts[49]))
	p = N
	goto i
o:
	s = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if s == 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+288))
	n = L
	o = s - 1
s:
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	u = base.B2i32(t == c)
	if t == c {
		h = u
		goto e
	}
	if o != 0 {
		n = n + 4
		o = o - 1
		goto s
	}
	h = u
	goto e
r:
	x = 0
	goto q
t:
	Q = Fn9548(m, q, b+12, 2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		i = 0
		goto f
	}
	Fn9525(m, 9, 2, 0, 1, q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
m:
	if A != 1 {
		goto t
	}
	B = 0
	C = 1
	goto n
k:
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	j = i
	k = D
	goto c
l:
	E = 0
	Fn9525(m, 9, 3, E, E, r)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4852(m *base.Module, l0 int32) {
	a := m.M
	var k, b, l, n, o, p, q, r, s, t, c, u, v, d, w, x int32
	var y, z, A, B, e, f, g, C, D, E, F, h, i, j, G, H int32
	var I, J, K, L int32
	_, _, _, _, _ = A, C, E, G, I
	k = m.G0
	b = k - 128
	m.G0 = b
	Fn4829(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn7596(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 8928772
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 8446852
	Fn7598(m, 2, b+112)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 9205232
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 8670067
	Fn7598(m, 2, b+96)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 8928772
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 8538183
	Fn7598(m, 2, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 8928772
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8538208
	Fn7598(m, 2, b - -64)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 8928772
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8538232
	Fn7598(m, 2, b+48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8666993
	t = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if t != 0 {
		goto b
	}
	c = 9243228
c:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	Fn7598(m, 2, b+32)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8667463
	v = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if v != 0 {
		goto d
	}
	d = 9247547
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn7598(m, 2, b+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8928772
	*(*int32)(unsafe.Add(a, uint32(b))) = 8446979
	Fn7598(m, 2, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn7599(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn7603(m, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn8985(m, 9218831, 65)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[52]))
	if e != 0 {
		goto f
	}
	f = 9154580
g:
	if e != 0 {
		goto h
	}
	g = 6
i:
	C = Fn8985(m, f, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn8985(m, 9217370, 57)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[52]))
	if h != 0 {
		goto j
	}
	i = 9154580
k:
	if h != 0 {
		goto l
	}
	j = 6
m:
	G = Fn8985(m, i, j)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = Fn8985(m, 9221953, 68)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn7604(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn9028(m, l0)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		m.G0 = b + 128
		return
	}
a:
	return
b:
	c = 8928772
	goto c
d:
	d = 8928772
	goto e
f:
	f = 9355080
	goto g
h:
	g = 1
	goto i
j:
	i = 9355080
	goto k
l:
	j = 1
	goto m
}
func Fn4945(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, c, u, v, l, w, x, y, z, A, n, b, B, o, g, d int32
	var h, C int32
	var i, p, f, e, D, E, F, G, q, j, k, r, H, s int64
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(l-4)))
	x = *(*int32)(unsafe.Add(a, uint32(l-8)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	m.T0[y].(func(*base.Module, int32, int32))(m, c, w)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[53]))
	if A != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b = Fn9485(m, n&-8+24)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g == o {
		goto c
	}
	i = base.I64_extend_i32_u(g)
	p = i & 3
	f = *(*int64)(unsafe.Add(a, uint32(c)))
	if 4 <= uint32(g) {
		goto e
	}
	j = 0
f:
	h = base.I32_wrap_i64(j) + b + 16
	k = j << 3
	r = p
g:
	H = int64(uint64(f) >> (uint(k&4294967288) % 64))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(H)
	s = r - 1
	if s != 0 {
		h = h + 1
		k = k + 8
		r = s
		goto g
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(b+g)+16)) = uint8(C)
b:
	m.G0 = c + 16
	return
d:
	Fn9523(m)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		goto b
	}
a:
	return
e:
	d = b + 19
	e = 0
h:
	D = int64(uint64(f) >> (uint(e&4294967264) % 64))
	*(*uint8)(unsafe.Add(a, uint32(d-3))) = uint8(D)
	E = int64(uint64(f) >> (uint((e+24)&4294967288) % 64))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(E)
	F = int64(uint64(f) >> (uint((e+16)&4294967280) % 64))
	*(*uint8)(unsafe.Add(a, uint32(d-1))) = uint8(F)
	G = int64(uint64(f) >> (uint((e+8)&4294967272) % 64))
	*(*uint8)(unsafe.Add(a, uint32(d-2))) = uint8(G)
	q = e + 32
	if i<<3&34359738336 != q {
		d = d + 4
		e = q
		goto h
	}
	if p == 0 {
		goto c
	}
	j = i & 4294967292
	goto f
}
func Fn5355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var h, E, b, F, o, G, i, H, I, p, q, J, r, s, K, j int32
	var k, l, n, L, t, u, N, c, O, v, P, Q, R, S, w, T int32
	var x, d, y, z, e, U, V, W, f, A, B, C, X, Y, Z, D int32
	var aa, ab, g int32
	h = 0
	E = m.G0
	b = E - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F != 2 {
		goto f
	}
	i = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H == 6 {
		goto g
	}
	p = 1
	q = Fn9542(m, i, p)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if q != 0 {
		r = q
		goto d
	}
	j = 4
	k = i
	l = p
	n = 9
e:
	Fn9525(m, n, l, 0, j, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = -1
b:
	m.G0 = b + 16
	return g
h:
	t = -1
	u = *(*int32)(unsafe.Add(a, uint32(s)))
	N = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if N == 0 {
		g = t
		goto b
	}
	c = Fn5356(m, u)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if c == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Fn5440(m, b, Q+1, 9028204, 5)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn5481(m, b, r, l1, l4)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if w != 0 {
		goto j
	}
k:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l3))) = ab
	*(*int32)(unsafe.Add(a, uint32(l5))) = c
	g = 0
	goto b
f:
	o = 2
	Fn9524(m, o, o)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		j = 0
		k = h
		l = h
		n = 1
		goto e
	}
a:
	return 0
d:
	s = l0 - -64
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if K == 7 {
		goto h
	}
	j = 6
	k = s
	l = 2
	n = 9
	goto e
g:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	r = I
	goto d
i:
	v = 0
	Fn8924(m, v, 2, 8934031, v)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	g = t
	goto b
j:
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	x = 0
	d = T
	y = w
	z = x
	e = x
l:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if U&4 != 0 {
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+20))
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = V
	A = W
	B = e
	C = d + 24
n:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if X == 0 {
		goto c
	}
	if f != 0 {
		goto o
	}
	Fn5476(m, b, A)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
c:
	D = y - 1
	if D != 0 {
		d = C
		y = D
		z = f
		e = B
		goto l
	}
	goto k
m:
	f = z
	A = e
	B = e + 1
	C = d + 16
	goto n
o:
	Fn5479(m, b, f)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, z, b, A, n, B, g, C, D, o, p, E, q, r, F, h int32
	var i, j, k, G, d, s, t, H, I, J, K, L, N, O, u, P int32
	var Q, e, v, w, c, R, S, T, U, x, V, W, X, y, Y, Z int32
	var l int32
	f = 0
	z = m.G0
	b = z - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if A != 2 {
		goto f
	}
	g = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C == 6 {
		goto g
	}
	o = 1
	p = Fn9542(m, g, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if p != 0 {
		q = p
		goto c
	}
	h = g
	i = 4
	j = o
	k = 9
d:
	Fn9525(m, k, j, 0, i, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = -1
e:
	m.G0 = b + 16
	return l
h:
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if s == 0 {
		goto i
	}
	I = Fn27955(m, l2)
	a = m.M
	Fn5440(m, b, s+3, l2, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn5481(m, b, q, l1, l5)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn5441(m, b, 9050782, 6)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+24))
	Fn5476(m, b, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if u != 0 {
		goto j
	}
k:
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l4))) = Z
	l = 0
	goto e
f:
	n = 2
	Fn9524(m, n, n)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		h = f
		i = f
		j = f
		k = 1
		goto d
	}
a:
	return 0
c:
	r = l0 - -64
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if F == 7 {
		goto h
	}
	h = r
	i = 6
	j = 2
	k = 9
	goto d
g:
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	q = D
	goto c
i:
	t = 0
	Fn8924(m, t, 2, 8887813, t)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	l = -1
	goto e
j:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = Q
	v = u
l:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if w != 6 {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn5479(m, b, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	y = v - 1
	if y != 0 {
		e = e + (P<<1&8 ^ 24)
		v = y
		goto l
	}
	goto k
m:
	if w == 0 {
		goto b
	}
	c = Fn11646(m, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn5479(m, b, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if T&64 != 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	x = U - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto b
	}
	Fn9438(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, b, e, o, p, q, f, r, s, t, i, u, j, v, g, w int32
	var x, y, z, A, B, C, D, c, E, k, F, G, H, h, I, l int32
	var d int32
	var J float64
	n = m.G0
	b = n - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if e == 0 {
		goto g
	}
h:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	if p != 1 {
		goto b
	}
	if 510 < uint32(l2-1) {
		goto b
	}
	q = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if 57 < q {
		g = e
		goto d
	}
	f = 0
	r = Fn11629(m, l1, l2, b+20, b+8, f, f, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	switch r - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	g = v
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	switch g - 1 {
	case 0:
		goto k
	default:
	case 3:
		goto l
	}
e:
	if 2 <= uint32(l2) {
		goto m
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	H = *(*int32)(unsafe.Add(a, uint32(G<<2)+uint32(_consts[54])))
	h = H
n:
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if I&64 != 0 {
		goto o
	}
	l = 262
p:
	d = l
c:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = d
f:
	m.G0 = b + 32
	return
b:
	if l2 != 0 {
		g = e
		goto d
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if u&64 != 0 {
		goto q
	}
	j = 262
r:
	d = j
	goto c
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if o == 0 {
		goto b
	}
	goto h
j:
	J = *(*float64)(unsafe.Add(a, uint32(b)+8))
	*(*float64)(unsafe.Add(a, uint32(l3))) = J
	d = 5
	goto c
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l3))) = t
	d = 4
	goto c
a:
	return
q:
	j = 6
	goto r
l:
	C = Fn2930(m, l3, l1, l2, 1, 512)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto f
	}
	goto e
k:
	w = Fn8012(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	y = Fn8018(m, l3, b+28, l1+l2, b+24)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn8013(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if y == 0 {
		goto e
	}
	goto f
m:
	c = Fn9488(m, l2, 1, 24)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	k = c + 16
	if l2 != 0 {
		goto s
	}
t:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+k))) = uint8(F)
	h = c
	goto n
s:
	base.MemoryCopy(m, k, l1, l2)
	goto t
o:
	l = 6
	goto p
}
func Fn5599(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, t, u, v, i, w, x, j, y, z, c, d, e, A, k int32
	var B, C, D, E, f, l, g, h, F, n, G, H, I, o, J, K int32
	var p, L, N, q, O, r, P, Q int32
	_ = G
	s = m.G0
	b = s - 48
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	v = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	if u == 8 {
		goto d
	}
	i = 0
e:
	w = Fn9561(m, t, i, 9067766, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if y == 8 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 48
	return
d:
	i = l0 + 16
	goto e
a:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	d = Fn27955(m, l2)
	a = m.M
	e = Fn9485(m, d&-8+24)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	k = e + 16
	if d != 0 {
		goto j
	}
k:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(d+k))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	C = Fn11253(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < E {
		goto l
	}
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	r = O - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn11795(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
g:
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	c = *(*int32)(unsafe.Add(a, uint32(z-8)))
	if c != 0 {
		goto i
	}
	goto h
j:
	base.MemoryCopy(m, k, l2, d)
	goto k
l:
	f = 0
	l = f
	g = f
	h = f
m:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = 0
	G = Fn10029(m, F+g, b+8, b+32, n, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = *(*int32)(unsafe.Add(a, uint32(I+h)))
	J = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn9579(m, l1, o+16, J, b+32)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	p = l + 1
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if p < L {
		l = p
		g = g + 16
		h = h + 4
		goto m
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if N == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn5640(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var o, b, e, p, q, r, s, t, u, v, w, x, y, z, A, B int32
	var i, C, D, f, j, E, F, G, h, H, k, I, J, c, K, L int32
	var N, O, P, Q, g, d, l, R, n, S, T, U int32
	_ = s
	o = m.G0
	b = o - 16
	m.G0 = b
	e = Fn5983(m, l2, l3, l1, b+12, b+8)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if e == 0 {
		goto g
	}
	if l5 == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	if u == 0 {
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+4)))
	if v&64 == 0 {
		goto h
	}
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = l5
c:
	if l6 == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	if y == 0 {
		goto d
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+4)))
	if z&64 == 0 {
		goto j
	}
k:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = l6
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l7 != 0 {
		goto l
	}
	f = i
m:
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = l3
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = l2
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+68)) = uint8(base.B2i32(l4 != j))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_add(l2, l3), float64(1000)))
	E = Fn11410(m, 8501928, 26)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 1 {
		c = j
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = Fn5984(m, e, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = Fn5987(m, h)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if k == 0 {
		c = h
		goto e
	}
	Fn5922(m, l0, k)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	g = h
f:
	if g == 0 {
		goto b
	}
	d = g
n:
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l&64 != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	n = R - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto b
	}
	if l&128 != 0 {
		goto o
	}
	Fn9438(m, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5982(m, e, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
p:
	m.G0 = b + 16
	return
a:
	return
g:
	q = *(*int32)(unsafe.Add(a, _consts[56]))
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = Fn9980(m, q, r, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto p
h:
	w = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = w + 1
	goto i
j:
	A = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = A + 1
	goto k
l:
	Fn5543(m, i, l7)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = D
	goto m
e:
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5923(m, l0, e, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn5924(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if c == 0 {
		g = c
		goto f
	}
	if N != 0 {
		g = c
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[57])))
	Fn5988(m, c, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = c
	goto n
o:
	Fn27978(m, d)
	a = m.M
	goto b
}
func Fn5901(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, e, l, n, o, d, p, q, r, f, s, t, u, g, v int32
	var w, x, y, z, h, A, B, C, D, E, F, G, H, I, J, c int32
	var K, L, N, i, O, j, P, Q, R int32
	_ = D
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 44
	n = Fn9560(m, l, 8496025, b+16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto d
	}
	d = e - 83312
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(p)+120)))
	*(*uint16)(unsafe.Add(a, uint32(e-83304))) = uint16(base.B2i32(q != 1))
	r = *(*int32)(unsafe.Add(a, uint32(b)+44))
	f = Fn5837(m, d, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if f < 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	u = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	g = 0
	v = Fn5471(m, g, g, b+40, 9066847, 8580241, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+40))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(y)+120)))
	if z == 1 {
		goto f
	}
	h = 36
g:
	A = Fn5909(m, d, f, x, v, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A < 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H)+120)))
	if I != 1 {
		goto i
	}
	c = Fn9459(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4220
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(N)
	i = e - 17756
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if O == 0 {
		goto j
	}
	j = e - 17752
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(j))) = c
c:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9438(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	h = 43
	goto g
h:
	C = *(*int32)(unsafe.Add(a, _consts[56]))
	D = Fn9980(m, C, 8850971, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9438(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	Fn5929(m, l0, l1, d, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(e-17752))) = c
	goto c
}
func Fn6045(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, c, s, t, u, e, j, v, w, k, x, y, z, A, B, C int32
	var i, D, E, b, d, F, G, H, f, I, J, g, K, l, n, o int32
	var p, L, N, O, h, P, q int32
	r = m.G0
	c = r - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(u-16)))
	if e == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	Fn6009(m, c+8, y, z, A, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i != 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	h = O
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	P = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if P&64 != 0 {
		goto h
	}
	q = 262
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
c:
	m.G0 = c + 16
	return
e:
	Fn9523(m)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto c
	}
a:
	return
f:
	j = *(*int32)(unsafe.Add(a, _consts[53]))
	if j != 0 {
		goto j
	}
k:
	k = 0
	Fn11869(m, k, 8491073, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
j:
	v = *(*int32)(unsafe.Add(a, uint32(j)+16))
	w = *(*int32)(unsafe.Add(a, _consts[58]))
	if v == w {
		goto c
	}
	goto k
g:
	D = *(*int32)(unsafe.Add(a, uint32(i)+12))
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(i+D)+16)) = uint8(E)
	b = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(F) <= uint32(d) {
		goto l
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if G&64 != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H != 1 {
		goto d
	}
	f = Fn9490(m, b, 1, d, 24)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = J & -513
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	h = f
	goto b
l:
	h = b
	goto b
d:
	g = Fn9485(m, d&-8+24)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(d) < uint32(l) {
		goto m
	}
	n = l
n:
	o = n + 1
	if o != 0 {
		goto o
	}
p:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if L&64 == 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	h = g
	goto b
m:
	n = d
	goto n
o:
	p = 16
	base.MemoryCopy(m, g+p, b+p, o)
	goto p
q:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = N - 1
	goto r
h:
	q = 6
	goto i
}
func Fn6142(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, s, t, u, v, w, g, c, h, x, y, i, z, A, B int32
	var j, C, e, k, D, E, F, G, H, I, l, n, J, o, K, L int32
	var p, N, d, O, P, Q, R, S, T, f, U, V, q, W, X, Y int32
	_, _ = H, K
	r = m.G0
	b = r - 32
	m.G0 = b
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(s)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 27
	u = Fn9560(m, t, 9287642, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	if w == 1 {
		goto e
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(g-16)))
	if c == 0 {
		goto g
	}
	A = Fn11253(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	j = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if j != 0 {
		goto h
	}
i:
	J = *(*int32)(unsafe.Add(a, _consts[59]))
	if c != J {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g-24))))
	if o != 0 {
		goto j
	}
	K = Fn9569(m, b+8, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	p = b + 8
k:
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	d = Fn9816(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	R = Fn6143(m, d, c, P, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if T&4 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if U&64 != 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	q = V - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto d
	}
	Fn9438(m, f)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	Fn11569(m, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
c:
	if o != 0 {
		goto b
	}
	Fn11796(m, b+8)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 119
	goto f
g:
	h = *(*int32)(unsafe.Add(a, _consts[53]))
	if h != 0 {
		goto l
	}
m:
	i = 0
	Fn11869(m, i, 8491073, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
l:
	x = *(*int32)(unsafe.Add(a, uint32(h)+16))
	y = *(*int32)(unsafe.Add(a, _consts[58]))
	if x == y {
		goto b
	}
	goto m
h:
	C = *(*int32)(unsafe.Add(a, uint32(c)+60))
	e = C
	k = j * 24
n:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if D != 0 {
		goto o
	}
p:
	l = 24
	n = k - l
	if n != 0 {
		e = e + l
		k = n
		goto n
	}
	goto i
o:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(b)+28))
	H = Fn6143(m, E, c, F, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto p
j:
	p = g - 32
	goto k
}
func Fn6212(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, r, E, X, Y, F, Z, aa, G, ab, f, ac, g, s, b, ad int32
	var t, h, ae, H, af, u, v, I, J, K, i, L, j, N, ag, d int32
	var ah, k, ai, aj, ak, al, am, l, an, w, e, O, ao, c, ap, P int32
	var Q, aq, ar, x, y, as, R, z, S, n, o, at, T, au, av, U int32
	var A, V, B, p, aw, ax, C, ay, az, aA, q, aB, aC, aD, W int32
	_ = aq
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(D-16)))
	if r == 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aa != 1 {
		goto k
	}
	g = l0 + 48
	s = D - 12
	b = *(*int32)(unsafe.Add(a, uint32(s)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ad == 8 {
		goto l
	}
	C = b
m:
	if C == 0 {
		goto n
	}
	az = *(*int32)(unsafe.Add(a, uint32(C)+4))
	Fn9525(m, 3, 1, az+16, 0, g)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	return
f:
	return
j:
	E = *(*int32)(unsafe.Add(a, _consts[53]))
	if E != 0 {
		goto o
	}
p:
	F = 0
	Fn11869(m, F, 8491073, F)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return
o:
	X = *(*int32)(unsafe.Add(a, uint32(E)+16))
	Y = *(*int32)(unsafe.Add(a, _consts[58]))
	if X == Y {
		goto f
	}
	goto p
a:
	return
k:
	G = 1
	Fn9524(m, G, G)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	f = 0
	Fn9525(m, 1, f, f, f, f)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	return
q:
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	aD = *(*int32)(unsafe.Add(a, uint32(w+aC)+12))
	if aD&4 != 0 {
		goto r
	}
	W = 2
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = W
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
c:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	if aB&528 == 0 {
		goto q
	}
	goto b
t:
	if e == 0 {
		goto b
	}
	q = e
	goto c
l:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if b == 0 {
		d = t
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if h == b {
		d = t
		goto g
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if ae&1 != 0 {
		goto u
	}
	K = h
v:
	i = *(*int32)(unsafe.Add(a, uint32(K)+8))
	L = base.B2i32(i == b)
	if i == b {
		j = L
		goto d
	}
	if i != 0 {
		K = i
		goto v
	}
	j = L
d:
	N = j
w:
	if N == 0 {
		goto x
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	d = ag
g:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ah&-1073741824 == 1073741824 {
		goto y
	}
	w = d
z:
	e = *(*int32)(unsafe.Add(a, uint32(r)))
	O = *(*int32)(unsafe.Add(a, uint32(w)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if O == ao {
		goto t
	}
	c = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if e != 0 {
		goto A
	}
B:
	P = O + 88
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Q == 0 {
		goto C
	}
	x = Q
D:
	y = *(*int32)(unsafe.Add(a, uint32(P)+16))
	as = *(*int32)(unsafe.Add(a, uint32(P)+12))
	R = *(*int32)(unsafe.Add(a, uint32(y+(as|x)<<2)))
	if R == -1 {
		goto E
	}
	z = R + y
	S = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if S == c {
		B = z
		goto h
	}
	n = z
	o = S
F:
	at = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if at != x {
		goto e
	}
	if o == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)+12))
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if T != au {
		goto e
	}
	av = Fn27942(m, o+16, c+16, T)
	a = m.M
	if av == 0 {
		B = n
		goto h
	}
e:
	U = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if U == -1 {
		goto G
	}
	A = U + y
	V = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if V != c {
		n = A
		o = V
		goto F
	}
	B = A
h:
	p = B
i:
	if p == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	q = aw
	goto c
x:
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	C = ax
	goto m
u:
	H = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if H == 0 {
		goto H
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)+288))
	u = af
	v = H - 1
I:
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	J = base.B2i32(I == b)
	if I == b {
		j = J
		goto d
	}
	if v != 0 {
		u = u + 4
		v = v - 1
		goto I
	}
	j = J
	goto d
H:
	N = 0
	goto w
y:
	k = d
J:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(k)+15)))
	if ai&64 != 0 {
		goto K
	}
	l = k
L:
	an = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if an&-1073741824 == 1073741824 {
		k = l
		goto J
	}
	w = l
	goto z
K:
	aj = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ak = Fn11325(m, 25636660, aj)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	l = am
	goto L
A:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ap&4 != 0 {
		q = e
		goto c
	}
	goto B
C:
	aq = Fn11765(m, c)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = ar
	goto D
E:
	p = 0
	goto i
G:
	p = 0
	goto i
n:
	Fn9525(m, 9, 1, 0, 18, g)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	return
r:
	W = 3
	goto s
}
func Fn6388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, b, s, e, j, d, t, c, L, u, k, f, g, v, h, l int32
	var w, x, N, y, O, z, n, A, B, C, o, D, P, E, Q, p int32
	var q, F, R, S, G, T, U, r, H, I, V, W, J, X, Y, i int32
	K = m.G0
	b = K - 4096
	m.G0 = b
	s = -1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(e) <= uint32(d) {
		i = s
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if uint32(c+(e+d<<1)-4086) < 4294963199 {
		i = s
		goto a
	}
	if c != 0 {
		goto c
	}
d:
	L = 47
	*(*uint8)(unsafe.Add(a, uint32(c+b))) = uint8(L)
	u = c + 1
	k = l1 + 16
	if d <= 0 {
		p = c
		q = u
		goto b
	}
	if d == 1 {
		goto e
	}
	f = k
	g = c
	v = d & 2147483646
f:
	h = g + b
	l = 2
	w = 47
	*(*uint8)(unsafe.Add(a, uint32(h+l))) = uint8(w)
	x = 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(h+x))) = uint8(N)
	y = 4
	*(*uint8)(unsafe.Add(a, uint32(h+y))) = uint8(w)
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f+x))))
	*(*uint8)(unsafe.Add(a, uint32(h+3))) = uint8(O)
	z = f + l
	n = g + y
	A = v - l
	if A != 0 {
		f = z
		g = n
		v = A
		goto f
	}
	B = g + 5
	if d&1 == 0 {
		p = n
		q = B
		goto b
	}
	C = z
	o = n
	D = B
g:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(b+D))) = uint8(P)
	E = o + 2
	Q = 47
	*(*uint8)(unsafe.Add(a, uint32(b+E))) = uint8(Q)
	p = E
	q = o + 3
b:
	F = b + q
	R = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	*(*uint8)(unsafe.Add(a, uint32(F)+4)) = uint8(R)
	S = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(F))) = S
	G = p + b + 6
	if e != 0 {
		goto h
	}
i:
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(G+e))) = uint8(T)
	U = m.G0
	r = U - 48
	m.G0 = r
	H = Fn27732(m, b, r+44, 25709156, 25709160, 1)
	a = m.M
	I = -1
	if H == I {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, _consts[62]))
	W = Fn27727(m, H, V, 0)
	a = m.M
	J = W
k:
	m.G0 = r + 48
	if J != -1 {
		i = 0
		goto a
	}
	X = Fn6382(m, j, l1, l2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto l
	}
	i = X
a:
	m.G0 = b + 4096
	return i
c:
	base.MemoryCopy(m, b, t+16, c)
	goto d
e:
	C = k
	o = c
	D = u
	goto g
h:
	base.MemoryCopy(m, G, k, e)
	goto i
j:
	*(*int32)(unsafe.Add(a, _consts[32])) = 44
	J = I
	goto k
l:
	return 0
}
func Fn6409(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, y, b, z, A, B, C, D, n, f, o, p, g, E, q, h int32
	var r, i, s, F, G, H, t, I, J, c, K, L, N, j, u, O int32
	var v, k, P, l, Q, R, d, e, S, w, T int32
	x = 0
	y = m.G0
	b = y - 16
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(x)
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 15
	A = Fn9560(m, z, 8989366, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == -1 {
		goto b
	}
	C = Fn11253(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = n - 72
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o != 0 {
		goto c
	}
d:
	g = 0
	Fn11869(m, g, 8893834, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	q = g
e:
	h = *(*int32)(unsafe.Add(a, uint32(n-44)))
	if h != 0 {
		goto f
	}
	c = q
g:
	if c == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch K - 1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
b:
	m.G0 = b + 16
	return
a:
	return
c:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p != 0 {
		q = p
		goto e
	}
	goto d
f:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if r != 0 {
		goto j
	}
k:
	s = 0
	Fn11869(m, s, 8893834, s)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
l:
	if uint32(h) <= 3 {
		goto m
	}
	t = i
n:
	I = Fn6401(m, f, t, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	c = I
	goto g
j:
	i = *(*int32)(unsafe.Add(a, uint32(r)))
	if i != 0 {
		goto l
	}
	goto k
m:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[63]))))
	H = *(*int32)(unsafe.Add(a, uint32(i+G)))
	t = H
	goto n
i:
	j = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if j == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if v != 0 {
		goto o
	}
	k = 9355702
p:
	P = Fn27955(m, k)
	a = m.M
	l = Fn11294(m, O, k, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if R != 1 {
		goto b
	}
	d = Fn27955(m, u)
	a = m.M
	e = Fn9485(m, d&-8+24)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	w = e + 16
	if d != 0 {
		goto q
	}
r:
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(d+w))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	goto b
h:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	Fn6410(m, c, L, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
o:
	k = v
	goto p
q:
	base.MemoryCopy(m, w, u, d)
	goto r
}
func Fn6410(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, z, g, o, A, p, h, B, i, C, D, b, c, E, q, F int32
	var r, j, k, s, G, t, l, H, n, I, J, d, e, K, u, L int32
	var v, w, f, N, O, x, P int32
	y = m.G0
	m.G0 = y - 32
	z = m.G0
	if z < 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if g == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if p != 0 {
		goto g
	}
	h = 9355702
h:
	B = Fn27955(m, h)
	a = m.M
	i = Fn11294(m, A, h, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if D != 1 {
		goto b
	}
	b = Fn27955(m, o)
	a = m.M
	c = Fn9485(m, b&-8+24)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	q = c + 16
	if b != 0 {
		goto i
	}
j:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(b+q))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(i))) = c
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if r != 0 {
		goto k
	}
l:
	if l1 == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if w == 0 {
		goto c
	}
	f = w
m:
	N = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if N == 1 {
		goto n
	}
d:
	x = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if x != 0 {
		f = x
		goto m
	}
c:
	P = m.G0
	m.G0 = P + 32
	return
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	h = p
	goto h
a:
	return
i:
	base.MemoryCopy(m, q, o, b)
	goto j
k:
	j = r
o:
	k = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if k == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if t != 0 {
		goto p
	}
	l = 9355702
q:
	H = Fn27955(m, l)
	a = m.M
	n = Fn11294(m, G, l, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if J != 1 {
		goto e
	}
	d = Fn27955(m, s)
	a = m.M
	e = Fn9485(m, d&-8+24)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	u = e + 16
	if d != 0 {
		goto r
	}
s:
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(d+u))) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(n))) = e
e:
	v = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if v != 0 {
		j = v
		goto o
	}
	goto l
p:
	l = t
	goto q
r:
	base.MemoryCopy(m, u, s, d)
	goto s
n:
	Fn6410(m, f, 1, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn6519(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, b, H, I, J, K, L, N, O, P, Q, k, R, S, c, e int32
	var l, T, U, V, q, n, r, s, W, X, t, u, v, w, Y, d int32
	var h, Z, aa, x, ab, ac, y, ad, ae, af, z, ag, ah, ai, A, aj int32
	var B, C, ak, f, g, al, i, am, an, ao, o, p, D, ap, aq, E int32
	var F, j int32
	var ar int64
	G = m.G0
	b = G - 32
	m.G0 = b
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	I = Fn9560(m, H, 8514385, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == -1 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if N == 0 {
		goto f
	}
g:
	P = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if P != 101 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ar = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	S = m.G0
	c = S - 128
	m.G0 = c
	e = 0
i:
	l = e + k
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if T == 0 {
		n = e
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	if U == 0 {
		goto j
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l+2))))
	if V == 0 {
		goto k
	}
	q = e + 3
	if q != 102 {
		e = q
		goto i
	}
	j = -1
c:
	m.G0 = c + 128
	if j == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
d:
	m.G0 = b + 32
	return
a:
	return
e:
	K = *(*int32)(unsafe.Add(a, _consts[53]))
	Fn6476(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto d
f:
	Fn11863(m, 2, 8876846, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto g
h:
	Fn11863(m, 2, 8877056, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
b:
	r = -1
	if n != 101 {
		j = r
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c+4))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 0
	s = c + 16
	base.MemoryFill(m, s, int32(0), int32(102))
	W = Fn27495(m, c+4, R, base.I32_wrap_i64(ar), k, s)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	t = c + 4
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u != 0 {
		goto m
	}
n:
	*(*int64)(unsafe.Add(a, uint32(t))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 0
	if W == 0 {
		j = r
		goto c
	}
	v = 16
	w = 0
	Y = m.G0
	d = Y - v
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c + v
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(w)
	h = w
o:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = aa + h
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	y = ac + h
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	ae = Z | (ab ^ ad)
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(ae)
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	z = 1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(x+z))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(y+z))))
	ai = af | (ag ^ ah)
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(ai)
	A = h + 2
	if 102 != A {
		h = A
		goto o
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	B = 1
	C = 16
	ak = m.G0
	f = ak - C
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c + C
	g = 0
p:
	al = *(*int32)(unsafe.Add(a, uint32(f)+12))
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(al+g))) = uint8(i)
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*uint8)(unsafe.Add(a, uint32(am+g+1))) = uint8(i)
	an = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*uint8)(unsafe.Add(a, uint32(an+g+2))) = uint8(i)
	ao = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*uint8)(unsafe.Add(a, uint32(ao+g+3))) = uint8(i)
	o = g + 4
	if 100 != o {
		g = o
		goto p
	}
	p = o
	D = 2
q:
	ap = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(ap+p))) = uint8(aq)
	E = 1
	F = D - E
	if F != 0 {
		p = p + E
		D = F
		goto q
	}
	j = int32(uint32(aj-B)>>31) - B
	goto c
k:
	n = e + 2
	goto b
j:
	n = e + 1
	goto b
m:
	Fn27978(m, u)
	a = m.M
	goto n
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto d
}
func Fn6563(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b0, q, b1, b2, b3, b4, b5, b6, b7, b8, K, b9, T, U, ca, d int32
	var cb, ar, V, as, ag, cc, at, cd, au, W, av, ce, cf, aw, ax, ay int32
	var c, cg, az, aA, aB, X, s, aC, ah, aD, r, aE, ai, aF, Y, aG int32
	var aH, aI, aJ, aj, ak, aK, aL, aM, aN, aO, aP, aQ, aR, al, am, aS int32
	var aT, aU, ch int32
	var t, ci, cj, ck, cl, cm, cn, co, cp, u, h, cq, cr, o, an, aV int64
	var e, aW, b, v, cs, w, f, x, i, ct, p, cu, y, z, j, cv int64
	var cw, A, k, cx, Z, B, l, cy, cz, L, C, n, aX, aY, g, cA int64
	var cB, aZ, a0, a1, a2, a3, a4, cC, cD, N, a5, a6, a7, a8, D, cE int64
	var cF, a9, ba, bb, bc, E, bd, be, bf, bg, cG, cH, bh, bi, bj, bk int64
	var F, G, bl, bm, bn, bo, cI, cJ, cK, bp, bq, H, br, bs, bt, bu int64
	var bv, bw, I, cL, cM, cN, bx, by, bz, bA, cO, cP, bB, bC, bD, bE int64
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, ao, J, aa, cQ, O int64
	var bQ, cR, cS, bR, ap, cT, ab, cU, bS, bT, cV, P, bU, cW, cX, bV int64
	var bW, cY, Q, cZ, bX, c0, bY, c1, ac, c2, c3, R, c4, c5, c6, ad int64
	var c7, c8, ae, c9, da, S, db, dc, dd, af, de, df, bZ, aq, dg, dh int64
	var di, dj, dk, dl, dm, dn int64
	b0 = m.G0
	q = b0 - 16
	m.G0 = q
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = q + 8
	*(*int32)(unsafe.Add(a, uint32(q))) = q + 12
	b2 = Fn9560(m, b1, 8580241, q)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 == -1 {
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if b6 != 32 {
		goto d
	}
	K = Fn9463(m)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 137438953472
	*(*int64)(unsafe.Add(a, uint32(K))) = 94489280513
	T = K + 16
	U = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ca = m.G0
	d = ca - 128
	m.G0 = d
	t = 0
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = t
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = t
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = t
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = t
	cb = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(cb)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = t
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = t
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = t
	ci = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = ci
	cj = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = cj
	ck = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = ck
	cl = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(U)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(U)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(U)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(d))) = cp
	ar = 0
	V = ar
	as = ar
e:
	ag = d - -64 + V
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	at = d + V
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	au = cc - (as + cd)
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(au)
	W = 1
	av = ag + W
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(at+W))))
	aw = 8
	ax = ce - (cf + int32(uint32(au)>>(uint(aw)%32))&W)
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(ax)
	ay = V + 2
	if ay != 64 {
		V = ay
		as = int32(uint32(ax)>>(uint(aw)%32)) & W
		goto e
	}
	c = d - -64
	cg = *(*int32)(unsafe.Add(a, uint32(c+60)))
	az = 3
	u = base.I64_extend_i32_u(int32(uint32(cg) >> (uint(az) % 32)))
	h = -683901
	cq = int64(*(*uint16)(unsafe.Add(a, uint32(c+42))))
	aA = c + 44
	cr = int64(*(*uint8)(unsafe.Add(a, uint32(aA))))
	o = 16
	an = 2031616
	aV = u*h + (cq | cr<<(uint(o)%64)&an)
	e = -1048576
	aW = aV - e
	b = 21
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	X = 5
	s = 2097151
	v = aW>>(uint(b)%64) + base.I64_extend_i32_u(int32(uint32(aB)>>(uint(X)%32))&s)
	aC = c + 49
	cs = int64(*(*uint32)(unsafe.Add(a, uint32(aC))))
	w = 7
	f = 2097151
	x = int64(uint64(cs)>>(uint(w)%64)) & f
	i = -997805
	ah = c + 23
	aD = *(*int32)(unsafe.Add(a, uint32(ah)))
	r = 24
	aE = c + 27
	ct = int64(*(*uint8)(unsafe.Add(a, uint32(aE))))
	p = 8
	ai = c + 28
	cu = int64(*(*uint8)(unsafe.Add(a, uint32(ai))))
	y = 2
	aF = *(*int32)(unsafe.Add(a, uint32(c+52)))
	Y = 4
	z = base.I64_extend_i32_u(int32(uint32(aF)>>(uint(Y)%32)) & s)
	j = 654183
	cv = int64(*(*uint8)(unsafe.Add(a, uint32(c+48))))
	cw = int64(*(*uint8)(unsafe.Add(a, uint32(aC))))
	A = int64(uint64(base.I64_extend_i32_u(int32(uint32(aB)>>(uint(r)%32)))|cv<<(uint(p)%64)|cw<<(uint(o)%64))>>(uint(y)%64)) & f
	k = 136657
	aG = c + 57
	cx = int64(*(*uint32)(unsafe.Add(a, uint32(aG))))
	Z = 6
	B = int64(uint64(cx)>>(uint(Z)%64)) & f
	l = 666643
	cy = int64(*(*uint8)(unsafe.Add(a, uint32(c+56))))
	cz = int64(*(*uint8)(unsafe.Add(a, uint32(aG))))
	L = 1
	C = int64(uint64(base.I64_extend_i32_u(int32(uint32(aF)>>(uint(r)%32)))|cy<<(uint(p)%64)|cz<<(uint(o)%64))>>(uint(L)%64)) & f
	n = 470296
	aX = x*i + int64(uint64(base.I64_extend_i32_u(int32(uint32(aD)>>(uint(r)%32)))|ct<<(uint(p)%64)|cu<<(uint(o)%64))>>(uint(y)%64))&f + z*j + A*k + B*l + C*n
	aY = aX - e
	g = -2097152
	aH = c + 21
	cA = int64(*(*uint16)(unsafe.Add(a, uint32(aH))))
	cB = int64(*(*uint8)(unsafe.Add(a, uint32(ah))))
	aZ = x*n + (cA | cB<<(uint(o)%64)&an) + z*l + A*j
	a0 = aZ - e
	a1 = base.I64_extend_i32_u(int32(uint32(aD)>>(uint(X)%32))&s) + x*j + z*n + A*i + C*l + int64(uint64(a0)>>(uint(b)%64))
	a2 = a1 - e
	a3 = v*h + aX - aY&g + a2>>(uint(b)%64)
	a4 = a3 - e
	aI = c + 36
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	cC = int64(*(*uint8)(unsafe.Add(a, uint32(c+40))))
	cD = int64(*(*uint8)(unsafe.Add(a, uint32(c+41))))
	N = 3
	aj = 6
	a5 = base.I64_extend_i32_u(int32(uint32(aJ)>>(uint(aj)%32))&s) + u*i + B*k + C*h
	a6 = a5 - e
	a7 = u*k + int64(uint64(base.I64_extend_i32_u(int32(uint32(aJ)>>(uint(r)%32)))|cC<<(uint(p)%64)|cD<<(uint(o)%64))>>(uint(N)%64)) + B*h + a6>>(uint(b)%64)
	a8 = a7 - e
	D = aV - aW&g + a8>>(uint(b)%64)
	ak = c + 15
	aK = *(*int32)(unsafe.Add(a, uint32(ak)))
	aL = c + 19
	cE = int64(*(*uint8)(unsafe.Add(a, uint32(aL))))
	aM = c + 20
	cF = int64(*(*uint8)(unsafe.Add(a, uint32(aM))))
	a9 = base.I64_extend_i32_u(int32(uint32(aK)>>(uint(aj)%32))&s) + A*l
	ba = a9 - e
	bb = x*l + int64(uint64(base.I64_extend_i32_u(int32(uint32(aK)>>(uint(r)%32)))|cE<<(uint(p)%64)|cF<<(uint(o)%64))>>(uint(N)%64)) + A*n + int64(uint64(ba)>>(uint(b)%64))
	bc = bb - e
	E = a7 - a8&g
	bd = aZ - a0&17592183947264 + int64(uint64(bc)>>(uint(b)%64)) + v*i + D*k + E*h
	be = bd - e
	bf = a1 + v*k - a2&g + D*h + be>>(uint(b)%64)
	bg = bf - e
	aN = c + 31
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	cG = int64(*(*uint8)(unsafe.Add(a, uint32(c+35))))
	cH = int64(*(*uint8)(unsafe.Add(a, uint32(aI))))
	bh = base.I64_extend_i32_u(int32(uint32(aO)>>(uint(Y)%32))&s) + x*h + z*k + u*n + B*j + C*i
	bi = bh - e
	bj = z*h + int64(uint64(base.I64_extend_i32_u(int32(uint32(aO)>>(uint(r)%32)))|cG<<(uint(p)%64)|cH<<(uint(o)%64))>>(uint(L)%64))&f + u*j + B*i + C*k + bi>>(uint(b)%64)
	bk = bj - e
	F = a5 - a6&g + bk>>(uint(b)%64)
	G = bj - bk&g
	bl = a9 - ba&8796090925056 + v*n + D*j + E*i + F*k + G*h
	bm = bl - e
	bn = bb - bc&9223372036852678656 + v*j + D*i + E*k + F*h + bm>>(uint(b)%64)
	bo = bn - e
	aP = c + 10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = c + 14
	cI = int64(*(*uint8)(unsafe.Add(a, uint32(aR))))
	cJ = int64(*(*uint8)(unsafe.Add(a, uint32(ak))))
	cK = int64(*(*uint32)(unsafe.Add(a, uint32(ai))))
	bp = x*k + int64(uint64(cK)>>(uint(w)%64))&f + z*i + A*h + u*l + B*n + C*j + aY>>(uint(b)%64)
	bq = bp - e
	H = bh - bi&g + bq>>(uint(b)%64)
	br = base.I64_extend_i32_u(int32(uint32(aQ)>>(uint(Y)%32))&s) + D*l + E*n + F*j + G*i + H*k
	bs = br - e
	bt = v*l + int64(uint64(base.I64_extend_i32_u(int32(uint32(aQ)>>(uint(r)%32)))|cI<<(uint(p)%64)|cJ<<(uint(o)%64))>>(uint(L)%64))&f + D*n + E*j + F*i + G*k + H*h + bs>>(uint(b)%64)
	bu = bt - e
	bv = bp - bq&g + a4>>(uint(b)%64)
	bw = bv - e
	I = bw >> (uint(b) % 64)
	al = c + 7
	cL = int64(*(*uint32)(unsafe.Add(a, uint32(al))))
	am = c + 2
	aS = *(*int32)(unsafe.Add(a, uint32(am)))
	aT = c + aj
	cM = int64(*(*uint8)(unsafe.Add(a, uint32(aT))))
	cN = int64(*(*uint8)(unsafe.Add(a, uint32(al))))
	bx = F*l + int64(uint64(base.I64_extend_i32_u(int32(uint32(aS)>>(uint(r)%32)))|cM<<(uint(p)%64)|cN<<(uint(o)%64))>>(uint(y)%64))&f + G*n + H*j
	by = bx - e
	bz = E*l + int64(uint64(cL)>>(uint(w)%64))&f + F*n + G*j + H*i + by>>(uint(b)%64)
	bA = bz - e
	cO = int64(*(*uint16)(unsafe.Add(a, uint32(c))))
	cP = int64(*(*uint8)(unsafe.Add(a, uint32(am))))
	bB = H*l + (cO | cP<<(uint(o)%64)&an)
	bC = bB - e
	bD = base.I64_extend_i32_u(int32(uint32(aS)>>(uint(X)%32))&s) + G*l + H*n + bC>>(uint(b)%64)
	bE = bD - e
	bF = bB - bC&g + I*l
	bG = I*n + bD - bE&g + bF>>(uint(b)%64)
	bH = I*j + bx - by&g + bE>>(uint(b)%64) + bG>>(uint(b)%64)
	bI = bz + I*i - bA&g + bH>>(uint(b)%64)
	bJ = I*k + br - bs&g + bA>>(uint(b)%64) + bI>>(uint(b)%64)
	bK = bt + I*h - bu&g + bJ>>(uint(b)%64)
	bL = bl - bm&g + bu>>(uint(b)%64) + bK>>(uint(b)%64)
	bM = bn - bo&g + bL>>(uint(b)%64)
	bN = bd - be&g + bo>>(uint(b)%64) + bM>>(uint(b)%64)
	bO = bf - bg&g + bN>>(uint(b)%64)
	bP = a3 - a4&g + bg>>(uint(b)%64) + bO>>(uint(b)%64)
	ao = bP>>(uint(b)%64) + (bv - bw&g)
	J = ao >> (uint(b) % 64)
	aa = J*l + bF&f
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aa)
	aU = 1
	cQ = int64(uint64(aa) >> (uint(p) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+aU))) = uint8(cQ)
	O = J*n + bG&f + aa>>(uint(b)%64)
	bQ = 11
	cR = int64(uint64(O) >> (uint(bQ) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+Y))) = uint8(cR)
	cS = int64(uint64(O) >> (uint(N) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+az))) = uint8(cS)
	bR = 31
	ap = 5
	cT = int64(uint64(aa)>>(uint(o)%64))&bR | O<<(uint(ap)%64)
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(cT)
	ab = J*j + bH&f + O>>(uint(b)%64)
	cU = int64(uint64(ab) >> (uint(Z) % 64))
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(cU)
	bS = 1572864
	bT = 19
	cV = ab<<(uint(y)%64) | int64(uint64(O&bS)>>(uint(bT)%64))
	*(*uint8)(unsafe.Add(a, uint32(c+X))) = uint8(cV)
	P = J*i + bI&f + ab>>(uint(b)%64)
	bU = 9
	cW = int64(uint64(P) >> (uint(bU) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+9))) = uint8(cW)
	cX = int64(uint64(P) >> (uint(L) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+8))) = uint8(cX)
	bV = 2080768
	bW = 14
	cY = P<<(uint(w)%64) | int64(uint64(ab&bV)>>(uint(bW)%64))
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(cY)
	Q = J*k + bJ&f + P>>(uint(b)%64)
	cZ = int64(uint64(Q) >> 12)
	*(*uint8)(unsafe.Add(a, uint32(c+12))) = uint8(cZ)
	bX = 4
	c0 = int64(uint64(Q) >> (uint(bX) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+11))) = uint8(c0)
	bY = 17
	c1 = Q<<(uint(bX)%64) | int64(uint64(P&1966080)>>(uint(bY)%64))
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(c1)
	ac = J*h + bK&f + Q>>(uint(b)%64)
	c2 = int64(uint64(ac) >> (uint(w) % 64))
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(c2)
	c3 = ac<<(uint(L)%64) | int64(uint64(Q&1048576)>>20)
	*(*uint8)(unsafe.Add(a, uint32(c+13))) = uint8(c3)
	R = bL&f + ac>>(uint(b)%64)
	c4 = int64(uint64(R) >> 10)
	*(*uint8)(unsafe.Add(a, uint32(c+17))) = uint8(c4)
	c5 = int64(uint64(R) >> (uint(y) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+16))) = uint8(c5)
	c6 = R<<(uint(Z)%64) | int64(uint64(ac&2064384)>>15)
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(c6)
	ad = bM&f + R>>(uint(b)%64)
	c7 = int64(uint64(ad) >> 13)
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(c7)
	c8 = int64(uint64(ad) >> (uint(ap) % 64))
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(c8)
	ae = bN&f + ad>>(uint(b)%64)
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(ae)
	c9 = ad<<(uint(N)%64) | int64(uint64(R&1835008)>>18)
	*(*uint8)(unsafe.Add(a, uint32(c+18))) = uint8(c9)
	da = int64(uint64(ae) >> (uint(p) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+22))) = uint8(da)
	S = bO&f + ae>>(uint(b)%64)
	db = int64(uint64(S) >> (uint(bQ) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+25))) = uint8(db)
	dc = int64(uint64(S) >> (uint(N) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+r))) = uint8(dc)
	dd = int64(uint64(ae)>>(uint(o)%64))&bR | S<<(uint(ap)%64)
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(dd)
	af = bP&f + S>>(uint(b)%64)
	de = int64(uint64(af) >> (uint(Z) % 64))
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(de)
	df = af<<(uint(y)%64) | int64(uint64(S&bS)>>(uint(bT)%64))
	*(*uint8)(unsafe.Add(a, uint32(c+26))) = uint8(df)
	bZ = af >> (uint(b) % 64)
	aq = bZ + ao&f
	dg = int64(uint64(aq) >> (uint(bY) % 64))
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(dg)
	dh = int64(uint64(aq) >> (uint(bU) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+30))) = uint8(dh)
	di = aq<<(uint(w)%64) | int64(uint64(af&bV)>>(uint(bW)%64))
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(di)
	dj = base.I64_extend_i32_u(int32(uint32(base.I32_wrap_i64(bZ)+base.I32_wrap_i64(ao)) >> (uint(aU) % 32)))
	*(*uint8)(unsafe.Add(a, uint32(c+29))) = uint8(dj)
	dk = *(*int64)(unsafe.Add(a, uint32(d)+88))
	*(*int64)(unsafe.Add(a, uint32(T)+24)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(d)+80))
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(T))) = dn
	m.G0 = d + 128
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	ch = 0
	*(*uint8)(unsafe.Add(a, uint32(K)+48)) = uint8(ch)
b:
	m.G0 = q + 16
	return
a:
	return
c:
	b4 = *(*int32)(unsafe.Add(a, _consts[53]))
	Fn6476(m, b4)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto b
d:
	b7 = *(*int32)(unsafe.Add(a, _consts[68]))
	Fn9536(m, b7, 1, 8748625, 0)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6566(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b0, q, b1, b2, b3, b4, b5, b6, b7, b8, K, b9, T, U, ca, d int32
	var ar, V, as, ag, cb, at, cc, au, W, av, cd, ce, aw, ax, ay, c int32
	var cf, az, aA, aB, X, s, aC, ah, aD, r, aE, ai, aF, Y, aG, aH int32
	var aI, aJ, aj, ak, aK, aL, aM, aN, aO, aP, aQ, aR, al, am, aS, aT int32
	var aU, cg int32
	var t, ch, ci, cj, ck, cl, cm, cn, co, u, h, cp, cq, o, an, aV int64
	var e, aW, b, v, cr, w, f, x, i, cs, p, ct, y, z, j, cu int64
	var cv, A, k, cw, Z, B, l, cx, cy, L, C, n, aX, aY, g, cz int64
	var cA, aZ, a0, a1, a2, a3, a4, cB, cC, N, a5, a6, a7, a8, D, cD int64
	var cE, a9, ba, bb, bc, E, bd, be, bf, bg, cF, cG, bh, bi, bj, bk int64
	var F, G, bl, bm, bn, bo, cH, cI, cJ, bp, bq, H, br, bs, bt, bu int64
	var bv, bw, I, cK, cL, cM, bx, by, bz, bA, cN, cO, bB, bC, bD, bE int64
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, ao, J, aa, cP, O int64
	var bQ, cQ, cR, bR, ap, cS, ab, cT, bS, bT, cU, P, bU, cV, cW, bV int64
	var bW, cX, Q, cY, bX, cZ, bY, c0, ac, c1, c2, R, c3, c4, c5, ad int64
	var c6, c7, ae, c8, c9, S, da, db, dc, af, dd, de, bZ, aq, df, dg int64
	var dh, di, dj, dk, dl, dm int64
	b0 = m.G0
	q = b0 - 16
	m.G0 = q
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = q + 8
	*(*int32)(unsafe.Add(a, uint32(q))) = q + 12
	b2 = Fn9560(m, b1, 8580241, q)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 == -1 {
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if b6 != 32 {
		goto d
	}
	K = Fn9463(m)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 137438953472
	*(*int64)(unsafe.Add(a, uint32(K))) = 94489280513
	T = K + 16
	U = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ca = m.G0
	d = ca - 128
	m.G0 = d
	t = 0
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = t
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = t
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = t
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = t
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = t
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = t
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = t
	ch = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = ch
	ci = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = ci
	cj = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = cj
	ck = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(d))) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(U)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(U)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(U)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = co
	ar = 0
	V = ar
	as = ar
e:
	ag = d - -64 + V
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	at = d + V
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	au = cb - (as + cc)
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(au)
	W = 1
	av = ag + W
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(at+W))))
	aw = 8
	ax = cd - (ce + int32(uint32(au)>>(uint(aw)%32))&W)
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(ax)
	ay = V + 2
	if ay != 64 {
		V = ay
		as = int32(uint32(ax)>>(uint(aw)%32)) & W
		goto e
	}
	c = d - -64
	cf = *(*int32)(unsafe.Add(a, uint32(c+60)))
	az = 3
	u = base.I64_extend_i32_u(int32(uint32(cf) >> (uint(az) % 32)))
	h = -683901
	cp = int64(*(*uint16)(unsafe.Add(a, uint32(c+42))))
	aA = c + 44
	cq = int64(*(*uint8)(unsafe.Add(a, uint32(aA))))
	o = 16
	an = 2031616
	aV = u*h + (cp | cq<<(uint(o)%64)&an)
	e = -1048576
	aW = aV - e
	b = 21
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	X = 5
	s = 2097151
	v = aW>>(uint(b)%64) + base.I64_extend_i32_u(int32(uint32(aB)>>(uint(X)%32))&s)
	aC = c + 49
	cr = int64(*(*uint32)(unsafe.Add(a, uint32(aC))))
	w = 7
	f = 2097151
	x = int64(uint64(cr)>>(uint(w)%64)) & f
	i = -997805
	ah = c + 23
	aD = *(*int32)(unsafe.Add(a, uint32(ah)))
	r = 24
	aE = c + 27
	cs = int64(*(*uint8)(unsafe.Add(a, uint32(aE))))
	p = 8
	ai = c + 28
	ct = int64(*(*uint8)(unsafe.Add(a, uint32(ai))))
	y = 2
	aF = *(*int32)(unsafe.Add(a, uint32(c+52)))
	Y = 4
	z = base.I64_extend_i32_u(int32(uint32(aF)>>(uint(Y)%32)) & s)
	j = 654183
	cu = int64(*(*uint8)(unsafe.Add(a, uint32(c+48))))
	cv = int64(*(*uint8)(unsafe.Add(a, uint32(aC))))
	A = int64(uint64(base.I64_extend_i32_u(int32(uint32(aB)>>(uint(r)%32)))|cu<<(uint(p)%64)|cv<<(uint(o)%64))>>(uint(y)%64)) & f
	k = 136657
	aG = c + 57
	cw = int64(*(*uint32)(unsafe.Add(a, uint32(aG))))
	Z = 6
	B = int64(uint64(cw)>>(uint(Z)%64)) & f
	l = 666643
	cx = int64(*(*uint8)(unsafe.Add(a, uint32(c+56))))
	cy = int64(*(*uint8)(unsafe.Add(a, uint32(aG))))
	L = 1
	C = int64(uint64(base.I64_extend_i32_u(int32(uint32(aF)>>(uint(r)%32)))|cx<<(uint(p)%64)|cy<<(uint(o)%64))>>(uint(L)%64)) & f
	n = 470296
	aX = x*i + int64(uint64(base.I64_extend_i32_u(int32(uint32(aD)>>(uint(r)%32)))|cs<<(uint(p)%64)|ct<<(uint(o)%64))>>(uint(y)%64))&f + z*j + A*k + B*l + C*n
	aY = aX - e
	g = -2097152
	aH = c + 21
	cz = int64(*(*uint16)(unsafe.Add(a, uint32(aH))))
	cA = int64(*(*uint8)(unsafe.Add(a, uint32(ah))))
	aZ = x*n + (cz | cA<<(uint(o)%64)&an) + z*l + A*j
	a0 = aZ - e
	a1 = base.I64_extend_i32_u(int32(uint32(aD)>>(uint(X)%32))&s) + x*j + z*n + A*i + C*l + int64(uint64(a0)>>(uint(b)%64))
	a2 = a1 - e
	a3 = v*h + aX - aY&g + a2>>(uint(b)%64)
	a4 = a3 - e
	aI = c + 36
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	cB = int64(*(*uint8)(unsafe.Add(a, uint32(c+40))))
	cC = int64(*(*uint8)(unsafe.Add(a, uint32(c+41))))
	N = 3
	aj = 6
	a5 = base.I64_extend_i32_u(int32(uint32(aJ)>>(uint(aj)%32))&s) + u*i + B*k + C*h
	a6 = a5 - e
	a7 = u*k + int64(uint64(base.I64_extend_i32_u(int32(uint32(aJ)>>(uint(r)%32)))|cB<<(uint(p)%64)|cC<<(uint(o)%64))>>(uint(N)%64)) + B*h + a6>>(uint(b)%64)
	a8 = a7 - e
	D = aV - aW&g + a8>>(uint(b)%64)
	ak = c + 15
	aK = *(*int32)(unsafe.Add(a, uint32(ak)))
	aL = c + 19
	cD = int64(*(*uint8)(unsafe.Add(a, uint32(aL))))
	aM = c + 20
	cE = int64(*(*uint8)(unsafe.Add(a, uint32(aM))))
	a9 = base.I64_extend_i32_u(int32(uint32(aK)>>(uint(aj)%32))&s) + A*l
	ba = a9 - e
	bb = x*l + int64(uint64(base.I64_extend_i32_u(int32(uint32(aK)>>(uint(r)%32)))|cD<<(uint(p)%64)|cE<<(uint(o)%64))>>(uint(N)%64)) + A*n + int64(uint64(ba)>>(uint(b)%64))
	bc = bb - e
	E = a7 - a8&g
	bd = aZ - a0&17592183947264 + int64(uint64(bc)>>(uint(b)%64)) + v*i + D*k + E*h
	be = bd - e
	bf = a1 + v*k - a2&g + D*h + be>>(uint(b)%64)
	bg = bf - e
	aN = c + 31
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	cF = int64(*(*uint8)(unsafe.Add(a, uint32(c+35))))
	cG = int64(*(*uint8)(unsafe.Add(a, uint32(aI))))
	bh = base.I64_extend_i32_u(int32(uint32(aO)>>(uint(Y)%32))&s) + x*h + z*k + u*n + B*j + C*i
	bi = bh - e
	bj = z*h + int64(uint64(base.I64_extend_i32_u(int32(uint32(aO)>>(uint(r)%32)))|cF<<(uint(p)%64)|cG<<(uint(o)%64))>>(uint(L)%64))&f + u*j + B*i + C*k + bi>>(uint(b)%64)
	bk = bj - e
	F = a5 - a6&g + bk>>(uint(b)%64)
	G = bj - bk&g
	bl = a9 - ba&8796090925056 + v*n + D*j + E*i + F*k + G*h
	bm = bl - e
	bn = bb - bc&9223372036852678656 + v*j + D*i + E*k + F*h + bm>>(uint(b)%64)
	bo = bn - e
	aP = c + 10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = c + 14
	cH = int64(*(*uint8)(unsafe.Add(a, uint32(aR))))
	cI = int64(*(*uint8)(unsafe.Add(a, uint32(ak))))
	cJ = int64(*(*uint32)(unsafe.Add(a, uint32(ai))))
	bp = x*k + int64(uint64(cJ)>>(uint(w)%64))&f + z*i + A*h + u*l + B*n + C*j + aY>>(uint(b)%64)
	bq = bp - e
	H = bh - bi&g + bq>>(uint(b)%64)
	br = base.I64_extend_i32_u(int32(uint32(aQ)>>(uint(Y)%32))&s) + D*l + E*n + F*j + G*i + H*k
	bs = br - e
	bt = v*l + int64(uint64(base.I64_extend_i32_u(int32(uint32(aQ)>>(uint(r)%32)))|cH<<(uint(p)%64)|cI<<(uint(o)%64))>>(uint(L)%64))&f + D*n + E*j + F*i + G*k + H*h + bs>>(uint(b)%64)
	bu = bt - e
	bv = bp - bq&g + a4>>(uint(b)%64)
	bw = bv - e
	I = bw >> (uint(b) % 64)
	al = c + 7
	cK = int64(*(*uint32)(unsafe.Add(a, uint32(al))))
	am = c + 2
	aS = *(*int32)(unsafe.Add(a, uint32(am)))
	aT = c + aj
	cL = int64(*(*uint8)(unsafe.Add(a, uint32(aT))))
	cM = int64(*(*uint8)(unsafe.Add(a, uint32(al))))
	bx = F*l + int64(uint64(base.I64_extend_i32_u(int32(uint32(aS)>>(uint(r)%32)))|cL<<(uint(p)%64)|cM<<(uint(o)%64))>>(uint(y)%64))&f + G*n + H*j
	by = bx - e
	bz = E*l + int64(uint64(cK)>>(uint(w)%64))&f + F*n + G*j + H*i + by>>(uint(b)%64)
	bA = bz - e
	cN = int64(*(*uint16)(unsafe.Add(a, uint32(c))))
	cO = int64(*(*uint8)(unsafe.Add(a, uint32(am))))
	bB = H*l + (cN | cO<<(uint(o)%64)&an)
	bC = bB - e
	bD = base.I64_extend_i32_u(int32(uint32(aS)>>(uint(X)%32))&s) + G*l + H*n + bC>>(uint(b)%64)
	bE = bD - e
	bF = bB - bC&g + I*l
	bG = I*n + bD - bE&g + bF>>(uint(b)%64)
	bH = I*j + bx - by&g + bE>>(uint(b)%64) + bG>>(uint(b)%64)
	bI = bz + I*i - bA&g + bH>>(uint(b)%64)
	bJ = I*k + br - bs&g + bA>>(uint(b)%64) + bI>>(uint(b)%64)
	bK = bt + I*h - bu&g + bJ>>(uint(b)%64)
	bL = bl - bm&g + bu>>(uint(b)%64) + bK>>(uint(b)%64)
	bM = bn - bo&g + bL>>(uint(b)%64)
	bN = bd - be&g + bo>>(uint(b)%64) + bM>>(uint(b)%64)
	bO = bf - bg&g + bN>>(uint(b)%64)
	bP = a3 - a4&g + bg>>(uint(b)%64) + bO>>(uint(b)%64)
	ao = bP>>(uint(b)%64) + (bv - bw&g)
	J = ao >> (uint(b) % 64)
	aa = J*l + bF&f
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aa)
	aU = 1
	cP = int64(uint64(aa) >> (uint(p) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+aU))) = uint8(cP)
	O = J*n + bG&f + aa>>(uint(b)%64)
	bQ = 11
	cQ = int64(uint64(O) >> (uint(bQ) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+Y))) = uint8(cQ)
	cR = int64(uint64(O) >> (uint(N) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+az))) = uint8(cR)
	bR = 31
	ap = 5
	cS = int64(uint64(aa)>>(uint(o)%64))&bR | O<<(uint(ap)%64)
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(cS)
	ab = J*j + bH&f + O>>(uint(b)%64)
	cT = int64(uint64(ab) >> (uint(Z) % 64))
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(cT)
	bS = 1572864
	bT = 19
	cU = ab<<(uint(y)%64) | int64(uint64(O&bS)>>(uint(bT)%64))
	*(*uint8)(unsafe.Add(a, uint32(c+X))) = uint8(cU)
	P = J*i + bI&f + ab>>(uint(b)%64)
	bU = 9
	cV = int64(uint64(P) >> (uint(bU) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+9))) = uint8(cV)
	cW = int64(uint64(P) >> (uint(L) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+8))) = uint8(cW)
	bV = 2080768
	bW = 14
	cX = P<<(uint(w)%64) | int64(uint64(ab&bV)>>(uint(bW)%64))
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(cX)
	Q = J*k + bJ&f + P>>(uint(b)%64)
	cY = int64(uint64(Q) >> 12)
	*(*uint8)(unsafe.Add(a, uint32(c+12))) = uint8(cY)
	bX = 4
	cZ = int64(uint64(Q) >> (uint(bX) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+11))) = uint8(cZ)
	bY = 17
	c0 = Q<<(uint(bX)%64) | int64(uint64(P&1966080)>>(uint(bY)%64))
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(c0)
	ac = J*h + bK&f + Q>>(uint(b)%64)
	c1 = int64(uint64(ac) >> (uint(w) % 64))
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(c1)
	c2 = ac<<(uint(L)%64) | int64(uint64(Q&1048576)>>20)
	*(*uint8)(unsafe.Add(a, uint32(c+13))) = uint8(c2)
	R = bL&f + ac>>(uint(b)%64)
	c3 = int64(uint64(R) >> 10)
	*(*uint8)(unsafe.Add(a, uint32(c+17))) = uint8(c3)
	c4 = int64(uint64(R) >> (uint(y) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+16))) = uint8(c4)
	c5 = R<<(uint(Z)%64) | int64(uint64(ac&2064384)>>15)
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(c5)
	ad = bM&f + R>>(uint(b)%64)
	c6 = int64(uint64(ad) >> 13)
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(c6)
	c7 = int64(uint64(ad) >> (uint(ap) % 64))
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(c7)
	ae = bN&f + ad>>(uint(b)%64)
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(ae)
	c8 = ad<<(uint(N)%64) | int64(uint64(R&1835008)>>18)
	*(*uint8)(unsafe.Add(a, uint32(c+18))) = uint8(c8)
	c9 = int64(uint64(ae) >> (uint(p) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+22))) = uint8(c9)
	S = bO&f + ae>>(uint(b)%64)
	da = int64(uint64(S) >> (uint(bQ) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+25))) = uint8(da)
	db = int64(uint64(S) >> (uint(N) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+r))) = uint8(db)
	dc = int64(uint64(ae)>>(uint(o)%64))&bR | S<<(uint(ap)%64)
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(dc)
	af = bP&f + S>>(uint(b)%64)
	dd = int64(uint64(af) >> (uint(Z) % 64))
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(dd)
	de = af<<(uint(y)%64) | int64(uint64(S&bS)>>(uint(bT)%64))
	*(*uint8)(unsafe.Add(a, uint32(c+26))) = uint8(de)
	bZ = af >> (uint(b) % 64)
	aq = bZ + ao&f
	df = int64(uint64(aq) >> (uint(bY) % 64))
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(df)
	dg = int64(uint64(aq) >> (uint(bU) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+30))) = uint8(dg)
	dh = aq<<(uint(w)%64) | int64(uint64(af&bV)>>(uint(bW)%64))
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(dh)
	di = base.I64_extend_i32_u(int32(uint32(base.I32_wrap_i64(bZ)+base.I32_wrap_i64(ao)) >> (uint(aU) % 32)))
	*(*uint8)(unsafe.Add(a, uint32(c+29))) = uint8(di)
	dj = *(*int64)(unsafe.Add(a, uint32(d)+88))
	*(*int64)(unsafe.Add(a, uint32(T)+24)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(d)+80))
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(T))) = dm
	m.G0 = d + 128
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	cg = 0
	*(*uint8)(unsafe.Add(a, uint32(K)+48)) = uint8(cg)
b:
	m.G0 = q + 16
	return
a:
	return
c:
	b4 = *(*int32)(unsafe.Add(a, _consts[53]))
	Fn6476(m, b4)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto b
d:
	b7 = *(*int32)(unsafe.Add(a, _consts[68]))
	Fn9536(m, b7, 1, 8748625, 0)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6699(m *base.Module, l0 int32) int32 {
	a := m.M
	var ae, e, q, r, af, ag, c, s, H, ah, ai, I, aj, J, k, l int32
	var g, ak, K, al, z, A, am, L, an, B, C, ao, N, t, O, h int32
	var n, ap, aq, b, ar, as, at, au, P, av, aw, Q, R, ax, ay, S int32
	var o, i, az, T, aA, D, E, aB, U, aC, F, G, aD, V, u, aE int32
	var W, X, aF, aG, v, w, aH, Y, aI, Z, aa, aJ, aK, p, x, ab int32
	var aL, y, aM, ac, aN, aO, aP, aQ, d, aR, aS, aT, aU, aV, ad, aW int32
	var j, aX, aY, aZ, f int32
	var a0 int64
	_ = ax
	ae = m.G0
	e = ae - 16
	m.G0 = e
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = q - 56
	af = Fn6635(m, r)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(af)))
	s = q - 36
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if H == -1 {
		goto k
	}
	I = H
l:
	aj = *(*int32)(unsafe.Add(a, _consts[69]))
	J = 4
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g = *(*int32)(unsafe.Add(a, uint32(aj+I*12+J)))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = ak & J
	if K != 0 {
		goto m
	}
	if uint32(l) <= uint32(g) {
		h = k
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+16))
	B = g
	C = an + g*24 + 8
n:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ao != 0 {
		t = B
		goto g
	}
	N = B + 1
	if l != N {
		B = N
		C = C + 24
		goto n
	}
	h = k
e:
	n = h
o:
	if n == 0 {
		goto p
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if ap != 12 {
		b = n
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	b = aq
h:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ar != 1 {
		f = b
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if as == 10 {
		f = b
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(q-48))))
	if at != 8 {
		f = b
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(q-29))))
	if au&3 != 0 {
		f = b
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	if P == -1 {
		goto q
	}
	Q = P
r:
	R = 12
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[69]))
	S = 4
	o = *(*int32)(unsafe.Add(a, uint32(c)+20))
	i = *(*int32)(unsafe.Add(a, uint32(ay+Q*R+S)))
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = az & S
	if T != 0 {
		goto s
	}
	if uint32(o) <= uint32(i) {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = i
	G = aC + i*24 + 8
t:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aD != 0 {
		u = F
		goto i
	}
	V = F + 1
	if o != V {
		F = V
		G = G + 24
		goto t
	}
c:
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	v = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aH = m.G0
	Y = aH - 16
	m.G0 = Y
	aI = *(*int32)(unsafe.Add(a, uint32(v)+112))
	if aI != 0 {
		goto u
	}
v:
	aa = 0
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if aJ != 0 {
		d = aa
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if aK == 0 {
		d = aa
		goto d
	}
	d = -1
d:
	m.G0 = Y + 16
	if d == 0 {
		f = b
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if aR&33554431 == 0 {
		f = b
		goto a
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aS&128 != 0 {
		goto w
	}
	j = Fn9460(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(j))) = 111669149697
	a0 = *(*int64)(unsafe.Add(a, uint32(b)))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aY
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	Fn10103(m, j+24, d)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	f = b
a:
	m.G0 = e + 16
	return f
b:
	return 0
k:
	Fn6646(m, c, r)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	I = ai
	goto l
g:
	if uint32(l) <= uint32(t) {
		h = k
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if K != 0 {
		goto x
	}
	h = O + t*24
	goto e
m:
	if uint32(l) <= uint32(g) {
		h = k
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+16))
	z = g
	A = al + g<<4 + 8
y:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if am != 0 {
		t = z
		goto g
	}
	L = z + 1
	if l != L {
		z = L
		A = A + 16
		goto y
	}
	h = k
	goto e
x:
	n = O + t<<4
	goto o
p:
	b = 0
	goto h
q:
	Fn6646(m, c, r)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	Q = aw
	goto r
i:
	if uint32(o) <= uint32(u) {
		goto c
	}
	if T != 0 {
		goto z
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	W = aE + u*24
	X = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if X != 0 {
		goto A
	}
	aF = *(*int32)(unsafe.Add(a, uint32(W)+16))
	*(*int32)(unsafe.Add(a, 0)) = aF
B:
	goto c
s:
	if uint32(o) <= uint32(i) {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = i
	E = aA + i<<4 + 8
C:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aB != 0 {
		u = D
		goto i
	}
	U = D + 1
	if o != U {
		D = U
		E = E + 16
		goto C
	}
	goto c
z:
	*(*int32)(unsafe.Add(a, 0)) = u
	goto B
A:
	*(*int32)(unsafe.Add(a, uint32(e+R))) = X
	goto c
D:
	p = *(*int32)(unsafe.Add(a, uint32(Z)))
	x = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if x&14 == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, _consts[70]))
	if ab == 0 {
		goto E
	}
	y = ab
F:
	aM = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if aM == y {
		goto f
	}
	if x&8 != 0 {
		goto G
	}
H:
	if x&4 != 0 {
		goto I
	}
	aO = *(*int32)(unsafe.Add(a, uint32(p)+32))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	aQ = Fn11543(m, aP, y)
	a = m.M
	if aQ == 0 {
		goto j
	}
f:
	d = p
	goto d
u:
	Z = Fn11323(m, v+88, w)
	a = m.M
	if Z != 0 {
		goto D
	}
	goto v
j:
	d = -1
	goto d
E:
	aL = Fn10026(m)
	a = m.M
	y = aL
	goto F
G:
	ac = Fn11542(m, y, v, w)
	a = m.M
	if ac != 0 {
		goto J
	}
	if x&1 != 0 {
		goto f
	}
	goto H
J:
	d = ac
	goto d
I:
	aN = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if aN != v {
		d = 0
		goto d
	}
	goto j
w:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aV
	ad = 0
	Fn11869(m, ad, 9031167, e)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	f = ad
	goto a
}
func Fn6794(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, I, b, n, o, p, J, d, K, L, q, r, N, e, f, g int32
	var h, s, t, O, u, P, Q, v, w, x, y, z, A, B, R, C int32
	var i, j, D, k, E, F, l, G, S, H, T int32
	c = 0
	I = m.G0
	b = I - 16
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(o-3) <= 4294967293 {
		goto i
	}
	d = l0 + 48
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if K == 6 {
		goto j
	}
	q = 1
	r = Fn9542(m, d, q)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if r != 0 {
		e = r
		goto d
	}
	v = d
	w = q
	x = 4
k:
	y = 9
	z = v
	A = w
	B = x
l:
	Fn9525(m, y, A, 0, B, z)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
m:
	H = Fn9240(m, F, e+16, l)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if H < 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	goto b
e:
	G = 0
	Fn11869(m, G, 8894106, G)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto b
g:
	if l != 0 {
		goto m
	}
	goto f
h:
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if k < 0 {
		goto f
	}
	if uint32(k) < uint32(g) {
		goto o
	}
	E = g
p:
	F = D
	l = E
	goto g
c:
	j = *(*int32)(unsafe.Add(a, uint32(n-4128)))
	if j == 0 {
		goto e
	}
	if i != 0 {
		F = j
		l = g
		goto g
	}
	D = j
	goto h
q:
	C = *(*int32)(unsafe.Add(a, uint32(n-4128)))
	if C != 0 {
		D = C
		goto h
	}
	goto e
i:
	p = 1
	Fn9524(m, p, 2)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		y = p
		z = c
		A = c
		B = 0
		goto l
	}
a:
	return
d:
	f = 1
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if o == f {
		i = f
		goto c
	}
	h = l0 - -64
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if s != 4 {
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O
	i = 0
	goto c
j:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	e = L
	goto d
s:
	u = 2
	P = Fn9548(m, h, b+12, u)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto q
	}
	v = h
	w = u
	x = t
	goto k
r:
	t = 1
	if s != t {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	i = f
	goto c
o:
	E = k
	goto p
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn7329(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, B, n, C, d, D, o, p, E, q, e, r, F, G, f int32
	var g, h, i, H, s, I, t, J, u, K, v, c, L, N, j, b int32
	var O, P, Q, R, S, T, w, U, x, V, W, y, X, z, Y, Z int32
	var aa, A, ab int32
	var ac int64
	k = 0
	l = 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != l {
		goto h
	}
	d = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D != 6 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q != 0 {
		e = q
		goto c
	}
	s = 0
j:
	I = *(*int32)(unsafe.Add(a, _consts[71]))
	t = Fn11250(m, I, 8738004, 12)
	a = m.M
	if t == 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(J+20)))
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	if u != 0 {
		goto l
	}
	v = K
m:
	c = v
n:
	if c == 0 {
		j = 2
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if L&64 != 0 {
		j = 6
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
	j = 262
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	b = Fn9460(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(P)
	ac = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	Q = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q
	R = Fn11408(m, b, s, 1, 16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w = T & 64
	if R == -1 {
		goto o
	}
	if w != 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	A = aa - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
		goto e
	}
	Fn9438(m, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
e:
	return
b:
	Fn9525(m, g, i, 0, f, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return
h:
	n = 1
	Fn9524(m, n, n)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		f = 0
		g = l
		h = k
		i = k
		goto b
	}
a:
	return
c:
	r = 16
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	G = Fn27955(m, e+r)
	a = m.M
	if F == G {
		s = e
		goto j
	}
	f = r
	g = 9
	h = d
	i = 1
	goto b
i:
	o = 1
	p = Fn9542(m, d, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if p != 0 {
		e = p
		goto c
	}
	f = 16
	g = 9
	h = d
	i = o
	goto b
k:
	c = 0
	goto n
l:
	v = u
	goto m
o:
	if w != 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	x = U - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto f
	}
	Fn9438(m, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
f:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if W == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(y)))
	z = X - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9438(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
}
func Fn7335(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, I, o, J, c, K, p, q, L, r, d, s, N, O, t, e int32
	var P, u, v, Q, R, g, w, S, h, T, x, y, z, b, A, U int32
	var V, W, B, C, X, D, i, E, F, G, H, j, k, l, n, Y int32
	f = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if I != 2 {
		goto f
	}
	c = l0 + 48
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if K != 6 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r != 0 {
		d = r
		goto b
	}
	t = 0
h:
	e = l0 - -64
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if P != 6 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	g = R
j:
	w = 16
	S = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = g + w
	T = Fn27955(m, h)
	a = m.M
	if S == T {
		goto k
	}
	x = e
	y = w
	z = 2
l:
	j = x
	k = z
	l = y
	n = 9
c:
	Fn9525(m, n, k, 0, l, j)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return
f:
	o = 2
	Fn9524(m, o, o)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		j = f
		k = f
		l = f
		n = 1
		goto c
	}
a:
	return
d:
	j = G
	k = H
	l = 16
	n = 9
	goto c
k:
	b = -216
m:
	A = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	U = Fn27948(m, A, t+16)
	a = m.M
	if U == 0 {
		goto n
	}
o:
	B = b + 12
	if B != 0 {
		b = B
		goto m
	}
	i = 0
p:
	if i == 0 {
		goto q
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(i)+8)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	F = 8
	*(*int32)(unsafe.Add(a, uint32(l1))) = (E<<(uint(F)%32) | int32(uint32(E)>>(uint(F)%32))) & 65535
	return
b:
	s = 16
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = Fn27955(m, d+s)
	a = m.M
	if N == O {
		t = d
		goto h
	}
	x = c
	y = s
	z = 1
	goto l
g:
	p = 1
	q = Fn9542(m, c, p)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if q != 0 {
		d = q
		goto b
	}
	G = c
	H = p
	goto d
i:
	u = 2
	v = Fn9542(m, e, u)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if v == 0 {
		G = e
		H = u
		goto d
	}
	g = v
	goto j
e:
	*(*int32)(unsafe.Add(a, _consts[75])) = 25665072
	*(*int32)(unsafe.Add(a, _consts[76])) = A
	C = int32(*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))))
	X = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, _consts[79])) = X
	D = 8
	*(*int32)(unsafe.Add(a, _consts[80])) = (C<<(uint(D)%32) | int32(uint32(C)>>(uint(D)%32))) & 65535
	i = 25665056
	goto p
n:
	if h == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	W = Fn27948(m, V, h)
	a = m.M
	if W == 0 {
		goto e
	}
	goto o
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
}
func Fn7424(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, p, G, g, H, q, r, I, s, h, t, J, K, u, v int32
	var w, x, y, z, L, b, A, B, C, c, d, e, f, N, O, P int32
	var Q, i, D, E, R, j, n, S, o, T, U, V, W, X, F, Y int32
	_ = W
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l-4) <= 4294967292 {
		goto g
	}
	g = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H != 6 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if s != 0 {
		h = s
		goto e
	}
	u = 0
i:
	v = 1
	if l == v {
		goto j
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if w == 3 {
		b = v
		goto f
	}
	x = 2
	if w != x {
		goto k
	}
	b = 0
f:
	if l != 3 {
		i = b
		goto c
	}
	A = l0 + 80
	B = 9
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if C == B {
		goto l
	}
	if C == 1 {
		i = b
		goto c
	}
	c = A
	d = 15
	e = B
	f = 3
b:
	Fn9525(m, e, f, 0, d, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	return
d:
	Fn9208(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	o = Fn9264(m, u+16, 8990680, n|8, 0, j)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
	F = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = F
	Fn9209(m, j)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return
c:
	D = *(*int32)(unsafe.Add(a, _consts[81]))
	if D != 0 {
		j = D
		n = i
		goto d
	}
	E = Fn9266(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = E
	j = E
	n = i
	goto d
l:
	O = *(*int32)(unsafe.Add(a, _consts[82]))
	P = Fn11503(m, A, 8435288, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	j = P
	n = b
	goto d
g:
	p = 1
	Fn9524(m, p, 3)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		c = k
		d = k
		e = p
		f = k
		goto b
	}
a:
	return
e:
	t = 16
	J = *(*int32)(unsafe.Add(a, uint32(h)+12))
	K = Fn27955(m, h+t)
	a = m.M
	if J == K {
		u = h
		goto i
	}
	c = g
	d = t
	e = 9
	f = 1
	goto b
h:
	q = 1
	r = Fn9542(m, g, q)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if r != 0 {
		h = r
		goto e
	}
	c = g
	d = 16
	e = 9
	f = q
	goto b
j:
	i = 0
	goto c
k:
	y = l0 - -64
	z = Fn9545(m, y, 2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if z != 2 {
		b = base.B2i32(z != 0)
		goto f
	}
	c = y
	d = 2
	e = 9
	f = x
	goto b
m:
	U = Fn9251(m, o)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn9230(m, o, 3)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = U
	F = 4
	goto n
}
func Fn7526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, n, b, c, o, p, q, e, h, r, s, i, t, u, v, w int32
	var x, y, z, A, B, C, D, f, j, E, g, F, k, G, H, l int32
	_ = G
	d = 0
	n = m.G0
	b = n - 592
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = d
	c = Fn7520(m, l0, l1, d, l3, d, b+588, d, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+588))
	h = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if h == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	Fn9247(m, c, 9350355, b+48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(i)
	t = Fn9244(m, c, b - -64, 511, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto c
	}
g:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if 9 < uint32((v-48)&255) {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if 9 < uint32((w-48)&255) {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+66)))
	if 9 < uint32((x-48)&255) {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	if y == 32 {
		goto d
	}
b:
	z = Fn9244(m, c, b - -64, 511, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto g
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b - -64
	Fn9215(m, l0, l3, l2, 2, 1, 24, 8574410, b+32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = e
h:
	if f == 0 {
		goto i
	}
	j = f
j:
	Fn8076(m, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
i:
	g = 0
	if c == g {
		l = g
		goto k
	}
	k = g
l:
	G = Fn9230(m, c, 3)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	l = k
k:
	m.G0 = b + 592
	return l
m:
	Fn8076(m, e)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		k = 1
		goto l
	}
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	Fn9215(m, l0, l3, l2, 2, 1, 66, 8565359, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+588))
	f = q
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Fn9215(m, l0, l3, l2, 2, 1, 19, 8566552, b+16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = e
	goto j
d:
	B = Fn27940(m, b - -64, 0, 10)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if 4294967195 < uint32(B-300) {
		goto m
	}
	goto c
	goto d
}
func Fn7529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, n, b, c, o, p, q, e, h, r, s, i, t, u, v, w int32
	var x, y, z, A, B, C, D, f, j, E, g, F, k, G, H, l int32
	_ = G
	d = 0
	n = m.G0
	b = n - 592
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = d
	c = Fn7520(m, l0, l1, d, l3, d, b+588, d, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+588))
	h = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if h == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	Fn9247(m, c, 9350366, b+48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(i)
	t = Fn9244(m, c, b - -64, 511, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto c
	}
g:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if 9 < uint32((v-48)&255) {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if 9 < uint32((w-48)&255) {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+66)))
	if 9 < uint32((x-48)&255) {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	if y == 32 {
		goto d
	}
b:
	z = Fn9244(m, c, b - -64, 511, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto g
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b - -64
	Fn9215(m, l0, l3, l2, 2, 1, 27, 8580213, b+32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = e
h:
	if f == 0 {
		goto i
	}
	j = f
j:
	Fn8076(m, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
i:
	g = 0
	if c == g {
		l = g
		goto k
	}
	k = g
l:
	G = Fn9230(m, c, 3)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	l = k
k:
	m.G0 = b + 592
	return l
m:
	Fn8076(m, e)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		k = 1
		goto l
	}
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	Fn9215(m, l0, l3, l2, 2, 1, 66, 8565359, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+588))
	f = q
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Fn9215(m, l0, l3, l2, 2, 1, 19, 8566552, b+16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = e
	goto j
d:
	B = Fn27940(m, b - -64, 0, 10)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if 4294967195 < uint32(B-300) {
		goto m
	}
	goto c
	goto d
}
func Fn7732(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, k, l, n, o, p, q, r, K, L, s, t, u, N, O int64
	var P, b, v, w, Q, x, y, z, A, B, C, R, D, E, F, G int32
	var S, H, f, T, c, U, V, I, g, W, d, X, Y, Z, aa, h int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, J, i int32
	var ap, e, aq, ar int32
	_, _, _ = U, X, aq
	j = 0
	P = m.G0
	b = P - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(v) {
		goto f
	}
	if v == 0 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == 3 {
		goto g
	}
	z = 2
	if y == z {
		goto c
	}
	A = 1
	B = l0 + 48
	C = Fn9545(m, B, A)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if C != 2 {
		goto h
	}
	D = B
	E = 9
	F = A
	G = z
i:
	Fn9525(m, E, F, 0, G, D)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	N = *(*int64)(unsafe.Add(a, uint32(b)+24))
	O = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_add(base.F64_div(base.F64_convert_i64_s(N), float64(1e+06)), base.F64_convert_i64_s(O))
	goto b
g:
	J = 16
	i = b + J
	ap = m.G0
	e = ap - J
	m.G0 = e
	if i != 0 {
		goto j
	}
k:
	m.G0 = e + 16
	goto d
e:
	if l2 != 0 {
		goto l
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(K)
	L = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_div(base.F64_convert_i64_s(L), float64(1e+06))
	an = Fn11845(m, 0, 8889254, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = an
	goto b
c:
	I = 16
	g = b + I
	W = m.G0
	d = W - I
	m.G0 = d
	if g != 0 {
		goto m
	}
n:
	m.G0 = d + 16
	goto e
h:
	H = 16
	f = b + H
	T = m.G0
	c = T - H
	m.G0 = c
	if f != 0 {
		goto o
	}
p:
	m.G0 = c + 16
	if C == 0 {
		goto e
	}
	goto d
f:
	w = 1
	Fn9524(m, 0, w)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		x = 0
		D = x
		E = w
		F = x
		G = 0
		goto i
	}
a:
	return
o:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	U = Fn27713(m, 0, 1000, c+8)
	a = m.M
	k = *(*int64)(unsafe.Add(a, uint32(c)+8))
	l = 1000000000
	n = base.I64_div_u_s(k, l)
	*(*int64)(unsafe.Add(a, uint32(f))) = n
	V = base.I32_div_u_s(base.I32_wrap_i64(k-n*l), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(V)
	goto p
m:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	X = Fn27713(m, 0, 1000, d+8)
	a = m.M
	o = *(*int64)(unsafe.Add(a, uint32(d)+8))
	p = 1000000000
	q = base.I64_div_u_s(o, p)
	*(*int64)(unsafe.Add(a, uint32(g))) = q
	Y = base.I32_div_u_s(base.I32_wrap_i64(o-q*p), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(Y)
	goto n
l:
	r = *(*int64)(unsafe.Add(a, uint32(b)+16))
	Z = Fn117(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	h = Fn310(m, r, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn11253(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
	Fn9572(m, l1, 8970352, 3, base.I32_wrap_i64(r))
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn9572(m, l1, 8970293, 4, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	ai = base.I32_div_s(ah, int32(-60))
	Fn9572(m, l1, 8443602, 11, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Fn9572(m, l1, 8819188, 7, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn328(m, h)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
j:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	aq = Fn27713(m, 0, 1000, e+8)
	a = m.M
	s = *(*int64)(unsafe.Add(a, uint32(e)+8))
	t = 1000000000
	u = base.I64_div_u_s(s, t)
	*(*int64)(unsafe.Add(a, uint32(i))) = u
	ar = base.I32_div_u_s(base.I32_wrap_i64(s-u*t), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(ar)
	goto k
}
func Fn7988(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, p, g, k, d, c, q, r, s, h, l, t, n, u, v, i int32
	var w, e, x, y, j, f, z, o, A, B int32
	b = Fn9488(m, 3, l1, 24)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1 * 3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	g = b + 16
	if l1 != 0 {
		goto e
	}
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(v)
	i = 0
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if w != 1 {
		j = i
		goto c
	}
	e = Fn9490(m, b, 1, i, 24)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
		y = *(*int32)(unsafe.Add(a, uint32(e)+4))
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = y & -513
		return e
	}
b:
	return 0
c:
	f = Fn9485(m, j&-8+24)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	o = j + 1
	if o != 0 {
		goto g
	}
h:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if A&64 == 0 {
		goto i
	}
j:
	return f
e:
	k = l0
	d = g
k:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if uint32((c-58)&255) < 7 {
		goto a
	}
	if base.B2i32(uint32(c) < 48)&base.B2i32(uint32((c-47)&255) < 254) != 0 {
		goto a
	}
	if c != 95 {
		goto l
	}
m:
	if uint32(c) < 123 {
		goto d
	}
	if c == 126 {
		goto d
	}
a:
	q = 37
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(q)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c&15)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(r)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>4))+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(s)
	h = d + 3
n:
	l = k + 1
	if uint32(l) < uint32(l0+l1) {
		k = l
		d = h
		goto k
	}
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(t)
	n = h - g
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if u&64 != 0 {
		j = n
		goto c
	}
	i = n
	goto f
d:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(c)
	h = d + 1
	goto n
l:
	if uint32((c-91)&255) < 6 {
		goto a
	}
	goto m
g:
	base.MemoryCopy(m, f+16, g, o)
	goto h
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = B - 1
	goto j
}
func Fn8007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, c, p, e, q, r, b, s, f, t, u, g, v, w, x, y int32
	var d, z, A, B, h, C, D, E, i, F, j, G, H, k, I, l int32
	var J, n int32
	_ = p
	o = m.G0
	c = o - 16
	m.G0 = c
	p = 25636348
	e = *(*int32)(unsafe.Add(a, _consts[70]))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, _consts[70])) = r
	b = Fn9459(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+22)) = uint8(f)
	t = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	u = int32(*(*uint16)(unsafe.Add(a, _consts[85])))
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(u)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 25769803776
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(g)+20))
	w = *(*int32)(unsafe.Add(a, uint32(v)+40))
	x = m.T0[w].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, b, 2, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if k&64 != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	l = I - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		goto b
	}
	if k&128 != 0 {
		goto f
	}
	Fn9438(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[70])) = e
	n = 0
g:
	m.G0 = c + 16
	return n
a:
	return 0
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if d == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if z < 0 {
		goto d
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	B = A | 16
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(B)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(c))) = d
h:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(h)+16))
	Fn9644(m, C, h, b, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[53]))
	if E != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto h
c:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = H&-129 | l3
	n = -1
	goto g
j:
	Fn9438(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto c
i:
	*(*int32)(unsafe.Add(a, _consts[70])) = e
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if i&64 != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	j = F - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		goto c
	}
	if i&128 == 0 {
		goto j
	}
	Fn27978(m, b)
	a = m.M
	goto c
f:
	Fn27978(m, b)
	a = m.M
	goto b
}
func Fn8083(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, c, C, p, D, d, E, i, F, G, q, H, I, r, e, b int32
	var J, K, f, L, s, N, j, k, t, u, v, g, w, h, x, O int32
	var l, P, n, y, z, Q, R, A, S, T, o, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag int32
	B = m.G0
	c = B - 16
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if C != 3 {
		goto g
	}
	i = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if F == 6 {
		goto h
	}
	q = Fn9542(m, i, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if q != 0 {
		r = q
		goto f
	}
	Fn9525(m, 9, 1, 0, 4, i)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
g:
	p = 3
	Fn9524(m, p, p)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = 0
	Fn9525(m, 1, d, d, d, d)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		goto b
	}
a:
	return
f:
	e = l0 - -64
	b = *(*int32)(unsafe.Add(a, _consts[86]))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if J == 8 {
		goto i
	}
	l = b
j:
	if l != 0 {
		goto k
	}
	Fn9525(m, 9, 2, 0, 18, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
h:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	r = G
	goto f
c:
	U = *(*int32)(unsafe.Add(a, _consts[87]))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn9650(m, U, V, 8435126, 7, r)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, _consts[53]))
	if X != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, _consts[87]))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aa = *(*int32)(unsafe.Add(a, _consts[88]))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	Fn9644(m, Y, Z, ab, e)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, _consts[53]))
	if ad != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	ae = *(*int32)(unsafe.Add(a, _consts[87]))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn9645(m, ae, af, 8805118, 7, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
l:
	o = 2
	goto c
k:
	S = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fn9525(m, 3, 2, S+16, 0, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
d:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if n == 3 {
		o = n
		goto c
	}
	if n == 2 {
		goto l
	}
	y = l0 + 80
	z = Fn9545(m, y, 3)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if z == 2 {
		goto m
	}
	if z != 0 {
		goto n
	}
	A = 2
o:
	o = A
	goto c
i:
	if b == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if f == b {
		goto d
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if L&1 != 0 {
		goto p
	}
	v = f
q:
	g = *(*int32)(unsafe.Add(a, uint32(v)+8))
	w = base.B2i32(g == b)
	if g == b {
		h = w
		goto e
	}
	if g != 0 {
		v = g
		goto q
	}
	h = w
e:
	x = h
r:
	if x != 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, _consts[86]))
	l = O
	goto j
p:
	s = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if s == 0 {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+288))
	j = N
	k = s - 1
t:
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	u = base.B2i32(t == b)
	if t == b {
		h = u
		goto e
	}
	if k != 0 {
		j = j + 4
		k = k - 1
		goto t
	}
	h = u
	goto e
s:
	x = 0
	goto r
m:
	Fn9525(m, 9, 3, 0, 2, y)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
n:
	A = 3
	goto o
}
func Fn8177(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, k, t, u, g, v, w, x, y, z, A, B, C, l, h, b int32
	var i, c, j, e, D, n, o, d, f, E, p, q, F, r int32
	if l1 != 0 {
		goto g
	}
	h = l0
h:
	b = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if b == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if i == 0 {
		goto b
	}
	c = i - b
	j = Fn27941(m, b, 58, c)
	a = m.M
	if i == b {
		goto c
	}
	if j != 0 {
		goto c
	}
	e = Fn9485(m, c&-8+24)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	n = e + 16
	if c != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(n+c))) = uint8(o)
	return o
d:
	return r
g:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+172)))
	if s == 0 {
		goto k
	}
l:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if C != 0 {
		goto m
	}
	l = 0
n:
	h = l0 + l
	goto h
k:
	k = l0 + 168
	Fn8253(m, l0, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if u == 0 {
		goto e
	}
	g = l0 + 84
	v = Fn8239(m, g, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		r = -1
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	y = Fn8257(m, g, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto e
	}
	Fn8267(m, g, 23095016)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		base.MemoryFill(m, g, int32(0), int32(84))
		return -1
	}
a:
	return 0
e:
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+172)) = uint8(B)
	goto l
m:
	l = 84
	goto n
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 1
	r = 0
	goto d
c:
	if j == 0 {
		goto f
	}
	d = j - b
	if d <= 0 {
		goto f
	}
	f = Fn9485(m, d&2147483640+24)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	p = f + 16
	if d != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(d+p))) = uint8(q)
	return q
i:
	base.MemoryCopy(m, n, b, c)
	goto j
f:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 6
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = F
	return 0
o:
	base.MemoryCopy(m, p, b, d)
	goto p
}
func Fn8254(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, f, g, r, d, h, A, B, U, V, C, W, s, D, X, t int32
	var E, F, Y, G, Z, H, b, I, c, i, j, J, K, e, k, L int32
	var u, v, N, aa, w, O, P, Q, l, x, n, o, p, ab, R, ac int32
	var S, ad, T, ae, y, z int32
	q = 0
	if l0 == q {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f == 0 {
		goto c
	}
	g = f - l0
	if 3 <= uint32(g) {
		goto f
	}
	e = q
	k = l0
g:
	if uint32(g) <= uint32(e) {
		z = k
		goto d
	}
	L = (f - (l0 + e)) & 3
	if L == 0 {
		goto h
	}
	u = k
	v = e
	N = L
i:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0+v))))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(aa)
	w = 1
	O = v + w
	P = u + w
	Q = N - w
	if Q != 0 {
		u = P
		v = O
		N = Q
		goto i
	}
	l = P
	x = O
j:
	if 4294967292 < uint32(e-f+l0) {
		z = l
		goto d
	}
	n = 0
k:
	o = n + l
	p = n + (l0 + x)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(ab)
	R = 1
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(p+R))))
	*(*uint8)(unsafe.Add(a, uint32(o+R))) = uint8(ac)
	S = 2
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(p+S))))
	*(*uint8)(unsafe.Add(a, uint32(o+S))) = uint8(ad)
	T = 3
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(p+T))))
	*(*uint8)(unsafe.Add(a, uint32(o+T))) = uint8(ae)
	y = n + 4
	if uint32(x+y) < uint32(g) {
		n = y
		goto k
	}
	z = y + l
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
c:
	return
f:
	r = q
	d = l0
	h = 2
l:
	A = l0 + r
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if B != 37 {
		goto m
	}
	U = int32(*(*int8)(unsafe.Add(a, uint32(l0+h))))
	V = int32(*(*int8)(unsafe.Add(a, uint32(A+1))))
	C = (V - 48) & 255
	if uint32(C) <= 54 {
		goto n
	}
	s = 0
o:
	D = (U - 48) & 255
	if uint32(D) <= 54 {
		goto p
	}
	t = 0
q:
	E = s<<4 + t
	F = E - 45
	if uint32(F) <= 81 {
		goto r
	}
	G = 0
s:
	if G != 0 {
		goto t
	}
	Z = 37
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(Z)
	switch s {
	case 0:
		H = 48
		goto u
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto y
	case 5:
		goto z
	case 6:
		goto A
	case 7:
		goto B
	case 8:
		goto C
	case 9:
		goto D
	case 10:
		goto E
	case 11:
		goto F
	case 12:
		goto G
	case 13:
		goto H
	case 14:
		goto I
	default:
	}
	H = 70
u:
	b = H
a:
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(b)
	switch t {
	case 0:
		I = 48
		goto J
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto M
	case 4:
		goto N
	case 5:
		goto O
	case 6:
		goto P
	case 7:
		goto Q
	case 8:
		goto R
	case 9:
		goto S
	case 10:
		goto T
	case 11:
		goto U
	case 12:
		goto V
	case 13:
		goto W
	case 14:
		goto X
	default:
	}
	I = 70
J:
	c = I
b:
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(c)
	i = h
	j = d + 3
e:
	J = i + 1
	K = i + 3
	if uint32(K) < uint32(g) {
		r = J
		d = j
		h = K
		goto l
	}
	e = J
	k = j
	goto g
m:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(B)
	i = r
	j = d + 1
	goto e
n:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[89]))))
	s = W
	goto o
p:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[89]))))
	t = X
	goto q
r:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[90]))))
	G = Y
	goto s
t:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(E)
	i = h
	j = d + 1
	goto e
I:
	b = 69
	goto a
H:
	b = 68
	goto a
G:
	b = 67
	goto a
F:
	b = 66
	goto a
E:
	b = 65
	goto a
D:
	b = 57
	goto a
C:
	b = 56
	goto a
B:
	b = 55
	goto a
A:
	b = 54
	goto a
z:
	b = 53
	goto a
y:
	b = 52
	goto a
x:
	b = 51
	goto a
w:
	b = 50
	goto a
v:
	b = 49
	goto a
X:
	c = 69
	goto b
W:
	c = 68
	goto b
V:
	c = 67
	goto b
U:
	c = 66
	goto b
T:
	c = 65
	goto b
S:
	c = 57
	goto b
R:
	c = 56
	goto b
Q:
	c = 55
	goto b
P:
	c = 54
	goto b
O:
	c = 53
	goto b
N:
	c = 52
	goto b
M:
	c = 51
	goto b
L:
	c = 50
	goto b
K:
	c = 49
	goto b
h:
	l = k
	x = e
	goto j
}
func Fn8380(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, Z, b, aa, ab, ac, ad, ae, af, ag, ah, f, c, e, o, r int32
	var g, ai, G, s, t, H, aj, I, p, J, u, v, K, ak, L, q int32
	var al, N, h, i, w, x, O, am, P, j, Q, R, k, y, z, A int32
	var S, an, T, l, U, B, C, D, V, ao, W, n, X, d, E, Y int32
	F = 0
	Z = m.G0
	b = Z - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 20
	ab = Fn9560(m, aa, 8514385, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto f
	}
	if ab == -1 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ad == 0 {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if af == 0 {
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(ah-16)))
	if f == 0 {
		goto j
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	o = -1
	if f == 0 {
		d = o
		goto a
	}
	if c == 0 {
		d = o
		goto a
	}
	if e == 0 {
		d = o
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+64))
	if r == 0 {
		d = o
		goto a
	}
	g = 0
	ai = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if ai != 1 {
		d = g
		goto a
	}
	G = 9212347
	if e == G {
		goto n
	}
	if e == 0 {
		goto o
	}
	s = e
	t = G
p:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if H != aj {
		goto q
	}
	I = 1
	if H != 0 {
		s = s + I
		t = t + I
		goto p
	}
	p = 1
g:
	if p != 0 {
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(r)+44))
	if R == 0 {
		d = g
		goto a
	}
	k = R
s:
	y = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if y == c {
		goto t
	}
	if y == 0 {
		goto u
	}
	if c == 0 {
		goto v
	}
	z = y
	A = c
w:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if S != an {
		goto x
	}
	T = 1
	if S != 0 {
		z = z + T
		A = A + T
		goto w
	}
	l = 1
c:
	if l == 0 {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if U == 0 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if B == e {
		goto y
	}
	if B == 0 {
		goto z
	}
	if e == 0 {
		goto A
	}
	C = B
	D = e
B:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if V != ao {
		goto C
	}
	W = 1
	if V != 0 {
		C = C + W
		D = D + W
		goto B
	}
	n = 1
d:
	if n != 0 {
		E = k
		goto h
	}
k:
	X = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if X != 0 {
		k = X
		goto s
	}
	d = g
a:
	Y = d
D:
	if Y != 1 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 32
	return
f:
	return
l:
	Fn9538(m, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto f
	}
	goto b
m:
	Fn9538(m, 2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto f
	}
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = E
	Y = 1
	goto D
n:
	p = 1
	goto g
o:
	p = 0
	goto g
q:
	p = 0
	goto g
r:
	J = 8527451
	if c == J {
		goto E
	}
	if c == 0 {
		goto F
	}
	u = c
	v = J
G:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if K != ak {
		goto H
	}
	L = 1
	if K != 0 {
		u = u + L
		v = v + L
		goto G
	}
	q = 1
i:
	al = *(*int32)(unsafe.Add(a, uint32(f)+64))
	N = *(*int32)(unsafe.Add(a, uint32(al)+48))
	if N == 0 {
		d = g
		goto a
	}
	h = N
I:
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if q != 0 {
		goto J
	}
	if i == 0 {
		goto K
	}
L:
	if i == c {
		goto M
	}
	if i == 0 {
		goto N
	}
	if c == 0 {
		goto O
	}
	w = i
	x = c
P:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if O != am {
		goto Q
	}
	P = 1
	if O != 0 {
		w = w + P
		x = x + P
		goto P
	}
	j = 1
e:
	if j != 0 {
		E = h
		goto h
	}
K:
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if Q != 0 {
		h = Q
		goto I
	}
	d = g
	goto a
E:
	q = 1
	goto i
F:
	q = 0
	goto i
H:
	q = 0
	goto i
J:
	if i != 0 {
		goto L
	}
	E = h
	goto h
M:
	j = 1
	goto e
N:
	j = 0
	goto e
O:
	j = 0
	goto e
Q:
	j = 0
	goto e
t:
	l = 1
	goto c
u:
	l = 0
	goto c
v:
	l = 0
	goto c
x:
	l = 0
	goto c
y:
	n = 1
	goto d
z:
	n = 0
	goto d
A:
	n = 0
	goto d
C:
	n = 0
	goto d
}
func Fn8491(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, s, b, t, u, v, w, x, d, g, k, y, l, z, A, B int32
	var n, c, C, D, h, E, o, e, F, G, H, I, J, K, L, p int32
	var N, q, f, O, P, Q, R, S, T, U, V, r, W, i int32
	_, _, _ = A, I, S
	j = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	u = Fn9560(m, t, 8719007, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if w == 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = d - 32
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if k == 0 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k)+14)))
	if y != 1 {
		goto c
	}
	l = 0
	Fn11869(m, l, 8915667, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
e:
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	goto f
c:
	A = Fn8490(m, g, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = b + 12
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	c = Fn9493(m, 1, 16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 4294967296
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = Fn8546(m, D, c+8, b+12)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if h == 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	p = Fn27597(m, h, L, b+12)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if p == 0 {
		goto h
	}
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	r = b + 12
	W = *(*int32)(unsafe.Add(a, uint32(r)+8))
	Fn27978(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	i = 3
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	goto b
g:
	o = d - 8
	e = b + 12
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(o))) = F
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(d-4))) = G
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Fn27978(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	I = Fn8457(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	i = 4
	goto d
h:
	q = d - 8
	f = b + 12
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(q))) = O
	P = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(d-4))) = P
	Q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Fn27978(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	Fn27633(m, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn8457(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = U
	i = 4
	goto d
}
func Fn8644(m *base.Module, l0 int32) {
	a := m.M
	var j, C, D, b, k, l, E, F, n, d, o, G, H, p, c, I int32
	var q, e, r, J, K, L, N, s, f, O, P, Q, R, t, g, u int32
	var S, T, v, h, w, U, V, x, i, y, W, X, Y, Z, aa, z int32
	var A, B, ab, ac, ad, ae int32
	j = 0
	C = m.G0
	m.G0 = C - 32
	D = m.G0
	if D < j {
		goto b
	}
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+860)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	l = *(*int32)(unsafe.Add(a, uint32(k)+44))
	if l != 0 {
		goto c
	}
	d = k
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if o != 0 {
		goto e
	}
	c = d
f:
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if I != 0 {
		goto g
	}
	g = c
h:
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if u != 0 {
		goto i
	}
	h = g
j:
	w = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if w != 0 {
		goto k
	}
	i = h
l:
	y = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if y != 0 {
		goto m
	}
	A = i
n:
	B = *(*int32)(unsafe.Add(a, uint32(A)+56))
	if B != 0 {
		goto o
	}
p:
	ae = m.G0
	m.G0 = ae + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	E = *(*int32)(unsafe.Add(a, _consts[91]))
	m.T0[E].(func(*base.Module, int32, int32))(m, l, b&1)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(l0)+716))
		*(*int32)(unsafe.Add(a, uint32(n)+44)) = 0
		d = n
		goto d
	}
a:
	return
e:
	G = *(*int32)(unsafe.Add(a, _consts[91]))
	m.T0[G].(func(*base.Module, int32, int32))(m, o, b&1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = 0
	c = p
	goto f
g:
	q = c
	e = 0
	r = j
q:
	J = *(*int32)(unsafe.Add(a, uint32(q)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J+e)))
	L = *(*int32)(unsafe.Add(a, _consts[91]))
	m.T0[L].(func(*base.Module, int32, int32))(m, K, b&1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	s = r + 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	O = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(s) < uint32(O) {
		q = f
		e = e + 4
		r = s
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Q = *(*int32)(unsafe.Add(a, _consts[91]))
	m.T0[Q].(func(*base.Module, int32, int32))(m, P, b&1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	g = t
	goto h
i:
	S = *(*int32)(unsafe.Add(a, _consts[91]))
	m.T0[S].(func(*base.Module, int32, int32))(m, u, b&1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 0
	h = v
	goto j
k:
	U = *(*int32)(unsafe.Add(a, _consts[91]))
	m.T0[U].(func(*base.Module, int32, int32))(m, w, b&1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 0
	i = x
	goto l
m:
	Fn11312(m, y)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+24))
	Z = *(*int32)(unsafe.Add(a, _consts[91]))
	m.T0[Z].(func(*base.Module, int32, int32))(m, Y, b&1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = 0
	A = z
	goto n
o:
	ab = *(*int32)(unsafe.Add(a, _consts[91]))
	m.T0[ab].(func(*base.Module, int32, int32))(m, B, b&1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	*(*int32)(unsafe.Add(a, uint32(ad)+56)) = 0
	goto p
}
func Fn8661(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, t, u, i, v, w, j, k, x, l, p, d, y, e, z, A int32
	var B, C, D, E, f, q, g, F, h, G, H, I, J, n, K, L int32
	var N, O, P, Q, R, S, T, o, r, U, b, s, V int32
	var W, X, Y, Z int64
	_ = N
	c = 0
	t = m.G0
	m.G0 = t - 32
	u = m.G0
	if u < c {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	v = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if v == 0 {
		b = c
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if w == 0 {
		b = c
		goto a
	}
	j = i
	k = c
h:
	x = *(*int32)(unsafe.Add(a, uint32(j)+8))
	l = *(*int32)(unsafe.Add(a, uint32(x+k<<2)))
	if l != 0 {
		goto i
	}
	o = j
j:
	r = k + 1
	U = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(r) < uint32(U) {
		j = o
		k = r
		goto h
	}
	b = 0
a:
	s = b
k:
	V = m.G0
	m.G0 = V + 32
	return s
g:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	p = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if p != 1 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, _consts[93]))
	if d == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if y == 130 {
		goto c
	}
	W = *(*int64)(unsafe.Add(a, uint32(d)+1048))
	*(*int64)(unsafe.Add(a, uint32(d)+1048)) = W + 1
c:
	if p == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	if e == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if z == 130 {
		goto d
	}
	X = *(*int64)(unsafe.Add(a, uint32(e)+1048))
	*(*int64)(unsafe.Add(a, uint32(e)+1048)) = X + 1
d:
	A = Fn27955(m, l)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, l0, l, A)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D != 0 {
		goto l
	}
m:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+700))
	if H != 1 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	J = *(*int32)(unsafe.Add(a, uint32(I)+24))
	n = m.T0[J].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if n == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)+108))
	N = m.T0[L].(func(*base.Module, int32, int32) int32)(m, n, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
f:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+32))
	R = m.T0[Q].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if R != 1 {
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	o = T
	goto j
b:
	return 0
l:
	f = 1
	q = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if q != f {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, _consts[93]))
	if g == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if F == 131 {
		goto e
	}
	Y = *(*int64)(unsafe.Add(a, uint32(g)+1056))
	*(*int64)(unsafe.Add(a, uint32(g)+1056)) = Y + 1
e:
	if q == 0 {
		b = f
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	if h == 0 {
		b = f
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if G == 131 {
		b = f
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(h)+1056))
	*(*int64)(unsafe.Add(a, uint32(h)+1056)) = Z + 1
	s = 1
	goto k
}
func Fn8802(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, c, i, j, u, v, w, x, y, z, A, e, B, k, f, C int32
	var D, E, l, d, g, h, F, b, G, H, I, n, J, K, o, L int32
	var N, O, P, Q, R, S, T, U, p, V, q, W, X, r, Y, s int32
	_, _ = P, S
	t = m.G0
	c = t - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i != 0 {
		goto g
	}
h:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	y = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c+8, l1, c+15)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 1 {
		s = 2
		goto d
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if A == 0 {
		s = 1
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	k = 3
	f = Fn11256(m, B<<(uint(base.B2i32(l1&k == k))%32))
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if D == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	l = 0
	d = E
	g = l
	h = l
i:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b = F + g
	if l1&2 == 0 {
		goto b
	}
	G = Fn11296(m, f, h, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b+9))))
	if I == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = J + 1
b:
	if l1&1 == 0 {
		goto c
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b+9))))
	if K != 0 {
		goto j
	}
k:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	if N == 0 {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(d+8)))
	S = Fn11302(m, f, R, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
c:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b+9))))
	if U == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	q = V - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
f:
	r = h + 1
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(r) < uint32(Y) {
		d = d + 96
		g = g + 16
		h = r
		goto i
	}
e:
	m.G0 = c + 16
	return
g:
	j = *(*int32)(unsafe.Add(a, uint32(i)+128))
	u = *(*int32)(unsafe.Add(a, uint32(j)+556))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.T0[v].(func(*base.Module, int32))(m, j)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto h
	}
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = s
	goto e
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = L + 1
	goto k
l:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	P = Fn11285(m, f, O, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn8880(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, e, o, h, y, z, A, b, B, C, D, f, p, q, i, E int32
	var F, r, j, G, H, s, I, J, k, t, l, u, c, d, v, n int32
	var K, w, L, N, O, g int32
	x = m.G0
	e = x - 16
	m.G0 = e
	o = 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	b = *(*int32)(unsafe.Add(a, uint32(h)))
	B = *(*int32)(unsafe.Add(a, uint32(h)+4))
	C = Fn8872(m, l1, h, y, z, A, l0+692, b, B, 5)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C != 0 {
		g = o
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f == 0 {
		n = 1011
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(p)
	if f == 1 {
		n = 1016
		goto d
	}
	q = 255
	if p&q == q {
		goto e
	}
	if 5 <= uint32(f) {
		goto f
	}
	n = 1032
d:
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	Fn8924(m, 0, 2, 9228565, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	w = 0
	Fn8924(m, w, 2, 8906494, w)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	g = o
c:
	m.G0 = e + 16
	return g
b:
	return 0
f:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+14)) = uint16(N)
	O = int32(*(*uint16)(unsafe.Add(a, uint32(b)+3)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+16)) = uint16(O)
	g = 0
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+540)) = 2000
	i = 0
	E = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(l1)+531)) = E
	F = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	*(*uint8)(unsafe.Add(a, uint32(l1)+535)) = uint8(F)
	r = l1 + 18
	j = f - 1
	if uint32(j) < 3 {
		d = i
		goto a
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	*(*int32)(unsafe.Add(a, uint32(l1)+540)) = G
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if H != 35 {
		goto g
	}
	if uint32(j) < 8 {
		d = i
		goto a
	}
	s = l1 + 531
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	*(*uint8)(unsafe.Add(a, uint32(s)+4)) = uint8(I)
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(s))) = J
	k = b + 9
h:
	t = 0
	l = b + 1 - k + j
	if l == t {
		d = t
		goto a
	}
	u = 512
	if u <= l {
		goto i
	}
	c = l
j:
	if c == 0 {
		d = c
		goto a
	}
	base.MemoryCopy(m, r, k, c)
	d = c
a:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+536)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(d+r))) = uint8(v)
	g = i
	goto c
g:
	k = b + 3
	goto h
i:
	c = u
	goto j
}
func Fn8916(m *base.Module, l0 int32) {
	a := m.M
	var s, b, t, u, i, f, v, w, j, x, k, y, z, A, l, g int32
	var c, B, n, d, o, C, p, D, E, F, h, q, r, G, H, e int32
	var I, J, K, L int32
	var N, O, P, Q, R int64
	_ = J
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 23121824
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 9037966
	u = m.G0
	i = 16
	f = u - i
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
	v = *(*int32)(unsafe.Add(a, _consts[94]))
	m.T0[v].(func(*base.Module, int32, int32, int32))(m, b+i, 9343716, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.G0 = f + 16
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if j != 0 {
		goto b
	}
c:
	Fn11741(m, b+16, 44)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	A = *(*int32)(unsafe.Add(a, uint32(b)+20))
	l = z
	g = A
d:
	c = l + g
	N = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(c))) = N
	B = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = B
	O = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = O
	P = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = P
	Q = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Q
	R = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 44
	n = *(*int32)(unsafe.Add(a, _consts[101]))
	d = Fn27955(m, n)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if o != 0 {
		goto e
	}
f:
	Fn11741(m, b+16, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	h = F
	q = E
g:
	if d != 0 {
		goto h
	}
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if r != 0 {
		goto j
	}
	e = 0
k:
	m.G0 = b + 32
	I = Fn27955(m, e)
	a = m.M
	J = Fn8985(m, e, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn9438(m, e)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		return
	}
a:
	return
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if 44 < uint32(x-k) {
		l = j
		g = k
		goto d
	}
	goto c
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(d) < uint32(C-p) {
		h = p
		q = o
		goto g
	}
	goto f
h:
	base.MemoryCopy(m, h+q, n, d)
	goto i
j:
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(h+r+d))) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e = H
	goto k
}
func Fn9303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, b, g, o, p, d, e, q, h, r, i, c, s, t, u, v int32
	var w, x, y, z, A, j, B, C, D, E, F, G, k, f, H, l int32
	n = m.G0
	b = n - 96
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn9297(m, g, l4, b+16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if p == 0 {
		goto d
	}
	d = Fn27955(m, l1)
	a = m.M
	e = Fn9485(m, d&-8+24)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	h = e + 16
	if d != 0 {
		goto e
	}
f:
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(d+h))) = uint8(r)
	i = 4
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	c = Fn9459(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 21474836480
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(t)
	u = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	v = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(v)
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = Fn10034(m, w, c, b+80, 3, b+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if z&64 != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	j = A - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto b
	}
	Fn9438(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	Fn11796(m, b+32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn11796(m, b+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if x == -1 {
		goto g
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if k&254 != 2 {
		f = 0
		goto c
	}
	f = base.B2i32(k == 3)
c:
	Fn11796(m, b+80)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	l = f
h:
	m.G0 = b + 96
	return l
a:
	return 0
d:
	l = 0
	goto h
e:
	base.MemoryCopy(m, h, l1, d)
	goto f
g:
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 16
	Fn9215(m, l0, l4, 8, 2, 1, 39, 9288931, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = 0
	goto c
}
func Fn9325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, f, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var e, u, v, w, x, y, z, A, B, C, b int32
	c = 0
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	switch d - 23 {
	case 0, 1, 3, 4, 5:
		goto f
	case 2, 6, 7, 8, 9, 10, 11, 12, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 29, 30, 31, 32, 33, 34, 35, 36, 38, 39, 40, 41, 42, 43, 44, 46, 47, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105:
		goto a
	case 13, 14:
		goto g
	case 28:
		goto h
	case 37, 106, 107, 108:
		goto i
	case 45:
		b = c
		goto b
	case 48:
		goto j
	default:
	}
	switch d - 205 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto k
	default:
	}
a:
	b = 1
b:
	return b
f:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+25)))
	if x != 8 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if y != l4 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	B = *(*int32)(unsafe.Add(a, uint32(A+l3<<5)+8))
	C = Fn9390(m, l2, z+B*36, l0, l1)
	a = m.M
	if C != 0 {
		b = c
		goto b
	}
	goto a
h:
	e = 1
	u = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if uint32(e) < uint32(u-7) {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+25)))
	if v != 8 {
		b = e
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	return base.B2i32(w != l4)
j:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+25)))
	if q == 8 {
		goto l
	}
e:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+26)))
	if s != 8 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	return base.B2i32(t != l4)
g:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+25)))
	if o != 8 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	return base.B2i32(p != l4)
i:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l+l3*24))))
	return base.B2i32(n&960 == 0)
c:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+25)))
	if j != 8 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if k != l4 {
		goto a
	}
	b = c
	goto b
d:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+26)))
	if h != 8 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == l4 {
		b = c
		goto b
	}
	goto c
k:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+53)))
	if f != 8 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if g == l4 {
		b = c
		goto b
	}
	goto d
l:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if r == l4 {
		b = c
		goto b
	}
	goto e
	goto e
}
func Fn9677(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, j, k, q, r, s, l, c, F, t, u, g, b, h, n, v int32
	var G, w, o, x, y, i, z, A, H, I, B, C, D, p, d, J int32
	var K, e, E int32
	f = *(*int32)(unsafe.Add(a, _consts[104]))
	j = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if 32 <= uint32(j-k) {
		goto d
	}
	r = 48
	s = j - f
	if uint32(s) <= uint32(r) {
		goto e
	}
	l = s
f:
	c = Fn9485(m, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, _consts[104])) = c
	t = l + c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	u = c + 48
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	g = u
	b = c + 16
	h = c
	n = t
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(v)
	G = 128
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(G)
	if l0 == v {
		goto h
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if o&65534 == 64 {
		goto i
	}
	x = 4
j:
	y = *(*int32)(unsafe.Add(a, uint32(l0+x)))
	i = *(*int32)(unsafe.Add(a, _consts[105]))
	if uint32(y) < uint32(i) {
		goto k
	}
	z = i
l:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	if o == 4 {
		B = i
		goto b
	}
	if o == 549 {
		A = i
		goto c
	}
	return b
d:
	q = k + 32
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	g = q
	b = k
	h = f
	n = j
	goto g
e:
	l = r
	goto f
a:
	return 0
b:
	if 24 <= uint32(n-g) {
		goto m
	}
	C = 40
	D = n - h
	if uint32(D) <= uint32(C) {
		goto n
	}
	p = D
o:
	d = Fn9485(m, p)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, _consts[104])) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p + d
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 40
	K = *(*int32)(unsafe.Add(a, _consts[105]))
	e = d + 16
	E = K
p:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	return e
c:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if I == 4 {
		B = A
		goto b
	}
	return b
h:
	w = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	A = w
	goto c
i:
	x = 20
	goto j
k:
	z = y
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(h))) = g + 24
	e = g
	E = B
	goto p
n:
	p = C
	goto o
}
func Fn9788(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, B, p, C, D, b, j, q, r, E, F, f, c, d, s, t int32
	var u, v, G, g, H, I, J, K, L, N, O, h, w, l, P, Q int32
	var n, R, o, e, i, x, y, S, k, z, T int32
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if A != 0 {
		goto e
	}
	p = Fn11253(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	Fn11262(m, p)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(b)+20))
	q = *(*int32)(unsafe.Add(a, _consts[106]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if r != 0 {
		goto f
	}
	k = j
	z = j
g:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = T + (k - z)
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
	E = *(*int32)(unsafe.Add(a, uint32(q)+16))
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = E
	c = j
	d = F + j<<4
	s = r * 24
h:
	t = f + 8
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if u == 0 {
		e = c
		i = d
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	G = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if G&11 != l2 {
		e = c
		i = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f+20)))
	if g == 0 {
		e = c
		i = d
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if H == 0 {
		e = c
		i = d
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(I) <= uint32(c) {
		goto i
	}
	h = d
	w = u
j:
	if w&255 == 13 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if Q&64 == 0 {
		n = g
		goto c
	}
	o = 6
d:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = o
	e = c + 1
	i = h + 16
a:
	x = 24
	y = s - x
	if y != 0 {
		f = f + x
		c = e
		d = i
		s = y
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+20))
	k = e
	z = S
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	J = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	K = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K + (c - J)
	Fn11260(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	O = *(*int32)(unsafe.Add(a, uint32(b)+16))
	h = O + c<<4
	w = N
	goto j
c:
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = R + 1
	o = 262
	goto d
k:
	l = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if P&64 == 0 {
		n = l
		goto c
	}
	o = 6
	goto d
}
func Fn9985(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var as, f, at, au, B, g, b, av, C, aw, t, u, D, E, F, h int32
	var G, i, H, I, ax, ay, J, K, az, aA, aB, aC, aD, L, j, c int32
	var aE, N, aF, v, w, O, P, Q, k, R, l, S, T, aG, aH, U int32
	var V, aI, W, aJ, aK, X, n, d, aL, Y, aM, x, y, Z, aa, ab int32
	var o, ac, p, ad, ae, aN, aO, af, ag, aP, aQ, aR, aS, aT, ah, q int32
	var e, aU, ai, aV, z, A, aj, ak, al, r, am, s, an, ao, aW, aX int32
	var ap, aq, aY, ar, aZ, a0 int32
	as = m.G0
	f = as - 16
	m.G0 = f
	at = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if at != 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(B)+16))
	b = *(*int32)(unsafe.Add(a, _consts[107]))
	if g != b {
		goto h
	}
	J = b
	K = B
i:
	az = *(*int32)(unsafe.Add(a, _consts[88]))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+112))
	aB = Fn9653(m, J, K, aA, 1, f)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+8)))
	switch aD - 1 {
	case 0, 5:
		goto j
	default:
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(L)+16))
	c = *(*int32)(unsafe.Add(a, _consts[107]))
	if j != c {
		goto k
	}
	U = c
	V = L
l:
	aI = *(*int32)(unsafe.Add(a, _consts[88]))
	W = *(*int32)(unsafe.Add(a, uint32(aI)+112))
	aJ = *(*int32)(unsafe.Add(a, uint32(W)+12))
	Fn9647(m, U, V, W+16, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
j:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(X)+16))
	d = *(*int32)(unsafe.Add(a, _consts[107]))
	if n != d {
		goto m
	}
	af = d
	ag = X
n:
	aP = *(*int32)(unsafe.Add(a, _consts[88]))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+108))
	aR = Fn9653(m, af, ag, aQ, 1, f)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+8)))
	switch aT - 1 {
	case 0, 3:
		goto f
	default:
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	e = *(*int32)(unsafe.Add(a, _consts[107]))
	if q != e {
		goto o
	}
	ap = e
	aq = ah
p:
	aY = *(*int32)(unsafe.Add(a, _consts[88]))
	ar = *(*int32)(unsafe.Add(a, uint32(aY)+108))
	aZ = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	Fn9647(m, ap, aq, ar+16, aZ)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
f:
	m.G0 = f + 16
	return
g:
	Fn9523(m)
	a = m.M
	au = m.ExcPending
	if au == 0 {
		goto f
	}
a:
	return
h:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if av&1 != 0 {
		goto q
	}
	F = g
r:
	h = *(*int32)(unsafe.Add(a, uint32(F)+8))
	G = base.B2i32(h == b)
	if h == b {
		i = G
		goto b
	}
	if h != 0 {
		F = h
		goto r
	}
	i = G
b:
	H = i
s:
	if H&1 != 0 {
		goto t
	}
	I = 25637984
u:
	ax = *(*int32)(unsafe.Add(a, uint32(I)))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = ax
	K = ay
	goto i
q:
	C = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if C == 0 {
		goto v
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g)+288))
	t = aw
	u = C - 1
w:
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	E = base.B2i32(D == b)
	if D == b {
		i = E
		goto b
	}
	if u != 0 {
		t = t + 4
		u = u - 1
		goto w
	}
	i = E
	goto b
v:
	H = 0
	goto s
t:
	I = 25637860
	goto u
k:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aE&1 != 0 {
		goto x
	}
	Q = j
y:
	k = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	R = base.B2i32(k == c)
	if k == c {
		l = R
		goto c
	}
	if k != 0 {
		Q = k
		goto y
	}
	l = R
c:
	S = l
z:
	if S&1 != 0 {
		goto A
	}
	T = 25637984
B:
	aG = *(*int32)(unsafe.Add(a, uint32(T)))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = aG
	V = aH
	goto l
x:
	N = *(*int32)(unsafe.Add(a, uint32(j)+272))
	if N == 0 {
		goto C
	}
	aF = *(*int32)(unsafe.Add(a, uint32(j)+288))
	v = aF
	w = N - 1
D:
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	P = base.B2i32(O == c)
	if O == c {
		l = P
		goto c
	}
	if w != 0 {
		v = v + 4
		w = w - 1
		goto D
	}
	l = P
	goto c
C:
	S = 0
	goto z
A:
	T = 25637860
	goto B
m:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aL&1 != 0 {
		goto E
	}
	ab = n
F:
	o = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ac = base.B2i32(o == d)
	if o == d {
		p = ac
		goto d
	}
	if o != 0 {
		ab = o
		goto F
	}
	p = ac
d:
	ad = p
G:
	if ad&1 != 0 {
		goto H
	}
	ae = 25637984
I:
	aN = *(*int32)(unsafe.Add(a, uint32(ae)))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	af = aN
	ag = aO
	goto n
E:
	Y = *(*int32)(unsafe.Add(a, uint32(n)+272))
	if Y == 0 {
		goto J
	}
	aM = *(*int32)(unsafe.Add(a, uint32(n)+288))
	x = aM
	y = Y - 1
K:
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	aa = base.B2i32(Z == d)
	if Z == d {
		p = aa
		goto d
	}
	if y != 0 {
		x = x + 4
		y = y - 1
		goto K
	}
	p = aa
	goto d
J:
	ad = 0
	goto G
H:
	ae = 25637860
	goto I
o:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aU&1 != 0 {
		goto L
	}
	al = q
M:
	r = *(*int32)(unsafe.Add(a, uint32(al)+8))
	am = base.B2i32(r == e)
	if r == e {
		s = am
		goto e
	}
	if r != 0 {
		al = r
		goto M
	}
	s = am
e:
	an = s
N:
	if an&1 != 0 {
		goto O
	}
	ao = 25637984
P:
	aW = *(*int32)(unsafe.Add(a, uint32(ao)))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ap = aW
	aq = aX
	goto p
L:
	ai = *(*int32)(unsafe.Add(a, uint32(q)+272))
	if ai == 0 {
		goto Q
	}
	aV = *(*int32)(unsafe.Add(a, uint32(q)+288))
	z = aV
	A = ai - 1
R:
	aj = *(*int32)(unsafe.Add(a, uint32(z)))
	ak = base.B2i32(aj == e)
	if aj == e {
		s = ak
		goto e
	}
	if A != 0 {
		z = z + 4
		A = A - 1
		goto R
	}
	s = ak
	goto e
Q:
	an = 0
	goto N
O:
	ao = 25637860
	goto P
}
func Fn10110(m *base.Module, l0 int32) {
	a := m.M
	var e, f, c, I, J, k, K, L, l, h, n, N, o, p, q, r int32
	var b, s, t, g, u, v, w, x, i, y, z, A, B, j, C, D int32
	var E, d, F, G, H, O int32
	var P, Q, R int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(f)+20))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if I&1 == 0 {
		goto b
	}
c:
	k = e << 4
	K = *(*int32)(unsafe.Add(a, uint32(f)+44))
	L = *(*int32)(unsafe.Add(a, uint32(f)+60))
	l = K + L
	if c == l {
		goto d
	}
	p = l0 + k
	q = (l - c) << 4
	if c+1 == e {
		goto e
	}
	r = e - c
	b = p
	s = 0
	t = r & -2
f:
	g = b + q
	u = 40
	v = b + u
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(g+u))) = w
	x = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = x
	i = 32
	P = *(*int64)(unsafe.Add(a, uint32(b+i)))
	*(*int64)(unsafe.Add(a, uint32(g+i))) = P
	y = 24
	z = b + y
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(g+y))) = A
	B = 16
	Q = *(*int64)(unsafe.Add(a, uint32(b+B)))
	*(*int64)(unsafe.Add(a, uint32(g+B))) = Q
	*(*int32)(unsafe.Add(a, uint32(z))) = x
	j = A | (s | w)
	C = b - i
	D = t - 2
	if D != 0 {
		b = C
		s = j
		t = D
		goto f
	}
	if r&1 == 0 {
		H = j
		goto g
	}
	E = j
	d = C + 32
h:
	F = q + d
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = G
	R = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(F))) = R
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	H = E | G
g:
	if H&65280 == 0 {
		goto a
	}
i:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = O | 524288
a:
	return
b:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = J + c*28
	goto c
d:
	h = l0 + k + 41
	n = c - e
j:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if N != 0 {
		goto i
	}
	o = n + 1
	if o != 0 {
		h = h - 16
		n = o
		goto j
	}
	goto a
e:
	E = 0
	d = p + 32
	goto h
}
func Fn10205(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, h, i, w, j, x, y, z, A, d, b, e, B, k, C, l int32
	var D, E, F, f, G, n, H, o, I, J, K, L, p, N, q, O int32
	var P, r, s, Q, R, S, t, u, T, v, U, V, g int32
	_, _ = O, R
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + c
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + w
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if i != x {
		goto g
	}
	if uint32(i) < 4 {
		goto h
	}
	y = Fn11682(m, h, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = A
	b = y
b:
	e = l0 + d
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if B == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	l = C - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn11795(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + F
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if G == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	o = H - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn11795(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
d:
	K = *(*int32)(unsafe.Add(a, _consts[53]))
	if K != 0 {
		goto i
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if p != 18 {
		goto j
	}
	if b != 0 {
		goto k
	}
	O = 25491588
	P = *(*int32)(unsafe.Add(a, _consts[108]))
	r = P - 1
	*(*int32)(unsafe.Add(a, _consts[108])) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if r == 0 {
		goto l
	}
m:
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if Q == 1 {
		v = s
		goto e
	}
	g = s
f:
	return g
g:
	d = c
	b = 0
	goto b
h:
	d = c
	b = 1
	goto b
a:
	return 0
i:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	return L
e:
	U = Fn10119(m, l0, v)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = U
	goto f
n:
	if b == 0 {
		goto o
	}
	R = 25491588
	S = *(*int32)(unsafe.Add(a, _consts[108]))
	t = S - 1
	*(*int32)(unsafe.Add(a, _consts[108])) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if t == 0 {
		goto p
	}
q:
	T = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if T != 1 {
		g = u
		goto f
	}
	v = u
	goto e
j:
	if p == 34 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b != 0 {
		goto r
	}
	q = 2
s:
	*(*int32)(unsafe.Add(a, uint32(l0+N)+8)) = q
	return l1 + 28
r:
	q = 3
	goto s
k:
	return l1 + 56
l:
	*(*int32)(unsafe.Add(a, _consts[108])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto m
o:
	return l1 + 56
p:
	*(*int32)(unsafe.Add(a, _consts[108])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto q
}
func Fn10208(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, e, s, t, u, c, i, f, v, w, x, d, j, y, z, A int32
	var b, B, C, k, D, l, E, F, n, o, G, H, I, p, q, J int32
	var r, K, L, g int32
	_, _ = E, H
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + h
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch s {
	case 0:
		goto g
	default:
		c = e
	case 10:
		goto h
	}
b:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + i
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch v {
	case 0:
		goto i
	default:
		d = f
	case 10:
		goto j
	}
c:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if j != y {
		b = 0
		goto d
	}
	if uint32(j) < 4 {
		b = 1
		goto d
	}
	z = Fn11682(m, c, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	b = z
d:
	B = *(*int32)(unsafe.Add(a, _consts[53]))
	if B != 0 {
		goto k
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if k != 18 {
		goto l
	}
	if b != 0 {
		goto m
	}
	E = 25491588
	F = *(*int32)(unsafe.Add(a, _consts[108]))
	n = F - 1
	*(*int32)(unsafe.Add(a, _consts[108])) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if n == 0 {
		goto n
	}
o:
	G = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if G == 1 {
		r = o
		goto e
	}
	g = o
f:
	return g
h:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	c = u + 8
	goto b
g:
	Fn10097(m, h, l0)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		c = 25636024
		goto b
	}
a:
	return 0
j:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	d = x + 8
	goto c
i:
	Fn10097(m, i, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 25636024
	goto c
k:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	return C
e:
	K = Fn10119(m, l0, r)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = K
	goto f
p:
	if b == 0 {
		goto q
	}
	H = 25491588
	I = *(*int32)(unsafe.Add(a, _consts[108]))
	p = I - 1
	*(*int32)(unsafe.Add(a, _consts[108])) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if p == 0 {
		goto r
	}
s:
	J = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if J != 1 {
		g = q
		goto f
	}
	r = q
	goto e
l:
	if k == 34 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b != 0 {
		goto t
	}
	l = 2
u:
	*(*int32)(unsafe.Add(a, uint32(l0+D)+8)) = l
	return l1 + 28
t:
	l = 3
	goto u
m:
	return l1 + 56
n:
	*(*int32)(unsafe.Add(a, _consts[108])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto o
q:
	return l1 + 56
r:
	*(*int32)(unsafe.Add(a, _consts[108])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto s
}
func Fn10214(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, e, s, t, u, c, i, f, v, w, x, d, j, y, z, A int32
	var b, B, C, k, D, l, E, F, n, o, G, H, I, p, q, J int32
	var r, K, L, g int32
	_, _ = E, H
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + h
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch s {
	case 0:
		goto g
	default:
		c = e
	case 10:
		goto h
	}
b:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + i
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch v {
	case 0:
		goto i
	default:
		d = f
	case 10:
		goto j
	}
c:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if j != y {
		b = 1
		goto d
	}
	if uint32(j) < 4 {
		b = 0
		goto d
	}
	z = Fn11682(m, c, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	b = z ^ 1
d:
	B = *(*int32)(unsafe.Add(a, _consts[53]))
	if B != 0 {
		goto k
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if k != 18 {
		goto l
	}
	if b != 0 {
		goto m
	}
	E = 25491588
	F = *(*int32)(unsafe.Add(a, _consts[108]))
	n = F - 1
	*(*int32)(unsafe.Add(a, _consts[108])) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if n == 0 {
		goto n
	}
o:
	G = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if G == 1 {
		r = o
		goto e
	}
	g = o
f:
	return g
h:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	c = u + 8
	goto b
g:
	Fn10097(m, h, l0)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		c = 25636024
		goto b
	}
a:
	return 0
j:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	d = x + 8
	goto c
i:
	Fn10097(m, i, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 25636024
	goto c
k:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	return C
e:
	K = Fn10119(m, l0, r)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = K
	goto f
p:
	if b == 0 {
		goto q
	}
	H = 25491588
	I = *(*int32)(unsafe.Add(a, _consts[108]))
	p = I - 1
	*(*int32)(unsafe.Add(a, _consts[108])) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if p == 0 {
		goto r
	}
s:
	J = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if J != 1 {
		g = q
		goto f
	}
	r = q
	goto e
l:
	if k == 34 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b != 0 {
		goto t
	}
	l = 2
u:
	*(*int32)(unsafe.Add(a, uint32(l0+D)+8)) = l
	return l1 + 28
t:
	l = 3
	goto u
m:
	return l1 + 56
n:
	*(*int32)(unsafe.Add(a, _consts[108])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto o
q:
	return l1 + 56
r:
	*(*int32)(unsafe.Add(a, _consts[108])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto s
}
func Fn10219(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, C, b, p, q, D, E, F, r, G, H, d, e, I, J, g int32
	var K, s, h, i, j, t, u, v, k, w, l, L, N, f, O, x int32
	var P, y, Q, R, S, T, U, V, z, A, W, X, Y, B int32
	var Z, aa, ab, ac, n, o float64
	_ = U
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + C
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if p != 4 {
		goto j
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if q != 4 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if E != F {
		goto c
	}
f:
	U = 25491588
	V = *(*int32)(unsafe.Add(a, _consts[108]))
	z = V - 1
	*(*int32)(unsafe.Add(a, _consts[108])) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if z == 0 {
		goto l
	}
m:
	W = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if W != 1 {
		B = A
		goto g
	}
	X = Fn10119(m, l0, A)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return X
g:
	return B
b:
	S = Fn10216(m, l0, l1, b, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	B = S
	goto g
c:
	return l1 + 56
n:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if H != 6 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == e {
		f = 1
		goto d
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if I <= 57 {
		goto o
	}
p:
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if g != K {
		f = 0
		goto d
	}
	s = 16
	h = 0
	if g == h {
		l = h
		goto h
	}
	i = d + s
	j = e + s
	t = g
q:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if u == v {
		goto r
	}
	l = u - v
h:
	f = base.B2i32(l == 0)
d:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if O == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	y = P - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
i:
	if f != 0 {
		goto f
	}
	goto c
e:
	if base.F64_eq(o, n) != 0 {
		goto f
	}
	goto c
s:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if r != 5 {
		goto t
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)))
	ac = *(*float64)(unsafe.Add(a, uint32(c)))
	n = ab
	o = ac
	goto e
j:
	switch p - 5 {
	case 0:
		goto s
	case 1:
		goto n
	default:
		goto b
	}
k:
	if q != 5 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = *(*float64)(unsafe.Add(a, uint32(c)))
	n = base.F64_convert_i32_s(D)
	o = Z
	goto e
t:
	if r != 4 {
		goto b
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	n = aa
	o = base.F64_convert_i32_s(G)
	goto e
u:
	L = Fn11707(m, d, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = L
	goto d
o:
	J = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if J < 58 {
		goto u
	}
	goto p
r:
	k = 1
	w = t - k
	if w != 0 {
		i = i + k
		j = j + k
		t = w
		goto q
	}
	l = h
	goto h
a:
	return 0
l:
	*(*int32)(unsafe.Add(a, _consts[108])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto m
}
func Fn10250(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, s, b, t, u, c, d, v, w, x, f, y, g, z, A, B int32
	var C, h, D, i, E, F, G, H, j, I, k, J, K, l, n, L int32
	var N, O, o, p, P, q, Q, R, e int32
	_, _ = J, N
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto f
	}
	b = l2
g:
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t == 0 {
		goto h
	}
	c = l3
i:
	d = Fn11676(m, b, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if w&6 == 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if x == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	g = y - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if B&6 == 0 {
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if C == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	i = D - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11795(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	G = *(*int32)(unsafe.Add(a, _consts[53]))
	if G != 0 {
		goto j
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if j != 18 {
		goto k
	}
	if d < 0 {
		goto l
	}
	J = 25491588
	K = *(*int32)(unsafe.Add(a, _consts[108]))
	l = K - 1
	*(*int32)(unsafe.Add(a, _consts[108])) = l
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if l == 0 {
		goto m
	}
n:
	L = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if L == 1 {
		q = n
		goto d
	}
	e = n
e:
	return e
f:
	Fn10091(m, l0)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		b = 25636024
		goto g
	}
a:
	return 0
h:
	Fn10093(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = 25636024
	goto i
j:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	return H
d:
	Q = Fn10119(m, l0, q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	e = Q
	goto e
o:
	if 0 <= d {
		goto p
	}
	N = 25491588
	O = *(*int32)(unsafe.Add(a, _consts[108]))
	o = O - 1
	*(*int32)(unsafe.Add(a, _consts[108])) = o
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if o == 0 {
		goto q
	}
r:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if P != 1 {
		e = p
		goto e
	}
	q = p
	goto d
k:
	if j == 34 {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d < 0 {
		goto s
	}
	k = 2
t:
	*(*int32)(unsafe.Add(a, uint32(l0+I)+8)) = k
	return l1 + 28
s:
	k = 3
	goto t
l:
	return l1 + 56
m:
	*(*int32)(unsafe.Add(a, _consts[108])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto n
p:
	return l1 + 56
q:
	*(*int32)(unsafe.Add(a, _consts[108])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto r
}
func Fn10261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, s, b, t, u, c, d, v, w, x, f, y, g, z, A, B int32
	var C, h, D, i, E, F, G, H, j, I, k, J, K, l, n, L int32
	var N, O, o, p, P, q, Q, R, e int32
	_, _ = J, N
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto f
	}
	b = l2
g:
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t == 0 {
		goto h
	}
	c = l3
i:
	d = Fn11676(m, b, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if w&6 == 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if x == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	g = y - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if B&6 == 0 {
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if C == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	i = D - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11795(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	G = *(*int32)(unsafe.Add(a, _consts[53]))
	if G != 0 {
		goto j
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if j != 18 {
		goto k
	}
	if d <= 0 {
		goto l
	}
	J = 25491588
	K = *(*int32)(unsafe.Add(a, _consts[108]))
	l = K - 1
	*(*int32)(unsafe.Add(a, _consts[108])) = l
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if l == 0 {
		goto m
	}
n:
	L = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if L == 1 {
		q = n
		goto d
	}
	e = n
e:
	return e
f:
	Fn10091(m, l0)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		b = 25636024
		goto g
	}
a:
	return 0
h:
	Fn10093(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = 25636024
	goto i
j:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	return H
d:
	Q = Fn10119(m, l0, q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	e = Q
	goto e
o:
	if 0 < d {
		goto p
	}
	N = 25491588
	O = *(*int32)(unsafe.Add(a, _consts[108]))
	o = O - 1
	*(*int32)(unsafe.Add(a, _consts[108])) = o
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if o == 0 {
		goto q
	}
r:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if P != 1 {
		e = p
		goto e
	}
	q = p
	goto d
k:
	if j == 34 {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d <= 0 {
		goto s
	}
	k = 2
t:
	*(*int32)(unsafe.Add(a, uint32(l0+I)+8)) = k
	return l1 + 28
s:
	k = 3
	goto t
l:
	return l1 + 56
m:
	*(*int32)(unsafe.Add(a, _consts[108])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto n
p:
	return l1 + 56
q:
	*(*int32)(unsafe.Add(a, _consts[108])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto r
}
func Fn10332(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, B, i, j, C, D, d, k, l, n, o, E, F, f, p, G int32
	var g, H, I, J, b, q, K, L, r, N, O, c, P, Q, R, s int32
	var S, T, t, u, v, U, h, w, V, e, W, x, y, z, X, Y int32
	var Z int64
	A = m.G0
	m.G0 = A - 32
	B = m.G0
	if B < 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	j = l0 + i
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if C == 0 {
		goto g
	}
	d = j
h:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + l
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if o == 0 {
		goto i
	}
	f = n
	p = o
j:
	if p&255 == 6 {
		goto k
	}
	g = Fn11641(m, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if g != 0 {
		b = g
		q = g
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if I&6 == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = J
	z = 0
l:
	*(*int32)(unsafe.Add(a, uint32(l0+y)+8)) = z
b:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = m.G0
	m.G0 = Y + 32
	return X + 56
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10097(m, i, l0)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		d = 25636024
		goto h
	}
a:
	return 0
i:
	Fn10097(m, l, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	f = 25636024
	p = F
	goto j
d:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if K == 10 {
		goto m
	}
	r = d
n:
	N = *(*int32)(unsafe.Add(a, uint32(k)+20))
	O = *(*int32)(unsafe.Add(a, uint32(N)+24))
	c = m.T0[O].(func(*base.Module, int32, int32, int32, int32) int32)(m, k, q, r, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Q&64 != 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	s = R - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto c
	}
	Fn9438(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
c:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if T == 0 {
		goto b
	}
	if c == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t&65280 == 0 {
		e = c
		goto e
	}
	if t&255 == 10 {
		goto o
	}
	h = c
p:
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	V = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = V + 1
	e = h
e:
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0+x))) = Z
	y = x
	z = W
	goto l
k:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	b = 0
	q = G
	goto d
m:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	r = L + 8
	goto n
o:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = u + 8
	U = int32(*(*uint8)(unsafe.Add(a, uint32(u)+17)))
	if U == 0 {
		e = v
		goto e
	}
	h = v
	goto p
}
func Fn10430(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, q, r, h, i, s, b, j, t, k, l, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, c, H, I, J, K, n, L int32
	var o, N, O, d int32
	var e, P, p float64
	_, _ = q, J
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g == 3 {
		goto g
	}
	if uint32(g) <= 3 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = f
i:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if j != 10 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	b = C + 8
	goto i
g:
	return l1 + 28
c:
	return d
d:
	N = Fn10119(m, l0, o)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto e
	}
	d = N
	goto c
h:
	q = 25491588
	r = *(*int32)(unsafe.Add(a, _consts[108]))
	h = r - 1
	*(*int32)(unsafe.Add(a, _consts[108])) = h
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 0 {
		goto k
	}
l:
	s = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if s == 1 {
		o = i
		goto d
	}
	d = i
	goto c
k:
	*(*int32)(unsafe.Add(a, _consts[108])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto l
f:
	H = *(*int32)(unsafe.Add(a, _consts[53]))
	if H != 0 {
		goto m
	}
	J = 25491588
	K = *(*int32)(unsafe.Add(a, _consts[108]))
	n = K - 1
	*(*int32)(unsafe.Add(a, _consts[108])) = n
	if n == 0 {
		goto n
	}
o:
	L = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if L != 1 {
		d = c
		goto c
	}
	o = c
	goto d
a:
	c = l1 + 28
	goto f
b:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = G
	goto f
p:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if F != 0 {
		goto a
	}
	goto b
q:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+24))
	if E == 0 {
		goto b
	}
	goto a
j:
	switch j - 3 {
	case 0:
		goto a
	case 1:
		goto p
	case 2:
		goto r
	case 3:
		goto s
	case 4:
	case 5:
		goto t
	case 6:
		goto u
	default:
		goto b
	}
	goto q
u:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if B != 0 {
		goto a
	}
	goto b
t:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)+72))
	if x == 3283 {
		goto a
	}
	y = Fn11660(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto e
	}
	if y != 0 {
		goto a
	}
	goto b
s:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if 1 < uint32(l) {
		goto a
	}
	if l == 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if u != 48 {
		goto a
	}
	goto b
r:
	e = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(e, e) != 0 {
		goto v
	}
	p = e
w:
	if base.F64_ne(p, float64(0)) != 0 {
		goto a
	}
	goto b
v:
	Fn11636(m, 18)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		P = *(*float64)(unsafe.Add(a, uint32(b)))
		p = P
		goto w
	}
e:
	return 0
m:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	return I
n:
	*(*int32)(unsafe.Add(a, _consts[108])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto o
}
func Fn10433(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, q, r, h, i, s, b, j, t, k, l, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, c, H, I, J, K, n, L int32
	var o, N, O, d int32
	var e, P, p float64
	_, _ = q, J
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g == 3 {
		goto g
	}
	if uint32(g) <= 3 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = f
i:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if j != 10 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	b = C + 8
	goto i
c:
	return d
d:
	N = Fn10119(m, l0, o)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto e
	}
	d = N
	goto c
g:
	q = 25491588
	r = *(*int32)(unsafe.Add(a, _consts[108]))
	h = r - 1
	*(*int32)(unsafe.Add(a, _consts[108])) = h
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 0 {
		goto k
	}
l:
	s = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if s == 1 {
		o = i
		goto d
	}
	d = i
	goto c
k:
	*(*int32)(unsafe.Add(a, _consts[108])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto l
h:
	return l1 + 28
f:
	H = *(*int32)(unsafe.Add(a, _consts[53]))
	if H != 0 {
		goto m
	}
	J = 25491588
	K = *(*int32)(unsafe.Add(a, _consts[108]))
	n = K - 1
	*(*int32)(unsafe.Add(a, _consts[108])) = n
	if n == 0 {
		goto n
	}
o:
	L = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if L != 1 {
		d = c
		goto c
	}
	o = c
	goto d
a:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = G
	goto f
b:
	c = l1 + 28
	goto f
p:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if F != 0 {
		goto a
	}
	goto b
q:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+24))
	if E == 0 {
		goto b
	}
	goto a
j:
	switch j - 3 {
	case 0:
		goto a
	case 1:
		goto p
	case 2:
		goto r
	case 3:
		goto s
	case 4:
	case 5:
		goto t
	case 6:
		goto u
	default:
		goto b
	}
	goto q
u:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if B != 0 {
		goto a
	}
	goto b
t:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)+72))
	if x == 3283 {
		goto a
	}
	y = Fn11660(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto e
	}
	if y != 0 {
		goto a
	}
	goto b
s:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if 1 < uint32(l) {
		goto a
	}
	if l == 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if u != 48 {
		goto a
	}
	goto b
r:
	e = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(e, e) != 0 {
		goto v
	}
	p = e
w:
	if base.F64_ne(p, float64(0)) != 0 {
		goto a
	}
	goto b
v:
	Fn11636(m, 18)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		P = *(*float64)(unsafe.Add(a, uint32(b)))
		p = P
		goto w
	}
e:
	return 0
m:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	return I
n:
	*(*int32)(unsafe.Add(a, _consts[108])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto o
}
func Fn10874(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, F, n, G, H, I, o, p, J, K, g, L, N, O, b, P int32
	var d, Q, q, R, h, i, r, s, t, e, u, f, v, c, S, j int32
	var T, w, U, x, V, W, X, Y, y, Z, z, aa, ab, A, B, ac int32
	var ad, ae, C, D, af, E, ag, ah, k int32
	_, _ = aa, ad
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + F
	G = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if G != 8 {
		c = l
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	o = *(*int32)(unsafe.Add(a, uint32(H+I)))
	if o == 0 {
		goto g
	}
	b = o
h:
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	d = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if b == d {
		goto i
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if Q&1 != 0 {
		goto j
	}
	t = d
k:
	e = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = base.B2i32(e == b)
	if e == b {
		f = u
		goto b
	}
	if e != 0 {
		t = e
		goto k
	}
	f = u
b:
	v = f
l:
	c = v
a:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + S
	T = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if T == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	U = *(*int32)(unsafe.Add(a, uint32(w)))
	x = U - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn11795(m, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
d:
	X = *(*int32)(unsafe.Add(a, _consts[53]))
	if X != 0 {
		goto m
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if y != 18 {
		goto n
	}
	if c != 0 {
		goto o
	}
	aa = 25491588
	ab = *(*int32)(unsafe.Add(a, _consts[108]))
	A = ab - 1
	*(*int32)(unsafe.Add(a, _consts[108])) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if A == 0 {
		goto p
	}
q:
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if ac == 1 {
		E = B
		goto e
	}
	k = B
f:
	return k
g:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	K = *(*int32)(unsafe.Add(a, uint32(p)+16))
	g = Fn10036(m, J, K, 128)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	if g == 0 {
		c = l
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(N+O))) = g
	b = g
	goto h
c:
	return 0
i:
	c = 1
	goto a
j:
	q = *(*int32)(unsafe.Add(a, uint32(d)+272))
	if q == 0 {
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+288))
	h = R
	i = q - 1
s:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	s = base.B2i32(r == b)
	if r == b {
		f = s
		goto b
	}
	if i != 0 {
		h = h + 4
		i = i - 1
		goto s
	}
	f = s
	goto b
r:
	v = 0
	goto l
m:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	return Y
e:
	ag = Fn10119(m, l0, E)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	k = ag
	goto f
t:
	if c == 0 {
		goto u
	}
	ad = 25491588
	ae = *(*int32)(unsafe.Add(a, _consts[108]))
	C = ae - 1
	*(*int32)(unsafe.Add(a, _consts[108])) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if C == 0 {
		goto v
	}
w:
	af = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if af != 1 {
		k = D
		goto f
	}
	E = D
	goto e
n:
	if y == 34 {
		goto t
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto x
	}
	z = 2
y:
	*(*int32)(unsafe.Add(a, uint32(l0+Z)+8)) = z
	return l1 + 28
x:
	z = 3
	goto y
o:
	return l1 + 56
p:
	*(*int32)(unsafe.Add(a, _consts[108])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto q
u:
	return l1 + 56
v:
	*(*int32)(unsafe.Add(a, _consts[108])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto w
}
func Fn10899(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, v, w, d, f, g, x, h, i, y, j, k, z, A, B int32
	var C, D, E, F, b, G, H, l, I, n, J, K, o, p, L, N int32
	var O, q, r, P, s, Q, R, e, c, S int32
	_, _ = J, N
	t = m.G0
	m.G0 = t - 32
	u = m.G0
	if u < 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + w
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if f != 8 {
		goto g
	}
	h = d
h:
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	y = *(*int32)(unsafe.Add(a, uint32(v)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	k = j & 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	A = *(*int32)(unsafe.Add(a, uint32(i)+20))
	B = *(*int32)(unsafe.Add(a, uint32(A)+40))
	C = m.T0[B].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, y, k, z+j&-2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	b = C ^ k
c:
	G = *(*int32)(unsafe.Add(a, _consts[53]))
	if G != 0 {
		goto i
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if l != 18 {
		goto j
	}
	if b != 0 {
		goto k
	}
	J = 25491588
	K = *(*int32)(unsafe.Add(a, _consts[108]))
	o = K - 1
	*(*int32)(unsafe.Add(a, _consts[108])) = o
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if o == 0 {
		goto l
	}
m:
	L = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if L == 1 {
		s = p
		goto d
	}
	e = p
e:
	c = e
a:
	S = m.G0
	m.G0 = S + 32
	return c
f:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b = F & 1
	goto c
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b = E & 1
	goto c
g:
	if f != 10 {
		goto n
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if x != 8 {
		goto o
	}
	h = g + 8
	goto h
b:
	return 0
i:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = H
	goto a
d:
	Q = Fn10119(m, l0, s)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	e = Q
	goto e
p:
	if b == 0 {
		goto q
	}
	N = 25491588
	O = *(*int32)(unsafe.Add(a, _consts[108]))
	q = O - 1
	*(*int32)(unsafe.Add(a, _consts[108])) = q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if q == 0 {
		goto r
	}
s:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if P != 1 {
		e = r
		goto e
	}
	s = r
	goto d
j:
	if l == 34 {
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b != 0 {
		goto t
	}
	n = 2
u:
	*(*int32)(unsafe.Add(a, uint32(l0+I)+8)) = n
	c = l1 + 28
	goto a
t:
	n = 3
	goto u
k:
	c = l1 + 56
	goto a
l:
	*(*int32)(unsafe.Add(a, _consts[108])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto m
q:
	c = l1 + 56
	goto a
r:
	*(*int32)(unsafe.Add(a, _consts[108])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto s
}
func Fn11000(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, b, f, S, T, U, d, V, s, W, X, Y, t, u, v, w int32
	var Z, k, l, x, aa, y, ab, z, ac, e, A, ad, ae, n, o, af int32
	var B, p, C, g, h, ag, D, ah, ai, E, q, F, r, i, aj, G int32
	var ak, al, j, am, an, H, ao, ap, aq, ar, as, at, au, I, av, aw int32
	var J, K, ax, L, N, ay, az, aA, O, c, P, aB, aC, Q, aD, aE int32
	_ = ad
	R = m.G0
	b = R - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch S - 7 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if J == 10 {
		goto l
	}
	L = f
	N = J
m:
	switch N&255 - 2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto r
	case 5:
		goto s
	case 6:
		goto t
	case 7:
		goto u
	case 8, 9, 13, 15:
		goto v
	case 10:
		goto w
	case 11:
		goto x
	case 12:
		goto y
	case 14:
		goto z
	case 16:
		goto A
	case 17:
		goto B
	default:
		O = 8710061
	}
C:
	c = O
a:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	if aw != 0 {
		goto D
	}
	P = 8456438
E:
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	Fn11871(m, 8677385, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
c:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = l0 + aC
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = 4
	aD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = b + 32
	return aE + 28
j:
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	V = *(*int32)(unsafe.Add(a, uint32(d)+20))
	s = *(*int32)(unsafe.Add(a, uint32(V)+76))
	if s == 0 {
		goto e
	}
	W = m.T0[s].(func(*base.Module, int32, int32) int32)(m, d, b+28)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, _consts[53]))
	if Y == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto c
i:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = U
	goto c
e:
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	v = *(*int32)(unsafe.Add(a, _consts[111]))
	w = *(*int32)(unsafe.Add(a, uint32(u)+272))
	if w == t {
		goto F
	}
	Z = *(*int32)(unsafe.Add(a, uint32(u)+288))
	k = Z
	l = w - 1
G:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	aa = base.B2i32(x == v)
	if x == v {
		goto H
	}
	if l != 0 {
		k = k + 4
		l = l - 1
		goto G
	}
H:
	y = aa
I:
	if y == 0 {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+16))
	z = ab + 44
	ac = *(*int32)(unsafe.Add(a, _consts[88]))
	e = *(*int32)(unsafe.Add(a, uint32(ac)+304))
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if A == 0 {
		goto J
	}
	n = A
K:
	o = *(*int32)(unsafe.Add(a, uint32(z)+16))
	af = *(*int32)(unsafe.Add(a, uint32(z)+12))
	B = *(*int32)(unsafe.Add(a, uint32(o+(af|n)<<2)))
	if B == -1 {
		goto L
	}
	p = B + o
	C = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if C == e {
		r = p
		goto f
	}
	g = p
	h = C
M:
	ag = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if ag != n {
		goto d
	}
	if h == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if D != ah {
		goto d
	}
	ai = Fn27942(m, h+16, e+16, D)
	a = m.M
	if ai == 0 {
		r = g
		goto f
	}
d:
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if E == -1 {
		goto N
	}
	q = E + o
	F = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if F != e {
		g = q
		h = F
		goto M
	}
	r = q
f:
	i = r
g:
	if i != 0 {
		goto O
	}
	G = t
P:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ak + 1
	al = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = 0
	Fn10032(m, G, d, al, b+8, j, j, j, j)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	H = an - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H == 0 {
		goto Q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ap&-1008 != 0 {
		goto h
	}
	Fn11207(m, d)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
h:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if ar == 4 {
		goto R
	}
	at = Fn11633(m, b+8, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	I = at
S:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	Fn11796(m, b+8)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		goto c
	}
b:
	return 0
F:
	y = 0
	goto I
J:
	ad = Fn11765(m, e)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(e)+8))
	n = ae
	goto K
L:
	i = 0
	goto g
N:
	i = 0
	goto g
O:
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	G = aj
	goto P
Q:
	Fn11591(m, d)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	goto h
R:
	as = *(*int32)(unsafe.Add(a, uint32(b)+8))
	I = as
	goto S
A:
	O = 8704188
	goto C
o:
	c = 8779819
	goto a
n:
	c = 8799752
	goto a
v:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	c = 8493834
	goto a
z:
	c = 8894789
	goto a
y:
	c = 8890053
	goto a
s:
	c = 8414624
	goto a
x:
	c = 8837936
	goto a
w:
	c = 8838188
	goto a
u:
	c = 8868385
	goto a
r:
	c = 8757634
	goto a
q:
	c = 8493975
	goto a
p:
	c = 8459706
	goto a
t:
	ay = *(*int32)(unsafe.Add(a, uint32(L)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+4))
	c = aA + 16
	goto a
l:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(K)+16)))
	L = K + 8
	N = ax
	goto m
D:
	P = 8768677
	goto E
}
func Fn11047(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, b, i, j, A, k, B, C, D, E, F, G, H, o, I, p int32
	var J, K, L, d, N, O, e, P, Q, f, q, r, R, S, g, c int32
	var T, U, s, t, V, h, u, W, l, X, v, Y, Z, w, x, y int32
	var aa, ab, n int32
	z = m.G0
	b = z - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	A = *(*int32)(unsafe.Add(a, uint32(i)+4))
	k = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k&65280 != 0 {
		goto h
	}
i:
	if k&255 != 11 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	F = Fn10028(m, b, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto d
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if H == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	p = I - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
e:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = L
f:
	m.G0 = b + 32
	return n
h:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = C + 1
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2147483392
	d = *(*int32)(unsafe.Add(a, uint32(B)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if N&64 == 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	e = Fn9946(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if e == 0 {
		goto l
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if q&6 != 0 {
		goto m
	}
	if q == 1 {
		goto n
	}
	r = l0 + f
	R = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if R != 0 {
		g = r
		goto b
	}
	Fn10097(m, f, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	g = 25636024
b:
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if T&64 == 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = c
	s = 10
	if c == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if t == 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h = V
	u = t << 4
q:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	if W == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	X = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if X != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if Y != s {
		goto c
	}
	Z = Fn27942(m, v+16, 8912993, s)
	a = m.M
	if Z == 0 {
		y = l
		goto r
	}
c:
	w = 16
	x = u - w
	if x != 0 {
		h = h + w
		u = x
		goto q
	}
g:
	y = 0
r:
	if y != 0 {
		goto s
	}
t:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = ab + 56
	goto f
a:
	return 0
j:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
	goto k
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = Q + 56
	goto f
m:
	g = l0 + f
	goto b
n:
	g = f
	goto b
o:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
	goto p
s:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aa | 4
	goto t
}
func Fn11480(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, b, h, i, j, k, l, n, o, p, q, r, s, t, u int32
	var v, w, x, y, z, e, A, c, B, C int32
	var D, E, F, G, H, I, J, K, L, f, N, O, P, Q, R int64
	_, _, _, _, _, _ = i, j, k, n, o, q
	d = 0
	g = m.G0
	b = g - 176
	m.G0 = b
	Fn11754(m, b, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, _consts[112]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, _consts[113]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	F = *(*int64)(unsafe.Add(a, _consts[114]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	i = 25640724
	G = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = G
	H = *(*int64)(unsafe.Add(a, _consts[116]))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = H
	*(*int32)(unsafe.Add(a, _consts[117])) = 0
	*(*int64)(unsafe.Add(a, _consts[118])) = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = 4
	I = *(*int64)(unsafe.Add(a, _consts[119]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	j = 25640760
	J = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	*(*int32)(unsafe.Add(a, _consts[121])) = 0
	*(*int64)(unsafe.Add(a, _consts[122])) = 0
	*(*int32)(unsafe.Add(a, _consts[120])) = 8
	k = 25640756
	l = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
	n = 25640748
	K = *(*int64)(unsafe.Add(a, _consts[124]))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = K
	o = 25640740
	L = *(*int64)(unsafe.Add(a, _consts[125]))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = L
	p = 0
	*(*uint8)(unsafe.Add(a, _consts[123])) = uint8(p)
	f = 0
	*(*int64)(unsafe.Add(a, _consts[124])) = f
	*(*int64)(unsafe.Add(a, _consts[125])) = f
	q = 25635604
	N = *(*int64)(unsafe.Add(a, _consts[126]))
	*(*int32)(unsafe.Add(a, _consts[126])) = 0
	r = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = r
	s = *(*int32)(unsafe.Add(a, _consts[128]))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	t = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = t
	O = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	P = *(*int64)(unsafe.Add(a, _consts[131]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	Q = *(*int64)(unsafe.Add(a, _consts[132]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	R = *(*int64)(unsafe.Add(a, _consts[133]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	u = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = base.I64_rotl(N, int64(32))
	v = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = v
	w = Fn11475(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		goto c
	}
	Fn11345(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[135]))
	if e == 0 {
		c = d
		goto b
	}
	Fn9438(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[135])) = 0
	c = d
b:
	Fn11761(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn11468(m, b+40)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		m.G0 = b + 176
		return c
	}
a:
	return 0
c:
	Fn11856(m, 3, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = -1
	goto b
}
func Fn11773(m *base.Module, l0 int32) int32 {
	a := m.M
	var aj, h, l, C, D, o, E, b, F, G, H, ak, al, am, an, ao int32
	var ap, aq, ar, e, I, J, K, p, c, L, d, as, q, N, at, r int32
	var O, au, s, P, av, t, Q, aw, u, R, ax, S, T, ay, U, V int32
	var n, W, az, X, Y, v, aA, i, w, aB, x, y, z, Z, aa, ab int32
	var A, ac, B, ad, ae, aC, af, aD, j, f, aE, ag, ah, aF, g, ai int32
	var aG, aH, k int32
	_ = aG
	aj = m.G0
	h = aj - 16
	m.G0 = h
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l&64 != 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if C == 0 {
		goto l
	}
	n = C
m:
	W = *(*int32)(unsafe.Add(a, _consts[136]))
	az = *(*int32)(unsafe.Add(a, _consts[137]))
	X = *(*int32)(unsafe.Add(a, uint32(W+(az|n)<<2)))
	if X != -1 {
		goto n
	}
o:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 2 <= uint32(ae) {
		goto p
	}
	g = l0
	ai = l
q:
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ai | 320
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	aG = Fn11284(m, 25641180, g, h)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	k = g
a:
	m.G0 = h + 16
	return k
k:
	k = l0
	goto a
l:
	D = l0 + 16
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = 5381
	if 8 <= uint32(o) {
		goto r
	}
	c = D
	L = o
	d = E
s:
	switch L - 1 {
	case 0:
		S = c
		T = d
		goto c
	case 1:
		u = c
		R = d
		goto d
	case 2:
		t = c
		Q = d
		goto e
	case 3:
		s = c
		P = d
		goto f
	case 4:
		r = c
		O = d
		goto g
	case 5:
		q = c
		N = d
		goto h
	case 6:
		goto t
	default:
		U = d
	}
u:
	V = U | -2147483648
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = V
	n = V
	goto m
r:
	b = D
	F = o
	G = E
v:
	H = 7
	ak = int32(*(*int8)(unsafe.Add(a, uint32(b+H))))
	al = int32(*(*int8)(unsafe.Add(a, uint32(b+6))))
	am = int32(*(*int8)(unsafe.Add(a, uint32(b+5))))
	an = int32(*(*int8)(unsafe.Add(a, uint32(b+4))))
	ao = int32(*(*int8)(unsafe.Add(a, uint32(b+3))))
	ap = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	aq = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	ar = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	e = 33
	I = ak + (al+(am+(an+(ao+(ap+(aq+(ar+G*e)*e)*e)*e)*e)*e)*e)*e
	J = 8
	K = b + J
	p = F - J
	if uint32(H) < uint32(p) {
		b = K
		F = p
		G = I
		goto v
	}
	c = K
	L = p
	d = I
	goto s
c:
	ay = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	U = ay + T*33
	goto u
d:
	ax = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	S = u + 1
	T = ax + R*33
	goto c
e:
	aw = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	u = t + 1
	R = aw + Q*33
	goto d
f:
	av = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	t = s + 1
	Q = av + P*33
	goto e
g:
	au = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	s = r + 1
	P = au + O*33
	goto f
h:
	at = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	r = q + 1
	O = at + N*33
	goto g
t:
	as = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	q = c + 1
	N = as + d*33
	goto h
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ae - 1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = Fn9436(m, j&-8+24)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	ag = f + 16
	if j != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	ah = l&512 | 150
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ah
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(j+ag))) = uint8(aF)
	g = f
	ai = ah
	goto q
y:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = aC - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = af
	if af != 0 {
		k = i
		goto a
	}
	if l&128 != 0 {
		goto z
	}
	Fn9438(m, l0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	k = i
	goto a
n:
	Y = X
A:
	v = Y + W
	aA = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if aA != n {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(v)+20))
	w = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if w != aB {
		goto i
	}
	x = 0
	if w == x {
		B = x
		goto j
	}
	y = i + 16
	z = l0 + 16
	Z = w
B:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aa == ab {
		goto C
	}
	B = aa - ab
j:
	if B == 0 {
		goto y
	}
i:
	ad = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if ad != -1 {
		Y = ad
		goto A
	}
	goto o
C:
	A = 1
	ac = Z - A
	if ac != 0 {
		y = y + A
		z = z + A
		Z = ac
		goto B
	}
	B = x
	goto j
z:
	Fn27978(m, l0)
	a = m.M
	k = i
	goto a
b:
	return 0
w:
	base.MemoryCopy(m, ag, l0+16, j)
	goto x
}
func Fn11947(m *base.Module) int32 {
	a := m.M
	var l, b, n, o, c, p, q, e, r, s, t, u, v, w, g, x int32
	var y, f, z, A, h, d, i, B, C, D, E, F, j, G, k int32
	var H, I int64
	_, _, _, _, _, _ = t, y, B, C, D, F
	l = m.G0
	b = l - 400
	m.G0 = b
	n = int32(*(*uint8)(unsafe.Add(a, _consts[138])))
	if n == 0 {
		goto c
	}
	G = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	k = G
d:
	m.G0 = b + 400
	return k
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 112
	Fn11252(m, 25663488, 8, 8703, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = Fn9436(m, 32)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 64424509440
	*(*int64)(unsafe.Add(a, uint32(c))) = 644245094401
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(q)
	H = *(*int64)(unsafe.Add(a, _consts[140]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = H
	I = *(*int64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, uint32(c)+23)) = I
	e = Fn9436(m, 24)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 48
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(s)
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(e))) = 644245094401
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = e
	t = Fn11283(m, 25663488, c, b+264)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if v&64 != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	g = w - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	Fn27978(m, c)
	a = m.M
b:
	x = 1
	*(*uint8)(unsafe.Add(a, _consts[138])) = uint8(x)
	y = 25709124
	f = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = f
	z = Fn12012(m, f, b+16, b+12)
	a = m.M
	A = *(*int32)(unsafe.Add(a, _consts[32]))
	h = base.B2i32(z != f) & base.B2i32(A == 53)
	if h != 0 {
		goto e
	}
	j = f
f:
	*(*uint8)(unsafe.Add(a, _consts[139])) = uint8(h)
	k = j
	goto d
a:
	return 0
e:
	base.MemoryFill(m, b+268, int32(0), int32(128))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 8704
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = d
	i = b + 264
	B = Fn12078(m, 10, i, d)
	a = m.M
	C = Fn12078(m, 15, i, d)
	a = m.M
	D = Fn12078(m, 13, d, b+128)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if E == d {
		goto g
	}
h:
	j = 1
	goto f
g:
	F = Fn12078(m, 13, b+264, 0)
	a = m.M
	goto h
}
func Fn12138(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, B, h, b, n, c, d, o, C, D, e, p, q, r, i, s int32
	var t, j, u, E, v, F, w, G, k, H, x, y, I, z, J, K int32
	var L, l, f, g, N int32
	A = m.G0
	m.G0 = A - 32
	B = m.G0
	if B < 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = h - b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(l1) <= uint32(n+c-d) {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(e-d) < uint32(l1) {
		goto g
	}
	if uint32(l1) < uint32(c) {
		goto h
	}
	i = l1 + d
	s = 100
	if uint32(e-s) < uint32(i) {
		goto i
	}
	t = i + s
j:
	j = t
k:
	u = j + 1
	if b == h {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, _consts[142]))
	k = m.T0[G].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if k == 0 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = I + 1
	if z == 0 {
		goto d
	}
	base.MemoryCopy(m, k, y, z)
d:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[K].(func(*base.Module, int32))(m, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	l = k
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
o:
	f = 0
b:
	g = f
c:
	N = m.G0
	m.G0 = N + 32
	return g
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	o = d + 1
	if o != 0 {
		goto p
	}
q:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = C
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = D + n
	goto o
p:
	base.MemoryCopy(m, b, h, o)
	goto q
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p&3 != 0 {
		f = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p | 2
	g = -1
	goto c
h:
	q = 1
	if uint32(int32(uint32(e)>>(uint(q)%32))) < uint32(c) {
		goto r
	}
	r = c << (uint(q) % 32)
s:
	j = r
	goto k
r:
	r = e
	goto s
i:
	t = i
	goto j
l:
	E = *(*int32)(unsafe.Add(a, _consts[143]))
	v = m.T0[E].(func(*base.Module, int32, int32) int32)(m, b, u)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if v != 0 {
		l = v
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if w&3 != 0 {
		f = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w | 1
	g = -1
	goto c
a:
	return 0
m:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if x&3 != 0 {
		f = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x | 1
	g = -1
	goto c
}
func Fn12321(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, b, c, s, t, u, v, w, x, e, y, z, A, B, C, D int32
	var E, F, g, G, H, I, J, K, L, h, N, O, P, Q, i, R int32
	var j, S, T, U, d, k, V, l int32
	var f, n, o, p, q int64
	_ = v
	r = m.G0
	b = r - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	if s&64 != 0 {
		e = c
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if 249 < t-u {
		e = c
		goto c
	}
	v = Fn12331(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	e = x
c:
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Fn12322(m, b+24, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	n = int64(uint64(f) >> 32)
	if n != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	K = *(*int32)(unsafe.Add(a, uint32(J)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if L != 58 {
		goto b
	}
d:
	h = Fn12260(m, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if h != 0 {
		goto f
	}
g:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+296))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	R = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = R + (z - y)
	S = *(*int32)(unsafe.Add(a, uint32(i)+16))
	Fn12160(m, b+24, Q, j, S-j)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	q = int64(uint64(p) >> 32)
	if q == 0 {
		goto h
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+356)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	k = base.I32_wrap_i64(q)
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	Fn12326(m, l1, 3, 202, 2, k, d, d, d, 9345485, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	l = d
i:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = l
	*(*uint32)(unsafe.Add(a, uint32(l2))) = uint32(f)
b:
	m.G0 = b + 32
	return
a:
	return
e:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	C = *(*int32)(unsafe.Add(a, uint32(B)+16))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if D == 58 {
		goto j
	}
	g = 0
k:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	H = *(*int32)(unsafe.Add(a, uint32(G)+16))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if I == 58 {
		goto d
	}
	l = g
	goto i
j:
	Fn12334(m, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn12322(m, b+24, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	if uint64(o) < 4294967296 {
		goto d
	}
	g = base.I32_wrap_i64(n)
	goto k
f:
	O = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[O].(func(*base.Module, int32))(m, h)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto g
h:
	Fn12324(m, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, p, q, j, k, c, r, s, t, b, u, l, v, w, x, y int32
	var z, g, A, B, C, n, D, h, o, E, F, G, H, I, f, J int32
	var i, K int32
	var e int64
	d = 0
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < d {
		goto f
	}
	if l1 != 0 {
		goto g
	}
	if l2 == 0 {
		f = d
		goto b
	}
	k = d
h:
	c = Fn12444(m, l0, l2, k, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c != 0 {
		goto i
	}
	H = Fn12424(m, l0, l1, l2, l3)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	f = H
b:
	i = f
c:
	K = m.G0
	m.G0 = K + 32
	return i
f:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn12410(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	i = 0
	goto c
g:
	if l2 == 0 {
		f = d
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j != 0 {
		k = j
		goto h
	}
	f = d
	goto b
a:
	return 0
i:
	if l3 != 0 {
		goto k
	}
	g = d
l:
	A = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if A != 0 {
		goto m
	}
n:
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l1
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	if l3 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	if g == 0 {
		goto d
	}
	h = g
q:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = c
	o = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if o != 0 {
		h = o
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
d:
	E = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if E != 2 {
		goto r
	}
	F = Fn12549(m, c, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F < 0 {
		f = 0
		goto b
	}
	i = c
	goto c
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	t = *(*int32)(unsafe.Add(a, _consts[142]))
	b = m.T0[t].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if b == 0 {
		f = d
		goto b
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23247712
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 3
	l = Fn12622(m, l3)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	if l == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, _consts[144]))
	if w == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, _consts[145]))
	if x == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, _consts[145]))
	m.T0[y].(func(*base.Module, int32))(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	g = b
	goto l
m:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn12556(m, B, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 2
	goto n
o:
	Fn12415(m, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto p
r:
	i = c
	goto c
}
func Fn12542(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bx, c, z, am, an, by, e, ao, ap, aq, ar, E, as, F, bz, bA int32
	var G, t, H, at, au, av, aw, bB, I, f, J, ax, ay, g, bC, az int32
	var aA, bD, h, aB, aC, aD, aE, K, aF, L, bE, bF, N, u, O, aG int32
	var aH, aI, aJ, bG, P, i, C, bH, aK, aL, bI, j, aM, aN, aO, aP int32
	var Q, aQ, R, bJ, bK, S, v, T, aR, aS, aT, aU, bL, U, r, bM int32
	var A, d, bN, aV, aW, B, aX, bO, k, aY, aZ, a0, a1, V, a2, W int32
	var bP, bQ, X, w, Y, a3, a4, a5, a6, bR, Z, l, aa, a7, n, a8 int32
	var a9, ba, bb, bS, o, bc, bd, be, bf, ab, bg, ac, bT, bU, ad, x int32
	var ae, bh, bi, bj, bk, bV, af, p, bl, bW, D, bX, bm, ag, bn, bY int32
	var q, bo, bp, bq, br, ah, bs, ai, bZ, b0, aj, y, ak, bt, bu, bv int32
	var bw, b1, al, s, b2, b int32
	if l0 != 0 {
		goto o
	}
	c = 0
p:
	switch l1 - 2 {
	case 0, 1, 3, 8:
		goto q
	case 2, 4:
		goto r
	case 5:
		goto s
	case 6, 7:
		goto t
	default:
		b = 1
	}
a:
	return b
o:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	c = bx & 4
	goto p
u:
	return base.B2i32(a7 == 0)
s:
	D = 0
	if l2 == D {
		b = D
		goto a
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if bX == 0 {
		b = D
		goto a
	}
	bm = -1
	ag = c | 2
	bn = 0
	bY = m.G0
	q = bY - 16
	m.G0 = q
	bo = (bn - ag&1) & 58
	bp = int32(*(*int8)(unsafe.Add(a, uint32(l2))))
	if bp < bn {
		goto v
	}
	br = bp & 255
	if bo == br {
		s = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 1
	ah = br
w:
	bs = 2
	ai = int32(uint32(ag)>>(uint(bs)%32)) & 1
	if ag&bs != 0 {
		goto x
	}
	b0 = Fn12259(m, ah, ai)
	a = m.M
	if b0 == 0 {
		s = l2
		goto b
	}
y:
	aj = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if uint32(bm) < uint32(aj) {
		goto h
	}
	y = l2 + aj
	ak = bm - aj
z:
	bt = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	if 0 <= bt {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 4
	bv = Fn12639(m, y, q+12)
	a = m.M
	if bv < 0 {
		s = y
		goto b
	}
	bw = bv
B:
	b1 = Fn12258(m, bw, ai)
	a = m.M
	if b1 == 0 {
		s = y
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if uint32(ak) < uint32(al) {
		goto h
	}
	y = y + al
	ak = ak - al
	goto z
t:
	A = 0
	if l2 == A {
		b = A
		goto a
	}
	d = l2
C:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aV = bN - 9
	if 23 < uint32(aV) {
		goto i
	}
	if int32(1)<<(uint(aV)%32)&8388627 == 0 {
		goto i
	}
	d = d + 1
	goto C
q:
	C = 0
	if l2 == C {
		b = C
		goto a
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if bH == 0 {
		b = C
		goto a
	}
	aK = -1
	aL = 0
	bI = m.G0
	j = bI - 16
	m.G0 = j
	aM = (aL - c&1) & 58
	aN = int32(*(*int8)(unsafe.Add(a, uint32(l2))))
	if aN < aL {
		goto D
	}
	aP = aN & 255
	if aM == aP {
		r = l2
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 1
	Q = aP
E:
	aQ = 2
	R = int32(uint32(c)>>(uint(aQ)%32)) & 1
	if c&aQ != 0 {
		goto F
	}
	bK = Fn12259(m, Q, R)
	a = m.M
	if bK == 0 {
		r = l2
		goto c
	}
G:
	S = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if uint32(aK) < uint32(S) {
		goto j
	}
	v = l2 + S
	T = aK - S
H:
	aR = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	if 0 <= aR {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 4
	aT = Fn12639(m, v, j+12)
	a = m.M
	if aT < 0 {
		r = v
		goto c
	}
	aU = aT
J:
	bL = Fn12258(m, aU, R)
	a = m.M
	if bL == 0 {
		r = v
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if uint32(T) < uint32(U) {
		goto j
	}
	v = v + U
	T = T - U
	goto H
r:
	z = 0
	if l2 == z {
		b = z
		goto a
	}
	am = -1
	an = 0
	by = m.G0
	e = by - 16
	m.G0 = e
	ao = (an - c&1) & 58
	ap = int32(*(*int8)(unsafe.Add(a, uint32(l2))))
	if ap < an {
		goto K
	}
	ar = ap & 255
	if ao == ar {
		f = l2
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	E = ar
L:
	as = 2
	F = int32(uint32(c)>>(uint(as)%32)) & 1
	if c&as != 0 {
		goto M
	}
	bA = Fn12259(m, E, F)
	a = m.M
	if bA == 0 {
		f = l2
		goto d
	}
N:
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(am) < uint32(G) {
		goto k
	}
	t = l2 + G
	H = am - G
O:
	at = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	if 0 <= at {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 4
	av = Fn12639(m, t, e+12)
	a = m.M
	if av < 0 {
		f = t
		goto d
	}
	aw = av
Q:
	bB = Fn12258(m, aw, F)
	a = m.M
	if bB == 0 {
		f = t
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(H) < uint32(I) {
		goto k
	}
	t = t + I
	H = H - I
	goto O
R:
	if f == 0 {
		b = z
		goto a
	}
	if f == l2 {
		b = z
		goto a
	}
	J = f
S:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if ax == 32 {
		goto T
	}
	return base.B2i32(ax == 0)
d:
	m.G0 = e + 16
	goto R
K:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 4
	aq = Fn12639(m, l2, e+12)
	a = m.M
	if 0 <= aq {
		E = aq
		goto L
	}
	f = l2
	goto d
M:
	bz = Fn12258(m, E, F)
	a = m.M
	if bz != 0 {
		goto N
	}
	f = l2
	goto d
k:
	f = 0
	goto d
P:
	au = at & 255
	if ao == au {
		f = t
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	aw = au
	goto Q
T:
	ay = J
U:
	g = ay + 1
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bC == 32 {
		ay = g
		goto U
	}
	az = -1
	aA = 0
	bD = m.G0
	h = bD - 16
	m.G0 = h
	aB = (aA - c&1) & 58
	aC = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if aC < aA {
		goto V
	}
	aE = aC & 255
	if aB == aE {
		i = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 1
	K = aE
W:
	aF = 2
	L = int32(uint32(c)>>(uint(aF)%32)) & 1
	if c&aF != 0 {
		goto X
	}
	bF = Fn12259(m, K, L)
	a = m.M
	if bF == 0 {
		i = g
		goto e
	}
Y:
	N = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(az) < uint32(N) {
		goto l
	}
	u = g + N
	O = az - N
Z:
	aG = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	if 0 <= aG {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 4
	aI = Fn12639(m, u, h+12)
	a = m.M
	if aI < 0 {
		i = u
		goto e
	}
	aJ = aI
ab:
	bG = Fn12258(m, aJ, L)
	a = m.M
	if bG == 0 {
		i = u
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(O) < uint32(P) {
		goto l
	}
	u = u + P
	O = O - P
	goto Z
ac:
	if i == 0 {
		b = z
		goto a
	}
	if i != g {
		J = i
		goto S
	}
	b = z
	goto a
e:
	m.G0 = h + 16
	goto ac
V:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 4
	aD = Fn12639(m, g, h+12)
	a = m.M
	if 0 <= aD {
		K = aD
		goto W
	}
	i = g
	goto e
X:
	bE = Fn12258(m, K, L)
	a = m.M
	if bE != 0 {
		goto Y
	}
	i = g
	goto e
l:
	i = 0
	goto e
aa:
	aH = aG & 255
	if aB == aH {
		i = u
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 1
	aJ = aH
	goto ab
ad:
	if r == 0 {
		b = C
		goto a
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	return base.B2i32(bM == 0)
c:
	m.G0 = j + 16
	goto ad
D:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 4
	aO = Fn12639(m, l2, j+12)
	a = m.M
	if 0 <= aO {
		Q = aO
		goto E
	}
	r = l2
	goto c
F:
	bJ = Fn12258(m, Q, R)
	a = m.M
	if bJ != 0 {
		goto G
	}
	r = l2
	goto c
j:
	r = 0
	goto c
I:
	aS = aR & 255
	if aM == aS {
		r = v
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 1
	aU = aS
	goto J
ae:
	aW = -1
	B = c | 2
	aX = 0
	bO = m.G0
	k = bO - 16
	m.G0 = k
	aY = (aX - B&1) & 58
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if aZ < aX {
		goto af
	}
	a1 = aZ & 255
	if aY == a1 {
		l = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 1
	V = a1
ag:
	a2 = 2
	W = int32(uint32(B)>>(uint(a2)%32)) & 1
	if B&a2 != 0 {
		goto ah
	}
	bQ = Fn12259(m, V, W)
	a = m.M
	if bQ == 0 {
		l = d
		goto f
	}
ai:
	X = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if uint32(aW) < uint32(X) {
		goto m
	}
	w = d + X
	Y = aW - X
aj:
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	if 0 <= a3 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 4
	a5 = Fn12639(m, w, k+12)
	a = m.M
	if a5 < 0 {
		l = w
		goto f
	}
	a6 = a5
al:
	bR = Fn12258(m, a6, W)
	a = m.M
	if bR == 0 {
		l = w
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if uint32(Y) < uint32(Z) {
		goto m
	}
	w = w + Z
	Y = Y - Z
	goto aj
i:
	goto ae
am:
	if l == 0 {
		b = A
		goto a
	}
	if d == l {
		b = A
		goto a
	}
	aa = l
an:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if a7 != 32 {
		goto u
	}
	n = aa
	a8 = 32
ao:
	a9 = a8 & 255
	if a9 != 32 {
		goto ap
	}
	bl = n + 1
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	n = bl
	a8 = bW
	goto ao
f:
	m.G0 = k + 16
	goto am
af:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 4
	a0 = Fn12639(m, d, k+12)
	a = m.M
	if 0 <= a0 {
		V = a0
		goto ag
	}
	l = d
	goto f
ah:
	bP = Fn12258(m, V, W)
	a = m.M
	if bP != 0 {
		goto ai
	}
	l = d
	goto f
m:
	l = 0
	goto f
ak:
	a4 = a3 & 255
	if aY == a4 {
		l = w
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 1
	a6 = a4
	goto al
ap:
	if a9 == 0 {
		b = 1
		goto a
	}
	ba = -1
	bb = 0
	bS = m.G0
	o = bS - 16
	m.G0 = o
	bc = (bb - B&1) & 58
	bd = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if bd < bb {
		goto aq
	}
	bf = bd & 255
	if bc == bf {
		p = n
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 1
	ab = bf
ar:
	bg = 2
	ac = int32(uint32(B)>>(uint(bg)%32)) & 1
	if B&bg != 0 {
		goto as
	}
	bU = Fn12259(m, ab, ac)
	a = m.M
	if bU == 0 {
		p = n
		goto g
	}
at:
	ad = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if uint32(ba) < uint32(ad) {
		goto n
	}
	x = n + ad
	ae = ba - ad
au:
	bh = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	if 0 <= bh {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 4
	bj = Fn12639(m, x, o+12)
	a = m.M
	if bj < 0 {
		p = x
		goto g
	}
	bk = bj
aw:
	bV = Fn12258(m, bk, ac)
	a = m.M
	if bV == 0 {
		p = x
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if uint32(ae) < uint32(af) {
		goto n
	}
	x = x + af
	ae = ae - af
	goto au
ax:
	if p == 0 {
		b = A
		goto a
	}
	if n != p {
		aa = p
		goto an
	}
	b = A
	goto a
g:
	m.G0 = o + 16
	goto ax
aq:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 4
	be = Fn12639(m, n, o+12)
	a = m.M
	if 0 <= be {
		ab = be
		goto ar
	}
	p = n
	goto g
as:
	bT = Fn12258(m, ab, ac)
	a = m.M
	if bT != 0 {
		goto at
	}
	p = n
	goto g
n:
	p = 0
	goto g
av:
	bi = bh & 255
	if bc == bi {
		p = x
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 1
	bk = bi
	goto aw
ay:
	if s == 0 {
		b = D
		goto a
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	return base.B2i32(b2 == 0)
b:
	m.G0 = q + 16
	goto ay
v:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 4
	bq = Fn12639(m, l2, q+12)
	a = m.M
	if 0 <= bq {
		ah = bq
		goto w
	}
	s = l2
	goto b
x:
	bZ = Fn12258(m, ah, ai)
	a = m.M
	if bZ != 0 {
		goto y
	}
	s = l2
	goto b
h:
	s = 0
	goto b
A:
	bu = bt & 255
	if bo == bu {
		s = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 1
	bw = bu
	goto B
}
func Fn12879(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, E, F, f, s, G, t, u, H, v, I, J, K, L, g int32
	var h, N, b, O, P, Q, R, S, T, w, U, V, W, d, e, i int32
	var j, x, X, y, c, Y, k, Z, aa, l, n, z, ab, ac, A, B int32
	var C, D, o, ad, p, ae int32
	q = -1
	if l1 == 0 {
		p = q
		goto e
	}
	if l2 == 0 {
		p = q
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if E <= r {
		goto f
	}
	g = r
g:
	if 0 < g {
		goto h
	}
	o = g
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = o + 1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(ad+o<<2))) = l2
	p = 1
e:
	return p
c:
	Fn12873(m, l0, l2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto d
	}
	return 0
f:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = 4
	s = Fn12620(m, F, f, l1+f, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto d
	}
	if s == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = L
	goto g
d:
	return 0
j:
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if u == t {
		goto k
	}
	v = t
l:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = I + 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12202(m, u, v, J, 19, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	return -1
k:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = H
	goto l
h:
	h = 0
m:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = *(*int32)(unsafe.Add(a, uint32(N+h<<2)))
	if b == 0 {
		goto a
	}
	if l2 == b {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if O != P {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if Q != R {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	T = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if S != T {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if w != U {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	W = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if V != W {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if d != e {
		goto n
	}
	k = w
o:
	if k <= 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	l = Z
	n = aa
	z = k
p:
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if ab != ac {
		goto a
	}
	A = 4
	B = z - 1
	if B != 0 {
		l = l + A
		n = n + A
		z = B
		goto p
	}
	goto c
q:
	o = D
	goto i
a:
	C = h + 1
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	if C < D {
		h = C
		goto m
	}
	goto q
n:
	if d == e {
		goto r
	}
	if d == 0 {
		goto s
	}
	if e == 0 {
		goto t
	}
	i = d
	j = e
u:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if x != X {
		goto v
	}
	y = 1
	if x != 0 {
		i = i + y
		j = j + y
		goto u
	}
	c = 1
b:
	if c == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	k = Y
	goto o
r:
	c = 1
	goto b
s:
	c = 0
	goto b
t:
	c = 0
	goto b
v:
	c = 0
	goto b
}
func Fn13041(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, as, b, g, at, N, d, O, r, P, s, t, Q, au, R, h int32
	var u, S, v, w, T, av, U, i, x, V, y, z, W, aw, X, j int32
	var A, Y, B, C, Z, ax, aa, k, ay, ab, ac, e, az, D, ad, E int32
	var F, ae, aA, af, l, ag, aB, aC, aD, aE, c, aF, G, ah, H, I int32
	var ai, aG, aj, n, aH, J, ak, K, L, al, aI, am, o, aJ, aK, an int32
	var p, ao, aL, aM, ap, aq, aN, ar, aO, aP, q int32
	_, _ = aB, aL
	f = 0
	as = m.G0
	b = as - 16
	m.G0 = b
	if l2 == f {
		q = f
		goto c
	}
	g = Fn13050(m, l0, l1, 21, l2)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if g == 0 {
		q = f
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if N == 0 {
		goto d
	}
	d = N
n:
	O = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if O == 0 {
		goto o
	}
	A = *(*int32)(unsafe.Add(a, uint32(O)+8))
	Y = 9001877
	if A == Y {
		goto p
	}
	if A == 0 {
		goto q
	}
	B = A
	C = Y
r:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if Z != ax {
		goto s
	}
	aa = 1
	if Z != 0 {
		B = B + aa
		C = C + aa
		goto r
	}
	k = 1
e:
	if k == 0 {
		goto b
	}
t:
	Fn12953(m, l0, d)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
b:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ab != 0 {
		d = ab
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if ac == 0 {
		goto d
	}
	e = ac
u:
	az = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if az == 0 {
		goto v
	}
w:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if ag != 0 {
		e = ag
		goto u
	}
d:
	aD = Fn13051(m, l0, g, l2)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		q = f
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if c == 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aF == 0 {
		p = c
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ah = 8656946
	if G == ah {
		goto x
	}
	if G == 0 {
		goto y
	}
	H = G
	I = ah
z:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ai != aG {
		goto A
	}
	aj = 1
	if ai != 0 {
		H = H + aj
		I = I + aj
		goto z
	}
	n = 1
h:
	if n == 0 {
		p = c
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+36))
	J = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	ak = 9001877
	if J == ak {
		goto B
	}
	if J == 0 {
		goto C
	}
	K = J
	L = ak
D:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if al != aI {
		goto E
	}
	am = 1
	if al != 0 {
		K = K + am
		L = L + am
		goto D
	}
	o = 1
i:
	if o == 0 {
		p = c
		goto g
	}
	aJ = Fn12952(m, l0, c, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aJ
	an = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if an == 0 {
		goto f
	}
	p = an
g:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	aL = Fn12938(m, b+12, ao, l2)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	ap = 9246627
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	Fn12946(m, l0, p, 3033, 2, aq, ap, 0, 9339512, b)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ar == 0 {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[aO].(func(*base.Module, int32))(m, ar)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
f:
	q = g
c:
	m.G0 = b + 16
	return q
a:
	return 0
o:
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = 8893217
	if r == P {
		goto F
	}
	if r == 0 {
		goto G
	}
	s = r
	t = P
H:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if Q != au {
		goto I
	}
	R = 1
	if Q != 0 {
		s = s + R
		t = t + R
		goto H
	}
	h = 1
j:
	if h != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	S = 8873965
	if u == S {
		goto J
	}
	if u == 0 {
		goto K
	}
	v = u
	w = S
L:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if T != av {
		goto M
	}
	U = 1
	if T != 0 {
		v = v + U
		w = w + U
		goto L
	}
	i = 1
k:
	if i != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	V = 8502938
	if x == V {
		goto N
	}
	if x == 0 {
		goto O
	}
	y = x
	z = V
P:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if W != aw {
		goto Q
	}
	X = 1
	if W != 0 {
		y = y + X
		z = z + X
		goto P
	}
	j = 1
l:
	if j == 0 {
		goto t
	}
	goto b
F:
	h = 1
	goto j
G:
	h = 0
	goto j
I:
	h = 0
	goto j
J:
	i = 1
	goto k
K:
	i = 0
	goto k
M:
	i = 0
	goto k
N:
	j = 1
	goto l
O:
	j = 0
	goto l
Q:
	j = 0
	goto l
p:
	k = 1
	goto e
q:
	k = 0
	goto e
s:
	k = 0
	goto e
R:
	aB = Fn12948(m, l0, e)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto d
v:
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ad = 8893217
	if D == ad {
		goto S
	}
	if D == 0 {
		goto T
	}
	E = D
	F = ad
U:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ae != aA {
		goto V
	}
	af = 1
	if ae != 0 {
		E = E + af
		F = F + af
		goto U
	}
	l = 1
m:
	if l != 0 {
		goto R
	}
	goto w
S:
	l = 1
	goto m
T:
	l = 0
	goto m
V:
	l = 0
	goto m
x:
	n = 1
	goto h
y:
	n = 0
	goto h
A:
	n = 0
	goto h
B:
	o = 1
	goto i
C:
	o = 0
	goto i
E:
	o = 0
	goto i
}
func Fn13044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, s, t, c, I, j, u, k, l, v, J, w, h, x, d int32
	var y, K, L, N, O, P, n, Q, z, R, S, A, B, e, T, o int32
	var C, p, q, D, U, E, i, F, f, G, V, W, X, Y, Z, r int32
	var aa, H, ab, ac int32
	_, _ = L, W
	g = m.G0
	b = g + -64
	m.G0 = b
	if l2|l3 == 0 {
		goto a
	}
	if l3 == 1073741824 {
		goto a
	}
	if l3 == 0 {
		goto i
	}
	if uint32(l2) <= uint32(l3) {
		goto a
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if B == A {
		f = A
		goto e
	}
	e = B
j:
	T = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if T != 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	C = 8514425
	if o == C {
		goto k
	}
	if o == 0 {
		goto l
	}
	p = o
	q = C
m:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if D != U {
		goto n
	}
	E = 1
	if D != 0 {
		p = p + E
		q = q + E
		goto m
	}
	i = 1
c:
	if i == 0 {
		goto f
	}
	f = e
e:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	V = *(*int32)(unsafe.Add(a, uint32(f)+20))
	W = Fn12938(m, g+-4, G, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 9259328
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	r = 0
	Fn12946(m, l0, f, 3043, 2, r, r, r, 9339676, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if H == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[ab].(func(*base.Module, int32))(m, H)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
a:
	m.G0 = b - -64
	return
i:
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if t == s {
		d = s
		goto g
	}
	c = t
o:
	I = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if I != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = 8514415
	if j == u {
		goto p
	}
	if j == 0 {
		goto q
	}
	k = j
	l = u
r:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if v != J {
		goto s
	}
	w = 1
	if v != 0 {
		k = k + w
		l = l + w
		goto r
	}
	h = 1
d:
	if h == 0 {
		goto h
	}
	d = c
g:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	K = *(*int32)(unsafe.Add(a, uint32(d)+20))
	L = Fn12938(m, g+-4, y, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 9205594
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 0
	n = 0
	Fn12946(m, l0, d, 3044, 2, n, n, n, 9339676, g+-32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[R].(func(*base.Module, int32))(m, z)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	goto a
t:
	d = 0
	goto g
h:
	x = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if x != 0 {
		c = x
		goto o
	}
	goto t
p:
	h = 1
	goto d
q:
	h = 0
	goto d
s:
	h = 0
	goto d
b:
	return
u:
	f = 0
	goto e
f:
	F = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if F != 0 {
		e = F
		goto j
	}
	goto u
k:
	i = 1
	goto c
l:
	i = 0
	goto c
n:
	i = 0
	goto c
}
func Fn13140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, d, e, A, B, k, C, D, E, F, G, f, l, H, I, n int32
	var J, o, K, L, N, g, h, i, O, p, q, r, s, j, P, b int32
	var Q, R, t, S, T, U, V, W, u, X, Y, v, Z, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, w, aj, ak, al, am, an, ao, x, y, ap int32
	var aq, ar, as, at, c int32
	z = m.G0
	d = z - 16
	m.G0 = d
	e = -1
	if l0 == 0 {
		c = e
		goto b
	}
	if l2 == 0 {
		c = e
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if A == 0 {
		c = e
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if B == 0 {
		c = e
		goto b
	}
	if l3 == 0 {
		goto c
	}
	k = Fn12622(m, 8527451)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if l1 != 0 {
		goto e
	}
	f = k
f:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	n = I
h:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = Fn12520(m, J, d+4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if o != 0 {
		goto i
	}
	if f == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, _consts[142]))
	b = m.T0[P].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if b == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	t = Fn12622(m, l3)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	if t == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if u == 0 {
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	v = Y
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aa = Fn12526(m, Z, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto c
	}
	Fn13122(m, l0, 2, 9348084)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ae = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[ae].(func(*base.Module, int32))(m, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	ah = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[ah].(func(*base.Module, int32))(m, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
n:
	w = b
o:
	aj = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[aj].(func(*base.Module, int32))(m, w)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	c = e
b:
	m.G0 = d + 16
	return c
c:
	if l1 != 0 {
		goto p
	}
	x = 0
q:
	y = Fn12636(m, x, l2)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = Fn13134(m, l0, y)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[as].(func(*base.Module, int32))(m, y)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		c = aq
		goto b
	}
a:
	return 0
e:
	D = Fn12636(m, k, 9158226)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn12636(m, D, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = F
	goto f
g:
	n = 0
	goto h
i:
	L = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[L].(func(*base.Module, int32))(m, f)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if g != l3 {
		goto r
	}
s:
	s = 0
t:
	j = s
d:
	if j != 0 {
		c = e
		goto b
	}
	goto c
r:
	if g == 0 {
		goto u
	}
	if l3 == 0 {
		goto v
	}
	h = g
	i = l3
w:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	q = O - p
	if q != 0 {
		s = q
		goto t
	}
	r = 1
	if p != 0 {
		h = h + r
		i = i + r
		goto w
	}
	goto s
u:
	j = -1
	goto d
v:
	j = 1
	goto d
j:
	Fn13122(m, l0, 2, 9348084)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	w = f
	goto o
k:
	Fn13122(m, l0, 2, 9348084)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	V = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[V].(func(*base.Module, int32))(m, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto n
l:
	v = 0
	goto m
p:
	al = Fn12622(m, l1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = Fn12636(m, al, 9158226)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	x = an
	goto q
}
func Fn13175(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, v, j, k, l, n, f, w, x, o, y, z, g, A, B int32
	var b, C, p, q, D, E, F, r, s, G, H, I, J, K, L, h int32
	var t, N, u, O, d int32
	var i int64
	e = -1
	if l0 == 0 {
		d = e
		goto b
	}
	if l1 == 0 {
		d = e
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c <= v {
		goto f
	}
g:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if z == 18 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = u + 1
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(O+u<<2))) = l1
i:
	d = 0
b:
	return d
f:
	if c <= 0 {
		goto j
	}
	if 9999999 < uint32(c) {
		d = e
		goto b
	}
	j = 10000000
	k = 1
	l = int32(uint32(c+k) >> (uint(k) % 32))
	if uint32(j-l) < uint32(c) {
		goto k
	}
	n = l + c
l:
	f = n
m:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = *(*int32)(unsafe.Add(a, _consts[143]))
	o = m.T0[x].(func(*base.Module, int32, int32) int32)(m, w, f<<2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if o == 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	goto g
j:
	f = 10
	goto m
k:
	n = j
	goto l
a:
	return 0
h:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g == 0 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if A == 18 {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, _consts[142]))
	b = m.T0[B].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if b == 0 {
		d = e
		goto b
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 18
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p == 0 {
		goto d
	}
	q = Fn12622(m, p)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	if q != 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[E].(func(*base.Module, int32))(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return -1
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = t + 1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(N+t<<2))) = h
	goto i
n:
	h = l1
	goto c
o:
	h = l1
	goto c
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if r == 0 {
		goto e
	}
	s = Fn12622(m, r)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	if s != 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[I].(func(*base.Module, int32))(m, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[K].(func(*base.Module, int32))(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return -1
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = b
	goto c
}
func Fn13249(m *base.Module, l0 int32) {
	a := m.M
	var z, e, i, A, o, B, f, C, D, E, F, j, G, p, H, q int32
	var I, b, J, K, k, L, r, N, O, c, P, Q, R, S, T, U int32
	var l, V, W, d, s, t, X, u, Y, Z, aa, v, ab, g, w, ac int32
	var ad, x, ae, h, af, ag, ah, ai, n, y, aj, ak, al, am, an, ao int32
	var ap int32
	_ = an
	z = m.G0
	e = z - 16
	m.G0 = e
	if l0 == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)+140))
	if A != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)+212))
	Fn13245(m, l0, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f != 0 {
		goto g
	}
h:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if C != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if E != 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if G < 2 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if p < 0 {
		goto e
	}
	if f != 0 {
		goto j
	}
	q = o
k:
	I = *(*int32)(unsafe.Add(a, uint32(j)+8))
	b = I + p*40
	J = m.G0
	m.G0 = J - 32
	K = m.G0
	if K < 0 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	switch L - 10 {
	case 0:
		goto m
	case 1:
		goto f
	default:
	}
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d != 0 {
		goto n
	}
o:
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t != -1 {
		goto p
	}
q:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if u != -1 {
		goto r
	}
s:
	if d == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+212))
	*(*int32)(unsafe.Add(a, uint32(d)+212)) = Z - 1
f:
	aa = m.G0
	m.G0 = aa + 32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if v == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(v)+212)) = q
e:
	ab = m.G0
	g = ab - 16
	m.G0 = g
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if w == 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ac == 0 {
		goto t
	}
	n = w
u:
	y = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if y < 0 {
		goto v
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+212))
	am = *(*int32)(unsafe.Add(a, uint32(n)+8))
	an = Fn13250(m, l0, am+y*40)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(ap)+212)) = al
d:
	m.G0 = g + 16
c:
	m.G0 = e + 16
	return
b:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(f)+212)) = o
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(e))) = 8666655
	Fn13163(m, l0, 7, 9313814, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto c
j:
	H = *(*int32)(unsafe.Add(a, uint32(f)+212))
	q = H
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if r == -1 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if N != -1 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c = O + r*40
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if P != 10 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Q != 6 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if R != -1 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if S != 1 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = U - 4
	if 9 < uint32(l) {
		goto a
	}
	if int32(base.Ui32(int32(519))>>(uint(l)%32))&1 == 0 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[146]))))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	goto a
n:
	s = *(*int32)(unsafe.Add(a, uint32(d)+212))
	if 4999 < s {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+212)) = s + 1
	goto o
p:
	X = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Fn13246(m, l0, X+t*40)
	a = m.M
	goto q
r:
	Y = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Fn13246(m, l0, Y+u*40)
	a = m.M
	goto s
t:
	ad = *(*int32)(unsafe.Add(a, _consts[142]))
	x = m.T0[ad].(func(*base.Module, int32) int32)(m, 40)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = x
	if x != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 10
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		ai = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		n = ai
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h == 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)+132))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+128))
	Fn12202(m, af, 0, ag, 12, h+136)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	goto d
v:
	*(*int32)(unsafe.Add(a, uint32(g))) = 8591548
	Fn13163(m, l0, 23, 9313814, g)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn13260(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, c, l, s, n, f, B, b, C, D, e, g, h, i, E, F int32
	var G, t, H, o, I, u, J, K, v, L, w, N, p, d, x, O int32
	var P, Q, j, R, y, q, S, k, T, U, V, z, W, X, r int32
	A = m.G0
	c = A - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	switch s - 34 {
	case 0:
		n = s
		goto f
	default:
	case 5:
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 8715980
	Fn13163(m, l0, 3, 9313814, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
g:
	r = 0
h:
	m.G0 = c + 48
	return r
f:
	f = l + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if B != n {
		goto n
	}
	y = f
o:
	q = Fn12621(m, f, y-f)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	if q != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if k == 0 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)+132))
	U = *(*int32)(unsafe.Add(a, uint32(k)+128))
	Fn12202(m, T, 0, U, 12, k+136)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
i:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if W == 0 {
		r = q
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	r = q
	goto h
m:
	n = 39
	goto f
n:
	b = f
p:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 4
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if C == 0 {
		goto q
	}
	e = c + 44
	if b == 0 {
		goto j
	}
	if e == 0 {
		goto j
	}
	g = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	h = g & 255
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 <= g {
		goto r
	}
	if i < 2 {
		goto a
	}
	E = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	if -65 < E {
		goto a
	}
	if uint32(g) <= 4294967263 {
		goto s
	}
	if i == 2 {
		goto a
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	if -65 < G {
		goto a
	}
	if uint32(g) <= 4294967279 {
		goto t
	}
	if uint32(i) < 4 {
		goto a
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	if -65 < J {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 4
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	v = h<<18&1835008 | K&63<<12
	if uint32(v-1114112) < 4293918720 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	w = 63
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	d = L&w | N&w<<6 | v
d:
	if d < 0 {
		goto k
	}
	if uint32(d) <= 255 {
		goto u
	}
	if uint32(d) < 55296 {
		goto b
	}
	if uint32(d-57344) < 8190 {
		goto b
	}
	if uint32(d-65536) < 1048576 {
		goto b
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8845686
	Fn13163(m, l0, 21, 9313814, c+32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	goto g
v:
	y = j
	goto o
q:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8715997
	Fn13163(m, l0, 2, 9313814, c+16)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		goto g
	}
c:
	return 0
b:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+44))
	j = P + Q
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	R = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if n != R {
		b = j
		goto p
	}
	goto v
e:
	d = p
	goto d
l:
	p = -1
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto l
j:
	if e == 0 {
		goto l
	}
	goto a
r:
	if i <= 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	d = h
	goto d
s:
	if uint32(g) < 4294967234 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	d = h<<6&1984 | F&63
	goto d
t:
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	t = h << 12 & 61440
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	o = t | H&63<<6
	if uint32(o) < 2048 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	u = o | I&63
	if uint32(o) < 55296 {
		p = u
		goto e
	}
	if uint32(t) < 57344 {
		goto a
	}
	p = u
	goto e
u:
	if int32(1)<<(uint(d)%32)&9728 != 0 {
		goto w
	}
	x = 0
x:
	if x != 0 {
		goto b
	}
	if uint32(d) <= 31 {
		goto k
	}
	goto b
w:
	x = base.B2i32(uint32(d) <= 13)
	goto x
}
func Fn13288(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, d, t, k, e, u, v, l, h, f, n, o, p, w, x, y int32
	var q, z, A, b, B, C, g, r, i, c int32
	var s int64
	j = 0
	d = -2
	if l0 == j {
		c = d
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if t == 0 {
		c = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if k == 0 {
		c = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		c = d
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if u != l0 {
		c = d
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 31 < uint32(v-16180) {
		c = d
		goto a
	}
	if l1 < 0 {
		goto b
	}
	if uint32(l1) < 48 {
		goto c
	}
	l = l1
d:
	h = int32(uint32(l1)>>4) + 5
	f = l
e:
	n = 8
	if f != 0 {
		goto f
	}
	o = 0
g:
	if o != 0 {
		c = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if p != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
j:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if A == 0 {
		c = d
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == 0 {
		c = d
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if B != l0 {
		c = d
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 31 < uint32(C-16180) {
		c = d
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if r != 0 {
		goto k
	}
l:
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32768
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 16180
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = -4294967295
	i = b + 1332
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	c = g
a:
	return c
b:
	if uint32(l1) < 4294967281 {
		c = d
		goto a
	}
	h = j
	f = 0 - l1
	goto e
c:
	l = l1 & 15
	goto d
f:
	o = base.B2i32(uint32(n) <= uint32(f-n))
	goto g
m:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[k].(func(*base.Module, int32, int32))(m, x, p)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto n
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if z == q {
		c = d
		goto a
	}
	goto j
h:
	w = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if w != f {
		goto m
	}
	goto i
n:
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = r & 1
	goto l
}
func Fn13366(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, n, o, p, q, r, s, t, u, v, w, x, y, z, A, B int32
	var C, D, E, F, g, c, h, i, e, G, H, I, f, j, k, l int32
	var J, K, L, N, O, P, Q, R, S, T, U, d int32
	b = 0
	if l0 == b {
		d = b
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n != 0 {
		d = b
		goto b
	}
	Fn13355(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	Fn15841(m, p, 8987442, 3887)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+656))
	Fn16460(m, r, 9020)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+692))
	Fn15841(m, t, 8987442, 3889)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+700))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+704))
	Fn15843(m, v, w, 8987442, 3890)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+724))
	Fn15841(m, y, 8987442, 3891)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+728))
	Fn15841(m, A, 8987442, 3892)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+744))
	Fn15841(m, C, 8987442, 3893)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+932))
	Fn15598(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	if g != 0 {
		goto c
	}
d:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+640)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+612))
	if l != 0 {
		goto e
	}
f:
	Fn13357(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+908))
	Fn15841(m, L, 8987442, 3914)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+916))
	Fn15841(m, O, 8987442, 3915)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	base.MemoryFill(m, l0+224, int32(0), int32(716))
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = Q & 24576
	R = Fn13473(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		d = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 769
	T = *(*int32)(unsafe.Add(a, uint32(l0)+2216))
	Fn15841(m, T, 8987442, 3931)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+2216)) = 0
	d = 1
b:
	return d
a:
	return 0
c:
	c = l0 + 616
	h = b
	i = g
g:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != 0 {
		goto h
	}
	f = i
i:
	j = h + 1
	if uint32(j) < uint32(f) {
		c = c + 4
		h = j
		i = f
		goto g
	}
	goto d
h:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+612))
	if e == G {
		goto j
	}
k:
	Fn15598(m, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	f = I
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+612)) = 0
	goto k
e:
	Fn15598(m, l)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+612)) = 0
	goto f
}
func Fn13664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, i, c, p, d, j, l, e, f, b, q, r, s, t, u, v int32
	var w, x, g, y, n, o, z, A, B, C, D, k int32
	h = 0
	if l2&1 != 0 {
		k = h
		goto c
	}
	i = int32(uint32(l2) >> 1)
	c = Fn15743(m, i, 2, 8987455, 4059)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c == 0 {
		k = h
		goto c
	}
	if l2 != 0 {
		goto d
	}
e:
	if l3 != 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn15841(m, B, 8987455, 4084)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	return 1
c:
	return k
a:
	return 0
g:
	Fn15841(m, c, 8987455, 4092)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = 0
	goto c
d:
	d = l1
	j = c
	l = h
h:
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	b = 0
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	if f == q {
		goto j
	}
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	if f == s {
		goto l
	}
m:
	u = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	if f == u {
		goto n
	}
o:
	if b == 1680 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	if f == w {
		goto p
	}
q:
	b = b + 240
	goto i
b:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(g)+8)))
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(y)
	n = 2
	o = l + n
	if uint32(o) < uint32(l2) {
		d = d + 8
		j = j + n
		l = o
		goto h
	}
	goto e
r:
	g = b + 23322128
	goto b
s:
	g = b + 23322188
	goto b
t:
	g = b + 23322248
	goto b
u:
	g = b + 23322308
	goto b
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	if r == e {
		goto r
	}
	goto k
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	if t == e {
		goto s
	}
	goto m
n:
	v = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	if v == e {
		goto t
	}
	goto o
p:
	x = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	if x == e {
		goto u
	}
	goto q
f:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn15841(m, z, 8987455, 4080)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	return 1
}
func Fn13848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, e, r, N, O, s, P, t, Q, R, u, S, v, w, x int32
	var y, f, T, U, z, V, W, X, A, Y, g, h, i, j, B, C int32
	var D, k, E, l, Z, aa, F, ab, d, n, o, G, H, I, p, J int32
	var q, ac, ad, K, ae, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+896))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+828))
	e = b + c
	if e == 0 {
		goto b
	}
	if b != 0 {
		goto e
	}
	r = 0
f:
	if r != 0 {
		goto b
	}
	Fn14959(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn14960(m, 8975409, 1598, 8790994)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	s = 0
	Fn13931(m, l0, 80, 786691, s, s)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return 0
b:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	x = 1
	y = t - x
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	f = v + x
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if y != w {
		goto h
	}
	if e != w {
		goto i
	}
	if uint32(c) <= uint32(e) {
		goto j
	}
k:
	Fn14959(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn14960(m, 8975409, 1624, 8790994)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	F = 0
	Fn13931(m, l0, 47, 337, F, F)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	return 0
e:
	r = c
	goto f
a:
	return 0
g:
	Fn14959(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn14960(m, 8975409, 1604, 8790994)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	u = 0
	Fn13931(m, l0, 50, 336, u, u)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return 0
h:
	Fn14959(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn14960(m, 8975409, 1610, 8790994)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	z = 0
	Fn13931(m, l0, 50, 336, z, z)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	return 0
i:
	Fn14959(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn14960(m, 8975409, 1616, 8790994)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	A = 0
	Fn13931(m, l0, 47, 337, A, A)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return 0
l:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + b
	if b == d {
		q = d
		goto c
	}
	n = g
	o = l0 + 832
	G = b
m:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if H == I {
		goto n
	}
	q = H - I
c:
	if q != 0 {
		goto o
	}
	L = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+900)) = L
	return L
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = b
	g = c + f
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	h = 0
	if c == h {
		l = h
		goto d
	}
	i = f
	j = l0 + 764
	B = c
p:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if C == D {
		goto q
	}
	l = C - D
d:
	if l == 0 {
		goto l
	}
	goto k
q:
	k = 1
	E = B - k
	if E != 0 {
		i = i + k
		j = j + k
		B = E
		goto p
	}
	l = h
	goto d
n:
	p = 1
	J = G - p
	if J != 0 {
		n = n + p
		o = o + p
		G = J
		goto m
	}
	q = d
	goto c
o:
	Fn14959(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn14960(m, 8975409, 1632, 8790994)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	K = 0
	Fn13931(m, l0, 47, 337, K, K)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	return 0
}
func Fn14209(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, Z, aa, ab, t, u, q, v, j, o, c, p, r, w, x int32
	var ac, ad, y, ae, z, A, k, B, C, D, E, af, ag, h, ah, F int32
	var ai, aj, ak, G, al, H, I, J, K, L, N, l, e, f, O, am int32
	var i, an, P, ao, ap, aq, Q, R, S, T, U, s, V, W, n, X int32
	var Y, ar, as, g int32
	d = 0
	if l1 == d {
		g = d
		goto a
	}
	if l2 <= 0 {
		g = d
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if b == 0 {
		g = d
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if Z == 0 {
		g = d
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aa & -16
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	q = t + u
	v = ab - q
	if v < l2 {
		goto c
	}
	W = l1
	n = l2
	X = d
	Y = q
d:
	if n != 0 {
		goto e
	}
f:
	as = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = as + n
	return n + X
a:
	return g
c:
	j = l1
	o = l2
	c = v
	p = d
	r = u
	w = q
	x = t
g:
	if r != 0 {
		goto h
	}
	K = j
	L = o
	N = p
i:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	l = K
	e = L
	f = N
j:
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if O <= e {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+28))
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = T + U
	V = O - s
	if V < e {
		j = l
		o = e
		c = V
		p = f
		r = U
		w = s
		x = T
		goto g
	}
	W = l
	n = e
	X = f
	Y = s
	goto d
h:
	if 0 < c {
		goto l
	}
	z = j
	A = o
	k = p
	B = r
	C = x
m:
	D = B
	E = C
n:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+20))
	h = Fn14242(m, af, ag+E, D)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if h <= 0 {
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+28))
	H = al + h
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	J = I - h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	if h != I {
		D = J
		E = H
		goto n
	}
	K = z
	L = A
	N = k
	goto i
l:
	if c != 0 {
		goto p
	}
q:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+24))
	y = ad + c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	ae = *(*int32)(unsafe.Add(a, uint32(b)+28))
	z = j + c
	A = o - c
	k = c + p
	B = y
	C = ae
	goto m
p:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+20))
	base.MemoryCopy(m, ac+w, j, c)
	goto q
b:
	return 0
o:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ai = *(*int32)(unsafe.Add(a, uint32(F)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ak = *(*int32)(unsafe.Add(a, uint32(F)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aj | ak&15
	if 0 <= h {
		g = k
		goto a
	}
	if 0 < k {
		goto r
	}
	G = h
s:
	return G
r:
	G = k
	goto s
k:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	i = Fn14242(m, am, l, e)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if i <= 0 {
		goto t
	}
	R = i + f
	S = e - i
	if S != 0 {
		l = l + i
		e = S
		f = R
		goto j
	}
	g = R
	goto a
t:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ao = *(*int32)(unsafe.Add(a, uint32(P)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aq = *(*int32)(unsafe.Add(a, uint32(P)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ap | aq&15
	if 0 <= i {
		g = f
		goto a
	}
	if 0 < f {
		goto u
	}
	Q = i
v:
	return Q
u:
	Q = f
	goto v
e:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+20))
	base.MemoryCopy(m, ar+Y, W, n)
	goto f
}
func Fn14322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, e, y, Z, z, aa, f, A, ab, B, ac, C, o, D, d, E int64
	var ad, F, p, G, ae, H, af, g, I, ag, J, ah, K, L, q int64
	var b, c, N, h, O, P, Q, R, S, i, r, s, t, j, T, u int32
	var v, U, k, V, l, n, w, W, X, Y int32
	x = 0
	if l2 <= 0 {
		goto b
	}
	if 4 <= uint32(l2) {
		goto c
	}
	r = l0
	s = l1
	t = l2
	D = x
d:
	d = base.I64_extend_i32_u(l3)
	j = 0
	E = D
	T = t
e:
	ad = int64(*(*uint32)(unsafe.Add(a, uint32(s+j))))
	F = ad*d + E
	*(*uint32)(unsafe.Add(a, uint32(r+j))) = uint32(F)
	u = j + 4
	p = int64(uint64(F) >> 32)
	v = T - 1
	if v != 0 {
		j = u
		E = p
		T = v
		goto e
	}
	if uint32(t) < 4 {
		q = p
		goto a
	}
	U = 0
	k = U
	V = U
	G = p
f:
	l = k + (r + u)
	n = k + (s + u)
	ae = int64(*(*uint32)(unsafe.Add(a, uint32(n))))
	H = ae*d + G
	*(*uint32)(unsafe.Add(a, uint32(l))) = uint32(H)
	w = 4
	af = int64(*(*uint32)(unsafe.Add(a, uint32(n+w))))
	g = 32
	I = af*d + int64(uint64(H)>>(uint(g)%64))
	*(*uint32)(unsafe.Add(a, uint32(l+w))) = uint32(I)
	W = 8
	ag = int64(*(*uint32)(unsafe.Add(a, uint32(n+W))))
	J = ag*d + int64(uint64(I)>>(uint(g)%64))
	*(*uint32)(unsafe.Add(a, uint32(l+W))) = uint32(J)
	X = 12
	ah = int64(*(*uint32)(unsafe.Add(a, uint32(n+X))))
	K = ah*d + int64(uint64(J)>>(uint(g)%64))
	*(*uint32)(unsafe.Add(a, uint32(l+X))) = uint32(K)
	L = int64(uint64(K) >> (uint(g) % 64))
	Y = V + w
	if v != Y {
		k = k + 16
		V = Y
		G = L
		goto f
	}
	q = L
a:
	return base.I32_wrap_i64(q)
b:
	return 0
c:
	e = base.I64_extend_i32_u(l3)
	b = l0
	c = l1
	N = l2
	y = x
g:
	Z = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	z = Z*e + y
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(z)
	h = 4
	aa = int64(*(*uint32)(unsafe.Add(a, uint32(c+h))))
	f = 32
	A = aa*e + int64(uint64(z)>>(uint(f)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+h))) = uint32(A)
	O = 8
	ab = int64(*(*uint32)(unsafe.Add(a, uint32(c+O))))
	B = ab*e + int64(uint64(A)>>(uint(f)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+O))) = uint32(B)
	P = 12
	ac = int64(*(*uint32)(unsafe.Add(a, uint32(c+P))))
	C = ac*e + int64(uint64(B)>>(uint(f)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+P))) = uint32(C)
	o = int64(uint64(C) >> (uint(f) % 64))
	Q = 16
	R = b + Q
	S = c + Q
	i = N - h
	if uint32(h) <= uint32(i) {
		b = R
		c = S
		N = i
		y = o
		goto g
	}
	if i == 0 {
		q = o
		goto a
	}
	r = R
	s = S
	t = i
	D = o
	goto d
}
func Fn14381(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, bc, bd, Z, be, bf, bg, aa, u, ab, v, w, ac, x int32
	var c, d, e, ad, y, ae, af, ag, ah, k, ai, z, aj, A, ak, B int32
	var al, C, am, D, an, E, F, ao, ap, aq, l, n, o, p, j, q int32
	var ar, as, at, G, au, av, aw, H, ax, r, s, t, I, ay, az, aA int32
	var aB, J, aC, aD, aE, aF, aG, K, aH, L, N, aI, aJ, O, P, Q int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, R, aW, S, f int32
	var g, aX, aY, aZ, a0, a1, a2, a3, a4, T, a5, a6, U, a7, a8, a9 int32
	var ba, V, W, X, bh, bb, Y int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	i = h - b
	if i < 0 {
		goto e
	}
	bf = Fn14345(m, l0, h)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf == 0 {
		goto f
	}
	aa = 0
	if h == aa {
		Y = aa
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = b << 2
	v = u + ab
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	x = 0
	if b <= x {
		goto g
	}
	if 4 <= uint32(b) {
		goto h
	}
	n = u
	o = w
	p = ac
	j = b
	q = x
i:
	if j&1 != 0 {
		goto j
	}
	au = n
	av = o
	aw = p
	H = q
	ax = j
k:
	if j == 1 {
		L = H
		goto c
	}
	r = au
	s = av
	t = aw
	I = H
	ay = ax
l:
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	aA = az - I
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aA - aB
	J = 4
	aC = *(*int32)(unsafe.Add(a, uint32(s+J)))
	aD = base.B2i32(uint32(aA) < uint32(aB)) + base.B2i32(uint32(az) < uint32(I))
	aE = aC - aD
	aF = *(*int32)(unsafe.Add(a, uint32(t+J)))
	*(*int32)(unsafe.Add(a, uint32(r+J))) = aE - aF
	aG = base.B2i32(uint32(aE) < uint32(aF)) + base.B2i32(uint32(aC) < uint32(aD))
	K = 8
	aH = ay - 2
	if aH != 0 {
		r = r + K
		s = s + K
		t = t + K
		I = aG
		ay = aH
		goto l
	}
	L = aG
c:
	N = L
m:
	if i == 0 {
		V = v
		goto d
	}
	aI = w + ab
	aJ = i & 3
	if aJ != 0 {
		goto n
	}
	aU = N
	aV = aI
	R = v
	aW = i
o:
	if 4294967292 < uint32(b-h) {
		V = R
		goto d
	}
	S = aU
	f = aV
	g = R
	aX = aW
p:
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aY - S
	aZ = 4
	a0 = *(*int32)(unsafe.Add(a, uint32(f+aZ)))
	a1 = 0
	a2 = base.B2i32(aY == a1) & S
	*(*int32)(unsafe.Add(a, uint32(g+aZ))) = a0 - a2
	a3 = 8
	a4 = *(*int32)(unsafe.Add(a, uint32(f+a3)))
	if a0 != 0 {
		goto q
	}
	T = a2
r:
	*(*int32)(unsafe.Add(a, uint32(g+a3))) = a4 - T
	a5 = 12
	a6 = *(*int32)(unsafe.Add(a, uint32(f+a5)))
	if a4 != 0 {
		goto s
	}
	U = T
t:
	*(*int32)(unsafe.Add(a, uint32(g+a5))) = a6 - U
	if a6 != 0 {
		goto u
	}
	a7 = U
v:
	a8 = 16
	a9 = g + a8
	ba = aX - 4
	if ba != 0 {
		S = a7
		f = f + a8
		g = a9
		aX = ba
		goto p
	}
	V = a9
d:
	W = V - 4
	X = h
w:
	bh = *(*int32)(unsafe.Add(a, uint32(W)))
	if bh != 0 {
		Y = X
		goto b
	}
	bb = X - 1
	if bb != 0 {
		W = W - 4
		X = bb
		goto w
	}
	Y = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Y
	return 1
e:
	Fn14959(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Fn14960(m, 8986033, 142, 8989653)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Z = 0
	Fn14961(m, 3, 100, Z, Z)
	a = m.M
	be = m.ExcPending
	if be == 0 {
		return 0
	}
a:
	return 0
f:
	return 0
g:
	N = 0
	goto m
h:
	c = u
	d = w
	e = ac
	ad = b
	y = x
x:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	af = ae - y
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c))) = af - ag
	if uint32(ae) < uint32(y) {
		goto y
	}
	ah = 0
z:
	k = 4
	ai = *(*int32)(unsafe.Add(a, uint32(d+k)))
	z = ah - base.B2i32(uint32(af) < uint32(ag)) + ai
	aj = *(*int32)(unsafe.Add(a, uint32(e+k)))
	*(*int32)(unsafe.Add(a, uint32(c+4))) = z - aj
	A = 8
	ak = *(*int32)(unsafe.Add(a, uint32(d+A)))
	B = ak - base.B2i32(uint32(z) < uint32(aj)) - base.B2i32(uint32(ai) < uint32(z))
	al = *(*int32)(unsafe.Add(a, uint32(e+A)))
	*(*int32)(unsafe.Add(a, uint32(c+A))) = B - al
	C = 12
	am = *(*int32)(unsafe.Add(a, uint32(d+C)))
	D = am - base.B2i32(uint32(B) < uint32(al)) - base.B2i32(uint32(ak) < uint32(B))
	an = *(*int32)(unsafe.Add(a, uint32(e+C)))
	*(*int32)(unsafe.Add(a, uint32(c+C))) = D - an
	E = base.B2i32(uint32(D) < uint32(an)) + base.B2i32(uint32(am) < uint32(D))
	F = 16
	ao = c + F
	ap = e + F
	aq = d + F
	l = ad - k
	if uint32(k) <= uint32(l) {
		c = ao
		d = aq
		e = ap
		ad = l
		y = E
		goto x
	}
	if l == 0 {
		L = E
		goto c
	}
	n = ao
	o = aq
	p = ap
	j = l
	q = E
	goto i
y:
	ah = -1
	goto z
j:
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	as = ar - q
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(n))) = as - at
	G = 4
	au = n + G
	av = o + G
	aw = p + G
	H = base.B2i32(uint32(as) < uint32(at)) + base.B2i32(uint32(ar) < uint32(q))
	ax = j - 1
	goto k
n:
	O = N
	P = aI
	Q = v
	aK = aJ
	aL = i
A:
	aM = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aM - O
	aN = 4
	aO = Q + aN
	aP = P + aN
	aQ = 1
	aR = aL - aQ
	aS = base.B2i32(aM == 0) & O
	aT = aK - aQ
	if aT != 0 {
		O = aS
		P = aP
		Q = aO
		aK = aT
		aL = aR
		goto A
	}
	aU = aS
	aV = aP
	R = aO
	aW = aR
	goto o
q:
	T = a1
	goto r
s:
	U = 0
	goto t
u:
	a7 = 0
	goto v
}
func Fn14681(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bA, bB, ak, bC, bD, bE, bF, bG, al, bH, v, w, x, bI, am, bJ int32
	var y, h, an, ao, ap, z, aq, ar, A, B, as, at, C, D, au, E int32
	var F, av, G, H, aw, ax, ay, az, aA, aB, aC, aD, bK, I, aE, aF int32
	var J, aG, K, L, aH, N, O, aI, P, Q, aJ, aK, c, aL, R, S int32
	var aM, bL, bM, bN, T, U, V, aN, bO, bP, bQ, W, aO, aP, bR, bS int32
	var aQ, aR, X, i, bT, d, aS, aT, aU, bU, bV, Y, Z, aV, aW, aX int32
	var aY, aZ, j, k, bW, bX, a0, a1, aa, l, bY, e, a2, a3, a4, bZ int32
	var b0, ab, ac, a5, a6, a7, a8, a9, n, o, b1, b2, ba, b3, b4, bb int32
	var b5, bc, bd, ad, p, b6, f, be, bf, bg, b7, b8, ae, af, bh, bi int32
	var bj, bk, bl, q, r, bm, bn, b9, ca, bo, cb, cc, bp, cd, bq, br int32
	var ag, s, ce, g, bs, bt, bu, cf, cg, ah, ai, bv, bw, bx, by, bz int32
	var t, u, aj, b int32
	if l0 == 0 {
		goto u
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bD == 0 {
		goto v
	}
w:
	Fn14959(m)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	Fn14960(m, 8985738, 145, 8844128)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	al = 0
	Fn14961(m, 3, 115, al, al)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	b = 0
b:
	return b
u:
	Fn14959(m)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	Fn14960(m, 8985738, 140, 8844128)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	ak = 0
	Fn14961(m, 3, 786690, ak, ak)
	a = m.M
	bC = m.ExcPending
	if bC == 0 {
		b = 0
		goto b
	}
a:
	return 0
x:
	v = 0
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = w - 1
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if bI&4 != 0 {
		goto y
	}
	if w == 0 {
		goto z
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(bK+x<<2)))
	aE = 0
	aF = 16
	J = int32(uint32(I) >> (uint(aF) % 32))
	if J != 0 {
		goto A
	}
	aG = aE
B:
	if J != 0 {
		goto C
	}
	K = I
D:
	L = int32(uint32(K) >> 8)
	if L != 0 {
		goto E
	}
	aH = 0
F:
	if L != 0 {
		goto G
	}
	N = K
H:
	O = int32(uint32(N) >> 4)
	if O != 0 {
		goto I
	}
	aI = 0
J:
	if O != 0 {
		goto K
	}
	P = N
L:
	Q = int32(uint32(P) >> 2)
	if Q != 0 {
		goto M
	}
	aJ = 0
N:
	if Q != 0 {
		goto O
	}
	aK = P
P:
	c = x<<5 | base.B2i32(I != aE) | aG | aH | aI | aJ + base.B2i32(1 < uint32(aK))
m:
	if c == 1 {
		goto Q
	}
	R = c - 2
	S = 0
	if R < S {
		T = S
		goto n
	}
	aM = int32(uint32(R) >> 5)
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bL <= aM {
		T = S
		goto n
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l1)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM+aM<<2)))
	T = int32(uint32(bN)>>(uint(R)%32)) & 1
n:
	if T != 0 {
		goto o
	}
	U = c - 3
	V = 0
	if U < V {
		W = V
		goto p
	}
	aN = int32(uint32(U) >> 5)
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bO <= aN {
		W = V
		goto p
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP+aN<<2)))
	W = int32(uint32(bQ)>>(uint(U)%32)) & 1
p:
	if W != 0 {
		goto o
	}
	aO = -100
R:
	aP = 0
	bR = Fn14679(m, 2, l0, c+1, -1, aP, l2)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR == 0 {
		b = aP
		goto b
	}
	if l1 != 0 {
		goto S
	}
	aQ = 0
T:
	if aQ == 0 {
		goto U
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if X != 0 {
		goto V
	}
	i = 1
W:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if X != bT {
		j = i
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aS < d {
		j = i
		goto c
	}
	if X != 0 {
		goto X
	}
	aT = -1
Y:
	if d < aS {
		goto q
	}
	if d <= 0 {
		goto Z
	}
	aU = d<<2 - 4
	bU = *(*int32)(unsafe.Add(a, uint32(l0)))
	bV = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = aU + bU
	Z = bV + aU
	aV = d + 1
aa:
	aW = *(*int32)(unsafe.Add(a, uint32(Y)))
	aX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(aX) < uint32(aW) {
		j = i
		goto c
	}
	if uint32(aW) < uint32(aX) {
		goto q
	}
	aY = 4
	aZ = aV - 1
	if 2 <= aZ {
		Y = Y - aY
		Z = Z - aY
		aV = aZ
		goto aa
	}
	k = 0
g:
	if k < 0 {
		goto h
	}
	bW = Fn14383(m, l0, l0, l1)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW == 0 {
		b = 0
		goto b
	}
	if l1 != 0 {
		goto ab
	}
	a0 = 0
ac:
	if a0 == 0 {
		goto ad
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aa != 0 {
		goto ae
	}
	l = 1
af:
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aa != bY {
		n = l
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if a2 < e {
		n = l
		goto d
	}
	if aa != 0 {
		goto ag
	}
	a3 = -1
ah:
	if e < a2 {
		goto r
	}
	if e <= 0 {
		goto ai
	}
	a4 = e<<2 - 4
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = a4 + bZ
	ac = b0 + a4
	a5 = e + 1
aj:
	a6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	a7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(a7) < uint32(a6) {
		n = l
		goto d
	}
	if uint32(a6) < uint32(a7) {
		goto r
	}
	a8 = 4
	a9 = a5 - 1
	if 2 <= a9 {
		ab = ab - a8
		ac = ac - a8
		a5 = a9
		goto aj
	}
	o = 0
i:
	if o < 0 {
		goto h
	}
	b1 = Fn14383(m, l0, l0, l1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 != 0 {
		goto h
	}
	b = 0
	goto b
v:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if base.B2i32(bE == 0) == 0 {
		goto x
	}
	goto w
y:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < am {
		goto ak
	}
	aC = v
al:
	if w != 0 {
		goto am
	}
	aD = 0
an:
	c = aD
	goto m
ak:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = bJ
	h = x
	an = v
	ao = am
	ap = v
ao:
	if h != 0 {
		goto ap
	}
	z = -1
aq:
	aq = 0
	ar = 16
	A = *(*int32)(unsafe.Add(a, uint32(y)))
	B = int32(uint32(A) >> (uint(ar) % 32))
	if B != 0 {
		goto ar
	}
	as = aq
as:
	at = 0
	if B != 0 {
		goto at
	}
	C = A
au:
	D = int32(uint32(C) >> 8)
	if D != 0 {
		goto av
	}
	au = at
aw:
	if D != 0 {
		goto ax
	}
	E = C
ay:
	F = int32(uint32(E) >> 4)
	if F != 0 {
		goto az
	}
	av = 0
aA:
	if F != 0 {
		goto aB
	}
	G = E
aC:
	H = int32(uint32(G) >> 2)
	if H != 0 {
		goto aD
	}
	aw = 0
aE:
	if H != 0 {
		goto aF
	}
	ax = G
aG:
	if h != 0 {
		goto aH
	}
	ay = as | base.B2i32(A != at) | au | av | aw + base.B2i32(1 < uint32(ax))
aI:
	az = (z^-1)&32 + an + ay
	aA = 1
	aB = ao - aA
	if aB != 0 {
		y = y + 4
		h = h - aA
		an = az
		ao = aB
		ap = z
		goto ao
	}
	aC = az
	goto al
ap:
	z = ap
	goto aq
ar:
	as = ar
	goto as
at:
	C = B
	goto au
av:
	au = 8
	goto aw
ax:
	E = D
	goto ay
az:
	av = 4
	goto aA
aB:
	G = F
	goto aC
aD:
	aw = 2
	goto aE
aF:
	ax = H
	goto aG
aH:
	ay = aq
	goto aI
am:
	aD = aC
	goto an
z:
	c = 0
	goto m
A:
	aG = aF
	goto B
C:
	K = J
	goto D
E:
	aH = 8
	goto F
G:
	N = L
	goto H
I:
	aI = 4
	goto J
K:
	P = O
	goto L
M:
	aJ = 2
	goto N
O:
	aK = Q
	goto P
Q:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aL
	b = 1
	goto b
j:
	b = aj
	goto b
o:
	bm = -100
aJ:
	bn = 0
	b9 = Fn14679(m, 2, l0, c, -1, bn, l2)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 == 0 {
		aj = bn
		goto j
	}
	bo = bm + 1
	if bo == 0 {
		goto aK
	}
	if l1 != 0 {
		goto aL
	}
	bq = 0
aM:
	if bq == 0 {
		goto aN
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ag != 0 {
		goto aO
	}
	s = 1
aP:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ag != ce {
		t = s
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bs < g {
		t = s
		goto e
	}
	if ag != 0 {
		goto aQ
	}
	bt = -1
aR:
	if g < bs {
		goto s
	}
	if g <= 0 {
		goto aS
	}
	bu = g<<2 - 4
	cf = *(*int32)(unsafe.Add(a, uint32(l0)))
	cg = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = bu + cf
	ai = cg + bu
	bv = g + 1
aT:
	bw = *(*int32)(unsafe.Add(a, uint32(ah)))
	bx = *(*int32)(unsafe.Add(a, uint32(ai)))
	if uint32(bx) < uint32(bw) {
		t = s
		goto e
	}
	if uint32(bw) < uint32(bx) {
		goto s
	}
	by = 4
	bz = bv - 1
	if 2 <= bz {
		ah = ah - by
		ai = ai - by
		bv = bz
		goto aT
	}
	u = 0
k:
	if 0 <= u {
		bm = bo
		goto aJ
	}
	aj = 1
	goto j
aU:
	aj = 1
	goto j
h:
	ba = aO + 1
	if ba == 0 {
		goto aV
	}
	if l1 != 0 {
		goto aW
	}
	bc = 0
aX:
	if bc == 0 {
		goto aY
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ad != 0 {
		goto aZ
	}
	p = 1
a0:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ad != b6 {
		q = p
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	be = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if be < f {
		q = p
		goto f
	}
	if ad != 0 {
		goto a1
	}
	bf = -1
a2:
	if f < be {
		goto t
	}
	if f <= 0 {
		goto a3
	}
	bg = f<<2 - 4
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = bg + b7
	af = b8 + bg
	bh = f + 1
a4:
	bi = *(*int32)(unsafe.Add(a, uint32(ae)))
	bj = *(*int32)(unsafe.Add(a, uint32(af)))
	if uint32(bj) < uint32(bi) {
		q = p
		goto f
	}
	if uint32(bi) < uint32(bj) {
		goto t
	}
	bk = 4
	bl = bh - 1
	if 2 <= bl {
		ae = ae - bk
		af = af - bk
		bh = bl
		goto a4
	}
	r = 0
l:
	if 0 <= r {
		aO = ba
		goto R
	}
	goto aU
S:
	aQ = l0
	goto T
U:
	if l0 != 0 {
		goto a5
	}
	aR = base.B2i32(l1 != 0)
a6:
	k = aR
	goto g
a5:
	aR = -1
	goto a6
V:
	i = -1
	goto W
c:
	k = j
	goto g
X:
	aT = 1
	goto Y
q:
	j = aT
	goto c
Z:
	k = 0
	goto g
ab:
	a0 = l0
	goto ac
ad:
	if l0 != 0 {
		goto a7
	}
	a1 = base.B2i32(l1 != 0)
a8:
	o = a1
	goto i
a7:
	a1 = -1
	goto a8
ae:
	l = -1
	goto af
d:
	o = n
	goto i
ag:
	a3 = 1
	goto ah
r:
	n = a3
	goto d
ai:
	o = 0
	goto i
aV:
	Fn14959(m)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	Fn14960(m, 8985738, 180, 8844128)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	bb = 0
	Fn14961(m, 3, 113, bb, bb)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b = 0
	goto b
aW:
	bc = l0
	goto aX
aY:
	if l0 != 0 {
		goto a9
	}
	bd = base.B2i32(l1 != 0)
ba:
	r = bd
	goto l
a9:
	bd = -1
	goto ba
aZ:
	p = -1
	goto a0
f:
	r = q
	goto l
a1:
	bf = 1
	goto a2
t:
	q = bf
	goto f
a3:
	r = 0
	goto l
aK:
	Fn14959(m)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	Fn14960(m, 8985738, 193, 8844128)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	bp = 0
	Fn14961(m, 3, 113, bp, bp)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	b = 0
	goto b
aL:
	bq = l0
	goto aM
aN:
	if l0 != 0 {
		goto bb
	}
	br = base.B2i32(l1 != 0)
bc:
	u = br
	goto k
bb:
	br = -1
	goto bc
aO:
	s = -1
	goto aP
e:
	u = t
	goto k
aQ:
	bt = 1
	goto aR
s:
	t = bt
	goto e
aS:
	u = 0
	goto k
}
func Fn15337(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, b int32
	var S, T, U, V, W int64
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(l0))) = c + d
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e + f
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g + h
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + j
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = k + l
	n = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n + o
	p = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = p + q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = r + s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = t + u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = v + w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = x - y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = z - A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = B - C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = D - E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = F - G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = H - I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = J - K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = L - N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = O - P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = Q - R
	S = *(*int64)(unsafe.Add(a, uint32(l1)+80))
	T = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	U = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	V = *(*int64)(unsafe.Add(a, uint32(l1)+104))
	W = *(*int64)(unsafe.Add(a, uint32(l1)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = W
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = V
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = U
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = T
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = S
	b = 120
	Fn15331(m, l0+b, l1+b, 23415152)
	a = m.M
	return
}
func Fn15807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, I, h, o, J, K, L, x, N, y, O, z, A, B, P, b int32
	var Q, C, R, p, g, q, r, i, S, T, U, j, D, f, E, k int32
	var d, F, V, s, t, W, G, u, l, X, Y, Z, n, v, w, aa int32
	var ab, ac, ad, H, ae, e int32
	c = 0
	I = m.G0
	h = I - 48
	m.G0 = h
	o = Fn15763(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if o == 0 {
		e = c
		goto b
	}
	if 18 <= uint32(l1) {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	if y == 0 {
		e = c
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if base.B2i32(O == 1) == 0 {
		e = c
		goto b
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(l3))) = l0
	A = o + l1<<2
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if B == z {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	b = P
j:
	Q = base.B2i32(b <= 0)
	if b <= 0 {
		f = c
		goto e
	}
	if 10 <= uint32(b) {
		goto k
	}
	p = h
l:
	g = 0
	q = p
m:
	r = *(*int32)(unsafe.Add(a, uint32(A+4)))
	i = 0
	if r == i {
		j = i
		goto c
	}
	if g < 0 {
		j = i
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	if S <= g {
		j = i
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(r)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T+g<<2)))
	j = U
c:
	*(*int32)(unsafe.Add(a, uint32(q))) = j
	D = g + 1
	if b != D {
		g = D
		q = q + 4
		goto m
	}
	f = p
e:
	if Q|f == 0 {
		e = c
		goto b
	}
	E = 1
	if 0 < b {
		goto n
	}
o:
	if f == h {
		e = E
		goto b
	}
	Fn15841(m, f, 8987578, 259)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	e = E
b:
	m.G0 = h + 48
	return e
a:
	return 0
h:
	Fn14959(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn14960(m, 8987578, 37, 8722876)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	x = 0
	Fn14961(m, 15, 524550, x, x)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	e = c
	goto b
i:
	b = -1
	goto j
k:
	C = Fn15743(m, b, 4, 8987578, 242)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if C == 0 {
		f = c
		goto e
	}
	p = C
	goto l
n:
	k = f
	d = 0
p:
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if F == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if V == 0 {
		goto f
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if t == s {
		v = s
		goto g
	}
	if t == 0 {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(t)))
	G = W
r:
	if G <= d {
		v = s
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	l = 0
	if u == l {
		n = l
		goto d
	}
	if d < 0 {
		n = l
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	if X <= d {
		n = l
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(u)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+d<<2)))
	n = Z
d:
	v = n
g:
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	ab = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(w)+12))
	m.T0[ac].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, l2, v, l3, d, aa, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
f:
	H = d + 1
	if b != H {
		k = k + 4
		d = H
		goto p
	}
	goto o
q:
	G = -1
	goto r
}
func Fn16210(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, l, c, n, h, o, p, q, r, s, i, t, d, u, v, w int32
	var x, y, z, A, B, e, C, D, E, F, G, H, I, J, f, K int32
	var L, N, O, P, Q, R, S, g, T, U, V, W, X, Y, j, Z int32
	var k int32
	b = Fn16067(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	switch l1 - 21 {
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
	case 5:
		goto h
	default:
	}
	Fn14959(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn14960(m, 8987398, 179, 8808050)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 33, 112, j, j)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
b:
	k = 0
i:
	return k
a:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	g = Fn14131(m, 23542392)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g
	if g == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	V = Fn14032(m, U, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto b
	}
	return 1
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	f = Fn14131(m, 23542316)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	if f == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	N = Fn14032(m, L, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto b
	}
	P = Fn16067(m, 21)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	*(*int32)(unsafe.Add(a, uint32(S))) = P
	return 1
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	e = Fn14131(m, 23541800)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	if e == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = Fn14032(m, D, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	G = Fn16067(m, 21)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(J))) = G
	return 1
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	d = Fn14131(m, 23542140)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
	if d == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = Fn14032(m, v, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	y = Fn16067(m, 21)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = *(*int32)(unsafe.Add(a, uint32(A)+20))
	*(*int32)(unsafe.Add(a, uint32(B))) = y
	return 1
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	i = Fn14086(m, 4)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i
	if i == 0 {
		goto b
	}
	return 1
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	c = Fn14131(m, 23541364)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	if c == 0 {
		goto b
	}
	h = 1
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = Fn14032(m, o, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		k = h
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn14126(m, r, 23541364)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	goto b
}
func Fn16368(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, s, t, g, u, v, w, b, x, y, h, z, i, j, A int32
	var B, d, C, D, E, k, l, F, G, e, H, I, J, n, K, L int32
	var N, f, O, P, Q, c, R, o, p, S, T, U, V, W int32
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q != 0 {
		goto f
	}
g:
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14960(m, 8985575, 138, 8419210)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 3, 107, g, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return 0
h:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if v == -1 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w != 0 {
		goto j
	}
k:
	Fn14959(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn14960(m, 8985575, 96, 8792128)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 3, 107, h, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = 0
b:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if R == 32 {
		goto l
	}
m:
	if c != 0 {
		goto e
	}
	return 0
f:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if r != 0 {
		goto h
	}
	goto g
a:
	return 0
e:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if p != 0 {
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = Fn14391(m, l0, l0, o, U, l2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	return V
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 0
	goto e
o:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if i == -1 {
		goto p
	}
	j = i + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = j
	if j != 32 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if A == 0 {
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if B&2 != 0 {
		goto c
	}
	d = 0
	C = Fn16367(m, l1, d, d, l2, d, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto d
	}
	c = d
	goto b
j:
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b != 0 {
		goto o
	}
	goto k
d:
	c = 1
	goto b
c:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if E&1 != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if k != 0 {
		goto q
	}
	n = 0
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = Fn14391(m, b, b, b, K, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		c = n
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = Fn14391(m, f, f, f, O, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		c = n
		goto b
	}
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 1
	goto c
q:
	l = 0
	F = Fn14399(m, b, b, b, k, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		c = l
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	I = Fn14399(m, e, e, e, H, l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto d
	}
	c = l
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 0
	goto m
n:
	S = Fn14398(m, l0, l0, o, p, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	return S
}
func Fn16523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var p, d, i, j, b, q, r, s, k, l, t, u, v, g, w, x int32
	var h, y, f, z, A, B, C, D, E, F, e, G, n, H, I, J int32
	var K, L, N, O, o, P, Q, c int32
	p = m.G0
	d = p - 16
	m.G0 = d
	switch l1 - 3 {
	case 0:
		goto d
	case 1:
		goto e
	default:
		c = 0
	}
b:
	m.G0 = d + 16
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l6
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	o = 0
	P = Fn16525(m, l0, d+4, o, o)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	c = P
	goto b
d:
	i = 1
	if l2 == 0 {
		c = i
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = Fn15839(m, 12, 8984654, 138)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	r = Fn15852(m, l2, 8984654, 145)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l5
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if l6 == 0 {
		goto g
	}
	u = Fn15852(m, l6, 8984654, 148)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	g = Fn16466(m, l2, l5, l6)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if g == 0 {
		f = 0
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if x == 0 {
		f = g
		goto c
	}
	h = g
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if y != 0 {
		goto i
	}
	f = h
c:
	Fn16471(m, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn15841(m, A, 8984654, 118)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn15841(m, C, 8984654, 119)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15841(m, b, 8984654, 120)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		c = 0
		goto b
	}
a:
	return 0
f:
	c = 0
	goto b
i:
	Fn16471(m, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if j == 0 {
		goto j
	}
	n = j
k:
	H = Fn16457(m, n, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if 0 < H {
		c = i
		goto b
	}
l:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn15841(m, J, 8984654, 118)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn15841(m, L, 8984654, 119)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn15841(m, b, 8984654, 120)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = 0
	goto b
g:
	k = 0
	l = Fn16466(m, l2, l5, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if l != 0 {
		h = l
		goto h
	}
	f = k
	goto c
j:
	e = Fn16444(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if e != 0 {
		goto m
	}
n:
	if e == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	n = e
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 10430
	goto n
}
func Fn16560(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, v, b, w, g, c, x, e, h, y, z, A, d, i, B, C int32
	var D, n, E, F, G, H, o, p, I, j, J, K, q, L, N, O int32
	var P, Q, r, f, R, s, S, T, U, V, W, X, Y, t, Z, aa int32
	var u, ab, l int32
	_ = F
	k = 0
	v = m.G0
	b = v - 16
	m.G0 = b
	if l2 == k {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = w
f:
	c = Fn16445(m, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c != 0 {
		goto g
	}
h:
	if c != 0 {
		goto i
	}
	Fn14959(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn14960(m, 8978974, 115, 9039060)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	u = 0
	Fn14961(m, 34, 524303, u, u)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	l = k
d:
	m.G0 = b + 16
	return l
e:
	g = -1
	goto f
a:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 10453
	goto h
i:
	if 0 < g {
		goto j
	}
k:
	l = c
	goto d
j:
	e = k
l:
	h = 0
	if l2 == h {
		d = h
		goto c
	}
	if e < 0 {
		d = h
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if y <= e {
		d = h
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z+e<<2)))
	d = A
c:
	i = Fn14131(m, 23551364)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if i == 0 {
		goto m
	}
	F = Fn16457(m, c, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = 59
	p = Fn27947(m, H, o)
	a = m.M
	I = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if I == o {
		goto n
	}
	j = 0
o:
	if j == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j + 1
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	O = *(*int32)(unsafe.Add(a, uint32(i)+4))
	P = Fn16749(m, O, l1, b+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = Fn15853(m, r, j-r, 8978974, 134)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	s = Fn16071(m, f, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	if s != 0 {
		goto q
	}
	Fn14959(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn14960(m, 8978974, 138, 9039060)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	Fn14961(m, 34, 119, 8560257, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn15841(m, f, 8978974, 140)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	Fn16460(m, c, 10454)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	l = 0
	goto d
q:
	Fn15841(m, f, 8978974, 143)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	t = e + 1
	if g != t {
		e = t
		goto l
	}
	goto k
m:
	Fn14959(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn14960(m, 8978974, 121, 9039060)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 34, 524301, n, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
n:
	j = p
	goto o
p:
	Fn14959(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn14960(m, 8978974, 127, 9039060)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	q = 0
	Fn14961(m, 34, 143, q, q)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16577(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, C, r, D, E, s, c, t, g, F, u, G, H, k, l, I int32
	var J, R, K, S, T, d, U, V, v, W, X, Y, Z, L, aa, ab int32
	var ac, ad, b, n, ae, af, N, ag, O, w, o, ah, ai, aj, p, ak int32
	var h, q, al, e, am, P, x, y, z, A, an, ao, Q, ap, i, j int32
	var aq, ar, B int32
	f = 0
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == f {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	D = 8822905
	E = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if E == 0 {
		goto h
	}
	s = r + 1
	c = D
	t = 7
	g = E
i:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if g != F {
		k = c
		l = g
		goto c
	}
	if F == 0 {
		k = c
		l = g
		goto c
	}
	if t == 0 {
		k = c
		l = g
		goto c
	}
	u = 1
	G = c + u
	H = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if H != 0 {
		s = s + u
		c = G
		t = t - u
		g = H
		goto i
	}
	k = G
	l = 0
c:
	I = k
	J = l
j:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if J-R == 0 {
		goto k
	}
	T = Fn27948(m, r, 8822987)
	a = m.M
	if T != 0 {
		B = f
		goto d
	}
	d = Fn14131(m, 23564856)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if d == 0 {
		B = -1
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	v = Fn16537(m, l1, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if v == 0 {
		goto l
	}
	ab = Fn16808(m, d, v)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn16538(m, l1, v)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	n = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	Fn16987(m, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ab == 0 {
		i = n
		j = b
		goto b
	}
	if b == 0 {
		goto m
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	N = af
n:
	if N <= 0 {
		i = n
		j = b
		goto b
	}
	if b == 0 {
		goto o
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	O = ag
p:
	w = O - 1
	o = 0
	if b == o {
		p = o
		goto e
	}
	if w < 0 {
		p = o
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	if ah <= w {
		p = o
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+w<<2)))
	p = aj
e:
	ak = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if ak != 0 {
		goto q
	}
	h = 0
	q = b
r:
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	if al != 0 {
		goto s
	}
	e = Fn14131(m, 23552612)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	if e == 0 {
		goto t
	}
	if h != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = q
	P = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	return P
d:
	return B
b:
	Fn16460(m, i, 301)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn16460(m, j, 10474)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	B = -1
	goto d
f:
	Fn14959(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn14960(m, 8985758, y, 8823748)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Q = 0
	Fn14961(m, 34, A, Q, Q)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	i = x
	j = z
	goto b
g:
	x = 0
	y = 74
	z = f
	A = 124
	goto f
q:
	x = n
	y = 108
	z = b
	A = 161
	goto f
h:
	I = D
	J = 0
	goto j
k:
	K = Fn16579(m, l1, C)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if K != 0 {
		h = K
		q = f
		goto r
	}
	i = 0
	j = f
	goto b
a:
	return 0
l:
	Fn16987(m, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn14960(m, 8985758, 92, 8823748)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	L = 0
	Fn14961(m, 34, 150, L, L)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	return -1
m:
	N = -1
	goto n
o:
	O = -1
	goto p
s:
	x = h
	y = 115
	z = q
	A = 160
	goto f
t:
	i = h
	j = q
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	return 1
}
func Fn16661(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, n, o, e, p, q, c, r, s, t, u, v int32
	var w, f, g, h, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, d int32
	_ = v
	i = m.G0
	b = i - 208
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l == 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l2
	n = Fn14268(m, l1, 9336442, b - -64)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n <= 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		goto f
	}
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if z != 0 {
		goto h
	}
d:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if H == 0 {
		d = 1
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	I = Fn14268(m, l1, 9296386, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I <= 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = Fn16526(m, l1, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L <= 0 {
		goto b
	}
	O = Fn14268(m, l1, 9355080, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O <= 0 {
		goto b
	}
	d = 1
e:
	m.G0 = b + 208
	return d
b:
	d = 0
	goto e
a:
	return 0
f:
	p = Fn16077(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = Fn16070(m, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
	s = Fn14268(m, l1, 9297214, b+48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s <= 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = Fn16076(m, b+80, 128, u, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if c != 0 {
		goto i
	}
	f = 9355702
j:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	if c != 0 {
		goto k
	}
	g = 9355702
l:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	if c != 0 {
		goto m
	}
	h = 9355702
n:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 80
	x = Fn14268(m, l1, 9308133, b+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x <= 0 {
		goto b
	}
	goto g
i:
	f = 9258561
	goto j
k:
	g = 9258761
	goto l
m:
	h = c
	goto n
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	A = Fn14268(m, l1, 9295395, b+16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A <= 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = Fn16526(m, l1, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D <= 0 {
		goto b
	}
	F = Fn14268(m, l1, 9355080, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F <= 0 {
		goto b
	}
	goto d
	goto d
}
func Fn16754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, y, c, z, k, A, l, n, e, f, B, C, D, b, o, E int32
	var g, F, G, H, p, I, J, K, L, N, O, P, Q, R, S, q int32
	var T, U, r, h, i, V, W, X, Y, Z, aa, s, ab, ac, t, ad int32
	var ae, u, v, af, w, x, ag, ah, d int32
	j = 0
	y = m.G0
	c = y - 48
	m.G0 = c
	if l1 == j {
		goto g
	}
	if l1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = z
i:
	if k == 0 {
		goto j
	}
	if l1 == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = A
l:
	if l <= 0 {
		d = 1
		goto b
	}
	n = l3 + 4
	e = j
m:
	f = 0
	if l1 == f {
		b = f
		goto c
	}
	if e < 0 {
		b = f
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if B <= e {
		b = f
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C+e<<2)))
	b = D
c:
	o = Fn16821(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = Fn16077(m, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if l3 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l3
	G = Fn14268(m, l2, 8558177, c+32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if 0 < G {
		goto e
	}
	d = 0
b:
	m.G0 = c + 48
	return d
f:
	ag = Fn14268(m, l2, x, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	d = base.B2i32(0 < ag)
	goto b
g:
	x = 9328599
	goto f
h:
	k = -1
	goto i
j:
	x = 9328579
	goto f
k:
	l = -1
	goto l
n:
	d = u
	goto b
a:
	return 0
e:
	if g == 0 {
		goto o
	}
	N = Fn16070(m, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = N
	P = Fn14268(m, l2, 9337073, c+16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if !(0 < P) {
		d = 0
		goto b
	}
p:
	if b == 0 {
		goto q
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	S = Fn16461(m, R)
	a = m.M
	q = S
r:
	if q != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	ad = Fn14268(m, l2, 9328563, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if 0 < ad {
		goto d
	}
	d = 0
	goto b
o:
	p = 0
	I = Fn14043(m, l2, o)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I <= 0 {
		d = p
		goto b
	}
	K = Fn14245(m, l2, 9337538)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K <= 0 {
		d = p
		goto b
	}
	goto p
d:
	u = 1
	v = e + u
	if l1 == 0 {
		goto t
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = af
u:
	if v < w {
		e = v
		goto m
	}
	goto n
q:
	q = 0
	goto r
s:
	if b == 0 {
		goto v
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	U = Fn16461(m, T)
	a = m.M
	r = U
w:
	if r <= 0 {
		goto d
	}
	h = 0
	i = h
x:
	V = Fn16822(m, b, i)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn16967(m, l2, g, V, n)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X <= 0 {
		d = h
		goto b
	}
	Z = Fn14245(m, l2, 9355080)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z <= 0 {
		d = h
		goto b
	}
	s = i + 1
	if b == 0 {
		goto y
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ac = Fn16461(m, ab)
	a = m.M
	t = ac
z:
	if s < t {
		i = s
		goto x
	}
	goto d
v:
	r = 0
	goto w
y:
	t = 0
	goto z
t:
	w = -1
	goto u
}
func Fn16893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, q, b, r, s, t, u, v, h, c, w, x, y, i, z, j int32
	var A, B, C, D, k, E, l, d, F, n, G, H, I, J, o, K int32
	var L, p, N, O, e, f, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if g != 0 {
		goto i
	}
j:
	b = Fn15839(m, 12, 8985290, 70)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	if l0 == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = Fn16077(m, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 746 {
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h != 0 {
		j = h
		goto e
	}
	c = Fn16447(m, 10695)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if c != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	if c != 0 {
		j = c
		goto e
	}
	Fn14959(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn14960(m, 8985290, 85, 8850804)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 34, 524299, i, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	Fn15841(m, b, 8985290, 129)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
d:
	return 0
i:
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	if uint32(g) <= uint32(q) {
		goto d
	}
	goto j
a:
	return 0
c:
	if l4 == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if l != 0 {
		n = l
		goto g
	}
	d = Fn16444(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if d != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = d
	if d != 0 {
		n = d
		goto g
	}
	o = 99
p:
	Fn14959(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn14960(m, 8985290, o, 8850804)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	p = 0
	Fn14961(m, 34, 524303, p, p)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if l0 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == O {
		goto q
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f - 1
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = base.B2i32(P != 0) | base.B2i32(f < 3)
h:
	goto b
k:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	goto c
e:
	A = Fn16457(m, j, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto c
	}
	Fn14959(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn14960(m, 8985290, 89, 8850804)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 34, 524303, k, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 10696
	goto m
f:
	I = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = I + 1
	if l2 == 0 {
		goto r
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = J + 1
	return b
g:
	G = Fn16457(m, n, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto f
	}
	o = 103
	goto p
n:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 10697
	goto o
r:
	return b
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto b
}
func Fn17600(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, D, b, n, o, p, q, E, d, r, h, s, e, t, f, g int32
	var u, v, w, i, x, y, j, k, z, A, B, C, F, G int32
	var c, H, I, J, K, L int64
	l = 0
	D = m.G0
	b = D + -64
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l1)+80)) = -1
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	n = l1 + 96
	o = *(*int32)(unsafe.Add(a, uint32(l1)+228))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+224))
	q = 128 - p
	if q != 0 {
		goto c
	}
d:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+224))
	Fn17599(m, l1, n, E)
	a = m.M
	if o&7 != 0 {
		goto e
	}
	d = l0
f:
	r = o + 7
	h = int32(uint32(r) >> 3)
	if h == 0 {
		goto a
	}
	s = h & 3
	if 32 <= uint32(r) {
		goto g
	}
	x = l
h:
	y = x << 3
	j = d + y
	k = l1 + y
	z = s
i:
	L = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(j))) = L
	A = 8
	B = z - 1
	if B != 0 {
		j = j + A
		k = k + A
		z = B
		goto i
	}
a:
	if l0 != d {
		goto j
	}
k:
	Fn15844(m, l1, 232)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	m.G0 = b - -64
	return 1
c:
	base.MemoryFill(m, n+p, int32(0), q)
	goto d
e:
	d = b
	goto f
g:
	e = 0
	t = l
l:
	f = e + d
	g = l1 + e
	H = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(f))) = H
	u = 8
	I = *(*int64)(unsafe.Add(a, uint32(g+u)))
	*(*int64)(unsafe.Add(a, uint32(f+u))) = I
	v = 16
	J = *(*int64)(unsafe.Add(a, uint32(g+v)))
	*(*int64)(unsafe.Add(a, uint32(f+v))) = J
	w = 24
	K = *(*int64)(unsafe.Add(a, uint32(g+w)))
	*(*int64)(unsafe.Add(a, uint32(f+w))) = K
	i = t + 4
	if h&536870908 != i {
		e = e + 32
		t = i
		goto l
	}
	if s == 0 {
		goto a
	}
	x = i
	goto h
j:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+228))
	if C != 0 {
		goto m
	}
n:
	Fn15844(m, d, 64)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto k
m:
	base.MemoryCopy(m, l0, d, C)
	goto n
b:
	return 0
}
func Fn18733(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bW, bX, bY, bZ, U, b0, b1, at, b2, b3, b4, au, b5, b6, b7, b8 int32
	var av, b9, ca, aw, b, cb, e, cc, cd, ce, cf, cg, ch, ci, cj, ck int32
	var cl, ax, cm, c, u, v, cn, co, j, k, f, V, ay, W, az, o int32
	var p, aA, aB, X, aC, aD, Y, aE, aF, aG, aH, aI, w, cp, aJ, Z int32
	var aK, aa, aL, ab, aM, aN, aO, aP, aQ, x, aR, cq, y, aS, aT, ac int32
	var ad, z, aU, aV, cr, A, aW, aX, cs, B, aY, aZ, a0, a1, q, a2 int32
	var ct, C, a3, ae, af, D, a4, a5, cu, E, a6, a7, cv, F, a8, a9 int32
	var ba, h, bb, G, cw, d, bc, bd, H, I, cx, cy, l, n, g, ag int32
	var be, ah, bf, r, s, bg, bh, ai, bi, bj, aj, bk, bl, bm, bn, bo int32
	var J, cz, bp, ak, bq, al, br, am, bs, bt, bu, bv, bw, K, bx, cA int32
	var L, by, bz, an, ao, N, bA, bB, cB, O, bC, bD, cC, P, bE, bF int32
	var bG, bH, t, bI, cD, Q, bJ, ap, aq, R, bK, bL, cE, S, bM, bN int32
	var cF, T, bO, bP, bQ, i, ar, bR, bS, bT, cG, cH, cI, cJ, bU, cK int32
	var cL, as, cM, bV int32
	_ = cl
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bW != 0 {
		goto i
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+16))
	bZ = Fn14336(m, bY)
	a = m.M
	U = base.I32_div_s(bZ+7, int32(8))
	if l1 == 0 {
		goto j
	}
	if l4 != U {
		goto k
	}
	if l2 == 0 {
		goto e
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(l4) <= uint32(b6) {
		goto e
	}
	Fn14959(m)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	Fn14960(m, 8980184, 399, 8596516)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	av = 0
	Fn14961(m, 57, 217, av, av)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	return 0
i:
	bV = -2
l:
	return bV
j:
	if U != 0 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = U
		return 1
	}
	Fn14959(m)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	Fn14960(m, 8980184, 377, 8596516)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	at = 0
	Fn14961(m, 57, 158, at, at)
	a = m.M
	b2 = m.ExcPending
	if b2 == 0 {
		return 0
	}
a:
	return 0
k:
	Fn14959(m)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	Fn14960(m, 8980184, 389, 8596516)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	au = 0
	Fn14961(m, 57, 142, au, au)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	return 0
e:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(ca)+16))
	b = Fn14340(m)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	e = Fn14340(m)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if aw == 0 {
		goto d
	}
	if b == 0 {
		goto d
	}
	if e == 0 {
		goto d
	}
	cd = Fn14349(m, l3, l4, b)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd == 0 {
		goto d
	}
	cf = Fn14344(m, e, aw)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if cf == 0 {
		goto d
	}
	ch = Fn14430(m, e, 1)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ch != 0 {
		goto m
	}
d:
	Fn14339(m, b)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	Fn14339(m, e)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	return 0
m:
	cl = 23344248
	ax = 0
	cm = m.G0
	c = cm - 16
	if b == 0 {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, _consts[156]))
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if cn&4 == 0 {
		goto o
	}
p:
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = *(*int32)(unsafe.Add(a, _consts[157]))
	if j < k {
		goto q
	}
	f = k
r:
	if f <= 0 {
		x = ax
		goto s
	}
	V = v
	ay = ax
	W = u
	az = f
t:
	o = *(*int32)(unsafe.Add(a, uint32(V)))
	p = *(*int32)(unsafe.Add(a, uint32(W)))
	aA = o ^ p
	aB = 31
	X = (o - p ^ p | aA ^ o) >> (uint(aB) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = X
	aC = -1
	aD = X ^ aC
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aD
	Y = (p ^ (o ^ (p - o) | aA)) >> (uint(aB) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Y
	aE = Y ^ aC
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aE
	aF = 1
	aG = aE&(X|ay&aD) | Y&aF
	aH = 4
	aI = az - aF
	if aI != 0 {
		V = V + aH
		ay = aG
		W = W + aH
		az = aI
		goto t
	}
	x = aG
s:
	if j <= k {
		q = x
		goto f
	}
	aR = j - f
	if aR&1 != 0 {
		goto u
	}
	ac = x
	ad = f
v:
	if aR == 1 {
		q = ac
		goto f
	}
	z = v + ad<<2
	aU = j - ad
	aV = ac
w:
	cr = *(*int32)(unsafe.Add(a, uint32(z)))
	if cr != 0 {
		goto x
	}
	A = -1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	aW = -1
	aX = A ^ aW
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aX
	cs = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if cs != 0 {
		goto z
	}
	B = aW
A:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	aY = B ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aY
	aZ = 1
	a0 = aY&aZ | B&(aX&aZ|aV&A)
	a1 = aU - 2
	if a1 != 0 {
		z = z + 8
		aU = a1
		aV = a0
		goto w
	}
	q = a0
f:
	if k <= j {
		h = q
		goto b
	}
	a2 = k - f
	if a2&1 != 0 {
		goto B
	}
	ae = q
	af = f
C:
	if a2 == 1 {
		h = ae
		goto b
	}
	D = u + af<<2
	a4 = k - af
	a5 = ae
D:
	cu = *(*int32)(unsafe.Add(a, uint32(D)))
	if cu != 0 {
		goto E
	}
	E = -1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	a6 = -1
	a7 = E ^ a6
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a7
	cv = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if cv != 0 {
		goto G
	}
	F = a6
H:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	a8 = F ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a8
	a9 = a8 | F&(a7|a5&E)
	ba = a4 - 2
	if ba != 0 {
		D = D + 8
		a4 = ba
		a5 = a9
		goto D
	}
	h = a9
b:
	bb = h
I:
	if bb <= 0 {
		goto J
	}
	G = 0
	cw = m.G0
	d = cw - 16
	if e != 0 {
		goto K
	}
	bc = G
L:
	if bc == 0 {
		goto M
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if cx&4 == 0 {
		goto N
	}
O:
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if l < n {
		goto P
	}
	g = n
Q:
	if g <= 0 {
		K = G
		goto R
	}
	ag = I
	be = G
	ah = H
	bf = g
S:
	r = *(*int32)(unsafe.Add(a, uint32(ag)))
	s = *(*int32)(unsafe.Add(a, uint32(ah)))
	bg = r ^ s
	bh = 31
	ai = (r - s ^ s | bg ^ r) >> (uint(bh) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ai
	bi = -1
	bj = ai ^ bi
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bj
	aj = (s ^ (r ^ (s - r) | bg)) >> (uint(bh) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aj
	bk = aj ^ bi
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bk
	bl = 1
	bm = bk&(ai|be&bj) | aj&bl
	bn = 4
	bo = bf - bl
	if bo != 0 {
		ag = ag + bn
		be = bm
		ah = ah + bn
		bf = bo
		goto S
	}
	K = bm
R:
	if l <= n {
		t = K
		goto g
	}
	bx = l - g
	if bx&1 != 0 {
		goto T
	}
	an = K
	ao = g
U:
	if bx == 1 {
		t = an
		goto g
	}
	N = I + ao<<2
	bA = l - ao
	bB = an
V:
	cB = *(*int32)(unsafe.Add(a, uint32(N)))
	if cB != 0 {
		goto W
	}
	O = -1
X:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = O
	bC = -1
	bD = O ^ bC
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bD
	cC = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if cC != 0 {
		goto Y
	}
	P = bC
Z:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = P
	bE = P ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bE
	bF = 1
	bG = bE&bF | P&(bD&bF|bB&O)
	bH = bA - 2
	if bH != 0 {
		N = N + 8
		bA = bH
		bB = bG
		goto V
	}
	t = bG
g:
	if n <= l {
		i = t
		goto c
	}
	bI = n - g
	if bI&1 != 0 {
		goto aa
	}
	ap = t
	aq = g
ab:
	if bI == 1 {
		i = ap
		goto c
	}
	R = H + aq<<2
	bK = n - aq
	bL = ap
ac:
	cE = *(*int32)(unsafe.Add(a, uint32(R)))
	if cE != 0 {
		goto ad
	}
	S = -1
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = S
	bM = -1
	bN = S ^ bM
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bN
	cF = *(*int32)(unsafe.Add(a, uint32(R+4)))
	if cF != 0 {
		goto af
	}
	T = bM
ag:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = T
	bO = T ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bO
	bP = bO | T&(bN|bL&S)
	bQ = bK - 2
	if bQ != 0 {
		R = R + 8
		bK = bQ
		bL = bP
		goto ac
	}
	i = bP
c:
	ar = i
ah:
	if 0 <= ar {
		goto ai
	}
	bR = G
aj:
	bS = bR
	bT = int32(uint32(ar) >> 31)
ak:
	Fn14339(m, b)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	Fn14339(m, e)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if bT == 0 {
		goto al
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	as = Fn16373(m, l4, l3, l1, cL, 3)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if l2 == 0 {
		goto h
	}
	if as <= 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = as
h:
	bV = base.B2i32(0 < as)
	goto l
n:
	bb = 0 - base.B2i32(b == 0)
	goto I
am:
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cp = *(*int32)(unsafe.Add(a, _consts[157]))
	aJ = w - cp
	if aJ != 0 {
		h = aJ
		goto b
	}
	Z = 0
	if w <= Z {
		h = Z
		goto b
	}
	aK = w<<2 - 4
	aa = aK + u
	aL = w + 1
	ab = v + aK
an:
	aM = *(*int32)(unsafe.Add(a, uint32(ab)))
	aN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aM == aN {
		goto ao
	}
	if uint32(aN) < uint32(aM) {
		goto ap
	}
	aQ = -1
aq:
	h = aQ
	goto b
o:
	co = int32(*(*uint8)(unsafe.Add(a, _consts[158])))
	if co&4 == 0 {
		goto am
	}
	goto p
q:
	f = j
	goto r
ao:
	aO = 4
	aP = aL - 1
	if 2 <= aP {
		aa = aa - aO
		aL = aP
		ab = ab - aO
		goto an
	}
	h = Z
	goto b
ap:
	aQ = 1
	goto aq
u:
	cq = *(*int32)(unsafe.Add(a, uint32(v+f<<2)))
	if cq != 0 {
		goto ar
	}
	y = -1
as:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	aS = y ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aS
	aT = 1
	ac = aS&aT | y&x
	ad = f + aT
	goto v
ar:
	y = 0
	goto as
x:
	A = 0
	goto y
z:
	B = 0
	goto A
B:
	ct = *(*int32)(unsafe.Add(a, uint32(u+f<<2)))
	if ct != 0 {
		goto at
	}
	C = -1
au:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	a3 = C ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a3
	ae = a3 | C&q
	af = f + 1
	goto C
at:
	C = 0
	goto au
E:
	E = 0
	goto F
G:
	F = 0
	goto H
J:
	bS = 111
	bT = 0
	goto ak
K:
	bc = b
	goto L
M:
	bd = 0
	ar = base.B2i32(e == bd) - base.B2i32(b == bd)
	goto ah
av:
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bp = J - cz
	if bp != 0 {
		i = bp
		goto c
	}
	ak = 0
	if J <= ak {
		i = ak
		goto c
	}
	bq = J<<2 - 4
	al = bq + H
	br = J + 1
	am = I + bq
aw:
	bs = *(*int32)(unsafe.Add(a, uint32(am)))
	bt = *(*int32)(unsafe.Add(a, uint32(al)))
	if bs == bt {
		goto ax
	}
	if uint32(bt) < uint32(bs) {
		goto ay
	}
	bw = -1
az:
	i = bw
	goto c
N:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if cy&4 == 0 {
		goto av
	}
	goto O
P:
	g = l
	goto Q
ax:
	bu = 4
	bv = br - 1
	if 2 <= bv {
		al = al - bu
		br = bv
		am = am - bu
		goto aw
	}
	i = ak
	goto c
ay:
	bw = 1
	goto az
T:
	cA = *(*int32)(unsafe.Add(a, uint32(I+g<<2)))
	if cA != 0 {
		goto aA
	}
	L = -1
aB:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = L
	by = L ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = by
	bz = 1
	an = by&bz | L&K
	ao = g + bz
	goto U
aA:
	L = 0
	goto aB
W:
	O = 0
	goto X
Y:
	P = 0
	goto Z
aa:
	cD = *(*int32)(unsafe.Add(a, uint32(H+g<<2)))
	if cD != 0 {
		goto aC
	}
	Q = -1
aD:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Q
	bJ = Q ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bJ
	ap = bJ | Q&t
	aq = g + 1
	goto ab
aC:
	Q = 0
	goto aD
ad:
	S = 0
	goto ae
af:
	T = 0
	goto ag
ai:
	bR = 132
	goto aj
al:
	Fn14959(m)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	Fn14960(m, 8980184, 435, 8596516)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	bU = 0
	Fn14961(m, 4, bS, bU, bU)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	return 0
}
func Fn18890(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, A, b, u, v, f, e, c, g, h, l, n, o, B, C, D int32
	var E, w, F, x, G, t, H, I, J, p, q, r, i, j, k, y int32
	var z, K, L, s int32
	d = 0
	A = m.G0
	b = A - 32
	m.G0 = b
	if l0 == d {
		s = d
		goto d
	}
	if l1&1 == 0 {
		s = d
		goto d
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	if l2 == u {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if v == 0 {
		goto f
	}
	f = 0
	e = l2
	c = v
	g = d
	h = d
	l = d
	n = d
	o = d
g:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch B - 99 {
	case 0:
		goto h
	default:
		p = f
		q = g
		r = h
		i = l
		j = n
		k = o
	case 13:
		goto i
	}
a:
	y = e + 20
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z != 0 {
		f = p
		e = y
		c = z
		g = q
		h = r
		l = i
		n = j
		o = k
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
f:
	K = Fn18875(m, l0, b+16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	s = K
d:
	m.G0 = b + 32
	return s
c:
	p = f
	q = g
	r = h
	i = l
	j = n
	k = o
	goto a
e:
	Fn14959(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	Fn14960(m, 8964295, t, 8610585)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	Fn14961(m, 57, 252, 8908320, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	s = 0
	goto d
i:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if D != 114 {
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch E - 105 {
	case 0:
		goto j
	default:
		p = f
		q = g
		r = h
		i = l
		j = n
		k = o
		goto a
	case 6:
		goto k
	}
h:
	C = Fn27948(m, 8607484, c+1)
	a = m.M
	if C != 0 {
		goto c
	}
	if f == 0 {
		p = e
		q = g
		r = h
		i = e
		j = n
		k = o
		goto a
	}
	t = 111
	goto e
k:
	G = Fn27948(m, 8549527, c+3)
	a = m.M
	if G != 0 {
		goto c
	}
	if g == 0 {
		p = f
		q = e
		r = h
		i = l
		j = n
		k = e
		goto a
	}
	t = 141
	goto e
j:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if w != 118 {
		goto l
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	x = F
m:
	if x != 0 {
		goto c
	}
	if h == 0 {
		p = f
		q = g
		r = e
		i = l
		j = e
		k = o
		goto a
	}
	t = 130
	goto e
l:
	x = 118 - w
	goto m
b:
	return 0
}
func Fn19239(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, x, l, o, p, j, g, d, e, h, y, z, A, B, C, D int32
	var E, q, F, G, H, i, b, c, r, s, I, J, t, K, L, N int32
	var u, n, v, O, P, Q, R, S, w, f int32
	k = 0
	x = m.G0
	l = x - 16
	m.G0 = l
	if l0 == k {
		f = k
		goto a
	}
	o = 1
	if l1 == 0 {
		f = o
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if p == 0 {
		f = o
		goto a
	}
	j = l1
	g = p
	d = 0
	e = k
	h = k
f:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch y - 110 {
	case 0:
		goto g
	default:
		i = d
		b = e
		c = h
	case 5:
		goto h
	}
b:
	r = j + 20
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s != 0 {
		j = r
		g = s
		d = i
		e = b
		h = c
		goto f
	}
	if b == 0 {
		goto d
	}
	I = Fn15912(m, b, l0+20)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	if I != 0 {
		goto d
	}
	f = 0
a:
	m.G0 = l + 16
	return f
e:
	Fn14959(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	Fn14960(m, 8966238, q, 8611707)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = g
	Fn14961(m, 57, 252, 8908320, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	f = 0
	goto a
h:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if A != 105 {
		i = d
		b = e
		c = h
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if B != 103 {
		i = d
		b = e
		c = h
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if C != 110 {
		i = d
		b = e
		c = h
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if D != 97 {
		i = d
		b = e
		c = h
		goto b
	}
	E = Fn27948(m, 8803518, g+5)
	a = m.M
	if E != 0 {
		i = d
		b = e
		c = h
		goto b
	}
	if d == 0 {
		i = j
		b = e
		c = j
		goto b
	}
	q = 368
	goto e
g:
	z = Fn27948(m, 8808750, g+1)
	a = m.M
	if z != 0 {
		i = d
		b = e
		c = h
		goto b
	}
	if e == 0 {
		i = d
		b = j
		c = h
		goto b
	}
	q = 328
	goto e
c:
	return 0
d:
	t = 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if K != 32768 {
		f = t
		goto a
	}
	if c == 0 {
		f = t
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	Fn15841(m, L, 8983510, 952)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+344)) = 0
	u = 0
	n = l0 + 344
	v = l0 + 348
	O = Fn15926(m, c, n, u, v)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if O == 0 {
		f = u
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	if Q != 0 {
		f = 1
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn15841(m, R, 8983510, 960)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = w
	f = w
	goto a
}
func Fn19865(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var i, o, p, q, r, s, t, u, v, w, x, y, z, A, B, C int32
	var f, D, g, E, c, F, G, H, j, I, d, J, K, L, N, O int32
	var P, h, Q, R, S, T, e, b, U int32
	var k, V, l, n int64
	_, _, _ = w, y, O
	i = 0
	o = m.G0
	m.G0 = o - 32
	p = m.G0
	if p < i {
		goto e
	}
	if l0 == 0 {
		goto f
	}
	if l1 == 0 {
		goto g
	}
	if 2147483391 < uint64(l1) {
		e = i
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[160]))
	f = m.T0[C].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = base.I32_wrap_i64(l1)
	E = *(*int32)(unsafe.Add(a, _consts[161]))
	c = m.T0[E].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if f == c {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, _consts[159]))
	if G != 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, _consts[162]))
	S = m.T0[R].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = S
c:
	b = e
b:
	U = m.G0
	m.G0 = U + 32
	return b
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	q = Fn19863(m, l1)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		b = q
		goto b
	}
a:
	return 0
g:
	s = *(*int32)(unsafe.Add(a, _consts[159]))
	if s != 0 {
		goto j
	}
k:
	A = *(*int32)(unsafe.Add(a, _consts[163]))
	m.T0[A].(func(*base.Module, int32))(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	b = 0
	goto b
j:
	t = *(*int32)(unsafe.Add(a, _consts[160]))
	u = m.T0[t].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = 25702016
	x = *(*int32)(unsafe.Add(a, _consts[164]))
	*(*int32)(unsafe.Add(a, _consts[164])) = x - u
	y = 25702052
	z = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, _consts[165])) = z - 1
	goto k
h:
	b = l0
	goto b
i:
	H = *(*int32)(unsafe.Add(a, _consts[166]))
	if uint32(H) < uint32(g) {
		goto l
	}
m:
	j = c - f
	if j <= 0 {
		goto d
	}
	k = int64(*(*uint32)(unsafe.Add(a, _consts[164])))
	V = *(*int64)(unsafe.Add(a, _consts[167]))
	l = base.I64_extend_i32_u(j)
	if k < V-l {
		goto d
	}
	n = *(*int64)(unsafe.Add(a, _consts[168]))
	if n <= 0 {
		goto d
	}
	if n-l <= k {
		e = 0
		goto c
	}
d:
	I = *(*int32)(unsafe.Add(a, _consts[162]))
	d = m.T0[I].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if d == 0 {
		e = 0
		goto c
	}
	K = *(*int32)(unsafe.Add(a, _consts[160]))
	L = m.T0[K].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = 25702016
	P = *(*int32)(unsafe.Add(a, _consts[164]))
	h = P + (L - f)
	*(*int32)(unsafe.Add(a, _consts[164])) = h
	Q = *(*int32)(unsafe.Add(a, _consts[169]))
	if uint32(h) <= uint32(Q) {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[169])) = h
	b = d
	goto b
l:
	*(*int32)(unsafe.Add(a, _consts[166])) = g
	goto m
n:
	b = d
	goto b
}
func Fn19896(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, b, p, q, c, r, s, t, u, v, w, x, y, z, g, A int32
	var d, B, C, h, D, E, F, G, H, I, J, K, L, N, O, e int32
	var i, j, k, l, P, Q, R, S, f int32
	var n, T, U, V int64
	_, _, _ = u, B, F
	o = m.G0
	b = o - 80
	m.G0 = b
	if l1 != 0 {
		goto d
	}
e:
	p = 1
	*(*uint8)(unsafe.Add(a, _consts[170])) = uint8(p)
b:
	q = *(*int32)(unsafe.Add(a, _consts[171]))
	c = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, 8694303, 67108864, 420)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c < 0 {
		goto f
	}
	if 2 < uint32(c) {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, _consts[172]))
	u = m.T0[t].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8694303
	Fn19851(m, 28, 8954548, b - -64)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[171]))
	y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, 8709579, 67108864, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if 0 <= y {
		goto b
	}
h:
	g = b + 72
	A = m.G0
	d = A - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	n = 1000000000
	B = Fn27713(m, 0, n, d+8)
	a = m.M
	T = *(*int64)(unsafe.Add(a, uint32(d)+8))
	U = base.I64_div_u_s(T, n)
	if g != 0 {
		goto i
	}
j:
	m.G0 = d + 16
	V = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l2))) = V
	C = int32(*(*uint8)(unsafe.Add(a, _consts[170])))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = C
	f = 12
c:
	m.G0 = b + 80
	return f
d:
	base.MemoryFill(m, l2, int32(0), l1)
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	h = *(*int32)(unsafe.Add(a, _consts[173]))
	D = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, c, 1, b+48)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D | 1
	F = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, c, 2, b+32)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
k:
	H = *(*int32)(unsafe.Add(a, _consts[174]))
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, c, l2, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I < 0 {
		goto l
	}
m:
	L = *(*int32)(unsafe.Add(a, _consts[172]))
	N = m.T0[L].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		f = l1
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[32]))
	i = *(*int32)(unsafe.Add(a, _consts[33]))
	if i == 0 {
		goto n
	}
	k = i
o:
	if uint32(e) <= 76 {
		goto p
	}
	l = 0
q:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[34]))))
	Q = *(*int32)(unsafe.Add(a, uint32(k)+20))
	R = Fn27816(m, P+24457136, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+16))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8798107
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = 47328
	Fn19851(m, 4106, 8578844, b)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		f = l1
		goto c
	}
a:
	return 0
f:
	s = *(*int32)(unsafe.Add(a, _consts[32]))
	if s == 27 {
		goto b
	}
	goto h
i:
	*(*int64)(unsafe.Add(a, uint32(g))) = U
	goto j
l:
	K = *(*int32)(unsafe.Add(a, _consts[32]))
	if K == 27 {
		goto k
	}
	goto m
n:
	j = 25709480
	*(*int32)(unsafe.Add(a, _consts[33])) = j
	k = j
	goto o
p:
	l = e
	goto q
}
func Fn20208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, c, j, k, w, x, l, y, n, z, A, B, o, f, p, C int32
	var q, D, b, r, E, d, F, G, H, I, s, J, g, t, K, e int32
	var L, N, O, P, h, u, Q, i int32
	v = m.G0
	c = v - 16
	m.G0 = c
	if 2 <= uint32(l1) {
		goto d
	}
	f = 0
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(p)+220))
	q = m.T0[C].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, f, c+12, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if q != 0 {
		i = q
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = (l1 + (f ^ -1)) * 5
	if r < 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	s = I + r
	J = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(J)
	if l3 != 0 {
		goto g
	}
h:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if K&32 != 0 {
		goto i
	}
	Fn19910(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
j:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if 250 < uint32((P-6)&255) {
		i = 0
		goto b
	}
	h = 74371
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = 8645452
	u = 11
	Fn19851(m, u, 9005116, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	i = u
b:
	m.G0 = c + 16
	return i
d:
	j = 2
	k = l1 - j
	w = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	x = base.I32_div_u_s(w, int32(5))
	l = 1
	y = base.I32_rem_u_s(k, x+l)
	n = k - y
	z = *(*int32)(unsafe.Add(a, _consts[175]))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	B = base.I32_div_u_s(z, A)
	if n+l == B {
		goto k
	}
	o = j
l:
	f = o + n
	goto e
k:
	o = 3
	goto l
a:
	return 0
f:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if E&32 != 0 {
		goto m
	}
	Fn19910(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = 74363
	goto c
m:
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	F = *(*int32)(unsafe.Add(a, uint32(d)+144))
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int32)(unsafe.Add(a, uint32(d)+128))
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = G - 1
	h = 74363
	goto c
g:
	g = *(*int32)(unsafe.Add(a, uint32(s)+1))
	t = 8
	*(*int32)(unsafe.Add(a, uint32(l3))) = int32(uint32((g^base.I32_rotr(g, int32(16)))&-16711936)>>(uint(t)%32)) ^ base.I32_rotr(g, t)
	goto h
i:
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = *(*int32)(unsafe.Add(a, uint32(e)+144))
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	N = *(*int32)(unsafe.Add(a, uint32(e)+128))
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = N - 1
	goto j
}
func Fn20236(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, f, h, i, j, k, l, c, d, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E int32
	var e, F, G, H, I, J int64
	_, _ = y, A
	g = m.G0
	b = g - 80
	m.G0 = b
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	h = int32(*(*uint8)(unsafe.Add(a, uint32(f)+84)))
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 8
	i = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	m.T0[j].(func(*base.Module, int32))(m, b+52)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l <= 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if uint32(n) <= uint32(c) {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+348))
	if uint32(o) <= uint32(c) {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+352))
	if uint32(c) < uint32(q) {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	*(*int32)(unsafe.Add(a, uint32(d)+336)) = c
a:
	F = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	m.G0 = b + 80
	return E
b:
	return 0
c:
	if c == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[159]))
	if u != 0 {
		goto f
	}
g:
	C = *(*int32)(unsafe.Add(a, _consts[163]))
	m.T0[C].(func(*base.Module, int32))(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto a
d:
	s = *(*int32)(unsafe.Add(a, uint32(d)+528))
	if s == 0 {
		goto c
	}
	Fn19856(m, d, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto a
e:
	p = *(*int32)(unsafe.Add(a, uint32(d)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = c
	goto a
f:
	v = *(*int32)(unsafe.Add(a, _consts[160]))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = 25702016
	z = *(*int32)(unsafe.Add(a, _consts[164]))
	*(*int32)(unsafe.Add(a, _consts[164])) = z - w
	A = 25702052
	B = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, _consts[165])) = B - 1
	goto g
}
func Fn20312(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, ab, b, g, n, x, y, z, A, o, B, e, C, c, p, h int32
	var q, r, D, E, F, G, H, I, J, K, L, N, O, P, i, s int32
	var t, Q, f, R, d, u, j, v, w, S, T, U, V, ac, k, W int32
	var X, Y, Z, aa int64
	l = 0
	ab = m.G0
	b = ab - 176
	m.G0 = b
	base.MemoryFill(m, b, l, int32(160))
	if l0 != 0 {
		goto b
	}
	P = l
c:
	i = P
	s = 1
d:
	t = *(*int32)(unsafe.Add(a, uint32(b+s<<2)))
	if t == 0 {
		k = i
		goto a
	}
	if i == 0 {
		goto e
	}
	Q = t
	f = i
	R = b + 160
f:
	Z = *(*int64)(unsafe.Add(a, uint32(f)))
	u = Q
	v = R
	d = u
	j = v
g:
	aa = *(*int64)(unsafe.Add(a, uint32(d)))
	if Z <= aa {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if T != 0 {
		u = T
		v = d
		d = u
		j = v
		goto g
	}
	U = f
	V = d
i:
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = U
	ac = *(*int32)(unsafe.Add(a, uint32(b)+168))
	k = ac
a:
	W = s + 1
	if W != 40 {
		i = k
		s = W
		goto d
	}
	m.G0 = b + 176
	return k
b:
	g = l0
	n = l
j:
	x = *(*int32)(unsafe.Add(a, uint32(g)+8))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = y
	if n == y {
		goto k
	}
	z = g
	A = n
	o = 0
l:
	B = z
	e = A
	C = b + 160
m:
	X = *(*int64)(unsafe.Add(a, uint32(e)))
	p = B
	q = C
	c = p
	h = q
n:
	Y = *(*int64)(unsafe.Add(a, uint32(c)))
	if X <= Y {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if E != 0 {
		p = E
		q = c
		c = p
		h = q
		goto n
	}
	F = e
	G = c
p:
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = F
	H = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b+o<<2))) = 0
	I = o + 1
	J = b + I<<2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K != 0 {
		z = H
		A = K
		o = I
		goto l
	}
	L = H
	N = J
q:
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if x != 0 {
		g = x
		n = O
		goto j
	}
	P = O
	goto c
k:
	L = g
	N = b
	goto q
o:
	if X < Y {
		goto r
	}
	r = h
s:
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if D != 0 {
		B = c
		e = D
		C = r
		goto m
	}
	F = c
	G = r
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e
	r = e
	goto s
e:
	k = t
	goto a
h:
	if Z < aa {
		goto t
	}
	w = j
u:
	S = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if S != 0 {
		Q = d
		f = S
		R = w
		goto f
	}
	U = d
	V = w
	goto i
t:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = f
	w = f
	goto u
}
func Fn20436(m *base.Module, l0 int32) {
	a := m.M
	var g, b, k, l, n, c, o, p, q, r, s, t, u, v, w, x int32
	var y, h, z, A, B, C, D, d, E, F, G, H, I, J, K, L int32
	var i, e, P, j, f, N, Q, R, O int32
	g = 0
	if l0 == g {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b < 2 {
		goto a
	}
	k = b - 1
	l = 3
	n = k & l
	if uint32(l) <= uint32(b-2) {
		goto b
	}
	C = g
	D = b
c:
	d = D*48 + l0 - 76
	E = C
	F = n
d:
	G = 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(d+G))) = uint8(H)
	I = E | H
	J = F - 1
	if J != 0 {
		d = d - G
		E = I
		F = J
		goto d
	}
	K = I
e:
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(L)
	if K&16 == L {
		goto a
	}
	i = b*48 + l0 - 28
	e = b - 2
f:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if P&16 == 0 {
		goto g
	}
	j = e
h:
	f = j*48 + l0 + 20
	N = j + 1
i:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	R = Q | 64
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(R)
	O = N - 1
	if 0 < O {
		f = f - 48
		N = O
		goto i
	}
a:
	return
b:
	c = b*48 + l0 - 220
	o = g
	p = b
	q = k & -4
j:
	r = 192
	s = c + 144
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*uint8)(unsafe.Add(a, uint32(c+r))) = uint8(t)
	u = c + 96
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	w = c + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(v)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(y)
	h = y | (x | (v | (o | t)))
	z = 4
	A = p - z
	B = q - z
	if B != 0 {
		c = c - r
		o = h
		p = A
		q = B
		goto j
	}
	if n == 0 {
		K = h
		goto e
	}
	C = h
	D = A
	goto c
g:
	if 3 <= e+2 {
		i = i - 48
		e = e - 1
		goto f
	}
	j = -1
	goto h
}
func Fn20892(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, u, v, w, x, d, y, z, A, b, i, B, C, p, e, D int32
	var E, F, G, g, j, H, I, q, J, K, r, L, N, O int32
	var P, Q, R, f, s, S, t int64
	var k, T, U, c, l, h, n float64
	_, _ = G, N
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = int32(*(*int16)(unsafe.Add(a, uint32(o)+16)))
	if 0 <= u {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(o)+8))
	d = x
j:
	if d == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	z = Fn20040(m, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	switch z - 1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
b:
	r = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = Fn19921(m, L, 8608212, -1, r, -1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	return
i:
	v = Fn20016(m, l0, 16)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		d = v
		goto j
	}
a:
	return
e:
	S = *(*int64)(unsafe.Add(a, uint32(d)))
	t = S + 1
	*(*int64)(unsafe.Add(a, uint32(d))) = t
	if s != t {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = Fn19992(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	if q != 0 {
		goto d
	}
	Fn19997(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return
c:
	if f <= 0 {
		goto b
	}
	s = f
	goto e
l:
	g = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	if j&8 != 0 {
		goto m
	}
	if j&36 != 0 {
		goto n
	}
	if j&18 == 0 {
		goto o
	}
	U = Fn19869(m, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = U
f:
	if base.F64_lt(c, float64(-9.223372036854775e+18)) != 0 {
		h = c
		n = float64(-9.223372036854776e+18)
		goto g
	}
	if base.F64_gt(c, float64(9.223372036854775e+18)) == 0 {
		l = c
		goto h
	}
	h = c
	n = float64(9.223372036854776e+18)
g:
	if base.F64_ne(h, n) != 0 {
		goto b
	}
	f = base.I64_trunc_sat_f64_s(h)
	goto c
k:
	b = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if i&36 != 0 {
		goto p
	}
	if i&8 != 0 {
		goto q
	}
	if i&18 == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if B == 0 {
		goto b
	}
	C = m.G0
	p = 16
	e = C - p
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	G = Fn20042(m, D, e+8, E, F)
	a = m.M
	Q = *(*int64)(unsafe.Add(a, uint32(e)+8))
	m.G0 = e + p
	f = Q
	goto c
p:
	P = *(*int64)(unsafe.Add(a, uint32(b)))
	f = P
	goto c
q:
	k = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_lt(k, float64(-9.223372036854775e+18)) != 0 {
		goto b
	}
	if base.F64_gt(k, float64(9.223372036854775e+18)) != 0 {
		s = 9223372036854775807
		goto e
	}
	f = base.I64_trunc_sat_f64_s(k)
	goto c
h:
	h = l
	n = base.F64_convert_i64_s(base.I64_trunc_sat_f64_s(l))
	goto g
m:
	T = *(*float64)(unsafe.Add(a, uint32(g)))
	c = T
	goto f
n:
	R = *(*int64)(unsafe.Add(a, uint32(g)))
	c = base.F64_convert_i64_s(R)
	goto f
o:
	l = float64(0)
	goto h
}
func Fn20913(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, e, r, c, s, g, j, d, k, l, t, u, v, w, b, x int32
	var y, h, n, i, z, o, A, B, f, C, p, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S int32
	_, _, _ = E, K, N
	q = m.G0
	e = q - 16
	m.G0 = e
	if l1 <= 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	c = Fn20914(m, l0, r, base.B2i32(l1 != 1))
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	if l1 == 1 {
		goto d
	}
	g = l2 + 4
	j = l1 - 1
f:
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	if d == 0 {
		goto b
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	l = 514
	if k&l != l {
		goto e
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if t != 1 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b = u
g:
	if b == 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if x != 36 {
		goto h
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if y == 0 {
		goto b
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = h
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+39)) = uint8(n)
	i = Fn20376(m, c, h, b+n, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if base.B2i32(4294967291 <= uint32(i))&base.B2i32(i != -2) == 0 {
		goto i
	}
	Fn20387(m, l0, b, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	Fn20410(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
c:
	m.G0 = e + 16
	return
a:
	return
h:
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	f = Fn19881(m, 9062918, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if l0 == 0 {
		goto b
	}
	if f != 0 {
		goto j
	}
	Fn19997(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
d:
	Fn20915(m, l0, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
e:
	if k&1 != 0 {
		goto b
	}
	v = Fn19870(m, d, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	b = v
	goto g
i:
	o = j - 1
	if o == 0 {
		goto d
	}
	g = g + 4
	j = o
	goto f
j:
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = Fn19921(m, D, f, -1, p, -1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[159]))
	if G != 0 {
		goto k
	}
l:
	P = *(*int32)(unsafe.Add(a, _consts[163]))
	m.T0[P].(func(*base.Module, int32))(m, f)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
k:
	H = *(*int32)(unsafe.Add(a, _consts[160]))
	I = m.T0[H].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = 25702016
	L = *(*int32)(unsafe.Add(a, _consts[164]))
	*(*int32)(unsafe.Add(a, _consts[164])) = L - I
	N = 25702052
	O = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, _consts[165])) = O - 1
	goto l
}
func Fn21095(m *base.Module, l0 int32) int32 {
	a := m.M
	var aO, k, z, l, O, aP, n, b, aQ, P, o, Q, A, R, S, T int32
	var c, d, B, U, V, W, C, X, p, Y, t, Z, D, aa, ab, E int32
	var u, ac, ad, ae, af, ag, ah, aR, ai, e, aS, q, f, g, F, aj int32
	var ak, al, G, am, r, an, v, ao, H, ap, aq, I, w, ar, as, at int32
	var au, av, aw, aT, ax, h, aU, ay, aV, i, J, az, aA, aB, K, aC int32
	var s, aD, x, aE, L, aF, aG, N, y, aH, aI, aJ, aK, aL, aM, aW int32
	var aN, j, aX int32
	var aY, aZ int64
	aO = m.G0
	k = aO - 16
	m.G0 = k
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	o = *(*int32)(unsafe.Add(a, uint32(z)))
	Q = int32(*(*int8)(unsafe.Add(a, uint32(o)+1)))
	A = Q & 255
	if 0 <= Q {
		goto g
	}
	R = int32(*(*int8)(unsafe.Add(a, uint32(o)+2)))
	S = R & 255
	if 0 <= R {
		goto h
	}
	T = int32(*(*int8)(unsafe.Add(a, uint32(o)+3)))
	if 0 <= T {
		goto i
	}
	c = o + 1
	d = k + 8
	B = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if 0 <= B {
		goto j
	}
	U = 255
	V = B & U
	W = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	C = W & U
	if 0 <= W {
		goto k
	}
	X = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	p = (X&127 | V<<14) & 2080895
	if 0 <= X {
		goto l
	}
	Y = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	t = (C<<14 | Y&127) & 2080895
	if 0 <= Y {
		goto m
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	D = Z | p<<14
	aa = base.I32_extend8_s(Z)
	if 0 <= aa {
		goto n
	}
	ab = int32(*(*int8)(unsafe.Add(a, uint32(c)+5)))
	E = ab&255 | t<<14
	u = t | p<<7
	if 0 <= ab {
		goto o
	}
	ac = int32(*(*int8)(unsafe.Add(a, uint32(c)+6)))
	ad = ac&255 | D<<14
	if 0 <= ac {
		goto p
	}
	af = int32(*(*int8)(unsafe.Add(a, uint32(c)+7)))
	ag = af&255 | E<<14
	ah = ad & 2080895
	if 0 <= af {
		goto q
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	ai = 15
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(ag<<8&532709120|(aR|ah<<(uint(ai)%32))) | base.I64_extend_i32_u(int32(uint32(aa)>>3)&ai|u<<4)<<32
	e = 9
a:
	aS = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aS & 2147483647
	q = e + 1
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	f = q + o
	g = l0 + 24
	F = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if 0 <= F {
		goto r
	}
	aj = 255
	ak = F & aj
	al = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	G = al & aj
	if 0 <= al {
		goto s
	}
	am = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	r = (am&127 | ak<<14) & 2080895
	if 0 <= am {
		goto t
	}
	an = int32(*(*int8)(unsafe.Add(a, uint32(f)+3)))
	v = (G<<14 | an&127) & 2080895
	if 0 <= an {
		goto u
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	H = ao | r<<14
	ap = base.I32_extend8_s(ao)
	if 0 <= ap {
		goto v
	}
	aq = int32(*(*int8)(unsafe.Add(a, uint32(f)+5)))
	I = aq&255 | v<<14
	w = v | r<<7
	if 0 <= aq {
		goto w
	}
	ar = int32(*(*int8)(unsafe.Add(a, uint32(f)+6)))
	as = ar&255 | H<<14
	if 0 <= ar {
		goto x
	}
	au = int32(*(*int8)(unsafe.Add(a, uint32(f)+7)))
	av = au&255 | I<<14
	aw = as & 2080895
	if 0 <= au {
		goto y
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	ax = 15
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(av<<8&532709120|(aT|aw<<(uint(ax)%32))) | base.I64_extend_i32_u(int32(uint32(ap)>>3)&ax|w<<4)<<32
	h = 9
b:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ay = h + aU
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ay
e:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.G0 = k + 16
	return aX
z:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aV + n + 1
	i = k + 8
	J = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if 0 <= J {
		goto A
	}
	az = 255
	aA = J & az
	aB = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	K = aB & az
	if 0 <= aB {
		goto B
	}
	aC = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	s = (aC&127 | aA<<14) & 2080895
	if 0 <= aC {
		goto C
	}
	aD = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	x = (K<<14 | aD&127) & 2080895
	if 0 <= aD {
		goto D
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	L = aE | s<<14
	aF = base.I32_extend8_s(aE)
	if 0 <= aF {
		goto E
	}
	aG = int32(*(*int8)(unsafe.Add(a, uint32(b)+5)))
	N = aG&255 | x<<14
	y = x | s<<7
	if 0 <= aG {
		goto F
	}
	aH = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
	aI = aH&255 | L<<14
	if 0 <= aH {
		goto G
	}
	aK = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
	aL = aK&255 | N<<14
	aM = aI & 2080895
	if 0 <= aK {
		goto H
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	aN = 15
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aL<<8&532709120|(aW|aM<<(uint(aN)%32))) | base.I64_extend_i32_u(int32(uint32(aF)>>3)&aN|y<<4)<<32
	j = 9
c:
	aY = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	aZ = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aY + aZ
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j + l + n
	goto e
f:
	O = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if l < O {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto e
I:
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	n = 0
K:
	b = n + (aP + l)
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aQ != 0 {
		goto z
	}
	P = n + 1
	if l-O+P != 0 {
		n = P
		goto K
	}
	goto J
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = A
	q = 2
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = A<<7&16256 | S
	q = 3
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = S<<7&16256 | A<<14&2080768 | T
	q = 4
	goto d
j:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(B) & 255
	e = 1
	goto a
k:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(V<<7&16256 | C)
	e = 2
	goto a
l:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(p | C<<7&16256)
	e = 3
	goto a
m:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(t | p<<7)
	e = 4
	goto a
n:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(D|t<<7) | base.I64_extend_i32_u(int32(uint32(p)>>18))<<32
	e = 5
	goto a
o:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(E|D<<7&266354560) | base.I64_extend_i32_u(int32(uint32(u)>>18))<<32
	e = 6
	goto a
p:
	ae = 7
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(ad&-266354561|E<<(uint(ae)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(u)>>11))<<32
	e = ae
	goto a
q:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(ag&-266354561|ah<<7) | base.I64_extend_i32_u(int32(uint32(u)>>4))<<32
	e = 8
	goto a
r:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(F) & 255
	h = 1
	goto b
s:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(ak<<7&16256 | G)
	h = 2
	goto b
t:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(r | G<<7&16256)
	h = 3
	goto b
u:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(v | r<<7)
	h = 4
	goto b
v:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(H|v<<7) | base.I64_extend_i32_u(int32(uint32(r)>>18))<<32
	h = 5
	goto b
w:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(I|H<<7&266354560) | base.I64_extend_i32_u(int32(uint32(w)>>18))<<32
	h = 6
	goto b
x:
	at = 7
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(as&-266354561|I<<(uint(at)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(w)>>11))<<32
	h = at
	goto b
y:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(av&-266354561|aw<<7) | base.I64_extend_i32_u(int32(uint32(w)>>4))<<32
	h = 8
	goto b
A:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(J) & 255
	j = 1
	goto c
B:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aA<<7&16256 | K)
	j = 2
	goto c
C:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(s | K<<7&16256)
	j = 3
	goto c
D:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(x | s<<7)
	j = 4
	goto c
E:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(L|x<<7) | base.I64_extend_i32_u(int32(uint32(s)>>18))<<32
	j = 5
	goto c
F:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(N|L<<7&266354560) | base.I64_extend_i32_u(int32(uint32(y)>>18))<<32
	j = 6
	goto c
G:
	aJ = 7
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aI&-266354561|N<<(uint(aJ)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(y)>>11))<<32
	j = aJ
	goto c
H:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aL&-266354561|aM<<7) | base.I64_extend_i32_u(int32(uint32(y)>>4))<<32
	j = 8
	goto c
}
func Fn21109(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) {
	a := m.M
	var d, k, x, U, e, y, V int64
	var aC, l, W, X, z, aD, Y, aE, aF, aG, A, aH, aI, Z, aa, b int32
	var ab, aJ, aK, aL, n, o, B, r, aM, C, D, aN, aO, ac, ad, h int32
	var E, s, ae, aP, af, ag, aQ, aR, aS, ah, t, ai, aj, F, G, ak int32
	var aT, H, al, I, f, aU, aV, aW, aX, aY, aZ, a0, a1, am, J, a2 int32
	var an, a3, c, ao, i, a4, a5, a6, p, q, K, u, a7, L, N, a8 int32
	var a9, ap, aq, j, O, v, ar, ba, as, at, bb, bc, bd, au, w, av int32
	var aw, P, Q, ax, be, R, ay, S, g, bf, bg, bh, bi, bj, bk, bl int32
	var bm, az, T, bn, aA, bo, bp, bq, aB, br int32
	d = l1
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if aC == 0 {
		goto e
	}
f:
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	return
e:
	l = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	W = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	X = l + W + 26
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(X) <= uint32(z) {
		goto g
	}
	if z != 0 {
		goto h
	}
	Y = 64
i:
	k = base.I64_extend_i32_s(Y)
j:
	if uint64(k) < uint64(base.I64_extend_i32_u(X)) {
		k = k << 1
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l3)))
	aF = Fn19861(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	if aF != 0 {
		goto a
	}
	A = Fn19865(m, aE, k)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if A == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = A
	*(*uint32)(unsafe.Add(a, uint32(l3)+8)) = uint32(k)
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Z = A
	aa = aI
k:
	b = Z + aa
	if uint64(d) <= 127 {
		goto l
	}
	if uint64(d) <= 16383 {
		goto m
	}
	if uint64(d) <= 72057594037927935 {
		goto n
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(d)
	I = base.I32_wrap_i64(d)
	f = 128
	aU = int32(uint32(I)>>8) | f
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(aU)
	aV = int32(uint32(I)>>15) | f
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(aV)
	aW = int32(uint32(I)>>22) | f
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(aW)
	aX = base.I32_wrap_i64(int64(uint64(d)>>29)) | f
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(aX)
	aY = base.I32_wrap_i64(int64(uint64(d)>>36)) | f
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(aY)
	aZ = base.I32_wrap_i64(int64(uint64(d)>>43)) | f
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(aZ)
	a0 = base.I32_wrap_i64(int64(uint64(d)>>50)) | f
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(a0)
	a1 = base.I32_wrap_i64(int64(uint64(d)>>57)) | f
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a1)
	am = 9
o:
	J = am
c:
	a2 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	an = J + a2
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = an
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)))
	c = a3 + an
	ao = 1
	i = l << (uint(ao) % 32)
	if uint32(i) <= 127 {
		goto p
	}
	if uint32(i) <= 16383 {
		goto q
	}
	e = base.I64_extend_i32_s(i)
	if uint64(e) <= 72057594037927935 {
		goto r
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(e)
	S = base.I32_wrap_i64(e)
	g = 128
	bf = int32(uint32(S)>>8) | g
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(bf)
	bg = int32(uint32(S)>>15) | g
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(bg)
	bh = int32(uint32(S)>>22) | g
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(bh)
	bi = base.I32_wrap_i64(int64(uint64(e)>>29)) | g
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(bi)
	bj = base.I32_wrap_i64(int64(uint64(e)>>36)) | g
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(bj)
	bk = base.I32_wrap_i64(int64(uint64(e)>>43)) | g
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(bk)
	bl = base.I32_wrap_i64(int64(uint64(e)>>50)) | g
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(bl)
	bm = base.I32_wrap_i64(int64(uint64(e)>>57)) | g
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bm)
	az = 9
s:
	T = az
d:
	bn = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aA = bn + T
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = aA
	if l != 0 {
		goto t
	}
u:
	bq = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aB = bq + l
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = aB
	br = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(br+aB))) = 0
	goto f
g:
	aD = *(*int32)(unsafe.Add(a, uint32(l3)))
	Z = aD
	aa = W
	goto k
h:
	Y = z
	goto i
b:
	return
l:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(d)
	J = 1
	goto c
m:
	ab = base.I32_wrap_i64(d)
	aJ = ab & 127
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aJ)
	aK = int32(uint32(ab)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aK)
	J = 2
	goto c
n:
	aL = m.G0
	n = aL - 16
	x = d
	o = 1
	B = n + 3
	r = 0
v:
	aM = base.I32_wrap_i64(x) | 128
	*(*uint8)(unsafe.Add(a, uint32(r+(n+6)))) = uint8(aM)
	C = 1
	D = r + C
	U = int64(uint64(x) >> 7)
	if U != 0 {
		x = U
		o = o + C
		B = B + C
		r = D
		goto v
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(n)+6)))
	aO = aN & 127
	*(*uint8)(unsafe.Add(a, uint32(n)+6)) = uint8(aO)
	ac = o & 3
	ad = 0
	if 4 <= uint32(o) {
		goto w
	}
	ai = r
	aj = ad
x:
	F = b + aj
	G = n + 6 + ai
	ak = ac
y:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(aT)
	H = 1
	al = ak - H
	if al != 0 {
		F = F + H
		G = G - H
		ak = al
		goto y
	}
z:
	am = D
	goto o
w:
	h = B
	E = ad
A:
	s = b + E
	ae = 3
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(h+ae))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(aP)
	af = 1
	ag = 2
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(h+ag))))
	*(*uint8)(unsafe.Add(a, uint32(s+af))) = uint8(aQ)
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(h+af))))
	*(*uint8)(unsafe.Add(a, uint32(s+ag))) = uint8(aR)
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(s+ae))) = uint8(aS)
	ah = 4
	t = E + ah
	if o&-4 != t {
		h = h - ah
		E = t
		goto A
	}
	if ac == 0 {
		goto z
	}
	ai = t ^ -1 + D
	aj = t
	goto x
p:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(i)
	T = ao
	goto d
q:
	a4 = i & 126
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(a4)
	a5 = int32(uint32(i)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(a5)
	T = 2
	goto d
r:
	a6 = m.G0
	p = a6 - 16
	y = e
	q = 1
	K = p + 3
	u = 0
B:
	a7 = base.I32_wrap_i64(y) | 128
	*(*uint8)(unsafe.Add(a, uint32(u+(p+6)))) = uint8(a7)
	L = 1
	N = u + L
	V = int64(uint64(y) >> 7)
	if V != 0 {
		y = V
		q = q + L
		K = K + L
		u = N
		goto B
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+6)))
	a9 = a8 & 127
	*(*uint8)(unsafe.Add(a, uint32(p)+6)) = uint8(a9)
	ap = q & 3
	aq = 0
	if 4 <= uint32(q) {
		goto C
	}
	av = u
	aw = aq
D:
	P = c + aw
	Q = p + 6 + av
	ax = ap
E:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(be)
	R = 1
	ay = ax - R
	if ay != 0 {
		P = P + R
		Q = Q - R
		ax = ay
		goto E
	}
F:
	az = N
	goto s
C:
	j = K
	O = aq
G:
	v = c + O
	ar = 3
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(j+ar))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(ba)
	as = 1
	at = 2
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(j+at))))
	*(*uint8)(unsafe.Add(a, uint32(v+as))) = uint8(bb)
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(j+as))))
	*(*uint8)(unsafe.Add(a, uint32(v+at))) = uint8(bc)
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(v+ar))) = uint8(bd)
	au = 4
	w = O + au
	if q&-4 != w {
		j = j - au
		O = w
		goto G
	}
	if ap == 0 {
		goto F
	}
	av = w ^ -1 + N
	aw = w
	goto D
t:
	bo = *(*int32)(unsafe.Add(a, uint32(l3)))
	bp = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	base.MemoryCopy(m, bo+aA, bp, l)
	goto u
}
func Fn21200(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, h, q, A, n, c, b, i, j, k, B, C, d, r, s, t int32
	var u, v, e, f, g, w, D, E, o, x, F, l, G, y, H, I int32
	var z float64
	p = 0
	h = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q <= p {
		*(*int64)(unsafe.Add(a, uint32(l1)+40)) = 4696837146684686336
		l = h
	} else {
		A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		n = -1
		c = A
		b = p
		i = n
		j = n
		k = n
		for {
			B = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
			if B == 0 {
				e = i
				f = j
				g = k
			} else {
				C = *(*int32)(unsafe.Add(a, uint32(c)))
				if C != 0 {
					e = i
					f = j
					g = k
				} else {
					d = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
					if d == 32 {
						r = b
					} else {
						r = j
					}
					if d == 4 {
						s = b
					} else {
						s = r
					}
					if d == 8 {
						t = b
					} else {
						t = i
					}
					if d == 16 {
						u = b
					} else {
						u = t
					}
					if d == 2 {
						v = b
					} else {
						v = k
					}
					e = u
					f = s
					g = v
				}
			}
			w = b + 1
			if q != w {
				c = c + 12
				b = w
				i = e
				j = f
				k = g
				continue
			}
			break
			break
		}
		if 0 <= g {
			*(*int64)(unsafe.Add(a, uint32(l1)+40)) = 4636737291354636288
			D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
			*(*int32)(unsafe.Add(a, uint32(D+g<<3))) = 1
			l = h | 256
		} else {
			*(*int64)(unsafe.Add(a, uint32(l1)+40)) = 4696837146684686336
			if f < 0 {
				o = h
				z = float64(500000)
				x = 1
			} else {
				*(*int64)(unsafe.Add(a, uint32(l1)+40)) = 4692333547057315840
				E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
				*(*int32)(unsafe.Add(a, uint32(E+f<<3))) = 1
				o = h | 512
				z = float64(250000)
				x = 2
			}
			if e < 0 {
				l = o
			} else {
				*(*float64)(unsafe.Add(a, uint32(l1)+40)) = z
				F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
				*(*int32)(unsafe.Add(a, uint32(F+e<<3))) = x
				l = o | 1024
			}
		}
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if G != 1 {
	} else {
		y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		H = *(*int32)(unsafe.Add(a, uint32(y)))
		if H != 0 {
		} else {
			I = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
			if I != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 1
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = l
	return 0
}
func Fn21253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aJ, aK, b, aL, aM, j, t, K, u, L, N, aN, c, d, O, v int32
	var P, Q, R, S, T, U, V, w, W, X, Y, Z, aO, aP, aQ, aR int32
	var n, o, aS, x, e, k, aT, aU, l, y, aa, z, ab, ac, aV, f int32
	var g, ad, A, ae, af, ag, ah, ai, aj, ak, B, al, am, an, ao, aW int32
	var aX, aY, aZ, p, q, a0, ap, aq, a1, h, i, ar, C, as, at, au int32
	var av, aw, ax, ay, D, az, aA, aB, aC, a2, a3, a4, a5, r, s, a6 int32
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi float32
	var E, aD, aE, F, G, aF, aG, H, I, aH, aI, J float64
	aJ = m.G0
	m.G0 = aJ - 32
	aK = m.G0
	if aK < 0 {
		goto j
	}
	if 2 <= l2 {
		goto k
	}
l:
	a6 = m.G0
	m.G0 = a6 + 32
	return
j:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	b = int32(uint32(l2) >> 1)
	aL = m.G0
	m.G0 = aL - 32
	aM = m.G0
	if aM < 0 {
		goto m
	}
	if 2 <= b {
		goto n
	}
o:
	aS = m.G0
	m.G0 = aS + 32
	x = b << 2
	e = l1 + x
	k = l2 - b
	aT = m.G0
	m.G0 = aT - 32
	aU = m.G0
	if aU < 0 {
		goto p
	}
	if 2 <= k {
		goto q
	}
r:
	a0 = m.G0
	m.G0 = a0 + 32
	if x != 0 {
		goto s
	}
t:
	ap = l3 << 3
	aq = 0
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	h = aq
	i = aq
d:
	ar = 2
	C = i << (uint(ar) % 32)
	as = *(*int32)(unsafe.Add(a, uint32(e+C)))
	at = 48
	au = l4 + as*at + ap
	av = 12
	aw = au + av
	ax = 8
	ay = au + ax
	D = h << (uint(ar) % 32)
	az = *(*int32)(unsafe.Add(a, uint32(l5+D)))
	aA = l4 + az*at + ap
	aB = aA + av
	aC = aA + ax
	if a1 == 0 {
		goto u
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(aw)))
	a3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	a4 = *(*int32)(unsafe.Add(a, uint32(aC)))
	a5 = *(*int32)(unsafe.Add(a, uint32(ay)))
	I = base.F64_convert_i32_s(a4)
	aH = base.F64_convert_i32_s(a2)
	aI = base.F64_convert_i32_s(a3)
	J = base.F64_convert_i32_s(a5)
v:
	if h == b {
		goto a
	}
	if i == k {
		goto e
	}
	if base.F64_lt(I, J) != 0 {
		goto e
	}
	if base.F64_ne(I, J) != 0 {
		goto a
	}
	if base.F64_gt(aH, aI) == 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1+D+C))) = az
	r = h + 1
	s = i
w:
	if r < b {
		h = r
		i = s
		goto d
	}
	if s < k {
		h = r
		i = s
		goto d
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	j = int32(uint32(b) >> 1)
	Fn21253(m, l0, l1, j, l3, l4, l5)
	a = m.M
	t = j << 2
	K = l1 + t
	u = b - j
	Fn21253(m, l0, K, u, l3, l4, l5)
	a = m.M
	if t != 0 {
		goto x
	}
y:
	L = l3 << 3
	N = 0
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	c = N
	d = N
f:
	O = 2
	v = d << (uint(O) % 32)
	P = *(*int32)(unsafe.Add(a, uint32(K+v)))
	Q = 48
	R = l4 + P*Q + L
	S = 12
	T = R + S
	U = 8
	V = R + U
	w = c << (uint(O) % 32)
	W = *(*int32)(unsafe.Add(a, uint32(l5+w)))
	X = l4 + W*Q + L
	Y = X + S
	Z = X + U
	if aN == 0 {
		goto z
	}
	aO = *(*int32)(unsafe.Add(a, uint32(T)))
	aP = *(*int32)(unsafe.Add(a, uint32(Y)))
	aQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	aR = *(*int32)(unsafe.Add(a, uint32(V)))
	E = base.F64_convert_i32_s(aQ)
	aD = base.F64_convert_i32_s(aO)
	aE = base.F64_convert_i32_s(aP)
	F = base.F64_convert_i32_s(aR)
A:
	if c == j {
		goto b
	}
	if d == u {
		goto g
	}
	if base.F64_lt(E, F) != 0 {
		goto g
	}
	if base.F64_ne(E, F) != 0 {
		goto b
	}
	if base.F64_gt(aD, aE) == 0 {
		goto b
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1+w+v))) = W
	n = c + 1
	o = d
B:
	if n < j {
		c = n
		d = o
		goto f
	}
	if o < u {
		c = n
		d = o
		goto f
	}
	goto o
x:
	base.MemoryCopy(m, l5, l1, t)
	goto y
z:
	a7 = *(*float32)(unsafe.Add(a, uint32(T)))
	a8 = *(*float32)(unsafe.Add(a, uint32(Y)))
	a9 = *(*float32)(unsafe.Add(a, uint32(Z)))
	ba = *(*float32)(unsafe.Add(a, uint32(V)))
	E = base.F64_promote_f32(a9)
	aD = base.F64_promote_f32(a7)
	aE = base.F64_promote_f32(a8)
	F = base.F64_promote_f32(ba)
	goto A
b:
	*(*int32)(unsafe.Add(a, uint32(l1+w+v))) = P
	n = c
	o = d + 1
	goto B
p:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	l = int32(uint32(k) >> 1)
	Fn21253(m, l0, e, l, l3, l4, l5)
	a = m.M
	y = l << 2
	aa = e + y
	z = k - l
	Fn21253(m, l0, aa, z, l3, l4, l5)
	a = m.M
	if y != 0 {
		goto C
	}
D:
	ab = l3 << 3
	ac = 0
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	f = ac
	g = ac
h:
	ad = 2
	A = g << (uint(ad) % 32)
	ae = *(*int32)(unsafe.Add(a, uint32(aa+A)))
	af = 48
	ag = l4 + ae*af + ab
	ah = 12
	ai = ag + ah
	aj = 8
	ak = ag + aj
	B = f << (uint(ad) % 32)
	al = *(*int32)(unsafe.Add(a, uint32(l5+B)))
	am = l4 + al*af + ab
	an = am + ah
	ao = am + aj
	if aV == 0 {
		goto E
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ai)))
	aX = *(*int32)(unsafe.Add(a, uint32(an)))
	aY = *(*int32)(unsafe.Add(a, uint32(ao)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	G = base.F64_convert_i32_s(aY)
	aF = base.F64_convert_i32_s(aW)
	aG = base.F64_convert_i32_s(aX)
	H = base.F64_convert_i32_s(aZ)
F:
	if f == l {
		goto c
	}
	if g == z {
		goto i
	}
	if base.F64_lt(G, H) != 0 {
		goto i
	}
	if base.F64_ne(G, H) != 0 {
		goto c
	}
	if base.F64_gt(aF, aG) == 0 {
		goto c
	}
i:
	*(*int32)(unsafe.Add(a, uint32(e+B+A))) = al
	p = f + 1
	q = g
G:
	if p < l {
		f = p
		g = q
		goto h
	}
	if q < z {
		f = p
		g = q
		goto h
	}
	goto r
C:
	base.MemoryCopy(m, l5, e, y)
	goto D
E:
	bb = *(*float32)(unsafe.Add(a, uint32(ai)))
	bc = *(*float32)(unsafe.Add(a, uint32(an)))
	bd = *(*float32)(unsafe.Add(a, uint32(ao)))
	be = *(*float32)(unsafe.Add(a, uint32(ak)))
	G = base.F64_promote_f32(bd)
	aF = base.F64_promote_f32(bb)
	aG = base.F64_promote_f32(bc)
	H = base.F64_promote_f32(be)
	goto F
c:
	*(*int32)(unsafe.Add(a, uint32(e+B+A))) = ae
	p = f
	q = g + 1
	goto G
s:
	base.MemoryCopy(m, l5, l1, x)
	goto t
u:
	bf = *(*float32)(unsafe.Add(a, uint32(aw)))
	bg = *(*float32)(unsafe.Add(a, uint32(aB)))
	bh = *(*float32)(unsafe.Add(a, uint32(aC)))
	bi = *(*float32)(unsafe.Add(a, uint32(ay)))
	I = base.F64_promote_f32(bh)
	aH = base.F64_promote_f32(bf)
	aI = base.F64_promote_f32(bg)
	J = base.F64_promote_f32(bi)
	goto v
a:
	*(*int32)(unsafe.Add(a, uint32(l1+D+C))) = as
	r = h
	s = i + 1
	goto w
}
func Fn21260(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, v, l, e, f, g, h, i, w, x, y, b, c, d, p, q int32
	var z, r, j, A, n, B, s, C, t, D, E, F, u, G, H, k int32
	var I, J, K, L, N, O int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if o <= 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = -1
	e = 0
	f = v
	g = l
	h = l
	i = l
e:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	if w != 2 {
		b = g
		c = h
		d = i
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	if x == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	switch y {
	case 0:
		goto g
	default:
		b = g
		c = h
		d = i
	case 10:
		goto h
	case 11:
		goto i
	}
b:
	p = e + 1
	if o != p {
		e = p
		f = f + 12
		g = b
		h = c
		i = d
		goto e
	}
	q = 0
	if q <= d {
		goto j
	}
	n = q
k:
	if 0 <= c {
		goto l
	}
	t = n
m:
	if b < 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(D+b<<3))) = t + 1
	E = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = E | 4
c:
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = 4607182418800017408
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch F - 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
a:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = O | 2
	return 0
f:
	return 19
i:
	b = e
	c = h
	d = i
	goto b
h:
	b = g
	c = h
	d = e
	goto b
g:
	b = g
	c = e
	d = i
	goto b
j:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	r = z + d<<3
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+4)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(r))) = j
	A = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = A | j
	n = j
	goto k
l:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	s = n + 1
	*(*int32)(unsafe.Add(a, uint32(B+c<<3))) = s
	C = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = C | 2
	t = s
	goto m
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 1
	N = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = N | 8
	goto a
o:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if K != 1 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	if L != 0 {
		goto a
	}
	goto d
n:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if G != 0 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if H == 0 {
		goto d
	}
	goto a
	goto a
}
func Fn21338(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, i, b, A, p, B, C, D, E, c, F, q, G, H, I, J int32
	var K, d, e, L, r, N, O, f, P, Q, j, R, S, l, s, t int32
	var g, h, n, T, u, v, w, x, U, V, W, X, y, o, k, Y int32
	var Z, aa, ab, ac, ad, ae, af int32
	_, _ = W, ac
	z = m.G0
	i = z - 16
	m.G0 = i
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 == 0 {
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if A&8 == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if p != 0 {
		goto i
	}
j:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if D <= 0 {
		goto c
	}
	Fn21452(m, l1, l0, 8400765, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	if b != 0 {
		goto k
	}
l:
	m.G0 = i + 16
	return
i:
	B = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if B <= 0 {
		goto c
	}
	goto j
a:
	return
k:
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if c != -1 {
		goto m
	}
n:
	Fn21687(m, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, _consts[176]))
	m.T0[ae].(func(*base.Module, int32))(m, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto l
m:
	if l1 == 0 {
		d = c
		goto d
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if F&8 == 0 {
		d = c
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if q != 0 {
		goto o
	}
p:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if I <= 0 {
		d = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	Fn21452(m, l1, l0, 8951534, i)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
	d = K
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = int32(*(*int8)(unsafe.Add(a, uint32(l0)+16)))
	r = e + L<<2 + 216
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	if N == d {
		goto q
	}
	f = d
r:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+237)))
	Q = m.G0
	j = Q - 16
	m.G0 = j
	if f == -1 {
		goto b
	}
	if e == 0 {
		goto f
	}
	if base.B2i32(P&4 == 0) == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+264))
	if R == 0 {
		goto g
	}
	Fn21653(m, l1, f)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	l = j + 8
	s = 0
	t = 16386
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(s)
	if l1 == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if g == 0 {
		goto e
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(g)+84)))
	if h == 0 {
		goto s
	}
	n = h << 1
t:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(n+(g+84)))))
	if t == T {
		goto e
	}
	u = n - 2
	if u != 0 {
		n = u
		goto t
	}
	if 14 < uint32(h) {
		goto e
	}
	v = h
u:
	w = 1
	*(*uint16)(unsafe.Add(a, uint32(g+v<<(uint(w)%32))+86)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(l))) = g
	x = h + w
	*(*uint16)(unsafe.Add(a, uint32(g)+84)) = uint16(x)
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(x)
e:
	U = *(*int32)(unsafe.Add(a, uint32(e)+268))
	V = *(*int32)(unsafe.Add(a, uint32(e)+264))
	W = m.T0[V].(func(*base.Module, int32, int32) int32)(m, U, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	y = j + 8
	o = int32(*(*uint16)(unsafe.Add(a, uint32(y)+4)))
	if o == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(y)))
	if k == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if Y != 764702 {
		goto b
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(k)+84)))
	if uint32(Z) < uint32(o) {
		goto b
	}
	aa = o - 1
	*(*uint16)(unsafe.Add(a, uint32(k)+84)) = uint16(aa)
b:
	m.G0 = j + 16
	goto n
o:
	G = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if G <= 0 {
		d = c
		goto d
	}
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(r))) = -1
	O = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = O
	goto r
h:
	ac = Fn12021(m, f)
	a = m.M
	goto b
g:
	Fn21653(m, l1, f)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto h
f:
	if e == 0 {
		goto h
	}
	goto g
s:
	v = s
	goto u
}
func Fn21406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, c, x, y, l, n, o, b, z, A, d, e, p, f, B, C int32
	var D, g, E, q, F, G, r, h, H, s, i, t, I, u, J, K int32
	var j, L, v, N, O, P, Q, R, k, S, T int32
	var U, V, W, X, Y, Z, aa int64
	w = m.G0
	c = w - 32
	m.G0 = c
	if l0 == 0 {
		goto b
	}
	if l3 == 0 {
		goto i
	}
j:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if y == 0 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if l != 0 {
		o = l
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if n != 0 {
		o = n
		goto c
	}
	d = l1
d:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	p = e & 1
	if p == 0 {
		goto l
	}
m:
	q = *(*int32)(unsafe.Add(a, uint32(l2)+440))
	if q&8388608 != 0 {
		goto n
	}
	r = q
o:
	h = r | l3
	H = *(*int32)(unsafe.Add(a, uint32(l1)+1029))
	s = H & 134217728
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if i != 0 {
		goto p
	}
	if s == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if v != 0 {
		goto q
	}
f:
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aa
	Fn21450(m, l1, 8885579, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
e:
	Fn21394(m, d, l2, (h^-1)&1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
r:
	if p != 0 {
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	R = Q & 254
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(R)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if k == 0 {
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if S&32 == 0 {
		goto b
	}
	Fn21432(m, k, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	return
i:
	x = *(*int32)(unsafe.Add(a, uint32(l2)+444))
	if x != 0 {
		goto b
	}
	goto j
k:
	d = l1
	goto d
c:
	b = *(*int32)(unsafe.Add(a, uint32(o)+144))
	if l1 != b {
		goto s
	}
t:
	d = b
	goto d
s:
	U = *(*int64)(unsafe.Add(a, uint32(l1)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = Y
	z = *(*int32)(unsafe.Add(a, uint32(b)+1029))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+1029))
	*(*int32)(unsafe.Add(a, uint32(b)+1029)) = z&-1073741825 | A&1073741824
	goto t
l:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if f == 0 {
		g = e
		goto g
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if B&32 == 0 {
		g = e
		goto g
	}
	Fn21430(m, f, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	g = D
g:
	E = g | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(E)
	goto m
a:
	return
n:
	Fn21403(m, l0, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+440))
	r = G
	goto o
p:
	if s == 0 {
		j = i
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if t != 0 {
		goto u
	}
v:
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Z
	if h&1 != 0 {
		goto w
	}
	u = 8641113
x:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	Fn21450(m, l1, 8885494, c+16)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = K
h:
	Fn21404(m, j+368, l1, l2, h&1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto r
u:
	I = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if I <= 0 {
		j = i
		goto h
	}
	goto v
w:
	u = 8753821
	goto x
q:
	N = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if N <= 0 {
		goto e
	}
	goto f
	goto f
}
func Fn22199(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, u, b, v, c, d, w, T, U, e, V, x, W, X, Y, y int32
	var z, Z, aa, ab, A, B, ac, ad, ae, p, q, r, C, D, E, F int32
	var h, s, af, ag, i, ah, G, H, I, j, k, J, K, L, f, l int32
	var ai, N, aj, ak, g, al, O, am, an, ao, ap, t, P, Q, R, n int32
	var S, aq, ar, as, at int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	b = int32(uint32(u+7) >> 3)
	if b == 0 {
		j = l1
		k = l2
		goto a
	}
	v = b & 3
	if 25 <= uint32(u) {
		goto c
	}
	D = l1
	E = l2
d:
	F = v
	h = D
	s = E
e:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	i = 1
	ah = af + int32(uint32(ag)>>(uint(i)%32))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(ah)
	G = h + i
	H = s + i
	I = F - i
	if I != 0 {
		F = I
		h = G
		s = H
		goto e
	}
	j = G
	k = H
a:
	if b == o {
		goto b
	}
	J = 0 - b
	if b+1 != o {
		goto f
	}
	n = j
	S = k
g:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(n+J))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	at = aq + int32(uint32(ar+as)>>1)
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(at)
b:
	return
c:
	c = l1
	d = l2
	w = b & 60
h:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	e = 1
	V = T + int32(uint32(U)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(V)
	x = c + e
	W = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d+e))))
	Y = W + int32(uint32(X)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(Y)
	y = 2
	z = c + y
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d+y))))
	ab = Z + int32(uint32(aa)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(ab)
	A = 3
	B = c + A
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d+A))))
	ae = ac + int32(uint32(ad)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(ae)
	p = 4
	q = d + p
	r = c + p
	C = w - p
	if C != 0 {
		c = r
		d = q
		w = C
		goto h
	}
	if v == 0 {
		j = r
		k = q
		goto a
	}
	D = r
	E = q
	goto d
f:
	K = o - b
	L = K & -2
	f = j
	l = k
i:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	N = f + J
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	g = 1
	al = ai + int32(uint32(aj+ak)>>(uint(g)%32))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(al)
	O = f + g
	am = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(N+g))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l+g))))
	ap = am + int32(uint32(an+ao)>>(uint(g)%32))
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(ap)
	t = 2
	P = l + t
	Q = f + t
	R = L - t
	if R != 0 {
		L = R
		f = Q
		l = P
		goto i
	}
	if K&1 == 0 {
		goto b
	}
	n = Q
	S = P
	goto g
}
func Fn22363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var l, I, J, e, q, r, f, s, g, K, n, o, d, t, u, v int32
	var w, x, h, b, y, i, c, z, j, L, A, B, N, k, C, D int32
	var O, E, P, F, Q, G, p, R, H, S, T, U int32
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	*(*int32)(unsafe.Add(a, uint32(l4))) = l - I
	J = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	e = l5 - 1
	if e == 0 {
	} else {
		q = e & 3
		if q != 0 {
			r = l4
			f = 0
			s = l
			for {
				g = 1
				K = int32(*(*uint8)(unsafe.Add(a, uint32(l3+f+g))))
				n = r + 4
				o = int32(*(*uint8)(unsafe.Add(a, uint32(l2+f+g))))
				*(*int32)(unsafe.Add(a, uint32(n))) = o - int32(uint32(s+K)>>(uint(g)%32))
				d = f + g
				if q != d {
					r = n
					f = d
					s = o
					continue
				}
				break
				break
			}
			t = l2 + d
			u = l3 + d
			v = n
			w = o
			x = e - d
		} else {
			t = l2
			u = l3
			v = l4
			w = l
			x = e
		}
		if uint32(l5-2) < 3 {
		} else {
			h = 0
			b = v + 16
			y = w
			for {
				i = t + h
				c = 1
				z = int32(*(*uint8)(unsafe.Add(a, uint32(i+c))))
				j = u + h
				L = int32(*(*uint8)(unsafe.Add(a, uint32(j+c))))
				*(*int32)(unsafe.Add(a, uint32(b-12))) = z - int32(uint32(y+L)>>(uint(c)%32))
				A = 2
				B = int32(*(*uint8)(unsafe.Add(a, uint32(i+A))))
				N = int32(*(*uint8)(unsafe.Add(a, uint32(j+A))))
				*(*int32)(unsafe.Add(a, uint32(b-8))) = B - int32(uint32(z+N)>>(uint(c)%32))
				k = 4
				C = 3
				D = int32(*(*uint8)(unsafe.Add(a, uint32(i+C))))
				O = int32(*(*uint8)(unsafe.Add(a, uint32(j+C))))
				*(*int32)(unsafe.Add(a, uint32(b-k))) = D - int32(uint32(B+O)>>(uint(c)%32))
				E = int32(*(*uint8)(unsafe.Add(a, uint32(i+k))))
				P = int32(*(*uint8)(unsafe.Add(a, uint32(j+k))))
				*(*int32)(unsafe.Add(a, uint32(b))) = E - int32(uint32(D+P)>>(uint(c)%32))
				F = h + k
				if x != F {
					h = F
					b = b + 16
					y = E
					continue
				}
				break
				break
			}
		}
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if Q == 0 {
	} else {
		G = J + l1<<2
		p = G + 52
		R = *(*int32)(unsafe.Add(a, uint32(p)))
		H = R - 1
		*(*int32)(unsafe.Add(a, uint32(p))) = H
		if H != 0 {
		} else {
			S = *(*int32)(unsafe.Add(a, uint32(l0)+200))
			T = *(*int32)(unsafe.Add(a, uint32(l0)+264))
			U = base.I32_div_u_s(S, T)
			*(*int32)(unsafe.Add(a, uint32(p))) = U
			*(*int32)(unsafe.Add(a, uint32(G+12))) = 15010
		}
	}
	return
}
func Fn22531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, A, B, C, j, k, l, n, q, r, s, t, u, f, g, b int32
	var v, h, D, c, E, F, w, i, G, H, I, x, o, d, y, p int32
	var J, K, L, N, z int32
	if l4 <= 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if e == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = l2
	k = l3
	l = l4
b:
	n = j << 2
	q = *(*int32)(unsafe.Add(a, uint32(A+n)))
	r = *(*int32)(unsafe.Add(a, uint32(n+B)))
	s = *(*int32)(unsafe.Add(a, uint32(n+C)))
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	u = 0
	if e != 1 {
		goto c
	}
	d = t
	y = u
d:
	p = y << 1
	J = int32(*(*uint16)(unsafe.Add(a, uint32(s+p))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(J)
	K = int32(*(*uint16)(unsafe.Add(a, uint32(p+r))))
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(K)
	L = int32(*(*uint16)(unsafe.Add(a, uint32(p+q))))
	N = 65535
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(N)
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(L)
e:
	z = 1
	if 2 <= l {
		j = j + z
		k = k + 4
		l = l - z
		goto b
	}
a:
	return
c:
	f = r
	g = q
	b = t
	v = u
	h = s
f:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(D)
	c = 2
	E = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	*(*uint16)(unsafe.Add(a, uint32(b+c))) = uint16(E)
	F = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	w = 65535
	*(*uint16)(unsafe.Add(a, uint32(b+6))) = uint16(w)
	i = 4
	*(*uint16)(unsafe.Add(a, uint32(b+i))) = uint16(F)
	G = int32(*(*uint16)(unsafe.Add(a, uint32(h+c))))
	*(*uint16)(unsafe.Add(a, uint32(b+8))) = uint16(G)
	H = int32(*(*uint16)(unsafe.Add(a, uint32(f+c))))
	*(*uint16)(unsafe.Add(a, uint32(b+10))) = uint16(H)
	I = int32(*(*uint16)(unsafe.Add(a, uint32(g+c))))
	*(*uint16)(unsafe.Add(a, uint32(b+14))) = uint16(w)
	*(*uint16)(unsafe.Add(a, uint32(b+12))) = uint16(I)
	x = b + 16
	o = v + c
	if e&-2 != o {
		f = f + i
		g = g + i
		b = x
		v = o
		h = h + i
		goto f
	}
	if e&1 == 0 {
		goto e
	}
	d = x
	y = o
	goto d
}
func Fn22532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, A, B, C, j, k, l, n, q, r, s, t, u, f, g, b int32
	var v, h, i, D, c, E, F, w, G, H, I, x, o, d, y, p int32
	var J, K, L, N, z int32
	if l4 <= 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if e == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = l2
	k = l3
	l = l4
b:
	n = j << 2
	q = *(*int32)(unsafe.Add(a, uint32(A+n)))
	r = *(*int32)(unsafe.Add(a, uint32(n+B)))
	s = *(*int32)(unsafe.Add(a, uint32(n+C)))
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	u = 0
	if e != 1 {
		goto c
	}
	d = t
	y = u
d:
	p = y << 1
	J = int32(*(*uint16)(unsafe.Add(a, uint32(s+p))))
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(J)
	K = int32(*(*uint16)(unsafe.Add(a, uint32(p+r))))
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(K)
	L = int32(*(*uint16)(unsafe.Add(a, uint32(p+q))))
	N = 65535
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(N)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(L)
e:
	z = 1
	if 2 <= l {
		j = j + z
		k = k + 4
		l = l - z
		goto b
	}
a:
	return
c:
	f = r
	g = q
	b = t
	v = u
	h = s
f:
	i = 4
	D = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	*(*uint16)(unsafe.Add(a, uint32(b+i))) = uint16(D)
	c = 2
	E = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	*(*uint16)(unsafe.Add(a, uint32(b+c))) = uint16(E)
	F = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	w = 65535
	*(*uint16)(unsafe.Add(a, uint32(b+6))) = uint16(w)
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(F)
	G = int32(*(*uint16)(unsafe.Add(a, uint32(h+c))))
	*(*uint16)(unsafe.Add(a, uint32(b+12))) = uint16(G)
	H = int32(*(*uint16)(unsafe.Add(a, uint32(f+c))))
	*(*uint16)(unsafe.Add(a, uint32(b+10))) = uint16(H)
	I = int32(*(*uint16)(unsafe.Add(a, uint32(g+c))))
	*(*uint16)(unsafe.Add(a, uint32(b+14))) = uint16(w)
	*(*uint16)(unsafe.Add(a, uint32(b+8))) = uint16(I)
	x = b + 16
	o = v + c
	if e&-2 != o {
		f = f + i
		g = g + i
		b = x
		v = o
		h = h + i
		goto f
	}
	if e&1 == 0 {
		goto e
	}
	d = x
	y = o
	goto d
}
func Fn22533(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, A, B, C, j, k, l, n, q, r, s, t, u, f, g, b int32
	var v, h, D, i, E, F, w, c, G, H, I, x, o, d, y, p int32
	var J, K, L, N, z int32
	if l4 <= 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if e == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = l2
	k = l3
	l = l4
b:
	n = j << 2
	q = *(*int32)(unsafe.Add(a, uint32(A+n)))
	r = *(*int32)(unsafe.Add(a, uint32(n+B)))
	s = *(*int32)(unsafe.Add(a, uint32(n+C)))
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	u = 0
	if e != 1 {
		goto c
	}
	d = t
	y = u
d:
	p = y << 1
	J = int32(*(*uint16)(unsafe.Add(a, uint32(s+p))))
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(J)
	K = int32(*(*uint16)(unsafe.Add(a, uint32(p+r))))
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(K)
	L = int32(*(*uint16)(unsafe.Add(a, uint32(p+q))))
	N = 65535
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(N)
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(L)
e:
	z = 1
	if 2 <= l {
		j = j + z
		k = k + 4
		l = l - z
		goto b
	}
a:
	return
c:
	f = r
	g = q
	b = t
	v = u
	h = s
f:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	*(*uint16)(unsafe.Add(a, uint32(b+6))) = uint16(D)
	i = 4
	E = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	*(*uint16)(unsafe.Add(a, uint32(b+i))) = uint16(E)
	F = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	w = 65535
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(w)
	c = 2
	*(*uint16)(unsafe.Add(a, uint32(b+c))) = uint16(F)
	G = int32(*(*uint16)(unsafe.Add(a, uint32(h+c))))
	*(*uint16)(unsafe.Add(a, uint32(b+14))) = uint16(G)
	H = int32(*(*uint16)(unsafe.Add(a, uint32(f+c))))
	*(*uint16)(unsafe.Add(a, uint32(b+12))) = uint16(H)
	I = int32(*(*uint16)(unsafe.Add(a, uint32(g+c))))
	*(*uint16)(unsafe.Add(a, uint32(b+8))) = uint16(w)
	*(*uint16)(unsafe.Add(a, uint32(b+10))) = uint16(I)
	x = b + 16
	o = v + c
	if e&-2 != o {
		f = f + i
		g = g + i
		b = x
		v = o
		h = h + i
		goto f
	}
	if e&1 == 0 {
		goto e
	}
	d = x
	y = o
	goto d
}
func Fn22534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, A, B, C, j, k, l, n, q, r, s, t, u, f, g, b int32
	var v, h, c, D, i, E, F, w, G, H, I, x, o, d, y, p int32
	var J, K, L, N, z int32
	if l4 <= 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if e == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = l2
	k = l3
	l = l4
b:
	n = j << 2
	q = *(*int32)(unsafe.Add(a, uint32(A+n)))
	r = *(*int32)(unsafe.Add(a, uint32(n+B)))
	s = *(*int32)(unsafe.Add(a, uint32(n+C)))
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	u = 0
	if e != 1 {
		goto c
	}
	d = t
	y = u
d:
	p = y << 1
	J = int32(*(*uint16)(unsafe.Add(a, uint32(s+p))))
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(J)
	K = int32(*(*uint16)(unsafe.Add(a, uint32(p+r))))
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(K)
	L = int32(*(*uint16)(unsafe.Add(a, uint32(p+q))))
	N = 65535
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(N)
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(L)
e:
	z = 1
	if 2 <= l {
		j = j + z
		k = k + 4
		l = l - z
		goto b
	}
a:
	return
c:
	f = r
	g = q
	b = t
	v = u
	h = s
f:
	c = 2
	D = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	*(*uint16)(unsafe.Add(a, uint32(b+c))) = uint16(D)
	i = 4
	E = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	*(*uint16)(unsafe.Add(a, uint32(b+i))) = uint16(E)
	F = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	w = 65535
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(w)
	*(*uint16)(unsafe.Add(a, uint32(b+6))) = uint16(F)
	G = int32(*(*uint16)(unsafe.Add(a, uint32(h+c))))
	*(*uint16)(unsafe.Add(a, uint32(b+10))) = uint16(G)
	H = int32(*(*uint16)(unsafe.Add(a, uint32(f+c))))
	*(*uint16)(unsafe.Add(a, uint32(b+12))) = uint16(H)
	I = int32(*(*uint16)(unsafe.Add(a, uint32(g+c))))
	*(*uint16)(unsafe.Add(a, uint32(b+8))) = uint16(w)
	*(*uint16)(unsafe.Add(a, uint32(b+14))) = uint16(I)
	x = b + 16
	o = v + c
	if e&-2 != o {
		f = f + i
		g = g + i
		b = x
		v = o
		h = h + i
		goto f
	}
	if e&1 == 0 {
		goto e
	}
	d = x
	y = o
	goto d
}
func Fn22792(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, v, w, x, n, y, o, z, p, A, c, b, B, i, C, f int32
	var q, r, e, D, E, F, G, j, H, g, I, J, K, L, N, d int32
	var O, P, Q, R, S, T, k, l, U, V, W, X, s, h, Y, Z int32
	var t, aa int32
	_, _, _ = E, L, S
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < u {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[178]))
	if v == 2 {
		goto d
	}
	w = Fn26496(m, 25702924)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < n {
		h = n
		goto c
	}
	Fn24923(m, 14, 15532)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	o = Fn25405(m, 192)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if o == 0 {
		goto e
	}
	A = m.G0
	c = A - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 23886536
	b = c + 16
	B = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(B)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307284
	i = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if i == 0 {
		goto f
	}
	f = Fn26892(m, i)
	a = m.M
	q = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if f <= 1023 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	r = q | -32
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 1
i:
	e = Fn25917(m, o, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn26647(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(e))) = 23886400
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	j = Fn25405(m, 136)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if j != 0 {
		goto j
	}
k:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+36))
	L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, e, j, c+16)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.G0 = c + 80
	*(*int32)(unsafe.Add(a, _consts[177])) = e
	d = Fn25405(m, 72)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if d != 0 {
		goto l
	}
m:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+36))
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, e, d, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 0 {
		h = k
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[177]))
	if l != 0 {
		goto n
	}
	s = k
o:
	*(*int32)(unsafe.Add(a, _consts[177])) = 0
	h = s
c:
	*(*int32)(unsafe.Add(a, _consts[179])) = h
	Fn26497(m, 25702924)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, _consts[177]))
	return Z
b:
	aa = *(*int32)(unsafe.Add(a, _consts[177]))
	return aa
d:
	t = *(*int32)(unsafe.Add(a, _consts[179]))
	if t <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	goto b
a:
	return 0
e:
	p = 7
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	*(*int32)(unsafe.Add(a, _consts[177])) = 0
	h = p
	goto c
f:
	C = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(C)
	goto i
g:
	r = q&31 | f<<5
	goto h
j:
	g = Fn25909(m, j, 0)
	a = m.M
	I = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+76)) = uint16(I)
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(g))) = 24041648
	*(*int32)(unsafe.Add(a, uint32(g))) = 23886308
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = 1
	P = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(d))) = 24041212
	*(*int32)(unsafe.Add(a, uint32(d))) = 23886220
	goto m
n:
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	m.T0[V].(func(*base.Module, int32))(m, l)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = X
	goto o
}
func Fn23572(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, r, s, g, h, i, j, t, u, c, v, e, w, k, l, x int32
	var n, y, z, A, B, d, C, f, D, o, p, E, q, F int32
	var G, H int64
	b = l1
	if b == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 0 < g {
		goto d
	}
	i = l2
e:
	j = i + 1
	Fn23573(m, l0, j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u == 1 {
		goto f
	}
	G = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = base.I64_extend_i32_s(b) | G&-16
g:
	if l3 != 0 {
		z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z + j
		return
	}
b:
	return
c:
	if l3 == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2 + s + 1
	return
h:
	Fn23573(m, l0, h+1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 1 {
		goto i
	}
	H = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = base.I64_extend_i32_s(b) | H&-16
	goto b
d:
	h = l2 + g
	if l3 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	i = h
	goto e
a:
	return
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if 0 < c {
		goto j
	}
	e = Fn25405(m, 2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if c != 0 {
		goto k
	}
l:
	l = 1 - c
	if l != 0 {
		goto m
	}
n:
	Fn25407(m, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = e
	n = e
o:
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(b)
	goto g
j:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	n = v
	goto o
k:
	base.MemoryCopy(m, e, k, c)
	goto l
m:
	base.MemoryFill(m, e+c, int32(0), l)
	goto n
i:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if 0 < d {
		goto p
	}
	f = Fn25405(m, 2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if d != 0 {
		goto q
	}
r:
	p = 1 - d
	if p != 0 {
		goto s
	}
t:
	Fn25407(m, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = f
	q = f
u:
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(b)
	return
p:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	q = C
	goto u
q:
	base.MemoryCopy(m, f, o, d)
	goto r
s:
	base.MemoryFill(m, f+d, int32(0), p)
	goto t
}
func Fn23586(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, c, p, d, q, g, b, r, s, h, t, u, v, w, i, j int32
	var x, k, y, l, z, n, A, B, C, D, E int32
	var e, o, F, G, H, I int64
	_ = C
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 2
	c = l0 + 16
	p = 17
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(p)
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = 23903124
	d = l0 + 28
	q = 17
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(q)
	g = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d))) = 23903124
	b = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+108)) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = -2
	r = 65533
	*(*uint16)(unsafe.Add(a, uint32(l0)+76)) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = e
	*(*uint16)(unsafe.Add(a, uint32(l0)+164)) = uint16(b)
	*(*int64)(unsafe.Add(a, uint32(l0)+156)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+128)) = uint8(b)
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = 38654705671
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = e
	s = 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+100)) = uint16(s)
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = e
	*(*uint16)(unsafe.Add(a, uint32(l0)+152)) = uint16(b)
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = 12884901888
	h = Fn25525(m, l0+184)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+232)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+224)) = o
	F = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = F
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u
	Fn23429(m, c, l1+16)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn23429(m, d, l1+28)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = 40
	base.MemoryCopy(m, l0+i, l1+i, int32(69))
	j = 112
	Fn23853(m, l0+j, l1+j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(l1)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = H
	k = 136
	Fn23743(m, l0+k, l1+k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = 148
	Fn23860(m, l0+l, l1+l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = 160
	Fn23860(m, l0+n, l1+n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = B
	I = *(*int64)(unsafe.Add(a, uint32(l1)+172))
	*(*int64)(unsafe.Add(a, uint32(l0)+172)) = I
	C = Fn25531(m, h, l1+184)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn25530(m, h, l2)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		return
	}
a:
	return
}
func Fn23917(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, x, y, i, o, z, p, q, j, A, B, C, D, E, k int32
	var F, G, d, c, H, l, I, e, r, s, n, J, K, L, N, f int32
	var O, t, g, P, Q, R, S, T, U, u, V, W, X, Y, v int32
	var h, Z int64
	_, _ = K, S
	w = m.G0
	b = w - 48
	m.G0 = b
	if l1 == 2 {
		goto d
	}
	j = l1
e:
	A = *(*int32)(unsafe.Add(a, _consts[180]))
	if A == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[180]))
	if B == 2 {
		goto c
	}
	C = Fn26496(m, 25704128)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto c
	}
	Fn24923(m, 23, 16288)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = Fn25405(m, 192)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if k != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, _consts[181])) = k
	Fn26497(m, 25704128)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	u = *(*int32)(unsafe.Add(a, _consts[181]))
	if u == 0 {
		goto b
	}
	V = Fn25919(m, u, l0, j, 0, l2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	v = V
h:
	m.G0 = b + 48
	return v
d:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	x = Fn25546(m, l0, 8771412, b+16, 32, b+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = 2
	Z = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if Z == 32772547957449569 {
		goto i
	}
	o = i
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < z {
		goto k
	}
	p = o
l:
	if x <= 0 {
		goto m
	}
	q = p
n:
	j = q
	goto e
a:
	return 0
i:
	o = 12
	goto j
k:
	p = i
	goto l
m:
	q = i
	goto n
b:
	X = Fn23920(m, l0, j, l2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	v = X
	goto h
f:
	G = m.G0
	d = G - 80
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 23915902
	c = d + 16
	H = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24307284
	l = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if l == 0 {
		goto o
	}
	e = Fn26892(m, l)
	a = m.M
	r = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if e <= 1023 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	s = r | -32
q:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e + 1
r:
	n = Fn25917(m, k, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn26647(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(n))) = 23915760
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	f = Fn25405(m, 136)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if f != 0 {
		goto s
	}
t:
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+36))
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, n, f, d+16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.G0 = d + 80
	goto g
o:
	I = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(I)
	goto r
p:
	s = r&31 | e<<5
	goto q
s:
	t = 0
	base.MemoryFill(m, f, t, int32(136))
	g = Fn25909(m, f, t)
	a = m.M
	P = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+76)) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(g))) = 24041648
	*(*int32)(unsafe.Add(a, uint32(g))) = 23915668
	goto t
}
func Fn24372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, x, c, l, n, b, f, g, h, i, o, p, q, j, r, d int32
	var y, z, A, B, k, C, s, t int32
	var u, D, E, v, F, w, G, H int64
	e = 0
	u = 0
	x = *(*int32)(unsafe.Add(a, uint32(l3)))
	if x <= e {
		goto c
	}
	t = e
d:
	return t
a:
	return l2<<8 | b<<13 | 198
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if l2 <= c {
		goto e
	}
f:
	if c <= 524287 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 15
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 15
	t = 0
	goto d
e:
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	l = 8
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b = e
	f = n + l
i:
	if b < c {
		goto j
	}
	v = u
k:
	if v != D {
		goto b
	}
	if 524287 < uint32(b) {
		goto h
	}
	if l2 == 1 {
		goto a
	}
	g = 1
	h = l1 + l
	i = f
l:
	if g+b < c {
		goto m
	}
	w = u
n:
	G = *(*int64)(unsafe.Add(a, uint32(h)))
	if w != G {
		goto b
	}
	o = 8
	p = g + 1
	if p != l2 {
		g = p
		h = h + o
		i = i + o
		goto l
	}
	goto a
b:
	q = b + 1
	if q != c-l2+1 {
		b = q
		f = f + 8
		goto i
	}
	goto f
j:
	E = *(*int64)(unsafe.Add(a, uint32(n+b<<3)))
	v = E
	goto k
m:
	F = *(*int64)(unsafe.Add(a, uint32(i)))
	w = F
	goto n
g:
	if 0 < l2 {
		goto o
	}
p:
	return l2<<8 | c<<13 | 198
o:
	j = l1
	r = l2
q:
	H = *(*int64)(unsafe.Add(a, uint32(j)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if -1 <= d {
		goto r
	}
s:
	z = Fn27035(m, l0+40, d+1, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto t
	}
	if z == 0 {
		goto u
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	k = B
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = k + 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(C+k<<3))) = H
u:
	s = r - 1
	if s != 0 {
		j = j + 8
		r = s
		goto q
	}
	goto p
r:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if d < y {
		k = d
		goto v
	}
	goto s
t:
	return 0
}
func Fn24470(m *base.Module) int32 {
	a := m.M
	var o, p, c, q, r, s, d, t, u, v, e, w, x, y, f, z int32
	var A, B, g, C, D, E, h, F, G, H, i, I, J, K, k, L int32
	var l, N, n, O, j, P, Q, R, b, S int32
	o = m.G0
	m.G0 = o - 32
	p = m.G0
	if p < 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, _consts[182]))
	if c != 0 {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(a, _consts[183]))
	if d != 0 {
		goto e
	}
f:
	e = *(*int32)(unsafe.Add(a, _consts[184]))
	if e != 0 {
		goto g
	}
h:
	f = *(*int32)(unsafe.Add(a, _consts[185]))
	if f != 0 {
		goto i
	}
j:
	g = *(*int32)(unsafe.Add(a, _consts[186]))
	if g != 0 {
		goto k
	}
l:
	h = *(*int32)(unsafe.Add(a, _consts[187]))
	if h != 0 {
		goto m
	}
n:
	i = *(*int32)(unsafe.Add(a, _consts[188]))
	if i != 0 {
		goto o
	}
p:
	k = *(*int32)(unsafe.Add(a, _consts[189]))
	if k != 0 {
		goto q
	}
r:
	l = *(*int32)(unsafe.Add(a, _consts[190]))
	if l != 0 {
		goto s
	}
t:
	n = *(*int32)(unsafe.Add(a, _consts[191]))
	if n != 0 {
		goto u
	}
v:
	j = *(*int32)(unsafe.Add(a, _consts[192]))
	if j != 0 {
		goto w
	}
x:
	b = 0
	*(*int32)(unsafe.Add(a, _consts[190])) = b
	*(*int32)(unsafe.Add(a, _consts[191])) = b
	*(*int32)(unsafe.Add(a, _consts[189])) = b
	*(*int32)(unsafe.Add(a, _consts[193])) = b
	S = m.G0
	m.G0 = S + 32
	return 1
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.T0[r].(func(*base.Module, int32))(m, c)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		*(*int32)(unsafe.Add(a, _consts[182])) = 0
		goto d
	}
a:
	return 0
e:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	m.T0[u].(func(*base.Module, int32))(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[183])) = 0
	goto f
g:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	m.T0[x].(func(*base.Module, int32))(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[184])) = 0
	goto h
i:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	m.T0[A].(func(*base.Module, int32))(m, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[185])) = 0
	goto j
k:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	m.T0[D].(func(*base.Module, int32))(m, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[186])) = 0
	goto l
m:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	m.T0[G].(func(*base.Module, int32))(m, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[187])) = 0
	goto n
o:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	m.T0[J].(func(*base.Module, int32))(m, i)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[188])) = 0
	goto p
q:
	Fn26371(m, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto r
s:
	Fn26371(m, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto t
u:
	Fn26371(m, n)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto v
w:
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	m.T0[Q].(func(*base.Module, int32))(m, j)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[192])) = 0
	goto x
}
func Fn24490(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, K, L, N, O, P, Q, b, e, f, g, R, s, S, T, t int32
	var u, i, U, V, v, w, j, W, X, x, y, z, A, k, Y, B int32
	var l, C, D, Z, aa, E, c, ab, ac, ad, ae, n, F, o, af, ag int32
	var G, H, ah, p, ai, I, q, J, d, aj, ak, al, am, an, ao, ap int32
	var aq, ar, h, as, at, au, av, aw, ax int32
	_, _ = Z, ac
	r = 0
	K = m.G0
	m.G0 = K - 32
	L = m.G0
	if L < r {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	if N <= 0 {
		goto o
	}
i:
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < O {
		goto a
	}
	if 1 < uint32(l1-259) {
		goto d
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+277)))
	if P != 0 {
		goto d
	}
	Q = m.G0
	b = Q - 48
	m.G0 = b
	e = l0 + 232
	f = 0
	g = Fn25527(m, b+12, f, f, f, f)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	s = 9355702
	S = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	switch S {
	case 0:
		i = s
		goto e
	case 1:
		goto p
	case 2:
		goto q
	default:
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ax = m.G0
	m.G0 = ax + 32
	return
o:
	if l1&-256 != 256 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = 1
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l1
	goto i
a:
	goto s
d:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	if ap != 0 {
		goto a
	}
	switch l1 - 258 {
	case 0:
		goto f
	case 1:
		goto t
	case 2:
		goto u
	default:
		goto a
	}
b:
	return
v:
	if base.B2i32(W == 0) == 0 {
		goto w
	}
	D = r
x:
	Z = Fn25523(m, g)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	c = Fn26784(m, E, D, b+12)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	ac = Fn26786(m, c, 8776967, c, b+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ae <= 0 {
		goto y
	}
	if c == 0 {
		goto j
	}
c:
	Fn26767(m, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
j:
	m.G0 = b + 48
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+277)) = uint8(ao)
	goto d
g:
	W = Fn27948(m, i, j)
	a = m.M
	goto v
z:
	j = l0 + 251
	goto g
e:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	switch U {
	case 0:
		j = s
		goto g
	case 1:
		goto z
	case 2:
		goto A
	default:
		goto r
	}
p:
	i = g + 19
	goto e
q:
	T = *(*int32)(unsafe.Add(a, uint32(g)+28))
	t = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if t != 0 {
		goto B
	}
	u = 9355702
C:
	i = u
	goto e
B:
	u = t
	goto C
A:
	V = *(*int32)(unsafe.Add(a, uint32(e)+28))
	v = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if v != 0 {
		goto D
	}
	w = 9355702
E:
	j = w
	goto g
D:
	w = v
	goto E
w:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	switch X {
	case 0:
		l = 9355702
		goto h
	case 1:
		goto F
	case 2:
		goto G
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	D = C
	goto x
h:
	C = l
	goto k
F:
	l = l0 + 251
	goto h
G:
	x = *(*int32)(unsafe.Add(a, uint32(e)+28))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y != 0 {
		l = y
		goto h
	}
	z = 9355702
	A = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if A != 0 {
		goto H
	}
	k = z
I:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if Y == 64 {
		goto J
	}
	B = k
K:
	C = B
	goto k
H:
	k = A
	goto I
J:
	B = z
	goto K
y:
	if c == 0 {
		goto j
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	F = b + 8
	o = b + 12
	if o != 0 {
		goto L
	}
M:
	d = 0
l:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < aj {
		goto c
	}
	if d == 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ak < 2 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+278)) = uint8(al)
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(l0)+279)) = uint8(am)
	goto c
L:
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if 0 < af {
		d = n
		goto l
	}
	if c != 0 {
		goto N
	}
	J = 1
O:
	*(*int32)(unsafe.Add(a, uint32(o))) = J
	goto M
N:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if G&-268435456 == -536870912 {
		goto P
	}
	I = 0
	q = n
Q:
	if F != 0 {
		goto R
	}
S:
	if q != 0 {
		d = q
		goto l
	}
	J = 17
	goto O
P:
	H = G & 268435455
	if H != 0 {
		goto T
	}
	p = 24325656
U:
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	I = ai
	q = p + 4
	goto Q
T:
	ah = *(*int32)(unsafe.Add(a, uint32(ag+20)+4))
	p = ah + H<<2
	goto U
R:
	*(*int32)(unsafe.Add(a, uint32(F))) = I
	goto S
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	h = Fn25339(m, l0+232, l2)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+280)) = h
	at = *(*int32)(unsafe.Add(a, uint32(l2)))
	if at <= 0 {
		goto a
	}
	if h != 0 {
		goto V
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+280)) = 0
	goto a
u:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	if ar == 0 {
		goto a
	}
	goto f
t:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+278)))
	if aq != 0 {
		goto f
	}
	goto a
V:
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+4))
	m.T0[av].(func(*base.Module, int32))(m, h)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	goto m
	goto m
}
func Fn24622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, c, b, q, r, s, f, g, d, t, u, v, h, w, x, y int32
	var z, i, A, B, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, e, V, W, j, X, k, Y, Z, aa, l int32
	var ab, ac, ad, ae, n int32
	var o int64
	var af float64
	_, _, _, _, _ = r, y, C, G, K
	p = m.G0
	c = p - 16
	m.G0 = c
	b = Fn22984(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 23937040
	r = Fn26640(m, b+92, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+224)) = uint16(f)
	g = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g
	*(*uint16)(unsafe.Add(a, uint32(b)+160)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = g
	d = Fn25528(m, b+284, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 0
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = o
	Fn26629(m, b+156)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn26629(m, b+220)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+108))
	y = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, h, 1, c+12)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = 1
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+108))
	C = m.T0[B].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, i, i, c+12)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+108))
	G = m.T0[F].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, 2, 1, c+12)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+108))
	K = m.T0[J].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, 3, 1, c+12)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)))
	if N <= 0 {
		goto b
	}
c:
	S = Fn24581(m, d, l3)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = S
	Fn24619(m, b, d, l3)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if e != 0 {
		goto d
	}
e:
	m.G0 = c + 16
	return b
a:
	return 0
b:
	O = Fn24703(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn22807(m, O, d, l3)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	goto c
d:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+208))
	j = m.T0[W].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+352)) = uint8(j)
	if j != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 4503599627370496
	n = -1
g:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = n
	goto e
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+212))
	af = m.T0[Z].(func(*base.Module, int32) float64)(m, k)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+328)) = af
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+216))
	ad = m.T0[ac].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	n = ad
	goto g
}
func Fn24991(m *base.Module, l0 int32, l1 float64) float64 {
	a := m.M
	var k, l, t, u, n, o, v, f, g, c, p, h, i, w int32
	var x, y, q, r, s, z, A, b, d, B, C, D, E, F, G, H float64
	var I, j, e float64
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if l == k {
		goto c
	}
	u = Fn27948(m, l, 8448661)
	a = m.M
	if u != 0 {
		b = l1
		goto b
	}
	if base.F64_lt(l1, float64(0)) != 0 {
		goto d
	}
	q = l1
e:
	r = base.F64_add(q, float64(0.5))
	if base.F64_gt(r, float64(17)) != 0 {
		goto f
	}
	s = r
g:
	n = base.I32_trunc_sat_f64_s(s) << 3
	z = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[194])))
	A = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[195])))
	b = base.F64_mul(base.F64_add(z, A), float64(0.5))
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if o != 0 {
		goto h
	}
	D = *(*float64)(unsafe.Add(a, uint32(l0)+160))
	E = *(*float64)(unsafe.Add(a, uint32(l0)+152))
	return base.F64_div(base.F64_mul(b, D), E)
a:
	return e
i:
	F = *(*float64)(unsafe.Add(a, uint32(l0)+168))
	G = *(*float64)(unsafe.Add(a, uint32(l0)+152))
	H = *(*float64)(unsafe.Add(a, uint32(l0)+160))
	I = *(*float64)(unsafe.Add(a, uint32(l0)+176))
	j = base.F64_sub(base.F64_mul(base.F64_add(l1, F), base.F64_div(G, H)), I)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+184)))
	if w != 1 {
		e = j
		goto a
	}
	if base.F64_eq(j, float64(0)) != 0 {
		goto j
	}
	e = base.F64_div(float64(1), j)
	goto a
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if t == 0 {
		goto i
	}
	x = *(*float64)(unsafe.Add(a, uint32(l0)+152))
	y = *(*float64)(unsafe.Add(a, uint32(l0)+160))
	b = base.F64_div(base.F64_mul(l1, x), y)
	goto b
d:
	q = base.F64_neg(l1)
	goto e
f:
	s = float64(17)
	goto g
h:
	v = Fn27948(m, o, 8448661)
	a = m.M
	if v != 0 {
		e = b
		goto a
	}
	if base.F64_lt(b, float64(0)) != 0 {
		goto k
	}
	d = b
l:
	if base.F64_ge(d, float64(55.8)) != 0 {
		e = float64(17)
		goto a
	}
	f = 18
	g = k
m:
	c = int32(uint32(f+g) >> 1)
	B = *(*float64)(unsafe.Add(a, uint32(c<<3)+uint32(_consts[194])))
	if base.F64_lt(d, B) == 0 {
		goto n
	}
	h = c
	i = g
o:
	if i < h {
		f = h
		g = i
		goto m
	}
p:
	return base.F64_convert_i32_u(c)
k:
	d = base.F64_neg(b)
	goto l
n:
	p = c + 1
	C = *(*float64)(unsafe.Add(a, uint32(p<<3)+uint32(_consts[194])))
	if base.F64_gt(d, C) == 0 {
		goto p
	}
	h = f
	i = p
	goto o
j:
	return math.Float64frombits(uint64(0x7ff0000000000000))
}
func Fn24992(m *base.Module, l0 int32, l1 float64) float64 {
	a := m.M
	var e, f, s, l, t, g, h, c, n, i, j, u int32
	var o, p, q, v, w, x, y, b, d, z, A, B, C, r, D, E float64
	var F, G, k float64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if e|f != 0 {
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+184)))
	if u == 1 {
		goto d
	}
	r = l1
e:
	D = *(*float64)(unsafe.Add(a, uint32(l0)+176))
	E = *(*float64)(unsafe.Add(a, uint32(l0)+160))
	F = *(*float64)(unsafe.Add(a, uint32(l0)+152))
	G = *(*float64)(unsafe.Add(a, uint32(l0)+168))
	k = base.F64_sub(base.F64_mul(base.F64_add(r, D), base.F64_div(E, F)), G)
a:
	return k
c:
	if f != 0 {
		goto f
	}
	x = *(*float64)(unsafe.Add(a, uint32(l0)+152))
	y = *(*float64)(unsafe.Add(a, uint32(l0)+160))
	b = base.F64_div(base.F64_mul(l1, x), y)
b:
	if e != 0 {
		goto g
	}
	B = *(*float64)(unsafe.Add(a, uint32(l0)+160))
	C = *(*float64)(unsafe.Add(a, uint32(l0)+152))
	return base.F64_div(base.F64_mul(b, B), C)
f:
	s = Fn27948(m, f, 8448661)
	a = m.M
	if s != 0 {
		b = l1
		goto b
	}
	if base.F64_lt(l1, float64(0)) != 0 {
		goto h
	}
	o = l1
i:
	p = base.F64_add(o, float64(0.5))
	if base.F64_gt(p, float64(17)) != 0 {
		goto j
	}
	q = p
k:
	l = base.I32_trunc_sat_f64_s(q) << 3
	v = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[194])))
	w = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[195])))
	b = base.F64_mul(base.F64_add(v, w), float64(0.5))
	goto b
h:
	o = base.F64_neg(l1)
	goto i
j:
	q = float64(17)
	goto k
g:
	t = Fn27948(m, e, 8448661)
	a = m.M
	if t != 0 {
		k = b
		goto a
	}
	if base.F64_lt(b, float64(0)) != 0 {
		goto l
	}
	d = b
m:
	if base.F64_ge(d, float64(55.8)) != 0 {
		k = float64(17)
		goto a
	}
	g = 0
	h = 18
n:
	c = int32(uint32(g+h) >> 1)
	z = *(*float64)(unsafe.Add(a, uint32(c<<3)+uint32(_consts[194])))
	if base.F64_lt(d, z) == 0 {
		goto o
	}
	i = c
	j = g
p:
	if j < i {
		g = j
		h = i
		goto n
	}
q:
	return base.F64_convert_i32_u(c)
l:
	d = base.F64_neg(b)
	goto m
o:
	n = c + 1
	A = *(*float64)(unsafe.Add(a, uint32(n<<3)+uint32(_consts[194])))
	if base.F64_gt(d, A) == 0 {
		goto q
	}
	i = h
	j = n
	goto p
d:
	if base.F64_eq(l1, float64(0)) == 0 {
		r = base.F64_div(float64(1), l1)
		goto e
	}
	return math.Float64frombits(uint64(0x7ff0000000000000))
}
func Fn25098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, L, N, O, P, Q, R, v, S, k, w, l, T, c, U, n int32
	var d, V, b, x, y, W, e, z, X, o, f, p, A, B, C, g int32
	var h, Y, D, E, q, r, i, F, Z, s, j, G, H, aa, I, ab int32
	var ac, ad, ae, af, t, ag, ah, ai, aj, J, ak, al, am, an, ao, u int32
	var ap, aq, ar, as, at int32
	_, _ = ah, aq
	K = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < K {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, _consts[196]))
	if L == 2 {
		goto e
	}
	N = Fn26496(m, 25705420)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto e
	}
	Fn25093(m, l3)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, _consts[197])) = Q
	Fn26497(m, 25705420)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
h:
	S = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < S {
		goto d
	}
	if l2 != 0 {
		goto i
	}
	H = 1
j:
	Fn26494(m, 25705428)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	I = Fn25405(m, 64)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if I == 0 {
		goto k
	}
	ac = Fn26640(m, I, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, _consts[198]))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	t = Fn25405(m, 64)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if t != 0 {
		goto l
	}
m:
	Fn26378(m, af, t, ac, l3)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if H != 0 {
		goto b
	}
	J = Fn25405(m, 64)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if J == 0 {
		goto n
	}
	al = Fn26640(m, J, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, _consts[198]))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	u = Fn25405(m, 64)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if u != 0 {
		goto o
	}
f:
	Fn26378(m, ao, u, al, l3)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
b:
	at = *(*int32)(unsafe.Add(a, _consts[199]))
	Fn27779(m, at)
	a = m.M
d:
	return
e:
	v = *(*int32)(unsafe.Add(a, _consts[197]))
	if v <= 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = v
	return
a:
	return
i:
	k = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if w&1 != 0 {
		goto p
	}
	l = 0
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k < l {
		goto q
	}
	c = k >> 5
r:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = base.I32_extend16_s(w)
	if n&2 != 0 {
		goto s
	}
	d = U
t:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if n < 0 {
		goto u
	}
	b = n >> 5
v:
	x = 0
	if x < b {
		goto w
	}
	y = x
x:
	W = m.G0
	e = W - 16
	m.G0 = e
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if z&1 != 0 {
		j = 255
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = base.I32_extend16_s(z)
	if o < 0 {
		goto y
	}
	f = o >> 5
z:
	if l < f {
		goto A
	}
	p = f
B:
	A = f - p
	if c < A {
		goto C
	}
	B = A
D:
	C = 0
	if C <= c {
		goto E
	}
	g = C
F:
	if d != 0 {
		goto G
	}
	h = 0
H:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o&2 != 0 {
		goto I
	}
	D = Y
J:
	E = p<<1 + D
	if d != 0 {
		goto K
	}
	q = 0
L:
	r = d + q<<1
	if E != r {
		goto M
	}
	if h < 0 {
		goto N
	}
	s = h
O:
	if g == s {
		goto g
	}
	j = int32(uint32(g-s)>>24) | 1
c:
	m.G0 = e + 16
	G = base.I32_extend8_s(j)
P:
	H = base.B2i32(G == 0)
	goto j
p:
	G = (k ^ -1) & 1
	goto P
q:
	c = T
	goto r
s:
	d = l1 + 6
	goto t
u:
	b = V
	goto v
w:
	y = b
	goto x
y:
	f = X
	goto z
A:
	p = l
	goto B
C:
	B = c
	goto D
E:
	g = B
	goto F
G:
	h = y
	goto H
g:
	j = 0
	goto c
I:
	D = l0 + 6
	goto J
K:
	q = b & (b >> 31)
	goto L
M:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	F = Fn26873(m, E, g, r, h, 65536, i, i, e+12)
	a = m.M
	if F == i {
		goto g
	}
	j = int32(uint32(F)>>24) | 1
	goto c
N:
	Z = Fn26892(m, r+q<<1)
	a = m.M
	s = Z
	goto O
k:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto b
l:
	ah = Fn26640(m, t, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto b
o:
	aq = Fn26640(m, u, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn25704(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var W, c, t, u, X, Y, Z, aa, h, v, ab, w, x, k, y, z int32
	var ac, l, A, B, ad, C, ae, D, af, d, n, ag, ah, ai, aj, E int32
	var f, ak, al, g, am, F, o, an, ao, ap, p, aq, ar, as, e, at int32
	var au, av, aw, ax, i, ay, G, az, H, I, q, J, K, aA, r, L int32
	var N, aB, O, aC, P, aD, j, b, Q, aE, aF, aG, aH, aI, aJ, R int32
	var S, aK, aL, T, U, V, aM, s, aN int32
	_, _, _ = ak, ar, aE
	W = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if uint32(l1) < 128 {
		d = l1
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	if t != 0 {
		goto h
	}
	u = 65535
i:
	if uint32(l1) <= uint32(u) {
		goto j
	}
	if uint32(l1) <= 1114111 {
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = af - 1
b:
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	switch ag {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
		E = -1
	}
o:
	f = E
d:
	if f&2147483647 == 0 {
		goto p
	}
	ak = Fn26564(m, l2)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	g = f & 2097151
	if f&2097152 != 0 {
		goto q
	}
	if g == 0 {
		goto e
	}
	ar = Fn26533(m, l2, g)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
e:
	if f&1073741824 != 0 {
		goto r
	}
s:
	return 1
h:
	u = 4095
	goto i
j:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X+int32(uint32(l1)>>5)&134217726))))
	d = Y + l1&63
	goto b
k:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if Z <= l1 {
		goto t
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if t != 0 {
		goto u
	}
	v = 2040
v:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(h+int32(uint32(l1)>>13)&524286+v))))
	w = int32(*(*int16)(unsafe.Add(a, uint32(h+int32(uint32(l1)>>8)&62+ab<<1))))
	x = w & 65535
	k = int32(uint32(l1) >> 4)
	y = k & 31
	if 0 <= w {
		goto w
	}
	l = 1
	A = 2
	B = h + x&32767<<(uint(l)%32) + k&24<<(uint(l)%32) + int32(uint32(y)>>(uint(A)%32))&6
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	C = k & 7 << (uint(l) % 32)
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(B+C)+2)))
	D = ad<<(uint(C+A)%32)&196608 | ae
x:
	d = D + l1&15
	goto b
t:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = aa - 2
	goto b
u:
	v = 128
	goto v
w:
	z = 1
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(h+y<<(uint(z)%32)+x<<(uint(z)%32)))))
	D = ac
	goto x
n:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d+n))))
	E = aj
	goto o
m:
	ai = *(*int32)(unsafe.Add(a, uint32(n+d<<2)))
	f = ai
	goto d
l:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(n+d<<1))))
	f = ah
	goto d
p:
	return 0
a:
	return 0
q:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	F = am + 8
	o = 0
	if g < o {
		p = o
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if an <= g {
		p = o
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+g<<2)))
	p = ap
f:
	Fn26560(m, l2, p)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto e
r:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	at = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(l1) <= 65535 {
		goto y
	}
	if uint32(l1) <= 1114111 {
		goto z
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	j = aD - 1
c:
	b = int32(*(*uint16)(unsafe.Add(a, uint32(at+j<<1))))
	if b == 2 {
		goto A
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
	if uint32(aG) <= uint32(b) {
		goto B
	}
C:
	if uint32((b+1024)&65535) < 1026 {
		s = 0
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(b) < uint32(R) {
		goto D
	}
	S = aJ + (b - R)
E:
	s = aI + S&65534
g:
	Fn25693(m, l0, s, l2)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto s
y:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(au+int32(uint32(l1)>>5)&134217726))))
	j = av + l1&63
	goto c
z:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aw <= l1 {
		goto F
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(e)+22)))
	if ay != 0 {
		goto G
	}
	G = 2040
H:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(i+l1>>14<<1+G))))
	H = int32(*(*int16)(unsafe.Add(a, uint32(i+int32(uint32(l1)>>8)&62+az<<1))))
	I = H & 65535
	q = int32(uint32(l1) >> 4)
	J = q & 31
	if 0 <= H {
		goto I
	}
	r = 1
	L = 2
	N = i + I&32767<<(uint(r)%32) + q&24<<(uint(r)%32) + int32(uint32(J)>>(uint(L)%32))&6
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	O = q & 7 << (uint(r) % 32)
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(N+O)+2)))
	P = aB<<(uint(O+L)%32)&196608 | aC
J:
	j = P + l1&15
	goto c
F:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+12))
	j = ax - 2
	goto c
G:
	G = 128
	goto H
I:
	K = 1
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(i+J<<(uint(K)%32)+I<<(uint(K)%32)))))
	P = aA
	goto J
A:
	Q = l1 * 588
	aE = Fn26530(m, l2, Q-2514944, Q-2514357)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	return 1
K:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(b) < uint32(T) {
		goto L
	}
	U = aL + (b - T)
M:
	V = aK + U&65534
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	s = V + aM&31<<1 + 2
	goto g
B:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+30)))
	if uint32(b) < uint32(aH) {
		goto K
	}
	goto C
D:
	S = b
	goto E
L:
	U = b
	goto M
}
func Fn25958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var s, b, t, k, l, i, u, c, v, d, w, n, x, j, e, f int32
	var o, y, p, z, A, B, C, g, h, q, r, D, E, F int32
	_, _ = B, E
	s = m.G0
	b = s + -64
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < t {
		goto b
	}
	if l2 < 0 {
		goto d
	}
	k = 0
	if base.B2i32(l1 == k)&base.B2i32(l2 != k) != 0 {
		goto d
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	i = base.I32_extend16_s(l)
	if l&17 != 0 {
		c = 0
		goto e
	}
	if i&2 != 0 {
		c = l0 + 10
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = u
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i < 0 {
		goto h
	}
	d = i >> 5
i:
	if d == 0 {
		goto j
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if uint32(l2) < uint32(n) {
		goto k
	}
	x = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307284
	if n == 0 {
		goto c
	}
	if d < 2 {
		goto c
	}
	j = -1
	e = 1
l:
	f = int32(*(*uint16)(unsafe.Add(a, uint32(c+e<<1))))
	if uint32(f) <= 255 {
		goto m
	}
	g = j
	h = f + e - 255
f:
	if h < d {
		j = g
		e = h
		goto l
	}
	if 0 <= g {
		goto n
	}
c:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+4)))
	if q&1 != 0 {
		goto o
	}
	r = q & 30
p:
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(r)
n:
	Fn25956(m, c, d, l1, l3, b, 0, l4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto g
	}
	E = Fn26647(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto g
	}
b:
	m.G0 = b - -64
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto b
h:
	d = v
	goto i
j:
	w = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307284
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto b
a:
	g = j
	h = o
	goto f
m:
	o = e + 1
	y = *(*int32)(unsafe.Add(a, uint32(l1+f<<2)))
	if y != l3 {
		goto a
	}
	p = 2
	if o == p {
		g = f
		h = p
		goto f
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if 31 < uint32(z) {
		goto a
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+4)))
	if uint32(A) < 32 {
		goto a
	}
	B = Fn26653(m, b, l3)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto a
	}
g:
	return
o:
	r = 2
	goto p
}
func Fn25994(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var n, b, o, d, h, c, i, p, j, e, q, r, s, t, u, k int32
	var v, w, l, f, x, y, z, A, B, g, C, D, E, F, G, H int32
	var I int32
	n = m.G0
	b = n - 464
	m.G0 = b
	if l6 == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < o {
		goto b
	}
	if l3 == 0 {
		goto c
	}
	if l2 <= 0 {
		goto c
	}
	if l1 < 0 {
		goto c
	}
	d = 0
	if base.B2i32(l0 == d)&base.B2i32(d < l1) == d {
		goto f
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 1
b:
	m.G0 = b + 464
	return
f:
	if uint32(l1) < 2 {
		goto b
	}
	h = l2 + 31
	c = int32(uint32(h) >> 5)
	i = 0
	if base.B2i32(l5 == i)&base.B2i32(9 <= uint32(l1)) == i {
		goto g
	}
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 14
	l = b + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if 225 <= uint32(l2) {
		goto h
	}
	g = l
i:
	Fn25996(m, l0, 0, l1, l2, l3, l4, g, g+c<<5)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
j:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if D == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn25407(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
d:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if G == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn25407(m, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 7
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 7
	goto d
g:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 7
	j = b + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if 225 <= uint32(l2) {
		goto m
	}
	k = j
n:
	Fn25995(m, l0, l1, l2, l3, l4, k)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto d
m:
	e = Fn25405(m, h&-32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if e == 0 {
		goto l
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if r != 0 {
		goto o
	}
p:
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	k = e
	goto n
a:
	return
o:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn25407(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto p
h:
	f = Fn25405(m, c<<6)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if f == 0 {
		goto k
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if y != 0 {
		goto q
	}
e:
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c << 1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = f
	goto i
q:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn25407(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn26240(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, p, b, i, e, q, r, s, t, u, j, k, v, w, x, c int32
	var l, f, y, z, A, B, n, o, C, D, E, g, h int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(d)+48))
	switch p - 8 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		h = -9
	}
b:
	return h
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	h = 65535
	goto b
c:
	g = 12
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(l) <= uint32(c) {
		g = 8
		goto a
	}
	f = l - c
	if f <= 3 {
		goto g
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c + 4
	n = A<<16 | B<<24
	if uint32(n) <= 1114111 {
		goto h
	}
d:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d)+37)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = 4
	*(*uint8)(unsafe.Add(a, uint32(D)+36)) = uint8(E)
	goto c
e:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(i) <= uint32(b) {
		g = 8
		goto a
	}
	e = i - b
	if e <= 3 {
		goto i
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b + 4
	j = t<<16 | u<<24
	if uint32(j) <= 1114111 {
		goto j
	}
k:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(d)+37)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = 4
	*(*uint8)(unsafe.Add(a, uint32(w)+36)) = uint8(x)
	goto c
i:
	if e != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b + e
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(q)+36)) = uint8(e)
	g = 11
	goto a
l:
	base.MemoryCopy(m, d+37, b, e)
	goto m
j:
	k = s<<8 | r | j
	if k&2095104 != 55296 {
		h = k
		goto b
	}
	goto k
g:
	if f != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c + f
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(y)+36)) = uint8(f)
	g = 11
	goto a
n:
	base.MemoryCopy(m, d+37, c, f)
	goto o
h:
	o = n | z
	if o&2095104 != 55296 {
		h = o
		goto b
	}
	goto d
	goto d
}
func Fn26322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, u, l, e, n, o, g, c, h, b, p, v, w, x, y, q int32
	var z, A, r, i, f, j, s, t, d int32
	k = 0
	u = *(*int32)(unsafe.Add(a, uint32(l3)))
	if k < u {
		d = k
		goto a
	}
	if l2 < 0 {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if 1 < uint32(l) {
		goto b
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+23)))
	if 2 < uint32(e) {
		goto b
	}
	if l2 == 0 {
		goto c
	}
	if l1 == 0 {
		goto b
	}
	if l1&3 == 0 {
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	return 0
a:
	return d
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = 1
	g = n << (uint(o) % 32)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch e - o {
	case 0:
		goto e
	case 1:
		h = c
		goto d
	default:
	}
	h = c << 1
d:
	b = h + (g + 16)
	if l2 < b {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1416784179
	*(*uint16)(unsafe.Add(a, uint32(l1)+8)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l1)+6)) = uint16(n)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*uint16)(unsafe.Add(a, uint32(l1)+12)) = uint16(p)
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+30)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+10)) = uint16(v)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = int32(uint32(w) >> 9)
	*(*uint16)(unsafe.Add(a, uint32(l1)+14)) = uint16(x)
	y = int32(uint32(p)>>8)&3840 | (int32(uint32(c)>>4)&61440 | (e|l<<6)&255)
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(y)
	q = l1 + 16
	if g != 0 {
		goto g
	}
h:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = 1
	i = q + A<<(uint(r)%32)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch e - r {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	s = f << 1
	if s == 0 {
		d = b
		goto a
	}
	base.MemoryCopy(m, i, j, s)
	return b
e:
	h = c << 2
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 15
	return b
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, q, z, g)
	goto h
j:
	if f == 0 {
		d = b
		goto a
	}
	base.MemoryCopy(m, i, j, f)
	d = b
	goto a
i:
	t = f << 2
	if t == 0 {
		d = b
		goto a
	}
	base.MemoryCopy(m, i, j, t)
	return b
}
func Fn26484(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, s, g, t, h, b, i, c, u, J, j, k, v, w, K, l int32
	var x, L, y, z, A, N, d, B, C, n, e, o, p, D, O, P int32
	var E, F, G, q, H, I, f int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = l2 - r
	g = s | s>>31
	t = l3 - r
	if g < t {
		goto c
	}
d:
	return
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = g + 1
	i = g<<2 + l1 + 8
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = l1 + b<<2
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	j = b + 1
	k = i
	v = J
	w = j
f:
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	l = K + v*37
	x = w + 1
	if x < c+b {
		k = k + 4
		v = l
		w = x
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = l << (uint(L) % 32)
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = 1
	N = base.I32_rem_u_s(l, z-A)
	d = N + A
	B = *(*int32)(unsafe.Add(a, uint32(h+d<<2)))
	if B == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = B
	e = d
h:
	if n&(C^-1) != y {
		goto a
	}
	if 0 < c {
		goto i
	}
	if c == 0 {
		f = e
		goto b
	}
a:
	q = base.I32_rem_s(e+d, z)
	H = *(*int32)(unsafe.Add(a, uint32(h+q<<2)))
	if H != 0 {
		n = H
		e = q
		goto h
	}
	I = q
j:
	f = I ^ -1
b:
	if f < 0 {
		goto k
	}
l:
	if b < t {
		b = j
		i = i + 4
		goto e
	}
	goto d
g:
	I = d
	goto j
i:
	o = l1 + n&C<<2 - 4
	p = u
	D = c + 1
m:
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	if O != P {
		goto a
	}
	E = 4
	F = 1
	G = D - F
	if F < G {
		o = o + E
		p = p + E
		D = G
		goto m
	}
	f = e
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(h+(f^-1)<<2))) = int32(int64(j) | int64(y))
	goto l
}
func Fn27679(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var q, v, r, J, j, n, a, o, b, w, k, s, K, t, u, p int32
	var L, N, x, O, l, f, g, y, z, A, c, d, h, B, C, D int32
	var E, F, G, H, i, I int32
	_ = K
	q = 0
	if l0 == q {
		goto e
	}
	v = *(*int32)(unsafe.Add(e, uint32(l0)+8))
	if v == 0 {
		goto f
	}
	I = v
g:
	return I
e:
	return 1
f:
	r = int32(*(*uint16)(unsafe.Add(e, uint32(l0)+4)))
	if r == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(e, uint32(l0)))
	j = 0
	n = 1
	a = q
i:
	o = j + J
	b = int32(*(*uint8)(unsafe.Add(e, uint32(o))))
	if 0 <= base.I32_extend8_s(b) {
		goto j
	}
	k = 1
	s = 0
	K = base.B2i32(b&224 == 192)
	if b&224 == 192 {
		t = s
		u = k
		goto d
	}
	if b&240 == 224 {
		goto k
	}
	if b&248 != 240 {
		goto l
	}
	t = s
	u = 3
d:
	p = u + j
	if uint32(r) <= uint32(p) {
		goto m
	}
	L = int32(*(*int8)(unsafe.Add(e, uint32(o)+1)))
	if -64 <= L {
		goto n
	}
	if b&224 == 192 {
		goto o
	}
	N = int32(*(*int8)(unsafe.Add(e, uint32(o)+2)))
	if -65 < N {
		goto p
	}
	if t != 0 {
		goto q
	}
	x = 0
	O = int32(*(*int8)(unsafe.Add(e, uint32(o)+3)))
	if -64 <= O {
		c = x
		d = a
		h = k
		goto a
	}
	l = p
	f = x
	g = a
b:
	y = l + 1
	if uint32(y) < uint32(r) {
		j = y
		n = f
		a = g
		goto i
	}
	z = f
	A = g
r:
	c = z
	d = A
	h = 0
a:
	switch l1 {
	case 0:
		goto s
	case 1:
		goto t
	case 2, 3:
		goto u
	default:
		i = 4
	case 5:
		goto v
	}
c:
	*(*int32)(unsafe.Add(e, uint32(l0)+8)) = i
	I = i
	goto g
h:
	z = 1
	A = q
	goto r
j:
	if 31 < uint32(b) {
		l = j
		f = n
		g = a
		goto b
	}
	if int32(1)<<(uint(b)%32)&9728 != 0 {
		goto w
	}
	w = 0
x:
	if w != 0 {
		l = j
		f = n
		g = a
		goto b
	}
	l = j
	f = n
	g = 1
	goto b
w:
	w = base.B2i32(uint32(b) <= 13)
	goto x
k:
	t = 1
	u = 2
	goto d
l:
	c = s
	d = a
	h = k
	goto a
m:
	c = 0
	d = a
	h = k
	goto a
n:
	c = 0
	d = a
	h = k
	goto a
o:
	l = p
	f = 0
	g = a
	goto b
p:
	c = 0
	d = a
	h = k
	goto a
q:
	l = p
	f = 0
	g = a
	goto b
v:
	i = 5
	goto c
s:
	E = 1
	if (c^-1|d)&E == 0 {
		i = E
		goto c
	}
	F = 4
	if c&d != 0 {
		goto y
	}
	G = 3
z:
	if h != 0 {
		goto A
	}
	H = G
B:
	i = H
	goto c
t:
	if d != 0 {
		goto C
	}
	C = 1
D:
	if c != 0 {
		goto E
	}
	D = 5
F:
	i = D
	goto c
u:
	if h != 0 {
		goto G
	}
	B = 2
H:
	i = B
	goto c
G:
	B = 5
	goto H
C:
	C = 5
	goto D
E:
	D = C
	goto F
y:
	G = F
	goto z
A:
	H = F
	goto B
}
func Fn27967(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, T, b, U, V, W, X, Y, Z, n, c, o, w, x, i, y int32
	var z, e, A, p, B, d, aa, f, C, ab, ac, ad, ae, D, af, ag int32
	var ah, j, E, k, F, G, ai, aj, ak, q, H, I, r, al, J, K int32
	var am, an, s, t, L, ao, ap, aq, N, ar, O, P, Q, u, R, g int32
	var S, v int32
	var h int64
	_, _ = ag, ap
	l = 0
	T = m.G0
	b = T - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = l2
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l2
	U = Fn27968(m, l, l1, b+200, b+80, b+160)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if U < 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if W < 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	Y = 25709512
	Z = *(*int32)(unsafe.Add(a, _consts[200]))
	if Z != Y {
		goto g
	}
h:
	n = *(*int32)(unsafe.Add(a, _consts[201]))
	if X&-1073741825 == n {
		k = 0
		goto c
	}
	c = l0 + 68
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o != 0 {
		goto i
	}
	w = n
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	x = 1
	if o == 0 {
		k = x
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	y = n | 1073741824
	if i != 0 {
		goto k
	}
	z = y
l:
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if i == 0 {
		k = x
		goto c
	}
	e = i
m:
	if e&1073741824 == 0 {
		goto n
	}
	d = e
o:
	aa = m.G0
	f = aa - 16
	m.G0 = f
	C = -100
p:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if ab != d {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if ac != d {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if ad != d {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if ae != d {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	D = C + 4
	if D != 0 {
		C = D
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if af != d {
		goto a
	}
q:
	ag = Fn27966(m, c, d, 0)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if ah == d {
		goto q
	}
a:
	m.G0 = f + 16
r:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j != 0 {
		goto s
	}
	E = y
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if j != 0 {
		e = j
		goto m
	}
	k = 1
c:
	F = base.B2i32(k == 0)
u:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = G & -33
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if ai == 0 {
		goto v
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ak != 0 {
		K = l
		goto w
	}
	q = l
x:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = H - 1 | H
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	if I&8 != 0 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r
	al = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r + al
	J = 0
z:
	if J != 0 {
		s = -1
		t = q
		goto A
	}
	K = q
w:
	am = Fn27968(m, l0, l1, b+200, b+80, b+160)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	s = am
	t = K
A:
	if t != 0 {
		goto B
	}
	P = s
C:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q | G&32
	if Q&32 != 0 {
		goto D
	}
	u = P
E:
	if F != 0 {
		v = u
		goto d
	}
	R = l0 + 68
F:
	g = *(*int32)(unsafe.Add(a, uint32(R)))
	if g != g {
		goto G
	}
	S = 0
H:
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if g != g {
		goto F
	}
	v = u
d:
	m.G0 = b + 208
	return v
b:
	return 0
e:
	v = -1
	goto d
f:
	F = 1
	goto u
g:
	Fn27768(m)
	a = m.M
	goto h
i:
	w = o
	goto j
k:
	z = i
	goto l
n:
	A = e | 1073741824
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == p {
		goto I
	}
	B = p
J:
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if e != p {
		goto r
	}
	d = A
	goto o
I:
	B = A
	goto J
s:
	E = j
	goto t
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 80
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	q = aj
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = I | 32
	J = -1
	goto z
B:
	L = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ap = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, l0, L, L)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = N
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	if ar != 0 {
		goto K
	}
	O = -1
L:
	P = O
	goto C
K:
	O = s
	goto L
D:
	u = -1
	goto E
G:
	S = g
	goto H
}
