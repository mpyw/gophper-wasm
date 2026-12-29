//go:build !arm64 && !amd64

package p167

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p166"
	"unsafe"
)

func Fn207(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn11261(m)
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
	A = Fn11300(m, f, 8809347, 13, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn208(m, j, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn11300(m, f, 8817630, 8, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	h = Fn11544(m, e)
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
	L = Fn11291(m, f, g, d)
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
	Fn9528(m)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		goto b
	}
a:
	return
f:
	w = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Fn151(m, w)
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
func Fn410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	d = Fn12671(m, l0, 0, j)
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
	i = *(*int32)(unsafe.Add(a, _consts[0]))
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
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	if f == 0 {
		goto b
	}
	c = Fn28022(m, f)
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
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	if x != 0 {
		goto r
	}
	p = e
s:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	y = Fn12773(m, b+12, l1, n)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.G0 = b + 112
	A = Fn12663(m, d)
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
func Fn457(m *base.Module, l0 int32, l1 int32) {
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
	z = Fn9547(m, c, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if z != 0 {
		B = z
		goto d
	}
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	if A == 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(A)+4))
	Fn9530(m, 5, 1, Q+16, 0, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return
f:
	q = 2
	Fn9529(m, q, q)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = 0
	Fn9530(m, 1, e, e, e, e)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		return
	}
a:
	return
b:
	o = Fn521(m, i, d, 1)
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
	p = Fn531(m, l0 - -64, D, 9357320, D, C)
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
	b = *(*int32)(unsafe.Add(a, _consts[3]))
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
	Fn9530(m, 9, 1, 0, 34, c)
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
	U = Fn16903(m, o, p)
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
	Fn15665(m, p)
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
	Fn17095(m, o)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn567(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn13545(m, u)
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
	w = Fn9238(m, l0, k)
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
	g = Fn27944(m, p, l0+66)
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
func Fn617(m *base.Module, l0 int32, l1 int32) int32 {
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
	s = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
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
	k = *(*int32)(unsafe.Add(a, _consts[4]))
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
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	y = Fn28022(m, x)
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
	f = 9167294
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
func Fn739(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, q, c, r, f, g, s, t, h, d, e, u, i, v, j int32
	var k, l, w, n, x, o, y, z, A, B, C, D, E int32
	p = m.G0
	b = p - 48
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	f = 16
	g = c - f
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 40
	s = Fn9565(m, q, 9042823, b+f)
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
	o = Fn19979(m, x, j+16, k, g, 0)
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
	Fn11522(m, d-32, b+44)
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
	Fn11878(m, i, 8916504, i)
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
	A = Fn19995(m, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	Fn697(m, e, o, 8570376, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn741(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, t, b, h, u, i, v, j, f, w, x, k, y, z, l, n int32
	var o, p, A, B, q, C, r, D, E, F, g, G, c, d, H, s int32
	var I int32
	e = 0
	t = m.G0
	b = t - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	h = 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != h {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 4 {
		goto e
	}
	k = 1
	y = Fn9553(m, f, b+12, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto c
	}
	l = 9
	n = f
	o = k
f:
	p = 0
	Fn9530(m, l, o, p, p, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	B = *(*int32)(unsafe.Add(a, uint32(j-24)))
	if B != 0 {
		goto g
	}
h:
	r = 0
	Fn11878(m, r, 8916423, r)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
d:
	i = 1
	Fn9529(m, i, i)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		l = h
		n = e
		o = e
		goto f
	}
a:
	return
e:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	goto c
i:
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = Fn19993(m, E, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if g == 0 {
		goto j
	}
	c = Fn28022(m, g)
	a = m.M
	d = Fn9490(m, c&-8+24)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	s = d + 16
	if c != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(c+s))) = uint8(I)
	goto b
g:
	q = *(*int32)(unsafe.Add(a, uint32(j-20)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if C != 0 {
		goto i
	}
	goto h
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	base.MemoryCopy(m, s, g, c)
	goto l
}
func Fn771(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, b, p, q, r, s, e, t, f, g, u, h, i, c, v int32
	var j, w, x, k, l, y, z, d, A, B, C, D, E, F, G, H int32
	_, _ = B, G
	n = 0
	o = m.G0
	b = o - 8224
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(n)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 8220
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8216
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	q = Fn9565(m, p, 8990904, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if s != 0 {
		goto c
	}
	e = 8
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	f = *(*int32)(unsafe.Add(a, _consts[8]))
	if f == 0 {
		goto e
	}
	h = f
f:
	i = 0
	c = Fn817(m, i, t, 8992232, e, i, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	j = Fn11261(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	Fn11270(m, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = b + 16
	l = 0
	base.MemoryFill(m, k, l, int32(8192))
	y = Fn9249(m, c, k, 8191, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto h
	}
i:
	G = Fn9235(m, c, 3)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.G0 = b + 8224
	return
a:
	return
c:
	e = 9
	goto d
e:
	g = Fn9271(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = g
	h = g
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	d = 0
j:
	A = *(*int32)(unsafe.Add(a, _consts[9]))
	if A != 0 {
		goto k
	}
	Fn9589(m, l1, d, b+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn9249(m, c, b+16, 8191, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		d = d + 1
		goto j
	}
	goto i
k:
	B = Fn9235(m, c, 3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, k, l, n, v, w, Y, Z, aa, x, ab, o, y, z int32
	var A, B, ac, p, C, f, ad, ae, D, af, q, ag, E, r, F, ah int32
	var ai, G, H, c, aj, d, I, ak, J, al, K, L, s, e, t, g int32
	var N, u, O, P, h, i, Q, R, am, an, S, j, ao, ap, T, aq int32
	var U, V int32
	W = m.G0
	b = W - 32
	m.G0 = b
	X = Fn28022(m, l2)
	a = m.M
	if X != l3 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	T = Fn21927(m, ap, l1, b)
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
	l = *(*int32)(unsafe.Add(a, _consts[10]))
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
	E = 9070486
	r = *(*int32)(unsafe.Add(a, _consts[11]))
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
	K = 9006535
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
	Fn11882(m, 8540543, b+16)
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
	A = 8676233
A:
	C = A
	goto n
k:
	Z = *(*int32)(unsafe.Add(a, _consts[12]))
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
	f = 23799168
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
func Fn1050(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, p, z, c, A, d, b, B, i, e, C, q, D, j, k, r int32
	var s, t, f, u, g, v, E, l, w, x, F, n, G, H, o, I int32
	var J, K, L, N, O, h, P, Q int32
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 1 {
		goto d
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[13]))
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
	Fn9530(m, 3, 1, J+16, 0, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return
d:
	p = 1
	Fn9529(m, p, p)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = 0
	Fn9530(m, 1, c, c, c, c)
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
	G = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	return
n:
	H = *(*int32)(unsafe.Add(a, _consts[13]))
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
	Fn9530(m, 9, 1, 0, 18, d)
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
func Fn1105(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, c, o, p, q, i, r, b, s, j, t, u, v, w, x, y int32
	var k, e, z, A, f, g, l, B, h, C, D int32
	var d int64
	n = m.G0
	c = n - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	p = Fn9565(m, o, 8496133, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = *(*int32)(unsafe.Add(a, _consts[15]))
	b = m.T0[r].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if b != 0 {
		goto f
	}
	k = 0
g:
	e = k
b:
	if e == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = A - 16
	g = 0
	if f == g {
		h = g
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if l == 0 {
		h = g
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	h = B
d:
	if h != 0 {
		goto i
	}
e:
	Fn397(m, f, e, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	return
a:
	return
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23249759
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8
	if i != 0 {
		goto j
	}
k:
	u = *(*int32)(unsafe.Add(a, _consts[16]))
	if u == 0 {
		e = b
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[17]))
	if v == 0 {
		e = b
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[w].(func(*base.Module, int32))(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = b
	goto b
l:
	Fn12477(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = 0
	goto g
j:
	j = Fn12689(m, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	if j == 0 {
		goto l
	}
	goto k
h:
	Fn1206(m, 11, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto c
i:
	Fn402(m, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1203(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, t, u, v, w, x, h, i, f, y, j, z, k, A, B, l int32
	var d, n, o, p, b, c, C, q, D, E, F, G, e, H, r, s int32
	g = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	u = *(*int32)(unsafe.Add(a, uint32(t-16)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+36))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+21)))
	if w == g {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	i = *(*int32)(unsafe.Add(a, uint32(h-16)))
	if i != 0 {
		goto e
	}
	s = g
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	return
d:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	return
e:
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if y != 2 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(h-12)))
	if j == 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+24)))
	if z != 2 {
		goto a
	}
	k = Fn1366(m, f, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	B = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if B&64 != 0 {
		goto g
	}
	l = 262
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	return
a:
	d = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if d == 0 {
		goto i
	}
	n = Fn28022(m, d)
	a = m.M
	o = 0
	if o < n {
		goto j
	}
	p = o
k:
	b = p
l:
	if 2 <= uint32(b) {
		goto m
	}
	if b == 0 {
		goto n
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	G = *(*int32)(unsafe.Add(a, uint32(F<<2)+uint32(_consts[18])))
	e = G
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if H&64 != 0 {
		goto o
	}
	r = 262
p:
	s = r
	goto f
b:
	return
g:
	l = 6
	goto h
i:
	b = 0
	goto l
j:
	p = n
	goto k
m:
	c = Fn9493(m, b, 1, 24)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	q = c + 16
	if b != 0 {
		goto q
	}
r:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(b+q))) = uint8(D)
	e = c
	goto c
q:
	base.MemoryCopy(m, q, d, b)
	goto r
n:
	E = *(*int32)(unsafe.Add(a, _consts[14]))
	e = E
	goto c
o:
	r = 6
	goto p
}
func Fn1410(m *base.Module, l0 int32, l1 int32) {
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
	b = *(*int32)(unsafe.Add(a, _consts[19]))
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
	Fn9530(m, 3, 1, H+16, 0, e)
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
	Fn9529(m, l, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	d = 0
	Fn9530(m, 1, d, d, d, d)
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
	F = *(*int32)(unsafe.Add(a, _consts[19]))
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
	Fn9530(m, 9, 1, 0, 18, e)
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
	Fn11878(m, 0, 9036108, c)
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
	Fn11878(m, 0, 9036108, c+16)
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
func Fn1579(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, c, o, p, q, i, r, b, s, j, t, u, v, w, x, y int32
	var k, e, z, A, f, g, l, B, h, C, D int32
	var d int64
	n = m.G0
	c = n - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	p = Fn9565(m, o, 8496133, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = *(*int32)(unsafe.Add(a, _consts[15]))
	b = m.T0[r].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if b != 0 {
		goto f
	}
	k = 0
g:
	e = k
b:
	if e == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = A - 16
	g = 0
	if f == g {
		h = g
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if l == 0 {
		h = g
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	h = B
d:
	if h != 0 {
		goto i
	}
e:
	Fn397(m, f, e, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	return
a:
	return
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23249744
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 3
	if i != 0 {
		goto j
	}
k:
	u = *(*int32)(unsafe.Add(a, _consts[16]))
	if u == 0 {
		e = b
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[17]))
	if v == 0 {
		e = b
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[w].(func(*base.Module, int32))(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = b
	goto b
l:
	Fn12477(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = 0
	goto g
j:
	j = Fn12689(m, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	if j == 0 {
		goto l
	}
	goto k
h:
	Fn1206(m, 11, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto c
i:
	Fn402(m, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1662(m *base.Module, l0 int32, l1 int32) int32 {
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
	B = Fn1665(m, l0, l1, c)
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
	x = Fn1665(m, l0, l1, f)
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
	t = Fn1665(m, l0, l1, g)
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
	r = Fn1665(m, l0, l1, b)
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
	F = Fn1665(m, l0, l1, d)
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
func Fn1858(m *base.Module, l0 int32, l1 int32) {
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
	x = Fn9553(m, c, b+12, g)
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
	B = Fn9553(m, d, b+8, h)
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
	Fn9530(m, n, l, o, o, k)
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
	r = Fn2112(m, p, q)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if r == 0 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, _consts[20]))
	I = Fn9574(m, l1, H)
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
	Fn9529(m, f, f)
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
	Fn9538(m, 1, 9213396, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
k:
	Fn9538(m, 2, 9213396, 0)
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
func Fn1877(m *base.Module, l0 int32, l1 int32) {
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
	x = Fn9553(m, c, b+12, g)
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
	B = Fn9553(m, d, b+8, h)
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
	Fn9530(m, n, l, o, o, k)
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
	r = Fn2111(m, p, q)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if r == 0 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, _consts[20]))
	I = Fn9574(m, l1, H)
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
	Fn9529(m, f, f)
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
	Fn9538(m, 1, 9213396, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
k:
	Fn9538(m, 2, 9213396, 0)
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
func Fn1951(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, G, b, u, H, v, I, w, d, c, J, j, e, K, x, L int32
	var k, l, y, z, A, f, B, g, C, N, n, D, h, O, P, Q int32
	var R, E, S, T, U, V, W, X, Y, Z, aa, ab, ac, o, F, ad int32
	var p, q, r, s, t, ae int32
	i = 0
	G = m.G0
	b = G - 16
	m.G0 = b
	u = 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if H != u {
		goto e
	}
	d = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[20]))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J == 8 {
		goto f
	}
	o = c
g:
	F = 1
	if o == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = F
	q = 3
	r = d
	s = ad + 16
	t = 0
c:
	Fn9530(m, q, p, s, t, r)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
i:
	m.G0 = b + 16
	return
e:
	v = 1
	Fn9529(m, v, v)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		w = 0
		p = w
		q = u
		r = i
		s = i
		t = w
		goto c
	}
a:
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		n = j
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if e == c {
		n = j
		goto d
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if K&1 != 0 {
		goto j
	}
	A = e
k:
	f = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = base.B2i32(f == c)
	if f == c {
		g = B
		goto b
	}
	if f != 0 {
		A = f
		goto k
	}
	g = B
b:
	C = g
l:
	if C == 0 {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	n = N
d:
	D = 8
	h = *(*int32)(unsafe.Add(a, uint32(n-D)))
	O = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = O
	P = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b+D))) = P
	Q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b+4))) = Q
	R = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	E = Fn11261(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	Fn11270(m, E)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9585(m, l1, 0, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9585(m, l1, 1, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn9585(m, l1, 2, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9585(m, l1, 3, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto i
m:
	ac = *(*int32)(unsafe.Add(a, _consts[20]))
	o = ac
	goto g
j:
	x = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if x == 0 {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+288))
	k = L
	l = x - 1
o:
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	z = base.B2i32(y == c)
	if y == c {
		g = z
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l - 1
		goto o
	}
	g = z
	goto b
n:
	C = 0
	goto l
h:
	p = F
	q = 9
	r = d
	s = i
	t = 18
	goto c
}
func Fn2069(m *base.Module, l0 int32, l1 int32) {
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
	n = Fn2058(m, v+c, 4096-c, w)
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
func Fn2127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var e, q, c, a, f, r, g, h, z, s, i, j, t, k, l, A int32
	var u, n, d, o, v, w, x, p, y int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[25])))
	if 2 <= e {
		goto b
	}
	if l3 < l2 {
		goto c
	}
	w = l2
d:
	if l2 < l3 {
		goto e
	}
	x = l2
f:
	p = w
g:
	Fn2120(m, l0, l1, p, l4)
	b = m.M
	y = p + 1
	if x+1 != y {
		p = y
		goto g
	}
a:
	return
b:
	q = int32(uint32(e) >> 1)
	c = l1 + e + (q ^ -1)
	a = l1 - q
	if l2 != l3 {
		goto h
	}
	if a == c {
		Fn2120(m, l0, a, l3, l4)
		b = m.M
		return
	}
h:
	if l2 < l3 {
		goto i
	}
	f = l3
j:
	r = 0
	if r < f {
		goto k
	}
	g = r
l:
	if l3 < l2 {
		goto m
	}
	h = l3
n:
	z = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	s = z - 1
	if h < s {
		goto o
	}
	i = s
p:
	if i < g {
		goto a
	}
	if a < c {
		goto q
	}
	j = c
r:
	t = 0
	if t < j {
		goto s
	}
	k = t
t:
	if c < a {
		goto u
	}
	l = c
v:
	A = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	u = A - 1
	if l < u {
		goto w
	}
	n = u
x:
	if n < k {
		goto a
	}
	d = g
y:
	o = k
z:
	Fn2120(m, l0, o, d, l4)
	b = m.M
	v = o + 1
	if n+1 != v {
		o = v
		goto z
	}
	if d < i {
		d = d + 1
		goto y
	}
	goto a
i:
	f = l2
	goto j
k:
	g = f
	goto l
m:
	h = l2
	goto n
o:
	i = h
	goto p
q:
	j = a
	goto r
s:
	k = j
	goto t
u:
	l = a
	goto v
w:
	n = l
	goto x
c:
	w = l3
	goto d
e:
	x = l3
	goto f
}
func Fn2128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var e, q, c, a, f, r, g, h, z, s, i, j, t, k, l, A int32
	var u, n, d, o, v, w, x, p, y int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[25])))
	if 2 <= e {
		goto b
	}
	if l3 < l2 {
		goto c
	}
	w = l2
d:
	if l2 < l3 {
		goto e
	}
	x = l2
f:
	p = w
g:
	Fn2120(m, l0, p, l1, l4)
	b = m.M
	y = p + 1
	if x+1 != y {
		p = y
		goto g
	}
a:
	return
b:
	q = int32(uint32(e) >> 1)
	c = l1 + e + (q ^ -1)
	a = l1 - q
	if l2 != l3 {
		goto h
	}
	if a == c {
		Fn2120(m, l0, l3, a, l4)
		b = m.M
		return
	}
h:
	if l2 < l3 {
		goto i
	}
	f = l3
j:
	r = 0
	if r < f {
		goto k
	}
	g = r
l:
	if l3 < l2 {
		goto m
	}
	h = l3
n:
	z = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	s = z - 1
	if h < s {
		goto o
	}
	i = s
p:
	if i < g {
		goto a
	}
	if a < c {
		goto q
	}
	j = c
r:
	t = 0
	if t < j {
		goto s
	}
	k = t
t:
	if c < a {
		goto u
	}
	l = c
v:
	A = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	u = A - 1
	if l < u {
		goto w
	}
	n = u
x:
	if n < k {
		goto a
	}
	d = g
y:
	o = k
z:
	Fn2120(m, l0, d, o, l4)
	b = m.M
	v = o + 1
	if n+1 != v {
		o = v
		goto z
	}
	if d < i {
		d = d + 1
		goto y
	}
	goto a
i:
	f = l2
	goto j
k:
	g = f
	goto l
m:
	h = l2
	goto n
o:
	i = h
	goto p
q:
	j = a
	goto r
s:
	k = j
	goto t
u:
	l = a
	goto v
w:
	n = l
	goto x
c:
	w = l3
	goto d
e:
	x = l3
	goto f
}
func Fn2496(m *base.Module, l0 int32, l1 int32) {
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
	Fn2376(m, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	s = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 76
	if r == 8 {
		goto c
	}
	g = 0
d:
	t = Fn9566(m, q, g, 9069318, b)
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
	Fn2376(m, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c-24)))
	if d == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 24309316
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
	C = Fn26720(m, b+12, A+4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = c - 28
	k = Fn2396(m, b+12, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, _consts[27])) = F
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
	J = Fn26714(m, b+12)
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
	Fn11878(m, i, 8598238, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
f:
	Fn2384(m, h, 9165635)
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
func Fn2705(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, c, n, h, o, p, q, r, s, f, t, i, u, g, v int32
	var w, x, y, j, d, e, z, k, A, B, C int32
	_, _, _, _ = o, q, v, B
	l = m.G0
	b = l - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	c = Fn11261(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0-32)))
	if h == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	q = Fn11300(m, c, 8893144, 5, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0-16))))
	if s == 0 {
		goto d
	}
	f = l0 - 24
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0-15))))
	if t == 0 {
		g = f
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = u + 1
	g = f
b:
	v = Fn11300(m, c, 8436128, 4, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	y = *(*int32)(unsafe.Add(a, uint32(x-4)))
	j = *(*int32)(unsafe.Add(a, uint32(y)+4))
	d = Fn28022(m, j)
	a = m.M
	e = Fn9490(m, d&-8+24)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	k = e + 16
	if d != 0 {
		goto e
	}
f:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(d+k))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	B = Fn11300(m, c, 8815075, 4, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
g:
	m.G0 = b + 16
	return c
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = Fn11300(m, c, 8893144, 5, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = b
	goto b
e:
	base.MemoryCopy(m, k, j, d)
	goto f
}
func Fn2864(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, x, b, y, g, h, i, z, d, A, B, j, k, C, l, e int32
	var D, n, o, E, F, p, q, r, s, t, u, v, G, H, f, I int32
	var J, K, L, w, N int32
	c = 0
	x = m.G0
	b = x - 16
	m.G0 = b
	Fn2376(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(h-3) <= 4294967293 {
		goto e
	}
	d = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 6 {
		goto f
	}
	j = 1
	k = Fn9547(m, d, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if k != 0 {
		l = k
		goto c
	}
	p = d
	q = j
	r = 4
g:
	s = 9
	t = r
	u = p
	v = q
h:
	Fn9530(m, s, v, 0, t, u)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	m.G0 = b + 16
	return
a:
	return
b:
	I = Fn26574(m, f, l+16, b+8)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[27])) = K
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < L {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	goto d
j:
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = H
	goto b
e:
	i = 1
	Fn9529(m, i, 2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	s = i
	t = 0
	u = c
	v = c
	goto h
c:
	if h == 1 {
		f = 0
		goto b
	}
	e = l0 - -64
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if D == 4 {
		goto k
	}
	o = 2
	E = Fn9553(m, e, b+12, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto j
	}
	p = e
	q = o
	r = 0
	goto g
f:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	l = B
	goto c
k:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	f = n
	goto b
i:
	w = 0
	Fn2377(m, w, w)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto d
}
func Fn3065(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, n, o, p, q, d, g, c, r, s, e, h, t, u, v, w int32
	var x, y, z, i, A, B, f, C, D, E, j, k, F, G, l int32
	var H, I int64
	b = Fn3071(m, l0)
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
	Fn3072(m, l0)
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
	f = Fn2986(m, B, i)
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
	v = Fn3116(m, b, h, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn3072(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return v
}
func Fn3346(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, g, o, p, q, r, s, t, u, v, w, x, y, z, A, d int32
	var h, B, i, C, j, k, D, E, F, b, c, G, e, H, I, f int32
	var J, K int32
	var l, L int64
	n = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if 2 <= uint32(n) {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if d == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if E == 0 {
		goto b
	}
	Fn3353(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	L = *(*int64)(unsafe.Add(a, uint32(l0)+92))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = L
	G = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = G
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l0
	H = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	f = Fn3366(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f != 0 {
		goto f
	}
g:
	return f
c:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+124)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l0 == o {
		goto h
	}
i:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = l
	goto d
h:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Fn2984(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Fn2984(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	Fn2976(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	Fn2976(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	Fn2976(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	Fn2976(m, z)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		goto i
	}
a:
	return 0
j:
	Fn3354(m, j)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return i
e:
	h = Fn3351(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = h
	i = Fn3352(m, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if i != 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	D = *(*int32)(unsafe.Add(a, uint32(k)+120))
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = D | 16
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4
	goto g
}
func Fn3496(m *base.Module, l0 int32) int32 {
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
	if t == 25540088 {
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
	if z == 25540088 {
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
	I = Fn3475(m, l0, b, 2)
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
func Fn3502(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, b, h, w, x, y, z, A, B, C, D, l, E, F, G, H int32
	var I, J, n, K, L, d, i, o, p, e, j, k, q, r, N, f int32
	var g, s, O, t, P, Q, u, R, S, T, U, c int32
	v = m.G0
	b = v - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	switch h - 1 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto d
	case 3:
		goto i
	case 4:
		goto j
	default:
	}
	if h == 101 {
		goto k
	}
	if h != 138 {
		goto d
	}
	w = Fn3518(m, l0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = w
b:
	m.G0 = b + 16
	return c
e:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if S == 0 {
		goto l
	}
m:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(U)+144)) = 3
	c = 1
	goto b
c:
	c = 1
	goto b
d:
	Fn3472(m, l0, l1, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
h:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I)+88))
	n = Fn3359(m, l1, b+8, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = n
	if n != 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = b + 8
	i = 0
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if o == i {
		goto n
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	e = i
	j = i
	k = o
o:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(j+p))))
	r = q - 9
	if 23 < uint32(r) {
		f = e
		g = k
		goto f
	}
	if int32(1)<<(uint(r)%32)&8388635 == 0 {
		f = e
		g = k
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(e+p))) = uint8(q)
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = e + 1
	g = N
f:
	s = j + 1
	if uint32(s) < uint32(g) {
		e = f
		j = s
		k = g
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
p:
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if O != 0 {
		goto q
	}
	u = 0
r:
	if L == u {
		goto c
	}
	goto d
g:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(H)+144)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	goto c
k:
	l = 1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if E&l != 0 {
		goto s
	}
	F = Fn3510(m, l0, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = F
	goto b
j:
	Fn3472(m, l0, l1, 34)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
i:
	y = Fn3481(m, l0, l1, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if A == 0 {
		goto t
	}
u:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(C)+144)) = 3
	c = 1
	goto b
a:
	return 0
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto u
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2620
	c = l
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	goto p
q:
	t = Fn3480(m, l0, b+8)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = t
	if t != 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = Q
	goto r
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto m
}
func Fn3938(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, y, b, j, k, z, c, l, n, A, d, o, p, B, e, q int32
	var r, C, f, s, t, D, g, u, v, E, i, w, F, x int32
	h = int32(uint32(l0) >> 28)
	if h != 0 {
		y = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[28]))))
		*(*int32)(unsafe.Add(a, uint32(l1))) = y
		b = l1 + 4
	} else {
		b = l1
	}
	j = int32(uint32(l0)>>24) & 15
	k = j | h
	if k != 0 {
		z = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[28]))))
		*(*int32)(unsafe.Add(a, uint32(b))) = z
		c = b + 4
	} else {
		c = b
	}
	l = int32(uint32(l0)>>20) & 15
	n = l | k
	if n != 0 {
		A = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[28]))))
		*(*int32)(unsafe.Add(a, uint32(c))) = A
		d = c + 4
	} else {
		d = c
	}
	o = int32(uint32(l0)>>16) & 15
	p = o | n
	if p != 0 {
		B = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[28]))))
		*(*int32)(unsafe.Add(a, uint32(d))) = B
		e = d + 4
	} else {
		e = d
	}
	q = int32(uint32(l0)>>12) & 15
	r = q | p
	if r != 0 {
		C = int32(*(*int8)(unsafe.Add(a, uint32(q)+uint32(_consts[28]))))
		*(*int32)(unsafe.Add(a, uint32(e))) = C
		f = e + 4
	} else {
		f = e
	}
	s = int32(uint32(l0)>>8) & 15
	t = s | r
	if t != 0 {
		D = int32(*(*int8)(unsafe.Add(a, uint32(s)+uint32(_consts[28]))))
		*(*int32)(unsafe.Add(a, uint32(f))) = D
		g = f + 4
	} else {
		g = f
	}
	u = int32(uint32(l0)>>4) & 15
	v = u | t
	if v != 0 {
		E = int32(*(*int8)(unsafe.Add(a, uint32(u)+uint32(_consts[28]))))
		*(*int32)(unsafe.Add(a, uint32(g))) = E
		i = g + 4
	} else {
		i = g
	}
	w = l0 & 15
	if w|v != 0 {
		F = int32(*(*int8)(unsafe.Add(a, uint32(w)+uint32(_consts[28]))))
		x = F
	} else {
		x = 48
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = x
	return i + 4
}
func Fn3954(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, l, n, o, g, p, q, r, d, e, s, t, u, h, v int32
	var w, x, f, y, z, A, B, C, i, D, j, E, F, k, G, H int32
	var I int32
	c = m.G0
	b = c + -64
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	o = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + -4
	if n == 8 {
		goto c
	}
	g = 0
d:
	p = Fn9566(m, l, g, 9069318, c+-16)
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
	Fn3953(m, f, 0, h)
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
	Fn9443(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	Fn9443(m, f)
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
	Fn11878(m, 0, 8916315, b)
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
	Fn11878(m, 0, 8895217, c+-48)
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
	Fn11878(m, 0, 8895217, c+-32)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4013(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, k, l, n, f, o, p, q, d, e, r, s, t, u, v int32
	var w, x, y, g, z, A, B, h, C, D, E, F, i, G, j int32
	c = m.G0
	b = c + -64
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	n = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + -4
	if l == 8 {
		goto c
	}
	f = 0
d:
	o = Fn9566(m, k, f, 9069318, c+-16)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	e = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if e == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(u) <= 1 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(y)))
	if g == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	C = *(*int32)(unsafe.Add(a, uint32(h)+856))
	D = *(*int32)(unsafe.Add(a, uint32(C)+96))
	E = m.T0[D].(func(*base.Module, int32, int32) int32)(m, h, c+-8)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b - -64
	return
c:
	f = l0 + 16
	goto d
a:
	return
e:
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	Fn11878(m, 0, 8916315, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
f:
	v = *(*int32)(unsafe.Add(a, uint32(d)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	Fn11878(m, 0, 8895217, c+-48)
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
	Fn11878(m, 0, 8895217, c+-32)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	G = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if G&64 != 0 {
		goto i
	}
	j = 262
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	goto b
i:
	j = 6
	goto j
}
func Fn4018(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, o, g, p, q, r, e, f, s, t, u, v, w int32
	var x, y, z, h, A, B, i, C, c, d, D, j, E int32
	k = m.G0
	b = k - 48
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	o = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	if n == 8 {
		goto c
	}
	g = 0
d:
	p = Fn9566(m, l, g, 9069318, b+32)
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
	c = Fn28022(m, i)
	a = m.M
	d = Fn9490(m, c&-8+24)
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
	Fn11878(m, 0, 8916315, b)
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
	Fn11878(m, 0, 8895217, b+16)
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
func Fn4023(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, o, g, p, q, r, e, f, s, t, u, v, w int32
	var x, y, z, h, A, B, i, C, c, d, D, j, E int32
	k = m.G0
	b = k - 48
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	o = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	if n == 8 {
		goto c
	}
	g = 0
d:
	p = Fn9566(m, l, g, 9069318, b+32)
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
	if uint32(v) <= 1 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	h = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(h)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+116))
	i = m.T0[B].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = Fn28022(m, i)
	a = m.M
	d = Fn9490(m, c&-8+24)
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
	Fn11878(m, 0, 8916315, b)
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
	Fn11878(m, 0, 8895217, b+16)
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
func Fn4075(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, c, f, h, i, s, t, u, v, j, k, w, l, n, x, y int32
	var z, o, A, B, g, C, d, e, D, p, q, E, b int32
	r = m.G0
	c = r - 32
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 0 {
		goto c
	}
d:
	i = -1
	if l2 != 0 {
		b = i
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	Fn11878(m, 0, 8916315, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	b = i
a:
	m.G0 = c + 32
	return b
e:
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(v) <= 1 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	if l == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l)))
	A = *(*int32)(unsafe.Add(a, uint32(o)+856))
	B = *(*int32)(unsafe.Add(a, uint32(A)+108))
	g = m.T0[B].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if g != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	b = 0
	goto a
c:
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	if h != 0 {
		goto e
	}
	goto d
b:
	return 0
f:
	j = -1
	if l2 != 0 {
		b = j
		goto a
	}
	k = 0
	Fn11878(m, k, 8479556, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	b = j
	goto a
g:
	n = -1
	if l2 != 0 {
		b = n
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	Fn11878(m, 0, 8895217, c+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	b = n
	goto a
h:
	d = Fn28022(m, g)
	a = m.M
	e = Fn9490(m, d&-8+24)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	p = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	q = e + 16
	if d != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(d+q))) = uint8(E)
	b = p
	goto a
i:
	base.MemoryCopy(m, q, g, d)
	goto j
}
func Fn4095(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn11878(m, p, 8479556, p)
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
	B = Fn11261(m)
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
	E = Fn11261(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn9577(m, b+8, 8634146, 5, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = 8
	Fn9582(m, b+t, 8789245, t, f+4)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn9582(m, b+8, 8592962, 5, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = Fn11308(m, L, b+8)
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
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23161624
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
func Fn4175(m *base.Module, l0 int32) {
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
	l = Fn9490(m, u<<4)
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
func Fn4366(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4482(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, o, d, y, U, V, W, e, X, b, Y, p, Z, aa, f, g int32
	var z, h, ab, q, ac, ad, ae, af, ag, ah, i, c, r, A, B, C int32
	var ai, D, E, F, G, H, s, I, J, K, L, aj, N, t, O, P int32
	var ak, al, j, Q, am, an, ao, k, ap, l, u, aq, v, w, ar, R int32
	var n, as, S, at, au, T int32
	x = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	y = 4
	if d == x {
		e = y
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+256))
	if U != 0 {
		e = y
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+260))
	if V != 0 {
		e = 1
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+264))
	e = W
c:
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	b = Fn27164(m, X, l1+16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if b == 0 {
		goto i
	}
	if b == 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+28))
	f = aa
k:
	if uint32(f-3) <= 4294967293 {
		goto l
	}
	ae = Fn27186(m, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = ae
	if f == 1 {
		goto m
	}
	P = x
n:
	Fn27143(m, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(al)))
	Q = 4
	if j == 0 {
		k = Q
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)+256))
	if am != 0 {
		k = Q
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(j)+260))
	if an != 0 {
		k = 1
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)+264))
	k = ao
d:
	if k != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(ap)+36))
	if l == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if u == 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)+8))
	v = aq << 1 & 8
	w = 24
	ar = *(*int32)(unsafe.Add(a, uint32(l)+16))
	R = u
	n = ar + ((w-v)*u + v) - w
o:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(n+8))))
	if as == 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	at = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if at < 0 {
		goto e
	}
	Fn11507(m, S)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
e:
	T = R - 1
	if T != 0 {
		R = T
		n = n + (v - w)
		goto o
	}
b:
	return P
a:
	return 0
i:
	p = 0
	Fn4470(m, l0, p, 7, p, p, 8979600, 406)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return -1
j:
	f = 7
	goto k
l:
	g = 0
	if b == g {
		q = g
		goto f
	}
	z = b + 132
p:
	h = *(*int32)(unsafe.Add(a, uint32(z)))
	if h == 0 {
		q = g
		goto f
	}
	ab = int32(*(*int8)(unsafe.Add(a, uint32(h)+4)))
	if 67 != ab {
		z = h
		goto p
	}
	q = h + 5
f:
	Fn4470(m, l0, g, f, q, 0, 8979600, 411)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn27143(m, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	return -1
m:
	ag = Fn27187(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	i = ag
g:
	c = i + 1
	r = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	A = r & 255
	if A == 32 {
		i = c
		goto g
	}
	if 4294967290 < uint32(r-14) {
		i = c
		goto g
	}
	B = 1
	switch A - 43 {
	case 0:
		C = B
		goto h
	default:
	case 2:
		goto q
	}
	D = c - 1
	E = r
	F = B
r:
	G = 0
	H = E - 48
	if uint32(H) <= 9 {
		goto s
	}
	t = G
t:
	if F != 0 {
		goto u
	}
	O = t
v:
	P = O
	goto n
h:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	D = c
	E = ai
	F = C
	goto r
q:
	C = 0
	goto h
s:
	s = D + 1
	I = H
	J = G
w:
	K = 10
	L = J*K - I
	aj = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	N = aj - 48
	if uint32(N) < uint32(K) {
		s = s + 1
		I = N
		J = L
		goto w
	}
	t = L
	goto t
u:
	O = 0 - t
	goto v
}
func Fn4815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, c, r, s, t, u, d, v, w, i, x, y, z, e, A, B int32
	var j, h, C, k, l, g, D, f, E, F, n, o, p, G, b int32
	_ = y
	q = m.G0
	c = q - 16
	m.G0 = c
	if l5 != 0 {
		goto e
	}
f:
	r = Fn28030(m, l0, 8621089)
	a = m.M
	s = Fn4832(m, l0, l1, l2, base.B2i32(r == 0), l3, l4, l5)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		goto g
	}
	if l5 == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l5)))
	if u == 0 {
		goto c
	}
	b = -1
a:
	m.G0 = c + 16
	return b
e:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	goto f
b:
	return 0
g:
	b = 0
	goto a
c:
	d = -1
	v = Fn8912(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if v != 0 {
		b = d
		goto a
	}
	i = Fn9269(m, l0, 8992232, 18, c+12, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if i == 0 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h != 0 {
		goto i
	}
	k = l1
	l = l0
j:
	g = Fn4836(m, i, l, k, l2, l4, l5)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f == 0 {
		b = g
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if E&64 != 0 {
		b = g
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	n = F - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		b = g
		goto a
	}
	o = f
	p = g
k:
	Fn9443(m, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	b = p
	goto a
h:
	if l3&8 == 0 {
		goto d
	}
	if l5 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	y = Fn11852(m, l5, 0, 9280592, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
d:
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e == 0 {
		b = d
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if A&64 != 0 {
		b = d
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	j = B - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j == 0 {
		o = e
		p = d
		goto k
	}
	b = d
	goto a
i:
	C = *(*int32)(unsafe.Add(a, uint32(h)+12))
	k = C
	l = h + 16
	goto j
}
func Fn4840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var E, b, F, s, t, l, e, n, f, o, G, H, p, u, v, w int32
	var h, i, I, J, K, x, y, j, q, L, N, z, k, O, r, A int32
	var g, c, P, B, C, D, Q, R, S, T, d int32
	E = m.G0
	b = E - 16
	m.G0 = b
	if l5 != 0 {
		goto e
	}
f:
	F = Fn28022(m, l0)
	a = m.M
	if F != l1 {
		d = 0
		goto a
	}
	s = 9215587
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if t != 0 {
		goto g
	}
	w = s
h:
	h = w
	i = 0
b:
	I = Fn27873(m, i)
	a = m.M
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	K = Fn27873(m, J)
	a = m.M
	x = I - K
	if x != 0 {
		goto i
	}
	y = 7
j:
	j = l0 + y
	if x != 0 {
		goto k
	}
	q = l1 - 7
l:
	L = Fn4831(m, j, q, b+12, b+8, l3, l4, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if L != -1 {
		r = z
		goto d
	}
	if z == -1 {
		r = 0
		goto d
	}
	k = 0
	if l5 == k {
		d = k
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if O != 0 {
		d = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = j
	d = k
a:
	m.G0 = b + 16
	return d
e:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	goto f
g:
	l = l0 + 1
	e = s
	n = 6
	f = t
m:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if o == 0 {
		h = e
		i = f
		goto b
	}
	if n == 0 {
		h = e
		i = f
		goto b
	}
	if f != o {
		goto n
	}
o:
	p = 1
	u = e + p
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if v != 0 {
		l = l + p
		e = u
		n = n - p
		f = v
		goto m
	}
	w = u
	goto h
n:
	G = Fn27873(m, f)
	a = m.M
	H = Fn27873(m, o)
	a = m.M
	if G != H {
		h = e
		i = f
		goto b
	}
	goto o
i:
	y = 0
	goto j
k:
	q = l1
	goto l
c:
	return 0
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = A - j + r
	c = Fn9490(m, g&-8+24)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	B = c + 16
	if g != 0 {
		goto p
	}
q:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(g+B))) = uint8(C)
	if l2 == C {
		d = c
		goto a
	}
	D = r + A
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if Q != 0 {
		goto r
	}
	T = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = T
	d = c
	goto a
p:
	base.MemoryCopy(m, B, j, g)
	goto q
r:
	R = Fn4839(m, D, q-g, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = R
	d = c
	goto a
}
func Fn4914(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, p, b, q, f, r, c, s, t, g, u, v, d, w, x, h int32
	var y, z, i, j, k, l, n, o, A, B, C, D, E, F int32
	e = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 2 {
		goto d
	}
	c = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if s == 4 {
		goto e
	}
	g = 1
	u = Fn9553(m, c, b+28, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		i = c
		j = g
		goto f
	}
g:
	d = l0 - -64
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if w == 4 {
		goto h
	}
	h = 2
	y = Fn9553(m, d, b+24, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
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
	Fn9530(m, n, l, o, o, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if B < 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if D < 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = 63
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	F = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[33])) = F
	goto b
d:
	f = 2
	Fn9529(m, f, f)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		k = e
		l = e
		n = 1
		goto i
	}
a:
	return
e:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	goto g
h:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	goto c
j:
	*(*int64)(unsafe.Add(a, uint32(b))) = 9223372032559808512
	Fn9538(m, 1, 8959199, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
k:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 9223372032559808512
	Fn9538(m, 2, 8959199, b+16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4987(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, c, f, s, g, t, e, u, h, i, v, w, j, k, l, n int32
	var x, y, d, z, b, A, o, B, C, D, E, F, p, G, H, I int32
	var J, q int32
	r = m.G0
	c = r - 16
	m.G0 = c
	f = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != f {
		goto d
	}
	e = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u == 4 {
		goto e
	}
	i = 1
	v = Fn9553(m, e, c+12, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto f
	}
	j = i
	k = e
	l = 9
g:
	n = 0
	Fn9530(m, l, j, n, n, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
c:
	if d <= 0 {
		goto h
	}
	b = Fn9490(m, d&2147483640+24)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	o = b + 16
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = Fn4941(m, o, B, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == -1 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(o+H))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if J&64 != 0 {
		goto j
	}
	q = 262
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
	goto b
f:
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = y
	goto c
d:
	g = 1
	Fn9529(m, g, g)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		j = 0
		k = 0
		l = f
		goto g
	}
a:
	return
e:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = h
	goto c
h:
	Fn9538(m, 1, 9213396, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
i:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if E&64 != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	p = F - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		goto b
	}
	Fn9443(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
j:
	q = 6
	goto k
}
func Fn5438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, d, i, j, k, l, n int32
	_ = l
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	g = Fn9565(m, f, 9053415, b)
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
	l = Fn9987(m, l3, 8590692, 0)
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
func Fn5452(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	D = Fn9235(m, f, 3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto e
h:
	l = Fn11418(m, 8929623, 30)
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
	s = Fn9235(m, r, 19)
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
	o = Fn5455(m, l0)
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
	A = Fn9490(m, h)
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
	Fn9443(m, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+124)) = 0
	goto n
p:
	y = Fn9441(m, h)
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
func Fn5468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var E, b, c, F, G, H, I, o, i, h, d, j, p, q, r, J int32
	var s, t, u, v, k, w, K, x, L, N, e, f, O, y, z, P int32
	var Q, R, S, l, T, A int32
	var B, C, D, n, g int64
	E = m.G0
	b = E - 16
	m.G0 = b
	c = Fn5463(m, l2, b+12)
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
	Fn9593(m, l3, 0)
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
	Fn9443(m, c)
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
	Fn9591(m, l3, base.I32_wrap_i64(g))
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
	f = Fn9490(m, e&-8+24)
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
	Fn9598(m, l3, i, Q-1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 float64, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var b, l, d, n, j, c, h, g, e, f, o, k, p, i int32
	b = Fn9498(m, 1, 176)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = Fn9490(m, l1&-8+24)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	j = d + 16
	if l1 != 0 {
		goto c
	}
d:
	c = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*uint8)(unsafe.Add(a, uint32(l1+j))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 10
	h = l7 * 1000
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	g = b + 48
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(base.B2i32(l5 != c))
	if l5 == c {
		goto b
	}
	if l6 == 0 {
		goto b
	}
	e = Fn28022(m, l6)
	a = m.M
	f = Fn9490(m, e&-8+24)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	k = f + 16
	if e != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(k+e))) = uint8(p)
b:
	i = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+120)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = l4
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	return b
a:
	return 0
c:
	base.MemoryCopy(m, j, l0, l1)
	goto d
e:
	base.MemoryCopy(m, k, l6, e)
	goto f
}
func Fn5913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, c, f, h, g, b, p, q, r, d, s, t, u, i, v, w int32
	var j, x, k, y, z, A, B, l, e int32
	var n int64
	o = m.G0
	c = o - 1040
	m.G0 = c
	if l1 != 0 {
		goto d
	}
e:
	e = 0
c:
	m.G0 = c + 1040
	return e
d:
	f = -1
	h = l1
	g = l2
f:
	b = Fn9498(m, 1, 40)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	q = Fn5456(m, l0, b, c+1032)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q < 0 {
		e = f
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+1032))
	n = base.I64_extend_i32_s(d)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	switch s - 36 {
	case 0:
		goto g
	default:
		e = f
		goto c
	case 6:
		goto h
	case 7, 9:
		goto i
	case 22:
		goto j
	}
k:
	goto e
a:
	return 0
b:
	l = h - 1
	if l != 0 {
		h = l
		g = g + 4
		goto f
	}
	goto k
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	goto b
h:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	if d <= 0 {
		goto b
	}
	k = Fn9498(m, d, 4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	A = Fn5913(m, l0, z, k, l3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if 0 <= A {
		goto b
	}
	e = f
	goto c
g:
	if d < 0 {
		goto b
	}
	j = Fn5457(m, l0, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	if j != 0 {
		goto b
	}
	e = f
	goto c
i:
	t = Fn5449(m, l0, c, 1024, c+1036)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t < 0 {
		e = f
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+1036))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(i)
	if l3 == 0 {
		goto b
	}
	v = Fn9500(m, c, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	goto b
}
func Fn6503(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn9473(m)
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
	Fn27541(m, d, 32)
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
	P = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Q = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	R = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	U = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	V = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	Fn27422(m, b, d, 32)
	a = m.M
	Fn27424(m, b, e)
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
	Fn27495(m, o, e)
	a = m.M
	E = m.G0
	p = 176
	f = E - p
	m.G0 = f
	k = f + 96
	Fn27481(m, k, d+112)
	a = m.M
	q = f + 48
	Fn27483(m, q, o, k)
	a = m.M
	Fn27483(m, f, d+72, k)
	a = m.M
	Fn27480(m, h, f)
	a = m.M
	Fn27480(m, f+144, q)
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
	Fn9528(m)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		return
	}
a:
	return
}
func Fn6507(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, f, g, h, i, j, k, l, n, b, o, d, p int32
	var q, r, s, t, u, v, w, x int64
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	g = Fn9565(m, f, 8580701, c)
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
	b = Fn9471(m)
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
	i = *(*int32)(unsafe.Add(a, _consts[42]))
	Fn6481(m, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
d:
	l = *(*int32)(unsafe.Add(a, _consts[43]))
	Fn9541(m, l, 1, 8749185, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6550(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, d, p, q, r, s, t, u, v, w, e, x, h, y, z, c int32
	var A, j, b, B, C, D, E, F, g, f, G, i, H, I, J, k int32
	var K, L, l int32
	var n, N, O, P, Q, R, S, T, U, V, W, X, Y int64
	o = m.G0
	d = o - 16
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	q = Fn9565(m, p, 8580701, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if u != 64 {
		goto d
	}
	e = Fn9468(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 137438953472
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	h = e + 16
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	z = m.G0
	c = z + -64
	m.G0 = c
	A = m.G0
	j = 208
	b = A - j
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	N = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	O = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	P = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	R = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	S = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	T = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	U = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	Fn27422(m, b, y, 32)
	a = m.M
	Fn27424(m, b, c)
	a = m.M
	m.G0 = b + j
	V = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = W
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	C = B & 248
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(C)
	X = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(h))) = X
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	E = D&63 | 64
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(E)
	Y = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = Y
	F = m.G0
	g = F - 16
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	f = 0
e:
	G = *(*int32)(unsafe.Add(a, uint32(g)+12))
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(G+f))) = uint8(i)
	H = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*uint8)(unsafe.Add(a, uint32(H+f+1))) = uint8(i)
	I = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*uint8)(unsafe.Add(a, uint32(I+f+2))) = uint8(i)
	J = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*uint8)(unsafe.Add(a, uint32(J+f+3))) = uint8(i)
	k = f + 4
	if 64 != k {
		f = k
		goto e
	}
	m.G0 = c - -64
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(K)
	L = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if L&64 != 0 {
		goto f
	}
	l = 262
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
b:
	m.G0 = d + 16
	return
a:
	return
c:
	s = *(*int32)(unsafe.Add(a, _consts[42]))
	Fn6481(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
d:
	v = *(*int32)(unsafe.Add(a, _consts[43]))
	Fn9541(m, v, 1, 8748365, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
f:
	l = 6
	goto g
}
func Fn6640(m *base.Module, l0 int32) int32 {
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
	x = Fn11542(m, r)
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
	d = Fn11500(m, h)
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
	G = Fn11503(m, d)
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
	N = Fn11286(m, g)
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
	u = Fn11503(m, r)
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
	J = Fn11542(m, e)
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
	D = Fn11261(m)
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
func Fn6679(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var O, b, x, c, P, Q, f, R, S, T, y, U, V, g, k, z int32
	var W, X, A, l, i, Y, Z, n, o, aa, B, ab, p, q, ac, C int32
	var r, ad, ae, D, af, ag, ah, ai, aj, E, ak, al, F, am, G, d int32
	var e, an, H, ao, s, t, ap, I, J, aq, u, v, ar, K, h, as int32
	var w, at, au, L, j, N, av, aw, ax int32
	_, _, _ = ad, as, aw
	O = m.G0
	b = O - 32
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = x - 56
	P = Fn6640(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	S = Fn9565(m, R, 8720096, b+16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == -1 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if y < 0 {
		goto f
	}
	U = Fn6640(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(U)))
	k = x - 36
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if z == -1 {
		goto j
	}
	X = *(*int32)(unsafe.Add(a, _consts[44]))
	A = 4
	l = X + z*12 + A
	i = *(*int32)(unsafe.Add(a, uint32(g)+20))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if Y&A != 0 {
		goto k
	}
	if i != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
g:
	ad = Fn6652(m, c, g)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D - 1
	if D <= 0 {
		goto m
	}
	af = Fn6640(m, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(af)))
	ai = Fn6680(m, c, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto h
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	av = *(*int32)(unsafe.Add(a, _consts[45]))
	aw = Fn10008(m, av, 0, 8846043, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
e:
	m.G0 = b + 32
	return
a:
	return
j:
	Fn6651(m, g, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(l))) = r
	goto g
i:
	r = i
	goto c
l:
	ab = *(*int32)(unsafe.Add(a, uint32(g)+16))
	p = 0
	q = ab + 8
n:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ac != 0 {
		r = p
		goto c
	}
	C = p + 1
	if i != C {
		p = C
		q = q + 24
		goto n
	}
	goto i
o:
	Z = *(*int32)(unsafe.Add(a, uint32(g)+16))
	n = 0
	o = Z + 8
p:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aa != 0 {
		r = n
		goto c
	}
	B = n + 1
	if i != B {
		n = B
		o = o + 16
		goto p
	}
	goto i
k:
	if i != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	goto g
m:
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if E == -1 {
		goto q
	}
	F = E
r:
	am = *(*int32)(unsafe.Add(a, _consts[44]))
	G = 4
	d = *(*int32)(unsafe.Add(a, uint32(f)+20))
	e = *(*int32)(unsafe.Add(a, uint32(am+F*12+G)))
	an = *(*int32)(unsafe.Add(a, uint32(f)+8))
	H = an & G
	if H == 0 {
		goto s
	}
	J = 3
	if uint32(d) <= uint32(e) {
		j = J
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)+16))
	u = e
	v = aq + e<<4 + 8
t:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ar != 0 {
		h = u
		goto d
	}
	K = u + 1
	if d != K {
		u = K
		v = v + 16
		goto t
	}
	j = J
b:
	N = j
u:
	if N != 3 {
		goto e
	}
	goto f
q:
	Fn6651(m, f, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	F = al
	goto r
d:
	as = base.B2i32(uint32(d) <= uint32(h))
	if uint32(d) <= uint32(h) {
		goto v
	}
	w = 2
w:
	if H != 0 {
		j = w
		goto b
	}
	if uint32(d) <= uint32(h) {
		j = w
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)+16))
	au = *(*int32)(unsafe.Add(a, uint32(at+h*24)+20))
	if au != 0 {
		goto x
	}
	L = 2
y:
	j = L
	goto b
s:
	if uint32(d) <= uint32(e) {
		h = e
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)+16))
	s = e
	t = ao + e*24 + 8
z:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ap != 0 {
		h = s
		goto d
	}
	I = s + 1
	if d != I {
		s = I
		t = t + 24
		goto z
	}
	N = 3
	goto u
v:
	w = 3
	goto w
x:
	L = 1
	goto y
}
func Fn6818(m *base.Module, l0 int32) {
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
	Fn9443(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto g
o:
	Fn28045(m, c)
	a = m.M
	goto c
a:
	return
h:
	q = Fn9268(m, h, e)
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
	Fn9443(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto l
p:
	Fn28045(m, d)
	a = m.M
	goto d
m:
	Fn11805(m, l0+72)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	goto n
}
func Fn7055(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, t, f, u, j, v, w, b, c, k, l, d, x, y, z, A int32
	var e, B, C, n, D, E, o, F, g, p, G, H, I, J, h, K int32
	var q, r, L, s, N, O, P int32
	i = 25639280
	t = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, _consts[47])) = t
	f = l0 - 88
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if u == 0 {
		goto a
	}
	j = l0 - 84
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if v < 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[47]))
	b = w
	c = 0
	k = -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	d = l + c
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d+17))))
	if x != 0 {
		goto d
	}
	g = b
	p = l
e:
	G = *(*int32)(unsafe.Add(a, uint32(p+c)))
	H = *(*int32)(unsafe.Add(a, _consts[48]))
	if H == g {
		goto f
	}
	h = g
g:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	K = *(*int32)(unsafe.Add(a, _consts[47]))
	q = K + 16
	*(*int32)(unsafe.Add(a, _consts[47])) = q
	r = k + 1
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if r < L {
		b = q
		c = c + 40
		k = r
		goto c
	}
a:
	s = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	N = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (N - s) >> 4
	O = Fn11544(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	return O
d:
	y = *(*int32)(unsafe.Add(a, _consts[48]))
	if y == b {
		goto h
	}
	e = b
i:
	B = *(*int32)(unsafe.Add(a, uint32(d+8)))
	C = *(*int32)(unsafe.Add(a, uint32(d+12)))
	n = 16
	D = *(*int32)(unsafe.Add(a, uint32(d+n)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	E = *(*int32)(unsafe.Add(a, _consts[47]))
	o = E + n
	*(*int32)(unsafe.Add(a, _consts[47])) = o
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	g = o
	p = F
	goto e
h:
	Fn11225(m, i)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		A = *(*int32)(unsafe.Add(a, _consts[47]))
		e = A
		goto i
	}
b:
	return 0
f:
	Fn11225(m, i)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[47]))
	h = J
	goto g
}
func Fn7061(m *base.Module, l0 int32) int32 {
	a := m.M
	var U, V, b, W, X, g, Y, Z, aa, h, ab, ac, ad, i, ae, af int32
	var ag, j, ah, ai, aj, s, p, ak, t, k, q, al, u, am, an, v int32
	var l, w, ao, e, f, x, ap, r, y, z, aq, A, ar, B, C, D int32
	var n, E, o, F, G, H, I, J, K, c, d, L, N, O, P, Q int32
	var R, S, T int32
	var as, at, au, av, aw, ax, ay, az, aA, aB int64
	U = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = Fn9490(m, (U-int32(uint32(V^-1)>>30)&1)<<4+136)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.MemoryFill(m, b, int32(0), int32(88))
	X = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	g = Fn9464(m)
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
	h = Fn9464(m)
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
	i = Fn9464(m)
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
	j = Fn9464(m)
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
	s = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	p = b + 88
	Fn11602(m, p, l0)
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
	am = *(*int32)(unsafe.Add(a, _consts[49]))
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
func Fn7113(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	z = Fn11571(m, l0, l1, l2)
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
	S = Fn11669(m, b)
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
	Fn11645(m, 18)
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
func Fn7291(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, c int32
	var b, f, e int64
	d = 0
	*(*uint8)(unsafe.Add(a, _consts[50])) = uint8(d)
	b = 0
	*(*int64)(unsafe.Add(a, _consts[51])) = b
	base.MemoryFill(m, int32(25553988), d, int32(260))
	*(*int32)(unsafe.Add(a, _consts[52])) = d
	*(*int64)(unsafe.Add(a, _consts[53])) = b
	*(*int64)(unsafe.Add(a, _consts[54])) = b
	*(*int64)(unsafe.Add(a, _consts[55])) = b
	*(*int64)(unsafe.Add(a, _consts[56])) = b
	*(*int64)(unsafe.Add(a, _consts[57])) = b
	*(*int64)(unsafe.Add(a, _consts[58])) = b
	*(*int64)(unsafe.Add(a, _consts[59])) = b
	*(*int64)(unsafe.Add(a, _consts[60])) = b
	*(*int64)(unsafe.Add(a, _consts[61])) = b
	*(*int64)(unsafe.Add(a, _consts[62])) = b
	*(*int32)(unsafe.Add(a, _consts[63])) = d
	f = -1
	*(*int64)(unsafe.Add(a, _consts[64])) = f
	*(*int32)(unsafe.Add(a, _consts[65])) = -1
	*(*int64)(unsafe.Add(a, _consts[66])) = f
	Fn11260(m, 25553932, 1, 5665, d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	c = 0
	*(*int32)(unsafe.Add(a, _consts[67])) = c
	e = 0
	*(*int64)(unsafe.Add(a, _consts[68])) = e
	*(*int32)(unsafe.Add(a, _consts[69])) = c
	*(*int64)(unsafe.Add(a, _consts[70])) = e
	*(*int32)(unsafe.Add(a, _consts[71])) = c
	*(*int64)(unsafe.Add(a, _consts[72])) = e
	*(*int32)(unsafe.Add(a, _consts[73])) = c
	*(*int32)(unsafe.Add(a, _consts[74])) = c
	*(*int64)(unsafe.Add(a, _consts[8])) = e
	*(*int32)(unsafe.Add(a, _consts[75])) = c
	return c
}
func Fn7528(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, p, b, d, h, q, i, r, j, k, s, t, u, v, w, x int32
	var y, z, f, A, g, l, B, n, C, e, D, E, F, G, o int32
	_, _ = D, F
	c = 0
	p = m.G0
	b = p - 528
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if d == c {
		goto e
	}
	h = l1 + 66
	q = Fn28017(m, h, 9227541)
	a = m.M
	i = q + h
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if r != 0 {
		goto f
	}
	j = 0
g:
	if j == 0 {
		e = c
		goto b
	}
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(k)
	s = Fn9249(m, d, b+16, 511, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		g = c
		goto d
	}
h:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if 9 < uint32((u-48)&255) {
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if 9 < uint32((v-48)&255) {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if 9 < uint32((w-48)&255) {
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	if x == 32 {
		goto i
	}
c:
	y = Fn9249(m, d, b+16, 511, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto h
	}
	g = c
d:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	if l != 0 {
		goto j
	}
	n = c
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 16
	Fn9220(m, l0, n, 8, 2, 1, 60, 8561890, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = -1
b:
	D = Fn9245(m, d, 9351911, 6)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn9235(m, d, 3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = 0
	o = e
l:
	m.G0 = b + 528
	return o
e:
	o = c
	goto l
f:
	j = i
	goto g
a:
	return 0
i:
	f = Fn28007(m, b+16, 0, 10)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if f == 226 {
		e = c
		goto b
	}
	if f == 250 {
		e = c
		goto b
	}
	g = f
	goto d
j:
	B = *(*int32)(unsafe.Add(a, uint32(l)+16))
	n = B
	goto k
}
func Fn7577(m *base.Module, l0 int32, l1 int32) {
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
	E = Fn9553(m, i, c+12, o)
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
	Fn9530(m, r, p, s, s, q)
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
	T = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[76])))
	h = T
d:
	d = Fn28022(m, h)
	a = m.M
	e = Fn9490(m, d&-8+24)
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
	Fn9529(m, l, l)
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
	I = 25563512
	t = 0
	J = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if J&4 != 0 {
		goto o
	}
	v = *(*int32)(unsafe.Add(a, _consts[78]))
	O = *(*int32)(unsafe.Add(a, _consts[79]))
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
		h = 8701135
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
	K = *(*int32)(unsafe.Add(a, _consts[80]))
	if uint32(b) < uint32(K) {
		goto q
	}
r:
	g = 0
	goto f
q:
	L = *(*int32)(unsafe.Add(a, _consts[78]))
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
func Fn7667(m *base.Module, l0 int32) int32 {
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
	aq = Fn7668(m, l0, ap, 1)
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
func Fn7809(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, u, f, v, g, h, w, i, j, k, l, x, n, o, p, y int32
	var b, c, q, r, z, d, s, A, B, C, D, E, F, G, H, I int32
	var J, t, K int32
	e = 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != e {
		goto d
	}
	h = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 7 {
		goto e
	}
	i = 1
	j = 9
	k = h
	l = 6
f:
	Fn9530(m, j, i, 0, l, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
e:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	o = *(*int32)(unsafe.Add(a, _consts[8]))
	if o == 0 {
		goto g
	}
	b = o
h:
	c = Fn11258(m, n, 8702188, 6)
	a = m.M
	if c == 0 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if q == 10 {
		goto i
	}
	d = c
	s = q
j:
	if s&255 != 7 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = Fn11258(m, A, 8852748, 10)
	a = m.M
	if B != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	D = Fn11258(m, C, 8806441, 11)
	a = m.M
	if D != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = Fn11258(m, E, 8604401, 13)
	a = m.M
	if F == 0 {
		goto b
	}
c:
	Fn11882(m, 8433889, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return
d:
	f = 1
	Fn9529(m, f, f)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		g = 0
		i = g
		j = e
		k = 0
		l = g
		goto f
	}
a:
	return
g:
	p = Fn9271(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = p
	b = p
	goto h
b:
	H = Fn7801(m, b, n)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != -1 {
		goto k
	}
l:
	return
i:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	d = r + 8
	s = z
	goto j
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	goto l
}
func Fn7827(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, b, w, i, x, j, k, y, z, c, A, B, C, D, l, n int32
	var o, p, d, q, E, r, s, F, G, e, f, g, h, H, I, t int32
	var J, K, L, N, O, u, P int32
	v = m.G0
	b = v - 16
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != 2 {
		goto f
	}
	k = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == 9 {
		goto g
	}
h:
	l = 1
	n = *(*int32)(unsafe.Add(a, _consts[42]))
	if n != 0 {
		goto i
	}
	o = 9
j:
	if n != 0 {
		goto k
	}
	p = 14
l:
	e = l
	f = o
	g = k
	h = p
b:
	Fn9530(m, f, e, 0, h, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return
d:
	if 3 <= uint32(t) {
		goto m
	}
	Fn9213(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = Fn9284(m, q, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto n
	}
	u = 3
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	Fn9216(m, q)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto c
p:
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = I
	goto d
f:
	i = 2
	Fn9529(m, i, i)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		j = 0
		e = j
		f = 1
		g = 0
		h = j
		goto b
	}
a:
	return
e:
	d = l0 - -64
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if E == 4 {
		goto q
	}
	s = 2
	F = Fn9553(m, d, b+12, s)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto p
	}
	e = s
	f = 9
	g = d
	h = 0
	goto b
g:
	z = *(*int32)(unsafe.Add(a, _consts[81]))
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if z == A {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, _consts[82]))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if B == C {
		goto e
	}
	Fn9537(m, 1, 8869335, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto h
i:
	o = l
	goto j
k:
	p = 0
	goto l
q:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	t = r
	goto d
m:
	Fn9538(m, 2, 9053619, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
n:
	u = 2
	goto o
}
func Fn7849(m *base.Module, l0 int32, l1 int32) {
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
	Fn9530(m, f, h, 0, i, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return
e:
	Fn7848(m, J, I, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto c
m:
	Y = *(*int32)(unsafe.Add(a, _consts[14]))
	I = e
	J = Y
	goto e
n:
	if d != 0 {
		I = z
		J = d
		goto e
	}
	Fn9537(m, 1, 8677919, 0)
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
	k = *(*int32)(unsafe.Add(a, _consts[10]))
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
	Fn11880(m, 8682150, b)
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
	Fn9529(m, r, 2)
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
	u = Fn9547(m, c, t)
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
	F = 8676233
u:
	H = F
	goto r
o:
	S = *(*int32)(unsafe.Add(a, _consts[12]))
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
func Fn7925(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, w, x, y, k, z, c, A, l, n, B, o, C, d, p, q int32
	var D, r, s, t, u, E, F, e, G, b, H, I, J, v, K, L int32
	var N, O, g, h, i, j, P, Q int32
	f = 0
	w = m.G0
	m.G0 = w - 32
	x = m.G0
	if x < f {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 2 {
		goto f
	}
	c = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A != 6 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o != 0 {
		d = o
		goto c
	}
	C = *(*int32)(unsafe.Add(a, 12))
	r = C
	s = 0
h:
	t = l0 - -64
	u = Fn11261(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if F == 10 {
		goto i
	}
	b = t
j:
	Fn11806(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	v = b
k:
	K = Fn9500(m, s+16, r)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[83]))
	m.T0[N].(func(*base.Module, int32, int32, int32))(m, 3, K, v)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	Q = m.G0
	m.G0 = Q + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn9530(m, g, j, 0, i, h)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto d
f:
	k = 2
	Fn9529(m, k, k)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		g = 1
		h = 0
		i = f
		j = f
		goto b
	}
a:
	return
c:
	p = 16
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = Fn28022(m, d+p)
	a = m.M
	if q == D {
		r = q
		s = d
		goto h
	}
	g = 9
	h = c
	i = p
	j = 1
	goto b
g:
	l = 1
	n = Fn9547(m, c, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if n != 0 {
		d = n
		goto c
	}
	g = 9
	h = c
	i = 16
	j = l
	goto b
l:
	I = Fn9646(m, e, u)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == -1 {
		goto d
	}
	v = e + 8
	goto k
i:
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	G = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if G != 0 {
		goto l
	}
	b = e + 8
	goto j
}
func Fn8090(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, D, c, E, j, F, G, p, H, I, q, d, r, k, b, e int32
	var J, s, K, l, n, t, u, v, f, w, g, x, L, N, y, z int32
	var O, P, Q, h, A, o, B, C, R int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(i-4) <= 4294967292 {
		goto e
	}
	j = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if F == 6 {
		goto f
	}
	p = Fn9547(m, j, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if p != 0 {
		q = p
		goto d
	}
	Fn9530(m, 9, 1, 0, 4, j)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return
e:
	Fn9529(m, 1, 3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = 0
	Fn9530(m, 1, c, c, c, c)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		return
	}
a:
	return
d:
	if i != 1 {
		goto g
	}
	o = 0
	B = 0
h:
	if o != 0 {
		goto i
	}
	C = 0
j:
	Fn8082(m, l0, l1, q, C, l2, l2, B)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return
f:
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	q = G
	goto d
g:
	d = l0 - -64
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if r == 8 {
		goto k
	}
	y = r
l:
	if y&255 == 1 {
		h = 0
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[84]))
	if z == 0 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(z)+4))
	Fn9530(m, 4, 2, P+16, 0, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return
b:
	if i == 3 {
		goto n
	}
	A = 0
o:
	o = h
	B = A
	goto h
k:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	b = *(*int32)(unsafe.Add(a, _consts[84]))
	if b == 0 {
		h = k
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if e == b {
		h = k
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if J&1 != 0 {
		goto p
	}
	v = e
q:
	f = *(*int32)(unsafe.Add(a, uint32(v)+8))
	w = base.B2i32(f == b)
	if f == b {
		g = w
		goto c
	}
	if f != 0 {
		v = f
		goto q
	}
	g = w
c:
	x = g
r:
	if x != 0 {
		goto s
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	y = N
	goto l
p:
	s = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if s == 0 {
		goto t
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+288))
	l = K
	n = s - 1
u:
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	u = base.B2i32(t == b)
	if t == b {
		g = u
		goto c
	}
	if n != 0 {
		l = l + 4
		n = n - 1
		goto u
	}
	g = u
	goto c
t:
	x = 0
	goto r
s:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	h = L
	goto b
m:
	Fn9530(m, 9, 2, 0, 19, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return
n:
	A = l0 + 80
	goto o
i:
	C = o - 8
	goto j
}
func Fn8648(m *base.Module, l0 int32) {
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
	w = *(*int32)(unsafe.Add(a, _consts[85]))
	m.T0[w].(func(*base.Module, int32, int32))(m, f, b&1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto j
k:
	y = *(*int32)(unsafe.Add(a, _consts[85]))
	m.T0[y].(func(*base.Module, int32, int32))(m, g, b&1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	goto l
m:
	A = *(*int32)(unsafe.Add(a, _consts[85]))
	m.T0[A].(func(*base.Module, int32, int32))(m, h, b&1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	goto n
o:
	C = *(*int32)(unsafe.Add(a, _consts[85]))
	m.T0[C].(func(*base.Module, int32, int32))(m, i, b&1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 0
	goto p
q:
	E = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[E].(func(*base.Module, int32))(m, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = 0
	goto r
}
func Fn8770(m *base.Module, l0 int32, l1 int32) int32 {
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
	m.T0[y].(func(*base.Module, int32, int32, int32, int32))(m, k, 2030, 9210829, 8919842)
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
	m.T0[B].(func(*base.Module, int32, int32, int32, int32))(m, e, 2034, 9210829, 8617929)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	i = 1
	goto c
g:
	I = *(*int32)(unsafe.Add(a, _consts[87]))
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
	Fn11805(m, r)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+36))
	s = N
	goto j
}
func Fn9003(m *base.Module, l0 int32) int32 {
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
	V = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if V&y == 0 {
		d = f
		goto a
	}
	W = *(*int32)(unsafe.Add(a, _consts[89]))
	if W == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, _consts[90]))
	if X == 0 {
		goto e
	}
	Fn8984(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Fn8929(m, 8704738, 1, 8519015, 0)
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
	aa = 25635968
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if z == 0 {
		goto l
	}
	o = z
m:
	p = *(*int32)(unsafe.Add(a, _consts[91]))
	ad = *(*int32)(unsafe.Add(a, _consts[92]))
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
	ag = Fn28009(m, h+16, b+16, C)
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
	al = 25636012
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if G == 0 {
		goto s
	}
	t = G
t:
	u = *(*int32)(unsafe.Add(a, _consts[93]))
	ao = *(*int32)(unsafe.Add(a, _consts[94]))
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
	ar = Fn28009(m, k+16, c+16, J)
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
	ay = Fn11755(m, 25635888, e+12)
	a = m.M
	az = m.ExcPending
	if az == 0 {
		T = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(T)+8)) = ay
		*(*int32)(unsafe.Add(a, _consts[89])) = T
		d = 0
		goto a
	}
b:
	return 0
l:
	ab = Fn11774(m, b)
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
	am = Fn11774(m, c)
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
func Fn9086(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	G = Fn9500(m, b, e-b)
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
	D = Fn9499(m, b)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		A = *(*int32)(unsafe.Add(a, uint32(l1)))
		F = Fn28022(m, A)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l1))) = F + A
		return D
	}
h:
	return 0
}
func Fn9121(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, i, f, w, x, y, b, n, c, z, j, k, g, A, B, C int32
	var d, o, D, E, p, F, q, r, s, t, e, h, G, H, I, l int32
	var J, K, L, N int32
	var u int64
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if v&2 != 0 {
		goto f
	}
	x = Fn9498(m, 1, 12)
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
	B = Fn9498(m, 1, 48)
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
	H = Fn9498(m, c, 8)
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
	f = Fn28044(m, i)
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
	g = Fn28044(m, k)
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
	Fn11260(m, d, o, 0, j)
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
	Fn9443(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	return -1
u:
	Fn28045(m, b)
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
	h = Fn28044(m, e)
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
	Fn9136(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if L&2 != 0 {
		goto y
	}
	Fn9443(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	return -1
y:
	Fn28045(m, b)
	a = m.M
	goto z
}
func Fn9154(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, c, l, f, g, n, h, w, o, b, x, p, y, i, z, A int32
	var j, B, C, D, E, d, q, F, r, s, G, H, I, t, J, e int32
	var u, K, k int32
	v = m.G0
	c = v - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, _consts[74]))
	if l != 0 {
		goto d
	}
	f = 25636912
e:
	g = Fn28022(m, l0)
	a = m.M
	n = Fn11258(m, f, l0, g)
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
	e = 9275878
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	u = 0
	Fn8929(m, u, 2, e, c)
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
	h = 9275917
	w = Fn28022(m, l0)
	a = m.M
	o = Fn28010(m, l0, 46, w+1)
	a = m.M
	if o == 0 {
		e = h
		goto b
	}
	b = Fn9493(m, 1, g, 3)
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
	A = Fn28022(m, b)
	a = m.M
	j = Fn11258(m, f, b, A)
	a = m.M
	if j != 0 {
		goto l
	}
	d = 0
m:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(q)
	F = Fn28022(m, b)
	a = m.M
	r = Fn28010(m, b, 46, F+1)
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
	Fn9443(m, b)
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
	Fn9443(m, b)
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
func Fn9236(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	W = Fn9244(m, l0, U, V)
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
	Fn9152(m, c)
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
	e = Fn9149(m, l0, l1, l2, u, u)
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
	Fn9152(m, d)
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
func Fn9273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, d, b, o, i, p, q, r, s, g, t, j, u, v, w, x int32
	var y, z, e, A, B, f, C, k, D, c, E, l, F, G, H, I int32
	var h, J, K, L int32
	_ = K
	n = m.G0
	d = n - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(o) < 2 {
		goto d
	}
	i = Fn11286(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if q&64 != 0 {
		g = i
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r - 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = s
b:
	t = Fn28022(m, l1)
	a = m.M
	j = Fn11258(m, g, l1, t)
	a = m.M
	if j == 0 {
		goto e
	}
	e = j
f:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if A == 10 {
		goto g
	}
	f = l3
h:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if C != 0 {
		goto i
	}
j:
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(E) < 2 {
		goto k
	}
	l = Fn11286(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if G&64 != 0 {
		h = l
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = H - 1
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	h = I
c:
	J = Fn28022(m, l2)
	a = m.M
	K = Fn11300(m, h, l2, J, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.G0 = d + 16
	return
d:
	g = b
	goto b
a:
	return
e:
	u = Fn11261(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = Fn28022(m, l1)
	a = m.M
	y = Fn11300(m, w, l1, x, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = y
	goto f
g:
	B = *(*int32)(unsafe.Add(a, uint32(l3)))
	f = B + 8
	goto h
i:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
	goto j
k:
	h = c
	goto c
}
func Fn9325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, g, l, d, e, n, h, o, p, q, r, i, s, f, t, j int32
	var k, c int32
	b = 0
	if b <= l2 {
		c = b
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0)))
		l = *(*int32)(unsafe.Add(a, uint32(g)+40))
		d = l + l1<<5
		e = *(*int32)(unsafe.Add(a, uint32(d)+8))
		if e < 0 {
			c = b
		} else {
			n = *(*int32)(unsafe.Add(a, uint32(g)+36))
			h = n + e*36
			o = *(*int32)(unsafe.Add(a, uint32(h)+20))
			if o != l1 {
				c = b
			} else {
				p = *(*int32)(unsafe.Add(a, uint32(d)+20))
				if p != 0 {
					c = b
				} else {
					q = *(*int32)(unsafe.Add(a, uint32(d)+12))
					r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
					i = *(*int32)(unsafe.Add(a, uint32(r)+68))
					s = base.I32_div_s(l3-i, int32(28))
					if q != s {
						c = b
					} else {
						f = i + e*28
						t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
						switch t - 22 {
						case 0, 1, 2, 3, 4, 5, 6, 7, 8, 10, 11, 12, 13, 38, 51, 107, 108, 109, 110, 111, 129, 138, 144:
							j = 0
							*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
							*(*uint8)(unsafe.Add(a, uint32(f)+27)) = uint8(j)
							k = -1
							*(*int32)(unsafe.Add(a, uint32(h)+20)) = k
							*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
							c = 1
						default:
							c = b
						}
					}
				}
			}
		}
	}
	return c
}
func Fn9386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	W = 25638380
	X = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = e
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
	*(*int32)(unsafe.Add(a, _consts[95])) = X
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
	an = Fn28009(m, j+16, b+16, H)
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
	B = *(*int32)(unsafe.Add(a, _consts[95]))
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
	ah = Fn11551(m, ag, h)
	a = m.M
	if ah == 0 {
		goto j
	}
e:
	c = f
	goto a
r:
	z = Fn11331(m, d+88, b)
	a = m.M
	if z != 0 {
		goto C
	}
	goto s
j:
	c = -1
	goto a
D:
	ac = Fn10033(m)
	a = m.M
	h = ac
	goto E
F:
	C = Fn11550(m, h, d, b)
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
	ai = Fn11774(m, b)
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
func Fn9557(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, b, n, f, g, h, o, e, c, p, q, r, i, j, s, k int32
	var t, u, v, d int32
	var w float64
	l = m.G0
	b = l - 16
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, _consts[10]))
	f = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if f == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g == 0 {
		goto d
	}
	h = 0
	o = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if o < h {
		d = h
		goto b
	}
d:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if e == 6 {
		goto f
	}
	if uint32(e) <= 2 {
		goto g
	}
	if e != 3 {
		d = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0
	d = 1
b:
	m.G0 = b + 16
	return d
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = Fn11703(m, c, b+12, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	switch p - 4 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	d = 0
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j&64 != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	k = s - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto a
	}
	if j&128 != 0 {
		goto j
	}
	Fn9443(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	goto a
i:
	w = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = w
	i = 5
	goto e
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	i = 4
	goto e
c:
	return 0
j:
	Fn28045(m, c)
	a = m.M
	goto a
g:
	if e != 1 {
		goto k
	}
	u = Fn9549(m, 8493992, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	if u == 0 {
		d = 0
		goto b
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
}
func Fn9759(m *base.Module, l0 int32, l1 int32) {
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
	x = Fn11264(m, w)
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
	H = Fn11307(m, o, k, c)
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
	F = Fn11292(m, o, e, c)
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
	Fn9759(m, p, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn9778(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn9559(m, b, 1)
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
	Fn9535(m, 1, 4, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	s = b
h:
	Fn11805(m, s)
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
	C = *(*int32)(unsafe.Add(a, _consts[96]))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(C) <= uint32(int32(uint32(j-1)>>2)) {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[49]))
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
	o = Fn10044(m, c)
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
func Fn9847(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn9846(m, l0, k)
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
		g = 8897159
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
	x = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	q = 0
	y = *(*int32)(unsafe.Add(a, _consts[98]))
	z = Fn10008(m, y, q, 8897080, f)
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
	B = *(*int32)(unsafe.Add(a, _consts[98]))
	C = Fn9987(m, B, g, r)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	d = r
	goto b
m:
	g = 8880078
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
		g = 8897159
		goto a
	}
	goto d
k:
	switch l0 {
	case 0:
		g = 8390631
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
func Fn10045(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, g, h, d, i, j, e, f int32
	if l0 == 0 {
		goto a
	}
	b = l0
c:
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if g == 8 {
		goto d
	}
	if c != 0 {
		f = c
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d != 0 {
		goto f
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if e != 0 {
		b = e
		goto c
	}
a:
	f = 0
e:
	return f
d:
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	return h
f:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if i != 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10217(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn11691(m, c, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	b = p ^ 1
a:
	r = *(*int32)(unsafe.Add(a, _consts[42]))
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
	u = 25493620
	v = *(*int32)(unsafe.Add(a, _consts[99]))
	h = v - 1
	*(*int32)(unsafe.Add(a, _consts[99])) = h
	i = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if h == 0 {
		goto g
	}
h:
	w = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	if w != 1 {
		l = i
		goto b
	}
	n = i
i:
	A = Fn10127(m, l0, n)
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
	x = 25493620
	y = *(*int32)(unsafe.Add(a, _consts[99]))
	j = y - 1
	*(*int32)(unsafe.Add(a, _consts[99])) = j
	k = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if j == 0 {
		goto l
	}
m:
	z = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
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
	*(*int32)(unsafe.Add(a, _consts[99])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto h
k:
	return l1 + 56
l:
	*(*int32)(unsafe.Add(a, _consts[99])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto m
}
func Fn10299(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Y = Fn11312(m, l0, j)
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
	R = Fn11297(m, l0, g)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto d
	}
	k = R
	goto c
l:
	O = Fn10098(m, l0, e, b, l2)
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
func Fn10353(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, j, u, d, k, l, v, e, n, f, o, w, x, b, y int32
	var z, A, B, c, C, g, D, E, h, p, F, G, i, H, q, I int32
	var r, J, K, L, N int32
	_ = A
	s = m.G0
	m.G0 = s - 32
	t = m.G0
	if t < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + u
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if k == 12 {
		goto f
	}
	e = d
	n = k
g:
	if n&255 != 10 {
		b = e
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	o = f + 8
	w = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if w == 0 {
		b = o
		goto b
	}
	Fn10354(m, f, j, l1, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = o
h:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if C == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + E
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	if p&65280 == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = F + 1
c:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + G
	H = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if H == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	r = I - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn11804(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = m.G0
	m.G0 = N + 32
	return L + 28
e:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	z = *(*int32)(unsafe.Add(a, uint32(y<<2)+uint32(_consts[101])))
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, b, b, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = b
	goto h
f:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	e = l
	n = v
	goto g
a:
	return 0
}
func Fn10812(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn10124(m, h, r, b+12, s+t)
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
	G = Fn10809(m, l0, l1, e, c)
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
	Fn11804(m, y)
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
func Fn10934(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, l, n, o, p, q, r, s, t, c, f, u, g, d, h, v int32
	var i, e, w, x, j, y, z, k int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if l&2 != 0 {
		goto c
	}
	Fn11805(m, b+56)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn11805(m, b+72)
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
	n = Fn10932(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return n
	}
a:
	return 0
d:
	Fn11872(m, 8, 8871852, 0)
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
func Fn10995(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, f, h, i, o, d, p, q, r, s, t, g, j, u int32
	var c, v, k, w, e, x, y, z int32
	var A int64
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + n
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if h&1 != 0 {
		goto d
	}
	if f != 0 {
		goto e
	}
	if h&2 != 0 {
		c = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Fn10101(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[42]))
	if s != 0 {
		goto f
	}
	t = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	g = 25638056
	j = t
g:
	if j&255 != 10 {
		c = g
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	c = u + 8
c:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if v == 0 {
		e = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
	e = c
b:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn9836(m, l0+l, x&-4, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return l1 + 28
f:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	return z
d:
	switch f {
	case 0:
		goto h
	default:
	case 10:
		goto i
	}
j:
	d = Fn9465(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	A = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = A
	e = b
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto j
i:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = o + 1
	e = b
	goto b
a:
	return 0
e:
	g = b
	j = f
	goto g
}
func Fn11027(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn11021(m, c, e, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	b = 0
e:
	t = *(*int32)(unsafe.Add(a, _consts[42]))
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
	w = 25493620
	x = *(*int32)(unsafe.Add(a, _consts[99]))
	h = x - 1
	*(*int32)(unsafe.Add(a, _consts[99])) = h
	i = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if h == 0 {
		goto i
	}
j:
	y = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	if y == 1 {
		l = i
		goto b
	}
	d = i
c:
	return d
d:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = Fn11020(m, p, e, l0)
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
	C = Fn10127(m, l0, l)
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
	z = 25493620
	A = *(*int32)(unsafe.Add(a, _consts[99]))
	j = A - 1
	*(*int32)(unsafe.Add(a, _consts[99])) = j
	k = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if j == 0 {
		goto m
	}
n:
	B = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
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
	*(*int32)(unsafe.Add(a, _consts[99])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto j
l:
	return l1 + 56
m:
	*(*int32)(unsafe.Add(a, _consts[99])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto n
}
func Fn11031(m *base.Module, l0 int32, l1 int32) int32 {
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
	aj = 25493620
	ak = *(*int32)(unsafe.Add(a, _consts[99]))
	H = ak - 1
	*(*int32)(unsafe.Add(a, _consts[99])) = H
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if H == 0 {
		goto p
	}
q:
	I = l1 + al
	am = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	if am != 1 {
		s = I
		goto d
	}
	J = I
r:
	an = Fn10127(m, l0, J)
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
	ag = 25493620
	ah = *(*int32)(unsafe.Add(a, _consts[99]))
	F = ah - 1
	*(*int32)(unsafe.Add(a, _consts[99])) = F
	if F == 0 {
		goto s
	}
t:
	G = l1 + af
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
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
	Fn10099(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, _consts[42]))
	if W == 0 {
		d = 25638056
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
	T = Fn28009(m, f+16, c+16, w)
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
	O = Fn11774(m, c)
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
	*(*int32)(unsafe.Add(a, _consts[99])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto t
p:
	*(*int32)(unsafe.Add(a, _consts[99])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto q
}
func Fn11032(m *base.Module, l0 int32, l1 int32) int32 {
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
	q = Fn11691(m, d, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	b = q
a:
	s = *(*int32)(unsafe.Add(a, _consts[42]))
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
	v = 25493620
	w = *(*int32)(unsafe.Add(a, _consts[99]))
	i = w - 1
	*(*int32)(unsafe.Add(a, _consts[99])) = i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if i == 0 {
		goto h
	}
i:
	x = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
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
	B = Fn10127(m, l0, n)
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
	y = 25493620
	z = *(*int32)(unsafe.Add(a, _consts[99]))
	k = z - 1
	*(*int32)(unsafe.Add(a, _consts[99])) = k
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if k == 0 {
		goto l
	}
m:
	A = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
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
	*(*int32)(unsafe.Add(a, _consts[99])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto i
k:
	return l1 + 56
l:
	*(*int32)(unsafe.Add(a, _consts[99])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto m
}
func Fn11104(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, d, o, p, e, q, r, s, b, t, u, v, h, w, x int32
	var f, y, i, z, j, A, B, C, D, k, l, E, F, G, n int32
	_ = C
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if g&6 != 0 {
		goto d
	}
	e = l0 + c
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch q {
	case 0:
		goto e
	default:
		b = e
	case 10:
		goto f
	}
a:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if t == 7 {
		goto g
	}
	h = 0
h:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if w&6 == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if y == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	j = z - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn11804(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
b:
	if h != 0 {
		goto i
	}
	C = 25493620
	D = *(*int32)(unsafe.Add(a, _consts[99]))
	k = D - 1
	*(*int32)(unsafe.Add(a, _consts[99])) = k
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if k == 0 {
		goto j
	}
k:
	E = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	if E == 1 {
		goto l
	}
	n = l
m:
	return n
d:
	if g == 2 {
		goto n
	}
	d = l0 + c
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if o != 10 {
		b = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	b = p + 8
	goto a
n:
	b = l0 + c
	goto a
f:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	b = s + 8
	goto a
e:
	Fn10105(m, c, l0)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		b = 25638056
		goto a
	}
c:
	return 0
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+24))
	h = base.B2i32(v == 0)
	goto h
i:
	return l1 + 56
j:
	*(*int32)(unsafe.Add(a, _consts[99])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto k
l:
	F = Fn10127(m, l0, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	n = F
	goto m
}
func Fn11105(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, d, o, p, e, q, r, s, b, t, u, v, h, w, x int32
	var f, y, i, z, j, A, B, C, D, k, l, E, F, G, n int32
	_ = C
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if g&6 != 0 {
		goto d
	}
	e = l0 + c
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch q {
	case 0:
		goto e
	default:
		b = e
	case 10:
		goto f
	}
a:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if t == 7 {
		goto g
	}
	h = 0
h:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if w&6 == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if y == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	j = z - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn11804(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
b:
	if h == 0 {
		goto i
	}
	C = 25493620
	D = *(*int32)(unsafe.Add(a, _consts[99]))
	k = D - 1
	*(*int32)(unsafe.Add(a, _consts[99])) = k
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if k == 0 {
		goto j
	}
k:
	E = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	if E == 1 {
		goto l
	}
	n = l
m:
	return n
d:
	if g == 2 {
		goto n
	}
	d = l0 + c
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if o != 10 {
		b = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	b = p + 8
	goto a
n:
	b = l0 + c
	goto a
f:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	b = s + 8
	goto a
e:
	Fn10105(m, c, l0)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		b = 25638056
		goto a
	}
c:
	return 0
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+24))
	h = base.B2i32(v == 0)
	goto h
i:
	return l1 + 56
j:
	*(*int32)(unsafe.Add(a, _consts[99])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto k
l:
	F = Fn10127(m, l0, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	n = F
	goto m
}
func Fn11183(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, b, c, q, g, r, h, s, t, u, v, w, e, i, x, j int32
	var y, z, A, B, f, k, C, l, n, D, o, d int32
	var E int64
	_, _ = t, y
	p = m.G0
	b = p - 48
	m.G0 = b
	E = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	c = Fn9856(m, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if s&1 == 0 {
		goto d
	}
	y = Fn9858(m, g, b+44, b+40, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	A = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn11880(m, 8783082, b+16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = -2147483648
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k&64 != 0 {
		d = f
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	l = C - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		d = f
		goto b
	}
	if k&128 != 0 {
		o = f
		goto c
	}
	n = f
e:
	Fn9443(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = n
b:
	m.G0 = b + 48
	return d
a:
	return 0
c:
	Fn28045(m, c)
	a = m.M
	d = o
	goto b
d:
	t = Fn9858(m, g, b+44, b+40, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	v = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Fn11880(m, 8782922, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = 2147483647
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i&64 != 0 {
		d = e
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	j = x - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		d = e
		goto b
	}
	if i&128 == 0 {
		n = e
		goto e
	}
	o = e
	goto c
}
func Fn11328(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	F = Fn11310(m, l0, E, g)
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
	w = Fn11310(m, l0, f, i-8)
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
	C = Fn11293(m, l0, o, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	p = C
	goto k
}
func Fn11365(m *base.Module, l0 int32, l1 int32) {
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
	T = *(*int32)(unsafe.Add(a, _consts[103]))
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
	B = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[104]))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[104]))))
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
	ad = Fn11361(m, l0, g, 1)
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
	Fn11365(m, l0, f+8)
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
	Y = *(*int32)(unsafe.Add(a, _consts[103]))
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
	J = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[104]))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[104]))))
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
func Fn11396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[105])) = c + k
	e = -1
	q = m.G0
	b = q - j
	m.G0 = b
	r = Fn11766(m, l0, b+12, b+k)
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
	*(*int32)(unsafe.Add(a, _consts[107])) = l2
	*(*int32)(unsafe.Add(a, _consts[108])) = 1
	f = 0
	*(*int32)(unsafe.Add(a, _consts[109])) = l0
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
	*(*int32)(unsafe.Add(a, _consts[110])) = g
	w = 25642216
	*(*int32)(unsafe.Add(a, _consts[111])) = 0
	*(*int64)(unsafe.Add(a, _consts[112])) = 0
	*(*int32)(unsafe.Add(a, _consts[113])) = 4
	*(*int32)(unsafe.Add(a, _consts[114])) = 0
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[115])) = h
	*(*int32)(unsafe.Add(a, _consts[116])) = h
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[117])) = h + x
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
	Fn11872(m, 2, 8854118, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = e
	goto b
e:
	*(*uint8)(unsafe.Add(a, _consts[106])) = uint8(o)
	y = Fn11397(m)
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
	Fn11405(m)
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
func Fn11589(m *base.Module, l0 int32) int32 {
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
	o = *(*int32)(unsafe.Add(a, _consts[95]))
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
	x = 8907126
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
	Fn11878(m, 0, 8816857, c)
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
	p = *(*int32)(unsafe.Add(a, _consts[10]))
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
	x = 8789122
	goto p
q:
	l = 8970458
	goto r
s:
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	Fn11878(m, 0, 9037356, c+16)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		goto u
	}
t:
	return 0
}
func Fn12028(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, C, o, p, q, D, h, b, E, F, r, G, e, s, c, t int32
	var i, H, u, v, I, j, f, w, x, y, J, k, z, l, K, d int32
	var A, B, L, n int32
	g = 0
	if l0 < g {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, _consts[118]))
	if C <= l0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, _consts[119]))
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
	*(*int32)(unsafe.Add(a, _consts[32])) = 8
	h = -1
b:
	b = h
a:
	if b < 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, _consts[120]))
	if E <= b {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[121]))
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
	B = Fn27784(m, b, l1, l2, d+12)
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
	*(*int32)(unsafe.Add(a, _consts[32])) = w - f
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
	*(*int32)(unsafe.Add(a, _consts[32])) = 28
	n = A
	goto e
n:
	*(*int32)(unsafe.Add(a, _consts[32])) = B
	n = A
	goto e
}
func Fn12262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
func Fn12404(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn12241(m, l1, d+28)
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
	e = Fn12405(m, y, z)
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
		s = 8783152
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
	s = 8849150
r:
	b = s
a:
	g = 0
	*(*int32)(unsafe.Add(c, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(c, uint32(d))) = b
	Fn12393(m, l0, 8, e, i, g, g, g, g, 9315432, d)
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
		k = 8783152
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
	k = 8849150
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
	Fn12393(m, l0, n, f, q, h, h, h, h, 9315432, d+16)
	c = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	goto c
dq:
	a = 8705372
	goto b
dp:
	a = 8403390
	goto b
do:
	a = 8797792
	goto b
dn:
	a = 8797866
	goto b
dm:
	a = 8720747
	goto b
dl:
	a = 8914424
	goto b
dk:
	a = 8908609
	goto b
dj:
	a = 8484656
	goto b
di:
	a = 8591578
	goto b
dh:
	a = 8711045
	goto b
dg:
	a = 8436836
	goto b
df:
	a = 8591656
	goto b
de:
	a = 8591383
	goto b
dd:
	a = 8589915
	goto b
dc:
	a = 8392765
	goto b
db:
	a = 8722360
	goto b
da:
	a = 8438022
	goto b
c9:
	a = 8511833
	goto b
c8:
	a = 8723254
	goto b
c7:
	a = 8698931
	goto b
c6:
	a = 8844622
	goto b
c5:
	a = 8817127
	goto b
c4:
	a = 8899119
	goto b
c3:
	a = 8510796
	goto b
c2:
	a = 8660561
	goto b
c1:
	a = 8903238
	goto b
c0:
	a = 8391061
	goto b
cZ:
	a = 8396221
	goto b
cY:
	a = 8905222
	goto b
cX:
	a = 8873814
	goto b
cW:
	a = 8875556
	goto b
cV:
	a = 8839939
	goto b
cU:
	a = 8589450
	goto b
cT:
	a = 8395835
	goto b
cS:
	a = 8873838
	goto b
cR:
	a = 8698858
	goto b
cQ:
	a = 8751694
	goto b
cP:
	a = 8736943
	goto b
cO:
	a = 8533830
	goto b
cN:
	a = 8547924
	goto b
cM:
	a = 8396347
	goto b
cL:
	a = 8589069
	goto b
cK:
	a = 8712721
	goto b
cJ:
	a = 8510709
	goto b
cI:
	a = 8845017
	goto b
cH:
	a = 8510917
	goto b
cG:
	a = 8501176
	goto b
cF:
	a = 8590756
	goto b
cE:
	a = 8935961
	goto b
cD:
	a = 8543838
	goto b
cC:
	a = 8929153
	goto b
cB:
	a = 8394606
	goto b
cA:
	a = 8849449
	goto b
cz:
	a = 8583321
	goto b
cy:
	a = 8839376
	goto b
cx:
	a = 8931064
	goto b
cw:
	a = 8592838
	goto b
bB:
	a = 8602389
	goto b
bJ:
	a = 8763428
	goto b
cu:
	a = 8392796
	goto b
ct:
	a = 8552143
	goto b
h:
	a = 8464349
	goto b
cs:
	a = 8936248
	goto b
cg:
	a = 8763089
	goto b
cr:
	a = 8751793
	goto b
cq:
	a = 8670256
	goto b
cl:
	a = 8721832
	goto b
ck:
	a = 8937337
	goto b
bx:
	a = 8464831
	goto b
bw:
	a = 8391081
	goto b
cd:
	a = 9266922
	goto b
ce:
	a = 8827326
	goto b
bK:
	a = 9287843
	goto b
bL:
	a = 9272893
	goto b
cc:
	a = 9270200
	goto b
cb:
	a = 8881637
	goto b
b3:
	a = 8908880
	goto b
bG:
	a = 9270217
	goto b
ch:
	a = 8818044
	goto b
b0:
	a = 8908325
	goto b
bZ:
	a = 8918549
	goto b
b1:
	a = 8916617
	goto b
cp:
	a = 8907959
	goto b
b2:
	a = 8481290
	goto b
cv:
	a = 8481430
	goto b
ci:
	a = 8908250
	goto b
ca:
	a = 9270187
	goto b
bF:
	a = 8481369
	goto b
bY:
	a = 8908404
	goto b
bX:
	a = 8908442
	goto b
b7:
	a = 8908287
	goto b
bW:
	a = 8908364
	goto b
bV:
	a = 8661045
	goto b
b6:
	a = 8661005
	goto b
bU:
	a = 8660963
	goto b
co:
	a = 8896529
	goto b
cj:
	a = 8918363
	goto b
bT:
	a = 8661506
	goto b
bS:
	a = 8807457
	goto b
b5:
	a = 8827872
	goto b
bR:
	a = 8826295
	goto b
cf:
	a = 9236958
	goto b
b9:
	a = 8753954
	goto b
b8:
	a = 8754105
	goto b
b4:
	a = 8460419
	goto b
bQ:
	a = 8908507
	goto b
bP:
	a = 8908477
	goto b
bN:
	a = 8539076
	goto b
bO:
	a = 8908583
	goto b
cm:
	a = 8481327
	goto b
bM:
	a = 8908554
	goto b
cn:
	a = 8626875
	goto b
bI:
	a = 9270242
	goto b
bH:
	a = 8826919
	goto b
bE:
	a = 8746451
	goto b
bD:
	a = 8746413
	goto b
bC:
	a = 8464776
	goto b
bu:
	a = 8591181
	goto b
bA:
	a = 8784159
	goto b
bz:
	a = 8783187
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
	b = 8705372
	goto a
bs:
	b = 8403390
	goto a
br:
	b = 8797792
	goto a
bq:
	b = 8797866
	goto a
bp:
	b = 8720747
	goto a
bo:
	b = 8914424
	goto a
bn:
	b = 8908609
	goto a
bm:
	b = 8484656
	goto a
bl:
	b = 8591578
	goto a
bk:
	b = 8711045
	goto a
bj:
	b = 8436836
	goto a
bi:
	b = 8591656
	goto a
bh:
	b = 8591383
	goto a
bg:
	b = 8589915
	goto a
bf:
	b = 8392765
	goto a
be:
	b = 8722360
	goto a
bd:
	b = 8438022
	goto a
bc:
	b = 8511833
	goto a
bb:
	b = 8723254
	goto a
ba:
	b = 8698931
	goto a
a9:
	b = 8844622
	goto a
a8:
	b = 8817127
	goto a
a7:
	b = 8899119
	goto a
a6:
	b = 8510796
	goto a
a5:
	b = 8660561
	goto a
a4:
	b = 8903238
	goto a
a3:
	b = 8391061
	goto a
a2:
	b = 8396221
	goto a
a1:
	b = 8905222
	goto a
a0:
	b = 8873814
	goto a
aZ:
	b = 8875556
	goto a
aY:
	b = 8839939
	goto a
aX:
	b = 8589450
	goto a
aW:
	b = 8395835
	goto a
aV:
	b = 8873838
	goto a
aU:
	b = 8698858
	goto a
aT:
	b = 8751694
	goto a
aS:
	b = 8736943
	goto a
aR:
	b = 8533830
	goto a
aQ:
	b = 8547924
	goto a
aP:
	b = 8396347
	goto a
aO:
	b = 8589069
	goto a
aN:
	b = 8712721
	goto a
aM:
	b = 8510709
	goto a
aL:
	b = 8845017
	goto a
aK:
	b = 8510917
	goto a
aJ:
	b = 8501176
	goto a
aI:
	b = 8590756
	goto a
aH:
	b = 8935961
	goto a
aG:
	b = 8543838
	goto a
aF:
	b = 8929153
	goto a
aE:
	b = 8394606
	goto a
aD:
	b = 8849449
	goto a
aC:
	b = 8583321
	goto a
aB:
	b = 8839376
	goto a
aA:
	b = 8931064
	goto a
az:
	b = 8592838
	goto a
u:
	b = 8602389
	goto a
C:
	b = 8763428
	goto a
ax:
	b = 8392796
	goto a
aw:
	b = 8552143
	goto a
g:
	b = 8464349
	goto a
av:
	b = 8936248
	goto a
aj:
	b = 8763089
	goto a
au:
	b = 8751793
	goto a
at:
	b = 8670256
	goto a
ao:
	b = 8721832
	goto a
an:
	b = 8937337
	goto a
q:
	b = 8464831
	goto a
p:
	b = 8391081
	goto a
ag:
	b = 9266922
	goto a
ah:
	b = 8827326
	goto a
D:
	b = 9287843
	goto a
E:
	b = 9272893
	goto a
af:
	b = 9270200
	goto a
ae:
	b = 8881637
	goto a
W:
	b = 8908880
	goto a
z:
	b = 9270217
	goto a
ak:
	b = 8818044
	goto a
T:
	b = 8908325
	goto a
S:
	b = 8918549
	goto a
U:
	b = 8916617
	goto a
as:
	b = 8907959
	goto a
V:
	b = 8481290
	goto a
ay:
	b = 8481430
	goto a
al:
	b = 8908250
	goto a
ad:
	b = 9270187
	goto a
y:
	b = 8481369
	goto a
R:
	b = 8908404
	goto a
Q:
	b = 8908442
	goto a
aa:
	b = 8908287
	goto a
P:
	b = 8908364
	goto a
O:
	b = 8661045
	goto a
Z:
	b = 8661005
	goto a
N:
	b = 8660963
	goto a
ar:
	b = 8896529
	goto a
am:
	b = 8918363
	goto a
M:
	b = 8661506
	goto a
L:
	b = 8807457
	goto a
Y:
	b = 8827872
	goto a
K:
	b = 8826295
	goto a
ai:
	b = 9236958
	goto a
ac:
	b = 8753954
	goto a
ab:
	b = 8754105
	goto a
X:
	b = 8460419
	goto a
J:
	b = 8908507
	goto a
I:
	b = 8908477
	goto a
G:
	b = 8539076
	goto a
H:
	b = 8908583
	goto a
ap:
	b = 8481327
	goto a
F:
	b = 8908554
	goto a
aq:
	b = 8626875
	goto a
B:
	b = 9270242
	goto a
A:
	b = 8826919
	goto a
x:
	b = 8746451
	goto a
w:
	b = 8746413
	goto a
v:
	b = 8464776
	goto a
n:
	b = 8591181
	goto a
t:
	b = 8784159
	goto a
s:
	b = 8783187
	goto a
}
func Fn12405(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, C, h, b, D, E, q, j, r, k, l, F, G, s, H, t int32
	var u, v, w, I, e, n, J, o, K, L, c, x, N, O, d, P int32
	var y, Q, R, S, T, z, U, V, W, A, X, B, i, p, Y, f int32
	g = 0
	C = m.G0
	h = C - 16
	m.G0 = h
	if l0 != 0 {
		goto f
	}
g:
	Fn12251(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = 115
b:
	m.G0 = h + 16
	return f
h:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = E | 1
	q = 0
	if l1 == q {
		e = q
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = 9165880
	if j != r {
		goto i
	}
j:
	v = 0
k:
	w = v
l:
	if w != 0 {
		e = l1
		goto d
	}
	Fn12251(m, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = 0
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e == n {
		f = g
		goto b
	}
	if n != 0 {
		goto m
	}
	o = Fn12199(m, 6000)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if o == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(x) < uint32(N) {
		goto o
	}
	B = g
	i = o
p:
	if i == 0 {
		goto e
	}
	if l0 == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p
	Y = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p + Y
e:
	f = B
	goto b
f:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b != 0 {
		goto h
	}
	goto g
a:
	return 0
i:
	if j == 0 {
		goto q
	}
	k = j
	l = r
r:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[122]))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[122]))))
	t = G - H
	if t != 0 {
		v = t
		goto k
	}
	u = 1
	if s != 0 {
		k = k + u
		l = l + u
		goto r
	}
	goto j
q:
	w = -1
	goto l
m:
	Fn12251(m, n)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	f = g
	goto b
n:
	Fn12251(m, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = 2
	goto b
o:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = O - x
	if c == 0 {
		goto c
	}
	if d == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if P&3 != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(y) < uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y - d
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + d
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = R - d
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	S = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = S + d
	T = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if T&64 != 0 {
		goto s
	}
	z = 4000
t:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = z
	U = Fn12249(m, b, h+12, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto u
	}
	A = g
v:
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	B = A
	i = X
	goto p
s:
	z = -1
	goto t
u:
	W = *(*int32)(unsafe.Add(a, uint32(b)+28))
	A = W
	goto v
}
func Fn12488(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn12488(m, l0, c, l2)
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
	J = Fn12213(m, l0, d)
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
	H = Fn12213(m, l0, d)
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
	v = Fn12297(m, u, j)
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
	y = Fn12297(m, x, j)
	a = m.M
	if y != 0 {
		f = y
		goto f
	}
c:
	N = Fn12234(m, j)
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
	Q = Fn12213(m, l0, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn12505(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, C, D, s, E, t, d, e, j, F, f, k, G, H, I, u int32
	var l, v, w, n, J, K, o, x, c, p, L, N, g, q, O, P int32
	var Q, y, r, z, A, h, R, S, B, i, T int32
	b = 0
	C = m.G0
	m.G0 = C - 32
	D = m.G0
	if D < b {
		goto f
	}
	if l0 == 0 {
		i = b
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if s == 18 {
		i = b
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if E == l1 {
		i = b
		goto b
	}
	if s != 1 {
		c = b
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if t == 0 {
		c = b
		goto d
	}
	d = b
	e = t
g:
	j = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if j == 0 {
		n = d
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if F == 18 {
		n = d
		goto e
	}
	f = j
	k = 0
h:
	G = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if l1 != G {
		goto i
	}
	l = k
j:
	v = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if v != 0 {
		f = v
		k = l
		goto h
	}
	if l < 0 {
		goto k
	}
	w = d
l:
	n = w
e:
	J = Fn12506(m, e, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J < 0 {
		goto m
	}
	o = n
n:
	x = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if x != 0 {
		d = o
		e = x
		goto g
	}
	c = o
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p == 0 {
		h = c
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if L == 5 {
		h = c
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if N == 18 {
		h = c
		goto c
	}
	g = p
	q = 0
o:
	O = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if l1 != O {
		goto p
	}
	r = q
q:
	z = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if z != 0 {
		g = z
		q = r
		goto o
	}
	if r < 0 {
		goto r
	}
	A = c
s:
	h = A
c:
	R = Fn12506(m, l0, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R < 0 {
		goto t
	}
	B = h
u:
	i = B
b:
	T = m.G0
	m.G0 = T + 32
	return i
f:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	H = Fn12505(m, f, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H < 0 {
		goto v
	}
	u = k
w:
	l = u
	goto j
a:
	return 0
v:
	u = -1
	goto w
k:
	w = -1
	goto l
m:
	o = -1
	goto n
p:
	P = Fn12505(m, g, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P < 0 {
		goto x
	}
	y = q
y:
	r = y
	goto q
x:
	y = -1
	goto y
r:
	A = -1
	goto s
t:
	B = -1
	goto u
}
func Fn12702(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, k, l, n, b, q, h, r, s, e, t, i, u, v, j, o int32
	var f, p, w, g, x, y, d int32
	c = 0
	if l2 < c {
		goto d
	}
	b = l2
e:
	if l0 != 0 {
		goto f
	}
	if l1 != 0 {
		goto g
	}
	return 0
a:
	return d
h:
	j = Fn28022(m, l0)
	a = m.M
	if b^2147483647 < j {
		d = c
		goto a
	}
	o = 0
	if o < j {
		goto i
	}
	f = o
j:
	p = f + b
	w = *(*int32)(unsafe.Add(a, _consts[15]))
	g = m.T0[w].(func(*base.Module, int32) int32)(m, p+1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if g == 0 {
		d = c
		goto a
	}
	if f != 0 {
		goto k
	}
l:
	if b != 0 {
		goto m
	}
n:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(g+p))) = uint8(y)
	d = g
	goto a
c:
	e = Fn28022(m, l0)
	a = m.M
	if e < 0 {
		d = c
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[15]))
	i = m.T0[t].(func(*base.Module, int32) int32)(m, e+1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if i == 0 {
		d = c
		goto a
	}
	if e != 0 {
		goto o
	}
p:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(i+e))) = uint8(v)
	return i
f:
	if l1 == 0 {
		goto c
	}
	if b != 0 {
		goto h
	}
	goto c
g:
	q = *(*int32)(unsafe.Add(a, _consts[15]))
	h = m.T0[q].(func(*base.Module, int32) int32)(m, b+1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if h == 0 {
		d = c
		goto a
	}
	if b != 0 {
		goto q
	}
r:
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(h+b))) = uint8(s)
	return h
s:
	if l0 != 0 {
		goto c
	}
	return 0
d:
	if l1 == 0 {
		goto s
	}
	k = Fn28022(m, l1)
	a = m.M
	l = 0
	if l < k {
		goto t
	}
	n = l
u:
	b = n
	goto e
t:
	n = k
	goto u
b:
	return 0
q:
	base.MemoryCopy(m, h, l1, b)
	goto r
o:
	base.MemoryCopy(m, i, l0, e)
	goto p
i:
	f = j
	goto j
k:
	base.MemoryCopy(m, g, l0, f)
	goto l
m:
	base.MemoryCopy(m, f+g, l1, b)
	goto n
}
func Fn12756(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn12393(m, l0, 5, 81, 2, e, e, e, e, 9319254, d)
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
func Fn12842(m *base.Module, l0 int32) {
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
	R = *(*int32)(unsafe.Add(a, _consts[123]))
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
	D = *(*int32)(unsafe.Add(a, _consts[123]))
	m.T0[D].(func(*base.Module, int32))(m, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto g
n:
	z = *(*int32)(unsafe.Add(a, _consts[123]))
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
	F = *(*int32)(unsafe.Add(a, _consts[123]))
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
	N = *(*int32)(unsafe.Add(a, _consts[123]))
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
	I = *(*int32)(unsafe.Add(a, _consts[123]))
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
	P = *(*int32)(unsafe.Add(a, _consts[123]))
	m.T0[P].(func(*base.Module, int32))(m, w)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12849(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, c, p, k, i, q, r, l, s, d, t, u, b, v, e int32
	var w, j, x, f, y, g, z int32
	var h int64
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if c <= p {
		goto d
	}
e:
	u = *(*int32)(unsafe.Add(a, _consts[15]))
	b = m.T0[u].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(b))) = 3
	j = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = j + 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(x+j<<2))) = b
	g = b
b:
	z = m.G0
	m.G0 = z + 32
	return g
c:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	f = 0
	Fn12269(m, f, f, f, 14, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = 0
	goto b
d:
	if c <= 0 {
		goto h
	}
	if 536870911 < uint32(c) {
		goto g
	}
	k = 1
	i = int32(uint32(c+k)>>(uint(k)%32)) + c
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	r = *(*int32)(unsafe.Add(a, _consts[124]))
	l = m.T0[r].(func(*base.Module, int32, int32) int32)(m, q, i<<2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if l == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l
	goto e
h:
	i = 4
	goto i
a:
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	d = 0
	Fn12269(m, d, d, d, 14, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	e = 0
	Fn12269(m, e, e, e, 14, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = 0
	goto b
}
func Fn12934(m *base.Module, l0 int32) {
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
	Fn12935(m, l0, N, O, P, Q, R)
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
	U = *(*int32)(unsafe.Add(a, _consts[123]))
	m.T0[U].(func(*base.Module, int32))(m, z)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	goto z
A:
	W = *(*int32)(unsafe.Add(a, _consts[123]))
	m.T0[W].(func(*base.Module, int32))(m, A)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	goto f
	goto f
}
func Fn13040(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn13041(m, v, h, w)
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
	V = Fn13157(m, 45)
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
	Fn13042(m, l1, l0, y, 8815075, z, A, 1, 8651051)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto c
l:
	Fn13040(m, b, l1)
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
	p = Fn13157(m, 45)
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
	D = Fn12692(m, e, C)
	a = m.M
	if D != 0 {
		goto o
	}
p:
	F = *(*int32)(unsafe.Add(a, uint32(c)+48))
	G = Fn12304(m, F)
	a = m.M
	if G < 2 {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if e != 0 {
		goto r
	}
	k = 9274019
s:
	l = Fn12297(m, H, k)
	a = m.M
	if l == 0 {
		f = 0
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)+52))
	J = *(*int32)(unsafe.Add(a, uint32(I)+40))
	K = Fn12297(m, J, d)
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
	Fn13042(m, l1, l0, n, 8624941, L, N, 14, n)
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
	j = Fn12297(m, E, d)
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
func Fn13254(m *base.Module, l0 int32) {
	a := m.M
	var d, g, b, h, e, i, q, r, s, j, t, u, v, w, k, c int32
	var l, f, n, x, y, z, o, A, B, C, D, E, F, G, H, p int32
	var I, J, K, L, N, O, P int32
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if d != 0 {
		goto d
	}
e:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Fn12287(m, G, 8833)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = p
	I = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn12287(m, I, p)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn12287(m, K, 8946)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	Fn12271(m, l0+136)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[123]))
	m.T0[O].(func(*base.Module, int32))(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto c
d:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g != 0 {
		goto f
	}
g:
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k != 0 {
		goto h
	}
i:
	E = *(*int32)(unsafe.Add(a, _consts[123]))
	m.T0[E].(func(*base.Module, int32))(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto e
f:
	b = g
j:
	h = *(*int32)(unsafe.Add(a, uint32(b)+24))
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e != 0 {
		goto k
	}
l:
	v = *(*int32)(unsafe.Add(a, _consts[123]))
	m.T0[v].(func(*base.Module, int32))(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if h != 0 {
		b = h
		goto j
	}
	goto g
k:
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if i != 0 {
		goto m
	}
	j = e
n:
	t = *(*int32)(unsafe.Add(a, _consts[123]))
	m.T0[t].(func(*base.Module, int32))(m, j)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto l
m:
	q = *(*int32)(unsafe.Add(a, _consts[123]))
	m.T0[q].(func(*base.Module, int32))(m, i)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(b)+4))
		j = s
		goto n
	}
a:
	return
h:
	c = k
o:
	l = *(*int32)(unsafe.Add(a, uint32(c)+24))
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f != 0 {
		goto p
	}
q:
	C = *(*int32)(unsafe.Add(a, _consts[123]))
	m.T0[C].(func(*base.Module, int32))(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if l != 0 {
		c = l
		goto o
	}
	goto i
p:
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if n != 0 {
		goto r
	}
	o = f
s:
	A = *(*int32)(unsafe.Add(a, _consts[123]))
	m.T0[A].(func(*base.Module, int32))(m, o)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto q
r:
	x = *(*int32)(unsafe.Add(a, _consts[123]))
	m.T0[x].(func(*base.Module, int32))(m, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = z
	goto s
}
func Fn13359(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn13371(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	r = Fn13344(m, e+-56, -1, q, 15, q, i)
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
	l = Fn13348(m, e+-56, w)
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
	F = Fn13345(m, e+-56)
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
func Fn13635(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn14296(m, 23331332)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e == 0 {
		c = d
		goto b
	}
	u = Fn14304(m, e, 108, 3, l1)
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
	g = Fn15002(m, b+12, 9078472, 0, 9093927, 4, w, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if g == 0 {
		c = d
		goto b
	}
	z = Fn15030(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
i:
	B = Fn14961(m, g, e)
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
	E = Fn14315(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto i
	}
c:
	Fn14989(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if H == 0 {
		goto j
	}
	K = Fn15031(m)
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
	h = Fn13609(m, o, N)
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
	j = Fn13608(m, p, P)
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
	Fn15665(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = Fn14297(m, e)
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
	I = Fn15033(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	c = d
	goto b
}
func Fn13807(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, g, b, h, i, j, e, k, l, n, o, p, q, r, s, c int32
	var t, u, f, v, w, x, y, z, A, B, C, D int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+2436))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+2432))
	if uint32(d) < uint32(g) {
		goto d
	}
e:
	Fn15026(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn15027(m, 8980751, 1119, 8878774)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn13798(m, l0, 80, 317)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return -2
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(e) < uint32(l2) {
		goto g
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	if o&2 != 0 {
		goto h
	}
	c = e
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c - l2
	t = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t + l2
	if c != l2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+2436))
	f = u + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+2436)) = f
	v = *(*int32)(unsafe.Add(a, uint32(l0)+2432))
	if v != f {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w&16 == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+1008))
	if x != 0 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	if y&2 != 0 {
		goto j
	}
c:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+992))
	Fn15908(m, C, 8980751, 284)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+2444)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+992)) = 0
b:
	return 1
d:
	b = l0 + d*44 + 1020
	if l1 == b {
		goto f
	}
	goto e
a:
	return 0
g:
	Fn15026(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15027(m, 8980751, 1125, 8878774)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn13798(m, l0, 80, 786691)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return -2
h:
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn15911(m, p+q, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = s
	goto i
j:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+992))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+1000))
	Fn15911(m, z, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn13850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	B = Fn13940(m, l0, l2, y, z, A, l4, l5)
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
	r = *(*int32)(unsafe.Add(a, uint32(l1*36+23326912+q)))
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
func Fn13906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, b, i, p, q, r, s, t, j, u, e, h, v, w, x, y int32
	var z, A, k, B, C, D, l, E, F, G, H, c, d, I, J, n int32
	var K, f int32
	var g, L int64
	o = m.G0
	b = o - 16
	m.G0 = b
	i = Fn14039(m, l0, b+12, b+8)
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
	j = Fn13848(m, l0, l1)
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
	v = Fn15949(m, l1, 43, 2)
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
	x = Fn15938(m, l1, 2)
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
	z = Fn15938(m, l1, 1)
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
	C = Fn15949(m, l1, g, 2)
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
	Fn15026(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn15027(m, 8976935, c, 8526548)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	n = 0
	Fn13998(m, l0, 80, d, n, n)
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
	E = Fn15939(m, l1)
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
	G = Fn15939(m, l1)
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
func Fn14166(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = Fn14309(m, l0, 9227324, h)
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
	Q = Fn14309(m, l0, 9211307, u)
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
	B = int32(*(*uint8)(unsafe.Add(a, uint32(k&15)+uint32(_consts[125]))))
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(B)
	C = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>4))+uint32(_consts[125]))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(C)
	D = Fn14309(m, l0, c+14, 2)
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
	K = int32(*(*uint8)(unsafe.Add(a, uint32(r&15)+uint32(_consts[125]))))
	*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(K)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r)>>4))+uint32(_consts[125]))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(L)
	N = Fn14309(m, l0, c+14, 2)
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
	H = Fn14309(m, l0, 9328160, 2)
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
func Fn14202(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	n = Fn14153(m, g)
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
	f = Fn15905(m, 8, 8975241, 299)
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
	s = Fn16134(m, 0)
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
func Fn14234(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	y = Fn14100(m, f)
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
	Fn15026(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15027(m, 8982255, 263, 8994093)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 13, 164, g, g)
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
	Fn15026(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn15027(m, 8982255, 288, 8994093)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 13, 164, h, h)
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
	w = Fn16144(m, f)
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
func Fn14279(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, A, B, h, i, e, j, r, C, D, c, k, s, p, l, q int32
	var n, d, f, o, t, E, u, v, F, G, H, I, g, J, w, K int32
	var L, N, x, y, z int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = A & -16
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = l1
	i = B
	e = 0
	j = l2 - 1
b:
	if 0 < i {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	g = Fn14306(m, G, H, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto d
	}
	if g <= 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	i = g
	goto b
f:
	return z
c:
	if j <= 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	D = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c = 1
h:
	k = h + c
	s = 1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c+(C+D)-s))))
	*(*uint8)(unsafe.Add(a, uint32(k-s))) = uint8(p)
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = base.B2i32(p == 10)
	if p == 10 {
		n = l
		d = c
		f = k
		o = q
		goto a
	}
	if l <= c {
		n = l
		d = c
		f = k
		o = q
		goto a
	}
	if c < j {
		c = c + 1
		goto h
	}
	n = l
	d = c
	f = k
	o = q
a:
	t = n - d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E + d
	u = d + e
	if o == 0 {
		goto i
	}
j:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(F)
	return u
g:
	r = 0
	n = i
	d = r
	f = h
	o = r
	goto a
i:
	v = j - d
	if v != 0 {
		h = f
		i = t
		e = u
		j = v
		goto b
	}
	goto j
d:
	return 0
e:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	K = *(*int32)(unsafe.Add(a, uint32(w)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	N = *(*int32)(unsafe.Add(a, uint32(w)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = L | N&15
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(x)
	if x < e {
		goto k
	}
	y = g
l:
	if g < 0 {
		goto m
	}
	z = e
n:
	goto f
k:
	y = e
	goto l
m:
	z = y
	goto n
}
func Fn14304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15027(m, 8988591, 681, 8703792)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 32, 121, j, j)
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
func Fn14431(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, d, i, z, j, k, e, l, A, n, b, o, p, q, r, s int32
	var f, g, t, u, v, w, x, y, c int32
	if 0 <= l3 {
		goto b
	}
	h = 2
	d = l2<<(uint(h)%32) - l3<<(uint(h)%32) + l1 - 4
	i = l3
d:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if z == 0 {
		goto e
	}
	return -1
b:
	if l3 <= 0 {
		goto c
	}
	k = 2
	e = l3<<(uint(k)%32) + l2<<(uint(k)%32) + l0 - 4
	l = l3 + 1
f:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if A == 0 {
		goto g
	}
	return 1
e:
	j = i + 1
	if j != 0 {
		d = d - 4
		i = j
		goto d
	}
	goto b
c:
	b = 0
	if l2 == b {
		c = b
		goto a
	}
	o = (l2 - 1) << 2
	p = *(*int32)(unsafe.Add(a, uint32(l0+o)))
	q = *(*int32)(unsafe.Add(a, uint32(l1+o)))
	if p != q {
		goto h
	}
	if l2 < 2 {
		c = b
		goto a
	}
	s = l2<<2 - 8
	f = l0 + s
	g = l1 + s
	t = l2 - 1
i:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if u == v {
		goto j
	}
	if uint32(v) < uint32(u) {
		goto k
	}
	y = -1
l:
	c = y
a:
	return c
g:
	n = l - 1
	if 2 <= n {
		e = e - 4
		l = n
		goto f
	}
	goto c
h:
	if uint32(q) < uint32(p) {
		goto m
	}
	r = -1
n:
	return r
m:
	r = 1
	goto n
j:
	w = 4
	x = t - 1
	if 0 < x {
		f = f - w
		g = g - w
		t = x
		goto i
	}
	c = b
	goto a
k:
	y = 1
	goto l
}
func Fn14501(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = Fn15907(m, x, e, 8979752, 95)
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
	Fn15026(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	Fn15027(m, 8979752, 88, 8423607)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	k = 0
	Fn15028(m, 7, 524550, k, k)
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
	b = Fn15905(m, e, 8979752, 60)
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
	Fn15915(m, f, g, 8979752, 64)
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
func Fn14606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, o, b, p, h, q, r, s, t, c, u, v, w, x, y, z int32
	var i, j, d, A, B, C, D, E, F, G, H, f, k, l, I, J int32
	var K, n, L, N, O, P, Q, g int32
	_ = N
	e = 0
	o = m.G0
	b = o - 80
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	h = Fn15174(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	if l3 < 0 {
		g = e
		goto c
	}
	if 64 < uint32(h) {
		g = e
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	s = Fn15496(m, r, b+16, b+12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s <= 0 {
		goto d
	}
	c = 0
	u = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	v = Fn15127(m, u, c, b+16, c, l5)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		f = c
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	y = Fn15131(m, x, 0, b+8, l2, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		f = c
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(l3) < uint32(i) {
		goto f
	}
	j = l3
g:
	d = Fn15905(m, j, 8983455, 235)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	D = Fn15131(m, C, d, b+8, l2, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		k = B
		l = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15911(m, b+16, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = 1
h:
	L = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	N = Fn15123(m, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	Fn15712(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+20)) = 0
	g = n
c:
	m.G0 = b + 80
	return g
a:
	return 0
e:
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15911(m, b+16, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn15910(m, l, k, 8983455, 248)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	n = e
	goto h
b:
	k = 0
	l = f
	goto e
d:
	f = 0
	goto b
f:
	j = i
	goto g
}
func Fn14703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	f = Fn28006(m, l0, c+12, 10)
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
	Fn15026(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn15027(m, 8981327, 394, 8762213)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	Fn15028(m, 13, 186, 8990563, c)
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
	Fn15026(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15027(m, 8981327, 365, 8762213)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 13, 187, g, g)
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
func Fn14708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, j, d, k, l, n, f, g, o, p, q, c, b, r, i, s int32
	var t, u, v, w, x, y, z, A, B, C, e int32
	h = 0
	j = m.G0
	d = j - 16
	m.G0 = d
	k = Fn16111(m, 25698440, 9612)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		e = h
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[126]))
	if n == 0 {
		e = h
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[127]))
	if f == 0 {
		goto f
	}
	p = Fn16510(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = p
g:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	if c == 0 {
		goto c
	}
	b = Fn15906(m, 24, 8987104, 318)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	i = Fn15919(m, l1, 8987104, 322)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	if i == 0 {
		goto d
	}
	t = Fn16524(m, c, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, _consts[127])) = v
	w = *(*int32)(unsafe.Add(a, _consts[128]))
	Fn16104(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn16515(m, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = b
b:
	m.G0 = d + 16
	return e
a:
	return 0
f:
	g = Fn16511(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if g != 0 {
		goto h
	}
i:
	c = g
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 9614
	goto i
e:
	Fn16515(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = 0
	goto b
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15908(m, z, 8987104, 341)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15908(m, b, 8987104, 342)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto e
c:
	goto e
}
func Fn14802(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, n, o, g, p, q, r, d, b, s, t, u, h, v, c, e int32
	var w, i, x, y, z, A, B, C, D, j, E, F, G, k, H, l int32
	if l0 != 0 {
		goto e
	}
f:
	Fn15026(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn15027(m, 8990280, 1163, 8411155)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 16, 786690, g, g)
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
	b = Fn14891(m, q, f, r, d, d, d)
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
	e = Fn15905(m, b, 8990280, 1179)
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
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15027(m, 8990280, 1171, 8411155)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 16, 524550, h, h)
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
	A = Fn14891(m, x, y, z, i, b, 0)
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
	Fn15026(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15027(m, 8990280, 1185, 8411155)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 16, 524304, j, j)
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
	Fn15908(m, F, 8990280, 1187)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	return k
}
func Fn14831(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, g, D, h, E, F, u, v, G, c, o, i, H, I, J, w int32
	var K, d, p, L, N, O, x, y, P, j, z, Q, R, A, S, B int32
	var e, f, k, l, n, T, U, C, V, W, q, r, s, t, X, Y int32
	var Z, aa int32
	_ = V
	b = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	h = Fn14381(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if h == 0 {
		k = b
		l = b
		n = b
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if u == 0 {
		goto g
	}
	c = u
h:
	o = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if o == 0 {
		goto d
	}
	if F&4 != 0 {
		goto i
	}
	w = Fn14410(m, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if w == 0 {
		goto d
	}
	d = w
e:
	p = 0
	L = Fn14748(m, c, d, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		e = p
		f = d
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if O == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if x == 0 {
		goto j
	}
	j = x
k:
	z = 0
	Q = Fn14879(m, g, j, c, z, z, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	A = 1
	S = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = S + A
	q = p
	r = d
	s = A
	t = b
f:
	Fn14854(m, q)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn14404(m, t)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn14383(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn14406(m, r)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	return s
c:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn14413(m, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if C == 0 {
		q = k
		r = l
		s = b
		t = n
		goto f
	}
	V = Fn14871(m, g, C)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		q = k
		r = l
		s = b
		t = n
		goto f
	}
a:
	return 0
g:
	v = Fn14408(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if v == 0 {
		k = b
		l = b
		n = b
		goto c
	}
	c = v
	goto h
b:
	k = e
	l = f
	n = c
	goto c
d:
	B = 0
	e = B
	f = B
	goto b
i:
	i = Fn14407(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if i == 0 {
		goto d
	}
	I = Fn14450(m, i, o, 23346280)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		d = i
		goto e
	}
	e = 0
	f = i
	goto b
j:
	y = Fn14857(m, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if y == 0 {
		e = p
		f = d
		goto b
	}
	j = y
	goto k
l:
	e = j
	f = d
	goto b
}
func Fn14945(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = Fn14306(m, J, v+w, k)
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
	p = Fn15907(m, u, o, 8985400, 97)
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
func Fn15522(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, u, c, l, e, i, g, f, v, n, h, w, x, y, z, A int32
	var B, C, D, E, o, F, p, q, r, j, G, s, t, k, H, I int32
	var J, K, L, d int32
	b = 0
	u = m.G0
	c = u - 16
	m.G0 = c
	if l1 == b {
		d = b
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if l == 0 {
		d = b
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if g != 0 {
		goto e
	}
	f = i
f:
	v = *(*int32)(unsafe.Add(a, uint32(f)+132))
	if e != 0 {
		goto g
	}
	n = v
h:
	if n != 0 {
		goto i
	}
	h = f
j:
	w = *(*int32)(unsafe.Add(a, uint32(i)+12))
	x = Fn15531(m, h, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto k
	}
	Fn15026(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15027(m, 8988284, 490, 8400591)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = 0
	Fn15028(m, 6, 101, o, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = b
b:
	m.G0 = c + 16
	return d
c:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if H != 0 {
		goto d
	}
	I = Fn15657(m, l0, k)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto d
	}
	Fn15534(m, k, t)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = b
	goto b
i:
	j = Fn15541(m, f, l, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if j == 0 {
		d = b
		goto b
	}
	s = j
	t = j
	k = f
	goto c
e:
	if g != i {
		h = g
		goto j
	}
	f = g
	goto f
g:
	n = 0
	goto h
l:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e != 0 {
		goto m
	}
	q = p
n:
	if e != 0 {
		goto o
	}
	r = p
p:
	s = r
	t = q
	k = h
	goto c
a:
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	z = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	B = Fn15540(m, z, A, l2, 9772, c+4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto l
	}
	d = b
	goto b
m:
	q = 0
	goto n
o:
	r = e
	goto p
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = s
	Fn15514(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = 1
	goto b
}
func Fn15694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, n, b, o, p, q, f, r, s, t, h, u, v, w, j, x int32
	var y, z, A, B, c, C, k, D, E, F, l, G, H, I, J, K int32
	var L, d, e, N, i int32
	g = 0
	n = m.G0
	b = n - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o&512 != 0 {
		goto e
	}
	f = Fn15082(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if f == 0 {
		goto f
	}
	v = Fn15097(m, f, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto g
	}
	j = l0
h:
	x = Fn15092(m, j, b+16, b+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15083(m, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if x != 0 {
		goto c
	}
	i = 0
d:
	m.G0 = b + 80
	return i
b:
	Fn15712(m, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	i = e
	goto d
c:
	A = Fn15690(m, l3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	c = Fn15713(m, l4, l3, l5)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if c == 0 {
		goto i
	}
	D = Fn15737(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D <= 0 {
		goto j
	}
	if l0 == 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = F
l:
	G = Fn15727(m, c, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G <= 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = Fn15739(m, c, l1, b+8, b+16, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J <= 0 {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = L
	d = c
	e = 1
	goto b
e:
	p = Fn15092(m, l0, b+16, b+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto c
	}
	d = 0
	e = g
	goto b
a:
	return 0
f:
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15027(m, 8981056, 36, 8420147)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 6, 524294, h, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = h
	goto d
g:
	j = f
	goto h
i:
	k = 0
	d = k
	e = k
	goto b
j:
	d = c
	e = 0
	goto b
k:
	l = 0
	goto l
m:
	d = c
	e = 0
	goto b
n:
	d = c
	e = 0
	goto b
}
func Fn15844(m *base.Module, l0 int32) {
	a := m.M
	var o, p, i, b, j, k, c, q, r, s, t, u, g, d, v, w int32
	var x, y, z, h, e, A, B, C, D, E, l, f, F, G, H, I int32
	var n, J, K, L, N int32
	o = m.G0
	m.G0 = o - 32
	p = m.G0
	if p < 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i != -1 {
		goto d
	}
e:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15908(m, J, 8986696, 306)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn15908(m, l0, 8986696, 307)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = m.G0
	m.G0 = N + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b = 64
	j = i + 1
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(k+b-56)))
	if c != 0 {
		goto g
	}
	g = k
h:
	d = *(*int32)(unsafe.Add(a, uint32(g+b-40)))
	if d != 0 {
		goto i
	}
	h = g
j:
	e = *(*int32)(unsafe.Add(a, uint32(h+b-24)))
	if e != 0 {
		goto k
	}
	l = h
l:
	f = *(*int32)(unsafe.Add(a, uint32(l+b-8)))
	if f != 0 {
		goto m
	}
b:
	n = j - 1
	if n != 0 {
		b = b - -64
		j = n
		goto f
	}
	goto e
g:
	q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.T0[r].(func(*base.Module, int32))(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15908(m, c, 8986696, 715)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = *(*int32)(unsafe.Add(a, uint32(l0)))
		g = u
		goto h
	}
a:
	return
i:
	v = *(*int32)(unsafe.Add(a, uint32(d)+20))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	m.T0[w].(func(*base.Module, int32))(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15908(m, d, 8986696, 715)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = z
	goto j
k:
	A = *(*int32)(unsafe.Add(a, uint32(e)+20))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	m.T0[B].(func(*base.Module, int32))(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15908(m, e, 8986696, 715)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = E
	goto l
m:
	F = *(*int32)(unsafe.Add(a, uint32(f)+20))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	m.T0[G].(func(*base.Module, int32))(m, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn15908(m, f, 8986696, 715)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16044(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, d, c, r, s, t, g, u, v, w, x, y, z, A, j, B int32
	var k, C, D, l, E, n, F, G, H, e, I, h, f, J, K, L int32
	var b, N, o, p, O, P, Q, R, i int32
	_ = x
	q = m.G0
	d = q - 128
	m.G0 = d
	c = Fn15829(m, l0, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c == 0 {
		goto h
	}
	base.MemoryFill(m, d+12, int32(0), int32(116))
	if l2 != 0 {
		goto d
	}
	v = Fn15828(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto d
	}
	x = Fn15883(m, 64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l1
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if base.B2i32(A == 1) == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	k = B
j:
	if k != 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if base.B2i32(D == 1) == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l == 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(l)+8))
	n = E
l:
	if n != 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn16531(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
e:
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = Fn16522(m, H, d+12)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if e == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = 0
	if h == f {
		b = f
		goto c
	}
	if e < 0 {
		b = f
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if J <= e {
		b = f
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K+e<<2)))
	b = L
c:
	if b == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = 1
	p = N + o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	if O&o == 0 {
		goto f
	}
	P = Fn16031(m, b, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto f
	}
	Fn16042(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	i = 0
g:
	m.G0 = d + 128
	return i
a:
	return 0
h:
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15027(m, 8986368, 335, 8806453)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 15, 786691, g, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = g
	goto g
i:
	k = 1
	goto j
k:
	n = 1
	goto l
f:
	if p != 0 {
		i = b
		goto g
	}
	goto b
	goto b
}
func Fn16130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var g, h, a, o, b, d, u, v, w, x, i, j, k, p, q, r int32
	var s, e, c, y, z, A, B, t, l, n, f int32
	g = 0
	if l2 == g {
		goto f
	}
	if 0 < l2 {
		goto g
	}
	if l6&2 != 0 {
		n = 0
		goto a
	}
	f = g
b:
	return f
f:
	return 0
a:
	f = n + l1
	goto b
d:
	if l6&2 == 0 {
		f = d
		goto b
	}
	if q != 0 {
		f = d
		goto b
	}
	r = 0
	if b <= r {
		n = r
		goto a
	}
	s = 1
	e = l1 + l3*(a+int32(uint32(o)>>(uint(s)%32))-s)
	c = b
h:
	if l5 != 0 {
		goto i
	}
	A = m.T0[l4].(func(*base.Module, int32, int32) int32)(m, l0, e)
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	if A != 0 {
		l = c
		goto e
	}
j:
	t = 1
	if t < c {
		e = 0 - l3 + e
		c = c - t
		goto h
	}
	l = 0
e:
	n = l3 * l
	goto a
g:
	h = l2
	a = g
k:
	o = h - a
	b = a + int32(uint32(o)>>1)
	d = l1 + b*l3
	if l5 != 0 {
		goto l
	}
	w = m.T0[l4].(func(*base.Module, int32, int32) int32)(m, l0, d)
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	i = w
m:
	if 0 <= i {
		goto n
	}
	j = a
	k = b
o:
	if j < k {
		h = k
		a = j
		goto k
	}
	p = 1
	if l6&p != 0 {
		q = p
		goto d
	}
	return 0
l:
	u = m.T0[l5].(func(*base.Module, int32, int32, int32) int32)(m, l4, l0, d)
	v = m.ExcPending
	if v == 0 {
		i = u
		goto m
	}
c:
	return 0
n:
	if i != 0 {
		j = b + 1
		k = h
		goto o
	}
	q = 0
	goto d
i:
	y = m.T0[l5].(func(*base.Module, int32, int32, int32) int32)(m, l4, l0, e)
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	if y == 0 {
		goto j
	}
	l = c
	goto e
}
func Fn16203(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	w = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[129]))))
	k = base.B2i32(1024&w != 0)
	goto r
h:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[129]))))
	q = base.B2i32(64&y != 0)
	goto i
j:
	z = 32
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(z)
	goto k
}
func Fn16407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	d = Fn15956(m)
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
	A = Fn16424(m, c, d, 0, 1)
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
	j = Fn15966(m, d)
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
	Fn16014(m, g)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn15957(m, d)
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
	D = Fn16429(m, k, b+44, b+40, b+36, b+32)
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
	J = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = J
	T = *(*int64)(unsafe.Add(a, _consts[131]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = T
	U = *(*int64)(unsafe.Add(a, _consts[132]))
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
	L = Fn16425(m, b+12, d, 0)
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
func Fn16424(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e = Fn16511(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e != 0 {
		goto d
	}
e:
	f = Fn16511(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if f != 0 {
		goto f
	}
g:
	g = Fn16511(m)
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
	Fn16460(m, l0, e, f, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = Fn15970(m, l1, l2, 8690963, u)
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
	y = Fn15970(m, l1, l2, 8876762, x)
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
	A = Fn15970(m, l1, l2, 8963286, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		d = b
		goto b
	}
	C = Fn15971(m, l1, l2, 25510448, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		d = b
		goto b
	}
	E = Fn15971(m, l1, l2, 25510496, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		d = b
		goto b
	}
	G = Fn15971(m, l1, l2, 25510544, g)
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
	Fn16515(m, e)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn16515(m, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn16515(m, g)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		m.G0 = c + 16
		return d
	}
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 10383
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 10383
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 10383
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
func Fn16584(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, u, v, w, l, x, b, y, z, A, B, n, o, i, c, e int32
	var C, D, E, d, p, F, G, H, j, q, I, J, K, f, r, L int32
	var s, N, O, k, P, g, Q, R, S, t, T int32
	_ = z
	h = Fn14348(m, l1, 8623239)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	b = Fn16191(m, h, 9357320, l2, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn14297(m, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
	Fn15026(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn15027(m, 8986652, 256, 8420372)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	t = 0
	Fn15028(m, 11, 524297, t, t)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		return 0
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
	Fn15027(m, 8986652, 250, 8420372)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 11, 524320, l, l)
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
	Fn15026(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn15027(m, 8986652, 277, 8420372)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 11, 136, k, k)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	g = k
b:
	Fn16527(m, b, 10450)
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
	G = Fn16930(m, F, p)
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
	J = Fn16932(m, I, q)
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
func Fn16648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	E = Fn14312(m, l2, 9356698)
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
	Fn16649(m, l2, i, l3)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		goto h
	}
a:
	return 0
i:
	Fn16650(m, l2, 8523925, j, l3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	y = Fn14335(m, l2, 9338726, b+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	B = Fn16876(m, l2, A, l3)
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
	Fn16649(m, l2, l, l3)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto q
r:
	Fn16650(m, l2, 8523925, n, l3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	N = Fn14335(m, l2, 9338726, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = Fn16876(m, l2, P, l3)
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
func Fn16777(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, e, b, p, q, i, d, f, r, s, t, c, j, u, v, w int32
	var x, y, z, k, A, l, B, C, D, E, n, F, G, H, h, I int32
	var J, K, L, N, O, g int32
	o = m.G0
	e = o - 16
	m.G0 = e
	b = Fn14198(m, 23561056)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
	Fn15026(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn15027(m, 8978600, 64, 9039271)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 34, 524301, h, h)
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
	Fn14193(m, b, 23561056)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = 0
	goto c
f:
	Fn15026(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn15027(m, 8978600, 76, 9039271)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	Fn15028(m, 34, 106, 8580673, e)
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
	Fn15026(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15027(m, 8978600, 83, 9039271)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 34, 151, n, n)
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
	u = Fn28015(m, j, 8412465)
	a = m.M
	if u == 0 {
		goto l
	}
	x = Fn28015(m, j, 8759505)
	a = m.M
	if x != 0 {
		goto f
	}
	y = Fn16862(m, c, b+4)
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
	v = Fn16862(m, c, b)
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
func Fn16874(m *base.Module, l0 int32, l1 int32) int32 {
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
	u = Fn14337(m, b+48, 40, 9141441, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	w = Fn15919(m, b+48, 8982278, 1111)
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
	i = 9016413
g:
	g = Fn14337(m, e, f, i, b+32)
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
	p = Fn14337(m, b+48, 40, 8953836, b+16)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		goto b
	}
a:
	return 0
f:
	i = 9159504
	goto g
}
func Fn16981(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ab = Fn16895(m, r, c)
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
	ag = Fn16980(m, l0, c, -1)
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
	al = Fn14589(m, b+56, B)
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
	an = Fn14589(m, b+8, A)
	a = m.M
	if an != 0 {
		goto j
	}
	l = 0
	goto a
B:
	E = b + 8
	as = Fn27776(m, E)
	a = m.M
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	ak = Fn14582(m, E, b+56)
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
	ap = Fn14580(m, b+G, f+G)
	a = m.M
	if ap == v {
		s = v
		goto h
	}
	aq = Fn14580(m, b+56, f)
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
	at = Fn27776(m, F)
	a = m.M
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	am = Fn14582(m, F, b+8)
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
func Fn17901(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, s, g, l, n, b, e, f, i, t, u, v, o, w, x, y int32
	var h, c, p, q, r, z, A, B, C, j, D, d int32
	k = 0
	s = m.G0
	g = s - 16
	m.G0 = g
	if l0 == k {
		goto d
	}
	l = 1
	if l1 == 0 {
		d = l
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if n == 0 {
		d = l
		goto b
	}
	b = l1
	e = 0
	f = n
	i = k
g:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch t - 115 {
	case 0:
		goto h
	default:
		h = e
		c = i
	case 5:
		goto i
	}
c:
	p = b + 20
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q != 0 {
		b = p
		e = h
		f = q
		i = c
		goto g
	}
	r = 1
	if c == 0 {
		d = r
		goto b
	}
	z = Fn15979(m, c, l0+372)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		d = r
		goto b
	}
	Fn15026(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15027(m, 8975901, 709, 8529936)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 57, 103, j, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = j
b:
	m.G0 = g + 16
	return d
d:
	d = 0
	goto b
e:
	Fn15026(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15027(m, 8965475, o, 8612634)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	Fn15028(m, 57, 252, 8909657, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto d
j:
	if e == 0 {
		h = b
		c = b
		goto c
	}
	o = 121
	goto e
f:
	h = e
	c = i
	goto c
i:
	v = Fn28015(m, 8686697, f+1)
	a = m.M
	if v == 0 {
		goto j
	}
	goto f
h:
	u = Fn28015(m, 8775263, f+1)
	a = m.M
	if u != 0 {
		goto f
	}
	if e == 0 {
		h = b
		c = b
		goto c
	}
	o = 110
	goto e
a:
	return 0
}
func Fn17979(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, s, h, y, c, t, i, j, k, u, b, d, e, v, w, l int32
	var n, x, z, f, o int32
	var p, q, r, A, B, C, D int64
	g = 0
	s = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if s == g {
		o = g
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l2)))
		y = *(*int32)(unsafe.Add(a, uint32(h)+12))
		if l1 != y {
			o = g
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(l2)+24))
			t = *(*int32)(unsafe.Add(a, uint32(h)+40))
			if 0 < t {
				i = s
				j = t
				k = l0
				for {
					u = 0
					b = u
					p = 0
					d = k
					e = u
					for {
						v = b + 12
						q = int64(*(*uint16)(unsafe.Add(a, uint32(i+e))))
						if b <= 51 {
							r = q<<(uint(base.I64_extend_i32_u(b))%64) | p
							l = d
							n = v
						} else {
							*(*int64)(unsafe.Add(a, uint32(d))) = q<<(uint(base.I64_extend_i32_u(b))%64) | p
							w = d + 8
							if v == 64 {
								r = 0
								l = w
								n = 0
							} else {
								r = int64(uint64(q) >> (uint(base.I64_extend_i32_u(64-b)) % 64))
								l = w
								n = b - 52
							}
						}
						if uint32(e) < 510 {
							b = n
							p = r
							d = l
							e = e + 2
							continue
						}
						break
						break
					}
					x = 1
					if x < j {
						i = i + 512
						j = j - x
						k = k + 384
						continue
					}
					break
					break
				}
			} else {
			}
			z = *(*int32)(unsafe.Add(a, uint32(h)+24))
			f = l0 + z
			A = *(*int64)(unsafe.Add(a, uint32(c)+24))
			*(*int64)(unsafe.Add(a, uint32(f)+24)) = A
			B = *(*int64)(unsafe.Add(a, uint32(c)+16))
			*(*int64)(unsafe.Add(a, uint32(f)+16)) = B
			C = *(*int64)(unsafe.Add(a, uint32(c)+8))
			*(*int64)(unsafe.Add(a, uint32(f)+8)) = C
			D = *(*int64)(unsafe.Add(a, uint32(c)))
			*(*int64)(unsafe.Add(a, uint32(f))) = D
			o = 1
		}
	}
	return o
}
func Fn18557(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15027(m, 8984384, 446, 8778698)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 57, 128, k, k)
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
	b = Fn14825(m, F)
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
	r = Fn14851(m, l1, q, P, c)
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
	Fn14824(m, c)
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
	w = Fn14868(m, l)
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
func Fn18782(m *base.Module, l0 int32, l1 int32) int32 {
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
	u = Fn28015(m, 8820097, h)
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
	w = Fn15993(m, g, s, r, c+12)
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
	Fn15026(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	Fn15027(m, 8966854, 38, 8611858)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	Fn15028(m, 57, 252, 8909657, c)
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
	Fn15026(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	Fn15027(m, 8981605, 160, 8529651)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	j = 0
	Fn15028(m, 57, 154, j, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	Fn15911(m, q, 32)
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
func Fn18881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e = Fn15956(m)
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
	b = Fn14379(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if b == 0 {
		f = c
		goto c
	}
	Fn14384(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	v = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = Fn14815(m, O, e, v, b, d+8)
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
	Q = Fn18882(m, l0, e, 0, l1&1, d+12)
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
	n = Fn15966(m, e)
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
	Fn16015(m, n)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	f = V
c:
	Fn15957(m, e)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn15908(m, Z, 8977466, 546)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Fn15908(m, ab, 8977466, 547)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if b != 0 {
		goto j
	}
e:
	Fn14383(m, b)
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
	S = Fn18883(m, l0, e, 0)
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
func Fn19027(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, c, d, h, i, e, j, k, l, n, o, p, q, f, r int32
	var s, t, u, v, w, x, y, z, A, B, C int32
	b = Fn15922(m, l0, 28, 8977280, 744)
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
	d = Fn15919(m, c, 8977280, 750)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	if d != 0 {
		goto b
	}
	Fn15908(m, b, 8977280, 751)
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
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15027(m, 8977280, 776, 8625395)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15028(m, 57, 250, 8902012, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15908(m, w, 8977280, 80)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn15665(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn15665(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15908(m, b, 8977280, 83)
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
	Fn15908(m, k, 8977280, 760)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn15908(m, b, 8977280, 761)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
i:
	return b
h:
	o = Fn15689(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = Fn15689(m, q)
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
func Fn19029(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn15026(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	Fn15027(m, 8965876, u, 8611115)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	Fn15028(m, 57, 252, 8909657, h)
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
func Fn19133(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, l, b, A, c, B, h, d, C, n, i, o, D, e, E, F int32
	var G, H, p, f, q, r, s, t, I, g, u, v, j, w, J, K int32
	var x, L, y, N, O, P, k, Q int32
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = 67
	b = Fn15906(m, 16, 8975676, 65)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if b == 0 {
		k = l
		goto b
	}
	c = Fn19128(m)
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
	G = Fn15144(m, E, F)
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
	Fn15908(m, b, 8975676, k)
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
	Fn19129(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn17135(m, b+8)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	k = 84
	goto b
n:
	J = Fn15129(m, w)
	a = m.M
	if J != 0 {
		K = *(*int32)(unsafe.Add(a, uint32(j)+4))
		x = K
		goto o
	}
	y = 0
	goto p
}
func Fn19524(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, r, e, f, h, s, i, c, t, u, v, j, d, w, x, y int32
	var k, z, g, A, B, C, D, l, n, E, o, F, p, G, H int32
	var q int64
	b = Fn15906(m, 168, 8984821, 1371)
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
	p = Fn15922(m, o, F, 8984821, 1410)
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
	Fn19523(m, b)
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
	g = Fn15082(m)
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
	C = Fn15097(m, g, B)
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
	n = Fn15919(m, l, 8984821, 1404)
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
func Fn19954(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = 25704640
	c = g
	j = h
d:
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	if d == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[133]))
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
	s = *(*int32)(unsafe.Add(a, _consts[134]))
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
	h = c + 25512880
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
	Fn19950(m, 8, b+32)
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
	w = Fn19949(m, l0, l1, 8990498, b)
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
	z = *(*int32)(unsafe.Add(a, _consts[134]))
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
func Fn19977(m *base.Module, l0 int32) {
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
	s = *(*int32)(unsafe.Add(a, _consts[135]))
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
func Fn20007(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, h, p, e, q, i, b, j, k, r, s, t, l, u, d, v int32
	var w, x, y, f, g int32
	var n, z, o int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	h = 7
	p = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	e = Fn19932(m, p, base.I64_extend_i32_u(l1*48))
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
	l = Fn20186(m, k)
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
func Fn20107(m *base.Module, l0 int32) int32 {
	a := m.M
	var av, l, R, aw, ax, n, S, t, T, u, v, U, o, V, W, w int32
	var x, y, X, Y, b, z, p, d, f, Z, ay, A, B, g, e, q int32
	var az, C, c, r, aA, aa, D, E, F, ab, ac, ad, j, G, ae, aB int32
	var aC, af, h, ag, s, H, I, J, aD, aE, K, ah, ai, L, aj, N int32
	var aF, ak, al, am, aG int32
	var an, k, ao, O, ap, P, aq, Q, ar, as, at, au int64
	var i float64
	av = m.G0
	l = av - 16
	m.G0 = l
	an = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if int64(1)<<(uint(an)%64)&1125899907104772 == 0 {
		goto m
	}
	R = Fn20108(m, l0, l+8)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto n
	}
	if R <= 0 {
		goto o
	}
	i = *(*float64)(unsafe.Add(a, uint32(l)+8))
	if R&2 != 0 {
		goto b
	}
	if base.F64_lt(i, float64(-9.223372036854775e+18)) != 0 {
		k = int64(-9223372036854775807 - 1)
		goto c
	}
	if base.F64_gt(i, float64(9.223372036854775e+18)) != 0 {
		k = 9223372036854775807
		goto c
	}
	k = base.I64_trunc_sat_f64_s(i)
c:
	if base.F64_ne(i, float64(0)) != 0 {
		goto p
	}
q:
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	N = 4
d:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	ak = N | aF&-3
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(ak)
	al = ak
r:
	am = al & 63
s:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[136]))))
	m.G0 = l + 16
	return aG
m:
	am = base.I32_wrap_i64(an & 63)
	goto s
n:
	return 0
o:
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	al = ax
	goto r
b:
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	N = 8
	goto d
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	T = 0
	ao = 0
	u = 1
	if t == u {
		goto t
	}
	v = 3 - t
	U = S & -2
	if U <= v {
		x = v
		y = T
		goto f
	}
	o = v
u:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(n+o))))
	W = base.B2i32(V != 0)
	if V != 0 {
		x = o
		y = W
		goto f
	}
	w = o + 2
	if w < U {
		o = w
		goto u
	}
	x = w
	y = W
f:
	X = 1
	Y = x ^ X
	b = 2
	z = y
	p = n + t&X
v:
	d = n + Y
	if uint32(d) <= uint32(p) {
		g = p
		e = u
		goto g
	}
	f = p
w:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[137]))))
	if ay&1 != 0 {
		goto x
	}
	switch Z - 43 {
	case 0:
		goto y
	default:
		B = f
	case 2:
		goto z
	}
h:
	g = B
	e = u
g:
	if uint32(d) <= uint32(g) {
		c = g
		goto i
	}
	q = g
A:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if az != 48 {
		c = q
		goto i
	}
	C = q + b
	if uint32(C) < uint32(d) {
		q = C
		goto A
	}
	c = C
i:
	if uint32(d) <= uint32(c) {
		goto B
	}
	r = 0
	O = ao
C:
	aA = int32(*(*int8)(unsafe.Add(a, uint32(r+c))))
	aa = aA - 48
	if 9 < uint32(aa) {
		E = r
		P = O
		F = z
		goto D
	}
	ap = base.I64_extend_i32_u(aa) + O*10
	D = r + b
	if uint32(c+D) < uint32(d) {
		r = D
		O = ap
		goto C
	}
	E = D
	P = ap
	F = 1
D:
	if 0 <= P {
		ab = F
		ac = E
		Q = P
		goto j
	}
	if e != 0 {
		goto E
	}
	aq = int64(-9223372036854775807 - 1)
F:
	ad = F
	j = E
	as = aq
G:
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	if j != 0 {
		goto k
	}
	if g != c {
		goto k
	}
	h = -1
a:
	ag = b * 19
	if uint32(j) < uint32(ag) {
		L = h
		goto l
	}
	if uint32(ag) < uint32(j) {
		goto H
	}
	s = 0
	H = c
I:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[138]))))
	aD = base.B2i32(I != J)
	if aD == 0 {
		goto J
	}
K:
	if I != J {
		goto L
	}
	aE = int32(*(*int8)(unsafe.Add(a, uint32(c+b*18))))
	K = aE - 56
M:
	if K < 0 {
		L = h
		goto l
	}
	if e != 0 {
		goto N
	}
	at = int64(-9223372036854775807 - 1)
O:
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
	if e != 0 {
		goto P
	}
	ah = h
Q:
	if K != 0 {
		goto R
	}
	ai = ah
S:
	L = ai
l:
	aj = L
T:
	if aj != 0 {
		goto b
	}
	N = 4
	goto d
p:
	if uint64(k-2251799813685248) < 18442240474082181120 {
		goto e
	}
	if base.I64_reinterpret_f64(i) != base.I64_reinterpret_f64(base.F64_convert_i64_s(k)) {
		goto e
	}
	goto q
t:
	Y = S
	b = 1
	z = T
	p = n
	goto v
x:
	A = f + b
	if uint32(A) < uint32(d) {
		f = A
		goto w
	}
	B = A
	goto h
y:
	B = f + b
	goto h
z:
	g = f + b
	e = 0
	goto g
j:
	if e != 0 {
		goto U
	}
	ar = 0 - Q
V:
	ad = ab
	j = ac
	as = ar
	goto G
B:
	ab = 1
	ac = 0
	Q = ao
	goto j
E:
	aq = 9223372036854775807
	goto F
U:
	ar = Q
	goto V
k:
	if ad != 0 {
		h = z
		goto a
	}
	G = j + c
W:
	ae = 1
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[137]))))
	if aC&ae == 0 {
		h = ae
		goto a
	}
	af = G + b
	if uint32(af) < uint32(d) {
		G = af
		goto W
	}
	h = 0
	goto a
H:
	if e != 0 {
		goto X
	}
	au = int64(-9223372036854775807 - 1)
Y:
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	aj = 2
	goto T
J:
	if uint32(s) < 17 {
		s = s + 1
		H = H + b
		goto I
	}
	goto K
L:
	K = (base.I32_extend8_s(I) - base.I32_extend8_s(J)) * 10
	goto M
N:
	at = 9223372036854775807
	goto O
P:
	ah = 3
	goto Q
R:
	ai = 2
	goto S
X:
	au = 9223372036854775807
	goto Y
}
func Fn20253(m *base.Module, l0 int32) int32 {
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
	i = Fn20254(m, h, x, c+12)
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
func Fn20282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn19977(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 75689
	*(*int32)(unsafe.Add(a, uint32(c))) = 8646157
	k = 11
	Fn19918(m, k, 9006668, c)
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
func Fn20350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, c, j, b, k, t, u, f, v, g, l, d, n, w, x, h int32
	var y, i, o, z, p, q, A, r, B, C, D, E, e int32
	s = m.G0
	c = s - 16
	m.G0 = c
	j = 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(l1) <= uint32(j) {
		goto b
	}
	f = l1
c:
	*(*int32)(unsafe.Add(a, uint32(l4)+112)) = l3
	v = 255
	*(*uint8)(unsafe.Add(a, uint32(l4)+68)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(l4)+64)) = f
	*(*int32)(unsafe.Add(a, uint32(l4)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = l0
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(g)
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l != 0 {
		goto d
	}
	p = j
	q = g
e:
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = q
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	if l2 != 0 {
		goto f
	}
	E = 2
	*(*uint8)(unsafe.Add(a, uint32(l4)+2)) = uint8(E)
	e = 0
a:
	m.G0 = c + 16
	return e
b:
	if l1 != 0 {
		u = *(*int32)(unsafe.Add(a, uint32(b)+48))
		f = base.B2i32(u != 0)
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 77946
	*(*int32)(unsafe.Add(a, uint32(c))) = 8646157
	k = 11
	Fn19918(m, k, 9006668, c)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		e = k
		goto a
	}
g:
	return 0
d:
	d = l
	n = g
h:
	w = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if f == w {
		goto i
	}
	i = n
j:
	o = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if o != 0 {
		d = o
		n = i
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = i | 1
	q = z
	goto e
i:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	h = 32
	y = x | h
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(h)
	i = h
	goto j
f:
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+2)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(p)
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B != 0 {
		e = r
		goto a
	}
	C = Fn20351(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto g
	}
	e = C
	goto a
}
func Fn20374(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	h = Fn28022(m, l2)
	a = m.M
	f = h + 1
	g = base.I64_extend_i32_u(f)
	if l1 != 0 {
		goto e
	}
	k = Fn19930(m, g)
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
	i = Fn19943(m, l1, g)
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
	u = *(*int32)(unsafe.Add(a, _consts[139]))
	if u != 0 {
		goto l
	}
m:
	C = *(*int32)(unsafe.Add(a, _consts[143]))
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
	Fn19923(m, l1, b)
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
	v = *(*int32)(unsafe.Add(a, _consts[140]))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 25704416
	z = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, _consts[141])) = z - w
	A = 25704452
	B = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, _consts[142])) = B - 1
	goto m
}
func Fn20439(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, j, P, Q, k, R, S, q, T, U, V, e, r, n, s, l int32
	var d, f, t, b, u, v, w, x, W, y, z, X, Y, A, B, Z int32
	var aa, ab, ac, C, D, ad, E, ae, F, af, G, ag, H, ah, ai, aj int32
	var ak, g, h, al, I, J, c, o, K, p, L, am, i int32
	var an, N int64
	O = m.G0
	j = O - 16
	m.G0 = j
	an = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if int64(1)<<(uint(an)%64)&281474976776193 == 0 {
		i = 0
		goto c
	}
	P = Fn20050(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = P
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if k&2 == 0 {
		goto g
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if R != 1 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = S
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = e
	if e == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r == 0 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	s = n & 15
	if 12 < uint32(s) {
		goto b
	}
	l = 0
	d = j + 12
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(f) <= uint32(l) {
		goto i
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b+l))))
	v = int32(uint32(u) >> 4)
	if uint32(u) <= 191 {
		g = v
		h = 1
		goto d
	}
	switch v - 12 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	}
	C = 8
	if uint32(f) <= uint32(C) {
		goto m
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if ad != 0 {
		goto n
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	if ae != 0 {
		goto o
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	if af != 0 {
		goto p
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	if ag != 0 {
		goto q
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(C+b))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	g = ah | (ai<<16 | aj<<24 | ak<<8)
	h = 9
d:
	N = base.I64_extend_i32_u(h) + (base.I64_extend_i32_u(g) + base.I64_extend_i32_u(l))
	if uint64(base.I64_extend_i32_u(f)) < uint64(N) {
		goto r
	}
s:
	I = g
	J = h
t:
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	c = J
a:
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if o+c != e {
		goto b
	}
	if o != 0 {
		goto u
	}
	K = 0
v:
	if K != 0 {
		goto b
	}
	p = 1
	if 7 < uint32(o) {
		i = p
		goto c
	}
	if n&223 != 91 {
		goto w
	}
h:
	L = 0
	am = Fn20452(m, l1, L, e, 1)
	a = m.M
	if am == L {
		i = p
		goto c
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l1))) = 0
	i = 0
c:
	m.G0 = j + 16
	return i
f:
	return 0
g:
	if k&16 != 0 {
		goto x
	}
	if k&1 != 0 {
		goto b
	}
	U = Fn20054(m, l0, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto f
	}
	e = U
	goto e
x:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if k&1024 == 0 {
		e = q
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = T + q
	goto e
i:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	c = t
	goto a
l:
	A = 4
	if uint32(f) <= uint32(A) {
		goto y
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(A+b))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	g = Z | (aa<<16 | ab<<24 | ac<<8)
	h = 5
	goto d
k:
	y = 2
	if uint32(f) <= uint32(y) {
		goto z
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(y+b))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	g = X | Y<<8
	h = 3
	goto d
j:
	w = 1
	if !(uint32(f) <= uint32(w)) {
		W = int32(*(*uint8)(unsafe.Add(a, uint32(w+b))))
		g = W
		h = 2
		goto d
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	c = x
	goto a
z:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	c = z
	goto a
y:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	c = B
	goto a
m:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	c = D
	goto a
n:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	c = E
	goto a
o:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	c = F
	goto a
p:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	c = G
	goto a
q:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	c = H
	goto a
r:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if uint64(base.I64_extend_i32_u(f-al)) < uint64(N) {
		I = l
		J = 0
		goto t
	}
	goto s
u:
	K = base.B2i32(uint32(s) <= 2)
	goto v
w:
	if uint32((n-58)&255) < 246 {
		i = p
		goto c
	}
	goto h
	goto h
}
func Fn20806(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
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
	d = Fn20638(m, G)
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
	i = Fn20638(m, u)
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
	j = Fn20638(m, K)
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
func Fn20807(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, e, f, c, i, j, g, k, b, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, d int32
	_, _ = x, z
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+48)))
	if l2 <= h {
		d = 0
		goto c
	}
	e = 7
	f = (l2 + e) & -8
	c = Fn19943(m, l0, base.I64_extend_i32_u(f<<2))
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if c == 0 {
		d = e
		goto c
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+48)))
	g = j << 2
	if g != 0 {
		goto f
	}
g:
	b = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if b == l1+60 {
		goto a
	}
	if l0 == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(l) <= uint32(b) {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(n) <= uint32(b) {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(b) < uint32(p) {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = b
a:
	*(*uint16)(unsafe.Add(a, uint32(l1)+48)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = c
	d = 0
c:
	return d
b:
	return 0
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	base.MemoryCopy(m, c, k, g)
	goto g
d:
	if b == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[139]))
	if t != 0 {
		goto i
	}
j:
	B = *(*int32)(unsafe.Add(a, _consts[143]))
	m.T0[B].(func(*base.Module, int32))(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto a
e:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if r == 0 {
		goto d
	}
	Fn19923(m, l0, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto a
h:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = b
	goto a
i:
	u = *(*int32)(unsafe.Add(a, _consts[140]))
	v = m.T0[u].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = 25704416
	y = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, _consts[141])) = y - v
	z = 25704452
	A = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, _consts[142])) = A - 1
	goto j
}
func Fn20828(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn20977(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, d, g, c, b, x, y, z, k, l, n, h, i, o, p, q int32
	var r, j, e, s, A, B, t, u, C, v, f int32
	w = m.G0
	d = w - 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	g = l0
	c = l1
	b = 0
b:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	y = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[144]))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if l == 48 {
		goto c
	}
	n = l - 49
	h = g
	i = n
	o = 0
d:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32((p-58)&255) < 246 {
		f = b
		goto a
	}
	q = 1
	r = o*10 + p - 48
	if i&255 != 0 {
		h = h + q
		i = i - q
		o = r
		goto d
	}
	j = g + n&255 + 1
	e = r
e:
	if e < base.I32_extend8_s(x-48) {
		f = b
		goto a
	}
	if z < e {
		f = b
		goto a
	}
	if k == 0 {
		goto f
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if k != B {
		f = b
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	u = 4
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t + u
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(C))) = e
	v = 1
	g = j + v
	c = c + u
	b = b + v
	goto b
g:
	return f
a:
	goto g
c:
	j = g
	e = 0
	goto e
f:
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s + 4
	A = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(A))) = e
	f = b + 1
	goto a
}
func Fn21204(m *base.Module, l0 int32) {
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
func Fn21410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, n, b, o, p, i, q, r, j, f, s, k, g, t, u, v int32
	var h, d, w, l, x, y, z, A, B, e, C, D int32
	_ = s
	c = 0
	n = m.G0
	b = n - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l5))) = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = int32(*(*int8)(unsafe.Add(a, uint32(l0)+16)))
	i = o + p<<2 + 216
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(r)+80))
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	f = Fn12025(m, j, l2, l3, c)
	a = m.M
	s = base.B2i32(c <= f)
	if c <= f {
		goto e
	}
	k = c
f:
	*(*int32)(unsafe.Add(a, uint32(l5))) = k
	if c <= f {
		h = c
		goto c
	}
	g = *(*int32)(unsafe.Add(a, _consts[32]))
	if uint32(g) <= 27 {
		goto g
	}
h:
	t = Fn22183(m, g, b+32, 256)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	Fn21514(m, l1, 8574376, b+16)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+1580)) = g
	d = 55
i:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if w&8 == 0 {
		e = d
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if l != 0 {
		goto j
	}
d:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z <= 0 {
		e = d
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	Fn21519(m, l1, l0, 8428554, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	e = d
a:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = int32(*(*int8)(unsafe.Add(a, uint32(l0)+16)))
	*(*int32)(unsafe.Add(a, uint32(C+D<<2+216))) = q
	m.G0 = b + 288
	return e
c:
	if l1 == 0 {
		e = h
		goto a
	}
	d = h
	goto i
e:
	k = f
	goto f
g:
	if int32(1)<<(uint(g)%32)&201326656 != 0 {
		h = 81
		goto c
	}
	goto h
b:
	return 0
j:
	x = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if x <= 0 {
		e = d
		goto a
	}
	goto d
	goto d
}
func Fn21411(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	g = Fn12024(m, p, l2, l3, c)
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
	h = *(*int32)(unsafe.Add(a, _consts[32]))
	if h == 6 {
		i = l
		goto b
	}
	if h == 27 {
		i = l
		goto b
	}
	r = Fn22183(m, h, b+32, 256)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	Fn21514(m, l1, 8574340, b+16)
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
	Fn21519(m, l1, l0, 8428529, b)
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
	Fn22200(m, j)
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
func Fn21414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, q, r, g, s, t, h, i, u, v, w, j, k, x int32
	var l, y, e, z, A, B, C, c, D int32
	var E, F, f, d, n int64
	o = m.G0
	m.G0 = o - 32
	p = m.G0
	if p < 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch l2 - 2 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	case 6:
		goto f
	case 8:
		goto g
	case 12:
		goto h
	case 14:
		goto i
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+52))
	B = m.T0[A].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, e, l1, l2, l3, l4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto k
	}
	c = B
a:
	D = m.G0
	m.G0 = D + 32
	return c
c:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x == 25520288 {
		goto l
	}
	l = l0 + 17
m:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*int32)(unsafe.Add(a, uint32(l3))) = y & 1
	c = 0
	goto a
f:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	base.MemoryCopy(m, l4, b+84, int32(98))
	c = k
	goto a
d:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+237)))
	if t&1 != 0 {
		goto n
	}
	j = -1
o:
	*(*int32)(unsafe.Add(a, uint32(l3))) = j
	c = 0
	goto a
g:
	g = 0
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = (b + 16) & (g - s&1)
	c = g
	goto a
h:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+236)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = r
	c = 0
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l4))) = q
	c = 0
	goto a
n:
	h = b + 216
	i = b + 184
	E = *(*int64)(unsafe.Add(a, uint32(h)))
	F = *(*int64)(unsafe.Add(a, uint32(i)))
	f = E - F
	if 9223372036854774 < f {
		goto p
	}
	if f < -9223372036854774 {
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+8))
	v = *(*int32)(unsafe.Add(a, uint32(i)+8))
	w = base.I32_div_s(u-v, int32(1000))
	d = base.I64_extend_i32_s(w) + f*1000
b:
	if 2147483647 <= d {
		goto r
	}
	n = d
s:
	j = base.I32_wrap_i64(n)
	goto o
p:
	d = 9223372036854775807
	goto b
q:
	d = int64(-9223372036854775807 - 1)
	goto b
r:
	n = 2147483647
	goto s
l:
	l = b + 237
	goto m
j:
	c = 48
	goto a
k:
	return 0
}
func Fn21425(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn21519(m, l1, l0, 8529162, e)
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
func Fn21542(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn28022(m, l0)
	a = m.M
	if i != 0 {
		f = i
		goto e
	}
	o = *(*int32)(unsafe.Add(a, _consts[145]))
	p = m.T0[o].(func(*base.Module, int32) int32)(m, 9357320)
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
	r = Fn22169(m, b+16, b+15, 1)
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
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c&15)+uint32(_consts[146]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(u)
	v = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c&240)>>4))+uint32(_consts[146]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(v)
	w = Fn22169(m, b+16, b+12, 3)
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
func Fn21572(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, c, k, i, p, q, r, s, l, t, b, d, e, j, u, v int32
	var n, w, x, f, g, y, z, h int32
	o = m.G0
	c = o - 16
	m.G0 = c
	if l2&1 != 0 {
		goto e
	}
	k = 0
f:
	if k == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[147]))) = l4
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[148]))) = l3
	l = 3
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if t == l {
		goto h
	}
	y = Fn21573(m, l0, l1, l2, 2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = y
b:
	m.G0 = c + 16
	return h
e:
	k = l4
	goto f
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+16))
	r = m.T0[q].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, i, l2, l3, l4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = r
	goto b
i:
	h = 23
	goto b
a:
	return 0
h:
	b = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[149])))
	if uint32(l4) < uint32(b) {
		goto j
	}
	d = b
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[147]))) = l4 - d
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[149]))) = b - d
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[148]))) = d + l3
	if uint32(l4) < uint32(b) {
		f = 0
		g = l
		goto c
	}
	e = 0
	if uint32(b) < uint32(l4) {
		goto l
	}
	j = e
m:
	u = Fn13360(m, l1+16408)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if uint32(b) < uint32(l4) {
		f = j
		g = e
		goto c
	}
	if u == 0 {
		f = j
		g = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[150])))
	if n != 0 {
		goto n
	}
	Fn21514(m, l0, 9223157, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	f = 61
	g = e
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = g
	h = f
	goto b
j:
	d = l4
	goto k
l:
	j = 23
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	Fn21514(m, l0, 8573592, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn21608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	H = Fn21894(m, l0, G, l2, l3, l4, l5)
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
	Fn22200(m, e)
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
	Fn21517(m, l0, 8780842, 0)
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
	Fn22200(m, d)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	N = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+1006)))
	Fn21722(m, l0, 0, N, b+16)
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
	Fn21725(m, l0, p)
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
func Fn21626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = Fn21624(m, h, i, u, v, w, l3, d+12)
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
	Fn22181(m, b, F+36)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[151]))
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
	q = Fn21624(m, l0, l1, e, e, e, l3, d+12)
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
	Fn22181(m, c, z+36)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[151]))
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
func Fn21718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn22200(m, G)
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
	Fn21514(m, l0, 8898484, i+-48)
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
	ag = Fn21701(m, l0, J, 1)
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
	w = Fn21776(m, l0, l1, 2)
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
	z = Fn21776(m, l0, l1, 1)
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
	P = Fn21760(m, l0)
	a = m.M
	r = Fn22201(m, P, g+224)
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
	K = Fn22202(m, G, l0+1072)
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
	I = 8752186
J:
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	Fn21514(m, l0, 8553761, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	goto i
I:
	I = 8655220
	goto J
c:
	return 0
o:
	*(*int64)(unsafe.Add(a, uint32(i+-16))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	Fn21514(m, l0, 8898553, i+-32)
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
	ac = Fn21384(m, c)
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
func Fn21752(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ax, f, ac, h, g, ay, ad, N, O, az, o, ae, af, ag, ah, aA int32
	var ai, aj, E, k, p, q, b, d, P, Q, ak, al, am, aB, an, i int32
	var R, ao, r, l, ap, s, t, u, v, F, G, S, T, H, aC, aD int32
	var w, x, c, e, U, V, aq, ar, as, aE, at, j, W, au, y, n int32
	var av, z, A, B, C, I, J, X, Y, K, L, aF, Z, aa, aw, aG int32
	var ab, aH, aI, aJ, D int32
	var aK, aL int64
	ax = m.G0
	f = ax - 80
	m.G0 = f
	ac = 2
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if h == 0 {
		D = ac
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g == 0 {
		D = ac
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ay == 91 {
		goto s
	}
	if l2 == 0 {
		goto h
	}
	w = l1 + 12
	x = l1 + 20
	c = 0
	if w != 0 {
		goto t
	}
u:
	if x != 0 {
		goto v
	}
w:
	if g == 0 {
		z = c
		A = c
		B = c
		C = c
		goto b
	}
	e = c
x:
	U = h + e
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if V == 0 {
		goto y
	}
	if uint32((V-48)&255) < 10 {
		goto i
	}
	switch V - 37 {
	case 0:
		goto z
	default:
		z = e
		A = e
		B = c
		C = c
	case 9, 21, 28, 29, 30, 31, 32, 33, 60, 61, 62, 63, 64, 65:
		goto i
	}
b:
	if g != A {
		K = c
		goto f
	}
	I = z
	J = B
	X = C
j:
	if w == 0 {
		goto k
	}
	if I == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(w))) = h
k:
	Y = 1
	if x == 0 {
		K = Y
		goto f
	}
	if J == 0 {
		K = Y
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(x))) = X
	K = Y
f:
	if K == 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(L) <= 45 {
		goto A
	}
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+46)) = uint8(aJ)
l:
	D = 0
a:
	m.G0 = f + 80
	return D
s:
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = h + ad
	N = f + 76
	O = f + 16
	az = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(O))) = 0
	o = 0
B:
	ae = o + az
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if af == 0 {
		goto m
	}
	if af == 93 {
		goto m
	}
	ag = 1
	ah = o + ag
	if uint32(ah) <= uint32(g-ad) {
		o = ah
		goto B
	}
	ai = ag
C:
	aj = ai
D:
	if aj == 0 {
		goto E
	}
F:
	D = 3
	goto a
G:
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+46)) = uint8(aD)
	goto l
H:
	if o == 0 {
		goto I
	}
	aA = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aA
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(N))) = ae
	ai = 0
	goto C
m:
	goto H
I:
	aj = 2
	goto D
E:
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	k = *(*int32)(unsafe.Add(a, uint32(f)+20))
	p = l1 + 12
	q = l1 + 20
	b = 0
	if p != 0 {
		goto J
	}
K:
	if q != 0 {
		goto L
	}
M:
	if k == 0 {
		s = b
		t = b
		u = b
		v = b
		goto c
	}
	d = b
N:
	P = E + d
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if Q == 0 {
		goto O
	}
	if uint32((Q-48)&255) < 10 {
		goto n
	}
	switch Q - 37 {
	case 0:
		goto P
	default:
		s = d
		t = d
		u = b
		v = b
	case 9, 21, 28, 29, 30, 31, 32, 33, 60, 61, 62, 63, 64, 65:
		goto n
	}
c:
	if k != t {
		H = b
		goto g
	}
	F = s
	G = u
	S = v
o:
	if p == 0 {
		goto p
	}
	if F == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(p))) = E
p:
	T = 1
	if q == 0 {
		H = T
		goto g
	}
	if G == 0 {
		H = T
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(q))) = S
	H = T
g:
	if H != 0 {
		goto G
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_rotl(aK, int64(32))
	Fn21514(m, l0, 9261056, f)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto Q
	}
	goto F
J:
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	goto K
L:
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
	goto M
P:
	al = 1
	am = int32(*(*uint8)(unsafe.Add(a, uint32(P+al))))
	if am != 50 {
		goto R
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(P+2))))
	an = 53 - aB
S:
	if an != 0 {
		goto T
	}
	i = d + 3
U:
	R = i + E
	if uint32(k) <= uint32(i) {
		s = d
		t = i
		u = b
		v = R
		goto c
	}
	ao = k - i
	r = b
V:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(r+(E+i)))))
	if l == 0 {
		goto q
	}
	if uint32((l&223-65)&255) < 26 {
		goto d
	}
	if uint32((l-48)&255) < 10 {
		goto d
	}
	if uint32(l-45) < 2 {
		goto d
	}
	if l == 126 {
		goto d
	}
	if l != 95 {
		goto q
	}
d:
	ap = r + 1
	if ao != ap {
		r = ap
		goto V
	}
	F = d
	G = ao
	S = R
	goto o
W:
	F = k
	G = b
	S = b
	goto o
O:
	s = d
	t = d
	u = b
	v = b
	goto c
n:
	ak = d + 1
	if k != ak {
		d = ak
		goto N
	}
	goto W
R:
	an = 50 - am
	goto S
T:
	i = d + al
	goto U
q:
	s = d
	t = i + r
	u = r
	v = R
	goto c
Q:
	return 0
h:
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+12)) = aL
	goto l
t:
	*(*int64)(unsafe.Add(a, uint32(w))) = 0
	goto u
v:
	*(*int64)(unsafe.Add(a, uint32(x))) = 0
	goto w
z:
	ar = 1
	as = int32(*(*uint8)(unsafe.Add(a, uint32(U+ar))))
	if as != 50 {
		goto X
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(U+2))))
	at = 53 - aE
Y:
	if at != 0 {
		goto Z
	}
	j = e + 3
aa:
	W = j + h
	if uint32(g) <= uint32(j) {
		z = e
		A = j
		B = c
		C = W
		goto b
	}
	au = g - j
	y = c
ab:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(y+(h+j)))))
	if n == 0 {
		goto r
	}
	if uint32((n&223-65)&255) < 26 {
		goto e
	}
	if uint32((n-48)&255) < 10 {
		goto e
	}
	if uint32(n-45) < 2 {
		goto e
	}
	if n == 126 {
		goto e
	}
	if n != 95 {
		goto r
	}
e:
	av = y + 1
	if au != av {
		y = av
		goto ab
	}
	I = e
	J = au
	X = W
	goto j
ac:
	I = g
	J = c
	X = c
	goto j
y:
	z = e
	A = e
	B = c
	C = c
	goto b
i:
	aq = e + 1
	if g != aq {
		e = aq
		goto x
	}
	goto ac
X:
	at = 50 - as
	goto Y
Z:
	j = e + ar
	goto aa
r:
	z = e
	A = j + y
	B = y
	C = W
	goto b
A:
	if L != 0 {
		goto ad
	}
ae:
	Z = 0
	aa = 16
	aw = f + aa
	*(*uint8)(unsafe.Add(a, uint32(aw+L))) = uint8(Z)
	aG = m.G0
	ab = aG - aa
	m.G0 = ab
	aH = Fn22176(m, 1, aw, ab+12)
	a = m.M
	m.G0 = ab + aa
	aI = base.B2i32(Z < aH) ^ 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+46)) = uint8(aI)
	D = Z
	goto a
