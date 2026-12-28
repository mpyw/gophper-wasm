//go:build !arm64 && !amd64

package p170

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p169"
	"unsafe"
)

func Fn159(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	l = Fn9852(m, l1, b+12, b+8, b+4)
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
	Fn9645(m, y, l0, z, A, l2)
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
	Fn9645(m, C, l0, l1+16, f, l2)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		goto b
	}
a:
	return
e:
	d = Fn27955(m, e)
	a = m.M
	c = Fn9485(m, d&-8+24)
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
	h = Fn10037(m, c)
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
	Fn9438(m, c)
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
	Fn9645(m, h, l0, s, t, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn164(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, o, p, q, r, c, e, s, f, t, u, v, g int32
	var w, x, y, z, A, B, C, D, d, h, E, i, F, G, H, j int32
	var I, J int32
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn9572(m, l0, 8455922, 13, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = Fn11256(m, o)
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
	Fn9579(m, l0, 8536449, 8, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn9572(m, l0, 8455759, 11, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = Fn11256(m, A)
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
	Fn9579(m, l0, 8515591, 6, b)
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
	Fn9584(m, b, t, u)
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
	Fn9584(m, b, F, G)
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
func Fn474(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn9560(m, g, 9066105, b)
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
	p = Fn15609(m, d)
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
	c = Fn15594(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	u = Fn15587(m, c, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u <= 0 {
		goto c
	}
	w = Fn15618(m, c, r, s)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if 0 < w {
		goto f
	}
c:
	Fn441(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15598(m, c)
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
	Fn9533(m, 1, 8749985, 0)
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
	A = Fn528(m, d, c, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15598(m, c)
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
func Fn475(m *base.Module, l0 int32, l1 int32) {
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
	l = Fn9560(m, k, 8701577, b)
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
	c = Fn526(m, t, f, 9355702, f, 2)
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
	d = Fn526(m, v, g, h, h, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i = Fn528(m, c, d, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn15598(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15598(m, d)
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
	Fn8924(m, e, 8192, 8409268, e)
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
	Fn9533(m, 3, 9211118, 0)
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
	Fn15598(m, c)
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
func Fn782(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	d = Fn9502(m, b, 1, e, 24)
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
	Fn9438(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
e:
	return 0
b:
	c = Fn9497(m, e&-8+24)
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
func Fn802(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, f, j, s, t, g, k, u, v, w, x, e, l, n, h, o int32
	var c, y, z, A, B, i, C, D, E, F, p, G, H, q, I, J int32
	var K, L, N, d, O, P, Q, R, S, T, b int32
	_, _, _, _, _ = u, G, I, K, S
	r = m.G0
	f = r - 16
	m.G0 = f
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = Fn761(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		goto i
	}
	w = Fn764(m, j, l1)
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
	S = Fn13278(m, j)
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
	u = Fn9095(m, 8762997, 21, 1, 0)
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
	K = Fn9095(m, 8762997, 21, 1, 0)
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
	I = Fn9095(m, 8790845, 25, q, q)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto g
r:
	p = 1
	G = Fn9095(m, 8627999, 22, p, p)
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
func Fn1047(m *base.Module, l0 int32, l1 int32) {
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
	b = *(*int32)(unsafe.Add(a, _consts[6]))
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
	Fn9525(m, u, v, x, y, w)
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
	Fn9524(m, A, A)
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
	Fn11516(m, j)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto i
m:
	ae = *(*int32)(unsafe.Add(a, _consts[6]))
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
	Fn981(m, K, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i-56)))
	aa = *(*int32)(unsafe.Add(a, uint32(K)))
	ab = Fn21643(m, Z, aa)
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
func Fn1202(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, b, F, G, H, d, c, I, J, o, K, L, N, p, q, r int32
	var e, f, s, O, t, P, u, g, v, h, Q, w, x, y, i, j int32
	var z, R, A, S, B, k, C, l, T, U, V, n, D int32
	E = m.G0
	b = E - 16
	m.G0 = b
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	G = Fn9560(m, F, 9039558, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto f
	}
	if G != -1 {
		goto g
	}
h:
	m.G0 = b + 16
	return
f:
	return
g:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch I {
	case 0:
		goto b
	default:
	case 3:
		goto i
	}
a:
	n = 0
c:
	if n != 0 {
		goto j
	}
	D = 2
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	goto h
b:
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if p == 3 {
		goto l
	}
	w = p
m:
	if w != 4 {
		goto a
	}
	x = d + 16
	y = 8806268
	if x == y {
		goto n
	}
	i = x
	j = y
	z = 4
o:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[7]))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[7]))))
	if A == B {
		goto p
	}
	l = A - B
d:
	if l != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if T != 3 {
		goto a
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c+18))))
	if U^11825|(V^48) != 0 {
		goto a
	}
	n = 1
	goto c
i:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	o = c + 18
	K = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if J^11825|(K^48) == 0 {
		goto b
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if L^11826|(N^48) != 0 {
		goto a
	}
	goto b
l:
	q = d + 16
	r = 9080250
	if q == r {
		goto q
	}
	e = q
	f = r
	s = 3
r:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[7]))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[7]))))
	if t == u {
		goto s
	}
	h = t - u
e:
	if h == 0 {
		n = 1
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	w = Q
	goto m
q:
	h = 0
	goto e
t:
	h = 0
	goto e
s:
	g = 1
	v = s - g
	if v != 0 {
		e = e + g
		f = f + g
		s = v
		goto r
	}
	goto t
n:
	l = 0
	goto d
u:
	l = 0
	goto d
p:
	k = 1
	C = z - k
	if C != 0 {
		i = i + k
		j = j + k
		z = C
		goto o
	}
	goto u
j:
	D = 3
	goto k
}
func Fn1218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	V = 8527451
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
	aq = Fn1562(m, l1, l2, l3)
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
	ao = Fn12483(m, l1, l2, 0)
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
	F = 9157050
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
	w = Fn12621(m, l2, G)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	U = Fn12479(m, l1, w)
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
	ak = Fn12483(m, l1, c, aj)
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
	ah = *(*int32)(unsafe.Add(a, _consts[8]))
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
func Fn1533(m *base.Module, l0 int32) {
	b := m.M
	var c, a, d, e, f, g, h, i, j, k, l, n int32
	c = m.G0
	a = c - 128
	m.G0 = a
	Fn7596(m)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+116)) = 8928772
	*(*int32)(unsafe.Add(b, uint32(a)+112)) = 9080212
	Fn7598(m, 2, a+112)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+100)) = 9158767
	*(*int32)(unsafe.Add(b, uint32(a)+96)) = 8670901
	Fn7598(m, 2, a+96)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+84)) = 9182600
	*(*int32)(unsafe.Add(b, uint32(a)+80)) = 8670684
	Fn7598(m, 2, a+80)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = 8928772
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = 8447574
	Fn7598(m, 2, a - -64)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = 8928772
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = 8447286
	Fn7598(m, 2, a+48)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = 8928772
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = 8447253
	Fn7598(m, 2, a+32)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = 8928772
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 8447461
	Fn7598(m, 2, a+16)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 8928772
	*(*int32)(unsafe.Add(b, uint32(a))) = 8447602
	Fn7598(m, 2, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn7599(m)
	b = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = a + 128
		return
	}
a:
	return
}
func Fn1858(m *base.Module, l0 int32, l1 int32) {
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
	b = *(*int32)(unsafe.Add(a, _consts[9]))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 8 {
		goto g
	}
	k = b
h:
	if k != 0 {
		goto i
	}
	Fn9525(m, 9, 1, 0, 18, e)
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
	Fn9524(m, n, n)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = 0
	Fn9525(m, 1, d, d, d, d)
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
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[10]))) = w
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
j:
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = O
	goto e
i:
	L = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Fn9525(m, 3, 1, L+16, 0, e)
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
	I = Fn9548(m, l, c+12, 2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto j
	}
	v = 0
	Fn9525(m, 9, 2, v, v, l)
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
	F = *(*int32)(unsafe.Add(a, _consts[9]))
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
	b = *(*int32)(unsafe.Add(a, _consts[9]))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 8 {
		goto g
	}
	k = b
h:
	if k != 0 {
		goto i
	}
	Fn9525(m, 9, 1, 0, 18, e)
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
	Fn9524(m, n, n)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = 0
	Fn9525(m, 1, d, d, d, d)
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
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[11]))) = w
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
j:
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = O
	goto e
i:
	L = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Fn9525(m, 3, 1, L+16, 0, e)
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
	I = Fn9548(m, l, c+12, 2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto j
	}
	v = 0
	Fn9525(m, 9, 2, v, v, l)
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
	F = *(*int32)(unsafe.Add(a, _consts[9]))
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
func Fn1893(m *base.Module, l0 int32) int32 {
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
	f = Fn9493(m, 1, 32)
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
		t = 8710061
	}
x:
	b = t
a:
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	Fn9532(m, 2, 8681153, e)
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
	d = Fn9493(m, 1, 8228)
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
	A = Fn27955(m, j)
	a = m.M
	if z != A {
		goto A
	}
	g = 0
	l = Fn9264(m, j, 8989422, 8, g, g)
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
	w = *(*int32)(unsafe.Add(a, _consts[12]))
	x = *(*int32)(unsafe.Add(a, _consts[13]))
	h = Fn11504(m, l0, 8701267, w, x)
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
	Fn9532(m, 2, 8540704, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	c = k
	goto c
v:
	t = 8704188
	goto x
j:
	b = 8779819
	goto a
i:
	b = 8799752
	goto a
q:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	b = 8493834
	goto a
u:
	b = 8894789
	goto a
t:
	b = 8890053
	goto a
n:
	b = 8414624
	goto a
s:
	b = 8837936
	goto a
r:
	b = 8838188
	goto a
p:
	b = 8868385
	goto a
m:
	b = 8757634
	goto a
l:
	b = 8493975
	goto a
k:
	b = 8459706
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
func Fn2014(m *base.Module, l0 float64, l1 float64) float64 {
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
func Fn2352(m *base.Module, l0 int32, l1 int32) {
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
	l = Fn9560(m, k, 9030133, c+-48)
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
	Fn8924(m, 0, g, 8518105, b)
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
	i = Fn2337(m, h+16, r, c+-24, s, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn2340(m, i, v, w)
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
	Fn9438(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = j
	goto b
}
func Fn2363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn26910(m, l, n, b+12, l2, l3, -1, l4)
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
	c = Fn9488(m, q+1, 2, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = g
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn26910(m, c, s+1, g, l2, l3, -1, l4)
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
	Fn9438(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto a
g:
	Fn9438(m, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = x
	goto h
}
func Fn2494(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, w, x, y, g, z, h, A, c, f, i, B, j, k, C, l int32
	var n, o, p, D, E, d, e, q, r, F, s, G, t, H, u, I int32
	var v, J, K, L, N int32
	b = 0
	w = m.G0
	m.G0 = w - 32
	x = m.G0
	if x < b {
		goto d
	}
	Fn2371(m, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != g {
		goto e
	}
	c = l0 + 48
	f = 0
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if i == 8 {
		goto f
	}
	switch i - 1 {
	case 0:
		d = f
		e = b
		goto b
	default:
	case 5:
		goto g
	}
	j = 1
	k = Fn9542(m, c, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if k != 0 {
		d = f
		e = k
		goto b
	}
	l = 9
	n = c
	o = j
	p = 35
h:
	Fn9525(m, l, o, 0, p, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	N = m.G0
	m.G0 = N + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = q - 32
	Fn2371(m, r)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	s = q - 24
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if G == 0 {
		goto i
	}
	u = Fn2559(m, d, e, r, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if u == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(s)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+92))
	m.T0[K].(func(*base.Module, int32, int32))(m, v, u)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
f:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	d = E
	e = b
	goto b
e:
	h = 1
	Fn9524(m, h, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = g
	n = b
	o = b
	p = 0
	goto h
g:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	d = f
	e = B
	goto b
i:
	t = 0
	Fn11869(m, t, 8597651, t)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
}
func Fn2676(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, r, b, s, t, u, v, i, w, x, y, j, z, e, k, A int32
	var B, C, f, D, E, F, l, n, o, p, g, c, d, G, q, H int32
	h = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	Fn2371(m, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	v = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if u == 8 {
		goto e
	}
	i = 0
f:
	w = Fn9561(m, t, i, 9067766, b)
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
	Fn2371(m, j-32)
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
	g = 9355702
i:
	c = Fn27955(m, g)
	a = m.M
	d = Fn9485(m, c&-8+24)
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
	Fn11869(m, k, 8597791, k)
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
		o = 9355702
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
	n = 9355702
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
func Fn2701(m *base.Module, l0 int32) int32 {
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
	q = *(*int32)(unsafe.Add(a, _consts[15]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+252))
	b = m.T0[r].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn11599(m, b, l0)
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
	Fn11869(m, l, 8585980, l)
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
	Fn11869(m, g, 8585950, g)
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
func Fn3057(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, z, b, A, B, h, f, i, C, l, D, E, F, n, G, H int32
	var j, d, I, J, K, o, L, N, p, q, g, r, s, O, P, t int32
	var u, k, Q, e, v, R, S, T, w, x, U, V, W, X, Y, Z int32
	var y int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b = Fn3028(m, z)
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
	n = Fn3111(m, l1, b+8, F)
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
	H = 20857216
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(j+d-1))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[16]))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[16]))))
	L = *(*int32)(unsafe.Add(a, _consts[17]))
	N = base.I32_rem_u_s(J*(o*o)+d, L)
	p = N << 4
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[18])))
	if q == 0 {
		goto b
	}
	g = p + 20857232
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
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[19])))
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
	V = Fn3107(m, l0, l1, e+20, 2141, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto q
	}
	Fn3067(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	y = w
	goto g
k:
	O = Fn3001(m, r, j, d)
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
func Fn3256(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3257(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	d = 25332112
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
	d = 25251488
	e = -16426
	goto b
g:
	d = 25249584
	e = -322
	goto b
e:
	d = 25261632
	e = -39936
	goto b
}
func Fn3411(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, l, g, j, d, n, e, o, p, h, k, f, q, i, r int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if l == 45 {
		goto b
	}
	if uint32(c) < uint32(b+2) {
		goto c
	}
	i = b
d:
	r = 11553
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2554
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = i + 2
	return l1
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
b:
	if uint32(c) < uint32(b+3) {
		goto g
	}
	e = b
h:
	o = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(o)
	p = int32(*(*uint16)(unsafe.Add(a, _consts[21])))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = e + 3
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2560
	return l1 + 1
g:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	j = c - g + 4099
	d = Fn3530(m, g, j)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = d
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = d + j
	e = d + (b - g)
	goto h
a:
	return 0
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	k = c - h + 4098
	f = Fn3530(m, h, k)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = f
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = f + k
	i = f + (b - h)
	goto d
}
func Fn3472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b = Fn3118(m, s)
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
	Fn3137(m, l1, b)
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
	f = Fn2981(m, B, 8)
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
func Fn3544(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var e, p, f, q, r, s, t, u, v, w, x, i, g, h, a, y int32
	var z, A, j, B, C, k, c, l, D, n, o, d int32
	e = 0
	p = m.G0
	f = p - 16
	m.G0 = f
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = l0
	if l2&4 != 0 {
		goto g
	}
	if uint32(l1) < 4 {
		goto d
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)))
	if u|32 != 120 {
		goto d
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if v|32 != 110 {
		goto d
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if w != 45 {
		goto d
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if x != 45 {
		goto d
	}
	d = e
b:
	m.G0 = f + 16
	return d
e:
	d = 1
	goto b
d:
	i = l1 << 2
	if i == 0 {
		goto e
	}
	g = l0
h:
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = g + 4
	h = 0
	a = *(*int32)(unsafe.Add(b, uint32(g)))
	if a == 46 {
		d = h
		goto b
	}
	if 1114110 < uint32(a) {
		c = 21196560
		goto a
	}
	if uint32(a) <= 210041 {
		goto i
	}
	if uint32(a) < 917505 {
		goto c
	}
	if uint32(a) <= 983040 {
		goto j
	}
	if uint32(a) < 1048573 {
		goto c
	}
	k = 21196784
	if uint32(a) < 1048577 {
		c = k
		goto a
	}
	if uint32(a) < 1114109 {
		goto c
	}
	if a != 1114110 {
		c = k
		goto a
	}
c:
	c = 21196560
a:
	l = int32(*(*uint16)(unsafe.Add(b, uint32(c)+2)))
	if l != 0 {
		goto k
	}
	n = 2
l:
	switch n&255 - 1 {
	case 0:
		goto m
	default:
		d = h
		goto b
	case 4:
		goto f
	}
g:
	if 5 <= uint32(l1) {
		goto n
	}
	if l1 == 0 {
		goto e
	}
o:
	s = *(*int32)(unsafe.Add(b, uint32(l0)))
	if s == 45 {
		d = e
		goto b
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0+l1<<2-4)))
	if t != 45 {
		goto d
	}
	d = e
	goto b
n:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if q == 45 {
		d = e
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if r != 45 {
		goto o
	}
	d = e
	goto b
f:
	o = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if uint32(o) < uint32(l0+i) {
		g = o
		goto h
	}
	goto e
m:
	if l2&32 != 0 {
		d = h
		goto b
	}
	goto f
i:
	if uint32(a) <= 83526 {
		goto p
	}
	if uint32(a) < 90368 {
		goto c
	}
	if uint32(a) <= 101874 {
		goto q
	}
	if uint32(a) < 110576 {
		goto c
	}
	j = 2
	B = *(*int32)(unsafe.Add(b, uint32(a<<(uint(j)%32))+uint32(_consts[22])))
	c = B<<(uint(j)%32) + 21196560
	goto a
p:
	if uint32(a) <= 57344 {
		goto r
	}
	if uint32(a) < 63743 {
		goto c
	}
	z = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[23]))))
	c = z<<2 + 21196560
	goto a
r:
	y = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[24]))))
	c = y<<2 + 21196560
	goto a
q:
	A = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[25]))))
	c = A<<2 + 21196560
	goto a
j:
	if uint32(a) <= 917999 {
		goto s
	}
	if a != 983040 {
		goto c
	}
	c = 21196784
	goto a
s:
	C = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[26]))))
	c = C<<2 + 21196560
	goto a
k:
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l<<2)+uint32(_consts[27]))))
	n = D
	goto l
}
func Fn3547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, d, e, f, c, t, u, k, l, n, v, b, w, x, o int32
	var g, y, p, q, z, r, A, s, B, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[28])))
	j = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[29])))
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
	z = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[29])))
	r = z + l1
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[29]))) = r + 1
	A = 46
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(A)
	s = 0
	B = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[29])))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(s)
	h = s
a:
	return h
d:
	d = 2
	e = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[30])))
	f = l1 + (i-e)<<(uint(d)%32) + 6
	if l2 == e {
		goto j
	}
	n = Fn3530(m, e, f)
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
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[28]))) = b + f
	w = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[30]))) = b
	x = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[29])))
	o = b + (x - w)
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[29]))) = o
	g = o
	goto e
j:
	c = Fn3529(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if c == 0 {
		h = d
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[29])))
	k = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[30])))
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
	y = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[29])))
	p = y + 4
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[29]))) = p
	q = p
	goto g
h:
	base.MemoryCopy(m, q, l0, l1)
	goto i
}
func Fn3582(m *base.Module, l0 int32, l1 int32) int32 {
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
	aY = Fn8205(m, 9006304, 1, l1)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto b
	}
	if aY != 0 {
		o = aY
		goto a
	}
	aZ = Fn3583(m, l0+4, l1)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto b
	}
	if aZ != 0 {
		o = aZ
		goto a
	}
	b8 = Fn8205(m, 9006167, 1, l1)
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
	b4 = Fn8205(m, b, aX-b, l1)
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
	bA = Fn8205(m, by, bz, l1)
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
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(G-a5*a4))+uint32(_consts[31]))))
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
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(cb))+uint32(_consts[31]))))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(bG)
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(H-a7*Z))+uint32(_consts[31]))))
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
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(I-bd*bc))+uint32(_consts[31]))))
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
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(ce))+uint32(_consts[31]))))
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(bN)
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(J-bf*ac))+uint32(_consts[31]))))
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
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(K-bl*bk))+uint32(_consts[31]))))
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
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(ch))+uint32(_consts[31]))))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(bU)
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(L-bn*af))+uint32(_consts[31]))))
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
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(N-bt*bs))+uint32(_consts[31]))))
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
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(ck))+uint32(_consts[31]))))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(b1)
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(O-bv*ai))+uint32(_consts[31]))))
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
func Fn3603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn3883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn3954(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, i, j, k, f, l, n, o, d, e, p, q, r, s, t int32
	var u, v, w, g, x, y, z, h, A, B, C, D int32
	c = m.G0
	b = c + -64
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	k = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + -4
	if j == 8 {
		goto c
	}
	f = 0
d:
	l = Fn9561(m, i, f, 9067766, c+-16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	e = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if e == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(s) <= 1 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(w)))
	if g == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	A = *(*int32)(unsafe.Add(a, uint32(h)+856))
	B = *(*int32)(unsafe.Add(a, uint32(A)+68))
	C = m.T0[B].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
b:
	m.G0 = b - -64
	return
c:
	f = l0 + 16
	goto d
a:
	return
e:
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	Fn11869(m, 0, 8914978, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
f:
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	Fn11869(m, 0, 8893983, c+-48)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
g:
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	Fn11869(m, 0, 8893983, c+-32)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3966(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, i, j, k, f, l, n, o, d, e, p, q, r, s, t int32
	var u, v, w, g, x, y, z, h, A, B, C, D int32
	c = m.G0
	b = c + -64
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	k = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + -4
	if j == 8 {
		goto c
	}
	f = 0
d:
	l = Fn9561(m, i, f, 9067766, c+-16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	e = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if e == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(s) <= 1 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(w)))
	if g == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	A = *(*int32)(unsafe.Add(a, uint32(h)+856))
	B = *(*int32)(unsafe.Add(a, uint32(A)+132))
	C = m.T0[B].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
b:
	m.G0 = b - -64
	return
c:
	f = l0 + 16
	goto d
a:
	return
e:
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	Fn11869(m, 0, 8914978, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
f:
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	Fn11869(m, 0, 8893983, c+-48)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
g:
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	Fn11869(m, 0, 8893983, c+-32)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3973(m *base.Module, l0 int32, l1 int32) {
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
	l = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + -4
	if k == 8 {
		goto c
	}
	g = f
d:
	n = Fn9561(m, j, g, 9067766, c+-16)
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
	Fn11869(m, 0, 8914978, b)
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
	Fn11869(m, 0, 8893983, c+-48)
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
	Fn11869(m, 0, 8893983, c+-32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3975(m *base.Module, l0 int32, l1 int32) {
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
	l = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + -4
	if k == 8 {
		goto c
	}
	g = f
d:
	n = Fn9561(m, j, g, 9067766, c+-16)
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
	Fn11869(m, 0, 8914978, b)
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
	Fn11869(m, 0, 8893983, c+-48)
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
	Fn11869(m, 0, 8893983, c+-32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4020(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, i, j, k, f, l, n, o, d, e, p, q, r, s, t int32
	var u, v, w, g, x, y, z, h, A, B, C int32
	var D int64
	c = m.G0
	b = c + -64
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	k = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + -4
	if j == 8 {
		goto c
	}
	f = 0
d:
	l = Fn9561(m, i, f, 9067766, c+-16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	e = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if e == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(s) <= 1 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(w)))
	if g == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	A = *(*int32)(unsafe.Add(a, uint32(h)+856))
	B = *(*int32)(unsafe.Add(a, uint32(A)+80))
	D = m.T0[B].(func(*base.Module, int32) int64)(m, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(D)
b:
	m.G0 = b - -64
	return
c:
	f = l0 + 16
	goto d
a:
	return
e:
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	Fn11869(m, 0, 8914978, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
f:
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	Fn11869(m, 0, 8893983, c+-48)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
g:
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	Fn11869(m, 0, 8893983, c+-32)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4023(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, i, j, k, f, l, n, o, d, e, p, q, r, s, t int32
	var u, v, w, g, x, y, z, h, A, B, C, D int32
	c = m.G0
	b = c + -64
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	k = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + -4
	if j == 8 {
		goto c
	}
	f = 0
d:
	l = Fn9561(m, i, f, 9067766, c+-16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	e = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if e == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(s) <= 1 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(w)))
	if g == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	A = *(*int32)(unsafe.Add(a, uint32(h)+856))
	B = *(*int32)(unsafe.Add(a, uint32(A)+128))
	C = m.T0[B].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
b:
	m.G0 = b - -64
	return
c:
	f = l0 + 16
	goto d
a:
	return
e:
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	Fn11869(m, 0, 8914978, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
f:
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	Fn11869(m, 0, 8893983, c+-48)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
g:
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	Fn11869(m, 0, 8893983, c+-32)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4050(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var I, g, J, K, u, L, l, v, N, O, c, d, w, x, P, y int32
	var h, e, Q, z, R, n, o, A, B, C, i, D, j, E, S, p int32
	var F, T, U, V, b, W, X, f, q, Y, r, Z, G, aa, s, t int32
	var k, H, ab, ac, ad, ae int32
	I = m.G0
	g = I - 16
	m.G0 = g
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+24))
	u = Fn11256(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if v != 0 {
		goto f
	}
g:
	Fn11796(m, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
h:
	m.G0 = g + 16
	return
a:
	return
i:
	ac = *(*int32)(unsafe.Add(a, uint32(p)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	Fn11869(m, 0, 8914978, g)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto h
f:
	N = *(*int32)(unsafe.Add(a, uint32(l)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l)+16))
	c = l0
	d = O
	w = v
j:
	x = 8
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d+x))))
	if P != x {
		k = c
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	h = *(*int32)(unsafe.Add(a, uint32(y)+16))
	e = *(*int32)(unsafe.Add(a, _consts[32]))
	if h != e {
		goto k
	}
	p = y
l:
	F = *(*int32)(unsafe.Add(a, uint32(p-8)))
	if F == 0 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if U != V {
		k = c
		goto b
	}
	b = Fn11300(m, u, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if b != 0 {
		goto m
	}
n:
	k = c + 4
b:
	H = w - 1
	if H != 0 {
		c = k
		d = d + (N<<1&8 ^ 24)
		w = H
		goto j
	}
	goto g
k:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if Q&1 != 0 {
		goto o
	}
	C = h
p:
	i = *(*int32)(unsafe.Add(a, uint32(C)+8))
	D = base.B2i32(i == e)
	if i == e {
		j = D
		goto c
	}
	if i != 0 {
		C = i
		goto p
	}
	j = D
c:
	E = j
q:
	if E == 0 {
		k = c
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	p = S
	goto l
o:
	z = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if z == 0 {
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)+288))
	n = R
	o = z - 1
s:
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	B = base.B2i32(A == e)
	if A == e {
		j = B
		goto c
	}
	if o != 0 {
		n = n + 4
		o = o - 1
		goto s
	}
	j = B
	goto c
r:
	E = 0
	goto q
m:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if X == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if Y != 10 {
		goto t
	}
	if q != 1 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	G = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if G&65280 == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	s = aa
	t = r
e:
	*(*int32)(unsafe.Add(a, uint32(t))) = s + 1
d:
	goto n
t:
	s = q
	t = f
	goto e
u:
	s = q
	t = f
	goto e
}
func Fn4150(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, e, i, c, f, d, j, g, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A int32
	_, _, _, _, _ = n, q, t, w, z
	h = m.G0
	b = h - 112
	m.G0 = b
	e = b + 8
	base.MemoryCopy(m, e, int32(25486908), int32(104))
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	i = m.G0
	c = i - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, _consts[33]))
	if f != 0 {
		goto b
	}
c:
	m.G0 = c + 16
	Fn11514(m, 25639772, b+8)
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
	Fn11178(m, d+8, 2, b)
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
	n = 25639760
	o = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = o | 1
	goto e
f:
	q = 25639760
	r = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = r | 2
	goto g
h:
	t = 25639760
	u = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = u | 4
	goto i
j:
	w = 25639760
	x = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = x | 8
	goto k
l:
	z = 25639760
	A = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = A | 16
	goto m
}
func Fn4245(m *base.Module) int32 {
	a := m.M
	var r, b, s, d, t, u, v, e, f, g, h, i, w, x, y, z int32
	var A, B, C, D, E, F, j, k, l, n, o, G, H, I, J, K int32
	var L, c int32
	var p, q int64
	r = m.G0
	b = r - 96
	m.G0 = b
	s = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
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
	t = *(*int32)(unsafe.Add(a, _consts[36]))
	u = Fn12022(m, t, 8, b+48)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u == -1 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[40]))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+89)))
	if C == 1 {
		goto d
	}
	L = 1
	*(*uint8)(unsafe.Add(a, _consts[35])) = uint8(L)
	c = 0
a:
	m.G0 = b + 96
	return c
b:
	return 0
c:
	e = *(*int32)(unsafe.Add(a, _consts[37]))
	f = *(*int32)(unsafe.Add(a, _consts[38]))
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
	w = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[39]))))
	x = *(*int32)(unsafe.Add(a, uint32(h)+20))
	y = Fn27816(m, w+24457136, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	z = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	Fn4139(m, 4, 9241902, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	c = d
	goto a
e:
	g = 25709480
	*(*int32)(unsafe.Add(a, _consts[38])) = g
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
	D = *(*int32)(unsafe.Add(a, _consts[36]))
	E = Fn12022(m, D, 8, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E != -1 {
		c = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[37]))
	k = *(*int32)(unsafe.Add(a, _consts[38]))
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
	G = int32(*(*uint16)(unsafe.Add(a, uint32(o<<1)+uint32(_consts[39]))))
	H = *(*int32)(unsafe.Add(a, uint32(n)+20))
	I = Fn27816(m, G+24457136, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	Fn4139(m, 4, 9241857, b+16)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	c = d
	goto a
i:
	l = 25709480
	*(*int32)(unsafe.Add(a, _consts[38])) = l
	n = l
	goto j
k:
	o = j
	goto l
}
func Fn4283(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, T, U, V, W, d, z, A, X, b, B, Y, Z, j, k int32
	var aa, C, l, D, e, f, ab, E, ac, ad, F, n, G, o, p, H int32
	var ae, af, I, g, J, K, ag, c, L, ah, ai, q, r, aj, N, s int32
	var O, h, i, ak, P, al, am, Q, t, R, u, v, S, an, ao, ap int32
	var w, aq int32
	_, _ = Y, ah
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if y == x {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, _consts[41]))
	U = Fn11251(m, T, y)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto i
	}
	if U != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 9290852
	w = l1 + 8
d:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aq + 16
	return -1
c:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	if W != 0 {
		goto j
	}
k:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+276))
	if af == 0 {
		goto l
	}
	I = 0
	g = I
	J = I
