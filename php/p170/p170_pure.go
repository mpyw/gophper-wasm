//go:build !arm64 && !amd64

package p170

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p169"
	"unsafe"
)

func Fn164(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, f, k, l, n, e, o, d, c, p, g, q, h, r, s int32
	var t, u, v, w, i, x, y, z, A, B, C, D int32
	j = m.G0
	b = j - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if f == 0 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if k != 0 {
		goto c
	}
	l = Fn9858(m, l1, b+12, b+8, b+4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if o != 42 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn9651(m, y, l0, z, A, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn9651(m, C, l0, l1+16, f, l2)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		goto b
	}
a:
	return
e:
	d = Fn28022(m, e)
	a = m.M
	c = Fn9490(m, d&-8+24)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	g = c + 16
	if d != 0 {
		goto f
	}
g:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(d+g))) = uint8(q)
	h = Fn10044(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if h != 0 {
		goto h
	}
d:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if v&64 != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	i = w - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto b
	}
	Fn9443(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
f:
	base.MemoryCopy(m, g, e, d)
	goto g
h:
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn9651(m, h, l0, s, t, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn169(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, o, p, q, r, c, e, s, f, t, u, v, g int32
	var w, x, y, z, A, B, C, D, d, h, E, i, F, G, H, j int32
	var I, J int32
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn9577(m, l0, 8456080, 13, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = Fn11264(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if 0 < r {
		goto c
	}
d:
	Fn9584(m, l0, 8536645, 8, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn9577(m, l0, 8455917, 11, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = Fn11264(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < D {
		goto e
	}
b:
	Fn9584(m, l0, 8515749, 6, b)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		m.G0 = b + 16
		return
	}
a:
	return
c:
	c = 12
	e = 0
f:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = s + c
	t = *(*int32)(unsafe.Add(a, uint32(f-8)))
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn9589(m, b, t, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = e + 1
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g < w {
		c = c + 16
		e = g
		goto f
	}
	goto d
e:
	d = 12
	h = 0
g:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = E + d
	F = *(*int32)(unsafe.Add(a, uint32(i-8)))
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn9589(m, b, F, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	j = h + 1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j < I {
		d = d + 16
		h = j
		goto g
	}
	goto b
	goto b
}
func Fn479(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, j, k, l, n, o, d, p, q, r, s, c int32
	var t, u, v, w, x, y, z, A, B, C, e int32
	f = m.G0
	b = f - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	i = Fn9565(m, g, 9067657, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if k < 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	d = *(*int32)(unsafe.Add(a, uint32(o-8)))
	p = Fn15676(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 28 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = Fn15661(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	u = Fn15654(m, c, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u <= 0 {
		goto c
	}
	w = Fn15685(m, c, r, s)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if 0 < w {
		goto f
	}
c:
	Fn446(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15665(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = 0
g:
	if e != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 32
	return
a:
	return
d:
	Fn9538(m, 1, 8750906, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = Fn533(m, d, c, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15665(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = A
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	goto b
}
func Fn480(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, n, o, e, p, q, r, s, t, f, c, u, v int32
	var g, h, d, w, x, y, i, z, A, B int32
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	l = Fn9565(m, k, 8702498, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == 3 {
		goto c
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if r < 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	f = 0
	c = Fn531(m, t, f, 9357320, f, 2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g = 1
	h = 0
	d = Fn531(m, v, g, h, h, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i = Fn533(m, c, d, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn15665(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15665(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if i != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 32
	return
a:
	return
c:
	e = 0
	Fn8929(m, e, 8192, 8409278, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if q != 0 {
		goto b
	}
	goto d
e:
	Fn9538(m, 3, 9212670, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	Fn15665(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	goto b
}
func Fn787(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, k, e, l, n, d, o, p, c, q, r, h, i, s, t, f int32
	var g, u, v, j, w int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = k - -8192
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if l&64 != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n != 1 {
		goto b
	}
	d = Fn9507(m, b, 1, e, 24)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p & -513
	f = d
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = 8192
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = l1 + f + 16
	return 1
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if u&64 != 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	j = v - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	if j != 0 {
		goto e
	}
	Fn9443(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
e:
	return 0
b:
	c = Fn9502(m, e&-8+24)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = r + 1
	if h != 0 {
		goto f
	}
g:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if s&64 != 0 {
		f = c
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = t - 1
	f = c
	goto d
a:
	return 0
f:
	i = 16
	base.MemoryCopy(m, c+i, b+i, h)
	goto g
}
func Fn807(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, f, j, s, t, g, k, u, v, w, x, e, l, n, h, o int32
	var c, y, z, A, B, i, C, D, E, F, p, G, H, q, I, J int32
	var K, L, N, d, O, P, Q, R, S, T, b int32
	_, _, _, _, _ = u, G, I, K, S
	r = m.G0
	f = r - 16
	m.G0 = f
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = Fn766(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		goto i
	}
	w = Fn769(m, j, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w != 0 {
		b = -1
		goto a
	}
	e = 0
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l&9 != 1 {
		goto j
	}
	n = e
k:
	if n != 0 {
		b = e
		goto a
	}
	h = f + 12
	o = -1
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	if c == 0 {
		i = o
		goto e
	}
	switch int32(1) {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto p
	default:
		i = o
	}
e:
	if i != 0 {
		b = e
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f)+13)))
	if C&16 != 0 {
		b = e
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if D != 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, _consts[4]))
	if E == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	switch F - 15 {
	case 0:
		goto q
	default:
	case 16:
		goto r
	}
f:
	S = Fn13345(m, j)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	b = -1
a:
	m.G0 = f + 16
	return b
b:
	return 0
i:
	g = -1
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k == 11 {
		b = g
		goto a
	}
	if k&1 == 0 {
		b = g
		goto a
	}
	u = Fn9100(m, 8763918, 21, 1, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	b = g
	goto a
j:
	n = l & 2
	goto k
c:
	i = 0
	goto e
p:
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B | 8192
	goto c
o:
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A & -81
	goto c
n:
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	goto c
m:
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(h))) = c + 32
	goto c
g:
	K = Fn9100(m, 8763918, 21, 1, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	N = 0
	d = *(*int32)(unsafe.Add(a, _consts[2]))
	if d == N {
		goto h
	}
	switch int32(3) {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto w
	default:
	}
h:
	b = e
	goto a
q:
	q = 1
	I = Fn9100(m, 8791766, 25, q, q)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto g
r:
	p = 1
	G = Fn9100(m, 8628586, 22, p, p)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	goto g
d:
	goto h
w:
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = R | 8192
	goto d
v:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Q & -81
	goto d
u:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, 0)) = P
	goto d
t:
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, 0)) = O
	goto d
s:
	*(*int32)(unsafe.Add(a, 0)) = d + 32
	goto d
}
func Fn856(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, r, b, f, s, g, t, d, u, v, h, i, w, j, k, l int32
	var n, x, e, o, y, p, z, A, B, C, q, D, E, F, G, H int32
	c = 0
	r = m.G0
	b = r - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c
	f = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != f {
		goto d
	}
	d = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u == 6 {
		goto e
	}
	h = 1
	i = Fn9547(m, d, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if i != 0 {
		e = i
		goto b
	}
	j = d
	k = h
	l = 9
	n = 4
f:
	Fn9530(m, l, k, 0, n, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
g:
	m.G0 = b + 272
	return
b:
	*(*int32)(unsafe.Add(a, _consts[6])) = b
	o = e + 16
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	p = 0
	z = Fn910(m, b+268, o, o+y, p, p, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+268))
	q = Fn891(m, C, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = q
	E = Fn901(m, q, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
c:
	Fn895(m, b+268)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn895(m, b+264)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[6])) = 0
	goto g
d:
	g = 1
	Fn9529(m, g, g)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		j = c
		k = c
		l = f
		n = 0
		goto f
	}
a:
	return
e:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	e = v
	goto b
h:
	Fn9538(m, 1, 8923640, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1052(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, Q, d, z, R, A, S, e, b, T, k, f, U, B, V, l int32
	var n, C, D, E, g, F, h, G, W, i, j, H, I, o, p, J int32
	var X, K, Y, Z, aa, ab, ac, L, q, N, r, O, s, ad, ae, t int32
	var P, af, u, v, w, x, y, ag int32
	_ = ab
	c = 0
	Q = m.G0
	d = Q - 16
	m.G0 = d
	z = 1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if R != z {
		goto e
	}
	e = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[7]))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if T == 8 {
		goto f
	}
	t = b
g:
	P = 1
	if t == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u = 3
	v = P
	w = e
	x = af + 16
	y = 0
c:
	Fn9530(m, u, v, x, y, w)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
i:
	m.G0 = d + 16
	return
e:
	A = 1
	Fn9529(m, A, A)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		u = z
		v = c
		w = c
		x = c
		y = 0
		goto c
	}
a:
	return
f:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if b == 0 {
		i = k
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if f == b {
		i = k
		goto d
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if U&1 != 0 {
		goto j
	}
	E = f
k:
	g = *(*int32)(unsafe.Add(a, uint32(E)+8))
	F = base.B2i32(g == b)
	if g == b {
		h = F
		goto b
	}
	if g != 0 {
		E = g
		goto k
	}
	h = F
b:
	G = h
l:
	if G == 0 {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	i = W
d:
	j = i - 52
	H = d + 12
	if H != 0 {
		goto n
	}
	I = j + 24
o:
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(I))) = o
	if o != 0 {
		goto p
	}
	p = 0
q:
	if p != 0 {
		goto r
	}
s:
	Fn11524(m, j)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto i
m:
	ae = *(*int32)(unsafe.Add(a, _consts[7]))
	t = ae
	goto g
j:
	B = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if B == 0 {
		goto t
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)+288))
	l = V
	n = B - 1
u:
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	D = base.B2i32(C == b)
	if C == b {
		h = D
		goto b
	}
	if n != 0 {
		l = l + 4
		n = n - 1
		goto u
	}
	h = D
	goto b
t:
	G = 0
	goto l
n:
	I = H
	goto o
p:
	p = o + 8
	goto q
r:
	J = p
v:
	X = *(*int32)(unsafe.Add(a, uint32(J)))
	K = X - 504
	Fn986(m, K, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i-56)))
	aa = *(*int32)(unsafe.Add(a, uint32(K)))
	ab = Fn21710(m, Z, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	L = d + 12
	if L != 0 {
		goto w
	}
	q = j + 24
x:
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	if N == 0 {
		goto y
	}
	r = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto z
	}
	O = 0
A:
	s = O
B:
	if s != 0 {
		J = s
		goto v
	}
	goto s
w:
	q = L
	goto x
y:
	s = 0
	goto B
z:
	O = r + 8
	goto A
h:
	u = 9
	v = P
	w = e
	x = c
	y = 18
	goto c
}
func Fn1054(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, g, t, h, u, f, v, i, j, w, x, k, l, n, o int32
	var y, z, p, q, A, e, c, d, B, r, C int32
	s = m.G0
	b = s - 16
	m.G0 = b
	g = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != g {
		goto d
	}
	f = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 4 {
		goto e
	}
	j = 1
	w = Fn9553(m, f, b+12, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto f
	}
	k = j
	l = f
	n = 9
g:
	o = 0
	Fn9530(m, n, k, o, o, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	q = p + 1
	if uint32(q) <= 13 {
		goto h
	}
	e = 8590163
i:
	if e != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = z
	goto c
d:
	h = 1
	Fn9529(m, h, h)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		k = 0
		l = 0
		n = g
		goto g
	}
a:
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	p = i
	goto c
h:
	A = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[8])))
	e = A
	goto i
j:
	c = Fn28022(m, e)
	a = m.M
	d = Fn9490(m, c&-8+24)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	r = d + 16
	if c != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(c+r))) = uint8(C)
	goto b
k:
	base.MemoryCopy(m, r, e, c)
	goto l
}
func Fn1146(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, c, b, o, p, q, f, e, g, r, s, t, u, h, i, v int32
	var w, x, d, y, z, j, A, B, C, D, k, E, F, l, G int32
	n = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+59)) = uint8(n)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c + -4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c + -5
	p = Fn9565(m, o, 8990917, c+-32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = f - 16
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	h = *(*int32)(unsafe.Add(a, uint32(u)))
	i = *(*int32)(unsafe.Add(a, uint32(h-16)))
	if i == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	switch y - 9 {
	case 0, 4:
		goto f
	default:
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	A = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if j == A {
		l = d
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+59)))
	k = Fn1541(m, C+8, d, j, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if k != 0 {
		l = k
		goto c
	}
	Fn1206(m, 11, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	m.G0 = b - -64
	return
a:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+16))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	Fn11878(m, 0, 9036108, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
e:
	v = *(*int32)(unsafe.Add(a, uint32(h)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	Fn11878(m, 0, 9036108, c+-48)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
f:
	Fn1206(m, 9, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
c:
	Fn1511(m, l, l1, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, i, z, aa, A, e, B, f, C, D, ab, E, ac, j, c, F int32
	var G, H, I, J, q, d, r, g, K, s, L, N, k, l, O, P int32
	var ad, Q, R, n, t, u, v, S, ae, T, h, w, af, U, ag, ah int32
	var ai, aj, ak, al, V, x, y, W, am, X, o, Y, p, an, ao, ap int32
	var aq, ar, b int32
	Z = m.G0
	i = Z - 16
	m.G0 = i
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if z != 0 {
		goto i
	}
j:
	A = i + 12
	e = 0
	if l2 == e {
		j = e
		goto c
	}
	if A == 0 {
		j = e
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if B == 58 {
		j = e
		goto c
	}
	f = e
	C = B
k:
	D = C & 255
	if D == 0 {
		goto g
	}
	if D != 58 {
		goto l
	}
	E = l2 + f + 1
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ac == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = f
	c = E
m:
	if c != 0 {
		goto n
	}
	V = 8527647
	if l2 == V {
		goto o
	}
	if l2 == 0 {
		goto p
	}
	x = l2
	y = V
q:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if W != am {
		goto r
	}
	X = 1
	if W != 0 {
		x = x + X
		y = y + X
		goto q
	}
	o = 1
e:
	if o == 0 {
		goto h
	}
	Y = l1 + 48
s:
	p = *(*int32)(unsafe.Add(a, uint32(Y)))
	if p == 0 {
		goto t
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if an != 0 {
		Y = p
		goto s
	}
	b = p
a:
	m.G0 = i + 16
	return b
u:
	aq = Fn1567(m, l1, l2, l3)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	b = aq
	goto a
i:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(z)+24)))
	if aa == 2 {
		goto u
	}
	goto j
h:
	ao = Fn12550(m, l1, l2, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	b = ao
	goto a
c:
	c = j
	goto m
g:
	j = 0
	goto c
l:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f+(l2+1)))))
	f = f + 1
	C = ab
	goto k
n:
	F = 9158602
	G = *(*int32)(unsafe.Add(a, uint32(i)+12))
	H = G + 1
	if H == 0 {
		goto v
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if I == 0 {
		goto w
	}
	J = 1
	q = l2 + J
	d = F
	r = H - J
	g = I
x:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if g != K {
		k = d
		l = g
		goto f
	}
	if K == 0 {
		k = d
		l = g
		goto f
	}
	if r == 0 {
		k = d
		l = g
		goto f
	}
	s = 1
	L = d + s
	N = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if N != 0 {
		q = q + s
		d = L
		r = r - s
		g = N
		goto x
	}
	k = L
	l = 0
f:
	O = k
	P = l
y:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	Q = P - ad
z:
	if Q == 0 {
		goto A
	}
	w = Fn12688(m, l2, G)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	U = Fn12546(m, l1, w)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if w != 0 {
		goto B
	}
C:
	if U == 0 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ak = Fn12550(m, l1, c, aj)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	b = ak
	goto a
v:
	Q = 0
	goto z
w:
	O = F
	P = 0
	goto y
A:
	R = l1 + 48
D:
	n = *(*int32)(unsafe.Add(a, uint32(R)))
	if n == 0 {
		goto E
	}
	t = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if t == c {
		goto F
	}
	if t == 0 {
		goto G
	}
	if c == 0 {
		goto H
	}
	u = t
	v = c
I:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if S != ae {
		goto J
	}
	T = 1
	if S != 0 {
		u = u + T
		v = v + T
		goto I
	}
	h = 1
d:
	if h == 0 {
		R = n
		goto D
	}
	b = n
	goto a
E:
	b = 0
	goto a
F:
	h = 1
	goto d
G:
	h = 0
	goto d
H:
	h = 0
	goto d
J:
	h = 0
	goto d
b:
	return 0
B:
	ah = *(*int32)(unsafe.Add(a, _consts[9]))
	m.T0[ah].(func(*base.Module, int32))(m, w)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	goto C
o:
	o = 1
	goto e
p:
	o = 0
	goto e
r:
	o = 0
	goto e
t:
	b = 0
	goto a
}
func Fn1679(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, p, j, k, e, q, r, c, l, s, t, h, u, v, w int32
	var f, i, x, y, d, z, A, B, C, n, D, g int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if o == 0 {
		goto c
	}
	b = l1
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch p - 1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1127
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(r))) = b
	return b
a:
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = *(*int32)(unsafe.Add(a, uint32(l)+48))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if t == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1127
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if i != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = Fn2968(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	A = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l)+48))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	n = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	D = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D
	g = d
i:
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = g
	return g
c:
	c = l1
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if k != 0 {
		goto j
	}
	e = b
k:
	q = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if q != 0 {
		b = e
		goto b
	}
	c = e
	goto a
d:
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if j == 0 {
		c = b
		goto a
	}
	b = j
	goto b
j:
	e = k
	goto k
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if u != 0 {
		v = *(*int32)(unsafe.Add(a, uint32(h)+4))
		*(*int32)(unsafe.Add(a, uint32(l0))) = v
		w = *(*int32)(unsafe.Add(a, uint32(h)))
		return w
	}
	return 0
g:
	x = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = x
	g = i
	goto i
h:
	return 0
}
func Fn1680(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, h, i, w, j, c, x, k, d, y, l, e, n, o, z, p int32
	var A, q, r, B, s, t, u, C, f, v int32
	var g float64
	b = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	h = *(*int32)(unsafe.Add(a, uint32(b)+16))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if w != 8 {
		goto c
	}
	k = h
d:
	d = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if d == 0 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if y != 1 {
		k = d
		goto d
	}
	f = d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1122
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = f
	return v
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	e = *(*int32)(unsafe.Add(a, uint32(i)+28))
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if n == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = base.F64_div(base.F64_sub(base.F64_convert_i32_u(l), base.F64_convert_i32_s(z)), base.F64_convert_i32_s(n))
	if base.F64_ge(g, float64(0)) == 0 {
		goto a
	}
	if base.F64_ne(base.F64_sub(g, base.F64_trunc(g)), float64(0)) != 0 {
		goto a
	}
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(p)+36)))
	if A != 0 {
		goto h
	}
	q = 1123
i:
	t = p
	u = q
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	return C
c:
	j = h
k:
	c = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if c == 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if x != 1 {
		j = c
		goto k
	}
	f = c
	goto e
a:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(r)+36)))
	if B != 0 {
		goto l
	}
	s = 1124
m:
	t = r
	u = s
	goto j
f:
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if o < 0 {
		goto a
	}
	if o == l {
		goto g
	}
	goto a
h:
	q = 1132
	goto i
l:
	s = 1133
	goto m
}
func Fn1688(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, b, i, j, z, A, c, k, B, C, D, l, E, n, F, o int32
	var p, d, G, H, q, h, e, I, f, r, J, s, g, t, K, u int32
	var L, N, O, P, v, w, Q, R, S, x int32
	_ = R
	y = m.G0
	b = y - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[10]))
	if i != 0 {
		goto f
	}
	j = Fn28044(m, 44)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[10])) = j
	Fn11260(m, j, 0, 1135, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	c = A
g:
	k = 0
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if B&4 != 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = *(*int32)(unsafe.Add(a, uint32(n+(F|l0)<<2)))
	if o == -1 {
		h = k
		goto b
	}
	p = o
i:
	d = p + n
	G = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if G != l0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if H != 0 {
		goto c
	}
	e = d
d:
	if e != 0 {
		goto j
	}
	f = Fn28044(m, 44)
	a = m.M
	r = 0
	Fn11260(m, f, r, r, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if s != 65533 {
		goto k
	}
l:
	Q = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	R = Fn11307(m, Q, l0, b+16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	x = f
m:
	m.G0 = b + 32
	return x
f:
	c = i
	goto g
a:
	return 0
b:
	e = h
	goto d
h:
	C = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(l0) < uint32(C) {
		goto n
	}
o:
	e = 0
	goto d
n:
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = D + l0<<4
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if E != 0 {
		h = l
		goto b
	}
	goto o
p:
	h = k
	goto b
c:
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if q != -1 {
		p = q
		goto i
	}
	goto p
j:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	x = I
	goto m
k:
	g = l0
	t = s
q:
	K = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K
	u = Fn11304(m, f, t&65535, b+16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if u != 0 {
		goto r
	}
e:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	Fn11872(m, 16, 8422330, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
s:
	v = g + 8
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if w != 65533 {
		g = v
		t = w
		goto q
	}
	goto l
r:
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if N != 0 {
		goto s
	}
	goto e
	goto e
}
func Fn1863(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, c, y, n, z, d, A, e, b, B, C, f, D, o, E, i int32
	var j, p, q, r, g, s, h, t, F, k, G, l, H, u, I, J int32
	var v, K, L, N, O, w, P, Q int32
	x = m.G0
	c = x - 16
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 2 {
		goto f
	}
	e = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[11]))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 8 {
		goto g
	}
	k = b
h:
	if k != 0 {
		goto i
	}
	Fn9530(m, 9, 1, 0, 18, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
f:
	n = 2
	Fn9529(m, n, n)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = 0
	Fn9530(m, 1, d, d, d, d)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		goto b
	}
a:
	return
e:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = *(*int32)(unsafe.Add(a, uint32(P-8)))
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[12]))) = w
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
j:
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = O
	goto e
i:
	L = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Fn9530(m, 3, 1, L+16, 0, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
c:
	l = l0 - -64
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if H == 4 {
		goto k
	}
	I = Fn9553(m, l, c+12, 2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto j
	}
	v = 0
	Fn9530(m, 9, 2, v, v, l)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
g:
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
	r = f
m:
	g = *(*int32)(unsafe.Add(a, uint32(r)+8))
	s = base.B2i32(g == b)
	if g == b {
		h = s
		goto d
	}
	if g != 0 {
		r = g
		goto m
	}
	h = s
d:
	t = h
n:
	if t != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[11]))
	k = F
	goto h
l:
	o = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if o == 0 {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)+288))
	i = E
	j = o - 1
p:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	q = base.B2i32(p == b)
	if p == b {
		h = q
		goto d
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto p
	}
	h = q
	goto d
o:
	t = 0
	goto n
k:
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	w = u
	goto e
}
func Fn1868(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, c, y, n, z, d, A, e, b, B, C, f, D, o, E, i int32
	var j, p, q, r, g, s, h, t, F, k, G, l, H, u, I, J int32
	var v, K, L, N, O, w, P, Q int32
	x = m.G0
	c = x - 16
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 2 {
		goto f
	}
	e = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[11]))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 8 {
		goto g
	}
	k = b
h:
	if k != 0 {
		goto i
	}
	Fn9530(m, 9, 1, 0, 18, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
f:
	n = 2
	Fn9529(m, n, n)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = 0
	Fn9530(m, 1, d, d, d, d)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		goto b
	}
a:
	return
e:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = *(*int32)(unsafe.Add(a, uint32(P-8)))
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[13]))) = w
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
j:
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = O
	goto e
i:
	L = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Fn9530(m, 3, 1, L+16, 0, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
c:
	l = l0 - -64
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if H == 4 {
		goto k
	}
	I = Fn9553(m, l, c+12, 2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto j
	}
	v = 0
	Fn9530(m, 9, 2, v, v, l)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
g:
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
	r = f
m:
	g = *(*int32)(unsafe.Add(a, uint32(r)+8))
	s = base.B2i32(g == b)
	if g == b {
		h = s
		goto d
	}
	if g != 0 {
		r = g
		goto m
	}
	h = s
d:
	t = h
n:
	if t != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[11]))
	k = F
	goto h
l:
	o = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if o == 0 {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)+288))
	i = E
	j = o - 1
p:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	q = base.B2i32(p == b)
	if p == b {
		h = q
		goto d
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto p
	}
	h = q
	goto d
o:
	t = 0
	goto n
k:
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	w = u
	goto e
}
func Fn1898(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, e, v, w, x, h, y, i, z, j, A, k, B, g, l, C int32
	var n, o, d, D, f, E, p, q, F, r, s, G, H, I, t, b int32
	var J, c int32
	u = m.G0
	e = u - 16
	m.G0 = e
	if l0 != 0 {
		goto e
	}
	f = Fn9498(m, 1, 32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 1224
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1225
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1226
	c = f
c:
	m.G0 = e + 16
	return c
f:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if p == 10 {
		goto g
	}
	r = l0
	s = p
h:
	switch s&255 - 2 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		goto n
	case 6:
		goto o
	case 7:
		goto p
	case 8, 9, 13, 15:
		goto q
	case 10:
		goto r
	case 11:
		goto s
	case 12:
		goto t
	case 14:
		goto u
	case 16:
		goto v
	case 17:
		goto w
	default:
		t = 8710982
	}
x:
	b = t
a:
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	Fn9537(m, 2, 8681934, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	c = 0
	goto c
e:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch v - 6 {
	case 0:
		goto y
	default:
		goto f
	case 3:
		goto z
	}
d:
	d = Fn9498(m, 1, 8228)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1222
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1223
	c = d
	goto c
y:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = i + 16
	A = Fn28022(m, j)
	a = m.M
	if z != A {
		goto A
	}
	g = 0
	l = Fn9269(m, j, 8990974, 8, g, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if l == 0 {
		c = g
		goto c
	}
	n = l
	o = 1221
	goto d
z:
	w = *(*int32)(unsafe.Add(a, _consts[14]))
	x = *(*int32)(unsafe.Add(a, _consts[15]))
	h = Fn11512(m, l0, 8702188, w, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if h != 0 {
		n = h
		o = 1227
		goto d
	}
	c = 0
	goto c
b:
	return 0
A:
	k = 0
	Fn9537(m, 2, 8540900, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	c = k
	goto c
v:
	t = 8705109
	goto x
j:
	b = 8780740
	goto a
i:
	b = 8800673
	goto a
q:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	b = 8493992
	goto a
u:
	b = 8896023
	goto a
t:
	b = 8891287
	goto a
n:
	b = 8414685
	goto a
s:
	b = 8839066
	goto a
r:
	b = 8839331
	goto a
p:
	b = 8869551
	goto a
m:
	b = 8758555
	goto a
l:
	b = 8494133
	goto a
k:
	b = 8459864
	goto a
o:
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+16))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	b = I + 16
	goto a
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	r = q + 8
	s = F
	goto h
}
func Fn2019(m *base.Module, l0 float64, l1 float64) float64 {
	if base.F64_lt(l0, float64(-2)) != 0 {
		return float64(0)
	}
	if base.F64_lt(l0, float64(-1)) != 0 {
		return base.F64_sub(float64(1.7777777910232544), base.F64_mul(l0, base.F64_sub(float64(-3.3333332538604736), base.F64_mul(l0, base.F64_add(base.F64_mul(l0, float64(0.3888888657093048)), float64(2))))))
	}
	if base.F64_lt(l0, float64(0)) != 0 {
		return base.F64_add(base.F64_mul(base.F64_mul(l0, l0), base.F64_add(base.F64_mul(l0, float64(-1.1666666269302368)), float64(-2))), float64(0.8888888955116272))
	}
	if base.F64_lt(l0, float64(1)) != 0 {
		return base.F64_add(base.F64_mul(base.F64_mul(l0, l0), base.F64_add(base.F64_mul(l0, float64(1.1666666269302368)), float64(-2))), float64(0.8888888955116272))
	}
	if base.F64_lt(l0, float64(2)) == 0 {
		return float64(0)
	}
	return base.F64_add(base.F64_mul(l0, base.F64_add(base.F64_mul(l0, base.F64_add(base.F64_mul(l0, float64(-0.3888888657093048)), float64(2))), float64(-3.3333332538604736))), float64(1.7777777910232544))
}
func Fn2149(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.M
	var k, s, a, l, t, b, e, f, g, n, c, h, i, o, j, p int32
	var q, r, u int32
	_ = t
	k = l0 + l2&-8
	s = *(*int32)(unsafe.Add(d, uint32(k)))
	a = l2 & 7
	l = a << 3
	t = base.B2i32(uint32(a) < 4)
	if uint32(a) < 4 {
		b = l1 << (uint(l) % 32)
	} else {
		b = 0
	}
	e = (int32(uint32(b)>>1)^b)&572662306*3 ^ b
	f = (int32(uint32(e)>>2)^e)&202116108*5 ^ e
	g = (int32(uint32(f)>>4)^f)&15728880*17 ^ f
	n = (int32(uint32(g)>>8)^g)&65280*257 ^ g
	if uint32(a) < 4 {
		c = 0
	} else {
		c = l1 << (uint(l-32) % 32)
	}
	h = (int32(uint32(c)>>1)^c)&572662306*3 ^ c
	i = (int32(uint32(h)>>2)^h)&202116108*5 ^ h
	o = 4
	j = (int32(uint32(i)>>(uint(o)%32))^i)&15728880*17 ^ i
	p = (int32(uint32(j)>>8)^j)&65280*257 ^ j
	q = 16
	*(*int32)(unsafe.Add(d, uint32(k))) = s ^ (n&65535 | p<<(uint(q)%32))
	r = l0 + (l2|o)&-4
	u = *(*int32)(unsafe.Add(d, uint32(r)))
	*(*int32)(unsafe.Add(d, uint32(r))) = u ^ (p&-65536 | int32(uint32(n)>>(uint(q)%32)))
	return
}
func Fn2357(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, c, b, k, l, n, o, p, g, q, h, r, s, t, i, u int32
	var v, w, x, d, j, y, e int32
	f = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c+-32))) = c + -12
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c + -20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -4
	l = Fn9565(m, k, 9031685, c+-48)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != -1 {
		goto d
	}
e:
	m.G0 = b - -64
	return
a:
	return
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(o) <= 63 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = 64
	g = 2
	Fn8929(m, 0, g, 8518263, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = g
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	goto e
h:
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	r = *(*int32)(unsafe.Add(a, uint32(h)+12))
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	i = Fn2342(m, h+16, r, c+-24, s, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn2345(m, i, v, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if i != 0 {
		goto c
	}
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	e = 262
	goto b
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(p) < 64 {
		goto h
	}
	goto g
c:
	j = 2
	if d == 0 {
		e = j
		goto b
	}
	Fn9443(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = j
	goto b
}
func Fn2368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, k, b, l, n, e, f, o, p, q, c, r, g, s, t, u int32
	var h, v, i, w, x, j int32
	d = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l4))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if l3 < d {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn26977(m, l, n, b+12, l2, l3, -1, l4)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(l4)))
	switch e {
	case 0:
		goto d
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto a
	case 15:
		goto e
	default:
	}
	if e != -124 {
		goto a
	}
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9493(m, q+1, 2, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = g
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn26977(m, c, s+1, g, l2, l3, -1, l4)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < t {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = 0
	*(*uint16)(unsafe.Add(a, uint32(c+h<<1))) = uint16(v)
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i != 0 {
		goto g
	}
	j = h
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
a:
	m.G0 = b + 16
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 15
	goto a
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = 0
	*(*uint16)(unsafe.Add(a, uint32(o+f<<1))) = uint16(p)
	goto a
b:
	return
f:
	Fn9443(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto a
g:
	Fn9443(m, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = x
	goto h
}
func Fn2681(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, r, b, s, t, u, v, i, w, x, y, j, z, e, k, A int32
	var B, C, f, D, E, F, l, n, o, p, g, c, d, G, q, H int32
	h = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	Fn2376(m, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	v = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if u == 8 {
		goto e
	}
	i = 0
f:
	w = Fn9566(m, t, i, 9069318, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = *(*int32)(unsafe.Add(a, uint32(y)))
	Fn2376(m, j-32)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(j-24)))
	if e == 0 {
		goto g
	}
	if e != 0 {
		goto h
	}
	g = 9357320
i:
	c = Fn28022(m, g)
	a = m.M
	d = Fn9490(m, c&-8+24)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	q = d + 16
	if c != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(c+q))) = uint8(H)
b:
	m.G0 = b + 16
	return
a:
	return
e:
	i = l0 + 16
	goto f
g:
	k = 0
	Fn11878(m, k, 8598378, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
h:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+36))
	f = m.T0[C].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	switch E {
	case 0:
		o = 9357320
		goto c
	case 1:
		goto l
	case 2:
		goto m
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = p
	goto i
c:
	p = o
	goto d
l:
	o = f + 19
	goto c
m:
	F = *(*int32)(unsafe.Add(a, uint32(f)+28))
	l = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if l != 0 {
		goto n
	}
	n = 9357320
o:
	p = n
	goto d
n:
	n = l
	goto o
j:
	base.MemoryCopy(m, q, g, c)
	goto k
}
func Fn2706(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, p, q, r, b, s, t, d, u, v, f, w, g, x, h int32
	var e, i, y, j, k, z, c, A, B, l, C, D int32
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, _consts[17]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+252))
	b = m.T0[r].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn11608(m, b, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0-32)))
	if d != 0 {
		goto d
	}
	l = 0
	Fn11878(m, l, 8586550, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	D = m.G0
	m.G0 = D + 32
	return b
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	f = m.T0[v].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b-32))) = f
	h = 24
	e = *(*int32)(unsafe.Add(a, uint32(l0-h)))
	i = 20
	y = *(*int32)(unsafe.Add(a, uint32(l0-i)))
	j = 16
	k = *(*int32)(unsafe.Add(a, uint32(l0-j)))
	*(*int32)(unsafe.Add(a, uint32(b-j))) = k
	*(*int32)(unsafe.Add(a, uint32(b-i))) = y
	*(*int32)(unsafe.Add(a, uint32(b-h))) = e
	if k&65280 != 0 {
		goto f
	}
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	if c == 0 {
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if A&64 == 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b-8))) = c
	goto b
e:
	g = 0
	Fn11878(m, g, 8586520, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
f:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
	goto g
h:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
	goto i
}
func Fn3062(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, z, b, A, B, h, f, i, C, l, D, E, F, n, G, H int32
	var j, d, I, J, K, o, L, N, p, q, g, r, s, O, P, t int32
	var u, k, Q, e, v, R, S, T, w, x, U, V, W, X, Y, Z int32
	var y int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b = Fn3033(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if f != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	l = h
e:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 9
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	n = Fn3116(m, l1, b+8, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if n == 0 {
		goto f
	}
	y = n
g:
	return y
a:
	return 0
c:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	return 1
d:
	i = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if i != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = b
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = C
	goto e
h:
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = b
	goto i
f:
	H = 20858880
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(j+d-1))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[18]))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[18]))))
	L = *(*int32)(unsafe.Add(a, _consts[19]))
	N = base.I32_rem_u_s(J*(o*o)+d, L)
	p = N << 4
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[20])))
	if q == 0 {
		goto b
	}
	g = p + 20858896
	r = q
j:
	s = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if d == s {
		goto k
	}
	if uint32(d) < uint32(s) {
		goto b
	}
l:
	P = *(*int32)(unsafe.Add(a, uint32(g)+12))
	t = P << 4
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[21])))
	if u != 0 {
		g = H + t
		r = u
		goto j
	}
b:
	k = 0
m:
	if k != 0 {
		goto n
	}
	e = 0
o:
	if e == 0 {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	x = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = Fn3112(m, l0, l1, e+20, 2141, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto q
	}
	Fn3072(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	y = w
	goto g
k:
	O = Fn3006(m, r, j, d)
	a = m.M
	if O == 0 {
		goto l
	}
	k = g
	goto m
n:
	Q = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = Q
	goto o
p:
	v = 12
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = v
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(R)+51)) = uint8(S)
	return v
q:
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	return Y
}
func Fn3261(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, b, c, n, o, d, p, i, q, j, r, s, k, t int32
	var u, l, v, w, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(f) < uint32(l2) {
		goto a
	}
b:
	return 0
a:
	g = f
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(c) <= 65535 {
		goto d
	}
	if uint32(h) < uint32(b+4) {
		goto e
	}
	d = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + d
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = c - 65536
	q = int32(uint32(i)>>18) | 216
	*(*uint8)(unsafe.Add(a, uint32(p+b))) = uint8(q)
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j + d
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(uint32(i) >> 10)
	*(*uint8)(unsafe.Add(a, uint32(j+r))) = uint8(s)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k + d
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = int32(uint32(c)>>8)&3 | 220
	*(*uint8)(unsafe.Add(a, uint32(k+t))) = uint8(u)
f:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l + 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(l+v))) = uint8(c)
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = w + 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if uint32(e) < uint32(l2) {
		g = e
		goto c
	}
	goto b
d:
	if !(uint32(h) < uint32(b+2)) {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 1
		n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		o = int32(uint32(c) >> 8)
		*(*uint8)(unsafe.Add(a, uint32(n+b))) = uint8(o)
		goto f
	}
	return 15
e:
	return 15
}
func Fn3262(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, b, c, o, d, p, i, q, j, r, s, k, t, l int32
	var n, u, v, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(f) < uint32(l2) {
		goto a
	}
b:
	return 0
a:
	g = f
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(c) <= 65535 {
		goto d
	}
	if uint32(h) < uint32(b+4) {
		goto e
	}
	d = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + d
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = c - 65536
	q = int32(uint32(i) >> 10)
	*(*uint8)(unsafe.Add(a, uint32(p+b))) = uint8(q)
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j + d
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(uint32(i)>>18) | 216
	*(*uint8)(unsafe.Add(a, uint32(j+r))) = uint8(s)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k + d
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(k+t))) = uint8(c)
	l = int32(uint32(c)>>8)&3 | -36
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n + 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(n+u))) = uint8(l)
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = v + 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if uint32(e) < uint32(l2) {
		g = e
		goto c
	}
	goto b
d:
	if !(uint32(h) < uint32(b+2)) {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 1
		o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*uint8)(unsafe.Add(a, uint32(o+b))) = uint8(c)
		l = int32(uint32(c) >> 8)
		goto f
	}
	return 15
e:
	return 15
}
func Fn3282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var f, c, d, e, g, h, i, n, j, k, l, a int32
	if uint32(l3) <= 127 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	if uint32(l2) < uint32(f+2) {
		a = 254
		goto a
	}
	c = 255
	if 65511 < uint32(l3) {
		a = c
		goto a
	}
	if uint32(l3) <= 13277 {
		goto d
	}
	if uint32(l3) < 19968 {
		a = c
		goto a
	}
	if uint32(l3) < 55204 {
		goto e
	}
	if uint32(l3) < 63744 {
		a = c
		goto a
	}
	if l3 == 65511 {
		a = c
		goto a
	}
	d = 25334144
	e = -127488
b:
	g = int32(*(*uint16)(unsafe.Add(b, uint32(e+(d+l3<<1)))))
	if g == 65535 {
		a = c
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = f + 1
	h = 190
	i = base.I32_div_u_s(g&65535, h)
	n = i - 127
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(n)
	j = g - i*h + 65
	k = 2
f:
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = l + 1
	*(*uint8)(unsafe.Add(b, uint32(l))) = uint8(j)
	a = k
a:
	return base.I32_extend8_s(a)
c:
	j = l3
	k = 1
	goto f
d:
	if uint32(l3-161) < 945 {
		goto g
	}
	if uint32(l3) <= 8212 {
		a = c
		goto a
	}
	d = 25253520
	e = -16426
	goto b
g:
	d = 25251616
	e = -322
	goto b
e:
	d = 25263664
	e = -39936
	goto b
}
func Fn3477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, s, c, t, k, l, d, u, v, n, e, b, w, x, y, z int32
	var o, A, B, f, C, g, h, D, E, p, q, F, G, r, i int32
	j = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if j != 0 {
		goto f
	}
g:
	i = 0
b:
	return i
f:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = j
h:
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if k != 0 {
		goto i
	}
j:
	e = 0
c:
	if e == 0 {
		goto k
	}
l:
	r = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if r != 0 {
		c = r
		goto h
	}
	goto g
i:
	l = *(*int32)(unsafe.Add(a, uint32(t)+28))
	d = k
m:
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l == u {
		e = d
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if l == v {
		e = d
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if n != 0 {
		d = n
		goto m
	}
	goto j
k:
	b = Fn3123(m, s)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if b == 0 {
		goto n
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if p != 0 {
		goto q
	}
d:
	Fn3142(m, l1, b)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		goto l
	}
a:
	return 0
n:
	return 2
o:
	y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if o != 0 {
		g = o
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	B = *(*int32)(unsafe.Add(a, uint32(A)+84))
	f = Fn2986(m, B, 8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	if f != 0 {
		g = f
		goto e
	}
	h = 2
r:
	if h != 0 {
		i = h
		goto b
	}
	goto p
e:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	h = 0
	goto r
q:
	q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if q != 0 {
		i = q
		goto b
	}
	goto d
	goto d
}
func Fn3499(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, b, j, q, r, s, t, u, v, w, x, y, c, f, e, g int32
	var z, k, l, n, h, i, A, B, C, D, E, o, F, d int32
	var G, H, I, J, K, L int64
	p = m.G0
	b = p - 48
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	switch j - 1 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto c
	case 3:
		goto g
	case 4:
		goto h
	default:
	}
	if j != 101 {
		goto c
	}
h:
	w = Fn3510(m, l0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	d = w
a:
	m.G0 = b + 48
	return d
c:
	o = 0
	Fn3472(m, l0, l1, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2608
	d = o
	goto a
f:
	G = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(f) <= uint32(c) {
		goto i
	}
	e = c
	g = c
j:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	k = z - 9
	if 23 < uint32(k) {
		goto k
	}
	if int32(1)<<(uint(k)%32)&8388627 == 0 {
		goto l
	}
	l = 1
	n = e + l
	if n != f {
		e = n
		g = g + l
		goto j
	}
	h = f
	i = f
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = A + (h - c)
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if B != C {
		goto c
	}
	D = Fn3510(m, l0, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	d = D
	goto a
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(y)+144)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	d = 1
	goto a
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = Fn3481(m, l0, l1, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if t == 0 {
		goto n
	}
o:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(v)+144)) = 3
	d = 1
	goto a
b:
	return 0
m:
	d = 1
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto o
i:
	h = c
	i = c
	goto d
k:
	h = g
	i = e
	goto d
l:
	h = g
	i = e
	goto d
}
func Fn3552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, d, e, f, c, t, u, k, l, n, v, b, w, x, o int32
	var g, y, p, q, z, r, A, s, B, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[22])))
	j = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[23])))
	if uint32(i) < uint32(j+l1+6) {
		goto d
	}
	g = j
e:
	if l3 == 0 {
		goto f
	}
	q = g
g:
	if l1 != 0 {
		goto h
	}
i:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[23])))
	r = z + l1
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[23]))) = r + 1
	A = 46
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(A)
	s = 0
	B = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[23])))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(s)
	h = s
a:
	return h
d:
	d = 2
	e = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[24])))
	f = l1 + (i-e)<<(uint(d)%32) + 6
	if l2 == e {
		goto j
	}
	n = Fn3535(m, e, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if n == 0 {
		h = d
		goto a
	}
	b = n
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[22]))) = b + f
	w = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[24]))) = b
	x = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[23])))
	o = b + (x - w)
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[23]))) = o
	g = o
	goto e
j:
	c = Fn3534(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if c == 0 {
		h = d
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[23])))
	k = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[24])))
	l = u - k
	if l == 0 {
		b = c
		goto c
	}
	base.MemoryCopy(m, c, k, l)
	b = c
	goto c
b:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(g))) = 757952120
	y = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[23])))
	p = y + 4
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[23]))) = p
	q = p
	goto g
h:
	base.MemoryCopy(m, q, l0, l1)
	goto i
}
func Fn3587(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bw, b, bx, by, bz, bA, bB, A, B, i, aj, t, ak, al, c, bC int32
	var bD, am, bE, an, bF, P, ao, C, bG, bH, ap, aq, ar, Q, as, bI int32
	var j, u, k, at, v, au, av, d, bJ, bK, aw, bL, ax, bM, R, ay int32
	var D, bN, bO, az, aA, aB, S, aC, bP, g, aD, w, l, aE, x, aF int32
	var aG, e, bQ, bR, aH, bS, aI, bT, T, aJ, E, bU, bV, aK, aL, aM int32
	var U, aN, bW, h, y, n, aO, z, aP, aQ, f, bX, bY, aR, bZ, aS int32
	var b0, V, aT, F, b1, b2, aU, aV, aW, W, aX, b3, b4, b5, aY, b6 int32
	var aZ, b7, b8, b9, o int32
	var p, X, ca, a0, Y, a1, a2, a3, G, a4, a5, a6, H, Z, a7, cb int64
	var cc, q, aa, cd, a8, ab, a9, ba, bb, I, bc, bd, be, J, ac, bf int64
	var ce, cf, r, ad, cg, bg, ae, bh, bi, bj, K, bk, bl, bm, L, af int64
	var bn, ch, ci, s, ag, cj, bo, ah, bp, bq, br, N, bs, bt, bu, O int64
	var ai, bv, ck, cl int64
	bw = m.G0
	b = bw - 128
	m.G0 = b
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch bx - 1 {
	case 0, 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	default:
		o = 0
	}
a:
	m.G0 = b + 128
	return o
q:
	aY = Fn8210(m, 9007856, 1, l1)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto b
	}
	if aY != 0 {
		o = aY
		goto a
	}
	aZ = Fn3588(m, l0+4, l1)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto b
	}
	if aZ != 0 {
		o = aZ
		goto a
	}
	b8 = Fn8210(m, 9007719, 1, l1)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto b
	}
	o = b8
	goto a
p:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = base.I64_extend_i32_u(int32(uint32(A) >> 24))
	B = 128
	if p != 0 {
		goto r
	}
	bE = 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bE)
	Q = 1
s:
	as = b + Q
	bI = 46
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(bI)
	q = base.I64_extend_i32_u(int32(uint32(A)>>16) & 255)
	j = as + 1
	u = 127 - Q
	if q != 0 {
		goto t
	}
	if u == 0 {
		goto u
	}
	bL = 48
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(bL)
	S = 1
c:
	aC = S + j
	bP = 46
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(bP)
	r = base.I64_extend_i32_u(int32(uint32(A)>>8) & 255)
	g = aC + 1
	aD = b + 128
	w = aD - g
	if r != 0 {
		goto v
	}
	if w == 0 {
		goto w
	}
	bS = 48
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(bS)
	U = 1
d:
	aN = U + g
	bW = 46
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(bW)
	s = base.I64_extend_i32_u(A & 255)
	h = aN + 1
	y = aD - h
	if s != 0 {
		goto x
	}
	if y == 0 {
		goto y
	}
	bZ = 48
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(bZ)
	W = 1
e:
	aX = W + h
	b3 = 0
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(b3)
	b4 = Fn8210(m, b, aX-b, l1)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto b
	}
	o = b4
	goto a
o:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bA = Fn8210(m, by, bz, l1)
	a = m.M
	bB = m.ExcPending
	if bB == 0 {
		o = bA
		goto a
	}
b:
	return 0
f:
	Q = ar
	goto s
g:
	if c != i+am {
		goto z
	}
A:
	ar = c
	goto f
B:
	an = c - 1
	a4 = 10
	a5 = base.I64_div_u_s(G, a4)
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(G-a5*a4))+uint32(_consts[25]))))
	*(*uint8)(unsafe.Add(a, uint32(b+an))) = uint8(bF)
	P = an
	a6 = a5
	goto g
r:
	i = base.I32_wrap_i64(int64(uint64(p) >> 63))
	aj = i
	X = p
C:
	t = aj + 1
	ca = base.I64_div_s(X, int64(10))
	if 19 <= uint64(X+9) {
		aj = t
		X = ca
		goto C
	}
	a0 = p >> 63
	Y = p ^ a0 - a0
	if uint32(B) < uint32(t) {
		goto D
	}
	c = t
	G = Y
E:
	if p < 0 {
		goto F
	}
G:
	bD = 0
	*(*uint8)(unsafe.Add(a, uint32(b+c))) = uint8(bD)
	if c == i {
		ar = i
		goto f
	}
	am = 1
	if (c-i)&am != 0 {
		goto B
	}
	P = c
	a6 = G
	goto g
D:
	if B != t {
		goto H
	}
	a3 = Y
I:
	c = B
	G = a3
	goto E
H:
	a1 = Y
	ak = B
J:
	a2 = base.I64_div_u_s(a1, int64(10))
	al = ak + 1
	if t != al {
		a1 = a2
		ak = al
		goto J
	}
	a3 = a2
	goto I
F:
	bC = 45
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bC)
	goto G
z:
	H = a6
	ao = i - P
	C = b + P - 2
K:
	Z = 10
	a7 = base.I64_div_u_s(H, Z)
	cb = base.I64_rem_u_s(a7, Z)
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(cb))+uint32(_consts[25]))))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(bG)
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(H-a7*Z))+uint32(_consts[25]))))
	*(*uint8)(unsafe.Add(a, uint32(C+1))) = uint8(bH)
	ap = 2
	cc = base.I64_div_u_s(H, int64(100))
	aq = ao + ap
	if aq != 0 {
		H = cc
		ao = aq
		C = C - ap
		goto K
	}
	goto A
h:
	S = aB
	goto c
i:
	if d != k+aw {
		goto L
	}
M:
	aB = d
	goto h
N:
	ax = d - 1
	bc = 10
	bd = base.I64_div_u_s(I, bc)
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(I-bd*bc))+uint32(_consts[25]))))
	*(*uint8)(unsafe.Add(a, uint32(j+ax))) = uint8(bM)
	R = ax
	be = bd
	goto i
t:
	k = base.I32_wrap_i64(int64(uint64(q) >> 63))
	at = k
	aa = q
O:
	v = at + 1
	cd = base.I64_div_s(aa, int64(10))
	if 19 <= uint64(aa+9) {
		at = v
		aa = cd
		goto O
	}
	a8 = q >> 63
	ab = q ^ a8 - a8
	if uint32(u) < uint32(v) {
		goto P
	}
	d = v
	I = ab
Q:
	if q < 0 {
		goto R
	}
S:
	bK = 0
	*(*uint8)(unsafe.Add(a, uint32(j+d))) = uint8(bK)
	if d == k {
		aB = k
		goto h
	}
	aw = 1
	if (d-k)&aw != 0 {
		goto N
	}
	R = d
	be = I
	goto i
P:
	if u != v {
		goto T
	}
	bb = ab
U:
	d = u
	I = bb
	goto Q
T:
	a9 = ab
	au = u
V:
	ba = base.I64_div_u_s(a9, int64(10))
	av = au + 1
	if v != av {
		a9 = ba
		au = av
		goto V
	}
	bb = ba
	goto U
R:
	bJ = 45
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(bJ)
	goto S
u:
	S = 0
	goto c
L:
	J = be
	ay = k - R
	D = j + R - 2
W:
	ac = 10
	bf = base.I64_div_u_s(J, ac)
	ce = base.I64_rem_u_s(bf, ac)
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(ce))+uint32(_consts[25]))))
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(bN)
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(J-bf*ac))+uint32(_consts[25]))))
	*(*uint8)(unsafe.Add(a, uint32(D+1))) = uint8(bO)
	az = 2
	cf = base.I64_div_u_s(J, int64(100))
	aA = ay + az
	if aA != 0 {
		J = cf
		ay = aA
		D = D - az
		goto W
	}
	goto M
j:
	U = aM
	goto d
k:
	if e != l+aH {
		goto X
	}
Y:
	aM = e
	goto j
Z:
	aI = e - 1
	bk = 10
	bl = base.I64_div_u_s(K, bk)
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(K-bl*bk))+uint32(_consts[25]))))
	*(*uint8)(unsafe.Add(a, uint32(g+aI))) = uint8(bT)
	T = aI
	bm = bl
	goto k
v:
	l = base.I32_wrap_i64(int64(uint64(r) >> 63))
	aE = l
	ad = r
aa:
	x = aE + 1
	cg = base.I64_div_s(ad, int64(10))
	if 19 <= uint64(ad+9) {
		aE = x
		ad = cg
		goto aa
	}
	bg = r >> 63
	ae = r ^ bg - bg
	if uint32(w) < uint32(x) {
		goto ab
	}
	e = x
	K = ae
ac:
	if r < 0 {
		goto ad
	}
ae:
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(g+e))) = uint8(bR)
	if e == l {
		aM = l
		goto j
	}
	aH = 1
	if (e-l)&aH != 0 {
		goto Z
	}
	T = e
	bm = K
	goto k
ab:
	if w != x {
		goto af
	}
	bj = ae
ag:
	e = w
	K = bj
	goto ac
af:
	bh = ae
	aF = w
ah:
	bi = base.I64_div_u_s(bh, int64(10))
	aG = aF + 1
	if x != aG {
		bh = bi
		aF = aG
		goto ah
	}
	bj = bi
	goto ag
ad:
	bQ = 45
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(bQ)
	goto ae
w:
	U = 0
	goto d
X:
	L = bm
	aJ = l - T
	E = g + T - 2
ai:
	af = 10
	bn = base.I64_div_u_s(L, af)
	ch = base.I64_rem_u_s(bn, af)
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(ch))+uint32(_consts[25]))))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(bU)
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(L-bn*af))+uint32(_consts[25]))))
	*(*uint8)(unsafe.Add(a, uint32(E+1))) = uint8(bV)
	aK = 2
	ci = base.I64_div_u_s(L, int64(100))
	aL = aJ + aK
	if aL != 0 {
		L = ci
		aJ = aL
		E = E - aK
		goto ai
	}
	goto Y
l:
	W = aW
	goto e
m:
	if f != n+aR {
		goto aj
	}
n:
	aW = f
	goto l
ak:
	aS = f - 1
	bs = 10
	bt = base.I64_div_u_s(N, bs)
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(N-bt*bs))+uint32(_consts[25]))))
	*(*uint8)(unsafe.Add(a, uint32(h+aS))) = uint8(b0)
	V = aS
	bu = bt
	goto m
x:
	n = base.I32_wrap_i64(int64(uint64(s) >> 63))
	aO = n
	ag = s
al:
	z = aO + 1
	cj = base.I64_div_s(ag, int64(10))
	if 19 <= uint64(ag+9) {
		aO = z
		ag = cj
		goto al
	}
	bo = s >> 63
	ah = s ^ bo - bo
	if uint32(y) < uint32(z) {
		goto am
	}
	f = z
	N = ah
an:
	if s < 0 {
		goto ao
	}
ap:
	bY = 0
	*(*uint8)(unsafe.Add(a, uint32(h+f))) = uint8(bY)
	if f == n {
		aW = n
		goto l
	}
	aR = 1
	if (f-n)&aR != 0 {
		goto ak
	}
	V = f
	bu = N
	goto m
am:
	if y != z {
		goto aq
	}
	br = ah
ar:
	f = y
	N = br
	goto an
aq:
	bp = ah
	aP = y
as:
	bq = base.I64_div_u_s(bp, int64(10))
	aQ = aP + 1
	if z != aQ {
		bp = bq
		aP = aQ
		goto as
	}
	br = bq
	goto ar
ao:
	bX = 45
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(bX)
	goto ap
y:
	W = 0
	goto e
aj:
	O = bu
	aT = n - V
	F = h + V - 2
at:
	ai = 10
	bv = base.I64_div_u_s(O, ai)
	ck = base.I64_rem_u_s(bv, ai)
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(ck))+uint32(_consts[25]))))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(b1)
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(O-bv*ai))+uint32(_consts[25]))))
	*(*uint8)(unsafe.Add(a, uint32(F+1))) = uint8(b2)
	aU = 2
	cl = base.I64_div_u_s(O, int64(100))
	aV = aT + aU
	if aV != 0 {
		O = cl
		aT = aV
		F = F - aU
		goto at
	}
	goto n
	goto n
}
func Fn3608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, o, i, p, j, k, q, r, e, s, t, u, v, w, f, b int32
	var x, y, z, g, l, A, B, C, H, D, E, F, c, n, G, h int32
	d = 0
	switch l2 + 1 {
	case 0:
		goto d
	case 1:
		h = d
		goto b
	default:
	}
	g = l0
	l = l2
	A = d
e:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if l3 != 0 {
		goto f
	}
g:
	c = 1
c:
	if uint32(l) < uint32(c) {
		goto h
	}
	if B == l1&255 {
		goto i
	}
	n = A
j:
	G = l - c
	if G != 0 {
		g = g + c
		l = G
		A = n
		goto e
	}
	h = n
b:
	return h
d:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if o == 0 {
		h = d
		goto b
	}
	i = l0
	p = o
	j = d
	k = d
k:
	if j != 0 {
		f = j
		b = k
		goto a
	}
	q = 255
	r = p & q
	if r == l1&q {
		goto l
	}
	e = k
m:
	if l3 != 0 {
		goto n
	}
o:
	f = 1
	b = e
a:
	x = 1
	y = i + x
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if z != 0 {
		i = y
		p = z
		j = f - x
		k = b
		goto k
	}
	h = b
	goto b
l:
	e = i
	goto m
p:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(s+r))))
	if w != 0 {
		f = w
		b = e
		goto a
	}
	return 0
n:
	s = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if s != 0 {
		goto p
	}
	t = 2
	u = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if u&t != 0 {
		f = t
		b = e
		goto a
	}
	v = 4
	if u&v != 0 {
		f = v
		b = e
		goto a
	}
	goto o
f:
	C = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if C != 0 {
		goto q
	}
	D = 2
	E = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if E&D != 0 {
		c = D
		goto c
	}
	F = 4
	if E&F != 0 {
		c = F
		goto c
	}
	goto g
q:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(B+C))))
	c = H
	goto c
h:
	return 0
i:
	n = g
	goto j
}
func Fn3888(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, c, g, q, k, r, d, l, s, A, B, t, C, D, u int32
	var v, w, x, e, y, h, f, b, i, z, j, n int32
	o = 0
	p = base.B2i32(l3 != o)
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = g & -4
	k = c + q
	if q == o {
		goto c
	}
	if l3 == 0 {
		f = c
		b = l2
		i = p
		goto a
	}
	r = l2 + l3<<2
	d = c
	l = l2
d:
	s = -1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	t = A<<16 | B<<24
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	u = t | (C | D<<8)
	if 4294965248 <= uint32(u-57344) {
		goto e
	}
	v = u
f:
	if 1114112 <= uint32(t) {
		goto g
	}
	w = v
h:
	*(*int32)(unsafe.Add(a, uint32(l))) = w
	x = 4
	e = l + x
	y = base.B2i32(uint32(e) < uint32(r))
	h = d + x
	if uint32(k) <= uint32(h) {
		f = h
		b = e
		i = y
		goto a
	}
	if uint32(e) < uint32(r) {
		d = h
		l = e
		goto d
	}
	f = h
	b = e
	i = y
a:
	if f != k {
		j = f
		n = b
		goto b
	}
	z = 0
	if i&base.B2i32(g&3 != z) == z {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	j = c + g
	n = b + 4
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + g - j
	return (n - l2) >> 2
c:
	f = c
	b = l2
	i = p
	goto a
e:
	v = s
	goto f
g:
	w = s
	goto h
i:
	j = k
	n = b
	goto b
}
func Fn3978(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, c, b, j, k, l, g, n, o, p, d, e, q, r, s, t int32
	var u, v, w, x, h, y, z, A, i, B, C, D, E int32
	f = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	l = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + -4
	if k == 8 {
		goto c
	}
	g = f
d:
	n = Fn9566(m, j, g, 9069318, c+-16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	e = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if e == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(t) <= 1 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	h = *(*int32)(unsafe.Add(a, uint32(x)))
	if h == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	B = *(*int32)(unsafe.Add(a, uint32(i)+856))
	C = *(*int32)(unsafe.Add(a, uint32(B)+104))
	D = m.T0[C].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
b:
	m.G0 = b - -64
	return
c:
	g = l0 + 16
	goto d
a:
	return
e:
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	Fn11878(m, 0, 8916315, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
f:
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	Fn11878(m, 0, 8895217, c+-48)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
g:
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z
	Fn11878(m, 0, 8895217, c+-32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3980(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, c, b, j, k, l, g, n, o, p, d, e, q, r, s, t int32
	var u, v, w, x, h, y, z, A, i, B, C, D, E int32
	f = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	l = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + -4
	if k == 8 {
		goto c
	}
	g = f
d:
	n = Fn9566(m, j, g, 9069318, c+-16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	e = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if e == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(t) <= 1 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	h = *(*int32)(unsafe.Add(a, uint32(x)))
	if h == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	B = *(*int32)(unsafe.Add(a, uint32(i)+856))
	C = *(*int32)(unsafe.Add(a, uint32(B)+88))
	D = m.T0[C].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
b:
	m.G0 = b - -64
	return
c:
	g = l0 + 16
	goto d
a:
	return
e:
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	Fn11878(m, 0, 8916315, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
f:
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	Fn11878(m, 0, 8895217, c+-48)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
g:
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z
	Fn11878(m, 0, 8895217, c+-32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4155(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, e, i, c, f, d, j, g, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A int32
	_, _, _, _, _ = n, q, t, w, z
	h = m.G0
	b = h - 112
	m.G0 = b
	e = b + 8
	base.MemoryCopy(m, e, int32(25488940), int32(104))
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	i = m.G0
	c = i - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, _consts[27]))
	if f != 0 {
		goto b
	}
c:
	m.G0 = c + 16
	Fn11522(m, 25641804, b+8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if l != 0 {
		goto d
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if p != 0 {
		goto f
	}
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if s != 0 {
		goto h
	}
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v != 0 {
		goto j
	}
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y != 0 {
		goto l
	}
m:
	m.G0 = b + 112
	return 0
b:
	d = f
n:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	Fn11186(m, d+8, 2, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g != 0 {
		d = g
		goto n
	}
	goto c
a:
	return 0
d:
	n = 25641792
	o = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = o | 1
	goto e
f:
	q = 25641792
	r = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = r | 2
	goto g
h:
	t = 25641792
	u = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = u | 4
	goto i
j:
	w = 25641792
	x = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = x | 8
	goto k
l:
	z = 25641792
	A = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = A | 16
	goto m
}
func Fn4250(m *base.Module) int32 {
	a := m.M
	var r, b, s, d, t, u, v, e, f, g, h, i, w, x, y, z int32
	var A, B, C, D, E, F, j, k, l, n, o, G, H, I, J, K int32
	var L, c int32
	var p, q int64
	r = m.G0
	b = r - 96
	m.G0 = b
	s = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if s != 0 {
		c = 0
		goto a
	}
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	d = -1
	t = *(*int32)(unsafe.Add(a, _consts[30]))
	u = Fn12031(m, t, 8, b+48)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u == -1 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[34]))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+89)))
	if C == 1 {
		goto d
	}
	L = 1
	*(*uint8)(unsafe.Add(a, _consts[29])) = uint8(L)
	c = 0
a:
	m.G0 = b + 96
	return c
b:
	return 0
c:
	e = *(*int32)(unsafe.Add(a, _consts[31]))
	f = *(*int32)(unsafe.Add(a, _consts[32]))
	if f == 0 {
		goto e
	}
	h = f
f:
	if uint32(e) <= 76 {
		goto g
	}
	i = 0
h:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[33]))))
	x = *(*int32)(unsafe.Add(a, uint32(h)+20))
	y = Fn27883(m, w+24459168, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	z = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	Fn4144(m, 4, 9243454, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	c = d
	goto a
e:
	g = 25711880
	*(*int32)(unsafe.Add(a, _consts[32])) = g
	h = g
	goto f
g:
	i = e
	goto h
d:
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b - -64
	D = *(*int32)(unsafe.Add(a, _consts[30]))
	E = Fn12031(m, D, 8, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E != -1 {
		c = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[31]))
	k = *(*int32)(unsafe.Add(a, _consts[32]))
	if k == 0 {
		goto i
	}
	n = k
j:
	if uint32(j) <= 76 {
		goto k
	}
	o = 0
l:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(o<<1)+uint32(_consts[33]))))
	H = *(*int32)(unsafe.Add(a, uint32(n)+20))
	I = Fn27883(m, G+24459168, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	Fn4144(m, 4, 9243409, b+16)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	c = d
	goto a
i:
	l = 25711880
	*(*int32)(unsafe.Add(a, _consts[32])) = l
	n = l
	goto j
k:
	o = j
	goto l
}
func Fn4299(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, c, g, h, i, j, k, l int32
	d = m.G0
	b = d - 80
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = 52
	switch int32(0) {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
f:
	m.G0 = b + 80
	return
c:
	Fn9528(m)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto f
	}
b:
	return
e:
	Fn8934(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	goto a
d:
	c = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[35])) = c
	switch base.I32_rotl(c-6, int32(31)) {
	case 0:
		goto g
	case 1:
		goto h
	default:
	case 21:
		goto i
	case 23:
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	Fn8929(m, 0, 2, 8956385, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Fn8929(m, 0, 2, 8780625, b - -64)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	Fn8929(m, 0, 2, 8905080, b+48)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	Fn8929(m, 0, 2, 8397117, b+32)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	Fn8929(m, 0, 2, 8543779, b+16)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn4370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, C, b, D, E, F, G, H, s, I, J, K, L, N, O, P int32
	var e, h, f, Q, i, j, d, t, k, u, l, v, n, w, x, y int32
	var o, R, z, p, A, B, g, S, c, T, U, V, W, X, Y, q int32
	_, _, _ = N, U, W
	r = 0
	C = m.G0
	b = C - 48
	m.G0 = b
	D = Fn4372(m, l0, l1, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		q = r
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if F != 2 {
		goto f
	}
	s = 0
	Fn4373(m, l0, b+24, s, s)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn4373(m, l0, b+8, 1, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	switch K - 4 {
	case 0:
		goto g
	default:
	case 2:
		goto h
	}
	Fn11647(m, b+24)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
h:
	e = *(*int32)(unsafe.Add(a, uint32(b)+24))
	h = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < h {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if h <= 47 {
		goto i
	}
j:
	i = e + 16
	j = b + 44
	d = 0
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	k = base.B2i32(t == 45)
	u = i + k
	l = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	if base.B2i32(l == 48)&base.B2i32(2 <= uint32(f)) != 0 {
		c = d
		goto b
	}
	v = f - k
	if 10 < v {
		c = d
		goto b
	}
	if base.B2i32(v == 10)&base.B2i32(51 <= l) != 0 {
		c = d
		goto b
	}
	n = l - 48
	*(*int32)(unsafe.Add(a, uint32(j))) = n
	if t == 45 {
		goto k
	}
	w = 1
l:
	if f != w {
		goto m
	}
	g = n
n:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if S == 45 {
		goto o
	}
	if g < 0 {
		c = d
		goto b
	}
p:
	c = 1
b:
	if c == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+44))
	U = Fn11310(m, l3, T, b+8)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
e:
	Fn11805(m, b+24)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	q = 1
d:
	m.G0 = b + 48
	return q
a:
	return 0
f:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn4331(m, G, l0, 9210829, 9218041)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	q = r
	goto d
g:
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = Fn11310(m, l3, L, b+8)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto e
c:
	W = Fn11293(m, l3, e, b+8)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto e
i:
	if h != 45 {
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if uint32((Q-58)&255) < 246 {
		goto c
	}
	goto j
k:
	w = 2
	goto l
m:
	x = k ^ -1 + f
	y = n
	o = u + 1
q:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	z = (R - 48) & 255
	if 9 < uint32(z) {
		c = d
		goto b
	}
	p = y*10 + z
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	A = 1
	B = x - A
	if B != 0 {
		x = B
		y = p
		o = o + A
		goto q
	}
	g = p
	goto n
o:
	if g-1 < 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0 - g
	goto p
}
func Fn4912(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, p, d, q, g, h, r, i, f, j, s, t, u, k, v int32
	var e, w, b, c, x, l, y int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto b
	}
	p = m.G0
	d = p - 16
	m.G0 = d
	q = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if q == 0 {
		goto c
	}
d:
	s = *(*int32)(unsafe.Add(a, _consts[38]))
	t = Fn12064(m, 1, s, 0, 25667404, 25667440, 4096, d+12)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = t
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if k != 0 {
		goto e
	}
	e = 0
f:
	m.G0 = d + 16
	if e == 0 {
		goto g
	}
	b = Fn28022(m, e)
	a = m.M
	c = Fn9490(m, b&-8+24)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	l = c + 16
	if b != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(b+l))) = uint8(y)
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
	g = 64
	h = m.Gophper.User_ids(m, int32(25667136), g)
	a = m.M
	r = 1
	*(*uint8)(unsafe.Add(a, _consts[36])) = uint8(r)
	i = 0
	if i < h {
		goto j
	}
	f = i
k:
	if 64 <= f {
		goto l
	}
	j = f
m:
	*(*int32)(unsafe.Add(a, _consts[37])) = j
	goto d
j:
	f = h
	goto k
l:
	j = g
	goto m
e:
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	e = v
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	w = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[39])) = w
	return
h:
	base.MemoryCopy(m, l, e, b)
	goto i
}
func Fn4918(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, q, f, c, r, d, s, t, u, v, e, w, h int32
	var x, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L, g, i, j, k, N, O, l int64
	_ = s
	n = m.G0
	b = n - 32
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto c
	}
	q = m.G0
	f = 16
	c = q - f
	m.G0 = c
	r = m.G0
	d = r - f
	m.G0 = d
	s = Fn27772(m, 24459136, d)
	a = m.M
	K = *(*int64)(unsafe.Add(a, _consts[40]))
	L = *(*int64)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, _consts[41]))
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + f
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_trunc_sat_f64_s(base.F64_add(base.F64_sub(base.F64_mul(base.F64_convert_i64_s(L-K), float64(1e+09)), base.F64_convert_i32_s(t)), base.F64_convert_i32_s(u)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	v = m.G0
	e = v - 16
	m.G0 = e
	w = *(*int32)(unsafe.Add(a, _consts[42]))
	h = Fn27780(m, w, 1, e+8)
	a = m.M
	if h != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	i = *(*int64)(unsafe.Add(a, uint32(e)+8))
	j = 1000000000
	k = base.I64_div_u_s(i, j)
	*(*int64)(unsafe.Add(a, uint32(c))) = k
	N = i - k*j
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(N)
e:
	m.G0 = e + 16
	O = *(*int64)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.G0 = c + 16
	l = base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(base.F64_convert_i64_s(O), float64(1e+09)), base.F64_convert_i32_s(x)))
	if l == -1 {
		goto f
	}
	z = Fn11261(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	Fn9577(m, l1, 8534046, 5, base.I32_wrap_i64(l))
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9577(m, l1, 8820103, 5, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9577(m, l1, 8820133, 5, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9577(m, l1, 8820102, 6, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn9577(m, l1, 8820132, 6, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
c:
	Fn9528(m)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		goto b
	}
a:
	return
d:
	*(*int32)(unsafe.Add(a, _consts[31])) = h
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	y = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[39])) = y
	goto b
}
func Fn4967(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, bk, d, bl, bm, bn, ac, bo, ad, bp, ae, af, i, bq, br, ag int32
	var w, e, bs, x, bt, ah, bu, ai, j, y, aj, z, A, ak, al, am int32
	var an, B, ao, ap, aq, bv, C, ar, k, D, as, bw, bx, by, at, bz int32
	var au, bA, av, aw, l, bB, bC, ax, E, f, bD, F, bE, ay, az, bF int32
	var aA, n, G, aB, H, I, aC, aD, aE, aF, J, aG, aH, aI, bG, K int32
	var aJ, o, L, aK, bH, bI, bJ, aL, bK, aM, bL, aN, aO, p, bM, bN int32
	var aP, N, g, bO, O, bP, aQ, aR, bQ, aS, q, P, aT, Q, R, aU int32
	var aV, aW, aX, S, aY, aZ, a0, bR, T, a1, r, U, a2, bS, bT, bU int32
	var a3, bV, a4, bW, a5, a6, s, bX, bY, a7, V, h, bZ, W, b0, a8 int32
	var a9, b1, ba, t, X, bb, Y, Z, bc, bd, be, bf, aa, bg, bh, bi int32
	var b2, ab, bj, u, v, b int32
	var b3, b4, b5, b6 int64
	c = 0
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if bk != 4 {
		b = c
		goto a
	}
	d = 0
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bl&4 != 0 {
		goto s
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+(bp|d)<<2)))
	if ae == -1 {
		w = d
		goto b
	}
	af = ae
t:
	i = af + ad
	bq = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if bq != d {
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if br != 0 {
		goto j
	}
	e = i
k:
	if e == 0 {
		b = c
		goto a
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if bs != 6 {
		b = c
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	bt = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if bt != 16 {
		b = c
		goto a
	}
	ah = 1
	bu = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ai = int32(uint32(bu) >> (uint(ah) % 32))
	if ai == 0 {
		k = ah
		goto c
	}
	j = x + 17
	y = l0
	aj = ai
u:
	z = 0
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j-1))))
	ak = A & 223
	al = ak - 65 ^ (ak - 71)
	am = 31
	if int32(uint32(al)>>(uint(am)%32))|(A^48-10)>>(uint(am)%32) == z {
		k = z
		goto c
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	B = an & 223
	ao = B - 65 ^ (B - 71)
	ap = 31
	if int32(uint32(ao)>>(uint(ap)%32))|(an^48-10)>>(uint(ap)%32) == 0 {
		k = z
		goto c
	}
	aq = 31
	bv = B + ao>>(uint(aq)%32)&217 - 16 | (al>>(uint(aq)%32)&9+A)<<4
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(bv)
	C = 1
	ar = aj - C
	if ar != 0 {
		j = j + 2
		y = y + C
		aj = ar
		goto u
	}
	k = C
c:
	if k == 0 {
		b = c
		goto a
	}
	D = 1
	as = 0
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bw&4 != 0 {
		goto v
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	av = *(*int32)(unsafe.Add(a, uint32(au+(bA|D)<<2)))
	if av == -1 {
		E = as
		goto d
	}
	aw = av
w:
	l = aw + au
	bB = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if bB != D {
		goto l
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if bC != 0 {
		goto l
	}
	f = l
m:
	if f == 0 {
		b = c
		goto a
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if bD != 6 {
		b = c
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	bE = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if bE != 16 {
		b = c
		goto a
	}
	ay = l0 + 8
	az = 1
	bF = *(*int32)(unsafe.Add(a, uint32(F)+12))
	aA = int32(uint32(bF) >> (uint(az) % 32))
	if aA == 0 {
		o = az
		goto e
	}
	n = F + 17
	G = ay
	aB = aA
x:
	H = 0
	I = int32(*(*uint8)(unsafe.Add(a, uint32(n-1))))
	aC = I & 223
	aD = aC - 65 ^ (aC - 71)
	aE = 31
	if int32(uint32(aD)>>(uint(aE)%32))|(I^48-10)>>(uint(aE)%32) == H {
		o = H
		goto e
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	J = aF & 223
	aG = J - 65 ^ (J - 71)
	aH = 31
	if int32(uint32(aG)>>(uint(aH)%32))|(aF^48-10)>>(uint(aH)%32) == 0 {
		o = H
		goto e
	}
	aI = 31
	bG = J + aG>>(uint(aI)%32)&217 - 16 | (aD>>(uint(aI)%32)&9+I)<<4
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(bG)
	K = 1
	aJ = aB - K
	if aJ != 0 {
		n = n + 2
		G = G + K
		aB = aJ
		goto x
	}
	o = K
e:
	if o == 0 {
		b = c
		goto a
	}
	L = 2
	aK = 0
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bH&4 != 0 {
		goto y
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+(bL|L)<<2)))
	if aN == -1 {
		N = aK
		goto f
	}
	aO = aN
z:
	p = aO + aM
	bM = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if bM != L {
		goto n
	}
	bN = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if bN != 0 {
		goto n
	}
	g = p
o:
	if g == 0 {
		b = c
		goto a
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bO != 6 {
		b = c
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	bP = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if bP != 16 {
		b = c
		goto a
	}
	aQ = l0 + 16
	aR = 1
	bQ = *(*int32)(unsafe.Add(a, uint32(O)+12))
	aS = int32(uint32(bQ) >> (uint(aR) % 32))
	if aS == 0 {
		r = aR
		goto g
	}
	q = O + 17
	P = aQ
	aT = aS
A:
	Q = 0
	R = int32(*(*uint8)(unsafe.Add(a, uint32(q-1))))
	aU = R & 223
	aV = aU - 65 ^ (aU - 71)
	aW = 31
	if int32(uint32(aV)>>(uint(aW)%32))|(R^48-10)>>(uint(aW)%32) == Q {
		r = Q
		goto g
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	S = aX & 223
	aY = S - 65 ^ (S - 71)
	aZ = 31
	if int32(uint32(aY)>>(uint(aZ)%32))|(aX^48-10)>>(uint(aZ)%32) == 0 {
		r = Q
		goto g
	}
	a0 = 31
	bR = S + aY>>(uint(a0)%32)&217 - 16 | (aV>>(uint(a0)%32)&9+R)<<4
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(bR)
	T = 1
	a1 = aT - T
	if a1 != 0 {
		q = q + 2
		P = P + T
		aT = a1
		goto A
	}
	r = T
g:
	if r == 0 {
		b = c
		goto a
	}
	U = 3
	a2 = 0
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bS&4 != 0 {
		goto B
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+(bW|U)<<2)))
	if a5 == -1 {
		V = a2
		goto h
	}
	a6 = a5
C:
	s = a6 + a4
	bX = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if bX != U {
		goto p
	}
	bY = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if bY != 0 {
		goto p
	}
	h = s
q:
	if h == 0 {
		b = c
		goto a
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if bZ != 6 {
		b = c
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	b0 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if b0 != 16 {
		b = c
		goto a
	}
	a8 = l0 + 24
	a9 = 1
	b1 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	ba = int32(uint32(b1) >> (uint(a9) % 32))
	if ba == 0 {
		u = a9
		goto i
	}
	t = W + 17
	X = a8
	bb = ba
D:
	Y = 0
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(t-1))))
	bc = Z & 223
	bd = bc - 65 ^ (bc - 71)
	be = 31
	if int32(uint32(bd)>>(uint(be)%32))|(Z^48-10)>>(uint(be)%32) == Y {
		u = Y
		goto i
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	aa = bf & 223
	bg = aa - 65 ^ (aa - 71)
	bh = 31
	if int32(uint32(bg)>>(uint(bh)%32))|(bf^48-10)>>(uint(bh)%32) == 0 {
		u = Y
		goto i
	}
	bi = 31
	b2 = aa + bg>>(uint(bi)%32)&217 - 16 | (bd>>(uint(bi)%32)&9+Z)<<4
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(b2)
	ab = 1
	bj = bb - ab
	if bj != 0 {
		t = t + 2
		X = X + ab
		bb = bj
		goto D
	}
	u = ab
i:
	if u == 0 {
		b = c
		goto a
	}
	v = 1
	b3 = *(*int64)(unsafe.Add(a, uint32(l0)))
	if b3 != 0 {
		b = v
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(ay)))
	if b4 != 0 {
		b = v
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(aQ)))
	if b5 != 0 {
		b = v
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(a8)))
	if b6 != 0 {
		b = v
		goto a
	}
	b = 0
a:
	return b
b:
	e = w
	goto k
s:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(d) < uint32(bm) {
		goto E
	}
F:
	e = 0
	goto k
E:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = bn + 0
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+8)))
	if bo != 0 {
		w = ac
		goto b
	}
	goto F
G:
	w = d
	goto b
j:
	ag = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ag != -1 {
		af = ag
		goto t
	}
	goto G
d:
	f = E
	goto m
v:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(D) < uint32(bx) {
		goto H
	}
I:
	f = 0
	goto m
H:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	at = by + 16
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(at)+8)))
	if bz != 0 {
		E = at
		goto d
	}
	goto I
J:
	E = as
	goto d
l:
	ax = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if ax != -1 {
		aw = ax
		goto w
	}
	goto J
f:
	g = N
	goto o
y:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(L) < uint32(bI) {
		goto K
	}
L:
	g = 0
	goto o
K:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aL = bJ + 32
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+8)))
	if bK != 0 {
		N = aL
		goto f
	}
	goto L
M:
	N = aK
	goto f
n:
	aP = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aP != -1 {
		aO = aP
		goto z
	}
	goto M
h:
	h = V
	goto q
B:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(U) < uint32(bT) {
		goto N
	}
O:
	h = 0
	goto q
N:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a3 = bU + 48
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+8)))
	if bV != 0 {
		V = a3
		goto h
	}
	goto O
r:
	V = a2
	goto h
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if a7 != -1 {
		a6 = a7
		goto C
	}
	goto r
	goto r
}
func Fn5006(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, r, h, s, i, j, k, t, u, c, v, l, n, w, x int32
	var d, e, f, g, y, z, o, A, B, C, D, p, E, F, G int32
	var H, I int64
	_ = F
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 2 {
		goto e
	}
	j = l0 + 48
	k = 9
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if t != 7 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = l0 - -64
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if v == 4 {
		goto g
	}
	n = 2
	w = Fn9553(m, c, b+12, n)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto h
	}
	d = n
	e = c
	f = k
	g = 0
c:
	Fn9530(m, f, d, 0, g, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
d:
	H = *(*int64)(unsafe.Add(a, uint32(u-16)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	A = Fn7261(m, b, j, o, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if C == 7 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	p = Fn11261(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	F = Fn11308(m, p, b+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = z
	goto d
e:
	h = 2
	Fn9529(m, h, h)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		i = 0
		d = i
		e = 0
		f = 1
		g = i
		goto c
	}
a:
	return
f:
	d = 1
	e = j
	f = k
	g = 6
	goto c
g:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	o = l
	goto d
}
func Fn5314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, s, b, t, k, u, d, v, w, l, n, x, e, f, y, z int32
	var o, p, A, B, C, q, D, E, g, h, i, j, F, r int32
	c = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != 3 {
		goto d
	}
	d = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 6 {
		goto e
	}
	l = 1
	n = Fn9547(m, d, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if n != 0 {
		e = n
		goto b
	}
	g = 9
	h = d
	i = 4
	j = l
c:
	Fn9530(m, g, j, 0, i, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	r = -1
f:
	m.G0 = b + 32
	return r
d:
	k = 3
	Fn9529(m, k, k)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		g = 1
		h = c
		i = c
		j = c
		goto c
	}
a:
	return 0
b:
	f = l0 - -64
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if z == 4 {
		goto g
	}
	p = 2
	A = Fn9553(m, f, b+28, p)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	q = C
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 80
	D = Fn5476(m, l1, l5, l3, l2, 8426627, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = D
	r = 0
	goto f
e:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	e = w
	goto b
g:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	q = o
	goto i
h:
	g = 9
	h = f
	i = 0
	j = p
	goto c
}
func Fn5375(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var F, b, G, t, H, I, c, u, l, v, n, d, e, o, J, K int32
	var w, x, y, h, i, L, N, O, z, p, A, q, f, g, r, P int32
	var Q, B, C, D, j, k, R, S, T, E, U, V, W, X, Y, Z int32
	var aa, ab, s int32
	F = m.G0
	b = F - 80
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+52))) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 76
	t = -1
	H = Fn9565(m, G, 8389313, b+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == -1 {
		s = t
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	u = 8600466
	l = 0
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if v == l {
		h = u
		i = l
		goto b
	}
	n = c + 1
	d = u
	e = v
i:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if o == 0 {
		goto j
	}
	if e == o {
		goto e
	}
	J = Fn27873(m, e)
	a = m.M
	K = Fn27873(m, o)
	a = m.M
	if J == K {
		goto e
	}
	h = d
	i = e
b:
	L = Fn27873(m, i)
	a = m.M
	N = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	O = Fn27873(m, N)
	a = m.M
	if L-O == 0 {
		goto f
	}
	z = 8807008
	p = 0
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if A == p {
		j = z
		k = p
		goto c
	}
	q = c + 1
	f = z
	g = A
k:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if r == 0 {
		goto l
	}
	if g == r {
		goto g
	}
	P = Fn27873(m, g)
	a = m.M
	Q = Fn27873(m, r)
	a = m.M
	if P == Q {
		goto g
	}
	j = f
	k = g
c:
	R = Fn27873(m, k)
	a = m.M
	S = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	T = Fn27873(m, S)
	a = m.M
	if R-T == 0 {
		goto f
	}
	E = 0
	Fn8929(m, E, 2, 9270083, E)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	s = t
d:
	m.G0 = b + 80
	return s
a:
	return 0
f:
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = V
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = W
	X = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z
	aa = Fn5476(m, l1, l4, l2, 9022384, 8425951, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = aa
	s = 0
	goto d
m:
	h = x
	i = l
	goto b
j:
	h = d
	i = e
	goto b
e:
	w = 1
	x = d + w
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if y != 0 {
		n = n + w
		d = x
		e = y
		goto i
	}
	goto m
h:
	j = C
	k = p
	goto c
l:
	j = f
	k = g
	goto c
g:
	B = 1
	C = f + B
	D = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if D != 0 {
		q = q + B
		f = C
		g = D
		goto k
	}
	goto h
	goto h
}
func Fn5385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, t, b, k, c, u, d, v, w, l, n, x, o, y, f, g int32
	var h, i, z, A, B, p, j, q, C, r, D, E, s int32
	e = 0
	t = m.G0
	b = t - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	k = 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(c) <= uint32(k) {
		goto e
	}
	d = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 6 {
		goto f
	}
	l = 1
	n = Fn9547(m, d, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if n != 0 {
		o = n
		goto b
	}
	f = 9
	g = l
	h = d
	i = 4
c:
	Fn9530(m, f, g, 0, i, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	s = -1
g:
	m.G0 = b + 16
	return s
h:
	Fn5445(m, b, c, 9084121, 4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn5486(m, b, o, l1, l4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	p = c - 1
	if 0 < p {
		goto i
	}
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = D
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l3))) = E
	s = 0
	goto g
e:
	Fn9529(m, 2, -1)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		f = k
		g = e
		h = e
		i = 0
		goto c
	}
a:
	return 0
b:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if y&8 == 0 {
		goto h
	}
	f = 10
	g = c
	h = d
	i = 0
	goto c
f:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	o = w
	goto b
i:
	j = l0 - -64
	q = p
j:
	Fn5483(m, b, j, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	r = q - 1
	if r != 0 {
		j = j + 16
		q = r
		goto j
	}
	goto d
	goto d
}
func Fn5489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var a2, G, b, a3, a4, a5, ae, af, H, d, I, k, ag, J, ah, ai int32
	var s, t, aj, ak, a6, al, am, K, e, L, l, an, N, ao, ap, u int32
	var v, aq, ar, a7, as, at, O, f, P, n, au, Q, av, aw, w, x int32
	var ax, ay, a8, az, aA, R, g, S, o, aB, T, aC, aD, y, z, aE int32
	var aF, a9, aG, aH, U, h, V, p, aI, W, aJ, aK, A, B, aL, aM int32
	var ba, aN, aO, X, i, Y, q, aP, Z, aQ, aR, C, D, aS, aT, bb int32
	var aU, aV, aa, j, ab, r, aW, ac, aX, aY, E, F, aZ, a0, bc, a1 int32
	var c, bd, be, bf, ad int32
	a2 = m.G0
	G = a2 - 16
	m.G0 = G
	b = Fn5463(m, l2, G+12)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	if b == 0 {
		goto k
	}
	ae = 8755881
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if af == 0 {
		goto l
	}
	H = b + 1
	d = ae
	I = 6
	k = af
m:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if k != ag {
		s = d
		t = k
		goto c
	}
	if ag == 0 {
		s = d
		t = k
		goto c
	}
	if I == 0 {
		s = d
		t = k
		goto c
	}
	J = 1
	ah = d + J
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ai != 0 {
		H = H + J
		d = ah
		I = I - J
		k = ai
		goto m
	}
	s = ah
	t = 0
c:
	aj = s
	ak = t
n:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if ak-a6 == 0 {
		goto o
	}
	al = 8481869
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if am == 0 {
		goto p
	}
	K = b + 1
	e = al
	L = 3
	l = am
q:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if l != an {
		u = e
		v = l
		goto d
	}
	if an == 0 {
		u = e
		v = l
		goto d
	}
	if L == 0 {
		u = e
		v = l
		goto d
	}
	N = 1
	ao = e + N
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if ap != 0 {
		K = K + N
		e = ao
		L = L - N
		l = ap
		goto q
	}
	u = ao
	v = 0
d:
	aq = u
	ar = v
r:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if ar-a7 == 0 {
		goto s
	}
	as = 8442559
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if at == 0 {
		goto t
	}
	O = b + 1
	f = as
	P = 4
	n = at
u:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if n != au {
		w = f
		x = n
		goto e
	}
	if au == 0 {
		w = f
		x = n
		goto e
	}
	if P == 0 {
		w = f
		x = n
		goto e
	}
	Q = 1
	av = f + Q
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if aw != 0 {
		O = O + Q
		f = av
		P = P - Q
		n = aw
		goto u
	}
	w = av
	x = 0
e:
	ax = w
	ay = x
v:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if ay-a8 == 0 {
		goto w
	}
	az = 8479838
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aA == 0 {
		goto x
	}
	R = b + 1
	g = az
	S = 4
	o = aA
y:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if o != aB {
		y = g
		z = o
		goto f
	}
	if aB == 0 {
		y = g
		z = o
		goto f
	}
	if S == 0 {
		y = g
		z = o
		goto f
	}
	T = 1
	aC = g + T
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if aD != 0 {
		R = R + T
		g = aC
		S = S - T
		o = aD
		goto y
	}
	y = aC
	z = 0
f:
	aE = y
	aF = z
z:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if aF-a9 == 0 {
		goto A
	}
	aG = 8740850
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aH == 0 {
		goto B
	}
	U = b + 1
	h = aG
	V = 4
	p = aH
C:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if p != aI {
		A = h
		B = p
		goto g
	}
	if aI == 0 {
		A = h
		B = p
		goto g
	}
	if V == 0 {
		A = h
		B = p
		goto g
	}
	W = 1
	aJ = h + W
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aK != 0 {
		U = U + W
		h = aJ
		V = V - W
		p = aK
		goto C
	}
	A = aJ
	B = 0
g:
	aL = A
	aM = B
D:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if aM-ba == 0 {
		c = 5
		goto a
	}
	aN = 8701160
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aO == 0 {
		goto E
	}
	X = b + 1
	i = aN
	Y = 6
	q = aO
F:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if q != aP {
		C = i
		D = q
		goto h
	}
	if aP == 0 {
		C = i
		D = q
		goto h
	}
	if Y == 0 {
		C = i
		D = q
		goto h
	}
	Z = 1
	aQ = i + Z
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if aR != 0 {
		X = X + Z
		i = aQ
		Y = Y - Z
		q = aR
		goto F
	}
	C = aQ
	D = 0
h:
	aS = C
	aT = D
G:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if aT-bb == 0 {
		goto H
	}
	aU = 8479954
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aV == 0 {
		goto I
	}
	aa = b + 1
	j = aU
	ab = 9
	r = aV
J:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if r != aW {
		E = j
		F = r
		goto i
	}
	if aW == 0 {
		E = j
		F = r
		goto i
	}
	if ab == 0 {
		E = j
		F = r
		goto i
	}
	ac = 1
	aX = j + ac
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if aY != 0 {
		aa = aa + ac
		j = aX
		ab = ab - ac
		r = aY
		goto J
	}
	E = aX
	F = 0
i:
	aZ = E
	a0 = F
K:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if a0-bc != 0 {
		goto L
	}
	a1 = 7
M:
	c = a1
a:
	Fn9443(m, b)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if be == 0 {
		goto N
	}
	Fn9591(m, l3, c)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
O:
	ad = 0
j:
	m.G0 = G + 16
	return ad
b:
	return 0
k:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if a4 == 0 {
		goto P
	}
	Fn9593(m, l3, 0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	ad = -1
	goto j
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	ad = -1
	goto j
l:
	aj = ae
	ak = 0
	goto n
o:
	c = 1
	goto a
p:
	aq = al
	ar = 0
	goto r
s:
	c = 2
	goto a
t:
	ax = as
	ay = 0
	goto v
w:
	c = 3
	goto a
x:
	aE = az
	aF = 0
	goto z
A:
	c = 4
	goto a
B:
	aL = aG
	aM = 0
	goto D
E:
	aS = aN
	aT = 0
	goto G
H:
	c = 6
	goto a
I:
	aZ = aU
	a0 = 0
	goto K
L:
	a1 = 0
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto O
}
func Fn5534(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var j, b, k, e, l, n, o, p, q, r, s, g, c, t, u, f int32
	var v, w, x, y, z, d, A int32
	var h, i int64
	var B float64
	j = m.G0
	b = j - 304
	m.G0 = b
	if l2 < 0 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if k != 7 {
		goto c
	}
	if l2 != 0 {
		goto g
	}
h:
	d = 0
b:
	m.G0 = b + 304
	return d
c:
	Fn11874(m, 1, 8589834, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	h = l2
i:
	e = -1
	l = Fn5456(m, l0, b+300, b+12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l < 0 {
		d = e
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+300))
	switch o - 36 {
	case 0:
		goto j
	default:
		d = e
		goto b
	case 7:
		goto k
	}
l:
	goto h
a:
	return 0
d:
	i = h - 1
	if i != 0 {
		h = i
		goto i
	}
	goto l
j:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn5457(m, l0, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c == 0 {
		d = e
		goto b
	}
	u = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if 57 < u {
		goto e
	}
	f = 0
	v = Fn11638(m, c, g, f, b+16, f, f, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 5 {
		goto e
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+16))
	Fn9595(m, l1, B)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
f:
	Fn9443(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto d
k:
	p = Fn5449(m, l0, b+32, 256, b+28)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p < 0 {
		d = e
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn9598(m, l1, b+32, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto d
e:
	Fn9598(m, l1, c, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn5572(m *base.Module, l0 int32) {
	a := m.M
	var f, e, g, o, p, q, r, s, t, b, h, u, i, v, c, j int32
	var w, k, x, d, l, y, n, z, A int32
	_ = p
	if l0 != 0 {
		goto e
	}
f:
	return
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f != 0 {
		goto g
	}
h:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if h&64 != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	i = u - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto b
	}
	if h&128 != 0 {
		goto i
	}
	Fn9443(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j&64 != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	k = w - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	if j&128 != 0 {
		goto j
	}
	Fn9443(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l&64 != 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	n = y - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto d
	}
	if l&128 != 0 {
		goto k
	}
	Fn9443(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
d:
	Fn9443(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto f
g:
	e = f
l:
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = Fn5452(m, o, 0, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn5555(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn9443(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if g != 0 {
		e = g
		goto l
	}
	goto h
a:
	return
i:
	Fn28045(m, b)
	a = m.M
	goto b
j:
	Fn28045(m, c)
	a = m.M
	goto c
k:
	Fn28045(m, d)
	a = m.M
	goto d
}
func Fn5978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p, e, q, f, r, s, t, u int32
	var v, w, x, c, y, d, z, g, A, B, C, D, E int32
	var F int64
	_ = D
	h = m.G0
	b = h - 16
	m.G0 = b
	i = Fn11261(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	k = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[43])))
	l = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[44])))
	n = Fn5543(m, k, b, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w)+120)))
	if x != 1 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[45])))
	D = Fn11308(m, C, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
d:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if p == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	f = q - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11804(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t)+120)))
	if u != 1 {
		goto f
	}
	Fn9593(m, l2+81952, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if y != 10 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if g&65280 != 0 {
		goto h
	}
i:
	Fn11805(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
g:
	F = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto b
h:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = A + 1
	goto i
}
func Fn6059(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, j, k, l, c, g, n, o, p, q, r, s, d, h, e, t int32
	var f, u, v int32
	var i int64
	_, _, _ = k, o, r
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b&4194304 != 0 {
		goto f
	}
	c = b & 262141
	g = b & 262143
	if b&25165824 != 0 {
		goto g
	}
	if c == 12 {
		goto a
	}
	if g == 1022 {
		goto a
	}
	if uint32(base.I32_popcnt(c)) < 2 {
		goto a
	}
c:
	n = *(*int32)(unsafe.Add(a, _consts[46]))
	o = Fn9574(m, l1, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	d = 0
d:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = Fn9463(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	i = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(e))) = i
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(h-16))) = e
	*(*int32)(unsafe.Add(a, uint32(h-8))) = 5
	if b&16777216 == 0 {
		goto e
	}
	f = base.I32_wrap_i64(i)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if u&64 != 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = v + 1
e:
	return
a:
	q = *(*int32)(unsafe.Add(a, _consts[47]))
	r = Fn9574(m, l1, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	d = l2 & base.B2i32(g != 1022) & base.B2i32(b&25427967 != 2)
	goto d
f:
	if b&524288 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[48]))
	k = Fn9574(m, l1, j)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		d = 0
		goto d
	}
b:
	return
g:
	if b&2097152 != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn6279(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, q, c, e, f, r, d, s, t, g, u, v, h, i, j int32
	var k, w, x, l, y, n, z, A, B, o, C, D, E int32
	p = m.G0
	b = p - 16
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(q-32)))
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(f) {
		goto e
	}
	if f == 0 {
		goto b
	}
	d = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if s == 4 {
		goto f
	}
	g = 1
	u = Fn9553(m, d, b+12, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto b
	}
	h = d
	i = 9
	j = g
g:
	k = 0
	Fn9530(m, i, j, k, k, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return
b:
	if c == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+72))
	switch x {
	case 0, 3:
		goto d
	default:
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+184))
	z = *(*int32)(unsafe.Add(a, uint32(n)+32))
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = 0
	A = *(*int32)(unsafe.Add(a, _consts[49]))
	if c != A {
		goto h
	}
i:
	o = 0
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9806(m, l1, o, C, o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = l0
	E = *(*int32)(unsafe.Add(a, uint32(c)+184))
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = z
	goto c
e:
	Fn9529(m, 0, 1)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		h = 0
		i = e
		j = 0
		goto g
	}
a:
	return
f:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	goto b
d:
	l = 0
	Fn11878(m, l, 8908910, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
h:
	B = *(*int32)(unsafe.Add(a, uint32(c)+180))
	*(*int32)(unsafe.Add(a, _consts[50])) = B
	goto i
}
func Fn6366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, e, c, r, f, s, t, u, v, w, g, d, x, h, y, z int32
	var A, i, B, j, k, l, n, C, o, D, E, p, b int32
	q = m.G0
	e = 16
	c = q - e
	m.G0 = c
	if l5 != e {
		goto d
	}
	r = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if r&1 == 0 {
		goto d
	}
	f = 0
	Fn11878(m, f, 8689981, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	b = -1
a:
	m.G0 = c + 16
	return b
d:
	t = *(*int32)(unsafe.Add(a, _consts[51]))
	if t == 2 {
		goto g
	}
	if l5 == 8 {
		goto e
	}
	v = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if v&1 == 0 {
		goto e
	}
	Fn6320(m, 8462171)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		b = -1
		goto a
	}
b:
	return 0
g:
	Fn6322(m, 2, 8776889)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	b = -1
	goto a
e:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g == 0 {
		goto c
	}
	d = l1 + 16
	x = Fn28022(m, d)
	a = m.M
	if x != g {
		goto c
	}
	h = 0
	y = Fn11703(m, l1, h, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 0 {
		goto c
	}
	A = Fn28017(m, d, 9300139)
	a = m.M
	i = A + d
	B = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if B != 0 {
		goto h
	}
	j = 0
i:
	if j == 0 {
		goto j
	}
c:
	k = -1
	l = 1
	n = l5 - l
	if uint32(n) <= 15 {
		goto k
	}
	o = l
l:
	if l5 == 8 {
		b = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	Fn8929(m, 0, o, 9285726, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	b = k
	goto a
j:
	if l1 == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if E != 0 {
		goto f
	}
	p = -1
m:
	b = p
	goto a
h:
	j = i
	goto i
k:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[52]))))
	o = C
	goto l
f:
	*(*int32)(unsafe.Add(a, uint32(l2+l3))) = l1
	p = 0
	goto m
}
func Fn6371(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var z, n, e, A, o, B, C, D, E, F, p, h, i, j, q, k int32
	var c, d, l, G, H, r, s, t, f, g, I, J, K, u, v, L int32
	var w, x, N, y, b int32
	z = m.G0
	n = 16
	e = z - n
	m.G0 = e
	if l5 != n {
		goto d
	}
	A = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if A&1 == 0 {
		goto d
	}
	o = 0
	Fn11878(m, o, 8689981, o)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	b = -1
a:
	m.G0 = e + 16
	return b
d:
	C = *(*int32)(unsafe.Add(a, _consts[51]))
	if C == 2 {
		goto h
	}
	if l5 == 8 {
		goto e
	}
	E = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if E&1 == 0 {
		goto e
	}
	Fn6320(m, 8462171)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		b = -1
		goto a
	}
b:
	return 0
h:
	Fn6322(m, 2, 8776889)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	b = -1
	goto a
e:
	p = *(*int32)(unsafe.Add(a, _consts[54]))
	if p != 0 {
		goto i
	}
j:
	L = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if L != 1 {
		y = 0
		goto f
	}
	w = -1
	if l5 == 8 {
		b = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	if l5 == 16 {
		goto k
	}
	x = 1
l:
	Fn8929(m, 0, x, 8882529, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	b = w
	goto a
f:
	*(*int32)(unsafe.Add(a, _consts[56])) = y
	b = 0
	goto a
i:
	h = 25490240
	i = p
m:
	j = 0
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1+16))))
	if q == j {
		f = i
		g = j
		goto c
	}
	k = l1 + 17
	c = i
	d = q
n:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if l == 0 {
		goto o
	}
	if d == l {
		goto g
	}
	G = Fn27873(m, d)
	a = m.M
	H = Fn27873(m, l)
	a = m.M
	if G == H {
		goto g
	}
	f = c
	g = d
c:
	I = Fn27873(m, g)
	a = m.M
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	K = Fn27873(m, J)
	a = m.M
	if I-K == 0 {
		goto p
	}
	u = h + 12
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v != 0 {
		h = u
		i = v
		goto m
	}
	goto j
q:
	f = s
	g = j
	goto c
o:
	f = c
	g = d
	goto c
g:
	r = 1
	s = c + r
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if t != 0 {
		k = k + r
		c = s
		d = t
		goto n
	}
	goto q
p:
	y = h
	goto f
k:
	x = 2
	goto l
}
func Fn6397(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, k, l, e, n, c, o, f, p, q, r, s, t, u, g int32
	var v, d, w, x, h, y, i int32
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if k&64 != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l + 1
	e = 262
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	n = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if n == 1 {
		goto e
	}
	f = 1
	*(*uint8)(unsafe.Add(a, _consts[57])) = uint8(f)
	p = Fn10036(m, 0, 25551752, b, f, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto f
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
b:
	t = 0
	*(*uint8)(unsafe.Add(a, _consts[57])) = uint8(t)
g:
	Fn11805(m, b+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = -1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch v {
	case 0:
		i = g
		goto h
	default:
		h = g
	case 6:
		goto i
	}
j:
	Fn11805(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = h
h:
	m.G0 = b + 32
	return i
c:
	e = 6
	goto d
e:
	c = 0
	*(*uint8)(unsafe.Add(a, _consts[57])) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Fn8929(m, c, 2, 8603448, c)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto g
	}
a:
	return 0
f:
	Fn11805(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto b
i:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if w&64 == 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	h = 0
	goto j
k:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
	goto l
}
func Fn6613(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, k, l, n, o, p, q, r, s, t, u, c, v, g int32
	var w, x, y, z, e, d, A, f, B, C, D, h, E, F, G, H int32
	var I int32
	_ = G
	i = m.G0
	b = i - 32
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	k = Fn9565(m, j, 8514543, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if p != 1088 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if s != 2400 {
		goto e
	}
	c = Fn9468(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 137438953472
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	g = c + 16
	w = *(*int32)(unsafe.Add(a, uint32(b)+28))
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	y = Fn27452(m, g, w, x)
	a = m.M
	if y != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(I)
b:
	m.G0 = b + 32
	return
a:
	return
c:
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn6481(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
d:
	q = *(*int32)(unsafe.Add(a, _consts[58]))
	Fn9541(m, q, 1, 8748853, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
e:
	t = *(*int32)(unsafe.Add(a, _consts[58]))
	Fn9541(m, t, 2, 8748470, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
f:
	z = m.G0
	e = z - 16
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	d = 0
g:
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(A+d))) = uint8(f)
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*uint8)(unsafe.Add(a, uint32(B+d+1))) = uint8(f)
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*uint8)(unsafe.Add(a, uint32(C+d+2))) = uint8(f)
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*uint8)(unsafe.Add(a, uint32(D+d+3))) = uint8(f)
	h = d + 4
	if 32 != h {
		d = h
		goto g
	}
	Fn9443(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[58]))
	G = Fn9987(m, F, 8591181, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6759(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, b, p, e, f, g, q, r, h, d, c, i, s, j, t int32
	var k, u, v, w, x, l, y int32
	_ = q
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto f
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(b-4144)))
	*(*int32)(unsafe.Add(a, uint32(b-4120))) = 0
	e = b - 4128
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f != 0 {
		goto g
	}
h:
	h = b - 4152
	d = b - 4104
d:
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	if c != 0 {
		goto i
	}
j:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k != 0 {
		goto k
	}
e:
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(w)
l:
	if p&4096 == 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if x != 46 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b-4103))))
	if l == 0 {
		goto d
	}
	if l != 46 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b-4102))))
	if y == 0 {
		goto d
	}
a:
	return
f:
	Fn9528(m)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return
	}
b:
	return
g:
	g = 0
	q = Fn9253(m, f, g, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto h
i:
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i&64 != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	j = s - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto c
	}
	if i&128 != 0 {
		goto m
	}
	Fn9443(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	goto j
m:
	Fn28045(m, c)
	a = m.M
	goto c
k:
	u = Fn9268(m, k, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u != 0 {
		goto l
	}
	goto e
	goto e
}
func Fn6788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, h, i, o, p, c, e, j, d, k, q, r, s, t, u, v int32
	var w, x, l, y, z, A, b, f, B, C, g int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	h = n
e:
	i = 1
	o = Fn6777(m, l0, i, base.B2i32(h != 0), i)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		g = -1
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	e = c + 16
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d == 0 {
		goto c
	}
	k = 9
	if j&k != k {
		goto b
	}
	switch d - 1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	t = Fn9500(m, e, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if v != 0 {
		goto h
	}
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	l = Fn7446(m, x, l1, l2, l3, d, t)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if l == 0 {
		goto j
	}
	b = l
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b
	f = 0
	if l4 == f {
		g = f
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(l4))) = b
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 1
	g = f
d:
	return g
a:
	return 0
c:
	if j&4 != 0 {
		h = c
		goto e
	}
	goto b
f:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if s != 10 {
		goto b
	}
	goto c
g:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if q != 13 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if r == 10 {
		goto c
	}
	goto b
h:
	Fn11805(m, l0+56)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	goto i
j:
	z = Fn7447(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	b = z
	goto k
}
func Fn6878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, c, o, p, d, g, q, h, r, i, j, s, t, k, e, u int32
	var v, w, x, y, z, f, A, l, B, C, D, E, b int32
	_ = C
	n = m.G0
	c = n - 16
	m.G0 = c
	if l2 != 3 {
		goto c
	}
	o = Fn6882(m, l0, l1, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto c
	}
	b = 25638056
b:
	m.G0 = c + 16
	return b
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, _consts[59]))
	if d == g {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+248))
	h = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if g == r {
		goto d
	}
	if l1 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	i = c
g:
	j = 0
	Fn10039(m, h, l0, d, l3, 1, i, j, j)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if t != 0 {
		goto h
	}
	k = 25638056
i:
	b = k
	goto b
a:
	return 0
d:
	if l1 == 0 {
		goto j
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if v == 4 {
		goto k
	}
	x = Fn6868(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if z == 0 {
		f = x
		goto e
	}
	b = 0
	goto b
f:
	i = l1
	goto g
h:
	k = l3
	goto i
j:
	e = 0
	Fn11878(m, e, 8414852, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	b = e
	goto b
e:
	A = *(*int32)(unsafe.Add(a, uint32(l0-16)))
	if uint32(A) <= uint32(f) {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0-12)))
	b = E + f<<4
	goto b
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = w
	goto e
l:
	l = 0
	B = *(*int32)(unsafe.Add(a, _consts[60]))
	C = Fn9987(m, B, 8846101, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	b = l
	goto b
}
func Fn7078(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, c, j, k, e, l, n, o, v, d, b, w, f, p, x, y int32
	var z, A, B, C, q, D, E, F, G, H, g, h, r, i, I, s int32
	var t int32
	u = m.G0
	c = u - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if j != 0 {
		goto c
	}
d:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = s
	t = s
e:
	m.G0 = c + 16
	return t
c:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e = k
	l = j
	n = k
	o = 0
f:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if v != 0 {
		goto g
	}
	g = l
	h = n
h:
	r = 1
	i = o + r
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(i) < uint32(g) {
		e = h + i*(I<<(uint(r)%32)&8^24)
		l = g
		n = h
		o = i
		goto f
	}
	goto d
g:
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 1
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if p&65280 != 0 {
		goto i
	}
j:
	z = Fn7069(m, l0, b, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn11805(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	q = C - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q == 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if E&-1008 != 0 {
		goto b
	}
	Fn11215(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	if z == 0 {
		t = -1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	g = H
	h = G
	goto h
i:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = y + 1
	goto j
a:
	return 0
k:
	Fn11600(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7207(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, r, s, k, f, t, d, g, u, v, l, e, w, x int32
	var n, y, z, A, c, o, h, p, B, C, q, D int32
	i = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == i {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if s&8 == 0 {
		goto d
	}
	k = 10
e:
	f = 0
	Fn9530(m, k, b, f, f, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return
d:
	d = l0 + 48
	g = i
f:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if u != 7 {
		goto g
	}
	l = g + 1
	if b != l {
		d = d + 16
		g = l
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+57)))
	if w == 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if x&192 != 0 {
		goto b
	}
	n = 1
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if y == n {
		c = e
		o = n
		goto h
	}
b:
	z = Fn11286(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = z
	o = 0
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if b != 1 {
		goto i
	}
j:
	if o != 0 {
		goto k
	}
l:
	return
c:
	j = 1
	Fn9529(m, j, -1)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		k = j
		goto e
	}
a:
	return
g:
	Fn9535(m, g+1, 6, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return
i:
	h = l0 - -64
	p = b - 1
m:
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn11330(m, c, B, 1894, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	q = p - 1
	if q != 0 {
		h = h + 16
		p = q
		goto m
	}
	goto j
k:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 1
	goto l
}
func Fn7208(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, r, s, k, f, t, d, g, u, v, l, e, w, x int32
	var n, y, z, A, c, o, h, p, B, C, D, q, E int32
	_ = C
	i = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == i {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if s&8 == 0 {
		goto d
	}
	k = 10
e:
	f = 0
	Fn9530(m, k, b, f, f, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return
d:
	d = l0 + 48
	g = i
f:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if u != 7 {
		goto g
	}
	l = g + 1
	if b != l {
		d = d + 16
		g = l
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+57)))
	if w == 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if x&192 != 0 {
		goto b
	}
	n = 1
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if y == n {
		c = e
		o = n
		goto h
	}
b:
	z = Fn11286(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = z
	o = 0
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if b != 1 {
		goto i
	}
j:
	if o != 0 {
		goto k
	}
l:
	return
c:
	j = 1
	Fn9529(m, j, -1)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		k = j
		goto e
	}
a:
	return
g:
	Fn9535(m, g+1, 6, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return
i:
	h = l0 - -64
	p = b - 1
m:
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	C = Fn7204(m, c, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	q = p - 1
	if q != 0 {
		h = h + 16
		p = q
		goto m
	}
	goto j
k:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 1
	goto l
}
func Fn7213(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, x, j, y, k, l, z, n, o, p, q, A, d, e, B, f int32
	var g, C, b, r, D, s, t, u, v, E, h, w, F, c, G int32
	var H int64
	i = 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != i {
		goto c
	}
	l = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 7 {
		goto d
	}
	n = 6
	o = l
	p = 9
	q = 1
e:
	Fn9530(m, p, q, 0, n, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto f
	}
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if e == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = B << 1 & 8
	g = 24
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b = C + ((g-f)*e + f) - g
	r = e
g:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if D == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if t&65280 == 0 {
		c = b
		goto b
	}
	if t&255 == 10 {
		goto i
	}
	h = b
j:
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = F + 1
	c = h
b:
	H = *(*int64)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(l1))) = H
a:
	return
c:
	j = 1
	Fn9529(m, j, j)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		k = 0
		n = k
		o = 0
		p = i
		q = k
		goto e
	}
f:
	return
h:
	s = r - 1
	if s != 0 {
		b = b + (f - g)
		r = s
		goto g
	}
	goto a
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	v = u + 8
	E = int32(*(*uint8)(unsafe.Add(a, uint32(u)+17)))
	if E == 0 {
		c = v
		goto b
	}
	h = v
	goto j
}
func Fn7327(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, u, c, n, v, o, w, f, x, p, q, y, r, g, s, z int32
	var A, i, j, k, l, B, d, C, D, t, E, F, G, b, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad int32
	var e, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int64
	_ = N
	h = 0
	u = m.G0
	c = u - 176
	m.G0 = c
	n = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != n {
		goto e
	}
	f = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x != 6 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if r != 0 {
		g = r
		goto d
	}
	d = 0
g:
	C = Fn9000(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto h
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if F&64 == 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	b = c + 40
	ae = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	ag = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = ah
	H = 25642756
	ai = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = ai
	Fn11754(m, H, 4)
	a = m.M
	aj = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aj
	I = 25642792
	ak = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	Fn11754(m, I, 8)
	a = m.M
	J = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	al = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = al
	am = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = am
	Fn11742(m)
	a = m.M
	an = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	ao = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ao
	ap = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ap
	K = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	L = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	N = 25637636
	aq = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, _consts[76])) = 0
	O = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = base.I64_rotl(aq, int64(32))
	P = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = P
	Q = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Q
	R = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = R
	S = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = S
	T = Fn11483(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == -1 {
		goto k
	}
	Fn11354(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn11476(m, c+40)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn8999(m, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn8997(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn11770(m, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
b:
	m.G0 = c + 176
	return
c:
	Fn9530(m, j, l, 0, k, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
e:
	o = 1
	Fn9529(m, o, o)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		i = h
		j = n
		k = h
		l = h
		goto c
	}
a:
	return
d:
	s = 16
	z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	A = Fn28022(m, g+s)
	a = m.M
	if z == A {
		d = g
		goto g
	}
	i = f
	j = 9
	k = s
	l = 1
	goto c
f:
	p = 1
	q = Fn9547(m, f, p)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if q != 0 {
		g = q
		goto d
	}
	i = f
	j = 9
	k = 16
	l = p
	goto c
h:
	t = 0
	Fn11878(m, t, 8604829, t)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
i:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = G + 1
	goto j
k:
	Fn11476(m, c+40)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn8994(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn11770(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	Y = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = Y
	goto b
}
func Fn7349(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, A, W, X, Y, Z, aa, ab, ac, ad, d, j, ae, af, B, g int32
	var ag, ah, k, ai, aj, C, h, D, ak, E, e, F, G, al, H, I int32
	var f, J, K, am, an, ao, l, n, L, ap, N, aq, ar, as, O, at int32
	var P, au, i, o, p, q, av, aw, ax, ay, az, aA, r, s, t, aB int32
	var Q, u, v, w, R, S, T, x, U, y, aC, aD, aE, aF, V, aG int32
	var z, aH, b int32
	c = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if A == c {
		goto g
	}
h:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if X != Y {
		b = c
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if Z != aa {
		b = c
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ab != ac {
		b = c
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if A == ad {
		goto b
	}
	d = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j != 0 {
		goto i
	}
	g = d
j:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if k != 0 {
		goto k
	}
	h = 0
l:
	D = 1
	if g != 0 {
		goto m
	}
	e = ag
	F = D
	G = d
n:
	if h != 0 {
		goto o
	}
	I = D
	f = ah
	J = d
p:
	if e == f {
		o = 1
		goto d
	}
	if (J|G)&F&I&1 == 0 {
		i = d
		goto c
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if K != am {
		i = d
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if an != ao {
		i = d
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if l != n {
		goto q
	}
r:
	if K == 2 {
		goto s
	}
	if g != 0 {
		goto t
	}
	O = e + 56
u:
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	if h != 0 {
		goto v
	}
	P = f + 56
w:
	au = *(*int32)(unsafe.Add(a, uint32(P)))
	i = base.B2i32(at == au)
c:
	o = i
d:
	if o != 0 {
		goto b
	}
	b = c
a:
	return b
b:
	V = 1
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if aG != V {
		b = V
		goto a
	}
	z = 0
	Fn11878(m, z, 8899044, z)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto x
	}
	b = z
	goto a
y:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(q)+6)))
	if av&4 == 0 {
		goto e
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(p)+6)))
	if aw&4 == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ax != ay {
		b = c
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if az != aA {
		b = c
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	s = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if r == s {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if t != aB {
		b = c
		goto a
	}
	Q = 16
	u = 0
	if t == u {
		y = u
		goto f
	}
	v = r + Q
	w = s + Q
	R = t
z:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if S == T {
		goto A
	}
	y = S - T
f:
	if y == 0 {
		goto b
	}
	b = c
	goto a
g:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if W == 0 {
		goto y
	}
	goto h
i:
	ae = *(*int32)(unsafe.Add(a, uint32(j)+16))
	af = *(*int32)(unsafe.Add(a, _consts[83]))
	if ae == af {
		goto B
	}
	B = 0
C:
	g = B
	goto j
B:
	B = j
	goto C
k:
	ai = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aj = *(*int32)(unsafe.Add(a, _consts[83]))
	if ai == aj {
		goto D
	}
	C = 0
E:
	h = C
	goto l
D:
	C = k
	goto E
m:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(g)+54)))
	E = int32(uint32(ak) >> 7)
	e = g + 48
	F = E
	G = E
	goto n
o:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(h)+54)))
	H = int32(uint32(al) >> 7)
	I = H
	f = h + 48
	J = H
	goto p
q:
	L = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if L != ap {
		i = d
		goto c
	}
	N = 16
	aq = Fn28009(m, l+N, n+N, L)
	a = m.M
	if aq != 0 {
		i = d
		goto c
	}
	goto r
s:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+68))
	as = *(*int32)(unsafe.Add(a, uint32(f)+68))
	o = base.B2i32(ar == as)
	goto d
t:
	O = g + 212
	goto u
v:
	P = h + 212
	goto w
e:
	if p != q {
		b = c
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aC != aD {
		b = c
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aE != aF {
		b = c
		goto a
	}
	goto b
A:
	x = 1
	U = R - x
	if U != 0 {
		v = v + x
		w = w + x
		R = U
		goto z
	}
	y = u
	goto f
x:
	return 0
}
func Fn7376(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, u, f, g, h, v, b, w, x, y, z, i, j, k, l int32
	var n, o, p, A, q, r, B, s, C, D, c, E, F, t, G, H int32
	_ = G
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(d) {
		goto e
	}
	if d == 0 {
		goto b
	}
	g = l0 + 48
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if h != 9 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, _consts[14]))
	b = *(*int32)(unsafe.Add(a, uint32(g)))
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v == w {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[15]))
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if x == y {
		goto c
	}
	Fn9537(m, 1, 8869335, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
g:
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if i != 0 {
		goto h
	}
	j = 9
i:
	if i != 0 {
		goto j
	}
	k = 15
k:
	l = j
	n = g
	o = k
	p = 1
l:
	Fn9530(m, l, p, 0, o, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return
d:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if E&64 == 0 {
		goto m
	}
	t = 0
	G = Fn9253(m, c, t, t)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return
b:
	r = 0
	Fn8929(m, r, 8192, 8935752, r)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[84]))
	if s == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(s)+16))
	c = D
	goto d
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if q != 0 {
		c = q
		goto d
	}
	goto b
e:
	e = 1
	Fn9529(m, 0, e)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		f = 0
		l = e
		n = f
		o = 0
		p = f
		goto l
	}
a:
	return
f:
	if h != 1 {
		goto g
	}
	goto b
h:
	j = 1
	goto i
j:
	k = 0
	goto k
n:
	Fn11880(m, 8931361, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return
m:
	Fn9537(m, 1, 8869190, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return
}
func Fn7535(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, d, s, i, t, u, v, w, x, j, e, y, k, b, z, A int32
	var B, l, C, D, f, n, g, h, o, E, p, F, q, c int32
	r = m.G0
	d = r - 16
	m.G0 = d
	if l2 != 4097 {
		c = -1
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(s)))
	t = Fn9242(m, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t != 0 {
		c = 0
		goto a
	}
	v = Fn9249(m, i, l1, 4096, d+12)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if v == 0 {
		c = -1
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	j = 0
	e = Fn7859(m, l1, x, j, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 4095 <= uint32(k) {
		goto d
	}
	b = k
e:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	if b != 0 {
		goto f
	}
g:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+b))) = uint8(z)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if A&64 != 0 {
		f = b
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	l = B - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l != 0 {
		f = b
		goto c
	}
	Fn9443(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = D
c:
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[23]))) = uint8(n)
	g = 4097
	if f == n {
		c = g
		goto a
	}
	h = f
h:
	o = h + (l1 - 1)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	p = E - 9
	if 23 < uint32(p) {
		c = g
		goto a
	}
	if int32(1)<<(uint(p)%32)&8388627 == 0 {
		c = g
		goto a
	}
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(F)
	q = h - 1
	if q != 0 {
		h = q
		goto h
	}
	c = g
a:
	m.G0 = d + 16
	return c
b:
	return 0
d:
	b = 4095
	goto e
f:
	base.MemoryCopy(m, l1, e+16, b)
	goto g
}
func Fn7641(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, G, o, H, p, q, I, r, s, t, u, J, h, v, K int32
	var L, c, i, w, N, x, d, b, O, y, P, j, k, z, A, B int32
	var e, C, f, D, Q, E, R, g, F, S, T, U, V int32
	_ = U
	l = 0
	n = 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if G != n {
		goto e
	}
	q = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 7 {
		goto f
	}
	r = q
	s = 6
	t = 9
	u = 1
g:
	Fn9530(m, t, u, 0, s, r)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return
f:
	h = *(*int32)(unsafe.Add(a, uint32(q)))
	v = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if v == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)+8))
	L = *(*int32)(unsafe.Add(a, uint32(h)+16))
	c = L
	i = l
	w = v
h:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	switch N {
	case 0:
		g = i
		goto d
	default:
	case 8:
		goto i
	}
b:
	Fn9537(m, 1, 8528136, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return
e:
	o = 1
	Fn9529(m, o, o)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		p = 0
		r = p
		s = l
		t = n
		u = p
		goto g
	}
a:
	return
j:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = Fn7640(m, T-56, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	return
k:
	if g != 0 {
		goto j
	}
	goto b
d:
	F = w - 1
	if F != 0 {
		c = c + (K<<1&8 ^ 24)
		i = g
		w = F
		goto h
	}
	goto k
i:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	d = *(*int32)(unsafe.Add(a, uint32(x)+16))
	b = *(*int32)(unsafe.Add(a, _consts[85]))
	if d != b {
		goto l
	}
	E = x
m:
	R = *(*int32)(unsafe.Add(a, uint32(E-8)))
	g = int32(int64(i) | int64(int32(1)<<(uint(R-1)%32)))
	goto d
l:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if O&1 != 0 {
		goto n
	}
	B = d
o:
	e = *(*int32)(unsafe.Add(a, uint32(B)+8))
	C = base.B2i32(e == b)
	if e == b {
		f = C
		goto c
	}
	if e != 0 {
		B = e
		goto o
	}
	f = C
c:
	D = f
p:
	if D == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	E = Q
	goto m
n:
	y = *(*int32)(unsafe.Add(a, uint32(d)+272))
	if y == 0 {
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+288))
	j = P
	k = y - 1
r:
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	A = base.B2i32(z == b)
	if z == b {
		f = A
		goto c
	}
	if k != 0 {
		j = j + 4
		k = k - 1
		goto r
	}
	f = A
	goto c
q:
	D = 0
	goto p
}
func Fn7822(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, u, e, v, f, g, w, x, c, y, z, A, B, h, i, j int32
	var k, l, n, o, C, p, q, D, b, r, E, F, G, H, s int32
	var t int64
	d = 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != d {
		goto c
	}
	g = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 9 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if h != 0 {
		goto f
	}
	i = 9
g:
	if h != 0 {
		goto h
	}
	j = 14
i:
	k = j
	l = i
	n = g
	o = 1
j:
	Fn9530(m, l, o, 0, k, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return
b:
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	q = 0
	D = m.G0
	b = D - 32
	m.G0 = b
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	r = 8
	E = Fn9243(m, p, r, q, b+r)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto k
	}
	Fn9221(m, p, 8632463, 2, 1, 56, 8632423, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	s = q
l:
	m.G0 = b + 32
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	return
c:
	e = 1
	Fn9529(m, e, e)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		f = 0
		k = f
		l = d
		n = 0
		o = f
		goto j
	}
a:
	return
d:
	x = *(*int32)(unsafe.Add(a, _consts[14]))
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x == y {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[15]))
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if z == A {
		goto b
	}
	Fn9537(m, 1, 8869335, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto e
f:
	i = 1
	goto g
h:
	j = 0
	goto i
k:
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	s = G
	goto l
}
func Fn7828(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, x, k, y, e, z, A, l, n, B, o, p, q, r, C int32
	var f, c, b, D, s, d, t, g, u, E, h, F, v, G, H, w int32
	i = 0
	j = 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != j {
		goto c
	}
	e = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 6 {
		goto d
	}
	l = 1
	n = Fn9547(m, e, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if n != 0 {
		f = n
		goto b
	}
	o = e
	p = 9
	q = l
	r = 4
e:
	Fn9530(m, p, q, 0, r, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b = Fn9493(m, c, 2, 24)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	s = c << 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	if c != 0 {
		goto f
	}
g:
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(b+16+s))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if H&64 != 0 {
		goto h
	}
	w = 262
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	return
c:
	k = 1
	Fn9529(m, k, k)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		o = i
		p = j
		q = i
		r = 0
		goto e
	}
a:
	return
d:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	f = A
	goto b
f:
	d = b + 17
	t = c
	g = f + 16
j:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(u&15)+uint32(_consts[86]))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(E)
	h = 1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u)>>4))+uint32(_consts[86]))))
	*(*uint8)(unsafe.Add(a, uint32(d-h))) = uint8(F)
	v = t - h
	if v != 0 {
		d = d + 2
		t = v
		g = g + h
		goto j
	}
	goto g
h:
	w = 6
	goto i
}
func Fn8066(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, z, b, j, k, A, f, B, C, l, n, D, o, g, E, F int32
	var p, G, H, q, r, s, t, u, v, w, I, c, h, J, K, i int32
	var L, N, x, y, d, O, P, Q, R, S, T, U int32
	e = 0
	z = m.G0
	b = z - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(j-3) <= 4294967293 {
		goto f
	}
	f = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 6 {
		goto g
	}
	l = 1
	n = Fn9547(m, f, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if n != 0 {
		o = n
		goto e
	}
	q = f
	r = l
	s = 4
h:
	t = 9
	u = q
	v = s
	w = r
i:
	Fn9530(m, t, w, 0, v, u)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	if l0 == 0 {
		goto d
	}
	c = l0
j:
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if J == 8 {
		goto k
	}
	if h != 0 {
		y = h
		goto l
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i != 0 {
		goto m
	}
n:
	x = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if x != 0 {
		c = x
		goto j
	}
d:
	y = 0
l:
	d = y
o:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if O&64 != 0 {
		goto p
	}
	R = Fn9570(m, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == -1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn8067(m, l1, o, T, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
f:
	k = 1
	Fn9529(m, k, 2)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		t = k
		u = e
		v = 0
		w = e
		goto i
	}
a:
	return
e:
	if j == 1 {
		goto c
	}
	g = l0 - -64
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if E == 4 {
		goto q
	}
	p = 2
	G = Fn9553(m, g, b+12, p)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto c
	}
	q = g
	r = p
	s = 0
	goto h
g:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	o = C
	goto e
q:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	goto c
k:
	K = *(*int32)(unsafe.Add(a, uint32(h)+16))
	d = K
	goto o
m:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if L != 1 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if N != 0 {
		goto d
	}
	goto n
p:
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 16
	Fn11878(m, 0, 8563841, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8295(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, r, c, i, j, s, e, t, u, v, w, x, d, k, y, z int32
	var A, g, l, h, B, n, C, o, D, E, F, G, p, H, I, J int32
	var q, b int32
	_ = s
	f = 23096680
	r = m.G0
	c = r - 16
	m.G0 = c
	i = 2
	if l0 == 0 {
		b = i
		goto a
	}
	j = 0
	if base.B2i32(l1 == j) == base.B2i32(l2 != j) {
		b = i
		goto a
	}
	s = 23096680
	e = 0
	t = *(*int32)(unsafe.Add(a, _consts[87]))
	if t == 0 {
		d = e
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[88]))
	if u == 0 {
		d = e
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[89]))
	if v == 0 {
		d = e
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[90]))
	if w == 0 {
		d = e
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[91]))
	d = base.B2i32(x != 0)
b:
	if d != 1 {
		goto g
	}
	if l1 == 0 {
		goto d
	}
	if l0 == 0 {
		goto h
	}
	k = 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y != 0 {
		g = k
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if z != 0 {
		g = k
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	g = base.B2i32(A != 0)
e:
	l = g
i:
	if l == 0 {
		goto j
	}
	if l2 == 0 {
		goto k
	}
	if uint32(l2) <= uint32(l1) {
		goto d
	}
	h = l1
l:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if 10 <= uint32((B-48)&255) {
		b = 1
		goto a
	}
	n = h + 1
	if n != l2 {
		h = n
		goto l
	}
d:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if C != 1 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if o == D {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, _consts[91]))
	m.T0[E].(func(*base.Module, int32, int32))(m, f, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 0
	if l1 == 0 {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if G == 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	I = Fn8233(m, l0+40, c+8, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	if I != 0 {
		goto p
	}
	q = 3
q:
	b = q
a:
	m.G0 = c + 16
	return b
g:
	b = 10
	goto a
h:
	l = 0
	goto i
j:
	b = 13
	goto a
k:
	b = 1
	goto a
c:
	return 0
m:
	b = 0
	goto a
n:
	p = Fn8263(m, l0, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	if p != 0 {
		b = p
		goto a
	}
	goto o
p:
	q = 0
	goto q
}
func Fn8384(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, b, w, x, y, z, d, f, i, g, A, o, p, e, q, h int32
	var B, j, k, r, s, l, t, n, c, u int32
	_ = B
	v = m.G0
	b = v - 16
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	x = Fn9565(m, w, 8720096, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	if x != -1 {
		goto e
	}
f:
	m.G0 = b + 16
	return
d:
	return
e:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(z-16)))
	if d != 0 {
		goto g
	}
b:
	u = 2
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	goto f
g:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = -1
	if d == 0 {
		c = i
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if g == 0 {
		c = i
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if A != 1 {
		c = i
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = o
	p = g + 48
	e = o
i:
	q = e + 1
	h = *(*int32)(unsafe.Add(a, uint32(p)))
	B = base.B2i32(f <= e)
	if f <= e {
		goto j
	}
	if h != 0 {
		p = h
		e = q
		goto i
	}
j:
	if h != 0 {
		n = h
		goto c
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(g)+44))
	if k == j {
		c = j
		goto a
	}
	if f <= e {
		n = k
		goto c
	}
	r = k
	s = f - q + 1
k:
	l = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if l == 0 {
		c = j
		goto a
	}
	t = s - 1
	if t != 0 {
		r = l
		s = t
		goto k
	}
	n = l
c:
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = n
	c = 1
a:
	if c == 1 {
		u = 3
		goto h
	}
	goto b
	goto b
}
func Fn8488(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, r, s, t, u, e, v, f, g, d, w, c, x int32
	var y, h, z, i, A, B, C, j, k, l int32
	var n int64
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	q = Fn9565(m, p, 8702519, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, _consts[92]))
	e = Fn11510(m, t, 8395300, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f <= 0 {
		goto c
	}
	d = f
d:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if w == 0 {
		goto e
	}
	c = Fn9493(m, 1, d, 24)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	h = c + 16
	n = Fn27646(m, y, h, base.I64_extend_i32_u(d))
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if 0 < n {
		goto f
	}
	Fn9443(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[82]))
	j = C
	k = 6
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	l = k
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
b:
	m.G0 = b + 16
	return
a:
	return
c:
	g = 1024
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	d = g
	goto d
e:
	l = 2
	goto h
f:
	i = base.I32_wrap_i64(n)
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(h+i))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	j = c
	k = 262
	goto g
}
func Fn8523(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, b, y, z, A, B, i, c, C, D, r, E, F, G, H, I int32
	var s, j, k, J, t, K, g, h, L, N, u, l, d, n, f, O int32
	var o, P, v, w, p, e int32
	var q int64
	x = m.G0
	b = x - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 40
	z = Fn9565(m, y, 8702539, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == -1 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(B-32)))
	if i != 0 {
		goto f
	}
g:
	Fn11882(m, 8491047, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
h:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(i)+14)))
	if D == 1 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if F == 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+40))
	q = Fn27660(m, c, H, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if 0 <= q {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	if c != 0 {
		goto h
	}
	goto g
i:
	r = 0
	Fn11878(m, r, 8917025, r)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
j:
	Fn9543(m, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
k:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	k = 0
	J = Fn27608(m, c, q, k, k)
	a = m.M
	if J == k {
		p = -1
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if t&2 != 0 {
		goto n
	}
	if t&8 != 0 {
		goto o
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+64))
	g = K + base.I32_wrap_i64(q)<<4
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)+68))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	u = L
	l = N
q:
	d = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if base.B2i32(s == l)&base.B2i32(j == u) == 0 {
		goto r
	}
	o = 0
	if d == o {
		p = o
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	v = P & -17
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = j
	*(*uint8)(unsafe.Add(a, uint32(d+9))) = uint8(l)
	p = o
d:
	e = p
c:
	if 0 <= e {
		goto m
	}
	goto l
n:
	Fn27619(m, c+8, 25, 0)
	a = m.M
	e = -1
	goto c
o:
	Fn27619(m, c+8, 34, 0)
	a = m.M
	e = -1
	goto c
p:
	u = -2118778880
	l = 3
	goto q
r:
	if d != 0 {
		f = d
		goto e
	}
	n = Fn27602(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	if n != 0 {
		f = n
		goto e
	}
	Fn27619(m, c+8, 14, 0)
	a = m.M
	e = -1
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = j
	*(*uint8)(unsafe.Add(a, uint32(f+9))) = uint8(s)
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = O | 16
	e = 0
	goto c
s:
	Fn27604(m, d)
	a = m.M
	w = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = w
	e = w
	goto c
}
func Fn8528(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, q, b, r, s, t, u, j, e, v, w, x, k, l, f, y int32
	var g, n, z, o, A, h, c, d, B, p, C int32
	var D, E int64
	i = 0
	q = m.G0
	b = q - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 92
	s = Fn9565(m, r, 8702573, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(u-32)))
	if j != 0 {
		goto d
	}
e:
	Fn11882(m, 8491047, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.G0 = b + 96
	return
a:
	return
f:
	D = int64(*(*int32)(unsafe.Add(a, uint32(b)+92)))
	w = Fn27731(m, e, D, 0, b+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto g
	}
	E = int64(*(*int32)(unsafe.Add(a, uint32(b)+92)))
	k = b + 84
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	f = 0
	y = m.G0
	g = y - 16
	m.G0 = g
	n = Fn27608(m, e, E, l, f)
	a = m.M
	if n == f {
		h = f
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(n)+56))
	o = Fn27738(m, z, g+12, l, e+8)
	a = m.M
	if o == 0 {
		h = f
		goto c
	}
	if k != 0 {
		goto h
	}
i:
	h = o
c:
	m.G0 = g + 16
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d = Fn9490(m, c&-8+24)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	p = d + 16
	if c != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(c+p))) = uint8(C)
	goto b
d:
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	if e != 0 {
		goto f
	}
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	A = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = A
	goto i
j:
	base.MemoryCopy(m, p, h, c)
	goto k
}
func Fn8620(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, l, n, o, p, q, r, s, t, e, u, v, w, f, b, x int32
	var c, y, g, z, h, A, i, B, C, D, j, k, E int32
	var F, G int64
	_ = C
	d = 0
	l = m.G0
	m.G0 = l - 32
	n = m.G0
	if n < d {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+704))
	if o != 0 {
		goto f
	}
	j = d
g:
	k = j
h:
	E = m.G0
	m.G0 = E + 32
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
	e = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	u = *(*int32)(unsafe.Add(a, uint32(e)+556))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m.T0[v].(func(*base.Module, int32, int32, int32, int32))(m, e, 2014, 9210829, 8424017)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = 0
	goto h
k:
	f = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if f != 1 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, _consts[94]))
	if b == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if x == 26 {
		goto b
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F + 1
b:
	if f == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	if c == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y == 26 {
		goto c
	}
	G = *(*int64)(unsafe.Add(a, uint32(c)+216))
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = G + 1
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+704))
	z = *(*int32)(unsafe.Add(a, uint32(g)+44))
	h = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, g, l0, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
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
	B = *(*int32)(unsafe.Add(a, uint32(i)+108))
	C = m.T0[B].(func(*base.Module, int32, int32) int32)(m, i, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn9156(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, l, n, g, o, p, h, q, e, b, r, s, t, u, v, i int32
	var j, w, c, x, y, k, z, d int32
	var A int64
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = 3
	if l0 == f {
		d = f
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if l != 7 {
		d = f
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = Fn11258(m, n, 8852814, 15)
	a = m.M
	if g == 0 {
		d = f
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if o == 6 {
		goto e
	}
	h = Fn11655(m, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	e = h
	b = h
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch r - 5 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	case 3:
		goto i
	}
c:
	j = 0
	Fn8929(m, j, 2, 9274503, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	c = -1
d:
	if e == 0 {
		d = c
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if x&64 != 0 {
		d = c
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	k = y - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if k != 0 {
		d = c
		goto a
	}
	Fn9443(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	d = c
a:
	return d
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b+20))))
	if u^1769108595|(v^29795) != 0 {
		goto c
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	c = i
	goto d
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b+20))))
	if s^1702061426|(t^116) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	c = 0
	goto d
i:
	A = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if A != 7311156825135870576 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 3
	c = 0
	goto d
e:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	e = f
	b = p
	goto f
b:
	return 0
}
func Fn9241(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, h, f, c, i, j, k, l, n, d, o, p, e, q, g, r int32
	var s int32
	b = Fn9502(m, l1&-8+24)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	f = b + 16
	c = Fn9240(m, l0, f, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(c+f))) = uint8(k)
	if uint32(int32(uint32(l1)>>1)) <= uint32(c) {
		goto e
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if l&64 != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n != 1 {
		goto b
	}
	d = Fn9495(m, b, 1, c, 24)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
		p = *(*int32)(unsafe.Add(a, uint32(d)+4))
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = p & -513
		return d
	}
a:
	return 0
c:
	return 0
d:
	Fn9443(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
e:
	return b
b:
	e = Fn9490(m, c&2147483640+24)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	g = c + 1
	if g != 0 {
		goto f
	}
g:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if r&64 == 0 {
		goto h
	}
i:
	return e
f:
	base.MemoryCopy(m, e+16, f, g)
	goto g
h:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s - 1
	goto i
}
func Fn9359(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, t, u, e, g, v, f, h, i, w, b, x, j, k, l, n int32
	var y, z, A, o, B, C, p, c, D, q, r, E, F, G, s int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = *(*int32)(unsafe.Add(a, uint32(u+l2*56)+24))
	g = t + e<<2
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if l1 != v {
		goto b
	}
	b = e
c:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = x + int32(uint32(b)>>3)&536870908
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if int32(uint32(k)>>(uint(b)%32))&1 != 0 {
		goto a
	}
	l = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = int32(int64(k) | int64(l<<(uint(b)%32)))
	n = int32(uint32(l2)>>5) << 2
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = *(*int32)(unsafe.Add(a, uint32(n+y)))
	if int32(uint32(z)>>(uint(l2)%32))&l == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+32))
	p = *(*int32)(unsafe.Add(a, uint32(C+l2<<2)))
	if p == 0 {
		goto a
	}
	c = p
e:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(c)+44))
	r = D + int32(uint32(q)>>3)&536870908
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = E & base.I32_rotl(int32(-2), q)
	F = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.T0[F].(func(*base.Module, int32, int32))(m, l0, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if s != 0 {
		c = s
		goto e
	}
a:
	return
b:
	f = g + 4
	h = e
g:
	i = h + 1
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if l1 != w {
		f = f + 4
		h = i
		goto g
	}
	b = i
	goto c
d:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = A + n
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = int32(int64(B) | int64(int32(1)<<(uint(l2)%32)))
	return
f:
	return
}
func Fn9389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var f, g, h, i, j, k, d, l, n, o, p, b, a, q, r, e int32
	var c, s int32
	f = 0
	if l2&1023 == f {
		e = l2
		c = f
	} else {
		g = l2<<1&2 | l2
		if l0&538968071 != 0 {
			h = 6291456
		} else {
			h = 4194304
		}
		if l0&12582912 != 0 {
			i = h
		} else {
			i = 6291456
		}
		if l3 == 0 {
			e = g
			c = i
		} else {
			if l1&572 != 0 {
				if l0&538968071 != 0 {
					j = 6291456
				} else {
					j = 4194304
				}
				if l0&12582912 != 0 {
					k = j
				} else {
					k = 6291456
				}
				d = k
			} else {
				d = 0
			}
			if l1&64 == 0 {
				b = d
			} else {
				l = d | 8388608
				if l3 == 1 {
					b = l
				} else {
					if l0&7 != 0 {
						n = 10485760
					} else {
						n = l
					}
					if l0&538968064 != 0 {
						o = 6291456
					} else {
						o = 4194304
					}
					if l0&12582912 != 0 {
						p = o
					} else {
						p = 6291456
					}
					b = n | p
				}
			}
			if l1&3 != 0 {
				a = b | 8388608
			} else {
				a = b
			}
			if a&8388608 != 0 {
				q = a | 4194304
			} else {
				q = a
			}
			if l0&2097152 != 0 {
				r = q
			} else {
				r = a
			}
			e = g
			c = r
		}
	}
	if c&14680064 != 0 {
		s = e << 10 & 1046528
	} else {
		s = 0
	}
	return c | s
}
func Fn9392(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, k, b, l, n, c, h, o, e, p, i, q, f, r, j, s int32
	var t, u, v, w, x, y, z, g int32
	var A int64
	d = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	l = Fn9391(m, l0, l1, l2, 1, b+4)
	a = m.M
	if l == d {
		g = d
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	c = n + l2*24
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if h&1 == 0 {
		goto e
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if e != 0 {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if p != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if q <= i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
b:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	if f != 0 {
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if r != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j <= s {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
c:
	if e != 0 {
		goto f
	}
g:
	if f != 0 {
		goto h
	}
i:
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t != u {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if v != w {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if x != e {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if y == f {
		g = d
		goto d
	}
a:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = A
	g = 1
d:
	m.G0 = b + 16
	return g
e:
	o = h | 1
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(o)
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -2147483648
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2147483647
	goto i
}
func Fn9558(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, n, c, o, h, i, j, p, f, q, r, b, s, t, k, u int32
	var v, l, w, x, y, z, g, d int32
	var A int64
	e = 0
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, _consts[50]))
	h = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if h == e {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if i == 0 {
		goto e
	}
	j = 0
	p = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if p < j {
		d = j
		goto a
	}
e:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if uint32(f) <= 2 {
		goto f
	}
	switch f - 3 {
	case 0:
		g = 1
		goto c
	default:
		d = 0
	case 5:
		goto g
	}
a:
	m.G0 = c + 16
	return d
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0
	d = 1
	goto a
f:
	if f != 1 {
		g = e
		goto c
	}
	q = Fn9549(m, 8493967, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == 0 {
		d = 0
		goto a
	}
	g = e
	goto c
b:
	return 0
g:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	t = *(*int32)(unsafe.Add(a, uint32(s)+72))
	k = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, b, c, 6)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if k == 0 {
		goto h
	}
i:
	d = base.B2i32(k == 0)
	goto a
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	l = v - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if x&-1008 != 0 {
		goto d
	}
	Fn11215(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
d:
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0
	goto i
j:
	Fn11600(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn9886(m *base.Module, l0 int32) {
	a := m.M
	var d, i, j, e, k, b, f, l, n, g, o, p, c, q, r, s int32
	var t, u, v, w, h, x, y, z, A int32
	_ = q
	d = 0
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < d {
		goto e
	}
	if l0 == 0 {
		goto a
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	switch e - 68 {
	case 0:
		goto f
	case 1, 2:
		goto d
	case 3:
		goto g
	default:
	}
	if e != 132 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k == 0 {
		goto a
	}
	b = l0 + 12
	f = d
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9886(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	g = f + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(g) < uint32(o) {
		b = b + 4
		f = g
		goto h
	}
a:
	A = m.G0
	m.G0 = A + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if h == 281 {
		goto a
	}
	if h == 542 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if x != 1 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if y&1 != 0 {
		goto a
	}
	Fn11874(m, 64, 8388734, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn9888(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto c
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, _consts[97])) = t
	Fn9887(m, 0, l0, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, _consts[97])) = v
	goto c
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, _consts[97])) = p
	c = 0
	q = Fn9883(m, c, l0, c, c, -1)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		*(*int32)(unsafe.Add(a, _consts[97])) = s
		goto c
	}
b:
	return
}
func Fn9901(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, p, A, q, r, c, B, f, d, e, C, g, D, h, i int32
	var j, s, t, u, k, v, l, w, x, y, z, E, F, G, H, I int32
	var J, n int32
	o = 0
	b = *(*int32)(unsafe.Add(a, _consts[98]))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if p == o {
		goto d
	}
	r = p
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if 0 < c {
		goto f
	}
g:
	x = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	y = *(*int32)(unsafe.Add(a, _consts[99]))
	if uint32(y) < uint32(x) {
		goto h
	}
i:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if H&64 == 0 {
		goto j
	}
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(J+c<<2))) = l0
	n = c
a:
	return n<<4 + 48
d:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = Fn11775(m, l0+16, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	r = q
	goto e
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = B
	d = o
l:
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if C != r {
		goto b
	}
	if l0 == e {
		goto m
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g != D {
		goto b
	}
	h = 0
	if g == h {
		l = h
		goto c
	}
	i = e + 16
	j = l0 + 16
	s = g
n:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if t == u {
		goto o
	}
	l = t - u
c:
	if l == 0 {
		n = d
		goto a
	}
b:
	w = d + 1
	if c != w {
		f = f + 4
		d = w
		goto l
	}
	goto g
m:
	n = d
	goto a
o:
	k = 1
	v = s - k
	if v != 0 {
		i = i + k
		j = j + k
		s = v
		goto n
	}
	l = h
	goto c
h:
	z = y + 16
	*(*int32)(unsafe.Add(a, _consts[99])) = z
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	F = Fn9491(m, E, z<<2)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
		goto i
	}
	return 0
j:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = I + 1
	goto k
}
func Fn9953(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, g, h, i, j, k, l, n, d, o, p, q, r, s int32
	var b int32
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l1 == 4 {
		goto d
	}
	d = 0
	if e|32 != 102 {
		b = d
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if o|32 != 97 {
		b = d
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if p|32 != 108 {
		b = d
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if q|32 != 115 {
		b = d
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if r|32 != 101 {
		b = d
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[100]))
	b = s
a:
	return b
d:
	c = 0
	switch e - 78 {
	case 0, 32:
		goto e
	default:
		b = c
		goto a
	case 6, 38:
	}
b:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if j|32 != 114 {
		b = c
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if k|32 != 117 {
		b = c
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if l|32 != 101 {
		b = c
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[101]))
	return n
e:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if f|32 != 117 {
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if g|32 != 108 {
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if h|32 == 108 {
		i = *(*int32)(unsafe.Add(a, _consts[102]))
		return i
	}
c:
	if e != 84 {
		b = c
		goto a
	}
	goto b
	goto b
}
func Fn10040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, c, d, p, e, f, q, g, r int32
	var s int32
	var t, u int64
	h = m.G0
	b = h - 144
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 48
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b + 128
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b + 16
	l = Fn10037(m, b+80, b+60)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	if o != 0 {
		goto b
	}
	c = 9357320
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d != 0 {
		goto c
	}
	e = c
	f = c
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q + g
	Fn11874(m, g, 8558864, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn11805(m, b+128)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		m.G0 = b + 144
		return
	}
a:
	return
c:
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = 9159636
	f = p + 16
	goto d
}
func Fn10144(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, r, c, g, h, s, t, d, i, j, k, l, n, u, v int32
	var o, w, x int32
	var y, z, A, B, e, f float64
	var p int64
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + r
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g != 4 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h != 4 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = l0 + t
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	p = base.I64_extend_i32_s(i) * base.I64_extend_i32_s(j)
	k = base.I32_wrap_i64(p)
	if base.I32_wrap_i64(int64(uint64(p)>>32)) != k>>31 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	l = 4
f:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	return l1 + 28
a:
	w = Fn10142(m, l0, l1, c, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto g
	}
	return w
b:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + v
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_mul(e, f)
	return l1 + 28
h:
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n != 5 {
		goto i
	}
	A = *(*float64)(unsafe.Add(a, uint32(c)))
	B = *(*float64)(unsafe.Add(a, uint32(b)))
	e = A
	f = B
	goto b
c:
	if g == 5 {
		goto h
	}
	goto a
d:
	if h != 5 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*float64)(unsafe.Add(a, uint32(b)))
	e = base.F64_convert_i32_s(s)
	f = y
	goto b
e:
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_mul(base.F64_convert_i32_s(i), base.F64_convert_i32_s(j))
	l = 5
	goto f
i:
	if n != 4 {
		goto a
	}
	z = *(*float64)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	e = z
	f = base.F64_convert_i32_s(u)
	goto b
g:
	return 0
}
func Fn10359(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, i, j, q, r, e, k, b, s, f, l, t, u, v, c int32
	var w, x, y, z, d, A, g, B, C, h, n, D, E, F int32
	_ = y
	o = m.G0
	m.G0 = o - 32
	p = m.G0
	if p < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + i
	q = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if q == 0 {
		goto e
	}
	e = j
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + k
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch s {
	case 0:
		goto g
	default:
		c = b
	case 10:
		goto h
	}
b:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w<<2)+uint32(_consts[103])))
	y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, c, c, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = c
i:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if A == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + C
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	if n&65280 == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = D + 1
c:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = m.G0
	m.G0 = F + 32
	return E + 28
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10105(m, i, l0)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		e = 25638056
		goto f
	}
a:
	return 0
g:
	Fn10105(m, k, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	c = b
	goto b
h:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	l = f + 8
	t = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if t == 0 {
		c = l
		goto b
	}
	Fn10354(m, f, e, l1, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = l
	goto i
}
func Fn10575(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, c, r, s, f, g, h, t, i, j, u, k, l, v, w int32
	var x, n, b, y, z, A, B, C, D, E, o, p, F, G, H, e int32
	var I int64
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if r == 7 {
		goto d
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if i == 10 {
		goto e
	}
	k = c
	l = i
f:
	switch l&255 - 2 {
	case 0:
		goto g
	case 1:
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
	case 16:
		goto t
	case 17:
		goto u
	default:
		n = 8710982
	}
v:
	b = n
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	Fn11872(m, 2, 8679651, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+z)+8)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+A)+12)) = -1
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	if B != 0 {
		goto w
	}
	D = 25493620
	E = *(*int32)(unsafe.Add(a, _consts[104]))
	o = E - 1
	*(*int32)(unsafe.Add(a, _consts[104])) = o
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == 0 {
		goto x
	}
y:
	F = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if F != 1 {
		e = p
		goto b
	}
	G = Fn10127(m, l0, p)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	e = G
b:
	m.G0 = d + 16
	return e
d:
	I = *(*int64)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = l0 + s
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(f))) = I
	if g&65280 != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	e = l1 + 28
	goto b
z:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = t + 1
	goto A
t:
	n = 8705109
	goto v
h:
	b = 8780740
	goto a
g:
	b = 8800673
	goto a
o:
	base.Wasm_trap_unreachable()
	for {
	}
u:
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
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	b = x + 16
	goto a
e:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	k = j + 8
	l = u
	goto f
c:
	return 0
w:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = C
	goto b
x:
	*(*int32)(unsafe.Add(a, _consts[104])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto y
}
func Fn10748(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, d, l, n, o, p, b, q, r, e, s, h, t, i, u, v int32
	var w, x, f, y, z, c, A, B, j, C, D, g int32
	var E, F int64
	k = m.G0
	d = k - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = Fn10124(m, l0+4, n, d+12, o+p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + x
	E = *(*int64)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if z == 10 {
		g = l1 + 28
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = Fn9465(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 111669149697
	F = *(*int64)(unsafe.Add(a, uint32(b)))
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	Fn11872(m, 8, 8871703, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = D + 28
b:
	m.G0 = d + 16
	return g
a:
	return 0
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if s == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = t - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn11804(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = w
	goto b
}
func Fn10808(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, c, i, p, q, r, s, b, t, u, v, d, e, w, j, k int32
	var x, l, y, z, A, B, f, g, C, n, D, h int32
	o = m.G0
	c = o - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = l0 + 4
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = Fn10124(m, i, q, c+12, r+s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if b == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	d = *(*int32)(unsafe.Add(a, uint32(v)+12))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) <= 12 {
		goto e
	}
	j = e - 1
	k = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(k) <= uint32(j) {
		goto f
	}
	l = j
g:
	y = *(*int32)(unsafe.Add(a, uint32(d)+28))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+l*20)+11)))
	if z&2 == 0 {
		goto a
	}
h:
	A = Fn10809(m, l0, l1, e, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	h = A
c:
	m.G0 = c + 16
	return h
b:
	return 0
d:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = u
	goto c
a:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if n&65280 != 0 {
		goto i
	}
j:
	h = l1 + 28
	goto c
e:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if int32(uint32(w)>>(uint(e<<1)%32))&64 != 0 {
		goto h
	}
	goto a
f:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if x&64 == 0 {
		goto a
	}
	l = k
	goto g
i:
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = D + 1
	goto j
}
func Fn10830(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, r, s, t, h, u, v, i, b, d, j, w, x int32
	var y, k, l, z, A, B, n, o, C, p, q, D, E int32
	_, _ = x, A
	c = 1
	e = 2
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if int32(uint32(f)>>(uint(r)%32))&c == 0 {
		b = c
		d = e
		goto a
	}
	if f == 512 {
		goto c
	}
d:
	b = 0
	d = 3
a:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if j != 18 {
		goto e
	}
	if b == 0 {
		goto f
	}
	x = 25493620
	y = *(*int32)(unsafe.Add(a, _consts[104]))
	k = y - 1
	*(*int32)(unsafe.Add(a, _consts[104])) = k
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if k == 0 {
		goto g
	}
h:
	z = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if z != 1 {
		p = l
		goto b
	}
	q = l
i:
	D = Fn10127(m, l0, q)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto j
	}
	return D
c:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	h = Fn11333(m, 25642860, t)
	a = m.M
	if h == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	i = v
l:
	if i == 0 {
		b = c
		d = e
		goto a
	}
	goto d
k:
	i = 0
	goto l
b:
	return p
m:
	if b != 0 {
		goto n
	}
	A = 25493620
	B = *(*int32)(unsafe.Add(a, _consts[104]))
	n = B - 1
	*(*int32)(unsafe.Add(a, _consts[104])) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if n == 0 {
		goto o
	}
p:
	C = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if C == 1 {
		q = o
		goto i
	}
	p = o
	goto b
e:
	if j == 34 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+w)+8)) = d
	return l1 + 28
f:
	return l1 + 56
g:
	*(*int32)(unsafe.Add(a, _consts[104])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto h
n:
	return l1 + 56
o:
	*(*int32)(unsafe.Add(a, _consts[104])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto p
j:
	return 0
}
func Fn10900(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, k, l, n, o, p, b, d, q, r, s, e, f, t, u, v int32
	var g, h, w, i, j, x, y int32
	_, _ = r, u
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0+c)+8)))
	if k == 0 {
		goto b
	}
c:
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	if n != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b = p & 1
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if d != 18 {
		goto e
	}
	if b != 0 {
		goto f
	}
	r = 25493620
	s = *(*int32)(unsafe.Add(a, _consts[104]))
	e = s - 1
	*(*int32)(unsafe.Add(a, _consts[104])) = e
	f = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if e == 0 {
		goto g
	}
h:
	t = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if t != 1 {
		i = f
		goto a
	}
	j = f
i:
	x = Fn10127(m, l0, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto j
	}
	return x
b:
	Fn10105(m, c, l0)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto c
	}
j:
	return 0
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	return o
a:
	return i
k:
	if b == 0 {
		goto l
	}
	u = 25493620
	v = *(*int32)(unsafe.Add(a, _consts[104]))
	g = v - 1
	*(*int32)(unsafe.Add(a, _consts[104])) = g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if g == 0 {
		goto m
	}
n:
	w = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if w == 1 {
		j = h
		goto i
	}
	i = h
	goto a
e:
	if d == 34 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+q)+8)) = b | 2
	return l1 + 28
f:
	return l1 + 56
g:
	*(*int32)(unsafe.Add(a, _consts[104])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto h
l:
	return l1 + 56
m:
	*(*int32)(unsafe.Add(a, _consts[104])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto n
}
func Fn10945(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, k, l, n, o, p, q, c, d, r, f, s, t, e, u, g int32
	var v, h, w, x, y, i, z, A, B, j int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if k&2 != 0 {
		goto d
	}
	Fn11805(m, b+56)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn11805(m, b+72)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + q
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	if f&65280 != 0 {
		goto e
	}
f:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if u == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	h = v - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn11804(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if y != 4 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if i <= z {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i
c:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if A != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	return 1
d:
	l = Fn10932(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return l
	}
a:
	return 0
e:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = s + 1
	goto f
g:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + B
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 1
	goto h
}
func Fn11109(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, d, e, f, p, q, r, b, g, s, h, t, u, i, j, v int32
	var w, x, k, l, y, n, z, A, c int32
	_, _ = t, w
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
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if g != 18 {
		goto e
	}
	if b != 0 {
		goto f
	}
	t = 25493620
	u = *(*int32)(unsafe.Add(a, _consts[104]))
	i = u - 1
	*(*int32)(unsafe.Add(a, _consts[104])) = i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if i == 0 {
		goto g
	}
h:
	v = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if v == 1 {
		n = j
		goto c
	}
	c = j
d:
	return c
b:
	return 0
c:
	z = Fn10127(m, l0, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	c = z
	goto d
i:
	if b == 0 {
		goto j
	}
	w = 25493620
	x = *(*int32)(unsafe.Add(a, _consts[104]))
	k = x - 1
	*(*int32)(unsafe.Add(a, _consts[104])) = k
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if k == 0 {
		goto k
	}
l:
	y = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if y != 1 {
		c = l
		goto d
	}
	n = l
	goto c
e:
	if g == 34 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b != 0 {
		goto m
	}
	h = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l0+s)+8)) = h
	return l1 + 28
m:
	h = 3
	goto n
f:
	return l1 + 56
g:
	*(*int32)(unsafe.Add(a, _consts[104])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto h
j:
	return l1 + 56
k:
	*(*int32)(unsafe.Add(a, _consts[104])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto l
}
func Fn11110(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, d, e, p, f, q, r, s, b, g, t, h, u, v, i, j int32
	var w, x, y, k, l, z, n, A, B, c int32
	_, _ = u, x
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + o
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if e != q {
		b = 0
		goto a
	}
	if uint32(e) < 4 {
		b = 1
		goto a
	}
	r = Fn11691(m, d, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	b = r
a:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if g != 18 {
		goto e
	}
	if b != 0 {
		goto f
	}
	u = 25493620
	v = *(*int32)(unsafe.Add(a, _consts[104]))
	i = v - 1
	*(*int32)(unsafe.Add(a, _consts[104])) = i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if i == 0 {
		goto g
	}
h:
	w = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if w == 1 {
		n = j
		goto c
	}
	c = j
d:
	return c
b:
	return 0
c:
	A = Fn10127(m, l0, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	c = A
	goto d
i:
	if b == 0 {
		goto j
	}
	x = 25493620
	y = *(*int32)(unsafe.Add(a, _consts[104]))
	k = y - 1
	*(*int32)(unsafe.Add(a, _consts[104])) = k
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if k == 0 {
		goto k
	}
l:
	z = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if z != 1 {
		c = l
		goto d
	}
	n = l
	goto c
e:
	if g == 34 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b != 0 {
		goto m
	}
	h = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l0+t)+8)) = h
	return l1 + 28
m:
	h = 3
	goto n
f:
	return l1 + 56
g:
	*(*int32)(unsafe.Add(a, _consts[104])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto h
j:
	return l1 + 56
k:
	*(*int32)(unsafe.Add(a, _consts[104])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto l
}
func Fn11111(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, d, e, f, p, q, r, b, g, s, h, t, u, i, j, v int32
	var w, x, k, l, y, n, z, A, c int32
	_, _ = t, w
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
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if g != 18 {
		goto e
	}
	if b == 0 {
		goto f
	}
	t = 25493620
	u = *(*int32)(unsafe.Add(a, _consts[104]))
	i = u - 1
	*(*int32)(unsafe.Add(a, _consts[104])) = i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if i == 0 {
		goto g
	}
h:
	v = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if v == 1 {
		n = j
		goto c
	}
	c = j
d:
	return c
b:
	return 0
c:
	z = Fn10127(m, l0, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	c = z
	goto d
i:
	if b != 0 {
		goto j
	}
	w = 25493620
	x = *(*int32)(unsafe.Add(a, _consts[104]))
	k = x - 1
	*(*int32)(unsafe.Add(a, _consts[104])) = k
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if k == 0 {
		goto k
	}
l:
	y = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if y != 1 {
		c = l
		goto d
	}
	n = l
	goto c
e:
	if g == 34 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b != 0 {
		goto m
	}
	h = 3
n:
	*(*int32)(unsafe.Add(a, uint32(l0+s)+8)) = h
	return l1 + 28
m:
	h = 2
	goto n
f:
	return l1 + 56
g:
	*(*int32)(unsafe.Add(a, _consts[104])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto h
j:
	return l1 + 56
k:
	*(*int32)(unsafe.Add(a, _consts[104])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto l
}
func Fn11112(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, d, e, p, f, q, r, s, b, g, t, h, u, v, i, j int32
	var w, x, y, k, l, z, n, A, B, c int32
	_, _ = u, x
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + o
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if e != q {
		b = 0
		goto a
	}
	if uint32(e) < 4 {
		b = 1
		goto a
	}
	r = Fn11691(m, d, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	b = r
a:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if g != 18 {
		goto e
	}
	if b == 0 {
		goto f
	}
	u = 25493620
	v = *(*int32)(unsafe.Add(a, _consts[104]))
	i = v - 1
	*(*int32)(unsafe.Add(a, _consts[104])) = i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if i == 0 {
		goto g
	}
h:
	w = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if w == 1 {
		n = j
		goto c
	}
	c = j
d:
	return c
b:
	return 0
c:
	A = Fn10127(m, l0, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	c = A
	goto d
i:
	if b != 0 {
		goto j
	}
	x = 25493620
	y = *(*int32)(unsafe.Add(a, _consts[104]))
	k = y - 1
	*(*int32)(unsafe.Add(a, _consts[104])) = k
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if k == 0 {
		goto k
	}
l:
	z = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if z != 1 {
		c = l
		goto d
	}
	n = l
	goto c
e:
	if g == 34 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b != 0 {
		goto m
	}
	h = 3
n:
	*(*int32)(unsafe.Add(a, uint32(l0+t)+8)) = h
	return l1 + 28
m:
	h = 2
	goto n
f:
	return l1 + 56
g:
	*(*int32)(unsafe.Add(a, _consts[104])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto h
j:
	return l1 + 56
k:
	*(*int32)(unsafe.Add(a, _consts[104])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto l
}
func Fn11184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, c, d, g, b, e, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z int32
	f = m.G0
	c = f - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l2 != 0 {
		goto d
	}
	b = c
e:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if e&65280 != 0 {
		goto f
	}
g:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	if i&1 == 0 {
		goto h
	}
	Fn11704(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
i:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if l != 5 {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if n != 4 {
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if o&32 != 0 {
		goto b
	}
	p = Fn11183(m, l0, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
b:
	m.G0 = c + 16
	return
d:
	b = l2
	goto e
f:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = h + 1
	goto g
h:
	Fn11702(m, l1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto i
	}
a:
	return
c:
	r = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	t = Fn10072(m, l0, l1, int32(uint32(s)>>31))
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto j
	}
	if b != c {
		goto b
	}
	Fn11805(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
j:
	Fn11805(m, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto b
}
func Fn11254(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, s, t, u, v, w, x, i, j, c, k, l, n, f, y, z int32
	var A, d, B, g, o, p, q, C, h, r, D, e, E int32
	var F int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if t == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if u != 0 {
		goto a
	}
	Fn11235(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	x = w | 4
	*(*uint8)(unsafe.Add(a, uint32(b)+196)) = uint8(x)
a:
	i = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if i == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if j == 0 {
		goto f
	}
	f = j
g:
	y = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if y != 0 {
		d = f
		goto c
	}
	z = Fn11234(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = z
c:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	if B == 0 {
		goto h
	}
	g = d + 72
	o = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if o&65280 == 0 {
		e = g
		goto d
	}
	if o&255 == 10 {
		goto i
	}
	h = g
j:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
	e = h
d:
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	F = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = F
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	return
b:
	return
e:
	d = b
	goto c
f:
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
	goto g
l:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l)+140)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = n
	goto m
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return
i:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	q = p + 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p)+17)))
	if C == 0 {
		e = q
		goto d
	}
	h = q
	goto j
}
func Fn11284(m *base.Module, l0 int32) {
	a := m.M
	var G, H, s, t, u, b, d, v, w, I, e, f, x, J, K, L int32
	var N, y, z, A, c, g, B, C, O, h, i, D, P, Q, R, j int32
	var S, k, l, T, E, n, U, V, o, W, p, q, X, F, r, Y int32
	G = m.G0
	m.G0 = G - 32
	H = m.G0
	if H < 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, _consts[106]))
	t = s + l0*12
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if l0 != u {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = l0
	Y = m.G0
	m.G0 = Y + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b = u
h:
	d = b * 12
	v = s + d
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = b
	I = *(*int32)(unsafe.Add(a, _consts[106]))
	e = I + d
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 4294967293 < uint32(f-1) {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	if x == 255 {
		goto a
	}
	J = x - 1
	*(*uint8)(unsafe.Add(a, uint32(f)+10)) = uint8(J)
a:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b != K {
		goto i
	}
j:
	V = *(*int32)(unsafe.Add(a, _consts[107]))
	if V-1 == b {
		goto k
	}
l:
	if w != l0 {
		b = w
		goto h
	}
	goto g
i:
	L = m.G0
	m.G0 = L - 32
	N = m.G0
	if N < 0 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, _consts[106]))
	z = y + b*12
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if b != A {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = b
	U = m.G0
	m.G0 = U + 32
	goto j
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	c = A
p:
	g = c * 12
	B = y + g
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = c
	O = *(*int32)(unsafe.Add(a, _consts[106]))
	h = O + g
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if 4294967293 < uint32(i-1) {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(i)+10)))
	if D == 255 {
		goto b
	}
	P = D - 1
	*(*uint8)(unsafe.Add(a, uint32(i)+10)) = uint8(P)
b:
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if c != Q {
		goto q
	}
r:
	R = *(*int32)(unsafe.Add(a, _consts[107]))
	if R-1 == c {
		goto s
	}
t:
	if C != b {
		c = C
		goto p
	}
	goto o
q:
	Fn11284(m, c)
	a = m.M
	goto r
s:
	j = 0
	if c == j {
		n = j
		goto c
	}
	S = *(*int32)(unsafe.Add(a, _consts[106]))
	k = c
	l = S + g - 12
u:
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if T != 0 {
		goto v
	}
	E = k - 1
	if E != 0 {
		k = E
		l = l - 12
		goto u
	}
	n = j
c:
	*(*int32)(unsafe.Add(a, _consts[107])) = n
	goto t
v:
	n = k
	goto c
k:
	o = 0
	if b == o {
		r = o
		goto d
	}
	W = *(*int32)(unsafe.Add(a, _consts[106]))
	p = b
	q = W + d - 12
w:
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if X != 0 {
		goto x
	}
	F = p - 1
	if F != 0 {
		p = F
		q = q - 12
		goto w
	}
	r = o
d:
	*(*int32)(unsafe.Add(a, _consts[107])) = r
	goto l
x:
	r = p
	goto d
}
func Fn11513(m *base.Module, l0 int32) {
	a := m.M
	var k, t, d, b, u, v, h, w, f, x, y, z, l, A, n, B int32
	var o, p, g, C, D, q, i, j, E, r, F, c, G, H, I, J int32
	var K, e, L, s, N, O int32
	var P, Q int64
	_ = w
	k = 0
	t = m.G0
	d = t - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if u < k {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = v
	P = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	Q = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = Q
	w = 25642860
	f = *(*int32)(unsafe.Add(a, uint32(d)+20))
	x = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	if x&4 != 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, _consts[109]))
	B = *(*int32)(unsafe.Add(a, _consts[110]))
	o = *(*int32)(unsafe.Add(a, uint32(n+(B|f)<<2)))
	if o == -1 {
		i = h
		goto b
	}
	p = o
h:
	g = p + n
	C = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if C != f {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if D != 0 {
		goto d
	}
	j = g
e:
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	r = *(*int32)(unsafe.Add(a, uint32(E)))
	if r == 0 {
		goto c
	}
	m.T0[r].(func(*base.Module, int32))(m, d+8)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	c = *(*int32)(unsafe.Add(a, _consts[111]))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G != 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(b&-2097152)))
	if c == J {
		goto j
	}
	Fn9440(m, 8904480)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	j = i
	goto e
g:
	y = *(*int32)(unsafe.Add(a, _consts[112]))
	if uint32(f) < uint32(y) {
		goto k
	}
l:
	j = 0
	goto e
k:
	z = *(*int32)(unsafe.Add(a, _consts[109]))
	l = z + f<<4
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if A != 0 {
		i = l
		goto b
	}
	goto l
m:
	i = h
	goto b
d:
	q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if q != -1 {
		p = q
		goto h
	}
	goto m
a:
	return
f:
	m.G0 = d + 32
	return
i:
	H = *(*int32)(unsafe.Add(a, uint32(c)+212))
	m.T0[H].(func(*base.Module, int32))(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto f
n:
	Fn9440(m, 9239617)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K - 24
	e = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if b == e {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = 8
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L ^ (b + 20 ^ (int32(uint32((e^base.I32_rotr(e, int32(16)))&-16711936)>>(uint(s)%32)) ^ base.I32_rotr(e, s)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b
	goto f
}
func Fn11613(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, y, b, c, z, A, f, g, h, B, i, j, k, l, n, C int32
	var o, p, d, q, D, r, s, t, E, e, u, v, F, w, G, H int32
	var I int32
	x = m.G0
	m.G0 = x - 32
	y = m.G0
	if y < 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if c&1 != 0 {
		goto d
	}
	f = c
e:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if g == 1 {
		goto f
	}
	h = 25643192
g:
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	i = 2
	j = *(*int32)(unsafe.Add(a, _consts[113]))
	k = j << (uint(i) % 32)
	l = f + B<<(uint(i)%32) + k
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	switch n {
	case 0, 2:
		e = b
		u = g
		goto h
	default:
	}
	m.T0[n].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if j == 1 {
		goto b
	}
	o = 4
	p = k - o
	d = l + o
i:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == 0 {
		goto b
	}
	m.T0[q].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	r = 4
	s = p - r
	if s != 0 {
		p = s
		d = d + r
		goto i
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	e = t
	u = E
h:
	if u&255 == 1 {
		goto j
	}
	v = e + 60
k:
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	w = 4
	G = *(*int32)(unsafe.Add(a, uint32(e)+44))
	H = *(*int32)(unsafe.Add(a, uint32(l0+F<<(uint(w)%32)+G<<(uint(w)%32)+32)))
	*(*int32)(unsafe.Add(a, _consts[114])) = H
	I = m.G0
	m.G0 = I + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	z = *(*int32)(unsafe.Add(a, _consts[115]))
	A = *(*int32)(unsafe.Add(a, uint32(z+c)))
	f = A
	goto e
f:
	h = 25643196
	goto g
a:
	return
j:
	v = l0 + 28
	goto k
}
func Fn11618(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, e, f, h, i, j, c, d, k, l, n, o, p int32
	var b int64
	g = l1
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1)) = uint16(e)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(g)
	f = Fn9462(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	i = Fn9490(m, l2*28)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int32)(unsafe.Add(a, _consts[76]))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if k&64 == c {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = d
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+116)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+124)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+148)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+140)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+132)) = b
	n = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = n << 2
	o = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if o&1 != 0 {
		goto e
	}
b:
	return
a:
	return
c:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = l + 1
	goto d
e:
	Fn11528(m, 25641804, 8563, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn11821(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, F, k, G, l, n, H, o, p, q, r, I, J, g, b, s int32
	var K, L, N, t, O, u, P, v, w, c, Q, R, x, h, d, y int32
	var i, z, S, e, A, T, B, C, D, U, V, W, X, E, Y, f int32
	var Z int32
	_, _ = J, V
	j = 1
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F != j {
		goto h
	}
	n = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H == 8 {
		goto i
	}
	o = 18
	p = 9
	q = n
	r = 1
j:
	Fn9530(m, p, r, 0, o, q)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return
i:
	J = 25639232
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	b = int32(uint32(g) >> 3)
	s = 0
	K = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if K&4 != 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, _consts[118]))
	P = *(*int32)(unsafe.Add(a, _consts[119]))
	v = *(*int32)(unsafe.Add(a, uint32(u+(P|b)<<2)))
	if v == -1 {
		h = s
		goto b
	}
	w = v
l:
	c = w + u
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if Q != b {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if R != 0 {
		goto d
	}
	d = c
e:
	if d == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	i = y & -4
	switch y & 3 {
	case 0:
		f = i
		goto f
	default:
	case 2:
		goto m
	}
c:
	U = *(*int32)(unsafe.Add(a, _consts[120]))
	V = Fn9574(m, l1, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = X - 8
	*(*int32)(unsafe.Add(a, uint32(E))) = g
	Fn11818(m, g, E)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return
h:
	k = 1
	Fn9529(m, k, k)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		l = 0
		o = l
		p = j
		q = 0
		r = l
		goto j
	}
a:
	return
f:
	Z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Z + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + 8
	return
b:
	d = h
	goto e
k:
	L = *(*int32)(unsafe.Add(a, _consts[121]))
	if uint32(b) < uint32(L) {
		goto n
	}
o:
	d = 0
	goto e
n:
	N = *(*int32)(unsafe.Add(a, _consts[118]))
	t = N + b<<4
	O = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if O != 0 {
		h = t
		goto b
	}
	goto o
p:
	h = s
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x != -1 {
		w = x
		goto l
	}
	goto p
m:
	z = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if z == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)+16))
	e = S
	A = z * 24
q:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if T != 0 {
		goto r
	}
g:
	C = 24
	D = A - C
	if D != 0 {
		e = e + C
		A = D
		goto q
	}
	goto c
r:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if B&3 == 0 {
		f = B
		goto f
	}
	goto g
	goto g
}
func Fn11875(m *base.Module) {
	a := m.M
	var b int32
	*(*int32)(unsafe.Add(a, _consts[122])) = 0
	b = 1
	*(*uint8)(unsafe.Add(a, _consts[123])) = uint8(b)
	return
}
func Fn11915(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, t, f, i, j, u, d, k, a, l, n, v, w, o, c, p int32
	var x, q, e, g, r, s, y, z, A int32
	h = m.G0
	t = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if t == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	i = 58
	j = Fn28014(m, f, i)
	b = m.M
	u = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if u == i {
		goto c
	}
	d = 0
d:
	if d == 0 {
		goto a
	}
	k = d - f
	if k <= 0 {
		goto a
	}
	a = k
e:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(a+(f-1)))))
	if base.B2i32(l != 32)&base.B2i32(l != 9) == 0 {
		goto f
	}
	if 32768 <= uint32(a) {
		goto g
	}
	o = h - (a+16)&-16
	m.G0 = o
	c = o
h:
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	if a != 0 {
		goto i
	}
j:
	x = 0
	*(*uint8)(unsafe.Add(b, uint32(a+c))) = uint8(x)
	q = d + 1
	e = q
	g = q - p
k:
	r = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if base.B2i32(r != 32)&base.B2i32(r != 9) == 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	Fn9583(m, l1, c, a, e, y-g)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if uint32(a) < 32768 {
		goto a
	}
	Fn9443(m, c)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
a:
	m.G0 = h
	return
c:
	d = j
	goto d
f:
	n = 1
	if n < a {
		a = a - n
		goto e
	}
	goto a
g:
	v = Fn9490(m, a+1)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		c = v
		goto h
	}
b:
	return
i:
	base.MemoryCopy(m, c, p, a)
	goto j
l:
	s = 1
	e = e + s
	g = g + s
	goto k
}
func Fn11974(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, w, f, j, k, x, d, l, b, n, o, p, g, y, z, q int32
	var c, r, s, A, t, h, e, u, v, B, C, D int32
	i = m.G0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if w == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = 58
	k = Fn28014(m, f, j)
	a = m.M
	x = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if x == j {
		goto c
	}
	d = 0
d:
	if d == 0 {
		goto a
	}
	l = d - f
	if l == 0 {
		goto a
	}
	b = l + 1
e:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b+f-2))))
	if base.B2i32(n != 32)&base.B2i32(n != 9) == 0 {
		goto f
	}
	g = b - 1
	if 32769 <= uint32(b) {
		goto g
	}
	q = i - (b+15)&-16
	m.G0 = q
	c = q
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != 0 {
		goto i
	}
j:
	s = 1
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(b+c-s))) = uint8(A)
	t = d + s
	h = t - r
	e = t
k:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if base.B2i32(u != 32)&base.B2i32(u != 9) == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn9583(m, l1, c, g, e, B-h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if uint32(b) < 32769 {
		goto a
	}
	Fn9443(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
a:
	m.G0 = i
	return
c:
	d = k
	goto d
f:
	o = 1
	p = b - o
	if p != o {
		b = p
		goto e
	}
	goto a
g:
	y = Fn9490(m, b)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		c = y
		goto h
	}
b:
	return
i:
	base.MemoryCopy(m, c, r, g)
	goto j
l:
	v = 1
	h = h + v
	e = e + v
	goto k
}
func Fn12109(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, q, r, s, t, g, b, u, c, v, w, x, h, y, z, i int32
	var A, B, j, k, d, e, l, C, D, E, F, n, G, H, I, J int32
	var f, o int32
	_ = H
	p = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, uint32(l0+p<<2+68))) = l1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if q&8 == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[125]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+336))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	b = 0
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = Fn9728(m, l0+32, s, base.B2i32(g != b), base.B2i32(u != 2), b, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[125]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	y = Fn28022(m, h)
	a = m.M
	z = *(*int32)(unsafe.Add(a, _consts[126]))
	i = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, h, y, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = i
	B = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if B&64 != 0 {
		goto c
	}
	j = 262
d:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = j
b:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if k != 0 {
		goto e
	}
f:
	return
a:
	return
c:
	j = 6
	goto d
e:
	d = 0
	e = 12
	l = k
g:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C+e))))
	if D&8 != 0 {
		goto h
	}
	f = l
i:
	o = d + 1
	if uint32(o) < uint32(f) {
		d = o
		e = e + 16
		l = f
		goto g
	}
	goto f
h:
	E = *(*int32)(unsafe.Add(a, _consts[125]))
	F = *(*int32)(unsafe.Add(a, uint32(E)+328))
	n = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	H = Fn9728(m, l0+32, F, n, base.B2i32(G != 2), d+1, n)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	f = J
	goto i
}
func Fn12198(m *base.Module, l0 int32) {
	a := m.M
	var i, c, d, j, k, l, n, e, o, b, p, f, q, r, s, g int32
	var t, u, v, h, w, x, y, z, A, B, C, D, E, F, G int32
	_ = F
	i = m.G0
	c = i - 16
	m.G0 = c
	if l0 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[127]))))
	if j != 0 {
		goto f
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[129]))) = e
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[130]))))
	if o == e {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[131])))
	if b == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p != l0+5012 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+3148))
	if f != 0 {
		goto g
	}
h:
	g = *(*int32)(unsafe.Add(a, uint32(b)+3152))
	if g != 0 {
		goto i
	}
j:
	h = *(*int32)(unsafe.Add(a, uint32(b)+3156))
	if h != 0 {
		goto k
	}
d:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[132])))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[131])))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[133])))
	m.T0[B].(func(*base.Module, int32, int32))(m, z, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	Fn28045(m, l0)
	a = m.M
e:
	D = *(*int32)(unsafe.Add(a, _consts[128]))
	if d == D {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[134]))
	if d == E {
		goto b
	}
	F = Fn27952(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
f:
	Fn12195(m, c+12, l0, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l == 0 {
		goto e
	}
	Fn12195(m, 0, l0, 1)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto e
	}
a:
	return
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[132])))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[133])))
	m.T0[r].(func(*base.Module, int32, int32))(m, q, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto h
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[132])))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[133])))
	m.T0[u].(func(*base.Module, int32, int32))(m, t, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto j
k:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[132])))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[133])))
	m.T0[x].(func(*base.Module, int32, int32))(m, w, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn12320(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, i, j, k, f, l, n, c, o, p, q, r, g, s, e int32
	var h, t int32
	d = m.G0
	b = d + -64
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 1 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	f = 0
	Fn12393(m, l0, 1, 26, 3, l1, f, f, f, 9325658, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	m.G0 = b - -64
	return
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if n != 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	if p&-9 == 0 {
		goto i
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	g = 0
	Fn12393(m, l0, 1, 27, 2, l1, g, g, g, 9325658, d+-32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if j != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if k != 0 {
		goto c
	}
	goto g
a:
	return
h:
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	Fn12393(m, l0, 4, 26, 2, l1, c, c, c, 9325658, d+-16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
e:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	h = 1
	Fn12393(m, l0, h, 27, h, l1, e, e, e, 9325658, d+-48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q == 0 {
		goto e
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	if r&128 != 0 {
		goto e
	}
	goto d
	goto d
}
func Fn12377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, n, o, g, p, b, q, r, s, t, u, v, e, f, w, h int32
	var x, y, i, z, A, j, k, B, l, C, D, E, d, F, G, H int32
	var I int32
	c = Fn12424(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
g:
	return 0
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = 1
	o = *(*int32)(unsafe.Add(a, uint32(c)+360))
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = o & -4097
	g = Fn12660(m, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	b = Fn12414(m, g, l4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r | 64
	if l2 == 0 {
		d = b
		goto b
	}
	if l3 <= 0 {
		d = b
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	t = Fn12682(m, s, l3, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if e == 0 {
		goto d
	}
	if b == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f + w
d:
	if 0 <= t {
		d = b
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if h != 0 {
		goto h
	}
i:
	i = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if i != 0 {
		goto j
	}
k:
	j = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if j == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if k == 0 {
		goto e
	}
	m.T0[j].(func(*base.Module, int32))(m, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l != 0 {
		goto l
	}
m:
	D = *(*int32)(unsafe.Add(a, _consts[9]))
	m.T0[D].(func(*base.Module, int32))(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	d = 0
b:
	if d != 0 {
		goto n
	}
o:
	Fn12422(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto g
h:
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	m.T0[x].(func(*base.Module, int32))(m, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto i
j:
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	m.T0[z].(func(*base.Module, int32))(m, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto k
l:
	Fn12661(m, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto m
n:
	F = Fn12312(m, c, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if 0 <= F {
		goto p
	}
	Fn12410(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto o
p:
	return c
}
func Fn12398(m *base.Module, l0 int32) int32 {
	b := m.M
	var f, r, g, c, e, s, t, u, l, v, w, x, y, n, o, p int32
	var a, z, q, h, A, i, B, j, k, C, D, E, d int32
	f = 0
	r = m.G0
	g = r - 16
	m.G0 = g
	c = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	if e == f {
		d = f
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(c)+52)))
	if s&64 != 0 {
		d = f
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+362)))
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	l = *(*int32)(unsafe.Add(b, uint32(c)+16))
	v = *(*int32)(unsafe.Add(b, uint32(c)+20))
	w = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if w == 0 {
		goto f
	}
g:
	y = *(*int32)(unsafe.Add(b, uint32(e)+28))
	if y != 0 {
		goto h
	}
	n = l - u
	if t&8 != 0 {
		goto i
	}
	o = 10000000
j:
	if uint32(o) < uint32(n) {
		goto k
	}
	if 249 < uint32(v-l) {
		d = f
		goto b
	}
	i = Fn12683(m, e, 250)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(e)+16))
	if j == 0 {
		goto d
	}
	if c == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(b, uint32(j)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = k
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = n + k
	C = *(*int32)(unsafe.Add(b, uint32(j)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = k + C
d:
	if 0 <= i {
		d = i
		goto b
	}
	D = *(*int32)(unsafe.Add(b, uint32(e)+28))
	Fn12392(m, l0, D)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	d = i
b:
	m.G0 = g + 16
	return d
f:
	x = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if x == 0 {
		d = f
		goto b
	}
	goto g
h:
	d = -1
	goto b
i:
	o = 1000000000
	goto j
k:
	switch int32(113) {
	case 0:
		goto l
	case 1, 2, 9, 10, 11, 12, 13, 14, 15, 16, 21, 25, 26, 27, 28, 29, 30, 34, 39, 40, 41, 44, 46, 52, 57, 62, 64, 65, 67, 71, 75, 76, 86, 89, 90, 92, 93, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 110, 111, 112:
		goto m
	case 3:
		goto n
	case 4:
		goto o
	case 5:
		p = 8783152
		goto p
	case 6:
		goto q
	case 7:
		goto r
	case 8:
		goto s
	case 17:
		goto t
	case 18:
		goto u
	case 19:
		goto v
	case 20:
		goto w
	case 22:
		goto x
	case 23:
		goto y
	case 24:
		goto z
	case 31:
		goto A
	case 32:
		goto B
	case 33:
		goto C
	case 35, 36:
		goto D
	case 37:
		goto E
	case 38:
		goto F
	case 42:
		goto G
	case 43:
		goto H
	case 45:
		goto I
	case 47:
		goto J
	case 48:
		goto K
	case 49:
		goto L
	case 50:
		goto M
	case 51:
		goto N
	case 53:
		goto O
	case 54:
		goto P
	case 55:
		goto Q
	case 56:
		goto R
	case 58:
		goto S
	case 59:
		goto T
	case 60:
		goto U
	case 61:
		goto V
	case 63:
		goto W
	case 66:
		goto X
	case 68:
		goto Y
	case 69:
		goto Z
	case 70:
		goto aa
	case 72:
		goto ab
	case 73:
		goto ac
	case 74:
		goto ad
	case 77:
		goto ae
	case 78:
		goto af
	case 79:
		goto ag
	case 80:
		goto ah
	case 81:
		goto ai
	case 82:
		goto aj
	case 83:
		goto ak
	case 84:
		goto al
	case 85:
		goto am
	case 87:
		goto an
	case 88:
		goto ao
	case 91:
		goto ap
	case 94:
		goto aq
	case 95:
		goto ar
	case 109:
		goto as
	case 113:
		goto at
	case 114:
		goto e
	case 115:
		goto au
	case 116:
		goto av
	case 117:
		goto aw
	default:
	}
	switch int32(-1386) {
	case 0:
		goto ax
	case 1:
		goto ay
	case 2:
		goto az
	case 3:
		goto aA
	case 4:
		goto aB
	case 5:
		goto aC
	case 6:
		goto aD
	case 7:
		goto aE
	case 8:
		goto aF
	case 9:
		goto aG
	case 10:
		goto aH
	case 11:
		goto aI
	case 12:
		goto aJ
	case 13:
		goto aK
	case 14:
		goto aL
	case 15:
		goto e
	case 16:
		goto aM
	case 17:
		goto aN
	case 18:
		goto aO
	case 19:
		goto aP
	case 20:
		goto aQ
	case 21:
		goto aR
	case 22:
		goto aS
	case 23:
		goto aT
	case 24:
		goto aU
	case 25:
		goto aV
	case 26:
		goto aW
	case 27:
		goto aX
	case 28:
		goto aY
	case 29:
		goto aZ
	case 30:
		goto a0
	case 31:
		goto a1
	case 32:
		goto a2
	case 33:
		goto a3
	case 34:
		goto a4
	case 35:
		goto a5
	case 36:
		goto a6
	case 37:
		goto a7
	case 38:
		goto a8
	case 39:
		goto a9
	case 40:
		goto ba
	case 41:
		goto bb
	case 42:
		goto bc
	case 43:
		goto bd
	case 44:
		goto be
	case 45:
		goto bf
	case 46:
		goto bg
	case 47:
		goto bh
	case 48:
		goto bi
	case 49:
		goto bj
	case 50:
		goto bk
	case 51:
		goto bl
	case 52:
		goto bm
	case 53:
		goto bn
	case 54:
		goto bo
	case 55:
		goto bp
	case 56:
		goto bq
	case 57:
		goto br
	default:
	}
m:
	p = 8849150
p:
	a = p
a:
	z = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	*(*int32)(unsafe.Add(b, uint32(g)+4)) = 9329502
	*(*int32)(unsafe.Add(b, uint32(g))) = a
	if z != 0 {
		goto bs
	}
	q = 1
bt:
	h = 0
	Fn12393(m, l0, q, 114, 3, 9329502, h, h, h, 9313836, g)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	d = -1
	goto b
br:
	a = 8705372
	goto a
bq:
	a = 8403390
	goto a
bp:
	a = 8797792
	goto a
bo:
	a = 8797866
	goto a
bn:
	a = 8720747
	goto a
bm:
	a = 8914424
	goto a
bl:
	a = 8908609
	goto a
bk:
	a = 8484656
	goto a
bj:
	a = 8591578
	goto a
bi:
	a = 8711045
	goto a
bh:
	a = 8436836
	goto a
bg:
	a = 8591656
	goto a
bf:
	a = 8591383
	goto a
be:
	a = 8589915
	goto a
bd:
	a = 8392765
	goto a
bc:
	a = 8722360
	goto a
bb:
	a = 8438022
	goto a
ba:
	a = 8511833
	goto a
a9:
	a = 8723254
	goto a
a8:
	a = 8698931
	goto a
a7:
	a = 8844622
	goto a
a6:
	a = 8817127
	goto a
a5:
	a = 8899119
	goto a
a4:
	a = 8510796
	goto a
a3:
	a = 8660561
	goto a
a2:
	a = 8903238
	goto a
a1:
	a = 8391061
	goto a
a0:
	a = 8396221
	goto a
aZ:
	a = 8905222
	goto a
aY:
	a = 8873814
	goto a
aX:
	a = 8875556
	goto a
aW:
	a = 8839939
	goto a
aV:
	a = 8589450
	goto a
aU:
	a = 8395835
	goto a
aT:
	a = 8873838
	goto a
aS:
	a = 8698858
	goto a
aR:
	a = 8751694
	goto a
aQ:
	a = 8736943
	goto a
aP:
	a = 8533830
	goto a
aO:
	a = 8547924
	goto a
aN:
	a = 8396347
	goto a
aM:
	a = 8589069
	goto a
aL:
	a = 8712721
	goto a
aK:
	a = 8510709
	goto a
aJ:
	a = 8845017
	goto a
aI:
	a = 8510917
	goto a
aH:
	a = 8501176
	goto a
aG:
	a = 8590756
	goto a
aF:
	a = 8935961
	goto a
aE:
	a = 8543838
	goto a
aD:
	a = 8929153
	goto a
aC:
	a = 8394606
	goto a
aB:
	a = 8849449
	goto a
aA:
	a = 8583321
	goto a
az:
	a = 8839376
	goto a
ay:
	a = 8931064
	goto a
ax:
	a = 8592838
	goto a
s:
	a = 8602389
	goto a
A:
	a = 8763428
	goto a
av:
	a = 8392796
	goto a
au:
	a = 8552143
	goto a
e:
	a = 8464349
	goto a
at:
	a = 8936248
	goto a
ah:
	a = 8763089
	goto a
as:
	a = 8751793
	goto a
ar:
	a = 8670256
	goto a
am:
	a = 8721832
	goto a
al:
	a = 8937337
	goto a
o:
	a = 8464831
	goto a
n:
	a = 8391081
	goto a
ae:
	a = 9266922
	goto a
af:
	a = 8827326
	goto a
B:
	a = 9287843
	goto a
C:
	a = 9272893
	goto a
ad:
	a = 9270200
	goto a
ac:
	a = 8881637
	goto a
U:
	a = 8908880
	goto a
x:
	a = 9270217
	goto a
ai:
	a = 8818044
	goto a
R:
	a = 8908325
	goto a
Q:
	a = 8918549
	goto a
S:
	a = 8916617
	goto a
aq:
	a = 8907959
	goto a
T:
	a = 8481290
	goto a
aw:
	a = 8481430
	goto a
aj:
	a = 8908250
	goto a
ab:
	a = 9270187
	goto a
w:
	a = 8481369
	goto a
P:
	a = 8908404
	goto a
O:
	a = 8908442
	goto a
Y:
	a = 8908287
	goto a
N:
	a = 8908364
	goto a
M:
	a = 8661045
	goto a
X:
	a = 8661005
	goto a
L:
	a = 8660963
	goto a
ap:
	a = 8896529
	goto a
ak:
	a = 8918363
	goto a
K:
	a = 8661506
	goto a
J:
	a = 8807457
	goto a
W:
	a = 8827872
	goto a
I:
	a = 8826295
	goto a
ag:
	a = 9236958
	goto a
aa:
	a = 8753954
	goto a
Z:
	a = 8754105
	goto a
V:
	a = 8460419
	goto a
H:
	a = 8908507
	goto a
G:
	a = 8908477
	goto a
E:
	a = 8539076
	goto a
F:
	a = 8908583
	goto a
an:
	a = 8481327
	goto a
D:
	a = 8908554
	goto a
ao:
	a = 8626875
	goto a
z:
	a = 9270242
	goto a
y:
	a = 8826919
	goto a
v:
	a = 8746451
	goto a
u:
	a = 8746413
	goto a
t:
	a = 8464776
	goto a
l:
	a = 8591181
	goto a
r:
	a = 8784159
	goto a
q:
	a = 8783187
	goto a
bs:
	q = 5
	goto bt
c:
	return 0
}
func Fn12660(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, b, o, d, p, q, r, e, s, t, f, u, g, v, h, w int32
	var x, y, i, z, A, B, C, D, E, j, k, l int32
	var c int64
	_ = x
	n = *(*int32)(unsafe.Add(a, _consts[135]))
	b = m.T0[n].(func(*base.Module, int32) int32)(m, 36)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
	l = 0
d:
	return l
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	d = Fn12199(m, 6000)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if d == 0 {
		goto e
	}
	if l0 == 0 {
		goto b
	}
	e = b + 12
	s = Fn12241(m, l0, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if f != 0 {
		goto f
	}
g:
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if g != 0 {
		goto h
	}
i:
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h != 0 {
		goto j
	}
k:
	i = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if i != 0 {
		goto l
	}
m:
	A = *(*int32)(unsafe.Add(a, _consts[9]))
	m.T0[A].(func(*base.Module, int32))(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return 0
e:
	q = *(*int32)(unsafe.Add(a, _consts[9]))
	m.T0[q].(func(*base.Module, int32))(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return 0
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if C != 0 {
		goto n
	}
	j = 0
o:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	l = b
	goto d
f:
	Fn12202(m, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto g
h:
	Fn12251(m, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto i
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	x = m.T0[h].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto k
l:
	Fn12202(m, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto m
n:
	D = Fn12199(m, 6000)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	j = D
	goto o
}
func Fn12684(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, d, e, f, l, n, g, o, p, q, h, c, r, i int32
	var s, t, u, v int32
	_ = s
	j = m.G0
	b = j - 1040
	m.G0 = b
	if l0 == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto a
	}
	d = Fn28022(m, l1)
	a = m.M
	if 2147483647 <= uint32(d) {
		goto c
	}
	if l2 != 0 {
		goto d
	}
	c = Fn12651(m, l1, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if c == 0 {
		goto e
	}
	i = Fn28022(m, c)
	a = m.M
	if 2147483647 <= uint32(i) {
		goto f
	}
	s = Fn12653(m, l0, i, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[9]))
	m.T0[u].(func(*base.Module, int32))(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
a:
	m.G0 = b + 1040
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 114
	goto a
d:
	if d == 0 {
		goto a
	}
	e = l1
	f = d
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1024
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	l = m.T0[l2].(func(*base.Module, int32, int32, int32, int32) int32)(m, b+16, b+12, e, b+8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l < 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = Fn12653(m, l0, o, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p < 0 {
		goto a
	}
	h = f - g
	if h != 0 {
		e = e + g
		f = h
		goto g
	}
	goto a
b:
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 2
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 2
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 114
	goto a
}
func Fn12961(m *base.Module, l0 int32) int32 {
	a := m.M
	var R, S, l, z, n, o, A, T, B, e, C, p, D, q, r, E int32
	var U, F, f, V, G, W, s, H, t, u, I, X, J, g, Y, v int32
	var K, w, x, L, Z, N, h, b, aa, ab, O, ac, P, y, i, ad int32
	var c, ae, af, Q, ag, j, k, ah, ai, d int32
	R = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if R == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if S != 1 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = 8999763
	if l == z {
		goto i
	}
	if l == 0 {
		goto j
	}
	n = l
	o = z
k:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if A != T {
		goto l
	}
	B = 1
	if A != 0 {
		n = n + B
		o = o + B
		goto k
	}
	e = 1
e:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e != 0 {
		goto m
	}
	G = C
n:
	if G == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if W != 1 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = 8784536
	if s == H {
		goto o
	}
	if s == 0 {
		goto p
	}
	t = s
	u = H
q:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if I != X {
		goto r
	}
	J = 1
	if I != 0 {
		t = t + J
		u = u + J
		goto q
	}
	g = 1
f:
	if g == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	v = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	K = 9212014
	if v == K {
		goto s
	}
	if v == 0 {
		goto t
	}
	w = v
	x = K
u:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if L != Z {
		goto v
	}
	N = 1
	if L != 0 {
		w = w + N
		x = x + N
		goto u
	}
	h = 1
g:
	if h == 0 {
		goto a
	}
w:
	b = Fn12551(m, l0, 8399916)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if b == 0 {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ab == 0 {
		goto x
	}
	O = Fn12579(m, b, 9139545)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if O != 0 {
		j = O
		k = b
		goto c
	}
	d = b
d:
	return d
c:
	ah = *(*int32)(unsafe.Add(a, _consts[9]))
	m.T0[ah].(func(*base.Module, int32))(m, k)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	d = j
	goto d
a:
	P = l0
y:
	y = 0
	i = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if i == y {
		d = y
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ad != 1 {
		d = y
		goto d
	}
	c = Fn12551(m, i, 8399916)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if c == 0 {
		P = i
		goto y
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if af == 0 {
		goto z
	}
	Q = Fn12579(m, c, 9139545)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if Q == 0 {
		d = c
		goto d
	}
	j = Q
	k = c
	goto c
i:
	e = 1
	goto e
j:
	e = 0
	goto e
l:
	e = 0
	goto e
m:
	p = *(*int32)(unsafe.Add(a, uint32(C)+8))
	D = 9212014
	if p == D {
		goto A
	}
	if p == 0 {
		goto B
	}
	q = p
	r = D
C:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if E != U {
		goto D
	}
	F = 1
	if E != 0 {
		q = q + F
		r = r + F
		goto C
	}
	f = 1
h:
	if f != 0 {
		goto w
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	G = V
	goto n
A:
	f = 1
	goto h
B:
	f = 0
	goto h
D:
	f = 0
	goto h
o:
	g = 1
	goto f
p:
	g = 0
	goto f
r:
	g = 0
	goto f
s:
	h = 1
	goto g
t:
	h = 0
	goto g
v:
	h = 0
	goto g
b:
	return 0
x:
	j = 0
	k = b
	goto c
z:
	j = 0
	k = c
	goto c
}
func Fn13060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, al, am, J, o, p, K, an, L, e, q, N, r, s, O, ao int32
	var P, f, Q, t, u, R, ap, S, g, v, T, w, x, U, aq, V int32
	var h, W, y, z, X, ar, Y, i, A, Z, B, C, aa, as, ab, j int32
	var ac, D, E, ad, at, ae, k, c, af, F, G, ag, au, ah, l, ai int32
	var H, I, aj, av, ak, n, d, aw, ax int32
	b = Fn13140(m, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto l
	}
	if b == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l4 == 0 {
		goto a
	}
	J = 8713412
	if l3 == J {
		goto n
	}
	if l3 == 0 {
		goto o
	}
	o = l3
	p = J
p:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if K != an {
		goto q
	}
	L = 1
	if K != 0 {
		o = o + L
		p = p + L
		goto p
	}
	e = 1
c:
	if e != 0 {
		goto r
	}
	Q = 8815075
	if l3 == Q {
		goto s
	}
	if l3 == 0 {
		goto t
	}
	t = l3
	u = Q
u:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if R != ap {
		goto v
	}
	S = 1
	if R != 0 {
		t = t + S
		u = u + S
		goto u
	}
	g = 1
d:
	if g != 0 {
		goto w
	}
	W = 8664161
	if l3 == W {
		goto x
	}
	if l3 == 0 {
		goto y
	}
	y = l3
	z = W
z:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if X != ar {
		goto A
	}
	Y = 1
	if X != 0 {
		y = y + Y
		z = z + Y
		goto z
	}
	i = 1
e:
	if i != 0 {
		goto B
	}
	ac = 8664176
	if l3 == ac {
		goto C
	}
	if l3 == 0 {
		goto D
	}
	D = l3
	E = ac
E:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ad != at {
		goto F
	}
	ae = 1
	if ad != 0 {
		D = D + ae
		E = E + ae
		goto E
	}
	k = 1
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k != 0 {
		goto G
	}
	ai = 9213899
	if c == ai {
		goto H
	}
	if c == 0 {
		goto I
	}
	H = c
	I = ai
J:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aj != av {
		goto K
	}
	ak = 1
	if aj != 0 {
		H = H + ak
		I = I + ak
		goto J
	}
	n = 1
g:
	if n == 0 {
		goto a
	}
	d = 5
b:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
a:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l5
	aw = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw | 2
	ax = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ax != 0 {
		goto L
	}
M:
	return 0
l:
	return 0
m:
	Fn12994(m, l0, 8786952, 9255477)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto l
	}
	return -1
n:
	e = 1
	goto c
o:
	e = 0
	goto c
q:
	e = 0
	goto c
r:
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	N = 8872530
	if q == N {
		goto N
	}
	if q == 0 {
		goto O
	}
	r = q
	s = N
P:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if O != ao {
		goto Q
	}
	P = 1
	if O != 0 {
		r = r + P
		s = s + P
		goto P
	}
	f = 1
h:
	if f == 0 {
		goto a
	}
	d = 2
	goto b
N:
	f = 1
	goto h
O:
	f = 0
	goto h
Q:
	f = 0
	goto h
s:
	g = 1
	goto d
t:
	g = 0
	goto d
v:
	g = 0
	goto d
w:
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	T = 8872530
	if v == T {
		goto R
	}
	if v == 0 {
		goto S
	}
	w = v
	x = T
T:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if U != aq {
		goto U
	}
	V = 1
	if U != 0 {
		w = w + V
		x = x + V
		goto T
	}
	h = 1
i:
	if h == 0 {
		goto a
	}
	d = 1
	goto b
R:
	h = 1
	goto i
S:
	h = 0
	goto i
U:
	h = 0
	goto i
x:
	i = 1
	goto e
y:
	i = 0
	goto e
A:
	i = 0
	goto e
B:
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Z = 8872530
	if A == Z {
		goto V
	}
	if A == 0 {
		goto W
	}
	B = A
	C = Z
X:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aa != as {
		goto Y
	}
	ab = 1
	if aa != 0 {
		B = B + ab
		C = C + ab
		goto X
	}
	j = 1
j:
	if j == 0 {
		goto a
	}
	d = 3
	goto b
V:
	j = 1
	goto j
W:
	j = 0
	goto j
Y:
	j = 0
	goto j
C:
	k = 1
	goto f
D:
	k = 0
	goto f
F:
	k = 0
	goto f
G:
	af = 8872530
	if c == af {
		goto Z
	}
	if c == 0 {
		goto aa
	}
	F = c
	G = af
ab:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if ag != au {
		goto ac
	}
	ah = 1
	if ag != 0 {
		F = F + ah
		G = G + ah
		goto ab
	}
	l = 1
k:
	if l == 0 {
		goto a
	}
	d = 4
	goto b
Z:
	l = 1
	goto k
aa:
	l = 0
	goto k
ac:
	l = 0
	goto k
H:
	n = 1
	goto g
I:
	n = 0
	goto g
K:
	n = 0
	goto g
L:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 17
	goto M
}
func Fn13318(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, q, d, r, s, b, t, u, v, w, x, h, y, e, i, z int32
	var f, j, A, k, l, B, C, n, D, E, o, F, G, p, H, I int32
	var J, g int32
	c = 0
	q = m.G0
	d = q - 16
	m.G0 = d
	if l1 == c {
		g = c
		goto b
	}
	Fn12462(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn12271(m, l1+136)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	b = Fn13255(m, l0, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if b == 0 {
		g = c
		goto b
	}
	Fn13316(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if v != 0 {
		e = c
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if w != 1 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(b)+28))
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	e = y
c:
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != 0 {
		goto f
	}
g:
	p = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if p != 0 {
		goto h
	}
d:
	I = *(*int32)(unsafe.Add(a, _consts[9]))
	m.T0[I].(func(*base.Module, int32))(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	g = e
b:
	m.G0 = d + 16
	return g
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8592135
	Fn13230(m, b, 23, 9315432, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = c
	goto c
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if 0 < z {
		goto i
	}
	o = i
j:
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	m.T0[F].(func(*base.Module, int32))(m, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto g
i:
	f = 0
	j = c
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	k = *(*int32)(unsafe.Add(a, uint32(A+f)))
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l != 0 {
		goto l
	}
	Fn13232(m, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
m:
	n = j + 1
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if n < D {
		f = f + 4
		j = n
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+28))
	o = E
	goto j
l:
	Fn13235(m, l, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto m
h:
	Fn13231(m, p)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn13338(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, i, e, u, j, v, w, g, x, f, y, k, z, h, n, o int32
	var A, d, B, C, D, p, q, r, s, E, l, t, c int32
	b = 0
	if l0 == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == 0 {
		c = b
		goto a
	}
	if l1 == 0 {
		goto c
	}
	f = l1
d:
	y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	switch y - 9 {
	case 0, 9:
		c = b
		goto a
	default:
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if k != 0 {
		goto e
	}
	o = f
f:
	A = *(*int32)(unsafe.Add(a, uint32(o)+20))
	d = A
g:
	if d == 0 {
		c = b
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if d == C {
		c = b
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if D != d {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = p
	q = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if q == 0 {
		d = p
		goto g
	}
	r = d
	s = q
i:
	E = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if E == 9 {
		c = b
		goto a
	}
	l = s
j:
	t = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if t != 0 {
		l = t
		goto j
	}
	c = l
a:
	return c
c:
	e = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if e == 0 {
		c = b
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	switch u - 2 {
	case 0:
		goto k
	default:
		g = e
	case 16:
		goto l
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = x
	f = g
	goto d
k:
	w = *(*int32)(unsafe.Add(a, uint32(e)+20))
	g = w
	goto b
l:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if j == 0 {
		c = b
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if v != 18 {
		g = j
		goto b
	}
	c = b
	goto a
e:
	z = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if z == 14 {
		goto m
	}
	h = f
n:
	n = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if n != 0 {
		r = h
		s = n
		goto i
	}
	o = h
	goto f
m:
	h = k
	goto n
h:
	return d
}
func Fn13383(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, u, v, b, w, x, y, z, A, g, B, h, C, D, E, i int32
	var c int32
	var j, k, l, d, F, n, o, e, p, q, f, G, r, s int64
	t = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if t != 0 {
		goto c
	}
d:
	j = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	k = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+28)))
	if j < k {
		goto e
	}
	l = k
f:
	b = base.I32_wrap_i64(l)
	if b != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = x
	y = Fn13384(m, l0, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	d = base.I64_extend_i32_u(b - A)
	F = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d + F
	n = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	o = n - d
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = o
	g = -1
	if y == g {
		c = g
		goto b
	}
	if d != n {
		goto i
	}
j:
	c = 0
b:
	return c
c:
	u = Fn13384(m, l0, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		c = -1
		goto b
	}
	goto d
a:
	return 0
e:
	l = j
	goto f
g:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	base.MemoryFill(m, w, int32(0), b)
	goto h
i:
	e = o
k:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = B
	p = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+28)))
	if e < p {
		goto l
	}
	q = p
m:
	h = base.I32_wrap_i64(q)
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = h
	C = Fn13384(m, l0, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	f = base.I64_extend_i32_u(h - E)
	G = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f + G
	r = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	s = r - f
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = s
	i = -1
	if C == i {
		c = i
		goto b
	}
	if f != r {
		e = s
		goto k
	}
	goto j
l:
	q = e
	goto m
}
func Fn13485(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, s, t, l, c, u, n, v, w, d, x, y, z, A, B, C int32
	var D, o, b, E, F, G, H, p, I, J, K, L, h, q, e, N int32
	var O, P, Q, R, S, T, f, U, i, V, W, j, X, Y, g, Z int32
	var aa, r, ab int32
	k = 0
	s = m.G0
	m.G0 = s - 32
	t = m.G0
	if t < k {
		goto e
	}
	l = 0
	c = Fn16533(m, l1, l, l)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if c == 0 {
		g = k
		goto b
	}
	n = 1
	v = Fn16537(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		j = n
		goto d
	}
	d = n
f:
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if x != 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+32))
	C = m.T0[B].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	o = C
h:
	if o != 0 {
		j = d
		goto d
	}
	b = Fn16536(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if b != 0 {
		goto i
	}
	i = d
j:
	V = Fn16537(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		d = i
		goto f
	}
	j = i
d:
	Fn15013(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn16538(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	r = j
k:
	ab = m.G0
	m.G0 = ab + 32
	return r
e:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn16535(m, g)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn16538(m, c)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		r = 0
		goto k
	}
a:
	return 0
g:
	y = *(*int32)(unsafe.Add(a, uint32(c)+32))
	o = y
	goto h
i:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	switch F - 1 {
	case 0:
		goto l
	default:
		f = d
	case 4:
		goto m
	}
c:
	Fn16535(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	i = f
	goto j
m:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if K == 5 {
		goto n
	}
	h = 0
o:
	if h == 0 {
		g = b
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if q == 0 {
		g = b
		goto b
	}
	e = Fn17055(m, q)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if e == 0 {
		g = b
		goto b
	}
	O = Fn16522(m, l0, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if 0 <= O {
		goto p
	}
	R = Fn16524(m, l0, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		f = d
		goto c
	}
	Fn17054(m, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	g = b
	goto b
l:
	if l2 == 0 {
		f = d
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if G == 1 {
		goto q
	}
	p = 0
r:
	I = Fn13485(m, l0, p, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = I
	goto c
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p = H
	goto r
n:
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = L
	goto o
p:
	Fn17054(m, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = d
	goto c
}
func Fn13754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var c, l, b, n, o, g, p, f, e, q, r, s, h, t, u, i int32
	var v, w, x, y, z, A, B, C, j, D, E, F, G, H, I, k int32
	var J, K, L, N, O, d, P int32
	c = 0
	l = m.G0
	b = l - 208
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = Fn13449(m, l0)
	a = m.M
	g = o & 255
	if uint32(g) <= 14 {
		goto c
	}
	f = c
d:
	e = Fn15082(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if e == 0 {
		d = c
		goto b
	}
	if f == 0 {
		d = c
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+896))
	if r != 0 {
		goto e
	}
	h = 0
f:
	if h == 0 {
		d = c
		goto b
	}
	t = Fn15089(m, e, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t <= 0 {
		d = c
		goto b
	}
	if l7 != 0 {
		goto g
	}
	i = 0
h:
	v = Fn15090(m, e, l5, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v <= 0 {
		d = c
		goto b
	}
	x = Fn15092(m, e, b+80, b+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x <= 0 {
		d = c
		goto b
	}
	z = Fn15089(m, e, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z <= 0 {
		d = c
		goto b
	}
	B = Fn15092(m, e, b+16, b+8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B <= 0 {
		d = c
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	E = *(*int32)(unsafe.Add(a, uint32(j)+672))
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = Fn13741(m, D, E, f, l0+1656, l3, l4, b+16, F, b+144, G, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	K = *(*int32)(unsafe.Add(a, uint32(k)+672))
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = Fn13741(m, J, K, f, b+144, 23326284, 8, b+80, L, l1, l2, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = N
b:
	Fn15083(m, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.G0 = b + 208
	return d
c:
	p = *(*int32)(unsafe.Add(a, uint32(n+g<<2)+840))
	f = p
	goto d
a:
	return 0
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	h = base.B2i32(s != 40)
	goto f
g:
	i = l6
	goto h
}
func Fn13808(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, d, t, R, u, v, e, S, T, w, f, x, U, y, z, g int32
	var V, W, X, A, h, B, Y, C, D, i, Z, aa, E, j, F, ab int32
	var G, H, k, ac, ad, I, l, J, ae, K, L, n, af, ag, o, ah int32
	var N, p, O, ai, P, Q, q, aj, ak, b, al, am, r, an, c int32
	if l1 == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s == 0 {
		goto e
	}
	d = l1
	t = s
n:
	R = Fn28015(m, 8524441, t)
	a = m.M
	if R == 0 {
		goto o
	}
	u = d + 20
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v != 0 {
		d = u
		t = v
		goto n
	}
e:
	e = 0
p:
	if e == 0 {
		goto f
	}
	S = Fn15985(m, e, l0+48)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto f
	}
	b = 1154
b:
	Fn15026(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn15027(m, 8980751, b, 8524147)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	r = 0
	Fn15028(m, 20, 316, r, r)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	c = r
d:
	return c
f:
	if l1 == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w == 0 {
		goto g
	}
	f = l1
	x = w
q:
	U = Fn28015(m, 8855566, x)
	a = m.M
	if U == 0 {
		goto r
	}
	y = f + 20
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z != 0 {
		f = y
		x = z
		goto q
	}
g:
	g = 0
s:
	if g == 0 {
		goto h
	}
	V = Fn15979(m, g, l0+56)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto h
	}
	b = 1160
	goto b
o:
	e = d
	goto p
a:
	return 0
h:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if X == 0 {
		goto t
	}
	if l1 == 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E == 0 {
		goto i
	}
	j = l1
	F = E
u:
	ab = Fn28015(m, 8765030, F)
	a = m.M
	if ab == 0 {
		goto v
	}
	G = j + 20
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H != 0 {
		j = G
		F = H
		goto u
	}
i:
	k = 0
w:
	if k == 0 {
		goto j
	}
	ac = Fn15979(m, k, l0+2512)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto j
	}
	b = 1175
	goto b
r:
	g = f
	goto s
c:
	o = 1
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ah != 3 {
		c = o
		goto d
	}
	if l1 == 0 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	if N == 0 {
		goto k
	}
	p = l1
	O = N
x:
	ai = Fn28015(m, 8949743, O)
	a = m.M
	if ai == 0 {
		goto y
	}
	P = p + 20
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q != 0 {
		p = P
		O = Q
		goto x
	}
k:
	q = 0
z:
	if q == 0 {
		c = o
		goto d
	}
	aj = Fn15974(m, q, l0+2464)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		c = o
		goto d
	}
	b = 1196
	goto b
t:
	if l1 == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	if A == 0 {
		goto l
	}
	h = l1
	B = A
A:
	Y = Fn28015(m, 8686843, B)
	a = m.M
	if Y == 0 {
		goto B
	}
	C = h + 20
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D != 0 {
		h = C
		B = D
		goto A
	}
l:
	i = 0
C:
	if i == 0 {
		goto c
	}
	Z = Fn15979(m, i, l0+996)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto c
	}
	b = 1168
	goto b
B:
	i = h
	goto C
j:
	if l1 == 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if I == 0 {
		goto m
	}
	l = l1
	J = I
D:
	ae = Fn28015(m, 8765019, J)
	a = m.M
	if ae == 0 {
		goto E
	}
	K = l + 20
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L != 0 {
		l = K
		J = L
		goto D
	}
m:
	n = 0
F:
	if n == 0 {
		goto c
	}
	af = Fn15979(m, n, l0+2516)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto c
	}
	b = 1181
	goto b
v:
	k = j
	goto w
E:
	n = l
	goto F
y:
	q = p
	goto z
}
func Fn13837(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, d, k, l, e, f, g, n, o, p, h, i, q, r, s int32
	var t, u, v, w, x, y, z, b int32
	c = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j == 1 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+2432))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+2428))
	if uint32(i) < uint32(q) {
		b = c
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+2436))
	if i != r {
		b = c
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+1008))
	if s != 0 {
		b = c
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+2440))
	if t == 241 {
		b = c
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	if u&2 != 0 {
		goto e
	}
c:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+992))
	Fn15908(m, y, 8980751, 284)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+2444)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+992)) = 0
f:
	b = 1
a:
	return b
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+988))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+984))
	if uint32(k) < uint32(d) {
		goto g
	}
	if d == 0 {
		goto h
	}
i:
	e = d*28 + l0 + 32
	f = d
j:
	g = e + 20
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if n != 0 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn15908(m, o, 8980751, 136)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
l:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	h = f - 1
	if h != 0 {
		e = e - 28
		f = h
		goto j
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+988)) = 0
	goto f
g:
	if d != 1 {
		b = c
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
		goto i
	}
	b = c
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	goto l
b:
	return 0
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+992))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+1000))
	Fn15911(m, v, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn14029(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, n, o, e, f, g, p, q, h, r, i, s, t, u, v, w int32
	var x, j, y, c, k, z, A, B, C, d, D, l int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(n+o) <= uint32(b) {
		goto b
	}
c:
	Fn15026(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn15027(m, 8978793, 465, 8466445)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 0
	Fn13998(m, l0, 47, 152, h, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return 0
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	s = *(*int32)(unsafe.Add(a, uint32(i)+332))
	if s == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)+324))
	if A != b {
		goto f
	}
	l = 1
g:
	return l
b:
	e = 17740
	f = *(*int32)(unsafe.Add(a, uint32(l0)+2028))
	if uint32(f) <= uint32(e) {
		goto h
	}
	g = f
i:
	if uint32(b) <= uint32(g) {
		goto d
	}
	goto c
h:
	g = e
	goto i
a:
	return 0
e:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	u = Fn14502(m, t, b+12)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+600)) = b
		c = *(*int32)(unsafe.Add(a, uint32(l0)+940))
		*(*int32)(unsafe.Add(a, uint32(c)+324)) = b
		k = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
		*(*uint8)(unsafe.Add(a, uint32(c)+320)) = uint8(k)
		*(*int32)(unsafe.Add(a, uint32(l0)+604)) = k
		z = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
		*(*uint16)(unsafe.Add(a, uint32(c)+328)) = uint16(z)
		return 1
	}
	Fn15026(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15027(m, 8978793, 475, 8466445)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 0
	Fn13998(m, l0, 80, 524295, j, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return 0
f:
	Fn15026(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15027(m, 8978793, 489, 8466445)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = 0
	Fn13998(m, l0, 47, 152, d, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = d
	goto g
}
func Fn14039(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, A, n, o, h, p, e, i, c, j, d, q, k, B, r, C int32
	var s, D, t, u, v, w, x, f, b, g, y, z int32
	l = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(A)))
	if n == 65536 {
		goto c
	}
	if n != 131071 {
		goto d
	}
	h = 23328560
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	if p != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
g:
	z = 191
h:
	return z
c:
	h = 23328496
	goto e
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	return 0
f:
	e = h + 12
	i = p
	c = l
	j = 1
	d = l
i:
	q = *(*int32)(unsafe.Add(a, uint32(e-8)))
	if q == 0 {
		goto j
	}
	k = m.T0[q].(func(*base.Module) int32)(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	r = Fn14038(m, l0, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if c != 0 {
		goto k
	}
	s = j
l:
	if s == 0 {
		goto m
	}
	if r != 0 {
		f = i
		b = d
		g = 1
		goto a
	}
	t = i
n:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	v = u
	w = t
	x = u
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	f = w
	b = x
	g = 0
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if y != 0 {
		e = e + 12
		i = y
		c = f
		j = g
		d = b
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	if b != 0 {
		z = 0
		goto h
	}
	goto g
j:
	f = 0
	b = d
	g = 1
	goto a
b:
	return 0
k:
	s = 0
	goto l
m:
	if r != 0 {
		f = c
		b = d
		g = 1
		goto a
	}
	if j == 0 {
		D = *(*int32)(unsafe.Add(a, uint32(k)))
		v = D
		w = c
		x = d
		goto o
	}
	t = c
	goto n
}
func Fn14087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, d, q, r, e, s, t, u, f, v, w, g, h, x, y, z int32
	var A, B, C, b, D, E, c, F, i int32
	var j, k, l, n, o int64
	p = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	j = *(*int64)(unsafe.Add(a, uint32(p)+688))
	k = base.I64_div_u_s(j, int64(1000000000))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(d)+116))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+40)))
	if r&8 != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e < 772 {
		goto b
	}
	if e == 65536 {
		goto b
	}
	if 604800000000000 < uint64(j) {
		goto e
	}
	l = k
f:
	o = l
g:
	t = Fn15949(m, l1, o&4294967295, 4)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(f)+116))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+40)))
	if w&8 != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g < 772 {
		goto c
	}
	if g == 65536 {
		goto c
	}
	h = 4258
	x = Fn15949(m, l1, base.I64_extend_i32_u(l2), 4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		b = h
		goto d
	}
	z = Fn15952(m, l1, l3, 8, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		b = h
		goto d
	}
c:
	B = Fn15938(m, l1, 2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		i = 1
		goto i
	}
	b = 4265
d:
	Fn15026(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15027(m, 8979249, b, 8714749)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = 0
	Fn13998(m, l0, 80, 786691, c, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	i = c
i:
	return i
b:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if s != 0 {
		goto j
	}
	n = k
k:
	o = n
	goto g
e:
	l = 604800
	goto f
j:
	n = 0
	goto k
a:
	return 0
h:
	b = 4251
	goto d
}
func Fn14106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, q, b, r, c, s, t, u, g, v, w, x, y, h, f int32
	var i, z, j, A, k, B, l, C, n, D, o, E, p, F, d int64
	_ = x
	e = 0
	q = m.G0
	b = q - 16
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	c = Fn14095(m, e, e, r, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if c == 0 {
		f = e
		goto c
	}
	if 9 <= uint32(c) {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	x = Fn14095(m, b+8, l1, w, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	h = 1
	i = int64(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if c == h {
		d = i
		goto a
	}
	z = int64(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	j = z | i<<8
	if c == 2 {
		d = j
		goto a
	}
	A = int64(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	k = A | j<<8
	if c == 3 {
		d = k
		goto a
	}
	B = int64(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	l = B | k<<8
	if c == 4 {
		d = l
		goto a
	}
	C = int64(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	n = C | l<<8
	if c == 5 {
		d = n
		goto a
	}
	D = int64(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	o = D | n<<8
	if c == 6 {
		d = o
		goto a
	}
	E = int64(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	p = E | o<<8
	if c == 7 {
		d = p
		goto a
	}
	F = int64(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	d = F | p<<8
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	f = h
c:
	m.G0 = b + 16
	return f
b:
	return 0
d:
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	Fn15027(m, 8977032, 641, 8459418)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	g = 0
	Fn15028(m, 13, 223, g, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	f = e
	goto c
}
func Fn14712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var t, u, f, d, h, b, i, v, c, w, j, x, y, z, k, l int32
	var e, n, o, A, B, g, p, q, C, D, r, E, s, F int32
	t = m.G0
	m.G0 = t - 32
	u = m.G0
	if u < 0 {
		goto d
	}
	if l0 != 0 {
		goto e
	}
	Fn15026(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15027(m, 8987104, 695, 8442236)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	r = 0
	Fn15028(m, 14, 115, r, r)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	s = 0
f:
	F = m.G0
	m.G0 = F + 32
	return s
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = l0
g:
	if l2 == 0 {
		b = f
		goto b
	}
	d = f
h:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if base.B2i32(5 <= uint32(h-9))&base.B2i32(h != 32) != 0 {
		b = d
		goto b
	}
	d = d + 1
	goto h
i:
	s = q
	goto f
b:
	i = Fn28014(m, b, l1)
	a = m.M
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if v == l1&255 {
		goto j
	}
	c = 0
k:
	if b != c {
		goto l
	}
m:
	j = 0
	x = m.T0[l3].(func(*base.Module, int32, int32, int32) int32)(m, j, j, l4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = x
n:
	if 0 < g {
		goto o
	}
	q = g
p:
	goto i
q:
	if c != 0 {
		goto r
	}
	z = Fn28022(m, b)
	a = m.M
	k = z + b
s:
	l = k - 1
	if l2 == 0 {
		o = l
		goto c
	}
	e = l
t:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if base.B2i32(5 <= uint32(n-9))&base.B2i32(n != 32) != 0 {
		o = e
		goto c
	}
	e = e - 1
	goto t
j:
	c = i
	goto k
l:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if w != 0 {
		goto q
	}
	goto m
a:
	return 0
r:
	k = c
	goto s
c:
	A = m.T0[l3].(func(*base.Module, int32, int32, int32) int32)(m, b, o-b+1, l4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = A
	goto n
o:
	p = 1
	if c != 0 {
		f = c + p
		goto g
	}
	q = p
	goto p
}
func Fn14777(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, E, F, G, H, d, I, s, J, t, i, K, b, u, L, v int32
	var N, c, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, e, w, al, x, j, am, f int32
	var y, g, k, l, z, A, an, ao, n, o, p, B, ap, aq, q, ar int32
	var as, C, D, at, h, au int32
	r = 0
	E = m.G0
	m.G0 = E - 32
	F = m.G0
	if F < r {
		goto g
	}
	G = Fn14875(m, l0, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		h = 1
		goto c
	}
	d = -1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if I == 0 {
		h = d
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(s)+132))
	t = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if l2 == 0 {
		goto h
	}
	b = l2
	u = r
i:
	Fn14384(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	v = Fn14386(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	c = Fn14386(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if c == 0 {
		e = d
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	R = Fn14751(m, c, P, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		e = d
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = m.T0[t].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, c, c, T, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		e = d
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = Fn14751(m, c, c, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		e = d
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = m.T0[t].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, c, c, Z, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		e = d
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	ad = Fn14751(m, c, c, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		e = d
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ag = m.T0[J].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v, af, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		e = d
		goto b
	}
	ai = Fn14751(m, c, c, v)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		e = d
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = base.B2i32(ak == 0)
b:
	if b != 0 {
		goto j
	}
d:
	Fn14383(m, u)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	h = e
c:
	au = m.G0
	m.G0 = au + 32
	return h
g:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
h:
	i = Fn14380(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if i == 0 {
		h = d
		goto c
	}
	b = i
	u = i
	goto i
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if w != 0 {
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+24))
	x = al - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	j = *(*int32)(unsafe.Add(a, uint32(b)+32))
	am = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = *(*int32)(unsafe.Add(a, uint32(am+x<<2)))
	if uint32(j) <= uint32(f) {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = j - f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y - g
	k = 1
	l = (y - k) & 15
	if g&k == 0 {
		n = g
		o = l
		goto f
	}
	z = 1
	A = g - z
	if l != 0 {
		n = A
		o = l - z
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao
	n = A
	o = 15
f:
	if j == f+k {
		goto e
	}
	p = o
	B = n
l:
	if p == 0 {
		goto m
	}
	q = p - 1
n:
	if q != 0 {
		goto o
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	C = 15
p:
	D = B - 2
	if D != 0 {
		p = C
		B = D
		goto l
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w - 1
	goto d
m:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq
	q = 15
	goto n
o:
	C = q - 1
	goto p
}
func Fn15229(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, bG, bH, bI, b, bJ, bK, c, bL, ax, bM, bN, bO, ay, bP, bQ int32
	var bR, bS, bT, r, az, bU, bV, bW, bX, s, bY, bZ, b0, b1, b2, b3 int32
	var f, aA, aB, t, j, b4, g, aC, aD, aE, b5, b6, u, v, aF, aG int32
	var aH, aI, aJ, k, l, b7, h, w, x, y, b8, aK, b9, z, n, aL int32
	var aM, aN, A, aO, aP, B, C, aQ, aR, D, E, aS, F, G, aT, H int32
	var I, aU, aV, aW, aX, aY, aZ, a0, a1, ca, J, a2, a3, K, a4, L int32
	var N, a5, O, P, a6, Q, R, a7, a8, S, cb, T, i, U, V, W int32
	var cc, a9, cd, X, o, ba, bb, bc, Y, bd, be, Z, aa, bf, bg, ab int32
	var ac, bh, ad, ae, bi, af, ag, bj, bk, bl, bm, bn, bo, bp, bq, ce int32
	var ah, br, bs, ai, bt, aj, ak, bu, al, am, bv, an, ao, bw, bx, ap int32
	var cf, d, by, cg, bz, aq, ch, p, bA, q, ar, as, bB, bC, ci, cj int32
	var at, au, av, bD, ck, cl, aw, cm, cn, bE, bF, co int32
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bG != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 9
	return 1
o:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	b = Fn14379(m, bI)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if b == 0 {
		d = e
		goto b
	}
	Fn14384(m, b)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	c = Fn14386(m, b)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if c == 0 {
		d = e
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if bM <= 0 {
		goto p
	}
	bN = *(*int32)(unsafe.Add(a, uint32(ax)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	ay = bO & 1
q:
	if ay == 0 {
		goto r
	}
s:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	if bR != 0 {
		goto e
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if bT == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	az = 0
	bU = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if bU != 1 {
		s = az
		goto f
	}
	bV = *(*int32)(unsafe.Add(a, uint32(r)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if bW != 1 {
		s = az
		goto f
	}
	bX = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = base.B2i32(bX == 0)
f:
	if s == 0 {
		goto t
	}
e:
	bY = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bY | 8
t:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b0 = Fn14411(m, c, bZ)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if b0 == 0 {
		d = e
		goto b
	}
	b2 = Fn14497(m, c, 1)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 == 0 {
		d = e
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c != 0 {
		goto u
	}
	aA = 0
v:
	if aA == 0 {
		goto w
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if t != 0 {
		goto x
	}
	j = 1
y:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if t != b4 {
		k = j
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aC < g {
		k = j
		goto c
	}
	if t != 0 {
		goto z
	}
	aD = -1
A:
	if g < aC {
		goto g
	}
	if g <= 0 {
		goto B
	}
	aE = g<<2 - 4
	b5 = *(*int32)(unsafe.Add(a, uint32(f)))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	u = aE + b5
	v = b6 + aE
	aF = g + 1
C:
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(aH) < uint32(aG) {
		k = j
		goto c
	}
	if uint32(aG) < uint32(aH) {
		goto g
	}
	aI = 4
	aJ = aF - 1
	if 2 <= aJ {
		u = u - aI
		v = v - aI
		aF = aJ
		goto C
	}
	l = 0
d:
	if 0 <= l {
		goto D
	}
E:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = 0
	x = *(*int32)(unsafe.Add(a, uint32(h)+4))
	y = x - 1
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if b8&4 != 0 {
		goto F
	}
	if x == 0 {
		goto G
	}
	ca = *(*int32)(unsafe.Add(a, uint32(h)))
	J = *(*int32)(unsafe.Add(a, uint32(ca+y<<2)))
	a2 = 0
	a3 = 16
	K = int32(uint32(J) >> (uint(a3) % 32))
	if K != 0 {
		goto H
	}
	a4 = a2
I:
	if K != 0 {
		goto J
	}
	L = J
K:
	N = int32(uint32(L) >> 8)
	if N != 0 {
		goto L
	}
	a5 = 0
M:
	if N != 0 {
		goto N
	}
	O = L
O:
	P = int32(uint32(O) >> 4)
	if P != 0 {
		goto P
	}
	a6 = 0
Q:
	if P != 0 {
		goto R
	}
	Q = O
S:
	R = int32(uint32(Q) >> 2)
	if R != 0 {
		goto T
	}
	a7 = 0
U:
	if R != 0 {
		goto V
	}
	a8 = Q
W:
	S = y<<5 | base.B2i32(J != a2) | a4 | a5 | a6 | a7 + base.B2i32(1 < uint32(a8))
h:
	if S <= 511 {
		goto X
	}
Y:
	T = 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(i)+4))
	W = V - T
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if cc&4 != 0 {
		goto Z
	}
	if V == 0 {
		goto aa
	}
	ce = *(*int32)(unsafe.Add(a, uint32(i)))
	ah = *(*int32)(unsafe.Add(a, uint32(ce+W<<2)))
	br = 0
	bs = 16
	ai = int32(uint32(ah) >> (uint(bs) % 32))
	if ai != 0 {
		goto ab
	}
	bt = br
ac:
	if ai != 0 {
		goto ad
	}
	aj = ah
ae:
	ak = int32(uint32(aj) >> 8)
	if ak != 0 {
		goto af
	}
	bu = 0
ag:
	if ak != 0 {
		goto ah
	}
	al = aj
ai:
	am = int32(uint32(al) >> 4)
	if am != 0 {
		goto aj
	}
	bv = 0
ak:
	if am != 0 {
		goto al
	}
	an = al
am:
	ao = int32(uint32(an) >> 2)
	if ao != 0 {
		goto an
	}
	bw = 0
ao:
	if ao != 0 {
		goto ap
	}
	bx = an
aq:
	ap = W<<5 | base.B2i32(ah != br) | bt | bu | bv | bw + base.B2i32(1 < uint32(bx))
i:
	if ap < 10001 {
		d = T
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = cf | 256
	d = T
b:
	if b != 0 {
		goto ar
	}
j:
	Fn14383(m, b)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	return d
m:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bH != 0 {
		goto o
	}
	goto n
a:
	return 0
p:
	ay = 0
	goto q
r:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bP | 1
	goto s
u:
	aA = f
	goto v
w:
	if f != 0 {
		goto as
	}
	aB = base.B2i32(c != 0)
at:
	l = aB
	goto d
as:
	aB = -1
	goto at
x:
	j = -1
	goto y
c:
	l = k
	goto d
z:
	aD = 1
	goto A
g:
	k = aD
	goto c
B:
	l = 0
	goto d
D:
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b7 | 8
	goto E
F:
	aK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 0 < aK {
		goto au
	}
	a0 = w
av:
	if x != 0 {
		goto aw
	}
	a1 = 0
ax:
	S = a1
	goto h
au:
	b9 = *(*int32)(unsafe.Add(a, uint32(h)))
	z = b9
	n = y
	aL = w
	aM = aK
	aN = w
ay:
	if n != 0 {
		goto az
	}
	A = -1
aA:
	aO = 0
	aP = 16
	B = *(*int32)(unsafe.Add(a, uint32(z)))
	C = int32(uint32(B) >> (uint(aP) % 32))
	if C != 0 {
		goto aB
	}
	aQ = aO
aC:
	aR = 0
	if C != 0 {
		goto aD
	}
	D = B
aE:
	E = int32(uint32(D) >> 8)
	if E != 0 {
		goto aF
	}
	aS = aR
aG:
	if E != 0 {
		goto aH
	}
	F = D
aI:
	G = int32(uint32(F) >> 4)
	if G != 0 {
		goto aJ
	}
	aT = 0
aK:
	if G != 0 {
		goto aL
	}
	H = F
aM:
	I = int32(uint32(H) >> 2)
	if I != 0 {
		goto aN
	}
	aU = 0
aO:
	if I != 0 {
		goto aP
	}
	aV = H
aQ:
	if n != 0 {
		goto aR
	}
	aW = aQ | base.B2i32(B != aR) | aS | aT | aU + base.B2i32(1 < uint32(aV))
aS:
	aX = (A^-1)&32 + aL + aW
	aY = 1
	aZ = aM - aY
	if aZ != 0 {
		z = z + 4
		n = n - aY
		aL = aX
		aM = aZ
		aN = A
		goto ay
	}
	a0 = aX
	goto av
az:
	A = aN
	goto aA
aB:
	aQ = aP
	goto aC
aD:
	D = C
	goto aE
aF:
	aS = 8
	goto aG
aH:
	F = E
	goto aI
aJ:
	aT = 4
	goto aK
aL:
	H = G
	goto aM
aN:
	aU = 2
	goto aO
aP:
	aV = I
	goto aQ
aR:
	aW = aO
	goto aS
aw:
	a1 = a0
	goto ax
G:
	S = 0
	goto h
H:
	a4 = a3
	goto I
J:
	L = K
	goto K
L:
	a5 = 8
	goto M
N:
	O = N
	goto O
P:
	a6 = 4
	goto Q
R:
	Q = P
	goto S
T:
	a7 = 2
	goto U
V:
	a8 = R
	goto W
X:
	cb = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = cb | 128
	goto Y
Z:
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 0 < a9 {
		goto aT
	}
	bp = U
aU:
	if V != 0 {
		goto aV
	}
	bq = 0
aW:
	ap = bq
	goto i
aT:
	cd = *(*int32)(unsafe.Add(a, uint32(i)))
	X = cd
	o = W
	ba = U
	bb = a9
	bc = U
aX:
	if o != 0 {
		goto aY
	}
	Y = -1
aZ:
	bd = 0
	be = 16
	Z = *(*int32)(unsafe.Add(a, uint32(X)))
	aa = int32(uint32(Z) >> (uint(be) % 32))
	if aa != 0 {
		goto a0
	}
	bf = bd
a1:
	bg = 0
	if aa != 0 {
		goto a2
	}
	ab = Z
a3:
	ac = int32(uint32(ab) >> 8)
	if ac != 0 {
		goto a4
	}
	bh = bg
a5:
	if ac != 0 {
		goto a6
	}
	ad = ab
a7:
	ae = int32(uint32(ad) >> 4)
	if ae != 0 {
		goto a8
	}
	bi = 0
a9:
	if ae != 0 {
		goto ba
	}
	af = ad
bb:
	ag = int32(uint32(af) >> 2)
	if ag != 0 {
		goto bc
	}
	bj = 0
bd:
	if ag != 0 {
		goto be
	}
	bk = af
bf:
	if o != 0 {
		goto bg
	}
	bl = bf | base.B2i32(Z != bg) | bh | bi | bj + base.B2i32(1 < uint32(bk))
bh:
	bm = (Y^-1)&32 + ba + bl
	bn = 1
	bo = bb - bn
	if bo != 0 {
		X = X + 4
		o = o - bn
		ba = bm
		bb = bo
		bc = Y
		goto aX
	}
	bp = bm
	goto aU
aY:
	Y = bc
	goto aZ
a0:
	bf = be
	goto a1
a2:
	ab = aa
	goto a3
a4:
	bh = 8
	goto a5
a6:
	ad = ac
	goto a7
a8:
	bi = 4
	goto a9
ba:
	af = ae
	goto bb
bc:
	bj = 2
	goto bd
be:
	bk = ag
	goto bf
bg:
	bl = bd
	goto bh
aV:
	bq = bp
	goto aW
aa:
	ap = 0
	goto i
ab:
	bt = bs
	goto ac
ad:
	aj = ai
	goto ae
af:
	bu = 8
	goto ag
ah:
	al = ak
	goto ai
aj:
	bv = 4
	goto ak
al:
	an = am
	goto am
an:
	bw = 2
	goto ao
ap:
	bx = ao
	goto aq
ar:
	by = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if by != 0 {
		goto bi
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bz = cg - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bz
	aq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ch = *(*int32)(unsafe.Add(a, uint32(b)+20))
	p = *(*int32)(unsafe.Add(a, uint32(ch+bz<<2)))
	if uint32(aq) <= uint32(p) {
		goto k
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = aq - p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bA - q
	ar = 1
	as = (bA - ar) & 15
	if q&ar == 0 {
		at = q
		au = as
		goto l
	}
	bB = 1
	bC = q - bB
	if as != 0 {
		at = bC
		au = as - bB
		goto l
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cj
	at = bC
	au = 15
l:
	if aq == p+ar {
		goto k
	}
	av = au
	bD = at
bj:
	if av == 0 {
		goto bk
	}
	aw = av - 1
bl:
	if aw != 0 {
		goto bm
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cn
	bE = 15
bn:
	bF = bD - 2
	if bF != 0 {
		av = bE
		bD = bF
		goto bj
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	goto j
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = by - 1
	goto j
bk:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cl
	aw = 15
	goto bl
bm:
	bE = aw - 1
	goto bn
}
func Fn15272(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, v, c, w, x, y, z, A, i, j, B, C, D, f, k, l int32
	var n, o, d, g, E, F, G, H, I, J, p, e, K, L, N, O int32
	var P, Q, q, R, S, r, s, t, T, U, h, V, u, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	_ = Y
	b = Fn15242(m, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if b == 0 {
		goto g
	}
	c = Fn14179(m, 0, l1, l2, 23383272)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if c == 0 {
		goto h
	}
	if l0 != 0 {
		goto i
	}
j:
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j|B == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if i|C == 0 {
		goto d
	}
	Fn15758(m, b+8, j, A, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = 0
	if b == f {
		goto b
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l == k {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if n == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = f
	g = f
k:
	E = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[136])))
	F = Fn14425(m, l, E)
	a = m.M
	if F != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[137])))
	H = Fn14425(m, n, G)
	a = m.M
	if H != 0 {
		goto c
	}
	if o == 0 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[138])))
	J = Fn14425(m, o, I)
	a = m.M
	if J != 0 {
		goto c
	}
	e = g*28 + 23447360
e:
	if e == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if K == 0 {
		goto m
	}
n:
	N = Fn2078(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N
	O = Fn15172(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	P = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P + 1
b:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q + 1
d:
	q = b + 8
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn15760(m, q, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if r != 0 {
		goto o
	}
p:
	Fn15908(m, c, 8990260, 131)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		aj = *(*int32)(unsafe.Add(a, uint32(b)+76))
		*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj & -61441
		ak = *(*int32)(unsafe.Add(a, uint32(b)+76))
		*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak | 4096
		return b
	}
a:
	return 0
g:
	return 0
h:
	Fn15243(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return 0
i:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn15243(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	goto j
l:
	e = d + 23447360
	goto e
q:
	e = 0
	goto e
c:
	p = d + 28
	if p != 392 {
		d = p
		g = g + 1
		goto k
	}
	goto q
m:
	L = Fn12870(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	goto n
o:
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if 1 < t {
		goto r
	}
	if t != 1 {
		goto s
	}
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	h = U
f:
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	u = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(u)+8))
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	Y = Fn15764(m, q, W, X, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	Fn14151(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	Fn14406(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn15908(m, ag, 8990260, 127)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	goto p
r:
	h = -1
	goto f
s:
	h = 0
	goto f
}
func Fn15304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, r, s, e, j, k, l, n, o, p, c, t, u, v, w, x int32
	var y, z, A, B, g, C, D, h, E, F, q, i, G, H, I, J int32
	var d, K, f, L int32
	b = 0
	r = m.G0
	m.G0 = r - 32
	s = m.G0
	if s < b {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	k = *(*int32)(unsafe.Add(a, uint32(e)+16))
	l = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+64))
	o = *(*int32)(unsafe.Add(a, uint32(e)+68))
	p = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if j == 0 {
		f = b
		goto c
	}
	if k == 0 {
		f = b
		goto c
	}
	c = Fn15956(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c == 0 {
		f = b
		goto c
	}
	u = Fn15961(m, c, 8632053, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		d = b
		goto b
	}
	w = Fn15961(m, c, 8768509, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		d = b
		goto b
	}
	if l != 0 {
		goto e
	}
f:
	if n <= 0 {
		goto g
	}
	A = Fn15960(m, c, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		d = b
		goto b
	}
	g = 132
h:
	if o != 0 {
		goto i
	}
	h = g
j:
	if p != 0 {
		goto k
	}
	q = h
l:
	i = Fn15966(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if i == 0 {
		d = b
		goto b
	}
	H = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, l1, q, i)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn16014(m, i)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	d = H
b:
	Fn15957(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = d
c:
	L = m.G0
	m.G0 = L + 32
	return f
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	y = Fn15961(m, c, 8624217, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		d = b
		goto b
	}
	goto f
g:
	g = 4
	goto h
i:
	C = Fn15961(m, c, 8991905, o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		d = b
		goto b
	}
	h = g | 2
	goto j
k:
	E = Fn15961(m, c, 8426841, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		d = b
		goto b
	}
	q = h | 1
	goto l
}
func Fn15604(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, e, j, k, l, b, n, o, p, q, r, d, c int32
	if l0 == 1 {
		goto f
	}
	switch l0 - 4 {
	case 0:
		goto g
	default:
	case 3:
		goto h
	case 4:
		goto i
	}
b:
	e = Fn15591(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	if e <= 0 {
		c = e
		goto a
	}
	if l0 != 1 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if k != 2 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(l-2) < 4294967293 {
		c = -2
		goto a
	}
d:
	b = Fn15590(m, l0, l1, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if b <= 0 {
		c = b
		goto a
	}
	switch l0 - 2 {
	case 0:
		goto j
	default:
		c = b
	case 5:
		goto k
	case 6:
		goto l
	}
a:
	return c
f:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if f != 0 {
		goto m
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if g == -2 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 2
	goto b
m:
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 1
	goto b
i:
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if i != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 1
	goto b
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if h != 0 {
		goto b
	}
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 2
	goto b
c:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = d
	c = d
	goto a
l:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if r != 1 {
		c = b
		goto a
	}
	d = b
	goto e
k:
	q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if q != 1 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = -2
	return b
j:
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if o != 1 {
		c = b
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(p) < 2 {
		c = b
		goto a
	}
	d = -1
	goto e
}
func Fn15723(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, b, l, n, o, g, p, q, r, s, t, u, h, v, w int32
	var x, y, z, c, f, A, B, C, D, i, E, d int32
	var j, F, G int64
	_, _ = r, w
	e = 0
	k = m.G0
	b = k - 160
	m.G0 = b
	base.MemoryFill(m, b+32, e, int32(80))
	if l0 != 0 {
		goto c
	}
d:
	Fn15026(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn15027(m, 8988734, 665, 8886318)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 6, 147, g, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = -2
b:
	m.G0 = b + 160
	return d
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if q == 0 {
		goto f
	}
	c = b + 112
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 80
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = 8445663
	f = b + 12
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	j = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(f))) = j
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = A
	F = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = G
	B = Fn15719(m, l0, b+112)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		d = e
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = Fn15573(m, D, b+32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if i == 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	d = 1
	goto b
c:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if l&49648 != 0 {
		goto e
	}
	goto d
a:
	return 0
f:
	r = Fn15030(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15027(m, 8988734, 1183, 8997213)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 6, 147, h, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn15031(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn15724(m, l0, -1, 49648, 13, 0, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = y
	goto b
}
func Fn15729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var j, b, k, l, n, h, o, p, q, e, r, s, t, u, v, w int32
	var x, y, z, A, f, B, d, g, C, D, E, c int32
	var i, F, G int64
	_, _, _ = p, s, u
	j = m.G0
	b = j - 80
	m.G0 = b
	if l0 != 0 {
		goto c
	}
d:
	Fn15026(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn15027(m, 8988734, 746, 8755237)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 6, 147, h, h)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = -2
b:
	m.G0 = b + 80
	return c
e:
	if l1 != 0 {
		goto f
	}
	if l6 < 0 {
		goto g
	}
	d = b + 32
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l6
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	g = b + 12
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	i = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(g))) = i
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	F = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = G
	D = Fn15718(m, l0, b+32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = D
	goto b
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k&l3 != 0 {
		goto e
	}
	goto d
a:
	return 0
f:
	p = Fn15030(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = Fn15726(m, l0, -1, l3, l4, l5, l6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if e == -2 {
		goto h
	}
	u = Fn15033(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if e <= 0 {
		c = e
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w == 0 {
		c = 1
		goto b
	}
i:
	x = Fn15724(m, l0, -1, l3, l4, l6, l5)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = x
	goto b
h:
	s = Fn15031(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto i
g:
	Fn15026(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn15027(m, 8988734, 757, 8755237)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 6, 221, f, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = f
	goto b
}
func Fn15812(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t int64
	var N, O, u, P, v, d, Q, i, R, w, e, g, f, l, x, y int32
	var z, b, h, n, S, T, j, A, B, U, V, C, W, c, o, p int32
	var D, E, F, G, X, k, q, H, I, Y, Z, J, aa, r, ab, K int32
	var s, L int32
	t = base.I64_extend_i32_u(l0) << 6
	if int64(uint64(t)>>32) != 0 {
		goto h
	}
	d = base.I32_wrap_i64(t)
	Q = m.G0
	i = Q - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	R = *(*int32)(unsafe.Add(a, _consts[139]))
	if R != 10130 {
		goto b
	}
	if 4294967168 < uint32(d) {
		q = 48
		goto c
	}
	w = 64
	if 4294967168 <= uint32(d) {
		goto i
	}
	if uint32(d) < 11 {
		goto j
	}
	e = (d + 19) & -16
k:
	g = Fn28044(m, e+76)
	a = m.M
	if g == 0 {
		goto l
	}
	f = g - 8
	if 63&g == 0 {
		goto m
	}
	l = g - 4
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	y = (w+g-1)&-64 - 8
	if uint32(y-f) <= 15 {
		goto n
	}
	z = 0
o:
	b = y + z
	h = b - f
	n = x&-8 - h
	if x&3 == 0 {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = 1
	A = 2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n | T&j | A
	B = b + n
	U = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = U | j
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = h | V&j | A
	C = h + f
	W = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = W | j
	Fn28048(m, f, h)
	a = m.M
	c = b
d:
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o&3 == 0 {
		goto e
	}
	p = o & -8
	if uint32(p) <= uint32(e+16) {
		goto e
	}
	D = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e | o&D | 2
	E = c + e
	F = p - e
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = F | 3
	G = c + p
	X = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = X | D
	Fn28048(m, E, F)
	a = m.M
e:
	k = c + 8
f:
	if k == 0 {
		q = 48
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i+12))) = k
	q = 0
c:
	if q != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	L = H
q:
	m.G0 = i + 16
	return L
h:
	Fn15026(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn15027(m, 8986696, 160, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	u = 0
	Fn15028(m, 15, 127, u, u)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		v = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = v
		return v
	}
a:
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	I = d - -64
	if uint32(I) < uint32(d) {
		goto r
	}
	r = Fn15905(m, I, 8986696, 160)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	K = 0
	if r == K {
		s = K
		goto g
	}
	s = (r + 63) & -64
g:
	L = s
	goto q
i:
	*(*int32)(unsafe.Add(a, _consts[31])) = 48
	k = 0
	goto f
j:
	e = 16
	goto k
l:
	k = 0
	goto f
m:
	c = f
	goto d
n:
	z = w
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = S + h
	c = b
	goto d
r:
	Fn15026(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn15027(m, 8986696, 160, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	J = 0
	Fn15028(m, 15, 127, J, J)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	s = 0
	goto g
}
func Fn15853(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, s, b, t, u, f, g, h, i, j, k, o, l, p, v, n int32
	var q, w, r, x, y, e int32
	var c int64
	d = 0
	s = m.G0
	b = s - 80
	m.G0 = b
	if l0 == d {
		goto c
	}
	f = l0
d:
	if l1 == 0 {
		e = d
		goto a
	}
	if f == 0 {
		e = d
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b+72))) = c
	*(*int64)(unsafe.Add(a, uint32(b - -64))) = c
	*(*int64)(unsafe.Add(a, uint32(b+56))) = c
	*(*int64)(unsafe.Add(a, uint32(b+48))) = c
	*(*int64)(unsafe.Add(a, uint32(b+40))) = c
	*(*int64)(unsafe.Add(a, uint32(b+32))) = c
	*(*int64)(unsafe.Add(a, uint32(b+24))) = c
	g = b + 16
	*(*int64)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	h = 64
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	i = Fn28022(m, l1)
	a = m.M
	if uint32(h) <= uint32(i) {
		goto e
	}
	j = i
f:
	if i == 0 {
		goto b
	}
	k = l1
	o = j
	l = g
g:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if p == 0 {
		goto b
	}
	v = p & 223
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(v)
	n = 1
	q = o - n
	if q != 0 {
		k = k + n
		o = q
		l = l + n
		goto g
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	r = Fn15850(m, w, b+4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto h
	}
	if r == 0 {
		e = d
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(r)))
	e = y
a:
	m.G0 = b + 80
	return e
c:
	t = Fn15854(m, 0)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		f = t
		goto d
	}
h:
	return 0
e:
	j = h
	goto f
}
func Fn15892(m *base.Module) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I int32
	_, _, _, _, _ = d, h, j, o, q
	Fn15568(m, 23471604)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	Fn15568(m, 23471716)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn16123(m, 9176328, 32769, 9176621)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn15568(m, 23471828)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn15568(m, 23440220)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn16123(m, 9202532, 32769, 9203405)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = Fn16123(m, 9197095, 32769, 9203363)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15568(m, 23471940)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn15568(m, 23472052)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn16123(m, 8886123, 32769, 9209166)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn16123(m, 9209113, 32769, 9209166)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn15568(m, 23440332)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15568(m, 23440444)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15568(m, 23440780)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15568(m, 23440892)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15568(m, 23440556)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15568(m, 23440668)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15568(m, 23472164)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15568(m, 23547912)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn15568(m, 23472276)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15568(m, 23472388)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15568(m, 23441004)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15568(m, 23441116)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15568(m, 23441228)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn15568(m, 23441340)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn15568(m, 23441452)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn15568(m, 23441564)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		I = 1
		*(*uint8)(unsafe.Add(a, _consts[140])) = uint8(I)
		return
	}
a:
	return
}
func Fn16154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, c, l, r, h, s, t, u, v, w, x, y, n, z, i, o int32
	var d, A, j, e, B, C, D, f, g, k, E, p, F, b int32
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	l = Fn16146(m, c+4, 23539536, 68, 12, 10236)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if l != 0 {
		k = l
		goto d
	}
	h = 0
	s = Fn16111(m, 25701684, 10237)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		b = h
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[141]))
	if u == 0 {
		b = h
		goto b
	}
	if l3 == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, _consts[142]))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w == 1 {
		goto e
	}
	Fn15026(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15027(m, 8985446, 82, 8536959)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 8, 786703, n, n)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	b = h
b:
	m.G0 = c + 16
	return b
g:
	b = 0
	goto b
d:
	if l1 != 0 {
		goto h
	}
i:
	p = 1
	if l2 == 0 {
		b = p
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = F
	b = p
	goto b
a:
	return 0
e:
	i = 0
	o = *(*int32)(unsafe.Add(a, _consts[143]))
	if o == i {
		g = i
		goto f
	}
	d = Fn16522(m, o, c+4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if d < 0 {
		g = i
		goto f
	}
	j = *(*int32)(unsafe.Add(a, _consts[143]))
	e = 0
	if j == e {
		f = e
		goto c
	}
	if d < 0 {
		f = e
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if B <= d {
		f = e
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C+d<<2)))
	f = D
c:
	g = f
f:
	if l3 == 0 {
	}
	if g != 0 {
		k = g
		goto d
	}
	b = 0
	goto b
h:
	E = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	goto i
}
func Fn16156(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, b, i, p, g, q, r, s, t, u, v, w, j, x, k, d int32
	var y, h, e, z, A, B, f, l, n, C, D, c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 4
	if l2 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	i = Fn16146(m, b, 23539344, 48, 4, 10238)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if i == 0 {
		goto f
	}
	l = i
g:
	n = 1
	if l0 == 0 {
		c = n
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	c = n
b:
	m.G0 = b + 16
	return c
e:
	c = 0
	goto b
a:
	return 0
f:
	g = 0
	q = Fn16111(m, 25701684, 10237)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		c = g
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[141]))
	if s == 0 {
		c = g
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[142]))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if base.B2i32(u == 1) == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, _consts[144]))
	if k != 0 {
		goto i
	}
d:
	c = 0
	goto b
h:
	Fn15026(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15027(m, 8985446, 127, 8536861)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 8, 786703, j, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = g
	goto b
j:
	h = *(*int32)(unsafe.Add(a, _consts[144]))
	e = 0
	if h == e {
		f = e
		goto c
	}
	if d < 0 {
		f = e
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if z <= d {
		f = e
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A+d<<2)))
	f = B
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	l = b
	goto g
i:
	d = Fn16522(m, k, b+4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if 0 <= d {
		goto j
	}
	goto d
	goto d
}
func Fn16700(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, O, s, k, f, g, P, Q, R, c, S, t, u, T, U int32
	var l, n, V, v, e, h, W, X, Y, d, Z, w, x, aa, ab, o int32
	var p, ac, y, q, ad, z, A, B, C, ae, D, r, af, E, F, G int32
	var H, I, J, ag, K, L, ah, N, b int32
	i = 0
	j = 1
	if l1 == i {
		b = j
		goto a
	}
	if l0 == l1 {
		b = j
		goto a
	}
	if l0 == 0 {
		goto b
	}
	if l1 == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = O
h:
	if s <= 0 {
		b = j
		goto a
	}
	k = i
	f = i
i:
	g = 0
	if l1 == g {
		c = g
		goto c
	}
	if f < 0 {
		c = g
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	if P <= f {
		c = g
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q+f<<2)))
	c = R
c:
	if c == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	switch S {
	case 0:
		goto j
	case 1:
		goto k
	default:
		b = 0
	}
a:
	return b
b:
	b = 0
	goto a
g:
	s = -1
	goto h
e:
	if l0 == 0 {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = V
m:
	if v <= k {
		goto b
	}
	e = k
n:
	h = 0
	if l0 == h {
		d = h
		goto d
	}
	if e < 0 {
		d = h
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	if W <= e {
		d = h
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X+e<<2)))
	d = Y
d:
	if d == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	switch Z {
	case 0:
		goto o
	case 1:
		goto p
	default:
		b = 0
		goto a
	}
k:
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(u)+4))
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	l = U
	n = T
	goto e
j:
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = t
	n = t
	goto e
l:
	v = -1
	goto m
f:
	ac = *(*int32)(unsafe.Add(a, uint32(o)+4))
	y = 256
	q = ac & y
	ad = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if q != ad&y {
		goto q
	}
	A = Fn14155(m, o, n)
	a = m.M
	if q != 0 {
		goto r
	}
	B = A
s:
	C = B
t:
	if 0 <= C {
		goto u
	}
	L = e + 1
	if l0 == 0 {
		goto v
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = ah
w:
	if L < N {
		e = L
		goto n
	}
	goto b
p:
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	o = aa
	p = ab
	goto f
o:
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = w
	p = w
	goto f
q:
	if q != 0 {
		goto x
	}
	z = 1
y:
	C = z
	goto t
x:
	z = -1
	goto y
r:
	B = 0 - A
	goto s
u:
	ae = *(*int32)(unsafe.Add(a, uint32(p)+4))
	D = 256
	r = ae & D
	af = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if r != af&D {
		goto z
	}
	F = Fn14155(m, p, l)
	a = m.M
	if r != 0 {
		goto A
	}
	G = F
B:
	H = G
C:
	if 0 < H {
		b = 0
		goto a
	}
	I = 1
	J = f + I
	if l1 == 0 {
		goto D
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = ag
E:
	if K <= J {
		b = I
		goto a
	}
	k = e
	f = J
	goto i
z:
	if r != 0 {
		goto F
	}
	E = 1
G:
	H = E
	goto C
F:
	E = -1
	goto G
A:
	G = 0 - F
	goto B
D:
	K = -1
	goto E
v:
	N = -1
	goto w
}
func Fn16708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, b, q, r, h, s, t, u, i, v, j, d, g, f, w, x int32
	var y, e, z, A, B, C, D, E, F, G, H, I, k, l, n, J int32
	var o, c int32
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	q = Fn14335(m, l2, 9297444, b+16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q <= 0 {
		goto d
	}
	h = 0
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = Fn14124(m, l2, s, h, 8520479)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t <= 0 {
		c = h
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	j = v
f:
	if j <= 0 {
		c = 1
		goto a
	}
	d = 0
g:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = 0
	if g == f {
		e = f
		goto c
	}
	if d < 0 {
		e = f
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if w <= d {
		e = f
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x+d<<2)))
	e = y
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b))) = l3 << 1
	z = Fn14335(m, l2, 8558372, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z <= 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = Fn14110(m, l2, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C <= 0 {
		goto i
	}
	E = Fn14312(m, l2, 9299365)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E <= 0 {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	H = Fn16818(m, l2, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if H <= 0 {
		c = 0
		goto a
	}
	k = 1
	l = d + k
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if n == 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	o = J
l:
	if l < o {
		d = l
		goto g
	}
	c = k
a:
	m.G0 = b + 32
	return c
b:
	return 0
d:
	c = 0
	goto a
e:
	j = -1
	goto f
h:
	c = 0
	goto a
i:
	c = 0
	goto a
j:
	c = 0
	goto a
k:
	o = -1
	goto l
}
func Fn16756(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, v, f, w, o, g, i, h, x, y, z, d, A, p, B, C int32
	var j, c, q, D, r, k, E, s, l, F, n, G, t, u, H, I int32
	var J, K, L, N, O, b int32
	e = 0
	v = m.G0
	f = v - 16
	m.G0 = f
	if l0 == e {
		goto e
	}
	if l0 == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = w
g:
	if 0 < o {
		goto h
	}
i:
	k = 0
	if l2 == k {
		b = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = -1
	b = k
a:
	m.G0 = f + 16
	return b
e:
	if l2 == 0 {
		b = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = -1
	b = e
	goto a
j:
	if l2 != 0 {
		goto k
	}
l:
	l = Fn16753(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if l == 0 {
		goto m
	}
	if c != 0 {
		goto n
	}
	n = 0
o:
	G = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = G
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	u = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if u != 0 {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)+20))
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, 0, f+12, t)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	b = N
	goto a
f:
	o = -1
	goto g
h:
	g = e
	i = e
q:
	h = 0
	if l0 == h {
		d = h
		goto c
	}
	if g < 0 {
		d = h
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x <= g {
		d = h
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y+g<<2)))
	d = z
c:
	if d == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	p = A
s:
	B = Fn16144(m, p)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B != l1 {
		goto t
	}
	if i == 0 {
		c = d
		goto d
	}
	j = 0
	if l2 == j {
		b = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = -2
	b = j
	goto a
u:
	if c != 0 {
		goto j
	}
	goto i
d:
	q = g + 1
	if l0 == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = D
w:
	if q < r {
		g = q
		i = c
		goto q
	}
	goto u
r:
	p = 0
	goto s
b:
	return 0
t:
	c = i
	goto d
v:
	r = -1
	goto w
k:
	if c == 0 {
		goto x
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = base.B2i32(0 < E)
y:
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	goto l
x:
	s = 0
	goto y
m:
	b = 0
	goto a
n:
	n = c + 8
	goto o
p:
	H = m.T0[u].(func(*base.Module) int32)(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	J = Fn14179(m, 0, f+12, t, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	b = J
	goto a
}
func Fn16951(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, c, r, k, b, s, t, u, d, e, v, l, n, w, x, y int32
	var z, A, o, B, C, p, f, g, h, i, D, E, q, F, G, H int32
	var I int32
	if l0 != 0 {
		goto f
	}
	Fn15026(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn15027(m, 8989867, 122, 8436293)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = 0
	Fn15028(m, 11, 786690, o, o)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn17047(m, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	p = 0
g:
	return p
b:
	Fn15026(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15027(m, 8989867, i, 8436293)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	q = 0
	Fn15028(m, 11, g, q, q)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn17047(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	if H == 0 {
		goto h
	}
c:
	return 0
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j != 0 {
		b = j
		goto d
	}
	c = Fn16511(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c != 0 {
		goto i
	}
j:
	if c != 0 {
		b = c
		goto d
	}
	k = 0
	f = k
	g = 524303
	h = k
	i = 128
	goto b
d:
	s = Fn16754(m, l1, 16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto e
	}
	if b == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	d = u
l:
	e = Fn14235(m, 23566664, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if e == 0 {
		goto m
	}
	if l2 < d {
		goto n
	}
	l = d
o:
	if l2 < 0 {
		goto p
	}
	n = l
q:
	w = Fn16519(m, b, e, n)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto e
	}
	f = e
	g = 524303
	h = b
	i = 148
	goto b
a:
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 10713
	goto j
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y != 0 {
		p = b
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	return b
k:
	d = -1
	goto l
m:
	f = 0
	g = 524301
	h = b
	i = 144
	goto b
n:
	l = l2
	goto o
p:
	n = d
	goto q
h:
	Fn16515(m, h)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn17021(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, b, z, c, q, h, A, B, C, i, D, r, s, j, E, F int32
	var G, k, H, l, I, J, K, n, L, d, e, o, N, O, P, Q int32
	var R, v, S, T, w, U, t, f, p, V, W, X, g, Y, x, y int32
	u = 0
	if l0 != 0 {
		goto h
	}
i:
	return 0
j:
	if d == 0 {
		goto g
	}
	w = c + 1
	if b == 0 {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	t = U
l:
	if t <= w {
		goto g
	}
	f = w
m:
	p = 0
	if b == p {
		g = p
		goto c
	}
	if f < 0 {
		g = p
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if V <= f {
		g = p
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W+f<<2)))
	g = X
c:
	Y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	x = 1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Y + x
	y = f + x
	if t != y {
		f = y
		goto m
	}
g:
	return 1
h:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	c = z
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	if l2 == -1 {
		goto p
	}
	r = base.B2i32(l2 == 0)
	if c <= c {
		goto q
	}
	l = 0
	if b == l {
		n = l
		goto d
	}
	if c < 0 {
		n = l
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I <= c {
		n = l
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J+c<<2)))
	n = K
d:
	L = *(*int32)(unsafe.Add(a, uint32(n)+8))
	d = r
	e = L
b:
	o = Fn14235(m, 23566812, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if o != 0 {
		goto r
	}
s:
	Fn17050(m, o)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto i
n:
	c = -1
	goto o
p:
	if c == 0 {
		d = 1
		e = u
		goto b
	}
	q = c - 1
	h = 0
	if b == h {
		i = h
		goto e
	}
	if q < 0 {
		i = h
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if A <= q {
		i = h
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B+q<<2)))
	i = C
e:
	D = *(*int32)(unsafe.Add(a, uint32(i)+8))
	d = 0
	e = D
	goto b
q:
	if c == 0 {
		d = r
		e = u
		goto b
	}
	s = c - 1
	j = 0
	if b == j {
		k = j
		goto f
	}
	if s < 0 {
		k = j
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if E <= s {
		k = j
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F+s<<2)))
	k = G
f:
	H = *(*int32)(unsafe.Add(a, uint32(k)+8))
	d = r
	e = H + 1
	goto b
a:
	return 0
r:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = e
	O = Fn16519(m, b, o, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto j
	}
	Fn15026(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn15027(m, 8986606, 233, 8395008)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	v = 0
	Fn15028(m, 11, 524303, v, v)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto s
k:
	t = -1
	goto l
}
func Fn17344(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, r, c, e, l, f, h, i, n, s, o, g, p, q, t, u int32
	var v, w, j, x, y, z, A, B, k, C, D, E, F, b int32
	d = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	if l0 == d {
		b = d
		goto b
	}
	e = 1
	if l1 == 0 {
		b = e
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l == 0 {
		b = e
		goto b
	}
	f = l1
	h = l
	i = d
	n = d
c:
	s = Fn28015(m, 8686214, h)
	a = m.M
	if s != 0 {
		goto d
	}
	if i != 0 {
		goto e
	}
	o = f
	g = f
f:
	p = f + 20
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q != 0 {
		f = p
		h = q
		i = o
		n = g
		goto c
	}
	if g == 0 {
		b = e
		goto b
	}
	t = Fn15979(m, g, c+12)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if y == z {
		b = e
		goto b
	}
	Fn15026(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15027(m, 8980091, 299, 8529500)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 57, 105, k, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	b = k
b:
	m.G0 = c + 16
	return b
e:
	Fn15026(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15027(m, 8966657, 38, 8611696)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	Fn15028(m, 57, 252, 8909657, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	b = 0
	goto b
d:
	o = i
	g = n
	goto f
a:
	return 0
g:
	Fn15026(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15027(m, 8980091, 295, 8529500)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 57, 103, j, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	b = j
	goto b
}
func Fn17575(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var a2, d, a3, i, v, w, z, j, g, b, A, B, k, C, D, E int32
	var F, G, l, H, I, n, J, K, L, N, O, P, Q, R, e, S int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, a4, a5, al, o, am, an, x, y, ao, p, h, c, ap, aq int32
	var q, ar, as, at, au, av, r, aw, ax, s, ay, az, aA, aB, aC, aD int32
	var aE, aF, f, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, aY, a6, aZ, a7, t, a0, a1, u int32
	var a8, a9, ba, bb int64
	a2 = m.G0
	d = a2 - 16
	m.G0 = d
	a3 = *(*int32)(unsafe.Add(a, uint32(l7)))
	i = a3 & 7
	if l8 != 0 {
		if l2 == 0 {
			u = i
		} else {
			v = l0
			w = l1
			z = l2
			j = i
			for {
				if j == 0 {
					a8 = *(*int64)(unsafe.Add(a, uint32(l6)))
					*(*int64)(unsafe.Add(a, uint32(d)+8)) = a8
					g = 8
					b = d + g
					A = *(*int32)(unsafe.Add(a, uint32(b)))
					B = *(*int32)(unsafe.Add(a, uint32(b)+4))
					k = 4
					C = 252645135
					D = (A ^ int32(uint32(B)>>(uint(k)%32))) & C
					E = D<<(uint(k)%32) ^ B
					F = 65535
					G = A ^ D
					l = 16
					H = E&F ^ int32(uint32(G)>>(uint(l)%32))
					I = H ^ E
					n = 2
					J = H<<(uint(l)%32) ^ G
					K = 858993459
					L = (int32(uint32(I)>>(uint(n)%32)) ^ J) & K
					N = L ^ J
					O = L<<(uint(n)%32) ^ I
					P = 16711935
					Q = (int32(uint32(N)>>(uint(g)%32)) ^ O) & P
					R = Q ^ O
					e = 1
					S = Q<<(uint(g)%32) ^ N
					T = 1431655765
					U = (int32(uint32(R)>>(uint(e)%32)) ^ S) & T
					*(*int32)(unsafe.Add(a, uint32(b))) = U ^ S
					*(*int32)(unsafe.Add(a, uint32(b)+4)) = U<<(uint(e)%32) ^ R
					Fn17569(m, b, l3, e)
					a = m.M
					Fn17569(m, b, l4, 0)
					a = m.M
					Fn17569(m, b, l5, e)
					a = m.M
					V = *(*int32)(unsafe.Add(a, uint32(b)))
					W = *(*int32)(unsafe.Add(a, uint32(b)+4))
					X = (V ^ int32(uint32(W)>>(uint(e)%32))) & T
					Y = X ^ V
					Z = X<<(uint(e)%32) ^ W
					aa = (int32(uint32(Y)>>(uint(g)%32)) ^ Z) & P
					ab = aa ^ Z
					ac = aa<<(uint(g)%32) ^ Y
					ad = (int32(uint32(ab)>>(uint(n)%32)) ^ ac) & K
					ae = ad<<(uint(n)%32) ^ ab
					af = ac ^ ad
					ag = ae&F ^ int32(uint32(af)>>(uint(l)%32))
					ah = ag ^ ae
					ai = ag<<(uint(l)%32) ^ af
					aj = (int32(uint32(ah)>>(uint(k)%32)) ^ ai) & C
					*(*int32)(unsafe.Add(a, uint32(b))) = aj ^ ai
					*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj<<(uint(k)%32) ^ ah
					a9 = *(*int64)(unsafe.Add(a, uint32(d)+8))
					*(*int64)(unsafe.Add(a, uint32(l6))) = a9
				} else {
				}
				ak = l6 + j
				a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
				a5 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
				al = a4 ^ a5
				*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(al)
				*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(al)
				o = 1
				am = (j + o) & 7
				an = z - o
				if an != 0 {
					v = v + o
					w = w + o
					z = an
					j = am
					continue
				}
				break
				break
			}
			u = am
		}
	} else {
		if l2 == 0 {
			u = i
		} else {
			x = l0
			y = l1
			ao = l2
			p = i
			for {
				if p == 0 {
					ba = *(*int64)(unsafe.Add(a, uint32(l6)))
					*(*int64)(unsafe.Add(a, uint32(d)+8)) = ba
					h = 8
					c = d + h
					ap = *(*int32)(unsafe.Add(a, uint32(c)))
					aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
					q = 4
					ar = 252645135
					as = (ap ^ int32(uint32(aq)>>(uint(q)%32))) & ar
					at = as<<(uint(q)%32) ^ aq
					au = 65535
					av = ap ^ as
					r = 16
					aw = at&au ^ int32(uint32(av)>>(uint(r)%32))
					ax = aw ^ at
					s = 2
					ay = aw<<(uint(r)%32) ^ av
					az = 858993459
					aA = (int32(uint32(ax)>>(uint(s)%32)) ^ ay) & az
					aB = aA ^ ay
					aC = aA<<(uint(s)%32) ^ ax
					aD = 16711935
					aE = (int32(uint32(aB)>>(uint(h)%32)) ^ aC) & aD
					aF = aE ^ aC
					f = 1
					aG = aE<<(uint(h)%32) ^ aB
					aH = 1431655765
					aI = (int32(uint32(aF)>>(uint(f)%32)) ^ aG) & aH
					*(*int32)(unsafe.Add(a, uint32(c))) = aI ^ aG
					*(*int32)(unsafe.Add(a, uint32(c)+4)) = aI<<(uint(f)%32) ^ aF
					Fn17569(m, c, l3, f)
					a = m.M
					Fn17569(m, c, l4, 0)
					a = m.M
					Fn17569(m, c, l5, f)
					a = m.M
					aJ = *(*int32)(unsafe.Add(a, uint32(c)))
					aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
					aL = (aJ ^ int32(uint32(aK)>>(uint(f)%32))) & aH
					aM = aL ^ aJ
					aN = aL<<(uint(f)%32) ^ aK
					aO = (int32(uint32(aM)>>(uint(h)%32)) ^ aN) & aD
					aP = aO ^ aN
					aQ = aO<<(uint(h)%32) ^ aM
					aR = (int32(uint32(aP)>>(uint(s)%32)) ^ aQ) & az
					aS = aR<<(uint(s)%32) ^ aP
					aT = aQ ^ aR
					aU = aS&au ^ int32(uint32(aT)>>(uint(r)%32))
					aV = aU ^ aS
					aW = aU<<(uint(r)%32) ^ aT
					aX = (int32(uint32(aV)>>(uint(q)%32)) ^ aW) & ar
					*(*int32)(unsafe.Add(a, uint32(c))) = aX ^ aW
					*(*int32)(unsafe.Add(a, uint32(c)+4)) = aX<<(uint(q)%32) ^ aV
					bb = *(*int64)(unsafe.Add(a, uint32(d)+8))
					*(*int64)(unsafe.Add(a, uint32(l6))) = bb
				} else {
				}
				aY = l6 + p
				a6 = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
				aZ = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
				*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(aZ)
				a7 = aZ ^ a6
				*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(a7)
				t = 1
				a0 = (p + t) & 7
				a1 = ao - t
				if a1 != 0 {
					x = x + t
					y = y + t
					ao = a1
					p = a0
					continue
				}
				break
				break
			}
			u = a0
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = u
	m.G0 = d + 16
	return
}
func Fn17586(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, j, k, d, g, l, e, f, b, n, p, o, c int32
	if l2 == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = i + l2<<3
	if uint32(j) < uint32(i) {
		goto b
	}
	k = h
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k + int32(uint32(l2)>>29)
	d = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if d != 0 {
		goto d
	}
	f = l1
	b = l2
e:
	n = int32(uint32(b) >> 6)
	if n != 0 {
		goto f
	}
	o = f
	c = b
g:
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = c
	if c == 0 {
		goto a
	}
	base.MemoryCopy(m, l0+28, o, c)
a:
	return 1
b:
	k = h + 1
	goto c
f:
	Fn17587(m, l0, f, n)
	a = m.M
	o = f + b&-64
	c = b & 63
	goto g
h:
	if l2 != 0 {
		goto i
	}
j:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = p + l2
	return 1
d:
	g = l0 + 28
	l = g + d
	if uint32(l2+d|l2) < 64 {
		goto h
	}
	e = 64 - d
	if e != 0 {
		goto k
	}
l:
	Fn17587(m, l0, g, 1)
	a = m.M
	base.MemoryFill(m, g, int32(0), int32(68))
	f = l1 + e
	b = l2 - e
	goto e
k:
	base.MemoryCopy(m, l, l1, e)
	goto l
i:
	base.MemoryCopy(m, l, l1, l2)
	goto j
}
func Fn17692(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cK, cL, cM, cN, bD, cE, cO, bE, c4, c5, c6, c7, b, cP, cF, f int32
	var h, ap, aq, bF, bG, bH, bI, bJ, bK, ar, bL, as, bM, bN, i, at int32
	var bO, bP, j, bQ, k, bR, l, n, bS, bT, o, p, q, r, bU, bV int32
	var s, t, u, v, bW, bX, au, w, x, bY, y, bZ, z, b0, A, B int32
	var C, D, E, F, G, H, I, J, K, av, b1, cQ, aw, ax, b2, ay int32
	var az, b3, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, d int32
	var b4, aN, b5, aO, b6, aP, b7, aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, cR, b8, cS, cG, cT, cU, cV, b9, a0, cH, c8, c9, da, db, dc int32
	var c, cW, cI, g, L, a1, a2, ca, cb, cc, cd, ce, cf, a3, cg, a4 int32
	var ch, ci, N, a5, cj, ck, O, cl, P, cm, Q, R, cn, co, S, T int32
	var U, V, cp, cq, W, X, Y, Z, cr, cs, a6, aa, ab, ct, ac, cu int32
	var ad, cv, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, a7, cw, cX int32
	var a8, a9, cx, ba, bb, cy, bc, bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var bm, bn, bo, e, cz, bp, cA, bq, cB, br, cC, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, cY, cD, cZ, cJ, c0, c1, c2, c3, bC int32
	if l2 == 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cM = cL + l2<<3
	if uint32(cM) < uint32(cL) {
		goto c
	}
	cN = cK
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cM
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cN + int32(uint32(l2)>>29)
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if bD != 0 {
		goto e
	}
	b9 = l1
	a0 = l2
f:
	cH = int32(uint32(a0) >> 6)
	if cH != 0 {
		goto g
	}
	c3 = b9
	bC = a0
h:
	if bC == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = bC
	if bC == 0 {
		goto a
	}
	base.MemoryCopy(m, l0+24, c3, bC)
a:
	return 1
c:
	cN = cK + 1
	goto d
g:
	if cH != 0 {
		goto i
	}
b:
	c3 = b9 + a0&-64
	bC = a0 & 63
	goto h
j:
	if l2 != 0 {
		goto k
	}
l:
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = c8 + l2
	return 1
e:
	cE = l0 + 24
	cO = cE + bD
	if uint32(l2+bD|l2) < 64 {
		goto j
	}
	bE = 64 - bD
	if bE != 0 {
		goto m
	}
n:
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = cE
	cP = 1
	cF = c4
	f = c5
	h = c6
	ap = c7
o:
	aq = 16
	bF = *(*int32)(unsafe.Add(a, uint32(b+aq)))
	bG = *(*int32)(unsafe.Add(a, uint32(b+32)))
	bH = *(*int32)(unsafe.Add(a, uint32(b+48)))
	bI = *(*int32)(unsafe.Add(a, uint32(b)))
	bJ = *(*int32)(unsafe.Add(a, uint32(b+36)))
	bK = *(*int32)(unsafe.Add(a, uint32(b+52)))
	ar = 4
	bL = *(*int32)(unsafe.Add(a, uint32(b+ar)))
	as = 20
	bM = *(*int32)(unsafe.Add(a, uint32(b+as)))
	bN = 7
	i = base.I32_rotl(bI+(cF+((h^ap)&f^ap))-680876936, bN) + f
	at = 12
	bO = *(*int32)(unsafe.Add(a, uint32(b+at)))
	bP = *(*int32)(unsafe.Add(a, uint32(b+8)))
	j = base.I32_rotl(ap+bL+(i&(f^h)^h)-389564586, at) + i
	bQ = 17
	k = base.I32_rotl(h+bP+(j&(i^f)^f)+606105819, bQ) + j
	bR = 22
	l = base.I32_rotl(f+bO+(k&(i^j)^i)-1044525330, bR) + k
	n = base.I32_rotl(bF+i+(l&(j^k)^j)-176418897, bN) + l
	bS = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bT = *(*int32)(unsafe.Add(a, uint32(b+24)))
	o = base.I32_rotl(j+bM+(n&(l^k)^k)+1200080426, at) + n
	p = base.I32_rotl(bT+k+(o&(l^n)^l)-1473231341, bQ) + o
	q = base.I32_rotl(bS+l+(p&(o^n)^n)-45705983, bR) + p
	r = base.I32_rotl(bG+n+(q&(p^o)^o)+1770035416, bN) + q
	bU = *(*int32)(unsafe.Add(a, uint32(b+44)))
	bV = *(*int32)(unsafe.Add(a, uint32(b+40)))
	s = base.I32_rotl(o+bJ+(r&(p^q)^p)-1958414417, at) + r
	t = base.I32_rotl(bV+p+(s&(q^r)^q)-42063, bQ) + s
	u = base.I32_rotl(bU+q+(t&(s^r)^r)-1990404162, bR) + t
	v = base.I32_rotl(bH+r+(u&(s^t)^s)+1804603682, bN) + u
	bW = *(*int32)(unsafe.Add(a, uint32(b+60)))
	bX = *(*int32)(unsafe.Add(a, uint32(b+56)))
	au = base.I32_rotl(s+bK+(v&(t^u)^t)-40341101, at) + v
	w = base.I32_rotl(bX+t+(au&(u^v)^u)-1502002290, bQ) + au
	x = base.I32_rotl(bW+u+(w&(v^au)^v)+1236535329, bR) + w
	bY = 5
	y = base.I32_rotl(bL+v+((x^w)&au^w)-165796510, bY) + x
	bZ = 9
	z = base.I32_rotl(au+bT+((x^y)&w^x)-1069501632, bZ) + y
	b0 = 14
	A = base.I32_rotl(w+bU+((z^y)&x^y)+643717713, b0) + z
	B = base.I32_rotl(x+bI+((A^z)&y^z)-373897302, as) + A
	C = base.I32_rotl(bM+y+((B^A)&z^A)-701558691, bY) + B
	D = base.I32_rotl(z+bV+((B^C)&A^B)+38016083, bZ) + C
	E = base.I32_rotl(A+bW+((D^C)&B^C)-660478335, b0) + D
	F = base.I32_rotl(B+bF+((E^D)&C^D)-405537848, as) + E
	G = base.I32_rotl(bJ+C+((F^E)&D^E)+568446438, bY) + F
	H = base.I32_rotl(D+bX+((F^G)&E^F)-1019803690, bZ) + G
	I = base.I32_rotl(E+bO+((H^G)&F^G)-187363961, b0) + H
	J = base.I32_rotl(F+bG+((I^H)&G^H)+1163531501, as) + I
	K = base.I32_rotl(bK+G+((J^I)&H^I)-1444681467, bY) + J
	av = base.I32_rotl(H+bP+((J^K)&I^J)-51403784, bZ) + K
	b1 = base.I32_rotl(I+bS+((av^K)&J^K)+1735328473, b0) + av
	cQ = b1 ^ av
	aw = base.I32_rotl(J+bH+(cQ&K^av)-1926607734, as) + b1
	ax = base.I32_rotl(bM+K+(cQ^aw)-378558, ar) + aw
	b2 = 11
	ay = base.I32_rotl(av+bG+(aw^b1^ax)-2022574463, b2) + ax
	az = base.I32_rotl(b1+bU+(ay^(aw^ax))+1839030562, aq) + ay
	b3 = 23
	aA = base.I32_rotl(aw+bX+(ay^ax^az)-35309556, b3) + az
	aB = base.I32_rotl(bL+ax+(az^ay^aA)-1530992060, ar) + aA
	aC = base.I32_rotl(ay+bF+(aA^az^aB)+1272893353, b2) + aB
	aD = base.I32_rotl(az+bS+(aC^(aA^aB))-155497632, aq) + aC
	aE = base.I32_rotl(aA+bV+(aC^aB^aD)-1094730640, b3) + aD
	aF = base.I32_rotl(bK+aB+(aD^aC^aE)+681279174, ar) + aE
	aG = base.I32_rotl(aC+bI+(aE^aD^aF)-358537222, b2) + aF
	aH = base.I32_rotl(aD+bO+(aG^(aE^aF))-722521979, aq) + aG
	aI = base.I32_rotl(aE+bT+(aG^aF^aH)+76029189, b3) + aH
	aJ = base.I32_rotl(bJ+aF+(aH^aG^aI)-640364487, ar) + aI
	aK = base.I32_rotl(aG+bH+(aI^aH^aJ)-421815835, b2) + aJ
	aL = base.I32_rotl(aH+bW+(aI^aJ^aK)+530742520, aq) + aK
	aM = base.I32_rotl(aI+bP+(aK^aJ^aL)-995338651, b3) + aL
	d = -1
	b4 = 6
	aN = base.I32_rotl(bI+aJ+(aM|(aK^d)^aL)-198630844, b4) + aM
	b5 = 10
	aO = base.I32_rotl(aK+bS+(aN|(aL^d)^aM)+1126891415, b5) + aN
	b6 = 15
	aP = base.I32_rotl(aL+bX+(aO|(aM^d)^aN)-1416354905, b6) + aO
	b7 = 21
	aQ = base.I32_rotl(aM+bM+(aP|(aN^d)^aO)-57434055, b7) + aP
	aR = base.I32_rotl(bH+aN+(aQ|(aO^d)^aP)+1700485571, b4) + aQ
	aS = base.I32_rotl(aO+bO+(aR|(aP^d)^aQ)-1894986606, b5) + aR
	aT = base.I32_rotl(aP+bV+(aS|(aQ^d)^aR)-1051523, b6) + aS
	aU = base.I32_rotl(aQ+bL+(aT|(aR^d)^aS)-2054922799, b7) + aT
	aV = base.I32_rotl(bG+aR+(aU|(aS^d)^aT)+1873313359, b4) + aU
	aW = base.I32_rotl(aS+bW+(aV|(aT^d)^aU)-30611744, b5) + aV
	aX = base.I32_rotl(aT+bT+(aW|(aU^d)^aV)-1560198380, b6) + aW
	aY = base.I32_rotl(aU+bK+(aX|(aV^d)^aW)+1309151649, b7) + aX
	aZ = base.I32_rotl(bF+aV+(aY|(aW^d)^aX)-145523070, b4) + aY
	cR = cF + aZ
	*(*int32)(unsafe.Add(a, uint32(l0))) = cR
	b8 = base.I32_rotl(aW+bU+(aZ|(aX^d)^aY)-1120210379, b5) + aZ
	cS = b8 + ap
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cS
	cG = base.I32_rotl(aX+bP+(b8|(aY^d)^aZ)+718787259, b6) + b8
	cT = cG + h
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cT
	cU = cG + f + base.I32_rotl(aY+bJ+(cG|(aZ^d)^b8)-343485551, b7)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cU
	cV = cP - 1
	if cV != 0 {
		b = b - -64
		cP = cV
		cF = cR
		f = cU
		h = cT
		ap = cS
		goto o
	}
	base.MemoryFill(m, cE, int32(0), int32(68))
	b9 = l1 + bE
	a0 = l2 - bE
	goto f
m:
	base.MemoryCopy(m, cO, l1, bE)
	goto n
k:
	base.MemoryCopy(m, cO, l1, l2)
	goto l
i:
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	da = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	db = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = b9
	cW = cH
	cI = c9
	g = da
	L = db
	a1 = dc
p:
	a2 = 16
	ca = *(*int32)(unsafe.Add(a, uint32(c+a2)))
	cb = *(*int32)(unsafe.Add(a, uint32(c+32)))
	cc = *(*int32)(unsafe.Add(a, uint32(c+48)))
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	ce = *(*int32)(unsafe.Add(a, uint32(c+36)))
	cf = *(*int32)(unsafe.Add(a, uint32(c+52)))
	a3 = 4
	cg = *(*int32)(unsafe.Add(a, uint32(c+a3)))
	a4 = 20
	ch = *(*int32)(unsafe.Add(a, uint32(c+a4)))
	ci = 7
	N = base.I32_rotl(cd+(cI+((L^a1)&g^a1))-680876936, ci) + g
	a5 = 12
	cj = *(*int32)(unsafe.Add(a, uint32(c+a5)))
	ck = *(*int32)(unsafe.Add(a, uint32(c+8)))
	O = base.I32_rotl(a1+cg+(N&(g^L)^L)-389564586, a5) + N
	cl = 17
	P = base.I32_rotl(L+ck+(O&(N^g)^g)+606105819, cl) + O
	cm = 22
	Q = base.I32_rotl(g+cj+(P&(N^O)^N)-1044525330, cm) + P
	R = base.I32_rotl(ca+N+(Q&(O^P)^O)-176418897, ci) + Q
	cn = *(*int32)(unsafe.Add(a, uint32(c+28)))
	co = *(*int32)(unsafe.Add(a, uint32(c+24)))
	S = base.I32_rotl(O+ch+(R&(Q^P)^P)+1200080426, a5) + R
	T = base.I32_rotl(co+P+(S&(Q^R)^Q)-1473231341, cl) + S
	U = base.I32_rotl(cn+Q+(T&(S^R)^R)-45705983, cm) + T
	V = base.I32_rotl(cb+R+(U&(T^S)^S)+1770035416, ci) + U
	cp = *(*int32)(unsafe.Add(a, uint32(c+44)))
	cq = *(*int32)(unsafe.Add(a, uint32(c+40)))
	W = base.I32_rotl(S+ce+(V&(T^U)^T)-1958414417, a5) + V
	X = base.I32_rotl(cq+T+(W&(U^V)^U)-42063, cl) + W
	Y = base.I32_rotl(cp+U+(X&(W^V)^V)-1990404162, cm) + X
	Z = base.I32_rotl(cc+V+(Y&(W^X)^W)+1804603682, ci) + Y
	cr = *(*int32)(unsafe.Add(a, uint32(c+60)))
	cs = *(*int32)(unsafe.Add(a, uint32(c+56)))
	a6 = base.I32_rotl(W+cf+(Z&(X^Y)^X)-40341101, a5) + Z
	aa = base.I32_rotl(cs+X+(a6&(Y^Z)^Y)-1502002290, cl) + a6
	ab = base.I32_rotl(cr+Y+(aa&(Z^a6)^Z)+1236535329, cm) + aa
	ct = 5
	ac = base.I32_rotl(cg+Z+((ab^aa)&a6^aa)-165796510, ct) + ab
	cu = 9
	ad = base.I32_rotl(a6+co+((ab^ac)&aa^ab)-1069501632, cu) + ac
	cv = 14
	ae = base.I32_rotl(aa+cp+((ad^ac)&ab^ac)+643717713, cv) + ad
	af = base.I32_rotl(ab+cd+((ae^ad)&ac^ad)-373897302, a4) + ae
	ag = base.I32_rotl(ch+ac+((af^ae)&ad^ae)-701558691, ct) + af
	ah = base.I32_rotl(ad+cq+((af^ag)&ae^af)+38016083, cu) + ag
	ai = base.I32_rotl(ae+cr+((ah^ag)&af^ag)-660478335, cv) + ah
	aj = base.I32_rotl(af+ca+((ai^ah)&ag^ah)-405537848, a4) + ai
	ak = base.I32_rotl(ce+ag+((aj^ai)&ah^ai)+568446438, ct) + aj
	al = base.I32_rotl(ah+cs+((aj^ak)&ai^aj)-1019803690, cu) + ak
	am = base.I32_rotl(ai+cj+((al^ak)&aj^ak)-187363961, cv) + al
	an = base.I32_rotl(aj+cb+((am^al)&ak^al)+1163531501, a4) + am
	ao = base.I32_rotl(cf+ak+((an^am)&al^am)-1444681467, ct) + an
	a7 = base.I32_rotl(al+ck+((an^ao)&am^an)-51403784, cu) + ao
	cw = base.I32_rotl(am+cn+((a7^ao)&an^ao)+1735328473, cv) + a7
	cX = cw ^ a7
	a8 = base.I32_rotl(an+cc+(cX&ao^a7)-1926607734, a4) + cw
	a9 = base.I32_rotl(ch+ao+(cX^a8)-378558, a3) + a8
	cx = 11
	ba = base.I32_rotl(a7+cb+(a8^cw^a9)-2022574463, cx) + a9
	bb = base.I32_rotl(cw+cp+(ba^(a8^a9))+1839030562, a2) + ba
	cy = 23
	bc = base.I32_rotl(a8+cs+(ba^a9^bb)-35309556, cy) + bb
	bd = base.I32_rotl(cg+a9+(bb^ba^bc)-1530992060, a3) + bc
	be = base.I32_rotl(ba+ca+(bc^bb^bd)+1272893353, cx) + bd
	bf = base.I32_rotl(bb+cn+(be^(bc^bd))-155497632, a2) + be
	bg = base.I32_rotl(bc+cq+(be^bd^bf)-1094730640, cy) + bf
	bh = base.I32_rotl(cf+bd+(bf^be^bg)+681279174, a3) + bg
	bi = base.I32_rotl(be+cd+(bg^bf^bh)-358537222, cx) + bh
	bj = base.I32_rotl(bf+cj+(bi^(bg^bh))-722521979, a2) + bi
	bk = base.I32_rotl(bg+co+(bi^bh^bj)+76029189, cy) + bj
	bl = base.I32_rotl(ce+bh+(bj^bi^bk)-640364487, a3) + bk
	bm = base.I32_rotl(bi+cc+(bk^bj^bl)-421815835, cx) + bl
	bn = base.I32_rotl(bj+cr+(bk^bl^bm)+530742520, a2) + bm
	bo = base.I32_rotl(bk+ck+(bm^bl^bn)-995338651, cy) + bn
	e = -1
	cz = 6
	bp = base.I32_rotl(cd+bl+(bo|(bm^e)^bn)-198630844, cz) + bo
	cA = 10
	bq = base.I32_rotl(bm+cn+(bp|(bn^e)^bo)+1126891415, cA) + bp
	cB = 15
	br = base.I32_rotl(bn+cs+(bq|(bo^e)^bp)-1416354905, cB) + bq
	cC = 21
	bs = base.I32_rotl(bo+ch+(br|(bp^e)^bq)-57434055, cC) + br
	bt = base.I32_rotl(cc+bp+(bs|(bq^e)^br)+1700485571, cz) + bs
	bu = base.I32_rotl(bq+cj+(bt|(br^e)^bs)-1894986606, cA) + bt
	bv = base.I32_rotl(br+cq+(bu|(bs^e)^bt)-1051523, cB) + bu
	bw = base.I32_rotl(bs+cg+(bv|(bt^e)^bu)-2054922799, cC) + bv
	bx = base.I32_rotl(cb+bt+(bw|(bu^e)^bv)+1873313359, cz) + bw
	by = base.I32_rotl(bu+cr+(bx|(bv^e)^bw)-30611744, cA) + bx
	bz = base.I32_rotl(bv+co+(by|(bw^e)^bx)-1560198380, cB) + by
	bA = base.I32_rotl(bw+cf+(bz|(bx^e)^by)+1309151649, cC) + bz
	bB = base.I32_rotl(ca+bx+(bA|(by^e)^bz)-145523070, cz) + bA
	cY = cI + bB
	*(*int32)(unsafe.Add(a, uint32(l0))) = cY
	cD = base.I32_rotl(by+cp+(bB|(bz^e)^bA)-1120210379, cA) + bB
	cZ = cD + a1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cZ
	cJ = base.I32_rotl(bz+ck+(cD|(bA^e)^bB)+718787259, cB) + cD
	c0 = cJ + L
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c0
	c1 = cJ + g + base.I32_rotl(bA+ce+(cJ|(bB^e)^cD)-343485551, cC)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c1
	c2 = cW - 1
	if c2 != 0 {
		c = c - -64
		cW = c2
		cI = cY
		g = c1
		L = c0
		a1 = cZ
		goto p
	}
	goto b
	goto b
}
func Fn17768(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, j, k, d, g, l, e, f, b, n, p, o, c int32
	if l2 == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = i + l2<<3
	if uint32(j) < uint32(i) {
		goto b
	}
	k = h
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k + int32(uint32(l2)>>29)
	d = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if d != 0 {
		goto d
	}
	f = l1
	b = l2
e:
	n = int32(uint32(b) >> 6)
	if n != 0 {
		goto f
	}
	o = f
	c = b
g:
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = c
	if c == 0 {
		goto a
	}
	base.MemoryCopy(m, l0+28, o, c)
a:
	return 1
b:
	k = h + 1
	goto c
f:
	Fn17769(m, l0, f, n)
	a = m.M
	o = f + b&-64
	c = b & 63
	goto g
h:
	if l2 != 0 {
		goto i
	}
j:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = p + l2
	return 1
d:
	g = l0 + 28
	l = g + d
	if uint32(l2+d|l2) < 64 {
		goto h
	}
	e = 64 - d
	if e != 0 {
		goto k
	}
l:
	Fn17769(m, l0, g, 1)
	a = m.M
	base.MemoryFill(m, g, int32(0), int32(68))
	f = l1 + e
	b = l2 - e
	goto e
k:
	base.MemoryCopy(m, l, l1, e)
	goto l
i:
	base.MemoryCopy(m, l, l1, l2)
	goto j
}
func Fn17779(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dh, di, dj, dk, b1, ce, dl, b2, fE, b, fF, fG, fH, fI, fJ, fK int32
	var fL, fM, f, dm, G, N, bx, bD, bP, bQ, cf, cg, l, ch, C, d int32
	var dn, fN, fO, fP, ci, fQ, do, fR, fS, fT, fU, dp, fV, fW, fX, fY int32
	var dq, cj, dr, ck, ds, cl, dt, cm, du, cn, dv, co, dw, cp, dx, cq int32
	var dy, cr, dz, cs, dA, ct, dB, cu, dC, q, r, s, dD, t, u, v int32
	var X, aN, dE, Y, aO, dF, Z, aP, dG, aa, aQ, dH, ab, aR, dI, ac int32
	var aS, dJ, ad, aT, dK, ae, aU, dL, af, aV, dM, ag, aW, dN, ah, aX int32
	var dO, ai, aY, dP, aj, aZ, dQ, by, bE, dR, bR, bS, dS, O, b3, dT int32
	var b4, bF, ak, P, bT, dU, j, cv, n, fZ, dV, dW, b5, h, f0, cw int32
	var dX, D, cx, a0, H, al, Q, b6, I, dY, dZ, f1, cy, f2, f3, b7 int32
	var bG, cz, d0, d1, f4, cA, f5, cB, cC, d2, d3, f6, f7, cD, cE, d4 int32
	var d5, f8, cF, cG, d6, d7, f9, cH, cI, d8, am, d9, ga, cJ, cK, ea int32
	var gb, a1, a2, eb, a3, a4, an, gc, a5, ec, ao, gd, a6, ed, ap, ge int32
	var a7, ee, aq, gf, a8, ef, R, gg, ar, eg, a9, gh, bz, eh, bH, gi int32
	var bI, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, b8, bU, eu int32
	var gj, gk, c, gl, gm, gn, gp, gq, gr, gs, gt, g, ev, J, S, bA int32
	var bJ, bV, bW, cL, cM, o, cN, E, e, ew, gu, gv, gw, cO, gx, ex int32
	var gy, gz, gA, gB, ey, gC, gD, gE, gF, ez, cP, eA, cQ, eB, cR, eC int32
	var cS, eD, cT, eE, cU, eF, cV, eG, cW, eH, cX, eI, cY, eJ, cZ, eK int32
	var c0, eL, w, x, y, eM, z, A, B, as, ba, eN, at, bb, eO, au int32
	var bc, eP, av, bd, eQ, aw, be, eR, ax, bf, eS, ay, bg, eT, az, bh int32
	var eU, aA, bi, eV, aB, bj, eW, aC, bk, eX, aD, bl, eY, aE, bm, eZ int32
	var bB, bK, e0, bX, bY, e1, T, b9, e2, ca, bL, aF, U, bZ, e3, k int32
	var c1, p, gG, e4, e5, cb, i, gH, c2, e6, F, c3, bn, K, aG, V int32
	var cc, L, e7, e8, gI, c4, gJ, gK, cd, bM, c5, e9, fa, gL, c6, gM int32
	var c7, c8, fb, fc, gN, gO, c9, da, fd, fe, gP, db, dc, ff, fg, gQ int32
	var dd, de, fh, aH, fi, gR, df, dg, fj, gS, bo, bp, fk, bq, br, aI int32
	var gT, bs, fl, aJ, gU, bt, fm, aK, gV, bu, fn, aL, gW, bv, fo, W int32
	var gX, aM, fp, bw, gY, bC, fq, bN, gZ, bO, fr, fs, ft, fu, fv, fw int32
	var fx, fy, fz, fA, fB, fC, fD, b0 int32
	if l2 == 0 {
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	di = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	dj = di + l2<<3
	if uint32(dj) < uint32(di) {
		goto b
	}
	dk = dh
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = dj
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dk + int32(uint32(l2)>>29)
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if b1 != 0 {
		goto d
	}
	b8 = l1
	bU = l2
e:
	eu = int32(uint32(bU) >> 6)
	if eu != 0 {
		goto f
	}
	fD = b8
	b0 = bU
g:
	if b0 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = b0
	if b0 == 0 {
		goto a
	}
	base.MemoryCopy(m, l0+40, fD, b0)
a:
	return 1
b:
	dk = dh + 1
	goto c
f:
	gk = m.G0
	c = gk + -64
	gl = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	gm = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gr = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	gs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = b8
	ev = eu
	J = gt
	S = gp
	bA = gs
	bJ = gn
	bV = gm
	bW = gr
	cL = gl
	cM = gq
h:
	o = 16
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	E = -16711936
	e = 8
	ew = int32(uint32((cN^base.I32_rotr(cN, o))&E)>>(uint(e)%32)) ^ base.I32_rotr(cN, e)
	*(*int32)(unsafe.Add(a, uint32(c))) = ew
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(g)+7)))
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	cO = 24
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	ex = gu | (gv<<(uint(o)%32) | gw<<(uint(cO)%32) | gx<<(uint(e)%32))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ex
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(g)+11)))
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	ey = gy | (gz<<(uint(o)%32) | gA<<(uint(cO)%32) | gB<<(uint(e)%32))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ey
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+15)))
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(g)+13)))
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(g)+14)))
	ez = gC | (gD<<(uint(o)%32) | gE<<(uint(cO)%32) | gF<<(uint(e)%32))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ez
	cP = *(*int32)(unsafe.Add(a, uint32(g)+16))
	eA = int32(uint32((cP^base.I32_rotr(cP, o))&E)>>(uint(e)%32)) ^ base.I32_rotr(cP, e)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eA
	cQ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	eB = int32(uint32((cQ^base.I32_rotr(cQ, o))&E)>>(uint(e)%32)) ^ base.I32_rotr(cQ, e)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = eB
	cR = *(*int32)(unsafe.Add(a, uint32(g)+24))
	eC = int32(uint32((cR^base.I32_rotr(cR, o))&E)>>(uint(e)%32)) ^ base.I32_rotr(cR, e)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = eC
	cS = *(*int32)(unsafe.Add(a, uint32(g)+28))
	eD = int32(uint32((cS^base.I32_rotr(cS, o))&E)>>(uint(e)%32)) ^ base.I32_rotr(cS, e)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = eD
	cT = *(*int32)(unsafe.Add(a, uint32(g)+32))
	eE = int32(uint32((cT^base.I32_rotr(cT, o))&E)>>(uint(e)%32)) ^ base.I32_rotr(cT, e)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = eE
	cU = *(*int32)(unsafe.Add(a, uint32(g)+36))
	eF = int32(uint32((cU^base.I32_rotr(cU, o))&E)>>(uint(e)%32)) ^ base.I32_rotr(cU, e)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = eF
	cV = *(*int32)(unsafe.Add(a, uint32(g)+40))
	eG = int32(uint32((cV^base.I32_rotr(cV, o))&E)>>(uint(e)%32)) ^ base.I32_rotr(cV, e)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = eG
	cW = *(*int32)(unsafe.Add(a, uint32(g)+44))
	eH = int32(uint32((cW^base.I32_rotr(cW, o))&E)>>(uint(e)%32)) ^ base.I32_rotr(cW, e)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = eH
	cX = *(*int32)(unsafe.Add(a, uint32(g)+48))
	eI = int32(uint32((cX^base.I32_rotr(cX, o))&E)>>(uint(e)%32)) ^ base.I32_rotr(cX, e)
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = eI
	cY = *(*int32)(unsafe.Add(a, uint32(g)+52))
	eJ = int32(uint32((cY^base.I32_rotr(cY, o))&E)>>(uint(e)%32)) ^ base.I32_rotr(cY, e)
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = eJ
	cZ = *(*int32)(unsafe.Add(a, uint32(g)+56))
	eK = int32(uint32((cZ^base.I32_rotr(cZ, o))&E)>>(uint(e)%32)) ^ base.I32_rotr(cZ, e)
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = eK
	c0 = *(*int32)(unsafe.Add(a, uint32(g)+60))
	eL = int32(uint32((c0^base.I32_rotr(c0, o))&E)>>(uint(e)%32)) ^ base.I32_rotr(c0, e)
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = eL
	w = 26
	x = 21
	y = 7
	eM = base.I32_rotl(S, w) ^ base.I32_rotl(S, x) ^ base.I32_rotl(S, y) + cL + ((bJ^bV)&S ^ bV) + ew + 1116352408
	z = 30
	A = 19
	B = 10
	as = eM + ((bA^bW)&J ^ bA&bW + (base.I32_rotl(J, z) ^ base.I32_rotl(J, A) ^ base.I32_rotl(J, B)))
	ba = eM + cM
	eN = bV + (ba&(S^bJ) ^ bJ) + (base.I32_rotl(ba, w) ^ base.I32_rotl(ba, x) ^ base.I32_rotl(ba, y)) + ex + 1899447441
	at = base.I32_rotl(as, z) ^ base.I32_rotl(as, A) ^ base.I32_rotl(as, B) + (as&(J^bA) ^ J&bA) + eN
	bb = eN + bW
	eO = ey + bJ + (bb&(ba^S) ^ S) + (base.I32_rotl(bb, w) ^ base.I32_rotl(bb, x) ^ base.I32_rotl(bb, y)) - 1245643825
	au = base.I32_rotl(at, z) ^ base.I32_rotl(at, A) ^ base.I32_rotl(at, B) + (at&(as^J) ^ as&J) + eO
	bc = eO + bA
	eP = ez + S + (bc&(ba^bb) ^ ba) + (base.I32_rotl(bc, w) ^ base.I32_rotl(bc, x) ^ base.I32_rotl(bc, y)) - 373957723
	av = base.I32_rotl(au, z) ^ base.I32_rotl(au, A) ^ base.I32_rotl(au, B) + (au&(as^at) ^ as&at) + eP
	bd = J + eP
	eQ = ba + eA + (bd&(bb^bc) ^ bb) + (base.I32_rotl(bd, w) ^ base.I32_rotl(bd, x) ^ base.I32_rotl(bd, y)) + 961987163
	aw = base.I32_rotl(av, z) ^ base.I32_rotl(av, A) ^ base.I32_rotl(av, B) + (av&(at^au) ^ at&au) + eQ
	be = as + eQ
	eR = bb + eB + (be&(bd^bc) ^ bc) + (base.I32_rotl(be, w) ^ base.I32_rotl(be, x) ^ base.I32_rotl(be, y)) + 1508970993
	ax = base.I32_rotl(aw, z) ^ base.I32_rotl(aw, A) ^ base.I32_rotl(aw, B) + (aw&(av^au) ^ av&au) + eR
	bf = at + eR
	eS = bc + eC + (bf&(bd^be) ^ bd) + (base.I32_rotl(bf, w) ^ base.I32_rotl(bf, x) ^ base.I32_rotl(bf, y)) - 1841331548
	ay = base.I32_rotl(ax, z) ^ base.I32_rotl(ax, A) ^ base.I32_rotl(ax, B) + (ax&(aw^av) ^ aw&av) + eS
	bg = au + eS
	eT = bd + eD + (bg&(be^bf) ^ be) + (base.I32_rotl(bg, w) ^ base.I32_rotl(bg, x) ^ base.I32_rotl(bg, y)) - 1424204075
	az = base.I32_rotl(ay, z) ^ base.I32_rotl(ay, A) ^ base.I32_rotl(ay, B) + (ay&(ax^aw) ^ ax&aw) + eT
	bh = av + eT
	eU = be + eE + (bh&(bg^bf) ^ bf) + (base.I32_rotl(bh, w) ^ base.I32_rotl(bh, x) ^ base.I32_rotl(bh, y)) - 670586216
	aA = base.I32_rotl(az, z) ^ base.I32_rotl(az, A) ^ base.I32_rotl(az, B) + (az&(ax^ay) ^ ax&ay) + eU
	bi = aw + eU
	eV = bf + eF + (bi&(bh^bg) ^ bg) + (base.I32_rotl(bi, w) ^ base.I32_rotl(bi, x) ^ base.I32_rotl(bi, y)) + 310598401
	aB = base.I32_rotl(aA, z) ^ base.I32_rotl(aA, A) ^ base.I32_rotl(aA, B) + (aA&(ay^az) ^ ay&az) + eV
	bj = ax + eV
	eW = bg + eG + (bj&(bi^bh) ^ bh) + (base.I32_rotl(bj, w) ^ base.I32_rotl(bj, x) ^ base.I32_rotl(bj, y)) + 607225278
	aC = base.I32_rotl(aB, z) ^ base.I32_rotl(aB, A) ^ base.I32_rotl(aB, B) + (aB&(aA^az) ^ aA&az) + eW
	bk = ay + eW
	eX = bh + eH + (bk&(bi^bj) ^ bi) + (base.I32_rotl(bk, w) ^ base.I32_rotl(bk, x) ^ base.I32_rotl(bk, y)) + 1426881987
	aD = base.I32_rotl(aC, z) ^ base.I32_rotl(aC, A) ^ base.I32_rotl(aC, B) + (aC&(aA^aB) ^ aA&aB) + eX
	bl = eX + az
	eY = bi + eI + (bl&(bk^bj) ^ bj) + (base.I32_rotl(bl, w) ^ base.I32_rotl(bl, x) ^ base.I32_rotl(bl, y)) + 1925078388
	aE = base.I32_rotl(aD, z) ^ base.I32_rotl(aD, A) ^ base.I32_rotl(aD, B) + (aD&(aC^aB) ^ aC&aB) + eY
	bm = eY + aA
	eZ = bj + eJ + (bm&(bk^bl) ^ bk) + (base.I32_rotl(bm, w) ^ base.I32_rotl(bm, x) ^ base.I32_rotl(bm, y)) - 2132889090
	bB = base.I32_rotl(aE, z) ^ base.I32_rotl(aE, A) ^ base.I32_rotl(aE, B) + (aE&(aC^aD) ^ aC&aD) + eZ
	bK = eZ + aB
	e0 = bk + eK + (bK&(bl^bm) ^ bl) + (base.I32_rotl(bK, w) ^ base.I32_rotl(bK, x) ^ base.I32_rotl(bK, y)) - 1680079193
	bX = base.I32_rotl(bB, z) ^ base.I32_rotl(bB, A) ^ base.I32_rotl(bB, B) + (bB&(aE^aD) ^ aE&aD) + e0
	bY = aC + e0
	e1 = bl + eL + (bY&(bK^bm) ^ bm) + (base.I32_rotl(bY, w) ^ base.I32_rotl(bY, x) ^ base.I32_rotl(bY, y)) - 1046744716
	T = base.I32_rotl(bX, z) ^ base.I32_rotl(bX, A) ^ base.I32_rotl(bX, B) + (bX&(bB^aE) ^ bB&aE) + e1
	b9 = bB
	e2 = aE
	ca = bK
	bL = bX
	aF = e1 + aD
	U = 23644816
	bZ = bY
	e3 = bm
	k = o
i:
	c1 = 9
	p = 2
	gG = *(*int32)(unsafe.Add(a, uint32(c+(k+c1)&c1<<(uint(p)%32))))
	e4 = 1
	e5 = c + (k+e4)&c1<<(uint(p)%32)
	cb = *(*int32)(unsafe.Add(a, uint32(e5)))
	i = 10
	gH = *(*int32)(unsafe.Add(a, uint32(c+(k+i)&i<<(uint(p)%32))))
	c2 = 8
	e6 = k & c2
	F = c + e6<<(uint(p)%32)
	c3 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bn = 25
	K = 14
	aG = 3
	V = 15
	cc = *(*int32)(unsafe.Add(a, uint32(c+(k-e4)&V<<(uint(p)%32))))
	L = 13
	e7 = cb + gH + (base.I32_rotl(c3, bn) ^ base.I32_rotl(c3, K) ^ int32(uint32(c3)>>(uint(aG)%32))) + (base.I32_rotl(cc, V) ^ base.I32_rotl(cc, L) ^ int32(uint32(cc)>>(uint(i)%32)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7
	e8 = c + (k+p)&i<<(uint(p)%32)
	gI = *(*int32)(unsafe.Add(a, uint32(e8)))
	c4 = 11
	gJ = *(*int32)(unsafe.Add(a, uint32(c+(k+c4)&c4<<(uint(p)%32))))
	gK = *(*int32)(unsafe.Add(a, uint32(F)))
	cd = *(*int32)(unsafe.Add(a, uint32(c+(k+K)&K<<(uint(p)%32))))
	bM = gK + (gG + (base.I32_rotl(cb, bn) ^ base.I32_rotl(cb, K) ^ int32(uint32(cb)>>(uint(aG)%32)))) + (base.I32_rotl(cd, V) ^ base.I32_rotl(cd, L) ^ int32(uint32(cd)>>(uint(i)%32)))
	c5 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	e9 = gI + (gJ + (base.I32_rotl(bM, V) ^ base.I32_rotl(bM, L) ^ int32(uint32(bM)>>(uint(i)%32)))) + (base.I32_rotl(c5, bn) ^ base.I32_rotl(c5, K) ^ int32(uint32(c5)>>(uint(aG)%32)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = e9
	fa = c + (k+aG)&c4<<(uint(p)%32)
	gL = *(*int32)(unsafe.Add(a, uint32(fa)))
	c6 = 12
	gM = *(*int32)(unsafe.Add(a, uint32(c+(k+c6)&c6<<(uint(p)%32))))
	c7 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	c8 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	fb = gL + (gM + (base.I32_rotl(c7, bn) ^ base.I32_rotl(c7, K) ^ int32(uint32(c7)>>(uint(aG)%32)))) + (base.I32_rotl(c8, V) ^ base.I32_rotl(c8, L) ^ int32(uint32(c8)>>(uint(i)%32)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fb
	*(*int32)(unsafe.Add(a, uint32(F))) = bM
	fc = c + (k+4)&c6<<(uint(p)%32)
	gN = *(*int32)(unsafe.Add(a, uint32(fc)))
	gO = *(*int32)(unsafe.Add(a, uint32(c+(k+L)&L<<(uint(p)%32))))
	c9 = *(*int32)(unsafe.Add(a, uint32(F)+20))
	da = *(*int32)(unsafe.Add(a, uint32(F)+8))
	fd = gN + (gO + (base.I32_rotl(c9, bn) ^ base.I32_rotl(c9, K) ^ int32(uint32(c9)>>(uint(aG)%32)))) + (base.I32_rotl(da, V) ^ base.I32_rotl(da, L) ^ int32(uint32(da)>>(uint(i)%32)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fd
	fe = c + (k+5)&L<<(uint(p)%32)
	gP = *(*int32)(unsafe.Add(a, uint32(fe)))
	db = *(*int32)(unsafe.Add(a, uint32(F)+24))
	dc = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ff = cd + gP + (base.I32_rotl(db, bn) ^ base.I32_rotl(db, K) ^ int32(uint32(db)>>(uint(aG)%32))) + (base.I32_rotl(dc, V) ^ base.I32_rotl(dc, L) ^ int32(uint32(dc)>>(uint(i)%32)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = ff
	fg = c + (k+6)&K<<(uint(p)%32)
	gQ = *(*int32)(unsafe.Add(a, uint32(fg)))
	dd = *(*int32)(unsafe.Add(a, uint32(F)+28))
	de = *(*int32)(unsafe.Add(a, uint32(F)+16))
	fh = cc + gQ + (base.I32_rotl(dd, bn) ^ base.I32_rotl(dd, K) ^ int32(uint32(dd)>>(uint(aG)%32))) + (base.I32_rotl(de, V) ^ base.I32_rotl(de, L) ^ int32(uint32(de)>>(uint(i)%32)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fh
	aH = 7
	fi = c + (k+aH)&V<<(uint(p)%32)
	gR = *(*int32)(unsafe.Add(a, uint32(fi)))
	df = *(*int32)(unsafe.Add(a, uint32(c+(e6^c2)<<(uint(p)%32))))
	dg = *(*int32)(unsafe.Add(a, uint32(F)+20))
	fj = gR + bM + (base.I32_rotl(df, bn) ^ base.I32_rotl(df, K) ^ int32(uint32(df)>>(uint(aG)%32))) + (base.I32_rotl(dg, V) ^ base.I32_rotl(dg, L) ^ int32(uint32(dg)>>(uint(i)%32)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fj
	gS = *(*int32)(unsafe.Add(a, uint32(U - -64)))
	bo = 26
	bp = 21
	fk = gS + (e3 + (base.I32_rotl(aF, bo) ^ base.I32_rotl(aF, bp) ^ base.I32_rotl(aF, aH)) + ((ca^bZ)&aF ^ ca)) + bM
	bq = 30
	br = 19
	aI = fk + (base.I32_rotl(T, bq) ^ base.I32_rotl(T, br) ^ base.I32_rotl(T, i) + (T&(b9^bL) ^ b9&bL))
	gT = *(*int32)(unsafe.Add(a, uint32(U+68)))
	bs = e2 + fk
	fl = gT + ca + (bs&(aF^bZ) ^ bZ) + (base.I32_rotl(bs, bo) ^ base.I32_rotl(bs, bp) ^ base.I32_rotl(bs, aH)) + e7
	aJ = base.I32_rotl(aI, bq) ^ base.I32_rotl(aI, br) ^ base.I32_rotl(aI, i) + (aI&(T^bL) ^ T&bL) + fl
	gU = *(*int32)(unsafe.Add(a, uint32(U+72)))
	bt = b9 + fl
	fm = gU + bZ + e9 + (bt&(bs^aF) ^ aF) + (base.I32_rotl(bt, bo) ^ base.I32_rotl(bt, bp) ^ base.I32_rotl(bt, aH))
	aK = base.I32_rotl(aJ, bq) ^ base.I32_rotl(aJ, br) ^ base.I32_rotl(aJ, i) + (aJ&(aI^T) ^ aI&T) + fm
	gV = *(*int32)(unsafe.Add(a, uint32(U+76)))
	bu = bL + fm
	fn = gV + aF + fb + (bu&(bt^bs) ^ bs) + (base.I32_rotl(bu, bo) ^ base.I32_rotl(bu, bp) ^ base.I32_rotl(bu, aH))
	aL = base.I32_rotl(aK, bq) ^ base.I32_rotl(aK, br) ^ base.I32_rotl(aK, i) + (aK&(aI^aJ) ^ aI&aJ) + fn
	gW = *(*int32)(unsafe.Add(a, uint32(U+80)))
	bv = T + fn
	fo = gW + bs + fd + (bv&(bt^bu) ^ bt) + (base.I32_rotl(bv, bo) ^ base.I32_rotl(bv, bp) ^ base.I32_rotl(bv, aH))
	W = base.I32_rotl(aL, bq) ^ base.I32_rotl(aL, br) ^ base.I32_rotl(aL, i) + (aL&(aJ^aK) ^ aJ&aK) + fo
	gX = *(*int32)(unsafe.Add(a, uint32(U+84)))
	aM = aI + fo
	fp = gX + bt + ff + (aM&(bv^bu) ^ bu) + (base.I32_rotl(aM, bo) ^ base.I32_rotl(aM, bp) ^ base.I32_rotl(aM, aH))
	bw = base.I32_rotl(W, bq) ^ base.I32_rotl(W, br) ^ base.I32_rotl(W, i) + (W&(aL^aK) ^ aL&aK) + fp
	gY = *(*int32)(unsafe.Add(a, uint32(U+88)))
	bC = fp + aJ
	fq = gY + bu + fh + (bC&(bv^aM) ^ bv) + (base.I32_rotl(bC, bo) ^ base.I32_rotl(bC, bp) ^ base.I32_rotl(bC, aH))
	bN = base.I32_rotl(bw, bq) ^ base.I32_rotl(bw, br) ^ base.I32_rotl(bw, i) + (bw&(W^aL) ^ W&aL) + fq
	gZ = *(*int32)(unsafe.Add(a, uint32(U+92)))
	bO = fq + aK
	fr = gZ + bv + fj + (bO&(bC^aM) ^ aM) + (base.I32_rotl(bO, bo) ^ base.I32_rotl(bO, bp) ^ base.I32_rotl(bO, aH))
	fs = base.I32_rotl(bN, bq) ^ base.I32_rotl(bN, br) ^ base.I32_rotl(bN, i) + (bN&(bw^W) ^ bw&W) + fr
	ft = fr + aL
	if uint32(k) < 56 {
		T = fs
		b9 = bw
		e2 = W
		ca = bC
		bL = bN
		aF = ft
		U = U + 32
		bZ = bO
		e3 = aM
		k = k + c2
		goto i
	}
	fu = aM + cL
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = fu
	fv = bC + bV
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = fv
	fw = bO + bJ
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = fw
	fx = ft + S
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = fx
	fy = W + cM
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = fy
	fz = bw + bW
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fz
	fA = bN + bA
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fA
	fB = fs + J
	*(*int32)(unsafe.Add(a, uint32(l0))) = fB
	fC = ev - 1
	if fC != 0 {
		g = g - -64
		ev = fC
		J = fB
		S = fx
		bA = fA
		bJ = fw
		bV = fv
		bW = fz
		cL = fu
		cM = fy
		goto h
	}
	fD = b8 + bU&-64
	b0 = bU & 63
	goto g
j:
	if l2 != 0 {
		goto k
	}
l:
	gj = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = gj + l2
	return 1
d:
	ce = l0 + 40
	dl = ce + b1
	if uint32(l2+b1|l2) < 64 {
		goto j
	}
	b2 = 64 - b1
	if b2 != 0 {
		goto m
	}
n:
	fE = m.G0
	b = fE + -64
	fF = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	fG = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = ce
	dm = 1
	G = fM
	N = fI
	bx = fL
	bD = fH
	bP = fG
	bQ = fK
	cf = fF
	cg = fJ
o:
	l = 16
	ch = *(*int32)(unsafe.Add(a, uint32(f)))
	C = -16711936
	d = 8
	dn = int32(uint32((ch^base.I32_rotr(ch, l))&C)>>(uint(d)%32)) ^ base.I32_rotr(ch, d)
	*(*int32)(unsafe.Add(a, uint32(b))) = dn
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	ci = 24
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	do = fN | (fO<<(uint(l)%32) | fP<<(uint(ci)%32) | fQ<<(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = do
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+11)))
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	dp = fR | (fS<<(uint(l)%32) | fT<<(uint(ci)%32) | fU<<(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dp
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+15)))
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+13)))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+14)))
	dq = fV | (fW<<(uint(l)%32) | fX<<(uint(ci)%32) | fY<<(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dq
	cj = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dr = int32(uint32((cj^base.I32_rotr(cj, l))&C)>>(uint(d)%32)) ^ base.I32_rotr(cj, d)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dr
	ck = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ds = int32(uint32((ck^base.I32_rotr(ck, l))&C)>>(uint(d)%32)) ^ base.I32_rotr(ck, d)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ds
	cl = *(*int32)(unsafe.Add(a, uint32(f)+24))
	dt = int32(uint32((cl^base.I32_rotr(cl, l))&C)>>(uint(d)%32)) ^ base.I32_rotr(cl, d)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dt
	cm = *(*int32)(unsafe.Add(a, uint32(f)+28))
	du = int32(uint32((cm^base.I32_rotr(cm, l))&C)>>(uint(d)%32)) ^ base.I32_rotr(cm, d)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = du
	cn = *(*int32)(unsafe.Add(a, uint32(f)+32))
	dv = int32(uint32((cn^base.I32_rotr(cn, l))&C)>>(uint(d)%32)) ^ base.I32_rotr(cn, d)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dv
	co = *(*int32)(unsafe.Add(a, uint32(f)+36))
	dw = int32(uint32((co^base.I32_rotr(co, l))&C)>>(uint(d)%32)) ^ base.I32_rotr(co, d)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dw
	cp = *(*int32)(unsafe.Add(a, uint32(f)+40))
	dx = int32(uint32((cp^base.I32_rotr(cp, l))&C)>>(uint(d)%32)) ^ base.I32_rotr(cp, d)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dx
	cq = *(*int32)(unsafe.Add(a, uint32(f)+44))
	dy = int32(uint32((cq^base.I32_rotr(cq, l))&C)>>(uint(d)%32)) ^ base.I32_rotr(cq, d)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dy
	cr = *(*int32)(unsafe.Add(a, uint32(f)+48))
	dz = int32(uint32((cr^base.I32_rotr(cr, l))&C)>>(uint(d)%32)) ^ base.I32_rotr(cr, d)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dz
	cs = *(*int32)(unsafe.Add(a, uint32(f)+52))
	dA = int32(uint32((cs^base.I32_rotr(cs, l))&C)>>(uint(d)%32)) ^ base.I32_rotr(cs, d)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dA
	ct = *(*int32)(unsafe.Add(a, uint32(f)+56))
	dB = int32(uint32((ct^base.I32_rotr(ct, l))&C)>>(uint(d)%32)) ^ base.I32_rotr(ct, d)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dB
	cu = *(*int32)(unsafe.Add(a, uint32(f)+60))
	dC = int32(uint32((cu^base.I32_rotr(cu, l))&C)>>(uint(d)%32)) ^ base.I32_rotr(cu, d)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dC
	q = 26
	r = 21
	s = 7
	dD = base.I32_rotl(N, q) ^ base.I32_rotl(N, r) ^ base.I32_rotl(N, s) + cf + ((bD^bP)&N ^ bP) + dn + 1116352408
	t = 30
	u = 19
	v = 10
	X = dD + ((bx^bQ)&G ^ bx&bQ + (base.I32_rotl(G, t) ^ base.I32_rotl(G, u) ^ base.I32_rotl(G, v)))
	aN = dD + cg
	dE = bP + (aN&(N^bD) ^ bD) + (base.I32_rotl(aN, q) ^ base.I32_rotl(aN, r) ^ base.I32_rotl(aN, s)) + do + 1899447441
	Y = base.I32_rotl(X, t) ^ base.I32_rotl(X, u) ^ base.I32_rotl(X, v) + (X&(G^bx) ^ G&bx) + dE
	aO = dE + bQ
	dF = dp + bD + (aO&(aN^N) ^ N) + (base.I32_rotl(aO, q) ^ base.I32_rotl(aO, r) ^ base.I32_rotl(aO, s)) - 1245643825
	Z = base.I32_rotl(Y, t) ^ base.I32_rotl(Y, u) ^ base.I32_rotl(Y, v) + (Y&(X^G) ^ X&G) + dF
	aP = dF + bx
	dG = dq + N + (aP&(aN^aO) ^ aN) + (base.I32_rotl(aP, q) ^ base.I32_rotl(aP, r) ^ base.I32_rotl(aP, s)) - 373957723
	aa = base.I32_rotl(Z, t) ^ base.I32_rotl(Z, u) ^ base.I32_rotl(Z, v) + (Z&(X^Y) ^ X&Y) + dG
	aQ = G + dG
	dH = aN + dr + (aQ&(aO^aP) ^ aO) + (base.I32_rotl(aQ, q) ^ base.I32_rotl(aQ, r) ^ base.I32_rotl(aQ, s)) + 961987163
	ab = base.I32_rotl(aa, t) ^ base.I32_rotl(aa, u) ^ base.I32_rotl(aa, v) + (aa&(Y^Z) ^ Y&Z) + dH
	aR = X + dH
	dI = aO + ds + (aR&(aQ^aP) ^ aP) + (base.I32_rotl(aR, q) ^ base.I32_rotl(aR, r) ^ base.I32_rotl(aR, s)) + 1508970993
	ac = base.I32_rotl(ab, t) ^ base.I32_rotl(ab, u) ^ base.I32_rotl(ab, v) + (ab&(aa^Z) ^ aa&Z) + dI
	aS = Y + dI
	dJ = aP + dt + (aS&(aQ^aR) ^ aQ) + (base.I32_rotl(aS, q) ^ base.I32_rotl(aS, r) ^ base.I32_rotl(aS, s)) - 1841331548
	ad = base.I32_rotl(ac, t) ^ base.I32_rotl(ac, u) ^ base.I32_rotl(ac, v) + (ac&(ab^aa) ^ ab&aa) + dJ
	aT = Z + dJ
	dK = aQ + du + (aT&(aR^aS) ^ aR) + (base.I32_rotl(aT, q) ^ base.I32_rotl(aT, r) ^ base.I32_rotl(aT, s)) - 1424204075
	ae = base.I32_rotl(ad, t) ^ base.I32_rotl(ad, u) ^ base.I32_rotl(ad, v) + (ad&(ac^ab) ^ ac&ab) + dK
	aU = aa + dK
	dL = aR + dv + (aU&(aT^aS) ^ aS) + (base.I32_rotl(aU, q) ^ base.I32_rotl(aU, r) ^ base.I32_rotl(aU, s)) - 670586216
	af = base.I32_rotl(ae, t) ^ base.I32_rotl(ae, u) ^ base.I32_rotl(ae, v) + (ae&(ac^ad) ^ ac&ad) + dL
	aV = ab + dL
	dM = aS + dw + (aV&(aU^aT) ^ aT) + (base.I32_rotl(aV, q) ^ base.I32_rotl(aV, r) ^ base.I32_rotl(aV, s)) + 310598401
	ag = base.I32_rotl(af, t) ^ base.I32_rotl(af, u) ^ base.I32_rotl(af, v) + (af&(ad^ae) ^ ad&ae) + dM
	aW = ac + dM
	dN = aT + dx + (aW&(aV^aU) ^ aU) + (base.I32_rotl(aW, q) ^ base.I32_rotl(aW, r) ^ base.I32_rotl(aW, s)) + 607225278
	ah = base.I32_rotl(ag, t) ^ base.I32_rotl(ag, u) ^ base.I32_rotl(ag, v) + (ag&(af^ae) ^ af&ae) + dN
	aX = ad + dN
	dO = aU + dy + (aX&(aV^aW) ^ aV) + (base.I32_rotl(aX, q) ^ base.I32_rotl(aX, r) ^ base.I32_rotl(aX, s)) + 1426881987
	ai = base.I32_rotl(ah, t) ^ base.I32_rotl(ah, u) ^ base.I32_rotl(ah, v) + (ah&(af^ag) ^ af&ag) + dO
	aY = dO + ae
	dP = aV + dz + (aY&(aX^aW) ^ aW) + (base.I32_rotl(aY, q) ^ base.I32_rotl(aY, r) ^ base.I32_rotl(aY, s)) + 1925078388
	aj = base.I32_rotl(ai, t) ^ base.I32_rotl(ai, u) ^ base.I32_rotl(ai, v) + (ai&(ah^ag) ^ ah&ag) + dP
	aZ = dP + af
	dQ = aW + dA + (aZ&(aX^aY) ^ aX) + (base.I32_rotl(aZ, q) ^ base.I32_rotl(aZ, r) ^ base.I32_rotl(aZ, s)) - 2132889090
	by = base.I32_rotl(aj, t) ^ base.I32_rotl(aj, u) ^ base.I32_rotl(aj, v) + (aj&(ah^ai) ^ ah&ai) + dQ
	bE = dQ + ag
	dR = aX + dB + (bE&(aY^aZ) ^ aY) + (base.I32_rotl(bE, q) ^ base.I32_rotl(bE, r) ^ base.I32_rotl(bE, s)) - 1680079193
	bR = base.I32_rotl(by, t) ^ base.I32_rotl(by, u) ^ base.I32_rotl(by, v) + (by&(aj^ai) ^ aj&ai) + dR
	bS = ah + dR
	dS = aY + dC + (bS&(bE^aZ) ^ aZ) + (base.I32_rotl(bS, q) ^ base.I32_rotl(bS, r) ^ base.I32_rotl(bS, s)) - 1046744716
	O = base.I32_rotl(bR, t) ^ base.I32_rotl(bR, u) ^ base.I32_rotl(bR, v) + (bR&(by^aj) ^ by&aj) + dS
	b3 = by
	dT = aj
	b4 = bE
	bF = bR
	ak = dS + ai
	P = 23644816
	bT = bS
	dU = aZ
	j = l
p:
	cv = 9
	n = 2
	fZ = *(*int32)(unsafe.Add(a, uint32(b+(j+cv)&cv<<(uint(n)%32))))
	dV = 1
	dW = b + (j+dV)&cv<<(uint(n)%32)
	b5 = *(*int32)(unsafe.Add(a, uint32(dW)))
	h = 10
	f0 = *(*int32)(unsafe.Add(a, uint32(b+(j+h)&h<<(uint(n)%32))))
	cw = 8
	dX = j & cw
	D = b + dX<<(uint(n)%32)
	cx = *(*int32)(unsafe.Add(a, uint32(D)+8))
	a0 = 25
	H = 14
	al = 3
	Q = 15
	b6 = *(*int32)(unsafe.Add(a, uint32(b+(j-dV)&Q<<(uint(n)%32))))
	I = 13
	dY = b5 + f0 + (base.I32_rotl(cx, a0) ^ base.I32_rotl(cx, H) ^ int32(uint32(cx)>>(uint(al)%32))) + (base.I32_rotl(b6, Q) ^ base.I32_rotl(b6, I) ^ int32(uint32(b6)>>(uint(h)%32)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY
	dZ = b + (j+n)&h<<(uint(n)%32)
	f1 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	cy = 11
	f2 = *(*int32)(unsafe.Add(a, uint32(b+(j+cy)&cy<<(uint(n)%32))))
	f3 = *(*int32)(unsafe.Add(a, uint32(D)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b+(j+H)&H<<(uint(n)%32))))
	bG = f3 + (fZ + (base.I32_rotl(b5, a0) ^ base.I32_rotl(b5, H) ^ int32(uint32(b5)>>(uint(al)%32)))) + (base.I32_rotl(b7, Q) ^ base.I32_rotl(b7, I) ^ int32(uint32(b7)>>(uint(h)%32)))
	cz = *(*int32)(unsafe.Add(a, uint32(D)+12))
	d0 = f1 + (f2 + (base.I32_rotl(bG, Q) ^ base.I32_rotl(bG, I) ^ int32(uint32(bG)>>(uint(h)%32)))) + (base.I32_rotl(cz, a0) ^ base.I32_rotl(cz, H) ^ int32(uint32(cz)>>(uint(al)%32)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d0
	d1 = b + (j+al)&cy<<(uint(n)%32)
	f4 = *(*int32)(unsafe.Add(a, uint32(d1)))
	cA = 12
	f5 = *(*int32)(unsafe.Add(a, uint32(b+(j+cA)&cA<<(uint(n)%32))))
	cB = *(*int32)(unsafe.Add(a, uint32(D)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(D)+4))
	d2 = f4 + (f5 + (base.I32_rotl(cB, a0) ^ base.I32_rotl(cB, H) ^ int32(uint32(cB)>>(uint(al)%32)))) + (base.I32_rotl(cC, Q) ^ base.I32_rotl(cC, I) ^ int32(uint32(cC)>>(uint(h)%32)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d2
	*(*int32)(unsafe.Add(a, uint32(D))) = bG
	d3 = b + (j+4)&cA<<(uint(n)%32)
	f6 = *(*int32)(unsafe.Add(a, uint32(d3)))
	f7 = *(*int32)(unsafe.Add(a, uint32(b+(j+I)&I<<(uint(n)%32))))
	cD = *(*int32)(unsafe.Add(a, uint32(D)+20))
	cE = *(*int32)(unsafe.Add(a, uint32(D)+8))
	d4 = f6 + (f7 + (base.I32_rotl(cD, a0) ^ base.I32_rotl(cD, H) ^ int32(uint32(cD)>>(uint(al)%32)))) + (base.I32_rotl(cE, Q) ^ base.I32_rotl(cE, I) ^ int32(uint32(cE)>>(uint(h)%32)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d4
	d5 = b + (j+5)&I<<(uint(n)%32)
	f8 = *(*int32)(unsafe.Add(a, uint32(d5)))
	cF = *(*int32)(unsafe.Add(a, uint32(D)+24))
	cG = *(*int32)(unsafe.Add(a, uint32(D)+12))
	d6 = b7 + f8 + (base.I32_rotl(cF, a0) ^ base.I32_rotl(cF, H) ^ int32(uint32(cF)>>(uint(al)%32))) + (base.I32_rotl(cG, Q) ^ base.I32_rotl(cG, I) ^ int32(uint32(cG)>>(uint(h)%32)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d6
	d7 = b + (j+6)&H<<(uint(n)%32)
	f9 = *(*int32)(unsafe.Add(a, uint32(d7)))
	cH = *(*int32)(unsafe.Add(a, uint32(D)+28))
	cI = *(*int32)(unsafe.Add(a, uint32(D)+16))
	d8 = b6 + f9 + (base.I32_rotl(cH, a0) ^ base.I32_rotl(cH, H) ^ int32(uint32(cH)>>(uint(al)%32))) + (base.I32_rotl(cI, Q) ^ base.I32_rotl(cI, I) ^ int32(uint32(cI)>>(uint(h)%32)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d8
	am = 7
	d9 = b + (j+am)&Q<<(uint(n)%32)
	ga = *(*int32)(unsafe.Add(a, uint32(d9)))
	cJ = *(*int32)(unsafe.Add(a, uint32(b+(dX^cw)<<(uint(n)%32))))
	cK = *(*int32)(unsafe.Add(a, uint32(D)+20))
	ea = ga + bG + (base.I32_rotl(cJ, a0) ^ base.I32_rotl(cJ, H) ^ int32(uint32(cJ)>>(uint(al)%32))) + (base.I32_rotl(cK, Q) ^ base.I32_rotl(cK, I) ^ int32(uint32(cK)>>(uint(h)%32)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = ea
	gb = *(*int32)(unsafe.Add(a, uint32(P - -64)))
	a1 = 26
	a2 = 21
	eb = gb + (dU + (base.I32_rotl(ak, a1) ^ base.I32_rotl(ak, a2) ^ base.I32_rotl(ak, am)) + ((b4^bT)&ak ^ b4)) + bG
	a3 = 30
	a4 = 19
	an = eb + (base.I32_rotl(O, a3) ^ base.I32_rotl(O, a4) ^ base.I32_rotl(O, h) + (O&(b3^bF) ^ b3&bF))
	gc = *(*int32)(unsafe.Add(a, uint32(P+68)))
	a5 = dT + eb
	ec = gc + b4 + (a5&(ak^bT) ^ bT) + (base.I32_rotl(a5, a1) ^ base.I32_rotl(a5, a2) ^ base.I32_rotl(a5, am)) + dY
	ao = base.I32_rotl(an, a3) ^ base.I32_rotl(an, a4) ^ base.I32_rotl(an, h) + (an&(O^bF) ^ O&bF) + ec
	gd = *(*int32)(unsafe.Add(a, uint32(P+72)))
	a6 = b3 + ec
	ed = gd + bT + d0 + (a6&(a5^ak) ^ ak) + (base.I32_rotl(a6, a1) ^ base.I32_rotl(a6, a2) ^ base.I32_rotl(a6, am))
	ap = base.I32_rotl(ao, a3) ^ base.I32_rotl(ao, a4) ^ base.I32_rotl(ao, h) + (ao&(an^O) ^ an&O) + ed
	ge = *(*int32)(unsafe.Add(a, uint32(P+76)))
	a7 = bF + ed
	ee = ge + ak + d2 + (a7&(a6^a5) ^ a5) + (base.I32_rotl(a7, a1) ^ base.I32_rotl(a7, a2) ^ base.I32_rotl(a7, am))
	aq = base.I32_rotl(ap, a3) ^ base.I32_rotl(ap, a4) ^ base.I32_rotl(ap, h) + (ap&(an^ao) ^ an&ao) + ee
	gf = *(*int32)(unsafe.Add(a, uint32(P+80)))
	a8 = O + ee
	ef = gf + a5 + d4 + (a8&(a6^a7) ^ a6) + (base.I32_rotl(a8, a1) ^ base.I32_rotl(a8, a2) ^ base.I32_rotl(a8, am))
	R = base.I32_rotl(aq, a3) ^ base.I32_rotl(aq, a4) ^ base.I32_rotl(aq, h) + (aq&(ao^ap) ^ ao&ap) + ef
	gg = *(*int32)(unsafe.Add(a, uint32(P+84)))
	ar = an + ef
	eg = gg + a6 + d6 + (ar&(a8^a7) ^ a7) + (base.I32_rotl(ar, a1) ^ base.I32_rotl(ar, a2) ^ base.I32_rotl(ar, am))
	a9 = base.I32_rotl(R, a3) ^ base.I32_rotl(R, a4) ^ base.I32_rotl(R, h) + (R&(aq^ap) ^ aq&ap) + eg
	gh = *(*int32)(unsafe.Add(a, uint32(P+88)))
	bz = eg + ao
	eh = gh + a7 + d8 + (bz&(a8^ar) ^ a8) + (base.I32_rotl(bz, a1) ^ base.I32_rotl(bz, a2) ^ base.I32_rotl(bz, am))
	bH = base.I32_rotl(a9, a3) ^ base.I32_rotl(a9, a4) ^ base.I32_rotl(a9, h) + (a9&(R^aq) ^ R&aq) + eh
	gi = *(*int32)(unsafe.Add(a, uint32(P+92)))
	bI = eh + ap
	ei = gi + a8 + ea + (bI&(bz^ar) ^ ar) + (base.I32_rotl(bI, a1) ^ base.I32_rotl(bI, a2) ^ base.I32_rotl(bI, am))
	ej = base.I32_rotl(bH, a3) ^ base.I32_rotl(bH, a4) ^ base.I32_rotl(bH, h) + (bH&(a9^R) ^ a9&R) + ei
	ek = ei + aq
	if uint32(j) < 56 {
		O = ej
		b3 = a9
		dT = R
		b4 = bz
		bF = bH
		ak = ek
		P = P + 32
		bT = bI
		dU = ar
		j = j + cw
		goto p
	}
	el = ar + cf
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = el
	em = bz + bP
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = em
	en = bI + bD
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = en
	eo = ek + N
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = eo
	ep = R + cg
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ep
	eq = a9 + bQ
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = eq
	er = bH + bx
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = er
	es = ej + G
	*(*int32)(unsafe.Add(a, uint32(l0))) = es
	et = dm - 1
	if et != 0 {
		f = f - -64
		dm = et
		G = es
		N = eo
		bx = er
		bD = en
		bP = em
		bQ = eq
		cf = el
		cg = ep
		goto o
	}
	base.MemoryFill(m, ce, int32(0), int32(68))
	b8 = l1 + b2
	bU = l2 - b2
	goto e
m:
	base.MemoryCopy(m, dl, l1, b2)
	goto n
k:
	base.MemoryCopy(m, dl, l1, l2)
	goto l
}
func Fn17854(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, o, e, f, i, j, c, p, q, r, s, g, d, t, b int32
	var u, h, k, v int32
	_ = r
	l = m.G0
	m.G0 = l - 32
	n = m.G0
	if n < 0 {
		goto d
	}
	if l2 == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	if 1 < uint32(o) {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+368))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	if f != 0 {
		goto f
	}
	g = l1
	d = l2
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	b = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, l0, g, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if uint32(e) <= uint32(d) {
		goto h
	}
i:
	if b == 0 {
		goto a
	}
	if b == 0 {
		h = b
		goto c
	}
	base.MemoryCopy(m, l0+200, g+d-b, b)
	h = b
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = h
a:
	k = 1
j:
	v = m.G0
	m.G0 = v + 32
	return k
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = 0
	goto j
f:
	i = l0 + 200
	j = i + f
	c = e - f
	if uint32(l2) < uint32(c) {
		goto k
	}
	if c != 0 {
		goto l
	}
m:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, l0, i, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = 0
	g = l1 + c
	d = l2 - c
	goto g
k:
	if l2 != 0 {
		goto n
	}
o:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	h = p + l2
	goto c
n:
	base.MemoryCopy(m, j, l1, l2)
	goto o
l:
	base.MemoryCopy(m, j, l1, c)
	goto m
b:
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = 1
	goto i
}
func Fn17917(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, j, k, d, g, l, e, f, b, n, p, o, c int32
	if l2 == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	j = i + l2<<3
	if uint32(j) < uint32(i) {
		goto b
	}
	k = h
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = k + int32(uint32(l2)>>29)
	d = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if d != 0 {
		goto d
	}
	f = l1
	b = l2
e:
	n = int32(uint32(b) >> 6)
	if n != 0 {
		goto f
	}
	o = f
	c = b
g:
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = c
	if c == 0 {
		goto a
	}
	base.MemoryCopy(m, l0+40, o, c)
a:
	return 1
b:
	k = h + 1
	goto c
f:
	Fn17918(m, l0, f, n)
	a = m.M
	o = f + b&-64
	c = b & 63
	goto g
h:
	if l2 != 0 {
		goto i
	}
j:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = p + l2
	return 1
d:
	g = l0 + 40
	l = g + d
	if uint32(l2+d|l2) < 64 {
		goto h
	}
	e = 64 - d
	if e != 0 {
		goto k
	}
l:
	Fn17918(m, l0, g, 1)
	a = m.M
	base.MemoryFill(m, g, int32(0), int32(68))
	f = l1 + e
	b = l2 - e
	goto e
k:
	base.MemoryCopy(m, l, l1, e)
	goto l
i:
	base.MemoryCopy(m, l, l1, l2)
	goto j
}
func Fn18174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var f, g, c, h, i, j, k, l, n, o, d, p, q, b, r, s int32
	var t, u, v, w, x, y, z, e, A int32
	_, _ = s, w
	if l3 != 0 {
		goto b
	}
	if l4&1 != 0 {
		goto c
	}
	if l4&2 != 0 {
		goto d
	}
	if l4&132 != 0 {
		goto e
	}
	Fn15026(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1508, 8860609)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 57, 524550, e, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 0
b:
	Fn15026(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1508, 8860609)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 57, 524550, c, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return 0
	}
a:
	return 0
c:
	i = Fn18164(m, l0, l1, l2, 116, 9012212, 0, 11832, l5, l6, 11836, 11837)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return i
d:
	k = Fn18164(m, l0, l1, l2, 116, 9012876, 0, 11832, l5, l6, 11836, 11838)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return k
e:
	if l2 == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn17133(m, q, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if b == 0 {
		goto g
	}
	u = Fn18161(m, b, l2, b, b, b, 11839, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn14297(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return u
f:
	Fn15026(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1247, 8855668)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 57, 786690, d, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return 0
g:
	s = Fn14297(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return 0
}
func Fn18417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var f, g, c, h, i, j, k, l, n, o, d, p, q, b, r, s int32
	var t, u, v, w, x, y, z, e, A int32
	_, _ = s, w
	if l3 != 0 {
		goto b
	}
	if l4&1 != 0 {
		goto c
	}
	if l4&2 != 0 {
		goto d
	}
	if l4&132 != 0 {
		goto e
	}
	Fn15026(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1735, 8860802)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 57, 524550, e, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 0
b:
	Fn15026(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1735, 8860802)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 57, 524550, c, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return 0
	}
a:
	return 0
c:
	i = Fn18164(m, l0, l1, l2, 116, 9012212, 0, 11832, l5, l6, 11836, 11837)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return i
d:
	k = Fn18164(m, l0, l1, l2, 116, 9012876, 0, 11832, l5, l6, 11836, 11838)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return k
e:
	if l2 == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn17133(m, q, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if b == 0 {
		goto g
	}
	u = Fn18161(m, b, l2, b, b, b, 11839, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn14297(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return u
f:
	Fn15026(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1247, 8855668)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 57, 786690, d, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return 0
g:
	s = Fn14297(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return 0
}
func Fn18742(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, b, j, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, I, d, e, c, f, J int32
	var K, g, L, h, N, O int32
	var P, Q int64
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn15906(m, 76, 8985883, 351)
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
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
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
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	r = Fn17145(m, p, q, b+20, b+24)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	v = Fn17145(m, t, u, b+28, b+44)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	z = Fn17145(m, x, y, b+32, b+48)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	D = Fn17145(m, B, C, b+36, b+52)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	H = Fn17145(m, F, G, b+40, b+56)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto b
	}
	d = 4
	e = b + d
	c = l0 + d
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f != 0 {
		goto e
	}
	g = 0
f:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	h = 1
g:
	if h != 0 {
		P = *(*int64)(unsafe.Add(a, uint32(l0)+60))
		*(*int64)(unsafe.Add(a, uint32(b)+60)) = P
		Q = *(*int64)(unsafe.Add(a, uint32(l0)+68))
		*(*int64)(unsafe.Add(a, uint32(b)+68)) = Q
		return b
	}
b:
	Fn18743(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn15908(m, b, 8985883, 384)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto d
e:
	J = Fn15087(m, f)
	a = m.M
	if J != 0 {
		K = *(*int32)(unsafe.Add(a, uint32(c)+4))
		g = K
		goto f
	}
	h = 0
	goto g
}
func Fn19079(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, C, D, t, c, E, F, d, e, f, g, G, H, h, I, b int32
	var l, n, u, J, K, L, N, O, v, P, Q, R, S, T, U, V int32
	var o, p, q, w, x, y, r, z, s, A, W, i, j, B, X int32
	k = 0
	C = m.G0
	m.G0 = C - 32
	D = m.G0
	if D < k {
		goto f
	}
	if l0 == 0 {
		j = k
		goto b
	}
	t = l1 & 3
	if t == 0 {
		goto g
	}
	c = 0
	if l1&3 == c {
		d = c
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if E == 0 {
		d = c
		goto c
	}
	if l1&1 != 0 {
		goto h
	}
i:
	d = 1
c:
	if d == 0 {
		j = k
		goto b
	}
	if t != 3 {
		j = 1
		goto b
	}
	e = 0
	f = m.G0
	g = f + -64
	m.G0 = g
	G = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if G == e {
		i = e
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if H == 0 {
		i = e
		goto d
	}
	h = Fn17961(m, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if h == 0 {
		i = e
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(h)))
	l = *(*int32)(unsafe.Add(a, uint32(b)+144))
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	u = *(*int32)(unsafe.Add(a, uint32(b)+148))
	J = *(*int32)(unsafe.Add(a, uint32(u)+36))
	m.T0[J].(func(*base.Module, int32))(m, f+-32)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)+20))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	m.T0[N].(func(*base.Module, int32, int32))(m, f+-32, L-1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	v = 0
	P = *(*int32)(unsafe.Add(a, uint32(l)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+144))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	S = Fn17964(m, h, b, v, P, b+R<<1, f+-32, g, n)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto j
	}
	A = v
k:
	Fn17962(m, h)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	i = A
d:
	m.G0 = g - -64
	j = i
b:
	B = j
l:
	X = m.G0
	m.G0 = X + 32
	return B
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	B = 1
	goto l
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if F == 0 {
		d = c
		goto c
	}
	goto i
a:
	return 0
j:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	V = *(*int32)(unsafe.Add(a, uint32(U)+12))
	o = 0
	if n == o {
		s = o
		goto e
	}
	p = g
	q = l0 + V*3
	w = n
m:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if x == y {
		goto n
	}
	s = x - y
e:
	A = base.B2i32(s == 0)
	goto k
n:
	r = 1
	z = w - r
	if z != 0 {
		p = p + r
		q = q + r
		w = z
		goto m
	}
	s = o
	goto e
}
func Fn19116(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, p, i, k, j, f, d, e, q, r, s, l, t, u, v, b int32
	var c, n, o, w, x, y, z, A, g int32
	h = 0
	p = m.G0
	i = p - 16
	m.G0 = i
	if l0 == h {
		g = h
		goto b
	}
	if l1 == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k == 0 {
		goto c
	}
	j = l1
	f = k
	d = h
	e = h
g:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch q - 98 {
	case 0:
		goto h
	default:
		b = d
		c = e
	case 17:
		goto i
	}
d:
	n = j + 20
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o != 0 {
		j = n
		f = o
		d = b
		e = c
		goto g
	}
	if b == 0 {
		goto e
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+232)))
	x = Fn15981(m, b, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto e
	}
	g = 0
b:
	m.G0 = i + 16
	return g
c:
	g = 1
	goto b
f:
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15027(m, 8966438, l, 8611038)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	Fn15028(m, 57, 252, 8909657, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = 0
	goto b
i:
	s = Fn28015(m, 8775263, f+1)
	a = m.M
	if s != 0 {
		b = d
		c = e
		goto d
	}
	if d == 0 {
		b = j
		c = e
		goto d
	}
	l = 57
	goto f
h:
	r = Fn28015(m, 8773922, f+1)
	a = m.M
	if r != 0 {
		b = d
		c = e
		goto d
	}
	if e == 0 {
		b = d
		c = j
		goto d
	}
	l = 46
	goto f
a:
	return 0
e:
	if c == 0 {
		goto c
	}
	z = Fn15981(m, c, 128)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto c
	}
	g = 0
	goto b
}
func Fn19126(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, p, i, k, j, f, d, e, q, r, s, l, t, u, v, b int32
	var c, n, o, w, x, y, z, A, g int32
	h = 0
	p = m.G0
	i = p - 16
	m.G0 = i
	if l0 == h {
		g = h
		goto b
	}
	if l1 == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k == 0 {
		goto c
	}
	j = l1
	f = k
	d = h
	e = h
g:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch q - 98 {
	case 0:
		goto h
	default:
		b = d
		c = e
	case 17:
		goto i
	}
d:
	n = j + 20
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o != 0 {
		j = n
		f = o
		d = b
		e = c
		goto g
	}
	if b == 0 {
		goto e
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	x = Fn15981(m, b, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto e
	}
	g = 0
b:
	m.G0 = i + 16
	return g
c:
	g = 1
	goto b
f:
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15027(m, 8966438, l, 8611038)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	Fn15028(m, 57, 252, 8909657, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = 0
	goto b
i:
	s = Fn28015(m, 8775263, f+1)
	a = m.M
	if s != 0 {
		b = d
		c = e
		goto d
	}
	if d == 0 {
		b = j
		c = e
		goto d
	}
	l = 57
	goto f
h:
	r = Fn28015(m, 8773922, f+1)
	a = m.M
	if r != 0 {
		b = d
		c = e
		goto d
	}
	if e == 0 {
		b = d
		c = j
		goto d
	}
	l = 46
	goto f
a:
	return 0
e:
	if c == 0 {
		goto c
	}
	z = Fn15981(m, c, 64)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto c
	}
	g = 0
	goto b
}
func Fn19180(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, v, g, h, o, i, p, j, k, w, e, q, r, s, x, c int32
	var y, z, A, l, B, b, t, C, D, E, F, G, H, n, I, J int32
	var K, L, N, d int32
	var u int64
	f = 0
	v = m.G0
	g = v - 16
	m.G0 = g
	if l0 == f {
		goto c
	}
	h = 1
	if l1 == 0 {
		d = h
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if o == 0 {
		d = h
		goto a
	}
	i = l1
	p = f
	j = o
	k = f
d:
	w = Fn28015(m, 8410798, j)
	a = m.M
	if w != 0 {
		goto e
	}
	if k != 0 {
		goto f
	}
	e = i
	q = i
g:
	r = i + 20
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s != 0 {
		i = r
		p = e
		j = s
		k = q
		goto d
	}
	if e == 0 {
		d = h
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if x != 5 {
		goto h
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c != 0 {
		goto i
	}
j:
	Fn15026(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	Fn15027(m, 8975764, 90, 8405550)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	l = 0
	Fn15028(m, 57, 105, l, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	d = l
a:
	m.G0 = g + 16
	return d
c:
	d = f
	goto a
f:
	Fn15026(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	Fn15027(m, 8965426, 75, 8613010)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	Fn15028(m, 57, 252, 8909657, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	d = 0
	goto a
e:
	e = p
	q = k
	goto g
h:
	d = 0
	goto a
k:
	b = l0 + 16
	t = 0
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = C
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = D
	E = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = E
	F = *(*int32)(unsafe.Add(a, uint32(c)+28))
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = G & 268435455
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = 268435452
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H & n
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I & n
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J & n
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 4294967296
	d = h
	goto a
i:
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if y == 32 {
		goto k
	}
	goto j
b:
	return 0
}
func Fn19288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, A, B, e, g, h, i, j, k, l, n, o, p, q, r, s int32
	var f, t, u, v, w, x, y, z, b, c int32
	d = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(A) < uint32(l2) {
		c = d
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if B != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if y == 0 {
		c = d
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(z) < uint32(l4) {
		goto c
	}
	b = l4
d:
	if l1 == 0 {
		c = b
		goto a
	}
	if b == 0 {
		c = b
		goto a
	}
	base.MemoryCopy(m, l1, y, b)
	c = b
a:
	return c
b:
	if l3 == 0 {
		c = d
		goto a
	}
	if l3 != 1 {
		goto e
	}
	t = d
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	v = u<<13 ^ u
	w = int32(uint32(v)>>17) ^ v
	x = w<<5 ^ w
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = x
	*(*uint8)(unsafe.Add(a, uint32(l1+t))) = uint8(x)
g:
	return l3
e:
	e = d
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	h = 13
	i = g<<(uint(h)%32) ^ g
	j = 17
	k = int32(uint32(i)>>(uint(j)%32)) ^ i
	l = 5
	n = k<<(uint(l)%32) ^ k
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = n
	o = l1 + e
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(n)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	q = p<<(uint(h)%32) ^ p
	r = int32(uint32(q)>>(uint(j)%32)) ^ q
	s = r<<(uint(l)%32) ^ r
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = s
	*(*uint8)(unsafe.Add(a, uint32(o+1))) = uint8(s)
	f = e + 2
	if l3&-2 != f {
		e = f
		goto h
	}
	if l3&1 == 0 {
		goto g
	}
	t = f
	goto f
c:
	b = z
	goto d
}
func Fn19700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, f, Z, al, ar, am, as, af, r, an, ag, ao, aa, ah, ab, b int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var s, g, d, aJ, h, aK, i, aL, j, k, aM, aN, aO, t, aP, aQ int32
	var aR, aS, u, aT, aU, aV, aW, v, aX, aY, aZ, a0, w, a1, a2, a3 int32
	var a4, x, a5, a6, a7, a8, y, a9, ba, bb, bc, z, bd, be, bf, bg int32
	var A, bh, bi, bj, bk, B, bl, bm, bn, bo, C, bp, bq, br, bs, D int32
	var bt, bu, bv, bw, E, bx, by, bz, bA, F, bB, bC, bD, bE, G, bF int32
	var bG, bH, bI, H, bJ, bK, bL, bM, bN, bO, ac, c, bP, bQ, bR, bS int32
	var bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, I, l, e, b5 int32
	var n, b6, o, b7, p, q, b8, b9, ca, J, cb, cc, cd, ce, K, cf int32
	var cg, ch, ci, L, cj, ck, cl, cm, N, cn, co, cp, cq, O, cr, cs int32
	var ct, cu, P, cv, cw, cx, cy, Q, cz, cA, cB, cC, R, cD, cE, cF int32
	var cG, S, cH, cI, cJ, cK, T, cL, cM, cN, cO, U, cP, cQ, cR, cS int32
	var V, cT, cU, cV, cW, W, cX, cY, cZ, c0, X, c1, c2, c3, c4, Y int32
	var c5, c6, c7, c8, c9, da, ai, aj, ap, ad, ak, aq int32
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(ae) <= uint32(l3) {
		f = l0 + 128
		Z = 0
		for {
			al = l1 + Z
			ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
			am = 1
			as = m.G0
			af = 16
			r = as - af
			m.G0 = r
			an = l2 + Z
			ag = *(*int32)(unsafe.Add(a, uint32(an)))
			ao = -16711936
			aa = 8
			*(*int32)(unsafe.Add(a, uint32(r)+8)) = int32(uint32((ag^base.I32_rotr(ag, af))&ao)>>(uint(aa)%32)) ^ base.I32_rotr(ag, aa)
			ah = *(*int32)(unsafe.Add(a, uint32(an)+4))
			*(*int32)(unsafe.Add(a, uint32(r)+12)) = int32(uint32((ah^base.I32_rotr(ah, af))&ao)>>(uint(aa)%32)) ^ base.I32_rotr(ah, aa)
			if int32(uint32(ar)>>(uint(am)%32))&am != 0 {
				ab = r + 8
				b = l0 + 200
				at = *(*int32)(unsafe.Add(a, uint32(f)+60))
				au = *(*int32)(unsafe.Add(a, uint32(f)+56))
				av = *(*int32)(unsafe.Add(a, uint32(f)+52))
				aw = *(*int32)(unsafe.Add(a, uint32(f)+48))
				ax = *(*int32)(unsafe.Add(a, uint32(f)+44))
				ay = *(*int32)(unsafe.Add(a, uint32(f)+40))
				az = *(*int32)(unsafe.Add(a, uint32(f)+36))
				aA = *(*int32)(unsafe.Add(a, uint32(f)+32))
				aB = *(*int32)(unsafe.Add(a, uint32(f)+28))
				aC = *(*int32)(unsafe.Add(a, uint32(f)+24))
				aD = *(*int32)(unsafe.Add(a, uint32(f)+20))
				aE = *(*int32)(unsafe.Add(a, uint32(f)+16))
				aF = *(*int32)(unsafe.Add(a, uint32(f)+12))
				aG = *(*int32)(unsafe.Add(a, uint32(f)+8))
				aH = *(*int32)(unsafe.Add(a, uint32(f)))
				aI = *(*int32)(unsafe.Add(a, uint32(ab)))
				s = aH ^ aI
				g = 14
				d = 1020
				aJ = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(s)>>(uint(g)%32))&d)+1024))
				h = 22
				aK = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(s)>>(uint(h)%32))&d)))
				i = 6
				aL = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(s)>>(uint(i)%32))&d)+2048))
				j = 255
				k = 2
				aM = *(*int32)(unsafe.Add(a, uint32(b+s&j<<(uint(k)%32))+3072))
				aN = *(*int32)(unsafe.Add(a, uint32(f)+4))
				aO = *(*int32)(unsafe.Add(a, uint32(ab)+4))
				t = aJ + aK ^ aL + aM ^ (aN ^ aO)
				aP = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(t)>>(uint(g)%32))&d)+1024))
				aQ = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(t)>>(uint(h)%32))&d)))
				aR = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(t)>>(uint(i)%32))&d)+2048))
				aS = *(*int32)(unsafe.Add(a, uint32(b+t&j<<(uint(k)%32))+3072))
				u = aG ^ (aP + aQ ^ aR + aS) ^ s
				aT = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(u)>>(uint(g)%32))&d)+1024))
				aU = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(u)>>(uint(h)%32))&d)))
				aV = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(u)>>(uint(i)%32))&d)+2048))
				aW = *(*int32)(unsafe.Add(a, uint32(b+u&j<<(uint(k)%32))+3072))
				v = aF ^ (aT + aU ^ aV + aW) ^ t
				aX = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(v)>>(uint(g)%32))&d)+1024))
				aY = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(v)>>(uint(h)%32))&d)))
				aZ = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(v)>>(uint(i)%32))&d)+2048))
				a0 = *(*int32)(unsafe.Add(a, uint32(b+v&j<<(uint(k)%32))+3072))
				w = aE ^ (aX + aY ^ aZ + a0) ^ u
				a1 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(w)>>(uint(g)%32))&d)+1024))
				a2 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(w)>>(uint(h)%32))&d)))
				a3 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(w)>>(uint(i)%32))&d)+2048))
				a4 = *(*int32)(unsafe.Add(a, uint32(b+w&j<<(uint(k)%32))+3072))
				x = aD ^ (a1 + a2 ^ a3 + a4) ^ v
				a5 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(x)>>(uint(g)%32))&d)+1024))
				a6 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(x)>>(uint(h)%32))&d)))
				a7 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(x)>>(uint(i)%32))&d)+2048))
				a8 = *(*int32)(unsafe.Add(a, uint32(b+x&j<<(uint(k)%32))+3072))
				y = aC ^ (a5 + a6 ^ a7 + a8) ^ w
				a9 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(y)>>(uint(g)%32))&d)+1024))
				ba = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(y)>>(uint(h)%32))&d)))
				bb = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(y)>>(uint(i)%32))&d)+2048))
				bc = *(*int32)(unsafe.Add(a, uint32(b+y&j<<(uint(k)%32))+3072))
				z = aB ^ (a9 + ba ^ bb + bc) ^ x
				bd = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(z)>>(uint(g)%32))&d)+1024))
				be = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(z)>>(uint(h)%32))&d)))
				bf = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(z)>>(uint(i)%32))&d)+2048))
				bg = *(*int32)(unsafe.Add(a, uint32(b+z&j<<(uint(k)%32))+3072))
				A = aA ^ (bd + be ^ bf + bg) ^ y
				bh = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(A)>>(uint(g)%32))&d)+1024))
				bi = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(A)>>(uint(h)%32))&d)))
				bj = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(A)>>(uint(i)%32))&d)+2048))
				bk = *(*int32)(unsafe.Add(a, uint32(b+A&j<<(uint(k)%32))+3072))
				B = az ^ (bh + bi ^ bj + bk) ^ z
				bl = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(B)>>(uint(g)%32))&d)+1024))
				bm = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(B)>>(uint(h)%32))&d)))
				bn = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(B)>>(uint(i)%32))&d)+2048))
				bo = *(*int32)(unsafe.Add(a, uint32(b+B&j<<(uint(k)%32))+3072))
				C = ay ^ (bl + bm ^ bn + bo) ^ A
				bp = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(C)>>(uint(g)%32))&d)+1024))
				bq = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(C)>>(uint(h)%32))&d)))
				br = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(C)>>(uint(i)%32))&d)+2048))
				bs = *(*int32)(unsafe.Add(a, uint32(b+C&j<<(uint(k)%32))+3072))
				D = ax ^ (bp + bq ^ br + bs) ^ B
				bt = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(D)>>(uint(g)%32))&d)+1024))
				bu = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(D)>>(uint(h)%32))&d)))
				bv = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(D)>>(uint(i)%32))&d)+2048))
				bw = *(*int32)(unsafe.Add(a, uint32(b+D&j<<(uint(k)%32))+3072))
				E = aw ^ (bt + bu ^ bv + bw) ^ C
				bx = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(E)>>(uint(g)%32))&d)+1024))
				by = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(E)>>(uint(h)%32))&d)))
				bz = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(E)>>(uint(i)%32))&d)+2048))
				bA = *(*int32)(unsafe.Add(a, uint32(b+E&j<<(uint(k)%32))+3072))
				F = av ^ (bx + by ^ bz + bA) ^ D
				bB = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(F)>>(uint(g)%32))&d)+1024))
				bC = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(F)>>(uint(h)%32))&d)))
				bD = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(F)>>(uint(i)%32))&d)+2048))
				bE = *(*int32)(unsafe.Add(a, uint32(b+F&j<<(uint(k)%32))+3072))
				G = au ^ (bB + bC ^ bD + bE) ^ E
				bF = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(G)>>(uint(g)%32))&d)+1024))
				bG = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(G)>>(uint(h)%32))&d)))
				bH = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(G)>>(uint(i)%32))&d)+2048))
				bI = *(*int32)(unsafe.Add(a, uint32(b+G&j<<(uint(k)%32))+3072))
				H = at ^ (bF + bG ^ bH + bI) ^ F
				bJ = *(*int32)(unsafe.Add(a, uint32(b+H&j<<(uint(k)%32))+3072))
				bK = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(H)>>(uint(i)%32))&d)+2048))
				bL = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(H)>>(uint(g)%32))&d)+1024))
				bM = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(H)>>(uint(h)%32))&d)))
				bN = *(*int32)(unsafe.Add(a, uint32(f)+64))
				bO = *(*int32)(unsafe.Add(a, uint32(f)+68))
				*(*int32)(unsafe.Add(a, uint32(ab))) = bO ^ H
				*(*int32)(unsafe.Add(a, uint32(ab)+4)) = bN ^ (bJ + (bK ^ (bM + bL))) ^ G
			} else {
				ac = r + 8
				c = l0 + 200
				bP = *(*int32)(unsafe.Add(a, uint32(f)+8))
				bQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
				bR = *(*int32)(unsafe.Add(a, uint32(f)+16))
				bS = *(*int32)(unsafe.Add(a, uint32(f)+20))
				bT = *(*int32)(unsafe.Add(a, uint32(f)+24))
				bU = *(*int32)(unsafe.Add(a, uint32(f)+28))
				bV = *(*int32)(unsafe.Add(a, uint32(f)+32))
				bW = *(*int32)(unsafe.Add(a, uint32(f)+36))
				bX = *(*int32)(unsafe.Add(a, uint32(f)+40))
				bY = *(*int32)(unsafe.Add(a, uint32(f)+44))
				bZ = *(*int32)(unsafe.Add(a, uint32(f)+48))
				b0 = *(*int32)(unsafe.Add(a, uint32(f)+52))
				b1 = *(*int32)(unsafe.Add(a, uint32(f)+56))
				b2 = *(*int32)(unsafe.Add(a, uint32(f)+60))
				b3 = *(*int32)(unsafe.Add(a, uint32(f)+68))
				b4 = *(*int32)(unsafe.Add(a, uint32(ac)))
				I = b3 ^ b4
				l = 14
				e = 1020
				b5 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(I)>>(uint(l)%32))&e)+1024))
				n = 22
				b6 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(I)>>(uint(n)%32))&e)))
				o = 6
				b7 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(I)>>(uint(o)%32))&e)+2048))
				p = 255
				q = 2
				b8 = *(*int32)(unsafe.Add(a, uint32(c+I&p<<(uint(q)%32))+3072))
				b9 = *(*int32)(unsafe.Add(a, uint32(f)+64))
				ca = *(*int32)(unsafe.Add(a, uint32(ac)+4))
				J = b5 + b6 ^ b7 + b8 ^ (b9 ^ ca)
				cb = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(J)>>(uint(l)%32))&e)+1024))
				cc = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(J)>>(uint(n)%32))&e)))
				cd = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(J)>>(uint(o)%32))&e)+2048))
				ce = *(*int32)(unsafe.Add(a, uint32(c+J&p<<(uint(q)%32))+3072))
				K = b2 ^ (cb + cc ^ cd + ce) ^ I
				cf = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(K)>>(uint(l)%32))&e)+1024))
				cg = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(K)>>(uint(n)%32))&e)))
				ch = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(K)>>(uint(o)%32))&e)+2048))
				ci = *(*int32)(unsafe.Add(a, uint32(c+K&p<<(uint(q)%32))+3072))
				L = b1 ^ (cf + cg ^ ch + ci) ^ J
				cj = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(L)>>(uint(l)%32))&e)+1024))
				ck = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(L)>>(uint(n)%32))&e)))
				cl = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(L)>>(uint(o)%32))&e)+2048))
				cm = *(*int32)(unsafe.Add(a, uint32(c+L&p<<(uint(q)%32))+3072))
				N = b0 ^ (cj + ck ^ cl + cm) ^ K
				cn = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(N)>>(uint(l)%32))&e)+1024))
				co = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(N)>>(uint(n)%32))&e)))
				cp = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(N)>>(uint(o)%32))&e)+2048))
				cq = *(*int32)(unsafe.Add(a, uint32(c+N&p<<(uint(q)%32))+3072))
				O = bZ ^ (cn + co ^ cp + cq) ^ L
				cr = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(O)>>(uint(l)%32))&e)+1024))
				cs = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(O)>>(uint(n)%32))&e)))
				ct = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(O)>>(uint(o)%32))&e)+2048))
				cu = *(*int32)(unsafe.Add(a, uint32(c+O&p<<(uint(q)%32))+3072))
				P = bY ^ (cr + cs ^ ct + cu) ^ N
				cv = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(P)>>(uint(l)%32))&e)+1024))
				cw = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(P)>>(uint(n)%32))&e)))
				cx = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(P)>>(uint(o)%32))&e)+2048))
				cy = *(*int32)(unsafe.Add(a, uint32(c+P&p<<(uint(q)%32))+3072))
				Q = bX ^ (cv + cw ^ cx + cy) ^ O
				cz = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(Q)>>(uint(l)%32))&e)+1024))
				cA = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(Q)>>(uint(n)%32))&e)))
				cB = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(Q)>>(uint(o)%32))&e)+2048))
				cC = *(*int32)(unsafe.Add(a, uint32(c+Q&p<<(uint(q)%32))+3072))
				R = bW ^ (cz + cA ^ cB + cC) ^ P
				cD = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(R)>>(uint(l)%32))&e)+1024))
				cE = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(R)>>(uint(n)%32))&e)))
				cF = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(R)>>(uint(o)%32))&e)+2048))
				cG = *(*int32)(unsafe.Add(a, uint32(c+R&p<<(uint(q)%32))+3072))
				S = bV ^ (cD + cE ^ cF + cG) ^ Q
				cH = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(S)>>(uint(l)%32))&e)+1024))
				cI = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(S)>>(uint(n)%32))&e)))
				cJ = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(S)>>(uint(o)%32))&e)+2048))
				cK = *(*int32)(unsafe.Add(a, uint32(c+S&p<<(uint(q)%32))+3072))
				T = bU ^ (cH + cI ^ cJ + cK) ^ R
				cL = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(T)>>(uint(l)%32))&e)+1024))
				cM = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(T)>>(uint(n)%32))&e)))
				cN = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(T)>>(uint(o)%32))&e)+2048))
				cO = *(*int32)(unsafe.Add(a, uint32(c+T&p<<(uint(q)%32))+3072))
				U = bT ^ (cL + cM ^ cN + cO) ^ S
				cP = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(U)>>(uint(l)%32))&e)+1024))
				cQ = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(U)>>(uint(n)%32))&e)))
				cR = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(U)>>(uint(o)%32))&e)+2048))
				cS = *(*int32)(unsafe.Add(a, uint32(c+U&p<<(uint(q)%32))+3072))
				V = bS ^ (cP + cQ ^ cR + cS) ^ T
				cT = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(V)>>(uint(l)%32))&e)+1024))
				cU = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(V)>>(uint(n)%32))&e)))
				cV = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(V)>>(uint(o)%32))&e)+2048))
				cW = *(*int32)(unsafe.Add(a, uint32(c+V&p<<(uint(q)%32))+3072))
				W = bR ^ (cT + cU ^ cV + cW) ^ U
				cX = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(W)>>(uint(l)%32))&e)+1024))
				cY = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(W)>>(uint(n)%32))&e)))
				cZ = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(W)>>(uint(o)%32))&e)+2048))
				c0 = *(*int32)(unsafe.Add(a, uint32(c+W&p<<(uint(q)%32))+3072))
				X = bQ ^ (cX + cY ^ cZ + c0) ^ V
				c1 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(X)>>(uint(l)%32))&e)+1024))
				c2 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(X)>>(uint(n)%32))&e)))
				c3 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(X)>>(uint(o)%32))&e)+2048))
				c4 = *(*int32)(unsafe.Add(a, uint32(c+X&p<<(uint(q)%32))+3072))
				Y = bP ^ (c1 + c2 ^ c3 + c4) ^ W
				c5 = *(*int32)(unsafe.Add(a, uint32(c+Y&p<<(uint(q)%32))+3072))
				c6 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(Y)>>(uint(o)%32))&e)+2048))
				c7 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(Y)>>(uint(l)%32))&e)+1024))
				c8 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(Y)>>(uint(n)%32))&e)))
				c9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
				da = *(*int32)(unsafe.Add(a, uint32(f)))
				*(*int32)(unsafe.Add(a, uint32(ac))) = da ^ Y
				*(*int32)(unsafe.Add(a, uint32(ac)+4)) = c9 ^ (c5 + (c6 ^ (c8 + c7))) ^ X
			}
			ai = *(*int32)(unsafe.Add(a, uint32(r)+8))
			aj = 16
			ap = -16711936
			ad = 8
			*(*int32)(unsafe.Add(a, uint32(al))) = int32(uint32((ai^base.I32_rotr(ai, aj))&ap)>>(uint(ad)%32)) ^ base.I32_rotr(ai, ad)
			ak = *(*int32)(unsafe.Add(a, uint32(r)+12))
			*(*int32)(unsafe.Add(a, uint32(al)+4)) = int32(uint32((ak^base.I32_rotr(ak, aj))&ap)>>(uint(ad)%32)) ^ base.I32_rotr(ak, ad)
			m.G0 = r + aj
			aq = Z + ae
			if uint32(aq) <= uint32(l3-ae) {
				Z = aq
				continue
			}
			break
			break
		}
	} else {
	}
	return 1
}
func Fn19715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, b, s, az, bb, aA, bc, ap, r, aB, aq, aC, t, ar, u, bd int32
	var be, bf, bg, bh, aD, bi, bj, v, e, f, bk, g, c, bl, h, bm int32
	var i, bn, aE, bo, bp, w, bq, br, bs, bt, aF, bu, x, bv, bw, bx int32
	var by, aG, bz, bA, y, bB, bC, bD, bE, aH, bF, bG, z, bH, bI, bJ int32
	var bK, aI, bL, A, bM, bN, bO, bP, aJ, bQ, bR, B, bS, bT, bU, bV int32
	var aK, bW, bX, C, bY, bZ, b0, b1, aL, b2, D, b3, b4, b5, b6, aM int32
	var b7, b8, E, b9, ca, cb, cc, aN, cd, ce, F, cf, cg, ch, ci, as int32
	var cj, G, ck, cl, cm, cn, at, co, cp, cq, cr, H, I, J, cs, K int32
	var j, ct, L, cu, N, cv, aO, cw, cx, O, cy, cz, cA, cB, aP, cC int32
	var P, cD, cE, cF, cG, aQ, cH, cI, Q, cJ, cK, cL, cM, aR, aS, R int32
	var au, aT, cN, cO, cP, cQ, cR, cS, S, T, U, cT, V, k, cU, W int32
	var cV, X, cW, aU, cX, Y, cY, cZ, c0, c1, aV, c2, c3, Z, c4, c5 int32
	var c6, c7, aW, c8, c9, aa, da, db, dc, dd, av, aX, de, df, dg, dh int32
	var di, ab, l, n, dj, o, d, dk, p, dl, q, dm, aY, dn, do, ac int32
	var dp, dq, dr, ds, aZ, dt, du, ad, dv, dw, dx, dy, a0, dz, ae, dA int32
	var dB, dC, dD, a1, dE, dF, af, dG, dH, dI, dJ, a2, dK, dL, ag, dM int32
	var dN, dO, dP, a3, dQ, ah, dR, dS, dT, dU, a4, dV, dW, ai, dX, dY int32
	var dZ, d0, a5, d1, d2, aj, d3, d4, d5, d6, a6, d7, ak, d8, d9, ea int32
	var eb, a7, ec, ed, al, ee, ef, eg, eh, a8, am, ei, ej, ek, el, aw int32
	var ax, a9, an, ay, ba int32
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(ao) <= uint32(l3) {
		b = l0 + 128
		s = 0
		for {
			az = l1 + s
			bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
			aA = 1
			bc = m.G0
			ap = 16
			r = bc - ap
			m.G0 = r
			aB = l2 + s
			aq = *(*int32)(unsafe.Add(a, uint32(aB)))
			aC = -16711936
			t = 8
			*(*int32)(unsafe.Add(a, uint32(r)+8)) = int32(uint32((aq^base.I32_rotr(aq, ap))&aC)>>(uint(t)%32)) ^ base.I32_rotr(aq, t)
			ar = *(*int32)(unsafe.Add(a, uint32(aB)+4))
			*(*int32)(unsafe.Add(a, uint32(r)+12)) = int32(uint32((ar^base.I32_rotr(ar, ap))&aC)>>(uint(t)%32)) ^ base.I32_rotr(ar, t)
			if int32(uint32(bb)>>(uint(aA)%32))&aA != 0 {
				u = r + 8
				bd = *(*int32)(unsafe.Add(a, uint32(b)+88))
				be = *(*int32)(unsafe.Add(a, uint32(b)+64))
				bf = *(*int32)(unsafe.Add(a, uint32(b)+40))
				bg = *(*int32)(unsafe.Add(a, uint32(b)+16))
				bh = *(*int32)(unsafe.Add(a, uint32(u)))
				aD = *(*int32)(unsafe.Add(a, uint32(u)+4))
				bi = *(*int32)(unsafe.Add(a, uint32(b)))
				bj = *(*int32)(unsafe.Add(a, uint32(b)+4))
				v = base.I32_rotl(aD+bi, bj)
				e = 255
				f = 2
				bk = *(*int32)(unsafe.Add(a, uint32(v&e<<(uint(f)%32))+uint32(_consts[145])))
				g = 6
				c = 1020
				bl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(g)%32))&c)+uint32(_consts[146])))
				h = 22
				bm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(h)%32))&c)+uint32(_consts[147])))
				i = 14
				bn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(i)%32))&c)+uint32(_consts[148])))
				aE = bh ^ (bk ^ bl - bm + bn)
				bo = *(*int32)(unsafe.Add(a, uint32(b)+8))
				bp = *(*int32)(unsafe.Add(a, uint32(b)+12))
				w = base.I32_rotl(aE^bo, bp)
				bq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(i)%32))&c)+uint32(_consts[148])))
				br = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(h)%32))&c)+uint32(_consts[147])))
				bs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(g)%32))&c)+uint32(_consts[146])))
				bt = *(*int32)(unsafe.Add(a, uint32(w&e<<(uint(f)%32))+uint32(_consts[145])))
				aF = bq ^ (br + (bs - bt)) ^ aD
				bu = *(*int32)(unsafe.Add(a, uint32(b)+20))
				x = base.I32_rotl(bg-aF, bu)
				bv = *(*int32)(unsafe.Add(a, uint32(x&e<<(uint(f)%32))+uint32(_consts[145])))
				bw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(g)%32))&c)+uint32(_consts[146])))
				bx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(h)%32))&c)+uint32(_consts[147])))
				by = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(i)%32))&c)+uint32(_consts[148])))
				aG = bv + bw ^ bx - by ^ aE
				bz = *(*int32)(unsafe.Add(a, uint32(b)+24))
				bA = *(*int32)(unsafe.Add(a, uint32(b)+28))
				y = base.I32_rotl(aG+bz, bA)
				bB = *(*int32)(unsafe.Add(a, uint32(y&e<<(uint(f)%32))+uint32(_consts[145])))
				bC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(g)%32))&c)+uint32(_consts[146])))
				bD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(h)%32))&c)+uint32(_consts[147])))
				bE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(i)%32))&c)+uint32(_consts[148])))
				aH = bB ^ bC - bD + bE ^ aF
				bF = *(*int32)(unsafe.Add(a, uint32(b)+32))
				bG = *(*int32)(unsafe.Add(a, uint32(b)+36))
				z = base.I32_rotl(aH^bF, bG)
				bH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(i)%32))&c)+uint32(_consts[148])))
				bI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(h)%32))&c)+uint32(_consts[147])))
				bJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(g)%32))&c)+uint32(_consts[146])))
				bK = *(*int32)(unsafe.Add(a, uint32(z&e<<(uint(f)%32))+uint32(_consts[145])))
				aI = bH ^ (bI + (bJ - bK)) ^ aG
				bL = *(*int32)(unsafe.Add(a, uint32(b)+44))
				A = base.I32_rotl(bf-aI, bL)
				bM = *(*int32)(unsafe.Add(a, uint32(A&e<<(uint(f)%32))+uint32(_consts[145])))
				bN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(g)%32))&c)+uint32(_consts[146])))
				bO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(h)%32))&c)+uint32(_consts[147])))
				bP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(i)%32))&c)+uint32(_consts[148])))
				aJ = bM + bN ^ bO - bP ^ aH
				bQ = *(*int32)(unsafe.Add(a, uint32(b)+48))
				bR = *(*int32)(unsafe.Add(a, uint32(b)+52))
				B = base.I32_rotl(aJ+bQ, bR)
				bS = *(*int32)(unsafe.Add(a, uint32(B&e<<(uint(f)%32))+uint32(_consts[145])))
				bT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(g)%32))&c)+uint32(_consts[146])))
				bU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(h)%32))&c)+uint32(_consts[147])))
				bV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(i)%32))&c)+uint32(_consts[148])))
				aK = bS ^ bT - bU + bV ^ aI
				bW = *(*int32)(unsafe.Add(a, uint32(b)+56))
				bX = *(*int32)(unsafe.Add(a, uint32(b)+60))
				C = base.I32_rotl(aK^bW, bX)
				bY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(i)%32))&c)+uint32(_consts[148])))
				bZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(h)%32))&c)+uint32(_consts[147])))
				b0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(g)%32))&c)+uint32(_consts[146])))
				b1 = *(*int32)(unsafe.Add(a, uint32(C&e<<(uint(f)%32))+uint32(_consts[145])))
				aL = bY ^ (bZ + (b0 - b1)) ^ aJ
				b2 = *(*int32)(unsafe.Add(a, uint32(b)+68))
				D = base.I32_rotl(be-aL, b2)
				b3 = *(*int32)(unsafe.Add(a, uint32(D&e<<(uint(f)%32))+uint32(_consts[145])))
				b4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(g)%32))&c)+uint32(_consts[146])))
				b5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(h)%32))&c)+uint32(_consts[147])))
				b6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(i)%32))&c)+uint32(_consts[148])))
				aM = b3 + b4 ^ b5 - b6 ^ aK
				b7 = *(*int32)(unsafe.Add(a, uint32(b)+72))
				b8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
				E = base.I32_rotl(aM+b7, b8)
				b9 = *(*int32)(unsafe.Add(a, uint32(E&e<<(uint(f)%32))+uint32(_consts[145])))
				ca = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(g)%32))&c)+uint32(_consts[146])))
				cb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(h)%32))&c)+uint32(_consts[147])))
				cc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(i)%32))&c)+uint32(_consts[148])))
				aN = b9 ^ ca - cb + cc ^ aL
				cd = *(*int32)(unsafe.Add(a, uint32(b)+80))
				ce = *(*int32)(unsafe.Add(a, uint32(b)+84))
				F = base.I32_rotl(aN^cd, ce)
				cf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(i)%32))&c)+uint32(_consts[148])))
				cg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(h)%32))&c)+uint32(_consts[147])))
				ch = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(g)%32))&c)+uint32(_consts[146])))
				ci = *(*int32)(unsafe.Add(a, uint32(F&e<<(uint(f)%32))+uint32(_consts[145])))
				as = cf ^ (cg + (ch - ci)) ^ aM
				cj = *(*int32)(unsafe.Add(a, uint32(b)+92))
				G = base.I32_rotl(bd-as, cj)
				ck = *(*int32)(unsafe.Add(a, uint32(G&e<<(uint(f)%32))+uint32(_consts[145])))
				cl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(g)%32))&c)+uint32(_consts[146])))
				cm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(h)%32))&c)+uint32(_consts[147])))
				cn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(i)%32))&c)+uint32(_consts[148])))
				at = ck + cl ^ cm - cn ^ aN
				co = *(*int32)(unsafe.Add(a, uint32(b)+128))
				if co != 0 {
					aR = as
					aS = at
				} else {
					cp = *(*int32)(unsafe.Add(a, uint32(b)+112))
					cq = *(*int32)(unsafe.Add(a, uint32(b)+96))
					cr = *(*int32)(unsafe.Add(a, uint32(b)+100))
					H = base.I32_rotl(cq+at, cr)
					I = 255
					J = 2
					cs = *(*int32)(unsafe.Add(a, uint32(H&I<<(uint(J)%32))+uint32(_consts[145])))
					K = 6
					j = 1020
					ct = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(K)%32))&j)+uint32(_consts[146])))
					L = 22
					cu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(L)%32))&j)+uint32(_consts[147])))
					N = 14
					cv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(N)%32))&j)+uint32(_consts[148])))
					aO = cs ^ ct - cu + cv ^ as
					cw = *(*int32)(unsafe.Add(a, uint32(b)+104))
					cx = *(*int32)(unsafe.Add(a, uint32(b)+108))
					O = base.I32_rotl(aO^cw, cx)
					cy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(N)%32))&j)+uint32(_consts[148])))
					cz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(L)%32))&j)+uint32(_consts[147])))
					cA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(K)%32))&j)+uint32(_consts[146])))
					cB = *(*int32)(unsafe.Add(a, uint32(O&I<<(uint(J)%32))+uint32(_consts[145])))
					aP = cy ^ (cz + (cA - cB)) ^ at
					cC = *(*int32)(unsafe.Add(a, uint32(b)+116))
					P = base.I32_rotl(cp-aP, cC)
					cD = *(*int32)(unsafe.Add(a, uint32(P&I<<(uint(J)%32))+uint32(_consts[145])))
					cE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(K)%32))&j)+uint32(_consts[146])))
					cF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(L)%32))&j)+uint32(_consts[147])))
					cG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(N)%32))&j)+uint32(_consts[148])))
					aQ = cD + cE ^ cF - cG ^ aO
					cH = *(*int32)(unsafe.Add(a, uint32(b)+120))
					cI = *(*int32)(unsafe.Add(a, uint32(b)+124))
					Q = base.I32_rotl(aQ+cH, cI)
					cJ = *(*int32)(unsafe.Add(a, uint32(Q&I<<(uint(J)%32))+uint32(_consts[145])))
					cK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(K)%32))&j)+uint32(_consts[146])))
					cL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(L)%32))&j)+uint32(_consts[147])))
					cM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(N)%32))&j)+uint32(_consts[148])))
					aR = aQ
					aS = cJ ^ cK - cL + cM ^ aP
				}
				*(*int32)(unsafe.Add(a, uint32(u))) = aS
				*(*int32)(unsafe.Add(a, uint32(u)+4)) = aR
			} else {
				R = r + 8
				au = *(*int32)(unsafe.Add(a, uint32(R)+4))
				aT = *(*int32)(unsafe.Add(a, uint32(R)))
				cN = *(*int32)(unsafe.Add(a, uint32(b)+4))
				cO = *(*int32)(unsafe.Add(a, uint32(b)))
				cP = *(*int32)(unsafe.Add(a, uint32(b)+128))
				if cP == 0 {
					cQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
					cR = *(*int32)(unsafe.Add(a, uint32(b)+120))
					cS = *(*int32)(unsafe.Add(a, uint32(b)+124))
					S = base.I32_rotl(cR+au, cS)
					T = 255
					U = 2
					cT = *(*int32)(unsafe.Add(a, uint32(S&T<<(uint(U)%32))+uint32(_consts[145])))
					V = 6
					k = 1020
					cU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(V)%32))&k)+uint32(_consts[146])))
					W = 22
					cV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(W)%32))&k)+uint32(_consts[147])))
					X = 14
					cW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(X)%32))&k)+uint32(_consts[148])))
					aU = cT ^ cU - cV + cW ^ aT
					cX = *(*int32)(unsafe.Add(a, uint32(b)+116))
					Y = base.I32_rotl(cQ-aU, cX)
					cY = *(*int32)(unsafe.Add(a, uint32(Y&T<<(uint(U)%32))+uint32(_consts[145])))
					cZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(V)%32))&k)+uint32(_consts[146])))
					c0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(W)%32))&k)+uint32(_consts[147])))
					c1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(X)%32))&k)+uint32(_consts[148])))
					aV = cY + cZ ^ c0 - c1 ^ au
					c2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
					c3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
					Z = base.I32_rotl(aV^c2, c3)
					c4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(X)%32))&k)+uint32(_consts[148])))
					c5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(W)%32))&k)+uint32(_consts[147])))
					c6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(V)%32))&k)+uint32(_consts[146])))
					c7 = *(*int32)(unsafe.Add(a, uint32(Z&T<<(uint(U)%32))+uint32(_consts[145])))
					aW = c4 ^ (c5 + (c6 - c7)) ^ aU
					c8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
					c9 = *(*int32)(unsafe.Add(a, uint32(b)+100))
					aa = base.I32_rotl(aW+c8, c9)
					da = *(*int32)(unsafe.Add(a, uint32(aa&T<<(uint(U)%32))+uint32(_consts[145])))
					db = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(V)%32))&k)+uint32(_consts[146])))
					dc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(W)%32))&k)+uint32(_consts[147])))
					dd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(X)%32))&k)+uint32(_consts[148])))
					av = da ^ db - dc + dd ^ aV
					aX = aW
				} else {
					av = au
					aX = aT
				}
				de = *(*int32)(unsafe.Add(a, uint32(b)+16))
				df = *(*int32)(unsafe.Add(a, uint32(b)+40))
				dg = *(*int32)(unsafe.Add(a, uint32(b)+64))
				dh = *(*int32)(unsafe.Add(a, uint32(b)+88))
				di = *(*int32)(unsafe.Add(a, uint32(b)+92))
				ab = base.I32_rotl(dh-av, di)
				l = 255
				n = 2
				dj = *(*int32)(unsafe.Add(a, uint32(ab&l<<(uint(n)%32))+uint32(_consts[145])))
				o = 6
				d = 1020
				dk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(o)%32))&d)+uint32(_consts[146])))
				p = 22
				dl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(p)%32))&d)+uint32(_consts[147])))
				q = 14
				dm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(q)%32))&d)+uint32(_consts[148])))
				aY = dj + dk ^ dl - dm ^ aX
				dn = *(*int32)(unsafe.Add(a, uint32(b)+80))
				do = *(*int32)(unsafe.Add(a, uint32(b)+84))
				ac = base.I32_rotl(aY^dn, do)
				dp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(q)%32))&d)+uint32(_consts[148])))
				dq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(p)%32))&d)+uint32(_consts[147])))
				dr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(o)%32))&d)+uint32(_consts[146])))
				ds = *(*int32)(unsafe.Add(a, uint32(ac&l<<(uint(n)%32))+uint32(_consts[145])))
				aZ = dp ^ (dq + (dr - ds)) ^ av
				dt = *(*int32)(unsafe.Add(a, uint32(b)+72))
				du = *(*int32)(unsafe.Add(a, uint32(b)+76))
				ad = base.I32_rotl(aZ+dt, du)
				dv = *(*int32)(unsafe.Add(a, uint32(ad&l<<(uint(n)%32))+uint32(_consts[145])))
				dw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(o)%32))&d)+uint32(_consts[146])))
				dx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(p)%32))&d)+uint32(_consts[147])))
				dy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(q)%32))&d)+uint32(_consts[148])))
				a0 = dv ^ dw - dx + dy ^ aY
				dz = *(*int32)(unsafe.Add(a, uint32(b)+68))
				ae = base.I32_rotl(dg-a0, dz)
				dA = *(*int32)(unsafe.Add(a, uint32(ae&l<<(uint(n)%32))+uint32(_consts[145])))
				dB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(o)%32))&d)+uint32(_consts[146])))
				dC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(p)%32))&d)+uint32(_consts[147])))
				dD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(q)%32))&d)+uint32(_consts[148])))
				a1 = dA + dB ^ dC - dD ^ aZ
				dE = *(*int32)(unsafe.Add(a, uint32(b)+56))
				dF = *(*int32)(unsafe.Add(a, uint32(b)+60))
				af = base.I32_rotl(a1^dE, dF)
				dG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(q)%32))&d)+uint32(_consts[148])))
				dH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(p)%32))&d)+uint32(_consts[147])))
				dI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(o)%32))&d)+uint32(_consts[146])))
				dJ = *(*int32)(unsafe.Add(a, uint32(af&l<<(uint(n)%32))+uint32(_consts[145])))
				a2 = dG ^ (dH + (dI - dJ)) ^ a0
				dK = *(*int32)(unsafe.Add(a, uint32(b)+48))
				dL = *(*int32)(unsafe.Add(a, uint32(b)+52))
				ag = base.I32_rotl(a2+dK, dL)
				dM = *(*int32)(unsafe.Add(a, uint32(ag&l<<(uint(n)%32))+uint32(_consts[145])))
				dN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(o)%32))&d)+uint32(_consts[146])))
				dO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(p)%32))&d)+uint32(_consts[147])))
				dP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(q)%32))&d)+uint32(_consts[148])))
				a3 = dM ^ dN - dO + dP ^ a1
				dQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
				ah = base.I32_rotl(df-a3, dQ)
				dR = *(*int32)(unsafe.Add(a, uint32(ah&l<<(uint(n)%32))+uint32(_consts[145])))
				dS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(o)%32))&d)+uint32(_consts[146])))
				dT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(p)%32))&d)+uint32(_consts[147])))
				dU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(q)%32))&d)+uint32(_consts[148])))
				a4 = dR + dS ^ dT - dU ^ a2
				dV = *(*int32)(unsafe.Add(a, uint32(b)+32))
				dW = *(*int32)(unsafe.Add(a, uint32(b)+36))
				ai = base.I32_rotl(a4^dV, dW)
				dX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(q)%32))&d)+uint32(_consts[148])))
				dY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(p)%32))&d)+uint32(_consts[147])))
				dZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(o)%32))&d)+uint32(_consts[146])))
				d0 = *(*int32)(unsafe.Add(a, uint32(ai&l<<(uint(n)%32))+uint32(_consts[145])))
				a5 = dX ^ (dY + (dZ - d0)) ^ a3
				d1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
				d2 = *(*int32)(unsafe.Add(a, uint32(b)+28))
				aj = base.I32_rotl(a5+d1, d2)
				d3 = *(*int32)(unsafe.Add(a, uint32(aj&l<<(uint(n)%32))+uint32(_consts[145])))
				d4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(o)%32))&d)+uint32(_consts[146])))
				d5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(p)%32))&d)+uint32(_consts[147])))
				d6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(q)%32))&d)+uint32(_consts[148])))
				a6 = d3 ^ d4 - d5 + d6 ^ a4
				d7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
				ak = base.I32_rotl(de-a6, d7)
				d8 = *(*int32)(unsafe.Add(a, uint32(ak&l<<(uint(n)%32))+uint32(_consts[145])))
				d9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(o)%32))&d)+uint32(_consts[146])))
				ea = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(p)%32))&d)+uint32(_consts[147])))
				eb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(q)%32))&d)+uint32(_consts[148])))
				a7 = d8 + d9 ^ ea - eb ^ a5
				ec = *(*int32)(unsafe.Add(a, uint32(b)+8))
				ed = *(*int32)(unsafe.Add(a, uint32(b)+12))
				al = base.I32_rotl(a7^ec, ed)
				ee = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(q)%32))&d)+uint32(_consts[148])))
				ef = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(p)%32))&d)+uint32(_consts[147])))
				eg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(o)%32))&d)+uint32(_consts[146])))
				eh = *(*int32)(unsafe.Add(a, uint32(al&l<<(uint(n)%32))+uint32(_consts[145])))
				a8 = ee ^ (ef + (eg - eh)) ^ a6
				*(*int32)(unsafe.Add(a, uint32(R)+4)) = a8
				am = base.I32_rotl(a8+cO, cN)
				ei = *(*int32)(unsafe.Add(a, uint32(am&l<<(uint(n)%32))+uint32(_consts[145])))
				ej = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(o)%32))&d)+uint32(_consts[146])))
				ek = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(p)%32))&d)+uint32(_consts[147])))
				el = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(q)%32))&d)+uint32(_consts[148])))
				*(*int32)(unsafe.Add(a, uint32(R))) = ei ^ ej - ek + el ^ a7
			}
			aw = *(*int32)(unsafe.Add(a, uint32(r)+8))
			ax = 16
			a9 = -16711936
			an = 8
			*(*int32)(unsafe.Add(a, uint32(az))) = int32(uint32((aw^base.I32_rotr(aw, ax))&a9)>>(uint(an)%32)) ^ base.I32_rotr(aw, an)
			ay = *(*int32)(unsafe.Add(a, uint32(r)+12))
			*(*int32)(unsafe.Add(a, uint32(az)+4)) = int32(uint32((ay^base.I32_rotr(ay, ax))&a9)>>(uint(an)%32)) ^ base.I32_rotr(ay, an)
			m.G0 = r + ax
			ba = s + ao
			if uint32(ba) <= uint32(l3-ao) {
				s = ba
				continue
			}
			break
			break
		}
	} else {
	}
	return 1
}
func Fn19838(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bY, bZ, b0, b1, aF, bi, b2, aG, ck, cl, cm, cn, b, b3, o, bj int32
	var q, X, bk, bl, bm, bn, bo, h, Y, aH, Z, j, aa, aI, ab, ac int32
	var bp, bq, br, bs, ad, ae, af, ag, bt, bu, bv, bw, ah, ai, aj, ak int32
	var bx, by, bz, al, r, s, d, t, aJ, u, k, v, aK, w, x, y int32
	var z, A, B, C, D, E, F, am, bA, bB, b4, e, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, b5, bC, b6, b7, b8, b9 int32
	var ca, aZ, an, bD, co, cp, cq, cr, cs, c, cb, p, bE, G, ao, bF int32
	var bG, bH, bI, bJ, i, ap, a0, aq, l, ar, a1, as, at, bK, bL, bM int32
	var bN, au, av, aw, ax, bO, bP, bQ, bR, ay, az, aA, aB, bS, bT, bU int32
	var aC, H, I, f, J, a2, K, n, L, a3, N, O, P, Q, R, S int32
	var T, U, V, W, aD, bV, bW, cc, g, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, bd, be, bf, bg, bh, cd, bX, ce, cf, cg, ch, ci, cj, aE int32
	if l2 == 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b0 = bZ + l2<<3
	if uint32(b0) < uint32(bZ) {
		goto c
	}
	b1 = bY
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b1 + int32(uint32(l2)>>29)
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if aF != 0 {
		goto e
	}
	aZ = l1
	an = l2
f:
	bD = int32(uint32(an) >> 6)
	if bD != 0 {
		goto g
	}
	cj = aZ
	aE = an
h:
	if aE == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = aE
	if aE == 0 {
		goto a
	}
	base.MemoryCopy(m, l0+24, cj, aE)
a:
	return 1
c:
	b1 = bY + 1
	goto d
g:
	if bD != 0 {
		goto i
	}
b:
	cj = aZ + an&-64
	aE = an & 63
	goto h
j:
	if l2 != 0 {
		goto k
	}
l:
	co = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = co + l2
	return 1
e:
	bi = l0 + 24
	b2 = bi + aF
	if uint32(l2+aF|l2) < 64 {
		goto j
	}
	aG = 64 - aF
	if aG != 0 {
		goto m
	}
n:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)))
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = bi
	b3 = 1
	o = cl
	bj = ck
	q = cm
	X = cn
o:
	bk = *(*int32)(unsafe.Add(a, uint32(b+12)))
	bl = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bm = *(*int32)(unsafe.Add(a, uint32(b+8)))
	bn = *(*int32)(unsafe.Add(a, uint32(b)))
	bo = *(*int32)(unsafe.Add(a, uint32(b+16)))
	h = 3
	Y = base.I32_rotl(bn+((q^X)&o^X+bj), h)
	aH = 7
	Z = base.I32_rotl(X+bl+(Y&(o^q)^q), aH)
	j = 11
	aa = base.I32_rotl(q+bm+(Z&(Y^o)^o), j)
	aI = 19
	ab = base.I32_rotl(o+bk+(aa&(Y^Z)^Y), aI)
	ac = base.I32_rotl(bo+Y+(ab&(aa^Z)^Z), h)
	bp = *(*int32)(unsafe.Add(a, uint32(b+32)))
	bq = *(*int32)(unsafe.Add(a, uint32(b+28)))
	br = *(*int32)(unsafe.Add(a, uint32(b+24)))
	bs = *(*int32)(unsafe.Add(a, uint32(b+20)))
	ad = base.I32_rotl(Z+bs+(ac&(ab^aa)^aa), aH)
	ae = base.I32_rotl(aa+br+(ad&(ab^ac)^ab), j)
	af = base.I32_rotl(ab+bq+(ae&(ad^ac)^ac), aI)
	ag = base.I32_rotl(ac+bp+(af&(ae^ad)^ad), h)
	bt = *(*int32)(unsafe.Add(a, uint32(b+48)))
	bu = *(*int32)(unsafe.Add(a, uint32(b+44)))
	bv = *(*int32)(unsafe.Add(a, uint32(b+40)))
	bw = *(*int32)(unsafe.Add(a, uint32(b+36)))
	ah = base.I32_rotl(ad+bw+(ag&(ae^af)^ae), aH)
	ai = base.I32_rotl(ae+bv+(ah&(af^ag)^af), j)
	aj = base.I32_rotl(af+bu+(ai&(ah^ag)^ag), aI)
	ak = base.I32_rotl(ag+bt+(aj&(ah^ai)^ah), h)
	bx = *(*int32)(unsafe.Add(a, uint32(b+60)))
	by = *(*int32)(unsafe.Add(a, uint32(b+56)))
	bz = *(*int32)(unsafe.Add(a, uint32(b+52)))
	al = base.I32_rotl(ah+bz+(ak&(aj^ai)^ai), aH)
	r = base.I32_rotl(ai+by+(al&(aj^ak)^aj), j)
	s = base.I32_rotl(aj+bx+(r&(ak^al)^ak), aI)
	d = 1518500249
	t = base.I32_rotl(bn+ak+(s&(r|al)|r&al)+d, h)
	aJ = 5
	u = base.I32_rotl(al+bo+(t&(r|s)|r&s)+d, aJ)
	k = 9
	v = base.I32_rotl(r+bp+(u&(t|s)|t&s)+d, k)
	aK = 13
	w = base.I32_rotl(s+bt+(v&(u|t)|u&t)+d, aK)
	x = base.I32_rotl(bl+t+(w&(u|v)|u&v)+d, h)
	y = base.I32_rotl(u+bs+(x&(w|v)|w&v)+d, aJ)
	z = base.I32_rotl(v+bw+(y&(w|x)|w&x)+d, k)
	A = base.I32_rotl(w+bz+(z&(y|x)|y&x)+d, aK)
	B = base.I32_rotl(bm+x+(A&(y|z)|y&z)+d, h)
	C = base.I32_rotl(y+br+(B&(A|z)|A&z)+d, aJ)
	D = base.I32_rotl(z+bv+(C&(A|B)|A&B)+d, k)
	E = base.I32_rotl(A+by+(D&(C|B)|C&B)+d, aK)
	F = base.I32_rotl(bk+B+(E&(C|D)|C&D)+d, h)
	am = base.I32_rotl(C+bq+(F&(E|D)|E&D)+d, aJ)
	bA = base.I32_rotl(D+bu+(am&(E|F)|E&F)+d, k)
	bB = base.I32_rotl(E+bx+(bA&(am|F)|am&F)+d, aK)
	b4 = bB ^ bA
	e = 1859775393
	aL = base.I32_rotl(bn+F+(b4^am)+e, h)
	aM = base.I32_rotl(am+bp+(aL^b4)+e, k)
	aN = base.I32_rotl(bA+bo+(aM^(aL^bB))+e, j)
	aO = 15
	aP = base.I32_rotl(bB+bt+(aM^aL^aN)+e, aO)
	aQ = base.I32_rotl(bm+aL+(aN^aM^aP)+e, h)
	aR = base.I32_rotl(aM+bv+(aN^aP^aQ)+e, k)
	aS = base.I32_rotl(aN+br+(aR^(aP^aQ))+e, j)
	aT = base.I32_rotl(aP+by+(aR^aQ^aS)+e, aO)
	aU = base.I32_rotl(bl+aQ+(aS^aR^aT)+e, h)
	aV = base.I32_rotl(aR+bw+(aS^aT^aU)+e, k)
	aW = base.I32_rotl(aS+bs+(aV^(aT^aU))+e, j)
	aX = base.I32_rotl(aT+bz+(aV^aU^aW)+e, aO)
	aY = base.I32_rotl(bk+aU+(aW^aV^aX)+e, h)
	b5 = bj + aY
	*(*int32)(unsafe.Add(a, uint32(l0))) = b5
	bC = base.I32_rotl(aV+bu+(aW^aX^aY)+e, k)
	b6 = bC + X
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b6
	b7 = base.I32_rotl(aW+bq+(aX^aY^bC)+e, j)
	b8 = b7 + q
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b8
	b9 = base.I32_rotl(aX+bx+(bC^aY^b7)+e, aO) + o
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b9
	ca = b3 - 1
	if ca != 0 {
		b = b - -64
		b3 = ca
		o = b9
		bj = b5
		q = b8
		X = b6
		goto o
	}
	base.MemoryFill(m, bi, int32(0), int32(68))
	aZ = l1 + aG
	an = l2 - aG
	goto f
m:
	base.MemoryCopy(m, b2, l1, aG)
	goto n
k:
	base.MemoryCopy(m, b2, l1, l2)
	goto l
i:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)))
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = aZ
	cb = bD
	p = cq
	bE = cp
	G = cr
	ao = cs
p:
	bF = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bG = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bH = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	bJ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	i = 3
	ap = base.I32_rotl(bI+((G^ao)&p^ao+bE), i)
	a0 = 7
	aq = base.I32_rotl(ao+bG+(ap&(p^G)^G), a0)
	l = 11
	ar = base.I32_rotl(G+bH+(aq&(ap^p)^p), l)
	a1 = 19
	as = base.I32_rotl(p+bF+(ar&(ap^aq)^ap), a1)
	at = base.I32_rotl(bJ+ap+(as&(ar^aq)^aq), i)
	bK = *(*int32)(unsafe.Add(a, uint32(c+32)))
	bL = *(*int32)(unsafe.Add(a, uint32(c+28)))
	bM = *(*int32)(unsafe.Add(a, uint32(c+24)))
	bN = *(*int32)(unsafe.Add(a, uint32(c+20)))
	au = base.I32_rotl(aq+bN+(at&(as^ar)^ar), a0)
	av = base.I32_rotl(ar+bM+(au&(as^at)^as), l)
	aw = base.I32_rotl(as+bL+(av&(au^at)^at), a1)
	ax = base.I32_rotl(at+bK+(aw&(av^au)^au), i)
	bO = *(*int32)(unsafe.Add(a, uint32(c+48)))
	bP = *(*int32)(unsafe.Add(a, uint32(c+44)))
	bQ = *(*int32)(unsafe.Add(a, uint32(c+40)))
	bR = *(*int32)(unsafe.Add(a, uint32(c+36)))
	ay = base.I32_rotl(au+bR+(ax&(av^aw)^av), a0)
	az = base.I32_rotl(av+bQ+(ay&(aw^ax)^aw), l)
	aA = base.I32_rotl(aw+bP+(az&(ay^ax)^ax), a1)
	aB = base.I32_rotl(ax+bO+(aA&(ay^az)^ay), i)
	bS = *(*int32)(unsafe.Add(a, uint32(c+60)))
	bT = *(*int32)(unsafe.Add(a, uint32(c+56)))
	bU = *(*int32)(unsafe.Add(a, uint32(c+52)))
	aC = base.I32_rotl(ay+bU+(aB&(aA^az)^az), a0)
	H = base.I32_rotl(az+bT+(aC&(aA^aB)^aA), l)
	I = base.I32_rotl(aA+bS+(H&(aB^aC)^aB), a1)
	f = 1518500249
	J = base.I32_rotl(bI+aB+(I&(H|aC)|H&aC)+f, i)
	a2 = 5
	K = base.I32_rotl(aC+bJ+(J&(H|I)|H&I)+f, a2)
	n = 9
	L = base.I32_rotl(H+bK+(K&(J|I)|J&I)+f, n)
	a3 = 13
	N = base.I32_rotl(I+bO+(L&(K|J)|K&J)+f, a3)
	O = base.I32_rotl(bG+J+(N&(K|L)|K&L)+f, i)
	P = base.I32_rotl(K+bN+(O&(N|L)|N&L)+f, a2)
	Q = base.I32_rotl(L+bR+(P&(N|O)|N&O)+f, n)
	R = base.I32_rotl(N+bU+(Q&(P|O)|P&O)+f, a3)
	S = base.I32_rotl(bH+O+(R&(P|Q)|P&Q)+f, i)
	T = base.I32_rotl(P+bM+(S&(R|Q)|R&Q)+f, a2)
	U = base.I32_rotl(Q+bQ+(T&(R|S)|R&S)+f, n)
	V = base.I32_rotl(R+bT+(U&(T|S)|T&S)+f, a3)
	W = base.I32_rotl(bF+S+(V&(T|U)|T&U)+f, i)
	aD = base.I32_rotl(T+bL+(W&(V|U)|V&U)+f, a2)
	bV = base.I32_rotl(U+bP+(aD&(V|W)|V&W)+f, n)
	bW = base.I32_rotl(V+bS+(bV&(aD|W)|aD&W)+f, a3)
	cc = bW ^ bV
	g = 1859775393
	a4 = base.I32_rotl(bI+W+(cc^aD)+g, i)
	a5 = base.I32_rotl(aD+bK+(a4^cc)+g, n)
	a6 = base.I32_rotl(bV+bJ+(a5^(a4^bW))+g, l)
	a7 = 15
	a8 = base.I32_rotl(bW+bO+(a5^a4^a6)+g, a7)
	a9 = base.I32_rotl(bH+a4+(a6^a5^a8)+g, i)
	ba = base.I32_rotl(a5+bQ+(a6^a8^a9)+g, n)
	bb = base.I32_rotl(a6+bM+(ba^(a8^a9))+g, l)
	bc = base.I32_rotl(a8+bT+(ba^a9^bb)+g, a7)
	bd = base.I32_rotl(bG+a9+(bb^ba^bc)+g, i)
	be = base.I32_rotl(ba+bR+(bb^bc^bd)+g, n)
	bf = base.I32_rotl(bb+bN+(be^(bc^bd))+g, l)
	bg = base.I32_rotl(bc+bU+(be^bd^bf)+g, a7)
	bh = base.I32_rotl(bF+bd+(bf^be^bg)+g, i)
	cd = bE + bh
	*(*int32)(unsafe.Add(a, uint32(l0))) = cd
	bX = base.I32_rotl(be+bP+(bf^bg^bh)+g, n)
	ce = bX + ao
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ce
	cf = base.I32_rotl(bf+bL+(bg^bh^bX)+g, l)
	cg = cf + G
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cg
	ch = base.I32_rotl(bg+bS+(bX^bh^cf)+g, a7) + p
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ch
	ci = cb - 1
	if ci != 0 {
		c = c - -64
		cb = ci
		p = ch
		bE = cd
		G = cg
		ao = ce
		goto p
	}
	goto b
	goto b
}
func Fn19845(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a8, d, b, c, a9, ba, t, T, U, V, k, l, W, bb, bc, bd int32
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, X int32
	var Y, u, Z, v, n, aa, ab, ac, o, w, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, x, ap, p, y, z, A, aq, ar, B, i int32
	var as, bt, bu, bv, C, at, au, g, bw, D, E, av, e, F, bx, by int32
	var bz, aw, ax, ay, bA, az, aA, bB, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, bP, bQ, aB, aC, G, aD, H, q, aE, aF, aG int32
	var r, I, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, J, aT int32
	var s, K, L, N, aU, aV, O, j, aW, bR, bS, bT, P, aX, aY, h int32
	var bU, Q, R, aZ, f, S, bV, bW, bX, a0, a1, a2, bY, a3, a4, bZ int32
	var b0, a5, b1, b2, a6, a7 int32
	a8 = m.G0
	d = a8 - 144
	m.G0 = d
	b = l0 + 20
	c = l0 + 12
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	t = 0
	T = a9
	U = ba
	for {
		V = l1 + t
		k = *(*int32)(unsafe.Add(a, uint32(V+4)))
		l = *(*int32)(unsafe.Add(a, uint32(V)))
		W = 159
		bb = U&W | 64
		*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(bb)
		bc = T&W | 32
		*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(bc)
		*(*int32)(unsafe.Add(a, uint32(d)+128)) = l
		*(*int32)(unsafe.Add(a, uint32(d)+136)) = l
		*(*int32)(unsafe.Add(a, uint32(d)+132)) = k
		*(*int32)(unsafe.Add(a, uint32(d)+140)) = k
		bd = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
		be = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+uint32(_consts[149]))))
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(be)
		bf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
		bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[149]))))
		*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(bg)
		bh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
		bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+uint32(_consts[149]))))
		*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(bi)
		bj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
		bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+uint32(_consts[149]))))
		*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(bk)
		bl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
		bm = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[149]))))
		*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(bm)
		bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
		bo = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[149]))))
		*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(bo)
		bp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
		bq = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+uint32(_consts[149]))))
		*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(bq)
		br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
		bs = int32(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[149]))))
		*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(bs)
		X = *(*int32)(unsafe.Add(a, uint32(c)))
		Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
		u = 4
		Z = (X ^ int32(uint32(Y)>>(uint(u)%32))) & 252645135
		v = Z<<(uint(u)%32) ^ Y
		n = 18
		aa = -859045888
		ab = (v<<(uint(n)%32) ^ v) & aa
		ac = int32(uint32(ab)>>(uint(n)%32)) | ab ^ v
		o = 1
		w = X ^ Z
		ad = (w<<(uint(n)%32) ^ w) & aa
		ae = int32(uint32(ad)>>(uint(n)%32)) | ad ^ w
		af = 1431655765
		ag = (int32(uint32(ac)>>(uint(o)%32)) ^ ae) & af
		ah = ag ^ ae
		ai = 8
		aj = ag<<(uint(o)%32) ^ ac
		ak = (int32(uint32(ah)>>(uint(ai)%32)) ^ aj) & 16711935
		al = ak ^ aj
		am = ak<<(uint(ai)%32) ^ ah
		an = (int32(uint32(al)>>(uint(o)%32)) ^ am) & af
		ao = an ^ am
		x = an<<(uint(o)%32) ^ al
		ap = 16
		p = d
		y = int32(uint32(ao)>>(uint(u)%32))&251658240 | x&65280 | x<<(uint(ap)%32)&16711680 | int32(uint32(x)>>(uint(ap)%32))&255
		z = ao
		A = 0
		for {
			aq = 1
			ar = aq << (uint(A) % 32) & 33027
			if ar != 0 {
				B = aq
			} else {
				B = 2
			}
			i = int32(uint32(y) >> (uint(B) % 32))
			as = 2
			bt = *(*int32)(unsafe.Add(a, uint32((int32(uint32(i)>>7)&3|int32(uint32(i)>>8)&60)<<(uint(as)%32))+uint32(_consts[150])))
			bu = *(*int32)(unsafe.Add(a, uint32(i&63<<(uint(as)%32))+uint32(_consts[151])))
			bv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>13)&252)+uint32(_consts[152])))
			if ar != 0 {
				C = 27
			} else {
				C = 26
			}
			at = int32(int64(i) | int64(y<<(uint(C)%32)))
			au = 48
			g = 2
			bw = *(*int32)(unsafe.Add(a, uint32((int32(uint32(i)>>21)&15|int32(uint32(at)>>22)&au)<<(uint(g)%32))+uint32(_consts[153])))
			D = bt | bu | bv | bw
			E = 16
			av = 268435455
			e = int32(uint32(z&av) >> (uint(B) % 32))
			F = 6
			bx = *(*int32)(unsafe.Add(a, uint32((int32(uint32(e)>>(uint(F)%32))&3|int32(uint32(e)>>7)&60)<<(uint(g)%32))+uint32(_consts[154])))
			by = *(*int32)(unsafe.Add(a, uint32(e&63<<(uint(g)%32))+uint32(_consts[155])))
			bz = *(*int32)(unsafe.Add(a, uint32((int32(uint32(e)>>13)&15|int32(uint32(e)>>14)&au)<<(uint(g)%32))+uint32(_consts[156])))
			aw = int32(int64(e) | int64(z<<(uint(C)%32)))
			ax = 20
			ay = 1
			bA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(ax)%32))&224|(int32(uint32(e)>>(uint(ax)%32))&ay|int32(uint32(e)>>21)&F)<<(uint(g)%32))+uint32(_consts[157])))
			az = bx | by | bz | bA
			*(*int32)(unsafe.Add(a, uint32(p))) = base.I32_rotl(D<<(uint(E)%32), g) | az&65535<<(uint(g)%32)
			*(*int32)(unsafe.Add(a, uint32(p+4))) = (D&67043328|int32(uint32(az)>>(uint(E)%32)))<<(uint(F)%32) | int32(uint32(D)>>26)
			aA = A + ay
			if aA != E {
				p = p + 8
				y = at & av
				z = aw
				A = aA
				continue
			}
			break
			break
		}
		Fn17568(m, d+136, d, 1)
		a = m.M
		bB = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
		bC = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+uint32(_consts[149]))))
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bC)
		bD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
		bE = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+uint32(_consts[149]))))
		*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(bE)
		bF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
		bG = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+uint32(_consts[149]))))
		*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(bG)
		bH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
		bI = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+uint32(_consts[149]))))
		*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(bI)
		bJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
		bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+uint32(_consts[149]))))
		*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(bK)
		bL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
		bM = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+uint32(_consts[149]))))
		*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(bM)
		bN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
		bO = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+uint32(_consts[149]))))
		*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(bO)
		bP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
		bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+uint32(_consts[149]))))
		*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(bQ)
		aB = *(*int32)(unsafe.Add(a, uint32(b)))
		aC = *(*int32)(unsafe.Add(a, uint32(b)+4))
		G = 4
		aD = (aB ^ int32(uint32(aC)>>(uint(G)%32))) & 252645135
		H = aD<<(uint(G)%32) ^ aC
		q = 18
		aE = -859045888
		aF = (H<<(uint(q)%32) ^ H) & aE
		aG = int32(uint32(aF)>>(uint(q)%32)) | aF ^ H
		r = 1
		I = aB ^ aD
		aH = (I<<(uint(q)%32) ^ I) & aE
		aI = int32(uint32(aH)>>(uint(q)%32)) | aH ^ I
		aJ = 1431655765
		aK = (int32(uint32(aG)>>(uint(r)%32)) ^ aI) & aJ
		aL = aK ^ aI
		aM = 8
		aN = aK<<(uint(r)%32) ^ aG
		aO = (int32(uint32(aL)>>(uint(aM)%32)) ^ aN) & 16711935
		aP = aO ^ aN
		aQ = aO<<(uint(aM)%32) ^ aL
		aR = (int32(uint32(aP)>>(uint(r)%32)) ^ aQ) & aJ
		aS = aR ^ aQ
		J = aR<<(uint(r)%32) ^ aP
		aT = 16
		s = d
		K = int32(uint32(aS)>>(uint(G)%32))&251658240 | J&65280 | J<<(uint(aT)%32)&16711680 | int32(uint32(J)>>(uint(aT)%32))&255
		L = aS
		N = 0
		for {
			aU = 1
			aV = aU << (uint(N) % 32) & 33027
			if aV != 0 {
				O = aU
			} else {
				O = 2
			}
			j = int32(uint32(K) >> (uint(O) % 32))
			aW = 2
			bR = *(*int32)(unsafe.Add(a, uint32((int32(uint32(j)>>7)&3|int32(uint32(j)>>8)&60)<<(uint(aW)%32))+uint32(_consts[150])))
			bS = *(*int32)(unsafe.Add(a, uint32(j&63<<(uint(aW)%32))+uint32(_consts[151])))
			bT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j)>>13)&252)+uint32(_consts[152])))
			if aV != 0 {
				P = 27
			} else {
				P = 26
			}
			aX = int32(int64(j) | int64(K<<(uint(P)%32)))
			aY = 48
			h = 2
			bU = *(*int32)(unsafe.Add(a, uint32((int32(uint32(j)>>21)&15|int32(uint32(aX)>>22)&aY)<<(uint(h)%32))+uint32(_consts[153])))
			Q = bR | bS | bT | bU
			R = 16
			aZ = 268435455
			f = int32(uint32(L&aZ) >> (uint(O) % 32))
			S = 6
			bV = *(*int32)(unsafe.Add(a, uint32((int32(uint32(f)>>(uint(S)%32))&3|int32(uint32(f)>>7)&60)<<(uint(h)%32))+uint32(_consts[154])))
			bW = *(*int32)(unsafe.Add(a, uint32(f&63<<(uint(h)%32))+uint32(_consts[155])))
			bX = *(*int32)(unsafe.Add(a, uint32((int32(uint32(f)>>13)&15|int32(uint32(f)>>14)&aY)<<(uint(h)%32))+uint32(_consts[156])))
			a0 = int32(int64(f) | int64(L<<(uint(P)%32)))
			a1 = 20
			a2 = 1
			bY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a0)>>(uint(a1)%32))&224|(int32(uint32(f)>>(uint(a1)%32))&a2|int32(uint32(f)>>21)&S)<<(uint(h)%32))+uint32(_consts[157])))
			a3 = bV | bW | bX | bY
			*(*int32)(unsafe.Add(a, uint32(s))) = base.I32_rotl(Q<<(uint(R)%32), h) | a3&65535<<(uint(h)%32)
			*(*int32)(unsafe.Add(a, uint32(s+4))) = (Q&67043328|int32(uint32(a3)>>(uint(R)%32)))<<(uint(S)%32) | int32(uint32(Q)>>26)
			a4 = N + a2
			if a4 != R {
				s = s + 8
				K = aX & aZ
				L = a0
				N = a4
				continue
			}
			break
			break
		}
		Fn17568(m, d+128, d, 1)
		a = m.M
		bZ = *(*int32)(unsafe.Add(a, uint32(d)+140))
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k ^ bZ
		b0 = *(*int32)(unsafe.Add(a, uint32(d)+128))
		a5 = l ^ b0
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = a5
		b1 = *(*int32)(unsafe.Add(a, uint32(d)+132))
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = k ^ b1
		b2 = *(*int32)(unsafe.Add(a, uint32(d)+136))
		a6 = l ^ b2
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a6
		a7 = t + 8
		if uint32(a7) < uint32(l2) {
			t = a7
			T = a5
			U = a6
			continue
		}
		break
		break
	}
	m.G0 = d + 144
	return
}
func Fn19940(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, b, c, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A int32
	_, _ = s, u
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto e
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if f&4 != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	A = m.G0
	m.G0 = A + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(g) <= uint32(b) {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+348))
	if uint32(h) <= uint32(b) {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+352))
	if uint32(b) < uint32(j) {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = b
a:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	z = y & 251
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(z)
	goto g
c:
	o = *(*int32)(unsafe.Add(a, _consts[158]))
	if o != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, _consts[162]))
	m.T0[w].(func(*base.Module, int32))(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
d:
	l = *(*int32)(unsafe.Add(a, uint32(c)+528))
	if l == 0 {
		goto c
	}
	Fn19923(m, c, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto a
h:
	i = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = b
	goto a
b:
	return
i:
	p = *(*int32)(unsafe.Add(a, _consts[159]))
	q = m.T0[p].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = 25704416
	t = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*int32)(unsafe.Add(a, _consts[160])) = t - q
	u = 25704452
	v = *(*int32)(unsafe.Add(a, _consts[161]))
	*(*int32)(unsafe.Add(a, _consts[161])) = v - 1
	goto j
}
func Fn19981(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, c, k, f, l, n, o, p, q, g, r, s, t, u, v int32
	var w, x int32
	var y, d, h, z, i int64
	var A, e float64
	_, _, _ = l, p, w
	j = m.G0
	b = j - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k < 2 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if f == 0 {
		goto b
	}
	l = m.T0[f].(func(*base.Module, int32, int32) int32)(m, c, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)))
	h = y
e:
	z = *(*int64)(unsafe.Add(a, uint32(l1)+136))
	i = (h - z) * 1000000
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	g = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if g != 0 {
		goto f
	}
g:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+94)))
	if t&2 != 0 {
		goto h
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l1)+136)) = 0
	m.G0 = b + 16
	return
b:
	o = *(*int32)(unsafe.Add(a, uint32(c)+64))
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, c, b+8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+8))
	e = base.F64_mul(A, float64(8.64e+07))
	if base.F64_lt(e, float64(-9.223372036854775e+18)) != 0 {
		d = int64(-9223372036854775807 - 1)
		goto d
	}
	if base.F64_gt(e, float64(9.223372036854775e+18)) != 0 {
		d = 9223372036854775807
		goto d
	}
	d = base.I64_trunc_sat_f64_s(e)
d:
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	h = d
	goto e
a:
	return
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	m.T0[g].(func(*base.Module, int32, int32, int64))(m, r, s, i)
	a = m.M
	goto g
h:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	w = m.T0[v].(func(*base.Module, int32, int32, int32, int32) int32)(m, 2, u, l1, b+8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn20029(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, s, b, j, k, t, u, l, v, n, w, x, y, z, o, f int32
	var p, A, B, C, D, q, E, F, G, H, g, c int32
	var r, h, d, i, I int64
	_ = C
	e = 0
	s = m.G0
	b = s - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == e {
		c = e
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if 252 < uint32((t-4)&255) {
		c = e
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	u = *(*int32)(unsafe.Add(a, uint32(k)+24))
	l = m.T0[u].(func(*base.Module, int32, int32) int32)(m, j, b+8)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	h = base.I64_extend32_s(r)
	d = h * base.I64_extend_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	if l != 0 {
		c = l
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if i == d {
		c = 0
		goto a
	}
	if d < i {
		goto c
	}
	if d < h+i {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	f = base.I32_wrap_i64(r)
	if f != 0 {
		goto e
	}
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+40))
	C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, p, 5, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	I = *(*int64)(unsafe.Add(a, uint32(b)))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	G = m.T0[F].(func(*base.Module, int32, int32, int32, int64) int32)(m, q, o, f, I-h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	g = G
g:
	if g != 0 {
		c = g
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	return 0
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+16))
	y = m.T0[x].(func(*base.Module, int32, int64) int32)(m, n, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	g = y
	goto g
e:
	base.MemoryFill(m, o, int32(0), f)
	goto f
}
func Fn20049(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, g, h, b, c, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A int32
	_, _ = u, w
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto e
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if f&144 != 0 {
		goto f
	}
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	A = m.G0
	m.G0 = A + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn19989(m, l0)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto g
	}
b:
	return
h:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(i) <= uint32(b) {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+348))
	if uint32(j) <= uint32(b) {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+352))
	if uint32(b) < uint32(l) {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = b
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	goto i
c:
	if b == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[158]))
	if q != 0 {
		goto k
	}
l:
	y = *(*int32)(unsafe.Add(a, _consts[162]))
	m.T0[y].(func(*base.Module, int32))(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto a
d:
	o = *(*int32)(unsafe.Add(a, uint32(c)+528))
	if o == 0 {
		goto c
	}
	Fn19923(m, c, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto a
j:
	k = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = b
	goto a
k:
	r = *(*int32)(unsafe.Add(a, _consts[159]))
	s = m.T0[r].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = 25704416
	v = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*int32)(unsafe.Add(a, _consts[160])) = v - s
	w = 25704452
	x = *(*int32)(unsafe.Add(a, _consts[161]))
	*(*int32)(unsafe.Add(a, _consts[161])) = x - 1
	goto l
}
func Fn20311(m *base.Module, l0 int32) int32 {
	a := m.M
	var by, q, aB, bz, bA, aC, aD, bB, bC, aE, bD, bE, bF, bG, bH, bI int32
	var aF, bJ, aG, aH, u, G, aI, H, aJ, I, J, aK, v, aL, aM, K int32
	var L, N, aN, aO, b, O, w, f, j, aP, bK, P, Q, k, g, x int32
	var bL, R, d, y, bM, aQ, S, T, U, aR, aS, aT, r, V, aU, bN int32
	var bO, aV, l, aW, z, W, X, Y, bP, bQ, Z, aX, aY, aa, aZ, a0 int32
	var A, ab, a1, ac, a2, ad, ae, a3, B, a4, a5, af, ag, ah, a6, a7 int32
	var c, ai, C, h, n, a8, bR, aj, ak, o, i, D, bS, al, e, E int32
	var bT, a9, am, an, ao, ba, bb, bc, s, ap, bd, bU, bV, be, p, bf int32
	var F, aq, ar, as, bW, bX, at, bg, bh, au, bi, t int32
	var bj, av, bk, aw, bl, ax, bm, bn, bo, bp, bq, ay, br, az, bs, aA int64
	var bt, bu, bv, bw, bY, bx int64
	by = m.G0
	q = by - 16
	m.G0 = q
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if aB&1024 == 0 {
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)))
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aC = bz + bA
	if aC <= 0 {
		goto t
	}
	aD = aC
u:
	bB = Fn19985(m, l0, aD, 1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto e
	}
	if bB != 0 {
		bx = 0
		goto v
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aE != 0 {
		goto w
	}
x:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bF + bG
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	bI = bH & 63999
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(bI)
d:
	aF = Fn20108(m, l0, l0)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto e
	}
	aG = aF & 2
	if aF <= 0 {
		goto y
	}
	a0 = 8
	if aG != 0 {
		t = a0
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ab = q + 8
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	a2 = 0
	bq = 0
	ad = 1
	if ac == ad {
		goto z
	}
	ae = 3 - ac
	a3 = a1 & -2
	if a3 <= ae {
		ag = ae
		ah = a2
		goto f
	}
	B = ae
A:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(A+B))))
	a5 = base.B2i32(a4 != 0)
	if a4 != 0 {
		ag = B
		ah = a5
		goto f
	}
	af = B + 2
	if af < a3 {
		B = af
		goto A
	}
	ag = af
	ah = a5
f:
	a6 = 1
	a7 = ag ^ a6
	c = 2
	ai = ah
	C = A + ac&a6
B:
	h = A + a7
	if uint32(h) <= uint32(C) {
		o = C
		i = ad
		goto g
	}
	n = C
C:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[163]))))
	if bR&1 != 0 {
		goto D
	}
	switch a8 - 43 {
	case 0:
		goto E
	default:
		ak = n
	case 2:
		goto F
	}
h:
	o = ak
	i = ad
g:
	if uint32(h) <= uint32(o) {
		e = o
		goto i
	}
	D = o
G:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bS != 48 {
		e = D
		goto i
	}
	al = D + c
	if uint32(al) < uint32(h) {
		D = al
		goto G
	}
	e = al
i:
	if uint32(h) <= uint32(e) {
		goto H
	}
	E = 0
	ay = bq
I:
	bT = int32(*(*int8)(unsafe.Add(a, uint32(E+e))))
	a9 = bT - 48
	if 9 < uint32(a9) {
		an = E
		az = ay
		ao = ai
		goto J
	}
	br = base.I64_extend_i32_u(a9) + ay*10
	am = E + c
	if uint32(e+am) < uint32(h) {
		E = am
		ay = br
		goto I
	}
	an = am
	az = br
	ao = 1
J:
	if 0 <= az {
		ba = ao
		bb = an
		aA = az
		goto j
	}
	if i != 0 {
		goto K
	}
	bs = int64(-9223372036854775807 - 1)
L:
	bc = ao
	s = an
	bu = bs
M:
	*(*int64)(unsafe.Add(a, uint32(ab))) = bu
	if s != 0 {
		goto k
	}
	if o != e {
		goto k
	}
	p = -1
b:
	bf = c * 19
	if uint32(s) < uint32(bf) {
		au = p
		goto l
	}
	if uint32(bf) < uint32(s) {
		goto N
	}
	F = 0
	aq = e
O:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[164]))))
	bW = base.B2i32(ar != as)
	if bW == 0 {
		goto P
	}
Q:
	if ar != as {
		goto R
	}
	bX = int32(*(*int8)(unsafe.Add(a, uint32(e+c*18))))
	at = bX - 56
S:
	if at < 0 {
		au = p
		goto l
	}
	if i != 0 {
		goto T
	}
	bv = int64(-9223372036854775807 - 1)
U:
	*(*int64)(unsafe.Add(a, uint32(ab))) = bv
	if i != 0 {
		goto V
	}
	bg = p
W:
	if at != 0 {
		goto X
	}
	bh = bg
Y:
	au = bh
l:
	bi = au
Z:
	if bi != 0 {
		t = a0
		goto a
	}
aa:
	bY = *(*int64)(unsafe.Add(a, uint32(q)+8))
	bx = bY
v:
	*(*int64)(unsafe.Add(a, uint32(l0))) = bx
	t = 4
a:
	m.G0 = q + 16
	return t
t:
	if aB&16 == 0 {
		goto d
	}
	aD = 1
	goto u
e:
	return 0
w:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryFill(m, bD+bE, int32(0), aE)
	goto x
y:
	aH = 8
	if aG != 0 {
		t = aH
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = q + 8
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	aJ = 0
	bj = 0
	I = 1
	if H == I {
		goto ab
	}
	J = 3 - H
	aK = aI & -2
	if aK <= J {
		L = J
		N = aJ
		goto m
	}
	v = J
ac:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(u+v))))
	aM = base.B2i32(aL != 0)
	if aL != 0 {
		L = v
		N = aM
		goto m
	}
	K = v + 2
	if K < aK {
		v = K
		goto ac
	}
	L = K
	N = aM
m:
	aN = 1
	aO = L ^ aN
	b = 2
	O = N
	w = u + H&aN
ad:
	f = u + aO
	if uint32(f) <= uint32(w) {
		k = w
		g = I
		goto n
	}
	j = w
ae:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[163]))))
	if bK&1 != 0 {
		goto af
	}
	switch aP - 43 {
	case 0:
		goto ag
	default:
		Q = j
	case 2:
		goto ah
	}
o:
	k = Q
	g = I
n:
	if uint32(f) <= uint32(k) {
		d = k
		goto p
	}
	x = k
ai:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bL != 48 {
		d = x
		goto p
	}
	R = x + b
	if uint32(R) < uint32(f) {
		x = R
		goto ai
	}
	d = R
p:
	if uint32(f) <= uint32(d) {
		goto aj
	}
	y = 0
	av = bj
ak:
	bM = int32(*(*int8)(unsafe.Add(a, uint32(y+d))))
	aQ = bM - 48
	if 9 < uint32(aQ) {
		T = y
		aw = av
		U = O
		goto al
	}
	bk = base.I64_extend_i32_u(aQ) + av*10
	S = y + b
	if uint32(d+S) < uint32(f) {
		y = S
		av = bk
		goto ak
	}
	T = S
	aw = bk
	U = 1
al:
	if 0 <= aw {
		aR = U
		aS = T
		ax = aw
		goto q
	}
	if g != 0 {
		goto am
	}
	bl = int64(-9223372036854775807 - 1)
an:
	aT = U
	r = T
	bn = bl
ao:
	*(*int64)(unsafe.Add(a, uint32(G))) = bn
	if r != 0 {
		goto r
	}
	if k != d {
		goto r
	}
	l = -1
c:
	aW = b * 19
	if uint32(r) < uint32(aW) {
		aa = l
		goto s
	}
	if uint32(aW) < uint32(r) {
		goto ap
	}
	z = 0
	W = d
aq:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[164]))))
	bP = base.B2i32(X != Y)
	if bP == 0 {
		goto ar
	}
as:
	if X != Y {
		goto at
	}
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(d+b*18))))
	Z = bQ - 56
au:
	if Z < 0 {
		aa = l
		goto s
	}
	if g != 0 {
		goto av
	}
	bo = int64(-9223372036854775807 - 1)
aw:
	*(*int64)(unsafe.Add(a, uint32(G))) = bo
	if g != 0 {
		goto ax
	}
	aX = l
ay:
	if Z != 0 {
		goto az
	}
	aY = aX
aA:
	aa = aY
s:
	aZ = aa
aB:
	if aZ <= 1 {
		goto aa
	}
	t = aH
	goto a
ab:
	aO = aI
	b = 1
	O = aJ
	w = u
	goto ad
af:
	P = j + b
	if uint32(P) < uint32(f) {
		j = P
		goto ae
	}
	Q = P
	goto o
ag:
	Q = j + b
	goto o
ah:
	k = j + b
	g = 0
	goto n
q:
	if g != 0 {
		goto aC
	}
	bm = 0 - ax
aD:
	aT = aR
	r = aS
	bn = bm
	goto ao
aj:
	aR = 1
	aS = 0
	ax = bj
	goto q
am:
	bl = 9223372036854775807
	goto an
aC:
	bm = ax
	goto aD
r:
	if aT != 0 {
		l = O
		goto c
	}
	V = r + d
aE:
	aU = 1
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+uint32(_consts[163]))))
	if bO&aU == 0 {
		l = aU
		goto c
	}
	aV = V + b
	if uint32(aV) < uint32(f) {
		V = aV
		goto aE
	}
	l = 0
	goto c
ap:
	if g != 0 {
		goto aF
	}
	bp = int64(-9223372036854775807 - 1)
aG:
	*(*int64)(unsafe.Add(a, uint32(G))) = bp
	aZ = 2
	goto aB
ar:
	if uint32(z) < 17 {
		z = z + 1
		W = W + b
		goto aq
	}
	goto as
at:
	Z = (base.I32_extend8_s(X) - base.I32_extend8_s(Y)) * 10
	goto au
av:
	bo = 9223372036854775807
	goto aw
ax:
	aX = 3
	goto ay
az:
	aY = 2
	goto aA
aF:
	bp = 9223372036854775807
	goto aG
z:
	a7 = a1
	c = 1
	ai = a2
	C = A
	goto B
D:
	aj = n + c
	if uint32(aj) < uint32(h) {
		n = aj
		goto C
	}
	ak = aj
	goto h
E:
	ak = n + c
	goto h
F:
	o = n + c
	i = 0
	goto g
j:
	if i != 0 {
		goto aH
	}
	bt = 0 - aA
aI:
	bc = ba
	s = bb
	bu = bt
	goto M
H:
	ba = 1
	bb = 0
	aA = bq
	goto j
K:
	bs = 9223372036854775807
	goto L
aH:
	bt = aA
	goto aI
k:
	if bc != 0 {
		p = ai
		goto b
	}
	ap = s + e
aJ:
	bd = 1
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+uint32(_consts[163]))))
	if bV&bd == 0 {
		p = bd
		goto b
	}
	be = ap + c
	if uint32(be) < uint32(h) {
		ap = be
		goto aJ
	}
	p = 0
	goto b
N:
	if i != 0 {
		goto aK
	}
	bw = int64(-9223372036854775807 - 1)
aL:
	*(*int64)(unsafe.Add(a, uint32(ab))) = bw
	bi = 2
	goto Z
P:
	if uint32(F) < 17 {
		F = F + 1
		aq = aq + c
		goto O
	}
	goto Q
R:
	at = (base.I32_extend8_s(ar) - base.I32_extend8_s(as)) * 10
	goto S
T:
	bv = 9223372036854775807
	goto U
V:
	bg = 3
	goto W
X:
	bh = 2
	goto Y
aK:
	bw = 9223372036854775807
	goto aL
}
func Fn20401(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, c, h, n, o, e, f, b, p, q, i, r, s, t, u, v int32
	var w, x, y, z, A, B, j, g, k, C, D, E, F, d int32
	_, _, _ = w, y, D
	l = m.G0
	c = l - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, _consts[165]))
	if h != 0 {
		goto c
	}
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = Fn19930(m, base.I64_extend_i32_s(f))
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	if f != 0 {
		goto f
	}
g:
	q = *(*int32)(unsafe.Add(a, uint32(e)+24))
	i = m.T0[q].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, e, 0, b, 4126, c+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if i == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, _consts[158]))
	if s != 0 {
		goto i
	}
j:
	A = *(*int32)(unsafe.Add(a, _consts[162]))
	m.T0[A].(func(*base.Module, int32))(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = i
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	d = j
b:
	m.G0 = c + 16
	return d
c:
	n = m.T0[h].(func(*base.Module, int32) int32)(m, 202)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		d = 3338
		goto b
	}
	goto d
a:
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k == g {
		d = g
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)+40))
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, b, 18, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = F
	goto b
e:
	j = 7
	goto k
f:
	base.MemoryFill(m, b, int32(0), f)
	goto g
i:
	t = *(*int32)(unsafe.Add(a, _consts[159]))
	u = m.T0[t].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = 25704416
	x = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*int32)(unsafe.Add(a, _consts[160])) = x - u
	y = 25704452
	z = *(*int32)(unsafe.Add(a, _consts[161]))
	*(*int32)(unsafe.Add(a, _consts[161])) = z - 1
	goto j
}
func Fn20429(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, f, g, h, i, j, k, l, n, b, o, p, q, r, s, t int32
	var u, v, w, x, c, y, z, A, B, C, D, E, F, G, H, e int32
	var I int32
	var J int64
	_, _, _, _ = s, u, C, E
	d = 0
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < d {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J + 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = Fn19972(m, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 100 {
		goto c
	}
	e = d
d:
	I = m.G0
	m.G0 = I + 32
	return e
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = Fn19978(m, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	e = l
	goto d
e:
	o = *(*int32)(unsafe.Add(a, _consts[158]))
	if o != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, _consts[162]))
	m.T0[w].(func(*base.Module, int32))(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto f
i:
	p = *(*int32)(unsafe.Add(a, _consts[159]))
	q = m.T0[p].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 25704416
	t = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*int32)(unsafe.Add(a, _consts[160])) = t - q
	u = 25704452
	v = *(*int32)(unsafe.Add(a, _consts[161]))
	*(*int32)(unsafe.Add(a, _consts[161])) = v - 1
	goto j
g:
	y = *(*int32)(unsafe.Add(a, _consts[158]))
	if y != 0 {
		goto k
	}
l:
	G = *(*int32)(unsafe.Add(a, _consts[162]))
	m.T0[G].(func(*base.Module, int32))(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto h
k:
	z = *(*int32)(unsafe.Add(a, _consts[159]))
	A = m.T0[z].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = 25704416
	D = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*int32)(unsafe.Add(a, _consts[160])) = D - A
	E = 25704452
	F = *(*int32)(unsafe.Add(a, _consts[161]))
	*(*int32)(unsafe.Add(a, _consts[161])) = F - 1
	goto l
}
func Fn20476(m *base.Module, l0 int32) {
	a := m.M
	var d, g, h, i, c, e, j, k, f, l, b, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E int32
	_, _ = y, A
	d = 0
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < d {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 < i {
		goto f
	}
g:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(n) <= uint32(l0) {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(o) <= uint32(l0) {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(l0) < uint32(q) {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = l0
b:
	E = m.G0
	m.G0 = E + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c = l0 + 8
	e = d
i:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn20477(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = e + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f < l {
		c = c + 4
		e = f
		goto i
	}
	goto g
a:
	return
c:
	u = *(*int32)(unsafe.Add(a, _consts[158]))
	if u != 0 {
		goto j
	}
k:
	C = *(*int32)(unsafe.Add(a, _consts[162]))
	m.T0[C].(func(*base.Module, int32))(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if s == 0 {
		goto c
	}
	Fn19923(m, b, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
h:
	p = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = l0
	goto b
j:
	v = *(*int32)(unsafe.Add(a, _consts[159]))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 25704416
	z = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*int32)(unsafe.Add(a, _consts[160])) = z - w
	A = 25704452
	B = *(*int32)(unsafe.Add(a, _consts[161]))
	*(*int32)(unsafe.Add(a, _consts[161])) = B - 1
	goto k
}
func Fn20504(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, c, u, h, l, i, v, b, w, n, j, x, d, e, f, o int32
	var p, y, q, r, s, z, g, t, A, B int32
	k = 0
	if l1 == k {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if c == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = l1 + u*48 - 40
	l = 1
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c == l {
		goto d
	}
	if i != 0 {
		goto c
	}
	g = k
a:
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = g
	t = 2
e:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(h)+13)))
	B = A | t
	*(*uint16)(unsafe.Add(a, uint32(h)+13)) = uint16(B)
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn19943(m, v, base.I64_extend_i32_u(c)+1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto f
	}
	if b == 0 {
		goto g
	}
	if c != 0 {
		goto h
	}
i:
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(b+c))) = uint8(n)
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	x = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[163]))))
	if n <= x {
		g = b
		goto a
	}
	if j == 91 {
		goto j
	}
	d = j
k:
	e = 1
	f = b
l:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e+b))))
	if d == o {
		goto m
	}
	q = e
	r = o
n:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(r)
	s = 1
	e = q + s
	f = f + s
	goto l
d:
	if i == 0 {
		t = l
		goto e
	}
	goto c
f:
	return
g:
	g = 0
	goto a
h:
	base.MemoryCopy(m, b, i, c)
	goto i
j:
	d = 93
	goto k
o:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(z)
	g = b
	goto a
m:
	p = e + 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b+p))))
	if d != y {
		goto o
	}
	q = p
	r = d
	goto n
}
func Fn20556(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, n, b, e, c, o, p, h, i, j, q, k, r, s, t, l int32
	var f, u, v, w, x, y, d int32
	_ = s
	g = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	if l1 == g {
		d = g
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e & -134254609
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(c)+228))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	h = o + p
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 14131
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	if e&524288 != 0 {
		goto b
	}
	j = 14130
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(q)+132))
	if k < h {
		goto d
	}
	s = Fn20528(m, b+4, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l | e&134254608
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(f)+228))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+228)) = u - v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = w | l&32784
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 0 < x {
		d = 1
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+40))
	d = base.B2i32(0 < y)
a:
	m.G0 = b + 32
	return d
b:
	j = i
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	Fn19984(m, c, 9244169, b)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		d = 1
		goto a
	}
e:
	return 0
}
func Fn20681(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, o, p, q, r, f, b, j, s, k, t, u, l, v, c, g int32
	var h, w, i, x, y, z, d, A int32
	var n int64
	_, _ = p, x
	e = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if o <= e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = e + 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	f = r + e*20
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(f))) = 12884901974
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	j = b + 2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if s <= b {
		goto d
	}
	l = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = b + l
	v = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	c = v + b*20
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(c))) = 4294967357
	g = b
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if w <= h {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = h + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	d = z + h*20
	n = 0
	*(*int64)(unsafe.Add(a, uint32(d)+1)) = n
	A = 72
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(d)+9)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	return g
b:
	p = Fn20127(m, l0, 86, 3, 1, 0)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		goto c
	}
a:
	return 0
d:
	k = 1
	t = Fn20127(m, l0, 61, k, j, k)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = t
	goto e
f:
	i = 0
	x = Fn20127(m, l0, 72, i, i, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return g
}
func Fn20682(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, w, h, c, n, o, x, d, e, f, y, z, A, i, j, p int32
	var q, k, r, s, B, t, u, v, g, C, D, l int32
	b = 0
	if l1 < b {
		l = l1
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w&32 == 0 {
		l = l1
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 == 0 {
		goto c
	}
	if 4 <= uint32(l1) {
		goto d
	}
	p = b
	q = b
e:
	k = q*12 + h + 10
	r = p
	s = l1 & 3
f:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	t = 1
	u = int32(uint32(B^-1)>>5)&t + r
	v = s - t
	if v != 0 {
		k = k + 12
		r = u
		s = v
		goto f
	}
	g = u
b:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h+l1*12)+10)))
	if C&32 == 0 {
		goto g
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+36)))
	l = D + (l1 - g)
a:
	return base.I32_extend16_s(l)
c:
	g = b
	goto b
d:
	c = h + 46
	n = b
	o = b
h:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(c-36))))
	d = -1
	e = 5
	f = 1
	y = int32(*(*uint16)(unsafe.Add(a, uint32(c-24))))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(c-12))))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	i = int32(uint32(x^d)>>(uint(e)%32))&f + n + int32(uint32(y^d)>>(uint(e)%32))&f + int32(uint32(z^d)>>(uint(e)%32))&f + int32(uint32(A^d)>>(uint(e)%32))&f
	j = o + 4
	if l1&32764 != j {
		c = c + 48
		n = i
		o = j
		goto h
	}
	if l1&3 == 0 {
		g = i
		goto b
	}
	p = i
	q = j
	goto e
g:
	return base.I32_extend16_s(g)
}
func Fn20703(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, i, b, j, k, l, n, g, o, p, q, r, s, t, c, u int32
	var v, w, e int32
	var h, d int64
	_, _ = k, p
	f = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 14067
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 14068
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	j = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(j)
	if l1 == f {
		e = f
		goto b
	}
	k = Fn20528(m, b+4, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	if n != 0 {
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if 2 <= uint32(g) {
		goto d
	}
e:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn19924(m, r, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn19943(m, t, 52)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	v = 65535
	*(*uint16)(unsafe.Add(a, uint32(c)+34)) = uint16(v)
	w = 122
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	e = c
b:
	m.G0 = b + 32
	return e
a:
	return 0
c:
	e = l1
	goto b
d:
	o = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+220)) = uint8(o)
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 14107
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 14108
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	p = Fn20528(m, b+4, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+220)) = uint8(g)
	goto e
f:
	e = 0
	goto b
}
func Fn20755(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, r, f, d, h, s, t, u, v, w, x, y, i, e, j, k int32
	var g, l, z, n, o, A, B, p, C, q, b int32
	_ = w
	c = 0
	r = m.G0
	f = r - 16
	m.G0 = f
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if h&1 == c {
		goto e
	}
f:
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if u != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = v
	w = Fn20528(m, l0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	b = 1
a:
	m.G0 = f + 16
	return b
b:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if y != 168 {
		b = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	e = d
g:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k <= 0 {
		goto d
	}
	g = j + 24
	l = k
h:
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if i != z {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if o == 0 {
		b = c
		goto a
	}
	if i <= o {
		b = c
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if B != 0 {
		goto j
	}
	p = 8797226
k:
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	Fn19984(m, A, 8478558, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	b = 2
	goto a
e:
	if h&2 == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s)+20)))
	if t&64 == 0 {
		goto b
	}
	goto f
c:
	return 0
l:
	b = c
	goto a
d:
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if q != 0 {
		e = q
		goto g
	}
	goto l
i:
	n = l - 1
	if n != 0 {
		g = g + 48
		l = n
		goto h
	}
	goto d
j:
	p = 8463940
	goto k
}
func Fn20767(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, c, i, j, f, d, e, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, g int32
	_, _ = o, v
	h = m.G0
	b = h - 32
	m.G0 = b
	if l1 == 0 {
		goto a
	}
	c = l1
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i&j != 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if f != 44 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn20767(m, l0, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		c = g
		goto d
	}
a:
	m.G0 = b + 32
	return
e:
	if f != 54 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if k != 168 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 14067
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 14068
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	n = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(n)
	if d != 0 {
		goto f
	}
g:
	Fn20799(m, l0, e, d, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
c:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if s != 168 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 14067
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 14068
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	u = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(u)
	v = Fn20528(m, b+4, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	if x == 0 {
		goto a
	}
	Fn20799(m, l0, d, e, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto a
f:
	o = Fn20528(m, b+4, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	if q == 0 {
		goto c
	}
	goto g
b:
	return
}
func Fn20938(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, d, g, c, b, h, e, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D int32
	_, _, _ = j, x, z
	f = m.G0
	d = f - 16
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	b = Fn20000(m, c, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
	Fn20064(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	return
a:
	return
e:
	e = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = Fn19988(m, i, b, -1, e, -1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(l) <= uint32(b) {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+348))
	if uint32(n) <= uint32(b) {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+352))
	if uint32(b) < uint32(p) {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = b
	goto b
c:
	t = *(*int32)(unsafe.Add(a, _consts[158]))
	if t != 0 {
		goto g
	}
h:
	B = *(*int32)(unsafe.Add(a, _consts[162]))
	m.T0[B].(func(*base.Module, int32))(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)+528))
	if r == 0 {
		goto c
	}
	Fn19923(m, c, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
f:
	o = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = b
	goto b
g:
	u = *(*int32)(unsafe.Add(a, _consts[159]))
	v = m.T0[u].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 25704416
	y = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*int32)(unsafe.Add(a, _consts[160])) = y - v
	z = 25704452
	A = *(*int32)(unsafe.Add(a, _consts[161]))
	*(*int32)(unsafe.Add(a, _consts[161])) = A - 1
	goto h
}
func Fn21051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, b, j, k, d, l, f, n, g, o, p, q, r, s, c, h int32
	var t, u, v, w, x, y, z, A, B, C, D, E, e int32
	_, _ = z, B
	i = m.G0
	b = i - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l3
	j = Fn19928(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto d
	}
	d = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296000000070
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 32
	Fn19933(m, b+8, l2, l3)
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
	c = q
e:
	if c == 0 {
		goto f
	}
	h = 0
	t = Fn19975(m, l0, c, h, h, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[158]))
	if v != 0 {
		goto g
	}
h:
	D = *(*int32)(unsafe.Add(a, _consts[162]))
	m.T0[D].(func(*base.Module, int32))(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = t
c:
	m.G0 = b + 112
	return e
a:
	return 0
d:
	e = 7
	goto c
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = s
	goto e
f:
	e = 7
	goto c
g:
	w = *(*int32)(unsafe.Add(a, _consts[159]))
	x = m.T0[w].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 25704416
	A = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*int32)(unsafe.Add(a, _consts[160])) = A - x
	B = 25704452
	C = *(*int32)(unsafe.Add(a, _consts[161]))
	*(*int32)(unsafe.Add(a, _consts[161])) = C - 1
	goto h
}
func Fn21061(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, l, f, g, h, c, i, j, d, n, o, p, q, r, s, t int32
	var u, v, w, x, e, k, y, z, A, B, C, D, E, F, G, H int32
	var I int32
	_, _, _, _ = r, t, C, E
	b = Fn21081(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	g = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = f - g
	if g < f {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 0 < h {
		goto c
	}
d:
	y = *(*int32)(unsafe.Add(a, _consts[158]))
	if y != 0 {
		goto e
	}
f:
	G = *(*int32)(unsafe.Add(a, _consts[162]))
	m.T0[G].(func(*base.Module, int32))(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	return I
a:
	return 0
c:
	c = b + 40
	i = h
	j = 0
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d != 0 {
		goto h
	}
	e = i
i:
	k = j + 1
	if k < e {
		c = c + 12
		i = e
		j = k
		goto g
	}
	goto d
h:
	n = *(*int32)(unsafe.Add(a, _consts[158]))
	if n != 0 {
		goto j
	}
k:
	v = *(*int32)(unsafe.Add(a, _consts[162]))
	m.T0[v].(func(*base.Module, int32))(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+28))
	e = x
	goto i
j:
	o = *(*int32)(unsafe.Add(a, _consts[159]))
	p = m.T0[o].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 25704416
	s = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*int32)(unsafe.Add(a, _consts[160])) = s - p
	t = 25704452
	u = *(*int32)(unsafe.Add(a, _consts[161]))
	*(*int32)(unsafe.Add(a, _consts[161])) = u - 1
	goto k
e:
	z = *(*int32)(unsafe.Add(a, _consts[159]))
	A = m.T0[z].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = 25704416
	D = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*int32)(unsafe.Add(a, _consts[160])) = D - A
	E = 25704452
	F = *(*int32)(unsafe.Add(a, _consts[161]))
	*(*int32)(unsafe.Add(a, _consts[161])) = F - 1
	goto f
}
func Fn21097(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var h, l, c, i, n, b, o, p, d, q, r, s, t, u, f, v int32
	var j, w, g, x, y, z, A, B, e int32
	var C, k int64
	h = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	i = Fn21065(m, l0, 3, c+12, h)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if i != 0 {
		e = i
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = Fn20092(m, b, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+100))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if q&144 != 0 {
		goto e
	}
	s = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(s)
	*(*int64)(unsafe.Add(a, uint32(d))) = l1
c:
	t = Fn19972(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 100 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
g:
	e = 0
b:
	m.G0 = c + 16
	return e
a:
	return 0
e:
	Fn19987(m, d, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
f:
	if b == 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	C = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if 0 < C {
		goto h
	}
i:
	j = Fn19982(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+151)) = uint8(x)
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	y = 65282
	*(*uint16)(unsafe.Add(a, uint32(b)+148)) = uint16(y)
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	if j == g {
		goto j
	}
d:
	A = Fn19983(m, f, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = A
	goto b
h:
	Fn19981(m, f, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto i
j:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if z == 0 {
		e = 0
		goto b
	}
	goto d
	goto d
}
func Fn21147(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, p, q, r, g, s, b, F, G, t, H, I, J, h, u, v int32
	var w, K, L, N, i, x, O, y, P, Q, R, S, j, T, U, V int32
	var W, k, z, X, A, Y, l, Z, n, B, aa, C, ab, ac int32
	var ad, o, c, D, d, e, f int64
	E = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	p = E
	o = ad
e:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
	if p <= q {
		f = o
		goto a
	}
	c = o
	r = 1
	g = l1 + 40
	s = 0
f:
	b = *(*int32)(unsafe.Add(a, uint32(g)))
	D = *(*int64)(unsafe.Add(a, uint32(b)+24))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if F == 0 {
		goto g
	}
	if D <= c {
		goto c
	}
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t = m.T0[G].(func(*base.Module, int32, int32, int32, int64) int32)(m, l0, b, 1, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto i
	}
	if t == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	return t
a:
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = f
	return 0
d:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if R == 0 {
		f = e
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 == S {
		f = e
		goto a
	}
	j = 0
	T = m.G0
	m.G0 = T - 32
	U = m.G0
	if U < j {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch V - 4 {
	case 0, 5:
		goto k
	default:
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if W <= 0 {
		goto b
	}
	k = l1 + 40
	z = j
l:
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn21164(m, X)
	a = m.M
	A = z + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if A < Y {
		k = k + 4
		z = A
		goto l
	}
b:
	ac = m.G0
	m.G0 = ac + 32
	f = e
	goto a
m:
	w = 0
	K = m.G0
	m.G0 = K - 32
	L = m.G0
	if L < w {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = 1
	N = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if 0 < N {
		goto o
	}
p:
	Q = m.G0
	m.G0 = Q + 32
	e = c
	goto d
q:
	if h == 0 {
		p = v
		o = d
		goto e
	}
	e = d
	goto d
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if I != 0 {
		goto m
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+24))
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if J != 0 {
		goto r
	}
s:
	if c == d {
		goto t
	}
	h = 0
u:
	u = s + 1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if u < v {
		c = d
		r = h
		g = g + 4
		s = u
		goto f
	}
	goto q
g:
	if D < c {
		goto h
	}
	goto c
i:
	return 0
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto s
t:
	h = r
	goto u
n:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	i = l1 + 40
	x = w
v:
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn21163(m, O)
	a = m.M
	y = x + 1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if y < P {
		i = i + 4
		x = y
		goto v
	}
	goto p
j:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Z = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if Z <= 0 {
		goto b
	}
	n = l + 12
	B = j
w:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = 0
	C = B + 1
	ab = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if C < ab {
		n = n + 4
		B = C
		goto w
	}
	goto b
	goto b
}
func Fn21156(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, c, H, s, t, u, v, I, J, b, d, K, w, e, L int32
	var f, N, i, j, g, O, P, k, l, n, x, y, z, o, A, h int32
	var B, Q, R, C, p, D, E int32
	var F, G int64
	q = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	r = 2
	c = q + l1<<(uint(r)%32)
	H = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	s = base.I32_div_s(H, r)
	if s <= l1 {
		goto c
	}
	v = q + l1<<3
	I = int32(*(*uint16)(unsafe.Add(a, uint32(v)+4)))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	b = I
	d = J
d:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(K)
	w = l0 + 80
	e = w + d*104
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if L != 0 {
		goto e
	}
	E = b
f:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(E)
	return 0
c:
	t = 1
	u = (l1 - s) << (uint(t) % 32)
	b = u | t
	d = u
	goto d
e:
	f = w + b*104
	N = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if N == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+76))
	j = *(*int32)(unsafe.Add(a, uint32(f)+76))
	if i < j {
		goto h
	}
	g = j
i:
	if 0 < g {
		goto j
	}
k:
	B = i - j
	if B != 0 {
		p = B
		goto a
	}
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(Q)
	F = *(*int64)(unsafe.Add(a, uint32(e)+88))
	G = *(*int64)(unsafe.Add(a, uint32(f)+88))
	if F == G {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if R == base.B2i32(G < F) {
		goto m
	}
	C = 1
n:
	p = C
a:
	if p < 0 {
		goto o
	}
	D = b
p:
	E = D
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(d)
	return 0
h:
	g = i
	goto i
j:
	O = *(*int32)(unsafe.Add(a, uint32(e)+72))
	P = *(*int32)(unsafe.Add(a, uint32(f)+72))
	k = 0
	if g == k {
		h = k
		goto b
	}
	l = O
	n = P
	x = g
q:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if y == z {
		goto r
	}
	h = y - z
b:
	if h != 0 {
		p = h
		goto a
	}
	goto k
r:
	o = 1
	A = x - o
	if A != 0 {
		l = l + o
		n = n + o
		x = A
		goto q
	}
	h = k
	goto b
l:
	return b
m:
	C = -1
	goto n
o:
	D = d
	goto p
}
func Fn21186(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, q, g, b int64
	var c, h, r, d, i, j, e, s, k, t, u, v, f, w, x, y int32
	var l, n, o, z, A int32
	p = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	c = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = int64(*(*int32)(unsafe.Add(a, uint32(h)+8)))
	g = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	if g+base.I64_extend_i32_s(c) <= q {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	d = l0 + 32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = c + 8
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(j) <= uint32(e) {
		goto d
	}
	if e != 0 {
		goto e
	}
	k = 64
f:
	b = base.I64_extend_i32_s(k)
g:
	if uint64(b) < uint64(base.I64_extend_i32_u(j)) {
		b = b << 1
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = Fn19928(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto b
	}
	f = Fn19932(m, t, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = f
	*(*uint32)(unsafe.Add(a, uint32(l0)+40)) = uint32(b)
	x = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	l = x
	n = f
	o = y
h:
	*(*int64)(unsafe.Add(a, uint32(n+o+l))) = 0
	Fn21202(m, i, l1, d, 14182)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
i:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
	return
c:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r + base.I32_wrap_i64(g)
	return
b:
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = 7
	goto i
d:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	l = c
	n = s
	o = 0
	goto h
e:
	k = e
	goto f
a:
	return
}
func Fn21238(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var f, at, au, av, aw, L, q, N, b, g, ax, ay, az, aA, O, r int32
	var P, aB, aC, s, Q, aD, R, aE, aF, aG, aH, t, S, aI, aJ, T int32
	var aK, aL, aM, aN, aO, h, u, aP, v, U, aQ, V, aR, aS, aT, aU int32
	var w, W, c, i, aV, aW, aX, aY, X, x, Y, aZ, a0, y, Z, a1 int32
	var aa, a2, a3, a4, a5, z, ab, a6, a7, ac, a8, a9, ba, bb, bc, j int32
	var A, bd, ad, be, d, k, bf, bg, bh, bi, ae, B, af, bj, bk, C int32
	var ag, bl, ah, bm, bn, bo, bp, D, ai, bq, br, aj, bs, bt, bu, bv int32
	var bw, l, E, bx, e, n, by, bz, bA, bB, ak, F, al, bC, bD, G int32
	var am, bE, an, bF, bG, bH, bI, H, ao, bJ, bK, ap, bL, bM, bN, bO int32
	var bP, o, I, bQ, p, aq, bR, bS, bT, bU, J, ar, bV, as, bW, bX int32
	var bY, bZ, K, b0 int32
	f = 0
	at = m.G0
	m.G0 = at - 32
	au = m.G0
	if au < f {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = l1
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch av {
	case 0, 4, 9:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	default:
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	k = 0
	bf = m.G0
	m.G0 = bf - 32
	bg = m.G0
	if bg < k {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = l1
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	switch bh {
	case 0, 4, 9:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	default:
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bu = Fn21238(m, bt, l1)
	a = m.M
	if bu == 0 {
		goto f
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bw = Fn21238(m, bv, l1)
	a = m.M
	if bw != 0 {
		goto f
	}
	l = 1
a:
	E = l
l:
	bx = m.G0
	m.G0 = bx + 32
	if E == 0 {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	n = 0
	by = m.G0
	m.G0 = by - 32
	bz = m.G0
	if bz < n {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = l1
	bA = *(*int32)(unsafe.Add(a, uint32(e)))
	switch bA {
	case 0, 4, 9:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	default:
	}
	bM = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bN = Fn21238(m, bM, l1)
	a = m.M
	if bN == 0 {
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(e)+44))
	bP = Fn21238(m, bO, l1)
	a = m.M
	if bP != 0 {
		goto h
	}
	o = 1
b:
	I = o
m:
	bQ = m.G0
	m.G0 = bQ + 32
	if I != 0 {
		goto g
	}
	p = 1
c:
	K = p
n:
	b0 = m.G0
	m.G0 = b0 + 32
	return K
q:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aq = 0
	bR = m.G0
	m.G0 = bR - 32
	bS = m.G0
	if bS < aq {
		goto C
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch bT - 4 {
	case 0, 5:
		goto D
	default:
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if 0 < bU {
		goto E
	}
i:
	bZ = m.G0
	m.G0 = bZ + 32
	K = 0
	goto n
F:
	w = l0 + 40
	W = f
G:
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	i = 0
	aV = m.G0
	m.G0 = aV - 32
	aW = m.G0
	if aW < i {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l1
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	switch aX {
	case 0, 4, 9:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	default:
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ba = Fn21238(m, a9, l1)
	a = m.M
	if ba == 0 {
		goto j
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bc = Fn21238(m, bb, l1)
	a = m.M
	if bc != 0 {
		goto j
	}
	j = 1
d:
	A = j
o:
	bd = m.G0
	m.G0 = bd + 32
	if A == 0 {
		goto g
	}
	ad = W + 1
	be = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if ad < be {
		w = w + 4
		W = ad
		goto G
	}
	p = V
	goto c
r:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	K = base.B2i32(0 < aU)
	goto n
t:
	V = 1
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aR <= 0 {
		p = V
		goto c
	}
	goto F
s:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aw <= 0 {
		p = f
		goto c
	}
	L = f
	q = l0 + 40
	N = f
L:
	b = *(*int32)(unsafe.Add(a, uint32(q)))
	g = 0
	ax = m.G0
	m.G0 = ax - 32
	ay = m.G0
	if ay < g {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l1
	az = *(*int32)(unsafe.Add(a, uint32(b)))
	switch az {
	case 0, 4, 9:
		goto N
	case 1:
		goto O
	case 2:
		goto P
	default:
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aM = Fn21238(m, aL, l1)
	a = m.M
	if aM == 0 {
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aO = Fn21238(m, aN, l1)
	a = m.M
	if aO != 0 {
		goto k
	}
	h = 1
e:
	u = h
p:
	aP = m.G0
	m.G0 = aP + 32
	if u != 0 {
		goto Q
	}
	v = L
R:
	U = N + 1
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if U < aQ {
		L = v
		q = q + 4
		N = U
		goto L
	}
	p = v
	goto c
M:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn21239(m, b)
	a = m.M
	u = 0
	goto p
S:
	t = b + 40
	S = g
T:
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	aJ = Fn21238(m, aI, l1)
	a = m.M
	if aJ == 0 {
		goto k
	}
	T = S + 1
	aK = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if T < aK {
		t = t + 4
		S = T
		goto T
	}
	h = R
	goto e
N:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	u = base.B2i32(0 < aH)
	goto p
P:
	R = 1
	aE = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aE <= 0 {
		h = R
		goto e
	}
	goto S
O:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aA <= 0 {
		h = g
		goto e
	}
	O = g
	r = b + 40
	P = g
U:
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	aC = Fn21238(m, aB, l1)
	a = m.M
	if aC != 0 {
		goto V
	}
	s = O
W:
	Q = P + 1
	aD = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if Q < aD {
		O = s
		r = r + 4
		P = Q
		goto U
	}
	h = s
	goto e
V:
	s = 1
	goto W
Q:
	v = 1
	goto R
H:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn21239(m, c)
	a = m.M
	A = 0
	goto o
X:
	z = c + 40
	ab = i
Y:
	a6 = *(*int32)(unsafe.Add(a, uint32(z)))
	a7 = Fn21238(m, a6, l1)
	a = m.M
	if a7 == 0 {
		goto j
	}
	ac = ab + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if ac < a8 {
		z = z + 4
		ab = ac
		goto Y
	}
	j = aa
	goto d
I:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	A = base.B2i32(0 < a5)
	goto o
K:
	aa = 1
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if a2 <= 0 {
		j = aa
		goto d
	}
	goto X
J:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aY <= 0 {
		j = i
		goto d
	}
	X = i
	x = c + 40
	Y = i
Z:
	aZ = *(*int32)(unsafe.Add(a, uint32(x)))
	a0 = Fn21238(m, aZ, l1)
	a = m.M
	if a0 != 0 {
		goto aa
	}
	y = X
ab:
	Z = Y + 1
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if Z < a1 {
		X = y
		x = x + 4
		Y = Z
		goto Z
	}
	j = y
	goto d
aa:
	y = 1
	goto ab
u:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn21239(m, d)
	a = m.M
	E = 0
	goto l
ac:
	D = d + 40
	ai = k
ad:
	bq = *(*int32)(unsafe.Add(a, uint32(D)))
	br = Fn21238(m, bq, l1)
	a = m.M
	if br == 0 {
		goto f
	}
	aj = ai + 1
	bs = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if aj < bs {
		D = D + 4
		ai = aj
		goto ad
	}
	l = ah
	goto a
v:
	bn = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	E = base.B2i32(0 < bp)
	goto l
x:
	ah = 1
	bm = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if bm <= 0 {
		l = ah
		goto a
	}
	goto ac
w:
	bi = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if bi <= 0 {
		l = k
		goto a
	}
	ae = k
	B = d + 40
	af = k
ae:
	bj = *(*int32)(unsafe.Add(a, uint32(B)))
	bk = Fn21238(m, bj, l1)
	a = m.M
	if bk != 0 {
		goto af
	}
	C = ae
ag:
	ag = af + 1
	bl = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if ag < bl {
		ae = C
		B = B + 4
		af = ag
		goto ae
	}
	l = C
	goto a
af:
	C = 1
	goto ag
y:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn21239(m, e)
	a = m.M
	I = 0
	goto m
ah:
	H = e + 40
	ao = n
ai:
	bJ = *(*int32)(unsafe.Add(a, uint32(H)))
	bK = Fn21238(m, bJ, l1)
	a = m.M
	if bK == 0 {
		goto h
	}
	ap = ao + 1
	bL = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if ap < bL {
		H = H + 4
		ao = ap
		goto ai
	}
	o = an
	goto b
z:
	bG = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	I = base.B2i32(0 < bI)
	goto m
B:
	an = 1
	bF = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if bF <= 0 {
		o = an
		goto b
	}
	goto ah
A:
	bB = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if bB <= 0 {
		o = n
		goto b
	}
	ak = n
	F = e + 40
	al = n
aj:
	bC = *(*int32)(unsafe.Add(a, uint32(F)))
	bD = Fn21238(m, bC, l1)
	a = m.M
	if bD != 0 {
		goto ak
	}
	G = ak
al:
	am = al + 1
	bE = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if am < bE {
		ak = G
		F = F + 4
		al = am
		goto aj
	}
	o = G
	goto b
ak:
	G = 1
	goto al
C:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	*(*int32)(unsafe.Add(a, uint32(bY)+8)) = 0
	goto i
E:
	J = l0 + 40
	ar = aq
am:
	bV = *(*int32)(unsafe.Add(a, uint32(J)))
	Fn21239(m, bV)
	a = m.M
	as = ar + 1
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if as < bW {
		J = J + 4
		ar = as
		goto am
	}
	goto i
	goto i
}
func Fn21247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, f, b, p, g, q, h, r, i, s, t, u, d, v, w, x int32
	var y, z, A, B, C, D, E, j, k, F, l, G, e, H, c int32
	var n int64
	o = m.G0
	f = 16
	b = o - f
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+20)) = n
	*(*int64)(unsafe.Add(a, uint32(l3)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l3))) = l0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	g = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l1, l3+f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if g != 0 {
		c = g
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+20)) = -1
	h = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	r = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if h < r {
		goto d
	}
e:
	c = 0
b:
	m.G0 = b + 16
	return c
a:
	return 0
d:
	i = h
f:
	s = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+36))
	d = m.T0[u].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, s, i, b+12, b+8, b+4)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if d != 0 {
		c = d
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w != x {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	B = *(*int32)(unsafe.Add(a, uint32(l3)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+28))
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, z, A)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	j = y + D - 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if F < 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if l < k {
		c = d
		goto b
	}
	if j <= l {
		goto c
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = j
c:
	G = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	e = G + 1
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = e
	H = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if e < H {
		i = e
		goto f
	}
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = k
	goto h
}
func Fn21264(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var h, z, i, j, a, c, A, k, l, n, o, b, f, p, q, r int32
	var s, t, u, g, v, B, w, x, y, d int32
	h = 0
	z = int32(*(*uint8)(unsafe.Add(e, uint32(l0))))
	i = z - 97
	if int32(1)<<(uint(i)%32)&1065233 != 0 {
		goto f
	}
	j = h
g:
	if j != 0 {
		o = h
		goto b
	}
	a = 1
	if l1 == a {
		b = a
		f = a
		goto c
	}
	c = a
h:
	A = int32(*(*uint8)(unsafe.Add(e, uint32(l0+c))))
	k = A - 97
	if int32(1)<<(uint(k)%32)&17842449 != 0 {
		goto i
	}
	l = 0
j:
	if l != 0 {
		o = c
		goto b
	}
	n = c + 1
	if l1 != n {
		c = n
		goto h
	}
	b = l1
	f = a
c:
	p = b + 1
	if uint32(l1) <= uint32(p) {
		goto d
	}
	q = int32(*(*uint8)(unsafe.Add(e, uint32(l0+p))))
	r = q - 97
	if int32(1)<<(uint(r)%32)&1065233 != 0 {
		goto k
	}
	s = 0
l:
	if s == 0 {
		goto m
	}
e:
	t = b + 2
	if t == l1 {
		goto d
	}
	u = 1
	g = l0 + t
	v = l1 - b - 2
n:
	B = int32(*(*uint8)(unsafe.Add(e, uint32(g))))
	w = B - 97
	if 20 < uint32(w) {
		d = u
		goto a
	}
	if int32(1)<<(uint(w)%32)&1065233 == 0 {
		d = u
		goto a
	}
	x = 1
	y = v - x
	if y != 0 {
		g = g + x
		v = y
		goto n
	}
d:
	d = 0
a:
	return d
b:
	b = o
	f = 0
	goto c
f:
	j = base.B2i32(uint32(i) <= 20)
	goto g
i:
	l = base.B2i32(uint32(k) <= 24)
	goto j
k:
	s = base.B2i32(uint32(r) <= 20)
	goto l
m:
	if base.B2i32(f == 0)|base.B2i32(q != 121) != 0 {
		d = 1
		goto a
	}
	goto e
	goto e
}
func Fn21279(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, o, p, c, q, e, r, f, s, t, u, v int32
	var w, d, g, h, i, x, y int32
	j = m.G0
	b = j - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if k != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if 99 < l {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	o = Fn19928(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto d
	}
	c = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967296000000070
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 48
	Fn19933(m, b+24, l1, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if e == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+40))
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(e+r))) = uint8(f)
	s = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if s == f {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	if t&4 != 0 {
		goto b
	}
	u = Fn19946(m, b+24)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = u
e:
	if d == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto f
	}
	h = 9357320
g:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	i = Fn19948(m, 8389940, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = i
	if i != 0 {
		goto h
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 7
h:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = y + 1
c:
	m.G0 = b + 128
	return
a:
	return
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = w
	goto e
f:
	h = 9356698
	goto g
}
func Fn21322(m *base.Module, l0 int32, l1 int64, l2 int64) int32 {
	a := m.M
	var g, h, n, o, c, p, q, r, i, s, t, d, u, v, w, x int32
	var y, z, b, e, A, j, B, f, C, D, E, F, G, k int32
	var H, l int64
	_ = y
	g = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	n = Fn20092(m, h, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(h)+100))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if p&144 != 0 {
		goto e
	}
	r = 4
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(r)
	*(*int64)(unsafe.Add(a, uint32(c))) = l1
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	s = Fn20092(m, i, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(i)+100))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+57)))
	if u&144 != 0 {
		goto f
	}
	w = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+56)) = uint16(w)
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = l2
c:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	y = Fn19972(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if b == 0 {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	H = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if 0 < H {
		goto h
	}
i:
	j = Fn19982(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+151)) = uint8(C)
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	D = 65282
	*(*uint16)(unsafe.Add(a, uint32(b)+148)) = uint16(D)
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	if j == f {
		goto j
	}
d:
	F = Fn19983(m, e, j)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = F
k:
	return k
a:
	return 0
e:
	Fn19987(m, c, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
f:
	Fn19987(m, d+40, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
g:
	return 0
h:
	Fn19981(m, e, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto i
j:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if E == 0 {
		k = g
		goto k
	}
	goto d
	goto d
}
func Fn21323(m *base.Module, l0 int32, l1 int64, l2 int64) int32 {
	a := m.M
	var g, h, n, o, c, p, q, r, i, s, t, d, u, v, w, x int32
	var y, z, b, e, A, j, B, f, C, D, E, F, G, k int32
	var H, l int64
	_ = y
	g = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	n = Fn20092(m, h, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(h)+100))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if p&144 != 0 {
		goto e
	}
	r = 4
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(r)
	*(*int64)(unsafe.Add(a, uint32(c))) = l1
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	s = Fn20092(m, i, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(i)+100))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+57)))
	if u&144 != 0 {
		goto f
	}
	w = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+56)) = uint16(w)
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = l2
c:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	y = Fn19972(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if b == 0 {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	H = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if 0 < H {
		goto h
	}
i:
	j = Fn19982(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+151)) = uint8(C)
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	D = 65282
	*(*uint16)(unsafe.Add(a, uint32(b)+148)) = uint16(D)
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	if j == f {
		goto j
	}
d:
	F = Fn19983(m, e, j)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = F
k:
	return k
a:
	return 0
e:
	Fn19987(m, c, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
f:
	Fn19987(m, d+40, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
g:
	return 0
h:
	Fn19981(m, e, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto i
j:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if E == 0 {
		k = g
		goto k
	}
	goto d
	goto d
}
func Fn21401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, g, h, q, d, i, e, j, r, k, s, t, u, v, w, f int32
	var l, n, o, p, b, x int32
	c = l2
	g = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(g)
	h = 1
	if l1 == g {
		b = h
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q != 764702 {
		b = h
		goto a
	}
	if 18 < uint32(c) {
		goto e
	}
	d = int32(1) << (uint(c) % 32)
	if d&57860 != 0 {
		goto c
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+84)))
	if i == 0 {
		goto c
	}
	e = l1 + 86
	j = i
f:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if r == 16406 {
		goto b
	}
	k = j - 1
	if k != 0 {
		e = e + 2
		j = k
		goto f
	}
c:
	if d&523789 == 0 {
		goto b
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+84)))
	if s == 0 {
		goto b
	}
	b = 8
a:
	if l3 != 0 {
		goto g
	}
h:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	return base.B2i32(x != 0)
e:
	b = 10
	goto a
b:
	if d&400891 != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+188))
	if t == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	v = Fn22161(m, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto i
	}
	if v != 0 {
		b = 8
		goto a
	}
d:
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+84)))
	if 14 < uint32(f) {
		goto j
	}
	l = 1
	*(*uint16)(unsafe.Add(a, uint32(l1+f<<(uint(l)%32))+86)) = uint16(c)
	n = f + l
	*(*uint16)(unsafe.Add(a, uint32(l1)+84)) = uint16(n)
	o = 0
	if c != 2 {
		goto k
	}
	p = o
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(n)
	b = o
	goto a
i:
	return 0
j:
	b = 8
	goto a
k:
	p = l1
	goto l
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
	goto h
}
func Fn21417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var j, k, c, f, l, b, n, g, o, p, q, d, r, h, i, s int32
	var t, u, v, w, e int32
	var x, y, z, A, B, C, D, E int64
	j = l4
	k = m.G0
	c = k - 16
	m.G0 = c
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	l = *(*int32)(unsafe.Add(a, _consts[166]))
	b = m.T0[l].(func(*base.Module, int32, int32) int32)(m, 1, 240)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	base.MemoryFill(m, b, int32(0), int32(240))
	Fn21755(m, b, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+236)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = -1
	x = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l6)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l6)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l6)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l6)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l6)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l6)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	d = Fn21369(m, c+12, 25520344, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d != 0 {
		goto d
	}
	i = h
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	if d == 0 {
		e = f
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[167]))
	m.T0[s].(func(*base.Module, int32))(m, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	Fn21754(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[167]))
	m.T0[v].(func(*base.Module, int32))(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = d
b:
	m.G0 = c + 16
	return e
a:
	return 0
c:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	o = *(*int32)(unsafe.Add(a, _consts[167]))
	m.T0[o].(func(*base.Module, int32))(m, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 27
	goto b
d:
	i = 0
	goto e
}
func Fn21422(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, n, e, c, o, p, d, q, r, f, s, t int32
	var u, v, w, g, x, h, y, z, A, B, C int32
	i = m.G0
	b = i - 16
	m.G0 = b
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if j&1 != 0 {
		goto d
	}
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(l)
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if e != 0 {
		goto e
	}
f:
	if l1 == 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if x&8 == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if h != 0 {
		goto g
	}
	if l0 == 0 {
		goto a
	}
h:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if A <= 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	Fn21519(m, l1, l0, 8952384, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
a:
	m.G0 = b + 16
	return 0
d:
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(k)
	goto a
e:
	c = e
i:
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(o)
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if p&2 != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if d == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+20))
	f = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, d, l1, b+15)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = f
	if f == 0 {
		goto j
	}
k:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	v = u | 2
	*(*uint8)(unsafe.Add(a, uint32(c)+104)) = uint8(v)
b:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g != 0 {
		c = g
		goto i
	}
	goto f
c:
	return 0
l:
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(w)
	goto b
j:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if t&1 == 0 {
		goto l
	}
	goto k
g:
	if l0 == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if 0 < y {
		goto h
	}
	goto a
	goto a
}
func Fn21782(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, c, j, k, l, n, f, o, e, p, q, r, s, g, h int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, d int32
	_ = D
	i = m.G0
	b = i - 16
	m.G0 = b
	c = Fn21540(m, l0, 8394652)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+1912))
	f = Fn21543(m, n, 0, b+12, b+8, 4)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if f != 0 {
		d = f
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = Fn28008(m, e, 0, p)
	a = m.M
	if q != 0 {
		goto f
	}
	g = 0
	h = Fn12042(m, e, 67108864, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = *(*int32)(unsafe.Add(a, _consts[167]))
	m.T0[w].(func(*base.Module, int32))(m, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
	if h != -1 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	if z&65536 != 0 {
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if A != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+1912))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	Fn21514(m, l0, 8568282, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn21781(m, l0, b, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = 37
b:
	m.G0 = b + 16
	return d
a:
	return 0
d:
	d = 2
	goto b
e:
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(l)
	d = 0
	goto b
f:
	r = *(*int32)(unsafe.Add(a, _consts[167]))
	m.T0[r].(func(*base.Module, int32))(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = 3
	goto b
c:
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(F)
	d = g
	goto b
}
func Fn21870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, k, b, c, l, t, n, u, v, o, w, x, y, h, z, p int32
	var i, q, A, d, e, B, C, r, f, j, D, E, F, g int32
	s = m.G0
	k = 16
	b = s - k
	m.G0 = b
	c = l0 + k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if l2 != t {
		goto g
	}
h:
	o = Fn21875(m, l0, l1, l2, l3, l4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if o != 0 {
		e = o
		goto b
	}
	x = Fn21874(m, l0, l1, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = x
e:
	if d != 0 {
		e = d
		goto b
	}
	g = 0
c:
	m.G0 = b + 16
	return g
b:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	C = B | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(C)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r == 0 {
		g = e
		goto c
	}
	f = r
i:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn21972(m, f+4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[167]))
	m.T0[E].(func(*base.Module, int32))(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		f = j
		goto i
	}
	g = e
	goto c
d:
	h = Fn21876(m, l0, l1, l2, l3, l4, b+12)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if h != 0 {
		goto j
	}
	p = 0
k:
	if p != 0 {
		g = h
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(i) < uint32(l4) {
		goto l
	}
f:
	d = 0
	goto e
g:
	n = Fn21874(m, l0, l1, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if n != 0 {
		e = n
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if v == 0 {
		goto d
	}
	goto h
a:
	return 0
j:
	p = base.B2i32(h != 81)
	goto k
l:
	q = Fn21875(m, l0, l1, l2, l3+i, l4-i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if q != 0 {
		d = q
		goto e
	}
	goto f
	goto f
}
func Fn21942(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, j, b, k, f, g, l, c, n, h, o, p, q, r, s, t int32
	var u, i, v, w, x, y, z, A, d int32
	e = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if k&1 != 0 {
		d = e
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == 0 {
		d = e
		goto d
	}
	g = Fn21393(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	if 14 < uint32(c) {
		goto e
	}
	if int32(1)<<(uint(c)%32)&17480 == 0 {
		goto e
	}
	if l1 == 0 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if n&8 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if h != 0 {
		goto g
	}
h:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if q <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	Fn21519(m, l1, l0, 9242448, b+16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	s = Fn21865(m, l1, l2, g, 2, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = s
d:
	m.G0 = b + 32
	return d
a:
	return 0
e:
	if l1 == 0 {
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if u&8 == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if i != 0 {
		goto i
	}
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if x <= 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	Fn21519(m, l1, l0, 9243592, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	z = Fn21865(m, l1, l2, g, 1, 2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = z
	goto d
g:
	o = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if o <= 0 {
		goto b
	}
	goto h
i:
	v = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if v <= 0 {
		goto c
	}
	goto f
	goto f
}
func Fn21990(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, s, t, c, u, f, g, h, i, j, d, b, k, l, n int32
	var v, w, o, x, p, y, z, A, e, B int32
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < 0 {
		goto c
	}
	if l1 == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if s != l1 {
		goto e
	}
f:
	e = 0
b:
	B = m.G0
	m.G0 = B + 32
	return e
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e = 43
	goto b
e:
	t = *(*int32)(unsafe.Add(a, _consts[166]))
	c = m.T0[t].(func(*base.Module, int32, int32) int32)(m, l1, 4)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	goto f
a:
	return 0
g:
	e = 27
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(l1) < uint32(g) {
		goto j
	}
	h = g
k:
	i = h << 2
	if i != 0 {
		goto l
	}
m:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(l1) < uint32(j) {
		goto n
	}
o:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, _consts[167]))
	m.T0[z].(func(*base.Module, int32))(m, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto i
j:
	h = l1
	goto k
l:
	base.MemoryCopy(m, c, f, i)
	goto m
n:
	d = l1
	b = l1 << 2
p:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(k+b)))
	if l != 0 {
		goto q
	}
r:
	p = d + 1
	if j != p {
		d = p
		b = b + 4
		goto p
	}
	goto o
q:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n != 0 {
		goto s
	}
	o = k
t:
	*(*int32)(unsafe.Add(a, uint32(o+b))) = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x - 1
	goto r
s:
	m.T0[n].(func(*base.Module, int32, int32))(m, d, l)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = w
	goto t
}
func Fn22191(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var g, h, n, i, o, d, e int64
	var p, j, q, k, r, b, s, t, u, c, v, w, f, l int32
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l1))) = g
	p = 8
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if uint32((q-103)&255) < 201 {
		l = p
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[168]))))
	if k == 0 {
		l = p
		goto b
	}
	if 16 <= l2 {
		goto c
	}
	u = k
	c = j + 1
	o = g
d:
	d = base.I64_extend_i32_u(u)&15 | o<<4
	if l2 < d {
		goto e
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32((v-103)&255) < 201 {
		f = c
		e = d
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[168]))))
	if w != 0 {
		u = w
		c = c + 1
		o = d
		goto d
	}
	f = c
	e = d
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(l1))) = e
	l = 0
b:
	return l
c:
	r = k
	b = j + 1
	h = g
f:
	n = base.I64_extend_i32_u(r) & 15
	if int64(uint64(l2-n)>>4) < h {
		goto g
	}
	i = h<<4 | n
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32((s-103)&255) < 201 {
		f = b
		e = i
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[168]))))
	if t != 0 {
		r = t
		b = b + 1
		h = i
		goto f
	}
	f = b
	e = i
	goto a
g:
	return 7
e:
	return 7
}
func Fn22259(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, q, g, c, h, d, r, s, t, e, u, i, j int32
	var v, k, w, x, y, l, n, z, A, B int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+832)) = 33
	f = 8
	Fn22254(m, l0, b+f, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	g = q << 24
	if 0 <= g {
		goto b
	}
	Fn22232(m, l0, 8846155)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	Fn22238(m, l0, 9238841)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn22238(m, l0, 9237691)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = 8
	d = int32(uint32((c^base.I32_rotr(c, int32(16)))&-16711936)>>(uint(h)%32)) ^ base.I32_rotr(c, h)
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = d
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	e = 0
	u = Fn13342(m, e, e, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = u
	i = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	j = 768
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if v&32 != 0 {
		goto e
	}
	k = base.B2i32(i&2048 == 0)
f:
	if k == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	x = Fn13342(m, w, b+12, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = x
g:
	y = int32(*(*int8)(unsafe.Add(a, uint32(b)+8)))
	if y < 0 {
		goto d
	}
	l = d & -538968097
	if (d&-1061101376^1077952576|(l-1094795585)|(1515870810-l))&-522133280 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+832)) = 65
	n = 16
	m.G0 = b + n
	return t<<(uint(n)%32) | r | s<<8 | g
e:
	k = base.B2i32(i&j != j)
	goto f
}
func Fn22270(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var K, g, h, q, r, i, c, L, N, O, s, t, j, u, k, v int32
	var P, w, x, d, b, y, Q, l, z, A, n, B, C, e, o, D int32
	var f, R, E, F, G, H, I, S, p, J int32
	_ = R
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	g = int32(uint32(K+7) >> 3)
	if g == 0 {
		u = l2
		k = l1
		v = l1
	} else {
		h = l1 + g
		q = l1 + 1
		if uint32(q) < uint32(h) {
			r = h
		} else {
			r = q
		}
		i = l2
		c = l1
		for {
			L = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
			N = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
			O = L + N
			*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(O)
			s = 1
			t = i + s
			j = c + s
			if uint32(j) < uint32(h) {
				i = t
				c = j
				continue
			}
			break
			break
		}
		u = t
		k = j
		v = r
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = l1 + P
	if uint32(k) < uint32(w) {
		x = 0 - g
		d = u
		b = k
		y = w - v
		for {
			Q = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
			l = int32(*(*uint8)(unsafe.Add(a, uint32(x+d))))
			z = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
			A = int32(*(*uint8)(unsafe.Add(a, uint32(x+b))))
			n = A - l
			B = 31
			C = n >> (uint(B) % 32)
			e = n ^ C - C
			o = z - l
			D = o >> (uint(B) % 32)
			f = o ^ D - D
			R = base.B2i32(uint32(e) < uint32(f))
			if uint32(e) < uint32(f) {
				E = z
			} else {
				E = A
			}
			F = n + o
			G = F >> 31
			if uint32(e) < uint32(f) {
				H = e
			} else {
				H = f
			}
			if uint32(F^G-G) < uint32(H) {
				I = l
			} else {
				I = E
			}
			S = Q + I
			*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(S)
			p = 1
			J = y - p
			if J != 0 {
				d = d + p
				b = b + p
				y = J
				continue
			}
			break
			break
		}
	} else {
	}
	return
}
func Fn22298(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, d, l, e, f, n, g, o, p, c, q, r, s, t, h int32
	var i, u, v, w, x, y, z, A, B, C, j int32
	var D int64
	k = m.G0
	b = k - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if d&4 != 0 {
		goto d
	}
e:
	Fn22254(m, l0, b+9, 7)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	f = 768
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if n&32 != 0 {
		goto f
	}
	g = base.B2i32(e&2048 == 0)
g:
	if g == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	p = Fn13342(m, o, b+9, 7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = p
h:
	c = 0
	q = Fn22261(m, l0, c, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if q == 0 {
		goto i
	}
	j = c
j:
	m.G0 = b + 16
	return j
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = d | 8
	goto e
c:
	return 0
f:
	g = base.B2i32(e&f != f)
	goto g
i:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(s)
	t = *(*int32)(unsafe.Add(a, uint32(b)+11))
	*(*int32)(unsafe.Add(a, uint32(b)+2)) = t
	h = int32(*(*uint16)(unsafe.Add(a, uint32(b)+9)))
	i = 8
	u = h<<(uint(i)%32) | int32(uint32(h)>>(uint(i)%32))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(u)
	if l0 == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	if b == 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+217)))
	if v&2 != 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if uint32((w-13)&255) < 244 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if uint32((x-32)&255) < 225 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if 23 < uint32(y) {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if 59 < uint32(z) {
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if uint32(A) < 61 {
		goto k
	}
b:
	Fn22234(m, l0, 8783888)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
a:
	j = 3
	goto j
k:
	D = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l1)+100)) = D
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = C | 512
	goto a
}
func Fn22339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, b, o, e, f, g, B, p, q, h, i, j, d, C, r, D int32
	var s, E, t, F, u, k, v, w, l, n, x, G, y, z, A int32
	if l4 <= 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	o = c & 3
	e = l1
	f = l3
	g = l4
b:
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = *(*int32)(unsafe.Add(a, uint32(B+f<<2)))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	h = 0
	if base.B2i32(uint32(c) < 4) == h {
		goto c
	}
	v = q
	w = h
d:
	l = v
	n = w + p
	x = o
e:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(G)
	y = 1
	z = x - y
	if z != 0 {
		l = b + l
		n = n + y
		x = z
		goto e
	}
f:
	A = 1
	if 2 <= g {
		e = e + 4
		f = f + A
		g = g - A
		goto b
	}
a:
	return
c:
	i = q
	j = h
g:
	d = j + p
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(C)
	r = b + i
	D = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint8)(unsafe.Add(a, uint32(d+1))) = uint8(D)
	s = b + r
	E = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*uint8)(unsafe.Add(a, uint32(d+2))) = uint8(E)
	t = b + s
	F = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint8)(unsafe.Add(a, uint32(d+3))) = uint8(F)
	u = b + t
	k = j + 4
	if c&-4 != k {
		i = u
		j = k
		goto g
	}
	if o == 0 {
		goto f
	}
	v = u
	w = k
	goto d
}
func Fn22360(m *base.Module, l0 int32) {
	a := m.M
	var b, p, q, r, s, t, n, u, d, e, f, g, h, i, j, k int32
	var l, c, o, v int32
	b = 0
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < b {
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(l0)+352))
		s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		t = *(*int32)(unsafe.Add(a, uint32(s)))
		n = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, 131072)
		a = m.M
		u = m.ExcPending
		if u != 0 {
			return
		}
		*(*int32)(unsafe.Add(a, uint32(r)+20)) = n
		d = b
		e = 134250495
		f = b
		g = 32768
		h = b
		i = b
		j = b
		k = b
		l = b
		for {
			c = l + n
			*(*int32)(unsafe.Add(a, uint32(c))) = d
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[169]))) = k
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[170]))) = j
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[171]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[172]))) = i
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[173]))) = h
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[174]))) = g
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[175]))) = f
			o = l + 4
			if o != 16384 {
				d = d + 19595
				e = e + 32768
				f = f + 38470
				g = g + 7471
				h = h - 11059
				i = i - 21709
				j = j - 27439
				k = k - 5329
				l = o
				continue
			}
			break
			break
		}
		v = m.G0
		m.G0 = v + 32
		return
	}
}
func Fn22391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var s, t, l, f, c, u, g, b, h, i, j, n, o, d, e, v int32
	var w, x, y, z, A, p, k, q, r, B, C, D, E int32
	s = m.G0
	m.G0 = s - 32
	t = m.G0
	if t < 0 {
		goto c
	}
	if l6 == 0 {
		goto b
	}
	l = 2
	f = l2 + l4<<(uint(l)%32)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = *(*int32)(unsafe.Add(a, uint32(c+u<<(uint(l)%32)+24)))
	b = *(*int32)(unsafe.Add(a, uint32(c)+40))
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = 0
	if l6 != 1 {
		goto d
	}
	q = n
	r = l5
e:
	m.T0[i].(func(*base.Module, int32, int32, int32))(m, f, r, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.T0[j].(func(*base.Module, int32))(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.T0[h].(func(*base.Module, int32, int32, int32))(m, l3+q<<7, g, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	E = m.G0
	m.G0 = E + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	o = n
	d = l5
	e = l3
f:
	m.T0[i].(func(*base.Module, int32, int32, int32))(m, f, d, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.T0[j].(func(*base.Module, int32))(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.T0[h].(func(*base.Module, int32, int32, int32))(m, e, g, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.T0[i].(func(*base.Module, int32, int32, int32))(m, f, d+8, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.T0[j].(func(*base.Module, int32))(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.T0[h].(func(*base.Module, int32, int32, int32))(m, e+128, g, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	p = d + 16
	k = o + 2
	if l6&-2 != k {
		o = k
		d = p
		e = e + 256
		goto f
	}
	if l6&1 == 0 {
		goto b
	}
	q = k
	r = p
	goto e
a:
	return
}
func Fn22394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var s, t, l, f, c, u, g, b, h, i, j, n, o, d, e, v int32
	var w, x, y, z, A, p, k, q, r, B, C, D, E int32
	s = m.G0
	m.G0 = s - 32
	t = m.G0
	if t < 0 {
		goto c
	}
	if l6 == 0 {
		goto b
	}
	l = 2
	f = l2 + l4<<(uint(l)%32)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = *(*int32)(unsafe.Add(a, uint32(c+u<<(uint(l)%32)+56)))
	b = *(*int32)(unsafe.Add(a, uint32(c)+72))
	h = *(*int32)(unsafe.Add(a, uint32(c)+52))
	i = *(*int32)(unsafe.Add(a, uint32(c)+48))
	j = *(*int32)(unsafe.Add(a, uint32(c)+44))
	n = 0
	if l6 != 1 {
		goto d
	}
	q = n
	r = l5
e:
	m.T0[i].(func(*base.Module, int32, int32, int32))(m, f, r, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.T0[j].(func(*base.Module, int32))(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.T0[h].(func(*base.Module, int32, int32, int32))(m, l3+q<<7, g, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	E = m.G0
	m.G0 = E + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	o = n
	d = l5
	e = l3
f:
	m.T0[i].(func(*base.Module, int32, int32, int32))(m, f, d, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.T0[j].(func(*base.Module, int32))(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.T0[h].(func(*base.Module, int32, int32, int32))(m, e, g, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.T0[i].(func(*base.Module, int32, int32, int32))(m, f, d+8, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.T0[j].(func(*base.Module, int32))(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.T0[h].(func(*base.Module, int32, int32, int32))(m, e+128, g, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	p = d + 16
	k = o + 2
	if l6&-2 != k {
		o = k
		d = p
		e = e + 256
		goto f
	}
	if l6&1 == 0 {
		goto b
	}
	q = k
	r = p
	goto e
a:
	return
}
func Fn22570(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, n, o, p, q, r, s, t, u, v, w, x, y, h int32
	var z, A, B, C, c, d, e, f, g, i, j int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+456))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, 16384)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, 16384)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, 16384)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	h = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, 16384)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = 0
	d = -188139520
	e = -237801472
	f = 95850496
	g = 46223360
b:
	i = 16
	*(*int32)(unsafe.Add(a, uint32(c+C))) = d >> (uint(i) % 32)
	*(*int32)(unsafe.Add(a, uint32(c+A))) = f
	*(*int32)(unsafe.Add(a, uint32(c+B))) = e >> (uint(i) % 32)
	*(*int32)(unsafe.Add(a, uint32(c+h))) = g
	j = c + 4
	if j != 16384 {
		c = j
		d = d + 91881
		e = e + 116130
		f = f - 46802
		g = g - 22554
		goto b
	}
	return
a:
	return
}
func Fn22621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var z, A, B, C, b, n, o, f, g, p, D, h, c, q, i, r int32
	var E, F, G, H, d, s, e, t, I, j, k, u, v, l, w, x int32
	var y, J, K, L, N, O int32
	if l2 < l4 {
		goto b
	}
	b = l1
	n = l2
c:
	o = -1
	f = n - l4
	g = int32(int64(o<<(uint(l4)%32))^int64(o)) & int32(uint32(b)>>(uint(f)%32))
	p = l3 + l4<<2
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	if D < g {
		goto d
	}
	u = b
	v = f
	l = l4
	w = g
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	if 17 <= l {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3+l<<2+72)))
	N = *(*int32)(unsafe.Add(a, uint32(l3)+144))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(L+(N+w)+17))))
	return O
b:
	z = Fn22620(m, l0, l1, l2, l4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = C
	n = B
	goto c
a:
	return 0
g:
	return -1
d:
	h = b
	c = f
	q = l4
	i = p + 4
	r = g
h:
	if c <= 0 {
		goto i
	}
	d = h
	s = c
j:
	e = 1
	t = q + e
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	j = s - e
	k = int32(uint32(d)>>(uint(j)%32))&e | r<<(uint(e)%32)
	if I < k {
		h = d
		c = j
		q = t
		i = i + 4
		r = k
		goto h
	}
	u = d
	v = j
	l = t
	w = k
	goto e
i:
	E = Fn22620(m, l0, h, c, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		d = H
		s = G
		goto j
	}
	return -1
f:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = 118
	J = *(*int32)(unsafe.Add(a, uint32(y)+4))
	m.T0[J].(func(*base.Module, int32, int32))(m, x, -1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return 0
}
func Fn22662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var s, c, b, t, u, v, w, x, e, f, i, g, y, z, j, k int32
	var l, n, A, o, p, d, B, C, D, q, r, E, F, G, h, H int32
	var I, J, K int32
	s = m.G0
	c = s - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l5)))
	n = l4 + l<<2
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	o = *(*int32)(unsafe.Add(a, uint32(b)+68))
	p = l6 - l
	if uint32(o) < uint32(p) {
		goto b
	}
	d = p
c:
	B = base.B2i32(uint32(d) < 2)
	if B == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 1
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	q = D
e:
	if uint32(d) < 2 {
		goto f
	}
	r = 2
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+36))
	m.T0[F].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, E, c+8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto h
	}
	h = r
i:
	H = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = H + h
	I = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I - h
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if J == 0 {
		goto j
	}
k:
	m.G0 = c + 16
	return
a:
	u = *(*int32)(unsafe.Add(a, uint32(l5)))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if v != 16 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	e = x << 1
m:
	f = b + 56
	i = 1
	g = l4 + u<<2 + 0
n:
	if e != 0 {
		goto o
	}
p:
	j = 4
	k = i - 1
	if k != 0 {
		f = f + j
		i = k
		g = g + j
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	h = 1
	goto i
l:
	w = *(*int32)(unsafe.Add(a, uint32(b)+64))
	e = w
	goto m
o:
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	base.MemoryCopy(m, y, z, e)
	goto p
b:
	d = o
	goto c
d:
	C = *(*int32)(unsafe.Add(a, uint32(n+4)))
	q = C
	goto e
f:
	r = d
	goto g
h:
	return
j:
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = K + 1
	goto k
}
func Fn22680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var u, c, b, v, w, x, y, z, h, i, j, k, e, f, A, B int32
	var l, n, o, p, C, q, r, d, D, E, F, s, t, G, H, I int32
	var g, J, K, L, N int32
	u = m.G0
	c = u - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l5)))
	p = l4 + o<<2
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	r = l6 - o
	if uint32(q) < uint32(r) {
		goto b
	}
	d = r
c:
	D = base.B2i32(uint32(d) < 2)
	if D == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 1
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	s = F
e:
	if uint32(d) < 2 {
		goto f
	}
	t = 2
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	H = *(*int32)(unsafe.Add(a, uint32(b)+36))
	m.T0[H].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, G, c+8)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto h
	}
	g = t
i:
	J = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = J + g
	K = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K - g
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L == 0 {
		goto j
	}
k:
	m.G0 = c + 16
	return
a:
	w = *(*int32)(unsafe.Add(a, uint32(l5)))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if x != 16 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	h = z << 1
m:
	i = 1
	j = h << (uint(i) % 32)
	k = i
	e = l4 + w<<2 + 0
	f = b + 56
n:
	if j != 0 {
		goto o
	}
p:
	l = 4
	n = k - 1
	if n != 0 {
		k = n
		e = e + l
		f = f + l
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	g = 1
	goto i
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	h = y
	goto m
o:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	base.MemoryCopy(m, A, B, j)
	goto p
b:
	d = q
	goto c
d:
	E = *(*int32)(unsafe.Add(a, uint32(p+4)))
	s = E
	goto e
f:
	t = d
	goto g
h:
	return
j:
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = N + 1
	goto k
}
func Fn22914(m *base.Module, l0 int32, l1 float64, l2 int32) int32 {
	a := m.M
	var c, n, o, p, b, q, r, g, h, s, e, t, i, u, v, w int32
	var x, y, z, d, A, B, C, j int32
	var k, l, f float64
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	if n <= c {
		goto d
	}
	j = c
e:
	return j
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	b = m.T0[p].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if b == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < r {
		d = c
		goto a
	}
	k = float64(1.838821689216e+17)
	if base.F64_gt(l1, k) != 0 {
		goto g
	}
	l = float64(-1.84303902528e+17)
	if base.F64_lt(l1, l) != 0 {
		goto h
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(l1)&9223372036854775807) {
		goto i
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	f = l1
	e = s
c:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = f
	t = e&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(t)
	i = 0
	base.MemoryFill(m, b+4, i, int32(120))
	u = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(u)
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if i < v {
		d = c
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+108))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	d = y
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	m.T0[B].(func(*base.Module, int32))(m, b)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		j = d
		goto e
	}
b:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	d = c
	goto a
g:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if g&16 != 0 {
		f = k
		e = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	d = c
	goto a
h:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if h&16 != 0 {
		f = l
		e = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	d = c
	goto a
}
func Fn23348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var k, O, v, b, P, c, Q, R, d, S, w, T, l, e, U, x int32
	var V, f, g, W, y, X, n, h, Y, z, Z, i, A, B, C, o int32
	var aa, D, p, E, ab, F, G, ac, q, H, ad, I, j, ae, J, K int32
	var r, s, t, u, L, N, af, ag, ah int32
	k = 0
	O = m.G0
	v = 16
	b = O - v
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	P = m.G0
	c = P - v
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	Q = *(*int32)(unsafe.Add(a, uint32(l6)))
	if k < Q {
		o = k
		goto a
	}
	R = Fn25788(m, l0, 719162, c+12)
	a = m.M
	if R != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 <= d {
		goto e
	}
	w = -1
	T = base.I32_div_u_s(d^w, int32(146097))
	l = T ^ w
f:
	e = l*-146097 + d
	if 0 <= e {
		goto g
	}
	x = -1
	V = base.I32_div_u_s(e^x, int32(36524))
	f = V ^ x
h:
	g = f*-36524 + e
	if 0 <= g {
		goto i
	}
	y = -1
	X = base.I32_div_u_s(g^y, int32(1461))
	n = X ^ y
j:
	h = n*-1461 + g
	if 0 <= h {
		goto k
	}
	z = -1
	Z = base.I32_div_u_s(h^z, int32(365))
	i = Z ^ z
l:
	A = 4
	B = base.B2i32(f != A) & base.B2i32(i != A)
	if B != 0 {
		goto m
	}
	C = 366
n:
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(C)
	o = f*100 + l*400 + n<<2 + i + B
a:
	m.G0 = c + 16
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	aa = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < aa {
		goto b
	}
	D = l0 + 719162
	*(*int32)(unsafe.Add(a, uint32(b+12))) = D
	if 0^base.B2i32(D < l0) != 0 {
		goto o
	}
	p = 0
	E = 1
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = base.I32_rem_s(ab+E, int32(7))
	if F < p {
		goto p
	}
	G = E
q:
	ac = G + F
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(ac)
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q&3 != 0 {
		goto r
	}
	ad = base.I32_rem_s(q, int32(100))
	if ad != 0 {
		goto s
	}
	j = int32(*(*int16)(unsafe.Add(a, uint32(l5))))
	ae = base.I32_rem_s(q, int32(400))
	if ae != 0 {
		goto t
	}
	J = j
	K = base.B2i32(60 < j)
u:
	r = 12
	s = K
	t = J
	u = 1
c:
	if s != 0 {
		goto v
	}
	L = 0
w:
	N = base.I32_div_s((L+t)*12-6, int32(367))
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(N)
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(r<<1+N<<24>>23)+uint32(_consts[176]))))
	ah = af - ag
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(ah)
b:
	m.G0 = b + 16
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 1
	o = k
	goto a
e:
	S = base.I32_div_u_s(d, int32(146097))
	l = S
	goto f
g:
	U = base.I32_div_u_s(e, int32(36524))
	f = U
	goto h
i:
	W = base.I32_div_u_s(g, int32(1461))
	n = W
	goto j
k:
	Y = base.I32_div_u_s(h, int32(365))
	i = Y
	goto l
m:
	C = i*65171 + h + 1
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 1
	goto b
p:
	G = 8
	goto q
r:
	H = int32(*(*int16)(unsafe.Add(a, uint32(l5))))
	r = p
	s = base.B2i32(59 < H)
	t = H
	u = 2
	goto c
s:
	I = int32(*(*int16)(unsafe.Add(a, uint32(l5))))
	J = I
	K = base.B2i32(60 < I)
	goto u
t:
	r = p
	s = base.B2i32(59 < j)
	t = j
	u = 2
	goto c
v:
	L = u
	goto w
}
func Fn23360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, E, l, n, o, p, d, q, r, s, t, e, c, b, u, F int32
	var G, H, I, v, J, f, g, w, x, K, L, h int32
	var i, y, z, A, j, B, C, D int64
	k = 0
	E = *(*int32)(unsafe.Add(a, uint32(l3)))
	if k < E {
		h = k
		goto a
	}
	if l2 < 0 {
		goto d
	}
	if uint32(l2) < 13 {
		c = l1
		b = l2
		goto b
	}
	q = l1
	r = l2
	j = base.I64_extend_i32_s(l1)*12 + 17
e:
	B = base.I64_rem_s(j, int64(19))
	s = q + 1
	C = 12
	if B < 0 {
		goto f
	}
	D = C
g:
	if B < D {
		goto h
	}
	t = -13
i:
	e = t + r
	if 12 < uint32(e) {
		q = s
		r = e
		j = j + C
		goto e
	}
	c = s
	b = e
b:
	u = 1
	if uint32(b-u) <= uint32(u) {
		goto j
	}
	L = int32(*(*int8)(unsafe.Add(a, uint32(b*3)+uint32(_consts[177]))))
	h = L
a:
	return h
d:
	l = l1
	n = l2
	i = base.I64_extend_i32_s(l1)*12 + 5
k:
	y = base.I64_rem_s(i, int64(19))
	z = 12
	o = l - 1
	if y < 0 {
		goto l
	}
	A = z
m:
	if y < A {
		goto n
	}
	p = 13
o:
	d = p + n
	if d < 0 {
		l = o
		n = d
		i = i - z
		goto k
	}
	c = o
	b = d
	goto b
l:
	A = -7
	goto m
n:
	p = 12
	goto o
f:
	D = -7
	goto g
h:
	t = -12
	goto i
j:
	F = Fn23361(m, c+1, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	H = Fn23361(m, c, l3)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	v = 0
	J = *(*int32)(unsafe.Add(a, uint32(l3)))
	if v < J {
		h = v
		goto a
	}
	f = F - H
	if 380 < f {
		goto p
	}
	g = f
q:
	if g == 355 {
		goto r
	}
	w = 1
s:
	if g != 353 {
		goto t
	}
	x = 0
u:
	K = int32(*(*int8)(unsafe.Add(a, uint32(b*3+x)+uint32(_consts[177]))))
	return K
c:
	return 0
p:
	g = f - 30
	goto q
r:
	w = 2
	goto s
t:
	x = w
	goto u
}
func Fn23498(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, c, o, p, d, g, e, q, r, s, b, t, h, i, u, f int32
	var j, k, v, w, l int32
	var x, y, z int64
	n = m.G0
	c = n - 16
	m.G0 = c
	o = 255
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(o)
	p = 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23905156
	d = c + 8
	g = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if g != 0 {
		goto c
	}
	e = 9357320
d:
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e == 0 {
		goto e
	}
	q = Fn28022(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
f:
	x = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = x
	r = Fn23499(m, c, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto g
	}
h:
	m.G0 = c + 16
	return
c:
	e = g
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	goto f
a:
	return
g:
	b = Fn25472(m, 64)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if b != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	goto h
i:
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(u)
	f = l1 + 20
	if f == h {
		goto k
	}
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 8
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
b:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = l
	z = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	goto j
k:
	j = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	k = i << 2
	if k == 0 {
		goto b
	}
	base.MemoryCopy(m, j, f, k)
	goto b
}
func Fn23519(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, aw, f, ax, D, ay, az, aA, aB, aC, E, g, d, h, aD, aE int32
	var F, aF, G, aG, H, r, aH, s, I, aI, J, aJ, t, aK, u, aL int32
	var K, aM, L, k, N, i, aN, j, aO, O, aP, aQ, P, aR, aS, Q int32
	var aT, aU, R, aV, aW, S, b, e, T, U, V, W, aX, aY, X, Y int32
	var v, aZ, a0, Z, aa, w, a1, x, l, a2, ab, ac, y, z, a3, a4 int32
	var ad, ae, af, ag, ah, ai, aj, a5, ak, n, A, a6, al, B, am, an int32
	var ao, ap, aq, a7, ar, o, C, a8, as, p, at, a9, ba, au, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, av, c int32
	q = 0
	aw = m.G0
	f = aw - 16
	m.G0 = f
	if l0 == l1 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = 4
	ay = *(*int32)(unsafe.Add(a, uint32(ax-D)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA-D)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if base.B2i32(az == aC) == 0 {
		c = q
		goto a
	}
	E = 112
	g = l0 + E
	d = l1 + E
	h = 0
	if g == d {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aD != aE {
		b = h
		goto b
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(g)+12)))
	if F&1 != 0 {
		goto k
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	if G&1 != 0 {
		b = h
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)+16))
	H = base.I32_extend16_s(F)
	if H < 0 {
		goto l
	}
	r = H >> 5
m:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	s = base.I32_extend16_s(G)
	if s < 0 {
		goto n
	}
	I = s >> 5
o:
	if r != I {
		b = h
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if s&2 != 0 {
		goto p
	}
	J = aI
q:
	aJ = Fn26726(m, l0+120, J, r)
	a = m.M
	if aJ == 0 {
		b = h
		goto b
	}
r:
	t = *(*int32)(unsafe.Add(a, uint32(g)+80))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if t != aK {
		b = h
		goto b
	}
	u = 1
	if t <= 0 {
		b = u
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)+72))
	K = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+72))
	L = *(*int32)(unsafe.Add(a, uint32(aM)))
	if K == L {
		b = u
		goto b
	}
	k = 0
	N = t
s:
	i = k + K
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	j = k + L
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	if aN != aO {
		goto t
	}
	O = 4
	aP = *(*int32)(unsafe.Add(a, uint32(i+O)))
	aQ = *(*int32)(unsafe.Add(a, uint32(j+O)))
	if aP != aQ {
		goto u
	}
	P = 8
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(i+P))))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(j+P))))
	if aR != aS {
		goto v
	}
	Q = 10
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(i+Q))))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(j+Q))))
	if aT != aU {
		goto w
	}
	R = 12
	aV = *(*int32)(unsafe.Add(a, uint32(i+R)))
	aW = *(*int32)(unsafe.Add(a, uint32(j+R)))
	if aV != aW {
		goto x
	}
	S = N - 1
	if S != 0 {
		k = k + 16
		N = S
		goto s
	}
	b = u
b:
	e = b
c:
	if e == 0 {
		c = q
		goto a
	}
	T = 76
	U = l0 + T
	V = l1 + T
	W = 9357320
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(V)+4)))
	switch aX {
	case 0:
		v = W
		goto e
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
	m.G0 = f + 16
	return c
d:
	c = 1
	goto a
j:
	e = 1
	goto c
k:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	if aF&1 != 0 {
		goto r
	}
	b = h
	goto b
l:
	r = aG
	goto m
n:
	I = aH
	goto o
p:
	J = l1 + 126
	goto q
t:
	e = 0
	goto c
u:
	e = 0
	goto c
v:
	e = 0
	goto c
w:
	e = 0
	goto c
x:
	e = 0
	goto c
B:
	if base.B2i32(a1 == 0) == 0 {
		c = q
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	l = 0
	a2 = base.B2i32(x == l)
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+248))
	ac = base.B2i32(a2^base.B2i32(ab == l) == l)
	if x == l {
		c = ac
		goto a
	}
	if ab == 0 {
		c = ac
		goto a
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, uint32(x)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+248))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+24))
	if z != a4 {
		c = y
		goto a
	}
	ad = -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ad
	if z <= 0 {
		goto d
	}
	ae = z
C:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	ag = f + 12
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = ah + 1
	aj = *(*int32)(unsafe.Add(a, uint32(af)+28))
	if aj <= ai {
		goto D
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(af)))
	ak = 12
	n = a5 + ah*ak + ak
	A = ai
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 0 <= a6 {
		goto F
	}
	al = A + 1
	if al < aj {
		n = n + 12
		A = al
		goto E
	}
	B = 0
h:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+248))
	an = f + 8
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = ao + 1
	aq = *(*int32)(unsafe.Add(a, uint32(am)+28))
	if aq <= ap {
		goto G
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(am)))
	ar = 12
	o = a7 + ao*ar + ar
	C = ap
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 0 <= a8 {
		goto I
	}
	as = C + 1
	if as < aq {
		o = o + 12
		C = as
		goto H
	}
	p = 0
i:
	at = *(*int32)(unsafe.Add(a, uint32(B)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if at != a9 {
		c = y
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	au = Fn26443(m, ba, at)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+244))
	bd = *(*int32)(unsafe.Add(a, uint32(p)+8))
	be = Fn26443(m, bc, bd)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(au)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	bi = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, au, be)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto f
	}
	if bi == 0 {
		c = y
		goto a
	}
	av = ae - 1
	if av != 0 {
		ae = av
		goto C
	}
	goto d
g:
	a1 = Fn28015(m, v, w)
	a = m.M
	goto B
J:
	w = l0 + 95
	goto g
e:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	switch aZ {
	case 0:
		w = W
		goto g
	case 1:
		goto J
	case 2:
		goto K
	default:
		goto A
	}
y:
	v = l1 + 95
	goto e
z:
	aY = *(*int32)(unsafe.Add(a, uint32(V)+28))
	X = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if X != 0 {
		goto L
	}
	Y = 9357320
M:
	v = Y
	goto e
L:
	Y = X
	goto M
K:
	a0 = *(*int32)(unsafe.Add(a, uint32(U)+28))
	Z = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if Z != 0 {
		goto N
	}
	aa = 9357320
O:
	w = aa
	goto g
N:
	aa = Z
	goto O
D:
	B = 0
	goto h
F:
	*(*int32)(unsafe.Add(a, uint32(ag))) = A
	B = n
	goto h
G:
	p = 0
	goto i
I:
	*(*int32)(unsafe.Add(a, uint32(an))) = C
	p = o
	goto i
f:
	return 0
}
func Fn23600(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, j, k, l, n, d, o, b, e, p, q, r, c, i, s, t int32
	var f, u, v, w int32
	var g, x, y, z int64
	var A float64
	h = 0
	if l0 != l1 {
		goto b
	}
c:
	return l0
b:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if j == 1 {
		goto d
	}
e:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = g
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = g
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(d)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	if o == 1 {
		goto f
	}
	x = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = x
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = t
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(u)
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	A = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = A
	y = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = y
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(w)
	z = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = z
	goto c
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Fn25474(m, k)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(n)
		goto e
	}
g:
	return 0
f:
	b = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b == 0 {
		goto h
	}
	e = Fn25472(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = e
	if b != 0 {
		goto i
	}
j:
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(q)
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = r
	i = e
k:
	if c == 0 {
		f = c
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	base.MemoryCopy(m, i, s, c)
	f = c
	goto a
h:
	c = h
	i = h
	goto k
i:
	base.MemoryFill(m, e, int32(0), b)
	goto j
}
func Fn23680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, c, r, d, f, s, j, g, k, l, t, u, v, w, x, e int32
	var y, z, n, b, o, A, B, p, C, h int32
	var q int64
	_ = A
	i = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == r {
		goto e
	}
f:
	e = Fn25472(m, 72)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if e != 0 {
		goto g
	}
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = p + 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(C+p<<2))) = e
	h = e
c:
	return h
e:
	if c == 8 {
		goto h
	}
	d = c << 1
i:
	if d <= 0 {
		h = i
		goto c
	}
	f = Fn25472(m, d<<2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if f == 0 {
		h = i
		goto c
	}
	if c <= 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c < j {
		goto j
	}
	g = j
k:
	if g < d {
		goto l
	}
	k = d
m:
	l = k << 2
	if l == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, f, t, l)
d:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if u != 0 {
		goto n
	}
o:
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	goto f
h:
	d = 32
	goto i
a:
	return 0
j:
	g = c
	goto k
l:
	k = g
	goto m
n:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn25474(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto o
g:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	n = 8
	b = e + n
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e + 28
	A = Fn23667(m, b, l2, l3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24132(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, d, j, b, k, l, n, o, p, q, r, s, e, t, u int32
	var v, w, f, c, x, y int32
	var z, g int64
	var A float64
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto b
	}
	d = Fn25472(m, 160)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d != 0 {
		goto c
	}
d:
	y = m.G0
	m.G0 = y + 32
	return d
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	b = Fn24122(m, d, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 23921832
	if l0 != b {
		goto e
	}
f:
	goto d
e:
	z = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	l = *(*int32)(unsafe.Add(a, uint32(l0)+70))
	*(*int32)(unsafe.Add(a, uint32(b)+70)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+68)))
	*(*uint16)(unsafe.Add(a, uint32(b)+68)) = uint16(p)
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+88)))
	*(*uint16)(unsafe.Add(a, uint32(b)+88)) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = s
	e = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if e != 0 {
		goto g
	}
	f = 0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	c = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	*(*uint16)(unsafe.Add(a, uint32(b)+140)) = uint16(c)
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*uint16)(unsafe.Add(a, uint32(b)+128)) = uint16(c)
	A = *(*float64)(unsafe.Add(a, uint32(l0)+104))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+104)) = A
	goto f
g:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+48))
	v = m.T0[u].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = v
	goto h
}
func Fn24178(m *base.Module, l0 int64, l1 int32) int32 {
	a := m.M
	var C, c, d, q, r, e, i, D, s, t, j, b, f, E, k, F int32
	var l, u, v, G, w, x, g, h, H, I, y, z, A int32
	var n, o, B, p int64
	if l0 < 0 {
		goto c
	}
	if l0 == 0 {
		goto d
	}
	n = l0
	c = 512
	d = l1
e:
	q = 0
	r = base.B2i32(c != q)
	if c == q {
		b = d
		f = r
		goto a
	}
	if n == 0 {
		b = d
		f = r
		goto a
	}
	o = n
	e = c - 1
	i = d
f:
	B = 10
	p = base.I64_div_s(o, B)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(o-p*B))+uint32(_consts[178]))))
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(D)
	s = 0
	t = base.B2i32(e != s)
	j = i + 2
	if e == s {
		b = j
		f = t
		goto a
	}
	if p != 0 {
		o = p
		e = e - 1
		i = j
		goto f
	}
	b = j
	f = t
a:
	if f == 0 {
		l = b
		goto g
	}
	k = b
h:
	F = 0
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(F)
	l = k
g:
	u = 2
	v = l - u
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if G == 45 {
		goto i
	}
	w = 0
j:
	x = l1 + w
	if uint32(x) < uint32(v) {
		goto k
	}
b:
	return (l - l1) >> 1
d:
	E = 48
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(E)
	k = l1 + 2
	goto h
c:
	C = 45
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(C)
	n = 0 - l0
	c = 511
	d = l1 + 2
	goto e
i:
	w = u
	goto j
k:
	g = v
	h = x
l:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(I)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(H)
	y = 2
	z = g - y
	A = h + y
	if uint32(A) < uint32(z) {
		g = z
		h = A
		goto l
	}
	goto b
	goto b
}
func Fn24243(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, j, k, b, l, n, c, o, p, q, r, e, s, t, u int32
	var f, v, w, d, x, g, y int32
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)))
		k = *(*int32)(unsafe.Add(a, uint32(j)+24))
		b = m.T0[k].(func(*base.Module, int32, int32) int32)(m, l0, l2)
		a = m.M
		l = m.ExcPending
		if l != 0 {
			return 0
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		if b < 0 {
			g = 192
		} else {
			n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			c = *(*int32)(unsafe.Add(a, uint32(n)))
			o = *(*int32)(unsafe.Add(a, uint32(c)+8))
			if uint32(b) <= 55295 {
				p = *(*int32)(unsafe.Add(a, uint32(c)))
				q = int32(*(*uint16)(unsafe.Add(a, uint32(p+int32(uint32(b)>>4)&268435454))))
				d = b&31 + q<<2
			} else {
				if uint32(b) <= 65535 {
					r = *(*int32)(unsafe.Add(a, uint32(c)))
					if uint32(b) < 56320 {
						e = 640
					} else {
						e = 0
					}
					s = int32(*(*uint16)(unsafe.Add(a, uint32(r+e+int32(uint32(b)>>4)&268435454))))
					d = b&31 + s<<2
				} else {
					if 1114111 < uint32(b) {
						d = 128
					} else {
						t = *(*int32)(unsafe.Add(a, uint32(c)+32))
						if t <= b {
							u = *(*int32)(unsafe.Add(a, uint32(c)+36))
							d = u
						} else {
							f = *(*int32)(unsafe.Add(a, uint32(c)))
							v = int32(*(*uint16)(unsafe.Add(a, uint32(f+int32(uint32(b)>>10)&4194302)+uint32(_consts[179]))))
							w = int32(*(*uint16)(unsafe.Add(a, uint32(f+int32(uint32(b)>>4)&126+v<<1))))
							d = b&31 + w<<2
						}
					}
				}
			}
			x = *(*int32)(unsafe.Add(a, uint32(o+d<<2)))
			g = x
		}
		y = m.G0
		m.G0 = y + 32
		return g
	}
}
func Fn24429(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, n, o, p, q, r, s, t, b, u, j, v, c, d, w, k int32
	var e, x, y, z, A, l, B, C int32
	var f, g, h int64
	i = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23934572
	n = Fn25692(m, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	p = Fn27087(m, l0+20, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn27097(m, l0+40, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn27063(m, l0+60, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	b = l0 + 84
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(u)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 136
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 24309088
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309032
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = j
	v = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+240)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = 24309316
	c = l0 + 304
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + 356
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 24309088
	*(*int32)(unsafe.Add(a, uint32(c))) = 24309032
	d = l0 + 456
	h = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = h
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(w)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + 508
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 24309088
	*(*int32)(unsafe.Add(a, uint32(d))) = 24309032
	*(*int64)(unsafe.Add(a, uint32(l0)+612)) = 0
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+610)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(l0)+609)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(l0)+608)) = uint8(k)
	if i != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if -1 <= e {
		goto d
	}
c:
	y = Fn27095(m, p, e+1, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	l = A
e:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(B+l<<2))) = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = C + 1
b:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 16699
	return l0
a:
	return 0
d:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e < x {
		l = e
		goto e
	}
	goto c
	goto c
}
func Fn24637(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, d, g, h, i, j, k, l, n, e, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, b int32
	c = 0
	if l0 == l1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = 4
	g = *(*int32)(unsafe.Add(a, uint32(f-d)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(i-d)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if h != k {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if l != n {
		b = c
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+100)))
	if e != o {
		b = c
		goto a
	}
	if e == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	if p != q {
		b = c
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	if r != s {
		b = c
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+68)))
	if t != u {
		b = c
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if v != w {
		b = c
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+70)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+70)))
	if x != y {
		b = c
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if z != A {
		b = c
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if B != C {
		b = c
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	if D != E {
		b = c
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+84)))
	if F != G {
		b = c
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+85)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+85)))
	if H != I {
		b = c
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+86)))
	if J != K {
		b = c
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if L != N {
		b = c
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if O != P {
		b = c
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	b = base.B2i32(Q == R)
a:
	return b
b:
	return 1
c:
	return 0
d:
	return 1
}
func Fn24807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 int32, l6 int32) {
	a := m.M
	var r, b, s, t, u, v, k, w, h, x, y, z, e, c, A, i int32
	var B, f, l, n, C, D, E, F, G, H, I, d, J, j, K, g int32
	var o, p, L, N, O, P, Q, R, S, T, q int32
	_, _, _, _ = E, G, O, Q
	r = m.G0
	b = r - 96
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if s == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+40))
	k = m.T0[v].(func(*base.Module, int32, float64, int32) int32)(m, l1, l4, b+92)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = Fn25391(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if h != 0 {
		goto d
	}
e:
	Fn26696(m, l5)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	m.G0 = b + 96
	return
c:
	Fn26696(m, l5)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto b
	}
a:
	return
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if k != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	d = b + 28
	J = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(J)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24309316
	j = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if j == 0 {
		goto h
	}
	g = Fn26959(m, j)
	a = m.M
	o = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if g <= 1023 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	p = o | -32
j:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g + 1
k:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+48))
	O = m.T0[N].(func(*base.Module, int32, int32, int32, float64, int32) int32)(m, e, d, l2, l4, l5)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn26714(m, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S
l:
	if l6 == 0 {
		goto b
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(l5)+4)))
	if uint32(T) < 32 {
		goto b
	}
	if k != 0 {
		goto m
	}
	q = 1
n:
	*(*int32)(unsafe.Add(a, uint32(l6))) = q
	goto b
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if y <= 0 {
		goto f
	}
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	c = b + 28
	A = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24309316
	i = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if i == 0 {
		goto o
	}
	f = Fn26959(m, i)
	a = m.M
	l = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if f <= 1023 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	n = l | -32
q:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f + 1
r:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+48))
	E = m.T0[D].(func(*base.Module, int32, int32, int32, float64, int32) int32)(m, e, c, l3, l4, l5)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn26714(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	goto l
o:
	B = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(B)
	goto r
p:
	n = l&31 | f<<5
	goto q
h:
	K = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(K)
	goto k
i:
	p = o&31 | g<<5
	goto j
m:
	q = 2
	goto n
}
func Fn25261(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, b, k, r, s, l, t, d, e, u, v, w, f, g, n, o int32
	var h, x, p, y, i, c, z, A, B, C, j int32
	_ = u
	q = m.G0
	b = q - 16
	m.G0 = b
	k = l0 + 220
	r = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r)+1110)))
	l = s - 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	d = int32(*(*int16)(unsafe.Add(a, uint32(l0)+224)))
	if d < 0 {
		goto d
	}
	e = d >> 5
e:
	if e < l1 {
		goto b
	}
	n = d
	o = e
f:
	h = l1 - 1
	if uint32(h) < uint32(o) {
		goto g
	}
	i = 65535
h:
	if i != l&65535 {
		j = i
		goto c
	}
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+308)))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+310)))
	if uint32(z) <= uint32(c) {
		goto i
	}
	A = c + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+308)) = uint16(A)
	Fn27071(m, l0+140, 0, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn26749(m, k, h, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = c
c:
	m.G0 = b + 16
	return j
d:
	e = t
	goto e
b:
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(l)
	u = Fn26695(m, k, b+14, 0, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	f = int32(*(*int16)(unsafe.Add(a, uint32(l0)+224)))
	if f < 0 {
		goto j
	}
	g = f >> 5
k:
	if g < l1 {
		goto b
	}
	n = f
	o = g
	goto f
a:
	return 0
j:
	g = w
	goto k
g:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if n&2 != 0 {
		goto l
	}
	p = x
m:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1+p))))
	i = y
	goto h
l:
	p = l0 + 226
	goto m
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 65565
	j = 0
	goto c
}
func Fn25851(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, n, f, o, c, p, q, r, g, s, t int32
	var u, d, v, w, x, e, y, z, A, B, C, D, E, F int32
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24040948
	b = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	if b == l0+264 {
		goto b
	}
	if b == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.T0[k].(func(*base.Module, int32))(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = 0
	Fn26994(m, l0+112)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if f != 0 {
		goto e
	}
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if c != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if g != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if d != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+252))
	if e != 0 {
		goto m
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+252)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	Fn25474(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+292)) = 0
	D = Fn25409(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = m.G0
	m.G0 = F + 32
	return D
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	Fn25891(m, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = 0
	goto f
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m.T0[q].(func(*base.Module, int32))(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto h
i:
	s = Fn25879(m, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn24939(m, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto j
k:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	m.T0[w].(func(*base.Module, int32))(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto l
m:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	m.T0[z].(func(*base.Module, int32))(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn25955(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, n, o, p, q, f, g, r, s, b, t, u, h, i, v, w int32
	var x, y, z, A, B, C, D, E, F, j, d, k, l, G, H, I int32
	var e, J int32
	c = 0
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < c {
		goto g
	}
	if l1 == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < p {
		goto c
	}
	Fn26561(m, 25708816)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if f == 0 {
		goto h
	}
	h = f
i:
	i = 0
	Fn27075(m, h, l1, i, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if w <= 0 {
		goto j
	}
d:
	A = *(*int32)(unsafe.Add(a, _consts[180]))
	Fn27846(m, A)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < B {
		e = i
		goto e
	}
	d = l0
	k = l1
	l = 16
k:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(G+l)))
	m.T0[H].(func(*base.Module, int32))(m, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = k
e:
	J = m.G0
	m.G0 = J + 32
	return e
g:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d = l1
	k = j
	l = 4
	goto k
c:
	if l1 == 0 {
		e = c
		goto e
	}
	j = c
	goto f
a:
	return 0
b:
	F = *(*int32)(unsafe.Add(a, _consts[180]))
	Fn27846(m, F)
	a = m.M
	j = 0
	goto f
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	m.T0[D].(func(*base.Module, int32))(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
h:
	g = Fn25472(m, 24)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g == 0 {
		goto m
	}
	b = Fn27066(m, g, 15819, 0, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < u {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = b
	h = b
	goto i
m:
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < s {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto b
j:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+72))
	m.T0[y].(func(*base.Module, int32))(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn25974(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, I, p, b, J, K, w, L, q, c, i, x, f, N, j, r int32
	var O, y, k, g, l, P, Q, s, R, n, t, z, A, B, C, D int32
	var E, F, e, S, u, v, T, G, o, U, H, V, d, W, X int32
	_ = W
	h = 0
	I = m.G0
	p = I + -64
	m.G0 = p
	b = Fn26707(m, p, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	Fn25940(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+76)))
	if w&1 != 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	q = base.I32_extend16_s(w)
	if q < 0 {
		goto e
	}
	c = q >> 5
f:
	if c < 0 {
		d = h
		goto a
	}
	i = c & (c >> 31)
	x = c - i
	if uint32(c) < uint32(x) {
		goto g
	}
	f = x
h:
	if f == 0 {
		d = h
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if q&2 != 0 {
		goto i
	}
	j = N
j:
	r = 0
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if y < r {
		goto k
	}
	k = y >> 5
l:
	g = -1
	if f == 0 {
		e = g
		goto b
	}
	if i < 0 {
		e = g
		goto b
	}
	if j == 0 {
		e = g
		goto b
	}
	l = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if l&1 != 0 {
		e = g
		goto b
	}
	if f < 0 {
		goto m
	}
n:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if l&2 != 0 {
		goto o
	}
	s = Q
p:
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l < 0 {
		goto q
	}
	n = l >> 5
r:
	if r < n {
		goto s
	}
	t = n
t:
	z = n - t
	if k < z {
		goto u
	}
	A = z
v:
	B = 0
	if B <= k {
		goto w
	}
	C = B
x:
	D = 1
	E = Fn26957(m, s+t<<1, C, j+i<<(uint(D)%32), f)
	a = m.M
	if E != 0 {
		goto y
	}
	F = -1
z:
	e = F
b:
	if e != 0 {
		d = h
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if u < 0 {
		goto A
	}
	v = u >> 5
B:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	G = int32(*(*int16)(unsafe.Add(a, uint32(l0)+76)))
	if G < 0 {
		goto C
	}
	o = G >> 5
D:
	if v == o {
		d = 1
		goto a
	}
	if uint32(v) <= uint32(o) {
		d = 0
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if u&2 != 0 {
		goto E
	}
	H = U
F:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(o<<1+H))))
	d = base.B2i32(V == 95)
a:
	W = Fn26714(m, b)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		m.G0 = p - -64
		return d
	}
c:
	return 0
d:
	d = h
	goto a
e:
	c = L
	goto f
g:
	f = c
	goto h
i:
	j = l0 + 78
	goto j
k:
	k = O
	goto l
m:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(j+i<<1))))
	if P == 0 {
		e = g
		goto b
	}
	goto n
o:
	s = b + 6
	goto p
q:
	n = R
	goto r
s:
	t = r
	goto t
u:
	A = k
	goto v
w:
	C = A
	goto x
y:
	F = (E - s) >> (uint(D) % 32)
	goto z
A:
	v = S
	goto B
C:
	o = T
	goto D
E:
	H = b + 6
	goto F
}
func Fn26237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, c, t, i, j, k, l, n, o, p, f, h, e, q, b, g int32
	var u, r, s int32
	d = l1
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(l3) <= uint32(c) {
		b = d
		g = c
		goto a
	}
	if d <= 65535 {
		goto b
	}
	t = int32(uint32(d)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(t)
	i = d&1023 | -9216
	j = 2
	k = c + j
	if uint32(l3) <= uint32(k) {
		goto c
	}
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(i)
	l = 4
	n = 1
d:
	o = n
	p = l
	f = -1
e:
	h = c + p
	if l4 == 0 {
		b = f
		g = h
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l4)))
	if e == 0 {
		b = f
		g = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l5
	if o != 0 {
		goto f
	}
	q = e + 4
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = q
	b = f
	g = h
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	if 0 <= b {
		goto h
	}
i:
	return
b:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(d)
	l = 2
	n = 0
	goto d
c:
	o = 0
	p = j
	f = i & 57343
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l5
	q = e + 8
	goto g
h:
	if l0 != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 15
	goto i
j:
	if uint32(b) <= 65535 {
		goto l
	}
	u = b&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(l0)+118)) = uint16(u)
	r = int32(uint32(b)>>10) - 10304
	s = 2
m:
	*(*uint8)(unsafe.Add(a, uint32(l0)+65)) = uint8(s)
	*(*uint16)(unsafe.Add(a, uint32(l0)+116)) = uint16(r)
	goto k
l:
	r = b
	s = 1
	goto m
}
func Fn26469(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, g, h, i, j, k, l, n, o, p, q, r, s, t int64
	var u, b, c int32
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	if l1 == 0 {
		goto a
	}
	if l2 < -1 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, _consts[189]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	e = *(*int64)(unsafe.Add(a, _consts[190]))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = e
	f = *(*int64)(unsafe.Add(a, _consts[191]))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = f
	g = *(*int64)(unsafe.Add(a, _consts[192]))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = g
	h = *(*int64)(unsafe.Add(a, _consts[193]))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = h
	i = *(*int64)(unsafe.Add(a, _consts[194]))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = i
	j = *(*int64)(unsafe.Add(a, _consts[195]))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = j
	k = *(*int64)(unsafe.Add(a, _consts[196]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	if l2 < 0 {
		goto d
	}
	b = l2
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	if 2 <= b {
		goto f
	}
	c = b
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	return
a:
	l = *(*int64)(unsafe.Add(a, _consts[181]))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = l
	n = *(*int64)(unsafe.Add(a, _consts[182]))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = n
	o = *(*int64)(unsafe.Add(a, _consts[183]))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = o
	p = *(*int64)(unsafe.Add(a, _consts[184]))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = p
	q = *(*int64)(unsafe.Add(a, _consts[185]))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = q
	r = *(*int64)(unsafe.Add(a, _consts[186]))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = r
	s = *(*int64)(unsafe.Add(a, _consts[187]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int64)(unsafe.Add(a, _consts[188]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	goto c
d:
	u = Fn28022(m, l1)
	a = m.M
	b = u
	goto e
f:
	c = -1
	goto g
}
func Fn26728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var o, E, f, e, p, q, g, r, s, t, a, F, u, h, i, v int32
	var G, c, H, j, k, w, x, l, y, n, z, A, B, C, D, d int32
	o = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+4)))
	if o&1 != 0 {
		d = 255
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	f = base.I32_extend16_s(o)
	if f < 0 {
		goto b
	}
	e = f >> 5
c:
	if l1 < e {
		goto d
	}
	p = e
e:
	q = 0
	if q <= l1 {
		goto f
	}
	g = q
g:
	r = e - g
	if l2 < r {
		goto h
	}
	s = r
i:
	t = 0
	if t <= l2 {
		goto j
	}
	a = t
k:
	if l3 == 0 {
		goto l
	}
	F = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	u = l4 << 1
	h = l3 + u
	if l5 < 0 {
		goto m
	}
	c = l5
n:
	H = base.B2i32(a < c)
	j = base.B2i32(c < a) - H
	if a < c {
		goto o
	}
	k = c
p:
	if k <= 0 {
		d = j
		goto a
	}
	if f&2 != 0 {
		goto q
	}
	w = F
r:
	x = g<<1 + w
	if x == h {
		d = j
		goto a
	}
	l = x
	y = k + 1
	n = h
s:
	z = int32(*(*uint16)(unsafe.Add(b, uint32(l))))
	A = int32(*(*uint16)(unsafe.Add(b, uint32(n))))
	if z == A {
		goto t
	}
	d = int32(uint32(z-A)>>15) | 1
a:
	return base.I32_extend8_s(d)
b:
	e = E
	goto c
d:
	p = l1
	goto e
f:
	g = p
	goto g
h:
	s = l2
	goto i
j:
	a = s
	goto k
l:
	return base.I32_extend8_s(base.B2i32(a != 0))
m:
	i = 0
u:
	v = i + 2
	G = int32(*(*uint16)(unsafe.Add(b, uint32(h+u+i))))
	if G != 0 {
		i = v
		goto u
	}
	c = (v - 2) >> 1
	goto n
o:
	k = a
	goto p
q:
	w = l0 + 6
	goto r
t:
	B = 2
	C = 1
	D = y - C
	if C < D {
		l = l + B
		y = D
		n = n + B
		goto s
	}
	d = j
	goto a
}
func Fn26846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, Z, h, aa, ab, i, n, y, ac, l, j, o, ad, z, ae, af int32
	var ag, A, ah, p, B, ai, C, f, D, aj, E, ak, al, am, an, ao int32
	var ap, aq, b, g, e, k, F, G, q, H, r, I, s, ar, J, as int32
	var at, K, L, N, O, t, au, av, P, Q, u, R, aw, S, T, U int32
	var V, W, v, ax, X, Y, ay, d, w, az, aA, aB, aC, aD, aE, c int32
	x = 0
	Z = m.G0
	h = Z - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = x
	if l3 == x {
		c = l2
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aa {
		c = l2
		goto a
	}
	if l0 == 0 {
		goto g
	}
	if l1 < 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if ab <= l1 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	n = int32(uint32(i) >> 28)
	if 14 < uint32(n) {
		c = l2
		goto a
	}
	y = int32(1) << (uint(n) % 32)
	if y&16579 == 0 {
		goto h
	}
	ao = Fn26835(m, l2, l0, l3)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto d
	}
	c = ao
a:
	m.G0 = h + 16
	return c
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	c = l2
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 2
	c = l2
	goto a
i:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = aq + 20
	g = h + 12
	e = -1
	if l1 < 0 {
		d = e
		goto b
	}
	k = i & 268435455
	switch int32(uint32(i)>>28) - 2 {
	case 0:
		goto j
	default:
		d = e
	case 2:
		goto k
	case 3:
		goto l
	}
b:
	w = d
f:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aD = Fn26848(m, az, w, aA, l1, aB, aC, 0, l2, l3)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto d
	}
	c = aD
	goto a
h:
	if y&52 != 0 {
		goto i
	}
	if int32(1)<<(uint(n)%32)&768 == 0 {
		c = l2
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = ac + 20
	j = -1
	if l1 < 0 {
		f = j
		goto c
	}
	o = i & 268435455
	switch int32(uint32(i)>>28) - 8 {
	case 0:
		goto m
	case 1:
		goto n
	default:
		f = j
	}
c:
	D = f
o:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = 0
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	am = Fn26848(m, aj, D, E, l1, ak, al, E, l2, l3)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto d
	}
	c = am
	goto a
n:
	ag = *(*int32)(unsafe.Add(a, uint32(l)+8))
	A = ag + o<<1
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if uint32(ah) <= uint32(l1) {
		f = j
		goto c
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(A+l1<<1)+2)))
	B = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if B <= p {
		goto p
	}
	C = p
q:
	f = C | 1610612736
	goto c
m:
	if o == 0 {
		f = j
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)+4))
	z = ad + o<<2
	ae = *(*int32)(unsafe.Add(a, uint32(z)))
	if ae <= l1 {
		f = j
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(z+l1<<2)+4))
	D = af
	goto o
p:
	ai = *(*int32)(unsafe.Add(a, uint32(l)+28))
	C = ai + (p - B)
	goto q
d:
	return 0
k:
	if k == 0 {
		d = e
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	U = T + k<<2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if V <= l1 {
		d = e
		goto b
	}
	W = U + 4
	if g != 0 {
		goto r
	}
s:
	Y = 2
	ay = *(*int32)(unsafe.Add(a, uint32(W+V<<(uint(Y)%32)+l1<<(uint(Y)%32))))
	d = ay
	goto b
l:
	at = *(*int32)(unsafe.Add(a, uint32(b)+8))
	K = at + k<<1
	L = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if uint32(L) <= uint32(l1) {
		d = e
		goto b
	}
	N = K + 2
	if g != 0 {
		goto t
	}
u:
	Q = 1
	u = int32(*(*uint16)(unsafe.Add(a, uint32(N+l1<<(uint(Q)%32)+L<<(uint(Q)%32)))))
	R = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if R <= u {
		goto v
	}
	S = u
w:
	w = S | 1610612736
	goto f
j:
	if k == 0 {
		d = e
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	G = F + k<<2
	q = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if uint32(q) <= uint32(l1) {
		d = e
		goto b
	}
	H = G + 2
	r = 1
	if g != 0 {
		goto x
	}
y:
	as = *(*int32)(unsafe.Add(a, uint32(H+q<<(uint(r)%32)+(q^-1)&r<<(uint(r)%32)+l1<<2)))
	w = as
	goto f
x:
	I = *(*int32)(unsafe.Add(a, uint32(b)+20))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(H+l1<<1))))
	if s < I {
		goto z
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = ar + s - I
A:
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	goto y
z:
	J = s + F
	goto A
t:
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(N+l1<<1))))
	if t < O {
		goto B
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+12))
	P = av + t - O
C:
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	goto u
B:
	au = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = au + t
	goto C
v:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	S = aw + (u - R)
	goto w
r:
	v = *(*int32)(unsafe.Add(a, uint32(W+l1<<2)))
	if 0 <= v {
		goto D
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+12))
	X = ax + v&2147483647
E:
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	goto s
D:
	X = v + T
	goto E
}
func Fn27026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var v, a, w, x, y, z, A, B, d, j, k, l, n, o, p, q int32
	var e, f, r, C, D, E, s, g, h, c, i, t, u, F, G, H int32
	var I int32
	_, _, _, _ = x, A, D, G
	v = m.G0
	a = v - 16
	m.G0 = a
	if uint32(l2-37) <= 4294967260 {
		goto d
	}
	if l1 < 0 {
		goto e
	}
	d = l1
f:
	j = 1
	if uint32(l2) <= uint32(d) {
		goto g
	}
	e = l3
	f = j
h:
	if 2 <= e {
		goto i
	}
b:
	if f == 0 {
		goto c
	}
	h = d
	i = f
	g = h
	c = i
j:
	t = base.I32_div_s(g, c)
	u = 1
	F = int32(*(*uint16)(unsafe.Add(b, uint32(t<<(uint(u)%32))+uint32(_consts[197]))))
	*(*uint16)(unsafe.Add(b, uint32(a)+14)) = uint16(F)
	G = Fn26695(m, l0, a+14, 0, u)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = base.I32_div_u_s(c, l2)
	if uint32(l2) <= uint32(c) {
		h = g - t*c
		i = I
		g = h
		c = i
		goto j
	}
c:
	m.G0 = a + 16
	return
d:
	w = 63
	*(*uint16)(unsafe.Add(b, uint32(a)+8)) = uint16(w)
	x = Fn26695(m, l0, a+8, 0, 1)
	b = m.M
	y = m.ExcPending
	if y == 0 {
		goto c
	}
a:
	return
e:
	z = 45
	*(*uint16)(unsafe.Add(b, uint32(a)+10)) = uint16(z)
	A = Fn26695(m, l0, a+10, 0, 1)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = 0 - l1
	goto f
g:
	k = l3
	l = j
	n = d
k:
	o = k - 1
	p = l2 * l
	q = base.I32_div_u_s(n, l2)
	if uint32(l2) <= uint32(q) {
		k = o
		l = p
		n = q
		goto k
	}
	e = o
	f = p
	goto h
i:
	r = e + 1
l:
	C = 48
	*(*uint16)(unsafe.Add(b, uint32(a)+12)) = uint16(C)
	D = Fn26695(m, l0, a+12, 0, 1)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	s = r - 1
	if 2 < uint32(s) {
		r = s
		goto l
	}
	goto b
	goto b
}
func Fn27069(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, f, b, g, j, d, t, k, u, e, v, l, w, x, y, n int32
	var c, o, h, p, q, z, A, i, B, C, r, D int32
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < s {
		goto a
	}
	f = 1
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b < 0 {
		e = f
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b <= g {
		l = b
		goto d
	}
	if 1073741823 < g {
		e = f
		goto c
	}
	j = g << 1
	if b < j {
		goto f
	}
	d = b
g:
	if 536870911 < uint32(d) {
		e = f
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = Fn25473(m, t, d<<2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if k != 0 {
		goto h
	}
	e = 7
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	return
a:
	return
d:
	Fn27070(m, l0, l, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < x {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if y <= 0 {
		goto a
	}
	n = 0
	c = n
	o = n
i:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(h+c)))
	if p == 0 {
		i = h
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q == 0 {
		i = h
		goto e
	}
	m.T0[q].(func(*base.Module, int32))(m, p)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = A
e:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn26604(m, c+i, B+c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	r = o + 1
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if r < D {
		c = c + 4
		o = r
		goto i
	}
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = v
	goto d
f:
	d = j
	goto g
b:
	return
}
func Fn27637(m *base.Module, l0 int32, l1 int64, l2 int32) int64 {
	a := m.M
	var A, i, B, C, D, c, j, E, F, k, G, e, l, H, I, n int32
	var J, K, o, b, L, p, q, N, r, s, t, O, f, u, v, P int32
	var w, Q, R, S, T, d int32
	var x, g, y, U, V, W, z, h int64
	A = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	i = *(*int32)(unsafe.Add(a, uint32(A+base.I32_wrap_i64(l1)<<4)))
	if i == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int64)(unsafe.Add(a, uint32(i)+72))
	C = Fn27720(m, B, x, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if C < 0 {
		goto j
	}
	G = m.G0
	e = G - 16
	m.G0 = e
	l = -1
	H = Fn27720(m, c, 26, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H < 0 {
		goto k
	}
	b = Fn27584(m, c, 4, e+10, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if b == 0 {
		d = l
		goto b
	}
	p = 2
	q = 30
l:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if N != 1 {
		goto d
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551613 < uint64(g) {
		goto d
	}
	y = g + 2
	U = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(y) <= uint64(U) {
		goto m
	}
d:
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(r)
	f = r
e:
	u = f&65535 + q
	v = p - 1
	if v != 0 {
		p = v
		q = u
		goto l
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if P == 1 {
		goto n
	}
	w = 0
o:
	if w == 0 {
		goto p
	}
	if b != 0 {
		goto q
	}
r:
	d = u
b:
	m.G0 = e + 16
	if d < 0 {
		h = 0
		goto f
	}
	z = x + base.I64_extend_i32_u(d)
	if 0 <= z {
		h = z
		goto f
	}
	if l2 != 0 {
		goto s
	}
c:
	h = 0
f:
	return h
i:
	if l2 != 0 {
		goto t
	}
u:
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = 20
	goto u
a:
	return 0
j:
	if c == 0 {
		goto v
	}
	j = Fn27692(m, c)
	a = m.M
	if l2 == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = E
	F = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = F
w:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = k
g:
	goto c
v:
	if l2 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 18
	k = 0
	goto w
k:
	if c == 0 {
		goto x
	}
	n = Fn27692(m, c)
	a = m.M
	if l2 == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = J
	K = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = K
y:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = o
h:
	d = l
	goto b
x:
	if l2 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 18
	o = 0
	goto y
m:
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == s {
		f = s
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	O = int32(*(*uint16)(unsafe.Add(a, uint32(t+base.I32_wrap_i64(g)))))
	f = O
	goto e
n:
	V = *(*int64)(unsafe.Add(a, uint32(b)+16))
	W = *(*int64)(unsafe.Add(a, uint32(b)+8))
	w = base.B2i32(V == W)
	goto o
p:
	if l2 != 0 {
		goto z
	}
A:
	if b != 0 {
		goto B
	}
C:
	d = -1
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = 20
	goto A
B:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Q == 1 {
		goto D
	}
E:
	Fn28045(m, b)
	a = m.M
	goto C
D:
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn28045(m, R)
	a = m.M
	goto E
q:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if S == 1 {
		goto F
	}
G:
	Fn28045(m, b)
	a = m.M
	goto r
F:
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn28045(m, T)
	a = m.M
	goto G
s:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 22
	*(*int32)(unsafe.Add(a, uint32(l2))) = 4
	goto c
}
func Fn27766(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, c, e, d, j, k, f, b int32
	var g, h int64
	i = m.G0
	c = i - 32
	m.G0 = c
	switch l1 - 1 {
	case 0:
		b = l1
		goto a
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	default:
	case 6, 7, 8:
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = 28
b:
	b = -1
a:
	m.G0 = c + 32
	return b
f:
	*(*int32)(unsafe.Add(a, _consts[31])) = 58
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2 + 4
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = m.Wasi_snapshot_preview1.Fd_fdstat_set_flags(m, l0, j&4095)
	a = m.M
	f = k & 65535
	if f == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = f
	goto b
d:
	e = Fn27781(m, l0, c+8)
	a = m.M
	if e != 0 {
		goto h
	}
	g = *(*int64)(unsafe.Add(a, uint32(c)+16))
	h = g & 64
	d = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	if g&16386 != 0 {
		goto i
	}
	if h != 0 {
		goto j
	}
	b = d | 134217728
	goto a
c:
	b = 0
	goto a
h:
	*(*int32)(unsafe.Add(a, _consts[31])) = e
	goto b
i:
	if h == 0 {
		b = d | 67108864
		goto a
	}
	b = d | 335544320
	goto a
j:
	b = d | 268435456
	goto a
g:
	b = 0
	goto a
}
func Fn27792(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, b, e, f, g, h, i, p, q, j, r, c int32
	var d, k, l, n int64
	o = m.G0
	b = o - 32
	m.G0 = b
	e = int32(uint32(l2)>>25) & 15
	if uint32(e) <= 10 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, _consts[31])) = 28
	c = -1
a:
	m.G0 = b + 32
	return c
b:
	g = Fn27781(m, l0, b+8)
	a = m.M
	if g != 0 {
		goto e
	}
	h = -1
	i = 4095
	n = *(*int64)(unsafe.Add(a, uint32(b)+24))
	p = Fn28022(m, l1)
	a = m.M
	q = m.Wasi_snapshot_preview1.Path_open(m, l0, int32(uint32(l2^h)>>24)&1, l1, p, int32(uint32(l2)>>12)&i, l&n, n, l2&i, b+4)
	a = m.M
	j = q & 65535
	if j != 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = r
	goto a
g:
	if l2&67108864 != 0 {
		goto h
	}
	d = -4211012
i:
	if l2&268435456 != 0 {
		goto j
	}
	k = d
k:
	l = k
	goto b
c:
	f = int32(1) << (uint(e) % 32)
	if f&1284 != 0 {
		goto g
	}
	if f&18 != 0 {
		l = -4211012
		goto b
	}
	goto d
h:
	d = -4194626
	goto i
j:
	k = d | 4194625
	goto k
e:
	*(*int32)(unsafe.Add(a, _consts[31])) = g
	c = -1
	goto a
f:
	*(*int32)(unsafe.Add(a, _consts[31])) = j
	c = h
	goto a
}