ad:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, f+16, aF, L)
	goto ae
}
func Fn21983(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, o, p, I, g, q, r, d, h, s, b, c, t, u, v, J int32
	var K, L, w, N, O, P, x, Q, R, y, S, T, U, z, V, W int32
	var X, i, j, k, A, l, B, C, Y, n, D, E, F, G, e, H int32
	var Z, aa, ab, ac, ad int32
	f = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+62)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[152]))))
	g = I & l1
	q = o + g<<2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == f {
		F = l1
		G = l2
		e = g
		H = f
	} else {
		d = l1
		h = l2
		s = o
		b = g
		c = f
		t = p
		u = q
		v = r
		for {
			J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			K = int32(*(*uint8)(unsafe.Add(a, uint32(J+b))))
			if uint32(K) < uint32(c&255) {
				*(*int32)(unsafe.Add(a, uint32(u))) = h
				L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				w = L + b
				N = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
				O = N ^ c
				*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(O)
				P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				x = P + b
				Q = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
				*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(c)
				R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				y = R + b
				S = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
				T = S ^ d
				*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(T)
				U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				z = U + b
				V = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
				*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(d)
				W = *(*int32)(unsafe.Add(a, uint32(l0)))
				X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+62)))
				i = d ^ V
				j = v
				k = W
				A = c ^ Q
				l = X
			} else {
				i = d
				j = h
				k = s
				A = c
				l = t
			}
			B = 1
			C = A + B
			Y = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[152]))))
			n = Y & (b + B)
			D = k + n<<2
			E = *(*int32)(unsafe.Add(a, uint32(D)))
			if E != 0 {
				d = i
				h = j
				s = k
				b = n
				c = C
				t = l
				u = D
				v = E
				continue
			}
			break
			break
		}
		F = i
		G = j
		e = n
		H = C
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(Z+e))) = uint8(F)
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aa+e<<2))) = G
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(ab+e))) = uint8(H)
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+60)))
	ad = ac + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+60)) = uint16(ad)
	return
}
func Fn22321(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn22325(m, l0, int32(uint32((f^base.I32_rotr(f, int32(16)))&-16711936)>>(uint(g)%32))^base.I32_rotr(f, g), y, o)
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
	Fn22234(m, l0, 8721741)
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
func Fn22352(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, v, e, f, g, h, i, w, x, y, z, A, B, C, j, b int32
	var k, l, s, d, D, n, E, c, F, o, G, H, p, I, q, J int32
	var K, L, N, O, P, Q, R, S, t, u int32
	if l4 <= 0 {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if r == 0 {
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(l0)+352))
			e = *(*int32)(unsafe.Add(a, uint32(v)+20))
			f = l1
			g = l3
			h = l4
			for {
				i = g << 2
				w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
				x = *(*int32)(unsafe.Add(a, uint32(i+w)))
				y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
				z = *(*int32)(unsafe.Add(a, uint32(y+i)))
				A = *(*int32)(unsafe.Add(a, uint32(l2)))
				B = *(*int32)(unsafe.Add(a, uint32(A+i)))
				C = *(*int32)(unsafe.Add(a, uint32(f)))
				j = x
				b = C
				k = z
				l = B
				s = r
				for {
					d = 2
					D = int32(*(*uint8)(unsafe.Add(a, uint32(b+d))))
					n = e + D<<(uint(d)%32)
					E = *(*int32)(unsafe.Add(a, uint32(n)+2048))
					c = 1
					F = int32(*(*uint8)(unsafe.Add(a, uint32(b+c))))
					o = e + F<<(uint(d)%32)
					G = *(*int32)(unsafe.Add(a, uint32(o)+1024))
					H = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
					p = e + H<<(uint(d)%32)
					I = *(*int32)(unsafe.Add(a, uint32(p)))
					q = 16
					J = int32(uint32(E+(G+I)) >> (uint(q) % 32))
					*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(J)
					K = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[153])))
					L = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[154])))
					N = *(*int32)(unsafe.Add(a, uint32(p)+3072))
					O = int32(uint32(K+(L+N)) >> (uint(q) % 32))
					*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(O)
					P = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[155])))
					Q = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[156])))
					R = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[153])))
					S = int32(uint32(P+(Q+R)) >> (uint(q) % 32))
					*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(S)
					t = s - c
					if t != 0 {
						j = j + c
						b = b + 3
						k = k + c
						l = l + c
						s = t
						continue
					}
					break
					break
				}
				u = 1
				if 2 <= h {
					f = f + 4
					g = g + u
					h = h - u
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, v, e, f, g, h, i, w, x, y, z, A, B, C, j, b int32
	var k, l, s, d, D, n, E, c, F, o, G, H, p, I, q, J int32
	var K, L, N, O, P, Q, R, S, t, u int32
	if l4 <= 0 {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if r == 0 {
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(l0)+352))
			e = *(*int32)(unsafe.Add(a, uint32(v)+20))
			f = l1
			g = l3
			h = l4
			for {
				i = g << 2
				w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
				x = *(*int32)(unsafe.Add(a, uint32(i+w)))
				y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
				z = *(*int32)(unsafe.Add(a, uint32(y+i)))
				A = *(*int32)(unsafe.Add(a, uint32(l2)))
				B = *(*int32)(unsafe.Add(a, uint32(A+i)))
				C = *(*int32)(unsafe.Add(a, uint32(f)))
				j = x
				b = C
				k = z
				l = B
				s = r
				for {
					d = 2
					D = int32(*(*uint8)(unsafe.Add(a, uint32(b+d))))
					n = e + D<<(uint(d)%32)
					E = *(*int32)(unsafe.Add(a, uint32(n)+2048))
					c = 1
					F = int32(*(*uint8)(unsafe.Add(a, uint32(b+c))))
					o = e + F<<(uint(d)%32)
					G = *(*int32)(unsafe.Add(a, uint32(o)+1024))
					H = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
					p = e + H<<(uint(d)%32)
					I = *(*int32)(unsafe.Add(a, uint32(p)))
					q = 16
					J = int32(uint32(E+(G+I)) >> (uint(q) % 32))
					*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(J)
					K = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[153])))
					L = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[154])))
					N = *(*int32)(unsafe.Add(a, uint32(p)+3072))
					O = int32(uint32(K+(L+N)) >> (uint(q) % 32))
					*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(O)
					P = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[155])))
					Q = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[156])))
					R = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[153])))
					S = int32(uint32(P+(Q+R)) >> (uint(q) % 32))
					*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(S)
					t = s - c
					if t != 0 {
						j = j + c
						b = b + 4
						k = k + c
						l = l + c
						s = t
						continue
					}
					break
					break
				}
				u = 1
				if 2 <= h {
					f = f + 4
					g = g + u
					h = h - u
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, v, e, f, g, h, i, w, x, y, z, A, B, C, j, b int32
	var k, l, s, D, d, n, E, c, F, o, G, H, p, I, q, J int32
	var K, L, N, O, P, Q, R, S, t, u int32
	if l4 <= 0 {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if r == 0 {
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(l0)+352))
			e = *(*int32)(unsafe.Add(a, uint32(v)+20))
			f = l1
			g = l3
			h = l4
			for {
				i = g << 2
				w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
				x = *(*int32)(unsafe.Add(a, uint32(i+w)))
				y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
				z = *(*int32)(unsafe.Add(a, uint32(y+i)))
				A = *(*int32)(unsafe.Add(a, uint32(l2)))
				B = *(*int32)(unsafe.Add(a, uint32(A+i)))
				C = *(*int32)(unsafe.Add(a, uint32(f)))
				j = x
				b = C
				k = z
				l = B
				s = r
				for {
					D = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
					d = 2
					n = e + D<<(uint(d)%32)
					E = *(*int32)(unsafe.Add(a, uint32(n)+2048))
					c = 1
					F = int32(*(*uint8)(unsafe.Add(a, uint32(b+c))))
					o = e + F<<(uint(d)%32)
					G = *(*int32)(unsafe.Add(a, uint32(o)+1024))
					H = int32(*(*uint8)(unsafe.Add(a, uint32(b+d))))
					p = e + H<<(uint(d)%32)
					I = *(*int32)(unsafe.Add(a, uint32(p)))
					q = 16
					J = int32(uint32(E+(G+I)) >> (uint(q) % 32))
					*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(J)
					K = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[153])))
					L = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[154])))
					N = *(*int32)(unsafe.Add(a, uint32(p)+3072))
					O = int32(uint32(K+(L+N)) >> (uint(q) % 32))
					*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(O)
					P = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[155])))
					Q = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[156])))
					R = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[153])))
					S = int32(uint32(P+(Q+R)) >> (uint(q) % 32))
					*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(S)
					t = s - c
					if t != 0 {
						j = j + c
						b = b + 3
						k = k + c
						l = l + c
						s = t
						continue
					}
					break
					break
				}
				u = 1
				if 2 <= h {
					f = f + 4
					g = g + u
					h = h - u
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, v, e, f, g, h, i, w, x, y, z, A, B, C, j, b int32
	var k, l, s, D, d, n, E, c, F, o, G, H, p, I, q, J int32
	var K, L, N, O, P, Q, R, S, t, u int32
	if l4 <= 0 {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if r == 0 {
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(l0)+352))
			e = *(*int32)(unsafe.Add(a, uint32(v)+20))
			f = l1
			g = l3
			h = l4
			for {
				i = g << 2
				w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
				x = *(*int32)(unsafe.Add(a, uint32(i+w)))
				y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
				z = *(*int32)(unsafe.Add(a, uint32(y+i)))
				A = *(*int32)(unsafe.Add(a, uint32(l2)))
				B = *(*int32)(unsafe.Add(a, uint32(A+i)))
				C = *(*int32)(unsafe.Add(a, uint32(f)))
				j = x
				b = C
				k = z
				l = B
				s = r
				for {
					D = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
					d = 2
					n = e + D<<(uint(d)%32)
					E = *(*int32)(unsafe.Add(a, uint32(n)+2048))
					c = 1
					F = int32(*(*uint8)(unsafe.Add(a, uint32(b+c))))
					o = e + F<<(uint(d)%32)
					G = *(*int32)(unsafe.Add(a, uint32(o)+1024))
					H = int32(*(*uint8)(unsafe.Add(a, uint32(b+d))))
					p = e + H<<(uint(d)%32)
					I = *(*int32)(unsafe.Add(a, uint32(p)))
					q = 16
					J = int32(uint32(E+(G+I)) >> (uint(q) % 32))
					*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(J)
					K = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[153])))
					L = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[154])))
					N = *(*int32)(unsafe.Add(a, uint32(p)+3072))
					O = int32(uint32(K+(L+N)) >> (uint(q) % 32))
					*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(O)
					P = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[155])))
					Q = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[156])))
					R = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[153])))
					S = int32(uint32(P+(Q+R)) >> (uint(q) % 32))
					*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(S)
					t = s - c
					if t != 0 {
						j = j + c
						b = b + 4
						k = k + c
						l = l + c
						s = t
						continue
					}
					break
					break
				}
				u = 1
				if 2 <= h {
					f = f + 4
					g = g + u
					h = h - u
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
func Fn22721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
func Fn22728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
func Fn22734(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, c, b, d, o, p, g, h, q, i, j, r, s, e, f, k int32
	var l, t, u, v, w, x int32
	var y, z, A, B int64
	_, _ = u, w
	n = m.G0
	c = n - 48
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if d <= 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if o < d {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+112))
	i = p + d<<2
d:
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j != 0 {
		e = j
		goto e
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	r = *(*int32)(unsafe.Add(a, uint32(b)+112))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	e = s
e:
	f = e
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if k == 0 {
		goto c
	}
	l = f + 1
	if k != 37 {
		f = l
		goto f
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if t != 115 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = b + 24
	u = Fn27984(m, l1, 200, e, c+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto g
	}
h:
	m.G0 = c + 48
	return
b:
	g = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if g == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if d < h {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if q < d {
		goto a
	}
	i = g + (d-h)<<2
	goto d
c:
	y = *(*int64)(unsafe.Add(a, uint32(b)+24))
	z = *(*int64)(unsafe.Add(a, uint32(b)+32))
	A = *(*int64)(unsafe.Add(a, uint32(b)+40))
	B = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(c+24))) = B
	*(*int64)(unsafe.Add(a, uint32(c+16))) = A
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(c))) = y
	w = Fn27984(m, l1, 200, e, c)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto h
	}