m:
	K = *(*int32)(unsafe.Add(a, _consts[41]))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+292))
	c = *(*int32)(unsafe.Add(a, uint32(ag+g+4)))
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if L == 0 {
		goto n
	}
	q = L
o:
	r = *(*int32)(unsafe.Add(a, uint32(K)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = *(*int32)(unsafe.Add(a, uint32(r+(aj|q)<<2)))
	if N == -1 {
		goto p
	}
	s = N + r
	O = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if O == c {
		u = s
		goto e
	}
	h = s
	i = O
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ak != q {
		goto a
	}
	if i == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)+12))
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if P != al {
		goto a
	}
	am = Fn27942(m, i+16, c+16, P)
	a = m.M
	if am == 0 {
		u = h
		goto e
	}
a:
	Q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if Q == -1 {
		goto r
	}
	t = Q + r
	R = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if R != c {
		h = t
		i = R
		goto q
	}
	u = t
e:
	v = u
f:
	if v == 0 {
		goto s
	}
	S = J + 1
	an = *(*int32)(unsafe.Add(a, uint32(l1)+276))
	if uint32(S) < uint32(an) {
		g = g + 8
		J = S
		goto m
	}
	return 0
i:
	return 0
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 9293067
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	w = ap + d
	goto d
j:
	d = 0
	z = x
u:
	A = *(*int32)(unsafe.Add(a, _consts[41]))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	b = *(*int32)(unsafe.Add(a, uint32(X+d+4)))
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if B == 0 {
		goto v
	}
	j = B
w:
	k = *(*int32)(unsafe.Add(a, uint32(A)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = *(*int32)(unsafe.Add(a, uint32(k+(aa|j)<<2)))
	if C == -1 {
		goto x
	}
	l = C + k
	D = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if D == b {
		o = l
		goto g
	}
	e = l
	f = D
y:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ab != j {
		goto b
	}
	if f == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if E != ac {
		goto b
	}
	ad = Fn27942(m, f+16, b+16, E)
	a = m.M
	if ad == 0 {
		o = e
		goto g
	}
b:
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if F == -1 {
		goto z
	}
	n = F + k
	G = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if G != b {
		e = n
		f = G
		goto y
	}
	o = n
g:
	p = o
h:
	if p == 0 {
		goto t
	}
	H = z + 1
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	if uint32(H) < uint32(ae) {
		d = d + 8
		z = H
		goto u
	}
	goto k
v:
	Y = Fn11765(m, b)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = Z
	goto w
x:
	p = 0
	goto h
z:
	p = 0
	goto h
l:
	return 0
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 9290891
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+292))
	w = ao + g
	goto d
n:
	ah = Fn11765(m, c)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = ai
	goto o
p:
	v = 0
	goto f
r:
	v = 0
	goto f
}
func Fn4294(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, c, g, h, i, j, k, l int32
	d = m.G0
	b = d - 80
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = 52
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
	Fn9523(m)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto f
	}
b:
	return
e:
	Fn8929(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	goto a
d:
	c = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[42])) = c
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
	Fn8924(m, 0, 2, 8954859, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Fn8924(m, 0, 2, 8779704, b - -64)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	Fn8924(m, 0, 2, 8903846, b+48)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	Fn8924(m, 0, 2, 8397107, b+32)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	Fn8924(m, 0, 2, 8543583, b+16)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn4365(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, C, b, D, E, F, G, H, s, I, J, K, L, N, O, P int32
	var e, h, f, Q, i, j, d, t, k, u, l, v, n, w, x, y int32
	var o, R, z, p, A, B, g, S, c, T, U, V, W, X, Y, q int32
	_, _, _ = N, U, W
	r = 0
	C = m.G0
	b = C - 48
	m.G0 = b
	D = Fn4367(m, l0, l1, l2)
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
	Fn4368(m, l0, b+24, s, s)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn4368(m, l0, b+8, 1, 0)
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
	Fn11638(m, b+24)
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
	U = Fn11302(m, l3, T, b+8)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
e:
	Fn11796(m, b+24)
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
	Fn4326(m, G, l0, 9209277, 9216489)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	q = r
	goto d
g:
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = Fn11302(m, l3, L, b+8)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto e
c:
	W = Fn11285(m, l3, e, b+8)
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
func Fn4615(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, o, A, c, B, d, b, C, i, e, D, p, E, j, k, q int32
	var r, s, f, t, g, u, F, l, v, w, G, H, n, I, J, K int32
	var h, L, x, N, O, y int32
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != 1 {
		goto d
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[43]))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C == 8 {
		goto e
	}
	n = b
f:
	if n == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Fn9525(m, 3, 1, J+16, 0, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return
d:
	o = 1
	Fn9524(m, o, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = 0
	Fn9525(m, 1, c, c, c, c)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		return
	}
a:
	return
h:
	h = Fn27119(m, v)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if h == 0 {
		goto i
	}
	if h < 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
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
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if D&1 != 0 {
		goto k
	}
	s = e
l:
	f = *(*int32)(unsafe.Add(a, uint32(s)+8))
	t = base.B2i32(f == b)
	if f == b {
		g = t
		goto b
	}
	if f != 0 {
		s = f
		goto l
	}
	g = t
b:
	u = g
m:
	if u == 0 {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	l = F
c:
	v = *(*int32)(unsafe.Add(a, uint32(l-12)))
	if v != 0 {
		goto h
	}
	w = 0
	Fn11869(m, w, 8915411, w)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return
n:
	H = *(*int32)(unsafe.Add(a, _consts[43]))
	n = H
	goto f
k:
	p = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if p == 0 {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+288))
	j = E
	k = p - 1
p:
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	r = base.B2i32(q == b)
	if q == b {
		g = r
		goto b
	}
	if k != 0 {
		j = j + 4
		k = k - 1
		goto p
	}
	g = r
	goto b
o:
	u = 0
	goto m
g:
	Fn9525(m, 9, 1, 0, 18, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
j:
	x = Fn11709(m, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	O = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if O&64 != 0 {
		goto q
	}
	y = 262
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	return
q:
	y = 6
	goto r
}
func Fn4680(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, n, y, c, z, d, b, A, B, e, C, o, D, h, i, p int32
	var q, r, f, s, g, t, E, j, F, G, H, k, I, J, u, K int32
	var L, l, N, v, w, O, P, Q, R int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != 2 {
		goto e
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[44]))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 8 {
		goto f
	}
	j = b
g:
	if j == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Fn9525(m, 3, 1, G+16, 0, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return
e:
	n = 2
	Fn9524(m, n, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = 0
	Fn9525(m, 1, c, c, c, c)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		return
	}
a:
	return
b:
	k = l0 - -64
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if I == 6 {
		goto i
	}
	u = Fn9542(m, k, 2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if u != 0 {
		l = u
		goto d
	}
	Fn9525(m, 9, 2, 0, 4, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return
f:
	if b == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	e = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if e == b {
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if C&1 != 0 {
		goto j
	}
	r = e
k:
	f = *(*int32)(unsafe.Add(a, uint32(r)+8))
	s = base.B2i32(f == b)
	if f == b {
		g = s
		goto c
	}
	if f != 0 {
		r = f
		goto k
	}
	g = s
c:
	t = g
l:
	if t != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[44]))
	j = E
	goto g
j:
	o = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if o == 0 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+288))
	h = D
	i = o - 1
n:
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	q = base.B2i32(p == b)
	if p == b {
		g = q
		goto c
	}
	if i != 0 {
		h = h + 4
		i = i - 1
		goto n
	}
	g = q
	goto c
m:
	t = 0
	goto l
h:
	Fn9525(m, 9, 1, 0, 18, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return
d:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(N-16)))
	if v == 0 {
		goto o
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Q = Fn27107(m, v, l+16, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q
	return
i:
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	l = J
	goto d
o:
	w = 0
	Fn11869(m, w, 8915501, w)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return
}
func Fn4764(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, l, b, n, o, p, f, q, r, c, s, g, t, u, d, v int32
	var w, h, x, y, z, i, A, B, j, C, k, D int32
	_, _, _ = t, x, A
	e = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	o = Fn9560(m, n, 9286871, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(f)+20))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	c = *(*int32)(unsafe.Add(a, uint32(f-r)))
	if c == 0 {
		goto d
	}
	d = int32(*(*uint16)(unsafe.Add(a, uint32(c)+228)))
	v = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if v != 1 {
		goto c
	}
	if d&128 != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[47]))
	h = 0
	x = Fn10001(m, w, h, 8402261, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
d:
	s = *(*int32)(unsafe.Add(a, _consts[45]))
	g = 0
	t = Fn10001(m, s, g, 8490495, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
c:
	if d&32 != 0 {
		goto e
	}
	if d&64 != 0 {
		goto f
	}
	j = 1
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = Fn4746(m, c, j, C, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if k != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
e:
	z = *(*int32)(unsafe.Add(a, _consts[47]))
	i = 0
	A = Fn10001(m, z, i, 8667220, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
f:
	j = 2
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	goto b
}
func Fn4913(m *base.Module, l0 int32, l1 int32) {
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
	s = Fn27705(m, 24457104, d)
	a = m.M
	K = *(*int64)(unsafe.Add(a, _consts[48]))
	L = *(*int64)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, _consts[49]))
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
	w = *(*int32)(unsafe.Add(a, _consts[50]))
	h = Fn27713(m, w, 1, e+8)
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
	z = Fn11253(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	Fn9572(m, l1, 8533850, 5, base.I32_wrap_i64(l))
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9572(m, l1, 8819182, 5, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9572(m, l1, 8819212, 5, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9572(m, l1, 8819181, 6, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn9572(m, l1, 8819211, 6, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
c:
	Fn9523(m)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		goto b
	}
a:
	return
d:
	*(*int32)(unsafe.Add(a, _consts[37])) = h
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	y = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[51])) = y
	goto b
}
func Fn5001(m *base.Module, l0 int32, l1 int32) {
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
	w = Fn9548(m, c, b+12, n)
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
	Fn9525(m, f, d, 0, g, e)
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
	A = Fn7256(m, b, j, o, l1)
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
	p = Fn11253(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	F = Fn11300(m, p, b+16)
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
	Fn9524(m, h, h)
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
func Fn5240(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, g, b, o, p, q, h, i, r, s, j, t, u, k, v, w int32
	var x, f, c, d, y, l, z, e int32
	_ = w
	n = m.G0
	g = 16
	b = n - g
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	q = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	h = 2
	if p == 8 {
		goto c
	}
	i = 0
d:
	r = Fn9561(m, o, i, 9067766, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		e = h
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if t == 8 {
		goto e
	}
f:
	v = *(*int32)(unsafe.Add(a, _consts[53]))
	w = Fn9980(m, v, 8413189, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = h
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	m.G0 = b + 16
	return
c:
	i = l0 + g
	goto d
a:
	return
g:
	f = *(*int32)(unsafe.Add(a, uint32(k)+148))
	if f == 0 {
		goto h
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d = Fn9485(m, c&-8+24)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	l = d + 16
	if c != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(c+l))) = uint8(z)
	e = 262
	goto b
e:
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	k = *(*int32)(unsafe.Add(a, uint32(u-8)))
	if k != 0 {
		goto g
	}
	goto f
h:
	e = 1
	goto b
i:
	base.MemoryCopy(m, l, f+16, c)
	goto j
}
func Fn5309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	n = Fn9542(m, d, l)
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
	Fn9525(m, g, j, 0, i, h)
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
	Fn9524(m, k, k)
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
	A = Fn9548(m, f, b+28, p)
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
	D = Fn5471(m, l1, l5, l3, l2, 8426519, b)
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
func Fn5319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, u, b, g, h, v, i, j, w, e, k, l, n, x, o, p int32
	var q, r, y, s, f, c, z, A, B, C, D, E, t int32
	d = 0
	u = m.G0
	b = u - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(g) {
		goto d
	}
	if g == 0 {
		goto e
	}
	j = 3
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	e = (w - 1) & 255
	if uint32(e) < uint32(j) {
		goto f
	}
	k = 1
	l = l0 + 48
	n = Fn9545(m, l, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if n != 2 {
		goto g
	}
	o = 9
	p = k
	q = l
	r = j
h:
	Fn9525(m, o, p, 0, r, q)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	t = -1
i:
	m.G0 = b + 16
	return t
b:
	z = Fn27955(m, l1)
	a = m.M
	Fn5440(m, b, c^1, l1, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
	if f != 0 {
		goto j
	}
	Fn5441(m, b, 9126373, 4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = D
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l3))) = E
	t = 0
	goto i
g:
	s = 0
	f = base.B2i32(n == s)
	c = s
	goto b
f:
	f = base.B2i32(e != 2)
	c = base.B2i32(e == 0)
	goto b
d:
	h = 1
	Fn9524(m, 0, h)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		o = h
		p = 0
		q = d
		r = d
		goto h
	}
a:
	return 0
e:
	i = 1
	f = i
	c = i
	goto b
j:
	Fn5441(m, b, 9126372, 5)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, s, b, k, c, t, d, u, v, l, n, w, o, x, f, g int32
	var h, i, y, z, A, B, j, p, C, q, D, E, r int32
	e = 0
	s = m.G0
	b = s - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	k = 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(c) <= uint32(k) {
		goto d
	}
	d = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u == 6 {
		goto e
	}
	l = 1
	n = Fn9542(m, d, l)
	a = m.M
	w = m.ExcPending
	if w != 0 {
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
	Fn9525(m, f, g, 0, i, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	r = -1
f:
	m.G0 = b + 16
	return r
g:
	z = Fn27955(m, l2)
	a = m.M
	Fn5440(m, b, c, l2, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn5481(m, b, o, l1, l5)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = l0 - -64
	p = c - 1
h:
	Fn5478(m, b, j, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	q = p - 1
	if q != 0 {
		j = j + 16
		p = q
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = D
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l4))) = E
	r = 0
	goto f
d:
	Fn9524(m, 2, -1)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		f = k
		g = e
		h = e
		i = 0
		goto c
	}
a:
	return 0
b:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if x&8 == 0 {
		goto g
	}
	f = 10
	g = c
	h = d
	i = 0
	goto c
e:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	o = v
	goto b
}
func Fn5370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	H = Fn9560(m, G, 8389303, b+32)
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
	u = 8599879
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
	J = Fn27806(m, e)
	a = m.M
	K = Fn27806(m, o)
	a = m.M
	if J == K {
		goto e
	}
	h = d
	i = e
b:
	L = Fn27806(m, i)
	a = m.M
	N = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	O = Fn27806(m, N)
	a = m.M
	if L-O == 0 {
		goto f
	}
	z = 8806087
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
	P = Fn27806(m, g)
	a = m.M
	Q = Fn27806(m, r)
	a = m.M
	if P == Q {
		goto g
	}
	j = f
	k = g
c:
	R = Fn27806(m, k)
	a = m.M
	S = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	T = Fn27806(m, S)
	a = m.M
	if R-T == 0 {
		goto f
	}
	E = 0
	Fn8924(m, E, 2, 9268465, E)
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
	aa = Fn5471(m, l1, l4, l2, 9020832, 8425843, b)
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
func Fn5380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	n = Fn9542(m, d, l)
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
	Fn9525(m, f, g, 0, i, h)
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
	Fn5440(m, b, c, 9082569, 4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn5481(m, b, o, l1, l4)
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
	Fn9524(m, 2, -1)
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
	Fn5478(m, b, j, 0)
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
func Fn5484(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	b = Fn5458(m, l2, G+12)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	if b == 0 {
		goto k
	}
	ae = 8754960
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
	al = 8481711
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
	as = 8442451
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
	az = 8479680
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
	aG = 8739929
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
	aN = 8700302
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
	aU = 8479796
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
	Fn9438(m, b)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if be == 0 {
		goto N
	}
	Fn9586(m, l3, c)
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
	Fn9588(m, l3, 0)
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
func Fn5529(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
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
	Fn11865(m, 1, 8589247, 0)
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
	l = Fn5451(m, l0, b+300, b+12)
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
	c = Fn5452(m, l0, g)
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
	v = Fn11629(m, c, g, f, b+16, f, f, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 5 {
		goto e
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+16))
	Fn9590(m, l1, B)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
f:
	Fn9438(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto d
k:
	p = Fn5444(m, l0, b+32, 256, b+28)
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
	Fn9593(m, l1, b+32, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto d
e:
	Fn9593(m, l1, c, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn5567(m *base.Module, l0 int32) {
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
	Fn9438(m, b)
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
	Fn9438(m, c)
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
	Fn9438(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
d:
	Fn9438(m, l0)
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
	p = Fn5447(m, o, 0, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn5550(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn9438(m, e)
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
	Fn27978(m, b)
	a = m.M
	goto b
j:
	Fn27978(m, c)
	a = m.M
	goto c
k:
	Fn27978(m, d)
	a = m.M
	goto d
}
func Fn5581(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aq, d, p, g, ar, as, at, b, c, au, av, H, q, r, i, aw int32
	var I, h, J, e, ax, K, L, j, N, s, t, ay, az, O, k, P int32
	var aA, u, Q, R, S, T, v, aB, U, aC, V, l, W, w, x, aD int32
	var aE, X, n, Y, aF, y, Z, aa, ab, ac, z, aG, ad, aH, ae, af int32
	var A, ag, B, C, aI, ah, o, ai, aj, D, aJ, aK, E, ak, al, F int32
	var aL, am, aM, f, an, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var ao, aY, aZ, a0, ap, G int32
	aq = m.G0
	d = aq - 16
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+108))
	at = *(*int32)(unsafe.Add(a, uint32(as)+12))
	b = p + at
	c = Fn9485(m, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	H = *(*int32)(unsafe.Add(a, uint32(av)+108))
	q = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if q != 0 {
		goto f
	}
g:
	if p != 0 {
		goto h
	}
i:
	r = 0
	if b <= r {
		h = r
		goto d
	}
	i = r
j:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c+i))))
	if aw == 123 {
		h = i
		goto d
	}
	I = i + 1
	if b != I {
		i = I
		goto j
	}
k:
	if b <= 0 {
		goto l
	}
	L = 0
	if b != 1 {
		goto m
	}
	T = c
	v = L
n:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	U = 8
	aC = int32(*(*uint16)(unsafe.Add(a, uint32((aB^int32(uint32(v&65280)>>(uint(U)%32)))<<1)+uint32(_consts[54]))))
	f = aC ^ v<<(uint(U)%32)
b:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	an = 0
	aN = Fn5471(m, an, an, d+12, 9082570, 8580241, d)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn9438(m, c)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aR = Fn5927(m, g, base.I32_extend16_s(f&16383), aQ, aN)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if 0 <= aR {
		goto o
	}
p:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn9438(m, aU)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	G = -1
e:
	m.G0 = d + 16
	return G
a:
	return 0
f:
	base.MemoryCopy(m, c, H+16, q)
	goto g
h:
	base.MemoryCopy(m, c+q, l1+16, p)
	goto i
q:
	if e <= 0 {
		goto r
	}
	ae = c + h
	af = 0
	if e != 1 {
		goto s
	}
	al = ae
	F = af
t:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(al)+1)))
	am = 8
	aM = int32(*(*uint16)(unsafe.Add(a, uint32((aL^int32(uint32(F&65280)>>(uint(am)%32)))<<1)+uint32(_consts[54]))))
	f = aM ^ F<<(uint(am)%32)
	goto b
c:
	if b <= 0 {
		goto u
	}
	V = 0
	if b != 1 {
		goto v
	}
	ac = c
	z = V
w:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	ad = 8
	aH = int32(*(*uint16)(unsafe.Add(a, uint32((aG^int32(uint32(z&65280)>>(uint(ad)%32)))<<1)+uint32(_consts[54]))))
	f = aH ^ z<<(uint(ad)%32)
	goto b
x:
	if h^-1+b == e {
		goto c
	}
	if e != 0 {
		goto q
	}
	goto c
d:
	if b == h {
		goto k
	}
	J = h + 1
	if b <= J {
		goto c
	}
	e = 0
y:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(e+(c+J)))))
	if ax == 125 {
		goto x
	}
	K = e + 1
	if h^-1+b != K {
		e = K
		goto y
	}
	goto c
l:
	f = 0
	goto b
m:
	j = c
	N = b & 2147483646
	s = L
z:
	t = 1
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(j+t))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	O = 65280
	k = 8
	P = int32(*(*uint16)(unsafe.Add(a, uint32((az^int32(uint32(s&O)>>(uint(k)%32)))<<(uint(t)%32))+uint32(_consts[54]))))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32((ay^int32(uint32((P^s<<(uint(k)%32))&O)>>(uint(k)%32)))<<(uint(t)%32))+uint32(_consts[54]))))
	u = aA ^ P<<(uint(k)%32)
	Q = 2
	R = j + Q
	S = N - Q
	if S != 0 {
		j = R
		N = S
		s = u
		goto z
	}
	if b&1 == 0 {
		f = u
		goto b
	}
	T = R
	v = u
	goto n
u:
	f = 0
	goto b
v:
	l = c
	W = b & 2147483646
	w = V
A:
	x = 1
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l+x))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	X = 65280
	n = 8
	Y = int32(*(*uint16)(unsafe.Add(a, uint32((aE^int32(uint32(w&X)>>(uint(n)%32)))<<(uint(x)%32))+uint32(_consts[54]))))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32((aD^int32(uint32((Y^w<<(uint(n)%32))&X)>>(uint(n)%32)))<<(uint(x)%32))+uint32(_consts[54]))))
	y = aF ^ Y<<(uint(n)%32)
	Z = 2
	aa = l + Z
	ab = W - Z
	if ab != 0 {
		l = aa
		W = ab
		w = y
		goto A
	}
	if b&1 == 0 {
		f = y
		goto b
	}
	ac = aa
	z = y
	goto w
r:
	f = 0
	goto b
s:
	A = ae
	ag = e & 2147483646
	B = af
B:
	C = 1
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(A+C))))
	ah = 65280
	o = 8
	ai = int32(*(*uint16)(unsafe.Add(a, uint32((aI^int32(uint32(B&ah)>>(uint(o)%32)))<<(uint(C)%32))+uint32(_consts[54]))))
	aj = 2
	D = A + aj
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aK = int32(*(*uint16)(unsafe.Add(a, uint32((int32(uint32((ai^B<<(uint(o)%32))&ah)>>(uint(o)%32))^aJ)<<(uint(C)%32))+uint32(_consts[54]))))
	E = aK ^ ai<<(uint(o)%32)
	ak = ag - aj
	if ak != 0 {
		A = D
		ag = ak
		B = E
		goto B
	}
	if e&1 == 0 {
		f = E
		goto b
	}
	al = D
	F = E
	goto t
C:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn9438(m, aW)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ao = Fn5906(m, g, 0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if ao == 0 {
		G = -1
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[55])))
	Fn5905(m, ao, 1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ != 0 {
		goto D
	}
	ap = 0
E:
	G = ap
	goto e
o:
	aT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[55])))
	if aT == 0 {
		goto C
	}
	goto p
D:
	ap = -1
	goto E
}
func Fn5596(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, j, b, k, l, n, f, g, o, p, h, q, r, d, s, i int32
	var t, u int32
	var c int64
	e = 0
	j = m.G0
	b = j - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	n = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	f = 16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + f
	if l == 8 {
		goto c
	}
	g = e
d:
	o = Fn9561(m, k, g, 8767590, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o == -1 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+92))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if q == 8 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
a:
	m.G0 = b + 96
	return
c:
	g = l0 + f
	goto d
b:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
h:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s == 0 {
		goto i
	}
	Fn5635(m, d, b+40, b+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto a
f:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	d = *(*int32)(unsafe.Add(a, uint32(r-8)))
	if d != 0 {
		goto h
	}
	goto g
i:
	i = 0
	Fn5635(m, d, i, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	r = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if r&1 == 0 {
		goto d
	}
	f = 0
	Fn11869(m, f, 8689123, f)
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
	t = *(*int32)(unsafe.Add(a, _consts[57]))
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
	Fn6315(m, 8462013)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		b = -1
		goto a
	}
b:
	return 0
g:
	Fn6317(m, 2, 8775968)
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
	x = Fn27955(m, d)
	a = m.M
	if x != g {
		goto c
	}
	h = 0
	y = Fn11694(m, l1, h, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 0 {
		goto c
	}
	A = Fn27950(m, d, 9298521)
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
	Fn8924(m, 0, o, 9284108, c)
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
	C = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[58]))))
	o = C
	goto l
f:
	*(*int32)(unsafe.Add(a, uint32(l2+l3))) = l1
	p = 0
	goto m
}
func Fn6366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	A = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if A&1 == 0 {
		goto d
	}
	o = 0
	Fn11869(m, o, 8689123, o)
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
	C = *(*int32)(unsafe.Add(a, _consts[57]))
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
	Fn6315(m, 8462013)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		b = -1
		goto a
	}
b:
	return 0
h:
	Fn6317(m, 2, 8775968)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	b = -1
	goto a
e:
	p = *(*int32)(unsafe.Add(a, _consts[60]))
	if p != 0 {
		goto i
	}
j:
	L = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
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
	Fn8924(m, 0, x, 8881342, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	b = w
	goto a
f:
	*(*int32)(unsafe.Add(a, _consts[62])) = y
	b = 0
	goto a
i:
	h = 25488208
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
	G = Fn27806(m, d)
	a = m.M
	H = Fn27806(m, l)
	a = m.M
	if G == H {
		goto g
	}
	f = c
	g = d
c:
	I = Fn27806(m, g)
	a = m.M
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	K = Fn27806(m, J)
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
func Fn6370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var N, q, O, P, Q, R, S, T, r, s, t, c, d, u, U, v int32
	var V, w, e, x, f, W, g, y, z, h, i, A, X, B, Y, C int32
	var j, D, k, Z, E, F, G, l, n, H, aa, I, ab, J, o, K int32
	var p, b, L, ac int32
	if l5 != 16 {
		goto d
	}
	N = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if N&1 == 0 {
		goto d
	}
	q = 0
	Fn11869(m, q, 8689123, q)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return -1
d:
	P = *(*int32)(unsafe.Add(a, _consts[57]))
	if P == 2 {
		goto j
	}
	if l5 == 8 {
		goto e
	}
	R = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if R&1 == 0 {
		goto e
	}
	Fn6315(m, 8462013)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		return -1
	}
a:
	return 0
j:
	Fn6317(m, 2, 8775968)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return -1
e:
	if l1 == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if T == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if r == 6 {
		goto k
	}
	g = r
l:
	if g == 3 {
		goto m
	}
	E = g
n:
	if E != 4 {
		b = 0
		goto c
	}
	F = l1 + 16
	G = 8817694
	if F == G {
		goto o
	}
	l = F
	n = G
	H = 4
p:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[7]))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[7]))))
	if I == J {
		goto q
	}
	p = I - J
f:
	b = base.B2i32(p == 0)
c:
	if b != 0 {
		goto b
	}
	L = 0
	Fn8924(m, L, 2, 9286009, L)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	return -1
b:
	*(*int32)(unsafe.Add(a, uint32(l2+l3))) = l1
	return 0
k:
	s = l1 + 16
	t = 8488191
	if s == t {
		goto r
	}
	c = s
	d = t
	u = 6
s:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[7]))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[7]))))
	if v == w {
		goto t
	}
	f = v - w
g:
	if f == 0 {
		b = 1
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = W
	goto l
r:
	f = 0
	goto g
u:
	f = 0
	goto g
t:
	e = 1
	x = u - e
	if x != 0 {
		c = c + e
		d = d + e
		u = x
		goto s
	}
	goto u
m:
	y = l1 + 16
	z = 8421341
	if y == z {
		goto v
	}
	h = y
	i = z
	A = 3
w:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[7]))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[7]))))
	if B == C {
		goto x
	}
	k = B - C
h:
	if k == 0 {
		b = 1
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	E = Z
	goto n
v:
	k = 0
	goto h
y:
	k = 0
	goto h
x:
	j = 1
	D = A - j
	if D != 0 {
		h = h + j
		i = i + j
		A = D
		goto w
	}
	goto y
o:
	p = 0
	goto f
i:
	p = 0
	goto f
q:
	o = 1
	K = H - o
	if K != 0 {
		l = l + o
		n = n + o
		H = K
		goto p
	}
	goto i
	goto i
}
func Fn6393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, d, h, i, e, j, k, f, l, c, n, o, p, q, r int32
	var s, t, u, v, w, x, y int32
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	d = 6
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if h&64 != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + 1
	e = 262
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if j&64 != 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = k + 1
	f = 262
f:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	l = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	if l == 1 {
		goto g
	}
	o = 1
	*(*uint8)(unsafe.Add(a, _consts[63])) = uint8(o)
	p = Fn10029(m, 0, 25549736, b, 2, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto h
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
b:
	t = 0
	*(*uint8)(unsafe.Add(a, _consts[63])) = uint8(t)
i:
	Fn11796(m, b+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn11796(m, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn6390(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn11796(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.G0 = b + 48
	return w
c:
	e = d
	goto d
e:
	f = d
	goto f
g:
	c = 0
	*(*uint8)(unsafe.Add(a, _consts[63])) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Fn8924(m, c, 2, 8602861, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto i
	}
a:
	return 0
h:
	Fn11796(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto b
}
func Fn6396(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, c, p, q, e, r, s, f, t, u, v, w, h, x, y, z int32
	var A, g, i, j, B, k, l, C, D, E, n, b, F, G, H, I int32
	var J, d int32
	o = m.G0
	c = o - 32
	m.G0 = c
	p = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if p != 0 {
		goto d
	}
	I = Fn6305(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	d = I
c:
	m.G0 = c + 32
	return d
d:
	q = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	if q == 1 {
		goto e
	}
	s = 1
	*(*uint8)(unsafe.Add(a, _consts[63])) = uint8(s)
	f = 0
	t = Fn10029(m, f, 25549784, c+16, f, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t == -1 {
		goto f
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if h == 0 {
		goto g
	}
	y = 0
	*(*uint8)(unsafe.Add(a, _consts[63])) = uint8(y)
	if h == 6 {
		goto h
	}
i:
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if z == 0 {
		goto j
	}
k:
	Fn11796(m, c+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	d = 0
	goto c
e:
	e = 0
	*(*uint8)(unsafe.Add(a, _consts[63])) = uint8(e)
	Fn8924(m, e, 2, 8602861, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		d = e
		goto c
	}
b:
	return 0
f:
	Fn11796(m, c+16)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	w = 0
	*(*uint8)(unsafe.Add(a, _consts[63])) = uint8(w)
	d = f
	goto c
h:
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = H
	goto c
g:
	x = 0
	*(*uint8)(unsafe.Add(a, _consts[63])) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	goto i
j:
	A = *(*int32)(unsafe.Add(a, _consts[65]))
	g = c + 16
	i = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if i == 10 {
		goto l
	}
	k = g
	l = i
m:
	switch l&255 - 2 {
	case 0, 1, 16:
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
	case 7:
		goto t
	case 8, 9, 13, 15:
		goto u
	case 10:
		goto v
	case 11:
		goto w
	case 12:
		goto x
	case 14:
		goto y
	case 17:
		goto z
	default:
		n = 8710061
	}
A:
	b = n
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	Fn11869(m, A, 8680638, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto k
n:
	n = 8704188
	goto A
u:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	b = 8493834
	goto a
y:
	b = 8894789
	goto a
x:
	b = 8890053
	goto a
r:
	b = 8414624
	goto a
w:
	b = 8837936
	goto a
v:
	b = 8838188
	goto a
t:
	b = 8868385
	goto a
q:
	b = 8757634
	goto a
p:
	b = 8493975
	goto a
o:
	b = 8459706
	goto a
s:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	b = E + 16
	goto a
l:
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	k = j + 8
	l = B
	goto m
}
func Fn6413(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, s, b, t, u, v, i, j, k, c, l, n, e, w, x, d int32
	var o, p, f, q, y, z, A, r, B, C, g, D, E, F int32
	h = 0
	s = m.G0
	b = s - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(h)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 11
	u = Fn9560(m, t, 8993336, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = i - 44
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 3 {
		goto b
	}
	c = i - 72
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l != 0 {
		goto c
	}
d:
	e = 0
	Fn11869(m, e, 8893834, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	d = x
	o = e
e:
	if d != 0 {
		goto f
	}
	g = o
g:
	if g == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	Fn6406(m, c, g, l1, 2, 0, D, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
c:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		d = k
		o = n
		goto e
	}
	goto d
f:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p != 0 {
		goto h
	}
i:
	q = 0
	Fn11869(m, q, 8893834, q)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
j:
	if uint32(d) <= 3 {
		goto k
	}
	r = f
l:
	B = Fn6401(m, c, r, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = B
	goto g
h:
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	if f != 0 {
		goto j
	}
	goto i
k:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[66]))))
	A = *(*int32)(unsafe.Add(a, uint32(f+z)))
	r = A
	goto l
}
func Fn6754(m *base.Module, l0 int32, l1 int32) {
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
	Fn9523(m)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return
	}
b:
	return
g:
	g = 0
	q = Fn9248(m, f, g, g)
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
	Fn9438(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	goto j
m:
	Fn27978(m, c)
	a = m.M
	goto c
k:
	u = Fn9263(m, k, d)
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
func Fn6783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, h, i, o, p, c, e, j, d, k, q, r, s, t, u, v int32
	var w, x, l, y, z, A, b, f, B, C, g int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	h = n
e:
	i = 1
	o = Fn6772(m, l0, i, base.B2i32(h != 0), i)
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
	t = Fn9495(m, e, d)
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
	l = Fn7441(m, x, l1, l2, l3, d, t)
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
	Fn11796(m, l0+56)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	goto i
j:
	z = Fn7442(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	b = z
	goto k
}
func Fn7015(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ad, c, ae, af, ag, g, ah, E, ai, aj, ak, al, am, an, ao, d int32
	var b, o, h, ap, p, q, f, F, r, G, s, H, t, I, J, K int32
	var u, aq, L, v, N, O, i, ar, e, j, P, as, at, au, Q, av int32
	var R, aw, S, T, k, ax, ay, U, w, x, V, az, aA, y, z, aB int32
	var W, A, X, l, n, aC, Y, aD, aE, Z, B, aa, C, D, ab, ac int32
	_, _ = an, az
	ad = m.G0
	c = ad - 32
	m.G0 = c
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 24
	af = Fn9560(m, ae, 9051863, c+16)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	if af == -1 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(g-48)))
	if ah == -1 {
		goto k
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(g-39))))
	if aj&1 == 0 {
		goto l
	}
	d = *(*int32)(unsafe.Add(a, uint32(g-16)))
	b = *(*int32)(unsafe.Add(a, uint32(c)+24))
	o = int32(*(*int8)(unsafe.Add(a, uint32(b)+16)))
	if 57 < o {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if o <= 47 {
		goto m
	}
n:
	p = b + 16
	q = c + 28
	f = 0
	F = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	r = base.B2i32(F == 45)
	G = p + r
	s = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	if base.B2i32(s == 48)&base.B2i32(2 <= uint32(h)) != 0 {
		e = f
		goto a
	}
	H = h - r
	if 10 < H {
		e = f
		goto a
	}
	if base.B2i32(H == 10)&base.B2i32(51 <= s) != 0 {
		e = f
		goto a
	}
	t = s - 48
	*(*int32)(unsafe.Add(a, uint32(q))) = t
	if F == 45 {
		goto o
	}
	I = 1
p:
	if h != I {
		goto q
	}
	i = t
r:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ar == 45 {
		goto s
	}
	if i < 0 {
		e = f
		goto a
	}
t:
	e = 1
a:
	if e == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+28))
	P = 0
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if as&4 != 0 {
		goto u
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	S = *(*int32)(unsafe.Add(a, uint32(R+(aw|j)<<2)))
	if S == -1 {
		w = P
		goto e
	}
	T = S
v:
	k = T + R
	ax = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if ax != j {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if ay != 0 {
		goto g
	}
	x = k
h:
	ab = x
w:
	if ab != 0 {
		goto x
	}
	ac = 2
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ac
d:
	m.G0 = c + 32
	return
c:
	return
k:
	E = 0
	Fn11869(m, E, 8922423, E)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	goto d
l:
	ak = *(*int32)(unsafe.Add(a, uint32(g)+16))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	am = *(*int32)(unsafe.Add(a, _consts[45]))
	an = Fn10001(m, am, 0, 9230003, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	goto d
b:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if V == 0 {
		goto z
	}
	y = V
A:
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	W = *(*int32)(unsafe.Add(a, uint32(z+(aB|y)<<2)))
	if W == -1 {
		goto B
	}
	A = W + z
	X = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if X == b {
		C = A
		goto i
	}
	l = A
	n = X
C:
	aC = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aC != y {
		goto f
	}
	if n == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Y != aD {
		goto f
	}
	aE = Fn27942(m, n+16, b+16, Y)
	a = m.M
	if aE == 0 {
		C = l
		goto i
	}
f:
	Z = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if Z == -1 {
		goto D
	}
	B = Z + z
	aa = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if aa != b {
		l = B
		n = aa
		goto C
	}
	C = B
i:
	D = C
j:
	ab = D
	goto w
m:
	if o != 45 {
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if uint32((ap-58)&255) < 246 {
		goto b
	}
	goto n
o:
	I = 2
	goto p
q:
	J = r ^ -1 + h
	K = t
	u = G + 1
E:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	L = (aq - 48) & 255
	if 9 < uint32(L) {
		e = f
		goto a
	}
	v = K*10 + L
	*(*int32)(unsafe.Add(a, uint32(q))) = v
	N = 1
	O = J - N
	if O != 0 {
		J = O
		K = v
		u = u + N
		goto E
	}
	i = v
	goto r
s:
	if i-1 < 0 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 0 - i
	goto t
e:
	x = w
	goto h
u:
	at = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(j) < uint32(at) {
		goto F
	}
G:
	x = 0
	goto h
F:
	au = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Q = au + j<<4
	av = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	if av != 0 {
		w = Q
		goto e
	}
	goto G
H:
	w = P
	goto e
g:
	U = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if U != -1 {
		T = U
		goto v
	}
	goto H
z:
	az = Fn11765(m, b)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = aA
	goto A
B:
	D = 0
	goto j
D:
	D = 0
	goto j
x:
	ac = 3
	goto y
}
func Fn7105(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, n, h, o, p, b, i, q, c, r, j, s, t, u, d, v int32
	var e, w, x, y, z, f, A, B, k, l, C, D, E int32
	var F int64
	g = 25637248
	n = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[68])) = n
	h = *(*int32)(unsafe.Add(a, uint32(l0-44)))
	if h != 0 {
		goto c
	}
d:
	l = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	C = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (C - l) >> 4
	D = Fn11536(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return D
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0-56)))
	p = *(*int32)(unsafe.Add(a, uint32(l0-48)))
	b = p
	i = h
e:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if q == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, _consts[68]))
	s = *(*int32)(unsafe.Add(a, _consts[69]))
	if j == s {
		goto f
	}
	d = j
g:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	v = *(*int32)(unsafe.Add(a, _consts[68]))
	e = v + 16
	*(*int32)(unsafe.Add(a, _consts[68])) = e
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if w == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[69]))
	if x == e {
		goto h
	}
	f = e
i:
	F = *(*int64)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(f))) = F
	B = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = B + 16
b:
	k = i - 1
	if k != 0 {
		b = b + (o<<1&8 ^ 24)
		i = k
		goto e
	}
	goto d
f:
	Fn11217(m, g)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = *(*int32)(unsafe.Add(a, _consts[68]))
		d = u
		goto g
	}
a:
	return 0
h:
	Fn11217(m, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[68]))
	f = z
	goto i
}
func Fn7203(m *base.Module, l0 int32, l1 int32) {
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
	Fn9525(m, k, b, f, f, f)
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
	z = Fn11278(m, e)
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
	Fn9524(m, j, -1)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		k = j
		goto e
	}
a:
	return
g:
	Fn9530(m, g+1, 6, d)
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
	C = Fn7199(m, c, B)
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
func Fn7208(m *base.Module, l0 int32, l1 int32) {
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
	Fn9525(m, p, q, 0, n, o)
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
	Fn9524(m, j, j)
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
func Fn7265(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, f, n, c, o, p, q, r, g, s, t, d, h, i int32
	var u, v, e, w, x, j int32
	var y, z, A, B, C, D int64
	k = m.G0
	b = k - 128
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	if l != 2 {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if p != 7 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	g = l0 - -64
	s = Fn9627(m, g, b+80, b+60, b+56)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto e
	}
	Fn9622(m, b+60)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	e = 0
	w = Fn7263(m, r, b+8, b+60, e, e, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 1 {
		goto f
	}
	j = 2
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
b:
	m.G0 = b + 128
	return
c:
	f = 2
	Fn9524(m, f, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = 0
	Fn9525(m, 1, c, c, c, c)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto b
	}
a:
	return
d:
	Fn9525(m, 9, 1, 0, 6, l0+48)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d != 0 {
		goto h
	}
	h = 9
i:
	if d != 0 {
		goto j
	}
	i = 12
k:
	Fn9525(m, h, 2, d, i, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
h:
	h = 2
	goto i
j:
	i = 0
	goto k
f:
	j = 3
	goto g
}
func Fn7371(m *base.Module, l0 int32, l1 int32) {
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
	v = *(*int32)(unsafe.Add(a, _consts[12]))
	b = *(*int32)(unsafe.Add(a, uint32(g)))
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v == w {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[13]))
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if x == y {
		goto c
	}
	Fn9532(m, 1, 8868169, 0)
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
	Fn9525(m, l, p, 0, o, n)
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
	G = Fn9248(m, c, t, t)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return
b:
	r = 0
	Fn8924(m, r, 8192, 8934267, r)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[70]))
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
	Fn9524(m, 0, e)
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
	Fn11871(m, 8929876, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return
m:
	Fn9532(m, 1, 8868024, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return
}
func Fn7530(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	t = Fn9237(m, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t != 0 {
		c = 0
		goto a
	}
	v = Fn9244(m, i, l1, 4096, d+12)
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
	e = Fn7854(m, l1, x, j, j)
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
	Fn9438(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = D
c:
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[29]))) = uint8(n)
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
func Fn7635(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, o, e, p, q, r, b, c, s, t, u, v, w, f, g int32
	var x, h, y, z, A, i, B, C, D, j, k, E, F, G, d, H int32
	_, _ = q, C
	l = m.G0
	m.G0 = l - 32
	n = m.G0
	if n < 0 {
		goto e
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if o == 1 {
		goto f
	}
g:
	p = *(*int32)(unsafe.Add(a, _consts[71]))
	q = Fn9980(m, p, 8607596, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = -1
c:
	H = m.G0
	m.G0 = H + 32
	return d
e:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if 0 <= c {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	g = -1
k:
	if g == 0 {
		goto d
	}
	if b == 0 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = x
m:
	if h == 5 {
		goto n
	}
o:
	if b == 0 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = A
q:
	B = *(*int32)(unsafe.Add(a, _consts[72]))
	C = Fn9980(m, B, 8698030, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = -1
	goto c
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		goto h
	}
	goto g
a:
	return 0
d:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+34)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if k == j {
		goto b
	}
	if l1&65 != 1 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if E == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(F)+8)) = uint8(G)
b:
	d = 0
	goto c
r:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+20))
	v = m.T0[u].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, c, l1, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto s
	}
	f = 0
t:
	g = f
	goto k
i:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if s&1 != 0 {
		goto r
	}
	goto j
s:
	f = -1
	goto t
l:
	h = 3
	goto m
n:
	y = Fn9128(m, b, c, l1, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto d
	}
	goto o
p:
	i = 3
	goto q
}
func Fn7636(m *base.Module, l0 int32, l1 int32) {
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
	Fn9525(m, t, u, 0, s, r)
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
	Fn9532(m, 1, 8527940, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return
e:
	o = 1
	Fn9524(m, o, o)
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
	U = Fn7635(m, T-56, g)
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
	b = *(*int32)(unsafe.Add(a, _consts[73]))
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
func Fn7713(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, c, i, u, j, v, f, w, k, l, x, y, n, o, p, q int32
	var z, A, e, B, d, b, C, r, g, h, D, s int32
	t = m.G0
	c = t - 16
	m.G0 = c
	i = 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != i {
		goto c
	}
	f = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 4 {
		goto d
	}
	l = 1
	x = Fn9548(m, f, c+12, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto e
	}
	n = l
	o = f
	p = 9
f:
	q = 0
	Fn9525(m, p, n, q, q, o)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
g:
	m.G0 = c + 16
	return
b:
	if e != 0 {
		goto h
	}
	d = 1
i:
	b = Fn9485(m, d&120+24)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	*(*uint8)(unsafe.Add(a, uint32(d+b)+16)) = uint8(r)
	g = e
	h = d + 15
j:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g&7)+uint32(_consts[74]))))
	*(*uint8)(unsafe.Add(a, uint32(h+b))) = uint8(D)
	s = int32(uint32(g) >> 3)
	if s != 0 {
		g = s
		h = h - 1
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	goto g
e:
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = A
	goto b
c:
	j = 1
	Fn9524(m, j, j)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		n = 0
		o = 0
		p = i
		goto f
	}
a:
	return
d:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	e = k
	goto b
h:
	B = base.I32_div_u_s((34-base.I32_clz(e))&255, int32(3))
	d = B
	goto i
}
func Fn7759(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, b, n, o, g, h, c, p, q, r, d, s, t, u, v int32
	var w, x, e, y, z, A, B, C, i, f, D, j, E, F, G, H int32
	var I, J int64
	_, _, _, _ = q, t, w, A
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if n != 0 {
		goto b
	}
	I = *(*int64)(unsafe.Add(a, _consts[76]))
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if base.I64_extend_i32_u(o+l2) <= I {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[77]))
	if h == g {
		d = g
		goto d
	}
	c = m.T0[h].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
f:
	if uint32(c) < uint32(l2) {
		goto g
	}
h:
	d = c
d:
	if d == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	t = Fn9248(m, s, 0, 2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	w = Fn9240(m, v, l1, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if y != 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = Fn9248(m, e, z, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	i = C
j:
	f = Fn9235(m, i, l1, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = 1
	if uint32(f+j) <= uint32(j) {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + f
l:
	H = m.G0
	m.G0 = H + 32
	return f
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	q = 25634432
	J = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, _consts[76])) = J + base.I64_extend_i32_u(c)
	goto f
g:
	r = 1
	*(*uint8)(unsafe.Add(a, _consts[75])) = uint8(r)
	goto h
i:
	i = e
	goto j
k:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	F = E | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(F)
	goto l
}
func Fn7817(m *base.Module, l0 int32, l1 int32) {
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
	Fn9525(m, l, o, 0, k, n)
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
	E = Fn9238(m, p, r, q, b+r)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto k
	}
	Fn9216(m, p, 8631876, 2, 1, 56, 8631836, 0)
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
	Fn9524(m, e, e)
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
	x = *(*int32)(unsafe.Add(a, _consts[12]))
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x == y {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[13]))
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if z == A {
		goto b
	}
	Fn9532(m, 1, 8868169, 0)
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
func Fn8061(m *base.Module, l0 int32, l1 int32) {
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
	n = Fn9542(m, f, l)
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
	Fn9525(m, t, w, 0, v, u)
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
	R = Fn9565(m, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == -1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn8062(m, l1, o, T, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
f:
	k = 1
	Fn9524(m, k, 2)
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
	G = Fn9548(m, g, b+12, p)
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
	Fn11869(m, 0, 8563619, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8290(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, r, c, i, j, s, e, t, u, v, w, x, d, k, y, z int32
	var A, g, l, h, B, n, C, o, D, E, F, G, p, H, I, J int32
	var q, b int32
	_ = s
	f = 23095016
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
	s = 23095016
	e = 0
	t = *(*int32)(unsafe.Add(a, _consts[78]))
	if t == 0 {
		d = e
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[79]))
	if u == 0 {
		d = e
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[80]))
	if v == 0 {
		d = e
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[81]))
	if w == 0 {
		d = e
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[82]))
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
	E = *(*int32)(unsafe.Add(a, _consts[82]))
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
	I = Fn8228(m, l0+40, c+8, f)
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
	p = Fn8258(m, l0, f)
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
func Fn8372(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, n, o, p, q, f, r, e, s, d, c, t, u int32
	var g, v, h, i, w, x int32
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 8
	l = Fn9560(m, k, 8580241, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if o == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(q-16)))
	if f == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = Fn12753(m, f, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	d = Fn27955(m, e)
	a = m.M
	c = Fn9499(m, d, 1, 24)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	g = c + 16
	if d != 0 {
		goto f
	}
g:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(d+g))) = uint8(v)
	h = c
	i = 262
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[w].(func(*base.Module, int32))(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
d:
	Fn9538(m, 1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
e:
	u = *(*int32)(unsafe.Add(a, _consts[83]))
	h = u
	i = 6
	goto h
f:
	base.MemoryCopy(m, g, e, d)
	goto g
}
func Fn8377(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, n, o, p, q, f, r, e, s, d, c, t, u int32
	var g, v, h, i, w, x int32
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 8
	l = Fn9560(m, k, 8580241, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if o == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(q-16)))
	if f == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = Fn12754(m, f, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	d = Fn27955(m, e)
	a = m.M
	c = Fn9499(m, d, 1, 24)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	g = c + 16
	if d != 0 {
		goto f
	}
g:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(d+g))) = uint8(v)
	h = c
	i = 262
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[w].(func(*base.Module, int32))(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
d:
	Fn9538(m, 1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
e:
	u = *(*int32)(unsafe.Add(a, _consts[83]))
	h = u
	i = 6
	goto h
f:
	base.MemoryCopy(m, g, e, d)
	goto g
}
func Fn8379(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, b, w, x, y, z, d, f, i, g, A, o, p, e, q, h int32
	var B, j, k, r, s, l, t, n, c, u int32
	_ = B
	v = m.G0
	b = v - 16
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	x = Fn9560(m, w, 8719175, b)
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
func Fn8523(m *base.Module, l0 int32, l1 int32) {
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
	s = Fn9560(m, r, 8701652, b)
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
	Fn11873(m, 8490889, 0)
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
	w = Fn27664(m, e, D, 0, b+16)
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
	n = Fn27541(m, e, E, l, f)
	a = m.M
	if n == f {
		h = f
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(n)+56))
	o = Fn27671(m, z, g+12, l, e+8)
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
	d = Fn9485(m, c&-8+24)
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
func Fn8615(m *base.Module, l0 int32) int32 {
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
	m.T0[v].(func(*base.Module, int32, int32, int32, int32))(m, e, 2014, 9209277, 8423956)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = 0
	goto h
k:
	f = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if f != 1 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, _consts[85]))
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
func Fn8870(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, g, h, i, j, k, c, l, n, o, p, q, d, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, e, G int32
	f = m.G0
	b = f - 560
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.T0[g].(func(*base.Module, int32))(m, b+16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	c = m.T0[k].(func(*base.Module, int32, int32) int32)(m, i, b+16)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 1 {
		goto d
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	switch q - 254 {
	case 0:
		goto b
	case 1:
		goto e
	default:
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+556))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	m.T0[B].(func(*base.Module, int32, int32, int32, int32))(m, l1, 2027, 9209277, 8485458)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	Fn8924(m, 0, 2, 9014785, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	e = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if e != 0 {
		goto f
	}
c:
	m.G0 = b + 560
	return c
a:
	return 0
d:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+556))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	m.T0[o].(func(*base.Module, int32, int32, int32, int32))(m, l1, 2027, 9209277, 8485458)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+556))
	if d != 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+556))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.T0[v].(func(*base.Module, int32))(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
h:
	x = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	m.T0[y].(func(*base.Module, int32))(m, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
g:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+556))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.T0[s].(func(*base.Module, int32, int32, int32, int32))(m, l1, d, b+547, b+34)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto h
f:
	m.T0[e].(func(*base.Module, int32))(m, b+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn9013(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, c, k, l, e, b, n, d, o, f, p, q, r, g, h, s int32
	var t, i, u, v, w int32
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, _consts[86]))
	if e != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	Fn8924(m, 8703817, 8, 8739045, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
d:
	Fn9523(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto b
	}
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	s = Fn8990(m, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[86]))
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	v = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 16
	Fn8924(m, 8703817, 8, 9241171, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
f:
	r = *(*int32)(unsafe.Add(a, _consts[83]))
	g = r
	h = 6
	goto c
e:
	b = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if b == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d = Fn9485(m, b&-8+24)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	f = d + 16
	if b != 0 {
		goto g
	}
h:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(b+f))) = uint8(p)
	g = d
	h = 262
	goto c
g:
	base.MemoryCopy(m, f, n, b)
	goto h
}
func Fn9236(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, h, f, c, i, j, k, l, n, d, o, p, e, q, g, r int32
	var s int32
	b = Fn9497(m, l1&-8+24)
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
	c = Fn9235(m, l0, f, l1)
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
	d = Fn9490(m, b, 1, c, 24)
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
	Fn9438(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
e:
	return b
b:
	e = Fn9485(m, c&2147483640+24)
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
func Fn9354(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn9387(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, k, b, l, n, c, h, o, e, p, i, q, f, r, j, s int32
	var t, u, v, w, x, y, z, g int32
	var A int64
	d = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	l = Fn9386(m, l0, l1, l2, 1, b+4)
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
func Fn9553(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, n, c, o, h, i, j, p, f, q, r, b, s, t, k, u int32
	var v, l, w, x, y, z, g, d int32
	var A int64
	e = 0
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, _consts[87]))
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
	q = Fn9544(m, 8493809, l2)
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
	Fn11207(m, b)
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
	Fn11591(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn9562(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, d, n, f, o, p, q, e, c, r, g, s, t, h, b, u int32
	var i, v, w, x, j, y, z, k int32
	_, _, _, _ = o, s, v, y
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if l&4 == 0 {
		goto f
	}
g:
	return
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(d)+20))
	f = *(*int32)(unsafe.Add(a, uint32(n)+24))
	o = 25636348
	p = *(*int32)(unsafe.Add(a, _consts[88]))
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, _consts[88])) = q
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if e == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if e&1 != 0 {
		goto h
	}
	h = c
i:
	if e&536870911 == 1 {
		goto b
	}
	b = h
j:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if u == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if i == 0 {
		goto c
	}
	v = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, i, b, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b+32))))
	if x == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if j == 0 {
		goto d
	}
	y = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, j, b+24, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
d:
	k = b + 48
	if k != c+e*24 {
		b = k
		goto j
	}
b:
	*(*int32)(unsafe.Add(a, _consts[88])) = p
	goto g
h:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if r == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if g == 0 {
		goto e
	}
	s = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, g, c, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	h = c + 24
	goto i
a:
	return
}
func Fn9651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, c, d, e, l, f, g, n, o, b, p, h, i, q, r, s int32
	var t, u, v, j, w int32
	_, _ = n, s
	k = m.G0
	c = k - 16
	m.G0 = c
	d = Fn27955(m, l4)
	a = m.M
	e = Fn9485(m, d&-8+24)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 22
	f = e + 16
	if d != 0 {
		goto c
	}
d:
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(d+f))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	n = 25636348
	o = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	b = Fn9485(m, l3&-8+24)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	h = b + 16
	if l3 != 0 {
		goto e
	}
f:
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+h))) = uint8(i)
	q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	r = *(*int32)(unsafe.Add(a, uint32(q)+24))
	s = m.T0[r].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, b, c, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if u&64 != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	j = v - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		goto b
	}
	Fn9438(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[88])) = o
	m.G0 = c + 16
	return
a:
	return
c:
	base.MemoryCopy(m, f, l4, d)
	goto d
