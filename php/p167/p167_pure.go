//go:build !arm64 && !amd64

package p167

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p166"
	"unsafe"
)

func Fn202(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, c, t, u, e, j, v, w, x, f, y, z, A, B, C, D int32
	var E, h, F, k, G, l, b, n, H, o, p, I, J, d, i, g int32
	var K, L, N, O, q, P, r int32
	_, _ = A, D
	s = m.G0
	c = s - 16
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = e - 24
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if v == 0 {
		goto f
	}
	f = Fn11253(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	z = *(*int32)(unsafe.Add(a, uint32(e-20)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	A = Fn11292(m, f, 8808426, 13, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn203(m, j, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn11292(m, f, 8816709, 8, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	h = Fn11536(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if k == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)+16))
	l = k
	b = G
	n = 0
g:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if H&4 != 0 {
		goto h
	}
	o = b + 24
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if I != 12 {
		d = b
		i = o
		g = p
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	d = J
	i = o
	g = p
d:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if K == 0 {
		goto c
	}
	L = Fn11283(m, f, g, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto c
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if O == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = P + 1
c:
	r = l - 1
	if r != 0 {
		l = r
		b = i
		n = g
		goto g
	}
b:
	m.G0 = c + 16
	return
e:
	Fn9523(m)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		goto b
	}
a:
	return
f:
	w = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Fn146(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
h:
	d = b
	i = b + 16
	g = n
	goto d
}
func Fn298(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var r, b, g, s, t, u, e, D, v, w, h, c, E, d, f, i int32
	var j, k, l, n, x, F, y, G, z, o, A, p, H, B, I int32
	var C, J, q int64
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = r
	g = r
d:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch s - 9 {
	case 0, 23, 36, 38:
		goto e
	default:
	}
	if uint32((s&223-65)&255) <= 25 {
		goto f
	}
	w = b
g:
	h = w - g
	c = Fn9493(m, 1, h+1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if h != 0 {
		goto h
	}
i:
	d = 9384168
	f = 8438425
	C = 0
j:
	i = Fn27955(m, c)
	a = m.M
	j = Fn27955(m, f)
	a = m.M
	if c == f {
		goto k
	}
	if uint32(i) < uint32(j) {
		goto l
	}
	k = j
m:
	if k == 0 {
		goto b
	}
	l = c
	n = f
	x = k
n:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[0]))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[0]))))
	if y == z {
		goto o
	}
	p = y - z
c:
	if p == 0 {
		goto p
	}
	q = C
q:
	B = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if B != 0 {
		d = d + 12
		f = B
		C = q
		goto j
	}
	Fn9438(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return q
e:
	t = 1
	u = b + t
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	b = u
	g = g + t
	goto d
f:
	e = b + 1
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	v = e + 1
	if uint32((D&223-65)&255) < 26 {
		e = v
		goto r
	}
	w = v - 1
	goto g
a:
	return 0
h:
	base.MemoryCopy(m, c, b, h)
	goto i
k:
	p = 0
	goto c
b:
	p = i - j
	goto c
l:
	k = i
	goto m
o:
	o = 1
	A = x - o
	if A != 0 {
		l = l + o
		n = n + o
		x = A
		goto n
	}
	goto b
p:
	H = *(*int32)(unsafe.Add(a, uint32(d-4)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	J = int64(*(*int32)(unsafe.Add(a, uint32(d))))
	q = J
	goto q
}
func Fn405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, i, j, d, s, t, b, k, l, n, e, f, c, u, g, v int32
	var o, w, x, p, y, z, A, B, q, r int32
	_ = y
	if l1 != 0 {
		goto c
	}
	r = -1
d:
	return r
c:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if h < 0 {
		goto e
	}
	j = h
f:
	d = Fn12604(m, l0, 0, j)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if d != 0 {
		goto g
	}
	q = -1
h:
	r = q
	goto d
e:
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = i
	j = i
	goto f
a:
	return 0
g:
	t = m.G0
	b = t - 112
	m.G0 = b
	base.MemoryFill(m, b+12, int32(0), int32(100))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if k != 0 {
		goto i
	}
	n = l3
j:
	if l2 != 0 {
		goto k
	}
	e = 32
l:
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if f == 0 {
		goto b
	}
	c = Fn27955(m, f)
	a = m.M
	if uint32(c-61) < 4294967236 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	u = base.I32_div_u_s(int32(60), c&255)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	g = 0
m:
	if c != 0 {
		goto n
	}
o:
	o = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if o < w {
		g = o
		goto m
	}
b:
	if e&1 != 0 {
		goto p
	}
q:
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	if x != 0 {
		goto r
	}
	p = e
s:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	y = Fn12706(m, b+12, l1, n)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.G0 = b + 112
	A = Fn12596(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	q = A
	goto h
i:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	n = l
	goto j
k:
	e = 33
	goto l
n:
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	base.MemoryCopy(m, b+36+v*g, f, c)
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1
	goto q
r:
	p = e | 4
	goto s
}
func Fn452(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, F, q, G, e, H, c, r, k, b, f, I, s, J, l, n int32
	var t, u, v, g, w, h, x, K, L, y, N, z, O, A, P, Q int32
	var R, B, i, d, o, S, C, D, p, T, U, V, E, W, X int32
	j = 0
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F != 2 {
		goto f
	}
	c = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if r == 8 {
		goto g
	}
	y = r
h:
	if y&255 == 6 {
		goto i
	}
	z = Fn9542(m, c, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if z != 0 {
		B = z
		goto d
	}
	A = *(*int32)(unsafe.Add(a, _consts[4]))
	if A == 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(A)+4))
	Fn9525(m, 5, 1, Q+16, 0, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return
f:
	q = 2
	Fn9524(m, q, q)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = 0
	Fn9525(m, 1, e, e, e, e)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		return
	}
a:
	return
b:
	o = Fn516(m, i, d, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if o == 0 {
		goto k
	}
	C = 2
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = C
	D = 0
	p = Fn526(m, l0 - -64, D, 9355702, D, C)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if p != 0 {
		goto l
	}
m:
	if d != 0 {
		goto n
	}
e:
	return
d:
	i = 0
	d = B
	goto b
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	b = *(*int32)(unsafe.Add(a, _consts[4]))
	if b == 0 {
		i = k
		d = j
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if f == b {
		i = k
		d = j
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if I&1 != 0 {
		goto o
	}
	v = f
p:
	g = *(*int32)(unsafe.Add(a, uint32(v)+8))
	w = base.B2i32(g == b)
	if g == b {
		h = w
		goto c
	}
	if g != 0 {
		v = g
		goto p
	}
	h = w
c:
	x = h
q:
	if x != 0 {
		goto r
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	y = L
	goto h
o:
	s = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if s == 0 {
		goto s
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)+288))
	l = J
	n = s - 1
t:
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	u = base.B2i32(t == b)
	if t == b {
		h = u
		goto c
	}
	if n != 0 {
		l = l + 4
		n = n - 1
		goto t
	}
	h = u
	goto c
s:
	x = 0
	goto q
r:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	i = K
	d = j
	goto b
i:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	B = N
	goto d
j:
	Fn9525(m, 9, 1, 0, 34, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
l:
	U = Fn16836(m, o, p)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto u
	}
	E = 2
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	Fn15598(m, p)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto m
u:
	E = 3
	goto v
n:
	Fn17028(m, o)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn562(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, o, p, g, q, h, i, r, s, t, u, e, v, j, k int32
	var w, x, y, l, z, A, n, B, C, f, D, E, F, G, c int32
	var H, I int64
	_ = w
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = -1
	switch l1 {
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
	default:
		c = d
	}
a:
	return c
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if C != 0 {
		c = d
		goto a
	}
	f = 0
	if l2 == f {
		c = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 2
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = D
	H = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = I
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	G = E | F&254
	*(*uint8)(unsafe.Add(a, uint32(l2)+24)) = uint8(G)
	c = f
	goto a
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if A != 0 {
		c = d
		goto a
	}
	n = 0
	if l2 == n {
		c = n
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = B
	return 0
h:
	l = 0
	if l2 == l {
		c = l
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = z
	return 0
f:
	i = 0
	if l2 == i {
		c = i
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if r != s {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if t == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+32))
	e = Fn13478(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	if e == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if uint32(e) < uint32(j) {
		goto i
	}
	k = j
j:
	w = Fn9233(m, l0, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = y
	return 0
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if o != 0 {
		c = d
		goto a
	}
	if l2 == 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	g = Fn27877(m, p, l0+66)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	if g != 0 {
		goto l
	}
	h = -1
m:
	return h
k:
	return 0
c:
	return 0
l:
	h = 0
	goto m
i:
	k = e
	goto j
}
func Fn612(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, x, y, k, l, c, d, n, o, p, q, e, z, r, s int32
	var f, g, t, u, v, w, h, A, b int32
	if l1 == 0 {
		goto c
	}
	switch l0 {
	case 0:
		goto d
	case 1, 8, 13:
		goto e
	default:
		b = -34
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
	case 9:
		goto k
	case 10:
		goto l
	case 11:
		goto m
	case 12:
		goto n
	case 14:
		goto o
	case 15:
		goto p
	}
a:
	return b
m:
	s = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if s != 0 {
		goto q
	}
	h = l1
r:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(A)
	b = h - l1 + 1
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	return 0
b:
	return r + 1
l:
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if l != 0 {
		goto s
	}
	e = l1
t:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(z)
	r = e - l1
	goto b
u:
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	y = Fn27955(m, x)
	a = m.M
	r = y
	goto b
c:
	i = -34
	if 15 < uint32(l0) {
		b = i
		goto a
	}
	if int32(1)<<(uint(l0)%32)&62459 != 0 {
		return 4
	}
	if l0 == 10 {
		goto u
	}
	if l0 != 11 {
		b = i
		goto a
	}
	return 17
p:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1088
	return 0
e:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	return j
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 250
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 2
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10000000
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 2
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 20000000
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10000000
	return 0
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	return 0
s:
	c = k + 1
	d = l1
	n = l
v:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(n)
	o = 1
	p = d + o
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if q != 0 {
		c = c + o
		d = p
		n = q
		goto v
	}
	e = p
	goto t
q:
	f = 9165742
	g = l1
	t = s
w:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(t)
	u = 1
	v = g + u
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if w != 0 {
		f = f + u
		g = v
		t = w
		goto w
	}
	h = v
	goto r
}
func Fn734(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, q, c, r, f, g, s, t, h, d, e, u, i, v, j int32
	var k, l, w, n, x, o, y, z, A, B, C, D, E int32
	p = m.G0
	b = p - 48
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	f = 16
	g = c - f
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 40
	s = Fn9560(m, q, 9041271, b+f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = d - 72
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if u == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+36))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if k == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c-12))) = e
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
	n = d - 68
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	o = Fn19912(m, x, j+16, k, g, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if o != 0 {
		goto e
	}
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(c-8))) = uint8(D)
	Fn11514(m, d-32, b+44)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
c:
	i = 0
	Fn11869(m, i, 8915167, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	A = Fn19928(m, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	Fn692(m, e, o, 8570040, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn748(m *base.Module, l0 int32) {
	a := m.M
	var i, v, w, c, j, k, l, g, n, h, x, d, y, z, o, A int32
	var B, e, p, C, q, D, r, s, f, E, F, G, H, I, b, J int32
	var t, u, K, L, N, O, P, Q int32
	_ = G
	i = 0
	v = m.G0
	m.G0 = v - 32
	w = m.G0
	if w < i {
		goto e
	}
	c = l0 - 8
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j != 0 {
		goto f
	}
g:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	*(*int32)(unsafe.Add(a, uint32(l0-12))) = -1
	s = l0 - 20
	f = *(*int32)(unsafe.Add(a, uint32(s)))
	if f == r {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if E == 1 {
		goto h
	}
	b = f
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t = J - 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	u = b + 16
	if t == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if N&-1008 != 0 {
		goto b
	}
	Fn11207(m, u)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	Fn11595(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
c:
	Q = m.G0
	m.G0 = Q + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	k = l0 - 12
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if 0 < l {
		goto k
	}
	q = j
l:
	Fn9438(m, q)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto g
k:
	g = 0
	n = i
	h = l
m:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	d = *(*int32)(unsafe.Add(a, uint32(x+g)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if y&64 != 0 {
		e = h
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	o = z - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		e = h
		goto d
	}
	Fn9438(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	e = B
d:
	p = n + 1
	if p < e {
		g = g + 4
		n = p
		h = e
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	q = C
	goto l
a:
	return
h:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	G = Fn19907(m, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	b = I
	goto i
j:
	Fn11591(m, u)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn11595(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn797(m *base.Module) {
	a := m.M
	var j, b, k, l, n, h, o, f, p, g, q, r, s, t, e, u int32
	var c, d, v, i, w, x, y, z int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, _consts[8]))
	switch k {
	case 0:
		goto b
	case 1:
		goto c
	default:
	}
d:
	l = Fn761(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[8]))
	if h == 0 {
		goto e
	}
f:
	o = 1
	*(*uint8)(unsafe.Add(a, _consts[9])) = uint8(o)
	f = Fn8997(m, 8666868, 23, 445, h, 112)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	g = Fn9493(m, 1, 136)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = 435
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 436
	Fn9002(m, f, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn8998(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[10]))
	if e == 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if u == 0 {
		goto b
	}
	c = Fn27955(m, e)
	a = m.M
	d = Fn9485(m, c&-8+24)
	a = m.M
	v = m.ExcPending
	if v != 0 {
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
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	x = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn8999(m, b, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn11796(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	*(*int32)(unsafe.Add(a, _consts[8])) = 16384
	goto d
a:
	return
e:
	*(*int32)(unsafe.Add(a, _consts[8])) = 16384
	goto f
g:
	base.MemoryCopy(m, i, e, c)
	goto h
}
func Fn887(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, ab, ac, f, n, h, ad, z, e, o, A, p, q, B, ae, af int32
	var r, C, D, E, F, G, b, c, ag, d, ah, H, ai, aj, I, ak int32
	var al, J, am, an, K, ao, ap, L, aq, ar, N, as, at, O, au, av int32
	var P, Q, R, i, s, t, g, aw, u, v, ax, ay, w, S, T, az int32
	var U, V, W, j, k, X, x, Y, aA, aB, Z, aC, aa, y, aD int32
	if l0 == 0 {
		y = *(*int32)(unsafe.Add(a, _consts[11]))
		aD = *(*int32)(unsafe.Add(a, uint32(y)+12))
		*(*int32)(unsafe.Add(a, uint32(y)+12)) = aD + 1
		return y
	}
	if l0 == -2147483648 {
		goto d
	}
	R = l0 >> 31
	i = l0 ^ R - R
	s = i
	t = -1
e:
	g = t + 1
	aw = base.I32_div_u_s(s, int32(10))
	if 9 < uint32(s) {
		s = aw
		t = g
		goto e
	}
	u = t + 2
	v = Fn889(m, u, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if u == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)+8))
	w = ay + g
	if g&1 != 0 {
		goto f
	}
	S = 10
	T = base.I32_div_u_s(i, S)
	az = i - T*S
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(az)
	U = w
	V = T
	W = g
g:
	if g == 0 {
		goto b
	}
	j = U - 2
	k = V
	X = W
h:
	x = 10
	Y = base.I32_div_u_s(k, x)
	aA = base.I32_rem_u_s(Y, x)
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(aA)
	aB = k - Y*x
	*(*uint8)(unsafe.Add(a, uint32(j+1))) = uint8(aB)
	Z = 2
	aC = base.I32_div_u_s(k, int32(100))
	aa = X - Z
	if aa != 0 {
		j = j - Z
		k = aC
		X = aa
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = int32(uint32(l0) >> 31)
	return v
d:
	l = Fn889(m, 10, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)+8))
	f = 9162239
	n = ac
	h = 9162229
i:
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ad ^ 808464432
	z = 4
	e = h + z
	o = n + z
	if uint32(h+8) <= uint32(f) {
		n = o
		h = e
		goto i
	}
	if uint32(f) <= uint32(e) {
		goto c
	}
	A = (f - e) & 7
	if A == 0 {
		goto j
	}
	p = o
	q = e
	B = A
k:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	af = ae ^ 48
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(af)
	r = 1
	C = q + r
	D = p + r
	E = B - r
	if E != 0 {
		p = D
		q = C
		B = E
		goto k
	}
	F = D
	G = C
l:
	if 4294967288 < uint32(e-f) {
		goto c
	}
	b = F
	c = G
m:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	d = 48
	ah = ag ^ d
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ah)
	H = 1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c+H))))
	aj = ai ^ d
	*(*uint8)(unsafe.Add(a, uint32(b+H))) = uint8(aj)
	I = 2
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c+I))))
	al = ak ^ d
	*(*uint8)(unsafe.Add(a, uint32(b+I))) = uint8(al)
	J = 3
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c+J))))
	an = am ^ d
	*(*uint8)(unsafe.Add(a, uint32(b+J))) = uint8(an)
	K = 4
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c+K))))
	ap = ao ^ d
	*(*uint8)(unsafe.Add(a, uint32(b+K))) = uint8(ap)
	L = 5
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c+L))))
	ar = aq ^ d
	*(*uint8)(unsafe.Add(a, uint32(b+L))) = uint8(ar)
	N = 6
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c+N))))
	at = as ^ d
	*(*uint8)(unsafe.Add(a, uint32(b+N))) = uint8(at)
	O = 7
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c+O))))
	av = au ^ d
	*(*uint8)(unsafe.Add(a, uint32(b+O))) = uint8(av)
	P = 8
	Q = c + P
	if Q != f {
		b = b + P
		c = Q
		goto m
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 1
	return l
a:
	return 0
j:
	F = o
	G = e
	goto l
f:
	U = w + 1
	V = i
	W = u
	goto g
}
func Fn1002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, k, l, n, v, w, Y, Z, aa, x, ab, o, y, z int32
	var A, B, ac, p, C, f, ad, ae, D, af, q, ag, E, r, F, ah int32
	var ai, G, H, c, aj, d, I, ak, J, al, K, L, s, e, t, g int32
	var N, u, O, P, h, i, Q, R, am, an, S, j, ao, ap, T, aq int32
	var U, V int32
	W = m.G0
	b = W - 32
	m.G0 = b
	X = Fn27955(m, l2)
	a = m.M
	if X != l3 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	T = Fn21860(m, ap, l1, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+452)) = T
	if T != 0 {
		goto h
	}
	U = 0
i:
	V = U
j:
	m.G0 = b + 32
	return V
g:
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[12]))
	if l == k {
		p = k
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if v == 1 {
		B = n
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(w)+24)))
	if Y&252 == 204 {
		goto k
	}
	o = n
	y = v
l:
	switch y - 1 {
	case 0:
		B = o
		goto f
	case 1:
		goto m
	default:
		p = k
	}
e:
	C = p
n:
	if l1 != 0 {
		goto o
	}
p:
	q = 0
q:
	if q != 0 {
		goto r
	}
	E = 9068934
	r = *(*int32)(unsafe.Add(a, _consts[13]))
	F = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if F == 0 {
		j = E
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(r)+16))
	G = 0
	H = F
	c = ai
s:
	if ah&4 != 0 {
		goto t
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = aj
	I = c + 24
u:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ak == 0 {
		goto a
	}
	if d == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if al != 4 {
		goto a
	}
	K = 9004983
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	if L == 0 {
		goto v
	}
	s = d + 17
	e = K
	t = 7
	g = L
w:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != N {
		h = e
		i = g
		goto c
	}
	if N == 0 {
		h = e
		i = g
		goto c
	}
	if t == 0 {
		h = e
		i = g
		goto c
	}
	u = 1
	O = e + u
	P = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if P != 0 {
		s = s + u
		e = O
		t = t - u
		g = P
		goto w
	}
	h = O
	i = 0
c:
	Q = h
	R = i
x:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if R-am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(J)))
	if an == l1 {
		goto y
	}
a:
	S = H - 1
	if S != 0 {
		G = d
		H = S
		c = I
		goto s
	}
	j = E
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	Fn11873(m, 8540347, b+16)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto d
	}
	V = -1
	goto j
f:
	ac = *(*int32)(unsafe.Add(a, uint32(B)+8))
	p = ac + 16
	goto e
m:
	z = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if z != 0 {
		goto z
	}
	A = 8675452
A:
	C = A
	goto n
k:
	Z = *(*int32)(unsafe.Add(a, _consts[14]))
	aa = *(*int32)(unsafe.Add(a, uint32(w)+16))
	x = *(*int32)(unsafe.Add(a, uint32(Z+aa<<2)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	o = x
	y = ab
	goto l
z:
	A = z + 16
	goto A
o:
	f = 23797136
B:
	ad = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if ad != l1 {
		goto C
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(f+12))))
	if ae&1 == 0 {
		q = f
		goto q
	}
C:
	D = f + 16
	af = *(*int32)(unsafe.Add(a, uint32(D)))
	if af != 0 {
		f = D
		goto B
	}
	goto p
r:
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	j = ag
	goto b
y:
	j = d + 24
	goto b
t:
	d = G
	I = c + 16
	goto u
v:
	Q = K
	R = 0
	goto x
d:
	return 0
h:
	U = -1
	goto i
}
func Fn1045(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, p, z, c, A, d, b, B, i, e, C, q, D, j, k, r int32
	var s, t, f, u, g, v, E, l, w, x, F, n, G, H, o, I int32
	var J, K, L, N, O, h, P, Q int32
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 1 {
		goto d
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[15]))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 8 {
		goto e
	}
	o = b
f:
	if o == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Fn9525(m, 3, 1, J+16, 0, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return
d:
	p = 1
	Fn9524(m, p, p)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = 0
	Fn9525(m, 1, c, c, c, c)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		return
	}
a:
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return
i:
	L = *(*int32)(unsafe.Add(a, uint32(n)+12))
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(n+L)+16)) = uint8(N)
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	h = *(*int32)(unsafe.Add(a, uint32(O)+24))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if P&64 != 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = Q + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
		l = i
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if e == b {
		l = i
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if C&1 != 0 {
		goto k
	}
	t = e
l:
	f = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = base.B2i32(f == b)
	if f == b {
		g = u
		goto b
	}
	if f != 0 {
		t = f
		goto l
	}
	g = u
b:
	v = g
m:
	if v == 0 {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	l = E
c:
	w = l - 496
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	F = *(*int32)(unsafe.Add(a, uint32(x)+32))
	if F != 4 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if n != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	G = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	return
n:
	H = *(*int32)(unsafe.Add(a, _consts[15]))
	o = H
	goto f
k:
	q = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if q == 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+288))
	j = D
	k = q - 1
p:
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	s = base.B2i32(r == b)
	if r == b {
		g = s
		goto b
	}
	if k != 0 {
		j = j + 4
		k = k - 1
		goto p
	}
	g = s
	goto b
o:
	v = 0
	goto m
g:
	Fn9525(m, 9, 1, 0, 18, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	return
}
func Fn1224(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, u, c, i, v, j, w, f, x, y, k, l, z, n, o, p int32
	var q, A, g, b, d, r, B, C, D, s, E, e, F, t, G, H int32
	var I, J, K int32
	h = 0
	u = m.G0
	c = u - 16
	m.G0 = c
	i = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != i {
		goto d
	}
	f = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 6 {
		goto e
	}
	k = 1
	l = Fn9542(m, f, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if l != 0 {
		g = l
		goto c
	}
	n = 9
	o = f
	p = k
	q = 4
f:
	Fn9525(m, n, p, 0, q, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = b - 16
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if r == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	e = Fn1218(m, d, s, g+16, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if e == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if H == 18 {
		goto i
	}
	Fn1506(m, e, l1, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
d:
	j = 1
	Fn9524(m, j, j)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		n = i
		o = h
		p = h
		q = 0
		goto f
	}
a:
	return
e:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	g = y
	goto c
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	Fn11869(m, 0, 9034556, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
h:
	t = *(*int32)(unsafe.Add(a, uint32(b-12)))
	if t == 0 {
		goto j
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(t)+24)))
	if G == 2 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
		goto b
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 1
	Fn1554(m, s, e, l1, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1244(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, b, C, D, E, j, o, F, G, H, I, p, J, k, e, f int32
	var c, q, r, s, K, t, l, n, u, L, v, g, N, w, d, O int32
	var P, x, y, h, z, Q, A, i, R, S, T int32
	B = m.G0
	b = B - 48
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 36
	D = Fn9560(m, C, 8580226, b+16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D == -1 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(j-16)))
	if o == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+44))
	p = *(*int32)(unsafe.Add(a, uint32(j-12)))
	if p != 0 {
		goto j
	}
	k = 0
k:
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	f = *(*int32)(unsafe.Add(a, uint32(b)+32))
	c = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if k != 0 {
		goto l
	}
	q = c
m:
	if I != 0 {
		goto n
	}
	r = q
o:
	s = Fn12486(m, e, f, r)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if s == 0 {
		goto p
	}
	S = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[S].(func(*base.Module, int32))(m, s)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
c:
	m.G0 = b + 48
	return
b:
	return
i:
	F = *(*int32)(unsafe.Add(a, uint32(j)+16))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	Fn11869(m, 0, 9034556, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	goto c
j:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(p)+24)))
	k = base.B2i32(J == 2)
	goto k
l:
	q = 0
	goto m
n:
	r = c
	goto o
p:
	if k != 0 {
		goto d
	}
	t = 9212347
	if c == t {
		goto r
	}
	if c == 0 {
		goto s
	}
	l = c
	n = t
t:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if u != L {
		goto u
	}
	v = 1
	if u != 0 {
		l = l + v
		n = n + v
		goto t
	}
	g = 1
e:
	if g == 0 {
		goto d
	}
	if e == 0 {
		goto a
	}
	if f != 0 {
		goto v
	}
w:
	w = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if w == 0 {
		goto a
	}
	d = w
x:
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if O != 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if P == 0 {
		goto f
	}
	i = d
g:
	if i == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if R != 0 {
		goto q
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
r:
	g = 1
	goto e
s:
	g = 0
	goto e
u:
	g = 0
	goto e
a:
	i = 0
	goto g
y:
	y = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if y == 0 {
		goto a
	}
	h = y
z:
	z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if z == 0 {
		goto h
	}
	Q = Fn12625(m, f, z)
	a = m.M
	if Q == 0 {
		goto h
	}
	i = h
	goto g
v:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if N != 0 {
		goto y
	}
	goto w
f:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if x != 0 {
		d = x
		goto x
	}
	goto a
h:
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if A != 0 {
		h = A
		goto z
	}
	goto a
	goto a
}
func Fn1261(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, v, R, d, S, e, b, T, n, f, U, w, V, o, p, x int32
	var y, z, g, A, h, B, W, q, i, c, X, Y, Z, j, aa, C int32
	var ab, r, s, D, E, F, k, G, l, H, ac, t, I, ad, ae, u int32
	var J, K, L, af, ag, N, O, P, ah, ai int32
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Q != 2 {
		goto g
	}
	e = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[18]))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if T == 8 {
		goto h
	}
	u = b
i:
	J = 1
	if u != 0 {
		goto j
	}
	K = J
	L = e
k:
	Fn9525(m, 9, K, 0, 18, L)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	return
g:
	v = 2
	Fn9524(m, v, v)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = 0
	Fn9525(m, 1, d, d, d, d)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		return
	}
a:
	return
b:
	Fn1259(m, l0, l1, Y, i)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	return
e:
	Fn9525(m, 3, N, P, 0, O)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	return
j:
	ag = *(*int32)(unsafe.Add(a, uint32(u)+4))
	N = J
	O = e
	P = ag + 16
	goto e
h:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if b == 0 {
		q = n
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if f == b {
		q = n
		goto f
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if U&1 != 0 {
		goto l
	}
	z = f
m:
	g = *(*int32)(unsafe.Add(a, uint32(z)+8))
	A = base.B2i32(g == b)
	if g == b {
		h = A
		goto c
	}
	if g != 0 {
		z = g
		goto m
	}
	h = A
c:
	B = h
n:
	if B == 0 {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	q = W
f:
	i = l0 - -64
	c = *(*int32)(unsafe.Add(a, _consts[19]))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if X == 8 {
		goto p
	}
	t = c
q:
	I = 2
	if t == 0 {
		K = I
		L = i
		goto k
	}
	ad = *(*int32)(unsafe.Add(a, uint32(t)+4))
	N = I
	O = i
	P = ad + 16
	goto e
o:
	ae = *(*int32)(unsafe.Add(a, _consts[18]))
	u = ae
	goto i
l:
	w = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if w == 0 {
		goto r
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)+288))
	o = V
	p = w - 1
s:
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	y = base.B2i32(x == b)
	if x == b {
		h = y
		goto c
	}
	if p != 0 {
		o = o + 4
		p = p - 1
		goto s
	}
	h = y
	goto c
r:
	B = 0
	goto n
p:
	Y = *(*int32)(unsafe.Add(a, uint32(q-8)))
	if c == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	j = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	if j == c {
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aa&1 != 0 {
		goto t
	}
	F = j
u:
	k = *(*int32)(unsafe.Add(a, uint32(F)+8))
	G = base.B2i32(k == c)
	if k == c {
		l = G
		goto d
	}
	if k != 0 {
		F = k
		goto u
	}
	l = G
d:
	H = l
v:
	if H != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, _consts[19]))
	t = ac
	goto q
t:
	C = *(*int32)(unsafe.Add(a, uint32(j)+272))
	if C == 0 {
		goto w
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)+288))
	r = ab
	s = C - 1
x:
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	E = base.B2i32(D == c)
	if D == c {
		l = E
		goto d
	}
	if s != 0 {
		r = r + 4
		s = s - 1
		goto x
	}
	l = E
	goto d
w:
	H = 0
	goto v
}
func Fn1405(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, c, y, l, z, d, A, e, b, B, C, f, D, n, E, i int32
	var j, o, p, q, g, r, h, s, F, k, G, H, I, t, u, J int32
	var K, L, v, w, N, O, P, Q, R int32
	x = m.G0
	c = x - 32
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 1 {
		goto e
	}
	e = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[20]))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 8 {
		goto f
	}
	k = b
g:
	if k == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Fn9525(m, 3, 1, H+16, 0, e)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
a:
	m.G0 = c + 32
	return
e:
	l = 1
	Fn9524(m, l, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	d = 0
	Fn9525(m, 1, d, d, d, d)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		goto a
	}
b:
	return
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t-16)))
	if u == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(v-16)))
	if w == 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	if Q == R {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
f:
	if b == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if f == b {
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if D&1 != 0 {
		goto l
	}
	q = f
m:
	g = *(*int32)(unsafe.Add(a, uint32(q)+8))
	r = base.B2i32(g == b)
	if g == b {
		h = r
		goto d
	}
	if g != 0 {
		q = g
		goto m
	}
	h = r
d:
	s = h
n:
	if s != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[20]))
	k = F
	goto g
l:
	n = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if n == 0 {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)+288))
	i = E
	j = n - 1
p:
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	p = base.B2i32(o == b)
	if o == b {
		h = p
		goto d
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto p
	}
	h = p
	goto d
o:
	s = 0
	goto n
h:
	Fn9525(m, 9, 1, 0, 18, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto a
i:
	J = *(*int32)(unsafe.Add(a, uint32(t)+16))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	Fn11869(m, 0, 9034556, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	goto a
j:
	N = *(*int32)(unsafe.Add(a, uint32(v)+16))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = O
	Fn11869(m, 0, 9034556, c+16)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto a
}
func Fn1653(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, p, q, b, e, r, s, t, u, d, v, w, x, f, y int32
	var z, A, B, g, C, D, E, h, c, F, i, j, G, k, H, I int32
	var J, l, K, L, N, O, P int32
	_ = H
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[12]))
	if p != 0 {
		goto d
	}
	e = 9326827
e:
	r = *(*int32)(unsafe.Add(a, _consts[21]))
	s = *(*int32)(unsafe.Add(a, _consts[22]))
	m.T0[s].(func(*base.Module, int32, int32, int32))(m, r, e, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn1627(m, l0, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
f:
	P = m.G0
	m.G0 = P + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d = Fn1631(m, l0, l1, 1, b+24)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(x)+108))
	y = Fn27955(m, f)
	a = m.M
	z = Fn11250(m, w, f, y)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(B)+104))
	C = Fn27955(m, g)
	a = m.M
	D = Fn1632(m, b, A, l0, d, l1, g, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if d != 0 {
		goto h
	}
i:
	if D != 0 {
		goto j
	}
b:
	goto f
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if b != 0 {
		goto g
	}
	e = 9305619
	goto e
a:
	return
h:
	if l1 != 0 {
		goto k
	}
l:
	Fn9438(m, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto i
k:
	h = l1
	c = d
m:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if uint32((F-7)&255) <= 1 {
		goto n
	}
	Fn11796(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
o:
	l = h - 1
	if l != 0 {
		h = l
		c = c + 16
		goto m
	}
	goto l
n:
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if i == 0 {
		goto p
	}
	k = i
q:
	H = Fn11301(m, k, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto o
p:
	j = Fn11253(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	k = j
	goto q
j:
	L = Fn13185(m, 9355702)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn13167(m, l0, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1657(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, h, b, q, r, s, i, g, t, u, v, f, w, x, y int32
	var z, j, c, A, B, C, D, k, d, E, F, G, l, H, I, e int32
	var J, n int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1123
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch o {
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
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	return 0
b:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = e
	return n
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1124
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	return I
i:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	k = *(*int32)(unsafe.Add(a, uint32(D)+28))
	if k == 0 {
		goto a
	}
	d = k
j:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if E == 1 {
		goto k
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if l != 0 {
		d = l
		goto j
	}
	goto a
h:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	j = z
l:
	c = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if c == 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if A != 1 {
		j = c
		goto l
	}
	B = Fn1660(m, l0, l1, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	if B == 0 {
		goto a
	}
	e = c
	goto b
g:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if f == 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if w != 1 {
		goto a
	}
	x = Fn1660(m, l0, l1, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	if x != 0 {
		e = f
		goto b
	}
	goto a
f:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	t = Fn1660(m, l0, l1, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	if g == 0 {
		goto a
	}
	if t != 0 {
		e = g
		goto b
	}
	goto a
e:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if h == 0 {
		goto a
	}
	b = h
m:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if q == 1 {
		goto n
	}
o:
	i = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if i != 0 {
		b = i
		goto m
	}
	goto a
n:
	r = Fn1660(m, l0, l1, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	if r != 0 {
		e = b
		goto b
	}
	goto o
c:
	return 0
k:
	F = Fn1660(m, l0, l1, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	if F != 0 {
		e = d
		goto b
	}
	goto d
	goto d
}
func Fn1804(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, z, A, B, C, o, D, E, F, G, H, I, J, K, L int32
	var N, O, p, c, P, Q, R, S, q, d, r, T, U, g, h, V int32
	var s, i, t, e, f, W, u, X, Y, v, j, w, k, l, x, n int32
	_, _, _ = G, L, T
	y = m.G0
	b = y - 16
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	A = Fn9560(m, z, 9036605, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A == -1 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch C {
	case 0:
		goto h
	case 1:
		c = 25535872
		goto a
	case 2:
		goto i
	default:
	case 4:
		goto j
	case 5:
		goto k
	}
	Fn9533(m, 1, 8470052, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[23]))
	if S != 0 {
		goto c
	}
	n = 2
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
c:
	m.G0 = b + 16
	return
b:
	return
l:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if r == 0 {
		goto m
	}
	g = r
n:
	h = *(*int32)(unsafe.Add(a, uint32(q)+16))
	V = *(*int32)(unsafe.Add(a, uint32(q)+12))
	s = *(*int32)(unsafe.Add(a, uint32(h+(V|g)<<2)))
	if s == -1 {
		goto o
	}
	i = s + h
	t = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if t == d {
		k = i
		goto f
	}
	e = i
	f = t
p:
	W = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if W != g {
		goto d
	}
	if f == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if u != X {
		goto d
	}
	Y = Fn27942(m, f+16, d+16, u)
	a = m.M
	if Y == 0 {
		k = e
		goto f
	}
d:
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if v == -1 {
		goto q
	}
	j = v + h
	w = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if w != d {
		e = j
		f = w
		goto p
	}
	k = j
f:
	l = k
g:
	if l != 0 {
		goto r
	}
	x = 2
s:
	n = x
	goto e
a:
	P = *(*int32)(unsafe.Add(a, _consts[23]))
	if P != 0 {
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if Q == 7 {
		goto l
	}
	n = 2
	goto e
j:
	I = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if I == 1 {
		goto t
	}
u:
	O = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if O != 0 {
		goto v
	}
	p = 25633704
w:
	c = p
	goto a
k:
	o = 25535920
	D = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if D != 1 {
		c = o
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[26]))
	F = *(*int32)(unsafe.Add(a, uint32(E)+292))
	G = Fn9854(m, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	c = o
	goto a
i:
	c = 25535888
	goto a
h:
	c = 25535856
	goto a
t:
	J = *(*int32)(unsafe.Add(a, _consts[26]))
	K = *(*int32)(unsafe.Add(a, uint32(J)+296))
	L = Fn9854(m, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	goto u
v:
	p = 25535904
	goto w
m:
	T = Fn11765(m, d)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g = U
	goto n
o:
	l = 0
	goto g
q:
	l = 0
	goto g
r:
	x = 3
	goto s
}
func Fn1853(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, s, b, t, f, u, c, v, w, g, x, y, d, z, A, h int32
	var B, C, i, j, k, l, n, o, D, p, E, q, F, r, G, H int32
	var I, J, K int32
	_ = I
	e = 0
	s = m.G0
	b = s - 16
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != 2 {
		goto d
	}
	c = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 4 {
		goto e
	}
	g = 1
	x = Fn9548(m, c, b+12, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		i = c
		j = g
		goto f
	}
g:
	d = l0 - -64
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if z == 4 {
		goto h
	}
	h = 2
	B = Fn9548(m, d, b+8, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto c
	}
	i = d
	j = h
f:
	k = i
	l = j
	n = 9
i:
	o = 0
	Fn9525(m, n, l, o, o, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(p-2147483647) <= 2147483649 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(q-2147483647) <= 2147483649 {
		goto k
	}
	r = Fn2107(m, p, q)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if r == 0 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, _consts[27]))
	I = Fn9569(m, l1, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(K-8))) = r
	goto b
d:
	f = 2
	Fn9524(m, f, f)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		k = e
		l = e
		n = 1
		goto i
	}
a:
	return
e:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	goto g
h:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	goto c
j:
	Fn9533(m, 1, 9211844, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
k:
	Fn9533(m, 2, 9211844, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn1872(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, s, b, t, f, u, c, v, w, g, x, y, d, z, A, h int32
	var B, C, i, j, k, l, n, o, D, p, E, q, F, r, G, H int32
	var I, J, K int32
	_ = I
	e = 0
	s = m.G0
	b = s - 16
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != 2 {
		goto d
	}
	c = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 4 {
		goto e
	}
	g = 1
	x = Fn9548(m, c, b+12, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		i = c
		j = g
		goto f
	}
g:
	d = l0 - -64
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if z == 4 {
		goto h
	}
	h = 2
	B = Fn9548(m, d, b+8, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto c
	}
	i = d
	j = h
f:
	k = i
	l = j
	n = 9
i:
	o = 0
	Fn9525(m, n, l, o, o, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(p-2147483647) <= 2147483649 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(q-2147483647) <= 2147483649 {
		goto k
	}
	r = Fn2106(m, p, q)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if r == 0 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, _consts[27]))
	I = Fn9569(m, l1, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(K-8))) = r
	goto b
d:
	f = 2
	Fn9524(m, f, f)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		k = e
		l = e
		n = 1
		goto i
	}
a:
	return
e:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	goto g
h:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	goto c
j:
	Fn9533(m, 1, 9211844, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
k:
	Fn9533(m, 2, 9211844, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2008(m *base.Module, l0 float64, l1 float64) float64 {
	if base.F64_lt(l0, float64(-2)) != 0 {
		return float64(0)
	}
	if base.F64_lt(l0, float64(-1)) != 0 {
		return base.F64_mul(base.F64_add(base.F64_mul(l0, base.F64_add(base.F64_mul(l0, base.F64_add(l0, float64(5))), float64(8))), float64(4)), float64(0.5))
	}
	if base.F64_lt(l0, float64(0)) != 0 {
		return base.F64_mul(base.F64_add(base.F64_mul(base.F64_mul(l0, l0), base.F64_add(base.F64_mul(l0, float64(-3)), float64(-5))), float64(2)), float64(0.5))
	}
	if base.F64_lt(l0, float64(1)) != 0 {
		return base.F64_mul(base.F64_add(base.F64_mul(base.F64_mul(l0, l0), base.F64_add(base.F64_mul(l0, float64(3)), float64(-5))), float64(2)), float64(0.5))
	}
	if base.F64_lt(l0, float64(2)) == 0 {
		return float64(0)
	}
	return base.F64_mul(base.F64_add(base.F64_mul(l0, base.F64_add(base.F64_mul(l0, base.F64_sub(float64(5), l0)), float64(-8))), float64(4)), float64(0.5))
}
func Fn2064(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, t, d, e, j, k, b, u, l, f, c, v, w, n, x, o int32
	var y, p, z, A, q, B, C, D, E, F, G, g, H, h, i, r int32
	var I, J int32
	s = m.G0
	m.G0 = s - 32
	t = m.G0
	if t < 0 {
		goto d
	}
	if 0 < l1 {
		goto e
	}
f:
	J = m.G0
	m.G0 = J + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e < l1 {
		goto g
	}
	i = l1
	r = e
h:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r - i
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = I + i
	goto f
g:
	j = l1
	k = e
i:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	u = *(*int32)(unsafe.Add(a, uint32(b)+32))
	l = 0
	base.MemoryFill(m, u, l, int32(4096))
	f = j - k
	c = l
j:
	if 4095 < c {
		g = c
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+32))
	w = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = Fn2053(m, v+c, 4096-c, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	o = 1
	if uint32(o) < uint32(n+o) {
		c = n + c
		goto j
	}
	if 0 < c {
		g = c
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if y != 0 {
		goto k
	}
c:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = 120
	B = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.T0[B].(func(*base.Module, int32, int32))(m, l0, -1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+32))
	E = 255
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(E)
	F = *(*int32)(unsafe.Add(a, uint32(b)+32))
	G = 217
	*(*uint8)(unsafe.Add(a, uint32(F)+1)) = uint8(G)
	g = 2
b:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if h < f {
		j = f
		k = h
		goto i
	}
	i = f
	r = h
	goto h
a:
	return
k:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = 42
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	m.T0[z].(func(*base.Module, int32))(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2278(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, c int64
	var e, g, h, l, i, j, k, n, f int32
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	if l1 == 0 {
		goto a
	}
	e = Fn11250(m, l1, 8933146, 4)
	a = m.M
	if e == 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if g == 10 {
		goto b
	}
	i = e
	j = g
c:
	if j&255 == 4 {
		goto d
	}
	k = 0
	Fn8924(m, k, 8192, 9211569, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
a:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -8796714834081922008
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1640531535
	return
d:
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f - 2048144777
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f + 606290984
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 1640531535
	return
b:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	i = h + 8
	j = l
	goto c
e:
	return
}
func Fn2491(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, o, b, p, q, r, s, g, t, u, v, c, h, w, d, i int32
	var x, j, y, z, A, B, C, D, e, k, E, F, G, H, I, l int32
	var n, J, K int32
	_, _ = C, J
	f = 0
	o = m.G0
	b = o - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	Fn2371(m, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	s = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 76
	if r == 8 {
		goto c
	}
	g = 0
d:
	t = Fn9561(m, q, g, 9067766, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(v)))
	h = c - 32
	Fn2371(m, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c-24)))
	if d == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 24307284
	j = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(j)
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+88))
	A = m.T0[z].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn26653(m, b+12, A+4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = c - 28
	k = Fn2391(m, b+12, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, _consts[29])) = F
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < G {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	I = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if I&64 != 0 {
		goto g
	}
	l = 262
h:
	n = l
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	J = Fn26647(m, b+12)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
a:
	return
c:
	g = l0 + 16
	goto d
e:
	i = 0
	Fn11869(m, i, 8597651, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
f:
	Fn2379(m, h, 9164083)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = j
	goto i
g:
	l = 6
	goto h
}
func Fn2615(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, k, b, l, n, o, p, g, q, r, s, t, h, u, v, c int32
	var i, w, d, j, x, y, e, z, A, B, C, D, E, F int32
	var G float64
	f = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn2371(m, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 44
	if o == 8 {
		goto c
	}
	g = 0
d:
	q = Fn9561(m, n, g, 8714889, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if 24 <= uint32(s) {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c = *(*int32)(unsafe.Add(a, uint32(v)))
	i = c - 16
	Fn2371(m, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c-8)))
	if d == 0 {
		goto f
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+32))
	y = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e = c - 12
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+44))
	B = m.T0[A].(func(*base.Module, int32, float64, int32, int32) int32)(m, d, G, y, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, _consts[29])) = D
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < E {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
b:
	m.G0 = b + 48
	return
a:
	return
c:
	g = l0 + 16
	goto d
e:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if t == 8 {
		goto h
	}
	h = 3
i:
	Fn9533(m, h, 8888814, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
h:
	h = 2
	goto i
f:
	j = 0
	Fn11869(m, j, 8621991, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
g:
	Fn2379(m, i, 8923226)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2634(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, n, b, o, p, q, r, s, g, h, t, u, v, d, i, w int32
	var c, j, x, y, z, A, B, C, k, e, D, E, F, G, H, I int32
	var J, l int32
	var K float64
	f = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	Fn2371(m, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	s = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	g = 16
	*(*int32)(unsafe.Add(a, uint32(b))) = b + g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 23
	if r == 8 {
		goto c
	}
	h = 0
d:
	t = Fn9561(m, q, h, 9288565, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = *(*int32)(unsafe.Add(a, uint32(v)))
	i = d - 16
	Fn2371(m, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if c == 0 {
		goto e
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
	if y == 1 {
		goto f
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+24))
	e = d - 12
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+104))
	F = m.T0[E].(func(*base.Module, int32, float64, int32) int32)(m, c, K, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, _consts[29])) = H
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < I {
		goto g
	}
	if F != 0 {
		goto h
	}
	l = 2
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
b:
	m.G0 = b + 32
	return
a:
	return
c:
	h = l0 + g
	goto d
e:
	j = 0
	Fn11869(m, j, 8621991, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
f:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+108))
	B = m.T0[A].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto j
	}
	k = 2
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	goto b
j:
	k = 3
	goto k
g:
	Fn2379(m, i, 8879369)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	l = 3
	goto i
}
func Fn2817(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, t, b, j, k, u, d, l, v, n, w, x, y, o, p, q int32
	var r, s, z, f, g, h, i, A, e, B, C, D, E, F int32
	_ = E
	c = 0
	t = m.G0
	b = t - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(j-3) <= 4294967293 {
		goto e
	}
	d = l0 + 48
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if l != 6 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
c:
	o = 1
	if j == o {
		e = o
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if p == 3 {
		e = 1
		goto a
	}
	q = 2
	if p == q {
		goto g
	}
	r = l0 - -64
	s = Fn9545(m, r, 2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if s != 2 {
		goto h
	}
	f = 9
	g = r
	h = q
	i = 2
d:
	Fn9525(m, f, i, 0, h, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
i:
	m.G0 = b + 16
	return
a:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	E = Fn2815(m, B, C, D, l1, e, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto i
h:
	e = base.B2i32(s != 0)
	goto a
g:
	e = 0
	goto a
e:
	k = 1
	Fn9524(m, k, 2)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		f = k
		g = c
		h = c
		i = c
		goto d
	}
b:
	return
f:
	if l == 4 {
		goto j
	}
	n = 1
	w = Fn9555(m, d, b+12, b+8, n)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w != 0 {
		goto c
	}
	f = 9
	g = d
	h = 28
	i = n
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	goto c
}
func Fn3054(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, B, b, C, D, g, e, h, E, l, F, n, G, H, o, I int32
	var J, i, d, K, L, N, p, O, P, q, r, f, s, t, Q, R int32
	var u, v, j, S, k, w, T, U, x, V, W, X, Y, Z, y, aa int32
	var ab, z, ac, A int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b = Fn3028(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if e != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	l = g
e:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 6
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	n = b + 8
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	o = Fn3111(m, l1, n, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if o == 0 {
		goto f
	}
	A = o
g:
	return A
a:
	return 0
c:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	return 1
d:
	h = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if h != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = b
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = E
	goto e
h:
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = b
	goto i
f:
	J = 20854880
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i+d-1))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[31]))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[31]))))
	O = *(*int32)(unsafe.Add(a, _consts[32]))
	P = base.I32_rem_u_s(L*(p*p)+d, O)
	q = P << 4
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[33])))
	if r == 0 {
		goto b
	}
	f = q + 20854896
	s = r
j:
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if d == t {
		goto k
	}
	if uint32(d) < uint32(t) {
		goto b
	}
l:
	R = *(*int32)(unsafe.Add(a, uint32(f)+12))
	u = R << 4
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[34])))
	if v != 0 {
		f = J + u
		s = v
		goto j
	}
b:
	j = 0
m:
	if j != 0 {
		goto n
	}
	k = 0
o:
	if k == 0 {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)+8))
	switch x - 5 {
	case 0, 1, 8, 9, 10, 11, 13, 14, 15, 19, 23, 24, 30, 31, 32, 33, 34, 35, 36:
		goto q
	default:
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	Fn3067(m, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	A = z
	goto g
k:
	Q = Fn3001(m, s, i, d)
	a = m.M
	if Q == 0 {
		goto l
	}
	j = f
	goto m
n:
	S = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = S
	goto o
p:
	w = 12
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = w
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(T)+51)) = uint8(U)
	return w
q:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	X = Fn3008(m, V, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		y = 12
		*(*int32)(unsafe.Add(a, uint32(l0)+164)) = y
		aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		ab = 1
		*(*uint8)(unsafe.Add(a, uint32(aa)+51)) = uint8(ab)
		return y
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	return 1
}
func Fn3060(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, n, o, p, q, d, g, c, r, s, e, h, t, u, v, w int32
	var x, y, z, i, A, B, f, C, D, E, j, k, F, G, l int32
	var H, I int64
	b = Fn3066(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	switch q - 1 {
	case 0:
		goto d
	default:
	case 11:
		goto e
	}
f:
	k = 12
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = k
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(F)+51)) = uint8(G)
	l = k
g:
	return l
a:
	return 0
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+52))
	return p
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if y != 42 {
		goto f
	}
	Fn3067(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	i = 2
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	f = Fn2981(m, B, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	if f == 0 {
		l = i
		goto g
	}
	D = 42
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(D)
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(E)+1)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 1
	return j
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = *(*int32)(unsafe.Add(a, uint32(g)+24))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if r == 0 {
		e = c&511 + 1 | c&-512
		goto b
	}
	if uint32(c) < 512 {
		e = 1
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if s != 1 {
		goto h
	}
	e = c&-512 | 1
b:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = e
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 2
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = H
	h = l1 + 8
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	v = Fn3111(m, b, h, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn3067(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return v
}
func Fn3436(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, f, e, o, g, p, q, h, r, i, j, s, t, k, u int32
	var v, b, w, x, y, z, A, B, C, D, E, F, d, G int32
	var c int64
	l = m.G0
	m.G0 = l - 32
	n = m.G0
	if n < 0 {
		goto d
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if f != 0 {
		goto e
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if z != 1 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	Fn3114(m, A, C, 16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = l2
b:
	G = m.G0
	m.G0 = G + 32
	return d
d:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, E, l1, 47)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2547
	d = l1
	goto b
e:
	if f != 62 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	o = *(*int32)(unsafe.Add(a, uint32(e)+44))
	g = o | 2
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2511
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if p&16 != 0 {
		goto f
	}
	Fn3365(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	r = *(*int32)(unsafe.Add(a, uint32(h)+44))
	i = h
	j = r
g:
	if j&1 != 0 {
		goto h
	}
	k = i
i:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, l0, k, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b
	if b == 0 {
		goto j
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	y = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = y
	d = l1 + 1
	goto b
f:
	i = e
	j = g
	goto g
a:
	return 0
h:
	Fn3366(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	k = t
	goto i
j:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if x == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		d = l2
		goto b
	}
	d = l2
	goto b
}
func Fn3491(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, K, b, g, k, l, h, t, u, n, L, o, v, N, w, x int32
	var y, p, i, z, A, q, O, r, B, P, C, D, E, s, c, Q int32
	var F, j, G, H, R, I, S, J, T, e int32
	var d int64
	f = 0
	K = m.G0
	b = K - 48
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if k == f {
		e = f
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	h = k - 1
	t = *(*int32)(unsafe.Add(a, uint32(l+h<<2)))
	if t == 25538056 {
		e = f
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if n == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	o = L + n<<2 - 4
	v = 1 - n
e:
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	if t != N {
		goto f
	}
	y = 1
g:
	if y != 0 {
		e = f
		goto a
	}
	if h == 0 {
		c = h
		goto b
	}
	p = k<<2 + l - 8
	i = h
h:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == 25538056 {
		c = i
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if q == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	r = O + q<<2 - 4
	B = 1 - q
i:
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	if z != P {
		goto j
	}
	E = 1
k:
	if E != 0 {
		c = i
		goto b
	}
	s = i - 1
	if s != 0 {
		p = p - 4
		i = s
		goto h
	}
	c = s
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	Q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(c) < uint32(Q) {
		goto l
	}
m:
	e = 0
a:
	m.G0 = b + 48
	return e
c:
	y = 0
	goto g
f:
	w = 1
	x = v + w
	if x != w {
		o = o - 4
		v = x
		goto e
	}
	goto c
d:
	E = 0
	goto k
j:
	C = 1
	D = B + C
	if D != C {
		r = r - 4
		B = D
		goto i
	}
	goto d
l:
	F = 2
	j = l + c<<(uint(F)%32)
	G = c
n:
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	R = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = R
	I = Fn3470(m, l0, b, 2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto o
	}
	if I == 0 {
		e = F
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	J = G + 1
	T = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(J) < uint32(T) {
		j = j + 4
		G = J
		goto n
	}
	goto m
o:
	return 0
}
func Fn3933(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, y, b, j, k, z, c, l, n, A, d, o, p, B, e, q int32
	var r, C, f, s, t, D, g, u, v, E, i, w, F, x int32
	h = int32(uint32(l0) >> 28)
	if h != 0 {
		y = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[35]))))
		*(*int32)(unsafe.Add(a, uint32(l1))) = y
		b = l1 + 4
	} else {
		b = l1
	}
	j = int32(uint32(l0)>>24) & 15
	k = j | h
	if k != 0 {
		z = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[35]))))
		*(*int32)(unsafe.Add(a, uint32(b))) = z
		c = b + 4
	} else {
		c = b
	}
	l = int32(uint32(l0)>>20) & 15
	n = l | k
	if n != 0 {
		A = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[35]))))
		*(*int32)(unsafe.Add(a, uint32(c))) = A
		d = c + 4
	} else {
		d = c
	}
	o = int32(uint32(l0)>>16) & 15
	p = o | n
	if p != 0 {
		B = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[35]))))
		*(*int32)(unsafe.Add(a, uint32(d))) = B
		e = d + 4
	} else {
		e = d
	}
	q = int32(uint32(l0)>>12) & 15
	r = q | p
	if r != 0 {
		C = int32(*(*int8)(unsafe.Add(a, uint32(q)+uint32(_consts[35]))))
		*(*int32)(unsafe.Add(a, uint32(e))) = C
		f = e + 4
	} else {
		f = e
	}
	s = int32(uint32(l0)>>8) & 15
	t = s | r
	if t != 0 {
		D = int32(*(*int8)(unsafe.Add(a, uint32(s)+uint32(_consts[35]))))
		*(*int32)(unsafe.Add(a, uint32(f))) = D
		g = f + 4
	} else {
		g = f
	}
	u = int32(uint32(l0)>>4) & 15
	v = u | t
	if v != 0 {
		E = int32(*(*int8)(unsafe.Add(a, uint32(u)+uint32(_consts[35]))))
		*(*int32)(unsafe.Add(a, uint32(g))) = E
		i = g + 4
	} else {
		i = g
	}
	w = l0 & 15
	if w|v != 0 {
		F = int32(*(*int8)(unsafe.Add(a, uint32(w)+uint32(_consts[35]))))
		x = F
	} else {
		x = 48
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = x
	return i + 4
}
func Fn3949(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, l, n, o, g, p, q, r, d, e, s, t, u, h, v int32
	var w, x, f, y, z, A, B, C, i, D, j, E, F, k, G, H int32
	var I int32
	c = m.G0
	b = c + -64
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	o = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + -4
	if n == 8 {
		goto c
	}
	g = 0
d:
	p = Fn9561(m, l, g, 9067766, c+-16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	e = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if e == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if y == 0 {
		goto g
	}
	Fn3948(m, f, 0, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	j = 8
	E = *(*int32)(unsafe.Add(a, uint32(D-j)))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	k = F - j
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn9438(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	Fn9438(m, f)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b - -64
	return
c:
	g = l0 + 16
	goto d
a:
	return
e:
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	Fn11869(m, 0, 8914978, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
f:
	v = *(*int32)(unsafe.Add(a, uint32(d)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	Fn11869(m, 0, 8893983, c+-48)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
g:
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	Fn11869(m, 0, 8893983, c+-32)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4011(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, c, b, l, n, o, g, p, q, r, d, e, s, t, u, v int32
	var w, x, y, z, h, A, B, C, D, E, F, i, G, j, H, k int32
	f = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	o = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c + -4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c + -12
	if n == 8 {
		goto c
	}
	g = f
d:
	p = Fn9561(m, l, g, 8719011, c+-32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	e = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if e == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(v) <= 1 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	h = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(b)+52))
	B = *(*int32)(unsafe.Add(a, uint32(h)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+120))
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, h, A, c+-8)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	H = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if H != 0 {
		goto h
	}
	k = base.B2i32(j != 0)
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
b:
	m.G0 = b - -64
	return
c:
	g = l0 + 16
	goto d
a:
	return
e:
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	Fn11869(m, 0, 8914978, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
f:
	w = *(*int32)(unsafe.Add(a, uint32(d)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	Fn11869(m, 0, 8893983, c+-48)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
g:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if F == 8 {
		goto j
	}
	i = 2
k:
	Fn9533(m, i, 9107316, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
j:
	i = 1
	goto k
h:
	k = j
	goto i
}
func Fn4013(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, o, g, p, q, r, e, f, s, t, u, v, w int32
	var x, y, z, h, A, B, i, C, c, d, D, j, E int32
	k = m.G0
	b = k - 48
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	o = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	if n == 8 {
		goto c
	}
	g = 0
d:
	p = Fn9561(m, l, g, 9067766, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e = *(*int32)(unsafe.Add(a, uint32(r)))
	f = *(*int32)(unsafe.Add(a, uint32(e-8)))
	if f == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if v == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	h = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(h)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+112))
	i = m.T0[B].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = Fn27955(m, i)
	a = m.M
	d = Fn9485(m, c&-8+24)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	j = d + 16
	if c != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(c+j))) = uint8(E)
b:
	m.G0 = b + 48
	return
c:
	g = l0 + 16
	goto d
a:
	return
e:
	s = *(*int32)(unsafe.Add(a, uint32(e)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	Fn11869(m, 0, 8914978, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
f:
	w = *(*int32)(unsafe.Add(a, uint32(e)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	Fn11869(m, 0, 8893983, b+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
g:
	base.MemoryCopy(m, j, i, c)
	goto h
}
func Fn4090(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, x, b, g, y, o, p, z, e, A, B, C, D, q, h, r int32
	var s, i, j, f, E, F, G, H, t, I, J, K, L, N, O, P int32
	var Q, R, u, k, v, l, w, n, c int32
	_ = N
	d = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != 0 {
		goto d
	}
e:
	o = -1
	if l2 != 0 {
		c = o
		goto b
	}
	p = 0
	Fn11869(m, p, 8479398, p)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = o
b:
	m.G0 = b + 32
	return c
f:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	if e == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if A == 0 {
		goto c
	}
	B = Fn11253(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(D)))
	if q == 0 {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(q)+80))
	if h == 0 {
		c = d
		goto b
	}
	r = b + 28
	if r != 0 {
		goto g
	}
	s = h + 548
h:
	i = *(*int32)(unsafe.Add(a, uint32(h+524)))
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	if i != 0 {
		goto i
	}
	j = 0
j:
	if j == 0 {
		c = d
		goto b
	}
	f = j
k:
	E = Fn11253(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn9572(m, b+8, 8633510, 5, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = 8
	Fn9577(m, b+t, 8788324, t, f+4)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn9577(m, b+8, 8592375, 5, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = Fn11300(m, L, b+8)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+80))
	u = b + 28
	if u != 0 {
		goto l
	}
	k = R + 548
m:
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	if v == 0 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto o
	}
	w = 0
p:
	n = w
q:
	if n != 0 {
		f = n
		goto k
	}
	c = d
	goto b
d:
	y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if y != 0 {
		goto f
	}
	goto e
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23159960
	c = d
	goto b
g:
	s = r
	goto h
i:
	j = i + 8
	goto j
l:
	k = u
	goto m
n:
	n = 0
	goto q
o:
	w = l + 8
	goto p
}
func Fn4170(m *base.Module, l0 int32) {
	a := m.M
	var r, i, j, g, h, s, t, k, u, l, v, n, c, b, w, o int32
	var d, x, y, e, z, A, B, f, C, D, p, q int32
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if r&1 == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	g = i + j*28
	if j != 0 {
		goto b
	}
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	l = Fn9485(m, u<<4)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+280)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(g) <= uint32(n) {
		goto a
	}
	c = n
	b = l
e:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c+24))))
	if w == 145 {
		goto f
	}
	p = b
g:
	q = c + 28
	if uint32(q) < uint32(g) {
		c = q
		b = p
		goto e
	}
a:
	return
b:
	h = i
h:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(h+24))))
	if s == 145 {
		goto i
	}
j:
	k = h + 28
	if uint32(k) < uint32(g) {
		h = k
		goto h
	}
	goto c
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	*(*int32)(unsafe.Add(a, uint32(l0)+272)) = t + 1
	goto j
d:
	return
f:
	o = *(*int32)(unsafe.Add(a, uint32(c+4)))
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if x&64 == 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	e = *(*int32)(unsafe.Add(a, uint32(o)+16))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if z&64 == 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	B = *(*int32)(unsafe.Add(a, uint32(c+8)))
	f = *(*int32)(unsafe.Add(a, uint32(B)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if C&64 == 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	p = b + 16
	goto g
k:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = y + 1
	goto l
m:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 1
	goto n
o:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = D + 1
	goto p
}
func Fn4361(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, q, r, s, t, u, v, c, i, w, x, d, j, y, z, A int32
	var B, C, D, k, e, l, n, E, F, f, o, G, H, I, J, K int32
	var L, p, b, N, O, h int32
	g = 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+17)))
	if int32(uint32(r)>>(uint(l1)%32))&g != 0 {
		h = g
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if t == 0 {
		h = g
		goto c
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	v = u | 16
	*(*uint16)(unsafe.Add(a, uint32(l0)+14)) = uint16(v)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if i == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = x
	j = i
h:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if y == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+20))
	C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, z, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto e
	}
	if C != 0 {
		goto d
	}
	b = 0
a:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	O = N & 65519
	*(*uint16)(unsafe.Add(a, uint32(l0)+14)) = uint16(O)
	h = b
c:
	return h
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto i
	}
	l = 1
	n = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if n == 0 {
		b = l
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	f = F
	o = n
j:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if G == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+20))
	K = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, l0, H, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto e
	}
	if K != 0 {
		goto f
	}
	b = 0
	goto a
d:
	k = j - 1
	if k != 0 {
		d = d + (w<<1&8 ^ 24)
		j = k
		goto h
	}
	goto b
e:
	return 0
i:
	b = 1
	goto a
g:
	b = l
	goto a
f:
	p = o - 1
	if p != 0 {
		f = f + (E<<1&8 ^ 24)
		o = p
		goto j
	}
	goto g
	goto g
}
func Fn4784(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, e, p, q, c, d, r, f, s, t, u, v, w int32
	var g, x, y, h, z, A, i, B, C, j, D, E, F, G, H, k int32
	var I, J, K, L, N int32
	_, _, _, _ = s, x, G, J
	l = m.G0
	b = l - 16
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(e)+20))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	c = e - q
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto e
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(d)+228)))
	v = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if v != 1 {
		goto c
	}
	if u&128 != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[38]))
	g = 0
	x = Fn10001(m, w, g, 8401616, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
d:
	Fn9523(m)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto b
	}
a:
	return
e:
	r = *(*int32)(unsafe.Add(a, _consts[38]))
	f = 0
	s = Fn10001(m, r, f, 8490495, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
c:
	h = d + 200
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if z != 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)+16))
	i = base.B2i32(A != 0)
g:
	if i == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn4812(m, B+200)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(j)+228)))
	E = D | 2
	*(*uint16)(unsafe.Add(a, uint32(j)+228)) = uint16(E)
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = Fn4818(m, F, b+12)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if k != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
f:
	i = 1
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	I = *(*int32)(unsafe.Add(a, _consts[40]))
	J = Fn10001(m, I, 0, 8580213, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9438(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5433(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, d, i, j, k, l, n int32
	_ = l
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	g = Fn9560(m, f, 9051863, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g == -1 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if j&64 != 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
a:
	m.G0 = b + 16
	return
b:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = d
	*(*int32)(unsafe.Add(a, uint32(b+4))) = c + 16
	l = Fn9980(m, l3, 8590105, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
d:
	i = *(*int32)(unsafe.Add(a, uint32(l2)+96))
	if i != 0 {
		goto g
	}
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
}
func Fn5447(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, k, l, n, o, p, b, q, r, s, t, g, u, v, w, h int32
	var x, y, z, A, B, c, d, i, j, C, D, E, F, e int32
	_, _ = s, D
	if l0 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 0 {
		goto d
	}
e:
	if l2 != 0 {
		goto f
	}
g:
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = e
	return e
c:
	return -1
d:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if k == 1 {
		goto h
	}
	D = Fn9230(m, f, 3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto e
h:
	l = Fn11410(m, 8928138, 30)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto i
	}
	b = 0
j:
	if l1 == 0 {
		goto k
	}
l:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = Fn9230(m, r, 19)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if g != 0 {
		goto m
	}
n:
	if b == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v - 1
	goto b
a:
	return 0
i:
	o = Fn5450(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	b = o
	goto j
o:
	if b == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = w + 11
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if x != 0 {
		goto p
	}
	A = Fn9485(m, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = A
q:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if d != 0 {
		goto r
	}
	i = b
s:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if j != 0 {
		goto t
	}
u:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C + 1
	goto b
k:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+120)))
	if q == 0 {
		goto o
	}
	goto l
m:
	Fn9438(m, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+124)) = 0
	goto n
p:
	y = Fn9436(m, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = y
	goto q
r:
	i = d
	goto s
t:
	base.MemoryCopy(m, c+8, l0, j)
	goto u
f:
	F = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+120)) = uint16(F)
	goto g
}
func Fn5454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, c, n, o, p, f, d, q, r, s, t int32
	var u, v, w, x, g, y, z, A, B, C, e int32
	var D int64
	_, _ = v, B
	h = m.G0
	b = h - 48
	m.G0 = b
	i = Fn5456(m, l2, b+4)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i < 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c == -1 {
		goto e
	}
	if 0 < c {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23159960
b:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if y == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	B = Fn11301(m, A, b+8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
i:
	e = 0
c:
	m.G0 = b + 48
	return e
a:
	return 0
d:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if k == 0 {
		goto j
	}
	Fn9588(m, l3, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = -1
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	e = -1
	goto c
f:
	o = Fn11256(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	f = c
k:
	d = Fn5458(m, l2, b+28)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn5459(m, l2, d, s, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn11301(m, u, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn9438(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
m:
	g = f - 1
	if g != 0 {
		f = g
		goto k
	}
	goto b
e:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+158)))
	if n != 1 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	goto b
l:
	Fn9588(m, b+8, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto m
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	D = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1))) = D
	goto i
}
func Fn5463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var E, b, c, F, G, H, I, o, i, h, d, j, p, q, r, J int32
	var s, t, u, v, k, w, K, x, L, N, e, f, O, y, z, P int32
	var Q, R, S, l, T, A int32
	var B, C, D, n, g int64
	E = m.G0
	b = E - 16
	m.G0 = b
	c = Fn5458(m, l2, b+12)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
g:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if H == 0 {
		goto h
	}
	Fn9588(m, l3, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
i:
	o = -1
	if c != 0 {
		l = o
		goto b
	}
	A = o
j:
	m.G0 = b + 16
	return A
b:
	Fn9438(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	A = l
	goto j
k:
	i = c + 1
	B = 0
	h = i
d:
	d = h + 1
	j = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	p = j & 255
	if p == 32 {
		h = d
		goto d
	}
	if 4294967290 < uint32(j-14) {
		h = d
		goto d
	}
	q = 1
	switch p - 43 {
	case 0:
		r = q
		goto e
	default:
	case 2:
		goto l
	}
	s = d - 1
	t = j
	u = q
m:
	v = t - 48
	if uint32(v) <= 9 {
		goto n
	}
	n = B
o:
	if u != 0 {
		goto p
	}
	g = n
q:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if L == 0 {
		goto r
	}
	if 2147483648 <= g {
		goto s
	}
	Fn9586(m, l3, base.I32_wrap_i64(g))
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
c:
	l = 0
	goto b
a:
	return 0
f:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if G == 58 {
		goto k
	}
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto i
e:
	J = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	s = d
	t = J
	u = r
	goto m
l:
	r = 0
	goto e
n:
	k = s + 1
	w = v
	C = B
t:
	D = C*10 - base.I64_extend_i32_u(w)
	K = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	x = K - 48
	if uint32(x) < 10 {
		k = k + 1
		w = x
		C = D
		goto t
	}
	n = D
	goto o
p:
	g = 0 - n
	goto q
r:
	if !(2147483648 <= g) {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(g)
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = N - 1
	f = Fn9485(m, e&-8+24)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	y = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	z = f + 16
	if e != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(e+z))) = uint8(P)
	l = y
	goto b
u:
	base.MemoryCopy(m, z, i, e)
	goto v
s:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9593(m, l3, i, Q-1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5592(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, p, f, h, q, r, i, s, t, g, u, v, w int32
	var x, y, z, j, c, d, A, k, B, e int32
	l = m.G0
	b = l - 32
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 20
	f = 2
	if o == 8 {
		goto c
	}
	h = 0
d:
	q = Fn9561(m, n, h, 8556645, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == -1 {
		e = f
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if s != 8 {
		e = f
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	g = *(*int32)(unsafe.Add(a, uint32(t-8)))
	if g == 0 {
		e = f
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	v = *(*int32)(unsafe.Add(a, uint32(b)+20))
	w = Fn5626(m, g, u, v, b+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	j = *(*int32)(unsafe.Add(a, uint32(y+z<<2)))
	c = *(*int32)(unsafe.Add(a, uint32(j)+12))
	d = Fn9485(m, c&-8+24)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	k = d + 16
	if c != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(c+k))) = uint8(B)
	e = 262
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	m.G0 = b + 32
	return
c:
	h = l0 + 16
	goto d
b:
	return
e:
	e = 1
	goto a
f:
	base.MemoryCopy(m, k, j+16, c)
	goto g
}
func Fn5819(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, g, i, v, w, d, j, x, k, y, e, b, z, l, n, h int32
	var f, A, B, C, o, p, c, q, D, E, F, r, G, H, I, s int32
	var t int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(u-17760)))
	i = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if i != 0 {
		v = *(*int32)(unsafe.Add(a, uint32(g)+8))
		w = *(*int32)(unsafe.Add(a, uint32(g)+16))
		d = w
		j = i
		for {
			x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
			if x == 0 {
			} else {
				k = *(*int32)(unsafe.Add(a, uint32(d)))
				y = *(*int32)(unsafe.Add(a, uint32(k)))
				*(*int64)(unsafe.Add(a, uint32(y)+164)) = 0
				e = *(*int32)(unsafe.Add(a, uint32(k)+40))
				if e == 0 {
				} else {
					b = *(*int32)(unsafe.Add(a, uint32(e)+20))
					if b == 0 {
					} else {
						z = *(*int32)(unsafe.Add(a, uint32(e)+8))
						l = 1
						n = z << (uint(l) % 32) & 8
						h = n ^ 24
						f = *(*int32)(unsafe.Add(a, uint32(e)+16))
						if b&l != 0 {
							A = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
							if A != 0 {
								B = *(*int32)(unsafe.Add(a, uint32(f)))
								C = *(*int32)(unsafe.Add(a, uint32(B)))
								*(*int64)(unsafe.Add(a, uint32(C)+164)) = 0
							} else {
							}
							o = f + h
							p = b - 1
						} else {
							o = f
							p = b
						}
						if b == 1 {
						} else {
							c = o
							q = p
							for {
								D = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
								if D != 0 {
									E = *(*int32)(unsafe.Add(a, uint32(c)))
									F = *(*int32)(unsafe.Add(a, uint32(E)))
									*(*int64)(unsafe.Add(a, uint32(F)+164)) = 0
								} else {
								}
								r = c + (0 - n)
								G = int32(*(*uint8)(unsafe.Add(a, uint32(r+32))))
								if G != 0 {
									H = *(*int32)(unsafe.Add(a, uint32(r+24)))
									I = *(*int32)(unsafe.Add(a, uint32(H)))
									*(*int64)(unsafe.Add(a, uint32(I)+164)) = 0
								} else {
								}
								s = q - 2
								if s != 0 {
									c = c + h + h
									q = s
									continue
								}
								break
								break
							}
						}
					}
				}
			}
			t = j - 1
			if t != 0 {
				d = d + (v<<1&8 ^ 24)
				j = t
				continue
			}
			break
			break
		}
	} else {
	}
	return
}
func Fn5857(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var L, d, N, g, O, P, l, Q, e, n, R, f, S, o, T, h int32
	var p, q, i, j, r, s, U, t, u, v, w, x, y, z, b, c int32
	var A, B, V, C, D, W, E, F, X, G, H, Y, I, J, k, K int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq int32
	var ar, as, at, au, av int64
	_ = ai
	L = m.G0
	d = L - 16
	m.G0 = d
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	g = N - 83312
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(O)+120)))
	if P == 1 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e <= 1 {
		goto f
	}
	f = Fn9493(m, e, 16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[12]))
	T = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if uint32(T) < uint32(e) {
		k = -1
		goto c
	}
	h = 0
	if e == h {
		k = h
		goto c
	}
	p = o + 48
	q = e & 3
	if q == 0 {
		goto g
	}
	i = f
	j = p
	r = q
h:
	ar = *(*int64)(unsafe.Add(a, uint32(j)))
	s = 8
	U = *(*int32)(unsafe.Add(a, uint32(j+s)))
	*(*int32)(unsafe.Add(a, uint32(i+s))) = U
	*(*int64)(unsafe.Add(a, uint32(i))) = ar
	t = 16
	u = j + t
	v = i + t
	w = r - 1
	if w != 0 {
		i = v
		j = u
		r = w
		goto h
	}
	x = v
	y = u
	z = e & -4
i:
	if uint32(e) < 4 {
		k = h
		goto c
	}
	b = x
	c = y
	A = z
j:
	as = *(*int64)(unsafe.Add(a, uint32(c)))
	B = 8
	V = *(*int32)(unsafe.Add(a, uint32(c+B)))
	*(*int32)(unsafe.Add(a, uint32(b+B))) = V
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	C = 16
	at = *(*int64)(unsafe.Add(a, uint32(c+C)))
	D = 24
	W = *(*int32)(unsafe.Add(a, uint32(c+D)))
	*(*int32)(unsafe.Add(a, uint32(b+D))) = W
	*(*int64)(unsafe.Add(a, uint32(b+C))) = at
	E = 32
	au = *(*int64)(unsafe.Add(a, uint32(c+E)))
	F = 40
	X = *(*int32)(unsafe.Add(a, uint32(c+F)))
	*(*int32)(unsafe.Add(a, uint32(b+F))) = X
	*(*int64)(unsafe.Add(a, uint32(b+E))) = au
	G = 48
	av = *(*int64)(unsafe.Add(a, uint32(c+G)))
	H = 56
	Y = *(*int32)(unsafe.Add(a, uint32(c+H)))
	*(*int32)(unsafe.Add(a, uint32(b+H))) = Y
	*(*int64)(unsafe.Add(a, uint32(b+G))) = av
	I = -64
	J = A - 4
	if J != 0 {
		b = b - I
		c = c - I
		A = J
		goto j
	}
	k = h
c:
	if k == -1 {
		goto d
	}
	K = Fn5837(m, g, f)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if K < 0 {
		goto d
	}
	aa = Fn5308(m, d, e-1, f+16)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto k
	}
d:
	Fn9438(m, f)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = d + 16
	return
e:
	l = 0
	Fn8924(m, l, 2, 8854041, l)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		goto b
	}
a:
	return
f:
	n = 0
	Fn8924(m, n, 2, 8851195, n)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+4))
	af = Fn5909(m, g, K, ad, ae, -1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af < 0 {
		goto l
	}
	Fn5953(m, l0, l1, g, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn9438(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn9438(m, f)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
g:
	x = f
	y = p
	z = e
	goto i
l:
	ah = *(*int32)(unsafe.Add(a, _consts[42]))
	ai = Fn9980(m, ah, 8850857, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn9438(m, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn9438(m, f)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn5975(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, f, n, g, o, p, q, h, r, s, t, b, c, u, i, v int32
	var j, w, x, k, e, y, l, z, A, B, C, D, E, F, G, H int32
	var I int64
	_ = D
	d = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	f = base.I32_div_s(d, int32(2))
	n = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[43])))
	if n == 58 {
		goto e
	}
	i = 0
	Fn8924(m, i, 2, 9012730, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if uint32(d+1) < 3 {
		goto c
	}
	j = f
f:
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	Fn9588(m, w, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = j - 1
	if k != 0 {
		j = k
		goto f
	}
c:
	return
d:
	Fn9438(m, l3)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
b:
	F = *(*int32)(unsafe.Add(a, uint32(l3)))
	Fn9438(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[44])))
	C = *(*int32)(unsafe.Add(a, uint32(l3)))
	D = Fn11300(m, B, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
h:
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 != 0 {
		goto i
	}
j:
	Fn11796(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
e:
	if 3 <= uint32(d+1) {
		goto k
	}
l:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+8)))
	if r == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(s)+120)))
	if t == 1 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l3)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if u == 10 {
		goto h
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto b
k:
	g = f
m:
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	p = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[45])))
	Fn9586(m, o, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = g - 1
	if h != 0 {
		g = h
		goto m
	}
	goto l
a:
	return
i:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
	goto j
}
func Fn6498(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, v, c, w, h, e, x, d, y, z, l, b, A, B, n, C int32
	var D, o, E, p, f, k, q, r, F, G, H, I, i, g, J, j int32
	var K, L, N, s, O int32
	var t, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int64
	var ae int64
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 0 {
		goto b
	}
	c = Fn9468(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 412316860416
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	h = c + 80
	e = c + 16
	x = m.G0
	d = x - 192
	m.G0 = d
	Fn27474(m, d, 32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = m.G0
	l = 208
	b = z - l
	m.G0 = b
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	P = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Q = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	R = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	U = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	V = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	Fn27355(m, b, d, 32)
	a = m.M
	Fn27357(m, b, e)
	a = m.M
	m.G0 = b + l
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	B = A & 248
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(B)
	n = c + 47
	C = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	D = C&63 | 64
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(D)
	o = d + 32
	Fn27428(m, o, e)
	a = m.M
	E = m.G0
	p = 176
	f = E - p
	m.G0 = f
	k = f + 96
	Fn27414(m, k, d+112)
	a = m.M
	q = f + 48
	Fn27416(m, q, o, k)
	a = m.M
	Fn27416(m, f, d+72, k)
	a = m.M
	Fn27413(m, h, f)
	a = m.M
	Fn27413(m, f+144, q)
	a = m.M
	r = c + 111
	F = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f)+144)))
	H = F ^ G<<7
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(H)
	m.G0 = f + p
	X = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(e))) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(h)+8))
	ac = *(*int64)(unsafe.Add(a, uint32(h)+16))
	ad = *(*int64)(unsafe.Add(a, uint32(h)+24))
	ae = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c+48))) = ae
	*(*int64)(unsafe.Add(a, uint32(c+72))) = ad
	*(*int64)(unsafe.Add(a, uint32(c+64))) = ac
	*(*int64)(unsafe.Add(a, uint32(c+56))) = ab
	I = m.G0
	i = I - 16
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
	g = 0
c:
	J = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(J+g))) = uint8(j)
	K = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*uint8)(unsafe.Add(a, uint32(K+g+1))) = uint8(j)
	L = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*uint8)(unsafe.Add(a, uint32(L+g+2))) = uint8(j)
	N = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*uint8)(unsafe.Add(a, uint32(N+g+3))) = uint8(j)
	s = g + 4
	if 32 != s {
		g = s
		goto c
	}
	m.G0 = d + 192
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(O)
	return
b:
	Fn9523(m)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		return
	}
a:
	return
}
func Fn6502(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, f, g, h, i, j, k, l, n, b, o, d, p int32
	var q, r, s, t, u, v, w, x int64
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	g = Fn9560(m, f, 8580241, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == -1 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k != 96 {
		goto d
	}
	b = Fn9466(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 274877906944
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = *(*int64)(unsafe.Add(a, uint32(d)+56))
	r = *(*int64)(unsafe.Add(a, uint32(d)+48))
	s = *(*int64)(unsafe.Add(a, uint32(d)+40))
	t = *(*int64)(unsafe.Add(a, uint32(d)+32))
	u = *(*int64)(unsafe.Add(a, uint32(d)+24))
	v = *(*int64)(unsafe.Add(a, uint32(d)+16))
	w = *(*int64)(unsafe.Add(a, uint32(d)+8))
	x = *(*int64)(unsafe.Add(a, uint32(d)))
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
b:
	m.G0 = c + 16
	return
a:
	return
c:
	i = *(*int32)(unsafe.Add(a, _consts[23]))
	Fn6476(m, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
d:
	l = *(*int32)(unsafe.Add(a, _consts[54]))
	Fn9536(m, l, 1, 8748264, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6635(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, b, n, o, p, q, c, r, t, u, v, w, x, y, z, h int32
	var A, d, B, i, C, D, E, F, G, H, e, I, J, K, f, j int32
	var g, s, L, N, O, k int32
	_, _, _, _ = u, x, G, J
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l&16777216 == 0 {
		goto f
	}
	c = l0
g:
	r = c + 56
	t = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if 1073741824 <= uint32(t) {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if w != 0 {
		goto b
	}
	x = Fn11534(m, r)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	return c + 80
i:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if z == 7 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	A = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(A) < 1073741824 {
		e = h
		goto c
	}
	d = Fn11492(m, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if d == 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(F) < 1073741824 {
		e = d
		goto c
	}
	G = Fn11495(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = d
d:
	j = f + 24
	g = *(*int32)(unsafe.Add(a, uint32(f)+24))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(s) < 2 {
		k = j
		goto e
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if L&64 == 0 {
		goto l
	}
m:
	N = Fn11278(m, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	k = j
e:
	return k
f:
	b = l0
	n = l
n:
	if n&33554432 == 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	p = o - 56
	q = *(*int32)(unsafe.Add(a, uint32(o-32)))
	if q&16777216 == 0 {
		b = p
		n = q
		goto n
	}
	c = p
	goto g
h:
	u = Fn11495(m, r)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		goto b
	}
a:
	return 0
j:
	return b
c:
	I = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if I != 0 {
		f = e
		goto d
	}
	J = Fn11534(m, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = e
	goto d
k:
	i = b + 16
	C = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if C != 0 {
		k = i
		goto e
	}
	D = Fn11253(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	return i
l:
	*(*int32)(unsafe.Add(a, uint32(g))) = s - 1
	goto m
}
func Fn6717(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, t, j, u, k, v, l, w, n, b, x, g, h, i, f, y int32
	var o, c, d, e, z, p, A, B, C, q, D, E, F, r, G, H int32
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(a, uint32(j-4128)))
	if u == 0 {
		goto f
	}
	l = j - 4104
	w = Fn27955(m, l)
	a = m.M
	n = 0
	b = Fn7854(m, l, w, n, n)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = b + 16
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = 0
	if h == i {
		c = i
		goto b
	}
	f = h
g:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f+(g-1)))))
	if 46 != y {
		goto h
	}
	c = g + f - 1
b:
	if c != 0 {
		goto i
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if E&64 != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	r = F - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto c
	}
	Fn9438(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	H = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
d:
	return
e:
	Fn9523(m)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return
	}
a:
	return
f:
	k = 0
	Fn11869(m, k, 8894106, k)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return
h:
	o = f - 1
	if o != 0 {
		f = o
		goto g
	}
	c = i
	goto b
i:
	d = h + (c - g ^ -1)
	e = Fn9485(m, d&-8+24)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	p = e + 16
	if d != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(d+p))) = uint8(A)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if B&64 != 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	q = C - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q != 0 {
		goto d
	}
	Fn9438(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return
j:
	base.MemoryCopy(m, p, c+1, d)
	goto k
}
func Fn6813(m *base.Module, l0 int32) {
	a := m.M
	var b, l, e, n, c, f, o, g, p, h, q, r, s, t, i, u int32
	var d, j, v, k, w, x, y int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	l = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l + 1
	e = b - -64
	n = *(*int32)(unsafe.Add(a, uint32(b)+24))
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if c != 0 {
		goto f
	}
g:
	h = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if h != 0 {
		goto h
	}
i:
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(s)
j:
	if n&4096 == 0 {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if t != 46 {
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if i == 0 {
		goto e
	}
	if i != 46 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+66)))
	if u == 0 {
		goto e
	}
b:
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if d != 0 {
		goto k
	}
l:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if x != 0 {
		goto m
	}
n:
	return
f:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f&64 != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	g = o - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto c
	}
	if f&128 != 0 {
		goto o
	}
	Fn9438(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto g
o:
	Fn27978(m, c)
	a = m.M
	goto c
a:
	return
h:
	q = Fn9263(m, h, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto j
	}
	goto i
k:
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if j&64 != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	k = v - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	if j&128 != 0 {
		goto p
	}
	Fn9438(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto l
p:
	Fn27978(m, d)
	a = m.M
	goto d
m:
	Fn11796(m, l0+72)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	goto n
}
func Fn6944(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, r, g, h, i, s, t, u, j, v, w, x, k, y, z int32
	var A, B, c, C, D, l, E, n, d, F, o, G, p, H, I, q int32
	var J, K, L, b, N, O, P int32
	_ = C
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g != 0 {
		goto f
	}
	n = e
g:
	d = Fn9486(m, n, 40)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(o)+64))
	p = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if p != 0 {
		goto h
	}
c:
	I = *(*int32)(unsafe.Add(a, _consts[23]))
	if I != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if q == 0 {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if J != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	b = 0
	Fn10032(m, q, K, L, b, b, b, b, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(O)
	Fn6945(m, l0, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return
e:
	f = 0
	Fn11869(m, f, 8922423, f)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return
	}
a:
	return
f:
	h = l0 + 44
	i = g
i:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(s+i*40)))
	Fn11459(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j - 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn11796(m, v+j*40+8)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[23]))
	if x != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	if k != 0 {
		goto j
	}
k:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = 0
	C = Fn11432(m, A, B, h, 8684381, 11, c, c, c, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l != 0 {
		i = l
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = E
	goto g
j:
	y = *(*int32)(unsafe.Add(a, uint32(k)+12))
	z = *(*int32)(unsafe.Add(a, _consts[55]))
	if y == z {
		goto d
	}
	goto k
h:
	m.T0[p].(func(*base.Module, int32))(m, o)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7056(m *base.Module, l0 int32) int32 {
	a := m.M
	var U, V, b, W, X, g, Y, Z, aa, h, ab, ac, ad, i, ae, af int32
	var ag, j, ah, ai, aj, s, p, ak, t, k, q, al, u, am, an, v int32
	var l, w, ao, e, f, x, ap, r, y, z, aq, A, ar, B, C, D int32
	var n, E, o, F, G, H, I, J, K, c, d, L, N, O, P, Q int32
	var R, S, T int32
	var as, at, au, av, aw, ax, ay, az, aA, aB int64
	U = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = Fn9485(m, (U-int32(uint32(V^-1)>>30)&1)<<4+136)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.MemoryFill(m, b, int32(0), int32(88))
	X = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	g = Fn9459(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(Z)
	aa = 8316
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(aa)
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	h = Fn9459(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(ac)
	ad = 8224
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(ad)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	i = Fn9459(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(af)
	ag = 11644
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(ag)
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	j = Fn9459(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(ai)
	aj = 11612
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(aj)
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	s = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	p = b + 88
	Fn11593(m, p, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = t
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k == t {
		goto b
	}
	q = b + 120
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if al&2 == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if u == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, _consts[56]))
	an = *(*int32)(unsafe.Add(a, uint32(am+u)))
	v = an
d:
	l = *(*int32)(unsafe.Add(a, uint32(v)))
	w = l + k<<4
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ao != 1 {
		goto e
	}
	D = k & 3
	if D != 0 {
		goto f
	}
	J = q
	K = l
g:
	if uint32((k-1)&268435455) < 3 {
		goto b
	}
	c = J
	d = K
h:
	au = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = av
	L = 24
	aw = *(*int64)(unsafe.Add(a, uint32(d+L)))
	*(*int64)(unsafe.Add(a, uint32(c+L))) = aw
	N = 16
	ax = *(*int64)(unsafe.Add(a, uint32(d+N)))
	*(*int64)(unsafe.Add(a, uint32(c+N))) = ax
	O = 40
	ay = *(*int64)(unsafe.Add(a, uint32(d+O)))
	*(*int64)(unsafe.Add(a, uint32(c+O))) = ay
	P = 32
	az = *(*int64)(unsafe.Add(a, uint32(d+P)))
	*(*int64)(unsafe.Add(a, uint32(c+P))) = az
	Q = 48
	aA = *(*int64)(unsafe.Add(a, uint32(d+Q)))
	*(*int64)(unsafe.Add(a, uint32(c+Q))) = aA
	R = 56
	aB = *(*int64)(unsafe.Add(a, uint32(d+R)))
	*(*int64)(unsafe.Add(a, uint32(c+R))) = aB
	S = -64
	T = d - S
	if T != w {
		c = c - S
		d = T
		goto h
	}
b:
	return p
a:
	return 0
c:
	v = l0 + 32
	goto d
e:
	e = q
	f = l
i:
	x = 4
	ap = *(*int32)(unsafe.Add(a, uint32(f+x)))
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	y = 8
	z = *(*int32)(unsafe.Add(a, uint32(f+y)))
	*(*int32)(unsafe.Add(a, uint32(e+y))) = z
	*(*int32)(unsafe.Add(a, uint32(e+x))) = ap
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if z&65280 != 0 {
		goto j
	}
k:
	A = 12
	ar = *(*int32)(unsafe.Add(a, uint32(f+A)))
	*(*int32)(unsafe.Add(a, uint32(e+A))) = ar
	B = 16
	C = f + B
	if C != w {
		e = e + B
		f = C
		goto i
	}
	goto b
j:
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aq + 1
	goto k
f:
	n = q
	E = D
	o = l
l:
	as = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(n))) = at
	F = 16
	G = n + F
	H = o + F
	I = E - 1
	if I != 0 {
		n = G
		E = I
		o = H
		goto l
	}
	J = G
	K = H
	goto g
}
func Fn7108(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, y, z, A, c, B, d, k, C, D, E, l, F, n, G, o int32
	var p, e, H, I, q, g, f, r, s, b, t, J, K, u, v, h int32
	var L, N, O, P, Q, R, S, T, U, V, i int32
	var j, W, w float64
	if l1 == 0 {
		goto e
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if x != 8 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0-12)))
	if y&1 == 0 {
		goto h
	}
e:
	z = Fn11563(m, l0, l1, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	return z
h:
	c = l0 + -64
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(B)+8))
	k = 0
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if C&4 != 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = *(*int32)(unsafe.Add(a, uint32(n+(G|d)<<2)))
	if o == -1 {
		g = k
		goto c
	}
	p = o
j:
	e = p + n
	H = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if H != d {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if I != 0 {
		goto f
	}
	f = e
g:
	if f == 0 {
		goto k
	}
	if l2 == 0 {
		goto l
	}
	r = f
m:
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	b = s + 8
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if t == 10 {
		r = b
		goto m
	}
	switch t - 3 {
	case 0:
		goto a
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	case 5:
		goto r
	case 6:
		goto s
	default:
	}
t:
	return 0
b:
	return 0
c:
	f = g
	goto g
i:
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(d) < uint32(D) {
		goto u
	}
v:
	f = 0
	goto g
u:
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = E + d<<4
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F != 0 {
		g = l
		goto c
	}
	goto v
w:
	g = k
	goto c
f:
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if q != -1 {
		p = q
		goto j
	}
	goto w
k:
	return 0
l:
	return 1
d:
	return i
s:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+8))
	i = base.B2i32(V != 0)
	goto d
r:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+20))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+72))
	if R == 3283 {
		goto x
	}
	S = Fn11660(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	return S
q:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+24))
	return base.B2i32(O != 0)
a:
	return 1
p:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if 1 < uint32(v) {
		goto a
	}
	h = 0
	if v == h {
		i = h
		goto d
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if L == 48 {
		i = h
		goto d
	}
	goto a
o:
	j = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(j, j) != 0 {
		goto y
	}
	w = j
z:
	if base.F64_ne(w, float64(0)) != 0 {
		goto a
	}
	goto t
n:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	return base.B2i32(J != 0)
y:
	Fn11636(m, 18)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)))
	w = W
	goto z
x:
	return 1
}
func Fn7291(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, s, b, h, t, i, u, e, v, w, j, k, x, l, n, o int32
	var p, y, f, z, q, A, B, c, d, C, r, D int32
	g = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	h = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != h {
		goto e
	}
	e = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 6 {
		goto f
	}
	j = 1
	k = Fn9542(m, e, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if k != 0 {
		f = k
		goto c
	}
	l = e
	n = 9
	o = j
	p = 4
g:
	Fn9525(m, n, o, 0, p, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
c:
	z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	switch z - 4 {
	case 0:
		goto h
	default:
	case 12:
		q = 2
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	i = 1
	Fn9524(m, i, i)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		l = g
		n = h
		o = g
		p = 0
		goto g
	}
a:
	return
f:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	f = w
	goto c
d:
	A = Fn27766(m, q, f+16, b, 40)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto i
	}
	c = Fn27955(m, b)
	a = m.M
	d = Fn9485(m, c&-8+24)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	r = d + 16
	if c != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(c+r))) = uint8(D)
	goto b
h:
	q = 1
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	base.MemoryCopy(m, r, b, c)
	goto k
}
func Fn7561(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, l, d, e, c, b, z, f, n, g, A, h, B, C, o, D int32
	var p, q, r, E, F, s, i, t, j, G, k, H, I, u, J, v int32
	var w, x, K int32
	_, _ = B, H
	y = m.G0
	l = 16
	d = y - l
	m.G0 = d
	e = l1 + l
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto b
	}
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i != 0 {
		goto d
	}
	k = c
e:
	H = Fn11736(m, l0, k, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = k
	w = u
	x = J
f:
	if c != 0 {
		goto g
	}
h:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = v
i:
	m.G0 = d + 16
	return
b:
	b = 0
j:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b+e))))
	switch z - 10 {
	case 0, 3:
		goto k
	default:
	}
	s = b + 1
	if c != s {
		b = s
		goto j
	}
	goto c
k:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 0 {
		goto l
	}
	h = b
m:
	B = Fn11736(m, l0, h, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = h
	q = o
	r = D
n:
	if b != 0 {
		goto o
	}
p:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	Fn8924(m, 0, 2, 8908604, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto i
l:
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = n + b
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(g) < uint32(A) {
		p = g
		q = f
		r = n
		goto n
	}
	h = g
	goto m
a:
	return
o:
	base.MemoryCopy(m, q+r+16, e, b)
	goto p
d:
	t = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = t + c
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(j) < uint32(G) {
		v = j
		w = i
		x = t
		goto f
	}
	k = j
	goto e
g:
	base.MemoryCopy(m, w+x+16, e, c)
	goto h
}
func Fn7572(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, c, k, B, l, C, i, D, n, o, E, F, p, q, r, s int32
	var G, H, b, I, t, J, K, L, u, N, v, O, w, x, f, P int32
	var Q, y, j, g, R, S, T, h, d, e, U, z, V int32
	_ = I
	A = m.G0
	c = A - 16
	m.G0 = c
	k = 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != k {
		goto g
	}
	i = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D == 4 {
		goto h
	}
	o = 1
	E = Fn9548(m, i, c+12, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto i
	}
	p = o
	q = i
	r = 9
j:
	s = 0
	Fn9525(m, r, p, s, s, q)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
k:
	m.G0 = c + 16
	return
c:
	if int32(base.Ui32(int32(2091007))>>(uint(b)%32))&1&base.B2i32(uint32(b) <= 20) == 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[57])))
	h = T
d:
	d = Fn27955(m, h)
	a = m.M
	e = Fn9485(m, d&-8+24)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	z = e + 16
	if d != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(d+z))) = uint8(V)
	goto k
i:
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = H
	goto c
g:
	l = 1
	Fn9524(m, l, l)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		p = 0
		q = 0
		r = k
		goto j
	}
a:
	return
h:
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	b = n
	goto c
l:
	I = 25561480
	t = 0
	J = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if J&4 != 0 {
		goto o
	}
	v = *(*int32)(unsafe.Add(a, _consts[59]))
	O = *(*int32)(unsafe.Add(a, _consts[60]))
	w = *(*int32)(unsafe.Add(a, uint32(v+(O|b)<<2)))
	if w == -1 {
		j = t
		goto b
	}
	x = w
p:
	f = x + v
	P = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if P != b {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if Q != 0 {
		goto e
	}
	g = f
f:
	if g == 0 {
		h = 8700277
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	h = S
	goto d
b:
	g = j
	goto f
o:
	K = *(*int32)(unsafe.Add(a, _consts[61]))
	if uint32(b) < uint32(K) {
		goto q
	}
r:
	g = 0
	goto f
q:
	L = *(*int32)(unsafe.Add(a, _consts[59]))
	u = L + b<<4
	N = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if N != 0 {
		j = u
		goto b
	}
	goto r
s:
	j = t
	goto b
e:
	y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if y != -1 {
		x = y
		goto p
	}
	goto s
m:
	base.MemoryCopy(m, z, h, d)
	goto n
}
func Fn7662(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, K, L, N, j, o, d, p, O, P, Q, R, q, S, r, s int32
	var f, t, T, u, U, V, W, X, k, v, Y, Z, w, l, x, aa int32
	var y, ab, ac, ad, z, g, A, ae, B, af, ag, ah, ai, C, e, D int32
	var aj, E, ak, al, am, an, F, G, h, H, I, ao, ap, aq, ar, n int32
	var J, i, as, at, au, b int32
	var av int64
	c = 1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if K == 0 {
		b = c
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+166)))
	if L == 0 {
		b = c
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+264)))
	if N == 0 {
		b = c
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+49)))
	if j == 0 {
		goto e
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if o == 0 {
		goto e
	}
	d = l0 + 53
	p = o
j:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if O != j {
		goto i
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if P != 1 {
		goto i
	}
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(Q)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(R)
e:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if S != 0 {
		goto f
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if r == 0 {
		goto g
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+101)))
	if s == 0 {
		goto g
	}
	f = l0 + 103
	t = s
k:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f-1))))
	if r != T {
		goto l
	}
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(U)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(V)
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	v = 0
	Y = m.G0
	m.G0 = Y - 32
	Z = m.G0
	if Z < v {
		goto m
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+101)))
	if w != 0 {
		goto n
	}
o:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if G == 0 {
		goto p
	}
	h = l0 + 54
	H = 0
	I = G
q:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ao == k {
		goto r
	}
	n = I
s:
	J = H + 1
	if uint32(J) < uint32(n) {
		h = h + 3
		H = J
		I = n
		goto q
	}
p:
	i = 1
h:
	as = m.G0
	m.G0 = as + 32
	if i != 0 {
		b = c
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if at != 0 {
		goto t
	}
u:
	b = 0
a:
	return b
i:
	q = p - 1
	if q != 0 {
		d = d + 3
		p = q
		goto j
	}
	goto e
g:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+50)))
	if W == 0 {
		b = c
		goto a
	}
	if j == 0 {
		goto f
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+51)))
	if X == 0 {
		b = c
		goto a
	}
	goto f
l:
	u = t - 1
	if u != 0 {
		f = f + 2
		t = u
		goto k
	}
	goto g
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	l = v
v:
	x = l0 + 102 + l<<1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if k != aa {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if k != ab {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ac != 0 {
		goto w
	}
x:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+166)))
	if z == 0 {
		goto c
	}
	g = l0 + 176
	A = z
y:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(g-8))))
	if y != ae {
		goto z
	}
	av = *(*int64)(unsafe.Add(a, uint32(g-4)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if af == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ag == 0 {
		goto d
	}
	i = 0
	goto h
b:
	F = l + 1
	if F != w {
		l = F
		goto v
	}
	goto o
d:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+264)))
	if C == 0 {
		goto b
	}
	e = l0 + 267
	D = C
A:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e-2))))
	if y != aj {
		goto B
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ak
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e-1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = al
	am = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if am == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if an == 0 {
		goto b
	}
	i = 0
	goto h
c:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ah == 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ai != 0 {
		goto b
	}
	goto d
w:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ad != 0 {
		goto c
	}
	goto x
z:
	B = A - 1
	if B != 0 {
		g = g + 12
		A = B
		goto y
	}
	goto c
B:
	E = D - 1
	if E != 0 {
		e = e + 3
		D = E
		goto A
	}
	goto b
r:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(h-1))))
	aq = Fn7663(m, l0, ap, 1)
	a = m.M
	if aq != 0 {
		ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
		n = ar
		goto s
	}
	i = 0
	goto h
t:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = au + 1
	goto u
}
func Fn7821(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, d, h, F, i, G, j, k, H, I, g, J, K, L, N, l int32
	var n, o, p, q, r, s, O, c, P, t, u, Q, R, v, w, S int32
	var T, U, x, V, W, X, b, e, Y, Z, y, z, A, aa, f, ab int32
	var B, C, D int32
	_, _ = V, Y
	E = m.G0
	d = E - 16
	m.G0 = d
	h = 1
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F != h {
		goto h
	}
	k = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H == 9 {
		goto i
	}
j:
	l = *(*int32)(unsafe.Add(a, _consts[23]))
	if l != 0 {
		goto k
	}
	n = 9
l:
	if l != 0 {
		goto m
	}
	o = 14
n:
	p = o
	q = k
	r = n
	s = 1
o:
	Fn9525(m, r, s, 0, p, q)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	m.G0 = d + 16
	return
d:
	c = *(*int32)(unsafe.Add(a, uint32(g)+16))
	Fn9208(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	t = 536870915
	u = 0
	Q = Fn9138(m, c, t, u, u)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		x = t
		goto e
	}
	v = 536870913
	w = 0
	S = Fn9138(m, c, v, w, w)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		x = v
		goto e
	}
	Fn9211(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
h:
	i = 1
	Fn9524(m, i, i)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		j = 0
		p = j
		q = 0
		r = h
		s = j
		goto o
	}
a:
	return
i:
	I = *(*int32)(unsafe.Add(a, _consts[62]))
	g = *(*int32)(unsafe.Add(a, uint32(k)))
	J = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if I == J {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, _consts[63]))
	L = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if K == L {
		goto d
	}
	Fn9532(m, 1, 8868169, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto j
k:
	n = 1
	goto l
m:
	o = 0
	goto n
e:
	V = Fn9138(m, c, x, d+12, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn9211(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = 0
	Y = base.B2i32(b < e)
	if b < e {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, _consts[64]))
	if Z <= b {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, _consts[65]))
	if y == 0 {
		goto p
	}
	z = y + b*20
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if 0 <= A {
		f = A
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if aa != 1 {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = 8
	C = 0
q:
	if C != 0 {
		goto r
	}
	D = 2
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	goto c
g:
	C = B
	goto q
b:
	ab = Fn27737(m, f)
	a = m.M
	B = ab
	goto g
f:
	if b < e {
		B = e
		goto g
	}
	f = b
	goto b
p:
	f = b
	goto b
r:
	D = 3
	goto s
}
func Fn7831(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var e, a, d, f, p, q, g, h, i, r, j, s, k, t, u, v int32
	var l, w, n, x, y, c, o int32
	base.MemoryFill(m, l2, int32(0), int32(256))
	if l1 != 0 {
		goto e
	}
f:
	return
e:
	e = l0 + l1
	a = l0
g:
	d = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	f = a + 3
	if uint32(e) <= uint32(f) {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	if p != 46 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	if q != 46 {
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if uint32(g) < uint32(d) {
		goto b
	}
	h = (g-d)&255 + 1
	if h == 0 {
		goto h
	}
	base.MemoryFill(m, l2+d, int32(1), h)
	c = f
a:
	o = c + 1
	if uint32(o) < uint32(e) {
		a = o
		goto g
	}
	goto f
b:
	i = a + 1
	if uint32(e) <= uint32(i) {
		goto c
	}
	if d != 46 {
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if r != 46 {
		goto c
	}
	if uint32(a) <= uint32(l0) {
		goto i
	}
	if uint32(e) <= uint32(a+2) {
		goto j
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(a-1))))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	if uint32(v) < uint32(u) {
		goto k
	}
	n = 0
	Fn8924(m, n, 2, 8844246, n)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	c = a
	goto a
h:
	c = f
	goto a
c:
	y = 1
	*(*uint8)(unsafe.Add(b, uint32(l2+d))) = uint8(y)
	c = a
	goto a
i:
	j = 0
	Fn8924(m, j, 2, 9270271, j)
	b = m.M
	s = m.ExcPending
	if s == 0 {
		c = a
		goto a
	}
d:
	return
j:
	k = 0
	Fn8924(m, k, 2, 9270217, k)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	c = a
	goto a
k:
	l = 0
	Fn8924(m, l, 2, 8751933, l)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	c = a
	goto a
}
func Fn7844(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, K, b, q, r, L, c, s, N, t, u, O, P, v, d, e int32
	var w, x, y, f, g, h, i, Q, z, j, k, l, A, B, R, S int32
	var T, C, U, n, D, E, F, G, V, o, H, W, X, Y, I, J int32
	var Z int32
	p = 0
	K = m.G0
	b = K - 16
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(q-3) <= 4294967293 {
		goto h
	}
	c = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if s != 6 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	v = P
j:
	d = v
	e = 0
k:
	if q == 1 {
		goto b
	}
	w = l0 - -64
	x = 7
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if y == x {
		goto l
	}
	if y == 1 {
		goto b
	}
	f = 9
	g = w
	h = 2
	i = x
d:
	Fn9525(m, f, h, 0, i, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return
e:
	Fn7843(m, J, I, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto c
m:
	Y = *(*int32)(unsafe.Add(a, _consts[16]))
	I = e
	J = Y
	goto e
n:
	if d != 0 {
		I = z
		J = d
		goto e
	}
	Fn9532(m, 1, 8677138, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto c
b:
	if e != 0 {
		goto m
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[12]))
	if k == j {
		o = j
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if A == 1 {
		G = l
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(B)+24)))
	if R&252 == 204 {
		goto o
	}
	n = l
	D = A
p:
	switch D - 1 {
	case 0:
		G = n
		goto g
	case 1:
		goto q
	default:
		o = j
	}
f:
	H = o
r:
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	Fn11871(m, 8681369, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
l:
	z = *(*int32)(unsafe.Add(a, uint32(w)))
	if z != 0 {
		goto n
	}
	goto b
h:
	r = 1
	Fn9524(m, r, 2)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		f = r
		g = p
		h = p
		i = 0
		goto d
	}
a:
	return
i:
	if s == 7 {
		goto s
	}
	t = 1
	u = Fn9542(m, c, t)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if u != 0 {
		v = u
		goto j
	}
	f = 9
	g = c
	h = t
	i = 26
	goto d
s:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	d = 0
	e = N
	goto k
g:
	V = *(*int32)(unsafe.Add(a, uint32(G)+8))
	o = V + 16
	goto f
q:
	E = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if E != 0 {
		goto t
	}
	F = 8675452
u:
	H = F
	goto r
o:
	S = *(*int32)(unsafe.Add(a, _consts[14]))
	T = *(*int32)(unsafe.Add(a, uint32(B)+16))
	C = *(*int32)(unsafe.Add(a, uint32(S+T<<2)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	n = C
	D = U
	goto p
t:
	F = E + 16
	goto u
}
func Fn8333(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, b, o, p, q, r, s, c, d, t, f, u, g, v, e int32
	var w, h, i, x, y, z, j, k, A, B, C, D, E int32
	l = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 35
	*(*uint8)(unsafe.Add(a, uint32(b)+35)) = uint8(l)
	p = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	q = Fn9560(m, o, 8989347, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c = *(*int32)(unsafe.Add(a, uint32(s)))
	d = c - 10
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if t == 1 {
		goto d
	}
	g = c - 280
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	e = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = *(*int32)(unsafe.Add(a, uint32(e)+360))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c-9))))
	if h != 0 {
		goto e
	}
	i = 0
f:
	*(*int32)(unsafe.Add(a, uint32(e)+360)) = w&-524289 | i
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+35)))
	y = *(*int32)(unsafe.Add(a, uint32(b)+36))
	z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	j = *(*int32)(unsafe.Add(a, uint32(e)+296))
	if h != 0 {
		goto g
	}
	k = 100000000
h:
	if j == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = k
c:
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(A)
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	C = Fn8347(m, B, z, y, x)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
b:
	m.G0 = b + 48
	return
a:
	return
d:
	f = 0
	Fn11869(m, f, 8403587, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
e:
	i = 524288
	goto f
g:
	k = 0
	goto h
	goto c
}
func Fn8509(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, i, c, d, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D int32
	var E int64
	e = m.G0
	b = e - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 76
	g = Fn9560(m, f, 8701652, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == -1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(i-32)))
	if c != 0 {
		goto c
	}
d:
	Fn11873(m, 8490889, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
a:
	return
e:
	E = int64(*(*int32)(unsafe.Add(a, uint32(b)+76)))
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	l = Fn27664(m, d, E, k, b+8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto f
	}
	o = Fn11253(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9577(m, l1, 8826753, 4, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn9572(m, l1, 8418649, 5, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn9572(m, l1, 8962458, 3, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9572(m, l1, 8773817, 4, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn9572(m, l1, 8819286, 5, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9572(m, l1, 8772641, 9, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(b)+60)))
	Fn9572(m, l1, 8878781, 11, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
c:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d != 0 {
		goto e
	}
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn8614(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, s, t, f, u, v, w, g, b, x int32
	var c, y, z, A, B, C, d, D, h, E, i, F, G, H, j, k int32
	var I int32
	var J, K int64
	_ = G
	e = 0
	l = m.G0
	m.G0 = l - 32
	n = m.G0
	if n < e {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+704))
	if o != 0 {
		goto f
	}
	j = e
g:
	k = j
h:
	I = m.G0
	m.G0 = I + 32
	return k
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+700))
	if p == 1 {
		goto i
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	u = *(*int32)(unsafe.Add(a, uint32(f)+556))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m.T0[v].(func(*base.Module, int32, int32, int32, int32))(m, f, 2014, 9209277, 8423956)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = 0
	goto h
k:
	g = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if g != 1 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, _consts[69]))
	if b == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if x == 27 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = J + 1
b:
	if g == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	if c == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y == 27 {
		goto c
	}
	K = *(*int64)(unsafe.Add(a, uint32(c)+224))
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = K + 1
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	A = *(*int32)(unsafe.Add(a, uint32(z)+164))
	B = m.T0[A].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+704))
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	D = *(*int32)(unsafe.Add(a, uint32(d)+40))
	h = m.T0[D].(func(*base.Module, int32, int32) int32)(m, d, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if h == 0 {
		goto l
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+704)) = 0
	j = h
	goto g
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+696))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = m.T0[r].(func(*base.Module, int32) int32)(m, l0+692)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 4 {
		goto k
	}
	goto j
a:
	return 0
l:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+704))
	F = *(*int32)(unsafe.Add(a, uint32(i)+108))
	G = m.T0[F].(func(*base.Module, int32, int32) int32)(m, i, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn8643(m *base.Module, l0 int32) {
	a := m.M
	var k, l, b, c, n, o, p, d, q, r, s, e, t, u, v, f int32
	var w, x, g, y, z, h, A, B, i, C, D, j, E, F, G int32
	_ = o
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto b
	}
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+860)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+704))
	if c != 0 {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 0 {
		goto e
	}
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e != 0 {
		goto g
	}
h:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f != 0 {
		goto i
	}
j:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g != 0 {
		goto k
	}
l:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h != 0 {
		goto m
	}
n:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i != 0 {
		goto o
	}
p:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if j != 0 {
		goto q
	}
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
	G = m.G0
	m.G0 = G + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	n = *(*int32)(unsafe.Add(a, uint32(c)+108))
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, c, 1)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+704)) = 0
		goto d
	}
a:
	return
e:
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(q)+64))
	m.T0[r].(func(*base.Module, int32))(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto f
g:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+124))
	m.T0[u].(func(*base.Module, int32))(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto h
i:
	w = *(*int32)(unsafe.Add(a, _consts[70]))
	m.T0[w].(func(*base.Module, int32, int32))(m, f, b&1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto j
k:
	y = *(*int32)(unsafe.Add(a, _consts[70]))
	m.T0[y].(func(*base.Module, int32, int32))(m, g, b&1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	goto l
m:
	A = *(*int32)(unsafe.Add(a, _consts[70]))
	m.T0[A].(func(*base.Module, int32, int32))(m, h, b&1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	goto n
o:
	C = *(*int32)(unsafe.Add(a, _consts[70]))
	m.T0[C].(func(*base.Module, int32, int32))(m, i, b&1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 0
	goto p
q:
	E = *(*int32)(unsafe.Add(a, _consts[71]))
	m.T0[E].(func(*base.Module, int32))(m, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = 0
	goto r
}
func Fn8765(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, v, d, b, j, w, k, x, y, z, e, l, A, B, C, D int32
	var E, n, F, G, H, f, o, p, I, q, J, g, h, r, K, L int32
	var N, s, t, O, c, i, P int32
	u = m.G0
	m.G0 = u - 32
	v = m.G0
	if v < 0 {
		goto d
	}
	d = 1
	if l0 == 0 {
		c = d
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		c = d
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j == 0 {
		c = d
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if w == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	l = *(*int32)(unsafe.Add(a, uint32(e)+556))
	A = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(A) <= uint32(l1) {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	m.T0[D].(func(*base.Module, int32))(m, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(j)+128))
	F = *(*int32)(unsafe.Add(a, uint32(n)+556))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	m.T0[G].(func(*base.Module, int32))(m, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = 0
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if o == f {
		c = f
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if p == 0 {
		goto g
	}
	g = p
h:
	h = l1 * 24
	r = g + h
	K = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if K == 1 {
		goto i
	}
	s = g
j:
	t = 1
	*(*int32)(unsafe.Add(a, uint32(h+s)+8)) = t
	O = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*uint8)(unsafe.Add(a, uint32(O+h)+16)) = uint8(t)
	c = f
b:
	i = c
c:
	P = m.G0
	m.G0 = P + 32
	return i
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	x = *(*int32)(unsafe.Add(a, uint32(k)+556))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	m.T0[y].(func(*base.Module, int32, int32, int32, int32))(m, k, 2030, 9209277, 8918484)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		i = 1
		goto c
	}
a:
	return 0
f:
	B = *(*int32)(unsafe.Add(a, uint32(l)+4))
	m.T0[B].(func(*base.Module, int32, int32, int32, int32))(m, e, 2034, 9209277, 8617342)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	i = 1
	goto c
g:
	I = *(*int32)(unsafe.Add(a, _consts[72]))
	q = m.T0[I].(func(*base.Module, int32, int32) int32)(m, o, 24)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	g = q
	goto h
i:
	Fn11796(m, r)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+36))
	s = N
	goto j
}
func Fn8834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, l, n, e, f, b, o, p, q, r, d, s, g, c, h, t int32
	var i, u, v, w, x, j, y, z, A, B, C, D, E, F, G int32
	_, _, _ = v, y, C
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 != 0 {
		goto e
	}
	e = 2
f:
	f = 0
	b = Fn9264(m, n+7, 9225977, e, f, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if b == 0 {
		goto g
	}
	if l2 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, _consts[73]))
	if d == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[74]))
	g = 24
	c = s + d*g - g
	h = d
h:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if t == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if u != b {
		goto c
	}
	v = 25636524
	w = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = 0
	Fn11307(m, 25636484, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = w
	Fn27978(m, i)
	a = m.M
b:
	y = 25636480
	z = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, _consts[76])) = 0
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	C = Fn11311(m, 25636440, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = z
	E = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn9438(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
i:
	G = m.G0
	m.G0 = G + 32
	return b
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	e = 2050
	goto f
a:
	return 0
g:
	p = *(*int32)(unsafe.Add(a, uint32(l4)+556))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m.T0[q].(func(*base.Module, int32, int32, int32, int32))(m, l4, 2002, 9209277, 8752469)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto i
c:
	j = h - 1
	if j != 0 {
		c = c - 24
		h = j
		goto h
	}
	goto b
	goto b
}
func Fn8998(m *base.Module, l0 int32) int32 {
	a := m.M
	var U, y, e, f, V, W, X, Y, Z, aa, b, z, ab, ac, o, p int32
	var ad, A, q, B, g, h, ae, C, af, ag, D, r, E, s, i, F int32
	var ah, ai, aj, ak, al, c, G, am, an, t, u, ao, H, v, I, j int32
	var k, ap, J, aq, ar, K, w, L, x, l, N, O, as, n, P, at int32
	var Q, au, av, aw, ax, R, S, ay, az, T, d int32
	_, _, _, _ = aa, ab, al, am
	U = m.G0
	y = 16
	e = U - y
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l0
	f = -1
	V = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if V&y == 0 {
		d = f
		goto a
	}
	W = *(*int32)(unsafe.Add(a, _consts[78]))
	if W == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, _consts[79]))
	if X == 0 {
		goto e
	}
	Fn8979(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Fn8924(m, 8703817, 1, 8518857, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	d = f
a:
	m.G0 = e + 16
	return d
e:
	if l0 == 0 {
		d = f
		goto a
	}
	aa = 25633936
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if z == 0 {
		goto l
	}
	o = z
m:
	p = *(*int32)(unsafe.Add(a, _consts[80]))
	ad = *(*int32)(unsafe.Add(a, _consts[81]))
	A = *(*int32)(unsafe.Add(a, uint32(p+(ad|o)<<2)))
	if A == -1 {
		goto n
	}
	q = A + p
	B = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if B == b {
		s = q
		goto f
	}
	g = q
	h = B
o:
	ae = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if ae != o {
		goto c
	}
	if h == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+12))
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if C != af {
		goto c
	}
	ag = Fn27942(m, h+16, b+16, C)
	a = m.M
	if ag == 0 {
		s = g
		goto f
	}
c:
	D = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if D == -1 {
		goto p
	}
	r = D + p
	E = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if E != b {
		g = r
		h = E
		goto o
	}
	s = r
f:
	i = s
g:
	if i != 0 {
		goto q
	}
r:
	al = 25633980
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if G == 0 {
		goto s
	}
	t = G
t:
	u = *(*int32)(unsafe.Add(a, _consts[82]))
	ao = *(*int32)(unsafe.Add(a, _consts[83]))
	H = *(*int32)(unsafe.Add(a, uint32(u+(ao|t)<<2)))
	if H == -1 {
		goto u
	}
	v = H + u
	I = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if I == c {
		x = v
		goto h
	}
	j = v
	k = I
v:
	ap = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if ap != t {
		goto d
	}
	if k == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if J != aq {
		goto d
	}
	ar = Fn27942(m, k+16, c+16, J)
	a = m.M
	if ar == 0 {
		x = j
		goto h
	}
d:
	K = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if K == -1 {
		goto w
	}
	w = K + u
	L = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if L != c {
		j = w
		k = L
		goto v
	}
	x = w
h:
	l = x
i:
	if l == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if O == 0 {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(N)+16))
	n = as
	P = O << 4
x:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(n+8))))
	if at != 0 {
		goto y
	}
k:
	R = 16
	S = P - R
	if S != 0 {
		n = n + R
		P = S
		goto x
	}
j:
	ay = Fn11746(m, 25633856, e+12)
	a = m.M
	az = m.ExcPending
	if az == 0 {
		T = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(T)+8)) = ay
		*(*int32)(unsafe.Add(a, _consts[78])) = T
		d = 0
		goto a
	}
b:
	return 0
l:
	ab = Fn11765(m, b)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = ac
	goto m
n:
	i = 0
	goto g
p:
	i = 0
	goto g
q:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	aj = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, F+16, ah)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if aj != 0 {
		d = f
		goto a
	}
	goto r
s:
	am = Fn11765(m, c)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = an
	goto t
u:
	l = 0
	goto i
w:
	l = 0
	goto i
y:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	au = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	aw = m.T0[av].(func(*base.Module, int32, int32) int32)(m, Q+16, au)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	if aw != 0 {
		d = f
		goto a
	}
	goto k
	goto k
}
func Fn9081(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, r, s, t, u, c, g, h, v, p, w, C, x, i, j int32
	var y, k, l, d, n, z, e, o, D, E, A, F, G, H, B, q int32
	var I int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	r = base.B2i32(f == 0)
	if f == 0 {
		goto c
	}
	s = l2 & 255
	if f == s {
		e = b
		o = r
		goto a
	}
	t = b
	u = f
d:
	c = t + 1
	g = u & 255
	switch g - 34 {
	case 0, 5:
		goto e
	default:
		d = c
	}
f:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	z = base.B2i32(n == 0)
	if n == 0 {
		e = d
		o = z
		goto a
	}
	if n != s {
		t = d
		u = n
		goto d
	}
	e = d
	o = z
a:
	if o != 0 {
		goto g
	}
	G = Fn9495(m, b, e-b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto h
	}
	B = e - 1
i:
	q = B + 1
	I = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if I == l2&255 {
		B = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	return G
c:
	e = b
	o = r
	goto a
e:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	v = base.B2i32(h == 0)
	if h == 0 {
		k = c
		l = v
		goto b
	}
	if h == g {
		k = c
		l = v
		goto b
	}
	p = c
	w = h
j:
	if w&255 == 92 {
		goto k
	}
l:
	x = 1
m:
	i = x + p
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	y = base.B2i32(j == 0)
	if j == 0 {
		k = i
		l = y
		goto b
	}
	if j != g {
		p = i
		w = j
		goto j
	}
	k = i
	l = y
b:
	d = k + base.B2i32(l == 0)
	goto f
k:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if C == g {
		x = 2
		goto m
	}
	goto l
g:
	D = Fn9494(m, b)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		A = *(*int32)(unsafe.Add(a, uint32(l1)))
		F = Fn27955(m, A)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l1))) = F + A
		return D
	}
h:
	return 0
}
func Fn9116(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, i, f, w, x, y, b, n, c, z, j, k, g, A, B, C int32
	var d, o, D, E, p, F, q, r, s, t, e, h, G, H, I, l int32
	var J, K, L, N int32
	var u int64
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if v&2 != 0 {
		goto f
	}
	x = Fn9493(m, 1, 12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	b = x
g:
	if b == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n <= 0 {
		goto i
	}
	c = n
j:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	j = int32(uint32(z&2) >> 1)
	if j != 0 {
		goto k
	}
	B = Fn9493(m, 1, 48)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = B
l:
	if d != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	p = E & 2
	if d == 0 {
		goto o
	}
	if p != 0 {
		goto p
	}
	H = Fn9493(m, c, 8)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	l = H
q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	if l == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	return 0
f:
	i = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(12)))
	f = Fn27977(m, i)
	a = m.M
	if f == 0 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f-4))))
	if w&3 == 0 {
		goto b
	}
	if i == 0 {
		goto b
	}
	base.MemoryFill(m, f, int32(0), i)
b:
	b = f
	goto g
a:
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	return -1
i:
	c = 64
	goto j
k:
	k = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(48)))
	g = Fn27977(m, k)
	a = m.M
	if g == 0 {
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g-4))))
	if A&3 == 0 {
		goto c
	}
	if k == 0 {
		goto c
	}
	base.MemoryFill(m, g, int32(0), k)
c:
	d = g
	goto l
m:
	if c <= 0 {
		goto s
	}
	o = c
t:
	Fn11252(m, d, o, 0, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+44)) = uint8(j)
	goto n
s:
	o = 64
	goto t
o:
	if p != 0 {
		goto u
	}
	Fn9438(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	return -1
u:
	Fn27978(m, b)
	a = m.M
	goto v
p:
	q = 8
	r = 0
	if c == r {
		e = r
		goto e
	}
	u = base.I64_extend_i32_u(c) * base.I64_extend_i32_u(q)
	s = base.I32_wrap_i64(u)
	if uint32(c|q) < 65536 {
		e = s
		goto e
	}
	if base.I32_wrap_i64(int64(uint64(u)>>32)) != 0 {
		goto w
	}
	t = s
x:
	e = t
e:
	h = Fn27977(m, e)
	a = m.M
	if h == 0 {
		goto d
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h-4))))
	if G&3 == 0 {
		goto d
	}
	if e == 0 {
		goto d
	}
	base.MemoryFill(m, h, int32(0), e)
d:
	l = h
	goto q
w:
	t = -1
	goto x
r:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9131(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if L&2 != 0 {
		goto y
	}
	Fn9438(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	return -1
y:
	Fn27978(m, b)
	a = m.M
	goto z
}
func Fn9149(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, c, l, f, g, n, h, w, o, b, x, p, y, i, z, A int32
	var j, B, C, D, E, d, q, F, r, s, G, H, I, t, J, e int32
	var u, K, k int32
	v = m.G0
	c = v - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, _consts[84]))
	if l != 0 {
		goto d
	}
	f = 25634880
e:
	g = Fn27955(m, l0)
	a = m.M
	n = Fn11250(m, f, l0, g)
	a = m.M
	if n == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	t = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if t != 0 {
		k = t
		goto c
	}
g:
	e = 9274260
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	u = 0
	Fn8924(m, u, 2, e, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	k = u
c:
	m.G0 = c + 16
	return k
d:
	f = l
	goto e
f:
	h = 9274299
	w = Fn27955(m, l0)
	a = m.M
	o = Fn27943(m, l0, 46, w+1)
	a = m.M
	if o == 0 {
		e = h
		goto b
	}
	b = Fn9488(m, 1, g, 3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	p = g + 1
	if p != 0 {
		goto h
	}
i:
	if b == 0 {
		goto j
	}
	i = b + (o - l0)
k:
	z = 42
	*(*uint16)(unsafe.Add(a, uint32(i)+1)) = uint16(z)
	A = Fn27955(m, b)
	a = m.M
	j = Fn11250(m, f, b, A)
	a = m.M
	if j != 0 {
		goto l
	}
	d = 0
m:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(q)
	F = Fn27955(m, b)
	a = m.M
	r = Fn27943(m, b, 46, F+1)
	a = m.M
	if d != 0 {
		goto n
	}
	s = r
o:
	if s != 0 {
		i = r
		goto k
	}
	Fn9438(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if d != 0 {
		k = d
		goto c
	}
	if j == 0 {
		e = h
		goto b
	}
	goto g
a:
	return 0
h:
	base.MemoryCopy(m, b, l0, p)
	goto i
j:
	Fn9438(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = h
	goto b
l:
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = D
	goto m
n:
	s = q
	goto o
}
func Fn9159(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, g, h, i, j, w, k, l, x, n, c, y, o, d, z int32
	var p, A, q, B, C, D, r, s, t, f, u, v, E int32
	if l2 != 4097 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+48))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if g != 0 {
		goto c
	}
	h = 0
d:
	i = *(*int32)(unsafe.Add(a, uint32(b+h)))
	if uint32(e) < uint32(i) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v == 0 {
		goto a
	}
	Fn9438(m, v)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
a:
	return -1
c:
	h = 76
	goto d
e:
	j = b + 48
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if g != 0 {
		goto f
	}
	n = e
g:
	c = *(*int32)(unsafe.Add(a, uint32(w+n<<2)))
	y = Fn27955(m, c)
	a = m.M
	o = Fn27943(m, c, 47, y+1)
	a = m.M
	if o != 0 {
		goto h
	}
	d = c
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if z&1 != 0 {
		goto j
	}
	r = e
k:
	*(*int32)(unsafe.Add(a, uint32(j))) = r + 1
	s = 4095
	t = Fn27955(m, d)
	a = m.M
	if uint32(s) <= uint32(t) {
		goto l
	}
	f = t
m:
	if f != 0 {
		goto n
	}
o:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[85]))) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(l1+f))) = uint8(u)
	return 4097
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k != 0 {
		goto p
	}
	l = j
q:
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	n = x
	goto g
p:
	l = k + e<<2
	goto q
h:
	d = o + 1
	goto i
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p != 0 {
		goto r
	}
s:
	q = d - base.B2i32(1 < d-c) - c
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	B = Fn9495(m, c, q)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	D = *(*int32)(unsafe.Add(a, uint32(b)+48))
	r = D
	goto k
r:
	Fn9438(m, p)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		goto s
	}
b:
	return 0
l:
	f = s
	goto m
n:
	base.MemoryCopy(m, l1, d, f)
	goto o
}
func Fn9183(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, r, b, e, s, j, t, k, u, l, g, v, w, x, y, c int32
	var f, z, n, d, A, o, p, B, C, D, E, F, q, G, h int32
	_ = F
	i = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	e = b + 12
	if e != 0 {
		goto e
	}
f:
	if l0 == 0 {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if s == 0 {
		goto c
	}
	j = Fn9047(m, l0, 8629387, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if j != -1 {
		c = j
		goto b
	}
	k = 0
	Fn8924(m, k, 8, 8395776, k)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	l = -1
	g = Fn9045(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if g == 0 {
		c = l
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if w == 0 {
		c = l
		goto b
	}
	x = Fn9047(m, g, 8629387, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = x
b:
	if c == -1 {
		h = i
		goto d
	}
	f = Fn9470(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = 0
	base.MemoryFill(m, f, n, int32(168))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 34359738400
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	d = Fn9228(m, 25491440, f, n, 8993328)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if d != 0 {
		goto g
	}
	F = Fn12021(m, c)
	a = m.M
	q = 0
	Fn8924(m, q, 2, 8700671, q)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = 0
d:
	m.G0 = b + 16
	return h
e:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto f
a:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 25491428
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	B = *(*int32)(unsafe.Add(a, uint32(p)+12))
	C = Fn9495(m, p+16, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = C
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 8
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = E
	h = d
	goto d
}
func Fn9231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, b, i, u, e, P, j, v, w, g, n, f, o, h, p, Q int32
	var x, R, S, y, T, z, A, c, U, V, W, X, q, B, r, C int32
	var k, D, E, Y, F, G, H, d, s, I, t, J, l, K, L, Z int32
	var aa int32
	var N int64
	O = m.G0
	b = O - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	if l1 != 0 {
		goto g
	}
h:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if w == 0 {
		goto i
	}
	n = w
	o = b + 16
	p = b + 8
	g = n
	f = o
	h = p
j:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == Q {
		goto k
	}
	x = 0
l:
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	y = m.T0[S].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, g, f, h, x, l3)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if y != 2 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	z = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if z != 0 {
		n = z
		o = h
		p = f
		g = n
		f = o
		h = p
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if A == 0 {
		goto b
	}
	c = A
n:
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	W = Fn9239(m, l0, U, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W < 0 {
		goto o
	}
p:
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if q != 0 {
		goto q
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if C == 0 {
		k = r
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = r
	k = r
d:
	if k == 0 {
		goto r
	}
	E = k
s:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = q
t:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	Fn9147(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if F != 0 {
		c = F
		goto n
	}
b:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.G0 = b + 32
	return aa
g:
	i = b + 16
	u = 0
	e = Fn9144(m, l0, l1, l2, u, u)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if e != j {
		goto u
	}
v:
	goto h
a:
	return 0
u:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	if j != 0 {
		goto w
	}
	v = i
x:
	*(*int32)(unsafe.Add(a, uint32(v))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e
	goto v
w:
	v = j
	goto x
c:
	d = *(*int32)(unsafe.Add(a, uint32(H)))
	if d == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if s != 0 {
		goto y
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if J == 0 {
		l = t
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = t
	l = t
e:
	if l == 0 {
		goto z
	}
	L = l
A:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = s
B:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	Fn9147(m, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = -1
	H = G
	goto c
i:
	G = b + 16
	goto f
k:
	x = b + 28
	goto l
m:
	switch y {
	case 0:
		G = f
		goto f
	case 1:
		H = f
		goto c
	default:
		goto b
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = -1
	goto p
q:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(q))) = B
	k = B
	goto d
r:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if D == 0 {
		goto t
	}
	E = D
	goto s
y:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(s))) = I
	l = I
	goto e
z:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if K == 0 {
		goto B
	}
	L = K
	goto A
}
func Fn9283(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, Q, R, S, T, c, z, U, V, p, q, W, A, r, B int32
	var f, g, X, C, Y, Z, D, s, E, t, h, aa, ab, i, F, j int32
	var d, G, ac, ad, u, v, ae, H, w, I, k, l, af, J, ag, ah int32
	var K, x, L, y, n, ai, aj, N, O, ak, al, am, an, ao, ap, aq int32
	var ar, P, as, o int32
	_, _, _, _ = T, U, ac, am
	e = m.G0
	b = e + -64
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e + -4
	R = Fn9560(m, Q, 9051863, e+-16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != -1 {
		goto j
	}
k:
	m.G0 = b - -64
	return
a:
	return
j:
	T = 25634944
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z == 0 {
		goto l
	}
	p = z
m:
	q = *(*int32)(unsafe.Add(a, _consts[86]))
	W = *(*int32)(unsafe.Add(a, _consts[87]))
	A = *(*int32)(unsafe.Add(a, uint32(q+(W|p)<<2)))
	if A == -1 {
		goto n
	}
	r = A + q
	B = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if B == c {
		t = r
		goto e
	}
	f = r
	g = B
o:
	X = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if X != p {
		goto b
	}
	if g == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if C != Y {
		goto b
	}
	Z = Fn27942(m, g+16, c+16, C)
	a = m.M
	if Z == 0 {
		t = f
		goto e
	}
b:
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if D == -1 {
		goto p
	}
	s = D + q
	E = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if E != c {
		f = s
		g = E
		goto o
	}
	t = s
e:
	h = t
f:
	if h == 0 {
		goto q
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	F = *(*int32)(unsafe.Add(a, _consts[88]))
	if F != 0 {
		goto r
	}
	j = 25634944
s:
	if j != 25634944 {
		goto t
	}
u:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj + 16
	N = 0
	O = 8
	Fn9215(m, i, N, O, O, N, 47, 8805464, e+-48)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	o = 3
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = o
	goto k
l:
	U = Fn11765(m, c)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = V
	goto m
n:
	h = 0
	goto f
p:
	h = 0
	goto f
q:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 16
	Fn9212(m, 8874233, 0, 8, 42, 8805424, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	o = 2
	goto c
g:
	al = *(*int32)(unsafe.Add(a, uint32(b)+60))
	am = Fn9258(m, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ap = Fn9257(m, ao, i)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != -1 {
		o = 3
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 16
	P = 2
	Fn9215(m, i, 0, 8, P, 1, 47, 8602560, e+-32)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	o = P
	goto c
r:
	j = F
	goto s
t:
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if G == 0 {
		goto v
	}
	u = G
w:
	v = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(j)+12))
	H = *(*int32)(unsafe.Add(a, uint32(v+(ae|u)<<2)))
	if H == -1 {
		goto x
	}
	w = H + v
	I = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if I == d {
		y = w
		goto h
	}
	k = w
	l = I
y:
	af = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if af != u {
		goto d
	}
	if l == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if J != ag {
		goto d
	}
	ah = Fn27942(m, l+16, d+16, J)
	a = m.M
	if ah == 0 {
		y = k
		goto h
	}
d:
	K = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if K == -1 {
		goto z
	}
	x = K + v
	L = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if L != d {
		k = x
		l = L
		goto y
	}
	y = x
h:
	n = y
i:
	if n == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if ai != i {
		goto g
	}
	goto u
v:
	ac = Fn11765(m, d)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	u = ad
	goto w
x:
	n = 0
	goto i
z:
	n = 0
	goto i
}
func Fn9297(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, n, o, e, p, q, c, b, r, g, f, h, s, t, u, v int32
	var w, x, i, y, z, A, B, C, D, j, k, E, d, F int32
	_ = u
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = Fn9569(m, l2, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto d
	}
	if l1 != 0 {
		goto e
	}
	Fn9596(m, l2, 8435126, 7)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
f:
	B = *(*int32)(unsafe.Add(a, _consts[23]))
	if B != 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(a, uint32(D)+188))
	if j != 0 {
		goto h
	}
b:
	return
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	return
e:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = p + 1
	q = m.G0
	c = q - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	b = Fn9485(m, 24)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 7
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	base.MemoryCopy(m, b+16, int32(8435126), g)
	*(*uint8)(unsafe.Add(a, uint32(b+23))) = uint8(f)
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = *(*int32)(unsafe.Add(a, uint32(h)+20))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	u = m.T0[t].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, b, c, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if w&64 != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	i = x - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	Fn9438(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	Fn11796(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.G0 = c + 16
	goto f
g:
	Fn11796(m, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	return
h:
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	E = *(*int32)(unsafe.Add(a, uint32(k)+16))
	d = 0
	Fn10032(m, j, k, E, d, d, d, d, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9353(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, u, R, v, w, b, f, S, T, U, c, d, x, y, V, z int32
	var W, X, j, k, Y, A, l, B, g, h, Z, C, aa, ab, D, n int32
	var E, o, p, F, ac, ad, ae, G, af, H, ag, I, J, i, ah, ai int32
	var K, q, r, e, L, aj, N, O, ak, al, am, an, ao, ap, aq, ar int32
	var s, as, P, at, Q int32
	var au, av int64
	_ = W
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if u != 0 {
		goto j
	}
k:
	return
j:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	v = t
	w = u
	b = R
	f = t
l:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if S&4 != 0 {
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+20))
	U = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c = T
	d = U
	x = f
	y = b + 24
n:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if V == 0 {
		goto a
	}
	if c != 0 {
		goto o
	}
	F = 0
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if ac&4 != 0 {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	I = *(*int32)(unsafe.Add(a, uint32(H+(ag|d)<<2)))
	if I == -1 {
		q = F
		goto d
	}
	J = I
q:
	i = J + H
	ah = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ah != d {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if ai != 0 {
		goto f
	}
	r = i
g:
	e = r
r:
	if e == 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if L != aj {
		goto a
	}
	switch L - 5 {
	case 0:
		goto s
	default:
	case 2:
		goto t
	}
	am = Fn11682(m, b, e)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if am != 0 {
		goto c
	}
a:
	Q = w - 1
	if Q != 0 {
		v = c
		w = Q
		b = y
		f = x
		goto l
	}
	goto k
m:
	c = v
	d = f
	x = f + 1
	y = b + 16
	goto n
o:
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z == 0 {
		goto u
	}
	j = z
v:
	k = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	A = *(*int32)(unsafe.Add(a, uint32(k+(Y|j)<<2)))
	if A == -1 {
		goto w
	}
	l = A + k
	B = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if B == c {
		o = l
		goto h
	}
	g = l
	h = B
x:
	Z = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if Z != j {
		goto e
	}
	if h == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if C != aa {
		goto e
	}
	ab = Fn27942(m, h+16, c+16, C)
	a = m.M
	if ab == 0 {
		o = g
		goto h
	}
e:
	D = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if D == -1 {
		goto y
	}
	n = D + k
	E = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if E != c {
		g = n
		h = E
		goto x
	}
	o = n
h:
	p = o
i:
	e = p
	goto r
u:
	W = Fn11765(m, c)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = X
	goto v
w:
	p = 0
	goto i
y:
	p = 0
	goto i
d:
	r = q
	goto g
p:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(d) < uint32(ad) {
		goto z
	}
A:
	r = 0
	goto g
z:
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	G = ae + d<<4
	af = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if af != 0 {
		q = G
		goto d
	}
	goto A
B:
	q = F
	goto d
f:
	K = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if K != -1 {
		J = K
		goto q
	}
	goto B
c:
	if c != 0 {
		goto C
	}
	aq = Fn11299(m, l0, d, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	s = aq
D:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if as == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	at = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = at + 1
	goto a
s:
	au = *(*int64)(unsafe.Add(a, uint32(b)))
	av = *(*int64)(unsafe.Add(a, uint32(e)))
	if au != av {
		goto a
	}
	goto c
t:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if N == O {
		goto c
	}
	ak = Fn11340(m, N, O, 7279, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	if ak == 0 {
		goto c
	}
	goto a
b:
	return
C:
	ao = Fn11284(m, l0, c, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	s = ao
	goto D
}
func Fn9381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, L, N, O, v, P, w, d, Q, R, S, T, x, e, b, U int32
	var V, W, X, Y, y, Z, z, A, aa, ab, f, g, B, ac, h, ad int32
	var C, ae, af, ag, ah, c, D, E, ai, aj, q, r, ak, F, s, G int32
	var i, j, al, H, am, an, I, t, J, u, k, l, ao, ap, n, aq int32
	var K, o int32
	_, _ = W, ai
	p = 0
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+26)))
	if L != 1 {
		goto k
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+25)))
	if N != 0 {
		goto f
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if O&16 != 0 {
		goto f
	}
	w = l0 + 12
l:
	d = *(*int32)(unsafe.Add(a, uint32(w)))
	if d == 0 {
		goto m
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if Q&2 != 0 {
		goto n
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = S + T<<4
o:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = *(*int32)(unsafe.Add(a, uint32(x)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if U&8 == 0 {
		goto g
	}
	if e != 0 {
		goto p
	}
q:
	W = 25636348
	X = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = e
	Y = m.G0
	y = Y - 16
	m.G0 = y
	Z = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if Z != 0 {
		goto r
	}
s:
	A = 0
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if aa != 0 {
		c = A
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ab == 0 {
		c = A
		goto a
	}
	c = -1
a:
	m.G0 = y + 16
	*(*int32)(unsafe.Add(a, _consts[89])) = X
	if 2 <= uint32(c+1) {
		n = c
		goto b
	}
	o = p
c:
	return o
k:
	return 0
f:
	v = *(*int32)(unsafe.Add(a, uint32(l3)))
	if v < 0 {
		o = p
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	w = P + v*24 + 20
	goto l
m:
	return 0
n:
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = R
	goto o
b:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if aq&16 != 0 {
		goto t
	}
	K = n
u:
	o = K
	goto c
g:
	D = d + 88
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if E == 0 {
		goto v
	}
	q = E
w:
	r = *(*int32)(unsafe.Add(a, uint32(D)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(D)+12))
	F = *(*int32)(unsafe.Add(a, uint32(r+(ak|q)<<2)))
	if F == -1 {
		goto x
	}
	s = F + r
	G = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if G == b {
		u = s
		goto h
	}
	i = s
	j = G
y:
	al = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if al != q {
		goto d
	}
	if j == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)+12))
	am = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if H != am {
		goto d
	}
	an = Fn27942(m, j+16, b+16, H)
	a = m.M
	if an == 0 {
		u = i
		goto h
	}
d:
	I = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if I == -1 {
		goto z
	}
	t = I + r
	J = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if J != b {
		i = t
		j = J
		goto y
	}
	u = t
h:
	k = u
i:
	if k == 0 {
		goto A
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	ao = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if ao == e {
		n = l
		goto b
	}
	if e != 0 {
		goto B
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if ap&1 == 0 {
		o = p
		goto c
	}
	n = l
	goto b
p:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if V&8 == 0 {
		goto g
	}
	goto q
C:
	f = *(*int32)(unsafe.Add(a, uint32(z)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if g&14 == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, _consts[89]))
	if B == 0 {
		goto D
	}
	h = B
E:
	ad = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if ad == h {
		goto e
	}
	if g&8 != 0 {
		goto F
	}
G:
	if g&4 != 0 {
		goto H
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)+32))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+20))
	ah = Fn11543(m, ag, h)
	a = m.M
	if ah == 0 {
		goto j
	}
e:
	c = f
	goto a
r:
	z = Fn11323(m, d+88, b)
	a = m.M
	if z != 0 {
		goto C
	}
	goto s
j:
	c = -1
	goto a
D:
	ac = Fn10026(m)
	a = m.M
	h = ac
	goto E
F:
	C = Fn11542(m, h, d, b)
	a = m.M
	if C != 0 {
		goto I
	}
	if g&1 != 0 {
		goto e
	}
	goto G
I:
	c = C
	goto a
H:
	ae = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if ae != d {
		c = 0
		goto a
	}
	goto j
v:
	ai = Fn11765(m, b)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = aj
	goto w
x:
	k = 0
	goto i
z:
	k = 0
	goto i
A:
	return 0
B:
	return 0
t:
	K = 0
	goto u
}
func Fn9686(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, q, r, d, s, e, i, t, j, u, v, f, k, b, l, w int32
	var x, y, z, g, n, h, o, A, p, B int32
	c = 0
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < c {
		goto c
	}
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if d&128 != 0 {
		goto d
	}
	if d&65535 == 3 {
		goto e
	}
	f = int32(uint32(d)>>8) & 255
	if f == 0 {
		goto b
	}
	k = f & 3
	if 1024 <= uint32(d&65535) {
		goto f
	}
	n = c
g:
	h = n<<2 + l0 + 8
	o = k
h:
	m.T0[l1].(func(*base.Module, int32, int32))(m, h, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	p = o - 1
	if p != 0 {
		h = h + 4
		o = p
		goto h
	}
b:
	B = m.G0
	m.G0 = B + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if s == 0 {
		goto b
	}
	e = l0 + 12
	i = c
i:
	m.T0[l1].(func(*base.Module, int32, int32))(m, e, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = i + 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(j) < uint32(u) {
		e = e + 4
		i = j
		goto i
	}
	goto b
a:
	return
e:
	m.T0[l1].(func(*base.Module, int32, int32))(m, l0+16, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
f:
	b = l0 + 20
	l = c
j:
	m.T0[l1].(func(*base.Module, int32, int32))(m, b-12, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.T0[l1].(func(*base.Module, int32, int32))(m, b-8, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.T0[l1].(func(*base.Module, int32, int32))(m, b-4, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.T0[l1].(func(*base.Module, int32, int32))(m, b, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = l + 4
	if f&252 != g {
		b = b + 16
		l = g
		goto j
	}
	if k == 0 {
		goto b
	}
	n = g
	goto g
}
func Fn9753(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, t, u, v, w, x, y, g, h, z, d, i, j, b, A, B int32
	var C, k, l, e, n, D, E, c, o, F, G, H, I, p, q, J int32
	var K, r, L, s, N int32
	f = 0
	t = m.G0
	m.G0 = t - 32
	u = m.G0
	if u < f {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+24))
	x = Fn11256(m, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if h != 0 {
		goto d
	}
e:
	N = m.G0
	m.G0 = N + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
d:
	z = *(*int32)(unsafe.Add(a, uint32(g)+16))
	d = f
	i = f
	j = h
	b = z
f:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if A&4 != 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+20))
	C = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k = C
	l = d
	e = B
	n = b + 24
h:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch D {
	case 0:
		goto a
	default:
		c = b
	case 10:
		goto i
	}
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		goto k
	}
	H = Fn11299(m, o, k, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	p = H
l:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if J == 7 {
		goto m
	}
	if q&255 == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = L + 1
a:
	s = j - 1
	if s != 0 {
		d = l
		i = e
		j = s
		b = n
		goto f
	}
	goto e
g:
	k = d
	l = d + 1
	e = i
	n = b + 16
	goto h
i:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	c = E + 8
	goto j
k:
	F = Fn11284(m, o, e, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	p = F
	goto l
m:
	if q&255 == 0 {
		goto a
	}
	Fn9753(m, p, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn9772(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, d, u, g, v, w, x, h, y, i, z, A, e, c, B int32
	var C, j, D, k, E, l, n, o, F, p, q, r, f, s, G int32
	t = m.G0
	b = t - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if u == 6 {
		e = l1
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	if g&65280 != 0 {
		goto e
	}
	h = g
f:
	if h&255 == 6 {
		goto g
	}
	i = Fn9554(m, b, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if i != 0 {
		e = b
		c = i
		goto b
	}
	Fn9530(m, 1, 4, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	s = b
h:
	Fn11796(m, s)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
i:
	m.G0 = b + 16
	return
b:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if B&32 == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[90]))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(C) <= uint32(int32(uint32(j-1)>>2)) {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[56]))
	k = *(*int32)(unsafe.Add(a, uint32(D+j)))
	if k == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if E&11 == 8 {
		goto j
	}
	l = 2
k:
	f = l
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	if e != b {
		goto i
	}
	s = e
	goto h
e:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = w + 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	h = x
	goto f
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	e = b
	c = y
	goto b
a:
	return
c:
	n = 2
	o = Fn10037(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if o == 0 {
		f = n
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if p&8 == 0 {
		f = n
		goto d
	}
	q = 3
	if p&q != 0 {
		goto l
	}
	r = q
m:
	f = r
	goto d
j:
	l = 3
	goto k
l:
	r = 2
	goto m
}
func Fn9841(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, s, f, t, b, h, j, u, k, c, v, l, n, i, o, p int32
	var w, x, q, y, z, A, g, r, B, C, D, d int32
	_, _ = z, C
	e = 0
	s = m.G0
	f = s - 16
	m.G0 = f
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t == e {
		goto f
	}
	b = e
	h = l1 + 12
	j = e
g:
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	k = *(*int32)(unsafe.Add(a, uint32(u)+8))
	c = Fn9840(m, l0, k)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	if c == 0 {
		goto h
	}
	l = 7
	if c&l != 0 {
		goto i
	}
	n = 0
j:
	if n != 0 {
		g = 8895925
		goto a
	}
	i = b | c
	o = 96
	if i&o == o {
		goto k
	}
	switch l0 {
	case 0, 3:
		goto e
	default:
	}
d:
	if b&c == 0 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	q = 0
	y = *(*int32)(unsafe.Add(a, _consts[92]))
	z = Fn10001(m, y, q, 8895846, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	d = q
b:
	m.G0 = f + 16
	return d
f:
	d = e
	goto b
a:
	r = 0
	B = *(*int32)(unsafe.Add(a, _consts[92]))
	C = Fn9980(m, B, g, r)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	d = r
	goto b
m:
	g = 8878912
	goto a
c:
	return 0
h:
	d = 0
	goto b
i:
	n = b & l
	goto j
e:
	if b&7168 == 0 {
		goto d
	}
	if 1024 <= uint32(c) {
		g = 8895925
		goto a
	}
	goto d
k:
	switch l0 {
	case 0:
		g = 8390621
		goto a
	case 1:
		goto m
	default:
		goto d
	case 3:
		goto e
	}
l:
	p = j + 1
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(w) <= uint32(p) {
		d = i
		goto b
	}
	b = i
	h = h + 4
	j = p
	goto g
}
func Fn9910(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, g, c, h, d, p, e, f, q, r, i, s, j, b, t, u int32
	var v, w, k, l, n int32
	var x, y, z int64
	o = *(*int32)(unsafe.Add(a, _consts[93]))
	g = *(*int32)(unsafe.Add(a, _consts[94]))
	if uint32(l0) < uint32(g) {
		goto a
	}
	n = 0
b:
	*(*int32)(unsafe.Add(a, _consts[94])) = l0
	return n
a:
	c = o + l0*28
	h = g - l0
c:
	d = *(*int32)(unsafe.Add(a, _consts[95]))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c+24))))
	if p != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+68))
	w = *(*int32)(unsafe.Add(a, uint32(c+16)))
	k = v + w*28
e:
	l = h - 1
	if l != 0 {
		c = c + 28
		h = l
		goto c
	}
	n = k
	goto b
d:
	e = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = e + 1
	f = *(*int32)(unsafe.Add(a, _consts[96]))
	if uint32(e) < uint32(f) {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = f << 2
	r = *(*int32)(unsafe.Add(a, uint32(d)+68))
	i = Fn9486(m, r, f*112)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = i
	j = i
h:
	b = j + e*28
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = -1
	t = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	x = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	y = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	u = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	k = b
	goto e
f:
	q = *(*int32)(unsafe.Add(a, uint32(d)+68))
	j = q
	goto h
g:
	return 0
}
func Fn10203(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, o, p, q, b, r, s, f, t, g, u, v, h, i int32
	var w, x, y, j, k, z, l, n, A, B int32
	_, _ = u, x
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if d != o {
		b = 0
		goto a
	}
	if uint32(d) < 4 {
		b = 1
		goto a
	}
	p = Fn11682(m, c, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	b = p
a:
	r = *(*int32)(unsafe.Add(a, _consts[23]))
	if r != 0 {
		goto d
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if f != 18 {
		goto e
	}
	if b != 0 {
		goto f
	}
	u = 25491588
	v = *(*int32)(unsafe.Add(a, _consts[98]))
	h = v - 1
	*(*int32)(unsafe.Add(a, _consts[98])) = h
	i = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if h == 0 {
		goto g
	}
h:
	w = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if w != 1 {
		l = i
		goto b
	}
	n = i
i:
	A = Fn10119(m, l0, n)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		return A
	}
c:
	return 0
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	return s
b:
	return l
j:
	if b == 0 {
		goto k
	}
	x = 25491588
	y = *(*int32)(unsafe.Add(a, _consts[98]))
	j = y - 1
	*(*int32)(unsafe.Add(a, _consts[98])) = j
	k = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if j == 0 {
		goto l
	}
m:
	z = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if z == 1 {
		n = k
		goto i
	}
	l = k
	goto b
e:
	if f == 34 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b != 0 {
		goto n
	}
	g = 2
o:
	*(*int32)(unsafe.Add(a, uint32(l0+t)+8)) = g
	return l1 + 28
n:
	g = 3
	goto o
f:
	return l1 + 56
g:
	*(*int32)(unsafe.Add(a, _consts[98])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto h
k:
	return l1 + 56
l:
	*(*int32)(unsafe.Add(a, _consts[98])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto m
}
func Fn10209(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, o, p, q, b, r, s, f, t, g, u, v, h, i int32
	var w, x, y, j, k, z, l, n, A, B int32
	_, _ = u, x
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if d != o {
		b = 1
		goto a
	}
	if uint32(d) < 4 {
		b = 0
		goto a
	}
	p = Fn11682(m, c, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	b = p ^ 1
a:
	r = *(*int32)(unsafe.Add(a, _consts[23]))
	if r != 0 {
		goto d
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if f != 18 {
		goto e
	}
	if b != 0 {
		goto f
	}
	u = 25491588
	v = *(*int32)(unsafe.Add(a, _consts[98]))
	h = v - 1
	*(*int32)(unsafe.Add(a, _consts[98])) = h
	i = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if h == 0 {
		goto g
	}
h:
	w = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if w != 1 {
		l = i
		goto b
	}
	n = i
i:
	A = Fn10119(m, l0, n)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		return A
	}
c:
	return 0
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	return s
b:
	return l
j:
	if b == 0 {
		goto k
	}
	x = 25491588
	y = *(*int32)(unsafe.Add(a, _consts[98]))
	j = y - 1
	*(*int32)(unsafe.Add(a, _consts[98])) = j
	k = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if j == 0 {
		goto l
	}
m:
	z = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if z == 1 {
		n = k
		goto i
	}
	l = k
	goto b
e:
	if f == 34 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b != 0 {
		goto n
	}
	g = 2
o:
	*(*int32)(unsafe.Add(a, uint32(l0+t)+8)) = g
	return l1 + 28
n:
	g = 3
	goto o
f:
	return l1 + 56
g:
	*(*int32)(unsafe.Add(a, _consts[98])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto h
k:
	return l1 + 56
l:
	*(*int32)(unsafe.Add(a, _consts[98])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto m
}
func Fn10277(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, o, c, p, q, g, r, s, t, u, j, v, d, h, w, k int32
	var e, x, y, l, z, A, B, f, i, C, n, D, E int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if p == 0 {
		f = c
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if q == 10 {
		goto d
	}
	d = c
e:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = w
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if k&65280 != 0 {
		goto f
	}
g:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	l = y - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if A&-1008 != 0 {
		goto a
	}
	Fn11207(m, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
a:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	return E + 28
b:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	if n&65280 == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = D + 1
	goto a
d:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if r != 0 {
		goto i
	}
	j = g + 8
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if v == 0 {
		f = j
		goto b
	}
	d = j
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	Fn10100(m, c, b, 1, int32(uint32(t)>>31))
	a = m.M
	u = m.ExcPending
	if u == 0 {
		goto a
	}
c:
	return 0
f:
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = x + 1
	goto g
h:
	Fn11795(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn10291(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, b, e, v, H, c, l, h, I, n, o, f, w, p, x, q int32
	var y, r, z, A, B, s, J, C, t, D, E, i, K, d, L, N int32
	var O, P, Q, g, R, S, T, u, j, U, V, W, F, X, Y, Z int32
	var k int32
	G = m.G0
	b = G - 16
	m.G0 = b
	e = l1
f:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if v != 4 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	u = H
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	j = u
i:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if U&4 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(V) <= uint32(j) {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = W + j<<4
	X = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if X != 0 {
		k = F
		goto c
	}
e:
	Y = Fn11304(m, l0, j)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto d
	}
	k = Y
c:
	m.G0 = b + 16
	return k
j:
	k = 0
	goto c
k:
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	u = T
	goto h
b:
	R = Fn11289(m, l0, g)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto d
	}
	k = R
	goto c
l:
	O = Fn10090(m, l0, e, b, l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	switch O - 4 {
	case 0:
		goto k
	default:
		goto j
	case 2:
		goto m
	}
n:
	goto l
o:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	e = N + 8
	goto f
p:
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	l = int32(*(*int8)(unsafe.Add(a, uint32(c)+16)))
	if 57 < l {
		g = c
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l <= 47 {
		goto q
	}
r:
	n = c + 16
	o = b + 12
	f = 0
	w = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	p = base.B2i32(w == 45)
	x = n + p
	q = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	if base.B2i32(q == 48)&base.B2i32(2 <= uint32(h)) != 0 {
		d = f
		goto a
	}
	y = h - p
	if 10 < y {
		d = f
		goto a
	}
	if base.B2i32(y == 10)&base.B2i32(51 <= q) != 0 {
		d = f
		goto a
	}
	r = q - 48
	*(*int32)(unsafe.Add(a, uint32(o))) = r
	if w == 45 {
		goto s
	}
	z = 1
t:
	if h != z {
		goto u
	}
	i = r
v:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if K == 45 {
		goto w
	}
	if i < 0 {
		d = f
		goto a
	}
x:
	d = 1
a:
	if d == 0 {
		g = c
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = L
	goto i
g:
	switch v - 6 {
	case 0:
		goto p
	default:
		goto n
	case 4:
		goto o
	}
q:
	if l != 45 {
		g = c
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if uint32((I-58)&255) < 246 {
		g = c
		goto b
	}
	goto r
s:
	z = 2
	goto t
u:
	A = p ^ -1 + h
	B = r
	s = x + 1
y:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	C = (J - 48) & 255
	if 9 < uint32(C) {
		d = f
		goto a
	}
	t = B*10 + C
	*(*int32)(unsafe.Add(a, uint32(o))) = t
	D = 1
	E = A - D
	if E != 0 {
		A = E
		B = t
		s = s + D
		goto y
	}
	i = t
	goto v
w:
	if i-1 < 0 {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0 - i
	goto x
m:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	g = Q
	goto b
d:
	return 0
}
func Fn10804(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, b, h, q, r, s, t, c, u, v, f, w, i, x, j, y int32
	var z, A, B, d, e, C, k, l, D, n, E, F, G, H, I, o int32
	var J, g int32
	var K int64
	p = m.G0
	b = p - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = l0 + 4
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = Fn10116(m, h, r, b+12, s+t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	d = *(*int32)(unsafe.Add(a, uint32(B)+12))
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(e) <= 12 {
		goto f
	}
	k = e - 1
	l = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(l) <= uint32(k) {
		goto g
	}
	n = k
h:
	E = *(*int32)(unsafe.Add(a, uint32(d)+28))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E+n*20)+11)))
	if F&2 == 0 {
		goto b
	}
i:
	G = Fn10801(m, l0, l1, e, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = G
c:
	m.G0 = b + 16
	return g
a:
	return 0
e:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if w == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	j = x - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn11795(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
d:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = A
	goto c
b:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + I
	K = *(*int64)(unsafe.Add(a, uint32(o)))
	J = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(c))) = K
	g = l1 + 28
	goto c
f:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if int32(uint32(C)>>(uint(e<<1)%32))&64 != 0 {
		goto i
	}
	goto b
g:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if D&64 == 0 {
		goto b
	}
	n = l
	goto h
}
func Fn10858(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, g, p, b, h, i, q, j, d, k, r, s, e, t, u int32
	var c, v, w, x, y, z, A, f, B, C, l, D, E, F, G int32
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + p
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if h != 8 {
		goto e
	}
	j = b
f:
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e = r + s
	t = *(*int32)(unsafe.Add(a, uint32(d)+20))
	u = *(*int32)(unsafe.Add(a, uint32(t)+36))
	c = m.T0[u].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, k, 2, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if w != 15 {
		goto h
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if x == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+y)+8)) = 1
b:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = m.G0
	m.G0 = G + 32
	return F + 28
d:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10852(m, d, k, e, l1, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
h:
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if C&33554431 != 0 {
		goto j
	}
	l = 0
k:
	Fn10426(m, c, l, l1, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
c:
	Fn10314(m, b, g, l1, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
l:
	Fn10091(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto c
e:
	switch h {
	case 0:
		goto l
	default:
		goto c
	case 10:
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if q != 8 {
		goto c
	}
	j = i + 8
	goto f
a:
	return 0
i:
	Fn10426(m, c, 0, l1, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
j:
	l = f
	goto k
}
func Fn10926(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, l, n, o, p, q, r, s, t, c, f, u, g, d, h, v int32
	var i, e, w, x, j, y, z, k int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if l&2 != 0 {
		goto c
	}
	Fn11796(m, b+56)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn11796(m, b+72)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+5)))
	if s&16 != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	if i&65280 == 0 {
		goto b
	}
	e = h
e:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w + 1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 4
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	j = x + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if y != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	return 1
c:
	n = Fn10924(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return n
	}
a:
	return 0
d:
	Fn11863(m, 8, 8870686, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	if g&65280 != 0 {
		e = f
		goto e
	}
	goto b
f:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = l0 + z
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1
	goto g
}
func Fn11011(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, n, o, p, q, r, b, s, t, f, u, g, v, w, h int32
	var i, x, y, z, j, k, A, l, B, C, d int32
	_, _ = v, y
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if n == 7 {
		goto d
	}
	Fn11013(m, c, e, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	b = 0
e:
	s = *(*int32)(unsafe.Add(a, _consts[23]))
	if s != 0 {
		goto f
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if f != 18 {
		goto g
	}
	if b != 0 {
		goto h
	}
	v = 25491588
	w = *(*int32)(unsafe.Add(a, _consts[98]))
	h = w - 1
	*(*int32)(unsafe.Add(a, _consts[98])) = h
	i = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if h == 0 {
		goto i
	}
j:
	x = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if x == 1 {
		l = i
		goto b
	}
	d = i
c:
	return d
d:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = Fn11012(m, o, e, l0)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		b = p
		goto e
	}
a:
	return 0
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	return t
b:
	B = Fn10119(m, l0, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = B
	goto c
k:
	if b == 0 {
		goto l
	}
	y = 25491588
	z = *(*int32)(unsafe.Add(a, _consts[98]))
	j = z - 1
	*(*int32)(unsafe.Add(a, _consts[98])) = j
	k = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if j == 0 {
		goto m
	}
n:
	A = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if A != 1 {
		d = k
		goto c
	}
	l = k
	goto b
g:
	if f == 34 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b != 0 {
		goto o
	}
	g = 2
p:
	*(*int32)(unsafe.Add(a, uint32(l0+u)+8)) = g
	return l1 + 28
o:
	g = 3
	goto p
h:
	return l1 + 56
i:
	*(*int32)(unsafe.Add(a, _consts[98])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto j
l:
	return l1 + 56
m:
	*(*int32)(unsafe.Add(a, _consts[98])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto n
}
func Fn11019(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, e, c, o, p, q, r, s, b, t, u, f, v, g, w, x int32
	var h, i, y, z, A, j, k, B, l, C, D, d int32
	_, _ = w, z
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + n
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o == 7 {
		goto d
	}
	Fn11013(m, c, e, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	b = 0
e:
	t = *(*int32)(unsafe.Add(a, _consts[23]))
	if t != 0 {
		goto f
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if f != 18 {
		goto g
	}
	if b != 0 {
		goto h
	}
	w = 25491588
	x = *(*int32)(unsafe.Add(a, _consts[98]))
	h = x - 1
	*(*int32)(unsafe.Add(a, _consts[98])) = h
	i = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if h == 0 {
		goto i
	}
j:
	y = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if y == 1 {
		l = i
		goto b
	}
	d = i
c:
	return d
d:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = Fn11012(m, p, e, l0)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		b = q
		goto e
	}
a:
	return 0
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	return u
b:
	C = Fn10119(m, l0, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = C
	goto c
k:
	if b == 0 {
		goto l
	}
	z = 25491588
	A = *(*int32)(unsafe.Add(a, _consts[98]))
	j = A - 1
	*(*int32)(unsafe.Add(a, _consts[98])) = j
	k = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if j == 0 {
		goto m
	}
n:
	B = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if B != 1 {
		d = k
		goto c
	}
	l = k
	goto b
g:
	if f == 34 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b != 0 {
		goto o
	}
	g = 2
p:
	*(*int32)(unsafe.Add(a, uint32(l0+v)+8)) = g
	return l1 + 28
o:
	g = 3
	goto p
h:
	return l1 + 56
i:
	*(*int32)(unsafe.Add(a, _consts[98])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto j
l:
	return l1 + 56
m:
	*(*int32)(unsafe.Add(a, _consts[98])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto n
}
func Fn11023(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, L, b, d, N, c, t, O, P, i, j, Q, u, k, v, e int32
	var f, R, w, S, T, x, l, y, n, o, U, V, W, X, g, z int32
	var Y, Z, aa, A, ab, B, ac, C, D, h, ad, ae, E, p, q, r int32
	var af, ag, ah, F, G, ai, aj, ak, H, al, I, am, J, an, ao, s int32
	_, _, _ = O, ag, aj
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = *(*int32)(unsafe.Add(a, uint32(L)))
	d = l0 + K
c:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch N {
	case 0:
		goto k
	default:
	case 4:
		goto l
	case 6:
		goto m
	case 10:
		goto n
	}
o:
	aj = 25491588
	ak = *(*int32)(unsafe.Add(a, _consts[98]))
	H = ak - 1
	*(*int32)(unsafe.Add(a, _consts[98])) = H
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if H == 0 {
		goto p
	}
q:
	I = l1 + al
	am = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if am != 1 {
		s = I
		goto d
	}
	J = I
r:
	an = Fn10119(m, l0, J)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto e
	}
	s = an
d:
	return s
f:
	if r == 0 {
		goto o
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	ag = 25491588
	ah = *(*int32)(unsafe.Add(a, _consts[98]))
	F = ah - 1
	*(*int32)(unsafe.Add(a, _consts[98])) = F
	if F == 0 {
		goto s
	}
t:
	G = l1 + af
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if ai == 1 {
		J = G
		goto r
	}
	s = G
	goto d
l:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	z = 0
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if Y&4 != 0 {
		goto u
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	C = *(*int32)(unsafe.Add(a, uint32(B+(ac|g)<<2)))
	if C == -1 {
		p = z
		goto a
	}
	D = C
v:
	h = D + B
	ad = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ad != g {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if ae != 0 {
		goto g
	}
	q = h
h:
	r = q
	goto f
w:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	return X
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Fn10091(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, _consts[23]))
	if W == 0 {
		d = 25636024
		goto c
	}
	goto w
n:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	d = U + 8
	goto c
m:
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t == 0 {
		goto x
	}
	i = t
y:
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = *(*int32)(unsafe.Add(a, uint32(j+(Q|i)<<2)))
	if u == -1 {
		goto z
	}
	k = u + j
	v = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if v == c {
		n = k
		goto i
	}
	e = k
	f = v
A:
	R = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if R != i {
		goto b
	}
	if f == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+12))
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w != S {
		goto b
	}
	T = Fn27942(m, f+16, c+16, w)
	a = m.M
	if T == 0 {
		n = e
		goto i
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if x == -1 {
		goto B
	}
	l = x + j
	y = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if y != c {
		e = l
		f = y
		goto A
	}
	n = l
i:
	o = n
j:
	r = o
	goto f
x:
	O = Fn11765(m, c)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = P
	goto y
z:
	o = 0
	goto j
B:
	o = 0
	goto j
e:
	return 0
a:
	q = p
	goto h
u:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(g) < uint32(Z) {
		goto C
	}
D:
	q = 0
	goto h
C:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+16))
	A = aa + g<<4
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if ab != 0 {
		p = A
		goto a
	}
	goto D
E:
	p = z
	goto a
g:
	E = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if E != -1 {
		D = E
		goto v
	}
	goto E
s:
	*(*int32)(unsafe.Add(a, _consts[98])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto t
p:
	*(*int32)(unsafe.Add(a, _consts[98])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto q
}
func Fn11024(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, d, e, f, p, q, r, b, s, t, g, u, h, v, w, i int32
	var j, x, y, z, k, l, A, n, B, C, c int32
	_, _ = v, y
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + o
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if e != p {
		b = 0
		goto a
	}
	if uint32(e) < 4 {
		b = 1
		goto a
	}
	q = Fn11682(m, d, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	b = q
a:
	s = *(*int32)(unsafe.Add(a, _consts[23]))
	if s != 0 {
		goto e
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if g != 18 {
		goto f
	}
	if b != 0 {
		goto g
	}
	v = 25491588
	w = *(*int32)(unsafe.Add(a, _consts[98]))
	i = w - 1
	*(*int32)(unsafe.Add(a, _consts[98])) = i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if i == 0 {
		goto h
	}
i:
	x = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if x == 1 {
		n = j
		goto c
	}
	c = j
d:
	return c
b:
	return 0
e:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	return t
c:
	B = Fn10119(m, l0, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	c = B
	goto d
j:
	if b == 0 {
		goto k
	}
	y = 25491588
	z = *(*int32)(unsafe.Add(a, _consts[98]))
	k = z - 1
	*(*int32)(unsafe.Add(a, _consts[98])) = k
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if k == 0 {
		goto l
	}
m:
	A = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if A != 1 {
		c = l
		goto d
	}
	n = l
	goto c
f:
	if g == 34 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b != 0 {
		goto n
	}
	h = 2
o:
	*(*int32)(unsafe.Add(a, uint32(l0+u)+8)) = h
	return l1 + 28
n:
	h = 3
	goto o
g:
	return l1 + 56
h:
	*(*int32)(unsafe.Add(a, _consts[98])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto i
k:
	return l1 + 56
l:
	*(*int32)(unsafe.Add(a, _consts[98])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto m
}
func Fn11231(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, t, b, u, v, w, x, y, z, i, j, c, k, l, n, f int32
	var A, B, C, d, D, E, g, o, p, q, F, h, r, G, e, H int32
	var I int64
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 0 {
		goto f
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if v == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if w != 0 {
		goto a
	}
	Fn11227(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	z = y | 4
	*(*uint8)(unsafe.Add(a, uint32(b)+196)) = uint8(z)
a:
	i = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if i == 0 {
		d = b
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if j == 0 {
		goto g
	}
	f = j
h:
	A = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if A != 0 {
		d = f
		goto c
	}
	B = Fn11226(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	d = B
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if D == 0 {
		goto d
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	if E == 0 {
		goto d
	}
	g = d + 72
	o = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if o&65280 == 0 {
		e = g
		goto e
	}
	if o&255 == 10 {
		goto i
	}
	h = g
j:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	e = h
e:
	I = *(*int64)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l1))) = I
d:
	return
f:
	Fn9523(m)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return
	}
b:
	return
g:
	c = i
k:
	k = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if k != 0 {
		c = k
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if l != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	f = c
	goto h
l:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l)+140)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = n
	goto m
i:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	q = p + 8
	F = int32(*(*uint8)(unsafe.Add(a, uint32(p)+17)))
	if F == 0 {
		e = q
		goto e
	}
	h = q
	goto j
}
func Fn11320(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, r, s, h, t, e, f, u, i, v, w, x, y, j, z, b int32
	var k, l, c, A, n, B, g, o, C, D, E, F, G, p, H, q int32
	var I, J int32
	d = 0
	r = m.G0
	m.G0 = r - 32
	s = m.G0
	if s < d {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if t&4 != 0 {
		goto f
	}
	if h == 0 {
		goto b
	}
	b = 0
	k = d
g:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = l + b
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	switch A {
	case 0:
		goto c
	default:
	case 12:
		goto h
	}
	g = c
i:
	o = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if o != 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+l+16)))
	F = Fn11302(m, l0, E, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	p = F
k:
	if l2 == 0 {
		goto c
	}
	m.T0[l2].(func(*base.Module, int32))(m, p)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	q = k + 1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(q) < uint32(I) {
		b = b + 24
		k = q
		goto g
	}
b:
	J = m.G0
	m.G0 = J + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if h == 0 {
		goto b
	}
	e = 8
	f = d
l:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i = u + e
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if v == 0 {
		goto d
	}
	w = Fn11302(m, l0, f, i-8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if l2 == 0 {
		goto d
	}
	m.T0[l2].(func(*base.Module, int32))(m, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	j = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(j) < uint32(z) {
		e = e + 16
		f = j
		goto l
	}
	goto b
a:
	return
h:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if B == 0 {
		goto c
	}
	g = n
	goto i
j:
	C = Fn11285(m, l0, o, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	p = C
	goto k
}
func Fn11354(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, F, n, o, G, p, H, e, f, q, r, s, c, t, d, u int32
	var g, v, I, w, J, K, L, x, N, y, h, z, O, P, i, Q int32
	var A, R, j, B, S, C, T, U, k, V, W, X, D, Y, b, l int32
	var Z int32
	E = m.G0
	m.G0 = E - 32
	F = m.G0
	if F < 0 {
		goto h
	}
	n = 1
	if l0 == l1 {
		b = n
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o&8 != 0 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		goto e
	}
	if o&131072 == 0 {
		goto j
	}
	w = g
k:
	J = Fn11354(m, w, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		b = n
		goto b
	}
e:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if L != 0 {
		goto l
	}
f:
	b = 0
b:
	l = b
g:
	Z = m.G0
	m.G0 = Z + 32
	return l
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if G&1 != 0 {
		goto m
	}
	s = l0
n:
	c = *(*int32)(unsafe.Add(a, uint32(s)+8))
	t = base.B2i32(c == l1)
	if c == l1 {
		d = t
		goto c
	}
	if c != 0 {
		s = c
		goto n
	}
	d = t
c:
	u = d
o:
	l = u
	goto g
m:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if p == 0 {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	e = H
	f = p - 1
q:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	r = base.B2i32(q == l1)
	if q == l1 {
		d = r
		goto c
	}
	if f != 0 {
		e = e + 4
		f = f - 1
		goto q
	}
	d = r
	goto c
p:
	u = 0
	goto o
j:
	v = Fn10036(m, g, 0, 1152)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if v == 0 {
		goto e
	}
	w = v
	goto k
a:
	return 0
l:
	x = 4
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if N&x != 0 {
		goto r
	}
	j = x
	B = 0
s:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	C = S + j
	T = *(*int32)(unsafe.Add(a, uint32(C-4)))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	k = Fn10036(m, T, U, 1152)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if k == 0 {
		goto d
	}
	if l0 == k {
		goto d
	}
	W = Fn11354(m, k, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto d
	}
	l = 1
	goto g
r:
	y = 0
	h = y
	z = y
t:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	P = *(*int32)(unsafe.Add(a, uint32(O+h)))
	i = Fn11354(m, P, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if i != 0 {
		b = i
		goto b
	}
	A = z + 1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if uint32(A) < uint32(R) {
		h = h + 4
		z = A
		goto t
	}
	b = i
	goto b
d:
	D = B + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if uint32(D) < uint32(Y) {
		j = j + 8
		B = D
		goto s
	}
	goto f
	goto f
}
func Fn11357(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, f, Q, r, s, R, t, u, e, v, S, T, w, b, d, U int32
	var x, y, z, h, i, A, V, B, W, C, j, D, k, l, X, Y int32
	var E, c, Z, F, G, H, n, o, I, aa, J, ab, K, p, L, q int32
	var N, ac, g, ad, ae, O int32
	var af int64
	_ = ad
	P = m.G0
	f = P - 16
	m.G0 = f
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if Q&64 != 0 {
		goto i
	}
	t = l1
	u = l1 + 8
j:
	e = t
k:
	v = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if v&4194304 != 0 {
		goto l
	}
	if v&16777216 == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, _consts[26]))
	w = *(*int32)(unsafe.Add(a, uint32(T)+264))
	b = *(*int32)(unsafe.Add(a, uint32(w)+12))
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if b != U {
		goto a
	}
	x = 16
	y = d + x
	z = w + x
	if y == z {
		goto m
	}
	if b == 0 {
		goto e
	}
	h = y
	i = z
	A = b
n:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[100]))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[100]))))
	if B == C {
		goto o
	}
	k = B - C
f:
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l == 0 {
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if X&2 != 0 {
		N = l
		goto g
	}
	g = l
b:
	ad = Fn11353(m, l0, g, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto p
	}
d:
	O = e + 8
	if uint32(O) < uint32(u) {
		e = O
		goto k
	}
	m.G0 = f + 16
	return
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = r + 4
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	t = s
	u = s + R<<3
	goto j
l:
	af = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = af
	Fn11357(m, l0, f+8)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		goto d
	}
p:
	return
g:
	ac = *(*int32)(unsafe.Add(a, uint32(N)+4))
	g = ac
	goto b
a:
	Y = *(*int32)(unsafe.Add(a, _consts[26]))
	E = *(*int32)(unsafe.Add(a, uint32(Y)+260))
	c = *(*int32)(unsafe.Add(a, uint32(E)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if c != Z {
		g = d
		goto b
	}
	F = 16
	G = d + F
	H = E + F
	if G == H {
		goto q
	}
	if c == 0 {
		goto c
	}
	n = G
	o = H
	I = c
r:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[100]))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[100]))))
	if J == K {
		goto s
	}
	q = J - K
h:
	if q != 0 {
		g = d
		goto b
	}
	N = l0
	goto g
m:
	k = 0
	goto f
e:
	k = base.B2i32(uint32(b) < uint32(b)) - base.B2i32(uint32(b) < uint32(b))
	goto f
o:
	j = 1
	D = A - j
	if D != 0 {
		h = h + j
		i = i + j
		A = D
		goto n
	}
	goto e
q:
	q = 0
	goto h
c:
	q = base.B2i32(uint32(c) < uint32(c)) - base.B2i32(uint32(c) < uint32(c))
	goto h
s:
	p = 1
	L = I - p
	if L != 0 {
		n = n + p
		o = o + p
		I = L
		goto r
	}
	goto c
	goto c
}
func Fn11366(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, i, o, c, j, f, k, l, g, b, p, d, q, h, e, r int32
	var s int32
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if n == 1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, _consts[101]))
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 96 <= uint32(j-f) {
		goto c
	}
	k = 112
	l = j - c
	if uint32(l) <= uint32(k) {
		goto d
	}
	g = l
e:
	b = Fn9485(m, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, _consts[101])) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + g
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 112
	d = b + 16
g:
	base.MemoryCopy(m, d, l0, int32(92))
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q | 33554432
	h = d
h:
	e = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if e == 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if r&64 != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = s + 1
a:
	return h
b:
	i = Fn9436(m, 92)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		base.MemoryCopy(m, i, l0, int32(92))
		h = i
		goto h
	}
f:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = f + 96
	d = f
	goto g
d:
	g = k
	goto e
}
func Fn11388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, j, c, k, e, q, b, r, s, t, f, d, u, v, g int32
	var w, h, x, i, y, z, l, A, n int32
	_ = w
	o = l1
	p = m.G0
	j = 16
	c = p - j
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	k = 8
	*(*int32)(unsafe.Add(a, _consts[102])) = c + k
	e = -1
	q = m.G0
	b = q - j
	m.G0 = b
	r = Fn11757(m, l0, b+12, b+k)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		i = e
		goto b
	}
	if 3 <= uint32(l2) {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = l2
	*(*int32)(unsafe.Add(a, _consts[105])) = 1
	f = 0
	*(*int32)(unsafe.Add(a, _consts[106])) = l0
	if l0 == f {
		g = f
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if u&64 != 0 {
		g = d
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = v + 1
	g = d
c:
	*(*int32)(unsafe.Add(a, _consts[107])) = g
	w = 25640184
	*(*int32)(unsafe.Add(a, _consts[108])) = 0
	*(*int64)(unsafe.Add(a, _consts[109])) = 0
	*(*int32)(unsafe.Add(a, _consts[110])) = 4
	*(*int32)(unsafe.Add(a, _consts[111])) = 0
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[112])) = h
	*(*int32)(unsafe.Add(a, _consts[113])) = h
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[114])) = h + x
	i = f
b:
	m.G0 = b + 16
	if i != -1 {
		goto e
	}
	n = e
f:
	m.G0 = c + 16
	return n
a:
	return 0
d:
	Fn11863(m, 2, 8852952, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = e
	goto b
e:
	*(*uint8)(unsafe.Add(a, _consts[103])) = uint8(o)
	y = Fn11389(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto g
	}
	l = 0
h:
	Fn11397(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = l
	goto f
g:
	l = -1
	goto h
}
func Fn11581(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, b, n, o, p, e, f, g, A, q, h, B, r, d, C, s int32
	var t, i, j, u, k, v, D, c, w, x, l, E, y, F, G, H int32
	var I int32
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(z)+188))
	if b != 0 {
		goto c
	}
d:
	return 0
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if n&1 != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, _consts[89]))
	if o == 0 {
		goto f
	}
	r = n
	d = o
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d == C {
		goto h
	}
	if r&4 != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if s != 0 {
		goto i
	}
	t = b
j:
	i = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if i != 0 {
		goto k
	}
l:
	if d == 0 {
		goto a
	}
	k = d
m:
	if k == i {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if v != 0 {
		k = v
		goto m
	}
a:
	D = m.G0
	c = D - 32
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if w&4 != 0 {
		goto o
	}
	x = 8905830
p:
	if w&1 != 0 {
		goto q
	}
	l = x
r:
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if d != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	Fn11869(m, 0, 8815936, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto t
	}
u:
	m.G0 = c + 32
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I | 256
	goto d
e:
	return b
f:
	p = *(*int32)(unsafe.Add(a, _consts[12]))
	if p != 0 {
		goto v
	}
w:
	h = 0
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = B
	d = h
	goto g
v:
	e = p
x:
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f != 0 {
		goto y
	}
z:
	q = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if q != 0 {
		e = q
		goto x
	}
	goto w
y:
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if A != 1 {
		h = g
		goto b
	}
	if g != 0 {
		h = g
		goto b
	}
	goto z
h:
	return b
i:
	t = s
	goto j
k:
	j = i
A:
	if j == d {
		goto B
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if u != 0 {
		j = u
		goto A
	}
	goto l
B:
	return b
n:
	return b
o:
	x = 8788201
	goto p
q:
	l = 8968932
	goto r
s:
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	Fn11869(m, 0, 9035804, c+16)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		goto u
	}
t:
	return 0
}
func Fn11613(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, f, p, q, h, g, r, d, i, e, s, t, j, u, c int32
	var v, w, k, x, y, l, n, z int32
	var A, B int64
	o = m.G0
	b = o - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if q&64 != 0 {
		goto f
	}
	h = 1
g:
	g = p + h
	if g == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(f-16)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	Fn11614(m, b+8, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g == 1 {
		goto e
	}
	d = f
	i = g - 1
h:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if s&64 != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	j = t - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	if l1 != 0 {
		goto i
	}
	Fn9438(m, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if c == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if v&64 != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	k = w - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto b
	}
	if l1 != 0 {
		goto j
	}
	Fn9438(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	B = *(*int64)(unsafe.Add(a, uint32(d+4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	Fn11614(m, b, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = i - 1
	if l != 0 {
		d = d + 20
		i = l
		goto h
	}
e:
	n = f - 20
	if l1 != 0 {
		goto k
	}
	Fn9438(m, n)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
d:
	m.G0 = b + 16
	return
f:
	h = 2
	goto g
a:
	return
i:
	Fn27978(m, e)
	a = m.M
	goto c
j:
	Fn27978(m, c)
	a = m.M
	goto b
k:
	Fn27978(m, n)
	a = m.M
	goto d
}
func Fn11645(m *base.Module, l0 int32) float64 {
	a := m.M
	var i, c, b, e, j, k, l, n, o, p, q, f, r, s, t, u int32
	var v, w, x, y, z, A, B int32
	var C, D, g, E, h, d float64
	i = m.G0
	c = i - 32
	m.G0 = c
	b = l0
c:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if e != 10 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	b = B + 8
	goto c
a:
	m.G0 = c + 32
	return d
e:
	d = float64(1)
	goto a
f:
	d = float64(0)
	goto a
d:
	switch e - 3 {
	case 0:
		goto e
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
	goto f
k:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	r = *(*int32)(unsafe.Add(a, uint32(f)+20))
	s = *(*int32)(unsafe.Add(a, uint32(r)+72))
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, f, c+16, 5)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t == -1 {
		goto m
	}
n:
	E = *(*float64)(unsafe.Add(a, uint32(c)+16))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if A == 5 {
		goto o
	}
	h = float64(1)
p:
	d = h
	goto a
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != 0 {
		goto q
	}
	g = float64(0)
r:
	d = g
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	D = Fn11780(m, n+16, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	d = D
	goto a
h:
	C = *(*float64)(unsafe.Add(a, uint32(b)))
	d = C
	goto a
g:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	d = base.F64_convert_i32_s(l)
	goto a
l:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	d = base.F64_convert_i32_s(k)
	goto a
b:
	return float64(0)
q:
	g = float64(1)
	goto r
m:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	y = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	Fn11863(m, 2, 8565717, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto n
o:
	h = E
	goto p
}
func Fn12019(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, C, o, p, q, D, h, b, E, F, r, G, e, s, c, t int32
	var i, H, u, v, I, j, f, w, x, y, J, k, z, l, K, d int32
	var A, B, L, n int32
	g = 0
	if l0 < g {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, _consts[64]))
	if C <= l0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, _consts[65]))
	if o == 0 {
		goto h
	}
	p = o + l0*20
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 0 <= q {
		h = q
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if D != 1 {
		h = l0
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = 8
	h = -1
b:
	b = h
a:
	if b < 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, _consts[116]))
	if E <= b {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[117]))
	r = F + b*12
	G = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if G != 1 {
		goto c
	}
	if l2 <= 0 {
		l = g
		goto d
	}
	e = l1
	s = l2
	c = g
j:
	t = e + 4
	i = *(*int32)(unsafe.Add(a, uint32(t)))
	if i != 0 {
		goto k
	}
	k = c
l:
	z = s - 1
	if z != 0 {
		e = e + 8
		s = z
		c = k
		goto j
	}
	l = k
d:
	return l
f:
	b = l0
	goto a
g:
	b = l0
	goto a
h:
	b = l0
	goto a
i:
	return -1
c:
	K = m.G0
	d = K - 16
	m.G0 = d
	A = -1
	if l2 < 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	B = Fn27717(m, b, l1, l2, d+12)
	a = m.M
	if B != 0 {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = L
e:
	m.G0 = d + 16
	return n
k:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	u = 2147483647
	if uint32(u) <= uint32(i) {
		goto o
	}
	v = i
p:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	j = 0
	f = m.Gophper.Sock_send(m, b, H, v, I<<1&2, j, j)
	a = m.M
	if f < j {
		goto q
	}
	y = f + c
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(f) < uint32(J) {
		l = y
		goto d
	}
	k = y
	goto l
o:
	v = u
	goto p
q:
	w = 0
	*(*int32)(unsafe.Add(a, _consts[66])) = w - f
	if c <= w {
		goto r
	}
	x = c
s:
	return x
r:
	x = -1
	goto s
m:
	*(*int32)(unsafe.Add(a, _consts[66])) = 28
	n = A
	goto e
n:
	*(*int32)(unsafe.Add(a, _consts[66])) = B
	n = A
	goto e
}
func Fn12195(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var j, u, k, d, a, l, n, c, o, v, w, p, q, x, y, z int32
	var e, f, r, s, t, g, h, i int32
	j = *(*int32)(unsafe.Add(b, uint32(l4)))
	if 0 < j {
		goto d
	}
	r = l3
	s = l1
e:
	t = s - l1
	g = r
	h = t
	i = t
b:
	*(*int32)(unsafe.Add(b, uint32(l2))) = h
	*(*int32)(unsafe.Add(b, uint32(l4))) = g - l3
	return i
a:
	g = d
	h = a - l1
	i = -3
	goto b
d:
	u = *(*int32)(unsafe.Add(b, uint32(l2)))
	k = l1 + u
	d = l3
	a = l1
f:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	n = base.I32_extend8_s(l)
	if 0 <= n {
		goto g
	}
	c = int32(*(*uint16)(unsafe.Add(b, uint32(l0+l<<1-256))))
	if c == 0 {
		goto h
	}
	o = k - a
	if uint32(c) <= 2047 {
		goto i
	}
	if o < 3 {
		goto a
	}
	p = 63
	q = 128
	x = c&p | q
	*(*uint8)(unsafe.Add(b, uint32(a)+2)) = uint8(x)
	y = int32(uint32(c)>>12) | 224
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(y)
	z = int32(uint32(c)>>6)&p | q
	*(*uint8)(unsafe.Add(b, uint32(a)+1)) = uint8(z)
	e = a + 3
c:
	f = d + 1
	if uint32(f) < uint32(l3+j) {
		d = f
		a = e
		goto f
	}
	r = f
	s = e
	goto e
g:
	if uint32(k) <= uint32(a) {
		goto a
	}
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(n)
	e = a + 1
	goto c
h:
	g = d
	h = a - l1
	i = -2
	goto b
i:
	if o < 2 {
		goto a
	}
	v = c&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(a)+1)) = uint8(v)
	w = int32(uint32(c)>>6) | 192
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(w)
	e = a + 2
	goto c
}
func Fn12337(m *base.Module, l0 int32, l1 int32) {
	c := m.M
	var j, u, d, v, f, w, k, a, l, n, o, p, q, h, x, y int32
	var z, e, A, B, r, i, s, b, g, C, t, D int32
	j = 0
	u = m.G0
	d = u - 32
	m.G0 = d
	*(*int32)(unsafe.Add(c, uint32(d)+28)) = j
	if l0 == j {
		goto c
	}
	v = *(*int32)(unsafe.Add(c, uint32(l0)+36))
	if v == 0 {
		goto c
	}
	f = Fn12174(m, l1, d+28)
	c = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	if f != 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(c, uint32(l0)+36))
	z = *(*int32)(unsafe.Add(c, uint32(d)+28))
	e = Fn12338(m, y, z)
	c = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	switch e - 1524 {
	case 0:
		goto j
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18:
		goto e
	case 19:
		i = 2
		goto f
	default:
	}
	if e == 0 {
		goto k
	}
	if e != 1500 {
		goto e
	}
j:
	B = *(*int32)(unsafe.Add(c, uint32(l0)+104))
	if B != 0 {
		goto l
	}
	r = 1
m:
	i = r
f:
	switch e - 1 {
	case 0:
		goto n
	case 1, 2, 9, 10, 11, 12, 13, 14, 15, 16, 21, 25, 26, 27, 28, 29, 30, 34, 39, 40, 41, 44, 46, 52, 57, 62, 64, 65, 67, 71, 75, 76, 86, 89, 90, 92, 93, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 110, 111, 112:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	case 5:
		s = 8782231
		goto r
	case 6:
		goto s
	case 7:
		goto t
	case 8:
		goto u
	case 17:
		goto v
	case 18:
		goto w
	case 19:
		goto x
	case 20:
		goto y
	case 22:
		goto z
	case 23:
		goto A
	case 24:
		goto B
	case 31:
		goto C
	case 32:
		goto D
	case 33:
		goto E
	case 35, 36:
		goto F
	case 37:
		goto G
	case 38:
		goto H
	case 42:
		goto I
	case 43:
		goto J
	case 45:
		goto K
	case 47:
		goto L
	case 48:
		goto M
	case 49:
		goto N
	case 50:
		goto O
	case 51:
		goto P
	case 53:
		goto Q
	case 54:
		goto R
	case 55:
		goto S
	case 56:
		goto T
	case 58:
		goto U
	case 59:
		goto V
	case 60:
		goto W
	case 61:
		goto X
	case 63:
		goto Y
	case 66:
		goto Z
	case 68:
		goto aa
	case 69:
		goto ab
	case 70:
		goto ac
	case 72:
		goto ad
	case 73:
		goto ae
	case 74:
		goto af
	case 77:
		goto ag
	case 78:
		goto ah
	case 79:
		goto ai
	case 80:
		goto aj
	case 81:
		goto ak
	case 82:
		goto al
	case 83:
		goto am
	case 84:
		goto an
	case 85:
		goto ao
	case 87:
		goto ap
	case 88:
		goto aq
	case 91:
		goto ar
	case 94:
		goto as
	case 95:
		goto at
	case 109:
		goto au
	case 113:
		goto av
	case 114:
		goto g
	case 115:
		goto aw
	case 116:
		goto ax
	case 117:
		goto ay
	default:
	}
	switch e - 1500 {
	case 0:
		goto az
	case 1:
		goto aA
	case 2:
		goto aB
	case 3:
		goto aC
	case 4:
		goto aD
	case 5:
		goto aE
	case 6:
		goto aF
	case 7:
		goto aG
	case 8:
		goto aH
	case 9:
		goto aI
	case 10:
		goto aJ
	case 11:
		goto aK
	case 12:
		goto aL
	case 13:
		goto aM
	case 14:
		goto aN
	case 15:
		goto g
	case 16:
		goto aO
	case 17:
		goto aP
	case 18:
		goto aQ
	case 19:
		goto aR
	case 20:
		goto aS
	case 21:
		goto aT
	case 22:
		goto aU
	case 23:
		goto aV
	case 24:
		goto aW
	case 25:
		goto aX
	case 26:
		goto aY
	case 27:
		goto aZ
	case 28:
		goto a0
	case 29:
		goto a1
	case 30:
		goto a2
	case 31:
		goto a3
	case 32:
		goto a4
	case 33:
		goto a5
	case 34:
		goto a6
	case 35:
		goto a7
	case 36:
		goto a8
	case 37:
		goto a9
	case 38:
		goto ba
	case 39:
		goto bb
	case 40:
		goto bc
	case 41:
		goto bd
	case 42:
		goto be
	case 43:
		goto bf
	case 44:
		goto bg
	case 45:
		goto bh
	case 46:
		goto bi
	case 47:
		goto bj
	case 48:
		goto bk
	case 49:
		goto bl
	case 50:
		goto bm
	case 51:
		goto bn
	case 52:
		goto bo
	case 53:
		goto bp
	case 54:
		goto bq
	case 55:
		goto br
	case 56:
		goto bs
	case 57:
		goto bt
	default:
	}
o:
	s = 8847984
r:
	b = s
a:
	g = 0
	*(*int32)(unsafe.Add(c, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(c, uint32(d))) = b
	Fn12326(m, l0, 8, e, i, g, g, g, g, 9313814, d)
	c = m.M
	C = m.ExcPending
	if C != 0 {
		goto d
	}
c:
	m.G0 = d + 32
	return
d:
	return
i:
	switch f - 1 {
	case 0:
		goto bu
	case 1, 2, 9, 10, 11, 12, 13, 14, 15, 16, 21, 25, 26, 27, 28, 29, 30, 34, 39, 40, 41, 44, 46, 52, 57, 62, 64, 65, 67, 71, 75, 76, 86, 89, 90, 92, 93, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 110, 111, 112:
		goto bv
	case 3:
		goto bw
	case 4:
		goto bx
	case 5:
		k = 8782231
		goto by
	case 6:
		goto bz
	case 7:
		goto bA
	case 8:
		goto bB
	case 17:
		goto bC
	case 18:
		goto bD
	case 19:
		goto bE
	case 20:
		goto bF
	case 22:
		goto bG
	case 23:
		goto bH
	case 24:
		goto bI
	case 31:
		goto bJ
	case 32:
		goto bK
	case 33:
		goto bL
	case 35, 36:
		goto bM
	case 37:
		goto bN
	case 38:
		goto bO
	case 42:
		goto bP
	case 43:
		goto bQ
	case 45:
		goto bR
	case 47:
		goto bS
	case 48:
		goto bT
	case 49:
		goto bU
	case 50:
		goto bV
	case 51:
		goto bW
	case 53:
		goto bX
	case 54:
		goto bY
	case 55:
		goto bZ
	case 56:
		goto b0
	case 58:
		goto b1
	case 59:
		goto b2
	case 60:
		goto b3
	case 61:
		goto b4
	case 63:
		goto b5
	case 66:
		goto b6
	case 68:
		goto b7
	case 69:
		goto b8
	case 70:
		goto b9
	case 72:
		goto ca
	case 73:
		goto cb
	case 74:
		goto cc
	case 77:
		goto cd
	case 78:
		goto ce
	case 79:
		goto cf
	case 80:
		goto cg
	case 81:
		goto ch
	case 82:
		goto ci
	case 83:
		goto cj
	case 84:
		goto ck
	case 85:
		goto cl
	case 87:
		goto cm
	case 88:
		goto cn
	case 91:
		goto co
	case 94:
		goto cp
	case 95:
		goto cq
	case 109:
		goto cr
	case 113:
		goto cs
	case 114:
		goto h
	case 115:
		goto ct
	case 116:
		goto cu
	case 117:
		goto cv
	default:
	}
	switch f - 1500 {
	case 0:
		goto cw
	case 1:
		goto cx
	case 2:
		goto cy
	case 3:
		goto cz
	case 4:
		goto cA
	case 5:
		goto cB
	case 6:
		goto cC
	case 7:
		goto cD
	case 8:
		goto cE
	case 9:
		goto cF
	case 10:
		goto cG
	case 11:
		goto cH
	case 12:
		goto cI
	case 13:
		goto cJ
	case 14:
		goto cK
	case 15:
		goto h
	case 16:
		goto cL
	case 17:
		goto cM
	case 18:
		goto cN
	case 19:
		goto cO
	case 20:
		goto cP
	case 21:
		goto cQ
	case 22:
		goto cR
	case 23:
		goto cS
	case 24:
		goto cT
	case 25:
		goto cU
	case 26:
		goto cV
	case 27:
		goto cW
	case 28:
		goto cX
	case 29:
		goto cY
	case 30:
		goto cZ
	case 31:
		goto c0
	case 32:
		goto c1
	case 33:
		goto c2
	case 34:
		goto c3
	case 35:
		goto c4
	case 36:
		goto c5
	case 37:
		goto c6
	case 38:
		goto c7
	case 39:
		goto c8
	case 40:
		goto c9
	case 41:
		goto da
	case 42:
		goto db
	case 43:
		goto dc
	case 44:
		goto dd
	case 45:
		goto de
	case 46:
		goto df
	case 47:
		goto dg
	case 48:
		goto dh
	case 49:
		goto di
	case 50:
		goto dj
	case 51:
		goto dk
	case 52:
		goto dl
	case 53:
		goto dm
	case 54:
		goto dn
	case 55:
		goto do
	case 56:
		goto dp
	case 57:
		goto dq
	default:
	}
bv:
	k = 8847984
by:
	a = k
b:
	l = *(*int32)(unsafe.Add(c, uint32(l0)+32))
	*(*int32)(unsafe.Add(c, uint32(d)+16)) = a
	if l != 0 {
		goto dr
	}
	n = 1
ds:
	o = 3
	if l != 0 {
		goto dt
	}
	p = o
du:
	if f != 32 {
		goto dv
	}
	q = p
dw:
	h = 0
	Fn12326(m, l0, n, f, q, h, h, h, h, 9313814, d+16)
	c = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	goto c
dq:
	a = 8704451
	goto b
dp:
	a = 8403380
	goto b
do:
	a = 8796871
	goto b
dn:
	a = 8796945
	goto b
dm:
	a = 8719826
	goto b
dl:
	a = 8913087
	goto b
dk:
	a = 8907313
	goto b
dj:
	a = 8484498
	goto b
di:
	a = 8590991
	goto b
dh:
	a = 8710124
	goto b
dg:
	a = 8436728
	goto b
df:
	a = 8591069
	goto b
de:
	a = 8590796
	goto b
dd:
	a = 8589328
	goto b
dc:
	a = 8392755
	goto b
db:
	a = 8721439
	goto b
da:
	a = 8437914
	goto b
c9:
	a = 8511675
	goto b
c8:
	a = 8722333
	goto b
c7:
	a = 8698073
	goto b
c6:
	a = 8843456
	goto b
c5:
	a = 8816206
	goto b
c4:
	a = 8897885
	goto b
c3:
	a = 8510638
	goto b
c2:
	a = 8659806
	goto b
c1:
	a = 8902004
	goto b
c0:
	a = 8391051
	goto b
cZ:
	a = 8396211
	goto b
cY:
	a = 8903988
	goto b
cX:
	a = 8872648
	goto b
cW:
	a = 8874390
	goto b
cV:
	a = 8838796
	goto b
cU:
	a = 8588863
	goto b
cT:
	a = 8395825
	goto b
cS:
	a = 8872672
	goto b
cR:
	a = 8698000
	goto b
cQ:
	a = 8750773
	goto b
cP:
	a = 8736022
	goto b
cO:
	a = 8533634
	goto b
cN:
	a = 8547728
	goto b
cM:
	a = 8396337
	goto b
cL:
	a = 8588482
	goto b
cK:
	a = 8711800
	goto b
cJ:
	a = 8510551
	goto b
cI:
	a = 8843851
	goto b
cH:
	a = 8510759
	goto b
cG:
	a = 8501018
	goto b
cF:
	a = 8590169
	goto b
cE:
	a = 8934476
	goto b
cD:
	a = 8543642
	goto b
cC:
	a = 8927668
	goto b
cB:
	a = 8394596
	goto b
cA:
	a = 8848283
	goto b
cz:
	a = 8582861
	goto b
cy:
	a = 8838233
	goto b
cx:
	a = 8929579
	goto b
cw:
	a = 8592251
	goto b
bB:
	a = 8601802
	goto b
bJ:
	a = 8762507
	goto b
cu:
	a = 8392786
	goto b
ct:
	a = 8551947
	goto b
h:
	a = 8464191
	goto b
cs:
	a = 8934763
	goto b
cg:
	a = 8762168
	goto b
cr:
	a = 8750872
	goto b
cq:
	a = 8669475
	goto b
cl:
	a = 8720911
	goto b
ck:
	a = 8935852
	goto b
bx:
	a = 8464673
	goto b
bw:
	a = 8391071
	goto b
cd:
	a = 9265304
	goto b
ce:
	a = 8826196
	goto b
bK:
	a = 9286225
	goto b
bL:
	a = 9271275
	goto b
cc:
	a = 9268582
	goto b
cb:
	a = 8880471
	goto b
b3:
	a = 8907543
	goto b
bG:
	a = 9268599
	goto b
ch:
	a = 8817123
	goto b
b0:
	a = 8907029
	goto b
bZ:
	a = 8917191
	goto b
b1:
	a = 8915280
	goto b
cp:
	a = 8906663
	goto b
b2:
	a = 8481132
	goto b
cv:
	a = 8481272
	goto b
ci:
	a = 8906954
	goto b
ca:
	a = 9268569
	goto b
bF:
	a = 8481211
	goto b
bY:
	a = 8907108
	goto b
bX:
	a = 8907146
	goto b
b7:
	a = 8906991
	goto b
bW:
	a = 8907068
	goto b
bV:
	a = 8660290
	goto b
b6:
	a = 8660250
	goto b
bU:
	a = 8660208
	goto b
co:
	a = 8895295
	goto b
cj:
	a = 8917005
	goto b
bT:
	a = 8660751
	goto b
bS:
	a = 8806536
	goto b
b5:
	a = 8826742
	goto b
bR:
	a = 8825374
	goto b
cf:
	a = 9235406
	goto b
b9:
	a = 8753033
	goto b
b8:
	a = 8753184
	goto b
b4:
	a = 8460261
	goto b
bQ:
	a = 8907211
	goto b
bP:
	a = 8907181
	goto b
bN:
	a = 8538880
	goto b
bO:
	a = 8907287
	goto b
cm:
	a = 8481169
	goto b
bM:
	a = 8907258
	goto b
cn:
	a = 8626288
	goto b
bI:
	a = 9268624
	goto b
bH:
	a = 8825789
	goto b
bE:
	a = 8745530
	goto b
bD:
	a = 8745492
	goto b
bC:
	a = 8464618
	goto b
bu:
	a = 8590594
	goto b
bA:
	a = 8783238
	goto b
bz:
	a = 8782266
	goto b
dr:
	n = 5
	goto ds
dt:
	p = 2
	goto du
dv:
	q = o
	goto dw
k:
	if l1 != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(c, uint32(l0)+36))
	D = *(*int32)(unsafe.Add(c, uint32(t)+52))
	*(*int32)(unsafe.Add(c, uint32(t)+52)) = D & -2
	goto c
e:
	i = 3
	goto f
l:
	r = 2
	goto m
bt:
	b = 8704451
	goto a
bs:
	b = 8403380
	goto a
br:
	b = 8796871
	goto a
bq:
	b = 8796945
	goto a
bp:
	b = 8719826
	goto a
bo:
	b = 8913087
	goto a
bn:
	b = 8907313
	goto a
bm:
	b = 8484498
	goto a
bl:
	b = 8590991
	goto a
bk:
	b = 8710124
	goto a
bj:
	b = 8436728
	goto a
bi:
	b = 8591069
	goto a
bh:
	b = 8590796
	goto a
bg:
	b = 8589328
	goto a
bf:
	b = 8392755
	goto a
be:
	b = 8721439
	goto a
bd:
	b = 8437914
	goto a
bc:
	b = 8511675
	goto a
bb:
	b = 8722333
	goto a
ba:
	b = 8698073
	goto a
a9:
	b = 8843456
	goto a
a8:
	b = 8816206
	goto a
a7:
	b = 8897885
	goto a
a6:
	b = 8510638
	goto a
a5:
	b = 8659806
	goto a
a4:
	b = 8902004
	goto a
a3:
	b = 8391051
	goto a
a2:
	b = 8396211
	goto a
a1:
	b = 8903988
	goto a
a0:
	b = 8872648
	goto a
aZ:
	b = 8874390
	goto a
aY:
	b = 8838796
	goto a
aX:
	b = 8588863
	goto a
aW:
	b = 8395825
	goto a
aV:
	b = 8872672
	goto a
aU:
	b = 8698000
	goto a
aT:
	b = 8750773
	goto a
aS:
	b = 8736022
	goto a
aR:
	b = 8533634
	goto a
aQ:
	b = 8547728
	goto a
aP:
	b = 8396337
	goto a
aO:
	b = 8588482
	goto a
aN:
	b = 8711800
	goto a
aM:
	b = 8510551
	goto a
aL:
	b = 8843851
	goto a
aK:
	b = 8510759
	goto a
aJ:
	b = 8501018
	goto a
aI:
	b = 8590169
	goto a
aH:
	b = 8934476
	goto a
aG:
	b = 8543642
	goto a
aF:
	b = 8927668
	goto a
aE:
	b = 8394596
	goto a
aD:
	b = 8848283
	goto a
aC:
	b = 8582861
	goto a
aB:
	b = 8838233
	goto a
aA:
	b = 8929579
	goto a
az:
	b = 8592251
	goto a
u:
	b = 8601802
	goto a
C:
	b = 8762507
	goto a
ax:
	b = 8392786
	goto a
aw:
	b = 8551947
	goto a
g:
	b = 8464191
	goto a
av:
	b = 8934763
	goto a
aj:
	b = 8762168
	goto a
au:
	b = 8750872
	goto a
at:
	b = 8669475
	goto a
ao:
	b = 8720911
	goto a
an:
	b = 8935852
	goto a
q:
	b = 8464673
	goto a
p:
	b = 8391071
	goto a
ag:
	b = 9265304
	goto a
ah:
	b = 8826196
	goto a
D:
	b = 9286225
	goto a
E:
	b = 9271275
	goto a
af:
	b = 9268582
	goto a
ae:
	b = 8880471
	goto a
W:
	b = 8907543
	goto a
z:
	b = 9268599
	goto a
ak:
	b = 8817123
	goto a
T:
	b = 8907029
	goto a
S:
	b = 8917191
	goto a
U:
	b = 8915280
	goto a
as:
	b = 8906663
	goto a
V:
	b = 8481132
	goto a
ay:
	b = 8481272
	goto a
al:
	b = 8906954
	goto a
ad:
	b = 9268569
	goto a
y:
	b = 8481211
	goto a
R:
	b = 8907108
	goto a
Q:
	b = 8907146
	goto a
aa:
	b = 8906991
	goto a
P:
	b = 8907068
	goto a
O:
	b = 8660290
	goto a
Z:
	b = 8660250
	goto a
N:
	b = 8660208
	goto a
ar:
	b = 8895295
	goto a
am:
	b = 8917005
	goto a
M:
	b = 8660751
	goto a
L:
	b = 8806536
	goto a
Y:
	b = 8826742
	goto a
K:
	b = 8825374
	goto a
ai:
	b = 9235406
	goto a
ac:
	b = 8753033
	goto a
ab:
	b = 8753184
	goto a
X:
	b = 8460261
	goto a
J:
	b = 8907211
	goto a
I:
	b = 8907181
	goto a
G:
	b = 8538880
	goto a
H:
	b = 8907287
	goto a
ap:
	b = 8481169
	goto a
F:
	b = 8907258
	goto a
aq:
	b = 8626288
	goto a
B:
	b = 9268624
	goto a
A:
	b = 8825789
	goto a
x:
	b = 8745530
	goto a
w:
	b = 8745492
	goto a
v:
	b = 8464618
	goto a
n:
	b = 8590594
	goto a
t:
	b = 8783238
	goto a
s:
	b = 8782266
	goto a
}
func Fn12421(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, E, l, b, F, d, n, g, h, o, p, i, q, r, G, H int32
	var I, J, K, s, e, j, t, u, v, L, w, x, y, N, f, c int32
	var O, P, Q, R, z, S, T, A, k, B, C, U int32
	_, _, _ = H, J, Q
	D = m.G0
	m.G0 = D - 32
	E = m.G0
	if E < 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l != 0 {
		goto h
	}
i:
	U = m.G0
	m.G0 = U + 32
	return
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	b = l
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch F - 3 {
	case 0, 1:
		goto j
	case 2:
		goto k
	default:
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if A != 0 {
		b = A
		goto d
	}
a:
	k = b
l:
	B = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if B != 0 {
		b = B
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if C != l1 {
		k = C
		goto l
	}
	goto i
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if s == 0 {
		goto m
	}
	c = s
n:
	O = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if O == 6 {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if z&8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = z | 8
	Fn12421(m, l0, c, l2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = T & -9
	goto a
j:
	d = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if l2 != 0 {
		goto p
	}
	J = Fn12146(m, l0, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto a
p:
	if d != 0 {
		goto q
	}
r:
	H = Fn12146(m, l0, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto a
q:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if n != 0 {
		goto s
	}
	r = d
t:
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(G)
	goto r
s:
	g = d
	h = n
u:
	o = 32
	if uint32(h) <= uint32(o) {
		goto v
	}
	p = h
w:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(p)
	i = g + 1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if q != 0 {
		g = i
		h = q
		goto u
	}
	r = i
	goto t
v:
	p = o
	goto w
b:
	return
m:
	e = *(*int32)(unsafe.Add(a, uint32(b)+32))
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if t == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+48))
	if u == 0 {
		goto e
	}
	v = Fn12230(m, u, j)
	a = m.M
	if v != 0 {
		f = v
		goto f
	}
e:
	L = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if L == 1 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if w == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+48))
	if x == 0 {
		goto c
	}
	y = Fn12230(m, x, j)
	a = m.M
	if y != 0 {
		f = y
		goto f
	}
c:
	N = Fn12167(m, j)
	a = m.M
	f = N
f:
	if f == 0 {
		goto a
	}
	c = f
	goto n
o:
	P = *(*int32)(unsafe.Add(a, uint32(c)+40))
	Q = Fn12146(m, l0, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn12535(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, F, f, b, e, q, r, s, c, t, g, u, h, G, v, w int32
	var n, x, H, I, J, i, y, j, z, k, K, A, B, o, C, L int32
	var N, O, P, Q, D, R, S, d, T, U, V, W, X, p, E int32
	l = 0
	if l1 == l {
		goto c
	}
	if l0 != 0 {
		goto h
	}
	f = l
i:
	b = l1
	e = l
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if q == 0 {
		goto j
	}
	s = q
k:
	b = s
	e = e + 1
	goto d
c:
	return
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	f = F
	goto i
l:
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f != 0 {
		goto m
	}
	if c != 0 {
		goto n
	}
o:
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if D == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[R].(func(*base.Module, int32))(m, D)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	if e != 0 {
		goto p
	}
q:
	T = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[T].(func(*base.Module, int32))(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if r == 0 {
		goto l
	}
	s = r
	goto k
m:
	if c == 0 {
		goto e
	}
	t = -1
	if c == 0 {
		n = t
		goto f
	}
	g = f
r:
	if g == 0 {
		n = t
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if u != 0 {
		goto s
	}
t:
	w = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if w != 0 {
		g = w
		goto r
	}
	n = 0
f:
	x = n
u:
	if x != 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	I = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[I].(func(*base.Module, int32))(m, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if i == 0 {
		goto b
	}
	y = -1
	if i == 0 {
		o = y
		goto g
	}
	j = f
v:
	if j == 0 {
		o = y
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if z != 0 {
		goto w
	}
x:
	B = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if B != 0 {
		j = B
		goto v
	}
	o = 0
g:
	C = o
y:
	if C != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[N].(func(*base.Module, int32))(m, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
s:
	h = u
z:
	if uint32(c) < uint32(h+20) {
		goto A
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if !(uint32(G) < uint32(c)) {
		x = 1
		goto u
	}
A:
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if v != 0 {
		h = v
		goto z
	}
	goto t
a:
	return
w:
	k = z
B:
	if uint32(i) < uint32(k+20) {
		goto C
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if !(uint32(K) < uint32(i)) {
		C = 1
		goto y
	}
C:
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	if A != 0 {
		k = A
		goto B
	}
	goto x
n:
	P = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[P].(func(*base.Module, int32))(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto o
D:
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if V == b {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
F:
	W = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[W].(func(*base.Module, int32))(m, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if p != 0 {
		goto G
	}
	E = d
H:
	b = E
	e = e - base.B2i32(p == 0)
	goto d
p:
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if d != 0 {
		goto D
	}
	goto q
E:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	goto F
G:
	E = p
	goto H
}
func Fn12642(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, p, l, f, g, h, q, i, r, j, z, k, A, s, t int32
	var e, n, u, B, C, v, w, x, y, D, o, E, F, G, b int32
	c = 0
	if l0 == c {
		b = c
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		b = c
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if p == 0 {
		goto c
	}
	l = c
	f = c
	g = p
d:
	h = f + base.B2i32(g&255 == 37)
	q = 1
	i = l + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l+d+q))))
	if r != 0 {
		l = i
		f = h
		g = r
		goto d
	}
	if h == 0 {
		b = d
		goto a
	}
	j = 0
	if h < j {
		b = j
		goto a
	}
	if uint32(h^2147483647) < uint32(i) {
		b = j
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[118]))
	k = m.T0[z].(func(*base.Module, int32) int32)(m, f+base.B2i32(g&255 == 37)+i+1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if k != 0 {
		goto e
	}
	o = j
f:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[F].(func(*base.Module, int32))(m, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	b = o
a:
	return b
c:
	return d
b:
	return 0
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if t != 0 {
		goto g
	}
h:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(k+(f+base.B2i32(g&255 == 37))+i))) = uint8(D)
	o = k
	goto f
g:
	e = k
	n = s
	u = t
i:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(u)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if B == 37 {
		goto j
	}
	v = e
k:
	w = 1
	x = n + w
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if y != 0 {
		e = v + w
		n = x
		u = y
		goto i
	}
	goto h
j:
	C = 37
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(C)
	v = e + 1
	goto k
}
func Fn12689(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, d, b, f, o, p, g, q, h, i, r, j, s, t, k, u int32
	var v, e, w, l, x, c int32
	n = m.G0
	d = n - 16
	m.G0 = d
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32(b) < 194 {
		goto a
	}
	if uint32(b) <= 223 {
		goto c
	}
	if uint32(b) <= 239 {
		goto d
	}
	i = 4
	if uint32(l2) < uint32(i) {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	j = r << 16
	if uint32(j|b<<24+191889408) < 4227858432 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if (s|t<<8|j)&12632256 == 8421504 {
		c = i
		goto b
	}
a:
	k = -1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u)+52)))
	if v&32 != 0 {
		c = k
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	e = 0
	Fn12326(m, l0, 5, 81, 2, e, e, e, e, 9317636, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	x = *(*int32)(unsafe.Add(a, uint32(l)+52))
	*(*int32)(unsafe.Add(a, uint32(l)+52)) = x | 32
	c = k
b:
	m.G0 = d + 16
	return c
c:
	f = 2
	if uint32(l2) < uint32(f) {
		goto a
	}
	o = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
	if -64 <= o {
		goto a
	}
	c = f
	goto b
d:
	if uint32(l2) < 3 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	g = p << 8
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if (g|q)&49344 != 32896 {
		goto a
	}
	h = (g | b<<16) & 991232
	if h == 0 {
		goto a
	}
	if h == 860160 {
		goto a
	}
	c = 3
	goto b
e:
	return 0
}
func Fn12703(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.M
	var l, f, g, i, j, d, n, o, k, a, b, p, q, e, r, s int32
	var h, t int32
	l = m.G0
	f = l - 48
	m.G0 = f
	if l0 != 0 {
		goto i
	}
	if l1 == 2 {
		goto b
	}
	if l1 != 32 {
		goto e
	}
	*(*int32)(unsafe.Add(c, uint32(f)+16)) = l2
	d = 0
	n = Fn12213(m, d, d, d, d, d, 7, l1, 2, d, l2, d, d, d, 8573246, f+16)
	c = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if n < 0 {
		goto b
	}
d:
	m.G0 = f + 48
	return
b:
	h = 0
	Fn12202(m, h, h, h, 7, h)
	c = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	goto d
f:
	*(*int32)(unsafe.Add(c, uint32(l0)+28)) = 2
	goto b
j:
	*(*int32)(unsafe.Add(c, uint32(f)+32)) = l2
	e = 0
	r = Fn12213(m, e, e, e, e, e, 7, l1, 2, e, l2, e, e, e, 8573246, f+32)
	c = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	if 0 <= r {
		goto d
	}
	goto f
e:
	switch l1 - 1 {
	case 0:
		goto k
	case 1, 2, 9, 10, 11, 12, 13, 14, 15, 16, 21, 25, 26, 27, 28, 29, 30, 34, 39, 40, 41, 44, 46, 52, 57, 62, 64, 65, 67, 71, 75, 76, 86, 89, 90, 92, 93, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 110, 111, 112:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		k = 8782231
		goto o
	case 6:
		goto p
	case 7:
		goto q
	case 8:
		goto r
	case 17:
		goto s
	case 18:
		goto t
	case 19:
		goto u
	case 20:
		goto v
	case 22:
		goto w
	case 23:
		goto x
	case 24:
		goto y
	case 31:
		goto z
	case 32:
		goto A
	case 33:
		goto B
	case 35, 36:
		goto C
	case 37:
		goto D
	case 38:
		goto E
	case 42:
		goto F
	case 43:
		goto G
	case 45:
		goto H
	case 47:
		goto I
	case 48:
		goto J
	case 49:
		goto K
	case 50:
		goto L
	case 51:
		goto M
	case 53:
		goto N
	case 54:
		goto O
	case 55:
		goto P
	case 56:
		goto Q
	case 58:
		goto R
	case 59:
		goto S
	case 60:
		goto T
	case 61:
		goto U
	case 63:
		goto V
	case 66:
		goto W
	case 68:
		goto X
	case 69:
		goto Y
	case 70:
		goto Z
	case 72:
		goto aa
	case 73:
		goto ab
	case 74:
		goto ac
	case 77:
		goto ad
	case 78:
		goto ae
	case 79:
		goto af
	case 80:
		goto ag
	case 81:
		goto ah
	case 82:
		goto ai
	case 83:
		goto aj
	case 84:
		goto ak
	case 85:
		goto al
	case 87:
		goto am
	case 88:
		goto an
	case 91:
		goto ao
	case 94:
		goto ap
	case 95:
		goto aq
	case 109:
		goto ar
	case 113:
		goto as
	case 114:
		goto g
	case 115:
		goto at
	case 116:
		goto au
	case 117:
		goto av
	default:
	}
	switch l1 - 1500 {
	case 0:
		goto aw
	case 1:
		goto ax
	case 2:
		goto ay
	case 3:
		goto az
	case 4:
		goto aA
	case 5:
		goto aB
	case 6:
		goto aC
	case 7:
		goto aD
	case 8:
		goto aE
	case 9:
		goto aF
	case 10:
		goto aG
	case 11:
		goto aH
	case 12:
		goto aI
	case 13:
		goto aJ
	case 14:
		goto aK
	case 15:
		goto g
	case 16:
		goto aL
	case 17:
		goto aM
	case 18:
		goto aN
	case 19:
		goto aO
	case 20:
		goto aP
	case 21:
		goto aQ
	case 22:
		goto aR
	case 23:
		goto aS
	case 24:
		goto aT
	case 25:
		goto aU
	case 26:
		goto aV
	case 27:
		goto aW
	case 28:
		goto aX
	case 29:
		goto aY
	case 30:
		goto aZ
	case 31:
		goto a0
	case 32:
		goto a1
	case 33:
		goto a2
	case 34:
		goto a3
	case 35:
		goto a4
	case 36:
		goto a5
	case 37:
		goto a6
	case 38:
		goto a7
	case 39:
		goto a8
	case 40:
		goto a9
	case 41:
		goto ba
	case 42:
		goto bb
	case 43:
		goto bc
	case 44:
		goto bd
	case 45:
		goto be
	case 46:
		goto bf
	case 47:
		goto bg
	case 48:
		goto bh
	case 49:
		goto bi
	case 50:
		goto bj
	case 51:
		goto bk
	case 52:
		goto bl
	case 53:
		goto bm
	case 54:
		goto bn
	case 55:
		goto bo
	case 56:
		goto bp
	case 57:
		goto bq
	default:
	}
l:
	k = 8847984
o:
	a = k
a:
	b = 0
	*(*int32)(unsafe.Add(c, uint32(f))) = b
	p = Fn12213(m, b, b, b, b, b, 7, l1, 2, b, b, b, b, b, a, f)
	c = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if 0 <= p {
		goto d
	}
	if l0 == 0 {
		goto b
	}
	goto f
br:
	*(*int32)(unsafe.Add(c, uint32(l0)+28)) = l1
	if l1 == 32 {
		goto j
	}
	goto e
i:
	g = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	if g != 0 {
		goto bs
	}
bt:
	if l1 != 2 {
		goto br
	}
	*(*int32)(unsafe.Add(c, uint32(l0)+28)) = 2
	goto b
bs:
	i = 1
	if uint32(g-i) < 2 {
		j = i
		goto h
	}
	if uint32(g-115) < 2 {
		j = i
		goto h
	}
	j = base.B2i32(uint32(g-1500) < 100)
h:
	if j != 0 {
		goto d
	}
	goto bt
c:
	return
bq:
	a = 8704451
	goto a
bp:
	a = 8403380
	goto a
bo:
	a = 8796871
	goto a
bn:
	a = 8796945
	goto a
bm:
	a = 8719826
	goto a
bl:
	a = 8913087
	goto a
bk:
	a = 8907313
	goto a
bj:
	a = 8484498
	goto a
bi:
	a = 8590991
	goto a
bh:
	a = 8710124
	goto a
bg:
	a = 8436728
	goto a
bf:
	a = 8591069
	goto a
be:
	a = 8590796
	goto a
bd:
	a = 8589328
	goto a
bc:
	a = 8392755
	goto a
bb:
	a = 8721439
	goto a
ba:
	a = 8437914
	goto a
a9:
	a = 8511675
	goto a
a8:
	a = 8722333
	goto a
a7:
	a = 8698073
	goto a
a6:
	a = 8843456
	goto a
a5:
	a = 8816206
	goto a
a4:
	a = 8897885
	goto a
a3:
	a = 8510638
	goto a
a2:
	a = 8659806
	goto a
a1:
	a = 8902004
	goto a
a0:
	a = 8391051
	goto a
aZ:
	a = 8396211
	goto a
aY:
	a = 8903988
	goto a
aX:
	a = 8872648
	goto a
aW:
	a = 8874390
	goto a
aV:
	a = 8838796
	goto a
aU:
	a = 8588863
	goto a
aT:
	a = 8395825
	goto a
aS:
	a = 8872672
	goto a
aR:
	a = 8698000
	goto a
aQ:
	a = 8750773
	goto a
aP:
	a = 8736022
	goto a
aO:
	a = 8533634
	goto a
aN:
	a = 8547728
	goto a
aM:
	a = 8396337
	goto a
aL:
	a = 8588482
	goto a
aK:
	a = 8711800
	goto a
aJ:
	a = 8510551
	goto a
aI:
	a = 8843851
	goto a
aH:
	a = 8510759
	goto a
aG:
	a = 8501018
	goto a
aF:
	a = 8590169
	goto a
aE:
	a = 8934476
	goto a
aD:
	a = 8543642
	goto a
aC:
	a = 8927668
	goto a
aB:
	a = 8394596
	goto a
aA:
	a = 8848283
	goto a
az:
	a = 8582861
	goto a
ay:
	a = 8838233
	goto a
ax:
	a = 8929579
	goto a
aw:
	a = 8592251
	goto a
r:
	a = 8601802
	goto a
z:
	a = 8762507
	goto a
au:
	a = 8392786
	goto a
at:
	a = 8551947
	goto a
g:
	a = 8464191
	goto a
as:
	a = 8934763
	goto a
ag:
	a = 8762168
	goto a
ar:
	a = 8750872
	goto a
aq:
	a = 8669475
	goto a
al:
	a = 8720911
	goto a
ak:
	a = 8935852
	goto a
n:
	a = 8464673
	goto a
m:
	a = 8391071
	goto a
ad:
	a = 9265304
	goto a
ae:
	a = 8826196
	goto a
A:
	a = 9286225
	goto a
B:
	a = 9271275
	goto a
ac:
	a = 9268582
	goto a
ab:
	a = 8880471
	goto a
T:
	a = 8907543
	goto a
w:
	a = 9268599
	goto a
ah:
	a = 8817123
	goto a
Q:
	a = 8907029
	goto a
P:
	a = 8917191
	goto a
R:
	a = 8915280
	goto a
ap:
	a = 8906663
	goto a
S:
	a = 8481132
	goto a
av:
	a = 8481272
	goto a
ai:
	a = 8906954
	goto a
aa:
	a = 9268569
	goto a
v:
	a = 8481211
	goto a
O:
	a = 8907108
	goto a
N:
	a = 8907146
	goto a
X:
	a = 8906991
	goto a
M:
	a = 8907068
	goto a
L:
	a = 8660290
	goto a
W:
	a = 8660250
	goto a
K:
	a = 8660208
	goto a
ao:
	a = 8895295
	goto a
aj:
	a = 8917005
	goto a
J:
	a = 8660751
	goto a
I:
	a = 8806536
	goto a
V:
	a = 8826742
	goto a
H:
	a = 8825374
	goto a
af:
	a = 9235406
	goto a
Z:
	a = 8753033
	goto a
Y:
	a = 8753184
	goto a
U:
	a = 8460261
	goto a
G:
	a = 8907211
	goto a
F:
	a = 8907181
	goto a
D:
	a = 8538880
	goto a
E:
	a = 8907287
	goto a
am:
	a = 8481169
	goto a
C:
	a = 8907258
	goto a
an:
	a = 8626288
	goto a
y:
	a = 9268624
	goto a
x:
	a = 8825789
	goto a
u:
	a = 8745530
	goto a
t:
	a = 8745492
	goto a
s:
	a = 8464618
	goto a
k:
	a = 8590594
	goto a
q:
	a = 8783238
	goto a
p:
	a = 8782266
	goto a
}
func Fn12775(m *base.Module, l0 int32) {
	a := m.M
	var b, x, h, c, i, j, y, k, z, A, B, d, l, C, e, D int32
	var E, n, F, G, o, p, q, f, r, s, H, t, I, J, K, g int32
	var u, L, v, N, O, w, P, Q, R, S int32
	if l0 != 0 {
		goto d
	}
e:
	return
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if b != 0 {
		goto f
	}
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if n != 0 {
		goto h
	}
i:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if o != 0 {
		goto j
	}
k:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if w != 0 {
		goto l
	}
b:
	R = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[R].(func(*base.Module, int32))(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto e
f:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if x == 0 {
		e = b
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h <= 0 {
		e = b
		goto c
	}
	c = 12
	i = h
	j = 0
m:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	k = *(*int32)(unsafe.Add(a, uint32(y+c)))
	if k != 0 {
		goto n
	}
	d = i
o:
	l = j + 1
	if l < d {
		c = c + 16
		i = d
		j = l
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	e = C
c:
	D = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[D].(func(*base.Module, int32))(m, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto g
n:
	z = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[z].(func(*base.Module, int32))(m, k)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		B = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		d = B
		goto o
	}
a:
	return
h:
	F = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[F].(func(*base.Module, int32))(m, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto i
j:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if 0 < p {
		goto p
	}
	v = o
q:
	N = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[N].(func(*base.Module, int32))(m, v)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto k
p:
	q = 0
	f = q
	r = p
	s = q
r:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	t = *(*int32)(unsafe.Add(a, uint32(H+f)))
	if t != 0 {
		goto s
	}
	g = r
t:
	u = s + 1
	if u < g {
		f = f + 8
		r = g
		s = u
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	v = L
	goto q
s:
	I = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[I].(func(*base.Module, int32))(m, t)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	g = K
	goto t
l:
	P = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[P].(func(*base.Module, int32))(m, w)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12826(m *base.Module, l0 int32) {
	a := m.M
	var t, u, e, v, f, w, g, c, h, x, i, b, j, k, y, z int32
	var l, A, n, B, C, D, o, E, p, d, q, F, G, H, r, I int32
	var J, s, K, L, N, O, P int32
	t = m.G0
	m.G0 = t - 32
	u = m.G0
	if u < 0 {
		goto b
	}
	if l0 != 0 {
		goto c
	}
d:
	P = m.G0
	m.G0 = P + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e != 0 {
		goto e
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f != 0 {
		goto g
	}
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g != 0 {
		goto i
	}
j:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto k
	}
l:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if o != 0 {
		goto m
	}
n:
	N = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[N].(func(*base.Module, int32))(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto d
e:
	Fn12827(m, e)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		goto f
	}
a:
	return
g:
	Fn12417(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto h
i:
	c = g
o:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn12828(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if h != 0 {
		c = h
		goto o
	}
	goto j
k:
	b = i
p:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if k != 0 {
		goto q
	}
r:
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l != 0 {
		goto s
	}
t:
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if n != 0 {
		goto u
	}
v:
	C = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[C].(func(*base.Module, int32))(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if j != 0 {
		b = j
		goto p
	}
	goto l
q:
	y = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[y].(func(*base.Module, int32))(m, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto r
s:
	Fn12417(m, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto t
u:
	Fn12826(m, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto v
m:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if 0 < E {
		goto w
	}
	s = o
x:
	K = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[K].(func(*base.Module, int32))(m, s)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto n
w:
	p = 0
	d = p
	q = p
y:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	G = *(*int32)(unsafe.Add(a, uint32(F+d)))
	Fn12829(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	r = q + 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if r < I {
		d = d + 4
		q = r
		goto y
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	s = J
	goto x
}
func Fn12867(m *base.Module, l0 int32) {
	a := m.M
	var h, D, c, d, E, b, i, t, F, G, g, H, I, J, j, k int32
	var l, n, u, K, v, e, o, p, q, r, w, L, x, f, y, N int32
	var O, P, Q, R, S, s, T, z, U, V, A, W, X, B, C, Y int32
	h = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h < D {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	return
g:
	c = h
	d = h
i:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b = E + c*24
	if 4 < d {
		s = d
		goto e
	}
	if c != 0 {
		goto j
	}
k:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	R = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn12868(m, l0, N, O, P, Q, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	s = d + 1
e:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if T&1 != 0 {
		goto l
	}
m:
	C = c + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if C < Y {
		c = C
		d = s
		goto i
	}
	goto h
j:
	i = 20
	t = c
n:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	g = G + i
	H = *(*int32)(unsafe.Add(a, uint32(g-20)))
	if F != H {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	J = *(*int32)(unsafe.Add(a, uint32(g-12)))
	if I != J {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k = *(*int32)(unsafe.Add(a, uint32(g-4)))
	if j == k {
		goto o
	}
	if j == 0 {
		goto p
	}
	if k == 0 {
		goto q
	}
	l = j
	n = k
r:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if u != K {
		goto s
	}
	v = 1
	if u != 0 {
		l = l + v
		n = n + v
		goto r
	}
	e = 1
a:
	if e == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if o == p {
		goto t
	}
	if o == 0 {
		goto u
	}
	if p == 0 {
		goto v
	}
	q = o
	r = p
w:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if w != L {
		goto x
	}
	x = 1
	if w != 0 {
		q = q + x
		r = r + x
		goto w
	}
	f = 1
b:
	if f != 0 {
		s = d
		goto e
	}
d:
	y = t - 1
	if y != 0 {
		i = i + 24
		t = y
		goto n
	}
	goto k
o:
	e = 1
	goto a
p:
	e = 0
	goto a
q:
	e = 0
	goto a
s:
	e = 0
	goto a
t:
	f = 1
	goto b
u:
	f = 0
	goto b
v:
	f = 0
	goto b
x:
	f = 0
	goto b
c:
	return
l:
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if z != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if A != 0 {
		goto A
	}
f:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	goto m
y:
	U = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[U].(func(*base.Module, int32))(m, z)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	goto z
A:
	W = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[W].(func(*base.Module, int32))(m, A)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	goto f
	goto f
}
func Fn12973(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, t, g, u, h, v, w, i, x, y, z, A, B, d, c, e int32
	var C, D, E, j, F, G, H, k, l, I, J, K, f, b, n, L int32
	var N, O, P, Q, R, o, p, S, q, T, U, V, W, r, X int32
	s = m.G0
	m.G0 = s - 32
	t = m.G0
	if t < 0 {
		goto f
	}
	if l0 == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if g&256 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = g | 256
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if h == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	i = Fn12974(m, v, h, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if i == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if d != 0 {
		goto h
	}
i:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = P
j:
	if q != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if U != 0 {
		goto a
	}
	V = Fn13090(m, 45)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	r = V
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = r
a:
	X = m.G0
	m.G0 = X + 32
	return
f:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
g:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	Fn12975(m, l1, l0, y, 8814154, z, A, 1, 8650346)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto c
l:
	Fn12973(m, b, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = b
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if R != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if o != 0 {
		r = o
		goto k
	}
	p = Fn13090(m, 45)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = p
	q = p
	goto j
h:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if c == 0 {
		goto m
	}
	if d == 0 {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = Fn12625(m, e, C)
	a = m.M
	if D != 0 {
		goto o
	}
p:
	F = *(*int32)(unsafe.Add(a, uint32(c)+48))
	G = Fn12237(m, F)
	a = m.M
	if G < 2 {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if e != 0 {
		goto r
	}
	k = 9272401
s:
	l = Fn12230(m, H, k)
	a = m.M
	if l == 0 {
		f = 0
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)+52))
	J = *(*int32)(unsafe.Add(a, uint32(I)+40))
	K = Fn12230(m, J, d)
	a = m.M
	f = K
e:
	b = f
d:
	if b != 0 {
		goto l
	}
	n = 0
	L = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	Fn12975(m, l1, l0, n, 8624354, L, N, 14, n)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	goto i
m:
	b = 0
	goto d
n:
	b = 0
	goto d
o:
	E = *(*int32)(unsafe.Add(a, uint32(c)+40))
	j = Fn12230(m, E, d)
	a = m.M
	if j != 0 {
		f = j
		goto e
	}
	goto p
q:
	b = 0
	goto d
r:
	k = e
	goto s
}
func Fn13178(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, s, b, t, i, j, g, e, k, u, c, v, l, w, n, x int32
	var y, o, z, A, B, C, D, d, p, E, q, F, G, H, I, r int32
	var f int64
	h = 0
	s = *(*int32)(unsafe.Add(a, _consts[118]))
	b = m.T0[s].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	r = b
e:
	return r
a:
	return 0
d:
	if l0 == 0 {
		r = h
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i != 0 {
		goto f
	}
g:
	H = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[H].(func(*base.Module, int32))(m, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return 0
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < j {
		goto h
	}
	q = i
i:
	F = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[F].(func(*base.Module, int32))(m, q)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto g
h:
	g = 0
	e = j
	k = h
j:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(u+g)))
	if c == 0 {
		d = e
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if v != 18 {
		d = e
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l == 0 {
		d = e
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if w == 18 {
		d = e
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n != 0 {
		goto k
	}
l:
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o != 0 {
		goto m
	}
c:
	B = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[B].(func(*base.Module, int32))(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = D
b:
	p = k + 1
	if p < d {
		g = g + 4
		e = d
		k = p
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = E
	goto i
k:
	x = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[x].(func(*base.Module, int32))(m, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto l
m:
	z = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[z].(func(*base.Module, int32))(m, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn13292(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, l, f, v, w, x, g, y, h, n, z, o, c, p, A, q int32
	var i, d, e, B, C, j, D, r, s, t, u, k int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if l == 0 {
		goto b
	}
	h = l
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if n == 0 {
		goto d
	}
	c = n
e:
	if uint32(c) <= uint32(l2) {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	i = c - q
	if uint32(i) < uint32(l2) {
		goto g
	}
	d = l2
h:
	if d != 0 {
		goto i
	}
j:
	if uint32(i) < uint32(l2) {
		goto k
	}
	j = 0
	D = *(*int32)(unsafe.Add(a, uint32(b)+52))
	r = D + d
	s = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if r != s {
		goto l
	}
	t = j
m:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	u = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(s) <= uint32(u) {
		k = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u + d
	k = j
a:
	return k
b:
	f = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	w = *(*int32)(unsafe.Add(a, uint32(b)+40))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	g = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, f<<(uint(w)%32), f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	if g == 0 {
		k = f
		goto a
	}
	h = g
	goto c
n:
	return 0
d:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	o = int32(1) << (uint(z) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	c = o
	goto e
f:
	if c != 0 {
		goto o
	}
p:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	A = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A
	return p
o:
	base.MemoryCopy(m, h, l1-c, c)
	goto p
g:
	d = i
	goto h
i:
	base.MemoryCopy(m, h+q, l1-l2, d)
	goto j
k:
	e = l2 - d
	if e != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	C = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C
	return 0
q:
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	base.MemoryCopy(m, B, l1-e, e)
	goto r
l:
	t = r
	goto m
}
func Fn13304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, c, z, e, b, h, f, n, o, p, i, q, r, A, j, g int32
	var s, k, t, B, u, v, w, l, C, D, E, x, F, G, d, H int32
	_ = F
	y = m.G0
	c = y - 16
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	e = m.G0
	b = e + -64
	m.G0 = b
	h = -2
	f = c + 12
	if f == 0 {
		d = h
		goto a
	}
	n = 0
	if base.B2i32(l2 == n)&base.B2i32(l3 != n) != 0 {
		d = h
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o != 0 {
		goto c
	}
	p = 1
d:
	if p == 0 {
		d = h
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	q = 8
	r = Fn13277(m, e+-56, -1, q, 15, q, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if r != 0 {
		d = r
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	g = l3
	s = j
	k = o
e:
	if s == 0 {
		goto f
	}
	t = k
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if B == 0 {
		goto h
	}
	if g != 0 {
		goto i
	}
	u = 4
j:
	v = g
	w = u
k:
	l = Fn13281(m, e+-56, w)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if l == 0 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(f))) = E - l0
	if l != 1 {
		goto m
	}
	x = 0
n:
	F = Fn13278(m, e+-56)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	d = x
a:
	m.G0 = b - -64
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	m.G0 = c + 16
	return d
c:
	p = l0
	goto d
b:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	t = 0
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	v = 0
	w = 4
	goto k
i:
	u = 0
	goto j
l:
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g = v
	s = D
	k = t
	goto e
m:
	x = l
	goto n
}
func Fn13325(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, k, l, n, o, b, p, q, r, s, t, u, v, g, w, x int32
	var d, y, z, A, h, B, i, e, C int32
	var j, D, f int64
	c = 0
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < c {
		goto e
	}
	if l0 == 0 {
		e = c
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n != 0 {
		e = c
		goto a
	}
	Fn13691(m, l0+2708)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	if b != 0 {
		goto f
	}
g:
	y = Fn13366(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y == 0 {
		e = c
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(A)))
	if h == 131071 {
		goto h
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2009)))
	if B&128 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = h
c:
	e = 1
a:
	C = m.G0
	m.G0 = C + 32
	return e
e:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+280))
	q = *(*int32)(unsafe.Add(a, uint32(b)+284))
	r = *(*int32)(unsafe.Add(a, uint32(b)+276))
	s = *(*int32)(unsafe.Add(a, uint32(b)+272))
	t = *(*int32)(unsafe.Add(a, uint32(b)+376))
	Fn13324(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	g = 0
	base.MemoryFill(m, v, g, int32(384))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	*(*int32)(unsafe.Add(a, uint32(w)+376)) = t
	j = 0
	if l0 == g {
		f = j
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x != 0 {
		f = j
		goto d
	}
	D = *(*int64)(unsafe.Add(a, uint32(l0)+2008))
	f = D
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	if f&4096 != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(d)+276)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+272)) = s
	goto g
j:
	*(*int32)(unsafe.Add(a, uint32(d)+280)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = q
	goto k
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 65277
	goto c
i:
	i = 256
	*(*int32)(unsafe.Add(a, uint32(l0)+2036)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = i
	goto c
}
func Fn13398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var k, l, c, n, o, p, d, b, e, q, f, g, h, r, i, j int32
	var s, t, u, v, w, x int32
	if l1 != 0 {
		goto e
	}
	c = 0
	if l0 == c {
		d = c
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n != 0 {
		d = c
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	p = *(*int32)(unsafe.Add(a, uint32(o)+80))
	d = p
c:
	b = d
f:
	e = 0
	q = base.B2i32(e < b)
	if q == e {
		goto g
	}
	if e < b {
		goto h
	}
	f = 0
i:
	if 5 <= f {
		goto j
	}
	g = f
k:
	h = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[119])))
	switch l2 - 9 {
	case 0:
		goto l
	case 1:
		goto m
	case 2, 3, 4, 5:
		goto d
	case 6:
		goto n
	default:
	}
	if 3 <= uint32(l2-65537) {
		goto d
	}
	if l3 < h {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+20)))
	if r&4 != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l5)+28))
	if i&1 != 0 {
		goto a
	}
	if i&2 != 0 {
		goto o
	}
	j = 0
p:
	if j != 0 {
		goto a
	}
	if uint32(b) < 3 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l5)+32))
	if s == 772 {
		goto b
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l5)+16)))
	if t&390 != 0 {
		goto b
	}
a:
	return 0
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+216))
	l = *(*int32)(unsafe.Add(a, uint32(k)+80))
	b = l
	goto f
g:
	return base.B2i32(l2 != 262151) | base.B2i32(79 < l3)
h:
	f = b
	goto i
j:
	g = 5
	goto k
b:
	return 1
d:
	if h <= l3 {
		goto b
	}
	goto a
m:
	if uint32(b) <= 2 {
		goto b
	}
	goto a
n:
	if b == 1 {
		goto b
	}
	goto a
l:
	if l0 == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(v)+116))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+40)))
	if x&8 == 0 {
		goto q
	}
	if l4 == 256 {
		goto a
	}
	if 65277 < l4 {
		goto a
	}
	goto b
o:
	j = base.B2i32(4 <= uint32(b))
	goto p
q:
	if 771 <= l4 {
		goto b
	}
	goto a
	goto a
}
func Fn13568(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, r, b, f, s, k, l, n, e, t, u, v, w, x, g, y int32
	var z, A, B, C, D, E, F, G, H, I, J, K, L, o, N, h int32
	var O, i, p, P, j, Q, c, R, S, T, U, q int32
	_, _, _, _ = z, I, K, T
	d = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f|s != 0 {
		goto e
	}
	q = 1
f:
	m.G0 = b + 16
	return q
e:
	k = l0 + 12
	if f != 0 {
		goto g
	}
	l = k
h:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	e = Fn14229(m, 23329300)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e == 0 {
		c = d
		goto b
	}
	u = Fn14237(m, e, 108, 3, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u <= 0 {
		c = d
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	x = *(*int32)(unsafe.Add(a, uint32(n)+672))
	g = Fn14935(m, b+12, 9076920, 0, 9092375, 4, w, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if g == 0 {
		c = d
		goto b
	}
	z = Fn14963(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
i:
	B = Fn14894(m, g, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if D != 0 {
		goto c
	}
	E = Fn14248(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto i
	}
c:
	Fn14922(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if H == 0 {
		goto j
	}
	K = Fn14964(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if o == 0 {
		i = d
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = Fn13542(m, o, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if h <= 0 {
		i = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	i = h
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 0 {
		c = i
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = Fn13541(m, p, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if j <= 0 {
		c = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	c = j
b:
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15598(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = Fn14230(m, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	q = base.B2i32(0 < c)
	goto f
g:
	l = f + 4
	goto h
a:
	return 0
j:
	I = Fn14966(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	c = d
	goto b
}
func Fn13783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, b, s, t, e, h, u, v, i, j, k, l, c, f, n, o int32
	var p, q, r, w, x, y, z, A, B, C, d int32
	g = 1
	b = l3 + l1*28
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if s == 0 {
		d = g
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if t != 0 {
		d = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	if 30 < uint32(l1) {
		goto c
	}
	e = l2 & 2048
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(h)+116))
	v = *(*int32)(unsafe.Add(a, uint32(u)+40))
	i = v & 8
	if e|i == 0 {
		goto f
	}
	k = int32(uint32(e) >> 11)
	l = 0
	if base.B2i32(i == l)&base.B2i32(e != l) != 0 {
		c = k
		goto b
	}
	if int32(base.Ui32(int32(1049100287))>>(uint(l1)%32))&1 != 0 {
		c = k
		goto b
	}
	return 1
a:
	return d
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	B = Fn13873(m, l0, l2, y, z, A, l4, l5)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto d
	}
	d = B
	goto a
b:
	if c == 0 {
		goto e
	}
	if int32(base.Ui32(int32(8399193))>>(uint(l1)%32))&1 == 0 {
		goto e
	}
	return 1
f:
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	c = base.B2i32(771 < j) & base.B2i32(j != 65536)
	goto b
e:
	f = 1
	n = int32(base.Ui32(int32(546275327)) >> (uint(l1) % 32))
	if (n|int32(uint32(l2)>>7)|c)&f == 0 {
		d = f
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	p = 0
	if c|base.B2i32(o == p)|n&1 == p {
		d = f
		goto a
	}
	if o != 0 {
		goto g
	}
	q = 20
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1*36+23324880+q)))
	if r == 0 {
		goto c
	}
	w = m.T0[r].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, b, l2, l4, l5)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	return w
g:
	q = 16
	goto h
d:
	return 0
}
func Fn13824(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, o, f, k, p, q, r, s, t, u, l, v, w, g, i, d int32
	var e, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int32
	var b, c, N, O, n, P, h int32
	j = 0
	o = m.G0
	f = o - 16
	m.G0 = f
	k = *(*int32)(unsafe.Add(a, uint32(l0)+2092))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	p = *(*int32)(unsafe.Add(a, uint32(l0)+2284))
	if p == j {
		g = k
		goto c
	}
	q = Fn13453(m, l0, f+4, f+10)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 1 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+2396))
	switch s {
	case 0:
		goto g
	case 1:
		goto h
	default:
		g = k
	}
c:
	if g != 0 {
		i = g
		goto e
	}
	h = 2
d:
	m.G0 = f + 16
	return h
b:
	Fn14959(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn14960(m, 8975409, c, 8823924)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	n = 0
	Fn13931(m, l0, 80, 786691, n, n)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	h = b
	goto d
e:
	d = 0
	e = 121
	x = Fn15882(m, l1, 0, 2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		b = d
		c = e
		goto b
	}
	z = Fn15871(m, l1, 2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		b = d
		c = e
		goto b
	}
	B = Fn15871(m, l1, 2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		b = d
		c = e
		goto b
	}
	D = Fn15882(m, l1, 0, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		b = d
		c = e
		goto b
	}
	F = Fn27955(m, i)
	a = m.M
	G = Fn15885(m, l1, i, F, 2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		b = d
		c = e
		goto b
	}
	I = Fn15872(m, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		b = d
		c = e
		goto b
	}
	K = Fn15872(m, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		b = d
		c = e
		goto b
	}
	h = 1
	goto d
a:
	return 0
f:
	b = 2
	c = 93
	goto b
i:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+2292))
	if l != 0 {
		i = l
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	g = w
	goto c
h:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+2092))
	g = u
	goto c
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+2288))
	if t != 1 {
		goto i
	}
	h = 2
	goto d
}
func Fn13839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, b, i, p, q, r, s, t, j, u, e, h, v, w, x, y int32
	var z, A, k, B, C, D, l, E, F, G, H, c, d, I, J, n int32
	var K, f int32
	var g, L int64
	o = m.G0
	b = o - 16
	m.G0 = b
	i = Fn13972(m, l0, b+12, b+8)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if i != 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q < 772 {
		goto g
	}
	if l2 != 128 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if r != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+2284))
	if s == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+2436))
	if t != 0 {
		goto c
	}
	j = Fn13781(m, l0, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if uint32(j) < 2 {
		f = j
		goto d
	}
c:
	e = 786691
	h = 739
	v = Fn15882(m, l1, 43, 2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		c = h
		d = e
		goto b
	}
	x = Fn15871(m, l1, 2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		c = h
		d = e
		goto b
	}
	z = Fn15871(m, l1, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		c = h
		d = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if k < B {
		goto e
	}
	g = base.I64_extend_i32_s(k)
h:
	C = Fn15882(m, l1, g, 2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto i
	}
	c = 745
	d = e
b:
	Fn14959(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn14960(m, 8975409, c, 8526352)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	n = 0
	Fn13931(m, l0, 80, d, n, n)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = 0
d:
	m.G0 = b + 16
	return f
a:
	return 0
f:
	c = 722
	d = i
	goto b
g:
	f = 2
	goto d
e:
	l = 750
	E = Fn15872(m, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		c = l
		d = e
		goto b
	}
	G = Fn15872(m, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		c = l
		d = e
		goto b
	}
	f = 1
	goto d
i:
	L = int64(*(*int32)(unsafe.Add(a, uint32(b)+12)))
	if base.B2i32(g <= L) == 0 {
		g = g - 1
		goto h
	}
	goto e
	goto e
}
func Fn14099(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, w, c, x, h, y, z, e, i, j, A, k, B, C, D, E int32
	var l, n, F, g, d, o, G, H, I, p, q, J, r, K, L, N int32
	var O, s, t, P, u, Q, R, v, b int32
	f = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	if l1 == f {
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if x&1 == 0 {
		e = f
		goto c
	}
	h = 1
	y = Fn14242(m, l0, 9225772, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y == 1 {
		e = h
		goto c
	}
	b = -1
a:
	m.G0 = c + 16
	return b
d:
	b = f
	goto a
c:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i != 0 {
		goto e
	}
	u = 2
	Q = Fn14242(m, l0, 9209755, u)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q != 2 {
		goto f
	}
	v = e | u
g:
	b = v
	goto a
b:
	return 0
e:
	if i <= 0 {
		b = e
		goto a
	}
	j = c + 14
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(k&15)+uint32(_consts[120]))))
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(B)
	C = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>4))+uint32(_consts[120]))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(C)
	D = Fn14242(m, l0, c+14, 2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D != 2 {
		goto h
	}
	l = 2
	n = e | l
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	if F < l {
		b = n
		goto a
	}
	g = n
	d = 1
i:
	o = 35
	G = base.I32_div_u_s(d, o)
	if d == G*o {
		goto j
	}
	p = g
k:
	q = c + 14
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(J+d))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(r&15)+uint32(_consts[120]))))
	*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(K)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r)>>4))+uint32(_consts[120]))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(L)
	N = Fn14242(m, l0, c+14, 2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N != 2 {
		goto l
	}
	s = p + 2
	t = d + 1
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	if t < P {
		g = s
		d = t
		goto i
	}
	b = s
	goto a
h:
	b = -1
	goto a
j:
	H = Fn14242(m, l0, 9326542, 2)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if H == 2 {
		p = g + 2
		goto k
	}
	b = -1
	goto a
l:
	b = -1
	goto a
f:
	v = -1
	goto g
}
func Fn14135(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, i, o, j, p, q, r, k, s, t, u, l, f, v, g int32
	var b, n, w, c, x, y, z, h int32
	d = 0
	if l1 == d {
		h = d
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if e == 0 {
		goto c
	}
	if l2 != 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if j == 0 {
		goto c
	}
	p = m.T0[j].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return p
b:
	return h
c:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if r == 5 {
		g = -1
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	switch k + 4 {
	case 0:
		goto g
	default:
		g = k
	case 5:
		goto h
	case 9:
		goto i
	case 10:
		goto j
	}
f:
	if l2 != 0 {
		goto k
	}
	n = Fn14086(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	c = n
l:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if x != 5 {
		goto d
	}
	if c == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y | 64
d:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = base.B2i32(z != 0)
	goto b
e:
	i = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if i == 0 {
		goto c
	}
	m.T0[i].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return 1
	}
a:
	return 0
g:
	f = Fn15838(m, 8, 8973715, 299)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if f == 0 {
		h = d
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	goto d
i:
	l = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	return l
h:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	return 1
j:
	s = Fn16067(m, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	return 1
k:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 549755813888
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	c = b
	goto l
}
func Fn14167(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, d, r, s, c, t, u, f, i, v, w, x, y, z, j, k int32
	var A, B, C, D, g, E, l, F, G, n, e, H, o, p, I, J int32
	var h, K, b int32
	q = m.G0
	d = q - 16
	m.G0 = d
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if r&3 == 0 {
		b = l1
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = m.T0[s].(func(*base.Module) int32)(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0+u)))
	if f == 0 {
		goto e
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if v&1 != 0 {
		goto f
	}
	y = Fn14033(m, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = y
g:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k == 0 {
		goto c
	}
	A = m.T0[k].(func(*base.Module, int32) int32)(m, d+12)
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
	Fn14960(m, 8980729, 263, 8992541)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 13, 164, g, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	b = g
b:
	m.G0 = d + 16
	return b
d:
	if l2 == 0 {
		goto h
	}
	Fn14959(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn14960(m, 8980729, 288, 8992541)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 13, 164, h, h)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		b = h
		goto b
	}
a:
	return 0
e:
	i = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if i == 0 {
		goto d
	}
	b = i
	goto b
f:
	w = Fn16077(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = w
	goto g
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if 0 < l {
		goto i
	}
j:
	p = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if p != 0 {
		b = p
		goto b
	}
	goto d
i:
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = l
	e = F
k:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if G == H {
		goto l
	}
	o = n - 1
	if o != 0 {
		n = o
		e = e + 24
		goto k
	}
	goto j
l:
	b = e + 4
	goto b
h:
	b = 0
	goto b
}
func Fn14237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, r, h, i, s, t, j, u, c, k, l, v, w, x, y, d int32
	var z, A, n, e, B, f, o, p, C, D, E, F, g, b, G int32
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < 0 {
		goto d
	}
	if l0 == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h != 0 {
		goto f
	}
g:
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14960(m, 8987039, 681, 8702871)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 32, 121, j, j)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	b = -2
b:
	G = m.G0
	m.G0 = G + 32
	return b
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b = -1
	goto b
h:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k == 0 {
		goto i
	}
	if c == 0 {
		goto j
	}
k:
	l = 0
	v = m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, 6, l3, l, l1, l2, 1, l)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = v
l:
	if d <= 0 {
		g = d
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+32))
	n = A
m:
	e = m.T0[n].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o == 0 {
		goto n
	}
	if f == 0 {
		goto o
	}
p:
	p = 0
	C = m.T0[f].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, 134, l3, p, l1, l2, e, p)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	b = C
	goto b
f:
	i = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if i != 0 {
		goto h
	}
	goto g
a:
	return 0
c:
	b = g
	goto b
j:
	x = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, 6, l3, l1, l2, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = x
	goto l
i:
	if c != 0 {
		goto k
	}
	n = i
	goto m
o:
	E = m.T0[o].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, 134, l3, l1, l2, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = E
	goto c
n:
	if f != 0 {
		goto p
	}
	g = e
	goto c
}
func Fn14281(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, g, h, p, i, q, r, e, s, f, t, u, v, j, w int32
	var x, y, z, A, k, B, C, l, D, c, E, F, G, H, n, I int32
	var J, d int32
	_, _ = F, I
	o = m.G0
	b = o - 16
	m.G0 = b
	g = 98
	h = Fn27947(m, l1, g)
	a = m.M
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if p == g {
		goto c
	}
	i = 0
d:
	if l0 == 0 {
		goto e
	}
	f = Fn15851(m, l0, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if f == 0 {
		goto f
	}
	c = Fn14229(m, 23329300)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = H & -1
	if i != 0 {
		goto h
	}
	n = 17
i:
	I = Fn14237(m, c, 106, n, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	d = c
b:
	m.G0 = b + 16
	return d
c:
	i = h
	goto d
e:
	Fn14959(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn14960(m, 8985122, 67, 8830130)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 15, 786690, e, e)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		d = e
		goto b
	}
a:
	return 0
f:
	Fn14959(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn14960(m, 8985122, 73, 8830130)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	j = 0
	w = *(*int32)(unsafe.Add(a, _consts[66]))
	Fn14961(m, 2, w, 9234036, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[66]))
	Fn14959(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y&-17 == 44 {
		goto j
	}
	Fn14960(m, 8985122, 83, 8830130)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 32, 524290, l, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = j
	goto b
j:
	Fn14960(m, 8985122, 81, 8830130)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 32, 128, k, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = j
	goto b
g:
	F = Fn27885(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = 0
	goto b
h:
	n = 1
	goto i
}
func Fn14434(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, p, i, j, q, r, k, s, l, t, e, u, b, v, f, g int32
	var w, x, y, z, c, h, n, o int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(l1) <= uint32(d) {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(l1) <= uint32(p) {
		goto e
	}
	if 1610612733 <= uint32(l1) {
		goto f
	}
	l = 3
	t = base.I32_div_u_s(l1+l, l)
	e = t << 2
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if u&1 != 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = Fn15840(m, x, e, 8978226, 95)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	c = y
c:
	if c != 0 {
		h = c
		goto d
	}
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	return l1
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i == 0 {
		goto a
	}
	j = l1 - d
	if j == 0 {
		goto a
	}
	base.MemoryFill(m, d+i, int32(0), j)
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	return l1
f:
	Fn14959(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	Fn14960(m, 8978226, 88, 8423546)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	k = 0
	Fn14961(m, 7, 524550, k, k)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return 0
	}
b:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = l1 - n
	if o == 0 {
		goto a
	}
	base.MemoryFill(m, h+n, int32(0), o)
	goto a
g:
	b = Fn15838(m, e, 8978226, 60)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == 0 {
		c = b
		goto c
	}
	if b == 0 {
		c = b
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != 0 {
		goto h
	}
i:
	Fn15848(m, f, g, 8978226, 64)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	h = b
	goto d
h:
	base.MemoryCopy(m, b, f, g)
	goto i
}
func Fn14578(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, b, L, n, c, g, N, O, P, h, v, o, Q, w, R, S int32
	var T, x, y, z, A, U, p, e, i, V, W, X, j, B, q, Y int32
	var C, Z, aa, ab, D, E, F, k, ac, G, ad, H, ae, af, I, ag int32
	var f, r, ah, ai, aj, d, s, ak, t, al, am, J, an, ao, l, K int32
	u = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == u {
		goto b
	}
	if b == 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	n = L
j:
	if n <= 0 {
		goto b
	}
	c = u
k:
	g = 0
	if b == g {
		h = g
		goto c
	}
	if c < 0 {
		h = g
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if N <= c {
		h = g
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O+c<<2)))
	h = P
c:
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	o = *(*int32)(unsafe.Add(a, uint32(v)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = o - Q
	if w != 0 {
		goto l
	}
	if o == 0 {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(v)+16))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	T = Fn27942(m, R, S, o)
	a = m.M
	x = T
n:
	y = x
o:
	if y != 0 {
		goto p
	}
	A = c | c>>31 + 1
	if b == 0 {
		goto q
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	p = U
r:
	if A < p {
		goto s
	}
t:
	k = Fn16814(m, b, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if G == 0 {
		goto u
	}
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	H = ad
v:
	if H == 1 {
		goto w
	}
b:
	K = 0
x:
	return K
w:
	if k == 0 {
		goto y
	}
	f = 0
	r = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if r == f {
		d = f
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if ah <= f {
		d = f
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+0)))
	d = aj
f:
	if d == 0 {
		l = f
		goto d
	}
	if l2&-5 != 1 {
		goto z
	}
g:
	Fn14959(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn14960(m, 8974970, 433, 8995785)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	J = 0
	Fn14961(m, 11, 122, J, J)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	l = 0
d:
	K = l
	goto x
i:
	n = -1
	goto j
l:
	x = w
	goto n
m:
	y = 0
	goto o
p:
	z = c + 1
	if z < n {
		c = z
		goto k
	}
	goto b
q:
	p = -1
	goto r
s:
	e = A
A:
	i = 0
	if b == i {
		j = i
		goto e
	}
	if e < 0 {
		j = i
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if V <= e {
		j = i
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W+e<<2)))
	j = X
e:
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	q = *(*int32)(unsafe.Add(a, uint32(B)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = q - Y
	if C != 0 {
		goto B
	}
	if q == 0 {
		goto C
	}
	Z = *(*int32)(unsafe.Add(a, uint32(B)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ab = Fn27942(m, Z, aa, q)
	a = m.M
	D = ab
D:
	E = D
E:
	if E == 0 {
		goto b
	}
	F = e + 1
	if F < p {
		e = F
		goto A
	}
	goto t
B:
	D = C
	goto D
C:
	E = 0
	goto E
a:
	return 0
u:
	H = -1
	goto v
y:
	Fn14959(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn14960(m, 8974970, 442, 8808566)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	I = 0
	Fn14961(m, 11, 786690, I, I)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	l = 0
	goto d
F:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = ao
	goto d
z:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	switch s - 1 {
	case 0, 4:
		t = s
		goto h
	default:
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ak != 0 {
		t = s
		goto h
	}
	t = 0
h:
	if t == l2 {
		goto F
	}
	goto g
	goto g
}
func Fn14636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, h, c, f, i, b, j, k, l, g, n, o, p, q, r, s int32
	var e int32
	d = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	if l0 == d {
		e = d
		goto c
	}
	f = Fn27939(m, l0, c+12, 10)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if b == 0 {
		goto d
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if j == 0 {
		goto d
	}
	if uint32(l0+l1) < uint32(b) {
		e = d
		goto c
	}
d:
	if f < 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	if b == 0 {
		goto e
	}
	if l0-b == 0-l1 {
		goto e
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch o - 65 {
	case 0:
		goto g
	default:
	case 2:
		goto h
	case 15:
		goto i
	case 20:
		goto j
	}
	Fn14959(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn14960(m, 8979801, 394, 8761292)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	Fn14961(m, 13, 186, 8989011, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = d
c:
	m.G0 = c + 16
	return e
a:
	return 0
f:
	Fn14959(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn14960(m, 8979801, 365, 8761292)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 13, 187, g, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = d
	goto c
b:
	e = 1
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 128
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 128
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 192
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 64
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	goto b
}
func Fn14735(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, n, o, g, p, q, r, d, b, s, t, u, h, v, c, e int32
	var w, i, x, y, z, A, B, C, D, j, E, F, G, k, H, l int32
	if l0 != 0 {
		goto e
	}
f:
	Fn14959(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn14960(m, 8988728, 1163, 8411145)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 16, 786690, g, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return 0
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d = 0
	b = Fn14824(m, q, f, r, d, d, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if b < 0 {
		goto h
	}
	if l1 == 0 {
		goto b
	}
	if b == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c != 0 {
		i = c
		goto c
	}
	e = Fn15838(m, b, 8988728, 1179)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if e != 0 {
		i = e
		goto c
	}
	return 0
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f != 0 {
		goto g
	}
	goto f
a:
	return 0
h:
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14960(m, 8988728, 1171, 8411145)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 16, 524550, h, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return 0
d:
	return l
b:
	l = b
	goto d
c:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	A = Fn14824(m, x, y, z, i, b, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto i
	}
	if c == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = H + b
	goto b
i:
	Fn14959(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn14960(m, 8988728, 1185, 8411145)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 16, 524304, j, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if c != 0 {
		l = 0
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn15841(m, F, 8988728, 1187)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	return k
}
func Fn14878(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, z, A, B, j, f, g, l, q, c, C, D, r, E, s int32
	var t, k, h, n, u, F, o, G, p, H, I, v, w, J, i, K int32
	var x, L, N, O, y, d int32
	e = 0
	if l1 == e {
		d = e
		goto a
	}
	if l2 == 0 {
		d = e
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if b == 0 {
		d = e
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if z == 0 {
		d = e
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = A & -16
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = l1
	f = l2
	g = B
	l = e
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if g != 0 {
		goto d
	}
	t = j
	k = f
	h = l
	n = q
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	F = base.I32_div_s(k+n+4095, int32(4096))
	o = F << 12
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if G < o {
		goto f
	}
	v = u
	w = n
g:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	i = Fn14239(m, J, v+w, k)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if i <= 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	j = t
	f = k
	g = i
	l = h
	goto c
a:
	return d
i:
	d = y
	goto a
d:
	if g < f {
		goto j
	}
	c = f
k:
	if c != 0 {
		goto l
	}
m:
	D = *(*int32)(unsafe.Add(a, uint32(b)+16))
	r = D + c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E - c
	s = c + l
	if f <= g {
		d = s
		goto a
	}
	t = j + c
	k = f - c
	h = s
	n = r
	goto e
j:
	c = g
	goto k
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	base.MemoryCopy(m, j, C+q, c)
	goto m
f:
	p = Fn15840(m, u, o, 8983848, 97)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if p == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	I = *(*int32)(unsafe.Add(a, uint32(b)+16))
	v = p
	w = I
	goto g
b:
	return 0
n:
	return 0
h:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	L = *(*int32)(unsafe.Add(a, uint32(x)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	O = *(*int32)(unsafe.Add(a, uint32(x)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = N | O&15
	if 0 <= i {
		d = h
		goto a
	}
	if 0 < h {
		goto o
	}
	y = i
p:
	goto i
o:
	y = h
	goto p
}
func Fn16136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, t, f, u, b, d, v, h, e, i, j, w, k, x, l, g int32
	var n, o, p, y, q, z, r, c, A int32
	if l3 == 0 {
		b = l1
		goto b
	}
	if uint32(l1) < 4 {
		b = l1
		goto b
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0+2))))
	if s^48111|(t^191) != 0 {
		b = l1
		goto b
	}
	f = l1 - 3
	if f != 0 {
		goto c
	}
d:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+f))) = uint8(u)
	b = f
b:
	if l2&2 != 0 {
		goto e
	}
	if l2&4 != 0 {
		goto f
	}
	g = 0
g:
	n = l0 + g
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	switch o - 10 {
	case 0, 3:
		c = g
		goto a
	default:
	}
	p = base.I32_extend8_s(o)
	if uint32(p) <= 127 {
		goto h
	}
	q = 0
i:
	if q != 0 {
		goto j
	}
k:
	r = g + 1
	if b != r {
		g = r
		goto g
	}
l:
	c = b
a:
	A = 10
	*(*uint16)(unsafe.Add(a, uint32(l0+c))) = uint16(A)
	return c + 1
c:
	base.MemoryCopy(m, l0, l0+3, f)
	goto d
e:
	d = b
m:
	v = int32(*(*int8)(unsafe.Add(a, uint32(l0+d))))
	if 32 < v {
		goto n
	}
	if 0 < d {
		d = d - 1
		goto m
	}
	h = -1
o:
	c = h + 1
	goto a
n:
	h = d
	goto o
f:
	e = 0
p:
	i = l0 + e
	j = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	if uint32(j) <= 127 {
		goto q
	}
	k = 0
r:
	if k == 0 {
		c = e
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	switch x - 10 {
	case 0, 3:
		c = e
		goto a
	default:
	}
	l = e + 1
	if b != l {
		e = l
		goto p
	}
	goto l
q:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[121]))))
	k = base.B2i32(1024&w != 0)
	goto r
h:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[121]))))
	q = base.B2i32(64&y != 0)
	goto i
j:
	z = 32
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(z)
	goto k
}
func Fn16208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, b, w, e, A, p, B, f, c, q, j, C, D, E, k, F int32
	var G, H, I, x, y, J, K, L, d, z, N, g, O, l, P, Q int32
	var R, S, T, U, V, r, h, s, W, t, n, X, Y, Z, o, aa int32
	var ab, ac, ad, u, v int32
	_ = ac
	i = 0
	b = l0 + 12
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if w != 0 {
		p = w
		goto e
	}
	e = Fn16444(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if e != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		p = e
		goto e
	}
	v = 0
f:
	return v
e:
	if p == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	f = B
m:
	if 0 < f {
		goto n
	}
	y = i
o:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	K = Fn16457(m, J, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		u = i
		goto g
	}
	d = y
p:
	z = Fn16067(m, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if z == 0 {
		goto b
	}
	g = Fn14131(m, 23564128)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	l = Fn14131(m, 23328344)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if l == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	R = Fn16457(m, Q, l)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto h
	}
	Fn14068(m, l, l2, l3)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	r = g
q:
	if r == 0 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	n = 0
	if t == n {
		o = n
		goto c
	}
	if d < 0 {
		o = n
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(t)))
	if X <= d {
		o = n
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(t)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+d<<2)))
	o = Z
c:
	Fn16966(m, o)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	ac = Fn16463(m, ab, d, r)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	u = 1
g:
	v = u
	goto f
a:
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 10276
	goto k
l:
	f = -1
	goto m
n:
	c = i
s:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	j = 0
	if q == j {
		k = j
		goto d
	}
	if c < 0 {
		k = j
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	if C <= c {
		k = j
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(q)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D+c<<2)))
	k = E
d:
	F = Fn16821(m, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn16077(m, F)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == l1 {
		d = c
		goto p
	}
	x = c + 1
	if f != x {
		c = x
		goto s
	}
	y = f
	goto o
b:
	r = 0
	goto q
h:
	Fn14126(m, g, 23564128)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn14156(m, l)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
r:
	if f != d {
		u = i
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if s == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = s - 1
	W = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = base.B2i32(W != 0) | base.B2i32(s < 3)
i:
	v = 0
	goto f
}
func Fn16340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, w, b, c, d, x, y, z, A, B, C, i, k, l, D, E int32
	var F, G, H, I, f, J, n, o, p, q, r, s, K, t, L, N int32
	var u, j, O, P, Q, g, h, R, S, v int32
	var T, U int64
	e = 0
	w = m.G0
	b = w - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = Fn15889(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if d != 0 {
		goto e
	}
	v = e
f:
	m.G0 = b + 48
	return v
a:
	return 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if y == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if z == 0 {
		goto c
	}
	A = Fn16357(m, c, d, 0, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if C != 0 {
		goto h
	}
	i = 2
i:
	k = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if k != 0 {
		goto j
	}
	u = i
k:
	j = Fn15899(m, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	P = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, l1, u, j)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	g = j
	h = P
d:
	Fn15947(m, g)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn15890(m, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = h
	goto f
c:
	g = 0
	h = e
	goto d
g:
	g = 0
	h = e
	goto d
h:
	i = 3
	goto i
j:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	D = Fn16362(m, k, b+44, b+40, b+36, b+32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+44))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(b)+40))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	f = b + 12
	if f == 0 {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = J
	T = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = T
	U = *(*int64)(unsafe.Add(a, _consts[124]))
	*(*int64)(unsafe.Add(a, uint32(f))) = U
	n = 1
m:
	if n == 0 {
		goto b
	}
	o = b + 12
	if o == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = G
	p = 1
o:
	if p == 0 {
		goto b
	}
	q = b + 12
	if q == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = I
	r = 1
q:
	if r == 0 {
		goto b
	}
	s = b + 12
	K = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if s == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = K
	t = 1
s:
	if t == 0 {
		goto b
	}
	L = Fn16358(m, b+12, d, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto t
	}
b:
	g = 0
	h = e
	goto d
t:
	u = i | 128
	goto k
l:
	n = 0
	goto m
n:
	p = 0
	goto o
p:
	r = 0
	goto q
r:
	t = 0
	goto s
}
func Fn16357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, l, c, e, n, f, o, g, p, h, i, j, q, r, s, t int32
	var u, v, w, x, y, z, k, A, B, C, D, E, F, G, H, d int32
	var I, J, K int32
	b = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	e = Fn16444(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e != 0 {
		goto d
	}
e:
	f = Fn16444(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if f != 0 {
		goto f
	}
g:
	g = Fn16444(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if g != 0 {
		goto h
	}
i:
	if l0 == 0 {
		d = b
		goto b
	}
	if e == 0 {
		d = b
		goto b
	}
	if f == 0 {
		d = b
		goto b
	}
	if g == 0 {
		d = b
		goto b
	}
	h = c + 8
	i = c + 4
	j = c + 12
	if h != 0 {
		goto j
	}
k:
	if i != 0 {
		goto l
	}
m:
	if j != 0 {
		goto n
	}
o:
	Fn16393(m, l0, e, f, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = Fn15903(m, l1, l2, 8690105, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		d = b
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = Fn15903(m, l1, l2, 8875596, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		d = b
		goto b
	}
	if l3 == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k == 0 {
		goto c
	}
	A = Fn15903(m, l1, l2, 8961760, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		d = b
		goto b
	}
	C = Fn15904(m, l1, l2, 25508416, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		d = b
		goto b
	}
	E = Fn15904(m, l1, l2, 25508464, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		d = b
		goto b
	}
	G = Fn15904(m, l1, l2, 25508512, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		d = b
		goto b
	}
c:
	d = 1
b:
	Fn16448(m, e)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn16448(m, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn16448(m, g)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		m.G0 = c + 16
		return d
	}
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 10360
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 10360
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 10360
	goto i
j:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	goto k
l:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	goto m
n:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	goto o
}
func Fn16517(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, u, v, w, l, x, b, y, z, A, B, n, o, i, c, e int32
	var C, D, E, d, p, F, G, H, j, q, I, J, K, f, r, L int32
	var s, N, O, k, P, g, Q, R, S, t, T int32
	_ = z
	h = Fn14281(m, l1, 8622652)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	b = Fn16124(m, h, 9355702, l2, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn14230(m, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
	Fn14959(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn14960(m, 8985100, 256, 8420311)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	t = 0
	Fn14961(m, 11, 524297, t, t)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		return 0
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
	Fn14960(m, 8985100, 250, 8420311)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 11, 524320, l, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return 0
e:
	if b == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	n = B
g:
	if 0 < n {
		goto h
	}
i:
	Fn14959(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn14960(m, 8985100, 277, 8420311)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 11, 136, k, k)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	g = k
b:
	Fn16460(m, b, 10427)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return g
f:
	n = -1
	goto g
h:
	o = 0
	i = o
	c = o
j:
	e = 0
	if b == e {
		d = e
		goto c
	}
	if c < 0 {
		d = e
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if C <= c {
		d = e
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D+c<<2)))
	d = E
c:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if p != 0 {
		goto k
	}
	j = i
l:
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if q != 0 {
		goto m
	}
	f = j
n:
	r = c + 1
	if b == 0 {
		goto o
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	s = L
p:
	if r < s {
		i = f
		c = r
		goto j
	}
	if f != 0 {
		g = f
		goto b
	}
	goto i
k:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = Fn16863(m, F, p)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		j = i + 1
		goto l
	}
	g = 0
	goto b
m:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = Fn16865(m, I, q)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		f = j + 1
		goto n
	}
	g = 0
	goto b
o:
	s = -1
	goto p
}
func Fn16581(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, b, r, h, f, s, t, u, d, i, v, j, w, x, y, z int32
	var A, B, C, D, k, e, E, F, g, G, H, I, c, l, J, n int32
	var K, L, N, O, P, Q, R, o, S, p int32
	_, _, _, _, _ = y, B, E, N, Q
	q = m.G0
	b = q - 32
	m.G0 = b
	if l1 == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = r
f:
	if h <= 0 {
		goto c
	}
	f = 0
	if l1 == f {
		d = f
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s <= f {
		d = f
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t+0)))
	d = u
d:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i != 0 {
		goto g
	}
h:
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if j != 0 {
		goto i
	}
j:
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if x != 0 {
		goto k
	}
l:
	if l1 == 0 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = D
n:
	if k < 2 {
		goto c
	}
	e = 1
o:
	E = Fn14245(m, l2, 9355080)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = 0
	if l1 == g {
		c = g
		goto b
	}
	if e < 0 {
		c = g
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	if G <= e {
		c = g
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H+e<<2)))
	c = I
b:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l != 0 {
		goto p
	}
q:
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if n != 0 {
		goto r
	}
s:
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if L != 0 {
		goto t
	}
u:
	o = e + 1
	if l1 == 0 {
		goto v
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = S
w:
	if o < p {
		e = o
		goto o
	}
c:
	m.G0 = b + 32
	return 1
e:
	h = -1
	goto f
g:
	Fn16582(m, l2, i, l3)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		goto h
	}
a:
	return 0
i:
	Fn16583(m, l2, 8523729, j, l3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	y = Fn14268(m, l2, 9337108, b+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	B = Fn16809(m, l2, A, l3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto l
m:
	k = -1
	goto n
p:
	Fn16582(m, l2, l, l3)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto q
r:
	Fn16583(m, l2, 8523729, n, l3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	N = Fn14268(m, l2, 9337108, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = Fn16809(m, l2, P, l3)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto u
v:
	p = -1
	goto w
}
func Fn16710(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, e, b, p, q, i, d, f, r, s, t, c, j, u, v, w int32
	var x, y, z, k, A, l, B, C, D, E, n, F, G, H, h, I int32
	var J, K, L, N, O, g int32
	o = m.G0
	e = o - 16
	m.G0 = e
	b = Fn14131(m, 23559024)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
	Fn14959(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn14960(m, 8977074, 64, 9037719)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 34, 524301, h, h)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	g = h
c:
	m.G0 = e + 16
	return g
b:
	Fn14126(m, b, 23559024)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = 0
	goto c
f:
	Fn14959(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn14960(m, 8977074, 76, 9037719)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	Fn14961(m, 34, 106, 8580213, e)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		goto b
	}
a:
	return 0
e:
	if l2 == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = q
h:
	if 0 < i {
		goto i
	}
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if B != 0 {
		g = b
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if C != 0 {
		g = b
		goto c
	}
	Fn14959(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn14960(m, 8977074, 83, 9037719)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 34, 151, n, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
g:
	i = -1
	goto h
i:
	d = 0
k:
	f = 0
	if l2 == f {
		c = f
		goto d
	}
	if d < 0 {
		c = f
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if r <= d {
		c = f
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s+d<<2)))
	c = t
d:
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = Fn27948(m, j, 8412404)
	a = m.M
	if u == 0 {
		goto l
	}
	x = Fn27948(m, j, 8758584)
	a = m.M
	if x != 0 {
		goto f
	}
	y = Fn16795(m, c, b+4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto b
	}
m:
	k = d + 1
	if l2 == 0 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = A
o:
	if k < l {
		d = k
		goto k
	}
	goto j
l:
	v = Fn16795(m, c, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto m
	}
	goto b
n:
	l = -1
	goto o
}
func Fn16807(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, k, l, n, o, p, q, c, d, e, f, h, r, s, i int32
	var g, t, u, v, w, x int32
	_, _ = p, u
	j = m.G0
	b = j - 96
	m.G0 = b
	switch l1 - 4 {
	case 0:
		goto c
	default:
	case 12:
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	u = Fn14270(m, b+48, 40, 9139889, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	w = Fn15852(m, b+48, 8980752, 1111)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.G0 = b + 96
	return w
d:
	c = l0
	d = 8
	e = b + 48
	f = 40
e:
	h = 1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c+h))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r | s<<8
	if uint32(h) < uint32(d) {
		goto f
	}
	i = 9014861
g:
	g = Fn14270(m, e, f, i, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if uint32(d) < 2 {
		goto b
	}
	if 0 <= g {
		c = c + 2
		d = d - 1
		e = g + e
		f = f - g
		goto e
	}
	goto b
c:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	p = Fn14270(m, b+48, 40, 8952310, b+16)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		goto b
	}
a:
	return 0
f:
	i = 9157952
	goto g
}
func Fn16914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, R, w, d, i, p, S, T, U, c, V, x, W, y, j, X int32
	var u, k, q, Y, Z, aa, r, ab, ac, z, ad, ae, af, ag, ah, A int32
	var B, ai, e, C, D, aj, b, E, ak, al, F, am, an, v, ao, f int32
	var G, ap, aq, H, s, l, I, J, K, t, n, L, ar, N, O int32
	var as, g, at, h, au, av, P, Q, aw int64
	_, _ = as, at
	o = 0
	if l2 == o {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	w = R
l:
	if 0 < w {
		goto m
	}
	O = o
n:
	return O
k:
	w = -1
	goto l
m:
	d = o
	i = o
o:
	p = 0
	if l2 == p {
		c = p
		goto b
	}
	if i < 0 {
		c = p
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	if S <= i {
		c = p
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T+i<<2)))
	c = U
b:
	if l1 == 0 {
		goto c
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+132)))
	if V&32 != 0 {
		goto p
	}
q:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if j == 0 {
		goto r
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	u = X
s:
	if u <= 0 {
		goto c
	}
	k = 0
t:
	q = 0
	if j == q {
		r = q
		goto d
	}
	if k < 0 {
		r = q
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if Y <= k {
		r = q
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+k<<2)))
	r = aa
d:
	ab = Fn16828(m, r, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto e
	}
	if ab == 0 {
		n = d
		goto f
	}
	z = k + 1
	if u != z {
		k = z
		goto t
	}
c:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, l0, l3, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto e
	}
	if ae == 0 {
		n = d
		goto f
	}
	ag = Fn16913(m, l0, c, -1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto e
	}
	if ag != 0 {
		goto u
	}
	if d != 0 {
		goto v
	}
w:
	n = c
f:
	L = i + 1
	if l2 == 0 {
		goto x
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = ar
y:
	if L < N {
		d = n
		i = L
		goto o
	}
	O = n
	goto n
p:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if x == 0 {
		goto z
	}
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	y = W
A:
	if y == 1 {
		goto c
	}
	goto q
z:
	y = -1
	goto A
r:
	u = -1
	goto s
e:
	return 0
u:
	return c
v:
	A = *(*int32)(unsafe.Add(a, uint32(c)+36))
	B = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ai = m.G0
	e = ai - 16
	m.G0 = e
	C = e + 12
	D = e + 8
	aj = m.G0
	b = aj - 112
	m.G0 = b
	if B == 0 {
		goto B
	}
	al = Fn14522(m, b+56, B)
	a = m.M
	if al != 0 {
		goto i
	}
	l = 0
a:
	m.G0 = b + 112
	if l == 0 {
		goto C
	}
	I = 1
	J = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 0 < J {
		t = I
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 0 < K {
		t = I
		goto g
	}
	t = (J | K) >> 31
g:
	m.G0 = e + 16
	if t <= 0 {
		n = d
		goto f
	}
	goto w
i:
	if A == 0 {
		goto D
	}
	an = Fn14522(m, b+8, A)
	a = m.M
	if an != 0 {
		goto j
	}
	l = 0
	goto a
B:
	E = b + 8
	as = Fn27709(m, E)
	a = m.M
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	ak = Fn14515(m, E, b+56)
	a = m.M
	if ak != 0 {
		goto i
	}
	l = 0
	goto a
j:
	v = 0
	ao = m.G0
	f = ao - 16
	m.G0 = f
	G = 8
	ap = Fn14513(m, b+G, f+G)
	a = m.M
	if ap == v {
		s = v
		goto h
	}
	aq = Fn14513(m, b+56, f)
	a = m.M
	if aq == 0 {
		s = v
		goto h
	}
	au = *(*int64)(unsafe.Add(a, uint32(f)+8))
	av = *(*int64)(unsafe.Add(a, uint32(f)))
	P = au - av
	Q = base.I64_div_s(P, int64(86400))
	if D != 0 {
		goto E
	}
F:
	H = 1
	if C == 0 {
		s = H
		goto h
	}
	*(*uint32)(unsafe.Add(a, uint32(C))) = uint32(Q)
	s = H
h:
	m.G0 = f + 16
	l = s
	goto a
D:
	F = b + 104
	at = Fn27709(m, F)
	a = m.M
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	am = Fn14515(m, F, b+8)
	a = m.M
	if am != 0 {
		goto j
	}
	l = 0
	goto a
E:
	aw = P - Q*86400
	*(*uint32)(unsafe.Add(a, uint32(D))) = uint32(aw)
	goto F
C:
	t = -2
	goto g
x:
	N = -1
	goto y
}
func Fn18490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, j, s, t, u, k, v, l, w, x, f, y, n, g, o, z int32
	var A, B, C, h, D, E, p, F, b, G, H, I, J, K, L, N int32
	var c, q, O, P, r, Q, i, R, S, d int32
	e = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j != 0 {
		goto f
	}
g:
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14960(m, 8982832, 446, 8777777)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 57, 128, k, k)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return 0
h:
	l = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if l != 0 {
		goto i
	}
	f = 0
j:
	if l1 == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if n == 0 {
		d = e
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if g == 0 {
		d = e
		goto b
	}
	o = 0
	z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if z != 1 {
		h = o
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B != 1 {
		h = o
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = base.B2i32(C == 0)
d:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+32))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p == -1 {
		goto c
	}
	if p == int32(uint32(E)>>12)&1 {
		goto c
	}
	if h != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = Fn14758(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if b == 0 {
		d = e
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if H == 1 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K & -4097
	L = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L + 1
	c = b
e:
	if uint32(l3) < uint32(f) {
		goto m
	}
	q = f
n:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	P = *(*int32)(unsafe.Add(a, uint32(O)+12))
	r = Fn14784(m, l1, q, P, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if 0 < r {
		goto o
	}
	i = e
p:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == R {
		d = i
		goto b
	}
	Fn14757(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	d = i
b:
	return d
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if s != 0 {
		goto h
	}
	goto g
a:
	return 0
i:
	w = Fn14801(m, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = int32(uint32(w+7) >> 3)
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	return 1
c:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = N
	goto e
l:
	I = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I | 4096
	J = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J + 1
	c = b
	goto e
m:
	q = l3
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(l2))) = r
	i = 1
	goto p
}
func Fn18715(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, t, c, d, k, f, h, l, i, u, g, n, o, p, v, q int32
	var r, s, w, x, y, z, A, j, B, C, D, E, F, b int32
	e = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	if l0 == e {
		goto d
	}
	d = 1
	if l1 == 0 {
		b = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k == 0 {
		b = d
		goto a
	}
	f = l1
	h = k
	l = e
	i = e
e:
	u = Fn27948(m, 8819176, h)
	a = m.M
	if u != 0 {
		goto f
	}
	if i != 0 {
		goto g
	}
	g = f
	n = f
h:
	o = f + 20
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p != 0 {
		f = o
		h = p
		l = g
		i = n
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if v != 4096 {
		b = d
		goto a
	}
	if g == 0 {
		b = d
		goto a
	}
	q = l0 + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = q
	r = 32
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	s = l0 + 36
	w = Fn15926(m, g, s, r, c+12)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if y != 32 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 1
	b = d
a:
	m.G0 = c + 16
	return b
d:
	b = e
	goto a
g:
	Fn14959(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	Fn14960(m, 8965328, 38, 8611271)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	Fn14961(m, 57, 252, 8908320, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	b = 0
	goto a
f:
	g = l
	n = i
	goto h
c:
	Fn14959(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	Fn14960(m, 8980079, 160, 8529455)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	j = 0
	Fn14961(m, 57, 154, j, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	Fn15844(m, q, 32)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		*(*int32)(unsafe.Add(a, uint32(s))) = 0
		b = j
		goto a
	}
b:
	return 0
}
func Fn18814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, I, d, k, e, J, K, b, L, N, v, O, w, P, x, y int32
	var Q, R, h, S, T, z, l, n, U, V, W, X, f, Y, Z, aa int32
	var ab, ac, A, ad, B, o, ae, i, C, j, p, q, D, E, af, ag int32
	var r, s, t, F, ah, ai, u, aj, ak, G, H, al, g int32
	c = 0
	I = m.G0
	d = I - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	if l1&4 == c {
		g = c
		goto b
	}
	if l0 == 0 {
		g = c
		goto b
	}
	k = l1 & 3
	if k == 1 {
		g = c
		goto b
	}
	e = Fn15889(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if e == 0 {
		g = c
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	b = Fn14312(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if b == 0 {
		f = c
		goto c
	}
	Fn14317(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	v = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = Fn14748(m, O, e, v, b, d+8)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	x = 0
	y = base.B2i32(k == v) & base.B2i32(w != x)
	if k == x {
		h = y
		goto d
	}
	if w == 0 {
		h = y
		goto d
	}
	Q = Fn18815(m, l0, e, 0, l1&1, d+12)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	h = Q
d:
	if l1&128 != 0 {
		goto h
	}
	z = h
i:
	l = 0
	if z == l {
		f = l
		goto c
	}
	n = Fn15899(m, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if n == 0 {
		f = l
		goto c
	}
	V = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, n, l3)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn15948(m, n)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	f = V
c:
	Fn15890(m, e)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn15841(m, Z, 8975940, 546)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Fn15841(m, ab, 8975940, 547)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if b != 0 {
		goto j
	}
e:
	Fn14316(m, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	g = f
b:
	m.G0 = d + 16
	return g
a:
	return 0
h:
	if h == 0 {
		goto k
	}
	S = Fn18816(m, l0, e, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	z = base.B2i32(S != 0)
	goto i
k:
	f = 0
	goto c
j:
	A = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if A != 0 {
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+24))
	B = ad - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	o = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i = *(*int32)(unsafe.Add(a, uint32(ae+B<<2)))
	if uint32(o) <= uint32(i) {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = o - i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C - j
	p = 1
	q = (C - p) & 15
	if j&p == 0 {
		r = j
		s = q
		goto g
	}
	D = 1
	E = j - D
	if q != 0 {
		r = E
		s = q - D
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	r = E
	s = 15
g:
	if o == i+p {
		goto f
	}
	t = s
	F = r
m:
	if t == 0 {
		goto n
	}
	u = t - 1
o:
	if u != 0 {
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	G = 15
q:
	H = F - 2
	if H != 0 {
		t = G
		F = H
		goto m
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	goto e
l:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A - 1
	goto e
n:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	u = 15
	goto o
p:
	G = u - 1
	goto q
}
func Fn18960(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, c, d, h, i, e, j, k, l, n, o, p, q, f, r int32
	var s, t, u, v, w, x, y, z, A, B, C int32
	b = Fn15855(m, l0, 28, 8975754, 744)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
e:
	return 0
a:
	return 0
d:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
		goto b
	}
	d = Fn15852(m, c, 8975754, 750)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	if d != 0 {
		goto b
	}
	Fn15841(m, b, 8975754, 751)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return 0
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
		goto f
	}
	switch l1 & 3 {
	case 0:
		goto g
	default:
	case 3:
		goto h
	}
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14960(m, 8975754, 776, 8624808)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn14961(m, 57, 250, 8900778, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15841(m, w, 8975754, 80)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn15598(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn15598(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15841(m, b, 8975754, 83)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto e
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j == 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15841(m, k, 8975754, 760)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn15841(m, b, 8975754, 761)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
i:
	return b
h:
	o = Fn15622(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = Fn15622(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if s == 0 {
		goto c
	}
	return b
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	return b
}
func Fn18962(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, v, h, k, n, e, b, c, d, w, x, o, p, y, l, q int32
	var z, r, f, g, s, t, u, A, B, C, i int32
	j = 0
	v = m.G0
	h = v - 16
	m.G0 = h
	*(*int64)(unsafe.Add(a, uint32(l1))) = 0
	k = 1
	if l0 == j {
		i = k
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 0 {
		i = k
		goto b
	}
	e = l0
	b = n
	c = j
	d = j
f:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if w != 112 {
		f = c
		g = d
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch x - 114 {
	case 0:
		goto g
	default:
		f = c
		g = d
	case 3:
		goto h
	}
a:
	s = e + 20
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t != 0 {
		e = s
		b = t
		c = f
		d = g
		goto f
	}
	i = k
b:
	m.G0 = h + 16
	return i
i:
	Fn14959(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	Fn14960(m, 8964350, u, 8610528)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	Fn14961(m, 57, 252, 8908320, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	i = 0
	goto b
d:
	goto i
h:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if q != 98 {
		goto j
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	r = z
k:
	if r != 0 {
		f = c
		g = d
		goto a
	}
	if d != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = e
	f = c
	g = e
	goto a
g:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if o != 105 {
		goto m
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if p != 118 {
		goto n
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	l = y
e:
	if l != 0 {
		f = c
		g = d
		goto a
	}
	if c != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	f = e
	g = d
	goto a
m:
	l = 105 - o
	goto e
n:
	l = 118 - p
	goto e
o:
	u = 48
	goto d
j:
	r = 98 - q
	goto k
l:
	u = 59
	goto d
c:
	return 0
}
func Fn19004(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, i, c, j, k, d, l, n, f, o, g, h, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, e int32
	if l0 == 0 {
		goto b
	}
	b = Fn15839(m, 168, 8972980, 148)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	base.MemoryCopy(m, b, l0, int32(168))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if c != 0 {
		goto d
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if d != 0 {
		goto f
	}
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if f != 0 {
		goto h
	}
i:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if g != 0 {
		goto j
	}
k:
	if l1&3 == 0 {
		e = b
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if q != 0 {
		goto l
	}
m:
	if l1&1 == 0 {
		e = b
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = t
	e = b
c:
	return e
b:
	e = 0
	goto c
a:
	return 0
d:
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if j == 0 {
		goto n
	}
o:
	goto e
n:
	k = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = k + 1
	goto o
f:
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if l == 0 {
		goto p
	}
q:
	goto g
p:
	n = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = n + 1
	goto q
h:
	o = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = o + 1
	goto i
r:
	Fn15841(m, 0, 8972980, 25)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn15012(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn15012(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn15498(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = 0
	Fn15844(m, b, 64)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15841(m, b, 8972980, 130)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
j:
	h = Fn15852(m, g, 8972980, 156)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = h
	if h == 0 {
		goto r
	}
	goto k
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+144))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + s<<1
	goto m
}
func Fn19066(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, l, b, A, c, B, h, d, C, n, i, o, D, e, E, F int32
	var G, H, p, f, q, r, s, t, I, g, u, v, j, w, J, K int32
	var x, L, y, N, O, P, k, Q int32
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = 67
	b = Fn15839(m, 16, 8974150, 65)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if b == 0 {
		k = l
		goto b
	}
	c = Fn19061(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	if c == 0 {
		k = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	h = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(d)+132))
	if C == -1 {
		g = h
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	i = 0
	if n == i {
		e = i
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o == 0 {
		e = i
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e = D
d:
	if e == 0 {
		g = h
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	G = Fn15077(m, E, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		g = h
		goto c
	}
	p = 0
	f = base.B2i32(e == p)
	if f == p {
		goto f
	}
g:
	if f == 0 {
		goto h
	}
i:
	if f == 0 {
		goto j
	}
k:
	if f == 0 {
		goto l
	}
m:
	I = *(*int32)(unsafe.Add(a, uint32(d)+132))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = I
	g = 1
c:
	if g == 0 {
		goto e
	}
	u = 8
	v = b + u
	j = l0 + u
	w = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if w != 0 {
		goto n
	}
	x = 0
o:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = x
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(v))) = L
	y = 1
p:
	if y == 0 {
		goto e
	}
	return b
b:
	Fn15841(m, b, 8974150, k)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		return 0
	}
a:
	return 0
f:
	q = 4
	base.MemoryCopy(m, c+q, d+q, e)
	goto g
h:
	r = 36
	base.MemoryCopy(m, c+r, d+r, e)
	goto i
j:
	s = 68
	base.MemoryCopy(m, c+s, d+s, e)
	goto k
l:
	t = 100
	base.MemoryCopy(m, c+t, d+t, e)
	goto m
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn19062(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn17068(m, b+8)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	k = 84
	goto b
n:
	J = Fn15062(m, w)
	a = m.M
	if J != 0 {
		K = *(*int32)(unsafe.Add(a, uint32(j)+4))
		x = K
		goto o
	}
	y = 0
	goto p
}
func Fn19457(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, r, e, f, h, s, i, c, t, u, v, j, d, w, x, y int32
	var k, z, g, A, B, C, D, l, n, E, o, F, p, G, H int32
	var q int64
	b = Fn15839(m, 168, 8983269, 1371)
	a = m.M
	r = m.ExcPending
	if r != 0 {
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
	base.MemoryCopy(m, b, l0, int32(164))
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f != 0 {
		goto e
	}
	i = 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c != 0 {
		goto g
	}
	j = 0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if d != 0 {
		goto i
	}
	k = 0
j:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if z != 0 {
		goto k
	}
l:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l != 0 {
		goto m
	}
n:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if o == 0 {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	p = Fn15855(m, o, F, 8983269, 1410)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = p
	if p != 0 {
		return b
	}
b:
	Fn19456(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto d
e:
	h = *(*int32)(unsafe.Add(a, uint32(f)+84))
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = h + 1
	if base.B2i32(0 < h) == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = s
	goto f
g:
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if t == 0 {
		goto p
	}
q:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = v
	goto h
p:
	u = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = u + 1
	goto q
i:
	w = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if w == 0 {
		goto r
	}
s:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	k = y
	goto j
r:
	x = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = x + 1
	goto s
k:
	g = Fn15015(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = Fn15030(m, g, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto b
	}
	goto l
m:
	n = Fn15852(m, l, 8983269, 1404)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	if n == 0 {
		goto b
	}
	goto n
o:
	return b
}
func Fn19460(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, b, s, t, h, d, u, v, w, x, f, y, z, A, i, j int32
	var c, k, l, n, e, o, p, q, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, g int32
	r = m.G0
	b = r - 48
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l2 != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = t
e:
	d = Fn15034(m, s, l1, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	f = Fn19435(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if 0 < f {
		goto g
	}
	Fn14959(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn14960(m, 8983269, 494, 8885120)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Fn14961(m, 57, 174, 8559855, b+16)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	Fn15012(m, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	g = 0
c:
	m.G0 = b + 48
	return g
d:
	h = l2
	goto e
a:
	return 0
f:
	Fn14959(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn14960(m, 8983269, 486, 8885120)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	Fn14961(m, 57, 122, 8931784, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = 0
	goto c
h:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Fn15012(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = d
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	O = N | 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(O)
	g = 1
	goto c
g:
	z = Fn19462(m, l0, 0, l1, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto b
	}
	i = l0 + 96
	j = 49
	c = 0
i:
	k = i + c
	l = l1 + c
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if n == 0 {
		goto j
	}
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(n)
	e = c + 1
	if j != e {
		c = e
		goto i
	}
	o = i + e
	p = l1 + e
	q = j
k:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(B)
	C = Fn27955(m, p)
	a = m.M
	if uint32(C+q) < 50 {
		goto h
	}
	Fn14959(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn14960(m, 8983269, 501, 8885120)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	Fn14961(m, 57, 122, 8735992, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
j:
	o = k
	p = l
	q = c
	goto k
}
func Fn19592(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, s, g, t, k, l, i, h, j, n, u, o, d, p, q, f int32
	var v, c, w, x, y, r, z, A, B, C, D, E, F, G, b int32
	e = 0
	s = m.G0
	g = s - 16
	m.G0 = g
	if l0 == e {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = t
d:
	if l2 == 0 {
		b = e
		goto a
	}
	if l1&2 == 0 {
		b = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l == 0 {
		b = e
		goto a
	}
	i = l
	h = l2
	j = e
	n = e
e:
	u = Fn27948(m, 8539679, i)
	a = m.M
	if u != 0 {
		goto f
	}
	if j != 0 {
		goto g
	}
	o = h
	d = h
h:
	p = h + 20
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q != 0 {
		i = q
		h = p
		j = o
		n = d
		goto e
	}
	f = 0
	if d == f {
		b = f
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if v != 5 {
		b = f
		goto a
	}
	c = Fn15839(m, 16, 8986478, 55)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if c == 0 {
		b = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = Fn15855(m, x, y, 8986478, 64)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	if r != 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn15843(m, 0, B, 8986478, 31)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	Fn15841(m, c, 8986478, 32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	b = f
a:
	m.G0 = g + 16
	return b
c:
	k = 0
	goto d
g:
	Fn14959(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	Fn14960(m, 8967088, 37, 8610557)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	Fn14961(m, 57, 252, 8908320, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	b = 0
	goto a
f:
	o = j
	d = n
	goto h
b:
	return 0
i:
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	b = c
	goto a
}
func Fn19887(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, n, b, c, g, j, h, d, o, p, q, r, s, t, u, k int32
	var i, v, l, w, x, y, z, A, B, e int32
	var C int64
	f = 0
	n = m.G0
	b = n - 176
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(f)
	g = f
	h = 25702240
	c = g
	j = h
d:
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	if d == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[125]))
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, d, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if r&61440 != 16384 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[126]))
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, d, 3)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto e
	}
c:
	if c == 24 {
		goto f
	}
	g = c + 4
	h = c + 25510848
	c = g
	j = h
	goto d
b:
	m.G0 = b + 176
	return e
e:
	k = l0 + l1 - 2
	i = 0
g:
	Fn19883(m, 8, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	C = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	w = Fn19882(m, l0, l1, 8988946, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if y != 0 {
		goto h
	}
	if 10 < uint32(i) {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, _consts[126]))
	A = m.T0[z].(func(*base.Module, int32, int32) int32)(m, w, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		i = i + 1
		goto g
	}
	e = f
	goto b
a:
	return 0
f:
	e = 6410
	goto b
h:
	e = 1
	goto b
i:
	e = 1
	goto b
}
func Fn19910(m *base.Module, l0 int32) {
	a := m.M
	var n, f, g, o int64
	var b, h, p, q, r, s, t, c, i, j, d, u, k, e, l, v int32
	var w int32
	n = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	f = 1
	g = n - f
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = g
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o - f
	if g != 0 {
		goto a
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+28)))
	if h&1 != 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l0 == i {
		goto f
	}
	j = i
g:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if d == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = c
	if c != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	l = d
i:
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = l0
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	if h&8 != 0 {
		goto a
	}
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
a:
	return
e:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if p == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, _consts[127]))
	m.T0[s].(func(*base.Module, int32, int32, int32))(m, q, r, 0)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return
	}
	return
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	j = c
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if v == 0 {
		goto c
	}
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+41)) = uint8(w)
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = k
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = e
	if e == k {
		goto d
	}
	l = e
	goto i
h:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	if c != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	u = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+41)) = uint8(u)
	goto d
}
func Fn19935(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, r, f, b, s, t, u, v, h, i, w, x, y, j, z, k int32
	var A, B, d, C, D, E, F, l, G, n, H, o, p, e, I, q int32
	var c int32
	g = 0
	r = m.G0
	f = r - 16
	m.G0 = f
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if t != 0 {
		c = g
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+219)))
	if u != 0 {
		c = g
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	h = 0
	i = Fn20058(m, v, h, b, f+12, h, 542)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if i != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = j
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	k = 0
	A = Fn19939(m, j, z, k, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A != 7 {
		c = g
		goto a
	}
	d = 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if C != 0 {
		c = d
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if D != 0 {
		c = d
		goto a
	}
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+87)) = uint8(E)
	F = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if 0 < F {
		goto d
	}
e:
	l = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+308)) = uint16(l)
	G = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = G + 1
	n = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if n == l {
		c = d
		goto a
	}
	Fn19917(m, n, 8397341, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 7
	p = *(*int32)(unsafe.Add(a, uint32(o)+168))
	if p == 0 {
		c = d
		goto a
	}
	e = p
f:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 7
	I = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = I + 1
	q = *(*int32)(unsafe.Add(a, uint32(e)+168))
	if q != 0 {
		e = q
		goto f
	}
	c = d
a:
	m.G0 = f + 16
	return c
b:
	return 0
c:
	Fn19917(m, l0, 8547987, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	c = 1
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 1
	goto e
}
func Fn19940(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, h, p, e, q, i, b, j, k, r, s, t, l, u, d, v int32
	var w, x, y, f, g int32
	var n, z, o int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	h = 7
	p = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	e = Fn19865(m, p, base.I64_extend_i32_u(l1*48))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if e == 0 {
		g = h
		goto b
	}
	i = (l1 - c) * 48
	if i != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = e
	if c < l1 {
		goto e
	}
f:
	g = 0
b:
	return g
a:
	return 0
c:
	base.MemoryFill(m, e+c*48, int32(0), i)
	goto d
e:
	b = e + c*48
	j = c
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = k
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s != 0 {
		goto h
	}
i:
	z = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+156)))
	o = z
j:
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	t = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b+24))) = t
	l = Fn20119(m, k)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+28))) = 1
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l
	if l == 0 {
		g = h
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	if d != 0 {
		goto k
	}
l:
	f = j + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = f
	if l1 != f {
		b = b + 48
		j = f
		goto g
	}
	goto f
h:
	n = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	if 0 < n {
		o = n
		goto j
	}
	goto i
k:
	v = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(b+32))) = v
	w = *(*int32)(unsafe.Add(a, uint32(d)+76))
	*(*int32)(unsafe.Add(a, uint32(b+36))) = w
	x = *(*int32)(unsafe.Add(a, uint32(d)+80))
	*(*int32)(unsafe.Add(a, uint32(b+40))) = x
	y = *(*int32)(unsafe.Add(a, uint32(d)+112))
	*(*int32)(unsafe.Add(a, uint32(b+44))) = y
	goto l
}
func Fn20182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	a := m.M
	var q, z, A, r, B, s, C, t int64
	var u, j, D, c, v, w, k, d, x, l, e, n, f, g, o, h int32
	var p, i, b, y int32
	q = l3 + base.I64_extend_i32_s(l2)
	z = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if q <= z {
		goto c
	}
	y = 522
d:
	return y
c:
	if l3 != 0 {
		goto e
	}
f:
	u = l0 + 12
	r = 0
g:
	j = *(*int32)(unsafe.Add(a, uint32(u)))
	if j == 0 {
		goto h
	}
	B = int64(*(*int32)(unsafe.Add(a, uint32(l0)+4)))
	s = r + B
	if s <= l3 {
		u = j
		r = s
		goto g
	}
	c = j
b:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = base.I64_rem_s(l3, base.I64_extend_i32_s(v))
	w = base.I32_wrap_i64(C)
	k = v - w
	if l2 < k {
		goto i
	}
	d = k
j:
	if d != 0 {
		goto k
	}
l:
	x = 0
	l = l2 - k
	if l < x {
		b = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if l == 0 {
		b = e
		goto a
	}
	if e == 0 {
		b = e
		goto a
	}
	n = l1 + d
	f = l
	g = e
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f < o {
		goto n
	}
	h = o
o:
	if h != 0 {
		goto p
	}
q:
	p = f - o
	if p < 0 {
		b = g
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		b = i
		goto a
	}
	if i != 0 {
		n = n + h
		f = p
		g = i
		goto m
	}
	b = i
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if b != 0 {
		goto r
	}
	t = 0
s:
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = t
	y = x
	goto d
t:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	c = D
	goto b
e:
	A = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	if A == l3 {
		goto t
	}
	goto f
h:
	c = 0
	goto b
i:
	d = l2
	goto j
k:
	base.MemoryCopy(m, l1, c+w+4, d)
	goto l
n:
	h = f
	goto o
p:
	base.MemoryCopy(m, n, g+4, h)
	goto q
r:
	t = q
	goto s
}
func Fn20186(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, w, c, b, h, x, i, y, j, k, l, z, n, o, f, p int32
	var A, B, C, D, q, E, F, G, H, r, I, s, d, J, t, e int32
	var u, v, K, L int64
	g = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	h = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if h == g {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	i = Fn20187(m, h, x, c+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if i != 0 {
		e = i
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+232))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(b)+168))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(k)+66)))
	f = (o<<16 | o) & 130560
	if n < f {
		goto d
	}
	p = f
e:
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	C = m.T0[B].(func(*base.Module, int32, int32, int32, int64) int32)(m, l, z, p, base.I64_extend_i32_u(f|24)*base.I64_extend_i32_u(j-1)+56)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = C
f:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if J != 1 {
		e = d
		goto b
	}
	if d != 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int64)(unsafe.Add(a, uint32(t)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = K
	L = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = L
	e = 0
b:
	m.G0 = c + 16
	return e
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int64)(unsafe.Add(a, uint32(b)+168))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+8))
	r = m.T0[H].(func(*base.Module, int32, int32, int32, int64) int32)(m, q, E, base.I32_wrap_i64(u), u*base.I64_extend_i32_u(F-1))
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if r != 522 {
		goto h
	}
	s = 0
i:
	d = s
	goto f
a:
	return 0
d:
	p = n
	goto e
h:
	s = r
	goto i
g:
	v = -1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	e = d
	goto b
}
func Fn20215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, c, h, o, i, p, e, b, q, r, s, j, d, t, u, f int32
	var v, w, x, k, y, l, g int32
	n = m.G0
	c = n - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(h)+220))
	i = m.T0[o].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, l1, c+12, l3)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if i == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	g = i
b:
	m.G0 = c + 16
	return g
a:
	return 0
c:
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = *(*int32)(unsafe.Add(a, uint32(e)+8))
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if q == l1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	if l1 == 1 {
		goto e
	}
	j = 0
f:
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(j)
	d = e
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	t = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if 2 <= t {
		goto h
	}
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(l)
	g = l
	goto b
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d = r
	goto g
e:
	j = 100
	goto f
h:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if u&32 != 0 {
		goto i
	}
	Fn19910(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 75689
	*(*int32)(unsafe.Add(a, uint32(c))) = 8645452
	k = 11
	Fn19851(m, k, 9005116, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = k
	goto b
i:
	f = *(*int32)(unsafe.Add(a, uint32(d)+20))
	v = *(*int32)(unsafe.Add(a, uint32(f)+144))
	*(*int32)(unsafe.Add(a, uint32(f)+144)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = v
	w = *(*int32)(unsafe.Add(a, uint32(f)+128))
	*(*int32)(unsafe.Add(a, uint32(f)+128)) = w - 1
	goto j
}
func Fn20217(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, b, g, h, r, c, s, i, d, t, u, v, j, w, x, k int32
	var y, z, e, l, A, n, B, C, D, f, o, E, F, p int32
	q = m.G0
	b = q - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if r != 0 {
		goto c
	}
	c = Fn20219(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if c != 0 {
		p = c
		goto d
	}
e:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	if i != 0 {
		goto f
	}
g:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if B == 0 {
		goto h
	}
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = F
d:
	m.G0 = b + 16
	return p
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto e
a:
	return 0
f:
	d = 0
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	j = v + d
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	k = t + u&(w<<8|x)
	Fn20220(m, l0, l0, k, b+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if z == 0 {
		goto j
	}
k:
	n = d + 2
	if i<<1 != n {
		d = n
		goto i
	}
	goto g
j:
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	l = 8
	Fn20218(m, h, int32(uint32((e^base.I32_rotr(e, int32(16)))&-16711936)>>(uint(l)%32))^base.I32_rotr(e, l), 5, g, b+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto k
h:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	f = *(*int32)(unsafe.Add(a, uint32(C+D)+8))
	o = 8
	Fn20218(m, h, int32(uint32((f^base.I32_rotr(f, int32(16)))&-16711936)>>(uint(o)%32))^base.I32_rotr(f, o), 5, g, b+12)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn20307(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, h, f, i, j, k, l, d, c, b, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D int32
	var g int64
	_, _ = y, A
	e = 0
	if l2 == e {
		c = e
		goto b
	}
	h = Fn27955(m, l2)
	a = m.M
	f = h + 1
	g = base.I64_extend_i32_u(f)
	if l1 != 0 {
		goto e
	}
	k = Fn19863(m, g)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = k
f:
	if d == 0 {
		c = e
		goto b
	}
	if f != 0 {
		goto g
	}
h:
	c = d
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	return
e:
	i = Fn19876(m, l1, g)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		d = i
		goto f
	}
a:
	return
g:
	base.MemoryCopy(m, d, l2, f)
	goto h
i:
	if l1 == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+356))
	if uint32(n) <= uint32(b) {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+348))
	if uint32(o) <= uint32(b) {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+352))
	if uint32(b) < uint32(q) {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(l1)+336)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	return
c:
	u = *(*int32)(unsafe.Add(a, _consts[128]))
	if u != 0 {
		goto l
	}
m:
	C = *(*int32)(unsafe.Add(a, _consts[132]))
	m.T0[C].(func(*base.Module, int32))(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto j
d:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+528))
	if s == 0 {
		goto c
	}
	Fn19856(m, l1, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	return
k:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	*(*int32)(unsafe.Add(a, uint32(l1)+344)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	return
l:
	v = *(*int32)(unsafe.Add(a, _consts[129]))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 25702016
	z = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, _consts[130])) = z - w
	A = 25702052
	B = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = B - 1
	goto m
}
func Fn20581(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, c, i, e, f, j, s, k, g, t, l, b, u, v, w, x int32
	var n, y, o, z, p, q, d, A, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if h != 0 {
		goto c
	}
	c = l0
d:
	i = *(*int32)(unsafe.Add(a, uint32(c)+272))
	e = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if 0 < e {
		goto e
	}
f:
	g = Fn19865(m, i, base.I64_extend_i32_s(e<<2+4))
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if g != 0 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if u != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if v != 0 {
		goto a
	}
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+87)) = uint8(w)
	x = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if 0 < x {
		goto h
	}
i:
	n = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+308)) = uint16(n)
	y = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = y + 1
	o = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if o == n {
		goto a
	}
	Fn19917(m, o, 8397341, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 7
	q = *(*int32)(unsafe.Add(a, uint32(p)+168))
	if q == 0 {
		goto a
	}
	d = q
j:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 7
	A = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = A + 1
	r = *(*int32)(unsafe.Add(a, uint32(d)+168))
	if r != 0 {
		d = r
		goto j
	}
a:
	return
c:
	c = h
	goto d
e:
	f = i
	j = e
k:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if l1 == s {
		goto a
	}
	k = j - 1
	if k != 0 {
		f = f + 4
		j = k
		goto k
	}
	goto f
b:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = g
	l = *(*int32)(unsafe.Add(a, uint32(c)+224))
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = l + 1
	*(*int32)(unsafe.Add(a, uint32(g+l<<2))) = l1
	return
h:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 1
	goto i
}
func Fn20610(m *base.Module, l0 int32) {
	a := m.M
	var y, q, z, c, r, g, s, A, h, b, t, d, e, i, j, B int32
	var f, u, C, v, k, l, n, o, p, D, E, w, x int32
	var F, G int64
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+85)))
	if y == 0 {
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		if q <= 0 {
		} else {
			z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
			c = z + 4
			r = q + 1
			for {
				g = *(*int32)(unsafe.Add(a, uint32(c)))
				if g != 0 {
					s = *(*int32)(unsafe.Add(a, uint32(g)+4))
					A = *(*int32)(unsafe.Add(a, uint32(g)))
					*(*int32)(unsafe.Add(a, uint32(s)+4)) = A
					h = 1
					b = *(*int32)(unsafe.Add(a, uint32(s)))
					t = 0
					F = int64(*(*uint8)(unsafe.Add(a, uint32(c+4))))
					G = *(*int64)(unsafe.Add(a, uint32(l0)+32))
					d = base.I32_wrap_i64(F | G&56)
					e = d & 7
					if e == h {
						i = 0
						k = i
						l = i
						n = h
						o = t
						p = i
					} else {
						j = 0
						B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
						if B != 0 {
							k = j
							l = j
							n = h
							o = t
							p = j
						} else {
							if d&8 != 0 {
								f = 3
							} else {
								f = 2
							}
							if d&16 != 0 {
								u = 12
							} else {
								u = f << 2
							}
							C = base.B2i32(2 < uint32(e))
							if 2 < uint32(e) {
								v = f
							} else {
								v = 0
							}
							k = f
							l = u | v
							n = 0
							o = C
							p = base.B2i32(e == 4)
						}
					}
					*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(l)
					*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(k)
					*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(p)
					*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(o)
					*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(n)
					D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
					E = base.B2i32(d&32 == 0) | D&254
					*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(E)
				} else {
				}
				w = 1
				x = r - w
				if uint32(w) < uint32(x) {
					c = c + 16
					r = x
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn20739(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var c, p, B, C, q, r, s, D, l, h, E, F, t, G, d, u int32
	var i, H, I, J, K, j, v, w, k, e, L, x, f, y, N, g int32
	var O, n, P, Q, R, z, A, o, b int32
	var S int64
	c = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if p != B {
		b = c
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if C&130 == 0 {
		b = c
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if q&88 == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if s&3 == 0 {
		b = c
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(r)+36))
	if D != p {
		b = c
		goto a
	}
	if q&24 == 0 {
		goto f
	}
	if s&2 != 0 {
		b = c
		goto a
	}
f:
	S = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	if S&l2 != 0 {
		b = c
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l < 0 {
		b = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	t = int32(*(*int8)(unsafe.Add(a, uint32(F+l*12)+5)))
	G = *(*int32)(unsafe.Add(a, uint32(h)+12))
	d = Fn20571(m, G)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if u != 0 {
		goto j
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if H&16 != 0 {
		goto k
	}
	if d != 0 {
		k = d
		goto d
	}
	e = 1
b:
	if e == 0 {
		b = c
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if x != 0 {
		goto l
	}
m:
	o = 1
g:
	b = o
a:
	return b
c:
	e = base.B2i32(66 < t)
	goto b
d:
	if k < 66 {
		goto n
	}
	if k != 66 {
		goto c
	}
	e = base.B2i32(t == 66)
	goto b
h:
	if i < 65 {
		goto o
	}
	w = i
p:
	k = w | 64
	goto d
j:
	i = Fn20571(m, u)
	a = m.M
	if d < 65 {
		goto h
	}
	if i < 65 {
		goto h
	}
	if 66 < uint32(d) {
		goto c
	}
	if 66 < uint32(i) {
		goto c
	}
	e = 1
	goto b
k:
	I = *(*int32)(unsafe.Add(a, uint32(h)+20))
	J = *(*int32)(unsafe.Add(a, uint32(I)+20))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	j = Fn20571(m, K)
	a = m.M
	if d < 65 {
		goto i
	}
	if j < 65 {
		goto i
	}
	if 66 < uint32(d) {
		goto c
	}
	if 66 < uint32(j) {
		goto c
	}
	e = 1
	goto b
i:
	if j < 65 {
		goto q
	}
	v = j
r:
	k = v | 64
	goto d
q:
	v = d
	goto r
o:
	w = d
	goto p
n:
	e = 1
	goto b
l:
	f = x
s:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(f)+50)))
	if y == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = 0
t:
	O = int32(*(*int16)(unsafe.Add(a, uint32(g+N))))
	if O == l {
		goto u
	}
	z = g + 2
	if y<<1 != z {
		g = z
		goto t
	}
e:
	A = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if A != 0 {
		f = A
		goto s
	}
	goto m
u:
	n = 0
	if g == n {
		o = n
		goto g
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f)+55)))
	if P&128 == 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	R = int32(*(*int16)(unsafe.Add(a, uint32(Q+g+2))))
	if R <= 20 {
		goto e
	}
	o = n
	goto g
}
func Fn20761(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, o, p, q, r, s, t, u, v, w, x, h, i, e, d, y int32
	var f, j, k, z, g, l, A, n, B, C, b int32
	c = 0
	o = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	p = int32(*(*int16)(unsafe.Add(a, uint32(l1)+20)))
	if o <= p {
		goto f
	}
	q = int32(*(*int16)(unsafe.Add(a, uint32(l0)+22)))
	r = int32(*(*int16)(unsafe.Add(a, uint32(l1)+22)))
	if !(q <= r) {
		return 0
	}
f:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+24)))
	if uint32(t) <= uint32(s) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if u != v {
		goto b
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+46)))
	if w != 0 {
		goto b
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+46)))
	if x == 0 {
		goto c
	}
b:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+46)))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+46)))
	if uint32(i) < uint32(h) {
		b = c
		goto a
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+44)))
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+44)))
	if d-h <= e-i {
		b = c
		goto a
	}
	if e != 0 {
		goto g
	}
d:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if B&64 == 0 {
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if C&64 == 0 {
		b = c
		goto a
	}
c:
	b = 1
a:
	return b
g:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = e
h:
	j = f - 1
	k = *(*int32)(unsafe.Add(a, uint32(y+j<<2)))
	if k == 0 {
		goto e
	}
	if d == 0 {
		b = c
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	g = z + (d<<2 - 4)
	l = d + 1
i:
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if A == k {
		goto e
	}
	n = l - 1
	if 2 <= n {
		g = g - 4
		l = n
		goto i
	}
	b = c
	goto a
e:
	if 1 < f {
		f = j
		goto h
	}
	goto d
	goto d
}
func Fn20936(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, t, B, C, D, E, c, o, p, q, u, d, j, g, i, e int32
	var v, k, b, f, h, r, l, w, x, F, G int32
	var s, y, z, A int64
	n = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = int32(*(*int16)(unsafe.Add(a, uint32(t)+16)))
	if n <= B {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(t)+8))
	c = E
e:
	if c != 0 {
		goto f
	}
g:
	return
d:
	C = Fn20016(m, l0, 0)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		c = C
		goto e
	}
	return
f:
	s = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if uint64(s) < 2 {
		goto c
	}
	o = 1
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = p + o
	u = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if u == 44 {
		w = o
		z = 1
		goto h
	}
	d = o
	j = 0
	g = u
	i = n
	e = n
a:
	if g != 92 {
		goto i
	}
	k = d + 1
	b = j
	f = e
b:
	h = k + 1
	y = base.I64_extend_i32_u(h)
	if uint64(s) <= uint64(y) {
		goto c
	}
	r = base.B2i32(b != 0)
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h+p))))
	if l != 44 {
		d = h
		j = b
		g = l
		i = r
		e = f
		goto a
	}
	if b != 0 {
		d = h
		j = b
		g = l
		i = r
		e = f
		goto a
	}
	if f != 0 {
		d = h
		j = b
		g = l
		i = r
		e = f
		goto a
	}
	w = h
	z = y
h:
	A = s - z
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = A
	x = base.I32_wrap_i64(A) - 1
	if x != 0 {
		goto j
	}
k:
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(p+F))) = uint8(G)
	goto g
c:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 1
	return
l:
	if i != 0 {
		k = d
		b = 1
		f = e
		goto b
	}
	v = g & 223
	k = d
	b = 0
	f = e + base.B2i32(v == 91) - base.B2i32(v == 93)
	goto b
i:
	if g != 34 {
		goto l
	}
	k = d
	b = (i ^ -1) & 1
	f = e
	goto b
j:
	base.MemoryCopy(m, q, w+q, x)
	goto k
}
func Fn21137(m *base.Module, l0 int32) {
	a := m.M
	var am, b, an, ao, ap, d, A, o, B, C, D, p, E, h, F, j int32
	var G, q, H, I, r, k, J, K, L, N, O, P, aq, Q, e, c int32
	var s, R, S, T, U, f, t, V, W, X, u, Y, i, Z, l, aa int32
	var v, ab, ac, w, n, ad, ae, af, ag, ah, ai, ar, aj, g, as, x int32
	var y, ak, z, al int32
	var at, au int64
	am = m.G0
	b = am - 16
	m.G0 = b
	an = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d = an + (ao + ap)
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(A) <= uint32(d) {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	} else {
		o = int32(*(*int8)(unsafe.Add(a, uint32(d))))
		if 0 <= o {
			*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(o) & 255
			e = 1
		} else {
			B = 255
			C = o & B
			D = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
			p = D & B
			if 0 <= D {
				*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(C<<7&16256 | p)
				e = 2
			} else {
				E = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
				h = (E&127 | C<<14) & 2080895
				if 0 <= E {
					*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(h | p<<7&16256)
					e = 3
				} else {
					F = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
					j = (p<<14 | F&127) & 2080895
					if 0 <= F {
						*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(j | h<<7)
						e = 4
					} else {
						G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
						q = G | h<<14
						H = base.I32_extend8_s(G)
						if 0 <= H {
							*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(q|j<<7) | base.I64_extend_i32_u(int32(uint32(h)>>18))<<32
							e = 5
						} else {
							I = int32(*(*int8)(unsafe.Add(a, uint32(d)+5)))
							r = I&255 | j<<14
							k = j | h<<7
							if 0 <= I {
								*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(r|q<<7&266354560) | base.I64_extend_i32_u(int32(uint32(k)>>18))<<32
								e = 6
							} else {
								J = int32(*(*int8)(unsafe.Add(a, uint32(d)+6)))
								K = J&255 | q<<14
								if 0 <= J {
									L = 7
									*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(K&-266354561|r<<(uint(L)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(k)>>11))<<32
									e = L
								} else {
									N = int32(*(*int8)(unsafe.Add(a, uint32(d)+7)))
									O = N&255 | r<<14
									P = K & 2080895
									if 0 <= N {
										*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(O&-266354561|P<<7) | base.I64_extend_i32_u(int32(uint32(k)>>4))<<32
										e = 8
									} else {
										aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
										Q = 15
										*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(O<<8&532709120|(aq|P<<(uint(Q)%32))) | base.I64_extend_i32_u(int32(uint32(H)>>3)&Q|k<<4)<<32
										e = 9
									}
								}
							}
						}
					}
				}
			}
		}
		at = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		au = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at + au
		c = e + d
		s = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
		R = base.I32_extend8_s(s)
		if R < 0 {
			S = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
			T = S & 255
			if 0 <= S {
				x = s<<7&16256 | T
				y = 2
			} else {
				U = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
				if 0 <= U {
					x = T<<7&16256 | s<<14&2080768 | U
					y = 3
				} else {
					f = b + 8
					t = int32(*(*int8)(unsafe.Add(a, uint32(c))))
					if 0 <= t {
						*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(t) & 255
						g = 1
					} else {
						V = 255
						W = t & V
						X = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
						u = X & V
						if 0 <= X {
							*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(W<<7&16256 | u)
							g = 2
						} else {
							Y = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
							i = (Y&127 | W<<14) & 2080895
							if 0 <= Y {
								*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(i | u<<7&16256)
								g = 3
							} else {
								Z = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
								l = (u<<14 | Z&127) & 2080895
								if 0 <= Z {
									*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(l | i<<7)
									g = 4
								} else {
									aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
									v = aa | i<<14
									ab = base.I32_extend8_s(aa)
									if 0 <= ab {
										*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(v|l<<7) | base.I64_extend_i32_u(int32(uint32(i)>>18))<<32
										g = 5
									} else {
										ac = int32(*(*int8)(unsafe.Add(a, uint32(c)+5)))
										w = ac&255 | l<<14
										n = l | i<<7
										if 0 <= ac {
											*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(w|v<<7&266354560) | base.I64_extend_i32_u(int32(uint32(n)>>18))<<32
											g = 6
										} else {
											ad = int32(*(*int8)(unsafe.Add(a, uint32(c)+6)))
											ae = ad&255 | v<<14
											if 0 <= ad {
												af = 7
												*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(ae&-266354561|w<<(uint(af)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(n)>>11))<<32
												g = af
											} else {
												ag = int32(*(*int8)(unsafe.Add(a, uint32(c)+7)))
												ah = ag&255 | w<<14
												ai = ae & 2080895
												if 0 <= ag {
													*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(ah&-266354561|ai<<7) | base.I64_extend_i32_u(int32(uint32(n)>>4))<<32
													g = 8
												} else {
													ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
													aj = 15
													*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(ah<<8&532709120|(ar|ai<<(uint(aj)%32))) | base.I64_extend_i32_u(int32(uint32(ab)>>3)&aj|n<<4)<<32
													g = 9
												}
											}
										}
									}
								}
							}
						}
					}
					as = *(*int32)(unsafe.Add(a, uint32(b)+8))
					x = as & 2147483647
					y = g
				}
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+24)) = y
			z = int32(uint32(x) >> 1)
		} else {
			ak = 1
			*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ak
			z = int32(uint32(R&254) >> (uint(ak) % 32))
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = z
		if uint32(z+c) <= uint32(A) {
			al = c
		} else {
			al = 0
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = al
	}
	m.G0 = b + 16
	return
}
func Fn21146(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, y, j, z, k, A, l, B, e, n, o, C, p, D int64
	var E, d, q, F, G, c, r, s, b, t, f, u, g, v, w, H int32
	var x int32
	h = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(E)+20))
	q = Fn21020(m, d, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if q != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = 0
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	c = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if l1 < 0 {
		goto d
	}
	if c <= l1 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+24))
	D = *(*int64)(unsafe.Add(a, uint32(H+l1<<3)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = D
a:
	x = 0
f:
	return x
b:
	return 0
c:
	x = q
	goto f
d:
	if c <= 0 {
		goto a
	}
	r = c & 3
	s = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uint32(c) < 4 {
		goto g
	}
	b = s
	i = h
	t = 0
h:
	y = *(*int64)(unsafe.Add(a, uint32(b)))
	j = y + i
	*(*int64)(unsafe.Add(a, uint32(l2))) = j
	z = *(*int64)(unsafe.Add(a, uint32(b+8)))
	k = z + j
	*(*int64)(unsafe.Add(a, uint32(l2))) = k
	A = *(*int64)(unsafe.Add(a, uint32(b+16)))
	l = A + k
	*(*int64)(unsafe.Add(a, uint32(l2))) = l
	B = *(*int64)(unsafe.Add(a, uint32(b+24)))
	e = B + l
	*(*int64)(unsafe.Add(a, uint32(l2))) = e
	f = t + 4
	if c&2147483644 != f {
		b = b + 32
		i = e
		t = f
		goto h
	}
	if r == 0 {
		goto a
	}
	n = e
	u = f
i:
	g = s + u<<3
	v = r
	o = n
j:
	C = *(*int64)(unsafe.Add(a, uint32(g)))
	p = C + o
	*(*int64)(unsafe.Add(a, uint32(l2))) = p
	w = v - 1
	if w != 0 {
		g = g + 8
		v = w
		o = p
		goto j
	}
	goto a
g:
	n = h
	u = 0
	goto i
e:
	return 25
}
func Fn21344(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, o, b, d, p, g, q, k, l, h, r, s, t, i, e, u int32
	var n, v, w, x, y, z, f, A, j, B, C int32
	var D, E int64
	_ = q
	c = 0
	o = m.G0
	b = o - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l4))) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(d)+80))
	g = Fn12015(m, p, l2, l3, c)
	a = m.M
	q = base.B2i32(c <= g)
	if c <= g {
		goto f
	}
	k = c
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = k
	if c <= g {
		i = c
		goto b
	}
	l = 81
	h = *(*int32)(unsafe.Add(a, _consts[66]))
	if h == 6 {
		i = l
		goto b
	}
	if h == 27 {
		i = l
		goto b
	}
	r = Fn22116(m, h, b+32, 256)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	Fn21447(m, l1, 8573923, b+16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+1580)) = h
	e = 56
h:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if u&8 == 0 {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if n != 0 {
		goto i
	}
d:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if x <= 0 {
		f = e
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	Fn21452(m, l1, l0, 8428421, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	f = e
a:
	if f != 0 {
		goto e
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+237)))
	if A&1 != 0 {
		goto e
	}
	j = l1 + 1056
	Fn22133(m, j)
	a = m.M
	D = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+224)) = D
	E = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(d)+216)) = E
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+237)))
	C = B | 1
	*(*uint8)(unsafe.Add(a, uint32(d)+237)) = uint8(C)
e:
	m.G0 = b + 288
	return f
b:
	if l1 == 0 {
		f = i
		goto a
	}
	e = i
	goto h
f:
	k = g
	goto g
c:
	return 0
i:
	v = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if v <= 0 {
		f = e
		goto a
	}
	goto d
	goto d
}
func Fn21358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var r, e, s, t, l, h, d, i, u, v, w, x, g, n, o, f int32
	var p, j, c, y, q, z, A, B, C, k, D, E, F, G, b int32
	r = m.G0
	e = r - 16
	m.G0 = e
	if l2 != 2 {
		goto d
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if s&1 != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if l == 0 {
		goto e
	}
	h = l
	d = -1
f:
	i = *(*int32)(unsafe.Add(a, uint32(h)+80))
	if i == 0 {
		f = d
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+52))
	w = m.T0[v].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, i, l1, 2, e+12, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	if w != 0 {
		f = d
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if g < 0 {
		f = d
		goto b
	}
	if g < d {
		goto g
	}
	n = d
h:
	if d < 0 {
		goto i
	}
	o = n
j:
	f = o
b:
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	if p != 0 {
		h = p
		d = f
		goto f
	}
	j = f
k:
	*(*int32)(unsafe.Add(a, uint32(l3))) = j
	c = 0
	if l1 == c {
		b = c
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if y&8 == 0 {
		b = c
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if q != 0 {
		goto l
	}
	if l0 == 0 {
		b = c
		goto a
	}
m:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if B <= 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	Fn21452(m, l1, l0, 8528966, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	b = c
a:
	m.G0 = e + 16
	return b
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+52))
	F = m.T0[E].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, k, l1, l2, l3, l4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	b = F
	goto a
e:
	j = -1
	goto k
c:
	return 0
g:
	n = g
	goto h
i:
	o = g
	goto j
l:
	if l0 == 0 {
		b = c
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if 0 < z {
		goto m
	}
	b = c
	goto a
n:
	b = 48
	goto a
}
func Fn21475(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, n, b, i, o, p, q, f, g, h, j, c, r, s, t, u int32
	var v, w, x, k, l, y, d int32
	e = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	if l0 == e {
		d = e
		goto a
	}
	if l1 < 0 {
		d = e
		goto a
	}
	if l1 != 0 {
		f = l1
		goto e
	}
	i = Fn27955(m, l0)
	a = m.M
	if i != 0 {
		f = i
		goto e
	}
	o = *(*int32)(unsafe.Add(a, _consts[133]))
	p = m.T0[o].(func(*base.Module, int32) int32)(m, 9355702)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	d = p
a:
	m.G0 = b + 32
	return d
e:
	if 268435455 < uint32(f) {
		d = e
		goto a
	}
	g = b + 16
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f*3 + 1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	h = l0
	j = f
f:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(c)
	if uint32((c-48)&255) < 10 {
		goto b
	}
	if uint32((c&-33-65)&255) < 26 {
		goto b
	}
	if uint32(c-45) < 2 {
		goto b
	}
	if c == 126 {
		goto b
	}
	if c != 95 {
		goto g
	}
b:
	r = Fn22102(m, b+16, b+15, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	if r == 0 {
		goto d
	}
	d = e
	goto a
c:
	return 0
h:
	y = *(*int32)(unsafe.Add(a, uint32(b+16)))
	d = y
	goto a
d:
	k = 1
	l = j - k
	if l != 0 {
		h = h + k
		j = l
		goto f
	}
	goto h
g:
	t = 37
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(t)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c&15)+uint32(_consts[134]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(u)
	v = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c&240)>>4))+uint32(_consts[134]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(v)
	w = Fn22102(m, b+16, b+12, 3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	if w != 0 {
		d = e
		goto a
	}
	goto d
	goto d
}
func Fn21541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var r, s, b, t, u, c, v, w, j, k, d, x, l, e, n, y int32
	var z, A, o, B, p, C, D, q, E, F, G, H, I, f, g, J int32
	var K, L, N, O, P, h, i, Q int64
	r = m.G0
	m.G0 = r - 32
	s = m.G0
	if s < 0 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(b)+32))
	switch t - 1 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
	}
b:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = Fn21827(m, l0, G, l2, l3, l4, l5)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	g = H
d:
	J = m.G0
	m.G0 = J + 32
	return g
g:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l4))) = f
	g = f
	goto d
h:
	e = l0 + 1056
	Fn22133(m, e)
	a = m.M
	n = b + 16
	O = *(*int64)(unsafe.Add(a, uint32(e)))
	P = *(*int64)(unsafe.Add(a, uint32(n)))
	h = O - P
	if 9223372036854774 < h {
		goto k
	}
	if h < -9223372036854774 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	z = *(*int32)(unsafe.Add(a, uint32(n)+8))
	A = base.I32_div_s(y-z, int32(1000))
	i = base.I64_extend_i32_s(A) + h*1000
e:
	Q = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+1006)))
	if i < Q {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if B != 0 {
		goto m
	}
n:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if D&8 == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if q != 0 {
		goto o
	}
f:
	Fn21450(m, l0, 8779921, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
j:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l4))) = l
	g = 26
	goto d
i:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	if u&4 != 0 {
		goto p
	}
	k = 1
q:
	if k == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1
	d = l0 + 1056
	Fn22133(m, d)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	N = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+1006)))
	Fn21655(m, l0, 0, N, b+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
p:
	c = *(*int32)(unsafe.Add(a, uint32(l0+212)))
	if c == 0 {
		goto r
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = base.B2i32(uint32(w) <= uint32(v))
s:
	k = j
	goto q
r:
	j = 1
	goto s
a:
	return 0
k:
	i = 9223372036854775807
	goto e
l:
	i = int64(-9223372036854775807 - 1)
	goto e
m:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = p
	Fn21658(m, l0, p)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto n
o:
	E = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if E <= 0 {
		goto b
	}
	goto f
	goto f
}
func Fn21559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, p, d, e, q, r, s, h, t, i, u, v, w, x, y, j int32
	var c, b, k, l, z, A, B, C, D, n, E, f, o, F, G, H int32
	var I int32
	g = 0
	p = m.G0
	d = p - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	if l2 == g {
		goto e
	}
	if l0 != 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	h = s
g:
	if l1 != 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	i = t
i:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	x = Fn21557(m, h, i, u, v, w, l3, d+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = x
j:
	c = *(*int32)(unsafe.Add(a, uint32(l4)))
	b = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if c != b {
		goto k
	}
	if b == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = E
l:
	if f != 0 {
		goto m
	}
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn22114(m, b, F+36)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[135]))
	m.T0[H].(func(*base.Module, int32))(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	return j
e:
	e = 0
	q = Fn21557(m, l0, l1, e, e, e, l3, d+12)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		j = q
		goto j
	}
a:
	return 0
f:
	h = l0
	goto g
h:
	i = l1
	goto i
k:
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	k = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if k != 0 {
		goto n
	}
o:
	z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Fn22114(m, c, z+36)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[135]))
	m.T0[B].(func(*base.Module, int32))(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = b
	if b == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	n = D + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	f = n
	goto l
n:
	l = k - 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l
	if l != 0 {
		goto d
	}
	goto o
m:
	o = f - 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	if o != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn21651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, q, k, r, s, t, u, v, l, w, n, x, y, o, z, A int64
	var e, f, B, C, p, d, K, L, N, h, D, E int64
	var i, b, g, O, P, Q, R, S, F, G, H, T, U, V, I, W int32
	var X, Y, c, Z, aa, ab, ac, ad, ae, af, J, ag, ah int32
	_ = ag
	j = 0
	i = m.G0
	b = i + -64
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g == 0 {
		goto e
	}
	q = *(*int64)(unsafe.Add(a, uint32(g)+224))
	if 0 < q {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)+232))
	if O <= 0 {
		goto e
	}
	if q != 0 {
		goto f
	}
	d = 0
b:
	if 0 <= d {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(S) < 7 {
		goto j
	}
	F = 1
k:
	G = l0 + 1056
	Fn22133(m, G)
	a = m.M
	switch F - 1 {
	case 0:
		H = 1320
		goto h
	case 1:
		goto l
	default:
		h = 0
	}
m:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if T == 4 {
		goto n
	}
	D = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	E = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	if E != -1 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	Fn21447(m, l0, 8897250, i+-48)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 28
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 8 <= uint32(Z) {
		goto p
	}
	J = 28
q:
	ag = Fn21634(m, l0, J, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
g:
	m.G0 = b - -64
	return base.I32_wrap_i64(int64(uint64(d) >> 63))
d:
	d = p
	goto b
e:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 7 <= uint32(Q) {
		goto r
	}
	u = 0
	v = *(*int64)(unsafe.Add(a, uint32(l0)+928))
	if v <= u {
		goto s
	}
	l = v
t:
	w = Fn21709(m, l0, l1, 2)
	a = m.M
	if l == w {
		goto u
	}
	n = l - w
v:
	x = *(*int64)(unsafe.Add(a, uint32(l0)+920))
	if x == 0 {
		e = u
		f = n
		goto w
	}
	y = n
	o = x
x:
	z = Fn21709(m, l0, l1, 1)
	a = m.M
	if z == o {
		goto y
	}
	A = o - z
z:
	e = A
	f = y
w:
	if f == 0 {
		goto A
	}
	if f < e {
		goto B
	}
	B = e
C:
	if e == 0 {
		goto D
	}
	C = B
E:
	p = C
	goto d
f:
	k = *(*int64)(unsafe.Add(a, uint32(g)+256))
	if k <= 0 {
		p = j
		goto d
	}
	P = Fn21693(m, l0)
	a = m.M
	r = Fn22134(m, P, g+224)
	a = m.M
	if k == r {
		goto F
	}
	s = k - r
G:
	d = s
	goto b
F:
	s = -1
	goto G
r:
	t = *(*int64)(unsafe.Add(a, uint32(l0)+920))
	if t == 0 {
		goto H
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1029)))
	if R&1 == 0 {
		y = j
		o = t
		goto x
	}
	p = j
	goto d
H:
	d = 0
	goto b
s:
	l = 300000
	goto t
u:
	n = -1
	goto v
y:
	A = -1
	goto z
A:
	d = e
	goto b
B:
	B = f
	goto C
D:
	C = f
	goto E
j:
	F = 2
	goto k
h:
	K = Fn22135(m, G, l0+1072)
	a = m.M
	L = *(*int64)(unsafe.Add(a, uint32(l0+H)))
	N = base.I64_div_s(K-L, int64(1000))
	h = N
	goto m
l:
	H = 1328
	goto h
n:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(a, uint32(U)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	if V&16777216 != 0 {
		goto I
	}
	I = 8751265
J:
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	Fn21447(m, l0, 8553565, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	goto i
I:
	I = 8654465
	goto J
c:
	return 0
o:
	*(*int64)(unsafe.Add(a, uint32(i+-16))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	Fn21447(m, l0, 8897319, i+-32)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	goto i
p:
	if c == 0 {
		goto a
	}
	switch int32(2) {
	case 0:
		goto K
	case 1:
		goto L
	case 2:
		goto M
	default:
	}
a:
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(ae)
	af = *(*int32)(unsafe.Add(a, uint32(l3)))
	J = af
	goto q
M:
	ac = Fn21317(m, c)
	a = m.M
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+440))
	*(*int32)(unsafe.Add(a, uint32(c)+440)) = ad | 4
	goto a
L:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+440))
	*(*int32)(unsafe.Add(a, uint32(c)+440)) = ab | 4
	goto a
K:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+440))
	*(*int32)(unsafe.Add(a, uint32(c)+440)) = aa & -5
	goto a
}
func Fn21767(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, b, g, d, o, L, p, h, N, e, q, i, r, s, t, O int32
	var j, k, u, v, w, l, x, y, c, z, A, P, f, B, Q, C int32
	var R, D, S, E, F, G, H, I, J, n int32
	K = m.G0
	b = K - 16
	m.G0 = b
	if l2 == 0 {
		goto b
	}
	g = l1
	d = l2
c:
	o = Fn22049(m, l0, b+12)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	if o != 0 {
		n = o
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = 4
	N = base.B2i32(uint32(d) < uint32(h))
	if uint32(d) < uint32(h) {
		goto e
	}
	e = h
f:
	q = e & 3
	if q == 0 {
		goto g
	}
	i = g
	r = p
	s = e
	t = q
h:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(r)
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = int32(uint32(O) >> 8)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	k = 1
	u = s - k
	v = i + k
	w = t - k
	if w != 0 {
		i = v
		r = j
		s = u
		t = w
		goto h
	}
	l = v
	x = j
	y = u
i:
	if N == 0 {
		goto j
	}
	I = l
k:
	J = d - e
	if J != 0 {
		g = I
		d = J
		goto c
	}
	n = 0
a:
	m.G0 = b + 16
	return n
b:
	n = 43
	goto a
d:
	return 0
e:
	e = d
	goto f
g:
	l = g
	x = p
	y = e
	goto i
j:
	c = l
	z = x
	A = y
l:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(z)
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = 8
	B = int32(uint32(P) >> (uint(f) % 32))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(B)
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	C = int32(uint32(Q) >> (uint(f) % 32))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	*(*uint8)(unsafe.Add(a, uint32(c+2))) = uint8(C)
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	D = int32(uint32(R) >> (uint(f) % 32))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	*(*uint8)(unsafe.Add(a, uint32(c+3))) = uint8(D)
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = int32(uint32(S) >> (uint(f) % 32))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	F = 4
	G = c + F
	H = A - F
	if H != 0 {
		c = G
		z = E
		A = H
		goto l
	}
	I = G
	goto k
}
func Fn21773(m *base.Module, l0 int32) int64 {
	a := m.M
	var w, b, x, y, c, z, A, B, C, D, p, E, F, d int32
	var G, H, I, q, J, K, L, N, g, O, P, e, Q, h, i, R int64
	var S, j, r, s, T, k, t, l, f, n, u, v, U, o int64
	_ = C
	w = m.G0
	b = w - 16
	m.G0 = b
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if x&1 != 0 {
		o = 0
		goto b
	}
	G = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if G == 0 {
		o = 9223372036854775807
		goto b
	}
	y = m.G0
	c = y - 32
	m.G0 = c
	z = Fn27705(m, 24457104, c+16)
	a = m.M
	if z == 0 {
		goto d
	}
	C = Fn27704(m, c)
	a = m.M
	I = *(*int64)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = I
	p = D
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	m.G0 = c + 32
	J = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	K = *(*int64)(unsafe.Add(a, uint32(b)))
	if J == K {
		goto f
	}
g:
	d = l0 + 56
	L = *(*int64)(unsafe.Add(a, uint32(b)))
	N = *(*int64)(unsafe.Add(a, uint32(d)))
	g = L - N
	if 9223372036853 < g {
		goto h
	}
	if g < -9223372036853 {
		goto i
	}
	O = int64(*(*int32)(unsafe.Add(a, uint32(b)+8)))
	P = int64(*(*int32)(unsafe.Add(a, uint32(d)+8)))
	e = O + g*1000000 - P
c:
	if e < 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	h = Q + e
	i = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	if h < i {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d))) = S
	j = base.I64_div_s(h, i)
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = h - j*i
	r = 9223372036854775807
	s = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	T = base.I64_div_s(r, j)
	if T < s {
		goto j
	}
	k = s * j
k:
	t = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	l = k + t
	if base.B2i32(t < 0)^base.B2i32(l < k) != 0 {
		goto l
	}
	f = l
m:
	n = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if f < n {
		goto n
	}
	u = n
o:
	if n == 0 {
		goto p
	}
	v = u
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = v
a:
	U = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	o = U
b:
	m.G0 = b + 16
	return o
d:
	H = *(*int64)(unsafe.Add(a, uint32(c)+16))
	A = *(*int32)(unsafe.Add(a, uint32(c)+24))
	B = base.I32_div_s(A, int32(1000))
	q = H
	p = B
	goto e
f:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if E == F {
		goto a
	}
	goto g
h:
	e = 9223372036854775807
	goto c
i:
	e = int64(-9223372036854775807 - 1)
	goto c
j:
	k = r
	goto k
l:
	f = l>>63 ^ int64(-9223372036854775807-1)
	goto m
n:
	u = f
	goto o
p:
	v = f
	goto q
}
func Fn21935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var c, x, a, h, i, j, k, l, n, o, p, q, r, s, t, d int32
	var e, y, u, z, f, v, A, w, g, B, C, D, E int32
	c = Fn27941(m, l0, 58, l1)
	b = m.M
	if l4 != 0 {
		goto d
	}
	a = 0
e:
	if c != 0 {
		goto f
	}
	if a != 0 {
		goto g
	}
	n = l1
h:
	o = n
	p = 0
i:
	q = 0
	if a != 0 {
		goto j
	}
	d = 0
k:
	e = Fn22113(m, l0, o)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if e == 0 {
		g = q
		goto b
	}
	if c == 0 {
		goto l
	}
	u = Fn22113(m, c+1, p)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if u != 0 {
		f = u
		goto c
	}
	g = 0
b:
	B = *(*int32)(unsafe.Add(b, _consts[135]))
	m.T0[B].(func(*base.Module, int32))(m, e)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(b, _consts[135]))
	m.T0[D].(func(*base.Module, int32))(m, g)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return 27
d:
	x = Fn27941(m, l0, 59, l1)
	b = m.M
	a = x
	goto e
f:
	if uint32(a) < uint32(c) {
		goto m
	}
	h = c
n:
	if a != 0 {
		goto o
	}
	i = c
p:
	j = l0 + l1
	if uint32(c) < uint32(a) {
		goto q
	}
	k = j
r:
	if a != 0 {
		goto s
	}
	l = j
t:
	o = i - l0
	p = c ^ -1 + l
	goto i
m:
	h = a
	goto n
o:
	i = h
	goto p
q:
	k = a
	goto r
s:
	l = k
	goto t
g:
	n = a - l0
	goto h
j:
	r = l0 + l1
	if uint32(a) < uint32(c) {
		goto u
	}
	s = r
v:
	if c != 0 {
		goto w
	}
	t = r
x:
	d = a ^ -1 + t
	goto k
u:
	s = c
	goto v
w:
	t = s
	goto x
a:
	return 0
c:
	if l4 != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(b, uint32(l2))) = e
	*(*int32)(unsafe.Add(b, uint32(l3))) = f
	return 0
l:
	f = q
	goto c
y:
	if d == 0 {
		goto A
	}
	v = Fn22113(m, a+1, d)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if v == 0 {
		g = f
		goto b
	}
	w = v
B:
	*(*int32)(unsafe.Add(b, uint32(l4))) = w
	goto z
A:
	w = 0
	goto B
}
func Fn22254(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, h, b, q, i, j, k, c, r, s, t, d, u, v, l, n int32
	var w, x, o, f, g, y, z, p int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+208))
	if e == 0 {
		goto c
	}
	if e <= 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+204))
	b = h
e:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b+16))))
	if l2&q == 0 {
		goto a
	}
	if l0 == 0 {
		goto b
	}
	if b == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+724))
	if i == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+728))
	k = 5
	c = j + i*k - k
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if r == s {
		goto g
	}
	if uint32(j) < uint32(c) {
		c = c - 5
		goto f
	}
b:
	d = 0
h:
	if d == 1 {
		goto a
	}
	if d == 3 {
		goto d
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	if u&32 != 0 {
		goto d
	}
	if d != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+720))
	if v != 3 {
		goto a
	}
d:
	l = b + 12
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto i
	}
	o = n
j:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	g = 8
	y = *(*int32)(unsafe.Add(a, uint32(b+g)))
	Fn22258(m, l0, int32(uint32((f^base.I32_rotr(f, int32(16)))&-16711936)>>(uint(g)%32))^base.I32_rotr(f, g), y, o)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto k
	}
a:
	p = b + 20
	if uint32(p) < uint32(h+e*20) {
		b = p
		goto e
	}
c:
	return
g:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	d = t
	goto h
i:
	Fn22167(m, l0, 8720820)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = *(*int32)(unsafe.Add(a, uint32(l)))
		o = x
		goto j
	}
k:
	return
}
func Fn22644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var b, j, e, w, x, f, c, g, k, y, z, A, B, C, l, n int32
	var D, E, o, p, q, h, r, s, t, i, u, d, F, G, H, I int32
	var J, K, v, L, N int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	j = *(*int32)(unsafe.Add(a, uint32(b)+116))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if e <= j {
		goto b
	}
	q = e
	h = j
c:
	r = *(*int32)(unsafe.Add(a, uint32(l5)))
	s = q - h
	t = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if uint32(s) < uint32(t) {
		goto d
	}
	i = t
e:
	u = l6 - r
	if uint32(i) < uint32(u) {
		goto f
	}
	d = u
g:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+456))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	m.T0[G].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, b+36, h, l4+r<<2, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = I + d
	J = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J - d
	K = *(*int32)(unsafe.Add(a, uint32(b)+116))
	v = K + d
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	L = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if L <= v {
		goto h
	}
i:
	return
b:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if 0 < w {
		goto j
	}
	o = e
k:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p
	q = o
	h = p
	goto c
j:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	f = l1
	c = b + 124
	g = x
	k = 0
l:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	B = *(*int32)(unsafe.Add(a, uint32(c-48)))
	m.T0[B].(func(*base.Module, int32, int32, int32, int32))(m, l0, g, y+z*A<<2, c-88)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = 4
	n = k + 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if n < D {
		f = f + l
		c = c + l
		g = g + 84
		k = n
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	o = E
	goto k
a:
	return
d:
	i = s
	goto e
f:
	d = i
	goto g
h:
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = N + 1
	goto i
}
func Fn22654(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var b, j, e, w, x, f, c, g, k, y, z, A, B, C, l, n int32
	var D, E, o, p, q, h, r, s, t, i, u, d, F, G, H, I int32
	var J, K, v, L, N int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	j = *(*int32)(unsafe.Add(a, uint32(b)+116))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if e <= j {
		goto b
	}
	q = e
	h = j
c:
	r = *(*int32)(unsafe.Add(a, uint32(l5)))
	s = q - h
	t = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if uint32(s) < uint32(t) {
		goto d
	}
	i = t
e:
	u = l6 - r
	if uint32(i) < uint32(u) {
		goto f
	}
	d = u
g:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+456))
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	m.T0[G].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, b+36, h, l4+r<<2, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = I + d
	J = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J - d
	K = *(*int32)(unsafe.Add(a, uint32(b)+116))
	v = K + d
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	L = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if L <= v {
		goto h
	}
i:
	return
b:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if 0 < w {
		goto j
	}
	o = e
k:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p
	q = o
	h = p
	goto c
j:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	f = l1
	c = b + 124
	g = x
	k = 0
l:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	B = *(*int32)(unsafe.Add(a, uint32(c-48)))
	m.T0[B].(func(*base.Module, int32, int32, int32, int32))(m, l0, g, y+z*A<<2, c-88)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = 4
	n = k + 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if n < D {
		f = f + l
		c = c + l
		g = g + 84
		k = n
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	o = E
	goto k
a:
	return
d:
	i = s
	goto e
f:
	d = i
	goto g
h:
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = N + 1
	goto i
}
func Fn22661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var b, j, e, w, x, f, c, g, k, y, z, A, B, C, l, n int32
	var D, E, o, p, q, h, r, s, t, i, u, d, F, G, H, I int32
	var J, K, v, L, N int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	j = *(*int32)(unsafe.Add(a, uint32(b)+116))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if e <= j {
		goto b
	}
	q = e
	h = j
c:
	r = *(*int32)(unsafe.Add(a, uint32(l5)))
	s = q - h
	t = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if uint32(s) < uint32(t) {
		goto d
	}
	i = t
e:
	u = l6 - r
	if uint32(i) < uint32(u) {
		goto f
	}
	d = u
g:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+456))
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	m.T0[G].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, b+36, h, l4+r<<2, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = I + d
	J = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J - d
	K = *(*int32)(unsafe.Add(a, uint32(b)+116))
	v = K + d
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	L = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if L <= v {
		goto h
	}
i:
	return
b:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if 0 < w {
		goto j
	}
	o = e
k:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p
	q = o
	h = p
	goto c
j:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	f = l1
	c = b + 124
	g = x
	k = 0
l:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	B = *(*int32)(unsafe.Add(a, uint32(c-48)))
	m.T0[B].(func(*base.Module, int32, int32, int32, int32))(m, l0, g, y+z*A<<2, c-88)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = 4
	n = k + 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if n < D {
		f = f + l
		c = c + l
		g = g + 84
		k = n
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	o = E
	goto k
a:
	return
d:
	i = s
	goto e
f:
	d = i
	goto g
h:
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = N + 1
	goto i
}
func Fn22848(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, o, b, f, p, q, r, s, g, h, i, j, t, u, v, k int32
	var w, x, y, z, c, A, B, l, C, D, n, E, F, G, H, I int32
	var J, e int32
	d = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if f&1 == d {
		goto e
	}
	j = f
f:
	if j&2 == 0 {
		goto g
	}
h:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	c = z
b:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+96))
	l = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, c, b+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < D {
		goto c
	}
	n = 1
	switch l - n {
	case 0:
		e = n
		goto d
	case 1, 2:
		goto i
	default:
	}
c:
	e = 0
d:
	m.G0 = b + 16
	return e
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+124))
	m.T0[q].(func(*base.Module, int32, int32))(m, l0, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < s {
		c = d
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if g&20 == 4 {
		goto j
	}
	h = -12
k:
	i = h&g | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(i)
	j = i
	goto f
a:
	return 0
j:
	h = -10
	goto k
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+128))
	m.T0[u].(func(*base.Module, int32, int32))(m, l0, b+12)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = 0
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if k < w {
		c = k
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	y = x | 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(y)
	goto h
i:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+100))
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, l0, c, b+12)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < J {
		goto c
	}
	e = base.B2i32(l == 2) ^ base.B2i32(E < H)
	goto d
}
func Fn22920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, b, j, k, l, n, o, d, p, q, e, f, g, h, r, s int32
	var t, u, v, w, x, y, z, A, B int32
	var C, c float64
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+232))
	m.T0[k].(func(*base.Module, int32, int32, int32))(m, b+4, l0, l4)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < n {
		goto a
	}
	C = *(*float64)(unsafe.Add(a, _consts[136]))
	c = base.F64_add(base.F64_mul(C, base.F64_add(base.F64_convert_i32_s(l3), float64(-0.5))), base.F64_convert_i32_s(l1))
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = Fn22908(m, o, base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(c)), 1, l4)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < q {
		goto a
	}
	e = d + 2440587
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if 0^base.B2i32(e < d) == 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
a:
	m.G0 = b + 16
	return
b:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto a
f:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 30 <= l2 {
		goto g
	}
	Fn22825(m, l0, 20, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto a
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	g = f + l2
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if base.B2i32(l2 < 0)^base.B2i32(g < f) == 0 {
		goto f
	}
	goto e
g:
	Fn22825(m, l0, 20, h-1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	Fn22824(m, l0, l4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < t {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+88))
	w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, l0, 5, l4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w < l2 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < y {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn22825(m, l0, 20, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn22932(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, j, e, k, l, n, b, o, g, h, p, q, r, s, t, u int32
	var v, w, x, y, z, A, B, C, D, E, F, G, i, H, I, f int32
	var J, K, L, N, O, d int32
	var P int64
	c = 0
	j = m.G0
	e = j - 16
	m.G0 = e
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c < k {
		d = c
		goto b
	}
	if l1 == 5 {
		goto d
	}
	N = Fn22870(m, l0, l1, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = N
b:
	m.G0 = e + 16
	return d
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	d = c
	goto b
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b = m.T0[n].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = 0
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(b == g)&base.B2i32(h <= g) != 0 {
		goto e
	}
	if h <= 0 {
		goto f
	}
	if b == 0 {
		d = c
		goto b
	}
	f = c
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	m.T0[K].(func(*base.Module, int32))(m, b)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		d = f
		goto b
	}
a:
	return 0
f:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	q = p&239 | 16
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(q)
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+148))
	m.T0[s].(func(*base.Module, int32, int32, int32, int32))(m, b, 5, 0, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = Fn22823(m, b, 19, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn22823(m, b, 2, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn22823(m, b, 22, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+232))
	m.T0[B].(func(*base.Module, int32, int32, int32))(m, e+4, l0, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < D {
		f = c
		goto c
	}
	P = Fn22907(m, l0, u, w, base.B2i32(y != 0), l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < F {
		f = c
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = base.I32_wrap_i64(P)
	H = Fn22908(m, G, base.F64_convert_i32_s(i-2440562), 1, l2)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	f = H - i + 2440587
	goto c
}
func Fn22946(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, b, w, x, y, z, j, k, l, c, f, n, A, o, B, g int32
	var C, d, p, D, h, E, F, G, H, I, J, K, L, q, N, r int32
	var e, s, t, u, i, O int32
	v = m.G0
	b = v - 16
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+228))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	j = 0
	k = j - y
	l = l1 + k
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l
	if base.B2i32(k < j)^base.B2i32(l < l1) != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = 1461
	n = b + 8
	if 0 <= c {
		goto d
	}
	o = 1
	B = base.I32_div_s(c+o, f)
	g = B - o
e:
	if n != 0 {
		goto f
	}
g:
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < C {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = base.I32_div_s(d, int32(365))
	D = base.I32_div_s(d, int32(-1460))
	h = p + g<<2 + D
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+232))
	G = m.T0[F].(func(*base.Module, int32, int32) int32)(m, l0, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+236))
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, l0, h)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+119)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = h
	*(*uint8)(unsafe.Add(a, uint32(l0)+100)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = K
	N = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+101)) = uint16(N)
	r = 365
	if d == 1460 {
		goto h
	}
	e = d - p*r
i:
	s = 30
	t = base.I32_div_s(base.I32_extend16_s(e), s)
	u = base.I32_extend16_s(t)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+123)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = u
	O = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+105)) = uint16(O)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e + i
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = base.I32_extend16_s(e - t*s + i)
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto b
d:
	A = base.I32_div_s(c, f)
	g = A
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(n))) = c - f*g
	goto g
h:
	e = r
	goto i
}
func Fn23212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, i, b, o, p, f, q, r, s, t, j, u, k, v, w, x int32
	var c, y, l, g, z, e, h, A, n, B int32
	d = l2
	i = l3
	if uint32(d) < 65536 {
		goto d
	}
	b = 2
e:
	o = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < o {
		goto a
	}
	if l1 != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	f = p - b
	if f < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = f
	q = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = q + b
	c = f
c:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l != 0 {
		goto f
	}
	g = l0 + 84
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l != 0 {
		goto h
	}
	e = l0 + 4
i:
	if uint32(d) <= 65535 {
		goto j
	}
	h = 1
	A = int32(uint32(d)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(e+c<<(uint(h)%32)))) = uint16(A)
	n = c + h
	B = d&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(e+n<<(uint(h)%32)))) = uint16(B)
	*(*uint8)(unsafe.Add(a, uint32(n+g))) = uint8(i)
k:
	*(*uint8)(unsafe.Add(a, uint32(g+c))) = uint8(i)
a:
	return b
d:
	b = 1
	goto e
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if l1 != r {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if t != 0 {
		goto m
	}
	j = 40
n:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	k = u + l1
	if !(j-k < b) {
		*(*int32)(unsafe.Add(a, uint32(l0)+128)) = l1 + b
		c = k
		goto c
	}
l:
	v = Fn23213(m, l0, l1, b, l4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < x {
		goto a
	}
	c = v
	goto c
m:
	j = s
	goto n
o:
	return 0
f:
	g = y
	goto g
h:
	e = z
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(e+c<<1))) = uint16(d)
	goto k
}
func Fn23427(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, p, b, c, q, r, i, e, j, k, s, l, t, u, f, n int32
	var v, w, x, y, z, g, A, B, C, D, E, F, d, G, o, H int32
	var I, J int32
	_ = I
	h = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	if l0 == l1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c != 0 {
		goto d
	}
e:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if z != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
g:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(E)
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(F)
b:
	m.G0 = b + 32
	return l0
d:
	q = *(*int32)(unsafe.Add(a, uint32(c)+52))
	Fn24872(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 0 < i {
		goto h
	}
i:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if v != 0 {
		goto j
	}
k:
	Fn24872(m, c)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		goto e
	}
a:
	return 0
h:
	e = h
	j = i
	k = h
l:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = *(*int32)(unsafe.Add(a, uint32(s+e)))
	if l != 0 {
		goto m
	}
	f = j
n:
	n = k + 1
	if n < f {
		e = e + 4
		j = f
		k = n
		goto l
	}
	goto i
m:
	Fn24872(m, l)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = u
	goto n
j:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn25407(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto k
c:
	d = b + 12
	G = 17
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(G)
	o = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(d))) = 23903124
	Fn23429(m, l0, b+12)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = Fn23435(m, b+12)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 23949056
	g = Fn25405(m, 64)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if g == 0 {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn23428(m, g, B, b+28)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 0 < D {
		goto c
	}
	goto g
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto c
}
func Fn23527(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, b, j, k, n, i, l, g, h, o, c, p, d, q, e int32
	_, _ = n, p
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 == 0 {
		goto g
	}
	b = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	j = 48
	k = l2 + j
	if base.B2i32(uint32((b-j)&65535) <= 9)&base.B2i32(uint32(b) < uint32(k)) != 0 {
		goto c
	}
	n = base.B2i32(uint32(l2) < 11)
	if uint32(l2) < 11 {
		goto d
	}
	if uint32(b) < 97 {
		goto d
	}
	if uint32(b) < uint32(l2+87) {
		goto c
	}
d:
	if uint32(l2) < 11 {
		goto e
	}
	if uint32(b) < 65 {
		goto e
	}
	if uint32(b) < uint32(l2+55) {
		goto c
	}
e:
	d = f + 2
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	e = base.B2i32(d == q)
a:
	return e
g:
	d = f + 2
	goto b
c:
	i = f + 2
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	l = *(*int32)(unsafe.Add(a, uint32(l3)))
	if l == i {
		goto h
	}
	g = 0
	h = f + 4
	if h == l {
		e = g
		goto a
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if o != l1 {
		e = g
		goto a
	}
	c = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if base.B2i32(uint32((c-48)&65535) <= 9)&base.B2i32(uint32(c) < uint32(k)) != 0 {
		d = h
		goto b
	}
	p = base.B2i32(uint32(l2) < 11)
	if uint32(l2) < 11 {
		goto f
	}
	if uint32(c) < 97 {
		goto f
	}
	if uint32(c) < uint32(l2+87) {
		d = h
		goto b
	}
f:
	if uint32(l2) < 11 {
		e = g
		goto a
	}
	if uint32(c) < 65 {
		e = g
		goto a
	}
	if uint32(l2+55) <= uint32(c) {
		e = g
		goto a
	}
	d = h
	goto b
h:
	return 1
}
func Fn24424(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var x, e, y, f, z, A, B, n, C, D, h, g, o, E, b, i int32
	var j, F, d, G, H, I, J, K, L, N, O, P, Q, R, S, T int32
	var c, U, V, k, W, p, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am int32
	var q, r, s, t, u, v, l, w int64
	var an float64
	_, _, _, _, _ = J, S, ae, ag, al
	x = m.G0
	e = x - 160
	m.G0 = e
	y = *(*int32)(unsafe.Add(a, uint32(l4)))
	if y <= 0 {
		goto f
	}
g:
	m.G0 = e + 160
	return l2
f:
	f = Fn23532(m, e+96, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn23569(m, f, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto h
	}
	Fn23549(m, f, 0, 4, l4)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn23569(m, f, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto i
	}
	c = Fn23916(m, l0+128, 1, l4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < V {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
b:
	al = Fn23530(m, f)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		goto g
	}
a:
	return 0
h:
	q = 0
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	h = C + D
	g = n + h - 1
	if 0 <= g {
		goto j
	}
	l = q
k:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if G&1 != 0 {
		goto l
	}
	w = l
m:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+60))
	J = m.T0[I].(func(*base.Module, int32, int64, int32, int32, int32) int32)(m, l0, w, l2, l3, l4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
j:
	o = 2
	r = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	b = g - h
	s = q
	i = g<<(uint(o)%32) - h<<(uint(o)%32)
	t = base.I64_extend_i32_u(g) + 1
n:
	if E&1 != 0 {
		goto o
	}
	if 15 < uint32(b) {
		d = 0
		goto c
	}
	d = base.I32_wrap_i64(int64(uint64(r)>>(uint(base.I64_extend_i32_u(i))%64))) & 15
c:
	u = base.I64_extend8_s(base.I64_extend_i32_u(d)) + s*10
	v = t - 1
	if 0 < v {
		b = b - 1
		s = u
		i = i - 4
		t = v
		goto n
	}
	l = u
	goto k
o:
	j = 0
	if b < j {
		d = j
		goto c
	}
	if n <= b {
		d = j
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.I32_wrap_i64(r)))))
	d = F
	goto c
l:
	w = 0 - l
	goto m
i:
	an = Fn23553(m, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+36))
	S = m.T0[R].(func(*base.Module, int32, float64, int32, int32, int32) int32)(m, l0, an, l2, l3, l4)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
d:
	if c == 0 {
		goto b
	}
	k = Fn23174(m, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	p = Fn25405(m, 64)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if p == 0 {
		goto p
	}
	Z = Fn23532(m, p, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn23195(m, k, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	ae = m.T0[ad].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c, k, l2, l3, l4)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
e:
	ag = Fn23181(m, k)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	m.T0[aj].(func(*base.Module, int32))(m, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
p:
	Y = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < Y {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto e
}
func Fn24431(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var H, I, o, c, d, g, e, J, h, K, f, p, q, i, r, s int32
	var t, u, v, w, x, L, j, y, k, b, z, N, A, O, B, l int32
	var P, n, C, D, Q, E, R, S, F, T, G, U int32
	H = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < H {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	o = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if o < 0 {
		goto d
	}
	c = o >> 5
e:
	d = c & (c >> 31)
	g = c - d
	e = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if e&1 != 0 {
		x = -1
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if e&2 != 0 {
		goto g
	}
	h = J
h:
	K = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e < 0 {
		goto i
	}
	f = e >> 5
j:
	if d < f {
		goto k
	}
	p = f
l:
	q = 0
	if q <= d {
		goto m
	}
	i = q
n:
	r = f - i
	if g < r {
		goto o
	}
	s = r
p:
	t = 0
	if t <= g {
		goto q
	}
	u = t
r:
	v = Fn26890(m, h+i<<1, u, 23933188, 2)
	a = m.M
	if v != 0 {
		goto s
	}
	w = -1
t:
	x = w
f:
	if x == 0 {
		goto u
	}
	L = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < L {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if j == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	if y != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
a:
	return l3
c:
	Fn24426(m, l0, l1, b, l3, l5)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto x
	}
	return l3
d:
	c = I
	goto e
g:
	h = l2 + 6
	goto h
i:
	f = K
	goto j
k:
	p = d
	goto l
m:
	i = p
	goto n
o:
	s = g
	goto p
q:
	u = s
	goto r
s:
	w = (v - h) >> 1
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	return l3
v:
	k = j + 4
	b = y
y:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	if z&1 != 0 {
		goto z
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if A&1 != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	B = base.I32_extend16_s(z)
	if B < 0 {
		goto A
	}
	l = B >> 5
B:
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	n = base.I32_extend16_s(A)
	if n < 0 {
		goto C
	}
	C = n >> 5
D:
	if l != C {
		goto b
	}
	D = b + 4
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if n&2 != 0 {
		goto E
	}
	E = Q
F:
	R = *(*int32)(unsafe.Add(a, uint32(D)+16))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(D)+4)))
	if S&2 != 0 {
		goto G
	}
	F = R
H:
	T = Fn27942(m, F, E, l<<1)
	a = m.M
	if T == 0 {
		goto c
	}
b:
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if G != 0 {
		k = k + 4
		b = G
		goto y
	}
	goto w
z:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if N&1 == 0 {
		goto b
	}
	goto c
A:
	l = O
	goto B
C:
	C = P
	goto D
E:
	E = l2 + 6
	goto F
G:
	F = b + 10
	goto H
x:
	return 0
}
func Fn24432(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var H, I, o, c, d, g, e, J, h, K, f, p, q, i, r, s int32
	var t, u, v, w, x, L, j, y, k, b, z, N, A, O, B, l int32
	var P, n, C, D, Q, E, R, S, F, T, G, U int32
	H = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < H {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	o = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if o < 0 {
		goto d
	}
	c = o >> 5
e:
	d = c & (c >> 31)
	g = c - d
	e = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if e&1 != 0 {
		x = -1
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if e&2 != 0 {
		goto g
	}
	h = J
h:
	K = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e < 0 {
		goto i
	}
	f = e >> 5
j:
	if d < f {
		goto k
	}
	p = f
l:
	q = 0
	if q <= d {
		goto m
	}
	i = q
n:
	r = f - i
	if g < r {
		goto o
	}
	s = r
p:
	t = 0
	if t <= g {
		goto q
	}
	u = t
r:
	v = Fn26890(m, h+i<<1, u, 23933188, 2)
	a = m.M
	if v != 0 {
		goto s
	}
	w = -1
t:
	x = w
f:
	if x == 0 {
		goto u
	}
	L = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < L {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if j == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	if y != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
a:
	return l3
c:
	Fn24429(m, l0, l1, b, l3, l5)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto x
	}
	return l3
d:
	c = I
	goto e
g:
	h = l2 + 6
	goto h
i:
	f = K
	goto j
k:
	p = d
	goto l
m:
	i = p
	goto n
o:
	s = g
	goto p
q:
	u = s
	goto r
s:
	w = (v - h) >> 1
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	return l3
v:
	k = j + 4
	b = y
y:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	if z&1 != 0 {
		goto z
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if A&1 != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	B = base.I32_extend16_s(z)
	if B < 0 {
		goto A
	}
	l = B >> 5
B:
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	n = base.I32_extend16_s(A)
	if n < 0 {
		goto C
	}
	C = n >> 5
D:
	if l != C {
		goto b
	}
	D = b + 4
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if n&2 != 0 {
		goto E
	}
	E = Q
F:
	R = *(*int32)(unsafe.Add(a, uint32(D)+16))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(D)+4)))
	if S&2 != 0 {
		goto G
	}
	F = R
H:
	T = Fn27942(m, F, E, l<<1)
	a = m.M
	if T == 0 {
		goto c
	}
b:
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if G != 0 {
		k = k + 4
		b = G
		goto y
	}
	goto w
z:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if N&1 == 0 {
		goto b
	}
	goto c
A:
	l = O
	goto B
C:
	C = P
	goto D
E:
	E = l2 + 6
	goto F
G:
	F = b + 10
	goto H
x:
	return 0
}
func Fn24481(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, G, H, I, J, j, K, k, L, l, d, N, e, n, o, O int32
	var p, P, Q, q, R, r, S, s, T, t, f, U, g, u, v, V int32
	var w, W, X, x, Y, y, z, A, B, Z, aa, C, D, h, ab, ac int32
	var E, F, i, ad, b int32
	c = 0
	G = Fn22987(m, l0, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto d
	}
	if G == 0 {
		b = c
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+228))
	if I != J {
		b = c
		goto a
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+100)))
	if j&1 != 0 {
		goto e
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+100)))
	if k&1 != 0 {
		b = c
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	l = base.I32_extend16_s(j)
	if l < 0 {
		goto f
	}
	d = l >> 5
g:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	e = base.I32_extend16_s(k)
	if e < 0 {
		goto h
	}
	n = e >> 5
i:
	if d != n {
		b = c
		goto a
	}
	o = l0 + 96
	O = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	if e&2 != 0 {
		goto j
	}
	p = O
k:
	P = *(*int32)(unsafe.Add(a, uint32(o)+16))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	if Q&2 != 0 {
		goto l
	}
	q = P
m:
	R = Fn27942(m, q, p, d<<1)
	a = m.M
	if base.B2i32(R == 0) == 0 {
		b = c
		goto a
	}
n:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+164)))
	if r&1 != 0 {
		goto o
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+164)))
	if s&1 != 0 {
		b = c
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	t = base.I32_extend16_s(r)
	if t < 0 {
		goto p
	}
	f = t >> 5
q:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+168))
	g = base.I32_extend16_s(s)
	if g < 0 {
		goto r
	}
	u = g >> 5
s:
	if f != u {
		b = c
		goto a
	}
	v = l0 + 160
	V = *(*int32)(unsafe.Add(a, uint32(l1)+176))
	if g&2 != 0 {
		goto t
	}
	w = V
u:
	W = *(*int32)(unsafe.Add(a, uint32(v)+16))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(v)+4)))
	if X&2 != 0 {
		goto v
	}
	x = W
w:
	Y = Fn27942(m, x, w, f<<1)
	a = m.M
	if base.B2i32(Y == 0) == 0 {
		b = c
		goto a
	}
x:
	y = 232
	z = l0 + y
	A = l1 + y
	B = 9355702
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	switch Z {
	case 0:
		h = B
		goto b
	case 1:
		goto y
	case 2:
		goto z
	default:
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return b
d:
	return 0
e:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+100)))
	if K&1 != 0 {
		goto n
	}
	b = c
	goto a
f:
	d = L
	goto g
h:
	n = N
	goto i
j:
	p = l1 + 102
	goto k
l:
	q = l0 + 102
	goto m
o:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+164)))
	if S&1 != 0 {
		goto x
	}
	b = c
	goto a
p:
	f = T
	goto q
r:
	u = U
	goto s
t:
	w = l1 + 166
	goto u
v:
	x = l0 + 166
	goto w
B:
	b = base.B2i32(ad == 0)
	goto a
c:
	ad = Fn27948(m, h, i)
	a = m.M
	goto B
C:
	i = l0 + 251
	goto c
b:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	switch ab {
	case 0:
		i = B
		goto c
	case 1:
		goto C
	case 2:
		goto D
	default:
		goto A
	}
y:
	h = l1 + 251
	goto b
z:
	aa = *(*int32)(unsafe.Add(a, uint32(A)+28))
	C = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if C != 0 {
		goto E
	}
	D = 9355702
F:
	h = D
	goto b
E:
	D = C
	goto F
D:
	ac = *(*int32)(unsafe.Add(a, uint32(z)+28))
	E = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if E != 0 {
		goto G
	}
	F = 9355702
H:
	i = F
	goto c
G:
	F = E
	goto H
}
func Fn24722(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, v, k, l, w, x, y, c, n, o, z, p, A, B, C, D int32
	var q, r, E, F, G, j, s, H, b, t, d, g, I, J, K, L int32
	var N, e, h, u, O, P, Q, R, S, T, U, i int32
	_, _ = O, Q
	f = 0
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f < v {
		i = f
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if k == 0 {
		i = f
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if w <= l {
		i = f
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(k+l<<2)))
	y = m.G0
	c = y - 80
	m.G0 = c
	n = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = n
	o = Fn26805(m, n, 9180643, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	p = Fn26792(m, o, 8546982, o, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn26782(m, p, x, c+76, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < D {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	b = c + 12
	t = 8
	d = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307284
	g = *(*int32)(unsafe.Add(a, uint32(c+t)))
	if g == 0 {
		goto h
	}
	if d < -1 {
		goto c
	}
	if 0&base.B2i32(d == -1) != 0 {
		goto c
	}
	if d == -1 {
		goto i
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(g+d<<1))))
	if J != 0 {
		goto c
	}
	e = d
	h = 8
e:
	if e <= 1023 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	u = h | -32
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 1
f:
	O = Fn26654(m, l0+4, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn26647(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = S
d:
	Fn26767(m, p)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.G0 = c + 80
	U = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = U + 1
	i = l0 + 4
b:
	return i
a:
	return 0
g:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	if q&1 != 0 {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = base.I32_extend16_s(q)
	if j < 0 {
		goto m
	}
	s = j >> 5
n:
	if s == 0 {
		goto d
	}
	H = j & 30
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(H)
	goto d
l:
	r = l0 + 4
	E = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if E&1 != 0 {
		goto o
	}
p:
	goto d
o:
	F = 2
	*(*uint16)(unsafe.Add(a, uint32(r)+4)) = uint16(F)
	goto p
m:
	s = G
	goto n
h:
	I = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(I)
	goto f
i:
	if d != -1 {
		e = d
		h = 8
		goto e
	}
	L = Fn26892(m, g)
	a = m.M
	N = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	e = L
	h = N
	goto e
c:
	K = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(K)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	goto f
j:
	u = h&31 | e<<5
	goto k
}
func Fn24947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, b, l, s, t, u, v, g, w, x, h, y, z, A, B, C int32
	var D, E, F, i, n, G, e, c, H, d, I, j, J, f, K, o int32
	var p, L, q, N, O, k int32
	_, _, _ = B, E, N
	r = m.G0
	b = r - 80
	m.G0 = b
	l = -1
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < s {
		k = l
		goto c
	}
	if l1 == 0 {
		goto h
	}
	if 0 <= l2 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	k = l
c:
	m.G0 = b + 80
	return k
d:
	if l0 == 0 {
		goto e
	}
	g = Fn12103(m, l0, 23891244, 23937848, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if g != 0 {
		goto k
	}
	h = Fn12103(m, l0, 23891244, 23933896, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if h == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+116))
	B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, h, b+16, l3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	i = b + 16
	n = b + 12
	G = *(*int32)(unsafe.Add(a, uint32(i)+8))
	e = int32(*(*int16)(unsafe.Add(a, uint32(i)+4)))
	if e < 0 {
		goto m
	}
	c = e >> 5
n:
	H = *(*int32)(unsafe.Add(a, uint32(l3)))
	if H <= 0 {
		goto o
	}
	o = c
p:
	p = o
q:
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	q = p
r:
	N = Fn26647(m, b+16)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	k = q
	goto c
i:
	u = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24307284
	Fn26681(m, b+16, l1, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto d
h:
	if l2 != 0 {
		goto j
	}
	t = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24307284
	goto d
a:
	return 0
s:
	D = *(*int32)(unsafe.Add(a, uint32(x)+120))
	E = m.T0[D].(func(*base.Module, int32, int32) int32)(m, g, b+16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto l
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	q = -1
	goto r
k:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	goto s
m:
	c = G
	goto n
o:
	if l2 < 0 {
		goto f
	}
	if e&1 != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	if l2 == 0 {
		goto g
	}
	if d != 0 {
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	p = c
	goto q
g:
	if c <= 0 {
		f = d
		goto b
	}
	if l2 < c {
		f = d
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if e&2 != 0 {
		goto t
	}
	j = I
u:
	if j == d {
		f = d
		goto b
	}
	Fn26902(m, d, j, c)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	f = J
b:
	K = Fn26906(m, f, l2, c, l3)
	a = m.M
	o = K
	goto p
t:
	j = b + 22
	goto u
}
func Fn25112(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, j, C, g, aa, D, k, b, h, l, n, ab, o, E, p, F int32
	var ac, q, i, G, H, r, I, J, K, d, ad, L, s, ae, e, af int32
	var t, u, N, O, v, P, w, Q, R, S, T, U, f, V, x, y int32
	var z, ag, ah, W, X, A, Y, B, ai, aj, c int32
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	j = int32(*(*int16)(unsafe.Add(a, uint32(l1)+24)))
	if j < 0 {
		goto e
	}
	C = j >> 5
f:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	k = base.I32_extend16_s(D)
	if k < 0 {
		goto g
	}
	b = k >> 5
h:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if D&1 != 0 {
		goto i
	}
	l = l1 + 20
	n = g - h
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if k&2 != 0 {
		goto j
	}
	o = ab
k:
	E = 0
	if E < b {
		goto l
	}
	p = E
m:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	if F&1 != 0 {
		f = 255
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)+8))
	q = base.I32_extend16_s(F)
	if q < 0 {
		goto n
	}
	i = q >> 5
o:
	if n < i {
		goto p
	}
	G = i
q:
	H = 0
	if H <= n {
		goto r
	}
	r = H
s:
	I = i - r
	if b < I {
		goto t
	}
	J = I
u:
	K = 0
	if K <= b {
		goto v
	}
	d = K
w:
	if o == 0 {
		goto x
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)+16))
	L = b & (b >> 31) << 1
	s = o + L
	if p < 0 {
		goto y
	}
	e = p
z:
	af = base.B2i32(d < e)
	t = base.B2i32(e < d) - af
	if d < e {
		goto A
	}
	u = e
B:
	if u <= 0 {
		f = t
		goto b
	}
	if q&2 != 0 {
		goto C
	}
	N = ad
D:
	O = r<<1 + N
	if O == s {
		f = t
		goto b
	}
	v = O
	P = u + 1
	w = s
E:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if Q == R {
		goto F
	}
	f = int32(uint32(Q-R)>>15) | 1
b:
	V = base.I32_extend8_s(f)
G:
	x = V
H:
	y = C - g
	z = b - h
	if g != h {
		goto c
	}
	if z != y {
		goto c
	}
	if x != 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if ah < ag {
		goto c
	}
	W = 1
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+100)))
	if X == A {
		c = W
		goto a
	}
	if X&3 == 0 {
		c = W
		goto a
	}
	Y = 0
	if A&1 == Y {
		c = Y
		goto a
	}
	return int32(uint32(A&2) >> 1)
e:
	C = Z
	goto f
g:
	b = aa
	goto h
i:
	x = (j ^ -1) & 1
	goto H
j:
	o = l0 + 26
	goto k
l:
	p = b
	goto m
n:
	i = ac
	goto o
p:
	G = n
	goto q
r:
	r = G
	goto s
t:
	J = b
	goto u
v:
	d = J
	goto w
x:
	V = base.I32_extend8_s(base.B2i32(d != 0))
	goto G
y:
	ae = Fn26892(m, s+L)
	a = m.M
	e = ae
	goto z
A:
	u = d
	goto B
C:
	N = l1 + 26
	goto D
F:
	S = 2
	T = 1
	U = P - T
	if T < U {
		v = v + S
		P = U
		w = w + S
		goto E
	}
	f = t
	goto b
a:
	return c
c:
	B = 0
	if g < h {
		c = B
		goto a
	}
	if y <= z {
		goto I
	}
d:
	c = base.B2i32(x == 0)
	goto a
I:
	if z != y {
		c = B
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if aj < ai {
		c = B
		goto a
	}
	goto d
	goto d
}
func Fn25389(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, u, v, w, x, h, i, y, d, j, z, A, B, C, e, k int32
	var D, l, n, E, F, o, G, f, p, H, I, b, g, q, J, r int32
	var K, s, t, L, N, O int32
	_, _, _ = w, E, N
	c = l1 + 92
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+68)))
	if u != 0 {
		goto c
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+96)))
	if h&1 != 0 {
		goto d
	}
	i = h & 30
e:
	*(*uint16)(unsafe.Add(a, uint32(l1)+96)) = uint16(i)
	y = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if 0 < y {
		goto f
	}
g:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if 0 < f {
		goto h
	}
b:
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+68)) = uint8(L)
i:
	N = Fn26640(m, l0, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return
c:
	Fn26629(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn26640(m, l0, c)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		return
	}
a:
	return
d:
	i = 2
	goto e
f:
	d = 0
	j = 0
j:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	A = *(*int32)(unsafe.Add(a, uint32(z+d)))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	C = *(*int32)(unsafe.Add(a, uint32(B+d)))
	e = A + C<<6
	k = 0
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if l < k {
		goto k
	}
	n = l >> 5
l:
	E = Fn26686(m, c, e, k, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = j + 1
	G = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if o < G {
		d = d + 4
		j = o
		goto j
	}
	goto g
k:
	n = D
	goto l
h:
	p = f<<2 - 4
	H = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	b = p + H
	g = I + p
	q = f + 1
m:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	r = J + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if r < K {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	s = 4
	t = q - 1
	if 2 <= uint32(t) {
		b = b - s
		g = g - s
		q = t
		goto m
	}
	goto b
	goto b
}
func Fn25830(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, l, n, f, g, b, e, c, o, p, q, h, r, s, t, u int32
	var v, w, x, y, z, d, A, B, C, i, D, E, F, G, H, I int32
	var J, K, L, j, N int32
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < n {
		goto b
	}
	if l2 <= 3500 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 31
b:
	N = m.G0
	m.G0 = N + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = 3501
	if l2 <= f {
		goto g
	}
	g = l2
h:
	b = l0
	e = l2
i:
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o == 0 {
		goto j
	}
	Fn25830(m, c, l1, e+1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if A == 0 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < L {
		goto b
	}
	j = e + 1
	if g != j {
		b = d
		e = j
		goto i
	}
	goto f
g:
	g = f
	goto h
j:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	h = Fn25828(m, q, l1, e+1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s <= 0 {
		goto l
	}
	w = Fn25826(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn24872(m, w)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		goto b
	}
a:
	return
l:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b
	t = Fn25826(m, c)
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
	goto c
k:
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	i = Fn25828(m, C, l1, e+1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < E {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b
	I = Fn25826(m, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn24872(m, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
m:
	F = Fn25826(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn24872(m, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn26006(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, n, e, f, w, x, c, b, g, h, y, o, i, z, p, q int32
	var j, r, A, B, C, s, k, D, E, l, t, u, F, d, G, H int32
	var I int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+492))
	n = l0 + v<<4
	e = n + 496
	f = int32(*(*uint16)(unsafe.Add(a, uint32(n+502))))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	if f < w {
		goto b
	}
	c = f * 48
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if g == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if c <= o {
		goto d
	}
	i = Fn25406(m, g, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if i == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i
	p = i
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	q = c
	j = p
g:
	r = l0 + 4
	A = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	if r == A {
		goto h
	}
	s = q
	k = j
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+484)) = k
	D = base.I32_div_u_s(s, int32(24))
	*(*int32)(unsafe.Add(a, uint32(l0)+488)) = D
	E = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	l = E
	t = k
j:
	u = 1
	F = l + u
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(F)
	d = t + l*24
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = G
	H = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(H)
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I
	return u
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	l = f
	t = x
	goto j
c:
	h = Fn25405(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h
	if h != 0 {
		p = h
		goto f
	}
	return 0
a:
	return 0
d:
	q = o
	j = g
	goto g
e:
	return 0
h:
	base.MemoryCopy(m, j, r, int32(480))
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	s = C
	k = B
	goto i
}
func Fn26055(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, k, e, l, n, o, c, f, g, h, a, i, j int32
	d = -1
	if 34 < uint32((l1-2)&255) {
		a = d
		goto a
	}
	if uint32(l0) <= 55295 {
		goto d
	}
	if uint32(l0) <= 65535 {
		goto e
	}
	if 1114111 < uint32(l0) {
		c = 4756
		goto b
	}
	n = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[138]))))
	o = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(l0)>>4)&126+n<<1)+uint32(_consts[137]))))
	c = l0&31 + o<<2
b:
	f = int32(*(*uint16)(unsafe.Add(b, uint32(c<<1)+uint32(_consts[137]))))
	if 703 < uint32(f) {
		goto c
	}
	g = int32(uint32(f) >> 6)
	if g == 0 {
		goto c
	}
	a = g - 1
a:
	i = base.I32_extend8_s(a)
	if l1 <= i {
		goto f
	}
	j = i
g:
	return j
c:
	if uint32(l0-97) <= 25 {
		a = l0 - 87
		goto a
	}
	if uint32(l0-65) <= 25 {
		a = l0 - 55
		goto a
	}
	if uint32(l0-65345) <= 25 {
		a = l0 - 55
		goto a
	}
	if 26 <= uint32(l0-65313) {
		goto h
	}
	h = l0 - 23
i:
	a = h
	goto a
d:
	k = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[137]))))
	c = l0&31 + k<<2
	goto b
e:
	if uint32(l0) < 56320 {
		goto j
	}
	e = 0
k:
	l = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(l0)>>4)&268435454+e)+uint32(_consts[137]))))
	c = l0&31 + l<<2
	goto b
j:
	e = 640
	goto k
h:
	h = -1
	goto i
f:
	j = d
	goto g
}
func Fn26085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var v, d, b, O, P, i, Q, j, w, R, x, S, f, k, l, T int32
	var e, U, y, n, g, z, A, o, B, C, D, p, E, q, r, V int32
	var W, F, X, s, h, Y, G, c, H, I, Z, J, t, K, aa, L int32
	var N, u, ab, ac int32
	_, _ = V, ab
	v = m.G0
	d = v + -64
	m.G0 = d
	b = Fn25405(m, 32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
f:
	m.G0 = d - -64
	return b
a:
	return 0
e:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	i = *(*int32)(unsafe.Add(a, uint32(P+l1<<3)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if j < 0 {
		goto g
	}
	w = j >> 5
h:
	if uint32(i) < uint32(w) {
		goto i
	}
	f = 65535
j:
	k = l0 + 8
	l = i + 1
	T = m.G0
	e = T - 16
	m.G0 = e
	U = *(*int32)(unsafe.Add(a, uint32(k)+8))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	n = base.I32_extend16_s(y)
	if n < 0 {
		goto k
	}
	g = n >> 5
l:
	if l < g {
		goto m
	}
	z = g
n:
	A = 0
	if A <= l {
		goto o
	}
	o = A
p:
	if y&17 == 0 {
		goto q
	}
r:
	q = -2
	r = l0 + 14
b:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = r + o<<1
	V = Fn26636(m, d, 0, e+12, q)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = W
	m.G0 = e + 16
	F = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if F&17 != 0 {
		s = 0
		goto c
	}
	if F&2 != 0 {
		goto s
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	s = X
c:
	h = s + l2<<1
	if l4 != 0 {
		goto t
	}
	G = 0
u:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	c = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = 24277480
	H = l3*37 + G + 298634171
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	if h == c {
		u = c
		goto d
	}
	I = 32
	Z = base.I32_div_s(l3-I, I)
	if l3 <= 0 {
		u = c
		goto d
	}
	J = 1
	t = h
	K = c
v:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	L = aa + K*37
	N = t + (Z<<(uint(J)%32) + 2)
	if uint32(N) < uint32(h+l3<<(uint(J)%32)) {
		t = N
		K = L
		goto v
	}
	u = L
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + H*37
	ab = Fn26647(m, d)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto f
g:
	w = Q
	goto h
i:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if j&2 != 0 {
		goto w
	}
	x = R
x:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1+x))))
	f = S
	goto j
w:
	x = l0 + 14
	goto x
k:
	g = U
	goto l
m:
	z = l
	goto n
o:
	o = z
	goto p
q:
	B = g - o
	if f < B {
		goto y
	}
	C = B
z:
	D = 0
	if D <= f {
		goto A
	}
	p = D
B:
	if n&2 != 0 {
		goto C
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if E != 0 {
		q = p
		r = E
		goto b
	}
	goto r
y:
	C = f
	goto z
A:
	p = C
	goto B
C:
	q = p
	r = l0 + 14
	goto b
s:
	s = v + -58
	goto c
t:
	Y = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	G = Y
	goto u
}
func Fn26154(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, p, q, r, g, s, t, i, j, u, c, v, e, k, l, w int32
	var x, y, b, z, d, A, B, n, C, D, E, F, o, G, H, f int32
	h = 0
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h < p {
		f = h
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = Fn26350(m, q, 24280936, r, 17883, 0, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < t {
		f = h
		goto c
	}
	i = 0
	if g == i {
		c = i
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if j == 0 {
		c = i
		goto d
	}
	u = Fn26336(m, j)
	a = m.M
	c = u + j
d:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < v {
		goto e
	}
	e = 13
	k = int32(*(*int8)(unsafe.Add(a, uint32(c)+69)))
	if 33 < uint32(k&65534) {
		d = e
		goto b
	}
	if int64(1)<<(uint(base.I64_extend_i32_u(k))%64)&515 != 0 {
		d = e
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[139])))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	if w == 0 {
		d = e
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if x != 1 {
		d = e
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y != 100 {
		d = e
		goto b
	}
	b = Fn25405(m, 228)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if b != 0 {
		goto f
	}
	d = 7
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
e:
	Fn26356(m, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = 0
c:
	return f
a:
	return 0
f:
	base.MemoryCopy(m, b, l, int32(228))
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	B = *(*int32)(unsafe.Add(a, uint32(b)+20))
	n = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if n != 0 {
		goto g
	}
	o = b
h:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	if G <= 0 {
		f = o
		goto c
	}
	goto e
g:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	m.T0[n].(func(*base.Module, int32, int32, int32, int32))(m, b, l0, c+C, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 0 {
		f = b
		goto c
	}
	Fn25407(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = 0
	goto h
}
func Fn26200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, k, G, f, g, b, l, H, i, I, J, j, K, L, s, N int32
	var t, u, O, v, w, n, x, y, z, A, B, e, P, C, c, h int32
	var Q, o, R, S, D, p, T, U, E, q, F, V, r int32
	d = l1
	k = 0
	G = m.G0
	f = G - 16
	m.G0 = f
	g = *(*int32)(unsafe.Add(a, uint32(l0+d<<2)))
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	l = f + 12
	if 65536 <= b {
		goto h
	}
i:
	i = *(*int32)(unsafe.Add(a, uint32(g)+52))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g)+200)))
	switch I {
	case 0:
		goto j
	case 1:
		goto k
	default:
		B = -1
	}
l:
	e = B
c:
	if 0 < e {
		goto m
	}
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(d+l5))) = uint8(V)
	r = k
d:
	m.G0 = f + 16
	return r
a:
	y = *(*int32)(unsafe.Add(a, uint32(g)+224))
	if y == 0 {
		goto n
	}
	z = Fn26182(m, y, b, l, k)
	a = m.M
	A = z >> 31
	B = z ^ A - A
	goto l
h:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+201)))
	if H&1 == 0 {
		goto a
	}
	goto i
k:
	N = *(*int32)(unsafe.Add(a, uint32(g)+188))
	t = 2
	u = 1
	O = int32(*(*uint16)(unsafe.Add(a, uint32(i+b>>10<<(uint(u)%32)))))
	v = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(b)>>(uint(t)%32))&252+O<<(uint(t)%32))))
	w = b & 15
	n = int32(*(*uint16)(unsafe.Add(a, uint32(N+v<<5&2097120+w<<(uint(u)%32)))))
	if int32(uint32(v)>>(uint(w)%32))&65536 == 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if uint32(n) < 256 {
		goto q
	}
	x = 2
r:
	e = x
	goto c
j:
	J = *(*int32)(unsafe.Add(a, uint32(g)+188))
	j = 1
	K = int32(*(*uint16)(unsafe.Add(a, uint32(i+b>>10<<(uint(j)%32)))))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(i+int32(uint32(b)>>3)&126+K<<(uint(j)%32)))))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(J+b&15<<(uint(j)%32)+L<<(uint(j)%32)))))
	if uint32(s&65535) < 3072 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = s & 255
	e = 1
	goto c
o:
	if uint32(b-57344) < 6400 {
		goto s
	}
	if 131071 < uint32(b-983040) {
		goto a
	}
s:
	if n == 0 {
		goto a
	}
	goto p
q:
	x = 1
	goto r
n:
	e = 0
	goto c
m:
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(d)
	if d == 0 {
		c = l2
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if P == d {
		c = l2
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(d)
	C = l2 + 1
	if uint32(d) < 16 {
		c = C
		goto b
	}
	if e != 1 {
		c = C
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(l2)+1)) = uint8(d)
	c = l2 + 2
b:
	h = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if e == 1 {
		goto t
	}
u:
	switch e - 1 {
	case 0:
		E = h
		q = c
		goto e
	case 1:
		D = h
		p = c
		goto f
	case 2:
		o = c
		goto g
	case 3:
		goto v
	default:
		F = c
	}
w:
	r = F - l2
	goto d
t:
	if h&(int32(224)<<(uint(e<<3-8)%32)) == 0 {
		r = k
		goto d
	}
	goto u
e:
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(E)
	F = q + 1
	goto w
f:
	T = int32(uint32(D) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(T)
	U = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = U
	q = p + 1
	goto e
g:
	R = int32(uint32(h) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(R)
	S = *(*int32)(unsafe.Add(a, uint32(f)+12))
	D = S
	p = o + 1
	goto f
v:
	Q = int32(uint32(h) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(Q)
	o = c + 1
	goto g
}
func Fn26348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var g, o, b, c, p, j, q, k, l, r, s, t, d, u, v, w int32
	var x, e, y, z, A, B, h, C, i, n, D, f, E, F, G, H int32
	var I, J, K, L, N int32
	var O int64
	g = 0
	o = m.G0
	b = o - 224
	m.G0 = b
	c = Fn26341(m, b, l1, l0, l3, l2, g, l9)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	j = Fn26342(m, c, l9)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if j == 0 {
		f = g
		goto b
	}
	k = j
	l = g
f:
	r = Fn26475(m, b+196, k, l9)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto g
	}
	i = l
h:
	n = Fn26342(m, c, l9)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if n != 0 {
		k = n
		l = i
		goto f
	}
	f = i
b:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	if E != 0 {
		goto i
	}
j:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	if H != 0 {
		goto k
	}
l:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if K != 0 {
		goto m
	}
d:
	m.G0 = b + 224
	return f
a:
	return 0
g:
	t = *(*int32)(unsafe.Add(a, uint32(l9)))
	if 0 < t {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+200))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if u != 218 {
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if v != 39 {
		goto c
	}
	if l6 != 0 {
		goto n
	}
o:
	e = Fn26355(m, l9)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l9)))
	if !(0 < z) {
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
		A = *(*int32)(unsafe.Add(a, uint32(b)+212))
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
		O = *(*int64)(unsafe.Add(a, uint32(b)+216))
		*(*int64)(unsafe.Add(a, uint32(e)+20)) = O
		f = e
		goto b
	}
e:
	Fn26356(m, b+196)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = 0
	C = *(*int32)(unsafe.Add(a, uint32(l9)))
	if h < C {
		f = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l8))) = 3
	i = h
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 3
	goto e
n:
	w = m.T0[l6].(func(*base.Module, int32, int32, int32, int32) int32)(m, l7, l4, l5, d+4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto c
	}
	goto o
i:
	F = *(*int32)(unsafe.Add(a, uint32(c)+136))
	Fn25407(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto j
k:
	I = *(*int32)(unsafe.Add(a, uint32(c)+80))
	Fn25407(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto l
m:
	L = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Fn25407(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn26457(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, r, c, f, s, k, g, l, n, t, u, v, w, x, d int32
	var y, z, e, h, A, B, C, o, D, i int32
	var p, q int64
	j = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == r {
		goto e
	}
f:
	d = Fn25405(m, 4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	q = int64(uint64(p) >> 32)
	if q == 0 {
		goto b
	}
	Fn24872(m, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = base.I32_wrap_i64(q)
	h = Fn25405(m, e+1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h == 0 {
		goto b
	}
	if e != 0 {
		goto g
	}
h:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(B+e))) = uint8(C)
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = o + 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(D+o<<2))) = d
	i = d
c:
	return i
e:
	if b == 8 {
		goto i
	}
	c = b << 1
j:
	if c <= 0 {
		i = j
		goto c
	}
	f = Fn25405(m, c<<2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if f == 0 {
		i = j
		goto c
	}
	if b <= 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b < k {
		goto k
	}
	g = k
l:
	if g < c {
		goto m
	}
	l = c
n:
	n = l << 2
	if n == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, f, t, n)
d:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if u != 0 {
		goto o
	}
p:
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	goto f
i:
	c = 32
	goto j
a:
	return 0
k:
	g = b
	goto l
m:
	l = g
	goto n
o:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn25407(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto p
g:
	base.MemoryCopy(m, h, base.I32_wrap_i64(p), e)
	goto h
}
func Fn26464(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, x, e, a, c, y, o, z, i, f, p, A, B, q, r, s int32
	var t, d, j, u, C, k, v, g, D, E, l, w, n int32
	h = 0
	if l1 < h {
		goto e
	}
	e = l1
f:
	if e <= 0 {
		n = h
		goto a
	}
	a = h
	c = l0
b:
	y = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if y == 45 {
		goto g
	}
	if a != 0 {
		goto h
	}
	d = c
i:
	j = c + 1
	if j-l0 < e {
		a = d
		c = j
		goto b
	}
	u = j - d
	if u < 0 {
		goto j
	}
	k = u
k:
	if 6 < uint32(k-2) {
		goto l
	}
	v = k
	g = d
m:
	D = int32(*(*int8)(unsafe.Add(b, uint32(g))))
	if uint32((D&223-65)&255) < 26 {
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if uint32((E-48)&255) <= 9 {
		goto c
	}
	return 0
e:
	x = Fn27955(m, l0)
	b = m.M
	e = x
	goto f
a:
	return n
g:
	if a == 0 {
		goto n
	}
	o = c - a
	if o < 0 {
		goto o
	}
	i = o
p:
	if 6 < uint32(i-2) {
		goto q
	}
	f = a
	p = i
r:
	A = int32(*(*int8)(unsafe.Add(b, uint32(f))))
	if base.B2i32(uint32((A&223-65)&255) < 26) == 0 {
		goto s
	}
t:
	q = 1
	r = p - q
	if r != 0 {
		f = f + q
		p = r
		goto r
	}
	s = 0
	t = c + 1
	if t-l0 < e {
		a = s
		c = t
		goto b
	}
	n = s
	goto a
n:
	return 0
o:
	z = Fn27955(m, a)
	b = m.M
	i = z
	goto p
q:
	return 0
u:
	return 0
s:
	B = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if 9 < uint32((B-48)&255) {
		goto u
	}
	goto t
h:
	d = a
	goto i
j:
	C = Fn27955(m, d)
	b = m.M
	k = C
	goto k
l:
	return 0
d:
	n = l
	goto a
c:
	l = 1
	w = v - l
	if w != 0 {
		v = w
		g = g + l
		goto m
	}
	goto d
	goto d
}
func Fn26465(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, x, e, a, c, y, o, z, i, f, p, A, B, q, r, s int32
	var t, d, j, u, C, k, v, g, D, E, l, w, n int32
	h = 0
	if l1 < h {
		goto e
	}
	e = l1
f:
	if e <= 0 {
		n = h
		goto a
	}
	a = h
	c = l0
b:
	y = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if y == 45 {
		goto g
	}
	if a != 0 {
		goto h
	}
	d = c
i:
	j = c + 1
	if j-l0 < e {
		a = d
		c = j
		goto b
	}
	u = j - d
	if u < 0 {
		goto j
	}
	k = u
k:
	if 7 < uint32(k-1) {
		goto l
	}
	v = k
	g = d
m:
	D = int32(*(*int8)(unsafe.Add(b, uint32(g))))
	if uint32((D&223-65)&255) < 26 {
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if uint32((E-48)&255) <= 9 {
		goto c
	}
	return 0
e:
	x = Fn27955(m, l0)
	b = m.M
	e = x
	goto f
a:
	return n
g:
	if a == 0 {
		goto n
	}
	o = c - a
	if o < 0 {
		goto o
	}
	i = o
p:
	if 7 < uint32(i-1) {
		goto q
	}
	f = a
	p = i
r:
	A = int32(*(*int8)(unsafe.Add(b, uint32(f))))
	if base.B2i32(uint32((A&223-65)&255) < 26) == 0 {
		goto s
	}
t:
	q = 1
	r = p - q
	if r != 0 {
		f = f + q
		p = r
		goto r
	}
	s = 0
	t = c + 1
	if t-l0 < e {
		a = s
		c = t
		goto b
	}
	n = s
	goto a
n:
	return 0
o:
	z = Fn27955(m, a)
	b = m.M
	i = z
	goto p
q:
	return 0
u:
	return 0
s:
	B = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if 9 < uint32((B-48)&255) {
		goto u
	}
	goto t
h:
	d = a
	goto i
j:
	C = Fn27955(m, d)
	b = m.M
	k = C
	goto k
l:
	return 0
d:
	n = l
	goto a
c:
	l = 1
	w = v - l
	if w != 0 {
		v = w
		g = g + l
		goto m
	}
	goto d
	goto d
}
func Fn26466(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, x, e, a, c, y, o, z, i, f, p, A, B, q, r, s int32
	var t, d, j, u, C, k, v, g, D, E, l, w, n int32
	h = 0
	if l1 < h {
		goto e
	}
	e = l1
f:
	if e <= 0 {
		n = h
		goto a
	}
	a = h
	c = l0
b:
	y = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if y == 45 {
		goto g
	}
	if a != 0 {
		goto h
	}
	d = c
i:
	j = c + 1
	if j-l0 < e {
		a = d
		c = j
		goto b
	}
	u = j - d
	if u < 0 {
		goto j
	}
	k = u
k:
	if 5 < uint32(k-3) {
		goto l
	}
	v = k
	g = d
m:
	D = int32(*(*int8)(unsafe.Add(b, uint32(g))))
	if uint32((D&223-65)&255) < 26 {
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if uint32((E-48)&255) <= 9 {
		goto c
	}
	return 0
e:
	x = Fn27955(m, l0)
	b = m.M
	e = x
	goto f
a:
	return n
g:
	if a == 0 {
		goto n
	}
	o = c - a
	if o < 0 {
		goto o
	}
	i = o
p:
	if 5 < uint32(i-3) {
		goto q
	}
	f = a
	p = i
r:
	A = int32(*(*int8)(unsafe.Add(b, uint32(f))))
	if base.B2i32(uint32((A&223-65)&255) < 26) == 0 {
		goto s
	}
t:
	q = 1
	r = p - q
	if r != 0 {
		f = f + q
		p = r
		goto r
	}
	s = 0
	t = c + 1
	if t-l0 < e {
		a = s
		c = t
		goto b
	}
	n = s
	goto a
n:
	return 0
o:
	z = Fn27955(m, a)
	b = m.M
	i = z
	goto p
q:
	return 0
u:
	return 0
s:
	B = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if 9 < uint32((B-48)&255) {
		goto u
	}
	goto t
h:
	d = a
	goto i
j:
	C = Fn27955(m, d)
	b = m.M
	k = C
	goto k
l:
	return 0
d:
	n = l
	goto a
c:
	l = 1
	w = v - l
	if w != 0 {
		v = w
		g = g + l
		goto m
	}
	goto d
	goto d
}
func Fn26481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, q, f, g, b, h, i, r, c, s, j, k, t, d, e, u int32
	var v, w, l, n, x, y, o int32
	p = *(*int32)(unsafe.Add(a, uint32(l3)))
	if p <= 0 {
		goto c
	}
d:
	return
c:
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	if q <= 0 {
		goto e
	}
f:
	goto d
e:
	if 1114112 <= uint32(l1) {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f <= l1 {
		goto h
	}
i:
	n = Fn26482(m, l0, int32(uint32(l1)>>4))
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if 0 <= n {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
b:
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
j:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = 2
	*(*int32)(unsafe.Add(a, uint32(y+n<<(uint(o)%32)+l1&15<<(uint(o)%32)))) = l2
	goto b
h:
	g = 4
	b = f >> (uint(g) % 32)
	h = (l1 + 512) & 4193792
	i = int32(uint32(h) >> (uint(g) % 32))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if r < i {
		goto l
	}
m:
	d = b
	e = b << 2
n:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+d+52))) = uint8(u)
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(v+e))) = w
	l = d + 1
	if l < i {
		d = l
		e = e + 4
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = h
	goto i
l:
	c = Fn25405(m, 278528)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 0 {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = b << 2
	if k != 0 {
		goto o
	}
p:
	Fn25407(m, j)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 69632
		*(*int32)(unsafe.Add(a, uint32(l0))) = c
		goto m
	}
a:
	return
o:
	base.MemoryCopy(m, c, j, k)
	goto p
}
func Fn26823(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, o, e, c, f, j, p, q, b, d, g, k, r, s, t, u int32
	var v, h, w, l, n int32
	i = 0
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o <= i {
		goto a
	}
	n = i
b:
	return n
a:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c&-268435456 == 1610612736 {
		goto c
	}
	if uint32(c) <= 268435455 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 17
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	n = l
	goto b
c:
	f = c & 268435455
	j = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if f < j {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b = q + (f-j)<<1
f:
	d = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if d&64512 != 56320 {
		goto g
	}
	if uint32(d) <= 57326 {
		goto h
	}
	if uint32(d) <= 57342 {
		goto i
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = t | u<<16
	return b + 6
e:
	p = *(*int32)(unsafe.Add(a, uint32(e)+24))
	b = p + f<<1
	goto f
g:
	g = 0
j:
	k = g + 2
	r = int32(*(*uint16)(unsafe.Add(a, uint32(b+g))))
	if r != 0 {
		g = k
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = (k - 2) >> 1
	return b
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d & 1023
	return b + 2
i:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = s | d<<16 + 537985024
	return b + 4
d:
	if c != 0 {
		goto k
	}
	h = 24325648
l:
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	return h + 4
k:
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = v + c<<2
	goto l
}
func Fn26891(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, j, e, k, l, f, n, o, p, q, b, r, d, u, s int32
	var v, g, t, c int32
	if l1&63488 != 55296 {
		goto e
	}
	if l0 == 0 {
		goto f
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if l == 0 {
		goto g
	}
	f = l0 + 2
	if l1 == l {
		goto h
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if o != 0 {
		p = o
		goto b
	}
	return 0
a:
	return c
e:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if h == l1 {
		c = l0
		goto a
	}
	i = l0
	j = h
i:
	if j == 0 {
		goto j
	}
	e = i + 2
	k = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if k != l1 {
		i = e
		j = k
		goto i
	}
	c = e
	goto a
j:
	return 0
f:
	return 0
g:
	return 0
b:
	q = l1 & 56320
	b = l0
	r = p
	d = f
k:
	if l1 != r {
		goto c
	}
	if base.B2i32(q == 55296) == 0 {
		goto l
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(b+4))))
	if s&64512 == 56320 {
		g = s
		goto d
	}
	c = b + 2
	goto a
h:
	if l1&56320 != 55296 {
		c = l0
		goto a
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if n&64512 != 56320 {
		c = l0
		goto a
	}
	p = n
	goto b
m:
	return 0
d:
	t = 2
	if g != 0 {
		b = b + t
		r = g
		d = d + t
		goto k
	}
	goto m
c:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b+4))))
	g = v
	goto d
l:
	if q != 56320 {
		goto n
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if u&64512 == 55296 {
		goto c
	}
	return d
n:
	return d
}
func Fn26951(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, n, o, p, h, q, r, c, s, i, t, u, b, v, w, e int32
	var j, x, y, z, A, B, d, f, C int32
	var k, D, E, F, l int64
	g = 0
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < g {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < p {
		d = g
		goto b
	}
	if l2 != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+32))
	c = m.T0[r].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = 0
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	if i < t {
		d = i
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < u {
		goto f
	}
	b = Fn26926(m, l0, 64, l3)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < w {
		d = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 24328536
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	k = -1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	D = int64(*(*int32)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e + 32
	j = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if j <= x {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	z = *(*int32)(unsafe.Add(a, uint32(y)+40))
	F = m.T0[z].(func(*base.Module, int32) int64)(m, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = F
h:
	Fn26919(m, b, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	d = b
b:
	f = d
c:
	C = m.G0
	m.G0 = C + 32
	return f
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 16
	f = 0
	goto c
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 16
	f = 0
	goto c
g:
	E = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	l = E + base.I64_extend_i32_s(j)
	goto h
}
func Fn27026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, h, s, c, i, j, k, d, l, e, t, n, u, v, f, o int32
	var g, p, q, w, r, x int32
	if l2 < 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b < l2 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h <= b {
		goto c
	}
	f = b
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < f {
		goto e
	}
b:
	*(*int32)(unsafe.Add(a, uint32(o+l2<<2))) = l1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x + 1
a:
	return
c:
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < s {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c <= 0 {
		goto f
	}
	if !(b < c) {
		*(*int32)(unsafe.Add(a, uint32(l3))) = 15
		return
	}
f:
	if 1073741824 <= h {
		goto g
	}
	i = 1
	j = h << (uint(i) % 32)
	k = b + i
	if k < j {
		goto h
	}
	d = k
i:
	if d < c {
		goto j
	}
	l = c
k:
	if 0 < c {
		goto l
	}
	e = d
m:
	if 536870912 <= e {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = Fn25406(m, t, e<<2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto o
	}
	if n == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = v
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	return
h:
	d = j
	goto i
j:
	l = d
	goto k
l:
	e = l
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	return
o:
	return
p:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	return
e:
	g = f<<2 + o - 4
	p = f
q:
	q = 4
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g+q))) = w
	r = p - 1
	if uint32(l2) < uint32(r) {
		g = g - q
		p = r
		goto q
	}
	goto b
	goto b
}
func Fn27034(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) {
	a := m.M
	var b, h, s, c, i, j, k, e, l, f, t, n, u, v, d, o int32
	var g, p, q, r int32
	var w int64
	if l2 < 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b < l2 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h <= b {
		goto c
	}
	d = b
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < d {
		goto e
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d + 1
	*(*int64)(unsafe.Add(a, uint32(o+l2<<3))) = l1
a:
	return
c:
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < s {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c <= 0 {
		goto f
	}
	if !(b < c) {
		*(*int32)(unsafe.Add(a, uint32(l3))) = 15
		return
	}
f:
	if 1073741824 <= h {
		goto g
	}
	i = 1
	j = h << (uint(i) % 32)
	k = b + i
	if k < j {
		goto h
	}
	e = k
i:
	if e < c {
		goto j
	}
	l = c
k:
	if 0 < c {
		goto l
	}
	f = e
m:
	if 268435456 <= f {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = Fn25406(m, t, f<<3)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto o
	}
	if n == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = v
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	return
h:
	e = j
	goto i
j:
	l = e
	goto k
l:
	f = l
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	return
o:
	return
p:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	return
e:
	g = d<<3 + o - 8
	p = d
q:
	q = 8
	w = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(g+q))) = w
	r = p - 1
	if uint32(l2) < uint32(r) {
		g = g - q
		p = r
		goto q
	}
	goto b
	goto b
}
func Fn27172(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, h, b, H, j, I, J, K, o, L, p, N, O, k, c, f int32
	var q, r, s, P, t, u, Q, v, e, R, w, l, S, x, i, T int32
	var U, y, g, d, z, A, B, C, n, D, V, W, X, Y, E, Z int32
	var F int32
	G = m.G0
	h = G - 16
	m.G0 = h
	b = Fn27073(m, l0, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto e
	}
	if b == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	if j < I {
		goto g
	}
	o = -1
h:
	if o != 0 {
		goto a
	}
	L = int32(*(*int8)(unsafe.Add(a, uint32(l0)+288)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L
	p = b + 4
	N = Fn27152(m, p, 2, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto e
	}
	if N != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(p)))
	if 0 < k {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+680)) = b
	F = 0
k:
	m.G0 = h + 16
	return F
a:
	Fn27076(m, b)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		F = -1
		goto k
	}
e:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+644)) = j + 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J+j))))
	*(*uint8)(unsafe.Add(a, uint32(l0+288))) = uint8(K)
	o = 0
	goto h
i:
	c = k * 28
	f = 0
	if b == f {
		g = f
		goto b
	}
	if c == 0 {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+148))
	r = base.I32_rem_s(q, int32(8))
	if r == 0 {
		goto m
	}
	s = 8 - r
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = s + q
	P = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = P - s
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if uint32(c) <= uint32(t) {
		goto n
	}
	if 1024 <= uint32(c) {
		goto o
	}
	i = Fn27977(m, 2048)
	a = m.M
	if i == 0 {
		g = f
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = i
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	U = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = U + 2048
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 2040 - c
	y = 8
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = y + c
	g = y + i
b:
	d = g
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	if d == 0 {
		goto a
	}
	if 1024 < uint32(c) {
		goto f
	}
	if d&3 != 0 {
		goto f
	}
	if c == 0 {
		goto d
	}
	z = d + c
	A = d + 4
	if uint32(A) < uint32(z) {
		goto p
	}
	B = A
q:
	C = (d^-1+B)&-4 + 4
	if C == 0 {
		goto d
	}
	base.MemoryFill(m, d, int32(0), C)
d:
	n = 12
	D = k
r:
	V = Fn27152(m, h+12, 2, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto e
	}
	if V != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Y = int32(*(*int16)(unsafe.Add(a, uint32(h)+12)))
	*(*int32)(unsafe.Add(a, uint32(X+n))) = Y
	E = D - 1
	if E != 0 {
		n = n + 28
		D = E
		goto r
	}
	goto j
l:
	d = b + 140
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = t - c
	u = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = u + c
	Q = *(*int32)(unsafe.Add(a, uint32(b)+144))
	d = u + Q
	goto c
o:
	if 4294967287 < uint32(c) {
		g = f
		goto b
	}
	v = c + 8
	e = Fn27977(m, v)
	a = m.M
	if e == 0 {
		g = f
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = R + v
	w = e + 8
	l = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if l == 0 {
		x = 0
		*(*int32)(unsafe.Add(a, uint32(b)+152)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+144)) = e
		*(*int32)(unsafe.Add(a, uint32(e))) = x
		d = w
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	d = w
	goto c
f:
	if c == 0 {
		goto d
	}
	base.MemoryFill(m, d, int32(0), c)
	goto d
p:
	B = z
	goto q
}
func Fn27265(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var n, o, a, d, f, e, c, t, u, p, v, w, l, x, y, i int32
	var j, k, q, r, s, g, h int32
	n = 0
	if l2 <= n {
		goto d
	}
	a = l0
	d = l1
	f = l2
	e = n
e:
	c = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if c == 0 {
		g = d
		h = e
		goto a
	}
	if 0 <= base.I32_extend8_s(c) {
		goto c
	}
	if c&224 == 192 {
		goto f
	}
	if c&240 == 224 {
		goto g
	}
	if c&248 != 240 {
		goto c
	}
	if uint32(f) < 4 {
		g = d
		h = e
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(a)+3)))
	l = 63
	x = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	i = w&l | (c<<18&1835008 | x&l<<12 | y&l<<6)
	j = -4
	k = a + 4
b:
	*(*int32)(unsafe.Add(b, uint32(d))) = i
	q = e + 1
	r = d + 4
	s = f + j
	if 0 < s {
		a = k
		d = r
		f = s
		e = q
		goto e
	}
	g = r
	h = q
a:
	*(*int32)(unsafe.Add(b, uint32(g))) = 0
	return h
d:
	o = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = o
	return o
c:
	i = c
	j = -1
	k = a + 1
	goto b
f:
	if f == 1 {
		g = d
		h = e
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	i = c<<6&1984 | t&63
	j = -2
	k = a + 2
	goto b
g:
	if uint32(f) < 3 {
		g = d
		h = e
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	p = 63
	v = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	i = u&p | (c<<12&61440 | v&p<<6)
	j = -3
	k = a + 3
	goto b
}
func Fn27402(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, l, n, e, o, f, p, q, r, s, b, g, c, t, h int32
	var i, d int32
	if l0 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(k) < 16 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if n == 0 {
		goto a
	}
	return -18
d:
	return -25
e:
	return -1
f:
	return -2
a:
	e = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	o = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if o == 0 {
		goto g
	}
	if uint32(e) < 8 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if q == 0 {
		goto b
	}
	return -20
g:
	if e != 0 {
		goto i
	}
	f = -6
j:
	return f
i:
	f = -19
	goto j
h:
	return -6
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if r != 0 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if s != 0 {
		return -21
	}
k:
	b = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if b == 0 {
		goto l
	}
	if 16777215 < uint32(b) {
		goto m
	}
	g = -14
	c = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if uint32(c) < 8 {
		d = g
		goto c
	}
	if 2097152 < uint32(c) {
		goto n
	}
	if uint32(c) < uint32(b<<3) {
		d = g
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if t == 0 {
		goto o
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if h == 0 {
		goto p
	}
	if 16777215 < uint32(h) {
		goto q
	}
	i = 0
r:
	d = i
c:
	return d
l:
	return -16
m:
	return -17
n:
	return -15
o:
	return -12
p:
	return -28
q:
	i = -29
	goto r
}
func Fn27574(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	a := m.M
	var r, s, t, u, v, w, x, C, i, j, y, k, l, D, h, f int32
	var E, F, z, n, c, b, d, G, H, o, g, I, p, J, A, B int32
	var q int32
	var K, e int64
	r = l2
	s = 18
	K = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if uint64(K) <= uint64(l1) {
		i = s
		goto a
	}
	t = base.I32_wrap_i64(l1)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	v = *(*int32)(unsafe.Add(a, uint32(u+t<<4)+4))
	if v != 0 {
		j = v
		goto b
	}
	w = u + t<<4
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x == 0 {
		i = s
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(w)+12)))
	if C&1 == 0 {
		j = x
		goto b
	}
	i = 23
a:
	Fn27552(m, l0+8, i, 0)
	a = m.M
	j = 0
b:
	if j == 0 {
		q = -1
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if y&2 != 0 {
		goto e
	}
	if y&8 != 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	h = D + base.I32_wrap_i64(l1)<<4
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	if f == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)+68))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	z = E
	n = F
h:
	c = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if base.B2i32(r == n)&base.B2i32(l3 == z) == 0 {
		goto i
	}
	p = 0
	if c == p {
		q = p
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	A = J & -17
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l3
	*(*uint8)(unsafe.Add(a, uint32(c+9))) = uint8(n)
	q = p
c:
	return q
e:
	k = l0 + 8
	if k != 0 {
		goto k
	}
l:
	return -1
k:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = 25
	goto l
f:
	l = l0 + 8
	if l != 0 {
		goto m
	}
n:
	return -1
m:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = 34
	goto n
g:
	z = -2118778880
	n = 3
	goto h
i:
	if c != 0 {
		g = c
		goto d
	}
	b = Fn27977(m, 104)
	a = m.M
	if b != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b
	if b != 0 {
		g = b
		goto d
	}
	o = l0 + 8
	if o != 0 {
		goto q
	}
r:
	return -1
d:
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = l3
	*(*uint8)(unsafe.Add(a, uint32(g+9))) = uint8(r)
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = I | 16
	return 0
o:
	if f != 0 {
		goto s
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	d = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 656191
	G = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(G)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(d)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+64)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = -2118778880
t:
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto p
s:
	base.MemoryCopy(m, b, f, int32(104))
	goto t
q:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = 14
	goto r
j:
	if c != 0 {
		goto u
	}
v:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = B
	return B
u:
	Fn27536(m, c)
	a = m.M
	Fn27978(m, c)
	a = m.M
	goto v
}
func Fn27779(m *base.Module, l0 int32) {
	a := m.M
	var d, c, j, k, t, u, e, f, v, w, l, n, o, p, g, q int32
	var h, i, r, b, s int32
	d = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = c & 128
	k = c & 15
	if k == d {
		h = d
		i = d
		goto a
	}
	t = 25709512
	u = *(*int32)(unsafe.Add(a, _consts[140]))
	if u != t {
		goto e
	}
f:
	w = *(*int32)(unsafe.Add(a, _consts[149]))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if w != l&1073741823 {
		goto b
	}
	if c&3 != 1 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if n == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n - 1
	return
b:
	return
a:
	r = l0 + 4
g:
	b = *(*int32)(unsafe.Add(a, uint32(r)))
	if b == b {
		goto h
	}
	s = b
i:
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if b != b {
		goto g
	}
	if k == 0 {
		goto d
	}
	if j == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i)+80)) = 0
d:
	goto b
e:
	e = 25709512
	*(*int32)(unsafe.Add(a, _consts[140])) = e
	*(*int32)(unsafe.Add(a, _consts[141])) = 0
	f = 8388608
	*(*int32)(unsafe.Add(a, _consts[142])) = f
	*(*int32)(unsafe.Add(a, _consts[143])) = f
	v = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, _consts[145])) = v
	*(*int32)(unsafe.Add(a, _consts[146])) = f
	*(*int32)(unsafe.Add(a, _consts[147])) = e
	*(*int32)(unsafe.Add(a, _consts[148])) = e
	goto f
c:
	if j != 0 {
		goto j
	}
k:
	o = l << 1 & (c << 29) >> 31 & 2147483647
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(p))) = g
	q = 25709512
	if g == 25709584 {
		h = o
		i = q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g-4))) = p
	h = o
	i = q
	goto a
j:
	*(*int32)(unsafe.Add(a, _consts[150])) = l0 + 16
	goto k
h:
	s = h
	goto i
}
func Fn27866(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, k, l, e, z, n, o, A, B, C, D, p, f, q, r int32
	var g, h, s, i, t, u, c, E, v, w, x, F, y, j int32
	_ = F
	if 131071 < uint32(l0) {
		goto a
	}
	d = 255
	b = l0 & d
	k = 3
	l = base.I32_div_u_s(b, k)
	e = 2
	z = *(*int32)(unsafe.Add(a, uint32((l0-l*k)&d<<(uint(e)%32))+uint32(_consts[151])))
	n = 8
	o = int32(uint32(l0) >> (uint(n) % 32))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[152]))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A*86+l)+uint32(_consts[152]))))
	C = base.I32_rem_u_s(int32(uint32(z*B)>>11), int32(6))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[153]))))
	p = *(*int32)(unsafe.Add(a, uint32(C<<(uint(e)%32)+D<<(uint(e)%32))+uint32(_consts[154])))
	f = p >> (uint(n) % 32)
	q = p & d
	if uint32(q) <= 1 {
		goto b
	}
	r = f & 255
	if r == 0 {
		goto a
	}
	g = r
	h = int32(uint32(f) >> 8)
c:
	s = 1
	i = int32(uint32(g) >> (uint(s) % 32))
	t = i + h
	u = t << (uint(s) % 32)
	c = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[155]))))
	if c == b {
		goto d
	}
	F = base.B2i32(uint32(b) < uint32(c))
	if uint32(b) < uint32(c) {
		goto e
	}
	y = t
f:
	if uint32(b) < uint32(c) {
		goto g
	}
	j = g - i
h:
	if j != 0 {
		g = j
		h = y
		goto c
	}
a:
	return l0
b:
	return f&(0-(l1^q)) + l0
d:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[156]))))
	v = *(*int32)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[154])))
	w = v & 255
	if uint32(w) <= 1 {
		goto i
	}
	if l1 != 0 {
		goto j
	}
	x = 1
k:
	return x + l0
i:
	return (0-(l1^w))&(v>>8) + l0
j:
	x = -1
	goto k
e:
	y = h
	goto f
g:
	j = i
	goto h
}