g:
	return
}
func Fn22944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, w, c, x, i, y, e, z, A, B, C, D, d, E, F, G int32
	var H, I, b, j, g, J, K, L, N, k, O, l, n, P, Q, R int32
	var S, T, U, V, o, p, q, r, W, X, Y, f, Z, s, aa, t int32
	var u, ab, ac, ad, ae, af, ag, v int32
	_, _, _, _, _, _, _ = C, H, P, R, ab, ad, af
	h = 0
	w = m.G0
	c = w - 112
	m.G0 = c
	x = *(*int32)(unsafe.Add(a, uint32(l3)))
	if x <= h {
		goto f
	}
	v = h
g:
	m.G0 = c + 112
	return v
f:
	i = Fn12170(m, l1, 24042984, 24043204, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = Fn25592(m, c+76)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+48))
	C = m.T0[B].(func(*base.Module, int32, int32) int32)(m, i, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = Fn25472(m, 64)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if d == 0 {
		goto h
	}
	F = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(F)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24309316
	G = 64
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(G)
	H = Fn26695(m, d, c+12, 0, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 23888678
	b = c + 12
	j = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309316
	g = *(*int32)(unsafe.Add(a, uint32(c+j)))
	if g == 0 {
		goto i
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(g+18))))
	if K != 0 {
		goto j
	}
	N = 296
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(N)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10
b:
	k = 0
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if l < k {
		goto k
	}
	n = l >> 5