e:
	base.MemoryCopy(m, h, l2, l3)
	goto f
}
func Fn10033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	l = Fn10030(m, b+80, b+60)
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
	c = 9355702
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
	Fn11865(m, g, 8558668, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn11796(m, b+128)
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
	e = 9158084
	f = p + 16
	goto d
}
func Fn10135(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, q, c, g, h, r, s, d, i, j, k, l, n, t, u, o int32
	var v, w int32
	var x, y, z, A, e, f float64
	var p int64
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + q
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g != 4 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h != 4 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = l0 + s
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
	v = Fn10134(m, l0, l1, c, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	return v
b:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + u
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_mul(e, f)
	return l1 + 28
h:
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n != 5 {
		goto i
	}
	z = *(*float64)(unsafe.Add(a, uint32(c)))
	A = *(*float64)(unsafe.Add(a, uint32(b)))
	e = z
	f = A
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
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*float64)(unsafe.Add(a, uint32(b)))
	e = base.F64_convert_i32_s(r)
	f = x
	goto b
e:
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_mul(base.F64_convert_i32_s(i), base.F64_convert_i32_s(j))
	l = 5
	goto f
i:
	if n != 4 {
		goto a
	}
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	e = y
	f = base.F64_convert_i32_s(t)
	goto b
g:
	return 0
}
func Fn10136(m *base.Module, l0 int32, l1 int32) int32 {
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
	w = Fn10134(m, l0, l1, c, b)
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
func Fn10567(m *base.Module, l0 int32, l1 int32) int32 {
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
		n = 8710061
	}
v:
	b = n
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	Fn11863(m, 2, 8678870, d)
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
	D = 25491588
	E = *(*int32)(unsafe.Add(a, _consts[89]))
	o = E - 1
	*(*int32)(unsafe.Add(a, _consts[89])) = o
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == 0 {
		goto x
	}
y:
	F = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	if F != 1 {
		e = p
		goto b
	}
	G = Fn10119(m, l0, p)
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
	n = 8704188
	goto v
h:
	b = 8779819
	goto a
g:
	b = 8799752
	goto a
o:
	base.Wasm_trap_unreachable()
	for {
	}
u:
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
	*(*int32)(unsafe.Add(a, _consts[89])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto y
}
func Fn10807(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, d, n, o, p, q, b, r, s, e, t, g, u, h, v, w int32
	var x, y, f, c, z, A, B, i, C, D, j, E, k int32
	var F, G int64
	l = m.G0
	d = l - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = Fn10116(m, l0+4, o, d+12, p+q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if b == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + y
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if z == 10 {
		goto e
	}
	G = *(*int64)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(b))) = c
a:
	k = l1 + 28
f:
	m.G0 = d + 16
	return k
b:
	return 0
d:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + s
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if t == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	h = u - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn11795(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = x
	goto f
e:
	F = *(*int64)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	i = B - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i == 0 {
		goto g
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if D == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = E + 1
	goto a
g:
	Fn9481(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10892(m *base.Module, l0 int32, l1 int32) int32 {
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
	r = 25491588
	s = *(*int32)(unsafe.Add(a, _consts[89]))
	e = s - 1
	*(*int32)(unsafe.Add(a, _consts[89])) = e
	f = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if e == 0 {
		goto g
	}
h:
	t = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	if t != 1 {
		i = f
		goto a
	}
	j = f
i:
	x = Fn10119(m, l0, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto j
	}
	return x
b:
	Fn10097(m, c, l0)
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
	u = 25491588
	v = *(*int32)(unsafe.Add(a, _consts[89]))
	g = v - 1
	*(*int32)(unsafe.Add(a, _consts[89])) = g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if g == 0 {
		goto m
	}
n:
	w = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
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
	*(*int32)(unsafe.Add(a, _consts[89])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto h
l:
	return l1 + 56
m:
	*(*int32)(unsafe.Add(a, _consts[89])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto n
}
func Fn10937(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, k, l, n, o, p, q, c, d, r, f, s, t, e, u, g int32
	var v, h, w, x, y, i, z, A, B, j int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if k&2 != 0 {
		goto d
	}
	Fn11796(m, b+56)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn11796(m, b+72)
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
	Fn11795(m, w)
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
	l = Fn10924(m, l0, l1)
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
func Fn11101(m *base.Module, l0 int32, l1 int32) int32 {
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
	q = Fn11682(m, d, f)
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
	t = 25491588
	u = *(*int32)(unsafe.Add(a, _consts[89]))
	i = u - 1
	*(*int32)(unsafe.Add(a, _consts[89])) = i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if i == 0 {
		goto g
	}
h:
	v = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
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
	z = Fn10119(m, l0, n)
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
	w = 25491588
	x = *(*int32)(unsafe.Add(a, _consts[89]))
	k = x - 1
	*(*int32)(unsafe.Add(a, _consts[89])) = k
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if k == 0 {
		goto k
	}
l:
	y = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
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
	*(*int32)(unsafe.Add(a, _consts[89])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto h
j:
	return l1 + 56
k:
	*(*int32)(unsafe.Add(a, _consts[89])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto l
}
func Fn11102(m *base.Module, l0 int32, l1 int32) int32 {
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
	r = Fn11682(m, d, f)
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
	u = 25491588
	v = *(*int32)(unsafe.Add(a, _consts[89]))
	i = v - 1
	*(*int32)(unsafe.Add(a, _consts[89])) = i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if i == 0 {
		goto g
	}
h:
	w = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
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
	A = Fn10119(m, l0, n)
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
	x = 25491588
	y = *(*int32)(unsafe.Add(a, _consts[89]))
	k = y - 1
	*(*int32)(unsafe.Add(a, _consts[89])) = k
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if k == 0 {
		goto k
	}
l:
	z = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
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
	*(*int32)(unsafe.Add(a, _consts[89])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto h
j:
	return l1 + 56
k:
	*(*int32)(unsafe.Add(a, _consts[89])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto l
}
func Fn11103(m *base.Module, l0 int32, l1 int32) int32 {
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
	q = Fn11682(m, d, f)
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
	t = 25491588
	u = *(*int32)(unsafe.Add(a, _consts[89]))
	i = u - 1
	*(*int32)(unsafe.Add(a, _consts[89])) = i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if i == 0 {
		goto g
	}
h:
	v = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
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
	z = Fn10119(m, l0, n)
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
	w = 25491588
	x = *(*int32)(unsafe.Add(a, _consts[89]))
	k = x - 1
	*(*int32)(unsafe.Add(a, _consts[89])) = k
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if k == 0 {
		goto k
	}
l:
	y = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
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
	*(*int32)(unsafe.Add(a, _consts[89])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto h
j:
	return l1 + 56
k:
	*(*int32)(unsafe.Add(a, _consts[89])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto l
}
func Fn11104(m *base.Module, l0 int32, l1 int32) int32 {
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
	r = Fn11682(m, d, f)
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
	u = 25491588
	v = *(*int32)(unsafe.Add(a, _consts[89]))
	i = v - 1
	*(*int32)(unsafe.Add(a, _consts[89])) = i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if i == 0 {
		goto g
	}
h:
	w = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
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
	A = Fn10119(m, l0, n)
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
	x = 25491588
	y = *(*int32)(unsafe.Add(a, _consts[89]))
	k = y - 1
	*(*int32)(unsafe.Add(a, _consts[89])) = k
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if k == 0 {
		goto k
	}
l:
	z = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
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
	*(*int32)(unsafe.Add(a, _consts[89])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto h
j:
	return l1 + 56
k:
	*(*int32)(unsafe.Add(a, _consts[89])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto l
}
func Fn11176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn11695(m, l1)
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
	p = Fn11175(m, l0, l3)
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
	Fn11693(m, l1)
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
	t = Fn10065(m, l0, l1, int32(uint32(s)>>31))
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
	Fn11796(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
j:
	Fn11796(m, l1)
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
func Fn11206(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, n, b, o, g, p, h, q, d, r, e, s, i int32
	var c, j, k, l, t, u, v int64
	_ = o
	f = l0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = 25639940
	g = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	*(*uint8)(unsafe.Add(a, _consts[91])) = uint8(f)
	if f == 0 {
		goto a
	}
	if g&1 != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[92]))
	if p != 0 {
		goto a
	}
	h = Fn9436(m, 65536)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, _consts[92])) = h
	*(*int64)(unsafe.Add(a, _consts[93])) = 70368744187665
	c = 0
	*(*int64)(unsafe.Add(a, _consts[94])) = c
	*(*int64)(unsafe.Add(a, _consts[95])) = c
	*(*int64)(unsafe.Add(a, _consts[96])) = 4294967296
	*(*int64)(unsafe.Add(a, _consts[97])) = c
	*(*int64)(unsafe.Add(a, _consts[98])) = c
	*(*int64)(unsafe.Add(a, _consts[99])) = c
	*(*int32)(unsafe.Add(a, _consts[100])) = 1
	*(*int32)(unsafe.Add(a, _consts[101])) = d
	*(*int32)(unsafe.Add(a, _consts[102])) = d
	*(*uint8)(unsafe.Add(a, _consts[103])) = uint8(d)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	r = m.G0
	e = r - 16
	m.G0 = e
	s = *(*int32)(unsafe.Add(a, _consts[50]))
	i = Fn27713(m, s, 1, e+8)
	a = m.M
	if i != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	j = *(*int64)(unsafe.Add(a, uint32(e)+8))
	k = 1000000000
	l = base.I64_div_u_s(j, k)
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	t = j - l*k
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(t)
d:
	m.G0 = e + 16
	u = int64(*(*int32)(unsafe.Add(a, uint32(b)+8)))
	v = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, _consts[104])) = u + v*1000000000
a:
	m.G0 = b + 16
	return g & 1
b:
	return 0
c:
	*(*int32)(unsafe.Add(a, _consts[37])) = i
	goto d
}
func Fn11551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, b, g, i, j, o, p, c, q, r, s, t, u, v, k, h int32
	var w, x, y, z, e, A, B, f, C, D, l, E, F, G, d int32
	n = m.G0
	b = n - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[87]))
	if g == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+52))
	if j == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	p = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if o != p {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if l3 != c {
		goto d
	}
e:
	h = 0
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if w&2 == h {
		d = h
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(b))) = 8694224
	Fn11869(m, 0, 9031446, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	d = h
b:
	m.G0 = b + 16
	return d
a:
	e = 1
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = A + e
	B = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	f = 0
	Fn10032(m, l2, l3, B, l4, f, f, f, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)))
	l = D - 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = l
	if l == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if F&-1008 != 0 {
		d = e
		goto b
	}
	Fn11207(m, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	d = e
	goto b
d:
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q&-1073741824 != 1073741824 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if r&64 != 0 {
		goto g
	}
	k = c
h:
	if k != l3 {
		goto a
	}
	goto e
g:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = Fn11325(m, 25636660, s)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	k = v
	goto h
c:
	return 0
f:
	Fn11591(m, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	d = e
	goto b
}
func Fn11604(m *base.Module, l0 int32, l1 int32) {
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
	h = 25641160
g:
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	i = 2
	j = *(*int32)(unsafe.Add(a, _consts[105]))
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
	*(*int32)(unsafe.Add(a, _consts[106])) = H
	I = m.G0
	m.G0 = I + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	z = *(*int32)(unsafe.Add(a, _consts[107]))
	A = *(*int32)(unsafe.Add(a, uint32(z+c)))
	f = A
	goto e
f:
	h = 25641164
	goto g
a:
	return
j:
	v = l0 + 28
	goto k
}
func Fn12017(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, d, s, i, j, k, t, f, b, u, v, l, w, n, o, x int32
	var g, y, c, h, p, z, q, e int32
	r = m.G0
	d = r - 176
	m.G0 = d
	if l0 < 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, _consts[108]))
	if s <= l0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, _consts[109]))
	if i == 0 {
		goto g
	}
	j = i + l0*20
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 <= k {
		f = k
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if t != 1 {
		f = l0
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = 8
	f = -1
c:
	b = f
a:
	if b < 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, _consts[110]))
	if u <= b {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[111]))
	l = v + b*12
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if w != 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	n = 2147483647
	if uint32(n) <= uint32(l2) {
		goto i
	}
	o = l2
j:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	g = m.Gophper.Sock_recv(m, b, l1, o, x<<1&2, d+16, int32(159), d+12)
	a = m.M
	if 0 <= g {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = 0 - g
	e = -1
b:
	m.G0 = d + 176
	return e
e:
	b = l0
	goto a
f:
	b = l0
	goto a
g:
	b = l0
	goto a
h:
	e = -1
	goto b
d:
	y = m.G0
	c = y - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	h = Fn27715(m, b, c+8, 1, c+4)
	a = m.M
	if h != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = z
m:
	m.G0 = c + 16
	e = q
	goto b
i:
	o = n
	goto j
k:
	e = g
	goto b
l:
	if h == 76 {
		goto n
	}
	p = h
o:
	*(*int32)(unsafe.Add(a, _consts[37])) = p
	q = -1
	goto m
n:
	p = 8
	goto o
}
func Fn12102(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, d, l, g, e, n, o, p, h, q, f, r int32
	var c int64
	i = m.G0
	b = i - 80
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if j == k {
		goto c
	}
	d = Fn12103(m, l1, 25492712, 25492724, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if d == 0 {
		f = 0
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto d
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	e = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+75)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+28))
	m.T0[o].(func(*base.Module, int32, int32, int32, int32))(m, d, b+20, g, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if h == 1 {
		goto e
	}
f:
	f = base.B2i32(h == 1)
b:
	m.G0 = b + 80
	return f
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 486
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 9136524
	*(*int32)(unsafe.Add(a, uint32(b))) = 8625815
	Fn12100(m, 8576802, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = 1
	goto b
a:
	return 0
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l2))) = q
	goto f
}
func Fn12111(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, i, b, j, k, l, n, o, p, q, r, c, d, s, e, f int32
	var t, u, v, g, w, x, y, z int32
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l5 == 0 {
		goto f
	}
	if l0 == b {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = Fn27948(m, l, n)
	a = m.M
	if o != 0 {
		goto c
	}
b:
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+53)) = uint8(p)
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l3 != q {
		goto a
	}
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+52)) = uint8(r)
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if c == 0 {
		goto g
	}
	if c == l2 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = u + 1
d:
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+54)) = uint8(v)
a:
	z = m.G0
	m.G0 = z + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+20))
	m.T0[x].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, g, l1, l2, l3, l4, l5)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto i
	}
	goto a
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j == k {
		goto b
	}
	goto c