l:
	P = Fn26753(m, d, b, k, n)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn26714(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = T
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	switch U {
	case 0:
		q = 9357320
		goto c
	case 1:
		goto m
	case 2:
		goto n
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	af = Fn25590(m, e)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	v = d
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto d
i:
	J = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(J)
	goto b
j:
	L = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(L)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	goto b
k:
	n = O
	goto l
e:
	W = Fn22860(m, r)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(W<<2)+uint32(_consts[157])))
	f = Fn26705(m, c+12, Y, -1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	s = 0
	aa = *(*int32)(unsafe.Add(a, uint32(f)+8))
	t = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if t < s {
		goto o
	}
	u = t >> 5
p:
	ab = Fn26753(m, d, f, s, u)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = Fn26714(m, f)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto d
c:
	r = q
	goto e
m:
	q = e + 19
	goto c
n:
	V = *(*int32)(unsafe.Add(a, uint32(e)+28))
	o = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if o != 0 {
		goto q
	}
	p = 9357320
r:
	r = p
	goto e
q:
	p = o
	goto r
o:
	u = aa
	goto p
}
func Fn22987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	C = *(*float64)(unsafe.Add(a, _consts[158]))
	c = base.F64_add(base.F64_mul(C, base.F64_add(base.F64_convert_i32_s(l3), float64(-0.5))), base.F64_convert_i32_s(l1))
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = Fn22975(m, o, base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(c)), 1, l4)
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
	Fn22892(m, l0, 20, h)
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
	Fn22892(m, l0, 20, h-1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	Fn22891(m, l0, l4)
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
	Fn22892(m, l0, 20, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn22999(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	N = Fn22937(m, l0, l1, l2)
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
	u = Fn22890(m, b, 19, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn22890(m, b, 2, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn22890(m, b, 22, l2)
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
	P = Fn22974(m, l0, u, w, base.B2i32(y != 0), l2)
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
	H = Fn22975(m, G, base.F64_convert_i32_s(i-2440562), 1, l2)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	f = H - i + 2440587
	goto c
}
func Fn23013(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn23057(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var v, w, x, y, z, A, e, f, l, B, C, D, c, E, g, F int32
	var n, o, G, H, h, I, J, K, L, N, O, P, Q, R, S, b int32
	var T, U, p, q, V, W, i, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah int32
	var ai, d, r, s, j, t, u, k float64
	_, _, _ = O, Q, ac
	v = m.G0
	m.G0 = v - 32
	w = m.G0
	if w < 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(l4)))
	if x <= 0 {
		goto k
	}
e:
	ah = m.G0
	m.G0 = ah + 32
	return l2
j:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	switch y {
	case 0, 1:
		goto l
	case 2:
		goto m
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto e
f:
	A = m.G0
	e = A - 272
	m.G0 = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+268)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(l-4)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	D = *(*int32)(unsafe.Add(a, _consts[159]))
	if C == D {
		goto n
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b = m.T0[S].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(l4)))
	if U <= 0 {
		goto o
	}
b:
	Z = *(*int32)(unsafe.Add(a, uint32(l4)))
	if Z <= 0 {
		goto p
	}
g:
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	m.T0[af].(func(*base.Module, int32))(m, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
d:
	m.G0 = e + 272
	goto e
l:
	ai = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	d = ai
	goto f
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = base.F64_convert_i32_s(z)
	goto f
n:
	c = Fn23320(m, e+8, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = e + 268
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if F <= 0 {
		goto q
	}
c:
	K = *(*int32)(unsafe.Add(a, uint32(e)+268))
	if K <= 0 {
		goto r
	}
s:
	Q = Fn22872(m, c)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		goto d
	}
a:
	return 0
t:
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	goto c
q:
	r = float64(1.838821689216e+17)
	if base.F64_gt(d, r) != 0 {
		goto u
	}
	s = float64(-1.84303902528e+17)
	if base.F64_lt(d, s) != 0 {
		goto v
	}
	G = Fn25785(m, d)
	a = m.M
	if G != 0 {
		goto t
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	j = d
	h = H
h:
	*(*float64)(unsafe.Add(a, uint32(c)+128)) = j
	I = h&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(I)
	base.MemoryFill(m, c+4, int32(0), int32(120))
	J = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(J)
	goto c
u:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if n&16 != 0 {
		j = r
		h = n
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	goto c
v:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if o&16 != 0 {
		j = s
		h = o
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	goto c
r:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+36))
	O = m.T0[N].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, c, l2, l3, l4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto s
w:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto b
o:
	t = float64(1.838821689216e+17)
	if base.F64_gt(d, t) != 0 {
		goto x
	}
	u = float64(-1.84303902528e+17)
	if base.F64_lt(d, u) != 0 {
		goto y
	}
	V = Fn25785(m, d)
	a = m.M
	if V != 0 {
		goto w
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	k = d
	i = W
i:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = k
	X = i&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(X)
	base.MemoryFill(m, b+4, int32(0), int32(120))
	Y = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(Y)
	goto b
x:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if p&16 != 0 {
		k = t
		i = p
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto b
y:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if q&16 != 0 {
		k = u
		i = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto b
p:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+36))
	ac = m.T0[ab].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, b, l2, l3, l4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn23279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	v = Fn23280(m, l0, l1, b, l4)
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
func Fn23494(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn24939(m, q)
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
	Fn24939(m, c)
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
	Fn24939(m, l)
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
	Fn25474(m, w)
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 23905156
	Fn23496(m, l0, b+12)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = Fn23502(m, b+12)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 23951088
	g = Fn25472(m, 64)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if g == 0 {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn23495(m, g, B, b+28)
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
func Fn23799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ai, b, aj, ak, al, z, A, am, an, ao, ap, aq, B, k, C, p int32
	var t, ar, u, as, q, l, e, D, at, E, F, g, G, au, av, aw int32
	var H, I, J, c, K, ax, L, N, h, O, P, Q, ay, az, aA, aB int32
	var aC, aD, R, S, T, d, U, aE, V, W, i, X, aF, aG, aH, Y int32
	var n, Z, r, v, aI, w, aJ, s, o, f, aa, aK, ab, ac, j, ad int32
	var ae, aL, aM, aN, aO, x, af, aP, aQ, aR, aS, aT, ag, aU, aV, ah int32
	var aW, aX, y int32
	_, _, _ = aS, aU, aW
	ai = m.G0
	b = ai - 368
	m.G0 = b
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if al != 0 {
		goto k
	}
	z = l0 + 84
l:
	A = aj + z + l1
	if l2 == 0 {
		goto m
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if an == 39 {
		goto n
	}
	y = 0
f:
	m.G0 = b + 368
	return y
k:
	z = ak
	goto l
g:
	Q = 0
	Fn23796(m, b+216, l3, Q, l2, l4)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = Fn26618(m, b+216, P)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != 0 {
		goto o
	}
	ah = Q
p:
	aW = Fn26607(m, b+216)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	y = ah
	goto f
n:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aw != 0 {
		goto q
	}
	H = l0 + 4
r:
	I = au<<1 + H
	J = I + l1<<1
	c = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if c&63488 != 55296 {
		h = c
		goto b
	}
	if c&1024 == 0 {
		goto s
	}
	if l1 <= 0 {
		h = c
		goto b
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(J-2))))
	if N&64512 != 55296 {
		h = c
		goto b
	}
	h = c + N<<10 - 56613888
b:
	O = h
t:
	P = O
	goto g
u:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aq != 0 {
		goto v
	}
	B = l0 + 4
w:
	k = ao<<1 + B
	C = 1
	p = l1 - C
	t = int32(*(*uint16)(unsafe.Add(a, uint32(k+p<<(uint(C)%32)))))
	if l1 < 2 {
		q = t
		l = p
		goto h
	}
	if t&64512 != 56320 {
		q = t
		l = p
		goto h
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(k+l1<<1-4))))
	if ar&64512 == 55296 {
		goto x
	}
	u = p
y:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(k+u<<1))))
	q = as
	l = u
h:
	e = q & 65535
	if q&63488 != 55296 {
		g = e
		goto c
	}
	if e&1024 == 0 {
		goto z
	}
	if l <= 0 {
		g = e
		goto c
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(k+l<<1-2))))
	if F&64512 != 55296 {
		g = e
		goto c
	}
	g = e + F<<10 - 56613888