g:
	d = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = l2
	if l4 != d {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if s == 1 {
		goto d
	}
	goto a
h:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if e == 2 {
		goto j
	}
	f = e
k:
	if f != 1 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if t == 1 {
		goto d
	}
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = l4
	f = l4
	goto k
i:
	return
}
func Fn12131(m *base.Module, l0 int32) {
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
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[112]))))
	if j != 0 {
		goto f
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[114]))) = e
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[115]))))
	if o == e {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[116])))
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
	z = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[117])))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[116])))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[118])))
	m.T0[B].(func(*base.Module, int32, int32))(m, z, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	Fn27978(m, l0)
	a = m.M
e:
	D = *(*int32)(unsafe.Add(a, _consts[113]))
	if d == D {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[119]))
	if d == E {
		goto b
	}
	F = Fn27885(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
f:
	Fn12128(m, c+12, l0, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l == 0 {
		goto e
	}
	Fn12128(m, 0, l0, 1)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto e
	}
a:
	return
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[117])))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[118])))
	m.T0[r].(func(*base.Module, int32, int32))(m, q, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto h
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[117])))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[118])))
	m.T0[u].(func(*base.Module, int32, int32))(m, t, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto j
k:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[117])))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[118])))
	m.T0[x].(func(*base.Module, int32, int32))(m, w, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn12253(m *base.Module, l0 int32, l1 int32) {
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
	Fn12326(m, l0, 1, 26, 3, l1, f, f, f, 9324040, b)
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
	Fn12326(m, l0, 1, 27, 2, l1, g, g, g, 9324040, d+-32)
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
	Fn12326(m, l0, 4, 26, 2, l1, c, c, c, 9324040, d+-16)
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
	Fn12326(m, l0, h, 27, h, l1, e, e, e, 9324040, d+-48)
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
func Fn12298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b, l, i, c, n, o, j, p, q, r, e, s, k, t, f, u int32
	var g, v, h, d, w int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if b <= l {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if k != 0 {
		g = k
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[121]))
	f = m.T0[t].(func(*base.Module, int32) int32)(m, b<<4)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = f
	if f == 0 {
		goto b
	}
	g = f
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	*(*int32)(unsafe.Add(a, uint32(v+h<<2))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = h + 1
	d = g + h<<4
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = l1
	return
b:
	Fn12324(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
d:
	if b <= 0 {
		goto e
	}
	if 107374182 < uint32(b) {
		goto b
	}
	i = 1
	c = int32(uint32(b+i)>>(uint(i)%32)) + b
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	o = *(*int32)(unsafe.Add(a, _consts[120]))
	j = m.T0[o].(func(*base.Module, int32, int32) int32)(m, n, c<<2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = j
	q = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	r = *(*int32)(unsafe.Add(a, _consts[120]))
	e = m.T0[r].(func(*base.Module, int32, int32) int32)(m, q, c<<4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = e
	g = e
	goto c
e:
	c = 10
	goto f
a:
	return
}
func Fn12310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, n, o, g, p, b, q, r, s, t, u, v, e, f, w, h int32
	var x, y, i, z, A, j, k, B, l, C, D, E, d, F, G, H int32
	var I int32
	c = Fn12357(m, l0, l1)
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
	g = Fn12593(m, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	b = Fn12347(m, g, l4)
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
	t = Fn12615(m, s, l3, l2)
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
	D = *(*int32)(unsafe.Add(a, _consts[8]))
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
	Fn12355(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto g
h:
	x = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[x].(func(*base.Module, int32))(m, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto i
j:
	z = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[z].(func(*base.Module, int32))(m, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto k
l:
	Fn12594(m, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto m
n:
	F = Fn12245(m, c, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if 0 <= F {
		goto p
	}
	Fn12343(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto o
p:
	return c
}
func Fn12434(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, s, t, f, h, i, j, g, u, v, w, x, y, z, A int32
	var c, k, l, n, B, o, p, q, C, e, D, E, F, G, H, I int32
	var d int64
	if l1 != 0 {
		goto f
	}
g:
	return 0
f:
	r = *(*int32)(unsafe.Add(a, _consts[121]))
	b = m.T0[r].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if b == 0 {
		goto h
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 5
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if t == 38 {
		goto i
	}
	z = Fn12622(m, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = z
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c != 0 {
		goto j
	}
	Fn12410(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
h:
	goto g
a:
	return 0
i:
	f = l1 + 1
	if f == 0 {
		goto k
	}
	h = Fn27955(m, f)
	a = m.M
	i = 0
	if i < h {
		goto l
	}
	j = i
m:
	g = j
n:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1+g))))
	if u == 59 {
		goto o
	}
	x = Fn12621(m, f, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = x
	goto c
k:
	g = 0
	goto n
l:
	j = h
	goto m
o:
	v = Fn12621(m, f, g-1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = v
	goto c
j:
	if l0 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+48))
	if l == 0 {
		goto d
	}
	n = Fn12230(m, l, c)
	a = m.M
	if n != 0 {
		e = n
		goto e
	}
d:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if B == 1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+48))
	if p == 0 {
		goto b
	}
	q = Fn12230(m, p, c)
	a = m.M
	if q != 0 {
		e = q
		goto e
	}
b:
	C = Fn12167(m, c)
	a = m.M
	e = C
e:
	if e != 0 {
		goto p
	}
q:
	E = *(*int32)(unsafe.Add(a, _consts[122]))
	if E == 0 {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, _consts[123]))
	if F == 0 {
		goto s
	}
	G = *(*int32)(unsafe.Add(a, _consts[123]))
	m.T0[G].(func(*base.Module, int32))(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return b
p:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	D = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	goto q
r:
	return b
s:
	return b
}
func Fn12501(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var U, b, j, V, v, e, k, W, l, w, x, y, z, A, B, c int32
	var n, X, o, C, D, E, F, Y, G, H, f, p, Z, q, I, J int32
	var K, L, N, O, d, r, aa, s, P, Q, R, ab, S, ac, ad, ae int32
	var g, h, T, af, ag, ah, ai, aj, t, u, i int32
	U = m.G0
	b = U - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if V != 47 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 1
	v = b + 12
	e = *(*int32)(unsafe.Add(a, uint32(v)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	W = Fn12502(m, l0, e)
	a = m.M
	if W != 0 {
		goto a
	}
	l = k - 33
	if 31 < uint32(l) {
		goto b
	}
	if int32(1)<<(uint(l)%32)&-1778380823 != 0 {
		goto a
	}
	if l != 4 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if uint32((w-48)&255) < 10 {
		goto j
	}
	switch w&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto j
	default:
	}
b:
	E = 1
r:
	if E != 0 {
		goto k
	}
s:
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if Y != 47 {
		goto k
	}
	G = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + G
	H = b + 12
	f = *(*int32)(unsafe.Add(a, uint32(H)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	Z = Fn12502(m, l0, f)
	a = m.M
	if Z != 0 {
		goto c
	}
	q = p - 33
	if 31 < uint32(q) {
		goto d
	}
	if int32(1)<<(uint(q)%32)&-1778380823 != 0 {
		goto c
	}
	if q != 4 {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if uint32((I-48)&255) < 10 {
		goto l
	}
	switch I&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto l
	default:
	}
d:
	R = 0
t:
	if R == 0 {
		goto s
	}
	i = G
i:
	m.G0 = b + 16
	return i
q:
	i = 1
	goto i
k:
	if l0 == 0 {
		goto u
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if S != 0 {
		goto v
	}
	g = j
w:
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g != h {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	u = h
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	i = 0
	goto i
a:
	y = 0
	if k == y {
		goto b
	}
	z = e
	A = k
y:
	if A == 37 {
		goto z
	}
	B = 1
A:
	c = z + B
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	X = Fn12502(m, l0, c)
	a = m.M
	if X != 0 {
		goto e
	}
	o = n - 33
	if 31 < uint32(o) {
		goto f
	}
	if int32(1)<<(uint(o)%32)&-1778380823 != 0 {
		goto e
	}
	if o != 4 {
		goto f
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((C-48)&255) < 10 {
		goto n
	}
	switch C&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto n
	default:
	}
f:
	*(*int32)(unsafe.Add(a, uint32(v))) = c
	E = 0
	goto r
j:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if uint32((x-48)&255) < 10 {
		goto a
	}
	switch x&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto a
	default:
		goto b
	}
z:
	B = 3
	goto A
e:
	if y != n {
		z = c
		A = n
		goto y
	}
	goto f
n:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32((D-48)&255) < 10 {
		goto e
	}
	switch D&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto e
	default:
		goto f
	}
c:
	K = 0
	if p == K {
		goto d
	}
	L = f
	N = p
B:
	if N == 37 {
		goto C
	}
	O = 1
D:
	d = L + O
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aa = Fn12502(m, l0, d)
	a = m.M
	if aa != 0 {
		goto g
	}
	s = r - 33
	if 31 < uint32(s) {
		goto h
	}
	if int32(1)<<(uint(s)%32)&-1778380823 != 0 {
		goto g
	}
	if s != 4 {
		goto h
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32((P-48)&255) < 10 {
		goto o
	}
	switch P&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto o
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(H))) = d
	R = 0
	goto t
l:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if uint32((J-48)&255) < 10 {
		goto c
	}
	switch J&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto c
	default:
		goto d
	}
C:
	O = 3
	goto D
g:
	if K != r {
		L = d
		N = r
		goto B
	}
	goto h
o:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if uint32((Q-48)&255) < 10 {
		goto g
	}
	switch Q&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto g
	default:
		goto h
	}
u:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = ab
	goto m
v:
	ac = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[ac].(func(*base.Module, int32))(m, S)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		ae = *(*int32)(unsafe.Add(a, uint32(l1)))
		g = ae
		goto w
	}
p:
	return 0
x:
	T = h - g
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if af&2 != 0 {
		goto E
	}
	ai = Fn12504(m, g, T)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto p
	}
	t = ai
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = t
	if t != 0 {
		u = h
		goto m
	}
	i = -1
	goto i
E:
	ag = Fn12621(m, g, T)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto p
	}
	t = ag
	goto F
}
func Fn12593(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, b, o, d, p, q, r, e, s, t, f, u, g, v, h, w int32
	var x, y, i, z, A, B, C, D, E, j, k, l int32
	var c int64
	_ = x
	n = *(*int32)(unsafe.Add(a, _consts[121]))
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
	d = Fn12132(m, 6000)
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
	s = Fn12174(m, l0, e)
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
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[A].(func(*base.Module, int32))(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return 0
e:
	q = *(*int32)(unsafe.Add(a, _consts[8]))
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
	Fn12135(m, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto g
h:
	Fn12184(m, g)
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
	Fn12135(m, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto m
n:
	D = Fn12132(m, 6000)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	j = D
	goto o
}
func Fn12617(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	d = Fn27955(m, l1)
	a = m.M
	if 2147483647 <= uint32(d) {
		goto c
	}
	if l2 != 0 {
		goto d
	}
	c = Fn12584(m, l1, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if c == 0 {
		goto e
	}
	i = Fn27955(m, c)
	a = m.M
	if 2147483647 <= uint32(i) {
		goto f
	}
	s = Fn12586(m, l0, i, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[8]))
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
	p = Fn12586(m, l0, o, b+16)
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
func Fn12780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, d, i, p, j, q, r, f, e, g, s, k, t, b, l, u int32
	var v, n, w, x, y, z, A, h, B, C, c int32
	o = m.G0
	d = o - 160
	m.G0 = d
	i = -1
	if l0 == 0 {
		c = i
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if p == 0 {
		c = i
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j != 0 {
		c = j
		goto a
	}
	if l2 == 0 {
		goto d
	}
	f = Fn27955(m, l2)
	a = m.M
	e = Fn27955(m, l1)
	a = m.M
	g = f + e
	if g < 149 {
		b = d
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[121]))
	k = m.T0[s].(func(*base.Module, int32) int32)(m, g+2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if k != 0 {
		b = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -5
	c = -1
a:
	m.G0 = d + 160
	return c
d:
	q = Fn12777(m, l0, l1, l3, 0)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto a
	}
b:
	return 0
c:
	if e != 0 {
		goto e
	}
f:
	l = e + b
	u = 124
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(u)
	if f != 0 {
		goto g
	}
h:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(b+g+1))) = uint8(v)
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = *(*int32)(unsafe.Add(a, uint32(n)+40))
	if w != 0 {
		goto i
	}
	z = Fn12777(m, l0, b, l3, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	h = z
j:
	if b == d {
		c = h
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[B].(func(*base.Module, int32))(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	c = h
	goto a
e:
	base.MemoryCopy(m, b, l1, e)
	goto f
g:
	base.MemoryCopy(m, l+1, l2, f)
	goto h
i:
	x = Fn12778(m, l0, n, b, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	h = x
	goto j
}
func Fn12894(m *base.Module, l0 int32) int32 {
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
	z = 8998211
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
	H = 8783615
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
	K = 9210462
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
	b = Fn12484(m, l0, 8399906)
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
	O = Fn12512(m, b, 9137993)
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
	ah = *(*int32)(unsafe.Add(a, _consts[8]))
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
	c = Fn12484(m, i, 8399906)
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
	Q = Fn12512(m, c, 9137993)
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
	D = 9210462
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
func Fn13271(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn13316(m *base.Module, l0 int32) int32 {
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
	y = Fn13317(m, l0, 0)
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
	u = Fn13317(m, l0, 0)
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
	C = Fn13317(m, l0, 0)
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
func Fn13687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var c, l, b, n, o, g, p, f, e, q, r, s, h, t, u, i int32
	var v, w, x, y, z, A, B, C, j, D, E, F, G, H, I, k int32
	var J, K, L, N, O, d, P int32
	c = 0
	l = m.G0
	b = l - 208
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = Fn13382(m, l0)
	a = m.M
	g = o & 255
	if uint32(g) <= 14 {
		goto c
	}
	f = c
d:
	e = Fn15015(m)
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
	t = Fn15022(m, e, f)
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
	v = Fn15023(m, e, l5, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v <= 0 {
		d = c
		goto b
	}
	x = Fn15025(m, e, b+80, b+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x <= 0 {
		d = c
		goto b
	}
	z = Fn15022(m, e, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z <= 0 {
		d = c
		goto b
	}
	B = Fn15025(m, e, b+16, b+8)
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
	H = Fn13674(m, D, E, f, l0+1656, l3, l4, b+16, F, b+144, G, 1)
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
	N = Fn13674(m, J, K, f, b+144, 23324252, 8, b+80, L, l1, l2, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = N
b:
	Fn15016(m, e)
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
func Fn13770(m *base.Module, l0 int32) int32 {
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
	Fn15841(m, y, 8979225, 284)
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
	Fn15841(m, o, 8979225, 136)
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
	Fn15844(m, v, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn13851(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, b, j, k, f, l, g, n, o, p, h, q, r, s, c int32
	var t, u, v, i, w int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d != 0 {
		goto c
	}
d:
	Fn14959(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn14960(m, 8975409, 1721, 8509235)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = 0
	Fn13931(m, l0, 50, 110, f, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	g = e + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if n != 0 {
		goto b
	}
	if b == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2148)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+2152))
	Fn15841(m, r, 8975409, 1732)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = Fn15838(m, b, 8975409, 1733)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2152)) = c
	if c == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2148)) = b
	if b == 0 {
		goto b
	}
	base.MemoryCopy(m, c, g, b)
b:
	return 1
c:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if d-1 == b {
		goto e
	}
	goto d
a:
	return 0
f:
	Fn14959(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn14960(m, 8975409, 1727, 8509235)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = 0
	Fn13931(m, l0, 50, 271, h, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+2148)) = 0
	Fn14959(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn14960(m, 8975409, 1736, 8509235)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = 0
	Fn13931(m, l0, 80, 786691, i, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return 0
}
func Fn14020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	t = Fn15882(m, l1, o&4294967295, 4)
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
	x = Fn15882(m, l1, base.I64_extend_i32_u(l2), 4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		b = h
		goto d
	}
	z = Fn15885(m, l1, l3, 8, 1)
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
	B = Fn15871(m, l1, 2)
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
	Fn14959(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn14960(m, 8977723, b, 8713828)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = 0
	Fn13931(m, l0, 80, 786691, c, c)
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
func Fn14039(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, q, b, r, c, s, t, u, g, v, w, x, y, h, f int32
	var i, z, j, A, k, B, l, C, n, D, o, E, p, F, d int64
	_ = x
	e = 0
	q = m.G0
	b = q - 16
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	c = Fn14028(m, e, e, r, l3)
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
	x = Fn14028(m, b+8, l1, w, l3)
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
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	Fn14960(m, 8975506, 641, 8459260)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	g = 0
	Fn14961(m, 13, 223, g, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	f = e
	goto c
}
func Fn14343(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, b, n, d, o, e, c, p, q, r, f, g, s, t, u, h int32
	var v, i, j, w, x, y, z, A, k int32
	if l0 == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = Fn15839(m, 20, 8987060, 246)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l&8 | 1
	if l0 == b {
		k = b
		goto d
	}
	d = 4
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if o&d != 0 {
		goto e
	}
	e = d
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if p < c {
		goto g
	}
h:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 < f {
		goto i
	}
	h = f
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	return b
d:
	return k
b:
	k = 0
	goto d
a:
	return 0
k:
	i = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if i&2 != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if i&8 != 0 {
		goto l
	}
	Fn15841(m, j, 8987060, 209)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if z&1 == 0 {
		goto b
	}
	Fn15841(m, b, 8987060, 231)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
e:
	e = 8
	goto f
g:
	q = Fn14342(m, b, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto k
	}
	goto h
i:
	g = c << 2
	if g != 0 {
		goto m
	}
n:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = u
	goto j
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, s, t, g)
	goto n
l:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn15848(m, j, w<<2, 8987060, 205)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn14645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn14959(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn14960(m, 8985552, 695, 8442128)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	r = 0
	Fn14961(m, 14, 115, r, r)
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
	i = Fn27947(m, b, l1)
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
	z = Fn27955(m, b)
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
func Fn14710(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	G = Fn14808(m, l0, l1)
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
	Fn14317(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	v = Fn14319(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	c = Fn14319(m, b)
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
	R = Fn14684(m, c, P, Q)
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
	X = Fn14684(m, c, c, W)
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
	ad = Fn14684(m, c, c, ac)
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
	ai = Fn14684(m, c, c, v)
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
	Fn14316(m, u)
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
	i = Fn14313(m)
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
func Fn14785(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, c, j, k, l, n, d, o, b, p, e, q, r, f, s int32
	var g, t, u, v, w, x, y, z, A, B, C, D int32
	if l2 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k == 0 {
		goto e
	}
	b = Fn15839(m, 112, 8987316, 44)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if b != 0 {
		goto f
	}
g:
	return 0
d:
	Fn14959(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn14960(m, 8987316, 36, 8419110)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 0
	Fn14961(m, 16, 108, c, c)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return 0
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
	Fn14960(m, 8987316, 40, 8419110)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 16, 786689, d, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l0
	if l1 != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if r&2 == 0 {
		goto j
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	v = m.T0[u].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		return b
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn14339(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn14339(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn15841(m, B, 8987316, 72)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15841(m, b, 8987316, 73)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto g
h:
	e = Fn15852(m, l1, 8987316, 50)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	if e == 0 {
		goto b
	}
	goto i
j:
	f = Fn14340(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	if f == 0 {
		goto b
	}
	g = Fn14340(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if g == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn15162(m *base.Module, l0 int32, l1 int32) int32 {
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
	b = Fn14312(m, bI)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if b == 0 {
		d = e
		goto b
	}
	Fn14317(m, b)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	c = Fn14319(m, b)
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
	b0 = Fn14344(m, c, bZ)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if b0 == 0 {
		d = e
		goto b
	}
	b2 = Fn14430(m, c, 1)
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
	Fn14316(m, b)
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
func Fn15237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	c = Fn15889(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c == 0 {
		f = b
		goto c
	}
	u = Fn15894(m, c, 8631466, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		d = b
		goto b
	}
	w = Fn15894(m, c, 8767588, k)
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
	A = Fn15893(m, c, n)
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
	i = Fn15899(m, c)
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
	Fn15947(m, i)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	d = H
b:
	Fn15890(m, c)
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
	y = Fn15894(m, c, 8623630, l)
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
	C = Fn15894(m, c, 8990353, o)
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
	E = Fn15894(m, c, 8426733, p)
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
func Fn15537(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn15524(m, l0, l1)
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
	b = Fn15523(m, l0, l1, l2)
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
func Fn15656(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn14959(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn14960(m, 8987182, 665, 8885090)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 6, 147, g, g)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 8445505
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
	B = Fn15652(m, l0, b+112)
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
	i = Fn15506(m, D, b+32)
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
	r = Fn14963(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14960(m, 8987182, 1183, 8995661)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 6, 147, h, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn14964(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn15657(m, l0, -1, 49648, 13, 0, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = y
	goto b
}
func Fn15662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	Fn14959(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn14960(m, 8987182, 746, 8754316)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 6, 147, h, h)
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
	D = Fn15651(m, l0, b+32)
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
	p = Fn14963(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = Fn15659(m, l0, -1, l3, l4, l5, l6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if e == -2 {
		goto h
	}
	u = Fn14966(m)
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
	x = Fn15657(m, l0, -1, l3, l4, l6, l5)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = x
	goto b
h:
	s = Fn14964(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto i
g:
	Fn14959(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn14960(m, 8987182, 757, 8754316)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 6, 221, f, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = f
	goto b
}
func Fn15745(m *base.Module, l0 int32, l1 int32) int32 {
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
	R = *(*int32)(unsafe.Add(a, _consts[124]))
	if R != 10107 {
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
	g = Fn27977(m, e+76)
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
	Fn27981(m, f, h)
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
	Fn27981(m, E, F)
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
	Fn14959(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn14960(m, 8985144, 160, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	u = 0
	Fn14961(m, 15, 127, u, u)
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
	r = Fn15838(m, I, 8985144, 160)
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
	*(*int32)(unsafe.Add(a, _consts[37])) = 48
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
	Fn14959(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn14960(m, 8985144, 160, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	J = 0
	Fn14961(m, 15, 127, J, J)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	s = 0
	goto g
}
func Fn15786(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn27955(m, l1)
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
	r = Fn15783(m, w, b+4)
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
	t = Fn15787(m, 0)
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
func Fn16089(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = Fn16079(m, b, 23537312, 48, 4, 10215)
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
	q = Fn16044(m, 25699284, 10214)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		c = g
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[125]))
	if s == 0 {
		c = g
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[126]))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if base.B2i32(u == 1) == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, _consts[127]))
	if k != 0 {
		goto i
	}
d:
	c = 0
	goto b
h:
	Fn14959(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn14960(m, 8983894, 127, 8536665)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 8, 786703, j, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = g
	goto b
j:
	h = *(*int32)(unsafe.Add(a, _consts[127]))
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
	d = Fn16455(m, k, b+4)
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
func Fn16237(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, i, p, j, w, x, q, y, r, b, z, A, B, C, k, d int32
	var f, D, E, F, c, s, G, l, e, n, g, H, I, J, h, K int32
	var L, N, t, u, O, v int32
	o = 0
	if l0 == o {
		goto b
	}
	i = o
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if p == 0 {
		goto b
	}
	j = p + i<<4
	w = *(*int32)(unsafe.Add(a, uint32(j)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if base.B2i32(x == 1) == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	if q == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(q)+16))
	r = y
g:
	b = Fn16445(m, r)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if b != 0 {
		goto h
	}
i:
	if b != 0 {
		goto j
	}
k:
	if b == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn16028(m, A, 10299, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if b == 0 {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	k = C
n:
	if 0 < k {
		goto o
	}
p:
	if b != 0 {
		goto q
	}
r:
	Fn16460(m, b, 10300)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	v = i + 1
	if v != 4 {
		i = v
		goto e
	}
b:
	return
f:
	r = 0
	goto g
a:
	return
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10297
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10298
	goto k
l:
	return
m:
	k = -1
	goto n
o:
	d = 0
s:
	f = 0
	if b == f {
		c = f
		goto c
	}
	if d < 0 {
		c = f
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if D <= d {
		c = f
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E+d<<2)))
	c = F
c:
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s == 0 {
		goto t
	}
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	l = G
u:
	if 0 < l {
		goto v
	}
w:
	u = d + 1
	if u != k {
		d = u
		goto s
	}
	goto p
t:
	l = -1
	goto u
v:
	e = 0
x:
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = 0
	if n == g {
		h = g
		goto d
	}
	if e < 0 {
		h = g
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	if H <= e {
		h = g
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I+e<<2)))
	h = J
d:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.T0[l1].(func(*base.Module, int32, int32, int32))(m, K, L, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	t = e + 1
	if l != t {
		e = t
		goto x
	}
	goto w
q:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10298
	goto r
}
func Fn16641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, b, q, r, h, s, t, u, i, v, j, d, g, f, w, x int32
	var y, e, z, A, B, C, D, E, F, G, H, I, k, l, n, J int32
	var o, c int32
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	q = Fn14268(m, l2, 9295826, b+16)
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
	t = Fn14057(m, l2, s, h, 8520479)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b))) = l3 << 1
	z = Fn14268(m, l2, 8558176, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z <= 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = Fn14043(m, l2, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C <= 0 {
		goto i
	}
	E = Fn14245(m, l2, 9297747)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E <= 0 {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	H = Fn16751(m, l2, G)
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
func Fn16689(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = Fn16686(m, c)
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
	B = Fn16077(m, p)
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
	J = Fn14112(m, 0, f+12, t, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	b = J
	goto a
}
func Fn16884(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, c, r, k, b, s, t, u, d, e, v, l, n, w, x, y int32
	var z, A, o, B, C, p, f, g, h, i, D, E, q, F, G, H int32
	var I int32
	if l0 != 0 {
		goto f
	}
	Fn14959(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn14960(m, 8988315, 122, 8436185)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = 0
	Fn14961(m, 11, 786690, o, o)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn16980(m, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	p = 0
g:
	return p
b:
	Fn14959(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn14960(m, 8988315, i, 8436185)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	q = 0
	Fn14961(m, 11, g, q, q)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn16980(m, f)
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
	c = Fn16444(m)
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
	s = Fn16687(m, l1, 16)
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
	e = Fn14168(m, 23564632, l1)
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
	w = Fn16452(m, b, e, n)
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
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 10690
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
	Fn16448(m, h)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn17095(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, v, i, q, c, d, j, k, e, f, w, x, y, r, z, A int32
	var B, g, h, l, n, s, t, o, p, C, D, E, u int32
	b = 0
	v = m.G0
	i = v - 16
	m.G0 = i
	if l0 == b {
		goto c
	}
	if l1 == 0 {
		o = b
		p = b
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q == 0 {
		o = b
		p = b
		goto d
	}
	c = l1
	d = q
	j = b
	k = b
	e = b
	f = b
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch w - 100 {
	case 0:
		goto h
	default:
		g = j
		h = k
		l = e
		n = f
	case 12:
		goto i
	}
b:
	s = c + 20
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t != 0 {
		c = s
		d = t
		j = g
		k = h
		e = l
		f = n
		goto g
	}
	o = g
	p = h
d:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = Fn17074(m, l0+8, p, o, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	u = base.B2i32(D != 0)
j:
	m.G0 = i + 16
	return u
c:
	u = 0
	goto j
e:
	g = j
	h = k
	l = e
	n = f
	goto b
f:
	Fn14959(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn14960(m, 8967038, r, 8612519)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	Fn14961(m, 57, 252, 8908320, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
i:
	y = Fn27948(m, 8549525, d+1)
	a = m.M
	if y != 0 {
		goto e
	}
	if f == 0 {
		g = c
		h = k
		l = e
		n = c
		goto b
	}
	r = 92
	goto f
h:
	x = Fn27948(m, 8445567, d+1)
	a = m.M
	if x != 0 {
		goto e
	}
	if e == 0 {
		g = j
		h = c
		l = c
		n = f
		goto b
	}
	r = 81
	goto f
a:
	return 0
}
func Fn17228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, g, h, i, b, j, k, l, n, o, p, q, c, r, s, t int32
	var u, v, w, x, d, y, z, A, e, B int32
	if l4 == 0 {
		goto d
	}
	if uint32(l3) < uint32(l5) {
		goto e
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+780)))
	if k&1 == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+776))
	switch l {
	case 0, 3:
		goto b
	case 1:
		goto f
	default:
	}
g:
	c = l0 + 624
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if r&2 != 0 {
		goto h
	}
	u = Fn17218(m, c, l4, l1, l5)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto c
	}
i:
	Fn14959(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn14960(m, 8987504, 523, 8607158)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 57, 102, d, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return 0
d:
	f = Fn17227(m, l0, l1, l2, l0)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
a:
	return 0
e:
	Fn14959(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn14960(m, 8987504, 505, 8607158)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 106, b, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l5
	return 1
b:
	Fn14959(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn14960(m, 8987504, 518, 8607158)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 57, 102, e, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return 0
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	p = Fn17215(m, l0+624, l0+32, n, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+776)) = 2
	goto g
h:
	s = Fn17217(m, c, l4, l1, l5)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto i
	}
	goto c
	goto c
}
func Fn17277(m *base.Module, l0 int32, l1 int32) int32 {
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
	s = Fn27948(m, 8685433, h)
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
	t = Fn15912(m, g, c+12)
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
	Fn14959(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn14960(m, 8978565, 299, 8529304)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 57, 105, k, k)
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
	Fn14959(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn14960(m, 8965131, 38, 8611109)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	Fn14961(m, 57, 252, 8908320, c)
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
	Fn14959(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn14960(m, 8978565, 295, 8529304)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 57, 103, j, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	b = j
	goto b
}
func Fn17519(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn17520(m, l0, f, n)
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
	Fn17520(m, l0, g, 1)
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
func Fn17625(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn17688(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, f, o, p, g, q, h, i, r, s, b, t, j, u, v, w int32
	var k, x, c, y, z, d, A, B, C, D, E, F, l, G, H, e int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if n != 0 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h != 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i != 0 {
		j = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = Fn15034(m, r, 9167800, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	if b != 0 {
		j = b
		goto c
	}
	return 0
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if !(uint32(f) < uint32(l2)) {
		*(*int32)(unsafe.Add(a, uint32(l0)+356)) = f - l2
		goto e
	}
	Fn14959(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn14960(m, 8973738, 298, 8791801)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 57, 115, g, g)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return 0
	}
a:
	return 0
b:
	return e
f:
	l = h
g:
	G = Fn15023(m, l, l1, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = base.B2i32(G != 0)
	goto b
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	if u == 0 {
		goto h
	}
	c = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	d = Fn17681(m, j, l0+276, 1, base.B2i32(y != c), l0+16, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	if d == 0 {
		e = c
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	D = Fn15023(m, d, B, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		e = c
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = F
	goto g
h:
	Fn14959(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn14960(m, 8973738, 277, 8474217)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 57, 128, k, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return 0
}
func Fn17701(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn17702(m, l0, f, n)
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
	Fn17702(m, l0, g, 1)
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
func Fn17712(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	U = 23642784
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
	P = 23642784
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
func Fn17787(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn17850(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn17851(m, l0, f, n)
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
	Fn17851(m, l0, g, 1)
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
func Fn18107(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	Fn14959(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1508, 8859443)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 57, 524550, e, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 0
b:
	Fn14959(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1508, 8859443)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = 0
	Fn14961(m, 57, 524550, c, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return 0
	}
a:
	return 0
c:
	i = Fn18097(m, l0, l1, l2, 116, 9010660, 0, 11809, l5, l6, 11813, 11814)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return i
d:
	k = Fn18097(m, l0, l1, l2, 116, 9011324, 0, 11809, l5, l6, 11813, 11815)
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
	b = Fn17066(m, q, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if b == 0 {
		goto g
	}
	u = Fn18094(m, b, l2, b, b, b, 11816, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn14230(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return u
f:
	Fn14959(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1247, 8854502)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 57, 786690, d, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return 0
g:
	s = Fn14230(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return 0
}
func Fn18350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	Fn14959(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1735, 8859636)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 57, 524550, e, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 0
b:
	Fn14959(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1735, 8859636)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = 0
	Fn14961(m, 57, 524550, c, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return 0
	}
a:
	return 0
c:
	i = Fn18097(m, l0, l1, l2, 116, 9010660, 0, 11809, l5, l6, 11813, 11814)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return i
d:
	k = Fn18097(m, l0, l1, l2, 116, 9011324, 0, 11809, l5, l6, 11813, 11815)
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
	b = Fn17066(m, q, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if b == 0 {
		goto g
	}
	u = Fn18094(m, b, l2, b, b, b, 11816, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn14230(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return u
f:
	Fn14959(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1247, 8854502)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 57, 786690, d, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return 0
g:
	s = Fn14230(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return 0
}
func Fn18537(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, b, j, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, I, d, e, c, f, J int32
	var K, g, L, h, N, O, P, Q int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn15839(m, 68, 8984167, 110)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = Fn17078(m, k, l, b+16, b+20)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = Fn17078(m, p, q, b+24, b+28)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	v = Fn17078(m, t, u, b+32, b+36)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	z = Fn17078(m, x, y, b+40, b+44)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	D = Fn17078(m, B, C, b+48, b+52)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	H = Fn17078(m, F, G, b+56, b+60)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto b
	}
	d = 8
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
		N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
		O = *(*int32)(unsafe.Add(a, uint32(l0)+64))
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
		return b
	}
b:
	Fn18538(m, b, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn15841(m, b, 8984167, 123)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto d
e:
	J = Fn15020(m, f)
	a = m.M
	if J != 0 {
		K = *(*int32)(unsafe.Add(a, uint32(c)+4))
		g = K
		goto f
	}
	h = 0
	goto g
}
func Fn18651(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, s, c, k, h, d, e, t, u, b, l, n, v, o, w, x int32
	var i, y, p, z, q, r, j, A, B, C, D, E, f int32
	g = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	if l0 == g {
		f = g
		goto c
	}
	if l1 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k == 0 {
		goto b
	}
	h = l1
	d = k
	e = g
f:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if t != 115 {
		b = e
		goto d
	}
	u = Fn27948(m, 8774342, d+1)
	a = m.M
	if u != 0 {
		b = e
		goto d
	}
	if e != 0 {
		goto g
	}
	b = h
d:
	l = h + 20
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		h = l
		d = n
		e = b
		goto f
	}
	if b == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if v != 0 {
		j = -1
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if o == 0 {
		goto h
	}
	p = Fn15111(m, o)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	q = 0
	if q < p {
		goto i
	}
	r = q
j:
	j = r
e:
	A = Fn15914(m, b, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto b
	}
	f = 0
c:
	m.G0 = c + 16
	return f
g:
	Fn14959(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn14960(m, 8966378, 242, 8613264)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	Fn14961(m, 57, 252, 8908320, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = 0
	goto c
b:
	f = 1
	goto c
h:
	Fn14959(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn14960(m, 8983966, 432, 8772810)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 57, 129, i, i)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		j = i
		goto e
	}
a:
	return 0
i:
	r = p
	goto j
}
func Fn18656(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, s, c, k, h, d, e, t, u, b, l, n, v, o, w, x int32
	var i, y, p, z, q, r, j, A, B, C, D, E, f int32
	g = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	if l0 == g {
		f = g
		goto c
	}
	if l1 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k == 0 {
		goto b
	}
	h = l1
	d = k
	e = g
f:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if t != 115 {
		b = e
		goto d
	}
	u = Fn27948(m, 8774342, d+1)
	a = m.M
	if u != 0 {
		b = e
		goto d
	}
	if e != 0 {
		goto g
	}
	b = h
d:
	l = h + 20
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		h = l
		d = n
		e = b
		goto f
	}
	if b == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if v != 0 {
		j = -1
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if o == 0 {
		goto h
	}
	p = Fn15111(m, o)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	q = 0
	if q < p {
		goto i
	}
	r = q
j:
	j = r
e:
	A = Fn15914(m, b, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto b
	}
	f = 0
c:
	m.G0 = c + 16
	return f
g:
	Fn14959(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn14960(m, 8966761, 61, 8613420)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	Fn14961(m, 57, 252, 8908320, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = 0
	goto c
b:
	f = 1
	goto c
h:
	Fn14959(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn14960(m, 8983966, 432, 8772810)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 57, 129, i, i)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		j = i
		goto e
	}
a:
	return 0
i:
	r = p
	goto j
}
func Fn18675(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, b, j, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, I, d, e, c, f, J int32
	var K, g, L, h, N, O int32
	var P, Q int64
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn15839(m, 76, 8984331, 351)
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
	n = Fn17078(m, k, l, b+12, b+16)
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
	r = Fn17078(m, p, q, b+20, b+24)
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
	v = Fn17078(m, t, u, b+28, b+44)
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
	z = Fn17078(m, x, y, b+32, b+48)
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
	D = Fn17078(m, B, C, b+36, b+52)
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
	H = Fn17078(m, F, G, b+40, b+56)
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
	Fn18676(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn15841(m, b, 8984331, 384)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto d
e:
	J = Fn15020(m, f)
	a = m.M
	if J != 0 {
		K = *(*int32)(unsafe.Add(a, uint32(c)+4))
		g = K
		goto f
	}
	h = 0
	goto g
}
func Fn19012(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = Fn17894(m, l0)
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
	S = Fn17897(m, h, b, v, P, b+R<<1, f+-32, g, n)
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
	Fn17895(m, h)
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
func Fn19113(m *base.Module, l0 int32, l1 int32) int32 {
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
	w = Fn27948(m, 8410788, j)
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
	Fn14959(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	Fn14960(m, 8974238, 90, 8405540)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	l = 0
	Fn14961(m, 57, 105, l, l)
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
	Fn14959(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	Fn14960(m, 8963900, 75, 8612423)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	Fn14961(m, 57, 252, 8908320, g)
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
func Fn19221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn19418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, o, b, h, p, d, q, r, s, t, u, v, w, x, i, e int32
	var y, z, A, j, l, B, n, C, k, D, f int32
	var g int64
	c = 0
	o = m.G0
	b = o - 96
	m.G0 = b
	if l0 == c {
		f = c
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+584))
	if h == 0 {
		f = c
		goto b
	}
	if l1 == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	if s != 0 {
		i = h
		e = l0 + 268
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	if t == 1 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = Fn16289(m, u, b - -64, 32, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v <= 0 {
		f = c
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+584))
	i = x
	e = b - -64
c:
	y = Fn17682(m, i, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		k = c
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = 0
	l = Fn17683(m, A, 1, b, 64, j, j, e, j, l1, l2, l3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if e == l0+268 {
		k = l
		goto d
	}
	n = l
g:
	Fn15844(m, b - -64, 32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = n
d:
	Fn15844(m, b, 64)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = k
b:
	m.G0 = b + 96
	return f
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = 0
	q = Fn17683(m, p, 1, b, 64, d, d, d, d, d, l2, l3)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		n = q
		goto g
	}
a:
	return 0
f:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	i = h
	e = b - -64
	goto c
}
func Fn19633(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn19648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
				bk = *(*int32)(unsafe.Add(a, uint32(v&e<<(uint(f)%32))+uint32(_consts[128])))
				g = 6
				c = 1020
				bl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(g)%32))&c)+uint32(_consts[129])))
				h = 22
				bm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(h)%32))&c)+uint32(_consts[130])))
				i = 14
				bn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(i)%32))&c)+uint32(_consts[131])))
				aE = bh ^ (bk ^ bl - bm + bn)
				bo = *(*int32)(unsafe.Add(a, uint32(b)+8))
				bp = *(*int32)(unsafe.Add(a, uint32(b)+12))
				w = base.I32_rotl(aE^bo, bp)
				bq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(i)%32))&c)+uint32(_consts[131])))
				br = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(h)%32))&c)+uint32(_consts[130])))
				bs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(g)%32))&c)+uint32(_consts[129])))
				bt = *(*int32)(unsafe.Add(a, uint32(w&e<<(uint(f)%32))+uint32(_consts[128])))
				aF = bq ^ (br + (bs - bt)) ^ aD
				bu = *(*int32)(unsafe.Add(a, uint32(b)+20))
				x = base.I32_rotl(bg-aF, bu)
				bv = *(*int32)(unsafe.Add(a, uint32(x&e<<(uint(f)%32))+uint32(_consts[128])))
				bw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(g)%32))&c)+uint32(_consts[129])))
				bx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(h)%32))&c)+uint32(_consts[130])))
				by = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(i)%32))&c)+uint32(_consts[131])))
				aG = bv + bw ^ bx - by ^ aE
				bz = *(*int32)(unsafe.Add(a, uint32(b)+24))
				bA = *(*int32)(unsafe.Add(a, uint32(b)+28))
				y = base.I32_rotl(aG+bz, bA)
				bB = *(*int32)(unsafe.Add(a, uint32(y&e<<(uint(f)%32))+uint32(_consts[128])))
				bC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(g)%32))&c)+uint32(_consts[129])))
				bD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(h)%32))&c)+uint32(_consts[130])))
				bE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(i)%32))&c)+uint32(_consts[131])))
				aH = bB ^ bC - bD + bE ^ aF
				bF = *(*int32)(unsafe.Add(a, uint32(b)+32))
				bG = *(*int32)(unsafe.Add(a, uint32(b)+36))
				z = base.I32_rotl(aH^bF, bG)
				bH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(i)%32))&c)+uint32(_consts[131])))
				bI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(h)%32))&c)+uint32(_consts[130])))
				bJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(g)%32))&c)+uint32(_consts[129])))
				bK = *(*int32)(unsafe.Add(a, uint32(z&e<<(uint(f)%32))+uint32(_consts[128])))
				aI = bH ^ (bI + (bJ - bK)) ^ aG
				bL = *(*int32)(unsafe.Add(a, uint32(b)+44))
				A = base.I32_rotl(bf-aI, bL)
				bM = *(*int32)(unsafe.Add(a, uint32(A&e<<(uint(f)%32))+uint32(_consts[128])))
				bN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(g)%32))&c)+uint32(_consts[129])))
				bO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(h)%32))&c)+uint32(_consts[130])))
				bP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(i)%32))&c)+uint32(_consts[131])))
				aJ = bM + bN ^ bO - bP ^ aH
				bQ = *(*int32)(unsafe.Add(a, uint32(b)+48))
				bR = *(*int32)(unsafe.Add(a, uint32(b)+52))
				B = base.I32_rotl(aJ+bQ, bR)
				bS = *(*int32)(unsafe.Add(a, uint32(B&e<<(uint(f)%32))+uint32(_consts[128])))
				bT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(g)%32))&c)+uint32(_consts[129])))
				bU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(h)%32))&c)+uint32(_consts[130])))
				bV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(i)%32))&c)+uint32(_consts[131])))
				aK = bS ^ bT - bU + bV ^ aI
				bW = *(*int32)(unsafe.Add(a, uint32(b)+56))
				bX = *(*int32)(unsafe.Add(a, uint32(b)+60))
				C = base.I32_rotl(aK^bW, bX)
				bY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(i)%32))&c)+uint32(_consts[131])))
				bZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(h)%32))&c)+uint32(_consts[130])))
				b0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(g)%32))&c)+uint32(_consts[129])))
				b1 = *(*int32)(unsafe.Add(a, uint32(C&e<<(uint(f)%32))+uint32(_consts[128])))
				aL = bY ^ (bZ + (b0 - b1)) ^ aJ
				b2 = *(*int32)(unsafe.Add(a, uint32(b)+68))
				D = base.I32_rotl(be-aL, b2)
				b3 = *(*int32)(unsafe.Add(a, uint32(D&e<<(uint(f)%32))+uint32(_consts[128])))
				b4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(g)%32))&c)+uint32(_consts[129])))
				b5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(h)%32))&c)+uint32(_consts[130])))
				b6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(i)%32))&c)+uint32(_consts[131])))
				aM = b3 + b4 ^ b5 - b6 ^ aK
				b7 = *(*int32)(unsafe.Add(a, uint32(b)+72))
				b8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
				E = base.I32_rotl(aM+b7, b8)
				b9 = *(*int32)(unsafe.Add(a, uint32(E&e<<(uint(f)%32))+uint32(_consts[128])))
				ca = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(g)%32))&c)+uint32(_consts[129])))
				cb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(h)%32))&c)+uint32(_consts[130])))
				cc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(i)%32))&c)+uint32(_consts[131])))
				aN = b9 ^ ca - cb + cc ^ aL
				cd = *(*int32)(unsafe.Add(a, uint32(b)+80))
				ce = *(*int32)(unsafe.Add(a, uint32(b)+84))
				F = base.I32_rotl(aN^cd, ce)
				cf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(i)%32))&c)+uint32(_consts[131])))
				cg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(h)%32))&c)+uint32(_consts[130])))
				ch = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(g)%32))&c)+uint32(_consts[129])))
				ci = *(*int32)(unsafe.Add(a, uint32(F&e<<(uint(f)%32))+uint32(_consts[128])))
				as = cf ^ (cg + (ch - ci)) ^ aM
				cj = *(*int32)(unsafe.Add(a, uint32(b)+92))
				G = base.I32_rotl(bd-as, cj)
				ck = *(*int32)(unsafe.Add(a, uint32(G&e<<(uint(f)%32))+uint32(_consts[128])))
				cl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(g)%32))&c)+uint32(_consts[129])))
				cm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(h)%32))&c)+uint32(_consts[130])))
				cn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(i)%32))&c)+uint32(_consts[131])))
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
					cs = *(*int32)(unsafe.Add(a, uint32(H&I<<(uint(J)%32))+uint32(_consts[128])))
					K = 6
					j = 1020
					ct = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(K)%32))&j)+uint32(_consts[129])))
					L = 22
					cu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(L)%32))&j)+uint32(_consts[130])))
					N = 14
					cv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(N)%32))&j)+uint32(_consts[131])))
					aO = cs ^ ct - cu + cv ^ as
					cw = *(*int32)(unsafe.Add(a, uint32(b)+104))
					cx = *(*int32)(unsafe.Add(a, uint32(b)+108))
					O = base.I32_rotl(aO^cw, cx)
					cy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(N)%32))&j)+uint32(_consts[131])))
					cz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(L)%32))&j)+uint32(_consts[130])))
					cA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(K)%32))&j)+uint32(_consts[129])))
					cB = *(*int32)(unsafe.Add(a, uint32(O&I<<(uint(J)%32))+uint32(_consts[128])))
					aP = cy ^ (cz + (cA - cB)) ^ at
					cC = *(*int32)(unsafe.Add(a, uint32(b)+116))
					P = base.I32_rotl(cp-aP, cC)
					cD = *(*int32)(unsafe.Add(a, uint32(P&I<<(uint(J)%32))+uint32(_consts[128])))
					cE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(K)%32))&j)+uint32(_consts[129])))
					cF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(L)%32))&j)+uint32(_consts[130])))
					cG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(N)%32))&j)+uint32(_consts[131])))
					aQ = cD + cE ^ cF - cG ^ aO
					cH = *(*int32)(unsafe.Add(a, uint32(b)+120))
					cI = *(*int32)(unsafe.Add(a, uint32(b)+124))
					Q = base.I32_rotl(aQ+cH, cI)
					cJ = *(*int32)(unsafe.Add(a, uint32(Q&I<<(uint(J)%32))+uint32(_consts[128])))
					cK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(K)%32))&j)+uint32(_consts[129])))
					cL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(L)%32))&j)+uint32(_consts[130])))
					cM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(N)%32))&j)+uint32(_consts[131])))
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
					cT = *(*int32)(unsafe.Add(a, uint32(S&T<<(uint(U)%32))+uint32(_consts[128])))
					V = 6
					k = 1020
					cU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(V)%32))&k)+uint32(_consts[129])))
					W = 22
					cV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(W)%32))&k)+uint32(_consts[130])))
					X = 14
					cW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(X)%32))&k)+uint32(_consts[131])))
					aU = cT ^ cU - cV + cW ^ aT
					cX = *(*int32)(unsafe.Add(a, uint32(b)+116))
					Y = base.I32_rotl(cQ-aU, cX)
					cY = *(*int32)(unsafe.Add(a, uint32(Y&T<<(uint(U)%32))+uint32(_consts[128])))
					cZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(V)%32))&k)+uint32(_consts[129])))
					c0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(W)%32))&k)+uint32(_consts[130])))
					c1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(X)%32))&k)+uint32(_consts[131])))
					aV = cY + cZ ^ c0 - c1 ^ au
					c2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
					c3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
					Z = base.I32_rotl(aV^c2, c3)
					c4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(X)%32))&k)+uint32(_consts[131])))
					c5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(W)%32))&k)+uint32(_consts[130])))
					c6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(V)%32))&k)+uint32(_consts[129])))
					c7 = *(*int32)(unsafe.Add(a, uint32(Z&T<<(uint(U)%32))+uint32(_consts[128])))
					aW = c4 ^ (c5 + (c6 - c7)) ^ aU
					c8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
					c9 = *(*int32)(unsafe.Add(a, uint32(b)+100))
					aa = base.I32_rotl(aW+c8, c9)
					da = *(*int32)(unsafe.Add(a, uint32(aa&T<<(uint(U)%32))+uint32(_consts[128])))
					db = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(V)%32))&k)+uint32(_consts[129])))
					dc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(W)%32))&k)+uint32(_consts[130])))
					dd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(X)%32))&k)+uint32(_consts[131])))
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
				dj = *(*int32)(unsafe.Add(a, uint32(ab&l<<(uint(n)%32))+uint32(_consts[128])))
				o = 6
				d = 1020
				dk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(o)%32))&d)+uint32(_consts[129])))
				p = 22
				dl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(p)%32))&d)+uint32(_consts[130])))
				q = 14
				dm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(q)%32))&d)+uint32(_consts[131])))
				aY = dj + dk ^ dl - dm ^ aX
				dn = *(*int32)(unsafe.Add(a, uint32(b)+80))
				do = *(*int32)(unsafe.Add(a, uint32(b)+84))
				ac = base.I32_rotl(aY^dn, do)
				dp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(q)%32))&d)+uint32(_consts[131])))
				dq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(p)%32))&d)+uint32(_consts[130])))
				dr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(o)%32))&d)+uint32(_consts[129])))
				ds = *(*int32)(unsafe.Add(a, uint32(ac&l<<(uint(n)%32))+uint32(_consts[128])))
				aZ = dp ^ (dq + (dr - ds)) ^ av
				dt = *(*int32)(unsafe.Add(a, uint32(b)+72))
				du = *(*int32)(unsafe.Add(a, uint32(b)+76))
				ad = base.I32_rotl(aZ+dt, du)
				dv = *(*int32)(unsafe.Add(a, uint32(ad&l<<(uint(n)%32))+uint32(_consts[128])))
				dw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(o)%32))&d)+uint32(_consts[129])))
				dx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(p)%32))&d)+uint32(_consts[130])))
				dy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(q)%32))&d)+uint32(_consts[131])))
				a0 = dv ^ dw - dx + dy ^ aY
				dz = *(*int32)(unsafe.Add(a, uint32(b)+68))
				ae = base.I32_rotl(dg-a0, dz)
				dA = *(*int32)(unsafe.Add(a, uint32(ae&l<<(uint(n)%32))+uint32(_consts[128])))
				dB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(o)%32))&d)+uint32(_consts[129])))
				dC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(p)%32))&d)+uint32(_consts[130])))
				dD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(q)%32))&d)+uint32(_consts[131])))
				a1 = dA + dB ^ dC - dD ^ aZ
				dE = *(*int32)(unsafe.Add(a, uint32(b)+56))
				dF = *(*int32)(unsafe.Add(a, uint32(b)+60))
				af = base.I32_rotl(a1^dE, dF)
				dG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(q)%32))&d)+uint32(_consts[131])))
				dH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(p)%32))&d)+uint32(_consts[130])))
				dI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(o)%32))&d)+uint32(_consts[129])))
				dJ = *(*int32)(unsafe.Add(a, uint32(af&l<<(uint(n)%32))+uint32(_consts[128])))
				a2 = dG ^ (dH + (dI - dJ)) ^ a0
				dK = *(*int32)(unsafe.Add(a, uint32(b)+48))
				dL = *(*int32)(unsafe.Add(a, uint32(b)+52))
				ag = base.I32_rotl(a2+dK, dL)
				dM = *(*int32)(unsafe.Add(a, uint32(ag&l<<(uint(n)%32))+uint32(_consts[128])))
				dN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(o)%32))&d)+uint32(_consts[129])))
				dO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(p)%32))&d)+uint32(_consts[130])))
				dP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(q)%32))&d)+uint32(_consts[131])))
				a3 = dM ^ dN - dO + dP ^ a1
				dQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
				ah = base.I32_rotl(df-a3, dQ)
				dR = *(*int32)(unsafe.Add(a, uint32(ah&l<<(uint(n)%32))+uint32(_consts[128])))
				dS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(o)%32))&d)+uint32(_consts[129])))
				dT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(p)%32))&d)+uint32(_consts[130])))
				dU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(q)%32))&d)+uint32(_consts[131])))
				a4 = dR + dS ^ dT - dU ^ a2
				dV = *(*int32)(unsafe.Add(a, uint32(b)+32))
				dW = *(*int32)(unsafe.Add(a, uint32(b)+36))
				ai = base.I32_rotl(a4^dV, dW)
				dX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(q)%32))&d)+uint32(_consts[131])))
				dY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(p)%32))&d)+uint32(_consts[130])))
				dZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(o)%32))&d)+uint32(_consts[129])))
				d0 = *(*int32)(unsafe.Add(a, uint32(ai&l<<(uint(n)%32))+uint32(_consts[128])))
				a5 = dX ^ (dY + (dZ - d0)) ^ a3
				d1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
				d2 = *(*int32)(unsafe.Add(a, uint32(b)+28))
				aj = base.I32_rotl(a5+d1, d2)
				d3 = *(*int32)(unsafe.Add(a, uint32(aj&l<<(uint(n)%32))+uint32(_consts[128])))
				d4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(o)%32))&d)+uint32(_consts[129])))
				d5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(p)%32))&d)+uint32(_consts[130])))
				d6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(q)%32))&d)+uint32(_consts[131])))
				a6 = d3 ^ d4 - d5 + d6 ^ a4
				d7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
				ak = base.I32_rotl(de-a6, d7)
				d8 = *(*int32)(unsafe.Add(a, uint32(ak&l<<(uint(n)%32))+uint32(_consts[128])))
				d9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(o)%32))&d)+uint32(_consts[129])))
				ea = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(p)%32))&d)+uint32(_consts[130])))
				eb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(q)%32))&d)+uint32(_consts[131])))
				a7 = d8 + d9 ^ ea - eb ^ a5
				ec = *(*int32)(unsafe.Add(a, uint32(b)+8))
				ed = *(*int32)(unsafe.Add(a, uint32(b)+12))
				al = base.I32_rotl(a7^ec, ed)
				ee = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(q)%32))&d)+uint32(_consts[131])))
				ef = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(p)%32))&d)+uint32(_consts[130])))
				eg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(o)%32))&d)+uint32(_consts[129])))
				eh = *(*int32)(unsafe.Add(a, uint32(al&l<<(uint(n)%32))+uint32(_consts[128])))
				a8 = ee ^ (ef + (eg - eh)) ^ a6
				*(*int32)(unsafe.Add(a, uint32(R)+4)) = a8
				am = base.I32_rotl(a8+cO, cN)
				ei = *(*int32)(unsafe.Add(a, uint32(am&l<<(uint(n)%32))+uint32(_consts[128])))
				ej = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(o)%32))&d)+uint32(_consts[129])))
				ek = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(p)%32))&d)+uint32(_consts[130])))
				el = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(q)%32))&d)+uint32(_consts[131])))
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
func Fn19771(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn19873(m *base.Module, l0 int32) {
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
	o = *(*int32)(unsafe.Add(a, _consts[132]))
	if o != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, _consts[136]))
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
	Fn19856(m, c, b)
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
	p = *(*int32)(unsafe.Add(a, _consts[133]))
	q = m.T0[p].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = 25702016
	t = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, _consts[134])) = t - q
	u = 25702052
	v = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, _consts[135])) = v - 1
	goto j
}
func Fn19914(m *base.Module, l0 int32, l1 int32) {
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
func Fn19962(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn20048(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, k, l, n, o, d, p, e, q, r, g, s, h, t, c, i int32
	var f, j, u, v int32
	_ = u
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(b)+308)))
	if uint32(k) <= 231 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if d != 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if e != 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = r + 1
a:
	g = Fn20059(m, b, 232)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if g != 0 {
		c = g
		goto c
	}
h:
	return 0
c:
	base.MemoryFill(m, c+104, int32(0), int32(128))
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	i = b + 4
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	j = 0
	u = Fn20060(m, c, 8, j, 1, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	return c
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = t + 1
	c = h
	goto c
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if l == 0 {
		goto k
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if o == 0 {
		goto a
	}
	goto h
k:
	n = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = n + 1
	goto a
f:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = p
	h = d
	goto d
g:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = q
	h = e
	goto d
b:
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c + 8
	goto j
}
func Fn20244(m *base.Module, l0 int32) int32 {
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
	bB = Fn19918(m, l0, aD, 1)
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
	aF = Fn20041(m, l0, l0)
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
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[137]))))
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
	as = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[138]))))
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
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[137]))))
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
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[138]))))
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
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+uint32(_consts[137]))))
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
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+uint32(_consts[137]))))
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
func Fn20336(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	a := m.M
	var i, x, y, z, j, d, A, B, C, D, e, f, k, l, g, E int32
	var n, o, b, p, q, r, s, F, G, H, I, c int32
	var t, J, u, v, w, h int64
	i = *(*int32)(unsafe.Add(a, _consts[139]))
	if i != 0 {
		goto d
	}
e:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if z != 0 {
		goto f
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l1))) = l3
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = t
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = *(*int32)(unsafe.Add(a, uint32(d)+24))
	J = int64(*(*int32)(unsafe.Add(a, uint32(A)+172)))
	if J < t {
		e = d
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C < 3 {
		e = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = D
c:
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	u = base.I64_extend_i32_s(f)
	v = base.I64_rem_s(l3, u)
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if l == k {
		goto h
	}
	o = l
	b = k
i:
	if v == 0 {
		c = b
		goto a
	}
	if b != 0 {
		c = b
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	q = base.I32_wrap_i64(v)
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int64)(unsafe.Add(a, uint32(l1)))
	r = f - q
	if w < h+base.I64_extend_i32_s(r) {
		goto j
	}
	s = r
k:
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	H = m.T0[G].(func(*base.Module, int32, int32, int32, int64) int32)(m, p, o+q, s, h)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	c = H
a:
	return c
d:
	x = m.T0[i].(func(*base.Module, int32) int32)(m, 201)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x != 0 {
		c = 266
		goto a
	}
	goto e
b:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = 0
	goto g
h:
	g = Fn19863(m, u)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = g
	if g != 0 {
		goto l
	}
	n = 7
m:
	o = g
	b = n
	goto i
l:
	n = 0
	goto m
j:
	s = base.I32_wrap_i64(w - h)
	goto k
}
func Fn20409(m *base.Module, l0 int32) {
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
	Fn20410(m, j)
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
	u = *(*int32)(unsafe.Add(a, _consts[132]))
	if u != 0 {
		goto j
	}
k:
	C = *(*int32)(unsafe.Add(a, _consts[136]))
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
	Fn19856(m, b, l0)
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
	v = *(*int32)(unsafe.Add(a, _consts[133]))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 25702016
	z = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, _consts[134])) = z - w
	A = 25702052
	B = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, _consts[135])) = B - 1
	goto k
}
func Fn20437(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	b = Fn19876(m, v, base.I64_extend_i32_u(c)+1)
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
	x = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[137]))))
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
func Fn20489(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 14108
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	if e&524288 != 0 {
		goto b
	}
	j = 14107
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(q)+132))
	if k < h {
		goto d
	}
	s = Fn20461(m, b+4, l1)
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
	Fn19917(m, c, 9242617, b)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		d = 1
		goto a
	}
e:
	return 0
}
func Fn20614(m *base.Module, l0 int32) int32 {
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
	p = Fn20060(m, l0, 86, 3, 1, 0)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		goto c
	}
a:
	return 0
d:
	k = 1
	t = Fn20060(m, l0, 61, k, j, k)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = t
	goto e
f:
	i = 0
	x = Fn20060(m, l0, 72, i, i, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return g
}
func Fn20615(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn20673(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, h, i, r, s, f, b, t, d, j, u, e, k, l, n int32
	var v, o, w, p, x, y, z, A, q, B, C int32
	g = 0
	if l0 == g {
		goto a
	}
	c = l0 + 60
	h = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if h == 0 {
		goto e
	}
	i = 0
	r = Fn20658(m, i, h, l1, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	if r != 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = f
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = l1 + 36
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	return
a:
	return
f:
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	d = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if b|d == 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	if d == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if j != u {
		goto b
	}
	if j <= 0 {
		goto a
	}
	e = 0
	k = g
g:
	l = b + e
	n = 16
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l+n))))
	o = e + d
	w = int32(*(*uint8)(unsafe.Add(a, uint32(o+n))))
	if v != w {
		goto b
	}
	p = 8
	x = *(*int32)(unsafe.Add(a, uint32(l+p)))
	y = *(*int32)(unsafe.Add(a, uint32(o+p)))
	z = Fn20651(m, 0, x, y, -1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	if z != 0 {
		goto b
	}
	q = k + 1
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if q < B {
		e = e + 16
		k = q
		goto g
	}
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 0
	goto d
c:
	return
b:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = C | 33554432
	goto a
}
func Fn20675(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, r, g, s, t, u, v, b, h, w, i, x, j, d, y, k int32
	var z, l, n, e, A, o, B, p, q, C, D, E int32
	var f int64
	c = l2
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+52)))
	if c <= r {
		goto a
	}
	f = base.I64_extend_i32_u(c) * 9
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != 0 {
		goto b
	}
	u = Fn19863(m, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	b = u
d:
	if b == 0 {
		goto e
	}
	h = base.I32_wrap_i64(f)
	if h != 0 {
		goto f
	}
g:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+52)))
	i = w << 2
	if i != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = b
	j = 2
	d = b + c<<(uint(j)%32)
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+50)))
	k = y<<1 + j
	if k != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	l = 1
	n = c << (uint(l) % 32)
	e = d + n
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+52)))
	o = A << (uint(l) % 32)
	if o != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = e
	p = e + n
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+52)))
	if q != 0 {
		goto n
	}
o:
	*(*uint16)(unsafe.Add(a, uint32(l1)+52)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = p
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+55)))
	E = D | 16
	*(*uint16)(unsafe.Add(a, uint32(l1)+55)) = uint16(E)
	return 0
a:
	return 0
b:
	s = Fn19876(m, g, f)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		b = s
		goto d
	}
c:
	return 0
e:
	return 7
f:
	base.MemoryFill(m, b, int32(0), h)
	goto g
h:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	base.MemoryCopy(m, b, x, i)
	goto i
j:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	base.MemoryCopy(m, d, z, k)
	goto k
l:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, e, B, o)
	goto m
n:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	base.MemoryCopy(m, p, C, q)
	goto o
}
func Fn20681(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, c, d, b, r, s, t, u, v, w, x, i, y, g, j int32
	var k, l, z int32
	var n, o, h, A, p, q, B int64
	e = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	n = *(*int64)(unsafe.Add(a, uint32(c)+8))
	o = n + base.I64_extend_i32_s(f)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = o
	h = o << 2
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	b = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if b == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if uint32(t) <= uint32(b) {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+348))
	if uint32(u) <= uint32(b) {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+352))
	if uint32(b) < uint32(v) {
		goto a
	}
	A = int64(*(*uint16)(unsafe.Add(a, uint32(d)+310)))
	if uint64(h) <= uint64(A) {
		g = b
		j = f
		goto c
	}
a:
	w = Fn19877(m, d, b, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto f
	}
	i = w
g:
	if i == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	g = i
	j = y
c:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	if j <= 0 {
		goto b
	}
	k = g + base.I32_wrap_i64(n)<<2
	l = e + 24
	p = 0
i:
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	q = p + 1
	B = int64(*(*int32)(unsafe.Add(a, uint32(e))))
	if q < B {
		k = k + 4
		l = l + 48
		p = q
		goto i
	}
b:
	return 0
h:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	return 2
d:
	r = Fn19876(m, d, h)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		i = r
		goto g
	}
f:
	return 0
e:
	if 129 <= uint64(h) {
		goto a
	}
	g = b
	j = f
	goto c
}
func Fn20688(m *base.Module, l0 int32, l1 int32) int32 {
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
	w = Fn20461(m, l0, l1)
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
	p = 8796305
k:
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	Fn19917(m, A, 8478400, f)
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
	p = 8463782
	goto k
}
func Fn20733(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, A, l, B, n, C, g, o, p, d, q, e, D, E, F, G int32
	var b, H, f, I, r, h, s, i, J, K, L, N, O, P, Q, R int32
	var S, T, U, V, W, X, Y, Z, t, aa, j, ab, ac, k, ad, ae int32
	var u, v, af, w, ag, ah, x, ai, aj, y, c int32
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if A != 0 {
		c = 1
		goto a
	}
	l = 0
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if B != 168 {
		c = l
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if n&(C|32) != 0 {
		c = l
		goto a
	}
	g = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o <= 0 {
		c = g
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d = 4
	q = o
i:
	e = *(*int32)(unsafe.Add(a, uint32(d+p-4)))
	if e == l1 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+28))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if D != E {
		goto c
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(e)+32)))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+32)))
	if F != G {
		goto c
	}
	if l2 != 0 {
		goto j
	}
	u = p
	v = n
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = v&-8388641 | 32
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = af + 1
	w = *(*int32)(unsafe.Add(a, uint32(d+u)))
	if w == 0 {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	x = 0
	ai = Fn20498(m, ah, w, x, x)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = ai
	return 1
a:
	return c
n:
	c = g
	goto a
c:
	y = q - 1
	if y != 0 {
		d = d + 8
		q = y
		goto i
	}
	goto n
j:
	b = e
b:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	f = H
o:
	switch f - 139 {
	case 0:
		goto p
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 32, 34, 35, 36, 37:
		goto d
	case 29:
		goto q
	case 31:
		goto r
	case 33:
		goto s
	case 38:
		goto e
	case 39:
		goto t
	default:
	}
	if f == 36 {
		goto u
	}
d:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(b)+5)))
	if Y&1056 != 0 {
		goto v
	}
	if f == 176 {
		goto w
	}
x:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	j = aa
f:
	k = base.I32_extend8_s(j)
g:
	if k < 66 {
		c = g
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	u = ae
	v = ad
	goto k
u:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ac = Fn20414(m, ab, 0)
	a = m.M
	k = base.I32_extend8_s(ac)
	goto g
e:
	W = *(*int32)(unsafe.Add(a, uint32(b)+20))
	X = *(*int32)(unsafe.Add(a, uint32(W+8)))
	b = X
	goto b
s:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if V != 88 {
		goto d
	}
	goto e
t:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	S = *(*int32)(unsafe.Add(a, uint32(R)+20))
	T = int32(*(*int16)(unsafe.Add(a, uint32(b)+32)))
	U = *(*int32)(unsafe.Add(a, uint32(S+T<<4+8)))
	b = U
	goto b
p:
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	O = *(*int32)(unsafe.Add(a, uint32(N)+20))
	P = *(*int32)(unsafe.Add(a, uint32(O+8)))
	b = P
	goto b
h:
	s = 68
	i = int32(*(*int16)(unsafe.Add(a, uint32(b)+32)))
	if i < 0 {
		j = s
		goto f
	}
	J = int32(*(*int16)(unsafe.Add(a, uint32(h)+34)))
	if J <= i {
		j = s
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)+4))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K+i*12)+5)))
	k = base.I32_extend8_s(L)
	goto g
r:
	r = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if r == 0 {
		goto d
	}
	h = r
	goto h
q:
	I = *(*int32)(unsafe.Add(a, uint32(b)+44))
	h = I
	goto h
v:
	Z = *(*int32)(unsafe.Add(a, uint32(b+12)))
	b = Z
	goto b
w:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if t != 176 {
		f = t
		goto o
	}
	goto x
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 0
	return 1
m:
	return 0
}
func Fn20738(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, c, b, h, d, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, e, B int32
	_, _ = v, x
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c != 0 {
		goto f
	}
g:
	B = m.G0
	m.G0 = B + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b = c
h:
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d != 0 {
		goto i
	}
j:
	if l0 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(j) <= uint32(b) {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(k) <= uint32(b) {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(b) < uint32(n) {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = b
a:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e != 0 {
		b = e
		goto h
	}
	goto g
i:
	Fn19857(m, l0, d)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto j
	}
b:
	return
c:
	r = *(*int32)(unsafe.Add(a, _consts[132]))
	if r != 0 {
		goto l
	}
m:
	z = *(*int32)(unsafe.Add(a, _consts[136]))
	m.T0[z].(func(*base.Module, int32))(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto a
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if p == 0 {
		goto c
	}
	Fn19856(m, l0, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = b
	goto a
l:
	s = *(*int32)(unsafe.Add(a, _consts[133]))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = 25702016
	w = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, _consts[134])) = w - t
	x = 25702052
	y = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, _consts[135])) = y - 1
	goto m
}
func Fn20743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, q, h, i, r, j, s, t, u, k, b, l, v, d, w, x int32
	var y, z, c, A, e, f, n, B, C, o, p, D int32
	_ = x
	if l1 == 0 {
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if g == 176 {
		goto d
	}
	h = g
e:
	i = h & 255
	if i != 177 {
		goto f
	}
	j = l1
g:
	s = *(*int32)(unsafe.Add(a, uint32(j)+20))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t < 2 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if u&16 != 0 {
		goto h
	}
	if l3 == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	e = A + 8
	f = l2
	n = l3
i:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn20479(m, l0, B, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	o = 1
	p = n - o
	if p != 0 {
		e = e + 16
		f = f + o
		n = p
		goto i
	}
c:
	return
b:
	Fn20479(m, l0, l1, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
d:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	h = q
	goto e
f:
	if i != 139 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = r
	goto g
h:
	k = l3 - 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = Fn20642(m, l0, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+108))
	w = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if w <= d {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d + 1
	z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c = z + d*20
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = 82
	return
a:
	return
j:
	x = Fn20060(m, b, 82, l, l2, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return
}
func Fn20744(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, r, s, t, h, u, v, b, w, i, j, e, c, k, x int32
	var y, l, z, n, A, B, d, C, o, p int32
	var q, D, E int64
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+10)))
	if f&4 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != 0 {
		goto b
	}
c:
	q = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	D = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	if q&D != 0 {
		goto a
	}
	t = f | 4
	*(*uint16)(unsafe.Add(a, uint32(l1)+10)) = uint16(t)
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if h < 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+24))
	b = v + h*48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	i = w - 1
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(i)
	if i&255 != 0 {
		goto a
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	if j&4 != 0 {
		goto a
	}
	e = j
	c = b
	k = b + 10
d:
	if g != 0 {
		goto e
	}
f:
	E = *(*int64)(unsafe.Add(a, uint32(c)+40))
	if E&q != 0 {
		goto a
	}
	if e&1024 != 0 {
		goto g
	}
	l = 4
h:
	z = l | e
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(z)
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if n < 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+24))
	d = B + n*48
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	o = C - 1
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(o)
	if o&255 != 0 {
		goto a
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(d)+10)))
	if p&4 == 0 {
		e = p
		c = d
		k = d + 10
		goto d
	}
a:
	return
b:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if s&1 == 0 {
		goto a
	}
	goto c
e:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if y&1 == 0 {
		goto a
	}
	goto f
g:
	l = 512
	goto h
}
func Fn20871(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	b = Fn19933(m, c, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
	Fn19997(m, l0)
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
	j = Fn19921(m, i, b, -1, e, -1)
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
	t = *(*int32)(unsafe.Add(a, _consts[132]))
	if t != 0 {
		goto g
	}
h:
	B = *(*int32)(unsafe.Add(a, _consts[136]))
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
	Fn19856(m, c, b)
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
	u = *(*int32)(unsafe.Add(a, _consts[133]))
	v = m.T0[u].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 25702016
	y = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, _consts[134])) = y - v
	z = 25702052
	A = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, _consts[135])) = A - 1
	goto h
}
func Fn20984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, b, j, k, d, l, f, n, g, o, p, q, r, s, c, h int32
	var t, u, v, w, x, y, z, A, B, C, D, E, e int32
	_, _ = z, B
	i = m.G0
	b = i - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l3
	j = Fn19861(m)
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
	Fn19866(m, b+8, l2, l3)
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
	q = Fn19879(m, b+8)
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
	t = Fn19908(m, l0, c, h, h, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[132]))
	if v != 0 {
		goto g
	}