c:
	G = g
A:
	P = G
	goto g
m:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(A-1))))
	if am == 39 {
		goto u
	}
	y = 0
	goto f
v:
	B = ap
	goto w
x:
	u = l1 - 2
	goto y
z:
	D = l + 1
	at = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if D == at {
		g = e
		goto c
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(k+D<<1))))
	if E&64512 != 56320 {
		g = e
		goto c
	}
	G = e<<10 + E - 56613888
	goto A
q:
	H = av
	goto r
s:
	K = l1 + 1
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if K == ax {
		h = c
		goto b
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(I+K<<1))))
	if L&64512 != 56320 {
		h = c
		goto b
	}
	O = c<<10 + L - 56613888
	goto t
a:
	return 0
o:
	if l2 == 0 {
		goto B
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aH != 0 {
		goto C
	}
	Y = l0 + 4
D:
	n = aF<<1 + Y
	Z = 1
	r = l1 - Z
	v = int32(*(*uint16)(unsafe.Add(a, uint32(n+r<<(uint(Z)%32)))))
	if l1 < 2 {
		s = v
		o = r
		goto i
	}
	if v&64512 != 56320 {
		s = v
		o = r
		goto i
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(n+l1<<1-4))))
	if aI&64512 == 55296 {
		goto E
	}
	w = r
F:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(n+w<<1))))
	s = aJ
	o = w
i:
	f = s & 65535
	if s&63488 != 55296 {
		j = f
		goto d
	}
	if f&1024 == 0 {
		goto G
	}
	if o <= 0 {
		j = f
		goto d
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(n+o<<1-2))))
	if ac&64512 != 55296 {
		j = f
		goto d
	}
	j = f + ac<<10 - 56613888
d:
	ad = j
H:
	ae = ad
I:
	Fn23796(m, b - -64, l3, 1, l2, l4)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = Fn26618(m, b - -64, ae)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		goto J
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aO {
		goto K
	}
	if l2 == 1 {
		goto L
	}
	x = l3 + 2360
j:
	af = Fn26707(m, b, x)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = Fn23281(m, l0, l1, af, 0, l4)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = Fn26714(m, af)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ag = aQ
M:
	aU = Fn26607(m, b - -64)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ah = ag
	goto p
B:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aD != 0 {
		goto N
	}
	R = l0 + 4
O:
	S = aB<<1 + R
	T = S + l1<<1
	d = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if d&63488 != 55296 {
		i = d
		goto e
	}
	if d&1024 == 0 {
		goto P
	}
	if l1 <= 0 {
		i = d
		goto e
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(T-2))))
	if W&64512 != 55296 {
		i = d
		goto e
	}
	i = d + W<<10 - 56613888