h:
	D = *(*int32)(unsafe.Add(a, _consts[136]))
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
	w = *(*int32)(unsafe.Add(a, _consts[133]))
	x = m.T0[w].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 25702016
	A = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, _consts[134])) = A - x
	B = 25702052
	C = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, _consts[135])) = C - 1
	goto h
}
func Fn20997(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, c, i, j, k, l, n, o, p, q, r, s, t, u, v int32
	var d, w, f, x, g, y, z, A, B, C, e int32
	_, _ = n, p
	h = m.G0
	b = h - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c != 0 {
		goto d
	}
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = Fn19861(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		e = 0
		goto c
	}
	d = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296000000070
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 32
	Fn19866(m, b+8, l1, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(f+x))) = uint8(g)
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if y == g {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	if z&4 != 0 {
		goto b
	}
	A = Fn19879(m, b+8)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = A
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	m.G0 = b + 112
	return
d:
	i = *(*int32)(unsafe.Add(a, _consts[132]))
	if i != 0 {
		goto f
	}
g:
	r = *(*int32)(unsafe.Add(a, _consts[136]))
	m.T0[r].(func(*base.Module, int32))(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto e
f:
	j = *(*int32)(unsafe.Add(a, _consts[133]))
	k = m.T0[j].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = 25702016
		o = *(*int32)(unsafe.Add(a, _consts[134]))
		*(*int32)(unsafe.Add(a, _consts[134])) = o - k
		p = 25702052
		q = *(*int32)(unsafe.Add(a, _consts[135]))
		*(*int32)(unsafe.Add(a, _consts[135])) = q - 1
		goto g
	}
a:
	return
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = C
	goto c
}
func Fn21030(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var h, l, c, i, n, b, o, p, d, q, r, s, t, u, f, v int32
	var j, w, g, x, y, z, A, B, e int32
	var C, k int64
	h = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	i = Fn20998(m, l0, 3, c+12, h)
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
	o = Fn20025(m, b, 0)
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
	t = Fn19905(m, b)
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
	Fn19920(m, d, l1)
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
	j = Fn19915(m, b)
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
	A = Fn19916(m, f, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = A
	goto b
h:
	Fn19914(m, f, b)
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
func Fn21119(m *base.Module, l0 int32, l1 int32) {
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
	u = Fn19861(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto b
	}
	f = Fn19865(m, t, b)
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
	Fn21135(m, i, l1, d, 14159)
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
func Fn21171(m *base.Module, l0 int32, l1 int64) int32 {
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
	bu = Fn21171(m, bt, l1)
	a = m.M
	if bu == 0 {
		goto f
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bw = Fn21171(m, bv, l1)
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
	bN = Fn21171(m, bM, l1)
	a = m.M
	if bN == 0 {
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(e)+44))
	bP = Fn21171(m, bO, l1)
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
	ba = Fn21171(m, a9, l1)
	a = m.M
	if ba == 0 {
		goto j
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bc = Fn21171(m, bb, l1)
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
	aM = Fn21171(m, aL, l1)
	a = m.M
	if aM == 0 {
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aO = Fn21171(m, aN, l1)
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
	Fn21172(m, b)
	a = m.M
	u = 0
	goto p
S:
	t = b + 40
	S = g
T:
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	aJ = Fn21171(m, aI, l1)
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
	aC = Fn21171(m, aB, l1)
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
	Fn21172(m, c)
	a = m.M
	A = 0
	goto o
X:
	z = c + 40
	ab = i
Y:
	a6 = *(*int32)(unsafe.Add(a, uint32(z)))
	a7 = Fn21171(m, a6, l1)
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
	a0 = Fn21171(m, aZ, l1)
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
	Fn21172(m, d)
	a = m.M
	E = 0
	goto l
ac:
	D = d + 40
	ai = k
ad:
	bq = *(*int32)(unsafe.Add(a, uint32(D)))
	br = Fn21171(m, bq, l1)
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
	bk = Fn21171(m, bj, l1)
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
	Fn21172(m, e)
	a = m.M
	I = 0
	goto m
ah:
	H = e + 40
	ao = n
ai:
	bJ = *(*int32)(unsafe.Add(a, uint32(H)))
	bK = Fn21171(m, bJ, l1)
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
	bD = Fn21171(m, bC, l1)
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
	Fn21172(m, bV)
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
func Fn21255(m *base.Module, l0 int32, l1 int64, l2 int64) int32 {
	a := m.M
	var g, h, n, o, c, p, q, r, i, s, t, d, u, v, w, x int32
	var y, z, b, e, A, j, B, f, C, D, E, F, G, k int32
	var H, l int64
	_ = y
	g = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	n = Fn20025(m, h, g)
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
	s = Fn20025(m, i, 1)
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
	y = Fn19905(m, x)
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
	j = Fn19915(m, b)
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
	F = Fn19916(m, e, j)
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
	Fn19920(m, c, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
f:
	Fn19920(m, d+40, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
g:
	return 0
h:
	Fn19914(m, e, b)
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
func Fn21256(m *base.Module, l0 int32, l1 int64, l2 int64) int32 {
	a := m.M
	var g, h, n, o, c, p, q, r, i, s, t, d, u, v, w, x int32
	var y, z, b, e, A, j, B, f, C, D, E, F, G, k int32
	var H, l int64
	_ = y
	g = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	n = Fn20025(m, h, g)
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
	s = Fn20025(m, i, 1)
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
	y = Fn19905(m, x)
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
	j = Fn19915(m, b)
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
	F = Fn19916(m, e, j)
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
	Fn19920(m, c, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
f:
	Fn19920(m, d+40, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
g:
	return 0
h:
	Fn19914(m, e, b)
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
func Fn21494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, ad, j, ae, O, af, P, d, B, f, e, g, Q, ag, ah, ai int32
	var b, c, aj, k, ak, n, C, D, E, R, al, am, an, S, F, G int32
	var o, T, p, q, r, ao, ap, aq, U, s, V, W, X, h, i, t int32
	var H, I, J, Y, ar, as, at, Z, K, L, u, aa, v, w, x, au int32
	var av, aw, ab, y, z, N, A int32
	var ac, ax, ay, az int64
	_ = ae
	l = 0
	if l0 == l {
		goto j
	}
	ad = m.G0
	j = ad - 16
	m.G0 = j
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	ac = 1000000000
	ae = Fn27713(m, 0, ac, j+8)
	a = m.M
	ax = *(*int64)(unsafe.Add(a, uint32(j)+8))
	ay = base.I64_div_u_s(ax, ac)
	m.G0 = j + 16
	O = l2 - 1
	if 2047 < uint32(O) {
		A = l
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l2-1))))
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	if P == 0 {
		A = l
		goto b
	}
	if af == 46 {
		goto k
	}
	d = l2
l:
	B = P
	f = 0
	e = l
m:
	g = *(*int32)(unsafe.Add(a, uint32(B)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(B)+12))
	az = *(*int64)(unsafe.Add(a, uint32(g)+16))
	if az <= ay {
		goto n
	}
	b = g + 25
	c = Fn27955(m, b)
	a = m.M
	if l3 == 0 {
		h = f
		i = e
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	if aj&1 == 0 {
		h = f
		i = e
		goto a
	}
	if uint32(d) <= uint32(c) {
		h = f
		i = e
		goto a
	}
	k = l1 + (d - c)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(k-1))))
	if ak != 46 {
		h = f
		i = e
		goto a
	}
	if k == 0 {
		goto g
	}
	if b == 0 {
		goto g
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if c == 0 {
		goto o
	}
	if n == 0 {
		goto p
	}
	C = k + 1
	D = b
	E = c
	R = n
q:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[140]))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[140]))))
	if al != an {
		goto r
	}
	S = 1
	F = D + S
	G = E - S
	o = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if o == 0 {
		p = F
		q = o
		r = G
		goto c
	}
	T = 1
	if E != T {
		C = C + T
		D = F
		E = G
		R = o
		goto q
	}
	p = F
	q = o
	r = G
c:
	if r == 0 {
		goto s
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[140]))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[140]))))
	s = base.B2i32(ao == aq)
d:
	V = base.B2i32(s != 0) & base.B2i32(uint32(e) < uint32(c))
	if V != 0 {
		goto t
	}
	W = f
u:
	if V != 0 {
		goto v
	}
	X = e
w:
	h = W
	i = X
a:
	if c != d {
		z = h
		N = i
		goto h
	}
	if l1 == 0 {
		goto i
	}
	if b == 0 {
		goto i
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if d == 0 {
		goto x
	}
	if t == 0 {
		goto y
	}
	H = l1 + 1
	I = b
	J = d
	Y = t
z:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[140]))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[140]))))
	if ar != at {
		goto A
	}
	Z = 1
	K = I + Z
	L = J - Z
	u = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if u == 0 {
		v = K
		w = u
		x = L
		goto e
	}
	aa = 1
	if J != aa {
		H = H + aa
		I = K
		J = L
		Y = u
		goto z
	}
	v = K
	w = u
	x = L
e:
	if x == 0 {
		goto B
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[140]))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[140]))))
	y = base.B2i32(au == aw)
f:
	if y != 0 {
		A = g
		goto b
	}
	z = h
	N = i
h:
	if Q != 0 {
		B = Q
		f = z
		e = N
		goto m
	}
	A = z
b:
	return A
j:
	return 0
k:
	d = O
	goto l
n:
	Fn21569(m, g)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto C
	}
	ah = *(*int32)(unsafe.Add(a, _consts[141]))
	m.T0[ah].(func(*base.Module, int32))(m, g)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		z = f
		N = e
		goto h
	}
C:
	return 0
g:
	U = 0
	s = base.B2i32(k|b == U) & base.B2i32(c != U)
	goto d
o:
	p = b
	q = n
	r = c
	goto c
p:
	p = b
	q = n
	r = c
	goto c
r:
	s = 0
	goto d
s:
	s = 1
	goto d
t:
	W = g
	goto u
v:
	X = c
	goto w
i:
	ab = 0
	y = base.B2i32(l1|b == ab) & base.B2i32(d != ab)
	goto f
x:
	v = b
	w = t
	x = d
	goto e
y:
	v = b
	w = t
	x = d
	goto e
A:
	y = 0
	goto f
B:
	y = 1
	goto f
}
func Fn21530(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, b, r, s, h, i, j, t, u, c, v, d, w, k, l, x int32
	var n, e, f, y, o, z, A, p, g int32
	q = m.G0
	b = q - 16
	m.G0 = b
	Fn21446(m, l0, 1, l1, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	h = 100
	if uint32(s-h) < uint32(h) {
		goto e
	}
	i = 4
f:
	j = Fn21819(m, l0, i, l1, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if j != 0 {
		g = j
		goto b
	}
	if uint32(l2) <= 307199 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	n = x + l2
	if n == 0 {
		goto c
	}
	e = n
	f = 307200
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn21447(m, l0, 8432926, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = 56
b:
	m.G0 = b + 16
	return g
a:
	return 0
e:
	i = 36
	goto f
c:
	o = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if uint32(z-100) <= 99 {
		goto h
	}
	p = o
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = p
	g = o
	goto b
g:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+2276))
	c = u + l2
	*(*int32)(unsafe.Add(a, uint32(l0)+2276)) = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	d = v + l2
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = d
	w = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = w + l2
	k = 307200
	if uint32(k) < uint32(d) {
		e = d
		f = k
		goto d
	}
	l = 6144000
	if uint32(l) < uint32(c) {
		e = c
		f = l
		goto d
	}
	goto c
h:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	p = A
	goto i
}
func Fn21781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, y, z int64
	var k, b, A, l, i, B, C, n, o, p, f, q, D, E, r, s int32
	var t, u, F, v, G, w, H, I, J, c, g, x, K, L, j, d int32
	var N, e int32
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	h = *(*int64)(unsafe.Add(a, uint32(l0)+464))
	if h != 0 {
		goto f
	}
	b = l2
g:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+277)))
	if A&32 != 0 {
		goto h
	}
i:
	u = Fn21898(m, l0, l1, b, 0, l4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if u == 0 {
		goto c
	}
	e = u
b:
	return e
f:
	if h < base.I64_extend_i32_u(l2-l3) {
		goto j
	}
	k = l2
k:
	b = k
	goto g
j:
	k = l3 + base.I32_wrap_i64(h)
	goto k
d:
	g = 0
	if c == g {
		e = g
		goto b
	}
	if l3 != 0 {
		goto l
	}
	j = c
m:
	if uint32(j) <= uint32(l3) {
		e = g
		goto b
	}
	d = j - l3
	Fn21446(m, l0, 4, l1+l3, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = y + base.I64_extend_i32_u(d)
	if d != 0 {
		goto n
	}
o:
	e = g
	goto b
c:
	J = *(*int32)(unsafe.Add(a, uint32(l4)))
	c = J
	goto d
e:
	v = Fn21898(m, l0, l1, b, 1, l4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if v != 0 {
		e = v
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l4)))
	if b != w {
		c = w
		goto d
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	I = H | 64
	*(*uint16)(unsafe.Add(a, uint32(l0)+277)) = uint16(I)
	goto c
h:
	l = l0 + 212
	i = *(*int32)(unsafe.Add(a, uint32(l)))
	if i == 0 {
		goto p
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)+8))
	C = *(*int32)(unsafe.Add(a, uint32(i)+12))
	n = base.B2i32(uint32(C) <= uint32(B))
q:
	if n != 0 {
		goto e
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, uint32(l)))
	if p == o {
		goto r
	}
	f = p
	q = o
s:
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	r = D + q - E
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if s != 0 {
		f = s
		q = r
		goto s
	}
	t = r
t:
	if t == b {
		goto e
	}
	goto i
p:
	n = 1
	goto q
r:
	t = 0
	goto t
a:
	return 0
l:
	if uint32(l3) < uint32(c) {
		goto u
	}
	x = c
v:
	Fn21446(m, l0, 2, l1, x)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l4)))
	j = L
	goto m
u:
	x = l3
	goto v
n:
	z = *(*int64)(unsafe.Add(a, uint32(l0)+1096))
	*(*int64)(unsafe.Add(a, uint32(l0)+1096)) = z + base.I64_extend_i32_u(d)
	Fn21774(m, l0+1112, d)
	a = m.M
	goto o
}
func Fn21803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	o = Fn21808(m, l0, l1, l2, l3, l4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if o != 0 {
		e = o
		goto b
	}
	x = Fn21807(m, l0, l1, c)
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
	Fn21905(m, f+4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[141]))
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
	h = Fn21809(m, l0, l1, l2, l3, l4, b+12)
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
	n = Fn21807(m, l0, l1, c)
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
	q = Fn21808(m, l0, l1, l2, l3+i, l4-i)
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
func Fn21923(m *base.Module, l0 int32, l1 int32) int32 {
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
	t = *(*int32)(unsafe.Add(a, _consts[142]))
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
	z = *(*int32)(unsafe.Add(a, _consts[141]))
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
func Fn22123(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var g, h, n, x, i, o, d, e int64
	var p, j, q, k, r, b, s, t, u, c, v, w, f, l int32
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l1))) = g
	p = 8
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if uint32((q-58)&255) < 246 {
		l = p
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[143]))))
	if k == 0 {
		l = p
		goto b
	}
	if 10 <= l2 {
		goto c
	}
	u = k
	c = j + 1
	o = g
d:
	d = o*10 + base.I64_extend_i32_u(u)&15
	if l2 < d {
		goto e
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32((v-58)&255) < 246 {
		f = c
		e = d
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[143]))))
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
	x = base.I64_div_s(l2-n, int64(10))
	if x < h {
		goto g
	}
	i = h*10 + n
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32((s-58)&255) < 246 {
		f = b
		e = i
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[143]))))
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
func Fn22124(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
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
	k = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[143]))))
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
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[143]))))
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
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[143]))))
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
func Fn22203(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn22231(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn22187(m, l0, b+9, 7)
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
	p = Fn13275(m, o, b+9, 7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = p
h:
	c = 0
	q = Fn22194(m, l0, c, c)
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
	Fn22167(m, l0, 8782967)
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
func Fn22258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, c, r, b, e, s, h, t, i, u, v, w, x, y, f, z int32
	var j, k, A, l, B, C, D, n, o, E, p, F, G, g, q, H int32
	var I int32
	d = l1
	c = l3
	r = m.G0
	b = r - 16
	m.G0 = b
	if l0 != 0 {
		goto c
	}
d:
	m.G0 = b + 16
	return
e:
	Fn22165(m, l0, 8692646)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if c < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+832)) = 34
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(d)
	e = 8
	s = int32(uint32(d) >> (uint(e) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(s)
	h = 16
	t = int32(uint32(d) >> (uint(h) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(t)
	i = 24
	u = int32(uint32(d) >> (uint(i) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(c)
	v = int32(uint32(c) >> (uint(e) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(v)
	w = int32(uint32(c) >> (uint(h) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(w)
	x = int32(uint32(c) >> (uint(i) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(x)
	Fn22250(m, l0, b+4, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = d
	f = 0
	z = Fn13275(m, f, f, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = z
	j = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	k = 768
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if A&32 != 0 {
		goto f
	}
	l = base.B2i32(j&2048 == 0)
g:
	if l == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	C = Fn13275(m, B, b+8, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = C
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+832)) = 66
	if l2 == 0 {
		goto a
	}
	if c == 0 {
		goto a
	}
	Fn22250(m, l0, l2, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	o = 768
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if E&32 != 0 {
		goto i
	}
	p = base.B2i32(n&2048 == 0)
j:
	if p == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	G = Fn13275(m, F, l2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = G
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+832)) = 130
	g = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	q = 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = int32(uint32((g^base.I32_rotr(g, int32(16)))&-16711936)>>(uint(q)%32)) ^ base.I32_rotr(g, q)
	Fn22250(m, l0, b+12, 4)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		goto d
	}
b:
	return
f:
	l = base.B2i32(j&k != k)
	goto g
i:
	p = base.B2i32(n&o != o)
	goto j
}
func Fn22293(m *base.Module, l0 int32) {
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
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[144]))) = k
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[145]))) = j
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[146]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[147]))) = i
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[148]))) = h
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[149]))) = g
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[150]))) = f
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
func Fn22324(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
func Fn22327(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
func Fn22424(m *base.Module, l0 int32) {
	a := m.M
	var e, f, b, g, h, t, u, c, i, v, j, w, k, x, l, n int32
	var y, z, A, B, C, o, p, D, E, q, d, F, G, r, s int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if e != 0 {
		goto d
	}
e:
	return
d:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[151]))))
	b = f - 1
	if 16 <= uint32(f) {
		goto f
	}
g:
	c = b << 4
	i = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 0 {
		goto h
	}
	l = 2
	n = *(*int32)(unsafe.Add(a, uint32(l0+i<<(uint(l)%32)+92)))
	y = *(*int32)(unsafe.Add(a, uint32(n+c<<(uint(l)%32))))
	z = int32(*(*int8)(unsafe.Add(a, uint32(c+n+1024))))
	Fn22423(m, l0, y, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
i:
	if b != 0 {
		goto j
	}
b:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if p == o {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	q = p
	d = E
k:
	F = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	Fn22423(m, l0, F, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	r = 1
	s = q - r
	if s != 0 {
		q = s
		d = d + r
		goto k
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	goto e
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 40
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	m.T0[t].(func(*base.Module, int32))(m, g)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		goto g
	}
a:
	return
h:
	j = 2
	w = *(*int32)(unsafe.Add(a, uint32(l0+i<<(uint(j)%32)+108)))
	k = w + c<<(uint(j)%32)
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = x + 1
	goto i
j:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	Fn22423(m, l0, B, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn22474(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, n, o, p, q, r, s, t, u, v, w, x, y, h int32
	var z, A, B, C, c, d, e, f, g, i, j int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+456))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, 1024)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, 1024)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, 1024)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	h = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, 1024)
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
	d = -11728000
	e = -14831872
	f = 5990656
	g = 2919680
b:
	i = 16
	*(*int32)(unsafe.Add(a, uint32(c+C))) = d >> (uint(i) % 32)
	*(*int32)(unsafe.Add(a, uint32(c+A))) = f
	*(*int32)(unsafe.Add(a, uint32(c+B))) = e >> (uint(i) % 32)
	*(*int32)(unsafe.Add(a, uint32(c+h))) = g
	j = c + 4
	if j != 1024 {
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
func Fn22554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	z = Fn22553(m, l0, l1, l2, l4)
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
	E = Fn22553(m, l0, h, c, 1)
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
func Fn22761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b, h, i, j, k, l, f, g, C, D, n, o, p, q, r, s int32
	var t, c, u, d, v, e, E, F, w, G, H, x, I, J, y, K int32
	var L, z, A, B int32
	if l4 <= 0 {
	} else {
		b = l5 << 1
		h = 2
		i = l0 + l1<<(uint(h)%32)
		j = l2 + l3<<(uint(h)%32)
		k = l4 & 3
		if k == 0 {
			r = l4
			s = j
			t = i
		} else {
			l = k
			f = j
			g = i
			for {
				if b != 0 {
					C = *(*int32)(unsafe.Add(a, uint32(f)))
					D = *(*int32)(unsafe.Add(a, uint32(g)))
					base.MemoryCopy(m, C, D, b)
				} else {
				}
				n = 4
				o = f + n
				p = g + n
				q = l - 1
				if q != 0 {
					l = q
					f = o
					g = p
					continue
				}
				break
				break
			}
			r = l4 & -4
			s = o
			t = p
		}
		if uint32(l4) < 4 {
		} else {
			c = s
			u = r + 4
			d = t
			for {
				v = 0
				e = base.B2i32(b == v)
				if e == v {
					E = *(*int32)(unsafe.Add(a, uint32(c)))
					F = *(*int32)(unsafe.Add(a, uint32(d)))
					base.MemoryCopy(m, E, F, b)
				} else {
				}
				if e == 0 {
					w = 4
					G = *(*int32)(unsafe.Add(a, uint32(c+w)))
					H = *(*int32)(unsafe.Add(a, uint32(d+w)))
					base.MemoryCopy(m, G, H, b)
				} else {
				}
				if e == 0 {
					x = 8
					I = *(*int32)(unsafe.Add(a, uint32(c+x)))
					J = *(*int32)(unsafe.Add(a, uint32(d+x)))
					base.MemoryCopy(m, I, J, b)
				} else {
				}
				if e == 0 {
					y = 12
					K = *(*int32)(unsafe.Add(a, uint32(c+y)))
					L = *(*int32)(unsafe.Add(a, uint32(d+y)))
					base.MemoryCopy(m, K, L, b)
				} else {
				}
				z = 16
				A = 4
				B = u - A
				if A < B {
					c = c + z
					u = B
					d = d + z
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22847(m *base.Module, l0 int32, l1 float64, l2 int32) int32 {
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
func Fn22888(m *base.Module, l0 float64, l1 int32, l2 int32) {
	a := m.M
	var B, C, D, E, v, b, Q, p, q, R, S, T, U, g, V, r float64
	var s, W, X, Y, Z, h, F, G, H, j, aa, ab, ac, ad, t, e float64
	var f, c, w, d, I, J, ae, af, K, L, x, u, N float64
	var ag, k, y, ah, ai, l, z, aj, ak, n, A, al, i, o, O int32
	var P int64
	B = base.F64_mul(base.F64_add(l0, float64(-2.4478915e+06)), float64(0.017202791632524146))
	C = float64(6.283185307179586)
	D = float64(-6.283185307179586)
	E = base.F64_add(base.F64_add(base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(B, C)), D), B), float64(4.87650757829735)), float64(-4.935239984568769))
	v = base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(E, C)), D), E)
	*(*float64)(unsafe.Add(a, uint32(l2))) = v
	b = v
g:
	ag = m.G0
	k = ag - 16
	m.G0 = k
	y = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if uint32(y) <= 1072243195 {
		goto h
	}
	if 2146435072 <= uint32(y) {
		g = base.F64_sub(b, b)
		goto a
	}
	ah = Fn27828(m, b, k)
	a = m.M
	p = *(*float64)(unsafe.Add(a, uint32(k)+8))
	q = *(*float64)(unsafe.Add(a, uint32(k)))
	switch ah&3 - 1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
	R = Fn27827(m, q, p)
	a = m.M
	g = R
a:
	m.G0 = k + 16
	ai = m.G0
	l = ai - 16
	m.G0 = l
	z = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if uint32(z) <= 1072243195 {
		goto l
	}
	if 2146435072 <= uint32(z) {
		goto m
	}
	aj = Fn27828(m, b, l)
	a = m.M
	r = *(*float64)(unsafe.Add(a, uint32(l)+8))
	s = *(*float64)(unsafe.Add(a, uint32(l)))
	switch aj&3 - 1 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	default:
	}
	W = Fn27829(m, s, r, 1)
	a = m.M
	h = W
b:
	m.G0 = l + 16
	F = float64(-0.016713)
	G = base.F64_sub(base.F64_add(base.F64_mul(h, F), b), v)
	H = base.F64_sub(b, base.F64_div(G, base.F64_add(base.F64_mul(g, F), float64(1))))
	if base.F64_gt(base.F64_abs(G), float64(1e-05)) != 0 {
		b = H
		goto g
	}
	j = base.F64_mul(H, float64(0.5))
	ak = m.G0
	n = ak - 16
	m.G0 = n
	A = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(j))>>32)) & 2147483647
	if uint32(A) <= 1072243195 {
		goto q
	}
	if 2146435072 <= uint32(A) {
		goto r
	}
	al = Fn27828(m, j, n)
	a = m.M
	ab = *(*float64)(unsafe.Add(a, uint32(n)))
	ac = *(*float64)(unsafe.Add(a, uint32(n)+8))
	ad = Fn27854(m, ab, ac, al&1)
	a = m.M
	t = ad
d:
	m.G0 = n + 16
	e = base.F64_mul(t, float64(1.016855026112798))
	P = base.I64_reinterpret_f64(e)
	i = base.I32_wrap_i64(int64(uint64(P)>>32)) & 2147483647
	if 1141899264 <= uint32(i) {
		goto s
	}
	if uint32(i) <= 1071382527 {
		goto t
	}
	f = base.F64_abs(e)
	if uint32(i) <= 1072889855 {
		goto u
	}
	if uint32(i) <= 1073971199 {
		goto v
	}
	c = base.F64_div(float64(-1), f)
	o = 3
c:
	w = base.F64_mul(c, c)
	d = base.F64_mul(w, w)
	I = base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	J = base.F64_mul(w, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if uint32(i) <= 1071382527 {
		goto w
	}
	O = o << 3
	ae = *(*float64)(unsafe.Add(a, uint32(O)+uint32(_consts[152])))
	af = *(*float64)(unsafe.Add(a, uint32(O)+uint32(_consts[153])))
	K = base.F64_sub(ae, base.F64_sub(base.F64_sub(base.F64_mul(c, base.F64_add(I, J)), af), c))
	if P < 0 {
		goto x
	}
	L = K
y:
	x = L
e:
	u = x
f:
	N = base.F64_add(base.F64_add(u, u), float64(4.935239984568769))
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(N, float64(6.283185307179586))), float64(-6.283185307179586)), N)
	return
h:
	if uint32(y) < 1044816030 {
		g = float64(1)
		goto a
	}
	Q = Fn27827(m, b, float64(0))
	a = m.M
	g = Q
	goto a
k:
	U = Fn27829(m, q, p, 1)
	a = m.M
	g = U
	goto a
j:
	T = Fn27827(m, q, p)
	a = m.M
	g = base.F64_neg(T)
	goto a
i:
	S = Fn27829(m, q, p, 1)
	a = m.M
	g = base.F64_neg(S)
	goto a
l:
	if uint32(z) < 1045430272 {
		h = b
		goto b
	}
	V = Fn27829(m, b, float64(0), 0)
	a = m.M
	h = V
	goto b
m:
	h = base.F64_sub(b, b)
	goto b
p:
	Z = Fn27827(m, s, r)
	a = m.M
	h = base.F64_neg(Z)
	goto b
o:
	Y = Fn27829(m, s, r, 1)
	a = m.M
	h = base.F64_neg(Y)
	goto b
n:
	X = Fn27827(m, s, r)
	a = m.M
	h = X
	goto b
q:
	if uint32(A) < 1044381696 {
		t = j
		goto d
	}
	aa = Fn27854(m, j, float64(0), 0)
	a = m.M
	t = aa
	goto d
r:
	t = base.F64_sub(j, j)
	goto d
s:
	if base.F64_ne(e, e) != 0 {
		x = e
		goto e
	}
	u = base.F64_copysign(float64(1.5707963267948966), e)
	goto f
t:
	if 1044381696 <= uint32(i) {
		c = e
		o = -1
		goto c
	}
	x = e
	goto e
u:
	if !(uint32(i) <= 1072037887) {
		c = base.F64_div(base.F64_add(f, float64(-1)), base.F64_add(f, float64(1)))
		o = 1
		goto c
	}
	c = base.F64_div(base.F64_add(base.F64_add(f, f), float64(-1)), base.F64_add(f, float64(2)))
	o = 0
	goto c
v:
	c = base.F64_div(base.F64_add(f, float64(-1.5)), base.F64_add(base.F64_mul(f, float64(1.5)), float64(1)))
	o = 2
	goto c
w:
	u = base.F64_sub(c, base.F64_mul(c, base.F64_add(I, J)))
	goto f
x:
	L = base.F64_neg(K)
	goto y
}
func Fn23074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var p, b, q, r, s, t, i, c, j, h, u, k, v, w, x, y int32
	var z, l, A, B, C, d, e, n, f, D, o, E, F, G, H, I int32
	var g int64
	_, _, _, _ = t, v, F, H
	p = m.G0
	b = p - 384
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < q {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if r == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 23895680
	t = Fn23205(m, b+4)
	a = m.M
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+148)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b + 152
	*(*uint8)(unsafe.Add(a, uint32(b)+136)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b))) = 23911364
	c = b + 288
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(j)
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(j)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = g
	*(*uint16)(unsafe.Add(a, uint32(c)+56)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(c))) = 23908372
	h = b + 352
	u = 17
	*(*uint8)(unsafe.Add(a, uint32(h)+10)) = uint8(u)
	k = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+8)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(h))) = 23903124
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = 9355702
	v = Fn23533(m, c, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Fn23587(m, x+752, b, l4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < z {
		goto a
	}
	l = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 0
	B = Fn23231(m, b, l3, l4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if l < 0 {
		goto e
	}
	d = l >> 5
f:
	if d == 0 {
		goto a
	}
	if B == 0 {
		goto a
	}
	e = b + 368
	n = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(e))) = 23895828
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	if d == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if D == -1 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if o == -1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d + o
	E = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = E + d
a:
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = 24307336
	F = Fn23228(m, b, b+368, l4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = Fn23760(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
c:
	m.G0 = b + 384
	return l2
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	Fn26629(m, l2)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto c
	}
b:
	return 0
e:
	d = A
	goto f
}
func Fn23281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	R = Fn25721(m, l0, 719162, c+12)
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
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(r<<1+N<<24>>23)+uint32(_consts[154]))))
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
func Fn23533(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn25407(m, k)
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
	e = Fn25405(m, b)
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
func Fn23598(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, n, d, o, p, e, q, r, f, s, g, h, t, i, j, k int32
	var l, u, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if o < 0 {
		goto d
	}
e:
	if o <= 0 {
		goto b
	}
	if 0 <= n {
		goto b
	}
	return -1
a:
	return b
d:
	if 0 < n {
		b = 1
		goto a
	}
	goto e
b:
	p = *(*int32)(unsafe.Add(a, _consts[155]))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	q = 2
	r = *(*int32)(unsafe.Add(a, uint32(p+e<<(uint(q)%32))))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(p+f<<(uint(q)%32))))
	if r < s {
		goto f
	}
	g = 1
	if s < r {
		b = g
		goto a
	}
	if e < f {
		goto g
	}
	if f < e {
		b = g
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = h + 51
	if uint32(t) < 4294967288 {
		goto h
	}
	i = h*3 + 180
i:
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = j + 59
	if uint32(k) < 8 {
		goto j
	}
	l = j - 30
k:
	if i < l {
		b = g
		goto a
	}
	if l < i {
		b = -1
		goto a
	}
	u = base.B2i32(4294967287 < uint32(t))
	if u == 0 {
		goto l
	}
c:
	b = 0 - u&base.B2i32(7 < uint32(k))
	goto a
f:
	return -1
g:
	return -1
h:
	i = h - 30
	goto i
j:
	l = j*3 + 180
	goto k
l:
	if uint32(k) < 8 {
		b = 1
		goto a
	}
	goto c
	goto c
}
func Fn23613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e = Fn25405(m, 72)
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
	f = Fn25405(m, d<<2)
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
	Fn25407(m, v)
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
	A = Fn23600(m, b, l2, l3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, H, d, I, J, K, L, t, u, v, b, w, N, x, y, e int32
	var z, O, P, Q, R, f, S, T, U, V, A, h, B, k, p, W int32
	var q, X, l, i, c, C, Y, D, E, g, F, Z, aa, ab, ac, j int32
	var G, n, ad, ae, af, r, ag, ah, ai, aj, s, ak, al int32
	_ = ai
	o = 0
	H = m.G0
	d = H + -64
	m.G0 = d
	if l3 <= l2 {
		j = o
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+304)))
	if I&1 != 0 {
		f = o
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if L != 0 {
		goto g
	}
	t = l1 + 4
h:
	u = J<<1 + t
	v = u + l2<<1
	b = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if b&63488 != 55296 {
		e = b
		goto b
	}
	if b&1024 == 0 {
		goto i
	}
	if l2 <= 0 {
		e = b
		goto b
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(v-2))))
	if y&64512 != 55296 {
		e = b
		goto b
	}
	e = b + y<<10 - 56613888
b:
	z = e
j:
	O = Fn26551(m, l0+284, z)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		f = o
		goto e
	}
	Q = Fn23214(m, l1, l2, l0+436, 0, l4)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	f = Q
e:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+520)))
	if S&1 != 0 {
		j = f
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if V != 0 {
		goto k
	}
	A = l1 + 4
l:
	h = T<<1 + A
	B = 1
	k = l3 - B
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h+k<<(uint(B)%32)))))
	if l3 < 2 {
		l = p
		i = k
		goto f
	}
	if p&64512 != 56320 {
		l = p
		i = k
		goto f
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(h+l3<<1-4))))
	if W&64512 == 55296 {
		goto m
	}
	q = k
n:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(h+q<<1))))
	l = X
	i = q
f:
	c = l & 65535
	if l&63488 != 55296 {
		g = c
		goto c
	}
	if c&1024 == 0 {
		goto o
	}
	if i <= 0 {
		g = c
		goto c
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(h+i<<1-2))))
	if E&64512 != 55296 {
		g = c
		goto c
	}
	g = c + E<<10 - 56613888
c:
	F = g
p:
	Z = Fn26551(m, l0+500, F)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		j = f
		goto d
	}
	ab = Fn23214(m, l1, l3+f, l0+652, 0, l4)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	j = ab + f
d:
	G = l3 + j
	n = Fn23217(m, l1, l2, l0+4, l4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+268)))
	if ae == 1 {
		goto q
	}
	s = n
r:
	ak = Fn23217(m, l1, s+G, l0+136, l4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.G0 = d - -64
	return ak + (s + j)
g:
	t = K
	goto h
i:
	w = l2 + 1
	N = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	if w == N {
		e = b
		goto b
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(u+w<<1))))
	if x&64512 != 56320 {
		e = b
		goto b
	}
	z = b<<10 + x - 56613888
	goto j
a:
	return 0
k:
	A = U
	goto l
m:
	q = l3 - 2
	goto n
o:
	C = i + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	if C == Y {
		g = c
		goto c
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(h+C<<1))))
	if D&64512 != 56320 {
		g = c
		goto c
	}
	F = c<<10 + D - 56613888
	goto p
q:
	af = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(af)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24307284
	r = 0
	ag = Fn23216(m, l1, l2+n, n+G, d, r, r, r, l4)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn26647(m, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	s = ag + n
	goto r
}
func Fn23862(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, j, g, k, l, n, o, p, q, h, d, e, c, f, r, s int32
	var t, u, v, w, x, y, z, i, A int32
	var B float64
	var C int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l2)+396)) = b
	j = *(*int32)(unsafe.Add(a, uint32(l2)+356))
	if j < b {
		goto d
	}
	h = b
e:
	if h <= 0 {
		goto a
	}
	d = 0
	e = d
	c = d
	f = d
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r+c)))
	t = *(*int32)(unsafe.Add(a, uint32(s+8)+24))
	switch t - 1 {
	case 0:
		goto g
	default:
	case 4:
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	if b <= 0 {
		goto a
	}
	g = Fn25405(m, b<<3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if g == 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+360)))
	if l != 0 {
		goto i
	}
j:
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+360)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l2)+356)) = b
	*(*int32)(unsafe.Add(a, uint32(l2)+352)) = g
	q = *(*int32)(unsafe.Add(a, uint32(l2)+396))
	h = q
	goto e
b:
	return
i:
	n = *(*int32)(unsafe.Add(a, uint32(l2)+352))
	Fn25407(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto j
c:
	if base.B2i32(l3 <= d) == 0 {
		goto a
	}
	i = e + 1
	A = *(*int32)(unsafe.Add(a, uint32(l2)+396))
	if i < A {
		e = i
		c = c + 4
		f = f + 8
		goto f
	}
	goto a
h:
	x = *(*int32)(unsafe.Add(a, uint32(l2)+352))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y+c)))
	C = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(x+f))) = C
	goto c
g:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u+c)))
	B = *(*float64)(unsafe.Add(a, uint32(v)+16))
	Fn23566(m, l1, B)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+392)) = e
	goto c
}
func Fn24111(m *base.Module, l0 int64, l1 int32) int32 {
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
	D = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(o-p*B))+uint32(_consts[156]))))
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
func Fn24176(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
							v = int32(*(*uint16)(unsafe.Add(a, uint32(f+int32(uint32(b)>>10)&4194302)+uint32(_consts[157]))))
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
func Fn24213(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, r, s, t, u, j, v, k, w, l, d, x, e, n, o, y int32
	var p, z, A, q, B, f, g, C, D, E, F, h, i, G, H, I int32
	var J, b int32
	var K, L int64
	c = 0
	K = *(*int64)(unsafe.Add(a, uint32(l0)))
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	if K != L {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r != s {
		goto a
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+12)))
	if t != u {
		goto a
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+20)))
	if j&1 != 0 {
		goto d
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+20)))
	if k&1 != 0 {
		b = c
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	l = base.I32_extend16_s(j)
	if l < 0 {
		goto e
	}
	d = l >> 5
f:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	e = base.I32_extend16_s(k)
	if e < 0 {
		goto g
	}
	n = e >> 5
h:
	if d != n {
		b = c
		goto b
	}
	o = l0 + 16
	y = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if e&2 != 0 {
		goto i
	}
	p = y
j:
	z = *(*int32)(unsafe.Add(a, uint32(o)+16))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	if A&2 != 0 {
		goto k
	}
	q = z
l:
	B = Fn27942(m, q, p, d<<1)
	a = m.M
	if base.B2i32(B == 0) == 0 {
		b = c
		goto b
	}
m:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if g != 0 {
		goto n
	}
	if f != 0 {
		goto a
	}
o:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if i != 0 {
		goto p
	}
	if h != 0 {
		goto a
	}
	b = 1
b:
	return b
a:
	return 0
d:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+20)))
	if v&1 != 0 {
		goto m
	}
	goto a
e:
	d = w
	goto f
g:
	n = x
	goto h
i:
	p = l1 + 22
	goto j
k:
	q = l0 + 22
	goto l
n:
	if f == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = m.T0[D].(func(*base.Module, int32, int32) int32)(m, g, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	if E == 0 {
		goto a
	}
	goto o
c:
	return 0
p:
	if h == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	I = m.T0[H].(func(*base.Module, int32, int32) int32)(m, i, h)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	return I
}
func Fn24362(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, n, o, p, q, r, s, t, b, u, j, v, c, d, w, k int32
	var e, x, y, z, A, l, B, C int32
	var f, g, h int64
	i = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23932540
	n = Fn25625(m, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	p = Fn27020(m, l0+20, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn27030(m, l0+40, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn26996(m, l0+60, l2)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 24307056
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307000
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = j
	v = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+240)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = 24307284
	c = l0 + 304
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + 356
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 24307056
	*(*int32)(unsafe.Add(a, uint32(c))) = 24307000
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
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 24307056
	*(*int32)(unsafe.Add(a, uint32(d))) = 24307000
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
	y = Fn27028(m, p, e+1, l2)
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
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 16676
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
func Fn24405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var p, b, q, i, j, k, c, d, e, f, r, g, s, h, t, u int32
	var v, w, x, y, z, l, A, n, o, B, C, D, E, F, G int32
	_ = B
	p = m.G0
	b = p - 32
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < q {
		goto b
	}
	i = Fn27955(m, l2)
	a = m.M
	if 16 <= i {
		goto e
	}
	j = i + 1
	if j != 0 {
		goto f
	}
g:
	k = b + 16
	if k != 0 {
		goto h
	}
i:
	f = Fn26784(m, 8710446, l1, l5)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = Fn26792(m, f, 23941384, 0, l5)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = Fn26786(m, g, b+16, 0, l5)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = Fn26794(m, h, 8869570, b+12, l5)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < w {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if y&1 != 0 {
		goto j
	}
k:
	l = 0
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	n = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if n < l {
		goto l
	}
	o = n >> 5
m:
	B = Fn26644(m, l3, l, o, u, 0, x)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if D&1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
c:
	if h != 0 {
		goto n
	}
o:
	if g != 0 {
		goto p
	}
d:
	if f == 0 {
		goto b
	}
	Fn26767(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	goto b
f:
	base.MemoryCopy(m, b+16, l2, j)
	goto g
h:
	c = k
q:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32((d-65)&255) < 26 {
		goto r
	}
	e = d
s:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(e)
	if e&255 != 0 {
		c = c + 1
		goto q
	}
	goto i
r:
	e = d | 32
	goto s
a:
	return
j:
	z = 2
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(z)
	goto k
l:
	o = A
	goto m
n:
	Fn26767(m, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto o
p:
	Fn26767(m, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn24760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, t, P, u, v, Q, n, o, R, p, w, d, x, y, z, f int32
	var b, S, T, U, V, W, X, Y, Z, aa, ab, ac, A, ad, ae, af int32
	var i, B, C, q, c, ag, D, E, g, F, G, H, ah, j, e, I int32
	var ai, J, K, h, aj, L, k, N, O, r, s int32
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = l
	t = -1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if u < l {
		goto g
	}
	v = u >> 5
h:
	if v <= l2 {
		s = t
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if n < 0 {
		goto i
	}
	o = n >> 5
j:
	if uint32(o) <= uint32(l2) {
		f = 65535
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if n&2 != 0 {
		goto k
	}
	p = R
l:
	w = p + l2<<1
	d = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if d&63488 != 55296 {
		f = d
		goto b
	}
	if d&1024 == 0 {
		goto m
	}
	if l2 <= 0 {
		f = d
		goto b
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(w-2))))
	if z&64512 != 55296 {
		f = d
		goto b
	}
	f = d + z<<10 - 56613888
b:
	b = f
n:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+572))
	if b == S {
		c = l
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+576))
	if T == b {
		goto o
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	if U == b {
		goto p
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+584))
	if V == b {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+588))
	if W == b {
		goto r
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	if X == b {
		goto s
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if Y == b {
		goto t
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+600))
	if Z == b {
		goto u
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+604))
	if aa == b {
		goto v
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	if ab == b {
		goto w
	}
	if uint32(b) <= 55295 {
		goto x
	}
	if uint32(b) <= 65535 {
		goto y
	}
	if 1114111 < uint32(b) {
		i = 4756
		goto c
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[158]))))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&126+ae<<1)+uint32(_consts[159]))))
	i = b&31 + af<<2
c:
	B = 1
	C = int32(*(*uint16)(unsafe.Add(a, uint32(i<<(uint(B)%32))+uint32(_consts[159]))))
	if 704 <= uint32(C) {
		goto z
	}
	q = int32(uint32(C)>>6) - B
A:
	if 9 < uint32(q) {
		s = t
		goto d
	}
	c = q
a:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	E = base.I32_extend16_s(D)
	if E < 0 {
		goto B
	}
	g = E >> 5
C:
	if l2 < g {
		goto D
	}
	F = g
E:
	G = 0
	if G <= l2 {
		goto F
	}
	H = G
G:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if D&2 != 0 {
		goto H
	}
	j = ah
I:
	e = H
	I = 2
J:
	if e < g {
		goto K
	}
	if 0 <= g {
		r = e
		goto e
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(j+e<<1))))
	if J == 0 {
		r = e
		goto e
	}
	K = J
L:
	h = e + 1
	if K&64512 != 55296 {
		k = h
		goto f
	}
	if h == g {
		k = h
		goto f
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(j+h<<1))))
	if aj&64512 == 56320 {
		goto M
	}
	L = h
N:
	k = L
f:
	N = 1
	O = I - N
	if N < O {
		e = k
		I = O
		goto J
	}
	r = k
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = r - l2
	s = c
d:
	return s
g:
	v = P
	goto h
i:
	o = Q
	goto j
k:
	p = l1 + 6
	goto l
m:
	x = l2 + 1
	if x == o {
		f = d
		goto b
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(p+x<<1))))
	if y&64512 != 56320 {
		f = d
		goto b
	}
	b = d<<10 + y - 56613888
	goto n
o:
	c = 1
	goto a
p:
	c = 2
	goto a
q:
	c = 3
	goto a
r:
	c = 4
	goto a
s:
	c = 5
	goto a
t:
	c = 6
	goto a
u:
	c = 7
	goto a
v:
	c = 8
	goto a
w:
	c = 9
	goto a
x:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[159]))))
	i = b&31 + ac<<2
	goto c
y:
	if uint32(b) < 56320 {
		goto O
	}
	A = 0
P:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454+A)+uint32(_consts[159]))))
	i = b&31 + ad<<2
	goto c
O:
	A = 640
	goto P
z:
	q = -1
	goto A
B:
	g = ag
	goto C
D:
	F = l2
	goto E
F:
	H = F
	goto G
H:
	j = l1 + 6
	goto I
K:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(j+e<<1))))
	K = ai
	goto L
M:
	L = e + 2
	goto N
}
func Fn25194(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn27004(m, l0+140, 0, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn26682(m, k, h, c)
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
	u = Fn26628(m, k, b+14, 0, 1)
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
func Fn25322(m *base.Module) int32 {
	a := m.M
	var j, k, e, l, f, n, g, o, b, p, q, r, h, c, s, t int32
	var u, d, v, w, x, i, y int32
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[160]))
	if e != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, _consts[161])) = 0
	f = *(*int32)(unsafe.Add(a, _consts[162]))
	if f != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, _consts[163])) = 0
	g = *(*int32)(unsafe.Add(a, _consts[164]))
	if g != 0 {
		goto h
	}
i:
	b = *(*int32)(unsafe.Add(a, _consts[165]))
	if b != 0 {
		goto j
	}
k:
	h = 0
	*(*int32)(unsafe.Add(a, _consts[166])) = h
	*(*int32)(unsafe.Add(a, _consts[165])) = h
	c = *(*int32)(unsafe.Add(a, _consts[167]))
	if c != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, _consts[167])) = 0
	d = *(*int32)(unsafe.Add(a, _consts[168]))
	if d != 0 {
		goto n
	}
b:
	i = 0
	*(*int32)(unsafe.Add(a, _consts[169])) = i
	*(*int32)(unsafe.Add(a, _consts[168])) = i
	y = m.G0
	m.G0 = y + 32
	return 1
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn26371(m, e)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[160])) = 0
		goto e
	}
a:
	return 0
f:
	Fn26371(m, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[162])) = 0
	goto g
h:
	Fn26371(m, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[164])) = 0
	goto i
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m.T0[q].(func(*base.Module, int32))(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto k
l:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.T0[t].(func(*base.Module, int32))(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto m
n:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	m.T0[w].(func(*base.Module, int32))(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn25784(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, n, f, o, c, p, q, r, g, s, t int32
	var u, d, v, w, x, e, y, z, A, B, C, D, E, F int32
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24038916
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
	Fn26927(m, l0+112)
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
	Fn25407(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+292)) = 0
	D = Fn25342(m, l0)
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
	Fn25824(m, f)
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
	s = Fn25812(m, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn24872(m, s)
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
func Fn25888(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn26494(m, 25706416)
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
	Fn27008(m, h, l1, i, l2)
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
	A = *(*int32)(unsafe.Add(a, _consts[170]))
	Fn27779(m, A)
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
	F = *(*int32)(unsafe.Add(a, _consts[170]))
	Fn27779(m, F)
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
	g = Fn25405(m, 24)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g == 0 {
		goto m
	}
	b = Fn26999(m, g, 15796, 0, l2)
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
func Fn25907(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, I, p, b, J, K, w, L, q, c, i, x, f, N, j, r int32
	var O, y, k, g, l, P, Q, s, R, n, t, z, A, B, C, D int32
	var E, F, e, S, u, v, T, G, o, U, H, V, d, W, X int32
	_ = W
	h = 0
	I = m.G0
	p = I + -64
	m.G0 = p
	b = Fn26640(m, p, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	Fn25873(m, b)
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
	E = Fn26890(m, s+t<<1, C, j+i<<(uint(D)%32), f)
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
	W = Fn26647(m, b)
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
func Fn26010(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, d, i, j, k, b, l, e, c, f, g, n int32
	if uint32(l0) <= 55295 {
		goto c
	}
	if uint32(l0) <= 65535 {
		goto d
	}
	if 1114111 < uint32(l0) {
		b = 3796
		goto a
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[171]))))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+j<<1)+uint32(_consts[172]))))
	b = l0&31 + k<<2
a:
	l = int32(*(*int16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[172]))))
	e = l >> 13
	if e == -4 {
		goto e
	}
	return l0 + e
c:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[172]))))
	b = l0&31 + h<<2
	goto a
d:
	if uint32(l0) < 56320 {
		goto f
	}
	d = 0
g:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+d)+uint32(_consts[172]))))
	b = l0&31 + i<<2
	goto a
f:
	d = 640
	goto g
e:
	c = -156
h:
	f = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[173])))
	g = f & 2097151
	if g == l0 {
		goto i
	}
	if g <= l0 {
		goto j
	}
b:
	return l0
i:
	n = *(*int32)(unsafe.Add(a, uint32(int32(uint32(f)>>19)&8188)+uint32(_consts[174])))
	return n & 2097151
j:
	if c != 0 {
		c = c + 4
		goto h
	}
	goto b
	goto b
}
func Fn26170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
func Fn26371(m *base.Module, l0 int32) {
	a := m.M
	var g, x, y, h, z, A, i, j, k, c, l, n, d, e, f, B int32
	var o, p, q, r, C, s, t, D, u, v, w, b, E, F, G, H int32
	g = 0
	x = m.G0
	m.G0 = x - 32
	y = m.G0
	if y < g {
		goto f
	}
	if l0 == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h != 0 {
		goto g
	}
h:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+49)))
	if F == 0 {
		goto c
	}
	Fn25407(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = m.G0
	m.G0 = H + 32
	return
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z == 0 {
		goto i
	}
j:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j <= 0 {
		b = i
		goto b
	}
	k = i
	c = g
	l = j
k:
	n = k
	d = c * 12
	e = c
l:
	f = n + d
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if B < 0 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if r == 0 {
		goto d
	}
	m.T0[q].(func(*base.Module, int32))(m, r)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if s == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if t == 0 {
		goto e
	}
	m.T0[s].(func(*base.Module, int32))(m, t)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
e:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = e + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v < w {
		k = u
		c = v
		l = w
		goto k
	}
	b = u
b:
	Fn25407(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto h
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if A == 0 {
		b = h
		goto b
	}
	goto j
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = e + 1
	if p < l {
		n = o
		d = d + 12
		e = p
		goto l
	}
	b = o
	goto b
a:
	return
}
func Fn26472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, c, o, d, e, p, j, f, k, l, q, r, s, t, u, b int32
	var v, g, w, x, y, z, n, A, h int32
	_ = y
	i = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == o {
		goto e
	}
f:
	b = Fn25405(m, 56)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if b != 0 {
		goto g
	}
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = n + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(A+n<<2))) = b
	h = b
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
	e = Fn25405(m, d<<2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if e == 0 {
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
	f = j
k:
	if f < d {
		goto l
	}
	k = d
m:
	l = k << 2
	if l == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, e, q, l)
d:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if r != 0 {
		goto n
	}
o:
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	goto f
h:
	d = 32
	goto i
a:
	return 0
j:
	f = c
	goto k
l:
	k = f
	goto m
n:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn25407(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto o
g:
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(g)
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 40
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 9
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(g)
	y = Fn25397(m, b, x, w, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn26661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
func Fn26959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	F = int32(*(*uint16)(unsafe.Add(b, uint32(t<<(uint(u)%32))+uint32(_consts[175]))))
	*(*uint16)(unsafe.Add(b, uint32(a)+14)) = uint16(F)
	G = Fn26628(m, l0, a+14, 0, u)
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
	x = Fn26628(m, l0, a+8, 0, 1)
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
	A = Fn26628(m, l0, a+10, 0, 1)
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
	D = Fn26628(m, l0, a+12, 0, 1)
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
func Fn27002(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	k = Fn25406(m, t, d<<2)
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
	Fn27003(m, l0, l, l2)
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
	Fn26537(m, c+i, B+c)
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
func Fn27570(m *base.Module, l0 int32, l1 int64, l2 int32) int64 {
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
	C = Fn27653(m, B, x, 0)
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
	H = Fn27653(m, c, 26, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H < 0 {
		goto k
	}
	b = Fn27517(m, c, 4, e+10, l2)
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
	j = Fn27625(m, c)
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
	n = Fn27625(m, c)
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
	Fn27978(m, b)
	a = m.M
	goto C
D:
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn27978(m, R)
	a = m.M
	goto E
q:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if S == 1 {
		goto F
	}
G:
	Fn27978(m, b)
	a = m.M
	goto r
F:
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn27978(m, T)
	a = m.M
	goto G
s:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 22
	*(*int32)(unsafe.Add(a, uint32(l2))) = 4
	goto c
}
func Fn27871(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, J, l, n, K, L, o, p, d, e, q, r, f, s, N, t int32
	var u, g, v, b, w, x, O, h, y, c, z, P, Q, A, B, i int32
	var j, C, D, k, E, R, F, G, S, H int32
	switch l1 - 1 {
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
	case 6:
		goto i
	case 7:
		goto j
	case 8:
		goto k
	case 9:
		goto l
	case 10:
		goto m
	case 11:
		goto n
	default:
		H = 0
	}
o:
	return H
n:
	H = base.B2i32(uint32(l0-48) < 10) | base.B2i32(uint32(l0|32-97) < 6)
	goto o
m:
	S = Fn27866(m, l0, 0)
	a = m.M
	return base.B2i32(S != l0)
l:
	if l0 == 0 {
		goto p
	}
	if l0 != 0 {
		goto q
	}
	k = 0
r:
	E = k + 4
	R = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[177])))
	if R != 0 {
		k = E
		goto r
	}
	F = (E-4)&-4 + 24624432
s:
	G = base.B2i32(F != 0)
t:
	return G
k:
	if uint32(l0) <= 131071 {
		goto u
	}
	A = 0
v:
	return A
j:
	if uint32(l0) <= 254 {
		goto w
	}
	h = 1
	if uint32(l0-57344) < 8185 {
		c = h
		goto a
	}
	if uint32(l0) < 8232 {
		c = h
		goto a
	}
	if uint32(l0-8234) < 47062 {
		c = h
		goto a
	}
	y = 65534
	c = base.B2i32(l0&y != y) & base.B2i32(uint32(l0-65532) < 1048580)
a:
	z = c
x:
	return z
i:
	O = Fn27866(m, l0, 1)
	a = m.M
	return base.B2i32(O != l0)
h:
	if l0 == 0 {
		goto y
	}
	if l0 != 0 {
		goto z
	}
	f = 0
A:
	s = f + 4
	N = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[177])))
	if N != 0 {
		f = s
		goto A
	}
	t = (s-4)&-4 + 24624432
B:
	u = base.B2i32(t != 0)
C:
	if u != 0 {
		goto D
	}
	if uint32(l0) <= 254 {
		goto E
	}
	g = 1
	if uint32(l0-57344) < 8185 {
		b = g
		goto b
	}
	if uint32(l0) < 8232 {
		b = g
		goto b
	}
	if uint32(l0-8234) < 47062 {
		b = g
		goto b
	}
	v = 65534
	b = base.B2i32(l0&v != v) & base.B2i32(uint32(l0-65532) < 1048580)
b:
	w = b
F:
	x = base.B2i32(w != 0)
G:
	return x
g:
	return base.B2i32(uint32(l0-48) < 10)
f:
	return base.B2i32(uint32(l0) < 32) | base.B2i32(uint32(l0-127) < 33) | base.B2i32(l0&-2 == 8232) | base.B2i32(uint32(l0-65529) < 3)
e:
	return base.B2i32(l0 == 32) | base.B2i32(l0 == 9)
d:
	if uint32(l0) <= 131071 {
		goto H
	}
	o = base.B2i32(uint32(l0) < 196606)
I:
	return o
c:
	if 10 <= uint32(l0-48) {
		goto J
	}
	n = 1
K:
	return n
J:
	if uint32(l0) <= 131071 {
		goto L
	}
	l = base.B2i32(uint32(l0) < 196606)
M:
	n = base.B2i32(l != 0)
	goto K
L:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l0)>>8))+uint32(_consts[176]))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l0)>>3)&31|I<<5)+uint32(_consts[176]))))
	l = int32(uint32(J)>>(uint(l0&7)%32)) & 1
	goto M
H:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l0)>>8))+uint32(_consts[176]))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l0)>>3)&31|K<<5)+uint32(_consts[176]))))
	o = int32(uint32(L)>>(uint(l0&7)%32)) & 1
	goto I
y:
	u = 0
	goto C
z:
	p = 24624428
N:
	d = p + 4
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if l0 != e {
		goto O
	}
	q = 0
P:
	if q != 0 {
		p = d
		goto N
	}
	if e != 0 {
		goto Q
	}
	r = 0
R:
	t = r
	goto B
O:
	q = e
	goto P
Q:
	r = d
	goto R
D:
	x = 0
	goto G
E:
	w = base.B2i32(32 < uint32((l0+1)&127))
	goto F
w:
	z = base.B2i32(32 < uint32((l0+1)&127))
	goto x
u:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l0)>>8))+uint32(_consts[178]))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l0)>>3)&31|P<<5)+uint32(_consts[178]))))
	A = int32(uint32(Q)>>(uint(l0&7)%32)) & 1
	goto v
p:
	G = 0
	goto t
q:
	B = 24624428
S:
	i = B + 4
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 != j {
		goto T
	}
	C = 0
U:
	if C != 0 {
		B = i
		goto S
	}
	if j != 0 {
		goto V
	}
	D = 0
W:
	F = D
	goto s
T:
	C = j
	goto U
V:
	D = i
	goto W
}
func Fn27872(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch b - 97 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	default:
	case 6:
		goto f
	case 11:
		goto g
	case 15:
		goto h
	case 18:
		goto i
	case 20:
		goto j
	case 23:
		goto k
	}
a:
	return 0
k:
	o = Fn27948(m, l0, 24628594)
	a = m.M
	if o != 0 {
		goto a
	}
	return 12
j:
	n = Fn27948(m, l0, 24628588)
	a = m.M
	if n != 0 {
		goto a
	}
	return 11
i:
	l = Fn27948(m, l0, 24628582)
	a = m.M
	if l != 0 {
		goto a
	}
	return 10
h:
	j = Fn27948(m, l0, 24628570)
	a = m.M
	if j == 0 {
		goto l
	}
	k = Fn27948(m, l0, 24628576)
	a = m.M
	if k != 0 {
		goto a
	}
	return 9
g:
	i = Fn27948(m, l0, 24628564)
	a = m.M
	if i != 0 {
		goto a
	}
	return 7
f:
	h = Fn27948(m, l0, 24628558)
	a = m.M
	if h != 0 {
		goto a
	}
	return 6
e:
	g = Fn27948(m, l0, 24628552)
	a = m.M
	if g != 0 {
		goto a
	}
	return 5
d:
	f = Fn27948(m, l0, 24628546)
	a = m.M
	if f != 0 {
		goto a
	}
	return 4
c:
	e = Fn27948(m, l0, 24628540)
	a = m.M
	if e != 0 {
		goto a
	}
	return 3
b:
	c = Fn27948(m, l0, 24628528)
	a = m.M
	if c == 0 {
		goto m
	}
	d = Fn27948(m, l0, 24628534)
	a = m.M
	if d != 0 {
		goto a
	}
	return 2
m:
	return 1
l:
	return 8
}
func Fn27898(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, x, y, c, j, k, l, z, d, A, B, n, e, b, o, C int32
	var D, f, E, g, p, F, h, q, r, s, t, u, v, G, w, H int32
	i = 0
	x = m.G0
	m.G0 = x - 32
	y = m.G0
	if y < i {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j != 0 {
		goto e
	}
	t = i
	u = 32
f:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = G | u
	w = t
g:
	H = m.G0
	m.G0 = H + 32
	return w
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	l = l2 - base.B2i32(k != 0)
	if l != 0 {
		goto h
	}
	n = l2
	e = k
	b = 0
i:
	if 1 < uint32(n) {
		h = b
		goto a
	}
	if e == 0 {
		h = b
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, C, o, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if f <= 0 {
		q = b
		r = f
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g + f
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g + p
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(l1+b))) = uint8(F)
	h = b + p
a:
	w = h
	goto g
c:
	if r != 0 {
		goto j
	}
	s = 16
k:
	t = q
	u = s
	goto f
h:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	d = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, z, l1, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if d <= 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	n = l2 - d
	e = B
	b = d
	goto i
b:
	return 0
l:
	q = 0
	r = d
	goto c
j:
	s = 32
	goto k
}
func Fn27904(m *base.Module, l0 int32, l1 int32) int32 {
	var a, c, d, b int32
	a = Fn27955(m, l0)
	c = Fn27911(m, l0, 1, a, l1)
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	if c != a {
		b = -1
	} else {
		b = 0
	}
	return b
}