e:
	X = i
Q:
	ae = X
	goto I
N:
	R = aC
	goto O
P:
	U = l1 + 1
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if U == aE {
		i = d
		goto e
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(S+U<<1))))
	if V&64512 != 56320 {
		i = d
		goto e
	}
	X = d<<10 + V - 56613888
	goto Q
C:
	Y = aG
	goto D
E:
	w = l1 - 2
	goto F
G:
	aa = o + 1
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if aa == aK {
		j = f
		goto d
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(n+aa<<1))))
	if ab&64512 != 56320 {
		j = f
		goto d
	}
	ad = f<<10 + ab - 56613888
	goto H
J:
	ag = 0
	goto M
K:
	x = l3 + 1860
	goto j
L:
	x = l3 + 2168
	goto j
}
func Fn24491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	f = Fn23599(m, e+96, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn23636(m, f, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto h
	}
	Fn23616(m, f, 0, 4, l4)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn23636(m, f, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto i
	}
	c = Fn23983(m, l0+128, 1, l4)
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
	al = Fn23597(m, f)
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
	an = Fn23620(m, l1)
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
	k = Fn23241(m, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	p = Fn25472(m, 64)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if p == 0 {
		goto p
	}
	Z = Fn23599(m, p, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn23262(m, k, Z)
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
	ag = Fn23248(m, k)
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
func Fn24498(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = Fn26957(m, h+i<<1, u, 23935220, 2)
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
	Fn24493(m, l0, l1, b, l3, l5)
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
	T = Fn28009(m, F, E, l<<1)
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
func Fn24499(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = Fn26957(m, h+i<<1, u, 23935220, 2)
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
	Fn24496(m, l0, l1, b, l3, l5)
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
	T = Fn28009(m, F, E, l<<1)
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
func Fn24548(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, G, H, I, J, j, K, k, L, l, d, N, e, n, o, O int32
	var p, P, Q, q, R, r, S, s, T, t, f, U, g, u, v, V int32
	var w, W, X, x, Y, y, z, A, B, Z, aa, C, D, h, ab, ac int32
	var E, F, i, ad, b int32
	c = 0
	G = Fn23054(m, l0, l1)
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
	R = Fn28009(m, q, p, d<<1)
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
	Y = Fn28009(m, x, w, f<<1)
	a = m.M
	if base.B2i32(Y == 0) == 0 {
		b = c
		goto a
	}
x:
	y = 232
	z = l0 + y
	A = l1 + y
	B = 9357320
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
	ad = Fn28015(m, h, i)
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
	D = 9357320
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
	F = 9357320
H:
	i = F
	goto c
G:
	F = E
	goto H
}
func Fn24711(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, t, b, d, u, h, v, l, n, i, w, j, e, x, o, p int32
	var y, q, z, k, f, r, A, s, B, C, g int32
	_ = y
	c = 0
	t = m.G0
	b = t - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	d = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if d&17 != 0 {
		h = c
		goto b
	}
	if d&2 != 0 {
		h = l0 + 6
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = u
b:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d < 0 {
		goto d
	}
	l = d >> 5
e:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	i = base.I32_extend16_s(n)
	if n&17 != 0 {
		j = c
		goto c
	}
	if i&2 != 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	j = w
c:
	e = 0
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i < e {
		goto g
	}
	o = i >> 5
h:
	p = 0
	y = Fn26940(m, h+l1<<1, l-l1, j, o, p, b+8, b+4, b+12)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	k = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if k < p {
		goto i
	}
	f = k >> 5
j:
	if q != f {
		goto k
	}
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = C
a:
	m.G0 = b + 16
	return g
d:
	l = v
	goto e
f:
	j = l2 + 6
	goto c
g:
	o = x
	goto h
i:
	f = z
	goto j
k:
	if f == 0 {
		g = e
		goto a
	}
	r = f - 1
	if q != r {
		g = e
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if k&2 != 0 {
		goto m
	}
	s = A
n:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1+s))))
	if B != 46 {
		g = e
		goto a
	}
	goto l
m:
	s = l2 + 6
	goto n
}
func Fn24789(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = Fn26872(m, n, 9182195, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	p = Fn26859(m, o, 8547178, o, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn26849(m, p, x, c+76, l1)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309316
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
	O = Fn26721(m, l0+4, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn26714(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = S
d:
	Fn26834(m, p)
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
	L = Fn26959(m, g)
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
func Fn24812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var u, b, v, w, h, d, x, y, z, A, e, i, B, f, C, D int32
	var E, g, F, G, H, j, k, I, J, K, L, c, N, O, l, P int32
	var n, o, Q, R, S, p, T, q, r, U, V int32
	var W, X, s, Y int64
	var Z, t float64
	_, _, _ = x, Q, U
	u = m.G0
	b = u - 336
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < v {
		goto b
	}
	w = m.G0
	h = 16
	d = w - h
	m.G0 = d
	x = Fn27771(m, d)
	a = m.M
	W = *(*int64)(unsafe.Add(a, uint32(d)))
	X = *(*int64)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + h
	s = 1000
	Y = base.I64_div_s(X, s)
	y = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if y != 6 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if A == 6 {
		goto d
	}
	e = 0
e:
	if e == 0 {
		goto b
	}
	i = Fn12170(m, e, 24309524, 23940660, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if i == 0 {
		goto f
	}
	t = base.F64_convert_i64_s(W*s + Y)
	g = i
g:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+24))
	m.T0[G].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, g, t, 0, b+332, b+328, l4)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	j = b - -64
	k = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309316
	if j == k {
		goto h
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(J)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+328))
	L = *(*int32)(unsafe.Add(a, uint32(b)+332))
	c = Fn24808(m, l0, K+L, 0, b, l4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < O {
		goto c
	}
	l = 0
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if n < l {
		goto j
	}
	o = n >> 5
k:
	Q = Fn26753(m, l2, c, l, o)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if S != 17 {
		goto c
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = p
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if q < p {
		goto l
	}
	r = q >> 5
m:
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = r
c:
	U = Fn26714(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	m.G0 = b + 336
	return l2
d:
	e = z
	goto e
a:
	return 0
f:
	f = Fn12170(m, e, 24309524, 23885004, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+136))
	Z = Fn22885(m, f, l4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	t = Z
	g = D
	goto g
h:
	I = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(I)
	goto i
j:
	o = P
	goto k
l:
	r = T
	goto m
}
func Fn25014(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	g = Fn12170(m, l0, 23893276, 23939880, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if g != 0 {
		goto k
	}
	h = Fn12170(m, l0, 23893276, 23935928, 0)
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
	N = Fn26714(m, b+16)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24309316
	Fn26748(m, b+16, l1, l2)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24309316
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
	Fn26969(m, d, j, c)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	f = J
b:
	K = Fn26973(m, f, l2, c, l3)
	a = m.M
	o = K
	goto p
t:
	j = b + 22
	goto u
}
func Fn25179(m *base.Module, l0 int32, l1 int32) int32 {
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
	ae = Fn26959(m, s+L)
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
func Fn25250(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, b, r, c, s, t, u, f, v, w, x, y, g, z, A, d int32
	var B, h, C, i, j, D, E, F, G, k, H, I, l, J, K, L int32
	var e, N, n, O, o, p, P, Q, R, S, T, U int32
	_, _, _, _, _, _ = x, D, F, P, R, T
	q = m.G0
	b = q - 80
	m.G0 = b
	r = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 24309316
	c = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if c&1 != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c < 0 {
		goto d
	}
	f = c >> 5
e:
	if f == 0 {
		goto b
	}
	v = c & 30
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(v)
b:
	w = 38
	*(*uint16)(unsafe.Add(a, uint32(b)+78)) = uint16(w)
	x = Fn26695(m, l1, b+78, 0, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+52))
	d = m.T0[A].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = 0
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if i < h {
		goto f
	}
	j = i >> 5
g:
	D = Fn26753(m, l1, d, h, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn26695(m, l1, 23946232, 0, 2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23946232
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+20))
	l = m.T0[I].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	e = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, l, b+12, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	n = 0
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	o = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if o < n {
		goto h
	}
	p = o >> 5
i:
	P = Fn26753(m, l1, e, n, p)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn26695(m, l1, 23946238, 0, 2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 23946238
	T = Fn26714(m, b+12)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.G0 = b + 80
	return l1
c:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if s&1 != 0 {
		goto j
	}
k:
	goto b
j:
	t = 2
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(t)
	goto k
d:
	f = u
	goto e
a:
	return 0
f:
	j = C
	goto g
h:
	p = O
	goto i
}
func Fn25897(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn25897(m, c, l1, e+1)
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
	h = Fn25895(m, q, l1, e+1)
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
	w = Fn25893(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn24939(m, w)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		goto b
	}
a:
	return
l:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b
	t = Fn25893(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn24939(m, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
k:
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	i = Fn25895(m, C, l1, e+1)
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
	I = Fn25893(m, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn24939(m, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
m:
	F = Fn25893(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn24939(m, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn26122(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[161]))))
	o = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(l0)>>4)&126+n<<1)+uint32(_consts[160]))))
	c = l0&31 + o<<2
b:
	f = int32(*(*uint16)(unsafe.Add(b, uint32(c<<1)+uint32(_consts[160]))))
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
	k = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[160]))))
	c = l0&31 + k<<2
	goto b
e:
	if uint32(l0) < 56320 {
		goto j
	}
	e = 0
k:
	l = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(l0)>>4)&268435454+e)+uint32(_consts[160]))))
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
func Fn26132(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, f, y, z, T, aG, A, B, U, C, b, V, aH, r, aI int32
	var aJ, aK, D, E, F, W, i, o, X, Y, Z, c, aL, aa, s, ab int32
	var aM, aN, aO, G, H, ac, ad, ae, af, aP, ag, j, ah, aQ, ai, aj int32
	var ak, t, u, k, aR, I, J, al, K, d, am, aS, v, aT, aU, aV int32
	var L, N, O, an, l, p, ao, ap, aq, e, aW, ar, w, as, aX, aY int32
	var aZ, P, Q, at, au, av, aw, a0, ax, n, ay, a1, az, aA, aB, x int32
	var R, S, a2, aC, aD, aE, aF, q int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		goto o
	}
	h = g + 2
	f = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 <= y {
		goto p
	}
	if uint32(f) < 48 {
		goto q
	}
	if uint32(f) < 64 {
		goto r
	}
	if base.I32_extend16_s(f) < 0 {
		goto b
	}
	u = f & 63
	if uint32(f) < 16448 {
		k = h
		goto g
	}
	if 32704 <= uint32(f) {
		goto s
	}
	k = g + 4
g:
	if 47 < uint32(u) {
		R = k
		S = u
		goto h
	}
	if u != 0 {
		goto t
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	I = aR
	J = k + 2
u:
	al = I + 1
	if 5 <= I {
		goto v
	}
	ao = al
	ap = J
w:
	aq = ao + 1
	e = ap
x:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if aW == l1 {
		goto y
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	ax = a0 & 32767
	if uint32(ax) < 16384 {
		n = e + 4
		goto i
	}
	if ax != 32767 {
		n = e + 6
		goto i
	}
	n = e + 8
i:
	ay = aq - 1
	if 2 < ay {
		aq = ay
		e = n
		goto x
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if a1 == l1 {
		goto z
	}
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aA
	aB = aA
A:
	x = aB
c:
	return x
o:
	return 0
a:
	return q
b:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aF
	q = aF
	goto a
p:
	if l1 != f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y - z
	if y != 0 {
		q = z
		goto a
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if uint32(T) < 64 {
		q = z
		goto a
	}
	return int32(uint32(T)>>15) ^ 3
q:
	if f != 0 {
		goto B
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	A = aG
	B = g + 4
C:
	U = A + 1
	if 5 <= A {
		goto D
	}
	X = U
	Y = B
E:
	Z = X + 1
	c = Y
F:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if aL == l1 {
		goto G
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	ag = aP & 32767
	if uint32(ag) < 16384 {
		j = c + 4
		goto j
	}
	if ag != 32767 {
		j = c + 6
		goto j
	}
	j = c + 8
j:
	ah = Z - 1
	if 2 < ah {
		Z = ah
		c = j
		goto F
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if aQ == l1 {
		goto H
	}
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aj
	ak = aj
I:
	t = ak
d:
	return t
B:
	A = f
	B = h
	goto C
D:
	C = U
	b = B
J:
	V = int32(uint32(C) >> 1)
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if l1 < aH {
		goto K
	}
	F = C - V
	W = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if uint32(W) < 64512 {
		goto L
	}
	if W == 65535 {
		goto M
	}
	i = F
	o = b + 6
e:
	if 5 < i {
		C = i
		b = o
		goto J
	}
	X = i
	Y = o
	goto E
K:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if uint32(r) < 64512 {
		D = r
		E = b + 4
		goto k
	}
	if r == 65535 {
		goto N
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	D = aK | r<<16 + 67108864
	E = b + 6
k:
	i = V
	o = E + D<<1
	goto e
N:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	D = aI | aJ<<16
	E = b + 8
	goto k
L:
	i = F
	o = b + 4
	goto e
M:
	i = F
	o = b + 8
	goto e
G:
	aa = c + 2
	s = int32(*(*int16)(unsafe.Add(a, uint32(aa))))
	if s < 0 {
		goto O
	}
	ab = s & 65535
	if uint32(s) < 16384 {
		G = ab
		H = c + 4
		goto l
	}
	if s != 32767 {
		goto P
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	G = aN | aO<<16
	H = c + 8
l:
	ac = 1
	ad = H + G<<(uint(ac)%32)
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	if 64 <= uint32(ae) {
		goto Q
	}
	af = ac
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ad
	t = af
	goto d
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aa
	t = 2
	goto d
P:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	G = aM | ab<<16 - 1073741824
	H = c + 6
	goto l
Q:
	af = int32(uint32(ae)>>15) ^ 3
	goto R
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j + 2
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(j)+2)))
	if uint32(ai) < 64 {
		ak = 1
		goto I
	}
	t = int32(uint32(ai)>>15) ^ 3
	goto d
h:
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	if l1 != a2 {
		goto b
	}
	aC = R + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = S - 49
	aD = 1
	if S != 48 {
		q = aD
		goto a
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(aC))))
	if uint32(aE) < 64 {
		q = aD
		goto a
	}
	return int32(uint32(aE)>>15) ^ 3
r:
	R = h
	S = f
	goto h
s:
	k = g + 6
	goto g
t:
	I = u
	J = k
	goto u
v:
	K = al
	d = J
S:
	am = int32(uint32(K) >> 1)
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if l1 < aS {
		goto T
	}
	O = K - am
	an = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if uint32(an) < 64512 {
		goto U
	}
	if an == 65535 {
		goto V
	}
	l = O
	p = d + 6
f:
	if 5 < l {
		K = l
		d = p
		goto S
	}
	ao = l
	ap = p
	goto w
T:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if uint32(v) < 64512 {
		L = v
		N = d + 4
		goto m
	}
	if v == 65535 {
		goto W
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	L = aV | v<<16 + 67108864
	N = d + 6
m:
	l = am
	p = N + L<<1
	goto f
W:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	L = aT | aU<<16
	N = d + 8
	goto m
U:
	l = O
	p = d + 4
	goto f
V:
	l = O
	p = d + 8
	goto f
y:
	ar = e + 2
	w = int32(*(*int16)(unsafe.Add(a, uint32(ar))))
	if w < 0 {
		goto X
	}
	as = w & 65535
	if uint32(w) < 16384 {
		P = as
		Q = e + 4
		goto n
	}
	if w != 32767 {
		goto Y
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	P = aY | aZ<<16
	Q = e + 8
n:
	at = 1
	au = Q + P<<(uint(at)%32)
	av = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	if 64 <= uint32(av) {
		goto Z
	}
	aw = at
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = au
	x = aw
	goto c
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ar
	x = 2
	goto c
Y:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	P = aX | as<<16 - 1073741824
	Q = e + 6
	goto n
Z:
	aw = int32(uint32(av)>>15) ^ 3
	goto aa
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n + 2
	az = int32(*(*uint16)(unsafe.Add(a, uint32(n)+2)))
	if uint32(az) < 64 {
		aB = 1
		goto A
	}
	x = int32(uint32(az)>>15) ^ 3
	goto c
}
func Fn26145(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, n, o, d, y, p, e, z, q, A, c, f, g, B, h, r int32
	var s, t, b, i, j, u, C, v, D, w, x, k int32
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	n = l & 2
	o = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	d = *(*int32)(unsafe.Add(a, uint32(o+l1<<3)))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = base.I32_extend16_s(l)
	if p < 0 {
		goto b
	}
	e = p >> 5
c:
	if uint32(d) < uint32(e) {
		goto d
	}
	c = 65535
e:
	f = l3 + 1
	if f < c {
		goto f
	}
	g = f
g:
	if c <= f {
		k = g
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n != 0 {
		goto h
	}
	h = B
i:
	r = 1
	s = 4
	t = *(*int32)(unsafe.Add(a, uint32(o+l2<<3)))
	b = l3 + 2
	i = (t+l3)<<(uint(r)%32) + h + s
	j = h + (l3+d)<<(uint(r)%32) + s
j:
	u = 65535
	if uint32(b+d) < uint32(e) {
		goto k
	}
	v = u
l:
	if uint32(b+t) < uint32(e) {
		goto m
	}
	w = u
n:
	if v&65535 == w&65535 {
		goto o
	}
	k = b - 1
a:
	return k
b:
	e = y
	goto c
d:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n != 0 {
		goto p
	}
	q = z
q:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1+q))))
	c = A
	goto e
p:
	q = l0 + 14
	goto q
f:
	g = c
	goto g
h:
	h = l0 + 14
	goto i
k:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	v = C
	goto l
m:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	w = D
	goto n
o:
	x = 2
	if c <= b {
		k = g
		goto a
	}
	b = b + 1
	i = i + x
	j = j + x
	goto j
}
func Fn26152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var v, d, b, O, P, i, Q, j, w, R, x, S, f, k, l, T int32
	var e, U, y, n, g, z, A, o, B, C, D, p, E, q, r, V int32
	var W, F, X, s, h, Y, G, c, H, I, Z, J, t, K, aa, L int32
	var N, u, ab, ac int32
	_, _ = V, ab
	v = m.G0
	d = v + -64
	m.G0 = d
	b = Fn25472(m, 32)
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
	V = Fn26703(m, d, 0, e+12, q)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 24279512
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
	ab = Fn26714(m, d)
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
func Fn26221(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = Fn26417(m, q, 24282968, r, 17906, 0, l1)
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
	u = Fn26403(m, j)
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
	l = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[162])))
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
	b = Fn25472(m, 228)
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
	Fn26423(m, g)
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
	Fn25474(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = 0
	goto h
}
func Fn26371(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, c, b, q, r, s, g, h, e, d, i, t, u int32
	var j, f, k, l, n, o int64
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if p == 0 {
		goto c
	}
d:
	return
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	b = Fn25472(m, 84)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	if b != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
g:
	t = 255
	*(*uint8)(unsafe.Add(a, uint32(l0)+61)) = uint8(t)
	u = 65533
	*(*uint16)(unsafe.Add(a, uint32(l0)+108)) = uint16(u)
	goto d
e:
	return
f:
	if c == 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if r != 106 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if s != 97 {
		goto a
	}
	j = 433760635709555203
	g = 1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if h == 0 {
		e = g
		f = j
		goto b
	}
	if h == 95 {
		e = g
		f = j
		goto b
	}
a:
	e = 0
	f = 73751958669950983
b:
	*(*uint8)(unsafe.Add(a, uint32(b)+74)) = uint8(e)
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+65)) = d
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(d)
	*(*uint16)(unsafe.Add(a, uint32(b)+72)) = uint16(i)
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+75)) = uint8(d)
	k = *(*int64)(unsafe.Add(a, _consts[163]))
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	l = *(*int64)(unsafe.Add(a, _consts[164]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	n = *(*int64)(unsafe.Add(a, _consts[165]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, _consts[166]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d
	goto g
}
func Fn26415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var g, o, b, c, p, j, q, k, l, r, s, t, d, u, v, w int32
	var x, e, y, z, A, B, h, C, i, n, D, f, E, F, G, H int32
	var I, J, K, L, N int32
	var O int64
	g = 0
	o = m.G0
	b = o - 224
	m.G0 = b
	c = Fn26408(m, b, l1, l0, l3, l2, g, l9)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	j = Fn26409(m, c, l9)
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
	r = Fn26542(m, b+196, k, l9)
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
	n = Fn26409(m, c, l9)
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
	e = Fn26422(m, l9)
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
	Fn26423(m, b+196)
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
	Fn25474(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto j
k:
	I = *(*int32)(unsafe.Add(a, uint32(c)+80))
	Fn25474(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto l
m:
	L = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Fn25474(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn26531(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = Fn28022(m, l0)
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
	z = Fn28022(m, a)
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
	C = Fn28022(m, d)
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
func Fn26532(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = Fn28022(m, l0)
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
	z = Fn28022(m, a)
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
	C = Fn28022(m, d)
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
func Fn26533(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = Fn28022(m, l0)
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
	z = Fn28022(m, a)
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
	C = Fn28022(m, d)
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
func Fn27093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	n = Fn25473(m, t, e<<2)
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
func Fn27101(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) {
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
	n = Fn25473(m, t, f<<3)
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
func Fn27239(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, h, b, H, j, I, J, K, o, L, p, N, O, k, c, f int32
	var q, r, s, P, t, u, Q, v, e, R, w, l, S, x, i, T int32
	var U, y, g, d, z, A, B, C, n, D, V, W, X, Y, E, Z int32
	var F int32
	G = m.G0
	h = G - 16
	m.G0 = h
	b = Fn27140(m, l0, l1)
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
	N = Fn27219(m, p, 2, l0)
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
	Fn27143(m, b)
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
	i = Fn28044(m, 2048)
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
	V = Fn27219(m, h+12, 2, l0)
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
	e = Fn28044(m, v)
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
func Fn27332(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn27450(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, e, n, w, o, x, y, p, z, f, A, B, q, c, g, h int32
	var r, C, s, D, E, F, i, G, H, t, d, j, k, u, I, J int32
	var K, L, l, N, O, v int32
	b = l1
	e = 0
	for {
		n = l0 + e
		w = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
		o = b + 1
		x = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
		y = w | x<<8&3840
		*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(y)
		p = 2
		z = int32(*(*uint8)(unsafe.Add(a, uint32(b+p))))
		f = 4
		A = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
		B = z<<(uint(f)%32) | int32(uint32(A)>>(uint(f)%32))
		*(*uint16)(unsafe.Add(a, uint32(n+p))) = uint16(B)
		q = e + f
		if q != 512 {
			b = b + 3
			e = q
			continue
		}
		break
		break
	}
	c = l0 + 514
	g = 0
	for {
		h = l1 + g
		r = h + 385
		C = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
		s = 384
		D = int32(*(*uint8)(unsafe.Add(a, uint32(h+s))))
		E = C<<8&3840 | D
		*(*uint16)(unsafe.Add(a, uint32(c-2))) = uint16(E)
		F = int32(*(*uint8)(unsafe.Add(a, uint32(h+386))))
		i = 4
		G = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
		H = F<<(uint(i)%32) | int32(uint32(G)>>(uint(i)%32))
		*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(H)
		t = g + 3
		if t != s {
			c = c + i
			g = t
			continue
		}
		break
		break
	}
	d = l0 + 1026
	j = 0
	for {
		k = l1 + j
		u = k + 769
		I = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
		J = int32(*(*uint8)(unsafe.Add(a, uint32(k+768))))
		K = I<<8&3840 | J
		*(*uint16)(unsafe.Add(a, uint32(d-2))) = uint16(K)
		L = int32(*(*uint8)(unsafe.Add(a, uint32(k+770))))
		l = 4
		N = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
		O = L<<(uint(l)%32) | int32(uint32(N)>>(uint(l)%32))
		*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(O)
		v = j + 3
		if v != 384 {
			d = d + l
			j = v
			continue
		}
		break
		break
	}
	return
}
func Fn27641(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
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
	Fn27619(m, l0+8, i, 0)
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
	b = Fn28044(m, 104)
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
	Fn27603(m, c)
	a = m.M
	Fn28045(m, c)
	a = m.M
	goto v
}
func Fn27933(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32((l0-l*k)&d<<(uint(e)%32))+uint32(_consts[167])))
	n = 8
	o = int32(uint32(l0) >> (uint(n) % 32))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[168]))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A*86+l)+uint32(_consts[168]))))
	C = base.I32_rem_u_s(int32(uint32(z*B)>>11), int32(6))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[169]))))
	p = *(*int32)(unsafe.Add(a, uint32(C<<(uint(e)%32)+D<<(uint(e)%32))+uint32(_consts[170])))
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
	c = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[171]))))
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
	E = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[172]))))
	v = *(*int32)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[170])))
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
