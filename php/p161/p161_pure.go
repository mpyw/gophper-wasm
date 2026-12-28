//go:build !arm64 && !amd64

package p161

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p160"
	"unsafe"
)

func Fn251(m *base.Module, l0 int32) {
	a := m.M
	var q, b, g, h, r, s, i, j, d, t, e, k, l, n, o, u int32
	var v, w, c, x, f, y, z, p, A, B, C, D, E, F int32
	q = m.G0
	b = q - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if h != 0 {
		goto c
	}
	i = g
d:
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto e
	}
	c = Fn322(m, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+25)))
	if y == 0 {
		goto f
	}
g:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if B == 0 {
		goto b
	}
	Fn11796(m, l0+72)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
b:
	m.G0 = b + 48
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn11869(m, E, 8583228, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
c:
	Fn320(m, h)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(l0)+88))
		i = s
		goto d
	}
a:
	return
e:
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if t == 1 {
		goto h
	}
	e = d
i:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if l == 0 {
		goto j
	}
	if k&255 == 2 {
		e = l
		goto i
	}
j:
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if k&255 != 1 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	Fn11869(m, o, 8583334, b+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	Fn11869(m, o, 8583457, b+32)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 1
	z = *(*int32)(unsafe.Add(a, uint32(f)+16))
	base.MemoryCopy(m, c+72, z, int32(104))
	p = 0
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = p
	Fn338(m, c, p)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn341(m, c)
	a = m.M
	goto g
}
func Fn260(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, p, q, r, s, t, b, f, k, u, g, v, w, x, y, h int32
	var z, i, A, B, C, D, l, d, E, n, F, G, H, I int32
	var j, J, e, o int64
	_, _ = s, x
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	if c == 0 {
		goto e
	}
	j = base.I64_extend_i32_u(l1)
	J = *(*int64)(unsafe.Add(a, uint32(c-16)))
	if j != J {
		e = j
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c-8)))
	if p != l2 {
		e = j
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	return
c:
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = Fn9569(m, l0, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = b - 16
	if 9223372035 < uint64(e) {
		goto f
	}
	if 999999999 < uint32(l2) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(f))) = e
	k = 0
	u = (base.B2i32(l2 != k) | base.B2i32(e != 0)) & 0
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(u)
	g = k
d:
	if g != 0 {
		goto h
	}
	o = *(*int64)(unsafe.Add(a, uint32(f)))
	if 2147483648 <= uint64(o) {
		goto i
	}
	h = 4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(o)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	i = -4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z & i
	A = *(*int32)(unsafe.Add(a, uint32(b-8)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B & i
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C & i
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b-h))))
	if D != 0 {
		goto j
	}
	l = 2
k:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	d = *(*int32)(unsafe.Add(a, _consts[2]))
	if d == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	n = E - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n == 0 {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if G&-1008 != 0 {
		goto b
	}
	Fn11207(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[2])) = b
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 1
	return
e:
	e = base.I64_extend_i32_u(l1)
	goto c
a:
	return
f:
	g = 10
	goto d
g:
	g = 11
	goto d
h:
	Fn258(m, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return
i:
	w = *(*int32)(unsafe.Add(a, _consts[4]))
	x = Fn9980(m, w, 9230319, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return
j:
	l = 3
	goto k
l:
	Fn11591(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn293(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var e, n, d, o, p, q, b, f, t, g, u, h, v, i, w, j int32
	var x, r, c, s, k, l, y, z, A int32
	var B int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if uint32((n-58)&255) <= 245 {
		goto c
	}
	b = e
d:
	f = b + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 9 < uint32((t-48)&255) {
		c = f
		goto a
	}
	if uint32(l1) < 2 {
		c = f
		goto a
	}
	g = b + 2
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if 9 < uint32((u-48)&255) {
		c = g
		goto a
	}
	if uint32(l1) < 3 {
		c = g
		goto a
	}
	h = b + 3
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if 9 < uint32((v-48)&255) {
		c = h
		goto a
	}
	if uint32(l1) < 4 {
		c = h
		goto a
	}
	i = b + 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if 9 < uint32((w-48)&255) {
		c = i
		goto a
	}
	if uint32(l1) < 5 {
		c = i
		goto a
	}
	j = b + 5
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if 9 < uint32((x-48)&255) {
		c = j
		goto a
	}
	if uint32(l1) < 6 {
		c = j
		goto a
	}
	r = b + 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	c = r
a:
	s = 1
	k = c - b
	l = Fn9493(m, s, k+s)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if k != 0 {
		goto e
	}
f:
	B = Fn27938(m, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	Fn9438(m, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	return B
c:
	d = e + 1
	o = n
g:
	if o&255 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	q = d + 1
	if uint32((p-58)&255) < 246 {
		d = q
		o = p
		goto g
	}
	b = q - 1
	goto d
h:
	return -9999999
b:
	return 0
e:
	base.MemoryCopy(m, l, b, k)
	goto f
}
func Fn380(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, h, l, d, i, n, o, p, q, r, s, t, u, v, w int32
	var x, y, j, k, z, A, f, g, B, C, D, E int32
	var c int64
	e = m.G0
	b = e + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	if l1 != 0 {
		goto c
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	B = Fn12622(m, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
d:
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn11514(m, D, e+-56)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	m.G0 = b - -64
	return
c:
	h = e + -56
	l = m.G0
	d = l - 16
	m.G0 = d
	i = -1
	if l1 == 0 {
		f = i
		goto b
	}
	if h == 0 {
		f = i
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto f
	}
	k = 0
g:
	z = Fn12207(m, h, y, x, w, v, u, t, s, r, q, p, o, n, k, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = z
b:
	m.G0 = d + 16
	if f == 0 {
		goto d
	}
	goto e
f:
	k = 8580213
	goto g
a:
	return
}
func Fn399(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, C, b, D, r, E, g, F, h, s, j, k, l, G, t, u int32
	var n, v, w, H, x, y, I, J, d, i, o, K, L, z, p, N int32
	var O, P, Q, R, S, T, U, V, A, B, W, q, X, e, Y, Z int32
	var aa, ab, c int32
	f = 0
	C = m.G0
	b = C - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	D = Fn27963(m, l0, 9209737)
	a = m.M
	if D != 0 {
		goto h
	}
	g = Fn12507(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if g == 0 {
		d = l0
		i = f
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto e
	}
	s = 8833270
	if h == s {
		goto f
	}
	if h == 0 {
		goto i
	}
	j = h
	k = s
	l = 3
j:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	u = G - t
	if u != 0 {
		v = u
		goto k
	}
	if l == 0 {
		goto f
	}
	n = 1
	if t != 0 {
		j = j + n
		k = k + n
		l = l - n
		goto j
	}
f:
	v = 0
k:
	w = v
l:
	if w == 0 {
		goto e
	}
	Fn12496(m, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = l0
	i = f
d:
	o = Fn9259(m, d, b+12, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if l2 == 0 {
		goto c
	}
	if o == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	z = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if z == 0 {
		goto c
	}
	p = 0
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = m.T0[z].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, o, N, 2, b+16, p)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != -1 {
		goto c
	}
	if i == 0 {
		c = p
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[6]))
	m.T0[Q].(func(*base.Module, int32))(m, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	c = p
b:
	m.G0 = b + 160
	return c
h:
	r = 0
	Fn8924(m, r, 2, 8541739, r)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		c = f
		goto b
	}
a:
	return 0
e:
	x = 0
	y = Fn12504(m, l0, x)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn12496(m, g)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if y == 0 {
		c = x
		goto b
	}
	d = y
	i = 1
	goto d
i:
	w = -1
	goto l
c:
	S = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if S != 0 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	if A != 0 {
		q = A
		goto g
	}
	B = Fn9266(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = B
	q = B
g:
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = Fn9264(m, X, l1, 8, 0, q)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if e != 0 {
		goto n
	}
o:
	if i == 0 {
		c = e
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, _consts[6]))
	m.T0[aa].(func(*base.Module, int32))(m, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	c = e
	goto b
m:
	T = *(*int32)(unsafe.Add(a, _consts[9]))
	U = Fn11503(m, 25526224, 8435288, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	q = U
	goto g
n:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+84))
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = Z | 128
	goto o
}
func Fn518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, b, g, z, j, p, A, k, B, C, D, E, F, l, G, n int32
	var H, c, d, I, q, J, r, e, K, s, t, u, h, i, v, L int32
	var N, o, O, P, w, Q, R, x, S, f int32
	y = m.G0
	b = y - 80
	m.G0 = b
	g = Fn539(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	C = Fn16961(m, l0, g, b+16, b+12)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l2 != 0 {
		goto f
	}
	r = c << 1
	e = Fn9485(m, r&-8+24)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	s = 16
	t = e + s
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if u != 0 {
		goto g
	}
c:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(t+Q<<1))) = uint8(R)
	x = e
h:
	Fn541(m, g)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = x
b:
	m.G0 = b + 80
	return f
a:
	return 0
d:
	if l3 != 0 {
		goto i
	}
	k = 0
	Fn8924(m, k, 2, 8695923, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = k
	goto b
i:
	j = 0
	p = 2
	Fn9216(m, l3, j, p, 1, p, 8695923, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = j
	goto b
e:
	Fn541(m, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn441(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if l3 != 0 {
		goto j
	}
	n = 0
	Fn8924(m, n, 2, 8803055, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = n
	goto b
j:
	l = 0
	Fn9216(m, l3, l, 2, 1, 69, 8803055, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = l
	goto b
f:
	d = Fn9485(m, c&-8+24)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	q = d + 16
	if c != 0 {
		goto k
	}
l:
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(q+c))) = uint8(J)
	x = d
	goto h
k:
	base.MemoryCopy(m, q, b+16, c)
	goto l
g:
	h = t
	i = b + s
	v = u
m:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(L)>>4))+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(N)
	o = 1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O&15)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(h+o))) = uint8(P)
	w = v - o
	if w != 0 {
		h = h + 2
		i = i + o
		v = w
		goto m
	}
	goto c
	goto c
}
func Fn535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var i, w, b, x, j, y, z, k, A, B, C, l, D, n, f, E int32
	var o, p, F, G, H, q, I, r, J, s, K, t, g, d, L, u int32
	var N, O, P, h, e, Q, R, v, S, T, c int32
	i = 0
	w = m.G0
	b = w - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	if l0 == i {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = x
f:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	if z != 1 {
		goto d
	}
	k = 0
	A = Fn15064(m, l1, k, b+12, k, l6)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto d
	}
	Fn441(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = 0
	Fn8924(m, l, 2, 8925283, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = -1
b:
	m.G0 = b + 16
	return c
e:
	j = 0
	goto f
d:
	n = (base.B2i32(l7 != 0) | y) & 1
	if n != 0 {
		goto g
	}
	f = 9355702
h:
	if f == 0 {
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if E&1 == 0 {
		goto c
	}
	o = 0
	if n != 0 {
		goto i
	}
	p = o
j:
	F = Fn15064(m, l1, o, b+12, f, p)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto c
	}
	Fn441(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	q = 0
	Fn8924(m, q, 2, 8926068, q)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		c = -1
		goto b
	}
a:
	return 0
c:
	r = l6 + j
	if l0 == 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = J & 983047
l:
	if s == 65538 {
		goto m
	}
	g = r
n:
	d = Fn9485(m, g&-8+24)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	u = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	N = Fn15064(m, l1, d+16, b+12, l5, l6)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto o
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l4))) = T
	c = u
	goto b
g:
	f = l7
	goto h
i:
	p = l8
	goto j
k:
	s = 0
	goto l
m:
	if l0 == 0 {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = K
q:
	g = t + r
	goto n
p:
	t = 0
	goto q
o:
	Fn441(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	h = -1
	e = *(*int32)(unsafe.Add(a, uint32(l3)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if Q&64 != 0 {
		c = h
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	v = R - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		c = h
		goto b
	}
	Fn9438(m, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = h
	goto b
}
func Fn733(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, c, q, r, e, f, s, t, g, u, b, v, w, x, y, z int32
	var A, B, h, C, D, E, F, G, H, i, I, j, J, K, k, L int32
	var l, N, O, P, Q, R, S, T, U, V, W, d, X, n, o, Y int32
	_, _, _, _ = w, E, S, V
	p = m.G0
	c = p - 16
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = e - 12
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if s != 0 {
		goto d
	}
e:
	g = 0
	Fn11869(m, g, 8915167, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
c:
	Fn9523(m)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto b
	}
a:
	return
f:
	b = e - 16
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	w = Fn19907(m, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn730(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != -1 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e-8))))
	if t != 0 {
		goto f
	}
	goto e
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	h = Fn19905(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if 2 <= uint32(h-100) {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	S = Fn19907(m, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[11]))
	V = Fn9569(m, l1, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(d-20))) = b
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d-24))) = X
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(d-16))) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(d-12))) = 4294967295
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = Y + n
	goto b
g:
	A = *(*int32)(unsafe.Add(a, _consts[12]))
	if A == 0 {
		goto i
	}
	goto h
j:
	if h == 1 {
		goto k
	}
l:
	G = *(*int32)(unsafe.Add(a, _consts[12]))
	if G == 0 {
		goto m
	}
n:
	Fn11796(m, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	E = Fn19907(m, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto l
m:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i == 0 {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	j = I
p:
	J = Fn20103(m, j)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k == 0 {
		goto q
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	l = L
r:
	N = Fn19928(m, l)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	Fn692(m, H, J, 8570008, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto n
o:
	j = 0
	goto p
q:
	l = 0
	goto r
}
func Fn757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, f, g, p, q, d, h, i, r, s, j, k, t, u, e int32
	var l, n, o, v, w, x int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch l2 {
	case 0:
		j = *(*int32)(unsafe.Add(a, uint32(b)+8))
		if uint32(j) < uint32(l1) {
			k = -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = k
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
			return k
		}
		*(*int32)(unsafe.Add(a, uint32(l3))) = l1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
		t = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
		u = t & 65015
		*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(u)
		return 0
	case 1:
		c = *(*int32)(unsafe.Add(a, uint32(b)+4))
		if l1 < 0 {
			if uint32(c) < uint32(0-l1) {
				f = -1
				*(*int32)(unsafe.Add(a, uint32(l3))) = f
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
				return f
			}
			g = l1 + c
			*(*int32)(unsafe.Add(a, uint32(l3))) = g
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
			p = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
			q = p & 65015
			*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(q)
			return 0
		}
		d = l1 + c
		h = *(*int32)(unsafe.Add(a, uint32(b)+8))
		if uint32(h) < uint32(d) {
			i = -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = i
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
			return i
		}
		*(*int32)(unsafe.Add(a, uint32(l3))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
		r = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
		s = r & 65015
		*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(s)
		return 0
	case 2:
		e = *(*int32)(unsafe.Add(a, uint32(b)+8))
		if 0 < l1 {
			l = -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = l
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
			return l
		}
		if uint32(e) < uint32(0-l1) {
			n = -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = n
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
			return n
		}
		o = l1 + e
		*(*int32)(unsafe.Add(a, uint32(l3))) = o
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
		v = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
		w = v & 65015
		*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(w)
		return 0
	default:
		x = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, uint32(l3))) = x
		return -1
	}
}
func Fn926(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, p, q, r, s, b, k, t, u, v, w, c, x, y, z, A int32
	var B, g, l, n, d, h, C, D, i, o, E, F, G, e, H, I int32
	var J, j int32
	f = l0
	if f != 0 {
		goto d
	}
	r = Fn9493(m, 1, 76)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	b = r
e:
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 566
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 567
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 8796093024256
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 2048
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b
	if f != 0 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, _consts[13]))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if x != 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = B + 2048
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(g) < uint32(l) {
		goto h
	}
	n = g
i:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	d = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if d != 0 {
		goto j
	}
	E = Fn9447(m, c, 27)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = E
b:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	I = Fn9485(m, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = I
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	return b
d:
	p = Fn9514(m, 1, 76)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		b = p
		goto e
	}
a:
	return 0
f:
	k = Fn9436(m, 2048)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	v = Fn9436(m, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = v
	goto k
g:
	y = *(*int32)(unsafe.Add(a, uint32(c)+208))
	z = m.T0[y].(func(*base.Module, int32) int32)(m, 2048)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = z
	goto b
h:
	n = l
	goto i
l:
	Fn9435(m, 8903246)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if h != 0 {
		goto m
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = h
	e = d
	goto b
m:
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(d)+2044))
	i = C ^ (D ^ (d + 2044))
	o = 8
	if h != int32(uint32((i^base.I32_rotr(i, int32(16)))&-16711936)>>(uint(o)%32))^base.I32_rotr(i, o) {
		goto l
	}
	goto c
	goto c
}
func Fn1004(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, b, f, r, k, s, t, l, u, g, v, n, w, x, y int32
	var z, o, p, d, h, A, c, B, q, C, D, i int32
	j = 0
	e = m.G0
	b = e + -64
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	r = *(*int32)(unsafe.Add(a, uint32(f)+28))
	switch r - 2 {
	case 0:
		goto d
	case 1:
		goto e
	default:
		i = j
	}
c:
	m.G0 = b - -64
	return i
d:
	l = 1
	u = *(*int32)(unsafe.Add(a, uint32(l3)+504))
	*(*int32)(unsafe.Add(a, uint32(l3)+504)) = u + l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3 + 504
	g = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if g != 0 {
		goto f
	}
	n = l
g:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	Fn1036(m, l3, f, b, 3, e+-48)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if x == 0 {
		goto h
	}
	Fn981(m, l3, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch z - 4 {
	case 0:
		goto i
	default:
		c = 0
	case 2:
		goto j
	}
b:
	Fn11796(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	q = c
k:
	Fn11796(m, e+-48)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn11796(m, e+-32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	i = q
	goto c
e:
	k = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if k == 0 {
		i = j
		goto c
	}
	s = Fn27905(m, l0, 1, l2, k)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		i = s
		goto c
	}
a:
	return 0
f:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = v + 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	n = 265
	goto g
h:
	q = 268435456
	goto k
i:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(h-268435456) < 2 {
		c = h
		goto b
	}
	if h == 0 {
		c = h
		goto b
	}
	Fn11873(m, 9105360, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = 268435456
	goto b
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if uint32(l2) < uint32(p) {
		goto l
	}
	d = p
m:
	if d == 0 {
		c = d
		goto b
	}
	base.MemoryCopy(m, l0, o+16, d)
	c = d
	goto b
l:
	d = l2
	goto m
}
func Fn1207(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, s, b, t, u, v, c, w, x, y, z, i, A, B, d, C int32
	var j, e, D, f, E, F, G, g, H, I, J, k, l, K, L, N int32
	var n, o, O, P, Q, R, p, S, T, U, V, q, W, r, X, Y int32
	_, _, _, _ = F, I, L, P
	h = 0
	s = m.G0
	b = s - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	u = Fn9560(m, t, 9287431, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto c
	}
	c = Fn1563(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	y = Fn12622(m, 9164328)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = y
	i = 0
	A = Fn12412(m, c, 8708661, i, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = Fn1566(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if d != 0 {
		goto e
	}
	j = 0
f:
	e = Fn1342(m, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = Fn12431(m, c, e, 8708661, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn12447(m, c, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = Fn12431(m, c, e, 8948223, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = Fn12447(m, f, g)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if k != 0 {
		goto g
	}
	n = 1
h:
	o = Fn12431(m, c, e, 8411934, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn12447(m, f, o)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if A == 0 {
		goto b
	}
	if f == 0 {
		goto b
	}
	if g == 0 {
		goto b
	}
	if o == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = 0
	if n&base.B2i32(R != p) == p {
		goto i
	}
b:
	Fn1201(m, 11, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn12417(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn1569(m, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return
a:
	return
d:
	Fn1201(m, 11, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
e:
	j = d + 8
	goto f
g:
	l = Fn12431(m, c, e, 8828907, k)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn12447(m, g, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	n = base.B2i32(l == 0)
	goto h
i:
	V = *(*int32)(unsafe.Add(a, _consts[14]))
	q = Fn1540(m, l1, V, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 9927344
	X = 2
	*(*uint8)(unsafe.Add(a, uint32(r)+24)) = uint8(X)
	Y = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = d
	goto c
}
func Fn1228(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, b, C, n, D, d, E, e, F, G, f, H, o, I, i, j int32
	var p, q, r, g, s, h, t, J, k, u, v, K, L, N, w, x int32
	var O, P, Q, c, l, R, S, y, z, T, U, V, A, W, X, Y int32
	var Z int32
	B = m.G0
	b = B - 32
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if C != 1 {
		goto h
	}
	e = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if F == 8 {
		goto i
	}
	if l2 != 0 {
		goto e
	}
	Fn9525(m, 9, 1, 0, 18, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
h:
	n = 1
	Fn9524(m, n, n)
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
e:
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn9525(m, 3, 1, Y+16, 0, e)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = k - 16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(w-16)))
	if x == 0 {
		goto k
	}
	c = *(*int32)(unsafe.Add(a, uint32(k-12)))
	l = *(*int32)(unsafe.Add(a, uint32(x)))
	R = *(*int32)(unsafe.Add(a, uint32(l)+20))
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	if R != S {
		goto l
	}
	if c == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = V + 1
	if A == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
f:
	Fn12449(m, l)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn1506(m, l, l1, u)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
i:
	if l2 == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if f == l2 {
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if H&1 != 0 {
		goto m
	}
	r = f
n:
	g = *(*int32)(unsafe.Add(a, uint32(r)+8))
	s = base.B2i32(g == l2)
	if g == l2 {
		h = s
		goto d
	}
	if g != 0 {
		r = g
		goto n
	}
	h = s
d:
	t = h
o:
	if t != 0 {
		goto c
	}
	goto e
m:
	o = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if o == 0 {
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)+288))
	i = I
	j = o - 1
q:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	q = base.B2i32(p == l2)
	if p == l2 {
		h = q
		goto d
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto q
	}
	h = q
	goto d
p:
	t = 0
	goto o
j:
	K = *(*int32)(unsafe.Add(a, uint32(k)+16))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	Fn11869(m, 0, 9034556, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
k:
	O = *(*int32)(unsafe.Add(a, uint32(w)+16))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P
	Fn11869(m, 0, 9034556, b+16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
l:
	if c != 0 {
		goto r
	}
g:
	z = 9908232
s:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
	Fn1201(m, 8, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
r:
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if y != 0 {
		z = y
		goto s
	}
	goto g
	goto g
}
func Fn1444(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d, p, b, j, c, e, q, r, s, k, t, f, g, u, v, w int32
	var l, n, x, y, h, i, z, A, o, B, C, D, E int32
	d = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p + d
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l5
	if l3 == 0 {
		goto g
	}
	f = 0
	g = d
d:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if u&64 == 0 {
		goto h
	}
i:
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3 + 16
	l = f
	n = g
j:
	x = Fn11703(m, l3, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	h = l
	i = n
e:
	if l4 == 0 {
		goto b
	}
	if i != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)+80))
	A = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	o = Fn12161(m, z, l4+16, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if o == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	return
b:
	return
c:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	if C&64 == 0 {
		goto k
	}
l:
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+41)) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4 + 16
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = c
	n = 0
	goto j
g:
	if l4 == 0 {
		goto b
	}
	goto c
n:
	r = *(*int32)(unsafe.Add(a, uint32(c)+80))
	s = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	k = Fn12161(m, r, l3+16, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if k != 0 {
		goto m
	}
	f = c
	g = 0
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l5
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	c = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	if c == 0 {
		goto o
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	if e == 0 {
		goto p
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
p:
	if l3 != 0 {
		goto n
	}
	h = c
	i = 0
	goto e
o:
	if l3 == 0 {
		h = c
		i = d
		goto e
	}
	f = 0
	g = d
	goto d
a:
	return
h:
	v = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = v + 1
	goto i
k:
	D = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = D + 1
	goto l
}
func Fn1576(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, b, H, I, J, l, o, p, K, L, N, O, P, c, q, d int32
	var r, s, e, g, t, u, j, Q, v, w, R, x, S, h, n, y int32
	var z, A, i, k, B, C, T, D, U, V, W, E, F, X, Y, Z int32
	var f, aa, ab, ac, ad, ae, af, ag, ah int32
	_ = af
	G = m.G0
	b = G - 32
	m.G0 = b
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	I = Fn9560(m, H, 8719175, b+16)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == -1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = l - 16
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if O < 0 {
		goto h
	}
	c = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if q != 0 {
		goto i
	}
	d = 9355702
j:
	r = 0
	if d == r {
		goto k
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if s == 0 {
		goto l
	}
	e = d
	g = s
	t = r
m:
	u = e + 1
	if 0 <= base.I32_extend8_s(g) {
		h = u
		goto d
	}
	j = -1
	Q = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	if -65 < Q {
		i = j
		goto c
	}
	v = e + 2
	w = 224
	if g&w != w {
		h = v
		goto d
	}
	R = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	if -65 < R {
		i = j
		goto c
	}
	x = 240
	if g&x == x {
		goto n
	}
	h = e + 3
d:
	n = t + 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if y != 0 {
		e = h
		g = y
		t = n
		goto m
	}
	z = 0
	if z < n {
		goto o
	}
	A = z
p:
	i = A
c:
	k = i
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if k < B {
		goto q
	}
	V = Fn12640(m, d, B)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+28))
	F = Fn12641(m, d, E, k-E)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn12473(m, c, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = V
	Z = *(*int32)(unsafe.Add(a, uint32(c)+32))
	f = Fn12419(m, Z, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if f == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = F
	ae = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ae != 0 {
		goto s
	}
t:
	Fn1506(m, f, l1, o)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
g:
	K = *(*int32)(unsafe.Add(a, uint32(l)+16))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	Fn11869(m, 0, 9034556, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
h:
	Fn9533(m, 1, 9211118, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
i:
	d = q
	goto j
k:
	k = -1
	goto e
l:
	k = 0
	goto e
n:
	if g&248 != 240 {
		i = j
		goto c
	}
	S = int32(*(*int8)(unsafe.Add(a, uint32(e)+3)))
	if -65 < S {
		i = j
		goto c
	}
	h = e + 4
	goto d
o:
	A = n
	goto p
q:
	C = *(*int32)(unsafe.Add(a, uint32(l-12)))
	if C == 0 {
		goto f
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(C)+24)))
	if T != 2 {
		goto f
	}
	D = 1
	Fn1201(m, D, D)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
r:
	ab = *(*int32)(unsafe.Add(a, _consts[6]))
	m.T0[ab].(func(*base.Module, int32))(m, F)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn1201(m, 11, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 1
	af = Fn12442(m, c, f)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 3
	goto t
}
func Fn1636(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, n, o, p, q, c, r, s, t, u, v, h, i, w, x int32
	var y, j, e, z, A, f, g, k, B, C, D, E, F, G, l, H int32
	var I, J int32
	_ = B
	d = m.G0
	b = d + -64
	m.G0 = b
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+59)) = uint8(n)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d + -4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d + -5
	p = Fn9560(m, o, 8989365, d+-32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(c-28)))
	if r != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	h = *(*int32)(unsafe.Add(a, uint32(v)))
	i = *(*int32)(unsafe.Add(a, uint32(h-16)))
	if i == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	e = Fn13186(m, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if e == 0 {
		goto f
	}
	f = c - 40
	g = c - 16
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if k != 0 {
		goto g
	}
c:
	Fn13179(m, e, 8757817, 8737628, 1117)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn13179(m, e, 8652636, 8737628, 1118)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = f
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	l = 12
	H = *(*int32)(unsafe.Add(a, uint32(h-l)))
	*(*int32)(unsafe.Add(a, uint32(c-l))) = H
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+59)))
	*(*uint8)(unsafe.Add(a, uint32(c-24))) = uint8(I)
	Fn394(m, g, j)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	m.G0 = b - -64
	return
a:
	return
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t + 16
	Fn11869(m, 0, 8510480, d+-48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
e:
	w = *(*int32)(unsafe.Add(a, uint32(h)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	Fn11869(m, 0, 9034556, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
f:
	Fn1201(m, 11, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
g:
	B = Fn395(m, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn13187(m, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn1628(m, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto c
	goto c
}
func Fn1793(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var r, c, j, k, l, d, f, s, I, t, u, h, n, v, w, x int32
	var g, o, y, z, J, A, e, B, C, D, E, F, p, G, q, i int32
	var H, a int32
	r = Fn27963(m, l3, 8389083)
	b = m.M
	if r != 0 {
		goto b
	}
	p = l1
	G = l2
	q = l3
c:
	i = Fn27955(m, q)
	b = m.M
	if uint32(G) <= uint32(i) {
		a = -1
		goto a
	}
	if i != 0 {
		goto d
	}
e:
	H = 0
	*(*uint8)(unsafe.Add(b, uint32(p+i))) = uint8(H)
	a = H
a:
	return a
b:
	c = -1
	j = l1
	k = l2
	l = l3
	d = r
f:
	f = d - l
	if uint32(k) <= uint32(f) {
		a = c
		goto a
	}
	if f != 0 {
		goto g
	}
h:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(d)+2)))
	if s == 0 {
		a = c
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(d)+3)))
	if I != 63 {
		a = c
		goto a
	}
	t = k - f
	u = j + f
	h = 5
	n = d
i:
	v = h + d
	w = int32(*(*uint8)(unsafe.Add(b, uint32(v-1))))
	if w == 0 {
		a = c
		goto a
	}
	if w != 58 {
		goto j
	}
	g = n
	o = 0
k:
	y = int32(*(*uint8)(unsafe.Add(b, uint32(g+5))))
	if y == 0 {
		a = c
		goto a
	}
	if y != 125 {
		goto l
	}
	if s != 120 {
		a = c
		goto a
	}
	J = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	A = J & 73
	if A != 0 {
		goto m
	}
	e = o
n:
	if uint32(t) <= uint32(e) {
		a = c
		goto a
	}
	if e != 0 {
		goto o
	}
p:
	C = t - e
	D = e + u
	E = g + 6
	F = Fn27963(m, E, 8389083)
	b = m.M
	if F != 0 {
		j = D
		k = C
		l = E
		d = F
		goto f
	}
	p = D
	G = C
	q = g + 6
	goto c
g:
	base.MemoryCopy(m, j, l, f)
	goto h
j:
	x = 1
	h = h + x
	n = n + x
	goto i
l:
	z = 1
	g = g + z
	o = o + z
	goto k
m:
	e = h - 5
	goto n
o:
	if A != 0 {
		goto q
	}
	B = v
r:
	base.MemoryCopy(m, u, B, e)
	goto p
q:
	B = d + 4
	goto r
d:
	base.MemoryCopy(m, p, q, i)
	goto e
}
func Fn1905(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aZ, Q, a0, j, a1, k, c, a2, a3, l, a4, R, a5, y, z, S int32
	var T, U, n, V, o, W, X, A, a6, a7, a8, d, B, a9, C, p int32
	var ba, Y, bb, D, E, Z, aa, ab, q, ac, r, ad, bc, ae, bd, be int32
	var bf, F, bg, af, ag, ah, bh, bi, s, bj, ai, b, e, bk, t, bl int32
	var bm, aj, ak, bn, G, al, H, I, bo, am, bp, an, bq, g, ao, ap int32
	var aq, ar, as, at, br, au, av, aw, f, J, K, u, L, bs, bt, ax int32
	var bu, ay, bv, az, bw, aA, aB, aC, aD, aE, N, aF, aG, aH, v, aI int32
	var aJ, aK, bx, aL, O, aM, aN, aO, w, aP, h, aQ, x, by, aR, bz int32
	var aS, bA, bB, aT, aU, i, bC, aV, P, aW, aX, bD, bE, aY int32
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aZ != 2 {
		goto i
	}
	k = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[15]))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a2 == 8 {
		goto j
	}
	A = c
k:
	if A == 0 {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	Fn9525(m, 3, 1, a7+16, 0, k)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	return
i:
	Q = 2
	Fn9524(m, Q, Q)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	j = 0
	Fn9525(m, 1, j, j, j, j)
	a = m.M
	a1 = m.ExcPending
	if a1 == 0 {
		return
	}
a:
	return
b:
	bj = *(*int32)(unsafe.Add(a, uint32(k)))
	ai = 8
	b = *(*int32)(unsafe.Add(a, uint32(bj-ai)))
	e = *(*int32)(unsafe.Add(a, uint32(s-ai)))
	bk = m.G0
	t = bk - 1024
	m.G0 = t
	bl = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if bl != 0 {
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[16])))
	if bm != 0 {
		goto e
	}
	base.MemoryFill(m, t, int32(255), int32(1024))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < aj {
		goto m
	}
n:
	aN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 0 < aN {
		goto o
	}
	i = aN
p:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i < bC {
		goto q
	}
	aY = i
r:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aY
e:
	m.G0 = t + 1024
	return
s:
	bi = *(*int32)(unsafe.Add(a, uint32(ae)))
	s = bi
	goto b
f:
	if F == 0 {
		goto t
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)+4))
	af = 0
	ag = bg + 16
	ah = 3
u:
	Fn9525(m, ah, 2, ag, af, B)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	return
v:
	bf = *(*int32)(unsafe.Add(a, _consts[15]))
	F = bf
	goto f
w:
	ae = l0 - -64
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bd == 8 {
		goto s
	}
	Fn9525(m, 9, 2, 0, 18, ae)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	return
g:
	B = l0 - -64
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if a9 != 8 {
		F = d
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if d == 0 {
		s = C
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if p == d {
		s = C
		goto b
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ba&1 != 0 {
		goto x
	}
	ab = p
y:
	q = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ac = base.B2i32(q == d)
	if q == d {
		r = ac
		goto c
	}
	if q != 0 {
		ab = q
		goto y
	}
	r = ac
c:
	ad = r
z:
	if ad == 0 {
		goto v
	}
	bc = *(*int32)(unsafe.Add(a, uint32(B)))
	s = bc
	goto b
j:
	if c == 0 {
		goto w
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	l = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	if l == c {
		d = c
		goto g
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if a4&1 != 0 {
		goto A
	}
	U = l
B:
	n = *(*int32)(unsafe.Add(a, uint32(U)+8))
	V = base.B2i32(n == c)
	if n == c {
		o = V
		goto d
	}
	if n != 0 {
		U = n
		goto B
	}
	o = V
d:
	W = o
C:
	X = *(*int32)(unsafe.Add(a, _consts[15]))
	if W != 0 {
		d = X
		goto g
	}
	A = X
	goto k
A:
	R = *(*int32)(unsafe.Add(a, uint32(l)+272))
	if R == 0 {
		goto D
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+288))
	y = a5
	z = R - 1
E:
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	T = base.B2i32(S == c)
	if S == c {
		o = T
		goto d
	}
	if z != 0 {
		y = y + 4
		z = z - 1
		goto E
	}
	o = T
	goto d
D:
	W = 0
	goto C
l:
	Fn9525(m, 9, 1, 0, 18, k)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	return
x:
	Y = *(*int32)(unsafe.Add(a, uint32(p)+272))
	if Y == 0 {
		goto F
	}
	bb = *(*int32)(unsafe.Add(a, uint32(p)+288))
	D = bb
	E = Y - 1
G:
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	aa = base.B2i32(Z == d)
	if Z == d {
		r = aa
		goto c
	}
	if E != 0 {
		D = D + 4
		E = E - 1
		goto G
	}
	r = aa
	goto c
F:
	ad = 0
	goto z
t:
	af = 18
	ag = 0
	ah = 9
	goto u
m:
	ak = 6200
	bn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	G = bn
	al = aj
	H = 0
H:
	if 0 < G {
		goto I
	}
	aL = G
	O = al
J:
	aM = H + 1
	if aM < O {
		G = aL
		al = O
		H = aM
		goto H
	}
	goto n
I:
	I = 0
K:
	bo = *(*int32)(unsafe.Add(a, uint32(b)))
	am = 2
	bp = *(*int32)(unsafe.Add(a, uint32(bo+H<<(uint(am)%32))))
	an = bp + I
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	g = bq << (uint(am) % 32)
	ao = t + g
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ap == -1 {
		goto L
	}
	aI = ap
M:
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(aI)
	aJ = I + 1
	aK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aJ < aK {
		I = aJ
		goto K
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aL = aK
	O = bx
	goto J
L:
	aq = *(*int32)(unsafe.Add(a, uint32(g+(b+ak))))
	ar = *(*int32)(unsafe.Add(a, uint32(g+(b+2064))))
	as = *(*int32)(unsafe.Add(a, uint32(g+(b+1040))))
	at = *(*int32)(unsafe.Add(a, uint32(g+(b+16))))
	br = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[16])))
	if br == 0 {
		goto N
	}
	v = as<<8 + at<<16 + ar + aq<<24
h:
	*(*int32)(unsafe.Add(a, uint32(ao))) = v
	aI = v
	goto M
N:
	au = -1
	av = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if av <= 0 {
		v = au
		goto h
	}
	aw = 0
	f = e + ak
	J = aw
	K = au
	u = aw
	L = 1
O:
	bs = *(*int32)(unsafe.Add(a, uint32(f-3112)))
	if bs == 0 {
		goto P
	}
	N = K
	aF = u
	aG = L
Q:
	aH = J + 1
	if av != aH {
		f = f + 4
		J = aH
		K = N
		u = aF
		L = aG
		goto O
	}
	v = N
	goto h
P:
	bt = *(*int32)(unsafe.Add(a, uint32(f-5160)))
	ax = bt - as
	bu = *(*int32)(unsafe.Add(a, uint32(f-6184)))
	ay = bu - at
	bv = *(*int32)(unsafe.Add(a, uint32(f-4136)))
	az = bv - ar
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	aA = bw - aq
	aB = ax*ax + ay*ay + az*az + aA*aA
	aC = L | base.B2i32(aB < u)
	if aC != 0 {
		goto R
	}
	aD = u
S:
	if aC != 0 {
		goto T
	}
	aE = K
U:
	N = aE
	aF = aD
	aG = 0
	goto Q
R:
	aD = aB
	goto S
T:
	aE = J
	goto U
o:
	aO = 0
	w = aO
	aP = aO
V:
	h = b + w
	aQ = 16
	x = e + w
	by = *(*int32)(unsafe.Add(a, uint32(x+aQ)))
	*(*int32)(unsafe.Add(a, uint32(h+aQ))) = by
	aR = 2064
	bz = *(*int32)(unsafe.Add(a, uint32(x+aR)))
	*(*int32)(unsafe.Add(a, uint32(h+aR))) = bz
	aS = 1040
	bA = *(*int32)(unsafe.Add(a, uint32(x+aS)))
	*(*int32)(unsafe.Add(a, uint32(h+aS))) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(h+3088))) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17]))) = bB
	aT = aP + 1
	aU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aT < aU {
		w = w + 4
		aP = aT
		goto V
	}
	i = aU
	goto p
q:
	aV = i
	P = i<<2 + b + 3088
W:
	aW = 1
	*(*int32)(unsafe.Add(a, uint32(P))) = aW
	aX = aV + aW
	bD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aX < bD {
		aV = aX
		P = P + 4
		goto W
	}
	bE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aY = bE
	goto r
}
func Fn2130(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, an, s, t, ao, u, ap, aq, ar, as, at, au, T, av, aw, ax int32
	var ay, az, c, aA, aB, U, aC, v, V, aD, aE, aF, aG, D, E, F int32
	var G, H, W, aH, j, X, d, f, w, x, k, aI, aJ, aK, Y, aL int32
	var Z, aM, aa, aN, ab, I, g, l, y, ac, J, n, ad, K, z, L int32
	var N, O, P, ae, aO, o, af, e, h, A, B, p, aP, aQ, aR, ag int32
	var aS, ah, aT, ai, aU, aj, Q, i, q, C, ak, R, r, al, S, am int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18])))
	if b == 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+4))
	s = base.I32_rem_s(l1, an)
	t = 0
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = base.I32_rem_s(l2, ao)
	ap = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	if u < ap {
		c = t
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	if aq < u {
		c = t
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	if s < ar {
		c = t
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	if as < s {
		c = t
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if at != 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+u<<2)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay+s))))
	c = az
a:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	if aA == c {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[16])))
	if aC != 0 {
		goto k
	}
	if U != 0 {
		goto l
	}
	z = b + c<<2
	L = *(*int32)(unsafe.Add(a, uint32(z+16)))
	N = *(*int32)(unsafe.Add(a, uint32(z+1040)))
	O = *(*int32)(unsafe.Add(a, uint32(z+2064)))
	P = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[17])))
	ae = 0
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[16])))
	if aO == ae {
		goto m
	}
	S = N<<8 + L<<16 + O + P<<24
d:
	am = S
n:
	return am
h:
	return -1
i:
	au = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	T = 2
	av = *(*int32)(unsafe.Add(a, uint32(au+u<<(uint(T)%32))))
	aw = *(*int32)(unsafe.Add(a, uint32(av+s<<(uint(T)%32))))
	c = aw
	goto a
j:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[23])))
	return aB
k:
	if U != 0 {
		am = c
		goto n
	}
	v = b + c<<2
	V = 16
	aD = *(*int32)(unsafe.Add(a, uint32(v+V)))
	aE = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[17])))
	aF = *(*int32)(unsafe.Add(a, uint32(v+1040)))
	aG = *(*int32)(unsafe.Add(a, uint32(v+2064)))
	return aD<<(uint(V)%32) + aE<<24 + aF<<8 + aG
l:
	D = 255
	E = int32(uint32(c)>>16) & D
	F = int32(uint32(c)>>8) & D
	G = c & D
	H = int32(uint32(c)>>24) & 127
	W = 0
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[16])))
	if aH == W {
		goto o
	}
	K = F<<8 + E<<16 + G + H<<24
e:
	return K
o:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 < j {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j + 1
	J = j
r:
	n = l0 + J<<2
	*(*int32)(unsafe.Add(a, uint32(n+1040))) = F
	*(*int32)(unsafe.Add(a, uint32(n+16))) = E
	*(*int32)(unsafe.Add(a, uint32(n+2064))) = G
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[17]))) = H
	*(*int32)(unsafe.Add(a, uint32(n+3088))) = 0
	K = J
	goto e
f:
	K = ad
	goto e
p:
	X = -1
	d = l0 + 6200
	f = W
	w = X
	x = X
	k = 260100
s:
	aI = *(*int32)(unsafe.Add(a, uint32(d-3112)))
	if aI != 0 {
		goto t
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[23])))
	if f == aJ {
		g = w
		l = x
		y = k
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d-5160)))
	Y = aK - F
	aL = *(*int32)(unsafe.Add(a, uint32(d-6184)))
	Z = aL - E
	aM = *(*int32)(unsafe.Add(a, uint32(d-4136)))
	aa = aM - G
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = aN - H
	I = Y*Y + Z*Z + aa*aa + ab*ab
	if k <= I {
		g = w
		l = x
		y = k
		goto b
	}
	if I != 0 {
		g = w
		l = f
		y = I
		goto b
	}
	ad = f
	goto f
u:
	if g != -1 {
		J = g
		goto r
	}
	if j == 256 {
		ad = l
		goto f
	}
	goto q
b:
	ac = f + 1
	if j != ac {
		d = d + 4
		f = ac
		w = g
		x = l
		k = y
		goto s
	}
	goto u
t:
	g = f
	l = x
	y = k
	goto b
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 < o {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o + 1
	R = o
x:
	r = l0 + R<<2
	*(*int32)(unsafe.Add(a, uint32(r+1040))) = N
	*(*int32)(unsafe.Add(a, uint32(r+16))) = L
	*(*int32)(unsafe.Add(a, uint32(r+2064))) = O
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(r+3088))) = 0
	S = R
	goto d
g:
	S = al
	goto d
v:
	af = -1
	e = l0 + 6200
	h = ae
	A = af
	B = af
	p = 260100
y:
	aP = *(*int32)(unsafe.Add(a, uint32(e-3112)))
	if aP != 0 {
		goto z
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[23])))
	if h == aQ {
		i = A
		q = B
		C = p
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e-5160)))
	ag = aR - N
	aS = *(*int32)(unsafe.Add(a, uint32(e-6184)))
	ah = aS - L
	aT = *(*int32)(unsafe.Add(a, uint32(e-4136)))
	ai = aT - O
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	aj = aU - P
	Q = ag*ag + ah*ah + ai*ai + aj*aj
	if p <= Q {
		i = A
		q = B
		C = p
		goto c
	}
	if Q != 0 {
		i = A
		q = h
		C = Q
		goto c
	}
	al = h
	goto g
A:
	if i != -1 {
		R = i
		goto x
	}
	if o == 256 {
		al = q
		goto g
	}
	goto w
c:
	ak = h + 1
	if o != ak {
		e = e + 4
		h = ak
		A = i
		B = q
		p = C
		goto y
	}
	goto A
z:
	i = h
	q = B
	C = p
	goto c
}
func Fn2276(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, d, i, o, p, q, e, j, k, h, l, f, b, c, n int32
	var r, s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	g = l1 + 104
	d = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	i = g + d
	o = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	q = o | int32(base.Ui32(int32(128))>>(uint(p&7)%32))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(q)
	e = l1 - -64
	j = d + 1
	if 32 <= d {
		goto c
	}
	if d == 31 {
		goto a
	}
	h = j
d:
	l = 32 - h
	if l == 0 {
		goto a
	}
	base.MemoryFill(m, h+g, int32(0), l)
a:
	r = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+160)) = r
	s = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+152)) = s
	t = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+144)) = t
	u = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l1)+136)) = u
	Fn2275(m, l1)
	a = m.M
	f = 0
e:
	b = l0 + f
	c = l1 + f
	v = int64(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(v)
	w = int64(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(w)
	x = *(*int64)(unsafe.Add(a, uint32(c)))
	y = int64(uint64(x) >> 40)
	*(*uint8)(unsafe.Add(a, uint32(b+2))) = uint8(y)
	z = int64(*(*uint32)(unsafe.Add(a, uint32(c)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(z)
	A = *(*int64)(unsafe.Add(a, uint32(c)))
	B = int64(uint64(A) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(b+4))) = uint8(B)
	C = *(*int64)(unsafe.Add(a, uint32(c)))
	D = int64(uint64(C) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b+5))) = uint8(D)
	E = *(*int64)(unsafe.Add(a, uint32(c)))
	F = int64(uint64(E) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b+6))) = uint8(F)
	G = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*uint8)(unsafe.Add(a, uint32(b+7))) = uint8(G)
	n = f + 8
	if n != 64 {
		f = n
		goto e
	}
	base.MemoryFill(m, l1, int32(0), int32(168))
	return
c:
	if 62 < uint32(d) {
		goto b
	}
	k = d ^ 63
	if k == 0 {
		goto b
	}
	base.MemoryFill(m, j+g, int32(0), k)
b:
	Fn2275(m, l1)
	a = m.M
	h = 0
	goto d
}
func Fn2487(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, k, b, l, n, o, p, g, q, r, s, e, f, t, h, u int32
	var i, v, w, x, d, y, z, A, B, C, D, E, F, j, G, H int32
	var I, J int32
	c = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn2371(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 40
	if o == 8 {
		goto c
	}
	g = 0
d:
	q = Fn9561(m, n, g, 8556645, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	f = e - 32
	Fn2371(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = e - 24
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if u == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+44))
	x = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d = e - 28
	Fn2363(m, b+32, b+36, w, x, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, _consts[26])) = z
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < A {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	D = *(*int32)(unsafe.Add(a, uint32(b)+32))
	E = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn24948(m, C, 0, D, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if j != 0 {
		goto g
	}
h:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, _consts[26])) = H
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < I {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 48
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
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
f:
	Fn2379(m, f, 9172954)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	Fn9438(m, j)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto h
i:
	Fn2379(m, f, 8781762)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2694(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, n, o, p, d, q, r, s, t, u, v, w, e, x int32
	var b, f, g, y, z, A, B, C, D, E, h, F, c, i int32
	switch l0 - 4 {
	case 0:
		goto f
	default:
	case 4:
		goto g
	case 12:
		goto h
	case 28:
		goto i
	case 44:
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	return 0
j:
	g = 0
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if y <= g {
		goto k
	}
	c = g
l:
	if c != 0 {
		goto m
	}
	i = 0
n:
	return i
g:
	d = 0
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q <= d {
		goto o
	}
	b = d
p:
	if b != 0 {
		goto q
	}
	f = 0
r:
	return f
i:
	o = Fn25462(m, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return o
f:
	l = Fn25623(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return l
h:
	j = Fn25622(m, l1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return j
	}
a:
	return 0
o:
	r = *(*int32)(unsafe.Add(a, _consts[27]))
	if r == 2 {
		goto b
	}
	s = Fn26496(m, 25705756)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	Fn25460(m, 8967906, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, _consts[28])) = v
	Fn26497(m, 25705756)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	x = *(*int32)(unsafe.Add(a, _consts[29]))
	b = x
	goto p
b:
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	if e <= 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	goto c
q:
	f = b + 16
	goto r
k:
	z = *(*int32)(unsafe.Add(a, _consts[30]))
	if z == 2 {
		goto d
	}
	A = Fn26496(m, 25705764)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto d
	}
	Fn25460(m, 8771407, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, _consts[31])) = D
	Fn26497(m, 25705764)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	F = *(*int32)(unsafe.Add(a, _consts[32]))
	c = F
	goto l
d:
	h = *(*int32)(unsafe.Add(a, _consts[31]))
	if h <= 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	goto e
m:
	i = c + 4
	goto n
}
func Fn2867(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, D, c, E, j, k, F, e, l, G, n, H, I, J, h, K int32
	var L, o, N, O, p, q, r, s, t, u, v, P, Q, R, S, T int32
	var b, w, x, U, y, V, W, X, f, z, A, B, d, C, i, Y int32
	g = 0
	D = m.G0
	c = D - 16
	m.G0 = c
	Fn2371(m, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 10
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(j-3) <= 4294967293 {
		goto h
	}
	e = l0 + 48
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if l != 6 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = J
f:
	if j == 1 {
		goto c
	}
	h = l0 - -64
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if K == 4 {
		goto j
	}
	o = 2
	N = Fn9548(m, h, c+8, o)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto c
	}
	p = h
	q = o
	r = 0
k:
	s = 9
	t = r
	u = p
	v = q
l:
	Fn9525(m, s, v, 0, t, u)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	return
a:
	return
c:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	S = Fn2850(m, c+12, Q, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == -1 {
		goto m
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = int32(*(*int8)(unsafe.Add(a, uint32(c)+8)))
	x = -1
	if 34 < uint32((w-2)&255) {
		d = x
		goto b
	}
	if uint32(b) <= 55295 {
		goto n
	}
	if uint32(b) <= 65535 {
		goto o
	}
	if 1114111 < uint32(b) {
		f = 4756
		goto e
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[33]))))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&126+W<<1)+uint32(_consts[34]))))
	f = b&31 + X<<2
e:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(f<<1)+uint32(_consts[34]))))
	if 703 < uint32(z) {
		goto g
	}
	A = int32(uint32(z) >> 6)
	if A == 0 {
		goto g
	}
	d = A - 1
b:
	C = base.I32_extend8_s(d)
	if w <= C {
		goto p
	}
	i = C
q:
	if i < 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	goto d
h:
	k = 1
	Fn9524(m, k, 2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	s = k
	t = 0
	u = g
	v = g
	goto l
i:
	if l == 4 {
		goto s
	}
	n = 1
	H = Fn9555(m, e, c+4, c, n)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto f
	}
	p = e
	q = n
	r = 28
	goto k
s:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	goto f
j:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto d
g:
	if uint32(b-97) <= 25 {
		d = b - 87
		goto b
	}
	if uint32(b-65) <= 25 {
		d = b - 55
		goto b
	}
	if uint32(b-65345) <= 25 {
		d = b - 55
		goto b
	}
	if 26 <= uint32(b-65313) {
		goto t
	}
	B = b - 23
u:
	d = B
	goto b
n:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[34]))))
	f = b&31 + U<<2
	goto e
o:
	if uint32(b) < 56320 {
		goto v
	}
	y = 0
w:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454+y)+uint32(_consts[34]))))
	f = b&31 + V<<2
	goto e
v:
	y = 640
	goto w
t:
	B = -1
	goto u
p:
	i = x
	goto q
r:
	*(*int32)(unsafe.Add(a, _consts[26])) = 1
	Fn2372(m, 0, 8476167)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
}
func Fn2922(m *base.Module, l0 int32) int32 {
	e := m.M
	var f, a, k, l, g, b, n, o, h, c, p, q, i, d, r, s int32
	var j int32
	f = *(*int32)(unsafe.Add(e, uint32(l0)))
	a = int32(*(*uint8)(unsafe.Add(e, uint32(f-1))))
	k = a - 48
	if uint32(k&255) <= 9 {
		g = k
	} else {
		if uint32((a-65)&255) <= 5 {
			g = a - 55
		} else {
			if 6 <= uint32((a-97)&255) {
				l = -1
			} else {
				l = a - 87
			}
			g = l
		}
	}
	b = int32(*(*uint8)(unsafe.Add(e, uint32(f-2))))
	n = b - 48
	if uint32(n&255) < 10 {
		h = n
	} else {
		if 6 <= uint32((b-65)&255) {
			if 6 <= uint32((b-97)&255) {
				o = -1
			} else {
				o = b - 87
			}
			h = o
		} else {
			h = b - 55
		}
	}
	c = int32(*(*uint8)(unsafe.Add(e, uint32(f-3))))
	p = c - 48
	if uint32(p&255) < 10 {
		i = p
	} else {
		if 6 <= uint32((c-65)&255) {
			if 6 <= uint32((c-97)&255) {
				q = -1
			} else {
				q = c - 87
			}
			i = q
		} else {
			i = c - 55
		}
	}
	d = int32(*(*uint8)(unsafe.Add(e, uint32(f-4))))
	r = d - 48
	if uint32(r&255) < 10 {
		j = r
	} else {
		if 6 <= uint32((d-65)&255) {
			if 6 <= uint32((d-97)&255) {
				s = -1
			} else {
				s = d - 87
			}
			j = s
		} else {
			j = d - 55
		}
	}
	return j<<12 | (i<<8 | (h<<4 | g))
}
func Fn2923(m *base.Module, l0 int32) int32 {
	e := m.M
	var t, f, a, k, l, g, b, n, o, h, c, p, q, i, d, r int32
	var s, j int32
	t = *(*int32)(unsafe.Add(e, uint32(l0)))
	f = t - 7
	a = int32(*(*uint8)(unsafe.Add(e, uint32(f))))
	k = a - 48
	if uint32(k&255) <= 9 {
		g = k
	} else {
		if uint32((a-65)&255) <= 5 {
			g = a - 55
		} else {
			if 6 <= uint32((a-97)&255) {
				l = -1
			} else {
				l = a - 87
			}
			g = l
		}
	}
	b = int32(*(*uint8)(unsafe.Add(e, uint32(f-1))))
	n = b - 48
	if uint32(n&255) < 10 {
		h = n
	} else {
		if 6 <= uint32((b-65)&255) {
			if 6 <= uint32((b-97)&255) {
				o = -1
			} else {
				o = b - 87
			}
			h = o
		} else {
			h = b - 55
		}
	}
	c = int32(*(*uint8)(unsafe.Add(e, uint32(f-2))))
	p = c - 48
	if uint32(p&255) < 10 {
		i = p
	} else {
		if 6 <= uint32((c-65)&255) {
			if 6 <= uint32((c-97)&255) {
				q = -1
			} else {
				q = c - 87
			}
			i = q
		} else {
			i = c - 55
		}
	}
	d = int32(*(*uint8)(unsafe.Add(e, uint32(f-3))))
	r = d - 48
	if uint32(r&255) < 10 {
		j = r
	} else {
		if 6 <= uint32((d-65)&255) {
			if 6 <= uint32((d-97)&255) {
				s = -1
			} else {
				s = d - 87
			}
			j = s
		} else {
			j = d - 55
		}
	}
	return j<<12 | (i<<8 | (h<<4 | g))
}
func Fn2958(m *base.Module, l0 int64, l1 int32, l2 int32) int32 {
	a := m.M
	var c, l, d, n, o, b, D, E, p, F, q, G, h, r, e, H int32
	var I, s, t, u int32
	var i, J, v, j, w, x, y, f, z, A, B, g, k, C, K, L int64
	if l0 != 0 {
		c = base.I32_wrap_i64(int64(uint64(l0) >> 63))
		l = c
		i = l0
		for {
			d = l + 1
			J = base.I64_div_s(i, int64(10))
			if 19 <= uint64(i+9) {
				l = d
				i = J
				continue
			}
			break
			break
		}
		v = l0 >> 63
		j = l0 ^ v - v
		if uint32(l2) < uint32(d) {
			if l2 != d {
				w = j
				n = l2
				for {
					x = base.I64_div_u_s(w, int64(10))
					o = n + 1
					if d != o {
						w = x
						n = o
						continue
					}
					break
					break
				}
				y = x
			} else {
				y = j
			}
			b = l2
			f = y
		} else {
			b = d
			f = j
		}
		if l0 < 0 {
			D = 45
			*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(D)
		} else {
		}
		E = 0
		*(*uint8)(unsafe.Add(a, uint32(l1+b))) = uint8(E)
		if b == c {
			u = c
		} else {
			p = 1
			if (b-c)&p != 0 {
				q = b - 1
				z = 10
				A = base.I64_div_u_s(f, z)
				G = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(f-A*z))+uint32(_consts[35]))))
				*(*uint8)(unsafe.Add(a, uint32(l1+q))) = uint8(G)
				h = q
				B = A
			} else {
				h = b
				B = f
			}
			if b != c+p {
				g = B
				r = c - h
				e = l1 + h - 2
				for {
					k = 10
					C = base.I64_div_u_s(g, k)
					K = base.I64_rem_u_s(C, k)
					H = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(K))+uint32(_consts[35]))))
					*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(H)
					I = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(g-C*k))+uint32(_consts[35]))))
					*(*uint8)(unsafe.Add(a, uint32(e+1))) = uint8(I)
					s = 2
					L = base.I64_div_u_s(g, int64(100))
					t = r + s
					if t != 0 {
						g = L
						r = t
						e = e - s
						continue
					}
					break
					break
				}
			} else {
			}
			u = b
		}
		return u
	}
	if l2 == 0 {
		return 0
	}
	F = 48
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(F)
	return 1
}
func Fn3105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var ab, h, B, f, d, r, C, D, l, E, s, F, G, i, H, n int32
	var I, J, K, L, t, u, v, a, k, ac, ad, N, O, g, e, w int32
	var P, Q, o, R, x, S, T, j, U, p, V, W, X, Y, y, z int32
	var A, c, ae, Z, aa, q int32
	ab = m.G0
	h = ab - 16
	m.G0 = h
	*(*int32)(unsafe.Add(b, uint32(h)+8)) = l2
	B = h + 8
	f = *(*int32)(unsafe.Add(b, uint32(B)))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if uint32(d) <= 223 {
		goto k
	}
	if uint32(d) <= 239 {
		goto l
	}
	i = 2097151
	if 244 < uint32(d) {
		a = i
		goto a
	}
	H = f + 3
	if uint32(l3) <= uint32(H) {
		a = i
		goto a
	}
	n = int32(*(*int8)(unsafe.Add(b, uint32(f)+1)))
	switch d - 240 {
	case 0:
		goto m
	default:
	case 4:
		goto n
	}
	if -65 < n {
		a = i
		goto a
	}
f:
	I = int32(*(*int8)(unsafe.Add(b, uint32(f)+2)))
	if -65 < I {
		a = i
		goto a
	}
	J = int32(*(*int8)(unsafe.Add(b, uint32(H))))
	if -65 < J {
		a = i
		goto a
	}
	K = 6
	L = 63
	t = J
	u = 4
	v = (d<<(uint(K)%32)&448|n&L)<<12 | I&L<<(uint(K)%32)
g:
	*(*int32)(unsafe.Add(b, uint32(B))) = u + f
	a = v | t&63
a:
	if a == 2097151 {
		goto c
	}
	if uint32(a) <= 12271 {
		goto o
	}
	if uint32(a) < 12289 {
		goto d
	}
	if uint32(a) <= 64975 {
		goto p
	}
	if uint32(a) < 65008 {
		goto d
	}
	if uint32(a) < 65534 {
		goto c
	}
	if uint32(a-65536) < 1048576 {
		goto c
	}
d:
	if uint32(a-8255) < 2 {
		goto c
	}
	if 1 < uint32(a-8204) {
		goto q
	}
c:
	k = Fn3083(m, l0, l1, l2, l3)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto r
	}
	if k == 0 {
		goto s
	}
	if uint32(l3) <= uint32(k) {
		goto h
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if ad != 40 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 2
	q = k + 1
e:
	m.G0 = h + 16
	return q
q:
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = l2
	N = int32(*(*int8)(unsafe.Add(b, uint32(l2))))
	if 0 <= N {
		goto t
	}
	O = h + 12
	g = *(*int32)(unsafe.Add(b, uint32(O)))
	e = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if uint32(e) <= 223 {
		goto u
	}
	if uint32(e) <= 239 {
		goto v
	}
	j = 2097151
	if 244 < uint32(e) {
		c = j
		goto b
	}
	U = g + 3
	if uint32(l3) <= uint32(U) {
		c = j
		goto b
	}
	p = int32(*(*int8)(unsafe.Add(b, uint32(g)+1)))
	switch e - 240 {
	case 0:
		goto w
	default:
	case 4:
		goto x
	}
	if -65 < p {
		c = j
		goto b
	}
i:
	V = int32(*(*int8)(unsafe.Add(b, uint32(g)+2)))
	if -65 < V {
		c = j
		goto b
	}
	W = int32(*(*int8)(unsafe.Add(b, uint32(U))))
	if -65 < W {
		c = j
		goto b
	}
	X = 6
	Y = 63
	y = W
	z = 4
	A = (e<<(uint(X)%32)&448|p&Y)<<12 | V&Y<<(uint(X)%32)
j:
	*(*int32)(unsafe.Add(b, uint32(O))) = z + g
	c = A | y&63
b:
	ae = *(*int32)(unsafe.Add(b, uint32(h)+12))
	Z = c
	aa = ae
y:
	*(*int32)(unsafe.Add(b, uint32(l1)+12)) = Z
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 12
	q = aa
	goto e
k:
	r = 2097151
	if uint32(d) < 194 {
		a = r
		goto a
	}
	C = f + 1
	if uint32(l3) <= uint32(C) {
		a = r
		goto a
	}
	D = int32(*(*int8)(unsafe.Add(b, uint32(C))))
	if -65 < D {
		a = r
		goto a
	}
	t = D
	u = 2
	v = d << 6 & 1984
	goto g
l:
	l = 2097151
	E = f + 2
	if uint32(l3) <= uint32(E) {
		a = l
		goto a
	}
	s = int32(*(*int8)(unsafe.Add(b, uint32(f)+1)))
	if d == 224 {
		goto z
	}
	if -65 < s {
		a = l
		goto a
	}
A:
	F = int32(*(*int8)(unsafe.Add(b, uint32(E))))
	if -65 < F {
		a = l
		goto a
	}
	G = 6
	t = F
	u = 3
	v = (d<<(uint(G)%32)&960 | s&63) << (uint(G) % 32)
	goto g
z:
	if 224 <= uint32((s - -64)&255) {
		goto A
	}
	a = l
	goto a
n:
	if n <= -113 {
		goto f
	}
	a = i
	goto a
m:
	if 208 <= uint32((n - -64)&255) {
		goto f
	}
	a = i
	goto a
o:
	if uint32(a) <= 8191 {
		goto B
	}
	if uint32(a) < 8304 {
		goto d
	}
	if 4294964624 <= uint32(a-11264) {
		goto d
	}
	goto c
B:
	if 894 < uint32(a) {
		goto c
	}
	if 645 <= uint32(a-248) {
		goto d
	}
	goto c
p:
	if 4294960896 <= uint32(a-63744) {
		goto d
	}
	goto c
r:
	return 0
s:
	q = 0
	goto e
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 1
	q = k
	goto e
t:
	Z = N
	aa = l2 + 1
	goto y
u:
	w = 2097151
	if uint32(e) < 194 {
		c = w
		goto b
	}
	P = g + 1
	if uint32(l3) <= uint32(P) {
		c = w
		goto b
	}
	Q = int32(*(*int8)(unsafe.Add(b, uint32(P))))
	if -65 < Q {
		c = w
		goto b
	}
	y = Q
	z = 2
	A = e << 6 & 1984
	goto j
v:
	o = 2097151
	R = g + 2
	if uint32(l3) <= uint32(R) {
		c = o
		goto b
	}
	x = int32(*(*int8)(unsafe.Add(b, uint32(g)+1)))
	if e == 224 {
		goto C
	}
	if -65 < x {
		c = o
		goto b
	}
D:
	S = int32(*(*int8)(unsafe.Add(b, uint32(R))))
	if -65 < S {
		c = o
		goto b
	}
	T = 6
	y = S
	z = 3
	A = (e<<(uint(T)%32)&960 | x&63) << (uint(T) % 32)
	goto j
C:
	if 224 <= uint32((x - -64)&255) {
		goto D
	}
	c = o
	goto b
x:
	if p <= -113 {
		goto i
	}
	c = j
	goto b
w:
	if 208 <= uint32((p - -64)&255) {
		goto i
	}
	c = j
	goto b
}
func Fn3275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var a, k, l, d, e, f, g, h, n, o, p, q, r, i, j, s int32
	var t, c int32
	a = l3
	if uint32(a) <= 127 {
		goto c
	}
	d = 255
	if 194727 < uint32(a) {
		c = d
		goto a
	}
	if uint32(a) <= 65517 {
		goto d
	}
	if uint32(a) < 131210 {
		c = d
		goto a
	}
	if uint32(a) < 172369 {
		goto e
	}
	if uint32(a) < 194708 {
		c = d
		goto a
	}
	if a == 194727 {
		c = d
		goto a
	}
	e = 25249536
	f = -389416
b:
	g = int32(*(*uint16)(unsafe.Add(b, uint32(f+(e+a<<1)))))
	if g == 65535 {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	if uint32(l2) < uint32(h+2) {
		c = 254
		goto a
	}
	n = 1
	*(*int32)(unsafe.Add(b, uint32(l1))) = h + n
	o = 65535
	p = 157
	q = base.I32_div_u_s(g&o, p)
	r = q - 127
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(r)
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = i + n
	j = g - q*p
	if uint32(j&o) <= 62 {
		goto f
	}
	t = j + 98
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(t)
g:
	c = 2
a:
	return base.I32_extend8_s(c)
c:
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	l = 1
	*(*int32)(unsafe.Add(b, uint32(l1))) = k + l
	*(*uint8)(unsafe.Add(b, uint32(k))) = uint8(a)
	return l
d:
	if uint32(a-167) < 939 {
		goto h
	}
	if uint32(a) < 8211 {
		c = d
		goto a
	}
	if uint32(a) < 40882 {
		goto i
	}
	if uint32(a) <= 64011 {
		c = d
		goto a
	}
	e = 25164192
	f = -128024
	goto b
h:
	e = 25096960
	f = -334
	goto b
i:
	e = 25098848
	f = -16422
	goto b
e:
	e = 25167216
	f = -262420
	goto b
f:
	s = j | 64
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(s)
	goto g
}
func Fn3656(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, z, A, B, b, h, C, D, n, E, o, p, F, q, f, G int32
	var r, H, I, J, K, d, s, L, c, i, t, N, u, O, P, g int32
	var j, Q, R, S, k, v, e, T, w, U, l, x, V int32
	y = m.G0
	m.G0 = y - 32
	z = m.G0
	if z < 0 {
		goto g
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if A == 10 {
		goto h
	}
	b = l0
i:
	h = m.G0
	C = *(*int32)(unsafe.Add(a, _consts[36]))
	if uint32(h) <= uint32(C) {
		goto j
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch n - 6 {
	case 0:
		l = 1
		goto a
	case 1, 2:
		goto k
	default:
	}
c:
	m.G0 = h
	x = 0
l:
	V = m.G0
	m.G0 = V + 32
	return x
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = B + 8
	goto i
j:
	Fn10088(m)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		goto c
	}
d:
	return 0
a:
	m.G0 = h
	x = l
	goto l
k:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if E != 0 {
		goto m
	}
	q = n
n:
	f = 0
	switch q&255 - 7 {
	case 0:
		goto o
	case 1:
		goto p
	default:
		e = f
	}
b:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if T == 0 {
		l = e
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	U = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = U & -33
	l = e
	goto a
m:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if p&32 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = p | 32
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	q = F
	goto n
e:
	if d == 0 {
		e = f
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if s == 0 {
		e = f
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c = L
	i = f
	t = s
q:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if N&4 != 0 {
		goto r
	}
	u = c + 24
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if O != 12 {
		g = c
		j = u
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	g = P
	j = u
f:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if Q != 0 {
		goto s
	}
	k = i
t:
	v = t - 1
	if v != 0 {
		c = j
		i = k
		t = v
		goto q
	}
	e = k
	goto b
p:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	H = *(*int32)(unsafe.Add(a, uint32(r)+20))
	I = *(*int32)(unsafe.Add(a, uint32(H)+56))
	J = m.T0[I].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	d = J
	goto e
o:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	d = G
	goto e
r:
	g = c
	j = c + 16
	goto f
s:
	R = Fn3656(m, g)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto d
	}
	k = R + i
	goto t
}
func Fn3692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, v, a, w, r, x, f, d, g, h, s, i, y, z, j, k int32
	var l, n, t, o, A, B, p, q, u, C, e int32
	c = 0
	v = m.G0
	a = v - 272
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+264)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+268)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+260)) = l2
	if l1 == c {
		e = c
		goto a
	}
b:
	w = *(*int32)(unsafe.Add(b, uint32(l3)+32))
	r = m.T0[w].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, a+268, a+264, a, 64, a+260)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	if r != 0 {
		goto d
	}
e:
	C = *(*int32)(unsafe.Add(b, uint32(a)+264))
	if C != 0 {
		goto b
	}
	e = c
a:
	m.G0 = a + 272
	return e
c:
	return 0
d:
	f = 0
f:
	d = *(*int32)(unsafe.Add(b, uint32(a+f<<2)))
	g = 9684
	h = 10009
g:
	s = int32(uint32(g+h) >> 1)
	i = s & 2147483646
	y = *(*int32)(unsafe.Add(b, uint32(s<<2|4)+uint32(_consts[37])))
	if uint32(y) < uint32(d) {
		goto h
	}
	z = *(*int32)(unsafe.Add(b, uint32(i<<2)+uint32(_consts[37])))
	if uint32(z) <= uint32(d) {
		goto i
	}
	j = g
	k = i - 2
j:
	if j <= k {
		g = j
		h = k
		goto g
	}
	l = 10010
	n = 10945
k:
	t = int32(uint32(l+n) >> 1)
	o = t & 2147483646
	A = *(*int32)(unsafe.Add(b, uint32(t<<2|4)+uint32(_consts[37])))
	if uint32(A) < uint32(d) {
		goto l
	}
	B = *(*int32)(unsafe.Add(b, uint32(o<<2)+uint32(_consts[37])))
	if uint32(B) <= uint32(d) {
		goto m
	}
	p = l
	q = o - 2
n:
	if p <= q {
		l = p
		n = q
		goto k
	}
	e = c
	goto a
h:
	j = i + 2
	k = h
	goto j
i:
	e = 1
	goto a
m:
	u = f + 1
	if u != r {
		f = u
		goto f
	}
	goto e
l:
	p = o + 2
	q = n
	goto n
}
func Fn3753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.M
	var j, s, k, l, e, g, n, o, t, a, u, p, q, v, w, b int32
	var c, f, h, r, i int32
	j = *(*int32)(unsafe.Add(d, uint32(l0)))
	s = *(*int32)(unsafe.Add(d, uint32(l1)))
	k = j + s
	if s == 0 {
		goto c
	}
	if l3 == 0 {
		goto c
	}
	l = l2
	e = j
e:
	g = e + 1
	n = int32(*(*uint8)(unsafe.Add(d, uint32(e))))
	o = base.I32_extend8_s(n)
	if 0 <= o {
		c = g
		f = n
		goto b
	}
	t = 255
	if base.B2i32(uint32((o+95)&t) < 9)|base.B2i32(uint32((o+80)&t) < 72) == 0 {
		b = g
		goto a
	}
	if uint32(k) <= uint32(g) {
		b = g
		goto a
	}
	a = e + 2
	u = int32(*(*uint8)(unsafe.Add(d, uint32(e)+1)))
	if 93 < uint32((u+95)&255) {
		b = a
		goto a
	}
	p = u + n*192
	switch p - 31076 {
	case 0:
		c = a
		f = 12539
		goto b
	default:
	case 6:
		goto f
	}
	q = p - 24768
	if uint32(q-6497) < 10 {
		b = a
		goto a
	}
	v = p - 24832
	if v == 6499 {
		b = a
		goto a
	}
	if uint32(q-7321) < 38 {
		b = a
		goto a
	}
	if uint32(q-7675) < 10 {
		b = a
		goto a
	}
	w = int32(*(*uint16)(unsafe.Add(d, uint32(v<<1)+uint32(_consts[38]))))
	if w != 0 {
		c = a
		f = w
		goto b
	}
	b = a
a:
	c = b
	f = -1
b:
	*(*int32)(unsafe.Add(d, uint32(l))) = f
	h = l + 4
	if uint32(k) <= uint32(c) {
		r = h
		i = c
		goto d
	}
	if uint32(h) < uint32(l2+l3<<2) {
		l = h
		e = c
		goto e
	}
	r = h
	i = c
d:
	*(*int32)(unsafe.Add(d, uint32(l0))) = i
	*(*int32)(unsafe.Add(d, uint32(l1))) = k - i
	return (r - l2) >> 2
c:
	r = l2
	i = j
	goto d
f:
	c = a
	f = 8213
	goto b
}
func Fn3928(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, z, A, d, B, e, f, C, D, g, E, h, i, F, G, j int32
	var H, k, l, I, J, n, K, o, p, L, N, q, O, r, s, P int32
	var Q, t, R, u, v, S, T, w, U, V, x, W, y, X, Y, b int32
	c = int32(uint32(l0) >> 28)
	if c != 0 {
		goto c
	}
d:
	e = int32(uint32(l0)>>24) & 15
	f = e | c
	if f != 0 {
		goto e
	}
f:
	h = int32(uint32(l0)>>20) & 15
	i = h | f
	if i != 0 {
		goto g
	}
h:
	k = int32(uint32(l0)>>16) & 15
	l = k | i
	if l != 0 {
		goto i
	}
j:
	o = int32(uint32(l0)>>12) & 15
	p = o | l
	if p != 0 {
		goto k
	}
l:
	r = int32(uint32(l0)>>8) & 15
	s = r | p
	if s != 0 {
		goto m
	}
n:
	u = int32(uint32(l0)>>4) & 15
	v = u | s
	if v != 0 {
		goto o
	}
p:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = l0 & 15
	if x|v != 0 {
		goto q
	}
	y = 48
r:
	X = m.T0[V].(func(*base.Module, int32, int32) int32)(m, y, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	b = X
b:
	return b
c:
	z = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = m.T0[A].(func(*base.Module, int32, int32) int32)(m, z, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if d < 0 {
		b = d
		goto b
	}
	goto d
a:
	return 0
e:
	C = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[39]))))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = m.T0[D].(func(*base.Module, int32, int32) int32)(m, C, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if g < 0 {
		b = g
		goto b
	}
	goto f
g:
	F = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[39]))))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = m.T0[G].(func(*base.Module, int32, int32) int32)(m, F, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if j < 0 {
		b = j
		goto b
	}
	goto h
i:
	I = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[39]))))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = m.T0[J].(func(*base.Module, int32, int32) int32)(m, I, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if n < 0 {
		b = n
		goto b
	}
	goto j
k:
	L = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[39]))))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = m.T0[N].(func(*base.Module, int32, int32) int32)(m, L, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if q < 0 {
		b = q
		goto b
	}
	goto l
m:
	P = int32(*(*int8)(unsafe.Add(a, uint32(r)+uint32(_consts[39]))))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, P, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if t < 0 {
		b = t
		goto b
	}
	goto n
o:
	S = int32(*(*int8)(unsafe.Add(a, uint32(u)+uint32(_consts[39]))))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = m.T0[T].(func(*base.Module, int32, int32) int32)(m, S, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if w < 0 {
		b = w
		goto b
	}
	goto p
q:
	W = int32(*(*int8)(unsafe.Add(a, uint32(x)+uint32(_consts[39]))))
	y = W
	goto r
}
func Fn3959(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, p, f, q, r, s, d, e, t, u, v, w, x int32
	var y, z, c, g, A, B, C, D, E, h, F, G, H, I, i, J int32
	var K, L, N, j, O, P, Q, R, k, S, T, U, V, W, X int32
	l = m.G0
	b = l - 48
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	if o == 8 {
		goto d
	}
	f = 0
e:
	q = Fn9561(m, n, f, 9067766, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	e = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if e == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(w) <= 1 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(g)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+52))
	C = m.T0[B].(func(*base.Module, int32, int32) int32)(m, g, b+43)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 1 {
		goto h
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
	if X == 1 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
b:
	m.G0 = b + 48
	return
d:
	f = l0 + 16
	goto e
a:
	return
f:
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	Fn11869(m, 0, 8914978, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
g:
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	Fn11869(m, 0, 8893983, b+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
h:
	E = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if E&1 == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(h)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+108))
	H = m.T0[G].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(i)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+116))
	L = m.T0[K].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(j)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+108))
	Q = m.T0[P].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(k)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+112))
	U = m.T0[T].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn4094(m, L, Q, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
}
func Fn3972(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, c, b, o, p, q, j, r, s, t, f, g, u, v, w, x int32
	var y, z, A, B, k, C, D, E, F, l, h, d, e, G, n, H int32
	i = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	q = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + -4
	if p == 8 {
		goto c
	}
	j = i
d:
	r = Fn9561(m, o, j, 9067766, c+-16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	g = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if g == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(x) <= 1 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	k = *(*int32)(unsafe.Add(a, uint32(B)))
	if k == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	l = *(*int32)(unsafe.Add(a, uint32(F)+36))
	if l != 0 {
		goto h
	}
	h = 9355702
i:
	d = Fn27955(m, h)
	a = m.M
	e = Fn9485(m, d&-8+24)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	n = e + 16
	if d != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(d+n))) = uint8(H)
b:
	m.G0 = b - -64
	return
c:
	j = l0 + 16
	goto d
a:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(f)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	Fn11869(m, 0, 8914978, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
f:
	y = *(*int32)(unsafe.Add(a, uint32(f)+16))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	Fn11869(m, 0, 8893983, c+-48)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
g:
	C = *(*int32)(unsafe.Add(a, uint32(f)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	Fn11869(m, 0, 8893983, c+-32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
h:
	h = l
	goto i
j:
	base.MemoryCopy(m, n, h, d)
	goto k
}
func Fn3974(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, c, b, o, p, q, i, r, s, t, f, g, u, v, w, x int32
	var y, z, A, B, j, C, D, E, k, F, G, l, H, d, e, I int32
	var n, J int32
	h = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	q = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + -4
	if p == 8 {
		goto c
	}
	i = h
d:
	r = Fn9561(m, o, i, 9067766, c+-16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	g = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if g == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(x) <= 1 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	j = *(*int32)(unsafe.Add(a, uint32(B)))
	if j == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	F = *(*int32)(unsafe.Add(a, uint32(k)+856))
	G = *(*int32)(unsafe.Add(a, uint32(F)+92))
	l = m.T0[G].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = Fn27955(m, l)
	a = m.M
	e = Fn9485(m, d&-8+24)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	n = e + 16
	if d != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(d+n))) = uint8(J)
b:
	m.G0 = b - -64
	return
c:
	i = l0 + 16
	goto d
a:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(f)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	Fn11869(m, 0, 8914978, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
f:
	y = *(*int32)(unsafe.Add(a, uint32(f)+16))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	Fn11869(m, 0, 8893983, c+-48)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
g:
	C = *(*int32)(unsafe.Add(a, uint32(f)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	Fn11869(m, 0, 8893983, c+-32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
h:
	base.MemoryCopy(m, n, l, d)
	goto i
}
func Fn4014(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, n, o, p, h, q, r, s, d, e, t, u, v, w, x int32
	var y, z, i, A, B, C, D, f, E, F, j, G, H, k, I, J int32
	var g, K, L, l, N int32
	c = m.G0
	b = c + -64
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + -4
	if o == 8 {
		goto c
	}
	h = 0
d:
	q = Fn9561(m, n, h, 9067766, c+-16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	e = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if e == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(w) <= 1 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if A == 0 {
		goto g
	}
	f = Fn9493(m, 1, 8)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	j = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(j)+856))
	H = *(*int32)(unsafe.Add(a, uint32(G)+40))
	k = m.T0[H].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	if k == 0 {
		goto h
	}
	g = Fn9493(m, 1, 12)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1
	L = *(*int32)(unsafe.Add(a, _consts[40]))
	l = Fn4117(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	*(*int32)(unsafe.Add(a, uint32(l-8))) = g
b:
	m.G0 = b - -64
	return
c:
	h = l0 + 16
	goto d
a:
	return
e:
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	Fn11869(m, 0, 8914978, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
f:
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	Fn11869(m, 0, 8893983, c+-48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
g:
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	Fn11869(m, 0, 8893983, c+-32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
h:
	Fn9438(m, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn4017(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, q, f, r, s, t, d, e, u, v, w, x, y int32
	var z, A, c, g, B, C, D, E, h, F, G, H, I, J, i, K int32
	var L, N, O, j, P, Q, R, S, k, T, U, V, W, l, X, Y int32
	var Z, aa, ab int32
	n = m.G0
	b = n - 48
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	q = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	if p == 8 {
		goto e
	}
	f = 0
f:
	r = Fn9561(m, o, f, 9067766, b+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = *(*int32)(unsafe.Add(a, uint32(t)))
	e = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if e == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(x) <= 1 {
		goto h
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(g)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+100))
	D = m.T0[C].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(h)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+16))
	H = m.T0[G].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if J&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(i)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+108))
	N = m.T0[L].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+116))
	R = m.T0[Q].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*int32)(unsafe.Add(a, uint32(k)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)+108))
	V = m.T0[U].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	X = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+112))
	Z = m.T0[Y].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn4094(m, R, V, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 48
	return
e:
	f = l0 + 16
	goto f
a:
	return
g:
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
h:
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
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
}
func Fn4053(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, n, o, p, h, q, r, s, d, f, t, u, v, w, x int32
	var y, z, i, j, A, B, C, k, D, E, F, G, H, I, g, J int32
	var e, K, L, l, N int32
	c = m.G0
	b = c + -64
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + -4
	if o == 8 {
		goto d
	}
	h = 0
e:
	q = Fn9561(m, n, h, 9067766, c+-16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	f = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if f == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(w) <= 1 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	D = *(*int32)(unsafe.Add(a, uint32(k)+856))
	E = *(*int32)(unsafe.Add(a, uint32(D)+128))
	F = m.T0[E].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto i
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b - -64
	return
d:
	h = l0 + 16
	goto e
a:
	return
f:
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	Fn11869(m, 0, 8914978, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
g:
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	Fn11869(m, 0, 8893983, c+-48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
h:
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	Fn11869(m, 0, 8893983, c+-32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
j:
	e = Fn9493(m, 1, 12)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	L = *(*int32)(unsafe.Add(a, _consts[43]))
	l = Fn4117(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	*(*int32)(unsafe.Add(a, uint32(l-8))) = e
	goto b
i:
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	g = Fn4103(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if g != 0 {
		goto j
	}
	goto c
	goto c
}
func Fn4159(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var T, f, x, U, y, V, z, l, W, X, A, B, Y, C, D, E int32
	var F, Z, b, i, aa, n, o, ab, p, q, r, G, H, I, s, J int32
	var t, ac, ad, j, c, ae, af, K, u, L, ag, N, ah, ai, O, aj int32
	var ak, P, d, al, v, Q, am, an, R, ao, ap, S, w, k, aq, ar int32
	var e, as, at, au, av, aw, g int32
	var h int64
	T = m.G0
	f = T - 48
	m.G0 = f
	x = 1
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if U != x {
		goto j
	}
	l = l0 + 48
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if W == 6 {
		goto k
	}
	A = 1
	B = Fn9542(m, l, A)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if B != 0 {
		b = B
		goto g
	}
	C = A
	D = l
	E = 9
	F = 4
l:
	Fn9525(m, E, C, 0, F, D)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
c:
	m.G0 = f + 48
	return
g:
	i = *(*int32)(unsafe.Add(a, _consts[44]))
	if i == 0 {
		goto d
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aa == 0 {
		goto d
	}
	n = Fn27955(m, i)
	a = m.M
	o = *(*int32)(unsafe.Add(a, _consts[45]))
	if o == 0 {
		goto h
	}
	ab = Fn27955(m, o)
	a = m.M
	if uint32(ab) < uint32(n) {
		goto h
	}
	p = 0
	if n == p {
		t = p
		goto i
	}
	q = o
	r = i
	G = n
m:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if H == I {
		goto n
	}
	t = H - I
i:
	if t == 0 {
		goto d
	}
h:
	Fn11863(m, 2, 8775334, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
j:
	y = 1
	Fn9524(m, y, y)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		z = 0
		C = z
		D = 0
		E = x
		F = z
		goto l
	}
a:
	return
k:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	b = X
	goto g
d:
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if ad == 0 {
		goto o
	}
	j = 2
	c = Fn4243(m, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if c == 0 {
		g = j
		goto b
	}
	af = *(*int32)(unsafe.Add(a, _consts[47]))
	K = af + 24
	u = 0
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if L == u {
		goto p
	}
	N = L
q:
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	ai = *(*int32)(unsafe.Add(a, _consts[48]))
	O = ai ^ N
	aj = *(*int32)(unsafe.Add(a, uint32(K)+12))
	ak = base.I32_rem_u_s(O, aj)
	P = *(*int32)(unsafe.Add(a, uint32(ah+ak<<2)))
	if P == 0 {
		w = u
		goto e
	}
	d = P
r:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if al != O {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if c != v {
		goto s
	}
t:
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ao != 1 {
		w = R
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(R)+12))
	k = ap
u:
	if k == 0 {
		g = j
		goto b
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(k)+264)))
	if aq != 0 {
		g = j
		goto b
	}
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if ar == 1 {
		goto v
	}
w:
	g = 3
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	goto c
n:
	s = 1
	J = G - s
	if J != 0 {
		q = q + s
		r = r + s
		G = J
		goto m
	}
	t = p
	goto i
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
p:
	ag = Fn11765(m, c)
	a = m.M
	N = ag
	goto q
e:
	k = w
	goto u
x:
	w = u
	goto e
f:
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if S != 0 {
		d = S
		goto r
	}
	goto x
s:
	Q = *(*int32)(unsafe.Add(a, uint32(v)+12))
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Q != am {
		goto f
	}
	an = Fn27942(m, v+16, c+16, Q)
	a = m.M
	if an != 0 {
		goto f
	}
	goto t
v:
	e = f + 8
	h = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(e))) = h
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if as&64 == 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = b
	au = Fn4242(m, k, f+8)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn11761(m, f+8)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if au != 0 {
		g = j
		goto b
	}
	goto w
y:
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = at + 1
	goto z
}
func Fn4296(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, t, b, h, u, e, v, w, i, x, y, f, z, A, j, B int32
	var C, k, l, n, o, p, q, D, g, E, F, G, H, r, I, J int32
	var s, K, c, L, N, O, P, Q int32
	d = 0
	t = m.G0
	b = t - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(h-5) <= 4294967292 {
		goto d
	}
	e = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 4 {
		goto e
	}
	i = 1
	x = Fn9548(m, e, b+12, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		k = e
		l = i
		goto f
	}
g:
	if h == 2 {
		goto b
	}
	f = l0 + 80
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if z == 4 {
		goto h
	}
	j = 3
	B = Fn9548(m, f, b+8, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto b
	}
	k = f
	l = j
f:
	n = k
	o = l
	p = 9
i:
	q = 0
	Fn9525(m, p, o, q, q, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
j:
	m.G0 = b + 16
	return
b:
	g = l0 - -64
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if E == 4 {
		goto k
	}
	G = Fn11633(m, g, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	r = G
l:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = Fn12045(m, I, b+4, J)
	a = m.M
	if s < 0 {
		goto m
	}
n:
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	L = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if L != 0 {
		goto o
	}
	Fn11797(m, c+8)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 4
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	goto j
d:
	Fn9524(m, 2, 4)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		n = d
		o = d
		p = 1
		goto i
	}
a:
	return
e:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	goto g
h:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	goto b
k:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	r = F
	goto l
m:
	K = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[51])) = K
	goto n
o:
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn9634(m, c, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4311(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, h, i, z, j, A, k, l, n, o, B, C, D, E, c int32
	var d, F, f, p, q, r, s, G, H, I, t, J, u, v, g, w int32
	var K, x int32
	var e int64
	y = m.G0
	b = y - 176
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(h-3) <= 4294967293 {
		goto d
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 7 {
		goto e
	}
	k = 9
	l = l0 + 48
	n = 1
	o = 6
f:
	Fn9525(m, k, n, 0, o, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = b + 176
	return
e:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	D = Fn4310(m, C, b+48, 1, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = 0
	c = b + 8
	d = Fn12086(m, b+48, -1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	if d <= 0 {
		goto c
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
c:
	if d == -1 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if u != 0 {
		goto i
	}
	v = d
j:
	if d != 0 {
		goto k
	}
	g = v
l:
	if h != 1 {
		goto m
	}
	w = 0
n:
	Fn4308(m, g, b+8, w)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	x = 4
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	goto b
d:
	i = 1
	Fn9524(m, i, 2)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		j = 0
		k = i
		l = 0
		n = j
		o = j
		goto f
	}
a:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	f = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[51])) = f
	p = *(*int32)(unsafe.Add(a, _consts[52]))
	if p == 0 {
		goto p
	}
	r = p
q:
	if uint32(f) <= 76 {
		goto r
	}
	s = 0
s:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[53]))))
	H = *(*int32)(unsafe.Add(a, uint32(r)+20))
	I = Fn27816(m, G+24457136, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	t = 2
	Fn8924(m, 0, t, 8580213, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	x = t
	goto o
p:
	q = 25709480
	*(*int32)(unsafe.Add(a, _consts[52])) = q
	r = q
	goto q
r:
	s = f
	goto s
i:
	v = u
	goto j
k:
	g = d
	goto l
m:
	w = l0 - -64
	goto n
}
func Fn4464(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, p, g, h, q, r, s, t, u, i, v, w, c int32
	var x, y, z, j, A, k, e, B, f, C int32
	var d, D, E int64
	l = m.G0
	b = l - 96
	m.G0 = b
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 24
	o = Fn9560(m, n, 9289642, b+16)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(g-8)))
	q = *(*int32)(unsafe.Add(a, uint32(h)+60))
	if q == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Fn4466(m, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if w == 0 {
		goto b
	}
	c = Fn9459(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = c
	D = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c))) = D
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	E = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = E
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if z == 25637016 {
		goto d
	}
e:
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e != 0 {
		goto f
	}
g:
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if f == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = C + 1
b:
	m.G0 = b + 96
	return
a:
	return
c:
	r = *(*int32)(unsafe.Add(a, uint32(g)+16))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 16
	Fn11869(m, 0, 8893807, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn9622(m, b+24)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
d:
	j = Fn9469(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, j, k, int32(156))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	goto e
f:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
	goto g
}
func Fn4475(m *base.Module, l0 int32) {
	a := m.M
	var q, r, b, c, e, s, f, g, t, d, i, u, j, v, w, k int32
	var x, l, y, n, z, A, o, B, C, D, p, E, h, F, G, H int32
	var I, J int32
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b != 0 {
		goto d
	}
e:
	J = m.G0
	m.G0 = J + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if c != 0 {
		goto f
	}
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if o != 0 {
		goto h
	}
i:
	Fn4466(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p != 0 {
		goto j
	}
k:
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if h != 0 {
		goto l
	}
m:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if H&1 != 0 {
		goto n
	}
	Fn9438(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto e
f:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if e != 0 {
		goto p
	}
	l = c
q:
	Fn11312(m, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+36))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if z&1 != 0 {
		goto r
	}
	Fn9438(m, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	goto g
p:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = s << 1 & 8
	g = 24
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = t + ((g-f)*e + f) - g
	i = e
t:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if u == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if v < 0 {
		goto b
	}
	Fn11499(m, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	k = i - 1
	if k != 0 {
		d = d + (f - g)
		i = k
		goto t
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+36))
	l = x
	goto q
a:
	return
r:
	Fn27978(m, n)
	a = m.M
	goto s
h:
	Fn11312(m, o)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn27978(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto i
j:
	Fn27049(m, p)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto k
l:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if F&1 != 0 {
		goto u
	}
	Fn9438(m, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto m
u:
	Fn27978(m, h)
	a = m.M
	goto v
n:
	Fn27978(m, b)
	a = m.M
	goto o
}
func Fn4491(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, f, t, u, v, w, d, h, x, i, y, j, z, k, A int32
	var l, B, n, C, o, D, c, p, E, q, F, g, G, H, I, J int32
	var K, L, N, r, O, s, P, Q int32
	e = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if f == e {
		d = e
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[54]))
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(t+u<<2))))
	if v&1 != 0 {
		d = e
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	d = base.B2i32(w&2 == 0)
c:
	if d != 0 {
		goto e
	}
	h = 1
f:
	Fn4492(m, b, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	y = *(*int32)(unsafe.Add(a, uint32(i)+56))
	if y != b {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = 0
d:
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if j != 0 {
		goto g
	}
h:
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if k != 0 {
		goto i
	}
j:
	l = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if l != 0 {
		goto k
	}
l:
	n = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if n != 0 {
		goto m
	}
n:
	o = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if o != 0 {
		goto o
	}
p:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != 0 {
		goto q
	}
r:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g != 0 {
		goto s
	}
t:
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if s != 0 {
		goto u
	}
v:
	Fn9438(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	return 1
e:
	h = 7
	goto f
a:
	return 0
g:
	Fn9438(m, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto h
i:
	Fn9438(m, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto j
k:
	Fn9438(m, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	goto l
m:
	Fn9438(m, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	goto n
o:
	Fn9438(m, o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	goto p
q:
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if p&64 != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	q = E - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto b
	}
	if p&128 != 0 {
		goto w
	}
	Fn9438(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto r
w:
	Fn27978(m, c)
	a = m.M
	goto b
s:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	if d&G == 1 {
		goto x
	}
	r = g
y:
	Fn9438(m, r)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto t
x:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = Fn27105(m, I, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn27076(m, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = N
	goto y
u:
	Fn9438(m, s)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto v
}
func Fn4511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, f, g, p, q, d, h, i, r, s, j, k, t, u, e int32
	var l, n, o, v, w, x int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch l2 {
	case 0:
		j = *(*int32)(unsafe.Add(a, uint32(b)+8))
		if uint32(j) < uint32(l1) {
			k = -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = k
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
			return k
		}
		*(*int32)(unsafe.Add(a, uint32(l3))) = l1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
		t = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
		u = t & 65527
		*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(u)
		return 0
	case 1:
		c = *(*int32)(unsafe.Add(a, uint32(b)+4))
		if l1 < 0 {
			if uint32(c) < uint32(0-l1) {
				f = -1
				*(*int32)(unsafe.Add(a, uint32(l3))) = f
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
				return f
			}
			g = l1 + c
			*(*int32)(unsafe.Add(a, uint32(l3))) = g
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
			p = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
			q = p & 65527
			*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(q)
			return 0
		}
		d = l1 + c
		h = *(*int32)(unsafe.Add(a, uint32(b)+8))
		if uint32(h) < uint32(d) {
			i = -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = i
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
			return i
		}
		*(*int32)(unsafe.Add(a, uint32(l3))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
		r = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
		s = r & 65527
		*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(s)
		return 0
	case 2:
		e = *(*int32)(unsafe.Add(a, uint32(b)+8))
		if 0 < l1 {
			l = -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = l
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
			return l
		}
		if uint32(e) < uint32(0-l1) {
			n = -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = n
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
			return n
		}
		o = l1 + e
		*(*int32)(unsafe.Add(a, uint32(l3))) = o
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
		v = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
		w = v & 65527
		*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(w)
		return 0
	default:
		x = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, uint32(l3))) = x
		return -1
	}
}
func Fn4721(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, c, H, I, J, K, t, k, u, l, n, L, v, N, d, O int32
	var w, o, x, y, p, e, q, f, r, P, Q, s, z, A, B, i int32
	var j, R, S, T, C, b, U, V, W, g, h, X, D, Y, Z, aa int32
	var E, ab, ac, F, ad int32
	G = m.G0
	c = G - 16
	m.G0 = c
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(H)
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 15
	J = Fn9560(m, I, 8989366, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J == -1 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[55]))
	if t != 0 {
		d = t
		goto c
	}
	k = 0
	u = *(*int32)(unsafe.Add(a, _consts[56]))
	if u == k {
		d = k
		goto c
	}
	l = u
f:
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if n != 0 {
		goto g
	}
h:
	v = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if v != 0 {
		l = v
		goto f
	}
	d = k
c:
	if d == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(w) < 7 {
		goto d
	}
	o = d + 16
	x = 9214035
	y = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if y != 0 {
		goto j
	}
	B = x
k:
	i = B
	j = 0
e:
	R = Fn27806(m, j)
	a = m.M
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	T = Fn27806(m, S)
	a = m.M
	if R-T != 0 {
		goto d
	}
	C = 0
	b = Fn4836(m, o, w, C, 2, C)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if b == 0 {
		goto d
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if V == 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ac&64 != 0 {
		goto m
	}
	F = 262
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = F
a:
	m.G0 = c + 16
	return
b:
	return
o:
	N = *(*int32)(unsafe.Add(a, uint32(n)+104))
	d = N
	goto c
g:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if L != 1 {
		goto o
	}
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	O = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = O
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	ad = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad
	goto a
j:
	p = d + 17
	e = x
	q = 6
	f = y
p:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if r == 0 {
		i = e
		j = f
		goto e
	}
	if q == 0 {
		i = e
		j = f
		goto e
	}
	if f != r {
		goto q
	}
r:
	s = 1
	z = e + s
	A = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if A != 0 {
		p = p + s
		e = z
		q = q - s
		f = A
		goto p
	}
	B = z
	goto k
q:
	P = Fn27806(m, f)
	a = m.M
	Q = Fn27806(m, r)
	a = m.M
	if P != Q {
		i = e
		j = f
		goto e
	}
	goto r
l:
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = W + 7
	h = Fn9485(m, g&-8+24)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	D = h + 16
	if g != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(g+D))) = uint8(Y)
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Z&64 != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	E = aa - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
		goto a
	}
	Fn9438(m, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	goto a
s:
	base.MemoryCopy(m, D, o, g)
	goto t
m:
	F = 6
	goto n
}
func Fn4777(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, p, q, r, g, s, t, h, u, v, i, w, x, j, k int32
	var y, z, A, l, B, C, D, n, e, d, E, F, G, H, I, f int32
	var J, o, K, L, N, O, P int32
	_, _, _ = w, C, H
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c + -4
	q = Fn9560(m, p, 9289557, c+-32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(g)+20))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	h = g - t
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if u == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	k = j + 16
	y = Fn27963(m, k, 9214126)
	a = m.M
	if y != 0 {
		n = j
		goto c
	}
	z = Fn8907(m, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		n = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	B = *(*int32)(unsafe.Add(a, _consts[59]))
	C = Fn10001(m, B, 0, 8534678, c+-48)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.G0 = b - -64
	return
a:
	return
d:
	v = *(*int32)(unsafe.Add(a, _consts[58]))
	i = 0
	w = Fn10001(m, v, i, 8490495, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
c:
	e = 0
	d = Fn9264(m, n+16, 8990680, e, e, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	o = f
g:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(d)+64)))
	L = K | 16
	*(*uint16)(unsafe.Add(a, uint32(d)+64)) = uint16(L)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 265
	N = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = N
	Fn4774(m, h, o, 0, c+-24)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn11796(m, c+-24)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	G = *(*int32)(unsafe.Add(a, _consts[59]))
	H = Fn10001(m, G, 0, 8778792, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	o = J
	goto g
}
func Fn4786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var x, V, j, e, y, W, X, Y, Z, k, z, A, B, aa, C, ab int32
	var b, f, D, ac, l, E, F, ad, n, o, p, G, H, I, q, J int32
	var r, ae, af, c, K, L, N, O, ag, ah, s, t, ai, P, u, Q int32
	var g, h, aj, R, ak, al, S, v, T, w, i, am, an, ao, U, d int32
	_ = ag
	if l1 == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if B == 0 {
		goto e
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1+B)+15)))
	if aa != 47 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if C == 0 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	b = 0
	f = ab
	D = C * 24
k:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if ac == 0 {
		c = b
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+48))
	ad = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if uint32(ad) < uint32(l) {
		goto l
	}
	n = 0
	if l == n {
		r = n
		goto f
	}
	o = F + 16
	p = l1 + 16
	G = l
m:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if H == I {
		goto n
	}
	r = H - I
f:
	if r != 0 {
		goto o
	}
	ae = Fn4787(m, l3, E, l2, l4)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	if ae == -1 {
		d = -1
		goto a
	}
	c = b + 1
b:
	K = 24
	L = D - K
	if L != 0 {
		b = c
		f = f + K
		D = L
		goto k
	}
	d = c
a:
	return d
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if x == 0 {
		goto p
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	j = 0
	e = V
	y = x * 24
q:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if W != 0 {
		goto r
	}
	k = j
s:
	z = 24
	A = y - z
	if A != 0 {
		j = k
		e = e + z
		y = A
		goto q
	}
	d = k
	goto a
p:
	return 0
r:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = Fn4787(m, l3, X, l2, l4)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	if Y == -1 {
		d = -1
		goto a
	}
	k = j + 1
	goto s
c:
	return 0
e:
	N = l0 + 36
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if O == 0 {
		goto t
	}
	s = O
u:
	t = *(*int32)(unsafe.Add(a, uint32(N)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(N)+12))
	P = *(*int32)(unsafe.Add(a, uint32(t+(ai|s)<<2)))
	if P == -1 {
		goto v
	}
	u = P + t
	Q = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if Q == l1 {
		w = u
		goto g
	}
	g = u
	h = Q
w:
	aj = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if aj != s {
		goto d
	}
	if h == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if R != ak {
		goto d
	}
	al = Fn27942(m, h+16, l1+16, R)
	a = m.M
	if al == 0 {
		w = g
		goto g
	}
d:
	S = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if S == -1 {
		goto x
	}
	v = S + t
	T = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if T != l1 {
		g = v
		h = T
		goto w
	}
	w = v
g:
	i = w
h:
	if i == 0 {
		goto y
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	an = Fn4787(m, l3, am, l2, l4)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	if an == -1 {
		goto z
	}
	U = 1
A:
	d = U
	goto a
j:
	return 0
l:
	c = b
	goto b
n:
	q = 1
	J = G - q
	if J != 0 {
		o = o + q
		p = p + q
		G = J
		goto m
	}
	r = n
	goto f
o:
	c = b
	goto b
t:
	ag = Fn11765(m, l1)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = ah
	goto u
v:
	i = 0
	goto h
x:
	i = 0
	goto h
y:
	return 0
z:
	U = -1
	goto A
}
func Fn4933(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, B, b, C, l, D, c, E, n, o, F, p, G, d, q, r int32
	var H, s, t, f, I, J, u, K, L, v, w, x, g, h, i, j int32
	var N, O, y, P, Q, R, z, S, k, A int32
	e = 0
	B = m.G0
	b = B - 16
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if C != 2 {
		goto g
	}
	c = l0 + 48
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if E != 6 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p != 0 {
		d = p
		goto c
	}
	G = *(*int32)(unsafe.Add(a, 12))
	s = 0
	t = G
i:
	f = l0 - -64
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if I == 4 {
		goto j
	}
	u = 2
	K = Fn9548(m, f, b+12, u)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto d
	}
	v = f
	w = u
	x = 0
k:
	g = v
	h = w
	i = x
	j = 9
e:
	Fn9525(m, j, h, 0, i, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
d:
	if t == 0 {
		goto l
	}
	y = s + 16
	P = Fn8907(m, y)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 21 <= uint32(z) {
		goto n
	}
	S = int32(*(*int16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[60]))))
	k = S
o:
	if 0 <= k {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, _consts[50]))
	if A == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	*(*int32)(unsafe.Add(a, _consts[61])) = A
	goto b
g:
	l = 2
	Fn9524(m, l, l)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		g = e
		h = e
		i = e
		j = 1
		goto e
	}
a:
	return
c:
	q = 16
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = Fn27955(m, d+q)
	a = m.M
	if r == H {
		s = d
		t = r
		goto i
	}
	g = c
	h = 1
	i = q
	j = 9
	goto e
h:
	n = 1
	o = Fn9542(m, c, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if o != 0 {
		d = o
		goto c
	}
	v = c
	w = n
	x = 16
	goto k
j:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J
	goto d
l:
	Fn9538(m, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	Fn8924(m, 0, 2, 8576450, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	goto b
n:
	*(*int32)(unsafe.Add(a, _consts[50])) = 28
	k = -1
	goto o
}
func Fn5200(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, g, c, o, p, q, h, e, i, r, s, j, t, u, b, v int32
	var w, x, y, z, A, k, l, B, C, D, f, E, F, G, H, I int32
	var J, K, L, N, d int32
	_ = w
	n = m.G0
	g = 16
	c = n - g
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	q = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	h = 8
	*(*int32)(unsafe.Add(a, uint32(c))) = c + h
	e = 2
	if p == h {
		goto e
	}
	i = 0
f:
	r = Fn9561(m, o, i, 9067766, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		d = e
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if t == 8 {
		goto g
	}
h:
	v = *(*int32)(unsafe.Add(a, _consts[63]))
	w = Fn9980(m, v, 8413189, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = e
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	m.G0 = c + 16
	return
e:
	i = l0 + g
	goto f
a:
	return
i:
	y = Fn5545(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y < 0 {
		goto j
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if k&2 != 0 {
		goto k
	}
	if k&1 == 0 {
		d = e
		goto b
	}
	C = Fn5446(m, b, 9350522, 17)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C < 0 {
		d = e
		goto b
	}
	f = Fn5458(m, b, c+12)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if f == 0 {
		d = e
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if F != 3 {
		goto d
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if G != 43 {
		goto d
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if H == 79 {
		goto l
	}
d:
	Fn9438(m, f)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	d = e
	goto b
g:
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	b = *(*int32)(unsafe.Add(a, uint32(u-8)))
	if b != 0 {
		goto i
	}
	goto h
j:
	Fn5012(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = e
	goto b
c:
	Fn5546(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+120)) = uint16(N)
	d = 3
	goto b
k:
	l = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if l != 0 {
		goto m
	}
n:
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = 0
	goto c
m:
	Fn9438(m, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	goto n
l:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	Fn9438(m, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 75 {
		d = e
		goto b
	}
	goto c
	goto c
}
func Fn5584(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, d, g, av, aw, q, ax, ay, az, b, c, aA, aB, H, r, s int32
	var i, aC, I, h, J, e, aD, K, L, j, N, t, u, aE, aF, O int32
	var k, P, aG, v, Q, R, S, T, w, aH, U, aI, V, l, W, x int32
	var y, aJ, aK, X, n, Y, aL, z, Z, aa, ab, ac, A, aM, ad, aN int32
	var ae, af, B, ag, C, D, aO, ah, o, ai, aj, E, aP, aQ, F, ak int32
	var al, G, aR, am, aS, f, an, aT, ao, aU, ap, aq, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, ar, a3, a4, a5, a6, a7, as, a8, a9, ba, at, p int32
	au = m.G0
	d = au - 16
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = Fn11410(m, 8739309, 27)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		p = 0
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+108))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	b = q + az
	c = Fn9485(m, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	H = *(*int32)(unsafe.Add(a, uint32(aB)+108))
	r = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if r != 0 {
		goto f
	}
g:
	if q != 0 {
		goto h
	}
i:
	s = 0
	if b <= s {
		h = s
		goto e
	}
	i = s
j:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c+i))))
	if aC == 123 {
		h = i
		goto e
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
	w = L
n:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	U = 8
	aI = int32(*(*uint16)(unsafe.Add(a, uint32((aH^int32(uint32(w&65280)>>(uint(U)%32)))<<1)+uint32(_consts[64]))))
	f = aI ^ w<<(uint(U)%32)
b:
	an = Fn11410(m, 8819475, 22)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if an <= 0 {
		goto o
	}
	ap = an
p:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	aq = 0
	aV = Fn5471(m, aq, aq, d+12, 9107009, 8876265, d)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn9438(m, c)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+8)) = uint16(aY)
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a0 = Fn5927(m, g, base.I32_extend16_s(f&16383), aZ, aV)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if 0 <= a0 {
		goto q
	}
r:
	ar = 0
	Fn8924(m, ar, 8, 8399036, ar)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn9438(m, a4)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	p = -1
d:
	m.G0 = d + 16
	return p
a:
	return 0
f:
	base.MemoryCopy(m, c, H+16, r)
	goto g
h:
	base.MemoryCopy(m, c+r, l1+16, q)
	goto i
s:
	if e <= 0 {
		goto t
	}
	ae = c + h
	af = 0
	if e != 1 {
		goto u
	}
	al = ae
	G = af
v:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(al)+1)))
	am = 8
	aS = int32(*(*uint16)(unsafe.Add(a, uint32((aR^int32(uint32(G&65280)>>(uint(am)%32)))<<1)+uint32(_consts[64]))))
	f = aS ^ G<<(uint(am)%32)
	goto b
c:
	if b <= 0 {
		goto w
	}
	V = 0
	if b != 1 {
		goto x
	}
	ac = c
	A = V
y:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	ad = 8
	aN = int32(*(*uint16)(unsafe.Add(a, uint32((aM^int32(uint32(A&65280)>>(uint(ad)%32)))<<1)+uint32(_consts[64]))))
	f = aN ^ A<<(uint(ad)%32)
	goto b
z:
	if h^-1+b == e {
		goto c
	}
	if e != 0 {
		goto s
	}
	goto c
e:
	if b == h {
		goto k
	}
	J = h + 1
	if b <= J {
		goto c
	}
	e = 0
A:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(e+(c+J)))))
	if aD == 125 {
		goto z
	}
	K = e + 1
	if h^-1+b != K {
		e = K
		goto A
	}
	goto c
l:
	f = 0
	goto b
m:
	j = c
	N = b & 2147483646
	t = L
B:
	u = 1
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(j+u))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	O = 65280
	k = 8
	P = int32(*(*uint16)(unsafe.Add(a, uint32((aF^int32(uint32(t&O)>>(uint(k)%32)))<<(uint(u)%32))+uint32(_consts[64]))))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32((aE^int32(uint32((P^t<<(uint(k)%32))&O)>>(uint(k)%32)))<<(uint(u)%32))+uint32(_consts[64]))))
	v = aG ^ P<<(uint(k)%32)
	Q = 2
	R = j + Q
	S = N - Q
	if S != 0 {
		j = R
		N = S
		t = v
		goto B
	}
	if b&1 == 0 {
		f = v
		goto b
	}
	T = R
	w = v
	goto n
w:
	f = 0
	goto b
x:
	l = c
	W = b & 2147483646
	x = V
C:
	y = 1
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l+y))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	X = 65280
	n = 8
	Y = int32(*(*uint16)(unsafe.Add(a, uint32((aK^int32(uint32(x&X)>>(uint(n)%32)))<<(uint(y)%32))+uint32(_consts[64]))))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32((aJ^int32(uint32((Y^x<<(uint(n)%32))&X)>>(uint(n)%32)))<<(uint(y)%32))+uint32(_consts[64]))))
	z = aL ^ Y<<(uint(n)%32)
	Z = 2
	aa = l + Z
	ab = W - Z
	if ab != 0 {
		l = aa
		W = ab
		x = z
		goto C
	}
	if b&1 == 0 {
		f = z
		goto b
	}
	ac = aa
	A = z
	goto y
t:
	f = 0
	goto b
u:
	B = ae
	ag = e & 2147483646
	C = af
D:
	D = 1
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(B+D))))
	ah = 65280
	o = 8
	ai = int32(*(*uint16)(unsafe.Add(a, uint32((aO^int32(uint32(C&ah)>>(uint(o)%32)))<<(uint(D)%32))+uint32(_consts[64]))))
	aj = 2
	E = B + aj
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32((int32(uint32((ai^C<<(uint(o)%32))&ah)>>(uint(o)%32))^aP)<<(uint(D)%32))+uint32(_consts[64]))))
	F = aQ ^ ai<<(uint(o)%32)
	ak = ag - aj
	if ak != 0 {
		B = E
		ag = ak
		C = F
		goto D
	}
	if e&1 == 0 {
		f = F
		goto b
	}
	al = E
	G = F
	goto v
o:
	ao = 0
	Fn8924(m, ao, 8, 8553716, ao)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ap = 1440
	goto p
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn9438(m, a6)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	as = Fn5906(m, g, 0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if as == 0 {
		goto F
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[65])))
	Fn5905(m, as, 1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 != 0 {
		goto G
	}
	at = 0
H:
	p = at
	goto d
q:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[65])))
	if a2 == 0 {
		goto E
	}
	goto r
F:
	p = -1
	goto d
G:
	at = -1
	goto H
}
func Fn5962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, b, z, A, h, B, C, D, E, F, c, r, i, s, l, G int32
	var d, H, t, I, n, J, K, e, L, N, u, O, P, Q, R, v int32
	var j, o, S, f, T, w, U, p, V, W, g, X, Y, Z, k, aa int32
	var q, ab, x, ac, ad, ae, af, ag int32
	var ah int64
	_, _ = Q, af
	y = m.G0
	b = y - 16
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[66])))
	A = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[67])))
	h = Fn5452(m, z, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if h == 0 {
		goto f
	}
	F = m.G0
	c = F - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	r = 9350794
	i = c + 28
	if h != 0 {
		l = h
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if s != 0 {
		l = s
		goto e
	}
	e = 0
c:
	if e != 0 {
		goto g
	}
h:
	m.G0 = c + 32
	Fn9438(m, h)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+120)))
	if Z != 1 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[68])))
	af = Fn11300(m, ae, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
f:
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D != 1 {
		goto j
	}
	Fn9588(m, l2+81952, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	G = Fn27962(m, l, r)
	a = m.M
	d = G + l
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if H == 0 {
		goto k
	}
	I = Fn27950(m, d, r)
	a = m.M
	n = I + d
	J = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if J != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	e = d
	goto c
k:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	e = t
	goto c
l:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(i))) = n + 1
	e = d
	goto c
g:
	L = Fn11253(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	u = e
m:
	Fn5493(m, u, c+8)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = Fn11300(m, P, c+8)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	v = 9350794
	j = c + 28
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if o != 0 {
		goto n
	}
	g = 0
d:
	if g != 0 {
		u = g
		goto m
	}
	goto h
n:
	S = Fn27962(m, o, v)
	a = m.M
	f = S + o
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if T == 0 {
		goto o
	}
	U = Fn27950(m, f, v)
	a = m.M
	p = U + f
	V = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if V != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	g = f
	goto d
o:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	g = w
	goto d
p:
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(j))) = p + 1
	g = f
	goto d
i:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aa != 10 {
		goto q
	}
	q = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(k)+12))
	x = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	if x&65280 != 0 {
		goto r
	}
s:
	Fn11796(m, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
q:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	goto b
r:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ac + 1
	goto s
}
func Fn5967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, n, o, p, q, r, s, f, t, g, u, v int32
	var w, x, y, z, A, c, B, d, C, h, D, E, F, G, H int32
	var e, I, J int64
	_ = G
	i = m.G0
	b = i - 16
	m.G0 = b
	e = *(*int64)(unsafe.Add(a, uint32(l2)+uint32(_consts[67])))
	if base.B2i32(2 <= e)&base.B2i32(e&1 == 0) == 0 {
		goto d
	}
	n = Fn11256(m, base.I32_wrap_i64(int64(uint64(e)>>1)))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	p = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[66])))
	I = *(*int64)(unsafe.Add(a, uint32(l2)+uint32(_consts[67])))
	q = Fn5527(m, p, b, I)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z)+120)))
	if A != 1 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[68])))
	G = Fn11300(m, F, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
d:
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j)+120)))
	if k != 1 {
		goto g
	}
	Fn9588(m, l2+81952, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
a:
	return
e:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if s == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	g = t - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w)+120)))
	if x != 1 {
		goto h
	}
	Fn9588(m, l2+81952, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if B != 10 {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if h&65280 != 0 {
		goto j
	}
k:
	Fn11796(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
i:
	J = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto b
j:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = D + 1
	goto k
}
func Fn6162(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, c, e, q, r, f, s, t, u, v, w, g, x, y int32
	var d, z, A, B, C, D, E, F, h, i, G, H, j, k, I, l int32
	var J, K, n, L, N, O, P, Q, R int32
	_, _, _ = v, D, Q
	o = m.G0
	b = o - 32
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(p-16)))
	if c == 0 {
		goto c
	}
	t = Fn9569(m, l1, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto b
	}
	v = 25636348
	w = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, _consts[70])) = c
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(g)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+64))
	d = m.T0[y].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = w
	if d != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if N == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	P = *(*int32)(unsafe.Add(a, _consts[69]))
	Q = Fn10001(m, P, 0, 8503445, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
c:
	e = *(*int32)(unsafe.Add(a, _consts[12]))
	if e != 0 {
		goto e
	}
f:
	f = 0
	Fn11869(m, f, 8491073, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
e:
	q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	r = *(*int32)(unsafe.Add(a, _consts[69]))
	if q == r {
		goto b
	}
	goto f
a:
	return
d:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if A&1 == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto h
	}
	i = 0
i:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if G&8 != 0 {
		goto j
	}
	j = 0
k:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(k)+16))
	l = 0
	Fn10032(m, d, k, I, l, h, i, j, l)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[12]))
	if K == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = L | 256
	goto b
g:
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int32)(unsafe.Add(a, _consts[69]))
	D = Fn10001(m, C, 0, 9033158, b+16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn11796(m, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
h:
	i = l0 + 48
	goto i
j:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	j = H
	goto k
}
func Fn6414(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, B, j, e, k, l, f, C, n, g, o, h, p, D, E, F int32
	var q, G, H, d, r, s, t, u, b, v, c, I, w, J, K, x int32
	var y, i, L, z, N int32
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if A != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = j - 72
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k != 0 {
		goto e
	}
f:
	f = 0
	Fn11869(m, f, 8893834, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	n = f
g:
	g = *(*int32)(unsafe.Add(a, uint32(j-44)))
	if g != 0 {
		goto h
	}
	d = n
i:
	if d == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if r == 0 {
		goto j
	}
	s = Fn27955(m, r)
	a = m.M
	t = 0
	if t < s {
		goto k
	}
	u = t
l:
	b = u
m:
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 2 <= uint32(b) {
		goto n
	}
	if b != 0 {
		goto o
	}
	x = 25641172
p:
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 0 {
		goto c
	}
	i = y
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	L = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if L&64 != 0 {
		goto r
	}
	z = 262
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
c:
	return
d:
	Fn9523(m)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		return
	}
a:
	return
e:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l != 0 {
		n = l
		goto g
	}
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	N = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	return
h:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if o != 0 {
		goto t
	}
u:
	p = 0
	Fn11869(m, p, 8893834, p)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
v:
	if uint32(g) <= 3 {
		goto w
	}
	q = h
x:
	G = Fn6401(m, e, q, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = G
	goto i
t:
	h = *(*int32)(unsafe.Add(a, uint32(o)))
	if h != 0 {
		goto v
	}
	goto u
w:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[71]))))
	F = *(*int32)(unsafe.Add(a, uint32(h+E)))
	q = F
	goto x
j:
	b = 0
	goto m
k:
	u = s
	goto l
n:
	c = Fn9499(m, b, 1, 24)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	w = c + 16
	if b != 0 {
		goto y
	}
z:
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(b+w))) = uint8(J)
	i = c
	goto q
y:
	base.MemoryCopy(m, w, v, b)
	goto z
o:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	x = K<<2 + 25641248
	goto p
r:
	z = 6
	goto s
}
func Fn6484(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, i, b, f, j, k, l, n, o, d, p, q, r, g, s, t int32
	var u, c, v, h, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I int64
	_, _, _ = q, t, E
	e = 0
	i = m.G0
	b = i - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	f = 32
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 40
	k = Fn9560(m, j, 8702226, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(d-65) <= 4294967246 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if g == 0 {
		goto c
	}
	if 4294967246 < uint32(g-65) {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[72]))
	t = Fn9980(m, s, 8735332, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
d:
	n = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn6476(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
e:
	p = *(*int32)(unsafe.Add(a, _consts[72]))
	q = Fn9980(m, p, 8735489, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
c:
	c = Fn9485(m, d&120+24)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	h = c + 16
	w = *(*int32)(unsafe.Add(a, uint32(b)+36))
	x = *(*int32)(unsafe.Add(a, uint32(b)+40))
	I = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	y = *(*int32)(unsafe.Add(a, uint32(b)+44))
	z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	A = Fn27350(m, h, w, x, I, y, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		*(*int32)(unsafe.Add(a, uint32(l1))) = c
		G = *(*int32)(unsafe.Add(a, uint32(b)+36))
		H = 0
		*(*uint8)(unsafe.Add(a, uint32(h+G))) = uint8(H)
		goto b
	}
	Fn9438(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[72]))
	E = Fn9980(m, D, 8590594, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6495(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, k, l, n, o, p, q, r, s, d, e, f int32
	var c, t, u, v, w, x, y, z, A int32
	var B int64
	g = m.G0
	b = g - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	i = Fn9560(m, h, 8509548, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if n != 24 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if q != 64 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(d) <= 15 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+40))
	f = d - 16
	c = Fn9485(m, f&-8+24)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	u = *(*int32)(unsafe.Add(a, uint32(b)+44))
	B = int64(*(*uint32)(unsafe.Add(a, uint32(b)+32)))
	v = *(*int32)(unsafe.Add(a, uint32(b)+36))
	w = Fn27337(m, c+16, u, B, v, e+32, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(c+z))) = uint8(A)
b:
	m.G0 = b + 48
	return
a:
	return
c:
	k = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn6476(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
d:
	o = *(*int32)(unsafe.Add(a, _consts[72]))
	Fn9536(m, o, 2, 8748822, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
e:
	r = *(*int32)(unsafe.Add(a, _consts[72]))
	Fn9536(m, r, 3, 8748165, 0)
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
	Fn9438(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn6500(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, c, g, h, i, j, k, l, n, o, p, q, r, b, s, d int32
	var e, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F int64
	f = m.G0
	c = f - 32
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 24
	h = Fn9560(m, g, 8514385, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if l != 64 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if p != 32 {
		goto e
	}
	b = Fn9468(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 412316860416
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	d = *(*int32)(unsafe.Add(a, uint32(c)+24))
	u = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	w = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	x = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	y = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	z = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	e = *(*int32)(unsafe.Add(a, uint32(c)+28))
	C = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	D = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = D
	E = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	F = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(t)
b:
	m.G0 = c + 32
	return
a:
	return
c:
	j = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn6476(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
d:
	n = *(*int32)(unsafe.Add(a, _consts[72]))
	Fn9536(m, n, 1, 8747444, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
e:
	q = *(*int32)(unsafe.Add(a, _consts[72]))
	Fn9536(m, q, 2, 8747713, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6571(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var cJ, c, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var cY, cZ, ax, bd, b, ay, e, d, c0, c1, X, c2, c3, be, bf, c4 int32
	var Y, G, Z, az, bg, bh, c5, aA, aa, aB, aC, c6, bi, ab, bj, aD int32
	var i, j, bk, bl, c7, c8, bm, bn, c9, da, bo, bp, H, db, dc, bq int32
	var I, ac, J, aE, ad, br, bs, dd, aF, ae, aG, aH, de, bt, af, bu int32
	var aI, k, l, bv, df, bw, bx, dg, dh, by, di, bz, bA, K, dj, dk int32
	var bB, L, ag, N, aJ, ah, bC, bD, dl, aK, ai, aL, aM, dm, bE, aj int32
	var bF, aN, n, o, bG, dn, bH, bI, do, dp, bJ, dq, bK, bL, O, dr int32
	var ds, bM, P, ak, Q, aO, al, bN, bO, dt, aP, am, aQ, aR, du, bP int32
	var an, bQ, aS, p, q, bR, dv, bS, bT, dw, dx, bU, dy, bV, bW, aT int32
	var aU, bX, bY, aV, r, ao, s, dz, dA, dB, bZ, b0, b1, t, aW, u int32
	var ap, dC, dD, dE, b2, b3, b4, v, aX, w, aq, dF, dG, dH, b5, b6 int32
	var b7, x, aY, y, ar, dI, dJ, dK, b8, b9, ca, z, aZ, A, as, dL int32
	var dM, dN, cb, cc, cd, B, a0, C, at, dO, dP, dQ, ce, cf, cg, R int32
	var ch, S, ci, dR, cj, a1, au, ck, g, h, dS, dT, f, a2, cl, D int32
	var av, a3, cm, cn, co, a4, cp, cq, cr, cs, T, U, ct, cu, a5, a6 int32
	var cv, dU, a7, cw, cx, cy, a8, cz, E, F, cA, dV, cB, cC, dW, dX int32
	var cD, dY, cE, cF, aw, a9, cG, ba, bb, cH, dZ, bc, d0, d1, d2, V int32
	var W, d3, cI, d4 int32
	var d5, d6 int64
	_, _, _, _, _, _, _, _ = dB, dE, dH, dK, dN, dQ, dR, d1
	cJ = m.G0
	c = cJ - 112
	m.G0 = c
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 96
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 100
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 104
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 108
	cL = Fn9560(m, cK, 8514385, c)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if cL == -1 {
		goto m
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if cP != 16 {
		goto n
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c)+108))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+104))
	cU = Fn27479(m, c+80, cS, cT)
	a = m.M
	if cU != 0 {
		goto o
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+100))
	cY = *(*int32)(unsafe.Add(a, _consts[73]))
	m.T0[cY].(func(*base.Module, int32, int32, int32))(m, c - -64, c+80, cX)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	ax = c + 16
	bd = -64
	b = c - bd
	ay = 0
	e = m.G0
	d = e + bd
	d5 = *(*int64)(unsafe.Add(a, uint32(b)))
	d6 = int64(*(*uint32)(unsafe.Add(a, uint32(b+8))))
	if d5|(d6^4294901760) != 0 {
		goto p
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	Y = c4
	G = ay
	Z = d
	az = 1
q:
	bg = 10
	bh = base.I32_div_u_s(Y, bg)
	c5 = Y - bh*bg | 48
	*(*uint8)(unsafe.Add(a, uint32(G+(e+-4)))) = uint8(c5)
	aA = 1
	aa = G + aA
	if 9 < uint32(Y) {
		Y = bh
		G = aa
		Z = Z + aA
		az = az + aA
		goto q
	}
	if 2147483646 < uint32(G) {
		H = d
		goto d
	}
	if (Z+1)&3 != 0 {
		goto r
	}
	bj = aa
	aD = d
s:
	if uint32(G) < 3 {
		H = aD
		goto d
	}
	i = bj + d + 56
	j = aD
t:
	bk = 3
	bl = j + bk
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(c7)
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(i+bk))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(c8)
	bm = 1
	bn = 2
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(i+bn))))
	*(*uint8)(unsafe.Add(a, uint32(j+bm))) = uint8(c9)
	da = int32(*(*uint8)(unsafe.Add(a, uint32(i+bm))))
	*(*uint8)(unsafe.Add(a, uint32(j+bn))) = uint8(da)
	bo = 4
	bp = j + bo
	if bl != Z {
		i = i - bo
		j = bp
		goto t
	}
	H = bp
d:
	db = 46
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(db)
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(b+13))))
	bq = 1
	I = H + bq
	ac = dc
	J = 0
	aE = bq
	ad = I
u:
	br = 10
	bs = base.I32_div_u_s(ac, br)
	dd = ac - bs*br | 48
	*(*uint8)(unsafe.Add(a, uint32(J+(e+-4)))) = uint8(dd)
	aF = 1
	ae = J + aF
	if 9 < uint32(ac) {
		ac = bs
		J = ae
		aE = aE + aF
		ad = ad + aF
		goto u
	}
	if 2147483646 < uint32(J) {
		K = I
		goto e
	}
	if (ad-H)&3 != 0 {
		goto v
	}
	bu = ae
	aI = I
w:
	if uint32(J) < 3 {
		K = aI
		goto e
	}
	k = bu + d + 56
	l = aI
x:
	bv = 3
	df = int32(*(*uint8)(unsafe.Add(a, uint32(k+bv))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(df)
	bw = 1
	bx = 2
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(k+bx))))
	*(*uint8)(unsafe.Add(a, uint32(l+bw))) = uint8(dg)
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(k+bw))))
	*(*uint8)(unsafe.Add(a, uint32(l+bx))) = uint8(dh)
	by = l + bv
	di = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(by))) = uint8(di)
	bz = 4
	bA = l + bz
	if by != ad {
		k = k - bz
		l = bA
		goto x
	}
	K = bA
e:
	dj = 46
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(dj)
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(b+14))))
	bB = 1
	L = K + bB
	ag = dk
	N = 0
	aJ = bB
	ah = L
y:
	bC = 10
	bD = base.I32_div_u_s(ag, bC)
	dl = ag - bD*bC | 48
	*(*uint8)(unsafe.Add(a, uint32(N+(e+-4)))) = uint8(dl)
	aK = 1
	ai = N + aK
	if 9 < uint32(ag) {
		ag = bD
		N = ai
		aJ = aJ + aK
		ah = ah + aK
		goto y
	}
	if 2147483646 < uint32(N) {
		O = L
		goto f
	}
	if (ah-K)&3 != 0 {
		goto z
	}
	bF = ai
	aN = L
A:
	if uint32(N) < 3 {
		O = aN
		goto f
	}
	n = bF + d + 56
	o = aN
B:
	bG = 3
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(n+bG))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(dn)
	bH = 1
	bI = 2
	do = int32(*(*uint8)(unsafe.Add(a, uint32(n+bI))))
	*(*uint8)(unsafe.Add(a, uint32(o+bH))) = uint8(do)
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(n+bH))))
	*(*uint8)(unsafe.Add(a, uint32(o+bI))) = uint8(dp)
	bJ = o + bG
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint8)(unsafe.Add(a, uint32(bJ))) = uint8(dq)
	bK = 4
	bL = o + bK
	if bJ != ah {
		n = n - bK
		o = bL
		goto B
	}
	O = bL
f:
	dr = 46
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(dr)
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(b+15))))
	bM = 1
	P = O + bM
	ak = ds
	Q = 0
	aO = bM
	al = P
C:
	bN = 10
	bO = base.I32_div_u_s(ak, bN)
	dt = ak - bO*bN | 48
	*(*uint8)(unsafe.Add(a, uint32(Q+(e+-4)))) = uint8(dt)
	aP = 1
	am = Q + aP
	if 9 < uint32(ak) {
		ak = bO
		Q = am
		aO = aO + aP
		al = al + aP
		goto C
	}
	if 2147483646 < uint32(Q) {
		aT = P
		goto g
	}
	if (al-O)&3 != 0 {
		goto D
	}
	bQ = am
	aS = P
E:
	if uint32(Q) < 3 {
		aT = aS
		goto g
	}
	p = bQ + d + 56
	q = aS
F:
	bR = 3
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(p+bR))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(dv)
	bS = 1
	bT = 2
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(p+bT))))
	*(*uint8)(unsafe.Add(a, uint32(q+bS))) = uint8(dw)
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(p+bS))))
	*(*uint8)(unsafe.Add(a, uint32(q+bT))) = uint8(dx)
	bU = q + bR
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(bU))) = uint8(dy)
	bV = 4
	bW = q + bV
	if al != bU {
		p = p - bV
		q = bW
		goto F
	}
	aT = bW
g:
	aU = aT - d
	if uint32(aU) < 46 {
		goto G
	}
	bc = 0
h:
	if bc == 0 {
		goto H
	}
	V = Fn27955(m, c+16)
	a = m.M
	W = Fn9485(m, V&-8+24)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(W))) = 94489280513
	cI = W + 16
	if V != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = W
	d4 = 0
	*(*uint8)(unsafe.Add(a, uint32(V+cI))) = uint8(d4)
b:
	m.G0 = c + 112
	return
a:
	return
m:
	cN = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn6476(m, cN)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto b
n:
	cQ = *(*int32)(unsafe.Add(a, _consts[72]))
	Fn9536(m, cQ, 2, 8746647, 0)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto b
o:
	cV = *(*int32)(unsafe.Add(a, _consts[72]))
	Fn9536(m, cV, 1, 8510771, 0)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto b
i:
	if bb != 0 {
		goto K
	}
L:
	dZ = 0
	*(*uint8)(unsafe.Add(a, uint32(ax+cH))) = uint8(dZ)
	bc = ax
	goto h
G:
	bb = aU + 1
	cH = aU
	goto i
j:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	if dz|dA != 0 {
		goto M
	}
	if ao < 0 {
		goto N
	}
	b1 = ao
O:
	t = s
	aW = aV
	u = r + 1
	ap = b1
P:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	if dC|dD != 0 {
		goto Q
	}
	if ap < 0 {
		goto R
	}
	b4 = ap
S:
	v = t
	aX = aW
	w = u + 1
	aq = b4
T:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(b+9))))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if dF|dG != 0 {
		goto U
	}
	if aq < 0 {
		goto V
	}
	b7 = aq
W:
	x = v
	aY = aX
	y = w + 1
	ar = b7
X:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(b+11))))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(b+10))))
	if dI|dJ != 0 {
		goto Y
	}
	if ar < 0 {
		goto Z
	}
	ca = ar
aa:
	z = x
	aZ = aY
	A = y + 1
	as = ca
ab:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(b+13))))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	if dL|dM != 0 {
		goto ac
	}
	if as < 0 {
		goto ad
	}
	cd = as
ae:
	B = z
	a0 = aZ
	C = A + 1
	at = cd
af:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(b+15))))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(b+14))))
	if dO|dP != 0 {
		goto ag
	}
	if at < 0 {
		goto ah
	}
	cg = at
ai:
	R = B
	ch = a0
	S = C + 1
	ci = cg
aj:
	dR = base.B2i32(uint32(R) < uint32(S))
	if uint32(R) < uint32(S) {
		goto ak
	}
	cj = ch
al:
	if uint32(R) < uint32(S) {
		goto am
	}
	a1 = R
an:
	if uint32(a1) < 2 {
		goto ao
	}
	au = cj
ap:
	ck = au + a1
	g = d
	h = ay
aq:
	if au == h {
		goto ar
	}
	if h == 0 {
		f = g
		goto k
	}
	if base.B2i32(h == ck)&base.B2i32(0 <= au) != 0 {
		f = g
		goto k
	}
	dT = 58
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(dT)
	f = g + 1
k:
	a2 = 1
	cl = b + h<<(uint(a2)%32)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(cl+a2))))
	a3 = av & 15
	if uint32(a3) < 10 {
		goto as
	}
	cm = a3 + 87
at:
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(cm)
	if uint32(av|D<<8) < 16 {
		T = a2
		U = f
		goto c
	}
	cn = int32(uint32(av) >> 4)
	if uint32(av) < 160 {
		goto au
	}
	co = cn + 87
av:
	*(*uint8)(unsafe.Add(a, uint32(d)+61)) = uint8(co)
	if D == 0 {
		goto aw
	}
	a4 = D & 15
	if uint32(a4) < 10 {
		goto ax
	}
	cp = a4 + 87
ay:
	*(*uint8)(unsafe.Add(a, uint32(d)+62)) = uint8(cp)
	if uint32(D) < 16 {
		goto az
	}
	cq = 4
	cr = int32(uint32(D) >> (uint(cq) % 32))
	if uint32(D) < 160 {
		goto aA
	}
	cs = cr + 87
aB:
	*(*uint8)(unsafe.Add(a, uint32(d)+63)) = uint8(cs)
	T = cq
	U = f + 3
c:
	ct = U - f
	cu = (ct + 1) & 3
	if cu != 0 {
		goto aC
	}
	a8 = f
	cz = T
aD:
	if uint32(ct) < 3 {
		aw = a8
		a9 = h
		goto l
	}
	E = a8
	F = cz + (e + -8)
aE:
	cA = 3
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(F+cA))))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(dV)
	cB = 1
	cC = 2
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(F+cC))))
	*(*uint8)(unsafe.Add(a, uint32(E+cB))) = uint8(dW)
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(F+cB))))
	*(*uint8)(unsafe.Add(a, uint32(E+cC))) = uint8(dX)
	cD = E + cA
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint8)(unsafe.Add(a, uint32(cD))) = uint8(dY)
	cE = 4
	cF = E + cE
	if cD != U {
		E = cF
		F = F - cE
		goto aE
	}
	aw = cF
	a9 = h
l:
	cG = a9 + 1
	if cG < 8 {
		g = aw
		h = cG
		goto aq
	}
	ba = aw - d
	if uint32(ba) < 46 {
		bb = ba
		cH = ba
		goto i
	}
	bc = 0
	goto h
aF:
	if X != 0 {
		goto aG
	}
	bX = 2
aH:
	bY = 0
	aV = -1
	r = bX
	ao = base.B2i32(X != bY)
	s = bY
	goto j
p:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	X = c0 | c1
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	if c2|c3 == 0 {
		goto aF
	}
	be = -1
	if X != 0 {
		goto aI
	}
	bf = 0
aJ:
	aV = bf
	r = ay
	ao = be
	s = base.B2i32(X == 0)
	goto j
aI:
	bf = be
	goto aJ
r:
	aB = 0
	aC = e + -5
aK:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(aa+aC))))
	*(*uint8)(unsafe.Add(a, uint32(aB+d))) = uint8(c6)
	bi = 1
	ab = aB + bi
	if az&3 != ab {
		aB = ab
		aC = aC - bi
		goto aK
	}
	bj = aa - ab
	aD = ab + d
	goto s
v:
	aG = 0
	aH = e + -5
aL:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(ae+aH))))
	*(*uint8)(unsafe.Add(a, uint32(aG+I))) = uint8(de)
	bt = 1
	af = aG + bt
	if aE&3 != af {
		aG = af
		aH = aH - bt
		goto aL
	}
	bu = ae - af
	aI = af + I
	goto w
z:
	aL = 0
	aM = e + -5
aM:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(ai+aM))))
	*(*uint8)(unsafe.Add(a, uint32(aL+L))) = uint8(dm)
	bE = 1
	aj = aL + bE
	if aJ&3 != aj {
		aL = aj
		aM = aM - bE
		goto aM
	}
	bF = ai - aj
	aN = aj + L
	goto A
D:
	aQ = 0
	aR = e + -5
aN:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(am+aR))))
	*(*uint8)(unsafe.Add(a, uint32(aQ+P))) = uint8(du)
	bP = 1
	an = aQ + bP
	if aO&3 != an {
		aQ = an
		aR = aR - bP
		goto aN
	}
	bQ = am - an
	aS = an + P
	goto E
aG:
	bX = 1
	goto aH
M:
	dB = base.B2i32(uint32(s) < uint32(r))
	if uint32(s) < uint32(r) {
		goto aO
	}
	bZ = s
aP:
	if uint32(s) < uint32(r) {
		goto aQ
	}
	b0 = aV
aR:
	t = bZ
	aW = b0
	u = 0
	ap = -1
	goto P
aO:
	bZ = r
	goto aP
aQ:
	b0 = ao
	goto aR
N:
	b1 = 2
	goto O
Q:
	dE = base.B2i32(uint32(t) < uint32(u))
	if uint32(t) < uint32(u) {
		goto aS
	}
	b2 = t
aT:
	if uint32(t) < uint32(u) {
		goto aU
	}
	b3 = aW
aV:
	v = b2
	aX = b3
	w = 0
	aq = -1
	goto T
aS:
	b2 = u
	goto aT
aU:
	b3 = ap
	goto aV
R:
	b4 = 3
	goto S
U:
	dH = base.B2i32(uint32(v) < uint32(w))
	if uint32(v) < uint32(w) {
		goto aW
	}
	b5 = v
aX:
	if uint32(v) < uint32(w) {
		goto aY
	}
	b6 = aX
aZ:
	x = b5
	aY = b6
	y = 0
	ar = -1
	goto X
aW:
	b5 = w
	goto aX
aY:
	b6 = aq
	goto aZ
V:
	b7 = 4
	goto W
Y:
	dK = base.B2i32(uint32(x) < uint32(y))
	if uint32(x) < uint32(y) {
		goto a0
	}
	b8 = x
a1:
	if uint32(x) < uint32(y) {
		goto a2
	}
	b9 = aY
a3:
	z = b8
	aZ = b9
	A = 0
	as = -1
	goto ab
a0:
	b8 = y
	goto a1
a2:
	b9 = ar
	goto a3
Z:
	ca = 5
	goto aa
ac:
	dN = base.B2i32(uint32(z) < uint32(A))
	if uint32(z) < uint32(A) {
		goto a4
	}
	cb = z
a5:
	if uint32(z) < uint32(A) {
		goto a6
	}
	cc = aZ
a7:
	B = cb
	a0 = cc
	C = 0
	at = -1
	goto af
a4:
	cb = A
	goto a5
a6:
	cc = as
	goto a7
ad:
	cd = 6
	goto ae
ag:
	dQ = base.B2i32(uint32(B) < uint32(C))
	if uint32(B) < uint32(C) {
		goto a8
	}
	ce = B
a9:
	if uint32(B) < uint32(C) {
		goto ba
	}
	cf = a0
bb:
	R = ce
	ch = cf
	S = 0
	ci = -1
	goto aj
a8:
	ce = C
	goto a9
ba:
	cf = at
	goto bb
ah:
	cg = 7
	goto ai
ak:
	cj = ci
	goto al
am:
	a1 = S
	goto an
ao:
	au = -1
	goto ap
ar:
	dS = 14906
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(dS)
	aw = g + 2
	a9 = ck - 1
	goto l
as:
	cm = a3 | 48
	goto at
au:
	co = cn | 48
	goto av
aw:
	T = 2
	U = f + 1
	goto c
ax:
	cp = a4 | 48
	goto ay
az:
	T = 3
	U = f + 2
	goto c
aA:
	cs = cr | 48
	goto aB
aC:
	a5 = f
	a6 = T
	cv = cu
bc:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(a6+(e+-5)))))
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(dU)
	a7 = 1
	cw = a5 + a7
	cx = a6 - a7
	cy = cv - a7
	if cy != 0 {
		a5 = cw
		a6 = cx
		cv = cy
		goto bc
	}
	a8 = cw
	cz = cx
	goto aD
K:
	base.MemoryCopy(m, ax, d, bb)
	goto L
H:
	d0 = *(*int32)(unsafe.Add(a, _consts[72]))
	d1 = Fn9980(m, d0, 8590594, 0)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	goto b
I:
	base.MemoryCopy(m, cI, c+16, V)
	goto J
}
func Fn6572(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var cJ, c, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var cY, cZ, ax, bd, b, ay, e, d, c0, c1, X, c2, c3, be, bf, c4 int32
	var Y, G, Z, az, bg, bh, c5, aA, aa, aB, aC, c6, bi, ab, bj, aD int32
	var i, j, bk, bl, c7, c8, bm, bn, c9, da, bo, bp, H, db, dc, bq int32
	var I, ac, J, aE, ad, br, bs, dd, aF, ae, aG, aH, de, bt, af, bu int32
	var aI, k, l, bv, df, bw, bx, dg, dh, by, di, bz, bA, K, dj, dk int32
	var bB, L, ag, N, aJ, ah, bC, bD, dl, aK, ai, aL, aM, dm, bE, aj int32
	var bF, aN, n, o, bG, dn, bH, bI, do, dp, bJ, dq, bK, bL, O, dr int32
	var ds, bM, P, ak, Q, aO, al, bN, bO, dt, aP, am, aQ, aR, du, bP int32
	var an, bQ, aS, p, q, bR, dv, bS, bT, dw, dx, bU, dy, bV, bW, aT int32
	var aU, bX, bY, aV, r, ao, s, dz, dA, dB, bZ, b0, b1, t, aW, u int32
	var ap, dC, dD, dE, b2, b3, b4, v, aX, w, aq, dF, dG, dH, b5, b6 int32
	var b7, x, aY, y, ar, dI, dJ, dK, b8, b9, ca, z, aZ, A, as, dL int32
	var dM, dN, cb, cc, cd, B, a0, C, at, dO, dP, dQ, ce, cf, cg, R int32
	var ch, S, ci, dR, cj, a1, au, ck, g, h, dS, dT, f, a2, cl, D int32
	var av, a3, cm, cn, co, a4, cp, cq, cr, cs, T, U, ct, cu, a5, a6 int32
	var cv, dU, a7, cw, cx, cy, a8, cz, E, F, cA, dV, cB, cC, dW, dX int32
	var cD, dY, cE, cF, aw, a9, cG, ba, bb, cH, dZ, bc, d0, d1, d2, V int32
	var W, d3, cI, d4 int32
	var d5, d6 int64
	_, _, _, _, _, _, _, _ = dB, dE, dH, dK, dN, dQ, dR, d1
	cJ = m.G0
	c = cJ - 112
	m.G0 = c
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 96
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 100
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 104
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 108
	cL = Fn9560(m, cK, 8514385, c)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if cL == -1 {
		goto m
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if cP != 16 {
		goto n
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c)+108))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+104))
	cU = Fn27479(m, c+80, cS, cT)
	a = m.M
	if cU != 0 {
		goto o
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+100))
	cY = *(*int32)(unsafe.Add(a, _consts[74]))
	m.T0[cY].(func(*base.Module, int32, int32, int32))(m, c - -64, c+80, cX)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	ax = c + 16
	bd = -64
	b = c - bd
	ay = 0
	e = m.G0
	d = e + bd
	d5 = *(*int64)(unsafe.Add(a, uint32(b)))
	d6 = int64(*(*uint32)(unsafe.Add(a, uint32(b+8))))
	if d5|(d6^4294901760) != 0 {
		goto p
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	Y = c4
	G = ay
	Z = d
	az = 1
q:
	bg = 10
	bh = base.I32_div_u_s(Y, bg)
	c5 = Y - bh*bg | 48
	*(*uint8)(unsafe.Add(a, uint32(G+(e+-4)))) = uint8(c5)
	aA = 1
	aa = G + aA
	if 9 < uint32(Y) {
		Y = bh
		G = aa
		Z = Z + aA
		az = az + aA
		goto q
	}
	if 2147483646 < uint32(G) {
		H = d
		goto d
	}
	if (Z+1)&3 != 0 {
		goto r
	}
	bj = aa
	aD = d
s:
	if uint32(G) < 3 {
		H = aD
		goto d
	}
	i = bj + d + 56
	j = aD
t:
	bk = 3
	bl = j + bk
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(c7)
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(i+bk))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(c8)
	bm = 1
	bn = 2
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(i+bn))))
	*(*uint8)(unsafe.Add(a, uint32(j+bm))) = uint8(c9)
	da = int32(*(*uint8)(unsafe.Add(a, uint32(i+bm))))
	*(*uint8)(unsafe.Add(a, uint32(j+bn))) = uint8(da)
	bo = 4
	bp = j + bo
	if bl != Z {
		i = i - bo
		j = bp
		goto t
	}
	H = bp
d:
	db = 46
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(db)
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(b+13))))
	bq = 1
	I = H + bq
	ac = dc
	J = 0
	aE = bq
	ad = I
u:
	br = 10
	bs = base.I32_div_u_s(ac, br)
	dd = ac - bs*br | 48
	*(*uint8)(unsafe.Add(a, uint32(J+(e+-4)))) = uint8(dd)
	aF = 1
	ae = J + aF
	if 9 < uint32(ac) {
		ac = bs
		J = ae
		aE = aE + aF
		ad = ad + aF
		goto u
	}
	if 2147483646 < uint32(J) {
		K = I
		goto e
	}
	if (ad-H)&3 != 0 {
		goto v
	}
	bu = ae
	aI = I
w:
	if uint32(J) < 3 {
		K = aI
		goto e
	}
	k = bu + d + 56
	l = aI
x:
	bv = 3
	df = int32(*(*uint8)(unsafe.Add(a, uint32(k+bv))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(df)
	bw = 1
	bx = 2
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(k+bx))))
	*(*uint8)(unsafe.Add(a, uint32(l+bw))) = uint8(dg)
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(k+bw))))
	*(*uint8)(unsafe.Add(a, uint32(l+bx))) = uint8(dh)
	by = l + bv
	di = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(by))) = uint8(di)
	bz = 4
	bA = l + bz
	if by != ad {
		k = k - bz
		l = bA
		goto x
	}
	K = bA
e:
	dj = 46
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(dj)
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(b+14))))
	bB = 1
	L = K + bB
	ag = dk
	N = 0
	aJ = bB
	ah = L
y:
	bC = 10
	bD = base.I32_div_u_s(ag, bC)
	dl = ag - bD*bC | 48
	*(*uint8)(unsafe.Add(a, uint32(N+(e+-4)))) = uint8(dl)
	aK = 1
	ai = N + aK
	if 9 < uint32(ag) {
		ag = bD
		N = ai
		aJ = aJ + aK
		ah = ah + aK
		goto y
	}
	if 2147483646 < uint32(N) {
		O = L
		goto f
	}
	if (ah-K)&3 != 0 {
		goto z
	}
	bF = ai
	aN = L
A:
	if uint32(N) < 3 {
		O = aN
		goto f
	}
	n = bF + d + 56
	o = aN
B:
	bG = 3
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(n+bG))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(dn)
	bH = 1
	bI = 2
	do = int32(*(*uint8)(unsafe.Add(a, uint32(n+bI))))
	*(*uint8)(unsafe.Add(a, uint32(o+bH))) = uint8(do)
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(n+bH))))
	*(*uint8)(unsafe.Add(a, uint32(o+bI))) = uint8(dp)
	bJ = o + bG
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint8)(unsafe.Add(a, uint32(bJ))) = uint8(dq)
	bK = 4
	bL = o + bK
	if bJ != ah {
		n = n - bK
		o = bL
		goto B
	}
	O = bL
f:
	dr = 46
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(dr)
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(b+15))))
	bM = 1
	P = O + bM
	ak = ds
	Q = 0
	aO = bM
	al = P
C:
	bN = 10
	bO = base.I32_div_u_s(ak, bN)
	dt = ak - bO*bN | 48
	*(*uint8)(unsafe.Add(a, uint32(Q+(e+-4)))) = uint8(dt)
	aP = 1
	am = Q + aP
	if 9 < uint32(ak) {
		ak = bO
		Q = am
		aO = aO + aP
		al = al + aP
		goto C
	}
	if 2147483646 < uint32(Q) {
		aT = P
		goto g
	}
	if (al-O)&3 != 0 {
		goto D
	}
	bQ = am
	aS = P
E:
	if uint32(Q) < 3 {
		aT = aS
		goto g
	}
	p = bQ + d + 56
	q = aS
F:
	bR = 3
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(p+bR))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(dv)
	bS = 1
	bT = 2
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(p+bT))))
	*(*uint8)(unsafe.Add(a, uint32(q+bS))) = uint8(dw)
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(p+bS))))
	*(*uint8)(unsafe.Add(a, uint32(q+bT))) = uint8(dx)
	bU = q + bR
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(bU))) = uint8(dy)
	bV = 4
	bW = q + bV
	if al != bU {
		p = p - bV
		q = bW
		goto F
	}
	aT = bW
g:
	aU = aT - d
	if uint32(aU) < 46 {
		goto G
	}
	bc = 0
h:
	if bc == 0 {
		goto H
	}
	V = Fn27955(m, c+16)
	a = m.M
	W = Fn9485(m, V&-8+24)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(W))) = 94489280513
	cI = W + 16
	if V != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = W
	d4 = 0
	*(*uint8)(unsafe.Add(a, uint32(V+cI))) = uint8(d4)
b:
	m.G0 = c + 112
	return
a:
	return
m:
	cN = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn6476(m, cN)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto b
n:
	cQ = *(*int32)(unsafe.Add(a, _consts[72]))
	Fn9536(m, cQ, 2, 8746647, 0)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto b
o:
	cV = *(*int32)(unsafe.Add(a, _consts[72]))
	Fn9536(m, cV, 1, 8510771, 0)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto b
i:
	if bb != 0 {
		goto K
	}
L:
	dZ = 0
	*(*uint8)(unsafe.Add(a, uint32(ax+cH))) = uint8(dZ)
	bc = ax
	goto h
G:
	bb = aU + 1
	cH = aU
	goto i
j:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	if dz|dA != 0 {
		goto M
	}
	if ao < 0 {
		goto N
	}
	b1 = ao
O:
	t = s
	aW = aV
	u = r + 1
	ap = b1
P:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	if dC|dD != 0 {
		goto Q
	}
	if ap < 0 {
		goto R
	}
	b4 = ap
S:
	v = t
	aX = aW
	w = u + 1
	aq = b4
T:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(b+9))))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if dF|dG != 0 {
		goto U
	}
	if aq < 0 {
		goto V
	}
	b7 = aq
W:
	x = v
	aY = aX
	y = w + 1
	ar = b7
X:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(b+11))))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(b+10))))
	if dI|dJ != 0 {
		goto Y
	}
	if ar < 0 {
		goto Z
	}
	ca = ar
aa:
	z = x
	aZ = aY
	A = y + 1
	as = ca
ab:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(b+13))))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	if dL|dM != 0 {
		goto ac
	}
	if as < 0 {
		goto ad
	}
	cd = as
ae:
	B = z
	a0 = aZ
	C = A + 1
	at = cd
af:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(b+15))))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(b+14))))
	if dO|dP != 0 {
		goto ag
	}
	if at < 0 {
		goto ah
	}
	cg = at
ai:
	R = B
	ch = a0
	S = C + 1
	ci = cg
aj:
	dR = base.B2i32(uint32(R) < uint32(S))
	if uint32(R) < uint32(S) {
		goto ak
	}
	cj = ch
al:
	if uint32(R) < uint32(S) {
		goto am
	}
	a1 = R
an:
	if uint32(a1) < 2 {
		goto ao
	}
	au = cj
ap:
	ck = au + a1
	g = d
	h = ay
aq:
	if au == h {
		goto ar
	}
	if h == 0 {
		f = g
		goto k
	}
	if base.B2i32(h == ck)&base.B2i32(0 <= au) != 0 {
		f = g
		goto k
	}
	dT = 58
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(dT)
	f = g + 1
k:
	a2 = 1
	cl = b + h<<(uint(a2)%32)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(cl+a2))))
	a3 = av & 15
	if uint32(a3) < 10 {
		goto as
	}
	cm = a3 + 87
at:
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(cm)
	if uint32(av|D<<8) < 16 {
		T = a2
		U = f
		goto c
	}
	cn = int32(uint32(av) >> 4)
	if uint32(av) < 160 {
		goto au
	}
	co = cn + 87
av:
	*(*uint8)(unsafe.Add(a, uint32(d)+61)) = uint8(co)
	if D == 0 {
		goto aw
	}
	a4 = D & 15
	if uint32(a4) < 10 {
		goto ax
	}
	cp = a4 + 87
ay:
	*(*uint8)(unsafe.Add(a, uint32(d)+62)) = uint8(cp)
	if uint32(D) < 16 {
		goto az
	}
	cq = 4
	cr = int32(uint32(D) >> (uint(cq) % 32))
	if uint32(D) < 160 {
		goto aA
	}
	cs = cr + 87
aB:
	*(*uint8)(unsafe.Add(a, uint32(d)+63)) = uint8(cs)
	T = cq
	U = f + 3
c:
	ct = U - f
	cu = (ct + 1) & 3
	if cu != 0 {
		goto aC
	}
	a8 = f
	cz = T
aD:
	if uint32(ct) < 3 {
		aw = a8
		a9 = h
		goto l
	}
	E = a8
	F = cz + (e + -8)
aE:
	cA = 3
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(F+cA))))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(dV)
	cB = 1
	cC = 2
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(F+cC))))
	*(*uint8)(unsafe.Add(a, uint32(E+cB))) = uint8(dW)
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(F+cB))))
	*(*uint8)(unsafe.Add(a, uint32(E+cC))) = uint8(dX)
	cD = E + cA
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint8)(unsafe.Add(a, uint32(cD))) = uint8(dY)
	cE = 4
	cF = E + cE
	if cD != U {
		E = cF
		F = F - cE
		goto aE
	}
	aw = cF
	a9 = h
l:
	cG = a9 + 1
	if cG < 8 {
		g = aw
		h = cG
		goto aq
	}
	ba = aw - d
	if uint32(ba) < 46 {
		bb = ba
		cH = ba
		goto i
	}
	bc = 0
	goto h
aF:
	if X != 0 {
		goto aG
	}
	bX = 2
aH:
	bY = 0
	aV = -1
	r = bX
	ao = base.B2i32(X != bY)
	s = bY
	goto j
p:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	X = c0 | c1
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	if c2|c3 == 0 {
		goto aF
	}
	be = -1
	if X != 0 {
		goto aI
	}
	bf = 0
aJ:
	aV = bf
	r = ay
	ao = be
	s = base.B2i32(X == 0)
	goto j
aI:
	bf = be
	goto aJ
r:
	aB = 0
	aC = e + -5
aK:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(aa+aC))))
	*(*uint8)(unsafe.Add(a, uint32(aB+d))) = uint8(c6)
	bi = 1
	ab = aB + bi
	if az&3 != ab {
		aB = ab
		aC = aC - bi
		goto aK
	}
	bj = aa - ab
	aD = ab + d
	goto s
v:
	aG = 0
	aH = e + -5
aL:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(ae+aH))))
	*(*uint8)(unsafe.Add(a, uint32(aG+I))) = uint8(de)
	bt = 1
	af = aG + bt
	if aE&3 != af {
		aG = af
		aH = aH - bt
		goto aL
	}
	bu = ae - af
	aI = af + I
	goto w
z:
	aL = 0
	aM = e + -5
aM:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(ai+aM))))
	*(*uint8)(unsafe.Add(a, uint32(aL+L))) = uint8(dm)
	bE = 1
	aj = aL + bE
	if aJ&3 != aj {
		aL = aj
		aM = aM - bE
		goto aM
	}
	bF = ai - aj
	aN = aj + L
	goto A
D:
	aQ = 0
	aR = e + -5
aN:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(am+aR))))
	*(*uint8)(unsafe.Add(a, uint32(aQ+P))) = uint8(du)
	bP = 1
	an = aQ + bP
	if aO&3 != an {
		aQ = an
		aR = aR - bP
		goto aN
	}
	bQ = am - an
	aS = an + P
	goto E
aG:
	bX = 1
	goto aH
M:
	dB = base.B2i32(uint32(s) < uint32(r))
	if uint32(s) < uint32(r) {
		goto aO
	}
	bZ = s
aP:
	if uint32(s) < uint32(r) {
		goto aQ
	}
	b0 = aV
aR:
	t = bZ
	aW = b0
	u = 0
	ap = -1
	goto P
aO:
	bZ = r
	goto aP
aQ:
	b0 = ao
	goto aR
N:
	b1 = 2
	goto O
Q:
	dE = base.B2i32(uint32(t) < uint32(u))
	if uint32(t) < uint32(u) {
		goto aS
	}
	b2 = t
aT:
	if uint32(t) < uint32(u) {
		goto aU
	}
	b3 = aW
aV:
	v = b2
	aX = b3
	w = 0
	aq = -1
	goto T
aS:
	b2 = u
	goto aT
aU:
	b3 = ap
	goto aV
R:
	b4 = 3
	goto S
U:
	dH = base.B2i32(uint32(v) < uint32(w))
	if uint32(v) < uint32(w) {
		goto aW
	}
	b5 = v
aX:
	if uint32(v) < uint32(w) {
		goto aY
	}
	b6 = aX
aZ:
	x = b5
	aY = b6
	y = 0
	ar = -1
	goto X
aW:
	b5 = w
	goto aX
aY:
	b6 = aq
	goto aZ
V:
	b7 = 4
	goto W
Y:
	dK = base.B2i32(uint32(x) < uint32(y))
	if uint32(x) < uint32(y) {
		goto a0
	}
	b8 = x
a1:
	if uint32(x) < uint32(y) {
		goto a2
	}
	b9 = aY
a3:
	z = b8
	aZ = b9
	A = 0
	as = -1
	goto ab
a0:
	b8 = y
	goto a1
a2:
	b9 = ar
	goto a3
Z:
	ca = 5
	goto aa
ac:
	dN = base.B2i32(uint32(z) < uint32(A))
	if uint32(z) < uint32(A) {
		goto a4
	}
	cb = z
a5:
	if uint32(z) < uint32(A) {
		goto a6
	}
	cc = aZ
a7:
	B = cb
	a0 = cc
	C = 0
	at = -1
	goto af
a4:
	cb = A
	goto a5
a6:
	cc = as
	goto a7
ad:
	cd = 6
	goto ae
ag:
	dQ = base.B2i32(uint32(B) < uint32(C))
	if uint32(B) < uint32(C) {
		goto a8
	}
	ce = B
a9:
	if uint32(B) < uint32(C) {
		goto ba
	}
	cf = a0
bb:
	R = ce
	ch = cf
	S = 0
	ci = -1
	goto aj
a8:
	ce = C
	goto a9
ba:
	cf = at
	goto bb
ah:
	cg = 7
	goto ai
ak:
	cj = ci
	goto al
am:
	a1 = S
	goto an
ao:
	au = -1
	goto ap
ar:
	dS = 14906
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(dS)
	aw = g + 2
	a9 = ck - 1
	goto l
as:
	cm = a3 | 48
	goto at
au:
	co = cn | 48
	goto av
aw:
	T = 2
	U = f + 1
	goto c
ax:
	cp = a4 | 48
	goto ay
az:
	T = 3
	U = f + 2
	goto c
aA:
	cs = cr | 48
	goto aB
aC:
	a5 = f
	a6 = T
	cv = cu
bc:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(a6+(e+-5)))))
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(dU)
	a7 = 1
	cw = a5 + a7
	cx = a6 - a7
	cy = cv - a7
	if cy != 0 {
		a5 = cw
		a6 = cx
		cv = cy
		goto bc
	}
	a8 = cw
	cz = cx
	goto aD
K:
	base.MemoryCopy(m, ax, d, bb)
	goto L
H:
	d0 = *(*int32)(unsafe.Add(a, _consts[72]))
	d1 = Fn9980(m, d0, 8590594, 0)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	goto b
I:
	base.MemoryCopy(m, cI, c+16, V)
	goto J
}
func Fn6577(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var cJ, c, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var cY, cZ, ax, bd, b, ay, e, d, c0, c1, X, c2, c3, be, bf, c4 int32
	var Y, G, Z, az, bg, bh, c5, aA, aa, aB, aC, c6, bi, ab, bj, aD int32
	var i, j, bk, bl, c7, c8, bm, bn, c9, da, bo, bp, H, db, dc, bq int32
	var I, ac, J, aE, ad, br, bs, dd, aF, ae, aG, aH, de, bt, af, bu int32
	var aI, k, l, bv, df, bw, bx, dg, dh, by, di, bz, bA, K, dj, dk int32
	var bB, L, ag, N, aJ, ah, bC, bD, dl, aK, ai, aL, aM, dm, bE, aj int32
	var bF, aN, n, o, bG, dn, bH, bI, do, dp, bJ, dq, bK, bL, O, dr int32
	var ds, bM, P, ak, Q, aO, al, bN, bO, dt, aP, am, aQ, aR, du, bP int32
	var an, bQ, aS, p, q, bR, dv, bS, bT, dw, dx, bU, dy, bV, bW, aT int32
	var aU, bX, bY, aV, r, ao, s, dz, dA, dB, bZ, b0, b1, t, aW, u int32
	var ap, dC, dD, dE, b2, b3, b4, v, aX, w, aq, dF, dG, dH, b5, b6 int32
	var b7, x, aY, y, ar, dI, dJ, dK, b8, b9, ca, z, aZ, A, as, dL int32
	var dM, dN, cb, cc, cd, B, a0, C, at, dO, dP, dQ, ce, cf, cg, R int32
	var ch, S, ci, dR, cj, a1, au, ck, g, h, dS, dT, f, a2, cl, D int32
	var av, a3, cm, cn, co, a4, cp, cq, cr, cs, T, U, ct, cu, a5, a6 int32
	var cv, dU, a7, cw, cx, cy, a8, cz, E, F, cA, dV, cB, cC, dW, dX int32
	var cD, dY, cE, cF, aw, a9, cG, ba, bb, cH, dZ, bc, d0, d1, d2, V int32
	var W, d3, cI, d4 int32
	var d5, d6 int64
	_, _, _, _, _, _, _, _ = dB, dE, dH, dK, dN, dQ, dR, d1
	cJ = m.G0
	c = cJ - 112
	m.G0 = c
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 96
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 100
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 104
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 108
	cL = Fn9560(m, cK, 8514385, c)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if cL == -1 {
		goto m
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if cP != 32 {
		goto n
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c)+108))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+104))
	cU = Fn27479(m, c+80, cS, cT)
	a = m.M
	if cU != 0 {
		goto o
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+100))
	cY = *(*int32)(unsafe.Add(a, _consts[75]))
	m.T0[cY].(func(*base.Module, int32, int32, int32))(m, c - -64, c+80, cX)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	ax = c + 16
	bd = -64
	b = c - bd
	ay = 0
	e = m.G0
	d = e + bd
	d5 = *(*int64)(unsafe.Add(a, uint32(b)))
	d6 = int64(*(*uint32)(unsafe.Add(a, uint32(b+8))))
	if d5|(d6^4294901760) != 0 {
		goto p
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	Y = c4
	G = ay
	Z = d
	az = 1
q:
	bg = 10
	bh = base.I32_div_u_s(Y, bg)
	c5 = Y - bh*bg | 48
	*(*uint8)(unsafe.Add(a, uint32(G+(e+-4)))) = uint8(c5)
	aA = 1
	aa = G + aA
	if 9 < uint32(Y) {
		Y = bh
		G = aa
		Z = Z + aA
		az = az + aA
		goto q
	}
	if 2147483646 < uint32(G) {
		H = d
		goto d
	}
	if (Z+1)&3 != 0 {
		goto r
	}
	bj = aa
	aD = d
s:
	if uint32(G) < 3 {
		H = aD
		goto d
	}
	i = bj + d + 56
	j = aD
t:
	bk = 3
	bl = j + bk
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(c7)
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(i+bk))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(c8)
	bm = 1
	bn = 2
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(i+bn))))
	*(*uint8)(unsafe.Add(a, uint32(j+bm))) = uint8(c9)
	da = int32(*(*uint8)(unsafe.Add(a, uint32(i+bm))))
	*(*uint8)(unsafe.Add(a, uint32(j+bn))) = uint8(da)
	bo = 4
	bp = j + bo
	if bl != Z {
		i = i - bo
		j = bp
		goto t
	}
	H = bp
d:
	db = 46
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(db)
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(b+13))))
	bq = 1
	I = H + bq
	ac = dc
	J = 0
	aE = bq
	ad = I
u:
	br = 10
	bs = base.I32_div_u_s(ac, br)
	dd = ac - bs*br | 48
	*(*uint8)(unsafe.Add(a, uint32(J+(e+-4)))) = uint8(dd)
	aF = 1
	ae = J + aF
	if 9 < uint32(ac) {
		ac = bs
		J = ae
		aE = aE + aF
		ad = ad + aF
		goto u
	}
	if 2147483646 < uint32(J) {
		K = I
		goto e
	}
	if (ad-H)&3 != 0 {
		goto v
	}
	bu = ae
	aI = I
w:
	if uint32(J) < 3 {
		K = aI
		goto e
	}
	k = bu + d + 56
	l = aI
x:
	bv = 3
	df = int32(*(*uint8)(unsafe.Add(a, uint32(k+bv))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(df)
	bw = 1
	bx = 2
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(k+bx))))
	*(*uint8)(unsafe.Add(a, uint32(l+bw))) = uint8(dg)
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(k+bw))))
	*(*uint8)(unsafe.Add(a, uint32(l+bx))) = uint8(dh)
	by = l + bv
	di = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(by))) = uint8(di)
	bz = 4
	bA = l + bz
	if by != ad {
		k = k - bz
		l = bA
		goto x
	}
	K = bA
e:
	dj = 46
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(dj)
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(b+14))))
	bB = 1
	L = K + bB
	ag = dk
	N = 0
	aJ = bB
	ah = L
y:
	bC = 10
	bD = base.I32_div_u_s(ag, bC)
	dl = ag - bD*bC | 48
	*(*uint8)(unsafe.Add(a, uint32(N+(e+-4)))) = uint8(dl)
	aK = 1
	ai = N + aK
	if 9 < uint32(ag) {
		ag = bD
		N = ai
		aJ = aJ + aK
		ah = ah + aK
		goto y
	}
	if 2147483646 < uint32(N) {
		O = L
		goto f
	}
	if (ah-K)&3 != 0 {
		goto z
	}
	bF = ai
	aN = L
A:
	if uint32(N) < 3 {
		O = aN
		goto f
	}
	n = bF + d + 56
	o = aN
B:
	bG = 3
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(n+bG))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(dn)
	bH = 1
	bI = 2
	do = int32(*(*uint8)(unsafe.Add(a, uint32(n+bI))))
	*(*uint8)(unsafe.Add(a, uint32(o+bH))) = uint8(do)
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(n+bH))))
	*(*uint8)(unsafe.Add(a, uint32(o+bI))) = uint8(dp)
	bJ = o + bG
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint8)(unsafe.Add(a, uint32(bJ))) = uint8(dq)
	bK = 4
	bL = o + bK
	if bJ != ah {
		n = n - bK
		o = bL
		goto B
	}
	O = bL
f:
	dr = 46
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(dr)
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(b+15))))
	bM = 1
	P = O + bM
	ak = ds
	Q = 0
	aO = bM
	al = P
C:
	bN = 10
	bO = base.I32_div_u_s(ak, bN)
	dt = ak - bO*bN | 48
	*(*uint8)(unsafe.Add(a, uint32(Q+(e+-4)))) = uint8(dt)
	aP = 1
	am = Q + aP
	if 9 < uint32(ak) {
		ak = bO
		Q = am
		aO = aO + aP
		al = al + aP
		goto C
	}
	if 2147483646 < uint32(Q) {
		aT = P
		goto g
	}
	if (al-O)&3 != 0 {
		goto D
	}
	bQ = am
	aS = P
E:
	if uint32(Q) < 3 {
		aT = aS
		goto g
	}
	p = bQ + d + 56
	q = aS
F:
	bR = 3
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(p+bR))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(dv)
	bS = 1
	bT = 2
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(p+bT))))
	*(*uint8)(unsafe.Add(a, uint32(q+bS))) = uint8(dw)
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(p+bS))))
	*(*uint8)(unsafe.Add(a, uint32(q+bT))) = uint8(dx)
	bU = q + bR
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(bU))) = uint8(dy)
	bV = 4
	bW = q + bV
	if al != bU {
		p = p - bV
		q = bW
		goto F
	}
	aT = bW
g:
	aU = aT - d
	if uint32(aU) < 46 {
		goto G
	}
	bc = 0
h:
	if bc == 0 {
		goto H
	}
	V = Fn27955(m, c+16)
	a = m.M
	W = Fn9485(m, V&-8+24)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(W))) = 94489280513
	cI = W + 16
	if V != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = W
	d4 = 0
	*(*uint8)(unsafe.Add(a, uint32(V+cI))) = uint8(d4)
b:
	m.G0 = c + 112
	return
a:
	return
m:
	cN = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn6476(m, cN)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto b
n:
	cQ = *(*int32)(unsafe.Add(a, _consts[72]))
	Fn9536(m, cQ, 2, 8746539, 0)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto b
o:
	cV = *(*int32)(unsafe.Add(a, _consts[72]))
	Fn9536(m, cV, 1, 8510771, 0)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto b
i:
	if bb != 0 {
		goto K
	}
L:
	dZ = 0
	*(*uint8)(unsafe.Add(a, uint32(ax+cH))) = uint8(dZ)
	bc = ax
	goto h
G:
	bb = aU + 1
	cH = aU
	goto i
j:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	if dz|dA != 0 {
		goto M
	}
	if ao < 0 {
		goto N
	}
	b1 = ao
O:
	t = s
	aW = aV
	u = r + 1
	ap = b1
P:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	if dC|dD != 0 {
		goto Q
	}
	if ap < 0 {
		goto R
	}
	b4 = ap
S:
	v = t
	aX = aW
	w = u + 1
	aq = b4
T:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(b+9))))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if dF|dG != 0 {
		goto U
	}
	if aq < 0 {
		goto V
	}
	b7 = aq
W:
	x = v
	aY = aX
	y = w + 1
	ar = b7
X:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(b+11))))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(b+10))))
	if dI|dJ != 0 {
		goto Y
	}
	if ar < 0 {
		goto Z
	}
	ca = ar
aa:
	z = x
	aZ = aY
	A = y + 1
	as = ca
ab:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(b+13))))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	if dL|dM != 0 {
		goto ac
	}
	if as < 0 {
		goto ad
	}
	cd = as
ae:
	B = z
	a0 = aZ
	C = A + 1
	at = cd
af:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(b+15))))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(b+14))))
	if dO|dP != 0 {
		goto ag
	}
	if at < 0 {
		goto ah
	}
	cg = at
ai:
	R = B
	ch = a0
	S = C + 1
	ci = cg
aj:
	dR = base.B2i32(uint32(R) < uint32(S))
	if uint32(R) < uint32(S) {
		goto ak
	}
	cj = ch
al:
	if uint32(R) < uint32(S) {
		goto am
	}
	a1 = R
an:
	if uint32(a1) < 2 {
		goto ao
	}
	au = cj
ap:
	ck = au + a1
	g = d
	h = ay
aq:
	if au == h {
		goto ar
	}
	if h == 0 {
		f = g
		goto k
	}
	if base.B2i32(h == ck)&base.B2i32(0 <= au) != 0 {
		f = g
		goto k
	}
	dT = 58
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(dT)
	f = g + 1
k:
	a2 = 1
	cl = b + h<<(uint(a2)%32)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(cl+a2))))
	a3 = av & 15
	if uint32(a3) < 10 {
		goto as
	}
	cm = a3 + 87
at:
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(cm)
	if uint32(av|D<<8) < 16 {
		T = a2
		U = f
		goto c
	}
	cn = int32(uint32(av) >> 4)
	if uint32(av) < 160 {
		goto au
	}
	co = cn + 87
av:
	*(*uint8)(unsafe.Add(a, uint32(d)+61)) = uint8(co)
	if D == 0 {
		goto aw
	}
	a4 = D & 15
	if uint32(a4) < 10 {
		goto ax
	}
	cp = a4 + 87
ay:
	*(*uint8)(unsafe.Add(a, uint32(d)+62)) = uint8(cp)
	if uint32(D) < 16 {
		goto az
	}
	cq = 4
	cr = int32(uint32(D) >> (uint(cq) % 32))
	if uint32(D) < 160 {
		goto aA
	}
	cs = cr + 87
aB:
	*(*uint8)(unsafe.Add(a, uint32(d)+63)) = uint8(cs)
	T = cq
	U = f + 3
c:
	ct = U - f
	cu = (ct + 1) & 3
	if cu != 0 {
		goto aC
	}
	a8 = f
	cz = T
aD:
	if uint32(ct) < 3 {
		aw = a8
		a9 = h
		goto l
	}
	E = a8
	F = cz + (e + -8)
aE:
	cA = 3
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(F+cA))))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(dV)
	cB = 1
	cC = 2
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(F+cC))))
	*(*uint8)(unsafe.Add(a, uint32(E+cB))) = uint8(dW)
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(F+cB))))
	*(*uint8)(unsafe.Add(a, uint32(E+cC))) = uint8(dX)
	cD = E + cA
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint8)(unsafe.Add(a, uint32(cD))) = uint8(dY)
	cE = 4
	cF = E + cE
	if cD != U {
		E = cF
		F = F - cE
		goto aE
	}
	aw = cF
	a9 = h
l:
	cG = a9 + 1
	if cG < 8 {
		g = aw
		h = cG
		goto aq
	}
	ba = aw - d
	if uint32(ba) < 46 {
		bb = ba
		cH = ba
		goto i
	}
	bc = 0
	goto h
aF:
	if X != 0 {
		goto aG
	}
	bX = 2
aH:
	bY = 0
	aV = -1
	r = bX
	ao = base.B2i32(X != bY)
	s = bY
	goto j
p:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	X = c0 | c1
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	if c2|c3 == 0 {
		goto aF
	}
	be = -1
	if X != 0 {
		goto aI
	}
	bf = 0
aJ:
	aV = bf
	r = ay
	ao = be
	s = base.B2i32(X == 0)
	goto j
aI:
	bf = be
	goto aJ
r:
	aB = 0
	aC = e + -5
aK:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(aa+aC))))
	*(*uint8)(unsafe.Add(a, uint32(aB+d))) = uint8(c6)
	bi = 1
	ab = aB + bi
	if az&3 != ab {
		aB = ab
		aC = aC - bi
		goto aK
	}
	bj = aa - ab
	aD = ab + d
	goto s
v:
	aG = 0
	aH = e + -5
aL:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(ae+aH))))
	*(*uint8)(unsafe.Add(a, uint32(aG+I))) = uint8(de)
	bt = 1
	af = aG + bt
	if aE&3 != af {
		aG = af
		aH = aH - bt
		goto aL
	}
	bu = ae - af
	aI = af + I
	goto w
z:
	aL = 0
	aM = e + -5
aM:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(ai+aM))))
	*(*uint8)(unsafe.Add(a, uint32(aL+L))) = uint8(dm)
	bE = 1
	aj = aL + bE
	if aJ&3 != aj {
		aL = aj
		aM = aM - bE
		goto aM
	}
	bF = ai - aj
	aN = aj + L
	goto A
D:
	aQ = 0
	aR = e + -5
aN:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(am+aR))))
	*(*uint8)(unsafe.Add(a, uint32(aQ+P))) = uint8(du)
	bP = 1
	an = aQ + bP
	if aO&3 != an {
		aQ = an
		aR = aR - bP
		goto aN
	}
	bQ = am - an
	aS = an + P
	goto E
aG:
	bX = 1
	goto aH
M:
	dB = base.B2i32(uint32(s) < uint32(r))
	if uint32(s) < uint32(r) {
		goto aO
	}
	bZ = s
aP:
	if uint32(s) < uint32(r) {
		goto aQ
	}
	b0 = aV
aR:
	t = bZ
	aW = b0
	u = 0
	ap = -1
	goto P
aO:
	bZ = r
	goto aP
aQ:
	b0 = ao
	goto aR
N:
	b1 = 2
	goto O
Q:
	dE = base.B2i32(uint32(t) < uint32(u))
	if uint32(t) < uint32(u) {
		goto aS
	}
	b2 = t
aT:
	if uint32(t) < uint32(u) {
		goto aU
	}
	b3 = aW
aV:
	v = b2
	aX = b3
	w = 0
	aq = -1
	goto T
aS:
	b2 = u
	goto aT
aU:
	b3 = ap
	goto aV
R:
	b4 = 3
	goto S
U:
	dH = base.B2i32(uint32(v) < uint32(w))
	if uint32(v) < uint32(w) {
		goto aW
	}
	b5 = v
aX:
	if uint32(v) < uint32(w) {
		goto aY
	}
	b6 = aX
aZ:
	x = b5
	aY = b6
	y = 0
	ar = -1
	goto X
aW:
	b5 = w
	goto aX
aY:
	b6 = aq
	goto aZ
V:
	b7 = 4
	goto W
Y:
	dK = base.B2i32(uint32(x) < uint32(y))
	if uint32(x) < uint32(y) {
		goto a0
	}
	b8 = x
a1:
	if uint32(x) < uint32(y) {
		goto a2
	}
	b9 = aY
a3:
	z = b8
	aZ = b9
	A = 0
	as = -1
	goto ab
a0:
	b8 = y
	goto a1
a2:
	b9 = ar
	goto a3
Z:
	ca = 5
	goto aa
ac:
	dN = base.B2i32(uint32(z) < uint32(A))
	if uint32(z) < uint32(A) {
		goto a4
	}
	cb = z
a5:
	if uint32(z) < uint32(A) {
		goto a6
	}
	cc = aZ
a7:
	B = cb
	a0 = cc
	C = 0
	at = -1
	goto af
a4:
	cb = A
	goto a5
a6:
	cc = as
	goto a7
ad:
	cd = 6
	goto ae
ag:
	dQ = base.B2i32(uint32(B) < uint32(C))
	if uint32(B) < uint32(C) {
		goto a8
	}
	ce = B
a9:
	if uint32(B) < uint32(C) {
		goto ba
	}
	cf = a0
bb:
	R = ce
	ch = cf
	S = 0
	ci = -1
	goto aj
a8:
	ce = C
	goto a9
ba:
	cf = at
	goto bb
ah:
	cg = 7
	goto ai
ak:
	cj = ci
	goto al
am:
	a1 = S
	goto an
ao:
	au = -1
	goto ap
ar:
	dS = 14906
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(dS)
	aw = g + 2
	a9 = ck - 1
	goto l
as:
	cm = a3 | 48
	goto at
au:
	co = cn | 48
	goto av
aw:
	T = 2
	U = f + 1
	goto c
ax:
	cp = a4 | 48
	goto ay
az:
	T = 3
	U = f + 2
	goto c
aA:
	cs = cr | 48
	goto aB
aC:
	a5 = f
	a6 = T
	cv = cu
bc:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(a6+(e+-5)))))
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(dU)
	a7 = 1
	cw = a5 + a7
	cx = a6 - a7
	cy = cv - a7
	if cy != 0 {
		a5 = cw
		a6 = cx
		cv = cy
		goto bc
	}
	a8 = cw
	cz = cx
	goto aD
K:
	base.MemoryCopy(m, ax, d, bb)
	goto L
H:
	d0 = *(*int32)(unsafe.Add(a, _consts[72]))
	d1 = Fn9980(m, d0, 8590594, 0)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	goto b
I:
	base.MemoryCopy(m, cI, c+16, V)
	goto J
}
func Fn6578(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var cJ, c, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var cY, cZ, ax, bd, b, ay, e, d, c0, c1, X, c2, c3, be, bf, c4 int32
	var Y, G, Z, az, bg, bh, c5, aA, aa, aB, aC, c6, bi, ab, bj, aD int32
	var i, j, bk, bl, c7, c8, bm, bn, c9, da, bo, bp, H, db, dc, bq int32
	var I, ac, J, aE, ad, br, bs, dd, aF, ae, aG, aH, de, bt, af, bu int32
	var aI, k, l, bv, df, bw, bx, dg, dh, by, di, bz, bA, K, dj, dk int32
	var bB, L, ag, N, aJ, ah, bC, bD, dl, aK, ai, aL, aM, dm, bE, aj int32
	var bF, aN, n, o, bG, dn, bH, bI, do, dp, bJ, dq, bK, bL, O, dr int32
	var ds, bM, P, ak, Q, aO, al, bN, bO, dt, aP, am, aQ, aR, du, bP int32
	var an, bQ, aS, p, q, bR, dv, bS, bT, dw, dx, bU, dy, bV, bW, aT int32
	var aU, bX, bY, aV, r, ao, s, dz, dA, dB, bZ, b0, b1, t, aW, u int32
	var ap, dC, dD, dE, b2, b3, b4, v, aX, w, aq, dF, dG, dH, b5, b6 int32
	var b7, x, aY, y, ar, dI, dJ, dK, b8, b9, ca, z, aZ, A, as, dL int32
	var dM, dN, cb, cc, cd, B, a0, C, at, dO, dP, dQ, ce, cf, cg, R int32
	var ch, S, ci, dR, cj, a1, au, ck, g, h, dS, dT, f, a2, cl, D int32
	var av, a3, cm, cn, co, a4, cp, cq, cr, cs, T, U, ct, cu, a5, a6 int32
	var cv, dU, a7, cw, cx, cy, a8, cz, E, F, cA, dV, cB, cC, dW, dX int32
	var cD, dY, cE, cF, aw, a9, cG, ba, bb, cH, dZ, bc, d0, d1, d2, V int32
	var W, d3, cI, d4 int32
	var d5, d6 int64
	_, _, _, _, _, _, _, _ = dB, dE, dH, dK, dN, dQ, dR, d1
	cJ = m.G0
	c = cJ - 112
	m.G0 = c
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 96
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 100
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 104
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 108
	cL = Fn9560(m, cK, 8514385, c)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if cL == -1 {
		goto m
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if cP != 32 {
		goto n
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c)+108))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+104))
	cU = Fn27479(m, c+80, cS, cT)
	a = m.M
	if cU != 0 {
		goto o
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+100))
	cY = *(*int32)(unsafe.Add(a, _consts[76]))
	m.T0[cY].(func(*base.Module, int32, int32, int32))(m, c - -64, c+80, cX)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	ax = c + 16
	bd = -64
	b = c - bd
	ay = 0
	e = m.G0
	d = e + bd
	d5 = *(*int64)(unsafe.Add(a, uint32(b)))
	d6 = int64(*(*uint32)(unsafe.Add(a, uint32(b+8))))
	if d5|(d6^4294901760) != 0 {
		goto p
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	Y = c4
	G = ay
	Z = d
	az = 1
q:
	bg = 10
	bh = base.I32_div_u_s(Y, bg)
	c5 = Y - bh*bg | 48
	*(*uint8)(unsafe.Add(a, uint32(G+(e+-4)))) = uint8(c5)
	aA = 1
	aa = G + aA
	if 9 < uint32(Y) {
		Y = bh
		G = aa
		Z = Z + aA
		az = az + aA
		goto q
	}
	if 2147483646 < uint32(G) {
		H = d
		goto d
	}
	if (Z+1)&3 != 0 {
		goto r
	}
	bj = aa
	aD = d
s:
	if uint32(G) < 3 {
		H = aD
		goto d
	}
	i = bj + d + 56
	j = aD
t:
	bk = 3
	bl = j + bk
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(c7)
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(i+bk))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(c8)
	bm = 1
	bn = 2
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(i+bn))))
	*(*uint8)(unsafe.Add(a, uint32(j+bm))) = uint8(c9)
	da = int32(*(*uint8)(unsafe.Add(a, uint32(i+bm))))
	*(*uint8)(unsafe.Add(a, uint32(j+bn))) = uint8(da)
	bo = 4
	bp = j + bo
	if bl != Z {
		i = i - bo
		j = bp
		goto t
	}
	H = bp
d:
	db = 46
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(db)
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(b+13))))
	bq = 1
	I = H + bq
	ac = dc
	J = 0
	aE = bq
	ad = I
u:
	br = 10
	bs = base.I32_div_u_s(ac, br)
	dd = ac - bs*br | 48
	*(*uint8)(unsafe.Add(a, uint32(J+(e+-4)))) = uint8(dd)
	aF = 1
	ae = J + aF
	if 9 < uint32(ac) {
		ac = bs
		J = ae
		aE = aE + aF
		ad = ad + aF
		goto u
	}
	if 2147483646 < uint32(J) {
		K = I
		goto e
	}
	if (ad-H)&3 != 0 {
		goto v
	}
	bu = ae
	aI = I
w:
	if uint32(J) < 3 {
		K = aI
		goto e
	}
	k = bu + d + 56
	l = aI
x:
	bv = 3
	df = int32(*(*uint8)(unsafe.Add(a, uint32(k+bv))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(df)
	bw = 1
	bx = 2
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(k+bx))))
	*(*uint8)(unsafe.Add(a, uint32(l+bw))) = uint8(dg)
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(k+bw))))
	*(*uint8)(unsafe.Add(a, uint32(l+bx))) = uint8(dh)
	by = l + bv
	di = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(by))) = uint8(di)
	bz = 4
	bA = l + bz
	if by != ad {
		k = k - bz
		l = bA
		goto x
	}
	K = bA
e:
	dj = 46
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(dj)
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(b+14))))
	bB = 1
	L = K + bB
	ag = dk
	N = 0
	aJ = bB
	ah = L
y:
	bC = 10
	bD = base.I32_div_u_s(ag, bC)
	dl = ag - bD*bC | 48
	*(*uint8)(unsafe.Add(a, uint32(N+(e+-4)))) = uint8(dl)
	aK = 1
	ai = N + aK
	if 9 < uint32(ag) {
		ag = bD
		N = ai
		aJ = aJ + aK
		ah = ah + aK
		goto y
	}
	if 2147483646 < uint32(N) {
		O = L
		goto f
	}
	if (ah-K)&3 != 0 {
		goto z
	}
	bF = ai
	aN = L
A:
	if uint32(N) < 3 {
		O = aN
		goto f
	}
	n = bF + d + 56
	o = aN
B:
	bG = 3
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(n+bG))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(dn)
	bH = 1
	bI = 2
	do = int32(*(*uint8)(unsafe.Add(a, uint32(n+bI))))
	*(*uint8)(unsafe.Add(a, uint32(o+bH))) = uint8(do)
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(n+bH))))
	*(*uint8)(unsafe.Add(a, uint32(o+bI))) = uint8(dp)
	bJ = o + bG
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint8)(unsafe.Add(a, uint32(bJ))) = uint8(dq)
	bK = 4
	bL = o + bK
	if bJ != ah {
		n = n - bK
		o = bL
		goto B
	}
	O = bL
f:
	dr = 46
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(dr)
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(b+15))))
	bM = 1
	P = O + bM
	ak = ds
	Q = 0
	aO = bM
	al = P
C:
	bN = 10
	bO = base.I32_div_u_s(ak, bN)
	dt = ak - bO*bN | 48
	*(*uint8)(unsafe.Add(a, uint32(Q+(e+-4)))) = uint8(dt)
	aP = 1
	am = Q + aP
	if 9 < uint32(ak) {
		ak = bO
		Q = am
		aO = aO + aP
		al = al + aP
		goto C
	}
	if 2147483646 < uint32(Q) {
		aT = P
		goto g
	}
	if (al-O)&3 != 0 {
		goto D
	}
	bQ = am
	aS = P
E:
	if uint32(Q) < 3 {
		aT = aS
		goto g
	}
	p = bQ + d + 56
	q = aS
F:
	bR = 3
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(p+bR))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(dv)
	bS = 1
	bT = 2
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(p+bT))))
	*(*uint8)(unsafe.Add(a, uint32(q+bS))) = uint8(dw)
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(p+bS))))
	*(*uint8)(unsafe.Add(a, uint32(q+bT))) = uint8(dx)
	bU = q + bR
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(bU))) = uint8(dy)
	bV = 4
	bW = q + bV
	if al != bU {
		p = p - bV
		q = bW
		goto F
	}
	aT = bW
g:
	aU = aT - d
	if uint32(aU) < 46 {
		goto G
	}
	bc = 0
h:
	if bc == 0 {
		goto H
	}
	V = Fn27955(m, c+16)
	a = m.M
	W = Fn9485(m, V&-8+24)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(W))) = 94489280513
	cI = W + 16
	if V != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = W
	d4 = 0
	*(*uint8)(unsafe.Add(a, uint32(V+cI))) = uint8(d4)
b:
	m.G0 = c + 112
	return
a:
	return
m:
	cN = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn6476(m, cN)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto b
n:
	cQ = *(*int32)(unsafe.Add(a, _consts[72]))
	Fn9536(m, cQ, 2, 8746539, 0)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto b
o:
	cV = *(*int32)(unsafe.Add(a, _consts[72]))
	Fn9536(m, cV, 1, 8510771, 0)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto b
i:
	if bb != 0 {
		goto K
	}
L:
	dZ = 0
	*(*uint8)(unsafe.Add(a, uint32(ax+cH))) = uint8(dZ)
	bc = ax
	goto h
G:
	bb = aU + 1
	cH = aU
	goto i
j:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	if dz|dA != 0 {
		goto M
	}
	if ao < 0 {
		goto N
	}
	b1 = ao
O:
	t = s
	aW = aV
	u = r + 1
	ap = b1
P:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	if dC|dD != 0 {
		goto Q
	}
	if ap < 0 {
		goto R
	}
	b4 = ap
S:
	v = t
	aX = aW
	w = u + 1
	aq = b4
T:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(b+9))))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if dF|dG != 0 {
		goto U
	}
	if aq < 0 {
		goto V
	}
	b7 = aq
W:
	x = v
	aY = aX
	y = w + 1
	ar = b7
X:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(b+11))))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(b+10))))
	if dI|dJ != 0 {
		goto Y
	}
	if ar < 0 {
		goto Z
	}
	ca = ar
aa:
	z = x
	aZ = aY
	A = y + 1
	as = ca
ab:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(b+13))))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	if dL|dM != 0 {
		goto ac
	}
	if as < 0 {
		goto ad
	}
	cd = as
ae:
	B = z
	a0 = aZ
	C = A + 1
	at = cd
af:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(b+15))))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(b+14))))
	if dO|dP != 0 {
		goto ag
	}
	if at < 0 {
		goto ah
	}
	cg = at
ai:
	R = B
	ch = a0
	S = C + 1
	ci = cg
aj:
	dR = base.B2i32(uint32(R) < uint32(S))
	if uint32(R) < uint32(S) {
		goto ak
	}
	cj = ch
al:
	if uint32(R) < uint32(S) {
		goto am
	}
	a1 = R
an:
	if uint32(a1) < 2 {
		goto ao
	}
	au = cj
ap:
	ck = au + a1
	g = d
	h = ay
aq:
	if au == h {
		goto ar
	}
	if h == 0 {
		f = g
		goto k
	}
	if base.B2i32(h == ck)&base.B2i32(0 <= au) != 0 {
		f = g
		goto k
	}
	dT = 58
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(dT)
	f = g + 1
k:
	a2 = 1
	cl = b + h<<(uint(a2)%32)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(cl+a2))))
	a3 = av & 15
	if uint32(a3) < 10 {
		goto as
	}
	cm = a3 + 87
at:
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(cm)
	if uint32(av|D<<8) < 16 {
		T = a2
		U = f
		goto c
	}
	cn = int32(uint32(av) >> 4)
	if uint32(av) < 160 {
		goto au
	}
	co = cn + 87
av:
	*(*uint8)(unsafe.Add(a, uint32(d)+61)) = uint8(co)
	if D == 0 {
		goto aw
	}
	a4 = D & 15
	if uint32(a4) < 10 {
		goto ax
	}
	cp = a4 + 87
ay:
	*(*uint8)(unsafe.Add(a, uint32(d)+62)) = uint8(cp)
	if uint32(D) < 16 {
		goto az
	}
	cq = 4
	cr = int32(uint32(D) >> (uint(cq) % 32))
	if uint32(D) < 160 {
		goto aA
	}
	cs = cr + 87
aB:
	*(*uint8)(unsafe.Add(a, uint32(d)+63)) = uint8(cs)
	T = cq
	U = f + 3
c:
	ct = U - f
	cu = (ct + 1) & 3
	if cu != 0 {
		goto aC
	}
	a8 = f
	cz = T
aD:
	if uint32(ct) < 3 {
		aw = a8
		a9 = h
		goto l
	}
	E = a8
	F = cz + (e + -8)
aE:
	cA = 3
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(F+cA))))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(dV)
	cB = 1
	cC = 2
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(F+cC))))
	*(*uint8)(unsafe.Add(a, uint32(E+cB))) = uint8(dW)
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(F+cB))))
	*(*uint8)(unsafe.Add(a, uint32(E+cC))) = uint8(dX)
	cD = E + cA
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint8)(unsafe.Add(a, uint32(cD))) = uint8(dY)
	cE = 4
	cF = E + cE
	if cD != U {
		E = cF
		F = F - cE
		goto aE
	}
	aw = cF
	a9 = h
l:
	cG = a9 + 1
	if cG < 8 {
		g = aw
		h = cG
		goto aq
	}
	ba = aw - d
	if uint32(ba) < 46 {
		bb = ba
		cH = ba
		goto i
	}
	bc = 0
	goto h
aF:
	if X != 0 {
		goto aG
	}
	bX = 2
aH:
	bY = 0
	aV = -1
	r = bX
	ao = base.B2i32(X != bY)
	s = bY
	goto j
p:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	X = c0 | c1
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	if c2|c3 == 0 {
		goto aF
	}
	be = -1
	if X != 0 {
		goto aI
	}
	bf = 0
aJ:
	aV = bf
	r = ay
	ao = be
	s = base.B2i32(X == 0)
	goto j
aI:
	bf = be
	goto aJ
r:
	aB = 0
	aC = e + -5
aK:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(aa+aC))))
	*(*uint8)(unsafe.Add(a, uint32(aB+d))) = uint8(c6)
	bi = 1
	ab = aB + bi
	if az&3 != ab {
		aB = ab
		aC = aC - bi
		goto aK
	}
	bj = aa - ab
	aD = ab + d
	goto s
v:
	aG = 0
	aH = e + -5
aL:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(ae+aH))))
	*(*uint8)(unsafe.Add(a, uint32(aG+I))) = uint8(de)
	bt = 1
	af = aG + bt
	if aE&3 != af {
		aG = af
		aH = aH - bt
		goto aL
	}
	bu = ae - af
	aI = af + I
	goto w
z:
	aL = 0
	aM = e + -5
aM:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(ai+aM))))
	*(*uint8)(unsafe.Add(a, uint32(aL+L))) = uint8(dm)
	bE = 1
	aj = aL + bE
	if aJ&3 != aj {
		aL = aj
		aM = aM - bE
		goto aM
	}
	bF = ai - aj
	aN = aj + L
	goto A
D:
	aQ = 0
	aR = e + -5
aN:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(am+aR))))
	*(*uint8)(unsafe.Add(a, uint32(aQ+P))) = uint8(du)
	bP = 1
	an = aQ + bP
	if aO&3 != an {
		aQ = an
		aR = aR - bP
		goto aN
	}
	bQ = am - an
	aS = an + P
	goto E
aG:
	bX = 1
	goto aH
M:
	dB = base.B2i32(uint32(s) < uint32(r))
	if uint32(s) < uint32(r) {
		goto aO
	}
	bZ = s
aP:
	if uint32(s) < uint32(r) {
		goto aQ
	}
	b0 = aV
aR:
	t = bZ
	aW = b0
	u = 0
	ap = -1
	goto P
aO:
	bZ = r
	goto aP
aQ:
	b0 = ao
	goto aR
N:
	b1 = 2
	goto O
Q:
	dE = base.B2i32(uint32(t) < uint32(u))
	if uint32(t) < uint32(u) {
		goto aS
	}
	b2 = t
aT:
	if uint32(t) < uint32(u) {
		goto aU
	}
	b3 = aW
aV:
	v = b2
	aX = b3
	w = 0
	aq = -1
	goto T
aS:
	b2 = u
	goto aT
aU:
	b3 = ap
	goto aV
R:
	b4 = 3
	goto S
U:
	dH = base.B2i32(uint32(v) < uint32(w))
	if uint32(v) < uint32(w) {
		goto aW
	}
	b5 = v
aX:
	if uint32(v) < uint32(w) {
		goto aY
	}
	b6 = aX
aZ:
	x = b5
	aY = b6
	y = 0
	ar = -1
	goto X
aW:
	b5 = w
	goto aX
aY:
	b6 = aq
	goto aZ
V:
	b7 = 4
	goto W
Y:
	dK = base.B2i32(uint32(x) < uint32(y))
	if uint32(x) < uint32(y) {
		goto a0
	}
	b8 = x
a1:
	if uint32(x) < uint32(y) {
		goto a2
	}
	b9 = aY
a3:
	z = b8
	aZ = b9
	A = 0
	as = -1
	goto ab
a0:
	b8 = y
	goto a1
a2:
	b9 = ar
	goto a3
Z:
	ca = 5
	goto aa
ac:
	dN = base.B2i32(uint32(z) < uint32(A))
	if uint32(z) < uint32(A) {
		goto a4
	}
	cb = z
a5:
	if uint32(z) < uint32(A) {
		goto a6
	}
	cc = aZ
a7:
	B = cb
	a0 = cc
	C = 0
	at = -1
	goto af
a4:
	cb = A
	goto a5
a6:
	cc = as
	goto a7
ad:
	cd = 6
	goto ae
ag:
	dQ = base.B2i32(uint32(B) < uint32(C))
	if uint32(B) < uint32(C) {
		goto a8
	}
	ce = B
a9:
	if uint32(B) < uint32(C) {
		goto ba
	}
	cf = a0
bb:
	R = ce
	ch = cf
	S = 0
	ci = -1
	goto aj
a8:
	ce = C
	goto a9
ba:
	cf = at
	goto bb
ah:
	cg = 7
	goto ai
ak:
	cj = ci
	goto al
am:
	a1 = S
	goto an
ao:
	au = -1
	goto ap
ar:
	dS = 14906
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(dS)
	aw = g + 2
	a9 = ck - 1
	goto l
as:
	cm = a3 | 48
	goto at
au:
	co = cn | 48
	goto av
aw:
	T = 2
	U = f + 1
	goto c
ax:
	cp = a4 | 48
	goto ay
az:
	T = 3
	U = f + 2
	goto c
aA:
	cs = cr | 48
	goto aB
aC:
	a5 = f
	a6 = T
	cv = cu
bc:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(a6+(e+-5)))))
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(dU)
	a7 = 1
	cw = a5 + a7
	cx = a6 - a7
	cy = cv - a7
	if cy != 0 {
		a5 = cw
		a6 = cx
		cv = cy
		goto bc
	}
	a8 = cw
	cz = cx
	goto aD
K:
	base.MemoryCopy(m, ax, d, bb)
	goto L
H:
	d0 = *(*int32)(unsafe.Add(a, _consts[72]))
	d1 = Fn9980(m, d0, 8590594, 0)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	goto b
I:
	base.MemoryCopy(m, cI, c+16, V)
	goto J
}
func Fn6617(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, s, t, u, v, d, w, x, g, h, i, j, k, y, l int32
	var z, A, B, e, n, C, D, f, o, E, F, c, G, H, p, I int32
	var J, q, K int32
	_ = I
	r = m.G0
	b = r - 48
	m.G0 = b
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(s)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 27
	u = Fn9560(m, t, 8989332, b+16)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+28))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch w - 6 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
	Fn9530(m, 1, 34, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
c:
	n = Fn11253(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	D = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if D == 0 {
		goto b
	}
	f = 0
	o = 0
f:
	E = *(*int32)(unsafe.Add(a, uint32(e)+288))
	F = *(*int32)(unsafe.Add(a, uint32(E+f)))
	c = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if G&64 != 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
	p = 262
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	I = Fn11283(m, n, c, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	q = o + 1
	K = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if uint32(q) < uint32(K) {
		f = f + 4
		o = q
		goto f
	}
	goto b
e:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+16))
	e = B
	goto c
d:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	h = 0
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	if i != 0 {
		goto i
	}
	j = 128
j:
	k = Fn10036(m, g, h, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if k != 0 {
		e = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if i != 0 {
		goto k
	}
	l = 9355702
l:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	Fn8924(m, 0, 2, 8558225, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	j = h
	goto j
k:
	l = 8935716
	goto l
g:
	p = 6
	goto h
}
func Fn6618(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, s, t, u, v, d, w, x, g, h, i, j, k, y, l int32
	var z, A, B, e, n, C, D, f, o, E, c, F, G, p, H, I int32
	var q, J int32
	_ = H
	r = m.G0
	b = r - 48
	m.G0 = b
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(s)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 27
	u = Fn9560(m, t, 8989332, b+16)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+28))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch w - 6 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
	Fn9530(m, 1, 34, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
c:
	n = Fn11253(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	D = *(*int32)(unsafe.Add(a, uint32(e)+276))
	if D == 0 {
		goto b
	}
	f = 0
	o = 0
f:
	E = *(*int32)(unsafe.Add(a, uint32(e)+292))
	c = *(*int32)(unsafe.Add(a, uint32(E+f)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if F&64 != 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
	p = 262
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	H = Fn11283(m, n, c, b+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	q = o + 1
	J = *(*int32)(unsafe.Add(a, uint32(e)+276))
	if uint32(q) < uint32(J) {
		f = f + 8
		o = q
		goto f
	}
	goto b
e:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+16))
	e = B
	goto c
d:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	h = 0
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	if i != 0 {
		goto i
	}
	j = 128
j:
	k = Fn10036(m, g, h, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if k != 0 {
		e = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if i != 0 {
		goto k
	}
	l = 9355702
l:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	Fn8924(m, 0, 2, 8558225, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	j = h
	goto j
k:
	l = 8935716
	goto l
g:
	p = 6
	goto h
}
func Fn6669(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, c, g, o, h, p, q, r, s, t, e, i, u int32
	var v, w, x, y, z, A, B, C, D, E, j, F, d, G, H, f int32
	var I, J, K int32
	_, _, _, _ = q, w, D, J
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = Fn11253(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	h = c - 32
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = p & 16842751
	q = Fn11300(m, g, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	if s&1 != 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(c-52)))
	e = *(*int32)(unsafe.Add(a, uint32(c-56)))
	i = *(*int32)(unsafe.Add(a, uint32(c-48)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if i&65280 == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = u + 1
b:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = Fn11300(m, v, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn11536(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn11343(m, y, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = Fn11300(m, C, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c-4)))
	F = *(*int32)(unsafe.Add(a, _consts[77]))
	if j == F {
		f = 1
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if G&64 != 0 {
		f = 6
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = H + 1
	f = 262
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = Fn11300(m, I, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
f:
	m.G0 = b + 16
	return
d:
	Fn9523(m)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto f
	}
a:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto b
}
func Fn6710(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, r, b, g, s, h, t, u, i, v, e, f, c, j, w, k int32
	var x, l, y, z, A, B, n, C, d, o, D, p, E int32
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto f
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = b - 4128
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if s == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(b-4144)))
	i = b - 4120
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = v + 1
	e = b - 4152
	f = b - 4104
e:
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c != 0 {
		goto h
	}
i:
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if l != 0 {
		goto j
	}
k:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(A)
l:
	if u&4096 == 0 {
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if B != 46 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b-4103))))
	if n == 0 {
		goto e
	}
	if n != 46 {
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b-4102))))
	if C == 0 {
		goto e
	}
b:
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	if d != 0 {
		goto m
	}
n:
	return
f:
	Fn9523(m)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return
	}
a:
	return
g:
	h = 0
	Fn11869(m, h, 8894106, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return
h:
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
		goto o
	}
	Fn9438(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto i
o:
	Fn27978(m, c)
	a = m.M
	goto c
j:
	y = Fn9263(m, l, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto l
	}
	goto k
m:
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if o&64 != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	p = D - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto d
	}
	if o&128 != 0 {
		goto p
	}
	Fn9438(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto n
p:
	Fn27978(m, d)
	a = m.M
	goto d
}
func Fn6893(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, t, i, u, d, v, j, c, k, l, w, x, y, n, z int32
	var e, A, f, B, g, C, D, o, p, q, h, E, F, r, G int32
	_ = x
	s = m.G0
	b = s - 32
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != 2 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(j-16)))
	k = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if k&1 != 0 {
		goto e
	}
	if k&2 == 0 {
		goto f
	}
	l = 9223333
g:
	w = *(*int32)(unsafe.Add(a, _consts[59]))
	x = Fn9980(m, w, l, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
d:
	i = 2
	Fn9524(m, i, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = 0
	Fn9525(m, 1, d, d, d, d)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		goto b
	}
a:
	return
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if n&65280 != 0 {
		goto h
	}
i:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	B = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	g = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	if f&65280 != 0 {
		goto j
	}
k:
	D = *(*int32)(unsafe.Add(a, uint32(j-8)))
	if D != 0 {
		goto c
	}
	o = 5391
	p = f & 255
	if p == 5 {
		goto l
	}
	q = o
m:
	if p == 4 {
		goto n
	}
	h = q
o:
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if E == 0 {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h == F {
		goto c
	}
	r = o
q:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
c:
	Fn6890(m, c, b, l0+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
e:
	l = 9222753
	goto g
h:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 1
	goto i
j:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = C + 1
	goto k
l:
	q = 5393
	goto m
n:
	h = 5392
	goto o
p:
	r = h
	goto q
}
func Fn6975(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, s, t, u, b, v, i, w, j, x, c, k, y, z, A, e int32
	var B, C, f, D, E, F, G, l, H, I, d, J, g, K, n, L int32
	var h, o, N, p, O, P, Q, R, q, S int32
	r = m.G0
	m.G0 = r - 32
	s = m.G0
	if s < 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != 0 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(b-48)))
	if v == -1 {
		goto f
	}
	j = b - 120
	Fn6971(m, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = b - 96
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(k)+64))
	z = *(*int32)(unsafe.Add(a, uint32(y)+16))
	m.T0[z].(func(*base.Module, int32))(m, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = b - 56
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
	Fn6971(m, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+64))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	F = m.T0[E].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(l)+64))
	I = *(*int32)(unsafe.Add(a, uint32(H)+8))
	d = m.T0[I].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b-80))) = n
	*(*int32)(unsafe.Add(a, uint32(b-84))) = K
	*(*int32)(unsafe.Add(a, uint32(b-88))) = g
	if n&65280 == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = L + 1
c:
	h = b - 72
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(o)+64))
	p = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if p != 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	q = 4
h:
	*(*int32)(unsafe.Add(a, uint32(b+-64))) = q
b:
	S = m.G0
	m.G0 = S + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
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
	i = 0
	Fn11869(m, i, 8922423, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
g:
	m.T0[p].(func(*base.Module, int32, int32))(m, o, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, _consts[12]))
	if P == 0 {
		goto b
	}
	Fn11796(m, h)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	q = 0
	goto h
}
func Fn7085(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aA, e, j, aB, aC, aD, f, aE, aF, aG, aH, b, v, s, aI, aJ int32
	var w, x, aK, ac, aL, y, z, aM, ad, A, g, B, ae, c, n, aN int32
	var af, aO, C, D, aP, ag, aQ, E, F, aR, ah, h, ai, aS, aT, G int32
	var H, aU, aj, I, J, aV, ak, o, aW, al, aX, k, l, t, aY, aZ int32
	var a0, K, L, a1, am, an, N, O, a2, ao, ap, p, a3, aq, a4, u int32
	var a5, a6, P, Q, a7, ar, a8, R, S, a9, as, T, d, q, ba, at int32
	var bb, U, V, bc, au, bd, W, X, be, av, i, aw, bf, bg, Y, Z int32
	var bh, ax, aa, ab, bi, ay, r, bj, az, bk int32
	_ = aG
	aA = m.G0
	e = aA - 32
	m.G0 = e
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = e + 28
	aC = Fn9560(m, aB, 8719175, e+16)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto i
	}
	if aC == -1 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if 0 <= f {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	aF = *(*int32)(unsafe.Add(a, _consts[78]))
	aG = Fn10001(m, aF, 0, 8844877, e)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto i
	}
a:
	m.G0 = e + 32
	return
i:
	return
s:
	b = j + -64
	if f == 0 {
		goto t
	}
	g = j - 20
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if B < f {
		goto u
	}
	if uint32(B) <= uint32(f) {
		goto a
	}
	k = j - 16
	if uint32(B-f) <= uint32(f) {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if a5&4 != 0 {
		goto v
	}
	if u != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
k:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
x:
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+8))
	at = ba & 4
	if at != 0 {
		goto y
	}
	if uint32(d) <= uint32(q) {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	W = q
	X = bd + q*24 + 8
z:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if be != 0 {
		i = W
		goto l
	}
	av = W + 1
	if d != av {
		W = av
		X = X + 24
		goto z
	}
b:
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	az = bj + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = az
	bk = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if az < bk {
		goto x
	}
	goto a
q:
	aE = *(*int32)(unsafe.Add(a, uint32(j-40)))
	if uint32(f) < uint32(aE) {
		goto s
	}
	goto r
t:
	v = j - 16
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aI&4 != 0 {
		goto A
	}
	if s != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
m:
	*(*int32)(unsafe.Add(a, uint32(j-20))) = 0
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(v))) = A
	goto m
n:
	A = s
	goto g
B:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = 0
	z = aL + 8
C:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aM != 0 {
		A = y
		goto g
	}
	ad = y + 1
	if s != ad {
		y = ad
		z = z + 24
		goto C
	}
	goto n
D:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	w = 0
	x = aJ + 8
E:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aK != 0 {
		A = w
		goto g
	}
	ac = w + 1
	if s != ac {
		w = ac
		x = x + 16
		goto E
	}
	goto n
A:
	if s != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	goto m
u:
	ae = j - 16
F:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	n = *(*int32)(unsafe.Add(a, uint32(ae)))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	af = aN & 4
	if af != 0 {
		goto G
	}
	if uint32(c) <= uint32(n) {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	E = n
	F = aQ + n*24 + 8
H:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aR != 0 {
		h = E
		goto o
	}
	ah = E + 1
	if c != ah {
		E = ah
		F = F + 24
		goto H
	}
c:
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	al = aW + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	aX = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if al < aX {
		goto F
	}
	goto a
o:
	if uint32(c) <= uint32(h) {
		goto c
	}
	ai = c - 1
	if af != 0 {
		goto I
	}
	if h == ai {
		o = c
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	I = aT + h*24 + 32
	J = h + 1
J:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aV == 0 {
		goto K
	}
	o = J
d:
	*(*int32)(unsafe.Add(a, uint32(ae))) = o
	goto c
G:
	if uint32(c) <= uint32(n) {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = n
	D = aO + n<<4 + 8
L:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aP != 0 {
		h = C
		goto o
	}
	ag = C + 1
	if c != ag {
		C = ag
		D = D + 16
		goto L
	}
	goto c
M:
	G = aS + h<<4 + 24
	H = h + 1
N:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aU == 0 {
		goto O
	}
	o = H
	goto d
I:
	if h == ai {
		o = c
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	goto M
O:
	aj = H + 1
	if aj != c {
		G = G + 16
		H = aj
		goto N
	}
	o = c
	goto d
K:
	ak = J + 1
	if ak != c {
		I = I + 24
		J = ak
		goto J
	}
	o = c
	goto d
j:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(l) < uint32(t) {
		goto P
	}
Q:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	aq = a3 - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if a4 < aq {
		goto j
	}
	goto a
P:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aY&4 != 0 {
		goto R
	}
	if l == 0 {
		p = t
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	N = a0 + l*24 - 16
	O = 1 - l
S:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if a2 == 0 {
		goto T
	}
	p = 0 - O
e:
	*(*int32)(unsafe.Add(a, uint32(k))) = p
	goto Q
U:
	K = aZ + l<<4 - 8
	L = 1 - l
V:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if a1 == 0 {
		goto W
	}
	p = 0 - L
	goto e
R:
	if l == 0 {
		p = t
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	goto U
W:
	am = 1
	an = L + am
	if an != am {
		K = K - 16
		L = an
		goto V
	}
	p = t
	goto e
T:
	ao = 1
	ap = O + ao
	if ap != ao {
		N = N - 24
		O = ap
		goto S
	}
	p = t
	goto e
h:
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	goto k
p:
	T = u
	goto h
w:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	R = 0
	S = a8 + 8
X:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if a9 != 0 {
		T = R
		goto h
	}
	as = R + 1
	if u != as {
		R = as
		S = S + 24
		goto X
	}
	goto p
Y:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	P = 0
	Q = a6 + 8
Z:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if a7 != 0 {
		T = P
		goto h
	}
	ar = P + 1
	if u != ar {
		P = ar
		Q = Q + 16
		goto Z
	}
	goto p
v:
	if u != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	goto k
l:
	if uint32(d) <= uint32(i) {
		goto b
	}
	aw = d - 1
	if at != 0 {
		goto aa
	}
	if i == aw {
		r = d
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aa = bg + i*24 + 32
	ab = i + 1
ab:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if bi == 0 {
		goto ac
	}
	r = ab
f:
	*(*int32)(unsafe.Add(a, uint32(k))) = r
	goto b
y:
	if uint32(d) <= uint32(q) {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+16))
	U = q
	V = bb + q<<4 + 8
ad:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bc != 0 {
		i = U
		goto l
	}
	au = U + 1
	if d != au {
		U = au
		V = V + 16
		goto ad
	}
	goto b
ae:
	Y = bf + i<<4 + 24
	Z = i + 1
af:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if bh == 0 {
		goto ag
	}
	r = Z
	goto f
aa:
	if i == aw {
		r = d
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	goto ae
ag:
	ax = Z + 1
	if ax != d {
		Y = Y + 16
		Z = ax
		goto af
	}
	r = d
	goto f
ac:
	ay = ab + 1
	if ay != d {
		aa = aa + 24
		ab = ay
		goto ab
	}
	r = d
	goto f
}
func Fn7169(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var az, o, P, aA, Q, aB, R, r, S, T, U, V, W, aC, aD, s int32
	var t, u, X, Y, aE, aF, aG, Z, aH, v, aa, ab, ac, ad, aI, w int32
	var ae, aJ, af, aK, aL, aM, aN, b, x, ag, j, k, e, aO, ah, aP int32
	var y, z, aQ, ai, aR, A, B, aS, aj, p, ak, f, l, al, am, aT int32
	var n, an, c, g, aU, ao, C, aV, D, E, aW, ap, F, aX, G, H int32
	var aY, aq, d, ar, as, aZ, a0, I, J, a1, at, K, L, a2, au, h int32
	var i, av, aw, ax, a3, N, ay, a4, q, a5, O int32
	var a6 int64
	az = m.G0
	o = az - 16
	m.G0 = o
	P = 1
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aA != P {
		goto k
	}
	r = l0 + 48
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if uint32((S-7)&255) < 2 {
		goto l
	}
	T = 1
	U = r
	V = 9
	W = 6
m:
	Fn9525(m, V, T, 0, W, U)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto d
	}
n:
	m.G0 = o + 16
	return
l:
	if S&255 == 7 {
		goto o
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[56]))
	if t == s {
		w = s
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if X == 1 {
		ad = u
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(t)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+24)))
	if aE&252 == 204 {
		goto p
	}
	v = u
	aa = X
q:
	switch aa - 1 {
	case 0:
		ad = v
		goto f
	case 1:
		goto r
	default:
		w = s
	}
e:
	ae = w
s:
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	Fn8924(m, 0, 8192, 8909445, o)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	aK = *(*int32)(unsafe.Add(a, uint32(af)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+56))
	aM = m.T0[aL].(func(*base.Module, int32) int32)(m, af)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto d
	}
	b = aM
t:
	x = b + 32
u:
	ag = 2
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e = *(*int32)(unsafe.Add(a, uint32(x)))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ah = aO & 4
	if ah != 0 {
		goto v
	}
	if uint32(k) <= uint32(e) {
		f = j
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	A = e
	B = aR + e*24 + 8
w:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aS != 0 {
		p = A
		goto g
	}
	aj = A + 1
	if k != aj {
		A = aj
		B = B + 24
		goto w
	}
	f = j
a:
	l = f
x:
	if l == 0 {
		O = ag
		goto h
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if al == 12 {
		goto y
	}
	n = l
	an = al
z:
	if an == 0 {
		goto A
	}
	av = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if av&65280 == 0 {
		q = n
		goto i
	}
	if av&255 == 10 {
		goto B
	}
	N = n
C:
	ay = *(*int32)(unsafe.Add(a, uint32(N)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = a4 + 1
	q = N
i:
	a5 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a6 = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = a6
	O = a5
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = O
	goto n
k:
	Q = 1
	Fn9524(m, Q, Q)
	a = m.M
	aB = m.ExcPending
	if aB == 0 {
		R = 0
		T = R
		U = 0
		V = P
		W = R
		goto m
	}
d:
	return
o:
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	b = aD
	goto t
f:
	aI = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	w = aI + 16
	goto e
r:
	ab = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if ab != 0 {
		goto D
	}
	ac = 8675452
E:
	ae = ac
	goto s
p:
	aF = *(*int32)(unsafe.Add(a, _consts[79]))
	aG = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(aF+aG<<2)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	v = Z
	aa = aH
	goto q
D:
	ac = ab + 16
	goto E
g:
	if uint32(k) <= uint32(p) {
		f = j
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ah != 0 {
		goto F
	}
	f = ak + p*24
	goto a
v:
	if uint32(k) <= uint32(e) {
		f = j
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = e
	z = aP + e<<4 + 8
G:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aQ != 0 {
		p = y
		goto g
	}
	ai = y + 1
	if k != ai {
		y = ai
		z = z + 16
		goto G
	}
	f = j
	goto a
F:
	l = ak + p<<4
	goto x
y:
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(am)+8)))
	n = am
	an = aT
	goto z
A:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g = *(*int32)(unsafe.Add(a, uint32(x)))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ao = aU & 4
	if ao != 0 {
		goto H
	}
	F = -1
	if uint32(c) <= uint32(g) {
		i = F
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	G = g
	H = aX + g*24 + 8
I:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aY != 0 {
		d = G
		ar = F
		goto j
	}
	aq = G + 1
	if c != aq {
		G = aq
		H = H + 24
		goto I
	}
	i = F
b:
	if i == 0 {
		goto u
	}
	O = ag
	goto h
j:
	if uint32(c) <= uint32(d) {
		i = ar
		goto b
	}
	as = c - 1
	if ao != 0 {
		goto J
	}
	if d == as {
		h = c
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	K = a0 + d*24 + 32
	L = d + 1
K:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if a2 == 0 {
		goto L
	}
	h = L
c:
	*(*int32)(unsafe.Add(a, uint32(x))) = h
	i = 0
	goto b
H:
	C = -1
	if uint32(c) <= uint32(g) {
		i = C
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	D = g
	E = aV + g<<4 + 8
M:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aW != 0 {
		d = D
		ar = C
		goto j
	}
	ap = D + 1
	if c != ap {
		D = ap
		E = E + 16
		goto M
	}
	i = C
	goto b
N:
	I = aZ + d<<4 + 24
	J = d + 1
O:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if a1 == 0 {
		goto P
	}
	h = J
	goto c
J:
	if d == as {
		h = c
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	goto N
P:
	at = J + 1
	if at != c {
		I = I + 16
		J = at
		goto O
	}
	h = c
	goto c
L:
	au = L + 1
	if au != c {
		K = K + 24
		L = au
		goto K
	}
	h = c
	goto c
B:
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	ax = aw + 8
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+17)))
	if a3 == 0 {
		q = ax
		goto i
	}
	N = ax
	goto C
}
func Fn7325(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, v, h, w, e, x, y, i, j, z, k, l, n, o, A int32
	var p, B, q, C, r, D, s, b, t, c, E, F, G, H, d, I int32
	var u, J int32
	f = 0
	g = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != g {
		goto c
	}
	e = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 6 {
		goto d
	}
	i = 1
	j = Fn9542(m, e, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if j != 0 {
		p = j
		goto b
	}
	k = e
	l = 9
	n = i
	o = 4
e:
	Fn9525(m, l, n, 0, o, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return
b:
	B = *(*int32)(unsafe.Add(a, _consts[80]))
	q = Fn11323(m, B, p)
	a = m.M
	if q == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(C)+20))
	D = *(*int32)(unsafe.Add(a, _consts[57]))
	if r != 0 {
		goto g
	}
	s = D
h:
	b = s
i:
	if b == 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t&64 != 0 {
		goto k
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch c {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	if t&128 == 0 {
		goto n
	}
	d = Fn9485(m, c&-8+24)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	u = d + 16
	if c != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(c+u))) = uint8(J)
	return
c:
	h = 1
	Fn9524(m, h, h)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		k = f
		l = g
		n = f
		o = 0
		goto e
	}
a:
	return
d:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	p = y
	goto b
f:
	b = 0
	goto i
g:
	s = r
	goto h
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return
m:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	G = *(*int32)(unsafe.Add(a, uint32(F<<2)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	return
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	E = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	return
n:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return
o:
	base.MemoryCopy(m, u, b+16, c)
	goto p
}
func Fn7431(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, b, y, j, z, k, l, A, B, d, C, D, E, F, n, o int32
	var p, q, e, c, G, r, s, H, I, f, g, h, i, J, K, t int32
	var L, N, u, O, P, Q, v, R, S, T, U, w, V int32
	x = m.G0
	b = x - 16
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 2 {
		goto f
	}
	l = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 9 {
		goto g
	}
h:
	n = 1
	o = *(*int32)(unsafe.Add(a, _consts[12]))
	if o != 0 {
		goto i
	}
	p = 9
j:
	if o != 0 {
		goto k
	}
	q = 14
l:
	f = n
	g = p
	h = l
	i = q
c:
	Fn9525(m, g, f, 0, i, h)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
d:
	if t < 0 {
		goto m
	}
	Fn9208(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	u = 0
	O = Fn9238(m, c, 10, u, u)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto n
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = Fn9250(m, c, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto o
	}
	w = 3
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	Fn9211(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
q:
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = K
	goto d
f:
	j = 2
	Fn9524(m, j, j)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		k = 0
		f = k
		g = 1
		h = 0
		i = k
		goto c
	}
a:
	return
e:
	e = l0 - -64
	c = *(*int32)(unsafe.Add(a, uint32(d)+16))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if G == 4 {
		goto r
	}
	s = 2
	H = Fn9548(m, e, b+12, s)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto q
	}
	f = s
	g = 9
	h = e
	i = 0
	goto c
g:
	B = *(*int32)(unsafe.Add(a, _consts[82]))
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if B == C {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, _consts[83]))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if D == E {
		goto e
	}
	Fn9532(m, 1, 8868169, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto h
i:
	p = n
	goto j
k:
	q = 0
	goto l
r:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	t = r
	goto d
m:
	Fn9533(m, 2, 9211118, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
n:
	Fn9211(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	v = 0
	Fn8924(m, v, 2, 9287578, v)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	w = 2
	goto p
}
func Fn7612(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, i, w, f, j, k, l, x, n, o, p, q, y, r, s int32
	var t, z, u, A, B, e, c, d, C, v, D, b, E, F, G, H int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(g) {
		goto d
	}
	if g == 0 {
		goto b
	}
	f = l0 + 48
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if j == 6 {
		goto e
	}
	k = 1
	if j == k {
		goto b
	}
	l = Fn9542(m, f, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if l != 0 {
		s = l
		goto c
	}
	n = 9
	o = 5
	p = f
	q = k
f:
	Fn9525(m, n, q, 0, o, p)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return
b:
	b = Fn9459(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 21474836480
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	G = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	H = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(H)
	return
c:
	t = s + 16
	z = Fn27955(m, t)
	a = m.M
	u = Fn11249(m, 25635220, t, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if u != 0 {
		goto g
	}
	e = 0
h:
	if e == 0 {
		goto i
	}
	c = Fn27955(m, e)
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
	v = d + 16
	if c != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(c+v))) = uint8(D)
	return
e:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if r == 0 {
		goto b
	}
	s = r
	goto c
d:
	h = 1
	i = 0
	Fn9524(m, i, h)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		n = h
		o = i
		p = 0
		q = 0
		goto f
	}
a:
	return
g:
	B = *(*int32)(unsafe.Add(a, uint32(u)+48))
	e = B
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
j:
	base.MemoryCopy(m, v, e, c)
	goto k
}
func Fn7726(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ap, cH, cI, cC, c6, cJ, b8, cK, c7, c8, c9, da, b, cL, f, h int32
	var aq, cD, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, b9, i, j, ca, k, cb, l, n, o, p int32
	var q, r, s, t, u, v, aL, w, x, cc, y, cd, z, ce, A, B int32
	var C, D, E, F, G, H, I, J, K, aM, cf, cM, aN, aO, cg, aP int32
	var aQ, ch, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, d int32
	var ci, a4, cj, a5, ck, a6, cl, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, cm, cE, cN, cO, cP, cQ, cR, cS, db, cT, cU, cV, cW, cX, dc int32
	var dd, de, df, dg, c, cY, g, L, bh, cF, bi, bj, bk, bl, bm, bn int32
	var bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, cn, N int32
	var O, co, P, cp, Q, R, S, T, U, V, W, X, Y, Z, bC, aa int32
	var ab, cq, ac, cr, ad, cs, ae, af, ag, ah, ai, aj, ak, al, am, an int32
	var ao, bD, ct, cZ, bE, bF, cu, bG, bH, cv, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, e, cw, bV, cx, bW, cy, bX, cz, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, cA, cG, c0, c1, c2, c3, c4 int32
	var c5, dh, di, cB, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du int32
	var dv, dw, dx, dy, dz, dA int32
	ap = l1 + 24
	cH = *(*int32)(unsafe.Add(a, uint32(l1)))
	cI = 63
	cC = cH & cI
	c6 = 128
	*(*uint8)(unsafe.Add(a, uint32(ap+cC))) = uint8(c6)
	cJ = cC + 1
	b8 = cC ^ cI
	if 7 < uint32(b8) {
		cT = b8
		cU = cH
		cV = cJ
	} else {
		if b8 != 0 {
			base.MemoryFill(m, ap+cJ, int32(0), b8)
		} else {
		}
		cK = 64
		c7 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		c8 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		c9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		da = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		b = ap
		cL = cK
		f = c9
		h = c8
		aq = c7
		cD = da
		for {
			ar = *(*int32)(unsafe.Add(a, uint32(b)))
			*(*int32)(unsafe.Add(a, uint32(l1)+88)) = ar
			as = 4
			at = *(*int32)(unsafe.Add(a, uint32(b+as)))
			*(*int32)(unsafe.Add(a, uint32(l1)+92)) = at
			au = *(*int32)(unsafe.Add(a, uint32(b+8)))
			*(*int32)(unsafe.Add(a, uint32(l1)+96)) = au
			av = 12
			aw = *(*int32)(unsafe.Add(a, uint32(b+av)))
			*(*int32)(unsafe.Add(a, uint32(l1)+100)) = aw
			ax = 16
			ay = *(*int32)(unsafe.Add(a, uint32(b+ax)))
			*(*int32)(unsafe.Add(a, uint32(l1)+104)) = ay
			az = 20
			aA = *(*int32)(unsafe.Add(a, uint32(b+az)))
			*(*int32)(unsafe.Add(a, uint32(l1)+108)) = aA
			aB = *(*int32)(unsafe.Add(a, uint32(b+24)))
			*(*int32)(unsafe.Add(a, uint32(l1)+112)) = aB
			aC = *(*int32)(unsafe.Add(a, uint32(b+28)))
			*(*int32)(unsafe.Add(a, uint32(l1)+116)) = aC
			aD = *(*int32)(unsafe.Add(a, uint32(b+32)))
			*(*int32)(unsafe.Add(a, uint32(l1)+120)) = aD
			aE = *(*int32)(unsafe.Add(a, uint32(b+36)))
			*(*int32)(unsafe.Add(a, uint32(l1)+124)) = aE
			aF = *(*int32)(unsafe.Add(a, uint32(b+40)))
			*(*int32)(unsafe.Add(a, uint32(l1)+128)) = aF
			aG = *(*int32)(unsafe.Add(a, uint32(b+44)))
			*(*int32)(unsafe.Add(a, uint32(l1)+132)) = aG
			aH = *(*int32)(unsafe.Add(a, uint32(b+48)))
			*(*int32)(unsafe.Add(a, uint32(l1)+136)) = aH
			aI = *(*int32)(unsafe.Add(a, uint32(b+52)))
			*(*int32)(unsafe.Add(a, uint32(l1)+140)) = aI
			aJ = *(*int32)(unsafe.Add(a, uint32(b+56)))
			*(*int32)(unsafe.Add(a, uint32(l1)+144)) = aJ
			aK = *(*int32)(unsafe.Add(a, uint32(b+60)))
			*(*int32)(unsafe.Add(a, uint32(l1)+148)) = aK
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
			cM = aM ^ cf
			aN = base.I32_rotl(J+aH+(K&cM^aM)-1926607734, az) + cf
			aO = base.I32_rotl(K+aA+(cM^aN)-378558, as) + aN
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
			cN = f + cE + base.I32_rotl(bf+aE+(cE|(bg^d)^cm)-343485551, cl)
			cO = cE + h
			cP = cm + aq
			cQ = bg + cD
			cR = -64
			cS = cL + cR
			if cS != 0 {
				b = b - cR
				cL = cS
				f = cN
				h = cO
				aq = cP
				cD = cQ
				continue
			}
			break
			break
		}
		*(*int32)(unsafe.Add(a, uint32(l1)+20)) = cP
		*(*int32)(unsafe.Add(a, uint32(l1)+16)) = cO
		*(*int32)(unsafe.Add(a, uint32(l1)+12)) = cN
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cQ
		db = *(*int32)(unsafe.Add(a, uint32(l1)))
		cT = cK
		cU = db
		cV = 0
	}
	cW = cT - 8
	if cW != 0 {
		base.MemoryFill(m, ap+cV, int32(0), cW)
	} else {
	}
	cX = cU << 3
	*(*int32)(unsafe.Add(a, uint32(l1)+80)) = cX
	*(*int32)(unsafe.Add(a, uint32(l1))) = cX
	dc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	de = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	df = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = ap
	cY = 64
	g = df
	L = de
	bh = dd
	cF = dg
	for {
		bi = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(l1)+88)) = bi
		bj = 4
		bk = *(*int32)(unsafe.Add(a, uint32(c+bj)))
		*(*int32)(unsafe.Add(a, uint32(l1)+92)) = bk
		bl = *(*int32)(unsafe.Add(a, uint32(c+8)))
		*(*int32)(unsafe.Add(a, uint32(l1)+96)) = bl
		bm = 12
		bn = *(*int32)(unsafe.Add(a, uint32(c+bm)))
		*(*int32)(unsafe.Add(a, uint32(l1)+100)) = bn
		bo = 16
		bp = *(*int32)(unsafe.Add(a, uint32(c+bo)))
		*(*int32)(unsafe.Add(a, uint32(l1)+104)) = bp
		bq = 20
		br = *(*int32)(unsafe.Add(a, uint32(c+bq)))
		*(*int32)(unsafe.Add(a, uint32(l1)+108)) = br
		bs = *(*int32)(unsafe.Add(a, uint32(c+24)))
		*(*int32)(unsafe.Add(a, uint32(l1)+112)) = bs
		bt = *(*int32)(unsafe.Add(a, uint32(c+28)))
		*(*int32)(unsafe.Add(a, uint32(l1)+116)) = bt
		bu = *(*int32)(unsafe.Add(a, uint32(c+32)))
		*(*int32)(unsafe.Add(a, uint32(l1)+120)) = bu
		bv = *(*int32)(unsafe.Add(a, uint32(c+36)))
		*(*int32)(unsafe.Add(a, uint32(l1)+124)) = bv
		bw = *(*int32)(unsafe.Add(a, uint32(c+40)))
		*(*int32)(unsafe.Add(a, uint32(l1)+128)) = bw
		bx = *(*int32)(unsafe.Add(a, uint32(c+44)))
		*(*int32)(unsafe.Add(a, uint32(l1)+132)) = bx
		by = *(*int32)(unsafe.Add(a, uint32(c+48)))
		*(*int32)(unsafe.Add(a, uint32(l1)+136)) = by
		bz = *(*int32)(unsafe.Add(a, uint32(c+52)))
		*(*int32)(unsafe.Add(a, uint32(l1)+140)) = bz
		bA = *(*int32)(unsafe.Add(a, uint32(c+56)))
		*(*int32)(unsafe.Add(a, uint32(l1)+144)) = bA
		bB = *(*int32)(unsafe.Add(a, uint32(c+60)))
		*(*int32)(unsafe.Add(a, uint32(l1)+148)) = bB
		cn = 7
		N = base.I32_rotl(bi+(cF+(g&(L^bh)^bh))-680876936, cn) + g
		O = base.I32_rotl(bh+bk+(N&(g^L)^L)-389564586, bm) + N
		co = 17
		P = base.I32_rotl(L+bl+(O&(N^g)^g)+606105819, co) + O
		cp = 22
		Q = base.I32_rotl(g+bn+(P&(N^O)^N)-1044525330, cp) + P
		R = base.I32_rotl(N+bp+(Q&(O^P)^O)-176418897, cn) + Q
		S = base.I32_rotl(O+br+(R&(Q^P)^P)+1200080426, bm) + R
		T = base.I32_rotl(bs+P+(S&(Q^R)^Q)-1473231341, co) + S
		U = base.I32_rotl(Q+bt+(T&(R^S)^R)-45705983, cp) + T
		V = base.I32_rotl(R+bu+(U&(S^T)^S)+1770035416, cn) + U
		W = base.I32_rotl(S+bv+(V&(U^T)^T)-1958414417, bm) + V
		X = base.I32_rotl(bw+T+(W&(U^V)^U)-42063, co) + W
		Y = base.I32_rotl(U+bx+(X&(V^W)^V)-1990404162, cp) + X
		Z = base.I32_rotl(V+by+(Y&(W^X)^W)+1804603682, cn) + Y
		bC = base.I32_rotl(W+bz+(Z&(Y^X)^X)-40341101, bm) + Z
		aa = base.I32_rotl(bA+X+(bC&(Y^Z)^Y)-1502002290, co) + bC
		ab = base.I32_rotl(Y+bB+(aa&(Z^bC)^Z)+1236535329, cp) + aa
		cq = 5
		ac = base.I32_rotl(Z+bk+((ab^aa)&bC^aa)-165796510, cq) + ab
		cr = 9
		ad = base.I32_rotl(bC+bs+((ac^ab)&aa^ab)-1069501632, cr) + ac
		cs = 14
		ae = base.I32_rotl(bx+aa+((ad^ac)&ab^ac)+643717713, cs) + ad
		af = base.I32_rotl(ab+bi+((ad^ae)&ac^ad)-373897302, bq) + ae
		ag = base.I32_rotl(ac+br+((af^ae)&ad^ae)-701558691, cq) + af
		ah = base.I32_rotl(ad+bw+((ag^af)&ae^af)+38016083, cr) + ag
		ai = base.I32_rotl(bB+ae+((ah^ag)&af^ag)-660478335, cs) + ah
		aj = base.I32_rotl(af+bp+((ah^ai)&ag^ah)-405537848, bq) + ai
		ak = base.I32_rotl(ag+bv+((aj^ai)&ah^ai)+568446438, cq) + aj
		al = base.I32_rotl(ah+bA+((ak^aj)&ai^aj)-1019803690, cr) + ak
		am = base.I32_rotl(bn+ai+((al^ak)&aj^ak)-187363961, cs) + al
		an = base.I32_rotl(aj+bu+((al^am)&ak^al)+1163531501, bq) + am
		ao = base.I32_rotl(ak+bz+((an^am)&al^am)-1444681467, cq) + an
		bD = base.I32_rotl(al+bl+((ao^an)&am^an)-51403784, cr) + ao
		ct = base.I32_rotl(bt+am+((bD^ao)&an^ao)+1735328473, cs) + bD
		cZ = bD ^ ct
		bE = base.I32_rotl(an+by+(ao&cZ^bD)-1926607734, bq) + ct
		bF = base.I32_rotl(ao+br+(cZ^bE)-378558, bj) + bE
		cu = 11
		bG = base.I32_rotl(bD+bu+(bE^ct^bF)-2022574463, cu) + bF
		bH = base.I32_rotl(bx+ct+(bF^bE^bG)+1839030562, bo) + bG
		cv = 23
		bI = base.I32_rotl(bE+bA+(bF^bG^bH)-35309556, cv) + bH
		bJ = base.I32_rotl(bF+bk+(bI^(bG^bH))-1530992060, bj) + bI
		bK = base.I32_rotl(bG+bp+(bI^bH^bJ)+1272893353, cu) + bJ
		bL = base.I32_rotl(bt+bH+(bJ^bI^bK)-155497632, bo) + bK
		bM = base.I32_rotl(bI+bw+(bJ^bK^bL)-1094730640, cv) + bL
		bN = base.I32_rotl(bJ+bz+(bM^(bK^bL))+681279174, bj) + bM
		bO = base.I32_rotl(bK+bi+(bM^bL^bN)-358537222, cu) + bN
		bP = base.I32_rotl(bn+bL+(bN^bM^bO)-722521979, bo) + bO
		bQ = base.I32_rotl(bM+bs+(bN^bO^bP)+76029189, cv) + bP
		bR = base.I32_rotl(bN+bv+(bQ^(bO^bP))-640364487, bj) + bQ
		bS = base.I32_rotl(bO+by+(bQ^bP^bR)-421815835, cu) + bR
		bT = base.I32_rotl(bB+bP+(bR^bQ^bS)+530742520, bo) + bS
		bU = base.I32_rotl(bQ+bl+(bR^bS^bT)-995338651, cv) + bT
		e = -1
		cw = 6
		bV = base.I32_rotl(bR+bi+(bU|(bS^e)^bT)-198630844, cw) + bU
		cx = 10
		bW = base.I32_rotl(bS+bt+(bV|(bT^e)^bU)+1126891415, cx) + bV
		cy = 15
		bX = base.I32_rotl(bA+bT+(bW|(bU^e)^bV)-1416354905, cy) + bW
		cz = 21
		bY = base.I32_rotl(bU+br+(bX|(bV^e)^bW)-57434055, cz) + bX
		bZ = base.I32_rotl(bV+by+(bY|(bW^e)^bX)+1700485571, cw) + bY
		b0 = base.I32_rotl(bW+bn+(bZ|(bX^e)^bY)-1894986606, cx) + bZ
		b1 = base.I32_rotl(bw+bX+(b0|(bY^e)^bZ)-1051523, cy) + b0
		b2 = base.I32_rotl(bY+bk+(b1|(bZ^e)^b0)-2054922799, cz) + b1
		b3 = base.I32_rotl(bZ+bu+(b2|(b0^e)^b1)+1873313359, cw) + b2
		b4 = base.I32_rotl(b0+bB+(b3|(b1^e)^b2)-30611744, cx) + b3
		b5 = base.I32_rotl(bs+b1+(b4|(b2^e)^b3)-1560198380, cy) + b4
		b6 = base.I32_rotl(b2+bz+(b5|(b3^e)^b4)+1309151649, cz) + b5
		b7 = base.I32_rotl(b3+bp+(b6|(b4^e)^b5)-145523070, cw) + b6
		cA = base.I32_rotl(b4+bx+(b7|(b5^e)^b6)-1120210379, cx) + b7
		cG = base.I32_rotl(bl+b5+(cA|(b6^e)^b7)+718787259, cy) + cA
		c0 = g + cG + base.I32_rotl(b6+bv+(cG|(b7^e)^cA)-343485551, cz)
		c1 = cG + L
		c2 = cA + bh
		c3 = b7 + cF
		c4 = -64
		c5 = cY + c4
		if c5 != 0 {
			c = c - c4
			cY = c5
			g = c0
			L = c1
			bh = c2
			cF = c3
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = c2
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = c1
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = c3
	dh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(dh)
	di = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cB = 8
	dj = int32(uint32(di) >> (uint(cB) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(dj)
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+10)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(dk)
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(dl)
	dm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(dm)
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	do = int32(uint32(dn) >> (uint(cB) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(do)
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+14)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(dp)
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(dq)
	dr = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(dr)
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dt = int32(uint32(ds) >> (uint(cB) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(dt)
	du = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+18)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(du)
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(dv)
	dw = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(dw)
	dx = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dy = int32(uint32(dx) >> (uint(cB) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(dy)
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+22)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(dz)
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+23)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(dA)
	base.MemoryFill(m, l1, int32(0), int32(152))
	return
}
func Fn7906(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, E, l, F, n, h, G, H, o, p, I, q, r, s, t, J int32
	var i, b, c, K, u, d, L, e, f, j, v, w, x, y, z, A int32
	var B, C, N, D, g, O int32
	k = 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != k {
		goto c
	}
	h = l0 + 48
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G == 6 {
		goto d
	}
	o = 1
	p = Fn9542(m, h, o)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if p != 0 {
		i = p
		goto b
	}
	q = o
	r = 9
	s = h
	t = 4
e:
	Fn9525(m, r, q, 0, t, s)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c = Fn9485(m, b&-8+24)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	d = c + 16
	if b != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(b+d))) = uint8(L)
	if b != 0 {
		goto h
	}
	D = u
	g = d
i:
	if D+d != g {
		goto j
	}
k:
	return
c:
	l = 1
	Fn9524(m, l, l)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		n = 0
		q = n
		r = k
		s = 0
		t = n
		goto e
	}
a:
	return
d:
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	i = H
	goto b
f:
	base.MemoryCopy(m, d, i+16, b)
	goto g
h:
	e = d
	f = d
	j = b
l:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if v == 92 {
		goto m
	}
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(v)
	y = -1
	z = e + 1
n:
	A = f + 1
	B = y + j
	if B != 0 {
		e = z
		f = A
		j = B
		goto l
	}
	C = A
o:
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = N
	g = C
	goto i
m:
	if j == 1 {
		C = f
		goto o
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if w != 48 {
		goto p
	}
	x = 0
q:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(x)
	y = -2
	z = e + 2
	goto n
p:
	x = w
	goto q
j:
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g - d
	goto k
}
func Fn7941(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, C, b, D, k, E, c, F, l, n, G, o, H, d, p, q int32
	var I, r, s, f, J, K, t, L, N, g, O, P, u, Q, R, v int32
	var w, h, i, j, x, y, z, A, S, B, T, U, V int32
	e = 0
	C = m.G0
	b = C - 16
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D != 3 {
		goto e
	}
	c = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if F != 6 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o != 0 {
		d = o
		goto b
	}
	H = *(*int32)(unsafe.Add(a, 12))
	r = 0
	s = H
g:
	f = l0 - -64
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if J == 4 {
		goto h
	}
	t = 2
	L = Fn9548(m, f, b+12, t)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		v = f
		w = t
		goto i
	}
j:
	g = l0 + 80
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if O == 4 {
		goto k
	}
	u = 3
	Q = Fn9548(m, g, b+8, u)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto c
	}
	v = g
	w = u
i:
	h = v
	i = w
	j = 0
d:
	x = h
	y = i
	z = j
	A = 9
l:
	Fn9525(m, A, y, 0, z, x)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
m:
	m.G0 = b + 16
	return
c:
	B = *(*int32)(unsafe.Add(a, _consts[86]))
	if B != 0 {
		goto n
	}
o:
	T = Fn9496(m, r+16, s)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = T
	V = 1
	*(*uint8)(unsafe.Add(a, _consts[87])) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto m
e:
	k = 3
	Fn9524(m, k, k)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		x = e
		y = e
		z = e
		A = 1
		goto l
	}
a:
	return
b:
	p = 16
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = Fn27955(m, d+p)
	a = m.M
	if q == I {
		r = d
		s = q
		goto g
	}
	h = c
	i = 1
	j = p
	goto d
f:
	l = 1
	n = Fn9542(m, c, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if n != 0 {
		d = n
		goto b
	}
	h = c
	i = l
	j = 16
	goto d
h:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	goto j
k:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	goto c
n:
	Fn27978(m, B)
	a = m.M
	goto o
}
func Fn7980(m *base.Module, l0 int32) {
	a := m.M
	var b, q, r, i, s, c, t, u, j, v, d, w, x, k, y, e int32
	var z, A, l, B, f, C, D, n, E, g, F, G, o, H, h, I int32
	var J, p, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if q&64 != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	i = r - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto b
	}
	Fn9438(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if t&64 != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	j = u - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto c
	}
	Fn9438(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
		goto d
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if w&64 != 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	k = x - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	Fn9438(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto e
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if z&64 != 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	l = A - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l != 0 {
		goto e
	}
	Fn9438(m, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f == 0 {
		goto f
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if C&64 != 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	n = D - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		goto f
	}
	Fn9438(m, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == 0 {
		goto g
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if F&64 != 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	o = G - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	if o != 0 {
		goto g
	}
	Fn9438(m, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h == 0 {
		goto h
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if I&64 != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	p = J - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	if p != 0 {
		goto h
	}
	Fn9438(m, h)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	Fn9438(m, l0)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		return
	}
a:
	return
}
func Fn8516(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aj, b, ak, al, am, an, ao, ap, y, c, aq, ar, N, as, at, au int32
	var av, aw, f, z, O, P, o, ax, p, Q, ay, R, az, q, aA, A int32
	var B, C, S, T, U, D, V, E, r, W, aB, X, Y, Z, k, aC int32
	var g, aD, d, aa, aE, s, aF, ab, ac, ad, aG, aH, F, aI, G, t int32
	var aJ, u, H, aK, l, i, h, aL, ae, aM, e, af, aN, I, aO, ag int32
	var ah, aP, ai, aQ, J, v, aR, w, K, aS, x, n, L int32
	var j int64
	aj = m.G0
	b = aj - 48
	m.G0 = b
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	al = Fn9560(m, ak, 8514385, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == -1 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if an == 0 {
		goto t
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, uint32(ap-32)))
	if y != 0 {
		goto u
	}
v:
	Fn11873(m, 8490889, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
t:
	Fn9538(m, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
w:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(y)+14)))
	if ar == 1 {
		goto x
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if 65536 <= uint32(at) {
		goto y
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	j = Fn27593(m, c, av, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if j < 0 {
		goto z
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+40))
	z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	O = b + 44
	P = 64
	o = 0
	ax = m.G0
	p = ax - 16
	m.G0 = p
	Q = Fn27541(m, c, j, P, o)
	a = m.M
	if Q == o {
		q = o
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	R = Fn27671(m, ay, p+12, P, c+8)
	a = m.M
	if R == 0 {
		q = o
		goto h
	}
	if O != 0 {
		goto A
	}
B:
	q = R
h:
	m.G0 = p + 16
	if q == 0 {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aA != f {
		goto i
	}
	A = 0
	if f == A {
		E = A
		goto j
	}
	B = q
	C = z
	S = f
C:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if T == U {
		goto D
	}
	E = T - U
j:
	if E == 0 {
		goto g
	}
i:
	if f != 0 {
		goto E
	}
	h = 0
	aL = Fn27541(m, c, j, h, h)
	a = m.M
	if aL == h {
		x = -1
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ae&2 != 0 {
		goto F
	}
	if ae&8 != 0 {
		goto G
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+64))
	e = aM + base.I32_wrap_i64(j)<<4
	af = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if af != 0 {
		goto H
	}
I:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if ag == 0 {
		goto k
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	if ah == 0 {
		goto k
	}
	aP = Fn27669(m, ah, h)
	a = m.M
	if aP != 0 {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ai != 0 {
		v = ai
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	J = Fn27535(m, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = J
	if J != 0 {
		v = J
		goto m
	}
	Fn27552(m, c+8, 14, 0)
	a = m.M
	Fn27670(m, h)
	a = m.M
	n = -1
f:
	if n == 0 {
		goto g
	}
	L = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = L
	goto b
u:
	c = *(*int32)(unsafe.Add(a, uint32(y)))
	if c != 0 {
		goto w
	}
	goto v
x:
	N = 0
	Fn11869(m, N, 8915667, N)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
y:
	Fn9533(m, 2, 8541821, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	L = 3
	goto n
A:
	az = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(O))) = az
	goto B
D:
	D = 1
	V = S - D
	if V != 0 {
		B = B + D
		C = C + D
		S = V
		goto C
	}
	E = A
	goto j
E:
	r = 0
	W = -1
	aB = Fn27541(m, c, j, r, r)
	a = m.M
	if aB == r {
		l = W
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if X&2 != 0 {
		goto J
	}
	if X&8 != 0 {
		goto K
	}
	if z != 0 {
		goto o
	}
	if f == 0 {
		goto o
	}
	Fn27552(m, c+8, 18, 0)
	a = m.M
	i = -1
d:
	if i == 0 {
		goto g
	}
	L = 2
	goto n
c:
	i = l
	goto d
J:
	Fn27552(m, c+8, 25, 0)
	a = m.M
	i = -1
	goto d
K:
	Fn27552(m, c+8, 34, 0)
	a = m.M
	i = -1
	goto d
o:
	Y = 0
	if f == Y {
		g = r
		goto p
	}
	Z = 0
	k = Fn27673(m, z, f, Z, c+8)
	a = m.M
	if k == Z {
		l = W
		goto c
	}
	aC = Fn27679(m, k, 0)
	a = m.M
	if aC != 3 {
		g = k
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 2
	g = k
p:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+64))
	d = aD + base.I32_wrap_i64(j)<<4
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aa != 0 {
		goto L
	}
	ab = Y
M:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if ac == 0 {
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	if ad == 0 {
		goto q
	}
	aG = Fn27669(m, ad, g)
	a = m.M
	if aG != 0 {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = aH
N:
	if F != 0 {
		t = F
		goto s
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	G = Fn27535(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = G
	if G != 0 {
		t = G
		goto s
	}
	Fn27552(m, c+8, 14, 0)
	a = m.M
	Fn27670(m, g)
	a = m.M
	i = -1
	goto d
L:
	aE = *(*int32)(unsafe.Add(a, uint32(aa)+56))
	Fn27670(m, aE)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(s)+56)) = 0
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aF & -5
	ab = s
	goto M
r:
	Fn27670(m, g)
	a = m.M
	u = 0
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if H == u {
		l = u
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(H)))
	if aK != 0 {
		l = u
		goto c
	}
	Fn27537(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	l = u
	goto c
q:
	if g == 0 {
		goto r
	}
	F = ab
	goto N
s:
	*(*int32)(unsafe.Add(a, uint32(t)+56)) = g
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ | 4
	i = 0
	goto d
e:
	n = x
	goto f
F:
	Fn27552(m, c+8, 25, 0)
	a = m.M
	n = -1
	goto f
G:
	Fn27552(m, c+8, 34, 0)
	a = m.M
	n = -1
	goto f
H:
	aN = *(*int32)(unsafe.Add(a, uint32(af)+56))
	Fn27670(m, aN)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(I)+56)) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aO & -5
	goto I
l:
	Fn27670(m, h)
	a = m.M
	w = 0
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if K == w {
		x = w
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(K)))
	if aS != 0 {
		x = w
		goto e
	}
	Fn27537(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	x = w
	goto e
k:
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(v)+56)) = h
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aR | 4
	n = 0
	goto f
}
func Fn8520(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, q, r, g, e, s, t, u, v, w, x, h, i int32
	var j, f, y, z, k, A, c, B, C, D, E, F, G, d, H, I int32
	var J, K, L int32
	var l int64
	n = m.G0
	b = n - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 32
	p = Fn9560(m, o, 8701570, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(r-32)))
	if g != 0 {
		goto d
	}
e:
	Fn11873(m, 8490889, 0)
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
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if t == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+32))
	l = Fn27593(m, e, v, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= l {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	if e != 0 {
		goto f
	}
	goto e
g:
	Fn9538(m, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
j:
	A = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if B != 0 {
		goto k
	}
	Fn11797(m, c+8)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 4
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
l:
	G = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if H != 0 {
		goto m
	}
	Fn11797(m, d+8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 4
	L = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = b + 27
	i = b + 20
	j = 0
	f = Fn27541(m, e, l, x, j)
	a = m.M
	if f == j {
		goto n
	}
	if h != 0 {
		goto o
	}
p:
	if i != 0 {
		goto q
	}
r:
	k = 0
s:
	if 0 <= k {
		goto j
	}
	goto i
n:
	k = -1
	goto s
o:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(y)
	goto p
q:
	z = *(*int32)(unsafe.Add(a, uint32(f)+68))
	*(*int32)(unsafe.Add(a, uint32(i))) = z
	goto r
k:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	Fn9634(m, c, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto l
m:
	I = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn9634(m, d, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn8564(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, b, o, e, f, x, y, h, z, i, A, B, C, p, d, q int32
	var D, j, E, F, G, H, g, r, s, t, c, k, I, l, n, J int32
	var u, K, L, v, N int32
	var O int64
	_ = A
	w = m.G0
	b = w - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	o = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	e = l0
	f = 0
d:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if f != 0 {
		goto e
	}
	i = 1
f:
	A = Fn11736(m, b+8, i, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = C
	d = i
g:
	*(*uint8)(unsafe.Add(a, uint32(p+d+15))) = uint8(x)
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = d
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if D != 0 {
		e = e + 1
		f = q
		goto d
	}
	if o&1 != 0 {
		goto h
	}
	j = d
i:
	if l1 != 0 {
		goto j
	}
	G = Fn9485(m, j)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = G
k:
	r = base.B2i32(g != 0) & o
	if r != 0 {
		goto l
	}
	s = 0
m:
	t = s + g
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k != 0 {
		goto n
	}
o:
	if r == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	I = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	if I != 1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[90]))
	if l == 0 {
		goto b
	}
	if l1 != 0 {
		goto p
	}
	n = 83
q:
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == J {
		goto b
	}
	u = l + n<<3
	O = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = O + 1
b:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if K&64 != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	v = L - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto c
	}
	Fn9438(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return t
e:
	y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	h = y + 1
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(h) < uint32(z) {
		p = f
		d = h
		goto g
	}
	i = h
	goto f
a:
	return 0
h:
	j = d + 8
	goto i
j:
	E = Fn9436(m, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = E
	goto k
l:
	s = 8
	goto m
n:
	base.MemoryCopy(m, t, c+16, k)
	goto o
p:
	n = 84
	goto q
}
func Fn9090(m *base.Module) {
	a := m.M
	var k, B, d, l, g, b, C, e, n, o, p, c, q, r, f, h int32
	var s, t, u, v, w, i, x, y, D, z, E, F, G, H, j, I int32
	var A, J int32
	k = 0
	B = m.G0
	d = B - 16
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, _consts[91]))
	g = Fn27955(m, l)
	a = m.M
	b = Fn9495(m, l, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if g == 0 {
		goto f
	}
	e = 0
	n = g
	o = k
g:
	p = e + b
	c = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	q = c - 32
	if 27 < uint32(q) {
		goto b
	}
	if int32(1)<<(uint(q)%32)&134221825 == 0 {
		goto b
	}
	f = e
	h = c
	s = 0
h:
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(s)
	t = e + 1
	u = b + t
	if uint32(u) < uint32(b+f) {
		e = t
		n = f
		o = h
		goto g
	}
	v = f
	w = u
	i = h
i:
	x = Fn11250(m, 25634616, b, v)
	a = m.M
	if x != 0 {
		goto j
	}
	z = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = z
	E = *(*int32)(unsafe.Add(a, _consts[93]))
	if E != 0 {
		j = z
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	F = *(*int32)(unsafe.Add(a, _consts[95]))
	m.T0[F].(func(*base.Module, int32, int32, int32))(m, 2, 9265032, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn9438(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
d:
	m.G0 = d + 16
	return
a:
	return
f:
	v = 0
	w = b
	i = k
	goto i
b:
	if uint32(c-65) < 26 {
		goto k
	}
	r = c
l:
	f = n
	h = o
	s = r
	goto h
k:
	r = c | 32
	goto l
c:
	if i&255 != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, _consts[94])) = b
	if j != 0 {
		goto o
	}
e:
	A = *(*int32)(unsafe.Add(a, _consts[93]))
	if A == 0 {
		goto d
	}
	m.T0[A].(func(*base.Module))(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto d
j:
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, _consts[92])) = y
	D = *(*int32)(unsafe.Add(a, uint32(y)+8))
	j = D
	goto c
m:
	*(*uint8)(unsafe.Add(a, uint32(w-1))) = uint8(i)
	goto n
o:
	m.T0[j].(func(*base.Module))(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn9281(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, e, b, z, A, B, C, D, E, c, F, G, H, I, q, J int32
	var K, L, N, r, h, d, s, O, P, i, j, Q, t, k, u, f int32
	var g, R, v, S, T, w, l, x, n, o, U, V, W, X, Y, y int32
	var Z, aa int32
	_ = O
	p = 0
	e = m.G0
	b = e + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + -4
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + -8
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e + -12
	A = Fn9560(m, z, 8701687, e+-32)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == -1 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	D = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if D&268435539 != 0 {
		goto g
	}
	c = Fn9493(m, 1, 20)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 23126512
	G = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	H = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H & 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c
	I = *(*int32)(unsafe.Add(a, _consts[96]))
	q = Fn11500(m, c, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	L = Fn9257(m, K, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, _consts[97]))
	if r != 0 {
		goto i
	}
	h = 25634944
j:
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if s == 0 {
		goto k
	}
	i = s
l:
	j = *(*int32)(unsafe.Add(a, uint32(h)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	t = *(*int32)(unsafe.Add(a, uint32(j+(Q|i)<<2)))
	if t == -1 {
		goto m
	}
	k = t + j
	u = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if u == d {
		n = k
		goto d
	}
	f = k
	g = u
n:
	R = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if R != i {
		goto c
	}
	if g == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if v != S {
		goto c
	}
	T = Fn27942(m, g+16, d+16, v)
	a = m.M
	if T == 0 {
		n = f
		goto d
	}
c:
	w = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if w == -1 {
		goto o
	}
	l = w + j
	x = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if x != d {
		f = l
		g = x
		goto n
	}
	n = l
d:
	o = n
e:
	if o != 0 {
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	y = 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y + y
	*(*int32)(unsafe.Add(a, uint32(b))) = X + y
	Fn9215(m, c, 0, 8, 2, 1, 45, 9213919, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
f:
	Fn11497(m, q)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b - -64
	return
a:
	return
g:
	Fn9533(m, 2, 8513550, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	goto b
i:
	h = r
	goto j
k:
	O = Fn11765(m, d)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = P
	goto l
m:
	o = 0
	goto e
o:
	o = 0
	goto e
p:
	U = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U + 16
	Fn9215(m, c, 0, 8, 2, 1, 45, 9223099, e+-48)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn9341(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, g, v, K, L, N, O, P, w, Q, R, S, T, U, V, W int32
	var X, Y, Z, h, aa, ab, ac, x, e, k, i, ad, l, n, d, y int32
	var o, z, p, A, q, B, C, D, r, ae, E, s, F, G, j, af int32
	var c, ag, ah, ai, aj, ak, f int32
	var b, H, t, I, al, u float64
	_, _, _, _, _, _, _ = O, R, U, Y, ab, ah, aj
	J = m.G0
	g = J - 16
	m.G0 = g
	v = -1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch K - 1 {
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
	default:
		f = v
	}
d:
	m.G0 = g + 16
	return f
c:
	f = 0
	goto d
l:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < k {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if k <= 47 {
		goto m
	}
n:
	l = e + 16
	n = g + 12
	d = 0
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	o = base.B2i32(y == 45)
	z = l + o
	p = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	if base.B2i32(p == 48)&base.B2i32(2 <= uint32(i)) != 0 {
		c = d
		goto a
	}
	A = i - o
	if 10 < A {
		c = d
		goto a
	}
	if base.B2i32(A == 10)&base.B2i32(51 <= p) != 0 {
		c = d
		goto a
	}
	q = p - 48
	*(*int32)(unsafe.Add(a, uint32(n))) = q
	if y == 45 {
		goto o
	}
	B = 1
p:
	if i != B {
		goto q
	}
	j = q
r:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if af == 45 {
		goto s
	}
	if j < 0 {
		c = d
		goto a
	}
t:
	c = 1
a:
	if c == 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ah = Fn11311(m, x, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	goto c
k:
	b = *(*float64)(unsafe.Add(a, uint32(l1)))
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(b)<<1) {
		goto u
	}
	if base.F64_lt(b, float64(-2.147483648e+09))|base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		goto v
	}
	u = b
	h = base.I32_trunc_sat_f64_s(b)
f:
	if base.F64_ne(u, base.F64_convert_i32_s(h)) != 0 {
		f = v
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = Fn11311(m, aa, h)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	goto c
j:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = Fn11311(m, W, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	goto c
i:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = Fn11311(m, T, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	goto c
h:
	w = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = Fn11311(m, Q, w)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	f = w
	goto d
g:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, _consts[57]))
	O = Fn11308(m, L, N)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		f = 0
		goto d
	}
b:
	return 0
u:
	u = b
	h = 0
	goto f
v:
	H = float64(4.294967296e+09)
	t = base.F64_copysign(base.F64_sub(b, base.F64_mul(base.F64_trunc(base.F64_mul(b, float64(2.3283064365386963e-10))), H)), b)
	if base.F64_lt(t, float64(0)) != 0 {
		goto w
	}
	I = t
x:
	al = *(*float64)(unsafe.Add(a, uint32(l1)))
	u = al
	h = base.I32_trunc_sat_f64_u(I)
	goto f
w:
	I = base.F64_add(base.F64_ceil(t), H)
	goto x
e:
	aj = Fn11308(m, x, e)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	goto c
m:
	if k != 45 {
		goto e
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if uint32((ad-58)&255) < 246 {
		goto e
	}
	goto n
o:
	B = 2
	goto p
q:
	C = o ^ -1 + i
	D = q
	r = z + 1
y:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	E = (ae - 48) & 255
	if 9 < uint32(E) {
		c = d
		goto a
	}
	s = D*10 + E
	*(*int32)(unsafe.Add(a, uint32(n))) = s
	F = 1
	G = C - F
	if G != 0 {
		C = G
		D = s
		r = r + F
		goto y
	}
	j = s
	goto r
s:
	if j-1 < 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 0 - j
	goto t
}
func Fn9438(m *base.Module, l0 int32) {
	a := m.M
	var o, p, b, q, r, s, f, t, e, u, g, d, v, h, i, j int32
	var c, k, w, l, x, n, y, z, A, B, C, D int32
	o = m.G0
	m.G0 = o - 32
	p = m.G0
	if p < 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, _consts[13]))
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q != 0 {
		goto d
	}
	f = l0 & 2097151
	if f == 0 {
		goto e
	}
	e = l0 & -2097152
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if u != b {
		goto f
	}
	g = int32(uint32(f) >> 12)
	d = *(*int32)(unsafe.Add(a, uint32(e|g<<2)+432))
	if d < 0 {
		goto g
	}
	if uint32(d) <= 1073741823 {
		goto h
	}
	if l0&4095 != 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = d & 1023
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x - n<<12
	Fn9451(m, b, e, g, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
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
	r = *(*int32)(unsafe.Add(a, uint32(b)+212))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto b
	}
a:
	return
i:
	Fn9435(m, 8903246)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn9435(m, 8903246)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn9435(m, 9238065)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn9435(m, 8903246)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if l0 == 0 {
		goto b
	}
	Fn9450(m, b, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = d << 2 & 124
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v - i
	j = h + b
	c = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if l0 == c {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	k = l0 + i - 4
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	l = 8
	*(*int32)(unsafe.Add(a, uint32(k))) = w ^ (k ^ (int32(uint32((c^base.I32_rotr(c, int32(16)))&-16711936)>>(uint(l)%32)) ^ base.I32_rotr(c, l)))
	*(*int32)(unsafe.Add(a, uint32(j+20))) = l0
	goto b
}
func Fn9628(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, c, o, h, p, i, q, d, r, s, t, u, v, e, w int32
	var x, y, j, k, z, A, B, f, C, D, l, E, F, G, g, H int32
	var I int32
	_, _, _ = t, z, F
	n = m.G0
	b = n - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if p != 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if H&64 != 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
a:
	m.G0 = b + 16
	return
c:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto a
d:
	i = Fn11253(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d != 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+4))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if w&64 == 0 {
		goto g
	}
	j = i
	k = 6
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	z = Fn11300(m, j, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
i:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(B)+8))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if C&64 != 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = D + 1
	l = 262
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = Fn11300(m, E, b)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		goto a
	}
b:
	return
f:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = Fn11300(m, s, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto i
g:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = x + 1
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = y
	k = 262
	goto h
j:
	l = 6
	goto k
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
}
func Fn9706(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, l, b, n, o, i, d, p, j, q, r, k, c, t, s, f int32
	var u, e, g int32
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if uint32(h) <= 773 {
		goto b
	}
	switch h - 774 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
	return l0
d:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(b) < 4 {
		goto g
	}
	if 1 < uint32(base.I32_popcnt(b)) {
		goto h
	}
	n = b<<2 + 12
	o = b << 3
	i = o + 16
	d = *(*int32)(unsafe.Add(a, _consts[99]))
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(i) <= uint32(p-j) {
		goto i
	}
	q = o + 32
	r = p - d
	if uint32(r) < uint32(q) {
		goto j
	}
	k = r
k:
	c = Fn9485(m, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, _consts[99])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k + c
	s = c + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = s + i
	f = s
m:
	if n != 0 {
		goto n
	}
o:
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	e = f
	g = u
a:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g + 1
	*(*int32)(unsafe.Add(a, uint32(e+g<<2)+12)) = l1
	return e
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	return l0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
	return l0
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	return l0
b:
	l = h - 68
	if 5 < uint32(l) {
		goto f
	}
	if l == 3 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	return l0
g:
	e = l0
	g = b
	goto a
h:
	e = l0
	g = b
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(d))) = j + i
	f = j
	goto m
j:
	k = q
	goto k
l:
	return 0
n:
	base.MemoryCopy(m, f, l0, n)
	goto o
}
func Fn9724(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, c, B, f, p, C, D, E, e, q, F, r, g, h, i, G int32
	var s, j, k, l, t, u, v, n, w, o, d, H, I, J, b, K int32
	var L, N, x, O, y, z, P, Q, R int32
	_ = L
	A = m.G0
	c = A - 16
	m.G0 = c
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if B == 1 {
		goto e
	}
	Fn11865(m, 1, 8785496, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	p = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if p != 0 {
		goto f
	}
g:
	Fn11865(m, 1, 8513445, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 16
	return d
h:
	Fn9438(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
f:
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	D = *(*int32)(unsafe.Add(a, _consts[100]))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	e = E
	q = p
i:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if F == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	h = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if g != h {
		goto j
	}
k:
	d = Fn9436(m, 12)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	I = *(*int32)(unsafe.Add(a, uint32(r)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = Fn11703(m, J, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	L = Fn11285(m, 25635300, b, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if x&64 != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	y = O - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		goto b
	}
	if x&128 == 0 {
		goto h
	}
	Fn27978(m, b)
	a = m.M
	goto b
c:
	z = q - 1
	if z != 0 {
		e = e + (C<<1&8 ^ 24)
		q = z
		goto i
	}
	goto g
j:
	i = *(*int32)(unsafe.Add(a, uint32(g)+12))
	G = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if i != G {
		goto c
	}
	s = 16
	j = 0
	if i == j {
		o = j
		goto d
	}
	k = g + s
	l = h + s
	t = i
l:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if u == v {
		goto m
	}
	o = u - v
d:
	if o != 0 {
		goto c
	}
	goto k
m:
	n = 1
	w = t - n
	if w != 0 {
		k = k + n
		l = l + n
		t = w
		goto l
	}
	o = j
	goto d
a:
	return 0
}
func Fn9778(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, C, b, o, D, f, E, F, p, q, G, g, h, H, I, r int32
	var s, J, c, t, u, v, w, x, y, K, z, d, i, L, N, O int32
	var P, Q, R, A, B, j, k, l, n, S int32
	e = 0
	C = m.G0
	b = C - 16
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o&-2 != 2 {
		goto f
	}
	f = l0 + 48
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if E == 6 {
		goto g
	}
	p = 1
	q = Fn9542(m, f, p)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if q == 0 {
		A = f
		B = p
		goto e
	}
	g = q
h:
	h = l0 - -64
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if H == 6 {
		goto i
	}
	r = 2
	s = Fn9542(m, h, r)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if s == 0 {
		A = h
		B = r
		goto e
	}
	c = s
j:
	t = 0
	if o == 2 {
		d = t
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if u == 3 {
		d = 0
		goto b
	}
	v = 2
	if u != v {
		goto k
	}
	d = 128
b:
	i = Fn10036(m, g, t, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if i != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	Fn11863(m, 2, 8880636, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
c:
	m.G0 = b + 16
	return
d:
	Fn9525(m, n, k, 0, l, j)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
f:
	Fn9524(m, 2, 3)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		j = e
		k = e
		l = e
		n = 1
		goto d
	}
a:
	return
e:
	j = A
	k = B
	l = 4
	n = 9
	goto d
g:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	g = F
	goto h
i:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	c = I
	goto j
m:
	if y != 0 {
		goto n
	}
	z = 128
o:
	d = z
	goto b
k:
	w = 3
	x = l0 + 80
	y = Fn9545(m, x, w)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if y != 2 {
		goto m
	}
	j = x
	k = w
	l = v
	n = 9
	goto d
n:
	z = 0
	goto o
l:
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = Fn9620(m, c+16, N, i, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto p
	}
	Fn9539(m, 2, c, i)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
}
func Fn9803(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, b, I, J, K, k, s, t, l, c, n, d, o, L, N, p int32
	var u, v, w, g, h, O, P, Q, x, R, y, S, q, z, T, U int32
	var A, B, C, V, i, D, e, W, r, X, Y, Z, aa, j, ab, ac int32
	var ad, f, E, F, G int32
	H = m.G0
	b = H - 16
	m.G0 = b
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	J = Fn9560(m, I, 9051863, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == -1 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = 8883158
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k+16))))
	if t != 0 {
		goto f
	}
	w = s
g:
	g = w
	h = 0
b:
	O = Fn27806(m, h)
	a = m.M
	P = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	Q = Fn27806(m, P)
	a = m.M
	if O-Q == 0 {
		goto h
	}
	y = Fn11251(m, 25635220, k)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if y == 0 {
		goto e
	}
	q = y
i:
	z = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if z != 0 {
		goto j
	}
k:
	A = base.B2i32(z != 0)
	B = *(*int32)(unsafe.Add(a, _consts[101]))
	C = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if C != 0 {
		goto l
	}
	G = A
m:
	if G&1 != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
d:
	m.G0 = b + 16
	return
a:
	return
f:
	l = k + 17
	c = s
	n = 4
	d = t
n:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if o == 0 {
		g = c
		h = d
		goto b
	}
	if n == 0 {
		g = c
		h = d
		goto b
	}
	if d != o {
		goto o
	}
p:
	p = 1
	u = c + p
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if v != 0 {
		l = l + p
		c = u
		n = n - p
		d = v
		goto n
	}
	w = u
	goto g
o:
	L = Fn27806(m, d)
	a = m.M
	N = Fn27806(m, o)
	a = m.M
	if L != N {
		g = c
		h = d
		goto b
	}
	goto p
h:
	x = Fn11250(m, 25635220, 8806238, 4)
	a = m.M
	if x == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(x)))
	q = R
	goto i
j:
	T = Fn11253(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = T
	goto k
l:
	V = *(*int32)(unsafe.Add(a, uint32(B)+16))
	i = V
	D = C * 24
	e = A
q:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if W == 0 {
		f = e
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if X != 1 {
		f = e
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(r)+60))
	if Y != q {
		f = e
		goto c
	}
	if e&1 == 0 {
		goto r
	}
s:
	j = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if ab&64 == 0 {
		goto t
	}
u:
	Fn9591(m, l1, j)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	f = 1
c:
	E = 24
	F = D - E
	if F != 0 {
		i = i + E
		D = F
		e = f
		goto q
	}
	G = f
	goto m
r:
	Z = Fn11253(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	goto s
t:
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ac + 1
	goto u
}
func Fn9963(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, b, k, s, t, u, l, v, w, x, y, g, e, d, n, h int32
	var o, p, i, c, z, q, f, j, A, B, C, D int32
	r = m.G0
	b = r - 32
	m.G0 = b
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = l0
	s = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, uint32(l2)+60)) = s
	t = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, uint32(l2)+44)) = base.B2i32(t != -1)
	u = *(*int32)(unsafe.Add(a, _consts[104]))
	l = *(*int32)(unsafe.Add(a, uint32(u+l1<<2)))
	v = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if v != k {
		j = 0
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, _consts[106])))
	if w&128 != 0 {
		goto c
	}
d:
	y = *(*int32)(unsafe.Add(a, _consts[107]))
	g = y << 2
	e = (g + 7) & -8
	d = *(*int32)(unsafe.Add(a, _consts[108]))
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(e) <= uint32(n-h) {
		goto e
	}
	o = e + 16
	p = n - d
	if uint32(p) < uint32(o) {
		goto f
	}
	i = p
g:
	c = Fn9485(m, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, _consts[108])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i + c
	q = c + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = q + e
	f = q
h:
	if g == 0 {
		j = f
		goto b
	}
	base.MemoryFill(m, f, int32(0), g)
	j = f
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	A = Fn11283(m, l0+44, l, b+16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto i
	}
	m.G0 = b + 32
	return
c:
	x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = x | 1024
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(d))) = h + e
	f = h
	goto h
f:
	i = o
	goto g
a:
	return
i:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	Fn11865(m, 64, 9256098, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10018(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, d, f, g, h, i, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if e == 1 {
		c = b
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)))
		f = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
		if f&252 != 204 {
			c = b
		} else {
			g = *(*int32)(unsafe.Add(a, _consts[79]))
			h = *(*int32)(unsafe.Add(a, uint32(d)+16))
			i = *(*int32)(unsafe.Add(a, uint32(g+h<<2)))
			c = i
		}
	}
	return c
}
func Fn10206(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, d, q, r, s, c, g, h, t, u, v, b, w, x, i, y int32
	var j, z, A, k, l, B, C, D, n, o, E, p, F, G, e int32
	_, _ = z, C
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + f
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch q {
	case 0:
		goto f
	default:
		c = d
	case 10:
		goto g
	}
a:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if g != t {
		b = 0
		goto b
	}
	if uint32(g) < 4 {
		b = 1
		goto b
	}
	u = Fn11682(m, c, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	b = u
b:
	w = *(*int32)(unsafe.Add(a, _consts[12]))
	if w != 0 {
		goto h
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if i != 18 {
		goto i
	}
	if b != 0 {
		goto j
	}
	z = 25491588
	A = *(*int32)(unsafe.Add(a, _consts[109]))
	k = A - 1
	*(*int32)(unsafe.Add(a, _consts[109])) = k
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if k == 0 {
		goto k
	}
l:
	B = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if B == 1 {
		p = l
		goto d
	}
	e = l
e:
	return e
g:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	c = s + 8
	goto a
f:
	Fn10097(m, f, l0)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = 25636024
		goto a
	}
c:
	return 0
h:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	return x
d:
	F = Fn10119(m, l0, p)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	e = F
	goto e
m:
	if b == 0 {
		goto n
	}
	C = 25491588
	D = *(*int32)(unsafe.Add(a, _consts[109]))
	n = D - 1
	*(*int32)(unsafe.Add(a, _consts[109])) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if n == 0 {
		goto o
	}
p:
	E = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if E != 1 {
		e = o
		goto e
	}
	p = o
	goto d
i:
	if i == 34 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b != 0 {
		goto q
	}
	j = 2
r:
	*(*int32)(unsafe.Add(a, uint32(l0+y)+8)) = j
	return l1 + 28
q:
	j = 3
	goto r
j:
	return l1 + 56
k:
	*(*int32)(unsafe.Add(a, _consts[109])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto l
n:
	return l1 + 56
o:
	*(*int32)(unsafe.Add(a, _consts[109])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto p
}
func Fn10500(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, d, u, v, w, x, e, y, z, f, A, i, B, j, C, D int32
	var E, F, g, k, l, G, b, n, o, H, I, c, J, K, p, L int32
	var h, N, q, O, r, P, Q, s int32
	var R int64
	t = m.G0
	d = t - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = Fn10116(m, l0+4, v, d+12, w+x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + F
	k = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if k == 12 {
		goto e
	}
	b = g
	n = k
f:
	if n&255 == 10 {
		goto g
	}
	c = Fn9460(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 111669149698
	R = *(*int64)(unsafe.Add(a, uint32(b)))
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	p = c
h:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if N == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	r = O - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn11795(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	s = l1 + 28
i:
	m.G0 = d + 16
	return s
a:
	return 0
d:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if A == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	j = B - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn11795(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = E
	goto i
e:
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	b = l
	n = G
	goto f
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = H + 1
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	p = I
	goto h
}
func Fn10847(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, Z, e, aa, ab, s, t, f, ac, h, i, d, ad, ae, u, af int32
	var ag, v, l, w, ah, x, y, z, A, c, B, C, j, D, E, F int32
	var G, n, H, I, J, K, o, L, N, O, g, P, Q, R, ai, aj int32
	var S, p, T, U, q, ak, al, V, am, r, an, k, ao, ap, W, aq int32
	var X, ar, Y, as, at int32
	var au, av, aw int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Z
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aa != 0 {
		goto d
	}
	s = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(e)+68))
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	f = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(ac) < uint32(f) {
		goto f
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if aj&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = t + f*28
b:
	S = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if uint32(f) < uint32(S) {
		goto g
	}
h:
	q = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if q&1 != 0 {
		goto i
	}
	V = q
j:
	*(*int32)(unsafe.Add(a, _consts[56])) = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = V
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(r)+6)))
	if an&260 != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(r)+36))
	if k == 0 {
		goto a
	}
	if k&1 != 0 {
		goto k
	}
	W = k
l:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aq == 1 {
		goto m
	}
	X = 25641160
n:
	ar = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = W + ar<<2
	as = *(*int32)(unsafe.Add(a, uint32(Y)))
	if as == 3 {
		goto a
	}
	Fn11602(m, b, Y)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto o
	}
a:
	return am | 1
d:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = l0 + ab
	goto e
f:
	h = *(*int32)(unsafe.Add(a, uint32(b)+28))
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	if ad&1 == 0 {
		goto p
	}
q:
	u = h << 4
	af = *(*int32)(unsafe.Add(a, uint32(i)+44))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+60))
	v = af + ag
	if d == v {
		goto r
	}
	y = b + u
	z = (v - d) << 4
	if d+1 == h {
		goto s
	}
	A = h - d
	c = y
	B = 0
	C = A & -2
t:
	j = c + z
	D = 40
	E = c + D
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = F
	G = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = G
	n = 32
	au = *(*int64)(unsafe.Add(a, uint32(c+n)))
	*(*int64)(unsafe.Add(a, uint32(j+n))) = au
	H = 24
	I = c + H
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(j+H))) = J
	K = 16
	av = *(*int64)(unsafe.Add(a, uint32(c+K)))
	*(*int64)(unsafe.Add(a, uint32(j+K))) = av
	*(*int32)(unsafe.Add(a, uint32(I))) = G
	o = J | (B | F)
	L = c - n
	N = C - 2
	if N != 0 {
		c = L
		B = o
		C = N
		goto t
	}
	if A&1 == 0 {
		R = o
		goto u
	}
	O = o
	g = L + 32
v:
	P = z + g
	Q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = Q
	aw = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(P))) = aw
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	R = O | Q
u:
	if R&65280 == 0 {
		goto c
	}
w:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ai | 524288
c:
	goto b
p:
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ae + d*28
	goto q
r:
	l = b + u + 41
	w = d - h
x:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ah != 0 {
		goto w
	}
	x = w + 1
	if x != 0 {
		l = l - 16
		w = x
		goto x
	}
	goto c
s:
	O = 0
	g = y + 32
	goto v
g:
	p = f<<4 + b + 56
	T = f - S
y:
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	U = T + 1
	if U != 0 {
		p = p + 16
		T = U
		goto y
	}
	goto h
i:
	ak = *(*int32)(unsafe.Add(a, _consts[111]))
	al = *(*int32)(unsafe.Add(a, uint32(ak+q)))
	V = al
	goto j
k:
	ao = *(*int32)(unsafe.Add(a, _consts[111]))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+k)))
	W = ap
	goto l
m:
	X = 25641164
	goto n
o:
	return 0
}
func Fn10851(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, v, i, w, d, j, k, x, b, l, n, o, y, p, e, q int32
	var z, A, f, B, C, c, D, E, F, G, g, H, I, r, J, K int32
	var L, N, h, O, s, P, t, Q, R, S, T int32
	u = m.G0
	m.G0 = u - 32
	v = m.G0
	if v < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + w
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if j == 12 {
		goto f
	}
	b = d
	l = j
g:
	n = l & 255
	if n != 8 {
		goto h
	}
	p = b
i:
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = z + A
	B = *(*int32)(unsafe.Add(a, uint32(e)+20))
	C = *(*int32)(unsafe.Add(a, uint32(B)+36))
	c = m.T0[C].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, q, 2, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if c != 0 {
		goto j
	}
	Fn10852(m, e, q, f, l1, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + N
	O = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if O == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	t = P - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn11795(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
c:
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = m.G0
	m.G0 = T + 32
	return S + 28
e:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn10314(m, b, i, l1, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
f:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	b = k
	l = x
	goto g
h:
	if n != 10 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if y != 8 {
		goto d
	}
	p = o + 8
	goto i
a:
	return 0
j:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if E == 15 {
		goto k
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g == 0 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if I&33554431 != 0 {
		goto m
	}
	r = 0
n:
	Fn10426(m, c, r, l1, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
k:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if F == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+G)+8)) = 1
	goto b
l:
	Fn10426(m, c, 0, l1, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
m:
	r = g
	goto n
}
func Fn10857(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, r, b, k, l, n, s, t, o, e, f, u, g, v, w, x int32
	var c, h, y, z, d, A, B, C, D, i, E, F, p, G, H, I int32
	var J, q, K, L int32
	j = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + k
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if n == j {
		goto e
	}
	o = n
	e = l
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o&255 == 6 {
		goto g
	}
	g = Fn11641(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if g != 0 {
		c = g
		h = g
		goto d
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if w&6 == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+x)+8)) = 0
b:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = b + 16
	return L + 28
e:
	Fn10097(m, k, l0)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
		o = t
		e = 25636024
		goto f
	}
a:
	return 0
d:
	y = *(*int32)(unsafe.Add(a, uint32(f)+20))
	z = *(*int32)(unsafe.Add(a, uint32(y)+36))
	d = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, 2, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if d != 0 {
		goto h
	}
	Fn10852(m, f, h, b, l1, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	if c == 0 {
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if I&64 != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	q = J - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto b
	}
	Fn9438(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
g:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	c = 0
	h = u
	goto d
h:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if B == 15 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if i == 0 {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if F&33554431 != 0 {
		goto k
	}
	p = 0
l:
	Fn10426(m, d, p, l1, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto c
i:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if C == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+D)+8)) = 1
	goto c
j:
	Fn10426(m, d, 0, l1, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
k:
	p = i
	goto l
}
func Fn10878(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, d, z, A, b, B, e, C, k, D, h, i, l, n, o, f int32
	var p, g, q, E, F, c, G, H, r, I, s, J, K, t, u, L int32
	var N, O, v, w, P, x, Q, R, j int32
	_, _ = J, N
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + y
g:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch z {
	case 0:
		goto h
	default:
	case 8:
		goto i
	case 10:
		goto j
	}
b:
	c = 0
c:
	G = *(*int32)(unsafe.Add(a, _consts[12]))
	if G != 0 {
		goto k
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if r != 18 {
		goto l
	}
	if c != 0 {
		goto m
	}
	J = 25491588
	K = *(*int32)(unsafe.Add(a, _consts[109]))
	t = K - 1
	*(*int32)(unsafe.Add(a, _consts[109])) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if t == 0 {
		goto n
	}
o:
	L = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if L == 1 {
		x = u
		goto d
	}
	j = u
e:
	return j
h:
	Fn10091(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto f
	}
	goto b
j:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	d = E + 8
	goto g
i:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = *(*int32)(unsafe.Add(a, uint32(l0+A)))
	if b == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	e = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if b == e {
		c = 1
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if C&1 != 0 {
		goto p
	}
	o = e
q:
	f = *(*int32)(unsafe.Add(a, uint32(o)+8))
	p = base.B2i32(f == b)
	if f == b {
		g = p
		goto a
	}
	if f != 0 {
		o = f
		goto q
	}
	g = p
a:
	q = g
r:
	c = q
	goto c
p:
	k = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if k == 0 {
		goto s
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+288))
	h = D
	i = k - 1
t:
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	n = base.B2i32(l == b)
	if l == b {
		g = n
		goto a
	}
	if i != 0 {
		h = h + 4
		i = i - 1
		goto t
	}
	g = n
	goto a
s:
	q = 0
	goto r
f:
	return 0
k:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	return H
d:
	Q = Fn10119(m, l0, x)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto f
	}
	j = Q
	goto e
u:
	if c == 0 {
		goto v
	}
	N = 25491588
	O = *(*int32)(unsafe.Add(a, _consts[109]))
	v = O - 1
	*(*int32)(unsafe.Add(a, _consts[109])) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if v == 0 {
		goto w
	}
x:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if P != 1 {
		j = w
		goto e
	}
	x = w
	goto d
l:
	if r == 34 {
		goto u
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto y
	}
	s = 2
z:
	*(*int32)(unsafe.Add(a, uint32(l0+I)+8)) = s
	return l1 + 28
y:
	s = 3
	goto z
m:
	return l1 + 56
n:
	*(*int32)(unsafe.Add(a, _consts[109])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto o
v:
	return l1 + 56
w:
	*(*int32)(unsafe.Add(a, _consts[109])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto x
}
func Fn10973(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, t, h, u, v, w, i, x, j, d, y, f, z, A, B int32
	var C, D, E, F, G, k, H, l, c, n, o, p, I, g, q, J int32
	var e, K, r, L, N int32
	var O int64
	_ = D
	s = m.G0
	b = s - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = t & -4
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if u != 1 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch v {
	case 0:
		goto f
	case 1:
		goto d
	default:
	}
a:
	k = Fn10095(m, b+12, h, 0, l1, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if k != 0 {
		goto g
	}
	l = 25636024
h:
	c = l
c:
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n&65280 == 0 {
		e = c
		goto e
	}
	if n&255 == 10 {
		goto i
	}
	g = c
j:
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = J + 1
	e = g
e:
	O = *(*int64)(unsafe.Add(a, uint32(e)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + K
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(r))) = O
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = b + 16
	return N + 28
d:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	j = x + h
	d = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if d == 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if y != 0 {
		c = d
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(j+8)))
	z = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if z&33554431 == 0 {
		c = d
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+20))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	D = Fn9852(m, C, b+12, b+8, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	Fn11869(m, 0, 8656150, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	c = 25636024
	goto c
f:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = 1
	if uint32(i) < uint32(w&15-i) {
		goto a
	}
	goto d
b:
	return 0
g:
	l = k
	goto h
i:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = o + 8
	I = int32(*(*uint8)(unsafe.Add(a, uint32(o)+17)))
	if I == 0 {
		e = p
		goto e
	}
	g = p
	goto j
}
func Fn11014(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, q, c, r, s, t, u, v, b, w, d, x, g, y, h, z int32
	var A, B, C, i, D, j, E, F, k, l, G, H, I, n, o, J int32
	var p, K, L, e int32
	_, _ = E, H
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if r == 7 {
		goto e
	}
	Fn11013(m, c, f, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	b = 0
f:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + w
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if x == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	h = y - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn11795(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	B = *(*int32)(unsafe.Add(a, _consts[12]))
	if B != 0 {
		goto g
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if i != 18 {
		goto h
	}
	if b != 0 {
		goto i
	}
	E = 25491588
	F = *(*int32)(unsafe.Add(a, _consts[109]))
	k = F - 1
	*(*int32)(unsafe.Add(a, _consts[109])) = k
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if k == 0 {
		goto j
	}
k:
	G = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if G == 1 {
		p = l
		goto c
	}
	e = l
d:
	return e
e:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = Fn11012(m, s, f, l0)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		b = t
		goto f
	}
a:
	return 0
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	return C
c:
	K = Fn10119(m, l0, p)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = K
	goto d
l:
	if b == 0 {
		goto m
	}
	H = 25491588
	I = *(*int32)(unsafe.Add(a, _consts[109]))
	n = I - 1
	*(*int32)(unsafe.Add(a, _consts[109])) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if n == 0 {
		goto n
	}
o:
	J = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if J != 1 {
		e = o
		goto d
	}
	p = o
	goto c
h:
	if i == 34 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b != 0 {
		goto p
	}
	j = 2
q:
	*(*int32)(unsafe.Add(a, uint32(l0+D)+8)) = j
	return l1 + 28
p:
	j = 3
	goto q
i:
	return l1 + 56
j:
	*(*int32)(unsafe.Add(a, _consts[109])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto k
m:
	return l1 + 56
n:
	*(*int32)(unsafe.Add(a, _consts[109])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto o
}
func Fn11016(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, f, c, r, s, t, u, v, b, w, d, x, g, y, h, z int32
	var A, B, C, i, D, j, E, F, k, l, G, H, I, n, o, J int32
	var p, K, L, e int32
	_, _ = E, H
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + q
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if r == 7 {
		goto e
	}
	Fn11013(m, c, f, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	b = 0
f:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + w
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if x == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	h = y - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn11795(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	B = *(*int32)(unsafe.Add(a, _consts[12]))
	if B != 0 {
		goto g
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if i != 18 {
		goto h
	}
	if b != 0 {
		goto i
	}
	E = 25491588
	F = *(*int32)(unsafe.Add(a, _consts[109]))
	k = F - 1
	*(*int32)(unsafe.Add(a, _consts[109])) = k
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if k == 0 {
		goto j
	}
k:
	G = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if G == 1 {
		p = l
		goto c
	}
	e = l
d:
	return e
e:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = Fn11012(m, s, f, l0)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		b = t
		goto f
	}
a:
	return 0
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	return C
c:
	K = Fn10119(m, l0, p)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = K
	goto d
l:
	if b == 0 {
		goto m
	}
	H = 25491588
	I = *(*int32)(unsafe.Add(a, _consts[109]))
	n = I - 1
	*(*int32)(unsafe.Add(a, _consts[109])) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if n == 0 {
		goto n
	}
o:
	J = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if J != 1 {
		e = o
		goto d
	}
	p = o
	goto c
h:
	if i == 34 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b != 0 {
		goto p
	}
	j = 2
q:
	*(*int32)(unsafe.Add(a, uint32(l0+D)+8)) = j
	return l1 + 28
p:
	j = 3
	goto q
i:
	return l1 + 56
j:
	*(*int32)(unsafe.Add(a, _consts[109])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto k
m:
	return l1 + 56
n:
	*(*int32)(unsafe.Add(a, _consts[109])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto o
}
func Fn11214(m *base.Module, l0 int32) {
	a := m.M
	var e, o, h, p, b, q, r, s, t, u, v, w, i, f, d, x int32
	var y, j, g, c, z, k, A, l, n, B, C int32
	_ = B
	e = *(*int32)(unsafe.Add(a, _consts[113]))
	if e != 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, _consts[116]))
	q = *(*int32)(unsafe.Add(a, _consts[117]))
	if b != q {
		goto d
	}
	if uint32(b) < 1073741824 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	if r&1 != 0 {
		goto a
	}
	Fn11863(m, 2, 9344372, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto e
	}
	t = 1
	*(*uint8)(unsafe.Add(a, _consts[118])) = uint8(t)
	u = 257
	*(*uint16)(unsafe.Add(a, _consts[119])) = uint16(u)
	v = *(*int32)(unsafe.Add(a, _consts[117]))
	j = v
f:
	g = *(*int32)(unsafe.Add(a, _consts[116]))
	if g == j {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[116])) = g + 1
	c = g
b:
	z = *(*int32)(unsafe.Add(a, _consts[114]))
	k = 2
	*(*int32)(unsafe.Add(a, uint32(z+c<<(uint(k)%32)))) = l0 | k
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = 524288
	if uint32(l) <= uint32(c) {
		goto h
	}
	n = c
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A&1023 | n<<10
	B = 25639960
	C = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = C + 1
g:
	return
c:
	o = *(*int32)(unsafe.Add(a, _consts[114]))
	h = 2
	p = *(*int32)(unsafe.Add(a, uint32(o+e<<(uint(h)%32))))
	*(*int32)(unsafe.Add(a, _consts[113])) = int32(uint32(p) >> (uint(h) % 32))
	c = e
	goto b
d:
	*(*int32)(unsafe.Add(a, _consts[116])) = b + 1
	c = b
	goto b
a:
	w = *(*int32)(unsafe.Add(a, _consts[114]))
	i = 131072
	if uint32(b) < uint32(i) {
		goto j
	}
	f = b + i
k:
	if 1073741824 <= uint32(f) {
		goto l
	}
	d = f
m:
	x = Fn9492(m, w, d<<2)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		*(*int32)(unsafe.Add(a, _consts[117])) = d
		*(*int32)(unsafe.Add(a, _consts[114])) = x
		j = d
		goto f
	}
e:
	return
j:
	f = b << 1
	goto k
l:
	d = 1073741824
	goto m
h:
	n = c&524287 | l
	goto i
}
func Fn11653(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, j, d, k, l, b, n, o, c, p, q, r, s, t, g, u int32
	var v, w, x, y, h, z, A, B, C, D, E, F, G, H, I, J int32
	var i, K, L, N, e int32
	var O, P int64
	_ = L
	f = 0
	j = m.G0
	d = j - 32
	m.G0 = d
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if k == 10 {
		goto g
	}
	b = l1
h:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if n == 10 {
		goto i
	}
	c = l2
j:
	p = Fn11654(m, l0, b, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		e = f
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if r != 8 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+20))
	g = *(*int32)(unsafe.Add(a, uint32(t)+92))
	if g == 0 {
		goto d
	}
	u = m.T0[g].(func(*base.Module, int32, int32, int32, int32) int32)(m, 12, l0, b, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto c
	}
	e = f
b:
	m.G0 = d + 32
	return e
g:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = l + 8
	goto h
i:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	c = o + 8
	goto j
a:
	return 0
c:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if B&254 == 4 {
		goto k
	}
	D = Fn11649(m, b, d+16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == -1 {
		goto l
	}
m:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if F&254 == 4 {
		goto n
	}
	H = Fn11649(m, c, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != -1 {
		goto e
	}
l:
	Fn11650(m, 9226224, b, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	i = -1
	if l0 == b {
		e = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = i
	goto b
d:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if w != 8 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+20))
	h = *(*int32)(unsafe.Add(a, uint32(y)+92))
	if h == 0 {
		goto c
	}
	z = m.T0[h].(func(*base.Module, int32, int32, int32, int32) int32)(m, 12, l0, b, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		e = f
		goto b
	}
	goto c
e:
	if l0 == b {
		goto o
	}
f:
	L = Fn11654(m, l0, d+16, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	e = f
	goto b
k:
	O = *(*int64)(unsafe.Add(a, uint32(b)))
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = O
	goto m
n:
	P = *(*int64)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(d))) = P
	goto e
o:
	Fn11796(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn11874(m *base.Module) {
	a := m.M
	var j, b, k, l, n, c, o, p, q, f, r, s, t, d, u, g int32
	var v, w, x, y, h, z, A, B, C, D, i, E, F, e, G, H int32
	var I, J int64
	_, _, _ = n, p, D
	j = m.G0
	b = j - 48
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, _consts[12]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if l == 25638008 {
		goto c
	}
	n = 25636704
	c = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	o = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	I = *(*int64)(unsafe.Add(a, _consts[121]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	p = Fn11746(m, 25636600, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, _consts[120])) = f
	r = Fn10029(m, f, b+32, b, 1, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = c
b:
	C = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	if C != 0 {
		goto c
	}
	D = 25636600
	i = *(*int32)(unsafe.Add(a, _consts[122]))
	if i <= 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, _consts[123]))
	F = *(*int32)(unsafe.Add(a, _consts[124]))
	e = E + F*(i-1)
g:
	if e != 0 {
		J = *(*int64)(unsafe.Add(a, uint32(e)))
		G = *(*int32)(unsafe.Add(a, uint32(e)+8))
		*(*int32)(unsafe.Add(a, _consts[120])) = G
		*(*int64)(unsafe.Add(a, _consts[121])) = J
		H = *(*int32)(unsafe.Add(a, _consts[122]))
		*(*int32)(unsafe.Add(a, _consts[122])) = H - 1
	}
c:
	m.G0 = b + 48
	return
a:
	return
e:
	Fn11796(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	if d != 0 {
		goto h
	}
i:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	h = y - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if A&-1008 != 0 {
		goto b
	}
	Fn11207(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
h:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	g = u - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	if g == 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if w&-1008 != 0 {
		goto d
	}
	Fn11207(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, _consts[12])) = 0
	goto i
k:
	Fn11591(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto d
j:
	Fn11591(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
f:
	e = 0
	goto g
}
func Fn11901(m *base.Module, l0 int32) {
	a := m.M
	var f, b, g, h, i, j, c, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, d, y, z, A, B, C, D, E, F, G, H, I int32
	var e, J, K, L, N, O int32
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 9355702
	g = *(*int32)(unsafe.Add(a, _consts[125]))
	m.T0[g].(func(*base.Module, int32))(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = 25492164
	j = *(*int32)(unsafe.Add(a, _consts[126]))
	c = Fn27955(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	k = *(*int32)(unsafe.Add(a, _consts[127]))
	l = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, 5, 9099408, i, c, b+12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto c
	}
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = *(*int32)(unsafe.Add(a, _consts[127]))
	s = m.T0[r].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, 5, 9110428, 25492164, q, b+12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto e
	}
f:
	w = 25492168
	x = *(*int32)(unsafe.Add(a, _consts[128]))
	d = Fn27955(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	y = *(*int32)(unsafe.Add(a, _consts[127]))
	z = m.T0[y].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, 5, 9111356, w, d, b+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto g
	}
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = *(*int32)(unsafe.Add(a, _consts[127]))
	F = m.T0[E].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, 5, 9122258, 25492168, D, b+12)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto i
	}
j:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	J = *(*int32)(unsafe.Add(a, _consts[127]))
	K = m.T0[J].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, 5, 9022050, b+8, e, b+12)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto k
	}
b:
	m.G0 = b + 16
	return
a:
	return
c:
	o = *(*int32)(unsafe.Add(a, _consts[126]))
	Fn9057(m, 9099408, o, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto d
e:
	u = *(*int32)(unsafe.Add(a, _consts[126]))
	Fn9057(m, 9110428, u, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto f
g:
	B = *(*int32)(unsafe.Add(a, _consts[128]))
	Fn9057(m, 9111356, B, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto h
i:
	H = *(*int32)(unsafe.Add(a, _consts[128]))
	Fn9057(m, 9122258, H, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto j
k:
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9057(m, 9022050, N, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn11916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, b, e, g, r, c, s, t, h, f, i, d, j, k, l, u int32
	var v, w, x, y, n, z, A, B, C, D, E, F, o, G, p, H int32
	var I, J, K, L, N, O, P, Q, R int32
	_ = u
	q = m.G0
	b = q - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if e != 0 {
		goto d
	}
e:
	m.G0 = b + 32
	return 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c = Fn9495(m, e+16, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	h = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if h != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = 9063477
	u = Fn11843(m, b+20, 0, 8559701, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn27948(m, c, 9107211)
	a = m.M
	if w != 0 {
		goto h
	}
i:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = y + 16
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	z = Fn27955(m, n)
	a = m.M
	A = *(*int32)(unsafe.Add(a, _consts[127]))
	B = m.T0[A].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, 5, c, b+28, z, b+24)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	E = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn9059(m, c, D, E, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = G + 16
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	H = Fn27955(m, p)
	a = m.M
	I = *(*int32)(unsafe.Add(a, _consts[127]))
	J = m.T0[I].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, 5, o, b+28, H, b+24)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto j
	}
c:
	Fn9438(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn9438(m, Q)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		goto e
	}
a:
	return 0
f:
	f = 0
k:
	i = f + c
	d = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if d != 45 {
		goto l
	}
	k = 95
m:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(k)
	l = f + 1
	if uint32(l) < uint32(h) {
		f = l
		goto k
	}
	goto g
l:
	if uint32(d-97) < 26 {
		goto n
	}
	j = d
o:
	k = j
	goto m
n:
	j = d & 95
	goto o
h:
	x = Fn27948(m, c, 9090054)
	a = m.M
	if x != 0 {
		goto b
	}
	goto i
j:
	L = *(*int32)(unsafe.Add(a, uint32(b)+28))
	N = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn9059(m, o, L, N, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn11936(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, o, p, e, q, i, r, b, j, f, s, t, g, u, v, d int32
	var w, x, k, l, y, z, h, n, A int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(c)+56))
	switch o {
	case 0:
		goto b
	case 1:
		goto f
	case 2:
		goto g
	default:
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 1
	return 0
f:
	b = *(*int32)(unsafe.Add(a, uint32(c)+48))
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = j + l2
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if s&64 != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if t != 1 {
		goto d
	}
	g = Fn9491(m, b, 1, f, 24)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	v = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = v & -513
	h = g
e:
	n = h + 16
	if l2 != 0 {
		goto h
	}
i:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(n+f))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = h
	goto c
b:
	e = Fn9436(m, l2&-8+24)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 644245094401
	i = e + 16
	if l2 != 0 {
		goto j
	}
k:
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+i))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e
	goto c
g:
	Fn11937(m, c)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		goto b
	}
a:
	return 0
j:
	base.MemoryCopy(m, i, l1, l2)
	goto k
d:
	d = Fn9436(m, f&-8+24)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(d))) = 644245094401
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = x + 1
	if k != 0 {
		goto l
	}
m:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if y&64 != 0 {
		h = d
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = z - 1
	h = d
	goto e
l:
	l = 16
	base.MemoryCopy(m, d+l, b+l, k)
	goto m
h:
	base.MemoryCopy(m, n+j, l1, l2)
	goto i
}
func Fn12332(m *base.Module, l0 int32, l1 int32) {
	c := m.M
	var w, e, x, d, n, y, o, a, p, q, r, s, t, i, z, f int32
	var A, B, C, D, j, k, E, g, F, u, l, v, b, h, G, H int32
	var I, J int32
	w = m.G0
	e = w - 32
	m.G0 = e
	x = *(*int32)(unsafe.Add(c, uint32(l0)+84))
	if x != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(c, uint32(l0)+36))
	n = *(*int32)(unsafe.Add(c, uint32(d)+16))
	y = *(*int32)(unsafe.Add(c, uint32(d)+20))
	if uint32(n) < uint32(y) {
		goto j
	}
	f = *(*int32)(unsafe.Add(c, uint32(d)))
	if f == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(c, uint32(f)+12))
	if A == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(c, uint32(d)+12))
	*(*int32)(unsafe.Add(c, uint32(e)+28)) = 64
	C = Fn12182(m, f, e+28, 1)
	c = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(c, uint32(f)+16))
	if j == 0 {
		goto e
	}
	if d == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(c, uint32(j)))
	*(*int32)(unsafe.Add(c, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(c, uint32(d)+16)) = n - B + k
	E = *(*int32)(unsafe.Add(c, uint32(j)+8))
	*(*int32)(unsafe.Add(c, uint32(d)+20)) = k + E
e:
	if C != 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(c, uint32(d)+16))
	I = *(*int32)(unsafe.Add(c, uint32(d)+20))
	if uint32(I) <= uint32(H) {
		goto c
	}
	Fn12329(m, l0, 1, 9099153)
	c = m.M
	J = m.ExcPending
	if J != 0 {
		goto d
	}
c:
	m.G0 = e + 32
	return
j:
	switch l1 - 1 {
	case 0:
		goto l
	case 1, 2, 9, 10, 11, 12, 13, 14, 15, 16, 21, 25, 26, 27, 28, 29, 30, 34, 39, 40, 41, 44, 46, 52, 57, 62, 64, 65, 67, 71, 75, 76, 86, 89, 90, 92, 93, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 110, 111, 112:
		goto m
	case 3:
		goto n
	case 4:
		goto o
	case 5:
		o = 8782231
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
		goto f
	case 115:
		goto au
	case 116:
		goto av
	case 117:
		goto aw
	default:
	}
	switch l1 - 1500 {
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
		goto f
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
	o = 8847984
p:
	a = o
a:
	p = *(*int32)(unsafe.Add(c, uint32(l0)+32))
	*(*int32)(unsafe.Add(c, uint32(e))) = a
	if p != 0 {
		goto bs
	}
	q = 1
bt:
	r = 3
	if p != 0 {
		goto bu
	}
	s = r
bv:
	if l1 != 32 {
		goto bw
	}
	t = s
bx:
	i = 0
	Fn12326(m, l0, q, l1, t, i, i, i, i, 9313814, e)
	c = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	goto c
br:
	a = 8704451
	goto a
bq:
	a = 8403380
	goto a
bp:
	a = 8796871
	goto a
bo:
	a = 8796945
	goto a
bn:
	a = 8719826
	goto a
bm:
	a = 8913087
	goto a
bl:
	a = 8907313
	goto a
bk:
	a = 8484498
	goto a
bj:
	a = 8590991
	goto a
bi:
	a = 8710124
	goto a
bh:
	a = 8436728
	goto a
bg:
	a = 8591069
	goto a
bf:
	a = 8590796
	goto a
be:
	a = 8589328
	goto a
bd:
	a = 8392755
	goto a
bc:
	a = 8721439
	goto a
bb:
	a = 8437914
	goto a
ba:
	a = 8511675
	goto a
a9:
	a = 8722333
	goto a
a8:
	a = 8698073
	goto a
a7:
	a = 8843456
	goto a
a6:
	a = 8816206
	goto a
a5:
	a = 8897885
	goto a
a4:
	a = 8510638
	goto a
a3:
	a = 8659806
	goto a
a2:
	a = 8902004
	goto a
a1:
	a = 8391051
	goto a
a0:
	a = 8396211
	goto a
aZ:
	a = 8903988
	goto a
aY:
	a = 8872648
	goto a
aX:
	a = 8874390
	goto a
aW:
	a = 8838796
	goto a
aV:
	a = 8588863
	goto a
aU:
	a = 8395825
	goto a
aT:
	a = 8872672
	goto a
aS:
	a = 8698000
	goto a
aR:
	a = 8750773
	goto a
aQ:
	a = 8736022
	goto a
aP:
	a = 8533634
	goto a
aO:
	a = 8547728
	goto a
aN:
	a = 8396337
	goto a
aM:
	a = 8588482
	goto a
aL:
	a = 8711800
	goto a
aK:
	a = 8510551
	goto a
aJ:
	a = 8843851
	goto a
aI:
	a = 8510759
	goto a
aH:
	a = 8501018
	goto a
aG:
	a = 8590169
	goto a
aF:
	a = 8934476
	goto a
aE:
	a = 8543642
	goto a
aD:
	a = 8927668
	goto a
aC:
	a = 8394596
	goto a
aB:
	a = 8848283
	goto a
aA:
	a = 8582861
	goto a
az:
	a = 8838233
	goto a
ay:
	a = 8929579
	goto a
ax:
	a = 8592251
	goto a
s:
	a = 8601802
	goto a
A:
	a = 8762507
	goto a
av:
	a = 8392786
	goto a
au:
	a = 8551947
	goto a
f:
	a = 8464191
	goto a
at:
	a = 8934763
	goto a
ah:
	a = 8762168
	goto a
as:
	a = 8750872
	goto a
ar:
	a = 8669475
	goto a
am:
	a = 8720911
	goto a
al:
	a = 8935852
	goto a
o:
	a = 8464673
	goto a
n:
	a = 8391071
	goto a
ae:
	a = 9265304
	goto a
af:
	a = 8826196
	goto a
B:
	a = 9286225
	goto a
C:
	a = 9271275
	goto a
ad:
	a = 9268582
	goto a
ac:
	a = 8880471
	goto a
U:
	a = 8907543
	goto a
x:
	a = 9268599
	goto a
ai:
	a = 8817123
	goto a
R:
	a = 8907029
	goto a
Q:
	a = 8917191
	goto a
S:
	a = 8915280
	goto a
aq:
	a = 8906663
	goto a
T:
	a = 8481132
	goto a
aw:
	a = 8481272
	goto a
aj:
	a = 8906954
	goto a
ab:
	a = 9268569
	goto a
w:
	a = 8481211
	goto a
P:
	a = 8907108
	goto a
O:
	a = 8907146
	goto a
Y:
	a = 8906991
	goto a
N:
	a = 8907068
	goto a
M:
	a = 8660290
	goto a
X:
	a = 8660250
	goto a
L:
	a = 8660208
	goto a
ap:
	a = 8895295
	goto a
ak:
	a = 8917005
	goto a
K:
	a = 8660751
	goto a
J:
	a = 8806536
	goto a
W:
	a = 8826742
	goto a
I:
	a = 8825374
	goto a
ag:
	a = 9235406
	goto a
aa:
	a = 8753033
	goto a
Z:
	a = 8753184
	goto a
V:
	a = 8460261
	goto a
H:
	a = 8907211
	goto a
G:
	a = 8907181
	goto a
E:
	a = 8538880
	goto a
F:
	a = 8907287
	goto a
an:
	a = 8481169
	goto a
D:
	a = 8907258
	goto a
ao:
	a = 8626288
	goto a
z:
	a = 9268624
	goto a
y:
	a = 8825789
	goto a
v:
	a = 8745530
	goto a
u:
	a = 8745492
	goto a
t:
	a = 8464618
	goto a
l:
	a = 8590594
	goto a
r:
	a = 8783238
	goto a
q:
	a = 8782266
	goto a
bs:
	q = 5
	goto bt
bu:
	s = 2
	goto bv
bw:
	t = r
	goto bx
d:
	return
k:
	g = *(*int32)(unsafe.Add(c, uint32(f)+28))
	switch g - 1524 {
	case 0:
		goto by
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18:
		goto g
	case 19:
		l = 2
		goto h
	default:
	}
	if g != 1500 {
		goto g
	}
by:
	F = *(*int32)(unsafe.Add(c, uint32(l0)+104))
	if F != 0 {
		goto bz
	}
	u = 1
bA:
	l = u
h:
	switch g - 1 {
	case 0:
		goto bB
	case 1, 2, 9, 10, 11, 12, 13, 14, 15, 16, 21, 25, 26, 27, 28, 29, 30, 34, 39, 40, 41, 44, 46, 52, 57, 62, 64, 65, 67, 71, 75, 76, 86, 89, 90, 92, 93, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 110, 111, 112:
		goto bC
	case 3:
		goto bD
	case 4:
		goto bE
	case 5:
		v = 8782231
		goto bF
	case 6:
		goto bG
	case 7:
		goto bH
	case 8:
		goto bI
	case 17:
		goto bJ
	case 18:
		goto bK
	case 19:
		goto bL
	case 20:
		goto bM
	case 22:
		goto bN
	case 23:
		goto bO
	case 24:
		goto bP
	case 31:
		goto bQ
	case 32:
		goto bR
	case 33:
		goto bS
	case 35, 36:
		goto bT
	case 37:
		goto bU
	case 38:
		goto bV
	case 42:
		goto bW
	case 43:
		goto bX
	case 45:
		goto bY
	case 47:
		goto bZ
	case 48:
		goto b0
	case 49:
		goto b1
	case 50:
		goto b2
	case 51:
		goto b3
	case 53:
		goto b4
	case 54:
		goto b5
	case 55:
		goto b6
	case 56:
		goto b7
	case 58:
		goto b8
	case 59:
		goto b9
	case 60:
		goto ca
	case 61:
		goto cb
	case 63:
		goto cc
	case 66:
		goto cd
	case 68:
		goto ce
	case 69:
		goto cf
	case 70:
		goto cg
	case 72:
		goto ch
	case 73:
		goto ci
	case 74:
		goto cj
	case 77:
		goto ck
	case 78:
		goto cl
	case 79:
		goto cm
	case 80:
		goto cn
	case 81:
		goto co
	case 82:
		goto cp
	case 83:
		goto cq
	case 84:
		goto cr
	case 85:
		goto cs
	case 87:
		goto ct
	case 88:
		goto cu
	case 91:
		goto cv
	case 94:
		goto cw
	case 95:
		goto cx
	case 109:
		goto cy
	case 113:
		goto cz
	case 114:
		goto i
	case 115:
		goto cA
	case 116:
		goto cB
	case 117:
		goto cC
	default:
	}
	switch g - 1500 {
	case 0:
		goto cD
	case 1:
		goto cE
	case 2:
		goto cF
	case 3:
		goto cG
	case 4:
		goto cH
	case 5:
		goto cI
	case 6:
		goto cJ
	case 7:
		goto cK
	case 8:
		goto cL
	case 9:
		goto cM
	case 10:
		goto cN
	case 11:
		goto cO
	case 12:
		goto cP
	case 13:
		goto cQ
	case 14:
		goto cR
	case 15:
		goto i
	case 16:
		goto cS
	case 17:
		goto cT
	case 18:
		goto cU
	case 19:
		goto cV
	case 20:
		goto cW
	case 21:
		goto cX
	case 22:
		goto cY
	case 23:
		goto cZ
	case 24:
		goto c0
	case 25:
		goto c1
	case 26:
		goto c2
	case 27:
		goto c3
	case 28:
		goto c4
	case 29:
		goto c5
	case 30:
		goto c6
	case 31:
		goto c7
	case 32:
		goto c8
	case 33:
		goto c9
	case 34:
		goto da
	case 35:
		goto db
	case 36:
		goto dc
	case 37:
		goto dd
	case 38:
		goto de
	case 39:
		goto df
	case 40:
		goto dg
	case 41:
		goto dh
	case 42:
		goto di
	case 43:
		goto dj
	case 44:
		goto dk
	case 45:
		goto dl
	case 46:
		goto dm
	case 47:
		goto dn
	case 48:
		goto do
	case 49:
		goto dp
	case 50:
		goto dq
	case 51:
		goto dr
	case 52:
		goto ds
	case 53:
		goto dt
	case 54:
		goto du
	case 55:
		goto dv
	case 56:
		goto dw
	case 57:
		goto dx
	default:
	}
bC:
	v = 8847984
bF:
	b = v
b:
	h = 0
	*(*int32)(unsafe.Add(c, uint32(e)+20)) = h
	*(*int32)(unsafe.Add(c, uint32(e)+16)) = b
	Fn12326(m, l0, 8, g, l, h, h, h, h, 9313814, e+16)
	c = m.M
	G = m.ExcPending
	if G != 0 {
		goto d
	}
	goto c
g:
	l = 3
	goto h
bz:
	u = 2
	goto bA
dx:
	b = 8704451
	goto b
dw:
	b = 8403380
	goto b
dv:
	b = 8796871
	goto b
du:
	b = 8796945
	goto b
dt:
	b = 8719826
	goto b
ds:
	b = 8913087
	goto b
dr:
	b = 8907313
	goto b
dq:
	b = 8484498
	goto b
dp:
	b = 8590991
	goto b
do:
	b = 8710124
	goto b
dn:
	b = 8436728
	goto b
dm:
	b = 8591069
	goto b
dl:
	b = 8590796
	goto b
dk:
	b = 8589328
	goto b
dj:
	b = 8392755
	goto b
di:
	b = 8721439
	goto b
dh:
	b = 8437914
	goto b
dg:
	b = 8511675
	goto b
df:
	b = 8722333
	goto b
de:
	b = 8698073
	goto b
dd:
	b = 8843456
	goto b
dc:
	b = 8816206
	goto b
db:
	b = 8897885
	goto b
da:
	b = 8510638
	goto b
c9:
	b = 8659806
	goto b
c8:
	b = 8902004
	goto b
c7:
	b = 8391051
	goto b
c6:
	b = 8396211
	goto b
c5:
	b = 8903988
	goto b
c4:
	b = 8872648
	goto b
c3:
	b = 8874390
	goto b
c2:
	b = 8838796
	goto b
c1:
	b = 8588863
	goto b
c0:
	b = 8395825
	goto b
cZ:
	b = 8872672
	goto b
cY:
	b = 8698000
	goto b
cX:
	b = 8750773
	goto b
cW:
	b = 8736022
	goto b
cV:
	b = 8533634
	goto b
cU:
	b = 8547728
	goto b
cT:
	b = 8396337
	goto b
cS:
	b = 8588482
	goto b
cR:
	b = 8711800
	goto b
cQ:
	b = 8510551
	goto b
cP:
	b = 8843851
	goto b
cO:
	b = 8510759
	goto b
cN:
	b = 8501018
	goto b
cM:
	b = 8590169
	goto b
cL:
	b = 8934476
	goto b
cK:
	b = 8543642
	goto b
cJ:
	b = 8927668
	goto b
cI:
	b = 8394596
	goto b
cH:
	b = 8848283
	goto b
cG:
	b = 8582861
	goto b
cF:
	b = 8838233
	goto b
cE:
	b = 8929579
	goto b
cD:
	b = 8592251
	goto b
bI:
	b = 8601802
	goto b
bQ:
	b = 8762507
	goto b
cB:
	b = 8392786
	goto b
cA:
	b = 8551947
	goto b
i:
	b = 8464191
	goto b
cz:
	b = 8934763
	goto b
cn:
	b = 8762168
	goto b
cy:
	b = 8750872
	goto b
cx:
	b = 8669475
	goto b
cs:
	b = 8720911
	goto b
cr:
	b = 8935852
	goto b
bE:
	b = 8464673
	goto b
bD:
	b = 8391071
	goto b
ck:
	b = 9265304
	goto b
cl:
	b = 8826196
	goto b
bR:
	b = 9286225
	goto b
bS:
	b = 9271275
	goto b
cj:
	b = 9268582
	goto b
ci:
	b = 8880471
	goto b
ca:
	b = 8907543
	goto b
bN:
	b = 9268599
	goto b
co:
	b = 8817123
	goto b
b7:
	b = 8907029
	goto b
b6:
	b = 8917191
	goto b
b8:
	b = 8915280
	goto b
cw:
	b = 8906663
	goto b
b9:
	b = 8481132
	goto b
cC:
	b = 8481272
	goto b
cp:
	b = 8906954
	goto b
ch:
	b = 9268569
	goto b
bM:
	b = 8481211
	goto b
b5:
	b = 8907108
	goto b
b4:
	b = 8907146
	goto b
ce:
	b = 8906991
	goto b
b3:
	b = 8907068
	goto b
b2:
	b = 8660290
	goto b
cd:
	b = 8660250
	goto b
b1:
	b = 8660208
	goto b
cv:
	b = 8895295
	goto b
cq:
	b = 8917005
	goto b
b0:
	b = 8660751
	goto b
bZ:
	b = 8806536
	goto b
cc:
	b = 8826742
	goto b
bY:
	b = 8825374
	goto b
cm:
	b = 9235406
	goto b
cg:
	b = 8753033
	goto b
cf:
	b = 8753184
	goto b
cb:
	b = 8460261
	goto b
bX:
	b = 8907211
	goto b
bW:
	b = 8907181
	goto b
bU:
	b = 8538880
	goto b
bV:
	b = 8907287
	goto b
ct:
	b = 8481169
	goto b
bT:
	b = 8907258
	goto b
cu:
	b = 8626288
	goto b
bP:
	b = 9268624
	goto b
bO:
	b = 8825789
	goto b
bL:
	b = 8745530
	goto b
bK:
	b = 8745492
	goto b
bJ:
	b = 8464618
	goto b
bB:
	b = 8590594
	goto b
bH:
	b = 8783238
	goto b
bG:
	b = 8782266
	goto b
}
func Fn12380(m *base.Module, l0 int32) {
	a := m.M
	var p, q, d, r, s, t, u, b, v, e, f, w, g, h, x, c int32
	var i, y, z, A, B, C, j, D, E, F, k, l, G, n, o, H int32
	var I, J int32
	if l0 == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if p == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if r == 0 {
		goto c
	}
	s = Fn12578(m, l0+108, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = s & u
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	f = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if f&30 != 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	c = x
f:
	if c == 0 {
		goto d
	}
	i = Fn12622(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	if i != 0 {
		goto d
	}
	Fn12324(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
d:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if A != 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if F == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+92))
	l = k | 1
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	G = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if G != 0 {
		goto j
	}
	o = l
k:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if H == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = o | 2
g:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	if I&2 == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J | 4
a:
	return
b:
	return
h:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	c = w
	goto f
e:
	c = (0 - f&1) & 9164328
	goto f
i:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+360)))
	if B&4 != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if C != 0 {
		goto a
	}
	j = Fn12412(m, b, 8708661, 9074270, 8876071)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	if j != 0 {
		goto a
	}
	Fn12324(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	return
j:
	n = k | 9
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	o = n
	goto k
}
func Fn12422(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, p, q, f, l, r, d, g, s, t, u, v, n, w, x int32
	var y, z, b, A, c, B, h, C, D, i, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, R, o, S, T, U, V, e int32
	_, _, _, _, _ = C, F, K, O, Q
	j = 0
	if l1 == j {
		goto h
	}
	if l2 != 0 {
		d = j
		g = 0
		goto e
	}
	k = 1
	if l0 == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if p == 13 {
		f = 4
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if q == 0 {
		goto f
	}
	f = 0
g:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if l == 0 {
		d = k
		g = f
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = k
	g = f | base.B2i32(r == 2)
e:
	if l1 == 0 {
		goto i
	}
	if d != 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 1 < uint32(u-3) {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if v != 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if n == 0 {
		goto j
	}
	y = Fn12622(m, n)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = y
c:
	return e
h:
	return 0
f:
	f = 2
	goto g
i:
	s = Fn12622(m, 9355702)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		e = s
		goto c
	}
a:
	return 0
d:
	b = Fn12132(m, 50)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if b != 0 {
		goto k
	}
l:
	e = 0
	goto c
j:
	w = Fn12622(m, 9355702)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = w
	goto c
k:
	c = l1
m:
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch B - 3 {
	case 0, 1:
		goto n
	case 2:
		goto o
	default:
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if o != 0 {
		c = o
		goto m
	}
	S = Fn12134(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn12135(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	e = S
	goto c
p:
	Fn12135(m, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto l
o:
	if d == 0 {
		goto q
	}
	K = Fn12145(m, b, 9272114, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = Fn12146(m, b, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn12145(m, b, 9156674, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
n:
	h = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if h == 0 {
		goto b
	}
	if d == 0 {
		goto r
	}
	i = Fn12584(m, h, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if i == 0 {
		goto p
	}
	F = Fn12146(m, b, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	m.T0[H].(func(*base.Module, int32))(m, i)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
r:
	C = Fn12146(m, b, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
q:
	Fn12420(m, b, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12695(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, S, p, T, t, C, u, v, U, V, D, W, E, F, G, H int32
	var q, X, Y, I, b, d, w, Z, aa, ab, ac, ad, g, ae, af, r int32
	var ag, ah, ai, aj, J, e, c, K, x, L, N, f, s, ak, al, O int32
	var h, am, i, j, y, P, k, l, z, Q, R, A, B, an, n int32
	o = 0
	S = m.G0
	p = S - 16
	m.G0 = p
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if T != 1 {
		n = o
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = 8994063
	if t != C {
		goto h
	}
i:
	G = 0
j:
	H = G
k:
	if H != 0 {
		n = o
		goto b
	}
	q = 0
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Y = Fn12628(m, X, 8994063)
	a = m.M
	if Y != 0 {
		f = q
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if I == 0 {
		f = q
		goto c
	}
	b = I
	d = q
	w = q
l:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if Z != 0 {
		e = d
		c = w
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ab = Fn12628(m, aa, 8479954)
	a = m.M
	if ab == 0 {
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ad = Fn12628(m, ac, 8460308)
	a = m.M
	if ad != 0 {
		goto n
	}
	g = b
o:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	af = Fn12628(m, ae, 8426594)
	a = m.M
	if af != 0 {
		e = d
		c = g
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if r == 0 {
		e = d
		c = g
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if ag != 3 {
		e = d
		c = g
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if ah != 0 {
		e = d
		c = g
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(r)+40))
	aj = Fn12628(m, ai, 8815322)
	a = m.M
	if aj != 0 {
		goto p
	}
	J = 1
q:
	e = J
	c = g
a:
	K = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if K != 0 {
		b = K
		d = e
		w = c
		goto l
	}
	x = 0
	if e == x {
		f = x
		goto c
	}
	if c == 0 {
		f = x
		goto c
	}
	L = 1
	N = c
r:
	*(*int32)(unsafe.Add(a, uint32(p+12))) = L
	f = N
c:
	if f == 0 {
		n = o
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if s == 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if ak != 3 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if al != 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(s)+40))
	if O != 0 {
		h = O
		goto s
	}
d:
	h = 9355702
s:
	am = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if am == 0 {
		goto t
	}
	an = Fn12694(m, h, l1+8)
	a = m.M
	if an == 0 {
		n = o
		goto b
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	n = 1
b:
	m.G0 = p + 16
	return n
h:
	if t == 0 {
		goto v
	}
	u = t
	v = C
w:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[129]))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[129]))))
	E = V - W
	if E != 0 {
		G = E
		goto j
	}
	F = 1
	if D != 0 {
		u = u + F
		v = v + F
		goto w
	}
	goto i
v:
	H = -1
	goto k
m:
	L = 0
	N = b
	goto r
n:
	g = w
	goto o
p:
	J = d
	goto q
t:
	i = Fn27955(m, h)
	a = m.M
	if i == 0 {
		goto x
	}
	j = 0
y:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(j+h))))
	if y != 32 {
		goto z
	}
A:
	P = j + 1
	if i != P {
		j = P
		goto y
	}
	k = i
e:
	l = i
B:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l+(h-1)))))
	if z != 32 {
		goto C
	}
f:
	Q = l - 1
	if Q != 0 {
		l = Q
		goto B
	}
	R = k
D:
	A = R
	B = 0
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
	goto u
x:
	R = 0
	goto D
z:
	if y == 11 {
		k = j
		goto e
	}
	if uint32((y-14)&255) < 251 {
		k = j
		goto e
	}
	goto A
C:
	if z == 11 {
		A = k
		B = l
		goto g
	}
	if uint32((z-14)&255) < 251 {
		A = k
		B = l
		goto g
	}
	goto f
	goto f
}
func Fn12697(m *base.Module, l0 int32) int32 {
	c := m.M
	var d, s, l, t, u, n, v, w, f, x, g, a, b, h, i, j int32
	var y, z, o, A, p, q, r, k, e int32
	d = 0
	if l0 == d {
		e = d
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	switch s | 32 - 99 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		e = d
	case 6:
		a = 8630554
		b = l0
		goto a
	case 10:
		goto g
	case 11:
		goto h
	case 15:
		goto i
	case 16:
		goto j
	}
b:
	return e
a:
	h = b + 1
	if h != a {
		goto k
	}
l:
	r = 0
m:
	k = r
d:
	e = base.B2i32(k == 0)
	goto b
c:
	a = g
	b = l0
	goto a
j:
	g = 8907443
	goto c
i:
	g = 8401880
	goto c
h:
	w = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
	if w&223 != 79 {
		e = d
		goto b
	}
	f = l0 + 2
	x = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+2)))
	switch x | 32 - 104 {
	case 0:
		a = 8770851
		b = f
		goto a
	default:
		e = d
		goto b
	case 10:
		goto n
	case 11:
		goto o
	case 15:
		goto p
	}
g:
	g = 8829085
	goto c
f:
	u = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
	switch u | 32 - 101 {
	case 0:
		goto q
	default:
		e = d
		goto b
	case 4:
		a = 8928131
		b = l0 + 1
		goto a
	}
e:
	l = l0 + 1
	t = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
	switch t | 32 - 104 {
	case 0:
		a = 8929413
		b = l
		goto a
	default:
		e = d
		goto b
	case 7:
	}
	a = 8493571
	b = l
	goto a
q:
	n = l0 + 2
	v = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+2)))
	switch v | 32 - 99 {
	case 0:
		a = 8806962
		b = n
		goto a
	default:
		e = d
		goto b
	case 3:
	}
	a = 8619087
	b = n
	goto a
p:
	a = 8630371
	b = f
	goto a
o:
	a = 8867781
	b = f
	goto a
n:
	a = 8772241
	b = f
	goto a
k:
	if h == 0 {
		goto r
	}
	if a == 0 {
		goto s
	}
	i = h
	j = a
t:
	y = int32(*(*uint8)(unsafe.Add(c, uint32(i))))
	z = int32(*(*uint8)(unsafe.Add(c, uint32(y)+uint32(_consts[129]))))
	o = int32(*(*uint8)(unsafe.Add(c, uint32(j))))
	A = int32(*(*uint8)(unsafe.Add(c, uint32(o)+uint32(_consts[129]))))
	p = z - A
	if p != 0 {
		r = p
		goto m
	}
	q = 1
	if o != 0 {
		i = i + q
		j = j + q
		goto t
	}
	goto l
r:
	k = -1
	goto d
s:
	k = 1
	goto d
}
func Fn12791(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, v, b, w, c, x, y, j, k, l, e, n, o, z, d int32
	var p, A, B, q, C, D, E, F, G, f, r, H, s, I, J, K int32
	var t, u, L, g int32
	var N, O int64
	h = 0
	if l0 == h {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != -1 {
		g = i
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[130]))
	b = m.T0[v].(func(*base.Module, int32) int32)(m, 88)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if b == 0 {
		g = -1
		goto b
	}
	base.MemoryFill(m, b, int32(0), int32(88))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -1
	c = Fn12782(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto e
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if k != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -1
	N = *(*int64)(unsafe.Add(a, uint32(l0)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = O
	K = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	t = Fn12795(m, b)
	a = m.M
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	Fn12786(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = t
	g = t
b:
	return g
d:
	return -1
a:
	return 0
e:
	Fn12786(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return -1
f:
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if 0 < l {
		goto h
	}
	s = k
i:
	I = *(*int32)(unsafe.Add(a, _consts[6]))
	m.T0[I].(func(*base.Module, int32))(m, s)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto g
h:
	e = 0
	n = l
	o = h
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	d = *(*int32)(unsafe.Add(a, uint32(z+e)))
	if d != 0 {
		goto k
	}
	f = n
l:
	r = o + 1
	if r < f {
		e = e + 4
		n = f
		o = r
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+56))
	s = H
	goto i
k:
	p = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if p != 0 {
		goto m
	}
n:
	q = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if q != 0 {
		goto o
	}
c:
	E = *(*int32)(unsafe.Add(a, _consts[6]))
	m.T0[E].(func(*base.Module, int32))(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+52))
	f = G
	goto l
m:
	A = *(*int32)(unsafe.Add(a, _consts[6]))
	m.T0[A].(func(*base.Module, int32))(m, p)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto n
o:
	C = *(*int32)(unsafe.Add(a, _consts[6]))
	m.T0[C].(func(*base.Module, int32))(m, q)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn13116(m *base.Module, l0 int32) int32 {
	d := m.M
	var i, e, l, a, f, j, g, h, v, n, o, w, p, x, q, k int32
	var r, s, y, b, t, u, c int32
	i = 0
	if l0 == i {
		goto d
	}
	e = l0
e:
	l = int32(*(*uint8)(unsafe.Add(d, uint32(e))))
	switch l {
	case 0:
		goto f
	default:
	case 9, 10, 13, 32:
		goto g
	}
	a = e
	f = l
	j = i
h:
	g = f & 255
	if base.I32_extend8_s(f) < 0 {
		goto i
	}
	q = g - 9
	if 23 < uint32(q) {
		goto c
	}
	if int32(1)<<(uint(q)%32)&8388627 == 0 {
		goto c
	}
	k = a
	r = f
j:
	switch r & 255 {
	case 0:
		goto k
	default:
		b = k
	case 9, 10, 13, 32:
		goto l
	}
b:
	t = j + 1
	u = int32(*(*uint8)(unsafe.Add(d, uint32(b))))
	if u != 0 {
		a = b
		f = u
		j = t
		goto h
	}
	c = t
a:
	return c
d:
	return -1
f:
	c = i
	goto a
g:
	e = e + 1
	goto e
k:
	return j
i:
	h = -1
	v = int32(*(*int8)(unsafe.Add(d, uint32(a)+1)))
	if -65 < v {
		c = h
		goto a
	}
	n = a + 2
	o = 224
	if g&o != o {
		goto m
	}
	w = int32(*(*int8)(unsafe.Add(d, uint32(n))))
	if -65 < w {
		c = h
		goto a
	}
	p = 240
	if g&p == p {
		goto n
	}
	b = a + 3
	goto b
m:
	b = n
	goto b
n:
	if g&248 != 240 {
		c = h
		goto a
	}
	x = int32(*(*int8)(unsafe.Add(d, uint32(a)+3)))
	if -65 < x {
		c = h
		goto a
	}
	b = a + 4
	goto b
c:
	b = a + 1
	goto b
l:
	s = k + 1
	y = int32(*(*uint8)(unsafe.Add(d, uint32(s))))
	k = s
	r = y
	goto j
}
func Fn13188(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, k, l, n, o, p, c, q, r, f, s, t, u, v, w int32
	var x, y, z, A, B, C, D, g, d, E, h int32
	var e, i int64
	j = *(*int32)(unsafe.Add(a, _consts[130]))
	b = m.T0[j].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	p = *(*int32)(unsafe.Add(a, _consts[130]))
	c = m.T0[p].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	if l1 != 0 {
		goto g
	}
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	z = *(*int32)(unsafe.Add(a, _consts[6]))
	m.T0[z].(func(*base.Module, int32))(m, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	m.T0[B].(func(*base.Module, int32))(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return 0
c:
	return h
a:
	return 0
d:
	if l1 == 0 {
		h = 0
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	Fn12202(m, l, 0, n, 12, l1+136)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return 0
i:
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = D * 40
	if g != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	if l1 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	if d == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = E + 1
b:
	h = b
	goto c
e:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(c))) = 42949672960
	r = *(*int32)(unsafe.Add(a, _consts[130]))
	f = m.T0[r].(func(*base.Module, int32) int32)(m, 400)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	if f != 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, _consts[6]))
	m.T0[t].(func(*base.Module, int32))(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto f
g:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	Fn12202(m, v, 0, w, 12, l1+136)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto h
j:
	base.MemoryFill(m, f, int32(0), g)
	goto k
	goto b
}
func Fn13427(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var c, g, a, e, d, j, k, l, h, n, o, i, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)+28))
	if c <= 127 {
		goto f
	}
	if c <= 511 {
		goto g
	}
	if c == 512 {
		goto h
	}
	if c == 1024 {
		goto i
	}
	if c == 2048 {
		goto j
	}
b:
	g = 0
	*(*int32)(unsafe.Add(b, uint32(l2))) = g
	if l3 != 0 {
		goto k
	}
l:
	if l4 != 0 {
		i = g
		goto c
	}
d:
	f = 1
e:
	return f
c:
	*(*int32)(unsafe.Add(b, uint32(l4))) = i
	goto d
a:
	e = 0
	d = *(*int32)(unsafe.Add(b, uint32(l0+a<<2)+840))
	if d == e {
		f = e
		goto e
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+36))
	if j != 0 {
		goto m
	}
	h = 1
n:
	if h == 0 {
		f = e
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = d
	if l3 != 0 {
		goto o
	}
p:
	if l4 == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0+a<<2)+900))
	i = o
	goto c
j:
	a = 13
	goto a
i:
	a = 12
	goto a
q:
	a = 9
	goto a
h:
	a = 8
	goto a
r:
	a = 6
	goto a
s:
	a = 5
	goto a
t:
	a = 4
	goto a
u:
	a = 3
	goto a
v:
	a = 2
	goto a
w:
	a = 1
	goto a
f:
	switch c {
	case 0:
		goto q
	case 1:
		a = 0
		goto a
	case 2:
		goto w
	default:
		goto b
	case 4:
		goto v
	case 8:
		goto u
	case 16:
		goto t
	case 32:
		goto s
	}
g:
	if c == 128 {
		goto r
	}
	if c != 256 {
		goto b
	}
	a = 7
	goto a
k:
	*(*int32)(unsafe.Add(b, uint32(l3))) = 0
	goto l
m:
	k = *(*int32)(unsafe.Add(b, uint32(d)+16))
	if k == 0 {
		goto x
	}
y:
	h = 1
	goto n
x:
	l = *(*int32)(unsafe.Add(b, uint32(d)+40))
	*(*int32)(unsafe.Add(b, uint32(d)+40)) = l + 1
	goto y
o:
	n = *(*int32)(unsafe.Add(b, uint32(l0+a<<2)+676))
	*(*int32)(unsafe.Add(b, uint32(l3))) = n
	goto p
}
func Fn13743(m *base.Module, l0 int32) {
	a := m.M
	var l, n, o, p, q, r, s, t, u, v, d, b, f, g, w, x int32
	var y, h, z, A, B, C, D, E, c, F, i, G, H, I, J, K int32
	var L, N, O, e, j, P, Q, k, R int32
	_, _ = n, s
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	n = Fn14230(m, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn14256(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	s = Fn14230(m, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+992))
	Fn15841(m, u, 8979225, 28)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+992)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+988))
	if d != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+988)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+2476))
	Fn15059(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+2480))
	Fn15487(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+2488))
	Fn15016(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+2492))
	if c != 0 {
		goto e
	}
f:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+2596))
	Fn15841(m, I, 8979225, 1413)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+2600))
	Fn15841(m, K, 8979225, 1414)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if N == 768 {
		goto g
	}
b:
	e = 1048
h:
	j = l0 + e
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn15841(m, P, 8979225, 37)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	k = e + 44
	if k != 2456 {
		e = k
		goto h
	}
	Fn15841(m, l0, 8979225, 1420)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		return
	}
a:
	return
c:
	b = d*28 + l0 + 32
	f = d
i:
	g = b + 20
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if w != 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn15841(m, x, 8979225, 136)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	h = f - 1
	if h != 0 {
		b = b - 28
		f = h
		goto i
	}
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	goto k
e:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if i != 0 {
		goto l
	}
m:
	Fn15841(m, c, 8986976, 61)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto f
l:
	m.T0[i].(func(*base.Module, int32))(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto m
g:
	Fn15844(m, l0+2520, 64)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, r, s, t, u, l, v, b, w, x, y, z, e, A, c, f int32
	var B, n, C, D, g, h, o, E, i, p, F, G, H, I, J, K int32
	var j, L, N, k, O, d int32
	q = Fn13650(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		d = 2
		goto b
	}
	if l2 != 128 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+2284))
	if t == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+2436))
	if u != 0 {
		goto c
	}
	l = Fn13781(m, l0, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if uint32(l) < 2 {
		d = l
		goto b
	}
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if w == 0 {
		goto h
	}
	if b == 0 {
		goto d
	}
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+2188))
	if e == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if A == 0 {
		goto d
	}
	c = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	f = Fn15838(m, c, 8975409, 397)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	*(*int32)(unsafe.Add(a, uint32(n)+740)) = f
	if f == 0 {
		goto i
	}
	if c != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(n)+744)) = c
	g = c
l:
	if g != 0 {
		i = g
		goto f
	}
d:
	h = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+2188))
	if o == h {
		i = h
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if E == 0 {
		d = 2
		goto b
	}
	i = h
f:
	p = 414
	F = Fn15882(m, l1, 35, 2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		j = p
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	I = *(*int32)(unsafe.Add(a, uint32(H)+740))
	J = Fn15885(m, l1, I, i, 2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		d = 1
		goto b
	}
	j = p
g:
	Fn14959(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn14960(m, 8975409, j, 8484714)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	k = 0
	Fn13931(m, l0, 80, 786691, k, k)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = k
b:
	return d
a:
	return 0
h:
	if b == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+740))
	if x == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if y == 772 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+744))
	g = z
	goto l
i:
	j = 399
	goto g
j:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+2188))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	base.MemoryCopy(m, f, D, c)
	goto k
}
func Fn13854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var v, b, w, x, f, d, y, z, A, B, g, C, h, i, D, E int32
	var j, F, k, G, l, n, o, H, c, p, I, q, r, s, J, K int32
	var t, u, L, N, O, P, Q, e int32
	if l2 == 16384 {
		e = 1
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+2580))
	if v != 0 {
		goto f
	}
	k = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	l = G + 68
	n = int32(uint32(l2^-1)>>7) & 2
	o = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if o != 0 {
		goto g
	}
h:
	s = 0
i:
	if s == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = Fn13873(m, l0, l2, 18, N, O, l3, l4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		e = k
		goto b
	}
c:
	e = 1
b:
	return e
f:
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+2100))
	Fn15841(m, w, 8975409, 1831)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(l0)+2104)) = uint16(b)
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+2100)) = f
	if b == f {
		goto c
	}
	d = Fn15838(m, b, 8975409, 1836)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2100)) = d
	if d == 0 {
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(b) <= uint32(h) {
		goto l
	}
	Fn14959(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn14960(m, 8975409, 1843, 8487928)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	j = 0
	Fn13931(m, l0, 80, 786691, j, j)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		return 0
	}
a:
	return 0
k:
	z = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+2104)) = uint16(z)
	Fn14959(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn14960(m, 8975409, 1839, 8487928)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = 0
	Fn13931(m, l0, 80, 524303, g, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return 0
l:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h - b
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + b
	goto c
m:
	base.MemoryCopy(m, d, i, b)
	goto n
g:
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	c = H
	p = k
o:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if 18 != I {
		goto d
	}
	if n == 2 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if n == q {
		goto e
	}
	if q != 2 {
		goto d
	}
e:
	s = c
	goto i
d:
	r = p + 1
	if o != r {
		c = c + 36
		p = r
		goto o
	}
	goto h
j:
	Fn14959(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn14960(m, 8975409, 1860, 8487928)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	t = 110
	u = 0
	Fn13931(m, l0, t, t, u, u)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return 0
}
func Fn13863(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, b, o, p, q, r, e, f, s, t, g, u, h, i, j, v int32
	var w, x, k, y, z, A, l, B, C, D, E, F, n, G, d int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 8192 {
		goto d
	}
	if c != 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+2236))
	if C != 0 {
		goto f
	}
c:
	Fn14959(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn14960(m, 8975409, 2384, 8995259)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = 0
	Fn13931(m, l0, 47, 110, n, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return 0
b:
	return d
d:
	if 4 <= uint32(c) {
		goto g
	}
h:
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14960(m, 8975409, 2347, 8995259)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	Fn13931(m, l0, 50, 174, g, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return 0
i:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	i = q<<16 | r<<24 | p<<8 | o
	*(*int32)(unsafe.Add(a, uint32(h)+756)) = i
	j = 1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+225)))
	if v&32 == 0 {
		d = j
		goto b
	}
	if i == -1 {
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+756)) = 1
	Fn14959(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn14960(m, 8975409, 2365, 8995259)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = 0
	Fn13931(m, l0, 47, 174, k, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return 0
g:
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	e = 4
	f = c - e
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + e
	if f == 0 {
		goto i
	}
	goto h
a:
	return 0
e:
	Fn14959(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn14960(m, 8975409, 2373, 8995259)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = 0
	Fn13931(m, l0, 50, 110, l, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+2232)) = 2
	d = 1
	goto b
f:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if D != 0 {
		goto j
	}
	goto c
	goto c
}
func Fn14919(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, e, c, d, n, o, p, q, r, s, g, h, t, u, i int32
	var v, w, f, x, y, z, A, B, j, C, D, E, F, k, G int32
	var H, I, J int64
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	e = m.G0
	c = e + -64
	m.G0 = c
	d = b + 8
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = Fn15762(m, n, 11)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = Fn15787(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = g
	if r != 0 {
		goto c
	}
	h = g
d:
	if h == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = w
	H = *(*int64)(unsafe.Add(a, _consts[132]))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = H
	I = *(*int64)(unsafe.Add(a, _consts[133]))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = I
	J = *(*int64)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 9355702
	f = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	y = x & 254
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = Fn15768(m, z, 21, e+-36, e+-32, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = A
f:
	m.G0 = c - -64
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if j != 0 {
		goto g
	}
h:
	D = Fn15762(m, l0, 11)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn16237(m, D, 9722, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if k != 0 {
		goto i
	}
b:
	m.G0 = b + 32
	return
a:
	return
c:
	h = o
	goto d
e:
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14960(m, 8982417, 356, 8741235)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 60, 524550, i, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto f
g:
	Fn16237(m, j, 9722, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto h
i:
	Fn16227(m, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn15003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, l, c, n, o, f, g, p, q, r, s, t, h, u, i, v int32
	var w, x, y, z, j, A, B, C, e, D, E, F, G, k, H, I int32
	var d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l0 == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	c = l
f:
	switch l1 - 101 {
	case 0:
		goto c
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 12, 13, 14, 15, 16, 17, 18, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46:
		goto g
	case 10:
		goto h
	case 11:
		goto i
	case 19:
		goto j
	case 47:
		goto k
	default:
	}
	switch l1 - 1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	case 10:
		goto c
	case 11:
		goto n
	}
g:
	H = Fn14237(m, c, l1, l2, l3)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	d = H
b:
	return d
e:
	c = 0
	goto f
d:
	k = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k
	return k
j:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
	goto d
n:
	E = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	F = Fn15030(m, E, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto d
	}
	return 0
h:
	e = Fn15022(m, b, l3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if e <= 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	return e
c:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = x & -16
	y = Fn14237(m, c, l1, l2, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	A = *(*int32)(unsafe.Add(a, uint32(j)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	C = *(*int32)(unsafe.Add(a, uint32(j)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = B | C&15
	return y
m:
	i = 1
	if b == 0 {
		d = i
		goto b
	}
	if c == 0 {
		d = i
		goto b
	}
	v = Fn14237(m, c, 2, l2, l3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return v
k:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if u == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l3
	return 1
i:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if s == 0 {
		goto p
	}
	if b == 0 {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	h = t
r:
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
	return 1
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if n == 0 {
		goto s
	}
	if b == 0 {
		goto t
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	f = o
u:
	g = Fn15022(m, b, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if g <= 0 {
		d = g
		goto b
	}
	q = Fn14237(m, c, 1, l2, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return q
s:
	return 0
t:
	f = 0
	goto u
a:
	return 0
p:
	return 0
q:
	h = 0
	goto r
o:
	return 0
}
func Fn15214(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, b, k, l, x, y, z, A, B, f, n, C, g, D, E, o int32
	var F, G, d, H, p, I, q, J, K, r, L, N, O, P, Q, c int32
	var e, R, S, T, U, V, s, W, X, Y, Z, aa, ab, h, ac, ad int32
	var t, ae, i, j, af, u, v, ag int32
	w = m.G0
	b = w - 32
	m.G0 = b
	k = b + 28
	l = b + 8
	if k != 0 {
		goto g
	}
h:
	if l != 0 {
		goto i
	}
j:
	f = b + 16
	n = b + 12
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if g == 0 {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if n == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(n))) = E
b:
	o = 0
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if F != 16 {
		h = o
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = Fn14142(m, b+28, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if d == 0 {
		h = o
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	r = Fn16077(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if r != 920 {
		goto l
	}
	P = Fn15205(m, 0, b+24, q)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	c = P
m:
	if c == 0 {
		goto d
	}
	e = Fn14341(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if e != 0 {
		goto n
	}
e:
	Fn14959(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn14960(m, 8985620, 225, 9160440)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	s = 0
	Fn14961(m, 5, 106, s, s)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn14337(m, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
o:
	i = d
	j = c
f:
	Fn15176(m, j)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	u = i
	v = 0
p:
	Fn14087(m, u)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.G0 = b + 32
	return v
g:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = A
	goto h
i:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l))) = B
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(f))) = -1
	goto b
c:
	Fn14959(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn14960(m, 8985620, 238, 9160440)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	t = 0
	Fn14961(m, 5, 104, t, t)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		i = h
		j = 0
		goto f
	}
a:
	return 0
d:
	h = d
	goto c
l:
	if r != 28 {
		goto d
	}
	N = Fn15203(m, 0, b+24, q)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = N
	goto m
q:
	aa = Fn15167(m, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		u = d
		v = c
		goto p
	}
	i = d
	j = c
	goto f
r:
	Y = Fn15185(m, c, 0, e)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto q
	}
	goto o
n:
	S = Fn14035(m, d, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto r
	}
	goto e
	goto e
}
func Fn15270(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, x, b, l, n, o, y, z, A, j, p, B, k, C, D, E int32
	var q, F, G, r, H, s, I, c, J, i, K, t, L, e, f, g int32
	var h, N, O, u, P, Q, R, v, S, T, U, V, w int32
	_ = U
	d = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	l = b + 28
	n = b + 8
	if l != 0 {
		goto e
	}
f:
	if n != 0 {
		goto g
	}
h:
	j = b + 16
	p = b + 12
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if k == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if p == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(p))) = D
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	switch E + 1 {
	case 0, 6:
		goto j
	default:
		e = 0
		f = 105
		g = 61
		h = d
	case 17:
		goto k
	}
b:
	Fn14959(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn14960(m, 8982220, g, 8865093)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	u = 0
	Fn14961(m, 10, f, u, u)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn14084(m, h)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn15255(m, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	w = d
l:
	m.G0 = b + 32
	return w
e:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = y
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = z
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(n))) = A
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(j))) = -1
	goto c
m:
	v = 1
	S = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = S + v
	Fn14084(m, i)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn15603(m, l0, 116, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	w = v
	goto l
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i = Fn14142(m, b+28, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if i == 0 {
		goto n
	}
	t = Fn14035(m, i, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = t
	if t != 0 {
		goto m
	}
	e = c
	f = 108
	g = 71
	h = i
	goto b
j:
	s = Fn15254(m, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if s != 0 {
		c = s
		goto d
	}
	e = 0
	f = 524298
	g = 57
	h = d
	goto b
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	r = Fn15263(m, 0, b+24, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if r != 0 {
		c = r
		goto d
	}
	e = 0
	f = 104
	g = 51
	h = d
	goto b
a:
	return 0
n:
	e = c
	f = 104
	g = 66
	h = d
	goto b
}
func Fn15296(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, t, b, h, i, u, v, j, k, l, w, x, y, z, A, B int32
	var n, C, e, o, p, d, D, E, F, q, G, H, I, J, K, L int32
	var r, N, O, f, P, Q, s, R, S, T, U, V, W, g int32
	_ = V
	c = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	h = b + 12
	i = b + 8
	if h != 0 {
		goto e
	}
f:
	if i != 0 {
		goto g
	}
h:
	j = b + 28
	k = b + 16
	if j != 0 {
		goto i
	}
j:
	if k != 0 {
		goto k
	}
l:
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = Fn14754(m, z, A, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	if n == 0 {
		g = c
		goto b
	}
	e = b + 28
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	p = b + 20
	if p == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	if d == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if D != 0 {
		goto m
	}
c:
	Fn14959(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn14960(m, 8988728, 1144, 8411161)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = 0
	Fn14961(m, 16, 786690, q, q)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = 0
d:
	if f == 0 {
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+20))
	V = Fn15603(m, l0, 408, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = 1
b:
	m.G0 = b + 32
	return g
e:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	goto f
g:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	goto h
i:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b+24))) = x
	goto j
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	goto l
a:
	return 0
m:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	I = Fn14778(m, d, H, o, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		O = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = O + o
		f = d
		goto d
	}
	Fn14959(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn14960(m, 8988728, 1150, 8411161)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	r = 0
	Fn14961(m, 16, 524304, r, r)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = 0
	goto d
n:
	Fn14959(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn14960(m, 8982176, 119, 8865062)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	s = 0
	Fn14961(m, 16, 142, s, s)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn14757(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	g = c
	goto b
}
func Fn15321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, L, c, f, h, e, N, b, O, P, Q, R, v, w, S, x int32
	var T, U, V, W, n, y, X, Y, Z, aa, ab, ac, z, A, B, ad int32
	var ae, af, C, i, j, ag, ah, ai, aj, ak, al, D, am, E, o, an int32
	var k, F, l, p, q, G, H, ao, ap, r, s, t, I, aq, ar, u int32
	var as, at, J, K, au, g int32
	d = 0
	L = m.G0
	c = L - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	if l0 == d {
		g = d
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f == 0 {
		g = d
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if h == 0 {
		g = d
		goto c
	}
	e = Fn15889(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if e == 0 {
		g = d
		goto c
	}
	b = Fn14312(m, l3)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	Fn14317(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn14748(m, h, e, 0, b, c+8)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+16))
	w = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if w != 0 {
		goto i
	}
	n = 4
j:
	if v != 0 {
		goto k
	}
	A = n
l:
	B = Fn15899(m, e)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, l1, A, B)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	i = B
	j = ae
d:
	Fn15890(m, e)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn15947(m, i)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn15841(m, ai, 8982176, 589)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn15841(m, ak, 8982176, 590)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if b != 0 {
		goto m
	}
e:
	Fn14316(m, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	g = j
c:
	m.G0 = c + 16
	return g
a:
	return 0
b:
	C = 0
	i = C
	j = C
	goto d
h:
	i = 0
	j = d
	goto d
i:
	S = *(*int32)(unsafe.Add(a, uint32(f)+24))
	x = Fn14826(m, h, w, S, c+12, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = Fn15898(m, e, 8990353, U, x)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto b
	}
	n = 6
	goto j
k:
	y = Fn14794(m, h)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if y <= 0 {
		goto b
	}
	Y = Fn15896(m, e, v, int32(uint32(y+7)>>3))
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)+32))
	ab = Fn15891(m, e, 8766830, int32(uint32(aa)>>12)&1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		A = n | 129
		goto l
	}
	z = 0
	i = z
	j = z
	goto d
m:
	D = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if D != 0 {
		goto n
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+24))
	E = am - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	o = *(*int32)(unsafe.Add(a, uint32(b)+32))
	an = *(*int32)(unsafe.Add(a, uint32(b)+20))
	k = *(*int32)(unsafe.Add(a, uint32(an+E<<2)))
	if uint32(o) <= uint32(k) {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = o - k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F - l
	p = 1
	q = (F - p) & 15
	if l&p == 0 {
		r = l
		s = q
		goto g
	}
	G = 1
	H = l - G
	if q != 0 {
		r = H
		s = q - G
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	r = H
	s = 15
g:
	if o == k+p {
		goto f
	}
	t = s
	I = r
o:
	if t == 0 {
		goto p
	}
	u = t - 1
q:
	if u != 0 {
		goto r
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at
	J = 15
s:
	K = I - 2
	if K != 0 {
		t = J
		I = K
		goto o
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D - 1
	goto e
p:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	u = 15
	goto q
r:
	J = u - 1
	goto s
}
func Fn15613(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, y, g, z, c, n, o, A, p, B, q, C, D, E, b, r int32
	var s, h, F, G, i, H, I, d, J, j, t, K, k, L, u, N int32
	var O, v, P, Q, w, R, S, T, U, V, W, X, e, Y, Z, x int32
	var aa, ab, ac, ad, f int32
	_, _, _, _ = H, Y, aa, ac
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l != 0 {
		goto e
	}
	g = 0
f:
	z = m.G0
	c = z - 16
	m.G0 = c
	n = 0
	o = Fn14237(m, l0, 81, n, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	p = Fn14237(m, l0, 80, 16, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if p <= 0 {
		goto g
	}
	b = l0
	r = 0
h:
	s = 0
	if s < o {
		goto i
	}
	h = s
j:
	F = Fn14237(m, b, 80, 16, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F <= 0 {
		goto k
	}
	d = Fn15147(m, l1, 134, 9018083, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = 0
	if d == j {
		k = j
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if t == 0 {
		k = j
		goto d
	}
	K = Fn16461(m, t)
	a = m.M
	k = K
d:
	if k == 0 {
		goto l
	}
	u = Fn15127(m, d, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn15139(m, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if u != -2 {
		e = u
		goto b
	}
m:
	if g != 0 {
		goto n
	}
	w = 0
	R = Fn14249(m, b, w, 128)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		e = w
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = Fn16070(m, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(c))) = 8411353
	W = Fn14268(m, b, 9322867, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	e = base.B2i32(0 < W)
b:
	Y = Fn14237(m, b, 80, h, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if r == 0 {
		f = e
		goto c
	}
	x = e
o:
	aa = Fn14253(m, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn14230(m, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	f = x
c:
	m.G0 = c + 16
	return f
e:
	y = *(*int32)(unsafe.Add(a, uint32(l)+32))
	g = y
	goto f
a:
	return 0
g:
	q = Fn14229(m, 23329188)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if q == 0 {
		goto p
	}
	D = Fn14252(m, q, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	b = D
	r = 1
	goto h
p:
	f = 0
	goto c
i:
	h = o
	goto j
k:
	i = 0
	H = Fn14237(m, b, 80, h, i)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if p <= 0 {
		x = i
		goto o
	}
	f = i
	goto c
l:
	Fn15139(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto m
n:
	v = 0
	P = m.T0[g].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, l1, v, v)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	e = P
	goto b
}
func Fn15647(m *base.Module, l0 int32) {
	a := m.M
	var w, x, b, c, k, l, y, z, A, d, B, e, n, o, C, D int32
	var E, f, F, g, p, q, G, H, I, h, J, i, r, s, K, L int32
	var N, j, O, t, u, v, P, Q int32
	w = m.G0
	m.G0 = w - 32
	x = m.G0
	if x < 0 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b&49648 != 0 {
		goto h
	}
	if b&2048 != 0 {
		goto i
	}
	if b&12288 != 0 {
		goto j
	}
	if b&1536 != 0 {
		goto k
	}
	if b&6 == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if t == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if u == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+84))
	if v != 0 {
		goto l
	}
a:
	Q = m.G0
	m.G0 = Q + 32
	return
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k == 0 {
		d = c
		goto c
	}
	l = 0
	if c == l {
		d = l
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+104))
	m.T0[y].(func(*base.Module, int32))(m, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = A
c:
	Fn15666(m, d)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
		goto a
	}
b:
	return
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n == 0 {
		f = e
		goto d
	}
	o = 0
	if e == o {
		f = o
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+36))
	m.T0[C].(func(*base.Module, int32))(m, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = E
d:
	Fn15424(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	goto a
j:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if p == 0 {
		h = g
		goto e
	}
	q = 0
	if g == q {
		h = q
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)+40))
	m.T0[G].(func(*base.Module, int32))(m, p)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = I
e:
	Fn15441(m, h)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	goto a
k:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if r == 0 {
		j = i
		goto f
	}
	s = 0
	if i == s {
		j = s
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)+40))
	m.T0[K].(func(*base.Module, int32))(m, r)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = N
f:
	Fn14983(m, j)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	goto a
l:
	m.T0[v].(func(*base.Module, int32))(m, t)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn15988(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, w, x, y, n, z, A, o, B, d, p, e, h, i, C, q int32
	var r, D, f, s, E, F, G, t, j, H, b, I, J, K, L, u int32
	var N, O, P, Q, R, S, T, k, v, U, V, c, g int32
	l = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if base.B2i32(x == 1) == 0 {
		g = l
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	n = 1
	if y&n == 0 {
		g = n
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if base.B2i32(A == 1) == 0 {
		g = 0
		goto c
	}
	o = 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if B&o == 0 {
		c = o
		goto a
	}
	d = 0
	p = *(*int32)(unsafe.Add(a, _consts[135]))
	if p == d {
		c = d
		goto a
	}
	e = 23471280
	h = p
	i = l
e:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if C&1 != 0 {
		goto f
	}
	k = i
g:
	v = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if v != 0 {
		e = e + 20
		h = v
		i = k
		goto e
	}
	if k <= 0 {
		goto h
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	V = U & 254
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(V)
	c = 1
a:
	g = c
c:
	return g
f:
	q = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r == q {
		j = q
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	f = D
	s = r
i:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	F = Fn27948(m, E, h)
	a = m.M
	if F == 0 {
		goto j
	}
	t = s - 1
	if t != 0 {
		f = f + 20
		s = t
		goto i
	}
	j = 0
d:
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b = Fn15982(m, h, H, j)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if b == 0 {
		c = d
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
	K = Fn14956(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K
	u = 0
	N = Fn15986(m, b, u, u)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N < 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = Fn16457(m, Q, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if R == 0 {
		goto l
	}
	k = i + 1
	goto g
j:
	G = *(*int32)(unsafe.Add(a, uint32(f+12)))
	j = G
	goto d
b:
	return 0
k:
	Fn15975(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	c = d
	goto a
l:
	Fn15975(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	c = d
	goto a
h:
	c = 0
	goto a
}
func Fn16131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, b, h, p, q, r, s, t, e, u, v, f, w, g, x, i int32
	var y, z, c, A, B, C, D, E, F, j, k, G, H, I, J, K int32
	var l, L, n, N, O, P, d int32
	o = m.G0
	b = o - 1104
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+1100)) = h
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p == 0 {
		goto d
	}
	if l3 == 0 {
		goto e
	}
	s = m.T0[l3].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, 1024, 0, l4)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = s
f:
	if e < 0 {
		goto g
	}
	g = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = l0 + 4
	y = Fn16125(m, x, 23469684, i, b, e, b+1024)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		d = g
		goto b
	}
	c = Fn15058(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if c == 0 {
		d = g
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = Fn15071(m, c, B, b+1024, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto c
	}
	E = Fn15066(m, c, l1, b+1100, l1, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+1100))
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	k = Fn15069(m, c, j+l1, b+1100)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if k == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	I = *(*int32)(unsafe.Add(a, uint32(b)+1100))
	*(*int32)(unsafe.Add(a, uint32(l2))) = H + I
	n = k
h:
	Fn15059(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn15844(m, b, 1024)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn15844(m, b+1024, 64)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	d = n
b:
	m.G0 = b + 1104
	return d
d:
	d = 1
	goto b
e:
	q = Fn16126(m, b, 1024, 0, l4)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		e = q
		goto f
	}
a:
	return 0
g:
	Fn14959(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn14960(m, 8987103, 467, 8615827)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 9, 104, f, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = f
	goto b
c:
	Fn14959(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn14960(m, 8987103, 494, 8615827)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 9, 101, l, l)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = g
	goto h
}
func Fn16161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var r, b, c, s, t, u, e, v, i, w, x, f, j, k, l, y int32
	var z, A, B, C, g, D, E, n, F, o, G, p, H, I, J, K int32
	var h, L, N, q, O, P, Q, R, S, d int32
	r = m.G0
	b = r - 80
	m.G0 = b
	if l4 == 0 {
		goto d
	}
	c = Fn14072(m, 23439756, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i != 0 {
		goto f
	}
	f = 1
g:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	l = *(*int32)(unsafe.Add(a, uint32(j)))
	y = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	z = Fn16171(m, l1, l2, k, l, 1, f, y, b+16, l5, l7, l8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto h
	}
	n = 0
	if l4 == n {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	o = F
j:
	if o <= 0 {
		q = n
		goto c
	}
	if l4 == 0 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	p = G
l:
	H = Fn16171(m, l1, l2, k, l, 2, f, p, b, l5, l7, l8)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		q = b
		goto c
	}
	Fn14959(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn14960(m, 8975343, 66, 8419913)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 35, 106, h, h)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn15508(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = h
b:
	m.G0 = b + 80
	return d
d:
	d = 0
	goto b
a:
	return 0
e:
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14960(m, 8975343, 43, 8419913)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 35, 101, e, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = e
	goto b
f:
	w = Fn14033(m, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = w
	goto g
h:
	Fn14959(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn14960(m, 8975343, 57, 8419913)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 35, 107, g, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15508(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = g
	goto b
c:
	Fn15508(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn15060(m, l0, l4, b+16, q, l6)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn15844(m, b+16, 64)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn15844(m, b, 16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	d = P
	goto b
i:
	o = 0
	goto j
k:
	p = 0
	goto l
}
func Fn17503(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, c, i, j, k, l, n, d, o, p, e, q, r, s, t int32
	var f, u, v, w, x, b, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = 4
	i = 252645135
	j = (g ^ int32(uint32(h)>>(uint(c)%32))) & i
	k = j<<(uint(c)%32) ^ h
	l = 65535
	n = g ^ j
	d = 16
	o = k&l ^ int32(uint32(n)>>(uint(d)%32))
	p = o ^ k
	e = 2
	q = o<<(uint(d)%32) ^ n
	r = 858993459
	s = (int32(uint32(p)>>(uint(e)%32)) ^ q) & r
	t = s ^ q
	f = 8
	u = s<<(uint(e)%32) ^ p
	v = 16711935
	w = (int32(uint32(t)>>(uint(f)%32)) ^ u) & v
	x = w ^ u
	b = 1
	y = w<<(uint(f)%32) ^ t
	z = 1431655765
	A = (int32(uint32(x)>>(uint(b)%32)) ^ y) & z
	*(*int32)(unsafe.Add(a, uint32(l0))) = A ^ y
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A<<(uint(b)%32) ^ x
	Fn17502(m, l0, l1, b)
	a = m.M
	Fn17502(m, l0, l2, 0)
	a = m.M
	Fn17502(m, l0, l3, b)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = (B ^ int32(uint32(C)>>(uint(b)%32))) & z
	E = D ^ B
	F = D<<(uint(b)%32) ^ C
	G = (int32(uint32(E)>>(uint(f)%32)) ^ F) & v
	H = G ^ F
	I = G<<(uint(f)%32) ^ E
	J = (int32(uint32(H)>>(uint(e)%32)) ^ I) & r
	K = J<<(uint(e)%32) ^ H
	L = I ^ J
	N = K&l ^ int32(uint32(L)>>(uint(d)%32))
	O = N ^ K
	P = N<<(uint(d)%32) ^ L
	Q = (int32(uint32(O)>>(uint(c)%32)) ^ P) & i
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q ^ P
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Q<<(uint(c)%32) ^ O
	return
}
func Fn17504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, i, c, j, k, l, n, o, d, p, q, e, r, s, t int32
	var u, f, v, w, x, y, b, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R int32
	g = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = 4
	j = 252645135
	k = (h ^ int32(uint32(i)>>(uint(c)%32))) & j
	l = k<<(uint(c)%32) ^ i
	n = 65535
	o = h ^ k
	d = 16
	p = l&n ^ int32(uint32(o)>>(uint(d)%32))
	q = p ^ l
	e = 2
	r = p<<(uint(d)%32) ^ o
	s = 858993459
	t = (int32(uint32(q)>>(uint(e)%32)) ^ r) & s
	u = t ^ r
	f = 8
	v = t<<(uint(e)%32) ^ q
	w = 16711935
	x = (int32(uint32(u)>>(uint(f)%32)) ^ v) & w
	y = x ^ v
	b = 1
	z = x<<(uint(f)%32) ^ u
	A = 1431655765
	B = (int32(uint32(y)>>(uint(b)%32)) ^ z) & A
	*(*int32)(unsafe.Add(a, uint32(l0))) = B ^ z
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B<<(uint(b)%32) ^ y
	Fn17502(m, l0, l3, g)
	a = m.M
	Fn17502(m, l0, l2, b)
	a = m.M
	Fn17502(m, l0, l1, g)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = (C ^ int32(uint32(D)>>(uint(b)%32))) & A
	F = E ^ C
	G = E<<(uint(b)%32) ^ D
	H = (int32(uint32(F)>>(uint(f)%32)) ^ G) & w
	I = H ^ G
	J = H<<(uint(f)%32) ^ F
	K = (int32(uint32(I)>>(uint(e)%32)) ^ J) & s
	L = K<<(uint(e)%32) ^ I
	N = K ^ J
	O = L&n ^ int32(uint32(N)>>(uint(d)%32))
	P = O ^ L
	Q = O<<(uint(d)%32) ^ N
	R = (int32(uint32(P)>>(uint(c)%32)) ^ Q) & j
	*(*int32)(unsafe.Add(a, uint32(l0))) = R ^ Q
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = R<<(uint(c)%32) ^ P
	return
}
func Fn17507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var aw, j, b, ax, t, u, v, w, x, y, z, A, B, C, D, E int32
	var F, k, l, G, d, n, H, I, J, K, e, L, N, O, P, Q int32
	var f, R, S, g, T, U, V, W, h, X, Y, Z, aa, c, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var at, au, o, p, q, ay, az, aA, i, r, av, s int32
	aw = m.G0
	j = 16
	b = aw - j
	m.G0 = b
	ax = *(*int32)(unsafe.Add(a, uint32(l7)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+7)))
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(t)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+6)))
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(u)
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+5)))
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(v)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(w)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+3)))
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(x)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(y)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+1)))
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(z)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l6))))
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(A)
	B = 8
	C = 24
	D = w | v<<(uint(B)%32) | u<<(uint(j)%32) | t<<(uint(C)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	E = A | z<<(uint(B)%32) | y<<(uint(j)%32) | x<<(uint(C)%32)
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	F = ax & 7
	if l2 == 0 {
		s = F
	} else {
		k = l0
		l = l1
		G = l2
		d = F
		n = 0
		H = D
		I = E
		for {
			if d == 0 {
				J = *(*int32)(unsafe.Add(a, uint32(b)))
				K = *(*int32)(unsafe.Add(a, uint32(b)+4))
				e = 4
				L = 252645135
				N = (J ^ int32(uint32(K)>>(uint(e)%32))) & L
				O = N<<(uint(e)%32) ^ K
				P = 65535
				Q = J ^ N
				f = 16
				R = O&P ^ int32(uint32(Q)>>(uint(f)%32))
				S = R ^ O
				g = 2
				T = R<<(uint(f)%32) ^ Q
				U = 858993459
				V = (int32(uint32(S)>>(uint(g)%32)) ^ T) & U
				W = V ^ T
				h = 8
				X = V<<(uint(g)%32) ^ S
				Y = 16711935
				Z = (int32(uint32(W)>>(uint(h)%32)) ^ X) & Y
				aa = Z ^ X
				c = 1
				ab = Z<<(uint(h)%32) ^ W
				ac = 1431655765
				ad = (int32(uint32(aa)>>(uint(c)%32)) ^ ab) & ac
				*(*int32)(unsafe.Add(a, uint32(b))) = ad ^ ab
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad<<(uint(c)%32) ^ aa
				Fn17502(m, b, l3, c)
				a = m.M
				Fn17502(m, b, l4, 0)
				a = m.M
				Fn17502(m, b, l5, c)
				a = m.M
				ae = *(*int32)(unsafe.Add(a, uint32(b)))
				af = *(*int32)(unsafe.Add(a, uint32(b)+4))
				ag = (ae ^ int32(uint32(af)>>(uint(c)%32))) & ac
				ah = ag ^ ae
				ai = ag<<(uint(c)%32) ^ af
				aj = (int32(uint32(ah)>>(uint(h)%32)) ^ ai) & Y
				ak = aj ^ ai
				al = aj<<(uint(h)%32) ^ ah
				am = (int32(uint32(ak)>>(uint(g)%32)) ^ al) & U
				an = am<<(uint(g)%32) ^ ak
				ao = al ^ am
				ap = an&P ^ int32(uint32(ao)>>(uint(f)%32))
				aq = ap ^ an
				ar = ap<<(uint(f)%32) ^ ao
				as = (int32(uint32(aq)>>(uint(e)%32)) ^ ar) & L
				*(*int32)(unsafe.Add(a, uint32(b))) = as ^ ar
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = as<<(uint(e)%32) ^ aq
				at = *(*int32)(unsafe.Add(a, uint32(b)+4))
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = at
				au = *(*int32)(unsafe.Add(a, uint32(b)))
				*(*int32)(unsafe.Add(a, uint32(b)+8)) = au
				o = n + 1
				p = at
				q = au
			} else {
				o = n
				p = H
				q = I
			}
			ay = int32(*(*uint8)(unsafe.Add(a, uint32(b+8+d))))
			az = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
			aA = ay ^ az
			*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(aA)
			i = 1
			r = (d + i) & 7
			av = G - i
			if av != 0 {
				k = k + i
				l = l + i
				G = av
				d = r
				n = o
				H = p
				I = q
				continue
			}
			break
			break
		}
		if o == 0 {
			s = r
		} else {
			*(*int32)(unsafe.Add(a, uint32(l6)+4)) = p
			*(*int32)(unsafe.Add(a, uint32(l6))) = q
			s = r
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = s
	m.G0 = b + 16
	return
}
func Fn17780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, f, k, c, d, l, g, n, o, p, q, r, s, t, u, v int32
	var w, x, y, h, z, A, B, C, D, E, e, F, G, H, I, J int32
	var K, L, P, N, b, i, O int32
	var Q int64
	if uint32(l3) <= uint32(l2) {
		j = int32(uint32(l3) >> 3)
		f = l1
		k = l2
		for {
			if j != 0 {
				c = f
				d = l0
				l = j
				for {
					Q = *(*int64)(unsafe.Add(a, uint32(d)))
					g = 4
					n = *(*int32)(unsafe.Add(a, uint32(c+g)))
					o = -1431655766
					p = 3
					q = -858993460
					r = 5
					s = -252645136
					t = n & o * p & q * r & s
					u = 17
					v = *(*int32)(unsafe.Add(a, uint32(c)))
					w = 16
					x = 1431655765
					y = n & x
					h = 1
					z = 858993459
					A = (int32(uint32(y)>>(uint(h)%32)) | y) & z
					B = 2
					C = 252645135
					D = (int32(uint32(A)>>(uint(B)%32)) | A) & C
					E = (int32(uint32(D)>>(uint(g)%32)) | D) & 16711935
					e = 8
					F = v & x
					G = (int32(uint32(F)>>(uint(h)%32)) | F) & z
					H = (int32(uint32(G)>>(uint(B)%32)) | G) & C
					I = int32(uint32(H)>>(uint(g)%32)) | H
					*(*int64)(unsafe.Add(a, uint32(d))) = Q ^ (base.I64_extend_i32_u(t*u&-16777216|int32(uint32(v&o*p&q*r&s*u&-16711936*257)>>(uint(w)%32))|t*4352&16711680)<<32 | base.I64_extend_i32_u((int32(uint32(E)>>(uint(e)%32))|E)<<(uint(w)%32)|(I&255|int32(uint32(I)>>(uint(e)%32))&65280)))
					J = c + e
					K = l - h
					if K != 0 {
						c = J
						d = d + e
						l = K
						continue
					}
					break
					break
				}
				L = J
			} else {
				L = f
			}
			P = m.G0
			N = 208
			b = P - N
			m.G0 = b
			Fn17782(m, b, l0, 0)
			a = m.M
			Fn17782(m, l0, b, 1)
			a = m.M
			Fn17782(m, b, l0, 2)
			a = m.M
			Fn17782(m, l0, b, 3)
			a = m.M
			Fn17782(m, b, l0, 4)
			a = m.M
			Fn17782(m, l0, b, 5)
			a = m.M
			Fn17782(m, b, l0, 6)
			a = m.M
			Fn17782(m, l0, b, 7)
			a = m.M
			Fn17782(m, b, l0, 8)
			a = m.M
			Fn17782(m, l0, b, 9)
			a = m.M
			Fn17782(m, b, l0, 10)
			a = m.M
			Fn17782(m, l0, b, 11)
			a = m.M
			Fn17782(m, b, l0, 12)
			a = m.M
			Fn17782(m, l0, b, 13)
			a = m.M
			Fn17782(m, b, l0, 14)
			a = m.M
			Fn17782(m, l0, b, 15)
			a = m.M
			Fn17782(m, b, l0, 16)
			a = m.M
			Fn17782(m, l0, b, 17)
			a = m.M
			Fn17782(m, b, l0, 18)
			a = m.M
			Fn17782(m, l0, b, 19)
			a = m.M
			Fn17782(m, b, l0, 20)
			a = m.M
			Fn17782(m, l0, b, 21)
			a = m.M
			Fn17782(m, b, l0, 22)
			a = m.M
			Fn17782(m, l0, b, 23)
			a = m.M
			m.G0 = b + N
			i = k - l3
			if uint32(l3) <= uint32(i) {
				f = L
				k = i
				continue
			}
			break
			break
		}
		O = i
	} else {
		O = l2
	}
	return O
}
func Fn18114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var k, c, l, n, e, o, p, q, r, s, f, t, u, d, v, w int32
	var x, h, i, y, z, A, j, B, C, D, E, F, G, H, I, J int32
	var K, L, N, g, O, b int32
	_, _, _ = w, C, J
	k = m.G0
	c = k - 16
	m.G0 = c
	if l3 != 0 {
		goto c
	}
	if l4&1 != 0 {
		goto d
	}
	if l4&132 != 0 {
		goto e
	}
	Fn14959(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1511, 8859475)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 57, 524550, g, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	b = g
b:
	m.G0 = c + 16
	return b
c:
	Fn14959(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1511, 8859475)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 57, 524550, e, e)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		b = e
		goto b
	}
a:
	return 0
d:
	p = Fn18097(m, l0, l1, l2, 408, 9010629, 0, 11809, l5, l6, 11817, 11818)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	b = p
	goto b
e:
	if l2 == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = Fn17066(m, u, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	i = Fn14733(m, l2, c+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if i <= 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = Fn14242(m, d, E, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn15841(m, H, 8972491, 396)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = Fn14230(m, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	b = base.B2i32(0 < F)
	goto b
f:
	Fn14959(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1247, 8854502)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 57, 786690, f, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	b = f
	goto b
g:
	w = Fn14230(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	b = 0
	goto b
h:
	Fn14959(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn14960(m, 8972491, 391, 8634715)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 57, 524345, j, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn14230(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	b = h
	goto b
}
func Fn18119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var k, c, l, n, e, o, p, q, r, s, f, t, u, d, v, w int32
	var x, h, i, y, z, A, j, B, C, D, E, F, G, H, I, J int32
	var K, L, N, g, O, b int32
	_, _, _ = w, C, J
	k = m.G0
	c = k - 16
	m.G0 = c
	if l3 != 0 {
		goto c
	}
	if l4&1 != 0 {
		goto d
	}
	if l4&132 != 0 {
		goto e
	}
	Fn14959(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1513, 8859513)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 57, 524550, g, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	b = g
b:
	m.G0 = c + 16
	return b
c:
	Fn14959(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1513, 8859513)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 57, 524550, e, e)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		b = e
		goto b
	}
a:
	return 0
d:
	p = Fn18097(m, l0, l1, l2, 408, 9010863, 0, 11809, l5, l6, 11817, 11818)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	b = p
	goto b
e:
	if l2 == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = Fn17066(m, u, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	i = Fn14733(m, l2, c+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if i <= 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = Fn14242(m, d, E, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn15841(m, H, 8972491, 396)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = Fn14230(m, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	b = base.B2i32(0 < F)
	goto b
f:
	Fn14959(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1247, 8854502)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 57, 786690, f, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	b = f
	goto b
g:
	w = Fn14230(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	b = 0
	goto b
h:
	Fn14959(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn14960(m, 8972491, 391, 8634715)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 57, 524345, j, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn14230(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	b = h
	goto b
}
func Fn18352(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var k, c, l, n, e, o, p, q, r, s, f, t, u, d, v, w int32
	var x, h, i, y, z, A, j, B, C, D, E, F, G, H, I, J int32
	var K, L, N, g, O, b int32
	_, _, _ = w, C, J
	k = m.G0
	c = k - 16
	m.G0 = c
	if l3 != 0 {
		goto c
	}
	if l4&1 != 0 {
		goto d
	}
	if l4&132 != 0 {
		goto e
	}
	Fn14959(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1739, 8859594)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 57, 524550, g, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	b = g
b:
	m.G0 = c + 16
	return b
c:
	Fn14959(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1739, 8859594)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 57, 524550, e, e)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		b = e
		goto b
	}
a:
	return 0
d:
	p = Fn18097(m, l0, l1, l2, 408, 9010629, 0, 11809, l5, l6, 11817, 11818)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	b = p
	goto b
e:
	if l2 == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = Fn17066(m, u, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	i = Fn14733(m, l2, c+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if i <= 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = Fn14242(m, d, E, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn15841(m, H, 8972491, 396)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = Fn14230(m, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	b = base.B2i32(0 < F)
	goto b
f:
	Fn14959(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1247, 8854502)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 57, 786690, f, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	b = f
	goto b
g:
	w = Fn14230(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	b = 0
	goto b
h:
	Fn14959(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn14960(m, 8972491, 391, 8634715)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 57, 524345, j, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn14230(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	b = h
	goto b
}
func Fn18362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var k, c, l, n, e, o, p, q, r, s, f, t, u, d, v, w int32
	var x, h, i, y, z, A, j, B, C, D, E, F, G, H, I, J int32
	var K, L, N, g, O, b int32
	_, _, _ = w, C, J
	k = m.G0
	c = k - 16
	m.G0 = c
	if l3 != 0 {
		goto c
	}
	if l4&1 != 0 {
		goto d
	}
	if l4&132 != 0 {
		goto e
	}
	Fn14959(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1759, 8859681)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 57, 524550, g, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	b = g
b:
	m.G0 = c + 16
	return b
c:
	Fn14959(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1759, 8859681)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 57, 524550, e, e)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		b = e
		goto b
	}
a:
	return 0
d:
	p = Fn18097(m, l0, l1, l2, 408, 9010629, 0, 11809, l5, l6, 11817, 11818)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	b = p
	goto b
e:
	if l2 == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = Fn17066(m, u, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	i = Fn14733(m, l2, c+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if i <= 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = Fn14242(m, d, E, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn15841(m, H, 8972491, 396)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = Fn14230(m, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	b = base.B2i32(0 < F)
	goto b
f:
	Fn14959(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1247, 8854502)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 57, 786690, f, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	b = f
	goto b
g:
	w = Fn14230(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	b = 0
	goto b
h:
	Fn14959(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn14960(m, 8972491, 391, 8634715)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 57, 524345, j, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn14230(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	b = h
	goto b
}
func Fn18902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, v, b, o, p, d, h, j, q, e, w, x, y, c, r, f int32
	var z, A, k, B, s, l, t, n, C, D, E, i int32
	var F, G, H, I, u, J, K int64
	g = 0
	v = m.G0
	b = v - 112
	m.G0 = b
	if l1&3 == g {
		i = g
		goto a
	}
	if l0 == 0 {
		i = g
		goto a
	}
	if l1&1 == 0 {
		c = g
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if o == 0 {
		goto d
	}
	p = 32
	d = b + p
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d))) = 8933146
	h = b + 52
	j = 1
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if q == 0 {
		c = j
		goto b
	}
	e = b + 12
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+48))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(e))) = 8426733
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = y
	F = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(h))) = G
	c = j + 1
b:
	if l1&2 == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r == 0 {
		goto c
	}
	f = b + 12
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+52))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(f))) = 8990353
	k = b + 32 + c*20
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = B
	H = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(k))) = I
	s = c + 1
f:
	l = b + 12
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 0
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l))) = u
	t = b + 32
	n = t + s*20
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = C
	J = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(n))) = K
	D = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, t, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto g
	}
	i = D
a:
	m.G0 = b + 112
	return i
d:
	h = b + 32
	j = 0
	goto e
c:
	if c != 0 {
		s = c
		goto f
	}
	i = 0
	goto a
g:
	return 0
}
func Fn19545(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, B, b, C, D, E, r, F, G, H, I, f, h, J, i, K int32
	var s, t, L, u, v, N, w, O, P, j, Q, R, S, x, T, U int32
	var V, W, X, Y, Z, g, aa, ab, ac, k, ad, d, l, y, z, A int32
	var n, ae, af, ag, ah, o, p, ai, q, aj, ak, e int32
	c = 0
	B = m.G0
	b = B - 32
	m.G0 = b
	if l0 == c {
		e = c
		goto b
	}
	if l1 == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	f = H
	h = I
h:
	J = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	i = Fn15801(m, J)
	a = m.M
	K = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	s = Fn15801(m, K)
	a = m.M
	if i != s {
		u = s
		goto i
	}
	t = 1
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if L != 0 {
		f = f + t
		h = h + t
		goto h
	}
	u = i
i:
	if i-u != 0 {
		e = c
		goto b
	}
	v = Fn17894(m, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	if v == 0 {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+580)) = 0
	w = l0 + 324
	O = Fn15875(m, b+4, w, 256)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto e
	}
	j = b + 4
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+144))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	x = S - 1460
	if 11 < uint32(x) {
		g = c
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[136])))
	U = Fn18672(m, j)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		g = c
		goto d
	}
	W = Fn18667(m, j, -1, T, 11)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		g = c
		goto d
	}
	Y = Fn18673(m, j)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	g = base.B2i32(Y != 0)
d:
	if g == 0 {
		goto e
	}
	aa = Fn15880(m, b+4)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto k
	}
e:
	Fn15888(m, b+4)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
c:
	aj = Fn19549(m, l0, l2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	e = aj
b:
	m.G0 = b + 32
	return e
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if C != 0 {
		goto j
	}
	Fn14959(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn14960(m, 8983460, 177, 8474314)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	r = 0
	Fn14961(m, 57, 114, r, r)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		e = c
		goto b
	}
a:
	return 0
k:
	k = l0 + 580
	if k == 0 {
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b+4)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
l:
	d = b + 4
	l = 0
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if y == l {
		goto m
	}
	n = y
n:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if ae&1 != 0 {
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o = n + ah
f:
	p = o
p:
	Fn15888(m, b+4)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if p == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	if q == 0 {
		goto c
	}
	if q == 0 {
		goto c
	}
	base.MemoryCopy(m, w, p, q)
	goto c
m:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if z == 0 {
		o = l
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if A == 0 {
		o = l
		goto f
	}
	n = A
	goto n
o:
	af = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = n + af - ag
	goto p
}
func Fn19615(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, b, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(c)
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(d)
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = 8
	f = int32(uint32(e) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(f)
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+3)) = uint8(g)
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(h)
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+6)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+5)) = uint8(i)
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = int32(uint32(j) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+6)) = uint8(k)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(l1)+7)) = uint8(l)
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+8)) = uint8(n)
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+9)) = uint8(o)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = int32(uint32(p) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+10)) = uint8(q)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(l1)+11)) = uint8(r)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(s)
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+13)) = uint8(t)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = int32(uint32(u) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+14)) = uint8(v)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*uint8)(unsafe.Add(a, uint32(l1)+15)) = uint8(w)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(x)
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+17)) = uint8(y)
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = int32(uint32(z) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+18)) = uint8(A)
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(l1)+19)) = uint8(B)
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+23)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(C)
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+21)) = uint8(D)
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = int32(uint32(E) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+22)) = uint8(F)
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*uint8)(unsafe.Add(a, uint32(l1)+23)) = uint8(G)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(H)
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+25)) = uint8(I)
	J = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	K = int32(uint32(J) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+26)) = uint8(K)
	L = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*uint8)(unsafe.Add(a, uint32(l1)+27)) = uint8(L)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+31)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+28)) = uint8(N)
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+30)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+29)) = uint8(O)
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Q = int32(uint32(P) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(Q)
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*uint8)(unsafe.Add(a, uint32(l1)+31)) = uint8(R)
	return
}
func Fn19668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var I, e, b, J, o, p, q, r, s, t, u, v, w, x, y, z int32
	var A, f, g, B, c, h, C, D, E, F, G, i, j, k, K, L int32
	var N, d, l, H, n int32
	I = m.G0
	e = 16
	b = I - e
	m.G0 = b
	J = *(*int32)(unsafe.Add(a, uint32(l5)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+7)))
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(o)
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+6)))
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(p)
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+5)))
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(q)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(r)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+3)))
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(s)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(t)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(u)
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(v)
	w = 8
	x = 24
	y = r | q<<(uint(w)%32) | p<<(uint(e)%32) | o<<(uint(x)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	z = v | u<<(uint(w)%32) | t<<(uint(e)%32) | s<<(uint(x)%32)
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	A = J & 7
	if l2 == 0 {
		n = A
	} else {
		f = l0
		g = l1
		B = l2
		c = A
		h = 0
		C = y
		D = z
		for {
			if c == 0 {
				E = 1
				Fn17501(m, b, l3, E)
				a = m.M
				F = *(*int32)(unsafe.Add(a, uint32(b)))
				*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
				G = *(*int32)(unsafe.Add(a, uint32(b)+4))
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
				i = h + E
				j = G
				k = F
			} else {
				i = h
				j = C
				k = D
			}
			K = int32(*(*uint8)(unsafe.Add(a, uint32(b+8+c))))
			L = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
			N = K ^ L
			*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(N)
			d = 1
			l = (c + d) & 7
			H = B - d
			if H != 0 {
				f = f + d
				g = g + d
				B = H
				c = l
				h = i
				C = j
				D = k
				continue
			}
			break
			break
		}
		if i == 0 {
			n = l
		} else {
			*(*int32)(unsafe.Add(a, uint32(l4)+4)) = j
			*(*int32)(unsafe.Add(a, uint32(l4))) = k
			n = l
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = n
	m.G0 = b + 16
	return
}
func Fn19863(m *base.Module, l0 int64) int32 {
	a := m.M
	var h, o, p, q, d, r, i, s, t, u, b, v, w, x, y, z int32
	var e, A, B, C, f, D, E, F, G, c, g, H int32
	var j, k, l, n int64
	_ = B
	h = 0
	o = m.G0
	m.G0 = o - 32
	p = m.G0
	if p < h {
		goto e
	}
	if uint64(l0-2147483392) < 18446744071562068225 {
		c = h
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[137]))
	if q != 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, _consts[141]))
	F = m.T0[E].(func(*base.Module, int32) int32)(m, base.I32_wrap_i64(l0))
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = F
b:
	g = c
d:
	H = m.G0
	m.G0 = H + 32
	return g
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d = base.I32_wrap_i64(l0)
	r = *(*int32)(unsafe.Add(a, _consts[138]))
	i = m.T0[r].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[139]))
	if uint32(t) < uint32(d) {
		goto g
	}
h:
	j = *(*int64)(unsafe.Add(a, _consts[140]))
	if j <= 0 {
		goto c
	}
	k = base.I64_extend_i32_s(i)
	l = int64(*(*uint32)(unsafe.Add(a, _consts[142])))
	if j-k <= l {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[143])) = 0
c:
	u = *(*int32)(unsafe.Add(a, _consts[141]))
	b = m.T0[u].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if b == 0 {
		c = 0
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[144]))
	x = m.T0[w].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[142]))
	e = x + z
	*(*int32)(unsafe.Add(a, _consts[142])) = e
	A = *(*int32)(unsafe.Add(a, _consts[145]))
	if uint32(A) < uint32(e) {
		goto j
	}
k:
	B = 25702052
	C = *(*int32)(unsafe.Add(a, _consts[146]))
	f = C + 1
	*(*int32)(unsafe.Add(a, _consts[146])) = f
	D = *(*int32)(unsafe.Add(a, _consts[147]))
	if uint32(f) <= uint32(D) {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[147])) = f
	g = b
	goto d
a:
	return 0
g:
	*(*int32)(unsafe.Add(a, _consts[139])) = d
	goto h
i:
	*(*int32)(unsafe.Add(a, _consts[143])) = 1
	n = *(*int64)(unsafe.Add(a, _consts[148]))
	if n == 0 {
		goto c
	}
	if l < n-k {
		goto c
	}
	c = 0
	goto b
j:
	*(*int32)(unsafe.Add(a, _consts[145])) = e
	goto k
l:
	g = b
	goto d
}
func Fn19945(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, s, n, t, u, v, o, p, w, i, g, x, y, z, A int32
	var B, C, D, q, E, j, F, G, H, I, k, J, l, c, f, K int32
	var L, N, O, P, Q, r, R, S, T, U, V, W, h, d, X, Y int32
	e = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	if e == 1 {
		goto f
	}
	n = 0
g:
	t = s&65503 | n
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(t)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if u == 0 {
		goto h
	}
i:
	o = 0
	p = Fn19938(m, l0, o, o)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if p != 0 {
		d = p
		goto b
	}
j:
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = *(*int32)(unsafe.Add(a, uint32(i)+56))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g)+18)))
	if x == e {
		goto k
	}
l:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if z == 0 {
		goto m
	}
n:
	B = Fn19938(m, l0, 2, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = B
o:
	if k != 0 {
		d = k
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = J
c:
	c = *(*int32)(unsafe.Add(a, uint32(l)+72))
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if K&4 == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+28))
	N = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(L) < uint32(N) {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)+104))
	if O == 0 {
		goto p
	}
	P = Fn19946(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	h = P
e:
	if h != 0 {
		d = h
		goto b
	}
p:
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(e)
	d = 0
b:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	Y = X & 65503
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(Y)
	return d
f:
	n = 32
	goto g
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if v != 0 {
		goto j
	}
	goto i
a:
	return 0
k:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+19)))
	if e == y {
		d = 0
		goto b
	}
	goto l
q:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(D)+504))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(j)+104))
	if q <= F {
		l = i
		goto c
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j)+6)))
	if G == 0 {
		l = i
		goto c
	}
	H = Fn19940(m, j, q)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	k = H
	goto o
m:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if 1 < uint32(A) {
		goto q
	}
	goto n
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if r != 0 {
		d = r
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)+156))
	S = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if uint32(S) < uint32(R) {
		goto r
	}
	V = Fn19948(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	h = V
	goto e
r:
	T = Fn19947(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	h = T
	goto e
}
func Fn20046(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, n, o, p, e, F, q, r, c, G, s, t, u, v, H, I int32
	var f, g, h, w, J, K, x, y, z, A, d, B, L, N, i, j int32
	var k, C, O, P, D, E, l int32
	b = 0
	if l1 == b {
		c = b
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if n == 0 {
		c = b
		goto b
	}
	o = n
	p = b
	e = l1 + 1
e:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(o&255)+uint32(_consts[149]))))
	q = F + p
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if r != 0 {
		o = r
		p = q
		e = e + 1
		goto e
	}
	c = q
b:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+34)))
	s = c & 255
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0+c&15)+64)))
	v = t + u*12
	H = int32(*(*uint8)(unsafe.Add(a, uint32(v)+7)))
	if s != H {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	f = I
	g = l1
f:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if h == w {
		goto g
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[149]))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[149]))))
	if J != K {
		goto c
	}
h:
	x = 1
	f = f + x
	g = g + x
	goto f
a:
	return l
c:
	y = 1
	z = base.I32_extend16_s(G)
	if z <= y {
		goto i
	}
	A = z
j:
	d = 0
k:
	B = t + d*12
	L = int32(*(*uint8)(unsafe.Add(a, uint32(B)+7)))
	if L != s {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	i = N
	j = l1
l:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if k == C {
		goto m
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[149]))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[149]))))
	if O != P {
		goto d
	}
n:
	D = 1
	i = i + D
	j = j + D
	goto l
g:
	if h != 0 {
		goto h
	}
	l = u
	goto a
i:
	A = y
	goto j
o:
	l = -1
	goto a
d:
	E = d + 1
	if E != A {
		d = E
		goto k
	}
	goto o
m:
	if k != 0 {
		goto n
	}
	l = d
	goto a
}
func Fn20130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	a := m.M
	var v, K, L, c, o, N, O, w, x, y, P, f, Q, e, g, j int32
	var R, S, b, T, z, A, B, C, d, p, U, V, D, E, F, W int32
	var h, X, G, q, r, k, Y, s, H, I, i, J, Z int32
	var aa, l, t, u, ab, n int64
	v = 0
	K = m.G0
	m.G0 = K - 32
	L = m.G0
	if L < v {
		goto i
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = 0
	N = base.B2i32(c < o)
	if c < o {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, _consts[150]))
	if O <= c {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, _consts[151]))
	if w == 0 {
		goto j
	}
	x = w + c*20
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if 0 <= y {
		f = y
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if P != 1 {
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = 8
	l = -1
d:
	if 0 <= l {
		goto k
	}
l:
	G = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = G
	if l2 == -1 {
		i = 0
		goto a
	}
	s = G
m:
	H = 8458
	switch s - 60 {
	case 0, 8:
		i = H
		goto a
	case 1, 2, 3, 4, 5, 6, 7:
		goto n
	default:
	}
	if s == 29 {
		i = H
		goto a
	}
n:
	J = 266
o:
	Z = m.G0
	m.G0 = Z + 32
	return J
i:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	J = i
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	I = l2 - k
	if I != 0 {
		goto q
	}
r:
	i = 522
	goto a
e:
	k = q + r
	if l2 == k {
		i = 0
		goto a
	}
	if 0 <= k {
		goto p
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = Y
	goto m
b:
	Q = Fn12000(m, f)
	a = m.M
	if Q != 0 {
		goto s
	}
	aa = Fn27710(m, f, l3, o)
	a = m.M
	l = aa
	goto d
g:
	if N == 0 {
		f = c
		goto b
	}
	l = -1
	goto d
j:
	f = c
	goto b
s:
	*(*int32)(unsafe.Add(a, _consts[50])) = 70
	l = -1
	goto d
k:
	t = l3
	e = l2
	g = v
	j = l1
t:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	S = *(*int32)(unsafe.Add(a, _consts[152]))
	b = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, R, j, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto u
	}
	if b == e {
		goto v
	}
	if b < 0 {
		goto w
	}
	if b == 0 {
		goto x
	}
	u = t + base.I64_extend_i32_u(b)
	A = e - b
	B = b + g
	C = b + j
y:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = 0
	U = base.B2i32(d < p)
	if d < p {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, _consts[150]))
	if V <= d {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, _consts[151]))
	if D == 0 {
		goto z
	}
	E = D + d*20
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if 0 <= F {
		h = F
		goto c
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if W != 1 {
		h = d
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = 8
	n = -1
f:
	if 0 <= n {
		t = u
		e = A
		g = B
		j = C
		goto t
	}
	goto l
u:
	return 0
v:
	q = e
	r = g
	goto e
w:
	z = *(*int32)(unsafe.Add(a, _consts[50]))
	if z == 27 {
		u = t
		A = e
		B = g
		C = j
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = z
	q = b
	r = 0
	goto e
x:
	q = 0
	r = g
	goto e
c:
	X = Fn12000(m, h)
	a = m.M
	if X != 0 {
		goto A
	}
	ab = Fn27710(m, h, u, p)
	a = m.M
	n = ab
	goto f
h:
	if U == 0 {
		h = d
		goto c
	}
	n = -1
	goto f
z:
	h = d
	goto c
A:
	*(*int32)(unsafe.Add(a, _consts[50])) = 70
	n = -1
	goto f
q:
	base.MemoryFill(m, l1+k, int32(0), I)
	goto r
}
func Fn20192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, l, E, F, n, e, G, ar, H, o, I, J, g, p, as, at int32
	var K, L, N, O, au, av, h, i, q, j, P, r, s, Q, R, f int32
	var t, u, S, T, k, U, v, aw, w, ax, V, W, b, X, x, ay int32
	var az, Y, Z, aA, aB, aa, ab, aC, aD, ac, ad, aE, aF, ae, af, aG int32
	var aH, ag, ah, aI, aJ, ai, aj, aK, aL, ak, al, aM, aN, y, am, an int32
	var z, A, aO, B, ao, aP, C, ap, D, aq, c int32
	var aQ, aR int64
	d = 0
	aQ = *(*int64)(unsafe.Add(a, uint32(l0)+84))
	aR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if aQ != aR {
		c = d
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(l4)))
		E = 8
		F = int32(uint32((l^base.I32_rotr(l, int32(16)))&-16711936)>>(uint(E)%32)) ^ base.I32_rotr(l, E)
		if F == 0 {
			c = d
		} else {
			n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
			if n == 0 {
				c = d
			} else {
				e = l0 + 76
				G = *(*int32)(unsafe.Add(a, uint32(l0)+80))
				ar = *(*int32)(unsafe.Add(a, uint32(l0)+76))
				H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+65)))
				if H != 0 {
					o = *(*int32)(unsafe.Add(a, uint32(l4)))
					I = 16
					J = -16711936
					g = 8
					p = *(*int32)(unsafe.Add(a, uint32(l4)+4))
					K = int32(uint32((o^base.I32_rotr(o, I))&J)>>(uint(g)%32)) ^ base.I32_rotr(o, g)
					L = int32(uint32((p^base.I32_rotr(p, I))&J)>>(uint(g)%32)) ^ base.I32_rotr(p, g)
				} else {
					as = *(*int32)(unsafe.Add(a, uint32(l4)))
					at = *(*int32)(unsafe.Add(a, uint32(l4)+4))
					K = as
					L = at
				}
				N = K + (G + ar)
				*(*int32)(unsafe.Add(a, uint32(l0)+76)) = N
				*(*int32)(unsafe.Add(a, uint32(l0)+80)) = L + G + N
				O = 0
				if e == O {
					h = O
					i = 0
				} else {
					au = *(*int32)(unsafe.Add(a, uint32(e)+4))
					av = *(*int32)(unsafe.Add(a, uint32(e)))
					h = au
					i = av
				}
				q = l3 + n
				if base.B2i32(H == 0) == 0 {
					j = l3
					P = i
					r = h
					for {
						s = *(*int32)(unsafe.Add(a, uint32(j+4)))
						Q = 16
						R = -16711936
						f = 8
						t = *(*int32)(unsafe.Add(a, uint32(j)))
						u = P + r + (int32(uint32((t^base.I32_rotr(t, Q))&R)>>(uint(f)%32)) ^ base.I32_rotr(t, f))
						S = int32(uint32((s^base.I32_rotr(s, Q))&R)>>(uint(f)%32)) ^ base.I32_rotr(s, f) + r + u
						T = j + f
						if uint32(T) < uint32(q) {
							j = T
							P = u
							r = S
							continue
						}
						break
						break
					}
					z = u
					A = S
				} else {
					if n&63 != 0 {
						k = l3
						U = i
						v = h
						for {
							aw = *(*int32)(unsafe.Add(a, uint32(k)))
							w = aw + (U + v)
							ax = *(*int32)(unsafe.Add(a, uint32(k+4)))
							V = w + (ax + v)
							W = k + 8
							if uint32(W) < uint32(q) {
								k = W
								U = w
								v = V
								continue
							}
							break
							break
						}
						z = w
						A = V
					} else {
						b = l3
						X = i
						x = h
						for {
							ay = *(*int32)(unsafe.Add(a, uint32(b+4)))
							az = *(*int32)(unsafe.Add(a, uint32(b)))
							Y = az + (X + x)
							Z = ay + x + Y
							aA = *(*int32)(unsafe.Add(a, uint32(b+12)))
							aB = *(*int32)(unsafe.Add(a, uint32(b+8)))
							aa = Y + aB + Z
							ab = Z + aA + aa
							aC = *(*int32)(unsafe.Add(a, uint32(b+20)))
							aD = *(*int32)(unsafe.Add(a, uint32(b+16)))
							ac = aa + aD + ab
							ad = ab + aC + ac
							aE = *(*int32)(unsafe.Add(a, uint32(b+28)))
							aF = *(*int32)(unsafe.Add(a, uint32(b+24)))
							ae = ac + aF + ad
							af = ad + aE + ae
							aG = *(*int32)(unsafe.Add(a, uint32(b+36)))
							aH = *(*int32)(unsafe.Add(a, uint32(b+32)))
							ag = ae + aH + af
							ah = af + aG + ag
							aI = *(*int32)(unsafe.Add(a, uint32(b+44)))
							aJ = *(*int32)(unsafe.Add(a, uint32(b+40)))
							ai = ag + aJ + ah
							aj = ah + aI + ai
							aK = *(*int32)(unsafe.Add(a, uint32(b+52)))
							aL = *(*int32)(unsafe.Add(a, uint32(b+48)))
							ak = ai + aL + aj
							al = aj + aK + ak
							aM = *(*int32)(unsafe.Add(a, uint32(b+60)))
							aN = *(*int32)(unsafe.Add(a, uint32(b+56)))
							y = ak + aN + al
							am = al + aM + y
							an = b - -64
							if uint32(an) < uint32(q) {
								b = an
								X = y
								x = am
								continue
							}
							break
							break
						}
						z = y
						A = am
					}
				}
				*(*int32)(unsafe.Add(a, uint32(e)+4)) = A
				*(*int32)(unsafe.Add(a, uint32(e))) = z
				aO = *(*int32)(unsafe.Add(a, uint32(l0)+76))
				B = *(*int32)(unsafe.Add(a, uint32(l4)+16))
				ao = 8
				if aO != int32(uint32((B^base.I32_rotr(B, int32(16)))&-16711936)>>(uint(ao)%32))^base.I32_rotr(B, ao) {
					c = d
				} else {
					aP = *(*int32)(unsafe.Add(a, uint32(l0)+80))
					C = *(*int32)(unsafe.Add(a, uint32(l4)+20))
					ap = 8
					if aP != int32(uint32((C^base.I32_rotr(C, int32(16)))&-16711936)>>(uint(ap)%32))^base.I32_rotr(C, ap) {
						c = d
					} else {
						*(*int32)(unsafe.Add(a, uint32(l1))) = F
						D = *(*int32)(unsafe.Add(a, uint32(l4)+4))
						aq = 8
						*(*int32)(unsafe.Add(a, uint32(l2))) = int32(uint32((D^base.I32_rotr(D, int32(16)))&-16711936)>>(uint(aq)%32)) ^ base.I32_rotr(D, aq)
						c = 1
					}
				}
			}
		}
	}
	return c
}
func Fn20331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var z, e, A, f, b, d, l, n, o, g, h, p, B, C, q, i int32
	var r, s, D, t, j, k, E, u, F, G, H, v, I, J, K, L int32
	var N, w, c, O, P, Q, R, x, y int32
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	e = l4 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	f = l2 + A
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	if b == d {
		goto c
	}
	t = b - d
	if base.B2i32(7 < uint32(d))&base.B2i32(8 <= uint32(b)) != 0 {
		c = t
		goto a
	}
	if 7 < uint32(b) {
		goto d
	}
	j = t
e:
	if 7 < uint32(d) {
		goto f
	}
	k = j
g:
	if k <= 0 {
		goto h
	}
	E = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if E < 0 {
		goto i
	}
	u = k
j:
	c = u
a:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	P = *(*int32)(unsafe.Add(a, uint32(O)+28))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+16))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if R != 0 {
		goto k
	}
	x = c
l:
	y = x
m:
	return y
h:
	N = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if N < 0 {
		goto n
	}
	w = j
o:
	c = w
	goto a
b:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(a, uint32(F)+28))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(G)+6)))
	if uint32(H) < 2 {
		y = 0
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if I == 0 {
		goto p
	}
q:
	K = Fn20265(m, l3, l2, v, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto r
	}
	return K
c:
	if uint32((b-7)&255) < 250 {
		goto b
	}
	l = 1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))))
	if uint32(n) <= uint32(l) {
		goto s
	}
	o = n
t:
	g = f
	h = e
	p = o
u:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	q = B - C
	if q == 0 {
		goto v
	}
	s = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if 0 <= base.I32_extend8_s(s^D) {
		c = q
		goto a
	}
	c = s>>7 | 1
	goto a
s:
	o = l
	goto t
v:
	i = 1
	r = p - i
	if r != 0 {
		g = g + i
		h = h + i
		p = r
		goto u
	}
	goto b
d:
	j = -1
	goto e
f:
	k = 1
	goto g
i:
	u = -1
	goto j
p:
	Fn20279(m, l5, l4, v)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = 1
		goto q
	}
r:
	return 0
n:
	w = 1
	goto o
k:
	x = 0 - c
	goto l
}
func Fn20754(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, g, b, e, h, i, f, j, k, c, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N int32
	_, _, _, _ = q, s, H, J
	d = 0
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d < g {
		goto d
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if k != 0 {
		goto f
	}
g:
	if l0 == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(w) <= uint32(l1) {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(x) <= uint32(l1) {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(l1) < uint32(z) {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = l1
	return
d:
	b = l1 + 92
	e = d
i:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn19980(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	f = e + 1
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f < j {
		b = b + 4
		e = f
		goto i
	}
	goto e
a:
	return
f:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if c != 0 {
		goto j
	}
k:
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = 0
	goto g
j:
	l = *(*int32)(unsafe.Add(a, _consts[137]))
	if l != 0 {
		goto l
	}
m:
	u = *(*int32)(unsafe.Add(a, _consts[154]))
	m.T0[u].(func(*base.Module, int32))(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto k
l:
	n = *(*int32)(unsafe.Add(a, _consts[144]))
	o = m.T0[n].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = 25702016
	r = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, _consts[142])) = r - o
	s = 25702052
	t = *(*int32)(unsafe.Add(a, _consts[146]))
	*(*int32)(unsafe.Add(a, _consts[146])) = t - 1
	goto m
b:
	D = *(*int32)(unsafe.Add(a, _consts[137]))
	if D != 0 {
		goto n
	}
o:
	L = *(*int32)(unsafe.Add(a, _consts[154]))
	m.T0[L].(func(*base.Module, int32))(m, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	return
c:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if B == 0 {
		goto b
	}
	Fn19856(m, l0, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return
h:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l1
	return
n:
	E = *(*int32)(unsafe.Add(a, _consts[144]))
	F = m.T0[E].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = 25702016
	I = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, _consts[142])) = I - F
	J = 25702052
	K = *(*int32)(unsafe.Add(a, _consts[146]))
	*(*int32)(unsafe.Add(a, _consts[146])) = K - 1
	goto o
}
func Fn20843(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, p, q, b, r int64
	var s, t, u, c, i, v, w, o, d, x, y, z, A, f, B, C int32
	var D, E, F, g, j, G, e, H, I, J, K int32
	var k, L, N, h, l float64
	_ = A
	n = 0
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = Fn20040(m, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	switch t - 1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
d:
	return
g:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	if j&8 != 0 {
		goto h
	}
	if j&36 != 0 {
		goto i
	}
	if j&18 == 0 {
		h = float64(0)
		goto c
	}
	N = Fn19869(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	h = N
c:
	l = m.T0[F].(func(*base.Module, float64) float64)(m, h)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if H&144 != 0 {
		goto j
	}
	J = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(J)
e:
	if base.F64_ne(l, l) != 0 {
		goto d
	}
	K = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(K)
	*(*float64)(unsafe.Add(a, uint32(e))) = l
	goto d
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if i&36 != 0 {
		goto k
	}
	if i&8 != 0 {
		goto l
	}
	if i&18 == 0 {
		b = n
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v == 0 {
		b = n
		goto a
	}
	w = m.G0
	o = 16
	d = w - o
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	A = Fn20042(m, x, d+8, y, z)
	a = m.M
	q = *(*int64)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + o
	b = q
a:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if B&144 != 0 {
		goto m
	}
	D = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(D)
	*(*int64)(unsafe.Add(a, uint32(f))) = b
	return
b:
	return
k:
	p = *(*int64)(unsafe.Add(a, uint32(c)))
	b = p
	goto a
l:
	k = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_lt(k, float64(-9.223372036854775e+18)) != 0 {
		goto n
	}
	if base.F64_gt(k, float64(9.223372036854775e+18)) != 0 {
		goto o
	}
	b = base.I64_trunc_sat_f64_s(k)
	goto a
n:
	b = int64(-9223372036854775807 - 1)
	goto a
o:
	b = 9223372036854775807
	goto a
m:
	Fn19920(m, f, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	return
h:
	L = *(*float64)(unsafe.Add(a, uint32(g)))
	h = L
	goto c
i:
	r = *(*int64)(unsafe.Add(a, uint32(g)))
	h = base.F64_convert_i64_s(r)
	goto c
j:
	Fn19922(m, e)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn21116(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, d, g, V, W, A, B, X, Y, Z, k, e, C, r, D, aa int32
	var b, ab, l, n, s, o, ac, t, E, ad, ae, F, G, h, u, p int32
	var H, af, I, J, ag, ah, ai, K, q, L, N, v, w, O, aj, x int32
	var P, y, f, ak, al, am, an, ao, ap, aq, ar, Q, as, R, at, au int32
	var S, i, av, T int32
	var c, z, U int64
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if j == 0 {
		goto b
	}
	if l2 != 0 {
		goto c
	}
	d = l1
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	if V == 1 {
		goto e
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	k = g + (j ^ -1)
	e = Z + k<<1
	if e <= 127 {
		goto f
	}
	if 16384 <= uint32(e) {
		goto g
	}
	if k != 0 {
		goto h
	}
i:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = d + as
	at = e & 127
	*(*uint8)(unsafe.Add(a, uint32(R)+1)) = uint8(at)
	au = int32(uint32(e)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(au)
	S = 2
j:
	i = g + S - 1
a:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if l2 == 0 {
		goto k
	}
l:
	return i - av
b:
	return 0
c:
	d = l2
	goto d
e:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if W == 0 {
		i = g
		goto a
	}
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(g+d))) = uint8(A)
	B = g + 1
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if X != A {
		Y = 0
		*(*uint8)(unsafe.Add(a, uint32(B+d))) = uint8(Y)
		i = g + 2
		goto a
	}
	i = B
	goto a
f:
	*(*uint8)(unsafe.Add(a, uint32(j+d))) = uint8(e)
	i = g
	goto a
g:
	if uint32(e) < 268435456 {
		goto m
	}
	C = 5
n:
	if uint32(e) < 2097152 {
		goto o
	}
	r = C
p:
	if k != 0 {
		goto q
	}
r:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = d + aa
	c = base.I64_extend_i32_u(e)
	if uint64(c) <= 72057594037927935 {
		goto s
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(c)
	y = base.I32_wrap_i64(c)
	f = 128
	ak = int32(uint32(y)>>8) | f
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(ak)
	al = int32(uint32(y)>>15) | f
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(al)
	am = int32(uint32(y)>>22) | f
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(am)
	an = base.I32_wrap_i64(int64(uint64(c)>>29)) | f
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(an)
	ao = base.I32_wrap_i64(int64(uint64(c)>>36)) | f
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(ao)
	ap = base.I32_wrap_i64(int64(uint64(c)>>43)) | f
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(ap)
	aq = base.I32_wrap_i64(int64(uint64(c)>>50)) | f
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aq)
	ar = base.I32_wrap_i64(int64(uint64(c)>>57)) | f
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ar)
t:
	S = r
	goto j
m:
	C = 4
	goto n
o:
	r = 3
	goto p
q:
	D = j + d
	base.MemoryCopy(m, D+r, D+1, k)
	goto r
s:
	ab = m.G0
	l = ab - 16
	z = c
	n = 1
	s = l + 3
	o = 0
u:
	ac = base.I32_wrap_i64(z) | 128
	*(*uint8)(unsafe.Add(a, uint32(o+(l+6)))) = uint8(ac)
	t = 1
	E = o + t
	U = int64(uint64(z) >> 7)
	if U != 0 {
		z = U
		n = n + t
		s = s + t
		o = E
		goto u
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l)+6)))
	ae = ad & 127
	*(*uint8)(unsafe.Add(a, uint32(l)+6)) = uint8(ae)
	F = n & 3
	G = 0
	if 4 <= uint32(n) {
		goto v
	}
	L = o
	N = G
w:
	v = b + N
	w = l + 6 + L
	O = F
x:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(aj)
	x = 1
	P = O - x
	if P != 0 {
		v = v + x
		w = w - x
		O = P
		goto x
	}
y:
	goto t
v:
	h = s
	u = G
z:
	p = b + u
	H = 3
	af = int32(*(*uint8)(unsafe.Add(a, uint32(h+H))))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(af)
	I = 1
	J = 2
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(h+J))))
	*(*uint8)(unsafe.Add(a, uint32(p+I))) = uint8(ag)
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(h+I))))
	*(*uint8)(unsafe.Add(a, uint32(p+J))) = uint8(ah)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(p+H))) = uint8(ai)
	K = 4
	q = u + K
	if n&-4 != q {
		h = h - K
		u = q
		goto z
	}
	if F == 0 {
		goto y
	}
	L = q ^ -1 + E
	N = q
	goto w
h:
	Q = j + d
	base.MemoryCopy(m, Q+2, Q+1, k)
	goto i
k:
	T = 0
	*(*uint16)(unsafe.Add(a, uint32(l1)+24)) = uint16(T)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = i
	goto l
}
func Fn21496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var y, z, I, J, K, L, A, N, B, O, C, P int64
	var Q, b, R, i, S, T, U, V, e, W, r, j, f, X, D, c int32
	var s, g, Y, Z, aa, h, ab, k, t, u, v, E, ac, ad, ae, F int32
	var w, x, l, G, n, o, p, af, ag, ah, H, q, ai, aj, d int32
	_, _ = S, U
	y = 0
	Q = m.G0
	b = Q - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	R = m.G0
	i = R - 16
	m.G0 = i
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = y
	z = 1000000000
	S = Fn27713(m, 0, z, i+8)
	a = m.M
	I = *(*int64)(unsafe.Add(a, uint32(i)+8))
	J = base.I64_div_u_s(I, z)
	m.G0 = i + 16
	if 17 < uint32(l4) {
		d = 43
		goto a
	}
	if l4 != 0 {
		goto f
	}
g:
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(b+16+l4))) = uint8(T)
	K = *(*int64)(unsafe.Add(a, uint32(b)+16))
	L = int64(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	if K^7310584013770223221|(L^100) == 0 {
		goto h
	}
	U = Fn21683(m, b+16, b+8)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+8))
	B = N
i:
	e = 0
	if B <= J {
		d = e
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	r = base.B2i32(W == 46)
	j = l2 - r
	if j == 0 {
		d = e
		goto a
	}
	f = l1 + r
	X = int32(*(*uint8)(unsafe.Add(a, uint32(f+j-1))))
	if X == 46 {
		goto j
	}
	c = j
k:
	s = r | l5
	g = Fn21494(m, l0, f, c, s)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if g == 0 {
		goto l
	}
	h = g + 25
	ab = Fn27955(m, h)
	a = m.M
	if ab != c {
		d = e
		goto a
	}
	if f == 0 {
		goto e
	}
	if h == 0 {
		goto e
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if c == 0 {
		goto m
	}
	if k == 0 {
		goto n
	}
	t = f + 1
	u = h
	v = c
	E = k
o:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[155]))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[155]))))
	if ac != ae {
		goto p
	}
	F = 1
	w = u + F
	x = v - F
	l = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if l == 0 {
		n = w
		o = l
		p = x
		goto c
	}
	G = 1
	if v != G {
		t = t + G
		u = w
		v = x
		E = l
		goto o
	}
	n = w
	o = l
	p = x
c:
	if p == 0 {
		goto q
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[155]))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[155]))))
	q = base.B2i32(af == ah)
d:
	if q == 0 {
		d = e
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+8))
	P = *(*int64)(unsafe.Add(a, uint32(g)+16))
	if P < C {
		goto r
	}
s:
	if s == 0 {
		d = e
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	aj = ai | 1
	*(*uint8)(unsafe.Add(a, uint32(g)+24)) = uint8(aj)
	d = e
a:
	m.G0 = b + 48
	return d
f:
	base.MemoryCopy(m, b+16, l3, l4)
	goto g
h:
	A = 9223372036854775807
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	B = A
	goto i
b:
	return 0
j:
	D = j - 1
	if D == 0 {
		d = e
		goto a
	}
	c = D
	goto k
l:
	O = *(*int64)(unsafe.Add(a, uint32(b)+8))
	Z = Fn21493(m, l0, f, c, s, O)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	d = Z
	goto a
e:
	H = 0
	q = base.B2i32(f|h == H) & base.B2i32(c != H)
	goto d
m:
	n = h
	o = k
	p = c
	goto c
n:
	n = h
	o = k
	p = c
	goto c
p:
	q = 0
	goto d
q:
	q = 1
	goto d
r:
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = C
	goto s
}
func Fn21629(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var U, d, e, n, u, f, V, v, w, x, y, z, W, A, B, X int32
	var C, D, E, o, F, G, g, h, p, Y, H, I, J, K, Z, aa int32
	var ab, L, ac, ad, ae, N, af, O, q, i, ag, ah, ai, P, r, j int32
	var aj, ak, al, c, b, Q, k, s, R, am, S, an, T, t, l, ao int32
	var ap, aq, ar, as int32
	U = m.G0
	d = U - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l1+96)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+2080))
	u = *(*int32)(unsafe.Add(a, uint32(n)+24))
	f = *(*int32)(unsafe.Add(a, uint32(u)))
	V = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + V
	v = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if v != 0 {
		goto i
	}
	w = 0
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = w
	x = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if x != 0 {
		goto k
	}
	y = 0
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = y
	z = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if z != 0 {
		goto m
	}
	B = 0
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = B
	X = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = e + X
	C = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if C != 0 {
		goto o
	}
	D = 0
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l0)+904))
	o = d + 8
	F = 0
	G = 16391
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(F)
	if l0 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g == 0 {
		goto b
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(g)+84)))
	if h == 0 {
		goto q
	}
	p = h << 1
r:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(p+(g+84)))))
	if G == Y {
		goto b
	}
	H = p - 2
	if H != 0 {
		p = H
		goto r
	}
	if 14 < uint32(h) {
		goto b
	}
	I = h
s:
	J = 1
	*(*uint16)(unsafe.Add(a, uint32(g+I<<(uint(J)%32))+86)) = uint16(G)
	*(*int32)(unsafe.Add(a, uint32(o))) = g
	K = h + J
	*(*uint16)(unsafe.Add(a, uint32(g)+84)) = uint16(K)
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(K)
b:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+908))
	aa = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E != 0 {
		goto t
	}
	L = 14687
u:
	ac = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, Z, aa, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto e
	}
	if ac == 0 {
		goto v
	}
	T = d + 8
	t = int32(*(*uint16)(unsafe.Add(a, uint32(T)+4)))
	if t == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(T)))
	if l == 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if ao != 764702 {
		goto a
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(l)+84)))
	if uint32(ap) < uint32(t) {
		goto a
	}
	aq = t - 1
	*(*uint16)(unsafe.Add(a, uint32(l)+84)) = uint16(aq)
a:
	Fn21623(m, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto e
	}
w:
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = 0
	m.G0 = d + 16
	return
i:
	w = e + v
	goto j
k:
	y = e + x
	goto l
m:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if W == 2 {
		goto x
	}
	A = 0
y:
	B = A
	goto n
x:
	A = e + z
	goto y
o:
	D = e + C
	goto p
q:
	I = F
	goto s
t:
	L = E
	goto u
e:
	return
v:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ae != 2 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if N == 0 {
		goto f
	}
	af = Fn27963(m, N, 9295117)
	a = m.M
	O = d + 8
	q = int32(*(*uint16)(unsafe.Add(a, uint32(O)+4)))
	if q == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(O)))
	if i == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if ag != 764702 {
		goto c
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(i)+84)))
	if uint32(ah) < uint32(q) {
		goto c
	}
	ai = q - 1
	*(*uint16)(unsafe.Add(a, uint32(i)+84)) = uint16(ai)
c:
	if af != 0 {
		goto a
	}
z:
	c = n + 8
	b = l1 + 80
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Q == 0 {
		goto A
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = k + 12
	if k != 0 {
		goto B
	}
	R = c
C:
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am
	if k != 0 {
		goto D
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c))) = b
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q + 1
	goto w
f:
	P = d + 8
	r = int32(*(*uint16)(unsafe.Add(a, uint32(P)+4)))
	if r == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(P)))
	if j == 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if aj != 764702 {
		goto d
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(j)+84)))
	if uint32(ak) < uint32(r) {
		goto d
	}
	al = r - 1
	*(*uint16)(unsafe.Add(a, uint32(j)+84)) = uint16(al)
d:
	goto z
A:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	goto g
B:
	R = s
	goto C
h:
	*(*int32)(unsafe.Add(a, uint32(s))) = b
	goto g
E:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	goto h
D:
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	if S == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = b
	goto h
}
func Fn21735(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, c, e, b, z, o, f, p, q, g, A, h, i, r, d, s int32
	var B, j, t, C, D, k, l, E, u, F, v, G, w, H, I, J int32
	var K, L, N, x, O, P, Q, n int32
	var R, S int64
	y = m.G0
	c = y - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = Fn21941(m, e, 8673079)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(o)
	if b == o {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 14709
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 14710
	f = 0
	if e == f {
		d = f
		goto c
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(e+p)+192))
	if q == p {
		d = f
		goto c
	}
	g = q
f:
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	h = *(*int32)(unsafe.Add(a, uint32(A)+4))
	i = base.B2i32(h&10 == 2)
	if h&10 == 2 {
		d = i
		goto c
	}
	if h&1 != 0 {
		d = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if r != 0 {
		g = r
		goto f
	}
	d = i
c:
	if d != 0 {
		goto g
	}
h:
	j = l0 + 1056
	Fn22133(m, j)
	a = m.M
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	R = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	D = C | 2
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(D)
	k = b + 32
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 65536
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	l = b + 48
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 65536
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	u = 1
	F = E | u
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(F)
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if v == u {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if G&8 == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if w != 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, _consts[156]))
	if J <= 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 9208218
	K = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	Fn21459(m, l0, 9005384, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
a:
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(N)
	x = 0
	O = Fn21716(m, l0, b, x, x)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(base.B2i32(Q == 0))
	n = O
d:
	m.G0 = c + 16
	return n
b:
	return 0
e:
	n = 2
	goto d
g:
	s = Fn21390(m, l0, 0, 1, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if s != 0 {
		n = s
		goto d
	}
	goto h
i:
	H = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if H <= 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[156]))
	if 0 < I {
		goto j
	}
	goto a
	goto a
}
func Fn21783(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, z, A, B, C, D, E, F, G, H, I, J, K, L, N int32
	var g, k, O, h, i, l, j, n, P, f, Q, R, S, o, T, U int32
	var c, p, V, q, d, r, s, W, t int32
	var u, v, e, X, Y, w, Z, aa, ab, ac, ad, x, ae, af, ag int64
	y = m.G0
	b = y - 16
	m.G0 = b
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	z = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	A = *(*int32)(unsafe.Add(a, _consts[158]))
	m.T0[A].(func(*base.Module, int32))(m, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	D = *(*int32)(unsafe.Add(a, _consts[158]))
	m.T0[D].(func(*base.Module, int32))(m, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	G = *(*int32)(unsafe.Add(a, _consts[158]))
	m.T0[G].(func(*base.Module, int32))(m, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	J = *(*int32)(unsafe.Add(a, _consts[158]))
	m.T0[J].(func(*base.Module, int32))(m, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 0
	Fn21814(m, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+159)))
	if N&4 != 0 {
		goto b
	}
c:
	Fn22009(m, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	v = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+156)) = uint8(f)
	*(*uint16)(unsafe.Add(a, uint32(l0)+78)) = uint16(f)
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+124)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+132)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = f
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+157)))
	R = Q & 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+157)) = uint16(R)
	S = *(*int32)(unsafe.Add(a, uint32(l1)+1029))
	o = 1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+159)))
	U = int32(uint32(S)>>26)&o | T&244
	*(*uint8)(unsafe.Add(a, uint32(l0)+159)) = uint8(U)
	c = l1 + 1216
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if p&o != f {
		goto d
	}
e:
	d = l1 + 1112
	r = 0
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+72)))
	if s&1 != r {
		goto f
	}
g:
	m.G0 = b + 16
	return
a:
	return
b:
	g = l0 + 92
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if k != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
	goto c
h:
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	i = k
	j = O
	h = i
	l = j
j:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	if n != 0 {
		i = n
		j = h
		h = i
		l = j
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	goto i
d:
	X = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = Y
	V = p&254 | f
	*(*uint8)(unsafe.Add(a, uint32(c)+72)) = uint8(V)
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 1000000
	w = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = w
	Z = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Z
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = w
	q = l1 + 1272
	aa = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(q))) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = ab
	goto e
f:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = ad
	W = s&254 | r
	*(*uint8)(unsafe.Add(a, uint32(d)+72)) = uint8(W)
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 1000000
	x = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = x
	ae = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ae
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = x
	t = l1 + 1168
	af = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(t))) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = ag
	goto g
}
func Fn21835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var w, J, f, K, x, L, N, c, k, O, P, b, Q, y, R, d int32
	var S, T, U, l, i, n, o, V, W, X, Y, Z, p, e, aa, z int32
	var ab, ac, ad, ae, af, ag, g int32
	var ah, A, ai, aj, ak, al, am, an, ao, B, ap, q, r, aq, ar, s int64
	var C, D, as, t, E, u, j, v, F, G, at, h, H, I int64
	w = 0
	J = m.G0
	f = J - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l3))) = w
	K = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if K == w {
		goto f
	}
g:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	if N&32 == 0 {
		goto h
	}
i:
	b = l0 + 1112
	al = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if al <= 0 {
		goto j
	}
	y = 1
k:
	if y&1 != 0 {
		goto l
	}
	i = l2
m:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(n)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if o == n {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+8))
	X = m.T0[W].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, o, l1, i, l3, l4)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	p = i
	e = X
d:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if aa&8 == 0 {
		g = e
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if z != 0 {
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, _consts[159]))
	if ad <= 0 {
		g = e
		goto a
	}
p:
	ae = *(*int32)(unsafe.Add(a, uint32(l3)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	Fn21456(m, l0, 8950122, f)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	g = e
a:
	m.G0 = f + 16
	return g
f:
	ah = *(*int64)(unsafe.Add(a, uint32(l0)+1888))
	x = Fn21832(m, l0, ah)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if x != 0 {
		g = x
		goto a
	}
	goto g
b:
	return 0
h:
	c = l0 + 1112
	k = l0 + 1056
	Fn22133(m, k)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 1000000
	A = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = A
	ai = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ai
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = A
	aj = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = ak
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	P = O | 32
	*(*uint8)(unsafe.Add(a, uint32(l0)+279)) = uint8(P)
	goto i
q:
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(Z)
	p = l2
	e = 0
	goto d
j:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	y = Q
	goto k
l:
	R = m.G0
	d = R - 16
	m.G0 = d
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if S&1 != 0 {
		h = 0
		goto e
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if am == 0 {
		h = 9223372036854775807
		goto e
	}
	Fn22133(m, d)
	a = m.M
	an = *(*int64)(unsafe.Add(a, uint32(b)+56))
	ao = *(*int64)(unsafe.Add(a, uint32(d)))
	if an == ao {
		goto r
	}
s:
	l = l0 + 1168
	B = Fn22135(m, d, l)
	a = m.M
	if B < 0 {
		goto c
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+48))
	q = ap + B
	r = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if q < r {
		goto c
	}
	aq = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l))) = ar
	s = base.I64_div_s(q, r)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q - s*r
	C = 9223372036854775807
	D = *(*int64)(unsafe.Add(a, uint32(b)+16))
	as = base.I64_div_s(C, s)
	if as < D {
		goto t
	}
	t = D * s
u:
	E = *(*int64)(unsafe.Add(a, uint32(b)+40))
	u = t + E
	if base.B2i32(E < 0)^base.B2i32(u < t) != 0 {
		goto v
	}
	j = u
w:
	v = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if j < v {
		goto x
	}
	F = v
y:
	if v == 0 {
		goto z
	}
	G = F
A:
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
c:
	at = *(*int64)(unsafe.Add(a, uint32(b)+40))
	h = at
e:
	m.G0 = d + 16
	if h <= 0 {
		goto q
	}
	H = base.I64_extend_i32_u(l2)
	if uint64(h) < uint64(H) {
		goto B
	}
	I = H
C:
	i = base.I32_wrap_i64(I)
	goto m
r:
	T = *(*int32)(unsafe.Add(a, uint32(b)+64))
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if T == U {
		goto c
	}
	goto s
t:
	t = C
	goto u
v:
	j = u>>63 ^ int64(-9223372036854775807-1)
	goto w
x:
	F = j
	goto y
z:
	G = j
	goto A
B:
	I = h
	goto C
n:
	p = i
	e = 26
	goto d
o:
	ab = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if ab <= 0 {
		g = e
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, _consts[159]))
	if 0 < ac {
		goto p
	}
	g = e
	goto a
}
func Fn22157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	g := m.M
	var i, h, a, b, o, j, k, f, l, d, n, c, e int32
	i = *(*int32)(unsafe.Add(g, uint32(l2)))
	h = *(*int32)(unsafe.Add(g, uint32(l3)))
	if uint32(l1) <= uint32(h) {
		c = i
		e = h
		goto a
	}
	a = i
	b = h
c:
	o = int32(*(*uint8)(unsafe.Add(g, uint32(l0+b))))
	j = o - 43
	k = j & 255
	if 58 < uint32(k) {
		c = a
		e = b
		goto a
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(288230376218853357))>>(uint(base.I64_extend_i32_u(j))%64)))&1 == 0 {
		c = a
		e = b
		goto a
	}
	f = int32(*(*uint16)(unsafe.Add(g, uint32(k<<1)+uint32(_consts[160]))))
	switch f&60 | a&3 - 4 {
	case 0:
		goto d
	default:
		c = a
		e = b
	case 2:
		goto e
	case 4:
		goto f
	case 5:
		goto g
	case 6:
		goto h
	case 12:
		goto i
	case 28:
		goto j
	case 29:
		goto k
	}
a:
	*(*int32)(unsafe.Add(g, uint32(l3))) = e
	*(*int32)(unsafe.Add(g, uint32(l2))) = c
	return int32(uint32(c)>>3) & 1
l:
	c = d
	e = l1
	goto a
b:
	n = b + 1
	if l1 != n {
		a = d
		b = n
		goto c
	}
	goto l
h:
	d = a | 72
	goto b
e:
	if a&60 != 0 {
		c = a
		e = b
		goto a
	}
	d = a | 4
	goto b
k:
	if a&8 == 0 {
		c = a
		e = b
		goto a
	}
	d = a&448 | 2
	goto b
g:
	d = a | f | 64
	goto b
j:
	if a&8 == 0 {
		c = a
		e = b
		goto a
	}
	d = a&448 | 2
	goto b
f:
	if a&16 != 0 {
		goto m
	}
	l = a
n:
	d = l | f | 64
	goto b
i:
	if a&16 != 0 {
		c = a
		e = b
		goto a
	}
	if a&8 != 0 {
		d = a | f
		goto b
	}
	d = a&448 | f | 1
	goto b
d:
	if a&60 != 0 {
		c = a
		e = b
		goto a
	}
	d = a | f
	goto b
m:
	l = a&384 | 17
	goto n
}
func Fn22264(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, f, x, g, y, j, c, d, e, k, z, A, B, C, h int32
	var D, l, n, E, o, F, G, H, p, q, I, r, J, K, L, s int32
	var t, N, u, O, P, i, v, Q, R, S int32
	w = m.G0
	b = w - 96
	m.G0 = b
	f = Fn22241(m, l0, l1, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if f != 0 {
		goto e
	}
	Fn22165(m, l0, 8876527)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn22165(m, l0, 8749817)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	g = 0
	if l2 == g {
		c = g
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if y == 0 {
		c = g
		goto c
	}
	j = Fn27955(m, l2)
	a = m.M
	if uint32(2147483646-f) < uint32(j) {
		goto f
	}
	c = j
c:
	if l0 != 0 {
		goto g
	}
h:
	m.G0 = b + 96
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+832)) = 34
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 1951942004
	d = f + 1
	e = d + c
	*(*uint8)(unsafe.Add(a, uint32(b)+91)) = uint8(e)
	k = 8
	z = int32(uint32(e) >> (uint(k) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+90)) = uint8(z)
	A = int32(uint32(e) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b)+89)) = uint8(A)
	B = int32(uint32(e) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(B)
	Fn22250(m, l0, b+88, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = 1950701684
	h = 0
	D = Fn13275(m, h, h, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = D
	l = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	n = 768
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if E&32 != 0 {
		goto i
	}
	o = base.B2i32(l&2048 == 0)
j:
	if o == 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	G = Fn13275(m, F, b+92, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = G
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+832)) = 66
	if d != 0 {
		goto l
	}
m:
	if l2 == 0 {
		goto b
	}
	if c == 0 {
		goto b
	}
	Fn22250(m, l0, l2, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	t = 768
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if N&32 != 0 {
		goto n
	}
	u = base.B2i32(s&2048 == 0)
o:
	if u == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	P = Fn13275(m, O, l2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = P
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+832)) = 130
	i = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	v = 8
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = int32(uint32((i^base.I32_rotr(i, int32(16)))&-16711936)>>(uint(v)%32)) ^ base.I32_rotr(i, v)
	Fn22250(m, l0, b+88, 4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto h
i:
	o = base.B2i32(l&n != n)
	goto j
l:
	Fn22250(m, l0, b, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	q = 768
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if I&32 != 0 {
		goto p
	}
	r = base.B2i32(p&2048 == 0)
q:
	if r == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	K = Fn13275(m, J, b, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = K
d:
	goto m
p:
	r = base.B2i32(p&q != q)
	goto q
n:
	u = base.B2i32(s&t != t)
	goto o
}
func Fn22410(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, E, F, G, l, n, H, b, c, d, o, I, p, q, e int32
	var r, s, t, u, v, J, K, L, w, x, N, f, g, h, y, O int32
	var z, A, i, B, C, D int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j != 100 {
		goto b
	}
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if l == 0 {
		goto d
	}
	b = l
e:
	c = -256
	d = b
f:
	o = 1
	I = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[161])))
	p = I * l1
	q = base.I32_div_s(p+50, int32(100))
	if q <= o {
		goto g
	}
	e = q
h:
	if 32767 <= e {
		goto i
	}
	r = e
j:
	if 25549 < p {
		goto k
	}
	s = r
l:
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(s)
	t = c + 4
	if t != 0 {
		c = t
		d = d + 2
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if u != 100 {
		goto m
	}
n:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if w == 0 {
		goto o
	}
	f = w
p:
	g = -256
	h = f
q:
	y = 1
	O = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[162])))
	z = O * l1
	A = base.I32_div_s(z+50, int32(100))
	if A <= y {
		goto r
	}
	i = A
s:
	if 32767 <= i {
		goto t
	}
	B = i
u:
	if 25549 < z {
		goto v
	}
	C = B
w:
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(C)
	D = g + 4
	if D != 0 {
		g = D
		h = h + 2
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f)+128)) = 0
	return
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = 20
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.T0[F].(func(*base.Module, int32))(m, l0)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		goto c
	}
a:
	return
d:
	n = Fn22408(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = n
	b = n
	goto e
g:
	e = o
	goto h
i:
	r = 32767
	goto j
k:
	s = 255
	goto l
m:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = 20
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	m.T0[K].(func(*base.Module, int32))(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto n
o:
	x = Fn22408(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = x
	f = x
	goto p
r:
	i = y
	goto s
t:
	B = 32767
	goto u
v:
	C = 255
	goto w
}
func Fn22541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var n, D, e, q, r, b, s, f, t, E, u, c, v, w, x, y int32
	var z, A, d, B, g, h, F, i, j, G, k, o, H, I, p, J int32
	var K, l, L, N, C int32
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = (n + D) & 65535
	e = l5 - 1
	if e == 0 {
	} else {
		q = e & 3
		if q != 0 {
			r = n
			b = 0
			s = e
			for {
				f = 4
				t = *(*int32)(unsafe.Add(a, uint32(l3+b+f)))
				E = *(*int32)(unsafe.Add(a, uint32(l2+b+f)))
				*(*int32)(unsafe.Add(a, uint32(l4+b+f))) = (r + E) & 65535
				u = s - 1
				c = b + f
				if q<<2 != c {
					r = t
					b = c
					s = u
					continue
				}
				break
				break
			}
			v = t
			w = l2 + c
			x = l3 + c
			y = l4 + c
			z = u
		} else {
			v = n
			w = l2
			x = l3
			y = l4
			z = e
		}
		if uint32(l5-2) < 3 {
		} else {
			A = v
			d = 0
			B = z
			for {
				g = x + d
				h = 4
				F = *(*int32)(unsafe.Add(a, uint32(g+h)))
				i = y + d
				j = w + d
				G = *(*int32)(unsafe.Add(a, uint32(j+h)))
				k = 65535
				*(*int32)(unsafe.Add(a, uint32(i+h))) = (G + A) & k
				o = 8
				H = *(*int32)(unsafe.Add(a, uint32(g+o)))
				I = *(*int32)(unsafe.Add(a, uint32(j+o)))
				*(*int32)(unsafe.Add(a, uint32(i+o))) = (F + I) & k
				p = 12
				J = *(*int32)(unsafe.Add(a, uint32(g+p)))
				K = *(*int32)(unsafe.Add(a, uint32(j+p)))
				*(*int32)(unsafe.Add(a, uint32(i+p))) = (H + K) & k
				l = 16
				L = *(*int32)(unsafe.Add(a, uint32(g+l)))
				N = *(*int32)(unsafe.Add(a, uint32(j+l)))
				*(*int32)(unsafe.Add(a, uint32(i+l))) = (J + N) & k
				C = B - h
				if C != 0 {
					A = L
					d = d + l
					B = C
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, d, z, g, h, i, j, q, k, r, l, e, A, n, B, C int32
	var D, E, F, G, s, t, u, b, f, v, w, H, c, I, o, J int32
	var K, L, N, O, P, Q, R, S, T, U, V, x, y int32
	p = 0
	if l3 <= p {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		if d == 0 {
		} else {
			z = *(*int32)(unsafe.Add(a, uint32(l0)+460))
			g = *(*int32)(unsafe.Add(a, uint32(z)+28))
			h = *(*int32)(unsafe.Add(a, uint32(g)+8))
			i = *(*int32)(unsafe.Add(a, uint32(g)+4))
			j = *(*int32)(unsafe.Add(a, uint32(g)))
			q = 1
			k = p
			for {
				r = k << 2
				l = *(*int32)(unsafe.Add(a, uint32(l2+r)))
				e = *(*int32)(unsafe.Add(a, uint32(r+l1)))
				if d&q != 0 {
					A = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
					n = 1
					B = int32(*(*uint16)(unsafe.Add(a, uint32(h+A<<(uint(n)%32)))))
					C = int32(*(*int16)(unsafe.Add(a, uint32(e)+2)))
					D = int32(*(*uint16)(unsafe.Add(a, uint32(i+C<<(uint(n)%32)))))
					E = int32(*(*int16)(unsafe.Add(a, uint32(e))))
					F = int32(*(*uint16)(unsafe.Add(a, uint32(j+E<<(uint(n)%32)))))
					G = B + (D + F)
					*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(G)
					s = e + 6
					t = l + 2
					u = d - q
				} else {
					s = e
					t = l
					u = d
				}
				if d != 1 {
					b = s
					f = t
					v = u
					for {
						w = 4
						H = int32(*(*int16)(unsafe.Add(a, uint32(b+w))))
						c = 1
						I = int32(*(*uint16)(unsafe.Add(a, uint32(h+H<<(uint(c)%32)))))
						o = 2
						J = int32(*(*int16)(unsafe.Add(a, uint32(b+o))))
						K = int32(*(*uint16)(unsafe.Add(a, uint32(i+J<<(uint(c)%32)))))
						L = int32(*(*int16)(unsafe.Add(a, uint32(b))))
						N = int32(*(*uint16)(unsafe.Add(a, uint32(j+L<<(uint(c)%32)))))
						O = I + (K + N)
						*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(O)
						P = int32(*(*int16)(unsafe.Add(a, uint32(b+10))))
						Q = int32(*(*uint16)(unsafe.Add(a, uint32(h+P<<(uint(c)%32)))))
						R = int32(*(*int16)(unsafe.Add(a, uint32(b+8))))
						S = int32(*(*uint16)(unsafe.Add(a, uint32(i+R<<(uint(c)%32)))))
						T = int32(*(*int16)(unsafe.Add(a, uint32(b+6))))
						U = int32(*(*uint16)(unsafe.Add(a, uint32(j+T<<(uint(c)%32)))))
						V = Q + (S + U)
						*(*uint16)(unsafe.Add(a, uint32(f+o))) = uint16(V)
						x = v - o
						if x != 0 {
							b = b + 12
							f = f + w
							v = x
							continue
						}
						break
						break
					}
				} else {
				}
				y = k + 1
				if y != l3 {
					k = y
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22862(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, J, K, t, f, g, u, v, b, e, h, i, c, w, x, j int32
	var y, k, l, n, z, o, p, A, B, C, D, q, E, d, r, F int32
	var G, H, I int32
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s == -1 {
		goto c
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(l0)+104)))
	K = int32(*(*int8)(unsafe.Add(a, uint32(l0)+105)))
	t = s
	f = l1 + 4
	g = 0
d:
	u = l1 + g*384
	v = 0
	b = t
	e = 24
	h = f
	i = v
	c = v
e:
	w = base.B2i32(31 < b) << 2
	x = *(*int32)(unsafe.Add(a, uint32(w+(u+i<<5))))
	if x == -1 {
		goto f
	}
	j = 0
	y = x
	k = w + h
g:
	l = int32(*(*int8)(unsafe.Add(a, uint32(y+(l0+100)))))
	if l == 0 {
		d = e
		r = c
		goto a
	}
	if l < j {
		goto h
	}
	n = l
i:
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if z != -1 {
		j = n
		y = z
		k = k + 4
		goto g
	}
	o = n
j:
	if o <= c {
		d = e
		r = c
		goto a
	}
	if b < 32 {
		goto k
	}
	p = b & 31
	A = base.B2i32(p != 5) | base.B2i32(base.I32_extend8_s(J) < base.I32_extend8_s(K))
	if A != 0 {
		goto l
	}
	B = e
m:
	if A != 0 {
		goto n
	}
	C = 5
o:
	D = C
	q = B
p:
	if D == q {
		goto q
	}
	E = c
r:
	d = q
	r = E
a:
	F = i + 1
	G = *(*int32)(unsafe.Add(a, uint32(u+F<<5)))
	if G != -1 {
		b = G
		e = d
		h = h + 32
		i = F
		c = r
		goto e
	}
	H = g + 1
	I = *(*int32)(unsafe.Add(a, uint32(l1+H*384)))
	if I != -1 {
		goto s
	}
b:
	return d
c:
	return 24
f:
	o = 0
	goto j
h:
	n = j
	goto i
k:
	D = b
	q = b
	goto p
l:
	B = p
	goto m
n:
	C = p
	goto o
q:
	E = o
	goto r
s:
	if d == 24 {
		t = I
		f = f + 384
		g = H
		goto d
	}
	goto b
	goto b
}
func Fn22909(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, q, c, r, b, s, i, t, u, j, v, w, x, y, z, k int32
	var g, A, d, B, C, D, E, F, G, H, I, J, K, e, L, N int32
	var O, l, P, n, f int32
	var Q, o, p float64
	h = 0
	q = m.G0
	c = q - 16
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h < r {
		f = h
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = Fn22893(m, s, l1, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < u {
		goto b
	}
	if i != 0 {
		f = i
		goto c
	}
	j = l1 + -1
	*(*int32)(unsafe.Add(a, uint32(c+12))) = j
	if 1^base.B2i32(j < l1) != 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = Fn22913(m, l0, v, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn22913(m, l0, l1, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = 1
	g = Fn22908(m, b, base.F64_convert_i32_s(w+k), k, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = Fn22908(m, b, base.F64_convert_i32_s(g+25), 1, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn22908(m, b, base.F64_convert_i32_s(y+1), 0, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < E {
		goto b
	}
	Q = *(*float64)(unsafe.Add(a, _consts[163]))
	o = base.F64_div(base.F64_convert_i32_s(C-g), Q)
	if base.F64_ge(o, float64(0)) != 0 {
		goto f
	}
	p = float64(-0.5)
g:
	if base.I32_trunc_sat_f64_s(base.F64_add(o, p)) != 12 {
		e = d
		goto d
	}
	F = Fn22914(m, b, g, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto h
	}
i:
	J = Fn22908(m, b, base.F64_convert_i32_s(d+25), 1, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = J
d:
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < L {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn22894(m, N, l1, e, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	l = 0
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	if P <= l {
		goto j
	}
	n = l
k:
	f = n
c:
	m.G0 = c + 16
	return f
a:
	return 0
b:
	f = 0
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto b
f:
	p = float64(0.5)
	goto g
h:
	H = Fn22914(m, b, d, l2)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		e = d
		goto d
	}
	goto i
j:
	n = e
	goto k
}
func Fn22927(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, b, v, w int32
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c <= 0 {
		goto d
	}
e:
	return
a:
	Fn22825(m, l0, 2, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	Fn22825(m, l0, 22, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	return
c:
	Fn22825(m, l0, 22, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	Fn22858(m, l0, l1, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	return
d:
	d = Fn27955(m, l1)
	a = m.M
	if d != 4 {
		goto c
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if e != 77 {
		goto c
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if f != 76 {
		goto c
	}
	g = Fn27948(m, l1, 9084655)
	a = m.M
	if g == 0 {
		goto f
	}
	h = Fn27948(m, l1, 9084645)
	a = m.M
	if h == 0 {
		goto g
	}
	i = Fn27948(m, l1, 9084635)
	a = m.M
	if i == 0 {
		goto h
	}
	j = Fn27948(m, l1, 9084630)
	a = m.M
	if j == 0 {
		goto i
	}
	k = Fn27948(m, l1, 9084625)
	a = m.M
	if k == 0 {
		goto j
	}
	l = Fn27948(m, l1, 9084620)
	a = m.M
	if l == 0 {
		goto k
	}
	n = Fn27948(m, l1, 9084615)
	a = m.M
	if n == 0 {
		goto l
	}
	o = Fn27948(m, l1, 9084610)
	a = m.M
	if o == 0 {
		goto m
	}
	p = Fn27948(m, l1, 9084605)
	a = m.M
	if p == 0 {
		goto n
	}
	q = Fn27948(m, l1, 9084660)
	a = m.M
	if q == 0 {
		goto o
	}
	r = Fn27948(m, l1, 9084650)
	a = m.M
	if r == 0 {
		goto p
	}
	s = Fn27948(m, l1, 9084640)
	a = m.M
	if s == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto e
f:
	b = 0
	goto a
g:
	b = 1
	goto a
h:
	b = 2
	goto a
i:
	b = 3
	goto a
j:
	b = 4
	goto a
k:
	b = 5
	goto a
l:
	b = 6
	goto a
m:
	b = 7
	goto a
n:
	b = 8
	goto a
o:
	b = 9
	goto a
p:
	b = 10
	goto a
q:
	b = 11
	goto a
b:
	return
}
func Fn23215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var y, b, d, z, e, A, B, C, D, l, E, n, F, G, H, c int32
	var f, o, g, h, i, j, I, k, p, J, q, K, r, L, s, t int32
	var N, u, v, w, x int32
	y = l5
	b = l4 - l3
	d = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < d {
		goto a
	}
	if l1 != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	e = z - b
	if e < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = e
	A = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = A + b
	c = e
	f = d
c:
	if 0 < f {
		goto a
	}
	if b <= 0 {
		goto a
	}
	o = 1
	g = l3 << (uint(o) % 32)
	h = l3
	i = c << (uint(o) % 32)
	j = c
d:
	I = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	k = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if k < 0 {
		goto e
	}
	p = k >> 5
f:
	if uint32(h) < uint32(p) {
		goto g
	}
	r = 65535
h:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if s != 0 {
		goto i
	}
	t = l0 + 4
j:
	*(*uint16)(unsafe.Add(a, uint32(t+i))) = uint16(r)
	N = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if s != 0 {
		goto k
	}
	u = l0 + 84
l:
	*(*uint8)(unsafe.Add(a, uint32(u+j))) = uint8(y)
	v = 2
	w = 1
	x = h + w
	if l4 != x {
		g = g + v
		h = x
		i = i + v
		j = j + w
		goto d
	}
a:
	return b
b:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if l1 != B {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if D != 0 {
		goto n
	}
	l = 40
o:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	n = E + l1
	if !(l-n < b) {
		*(*int32)(unsafe.Add(a, uint32(l0)+128)) = l1 + b
		c = n
		f = d
		goto c
	}
m:
	F = Fn23213(m, l0, l1, b, l6)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(l6)))
	c = F
	f = H
	goto c
n:
	l = C
	goto o
p:
	return 0
e:
	p = I
	goto f
g:
	J = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if k&2 != 0 {
		goto q
	}
	q = J
r:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(q+g))))
	r = K
	goto h
q:
	q = l2 + 6
	goto r
i:
	t = L
	goto j
k:
	u = N
	goto l
}
func Fn23465(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, v, b, j, c, g, k, l, h, i, n, w, o, d, x, y int32
	var e, z, p, q, A, B, C, D, E, F, r, G, s, t, H, u int32
	var I int32
	f = 0
	v = m.G0
	b = v - 16
	m.G0 = b
	if l1 < f {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	c = f
	g = f
c:
	if c != 0 {
		goto d
	}
	h = 0
e:
	i = j + 16 + h<<4
	n = h
f:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	o = 1
	d = n + o
	switch w - o {
	case 0:
	default:
		i = i + 16
		n = d
		goto f
	case 4:
		goto g
	}
b:
	m.G0 = b + 16
	return
h:
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	e = m.T0[y].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if p != 0 {
		goto i
	}
	q = Fn26366(m, 15598, 15599, 16049, b+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = q
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < B {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = 15796
	F = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	r = F
k:
	Fn26381(m, r, d, e, b+12)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
l:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if s == 0 {
		goto m
	}
	u = s
n:
	Fn26383(m, u, d, 1, b+12)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
d:
	k = *(*int32)(unsafe.Add(a, uint32(j+c<<4)+12))
	if c < k {
		goto o
	}
	l = c
p:
	h = l
	goto e
o:
	l = k
	goto p
g:
	if d-1 < -1 {
		goto b
	}
	if l1 != g {
		c = d
		g = g + 1
		goto c
	}
	goto h
a:
	return
i:
	r = p
	goto k
j:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	m.T0[D].(func(*base.Module, int32))(m, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto l
m:
	t = Fn26366(m, 15598, 15599, 0, b+12)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = t
	u = t
	goto n
}
func Fn23496(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, v, b, w, k, l, f, c, g, n, o, x, h, i, y, p int32
	var z, A, q, r, B, s, t, j, C, D, E, F, u, d int32
	var G, H int64
	e = 0
	v = m.G0
	b = v - 48
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if k < e {
		goto c
	}
	l = k >> 5
d:
	if l == 0 {
		d = e
		goto a
	}
	f = e
	c = 0
	g = e
	n = e
	o = e
e:
	if c < 0 {
		goto f
	}
	if c != 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if s < 0 {
		goto h
	}
	t = s >> 5
i:
	if t <= 0 {
		d = f
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	G = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn23494(m, b+32, b, l0, l2)
	a = m.M
	j = 0
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j < C {
		d = j
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+40))
	E = *(*int32)(unsafe.Add(a, uint32(b)+36))
	F = *(*int32)(unsafe.Add(a, uint32(b)+32))
	u = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if u != l1 {
		f = j
		c = F
		g = D
		n = E
		o = u
		goto e
	}
	d = 1
a:
	m.G0 = b + 48
	return d
c:
	l = w
	goto d
f:
	d = f
	goto a
g:
	switch g {
	case 0:
	default:
		goto b
	case 2:
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if q < 0 {
		goto k
	}
	r = q >> 5
l:
	if c < r {
		goto b
	}
	d = f
	goto a
j:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if h < 0 {
		goto m
	}
	i = h >> 5
n:
	if uint32(i) <= uint32(c) {
		goto b
	}
	if c != i-1 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h&2 != 0 {
		goto o
	}
	p = y
p:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1+p))))
	if z != 39 {
		goto b
	}
	d = 0
	goto a
m:
	i = x
	goto n
o:
	p = l0 + 6
	goto p
k:
	r = A
	goto l
h:
	t = B
	goto i
}
func Fn23629(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, n, o, p, g, q, r, i, d, s, j, b, t, u, e, v int32
	var k, h, w, x int32
	var l, c int64
	_ = u
	f = 0
	n = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+40)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = f
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(f)
	o = 65533
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 23908748
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 24307284
	Fn26629(m, l0+36)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+164)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = -2
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = g
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+100)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = g
	r = 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+156)) = uint16(r)
	i = l0 + 200
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(i))) = 23912496
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+232)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = 23911232
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+224)) = uint8(s)
	j = 23909656
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = j
	*(*uint8)(unsafe.Add(a, uint32(l0)+216)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = j
	b = l0 + 248
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = -4294967296
	*(*uint16)(unsafe.Add(a, uint32(b)+68)) = uint16(d)
	t = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(b))) = 23910712
	u = Fn23708(m, l0+332)
	a = m.M
	e = l0 + 344
	v = 17
	*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(v)
	k = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(e))) = 23903124
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+416)) = c
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+408)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(l0)+400)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = h
	*(*uint8)(unsafe.Add(a, uint32(l0)+368)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+364)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = l0 + 376
	*(*int64)(unsafe.Add(a, uint32(l0)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+456)) = c
	w = Fn23630(m, l0, l1, 1, l2)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = w
		return l0
	}
a:
	return 0
}
func Fn23690(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, c, b, u, P, v, Q, w, h, R, i, x, y, S, z, T int32
	var U, A, V, j, B, C, W, d, X, D, k, g, l, E, n, F int32
	var o, p, Y, Z, G, aa, H, ab, I, q, ac, r, J, ad, K, ae int32
	var af, L, ag, ah, s, N, ai, O, aj, e, ak, al, f int32
	_, _ = Y, ak
	t = m.G0
	c = t + -64
	m.G0 = c
	b = 1
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+200)))
	if u&b != 0 {
		goto d
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+72)))
	if v&1 != 0 {
		f = b
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	w = base.I32_extend16_s(u)
	if w < 0 {
		goto e
	}
	h = w >> 5
f:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	i = base.I32_extend16_s(v)
	if i < 0 {
		goto g
	}
	x = i >> 5
h:
	if h != x {
		f = b
		goto b
	}
	y = l0 + 196
	S = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if i&2 != 0 {
		goto i
	}
	z = S
j:
	T = *(*int32)(unsafe.Add(a, uint32(y)+16))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(y)+4)))
	if U&2 != 0 {
		goto k
	}
	A = T
l:
	V = Fn27942(m, A, z, h<<1)
	a = m.M
	if base.B2i32(V == 0) == 0 {
		f = b
		goto b
	}
m:
	j = l0 + 132
	B = 1
	C = 2147483647
	W = m.G0
	d = W - 16
	m.G0 = d
	X = *(*int32)(unsafe.Add(a, uint32(j)+8))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	k = base.I32_extend16_s(D)
	if k < 0 {
		goto n
	}
	g = k >> 5
o:
	if B < g {
		goto p
	}
	l = g
q:
	if D&17 == 0 {
		goto r
	}
s:
	o = -2
	p = l0 + 138
c:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p + l<<1
	Y = Fn26636(m, c, 0, d+12, o)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Z
	m.G0 = d + 16
	G = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if G&1 != 0 {
		goto t
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	if H&1 != 0 {
		e = b
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = base.I32_extend16_s(G)
	if I < 0 {
		goto u
	}
	q = I >> 5
v:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = base.I32_extend16_s(H)
	if r < 0 {
		goto w
	}
	J = r >> 5
x:
	if q != J {
		e = b
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if r&2 != 0 {
		goto y
	}
	K = ad
z:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if af&2 != 0 {
		goto A
	}
	L = ae
B:
	ag = Fn27942(m, L, K, q<<1)
	a = m.M
	if base.B2i32(ag == 0) == 0 {
		e = b
		goto a
	}
C:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	s = int32(*(*int16)(unsafe.Add(a, uint32(l0)+136)))
	if s < 0 {
		goto D
	}
	N = s >> 5
E:
	if N == 0 {
		e = b
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if s&2 != 0 {
		goto F
	}
	O = ai
G:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	e = base.B2i32(aj != 45)
a:
	ak = Fn26647(m, c)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto H
	}
	f = e
b:
	m.G0 = c - -64
	return f
d:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+72)))
	if P&1 != 0 {
		goto m
	}
	f = b
	goto b
e:
	h = Q
	goto f
g:
	x = R
	goto h
i:
	z = l0 + 74
	goto j
k:
	A = l0 + 202
	goto l
n:
	g = X
	goto o
p:
	l = B
	goto q
r:
	E = g - l
	if C < E {
		goto I
	}
	n = E
J:
	if k&2 != 0 {
		goto K
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if F != 0 {
		o = n
		p = F
		goto c
	}
	goto s
I:
	n = C
	goto J
K:
	o = n
	p = l0 + 138
	goto c
t:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	if aa&1 != 0 {
		goto C
	}
	e = b
	goto a
u:
	q = ab
	goto v
w:
	J = ac
	goto x
y:
	K = l0 + 10
	goto z
A:
	L = t + -58
	goto B
D:
	N = ah
	goto E
F:
	O = l0 + 138
	goto G
H:
	return 0
}
func Fn23801(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ak, al, am, an, ao, q, l, ap, E, F, aq, s, t, ar, u, G int32
	var b, H, I, J, f, K, n, g, as, L, N, at, v, w, au, x int32
	var O, c, P, Q, R, h, S, T, av, aw, i, U, V, o, ax, W int32
	var X, ay, y, z, az, A, Y, d, Z, aa, ab, j, ac, aA, aB, aC int32
	var r, p, aD, ad, ae, aE, B, C, aF, D, af, e, ag, ah, ai, k int32
	var aj int32
	_ = al
	ak = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ak {
		goto e
	}
	al = Fn26653(m, l0+4, l1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+400)) = l0 + 72
	Fn23802(m, l0, l2)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ao {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	ap = *(*int32)(unsafe.Add(a, uint32(l)+8))
	E = int32(*(*int16)(unsafe.Add(a, uint32(l)+4)))
	if E < 0 {
		goto h
	}
	F = E >> 5
i:
	if q == F {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)+8))
	s = int32(*(*int16)(unsafe.Add(a, uint32(l)+4)))
	if s < 0 {
		goto j
	}
	t = s >> 5
k:
	if uint32(t) <= uint32(q) {
		f = 65535
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if s&2 != 0 {
		goto l
	}
	u = ar
m:
	G = u + q<<1
	b = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if b&63488 != 55296 {
		f = b
		goto a
	}
	if b&1024 == 0 {
		goto n
	}
	if q <= 0 {
		f = b
		goto a
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(G-2))))
	if J&64512 != 55296 {
		f = b
		goto a
	}
	f = b + J<<10 - 56613888
a:
	K = f
o:
	if K != 59 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	as = *(*int32)(unsafe.Add(a, uint32(g)+8))
	L = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if L < 0 {
		goto p
	}
	N = L >> 5
q:
	if n != N {
		goto r
	}
	i = g
	U = n
	V = 2
s:
	o = U + V
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = o
	ax = *(*int32)(unsafe.Add(a, uint32(i)+8))
	W = int32(*(*int16)(unsafe.Add(a, uint32(i)+4)))
	if W < 0 {
		goto t
	}
	X = W >> 5
u:
	if o == X {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i)+8))
	y = int32(*(*int16)(unsafe.Add(a, uint32(i)+4)))
	if y < 0 {
		goto v
	}
	z = y >> 5
w:
	if uint32(z) <= uint32(o) {
		j = 65535
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if y&2 != 0 {
		goto x
	}
	A = az
y:
	Y = A + o<<1
	d = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if d&63488 != 55296 {
		j = d
		goto b
	}
	if d&1024 == 0 {
		goto z
	}
	if o <= 0 {
		j = d
		goto b
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(Y-2))))
	if ab&64512 != 55296 {
		j = d
		goto b
	}
	j = d + ab<<10 - 56613888
b:
	ac = j
A:
	if ac == -1 {
		goto f
	}
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+404)) = uint8(aA)
	*(*int32)(unsafe.Add(a, uint32(l0)+400)) = l0 + 232
	Fn23802(m, l0, l2)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aC {
		goto e
	}
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	aD = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ad = int32(*(*int16)(unsafe.Add(a, uint32(p)+4)))
	if ad < 0 {
		goto B
	}
	ae = ad >> 5
C:
	if r == ae {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)+8))
	B = int32(*(*int16)(unsafe.Add(a, uint32(p)+4)))
	if B < 0 {
		goto D
	}
	C = B >> 5
E:
	if uint32(C) <= uint32(r) {
		k = 65535
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if B&2 != 0 {
		goto F
	}
	D = aF
G:
	af = D + r<<1
	e = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	if e&63488 != 55296 {
		k = e
		goto c
	}
	if e&1024 == 0 {
		goto H
	}
	if r <= 0 {
		k = e
		goto c
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(af-2))))
	if ai&64512 != 55296 {
		k = e
		goto c
	}
	k = e + ai<<10 - 56613888
c:
	aj = k
I:
	if aj == -1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 65555
e:
	return
g:
	return
h:
	F = ap
	goto i
j:
	t = aq
	goto k
l:
	u = l + 6
	goto m
n:
	H = q + 1
	if H == t {
		f = b
		goto a
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(u+H<<1))))
	if I&64512 != 56320 {
		f = b
		goto a
	}
	K = b<<10 + I - 56613888
	goto o
p:
	N = as
	goto q
r:
	at = *(*int32)(unsafe.Add(a, uint32(g)+8))
	v = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if v < 0 {
		goto J
	}
	w = v >> 5
K:
	if uint32(w) <= uint32(n) {
		h = 65535
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if v&2 != 0 {
		goto L
	}
	x = au
M:
	O = x + n<<1
	c = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	if c&63488 != 55296 {
		h = c
		goto d
	}
	if c&1024 == 0 {
		goto N
	}
	if n <= 0 {
		h = c
		goto d
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(O-2))))
	if R&64512 != 55296 {
		h = c
		goto d
	}
	h = c + R<<10 - 56613888
d:
	S = h
O:
	if uint32(S) < 65536 {
		goto P
	}
	T = 2
Q:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	i = aw
	U = av
	V = T
	goto s
J:
	w = at
	goto K
L:
	x = g + 6
	goto M
N:
	P = n + 1
	if P == w {
		h = c
		goto d
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(x+P<<1))))
	if Q&64512 != 56320 {
		h = c
		goto d
	}
	S = c<<10 + Q - 56613888
	goto O
P:
	T = 1
	goto Q
t:
	X = ax
	goto u
v:
	z = ay
	goto w
x:
	A = i + 6
	goto y
z:
	Z = o + 1
	if Z == z {
		j = d
		goto b
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(A+Z<<1))))
	if aa&64512 != 56320 {
		j = d
		goto b
	}
	ac = d<<10 + aa - 56613888
	goto A
B:
	ae = aD
	goto C
D:
	C = aE
	goto E
F:
	D = p + 6
	goto G
H:
	ag = r + 1
	if ag == C {
		k = e
		goto c
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(D+ag<<1))))
	if ah&64512 != 56320 {
		k = e
		goto c
	}
	aj = e<<10 + ah - 56613888
	goto I
}
func Fn24282(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, c, i, s, t, u, v, d, e, j, k, w, f, g, x, l int32
	var y, z, A, b, n, o, h, p, q, B, C int32
	var D, E int64
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if r <= 0 {
		goto b
	}
c:
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if c == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if t == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	j = d + e
	k = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if j <= k {
		goto f
	}
	f = (j + 3) & -4
	g = Fn25405(m, f<<2+256)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if g == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if y != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = g
	b = g
	n = f
j:
	o = 2
	base.MemoryCopy(m, b+n<<(uint(o)%32), c, int32(256))
	h = e << (uint(o) % 32)
	if h != 0 {
		goto k
	}
l:
	p = b + h
	q = d << 2
	if q != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	B = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = B + C<<2
	goto c
d:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = i
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 0
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	D = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = E
	return
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b = w
	n = k
	goto j
a:
	return
g:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	return
h:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn25407(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto i
k:
	base.MemoryCopy(m, b, v, h)
	goto l
m:
	base.MemoryCopy(m, p, u, q)
	goto n
}
func Fn24333(m *base.Module, l0 int32) {
	a := m.M
	var ab, h, i, f, b, j, ac, o, x, ad, y, ae, z, d, k, p int32
	var af, A, B, ag, C, l, D, E, q, F, G, H, I, r, J, K int32
	var L, c, ah, s, t, g, N, O, ai, P, aj, Q, e, u, ak, R int32
	var S, al, T, n, U, V, v, W, X, Y, Z, w, aa, am, an int32
	ab = m.G0
	h = ab - 16
	m.G0 = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i != 0 {
		*(*int32)(unsafe.Add(a, uint32(i))) = 0
		f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		*(*int32)(unsafe.Add(a, uint32(i)+4)) = f
		b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		if f < 16 {
			d = 0
		} else {
			j = f - 15
			ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
			o = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
			if o < 0 {
				x = ac
			} else {
				x = o >> 5
			}
			if uint32(x) <= uint32(j) {
				d = j
			} else {
				ad = *(*int32)(unsafe.Add(a, uint32(b)+16))
				if o&2 != 0 {
					y = b + 6
				} else {
					y = ad
				}
				ae = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1+y))))
				if ae&64512 == 56320 {
					z = f - 14
				} else {
					z = j
				}
				d = z
			}
		}
		k = f - d
		p = i + 8
		af = *(*int32)(unsafe.Add(a, uint32(b)+16))
		A = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
		if A&2 != 0 {
			B = b + 6
		} else {
			B = af
		}
		ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
		C = base.I32_extend16_s(A)
		if C < 0 {
			l = ag
		} else {
			l = C >> 5
		}
		if d < l {
			D = d
		} else {
			D = l
		}
		E = 0
		if E <= d {
			q = D
		} else {
			q = E
		}
		F = B + q<<1
		if p == F {
		} else {
			G = l - q
			if k < G {
				H = k
			} else {
				H = G
			}
			I = 0
			if I <= k {
				r = H
			} else {
				r = I
			}
			if r <= 0 {
			} else {
				J = r << 1
				if J == 0 {
				} else {
					base.MemoryCopy(m, p, F, J)
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
		K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		L = 0
		*(*uint16)(unsafe.Add(a, uint32(K+k<<1+8))) = uint16(L)
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
		s = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
		if s < L {
			t = ah
		} else {
			t = s >> 5
		}
		g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		N = t - g
		if N < 16 {
			e = N
		} else {
			O = g + 14
			if uint32(t) <= uint32(O) {
				e = 15
			} else {
				ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
				if s&2 != 0 {
					P = c + 6
				} else {
					P = ai
				}
				aj = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1+P))))
				if aj&64512 == 55296 {
					Q = 14
				} else {
					Q = 15
				}
				e = Q
			}
		}
		u = K + 40
		ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
		R = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
		if R&2 != 0 {
			S = c + 6
		} else {
			S = ak
		}
		al = *(*int32)(unsafe.Add(a, uint32(c)+8))
		T = base.I32_extend16_s(R)
		if T < 0 {
			n = al
		} else {
			n = T >> 5
		}
		if g < n {
			U = g
		} else {
			U = n
		}
		V = 0
		if V <= g {
			v = U
		} else {
			v = V
		}
		W = S + v<<1
		if u == W {
		} else {
			X = n - v
			if e < X {
				Y = e
			} else {
				Y = X
			}
			Z = 0
			if Z <= e {
				w = Y
			} else {
				w = Z
			}
			if w <= 0 {
			} else {
				aa = w << 1
				if aa == 0 {
				} else {
					base.MemoryCopy(m, u, W, aa)
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(h)+8)) = u
		am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		an = 0
		*(*uint16)(unsafe.Add(a, uint32(am+e<<1+40))) = uint16(an)
	} else {
	}
	m.G0 = h + 16
	return
}
func Fn24393(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, z, h, e, i, q, j, A, r, b, f, s, t, k, l, u int32
	var n, B, v, c, w, C, x, d, D, E, F, G, H, y, o, I int32
	var p int32
	g = 0
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g < z {
		p = g
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+456))
	if e == 0 {
		x = -1
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+468))
	q = 2
	j = base.I32_div_s(e, q)
	A = *(*int32)(unsafe.Add(a, uint32(i+j<<(uint(q)%32))))
	r = *(*int32)(unsafe.Add(a, uint32(h+A<<3)+4))
	if l1 == r {
		c = j
		goto b
	}
	b = j
	f = g
	s = r
	t = e
e:
	if uint32(l1) < uint32(s) {
		goto f
	}
	if b == f {
		goto g
	}
	k = b
	l = t
h:
	u = 2
	n = base.I32_div_s(k+l, u)
	B = *(*int32)(unsafe.Add(a, uint32(i+n<<(uint(u)%32))))
	v = *(*int32)(unsafe.Add(a, uint32(h+B<<3)+4))
	if l1 != v {
		b = n
		f = k
		s = v
		t = l
		goto e
	}
	c = n
b:
	w = 0
	if c < w {
		x = c
		goto c
	}
	if e <= c {
		p = w
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(i+c<<2)))
	return C
a:
	return p
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	if -1 <= d {
		goto i
	}
j:
	E = Fn27035(m, l0+472, d+1, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto d
	}
	if E == 0 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	y = G
	o = H
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+476)) = o + 1
	*(*int64)(unsafe.Add(a, uint32(y+o<<3))) = base.I64_extend_i32_u(l1) << 32
k:
	Fn27026(m, l0+452, d, x^-1, l2)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto d
	}
	p = d
	goto a
g:
	c = -2 - b
	goto b
f:
	if b == f {
		c = b ^ -1
		goto b
	}
	k = f
	l = b
	goto h
i:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+480))
	if d < D {
		y = h
		o = d
		goto l
	}
	goto j
d:
	return 0
}
func Fn24480(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, c, r, b, s, g, t, u, h, v, w, x, i, y, z int32
	var j, A, B, d, C, D, E, F, G, e, H, k, I, J, K, l int32
	var n, L, N, o, O, f, P, Q, R, S, T int32
	_, _, _, _ = t, v, y, J
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < 0 {
		goto c
	}
	c = Fn25405(m, 284)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
e:
	T = m.G0
	m.G0 = T + 32
	return c
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	b = Fn22985(m, c, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 23933744
	g = 96
	t = Fn26640(m, b+g, l0+g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = 160
	v = Fn26640(m, b+h, l0+h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = x
	i = 232
	y = Fn25528(m, b+i, l0+i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = j
	A = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = B
	d = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if d != 0 {
		goto f
	}
g:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if G != 0 {
		goto h
	}
i:
	l = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if l <= 0 {
		goto b
	}
	n = Fn25405(m, l*12)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = n
	N = *(*int32)(unsafe.Add(a, uint32(b)+268))
	o = N * 12
	if o == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	base.MemoryCopy(m, n, O, o)
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	if f != 0 {
		goto j
	}
k:
	goto e
f:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+16))
	E = m.T0[D].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	goto g
h:
	e = Fn25405(m, 68)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if e != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = e
	goto i
l:
	k = 4
	I = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	J = Fn26640(m, e+k, I+k)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto m
j:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+16))
	R = m.T0[Q].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = R
	goto k
}
func Fn24563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var ah, bg, ai, n, bh, bi, v, w, x, aj, b, ak, c, d, al, bj int32
	var H, bk, y, am, an, o, ao, ap, bl, aq, I, bm, ar, bn, J, K int32
	var L, N, as, z, at, O, P, au, bo, A, bp, Q, av, aw, ax, bq int32
	var ay, br, az, aA, aB, aC, R, S, bs, T, aD, aE, bt, aF, B, e int32
	var i, r, aG, aH, f, aI, aJ, bu, aK, aL, bv, bw, bx, j, aM, s int32
	var aN, U, by, bz, C, bA, D, aO, aP, p, aQ, aR, bB, aS, V, bC int32
	var aT, bD, W, X, Y, Z, aU, E, aV, aa, ab, aW, bE, F, bF, ac int32
	var aX, aY, aZ, bG, a0, bH, a1, a2, a3, a4, ad, ae, bI, af, a5, a6 int32
	var bJ, a7, G, g, k, t, a8, a9, h, ba, bb, bK, bc, bd, bL, bM int32
	var bN, l, be, u, bf, ag, bO, q int32
	ah = 0
	bg = *(*int32)(unsafe.Add(a, uint32(l9)))
	if ah < bg {
		q = ah
		goto a
	}
	if 1 < uint32(l1) {
		goto b
	}
	if 11 < uint32(l3) {
		goto b
	}
	if l4 <= 0 {
		goto b
	}
	if 86399999 < uint32(l6) {
		goto b
	}
	if uint32((l5-8)&255) < 249 {
		goto b
	}
	if l7 < l4 {
		goto b
	}
	ai = 31
	if uint32(ai-l8|(ai-l7)) < 4 {
		goto j
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l9))) = 1
	return -1
a:
	return q
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
	if bh == 0 {
		q = n
		goto a
	}
	if l1 != 1 {
		q = n
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if l2 < bi {
		q = n
		goto a
	}
	v = 0
	w = int32(*(*int8)(unsafe.Add(a, uint32(l0)+68)))
	x = int32(*(*int8)(unsafe.Add(a, uint32(l0)+84)))
	aj = base.B2i32(x < w)
	b = base.I32_extend8_s(l7)
	ak = base.I32_extend8_s(l8)
	c = base.I32_extend8_s(l4)
	d = base.I32_extend8_s(l5)
	al = v - n
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if bj == 2 {
		goto k
	}
	H = v
l:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	y = int32(*(*int8)(unsafe.Add(a, uint32(l0)+70)))
	am = int32(*(*int8)(unsafe.Add(a, uint32(l0)+69)))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	o = l6 + H
	if 86400000 <= o {
		goto m
	}
	if 0 <= o {
		B = l3
		e = c
		i = d
		r = o
		goto g
	}
	aA = l3
	aB = c
	aC = d
	R = o
n:
	S = aB - 1
	bs = base.B2i32(base.I32_extend8_s(S) <= 0)
	if base.I32_extend8_s(S) <= 0 {
		goto o
	}
	T = S
p:
	aD = R + 86400000
	aE = aA - bs
	bt = base.I32_rem_s(base.I32_extend8_s(aC)+5, int32(7))
	aF = bt + 1
	if uint32(R) < 4208567296 {
		aA = aE
		aB = T
		aC = aF
		R = aD
		goto n
	}
	B = aE
	e = T
	i = aF
	r = aD
g:
	aG = base.I32_extend8_s(B)
	if aG < w {
		s = -1
		goto e
	}
	aH = 1
	if w < aG {
		s = aH
		goto e
	}
	if am < b {
		goto q
	}
	f = b
r:
	switch bk - 1 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	default:
		j = 0
	}
c:
	aM = base.I32_extend8_s(e)
	if aM < j {
		goto w
	}
	if j < aM {
		s = aH
		goto e
	}
	if r < an {
		s = -1
		goto e
	}
	s = base.B2i32(an < r)
e:
	aN = s
x:
	U = base.B2i32(0 <= aN)
	if aj != U {
		goto y
	}
	ag = v
z:
	if U&base.B2i32(w <= x)&ag|aj&(U|ag) == 0 {
		q = n
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	q = bO + n
	goto a
k:
	H = al
	goto l
m:
	ao = 86400000
	ap = l6 + H - ao
	bl = base.I32_div_u_s(ap, ao)
	if bl&1 == 0 {
		goto A
	}
	J = l3
	K = c
	L = d
	N = o
B:
	if uint32(ap) < 86400000 {
		B = J
		e = K
		i = L
		r = N
		goto g
	}
	as = J
	z = K
	at = L
	O = N
C:
	P = 1
	au = 2
	bo = base.B2i32(b < base.I32_extend8_s(z+P))
	if b < base.I32_extend8_s(z+P) {
		goto D
	}
	A = z + au
E:
	bp = base.B2i32(b < base.I32_extend8_s(A))
	if b < base.I32_extend8_s(A) {
		goto F
	}
	Q = A
G:
	av = as + bo + bp
	aw = O - 172800000
	ax = 7
	bq = base.I32_rem_s(base.I32_extend8_s(at), ax)
	ay = 1
	br = base.I32_rem_s(base.I32_extend8_s(bq+ay), ax)
	az = br + ay
	if 259199999 < O {
		as = av
		z = Q
		at = az
		O = aw
		goto C
	}
	B = av
	e = Q
	i = az
	r = aw
	goto g
A:
	aq = 1
	I = c + aq
	bm = base.B2i32(b < base.I32_extend8_s(I))
	if b < base.I32_extend8_s(I) {
		goto H
	}
	ar = I
I:
	bn = base.I32_rem_s(d, int32(7))
	J = l3 + bm
	K = ar
	L = bn + 1
	N = o - 86400000
	goto B
H:
	ar = aq
	goto I
D:
	A = au
	goto E
F:
	Q = P
	goto G
o:
	T = ak
	goto p
q:
	f = am
	goto r
v:
	bx = base.I32_rem_s(base.I32_extend8_s(i)+(f-y)-base.I32_extend8_s(e)+49, int32(7))
	j = f - bx
	goto c
u:
	bw = base.I32_rem_s(base.I32_extend8_s(e)+(y-(f+base.I32_extend8_s(i)))+49, int32(7))
	j = bw + f
	goto c
t:
	aI = f * 7
	if 0 < f {
		goto J
	}
	aK = 7
	aL = b + aK
	bv = base.I32_rem_s(aL+base.I32_extend8_s(i)-(y+base.I32_extend8_s(e)), aK)
	j = aL + aI - bv
	goto c
s:
	j = f
	goto c
J:
	aJ = 7
	bu = base.I32_rem_s(base.I32_extend8_s(e)+(y+base.I32_extend8_s(i^-1))+aJ, aJ)
	j = aI + bu - 6
	goto c
w:
	aN = -1
	goto x
y:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	switch by {
	case 0:
		goto K
	default:
		C = v
	case 2:
		goto L
	}
i:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	D = int32(*(*int8)(unsafe.Add(a, uint32(l0)+86)))
	aO = int32(*(*int8)(unsafe.Add(a, uint32(l0)+85)))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	p = l6 + C
	if 86400000 <= p {
		goto M
	}
	if 0 <= p {
		G = l3
		g = c
		k = d
		t = p
		goto h
	}
	a2 = l3
	a3 = c
	a4 = d
	ad = p
N:
	ae = a3 - 1
	bI = base.B2i32(base.I32_extend8_s(ae) <= 0)
	if base.I32_extend8_s(ae) <= 0 {
		goto O
	}
	af = ae
P:
	a5 = ad + 86400000
	a6 = a2 - bI
	bJ = base.I32_rem_s(base.I32_extend8_s(a4)+5, int32(7))
	a7 = bJ + 1
	if uint32(ad) < 4208567296 {
		a2 = a6
		a3 = af
		a4 = a7
		ad = a5
		goto N
	}
	G = a6
	g = af
	k = a7
	t = a5
h:
	a8 = base.I32_extend8_s(G)
	if a8 < x {
		u = -1
		goto f
	}
	a9 = 1
	if x < a8 {
		u = a9
		goto f
	}
	if aO < b {
		goto Q
	}
	h = b
R:
	switch bA - 1 {
	case 0:
		goto S
	case 1:
		goto T
	case 2:
		goto U
	case 3:
		goto V
	default:
		l = 0
	}
d:
	be = base.I32_extend8_s(g)
	if be < l {
		goto W
	}
	if l < be {
		u = a9
		goto f
	}
	if t < aP {
		u = -1
		goto f
	}
	u = base.B2i32(aP < t)
f:
	bf = u
X:
	ag = int32(uint32(bf) >> 31)
	goto z
L:
	C = al
	goto i
K:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	C = bz
	goto i
M:
	aQ = 86400000
	aR = l6 + C - aQ
	bB = base.I32_div_u_s(aR, aQ)
	if bB&1 == 0 {
		goto Y
	}
	W = l3
	X = c
	Y = d
	Z = p
Z:
	if uint32(aR) < 86400000 {
		G = W
		g = X
		k = Y
		t = Z
		goto h
	}
	aU = W
	E = X
	aV = Y
	aa = Z
aa:
	ab = 1
	aW = 2
	bE = base.B2i32(b < base.I32_extend8_s(E+ab))
	if b < base.I32_extend8_s(E+ab) {
		goto ab
	}
	F = E + aW
ac:
	bF = base.B2i32(b < base.I32_extend8_s(F))
	if b < base.I32_extend8_s(F) {
		goto ad
	}
	ac = F
ae:
	aX = aU + bE + bF
	aY = aa - 172800000
	aZ = 7
	bG = base.I32_rem_s(base.I32_extend8_s(aV), aZ)
	a0 = 1
	bH = base.I32_rem_s(base.I32_extend8_s(bG+a0), aZ)
	a1 = bH + a0
	if 259199999 < aa {
		aU = aX
		E = ac
		aV = a1
		aa = aY
		goto aa
	}
	G = aX
	g = ac
	k = a1
	t = aY
	goto h
Y:
	aS = 1
	V = c + aS
	bC = base.B2i32(b < base.I32_extend8_s(V))
	if b < base.I32_extend8_s(V) {
		goto af
	}
	aT = V
ag:
	bD = base.I32_rem_s(d, int32(7))
	W = l3 + bC
	X = aT
	Y = bD + 1
	Z = p - 86400000
	goto Z
af:
	aT = aS
	goto ag
ab:
	F = aW
	goto ac
ad:
	ac = ab
	goto ae
O:
	af = ak
	goto P
Q:
	h = aO
	goto R
V:
	bN = base.I32_rem_s(base.I32_extend8_s(k)+(h-D)-base.I32_extend8_s(g)+49, int32(7))
	l = h - bN
	goto d
U:
	bM = base.I32_rem_s(base.I32_extend8_s(g)+(D-(h+base.I32_extend8_s(k)))+49, int32(7))
	l = bM + h
	goto d
T:
	ba = h * 7
	if 0 < h {
		goto ah
	}
	bc = 7
	bd = b + bc
	bL = base.I32_rem_s(bd+base.I32_extend8_s(k)-(D+base.I32_extend8_s(g)), bc)
	l = bd + ba - bL
	goto d
S:
	l = h
	goto d
ah:
	bb = 7
	bK = base.I32_rem_s(base.I32_extend8_s(g)+(D+base.I32_extend8_s(k^-1))+bb, bb)
	l = ba + bK - 6
	goto d
W:
	bf = -1
	goto X
}
func Fn24989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, aw, b, ax, ay, az, aA, aB, aC, h, aD, c, aE, aF, aG, i int32
	var aH, aI, aJ, aK, aL, aM, E, aN, F, G, aO, j, aP, d, aQ, aR int32
	var aS, k, aT, aU, aV, aW, aX, aY, H, aZ, I, J, a0, K, a1, L int32
	var l, N, x, a2, a3, y, z, A, O, P, Q, R, S, T, U, B int32
	var n, V, W, X, Y, Z, g, o, C, p, aa, ab, q, r, D, s int32
	var ac, ad, ae, af, e int32
	var a4, a5, a6, a7, ag int64
	var a8, a9, t, u, ba, ah, ai, aj, ak, al, am, an, bb, bc, v, w float64
	var bd, ao, ap, aq, ar, as, at, au, be, bf, bg, bh, av float64
	_, _ = aO, a0
	f = 0
	aw = m.G0
	b = aw - 208
	m.G0 = b
	ax = *(*int32)(unsafe.Add(a, uint32(l3)))
	if f < ax {
		e = f
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ay != 2 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 65804
	e = f
a:
	m.G0 = b + 208
	return e
j:
	aA = Fn24985(m, l0, l1, l2, l3)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aC {
		e = f
		goto a
	}
	if aA&1 == 0 {
		goto l
	}
	h = b + 200
	aD = m.G0
	c = aD - 32
	m.G0 = c
	aE = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aE {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aF != 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aH == 0 {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if aI != 1 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aJ == 30 {
		goto f
	}
b:
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
c:
	m.G0 = c + 32
	j = b + 192
	aP = m.G0
	d = aP - 32
	m.G0 = d
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aQ {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aR != 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aT == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aU != 1 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aV == 30 {
		goto g
	}
d:
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
e:
	m.G0 = d + 32
	K = *(*int32)(unsafe.Add(a, uint32(b)+196))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if a1 == 0 {
		goto m
	}
	if K == 0 {
		goto n
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ag
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	L = b + 200
	l = 0
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if l < x {
		goto o
	}
	W = l
p:
	if W < N {
		goto q
	}
	X = l
r:
	Y = X
s:
	Z = Y
t:
	e = Z
	goto a
h:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	if az != 2 {
		goto j
	}
	goto i
k:
	return 0
l:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 65804
	e = f
	goto a
f:
	aK = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aK
	a4 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a4
	aL = Fn23607(m, c+16)
	a = m.M
	aM = Fn25967(m, c+8, aL)
	a = m.M
	a5 = *(*int64)(unsafe.Add(a, uint32(aM)))
	*(*int64)(unsafe.Add(a, uint32(c))) = a5
	E = Fn24973(m, l2, c, l3)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aN {
		goto u
	}
	if E == 0 {
		goto v
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if F != 0 {
		goto w
	}
	G = 9355702
x:
	aO = Fn25967(m, h, G)
	a = m.M
	goto c
u:
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	goto c
v:
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	goto c
w:
	G = F
	goto x
g:
	aW = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aW
	a6 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = a6
	aX = Fn23607(m, d+16)
	a = m.M
	aY = Fn25967(m, d+8, aX)
	a = m.M
	a7 = *(*int64)(unsafe.Add(a, uint32(aY)))
	*(*int64)(unsafe.Add(a, uint32(d))) = a7
	H = Fn24973(m, l2, d, l3)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aZ {
		goto y
	}
	if H == 0 {
		goto z
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if I != 0 {
		goto A
	}
	J = 9355702
B:
	a0 = Fn25967(m, j, J)
	a = m.M
	goto e
y:
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	goto e
z:
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	goto e
A:
	J = I
	goto B
C:
	g = b + 96
	Fn24988(m, g, l0, l2, l3)
	a = m.M
	Fn24988(m, b+8, l1, l2, l3)
	a = m.M
	a8 = *(*float64)(unsafe.Add(a, uint32(g)+8))
	a9 = *(*float64)(unsafe.Add(a, uint32(g)))
	o = b + 124
	C = -120
	t = a8
	u = a9
D:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p != 0 {
		goto E
	}
	am = t
	an = u
F:
	ab = C + 8
	if ab != 0 {
		o = o + 4
		C = ab
		t = am
		u = an
		goto D
	}
	q = b + 8
	bb = *(*float64)(unsafe.Add(a, uint32(q)+8))
	bc = *(*float64)(unsafe.Add(a, uint32(q)))
	r = b + 36
	D = -120
	v = bb
	w = bc
G:
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s != 0 {
		goto H
	}
	at = v
	au = w
I:
	ad = D + 8
	if ad != 0 {
		r = r + 4
		D = ad
		v = at
		w = au
		goto G
	}
	be = *(*float64)(unsafe.Add(a, uint32(b)+96))
	bf = *(*float64)(unsafe.Add(a, uint32(b)+104))
	bg = *(*float64)(unsafe.Add(a, uint32(b)+8))
	bh = *(*float64)(unsafe.Add(a, uint32(b)+16))
	av = base.F64_sub(base.F64_div(be, bf), base.F64_div(bg, bh))
	if base.F64_lt(av, float64(0)) != 0 {
		goto J
	}
	ae = 0
K:
	if base.F64_gt(av, float64(0)) != 0 {
		goto L
	}
	af = ae
M:
	e = af
	goto a
m:
	if K == 0 {
		goto C
	}
	e = -1
	goto a
n:
	e = 1
	goto a
o:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)))
	a3 = *(*int32)(unsafe.Add(a, uint32(L)))
	y = N
	z = a2
	A = a3
	O = l
	P = x
N:
	if y == 0 {
		goto O
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	R = base.I32_extend8_s(Q)
	S = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	T = base.I32_extend8_s(S)
	if T < R {
		goto P
	}
	U = O
Q:
	if R < T {
		goto R
	}
	B = U
S:
	if Q != S {
		Y = B
		goto s
	}
	n = 1
	V = P - n
	if V != 0 {
		y = y - n
		z = z + n
		A = A + n
		O = B
		P = V
		goto N
	}
	W = x
	goto p
O:
	Z = 1
	goto t
P:
	U = 1
	goto Q
R:
	B = -1
	goto S
q:
	X = -1
	goto r
E:
	ba = *(*float64)(unsafe.Add(a, uint32(C)+uint32(_consts[164])))
	aa = p >> 31
	ah = Fn27848(m, ba, base.F64_convert_i32_u(p^aa-aa))
	a = m.M
	if p < 0 {
		goto T
	}
	aj = base.F64_mul(ah, u)
	*(*float64)(unsafe.Add(a, uint32(g))) = aj
	ak = t
	al = aj
U:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	am = ak
	an = al
	goto F
T:
	ai = base.F64_mul(ah, t)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = ai
	ak = ai
	al = u
	goto U
H:
	bd = *(*float64)(unsafe.Add(a, uint32(D)+uint32(_consts[164])))
	ac = s >> 31
	ao = Fn27848(m, bd, base.F64_convert_i32_u(s^ac-ac))
	a = m.M
	if s < 0 {
		goto V
	}
	aq = base.F64_mul(ao, w)
	*(*float64)(unsafe.Add(a, uint32(q))) = aq
	ar = v
	as = aq
W:
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	at = ar
	au = as
	goto I
V:
	ap = base.F64_mul(ao, v)
	*(*float64)(unsafe.Add(a, uint32(q)+8)) = ap
	ar = ap
	as = w
	goto W
J:
	ae = -1
	goto K
L:
	af = 1
	goto M
}
func Fn25030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, c, z, A, t, l, B, n, C, u, D, E, F int32
	var G, g, h, H, I, d, v, J, K, L, N, i, O, w, e, P int32
	var f, j, Q, o, p, x, k, y, R, S, T, U, V, W, X int32
	_, _, _ = L, U, W
	q = m.G0
	b = q + -64
	m.G0 = b
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+4)))
	if r&1 != 0 {
		goto h
	}
	s = r & 30
i:
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(s)
	if 2 <= uint32(l1) {
		goto j
	}
	c = Fn25405(m, 360)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if c != 0 {
		goto k
	}
l:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	l = base.I32_extend16_s(t)
	if t&17 != 0 {
		n = 0
		goto c
	}
	if l&2 != 0 {
		n = l2 + 6
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	n = B
c:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l < 0 {
		goto m
	}
	u = l >> 5
n:
	Fn25999(m, c, n, u, l1, l4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < E {
		goto o
	}
	G = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(G)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307284
	g = 0
	if c == g {
		d = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if c != h {
		goto p
	}
q:
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = I
b:
	v = Fn26651(m, b, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if v == 0 {
		goto r
	}
	L = Fn26017(m, c, v, d, 3, l4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if d < -1 {
		goto d
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if i&16 == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = i & 2
	if w != 0 {
		goto s
	}
	e = O
t:
	if d == -1 {
		goto u
	}
	if d < e {
		goto v
	}
	x = e
w:
	k = x
x:
	if k <= 1023 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	y = i | -32
z:
	R = y & 65519
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(R)
d:
	Fn25997(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < T {
		goto e
	}
	U = Fn25029(m, l0, b, l3, l4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
e:
	W = Fn26647(m, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
f:
	m.G0 = b - -64
	return l3
h:
	s = 2
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto f
a:
	return 0
k:
	base.MemoryFill(m, c, int32(0), int32(360))
	A = 257
	*(*uint16)(unsafe.Add(a, uint32(c)+68)) = uint16(A)
	goto l
m:
	u = C
	goto n
o:
	Fn25997(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto f
p:
	if h == 0 {
		d = g
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if H != h {
		d = g
		goto b
	}
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	Fn25997(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto e
s:
	e = 29
	goto t
u:
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if w != 0 {
		goto A
	}
	f = P
B:
	if e <= 0 {
		p = f
		goto g
	}
	j = f
C:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if Q == 0 {
		p = j
		goto g
	}
	o = j + 2
	if uint32(o) < uint32(f+e<<1) {
		j = o
		goto C
	}
	p = o
g:
	k = (p - f) >> 1
	goto x
A:
	f = q + -58
	goto B
v:
	x = d
	goto w
y:
	y = i&31 | k<<5
	goto z
}
func Fn25190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var x, y, z, b, k, A, f, l, B, n, C, g, o, D, p, E int32
	var c, q, e, h, r, F, i, s, G, t, H, j, u, I, v, J int32
	var w, d, K, L, N, O int32
	x = m.G0
	m.G0 = x - 32
	y = m.G0
	if y < 0 {
		goto c
	}
	z = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
	b = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if l4 <= b {
		goto a
	}
	k = l2 + 6
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if f < 0 {
		goto d
	}
	l = f >> 5
e:
	if uint32(b) < uint32(l) {
		goto f
	}
	g = 65535
g:
	o = 1
	D = Fn26047(m, g, o)
	a = m.M
	if int32(uint32(D)>>24)&o == 0 {
		goto a
	}
	p = 1
	E = Fn26047(m, g, p)
	a = m.M
	if int32(uint32(E)>>25)&p == 0 {
		goto a
	}
	if l4 < b {
		goto h
	}
	c = l4
i:
	if c == b+1 {
		goto j
	}
	q = 1
	e = q
	h = b<<(uint(q)%32) + 2
k:
	r = e + b
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	i = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if i < 0 {
		goto l
	}
	s = i >> 5
m:
	if uint32(r) < uint32(s) {
		goto n
	}
	j = 65535
o:
	if e == 0 {
		goto p
	}
q:
	v = 1
	J = Fn26047(m, j, v)
	a = m.M
	if int32(uint32(J)>>25)&v == 0 {
		d = r
		goto b
	}
	w = e + 1
	if b-c+w != 0 {
		e = w
		h = h + 2
		goto k
	}
	d = c
b:
	if d == b {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = d
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	m.T0[L].(func(*base.Module, int32, int32, int32, int32))(m, l2, b, d, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto r
	}
a:
	O = m.G0
	m.G0 = O + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	l = A
	goto e
f:
	B = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if f&2 != 0 {
		goto s
	}
	n = B
t:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1+n))))
	g = C
	goto g
s:
	n = k
	goto t
h:
	c = b
	goto i
j:
	d = c
	goto b
l:
	s = F
	goto m
n:
	G = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if i&2 != 0 {
		goto u
	}
	t = G
v:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(t+h))))
	j = H
	goto o
u:
	t = k
	goto v
p:
	u = 1
	I = Fn26047(m, j, u)
	a = m.M
	if int32(uint32(I)>>24)&u == 0 {
		goto a
	}
	goto q
r:
	return
}
func Fn25484(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var T, b, e, aE, aF, aG, aH, aI, f, U, aJ, V, g, W, A, aK int32
	var aL, s, aM, X, B, aN, aO, h, t, Y, C, Z, aP, aa, aQ, aR int32
	var ab, ac, ad, ae, aS, aT, af, aU, aV, aW, aX, ag, D, ah, ai, aY int32
	var i, aj, aZ, ak, j, al, E, a0, a1, u, a2, am, F, a3, a4, k int32
	var v, an, G, ao, a5, ap, a6, a7, aq, ar, H, c, a8, a9, l, I int32
	var ba, as, n, at, J, bb, bc, w, bd, K, be, bf, o, x, au, L int32
	var av, bg, aw, bh, bi, ax, N, p, d, O, bj, ay, q, az, P, bk int32
	var bl, y, bm, Q, bn, bo, r, z, aA, R, aB, bp, aC, bq, br, aD int32
	var S int32
	T = 0
	b = m.G0
	e = b + -64
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = l1
	aE = *(*int32)(unsafe.Add(a, uint32(l4)))
	if T < aE {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l2)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+44))
	m.T0[aG].(func(*base.Module, int32, int32, int32))(m, b+-28, l2, l4)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aI {
		goto a
	}
	f = b + -28
	U = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aJ <= U {
		ac = U
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if V != 0 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	X = 0
	B = *(*int32)(unsafe.Add(a, uint32(aM+X)))
	if X <= B {
		goto l
	}
	aO = *(*int32)(unsafe.Add(a, uint32(s)+12))
	h = s
	t = aO + B&2147483647
c:
	*(*int32)(unsafe.Add(a, uint32(b+-4))) = t
	Y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if Y != 0 {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+0)))
	ab = aR
n:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = ab
	ac = 1
j:
	if ac == 0 {
		goto a
	}
	ad = T
o:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+60))
	aS = Fn27948(m, ae, 8548905)
	a = m.M
	if aS != 0 {
		goto p
	}
	af = 0
q:
	aU = *(*int32)(unsafe.Add(a, uint32(l2)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+44))
	m.T0[aV].(func(*base.Module, int32, int32, int32))(m, b+-52, l2, l4)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aX {
		goto a
	}
	ag = 2
	D = af << (uint(ag) % 32)
	ah = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[165]))) = ah
	ai = Fn25405(m, ah<<(uint(ag)%32))
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[166]))) = ai
	if ai == 0 {
		goto r
	}
	i = b + -52
	aj = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aZ <= aj {
		ar = aj
		goto s
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if ak != 0 {
		goto t
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	am = 0
	F = *(*int32)(unsafe.Add(a, uint32(a2+am)))
	if am <= F {
		goto u
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	k = u
	v = a4 + F&2147483647
d:
	*(*int32)(unsafe.Add(a, uint32(b+-4))) = v
	an = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if an != 0 {
		goto v
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+0)))
	aq = a7
w:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aq
	ar = 1
s:
	if ar == 0 {
		goto g
	}
	H = 0
	c = 1
x:
	a8 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[166])))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+60))
	*(*int32)(unsafe.Add(a, uint32(a8+H))) = a9
	l = b + -52
	I = 0
	if c < I {
		N = I
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if ba <= c {
		N = I
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if as != 0 {
		goto y
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(l)+4))
	K = *(*int32)(unsafe.Add(a, uint32(bd+c<<2)))
	if 0 <= K {
		goto z
	}
	bf = *(*int32)(unsafe.Add(a, uint32(w)+12))
	o = w
	x = bf + K&2147483647
e:
	*(*int32)(unsafe.Add(a, uint32(b+-4))) = x
	au = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if au != 0 {
		goto A
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(bh+c<<2)))
	ax = bi
B:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = ax
	N = 1
h:
	if N != 0 {
		H = H + 4
		c = c + 1
		goto x
	}
g:
	p = b + -28
	d = ad + 1
	O = 0
	if d < O {
		S = O
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if bj <= d {
		S = O
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if ay != 0 {
		goto C
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(bm+d<<2)))
	if 0 <= Q {
		goto D
	}
	bo = *(*int32)(unsafe.Add(a, uint32(y)+12))
	r = y
	z = bo + Q&2147483647
f:
	*(*int32)(unsafe.Add(a, uint32(b+-4))) = z
	aA = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if aA != 0 {
		goto E
	}
	bq = *(*int32)(unsafe.Add(a, uint32(p)+12))
	br = *(*int32)(unsafe.Add(a, uint32(bq+d<<2)))
	aD = br
F:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aD
	S = 1
i:
	if S != 0 {
		ad = d
		goto o
	}
a:
	m.G0 = e - -64
	return
b:
	return
k:
	g = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	W = *(*int32)(unsafe.Add(a, uint32(g)+20))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(V+0))))
	if !(A < W) {
		aL = *(*int32)(unsafe.Add(a, uint32(g)+12))
		h = g
		t = aL + A - W
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = g
	t = aK + A
	goto c
l:
	aN = *(*int32)(unsafe.Add(a, uint32(s)+4))
	h = s
	t = aN + B
	goto c
m:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(Y+0))))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if Z <= C {
		goto G
	}
	aa = C
H:
	ab = aa | 1610612736
	goto n
G:
	aP = *(*int32)(unsafe.Add(a, uint32(h)+28))
	aa = aP + (C - Z)
	goto H
r:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto a
p:
	aT = Fn27948(m, ae, 8548854)
	a = m.M
	if aT != 0 {
		goto g
	}
	af = 1
	goto q
t:
	j = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	al = *(*int32)(unsafe.Add(a, uint32(j)+20))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(ak+0))))
	if !(E < al) {
		a1 = *(*int32)(unsafe.Add(a, uint32(j)+12))
		k = j
		v = a1 + E - al
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = j
	v = a0 + E
	goto d
u:
	a3 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	k = u
	v = a3 + F
	goto d
v:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(an+0))))
	ao = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if ao <= G {
		goto I
	}
	ap = G
J:
	aq = ap | 1610612736
	goto w
I:
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+28))
	ap = a5 + (G - ao)
	goto J
y:
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	at = *(*int32)(unsafe.Add(a, uint32(n)+20))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(as+c<<1))))
	if !(J < at) {
		bc = *(*int32)(unsafe.Add(a, uint32(n)+12))
		o = n
		x = bc + J - at
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = n
	x = bb + J
	goto e
z:
	be = *(*int32)(unsafe.Add(a, uint32(w)+4))
	o = w
	x = be + K
	goto e
A:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(au+c<<1))))
	av = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if av <= L {
		goto K
	}
	aw = L
L:
	ax = aw | 1610612736
	goto B
K:
	bg = *(*int32)(unsafe.Add(a, uint32(o)+28))
	aw = bg + (L - av)
	goto L
C:
	q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	az = *(*int32)(unsafe.Add(a, uint32(q)+20))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(ay+d<<1))))
	if !(P < az) {
		bl = *(*int32)(unsafe.Add(a, uint32(q)+12))
		r = q
		z = bl + P - az
		goto f
	}
	bk = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = q
	z = bk + P
	goto f
D:
	bn = *(*int32)(unsafe.Add(a, uint32(y)+4))
	r = y
	z = bn + Q
	goto f
E:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(aA+d<<1))))
	aB = *(*int32)(unsafe.Add(a, uint32(r)+32))
	if aB <= R {
		goto M
	}
	aC = R
N:
	aD = aC | 1610612736
	goto F
M:
	bp = *(*int32)(unsafe.Add(a, uint32(r)+28))
	aC = bp + (R - aB)
	goto N
}
func Fn25504(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, p, g, h, q, i, j, r, s, t, u, v, w, x, y int32
	var z, A, d, B, C, D, E, F, k, l, n, e, G, H, I, J int32
	var K, L, N, O, P, Q, R, S, o, T, U, V, W, X, Y, Z int32
	var c int32
	_, _, _, _, _ = u, L, P, U, W
	f = m.G0
	b = f + -64
	m.G0 = b
	p = Fn27948(m, 8454269, l1)
	a = m.M
	if p != 0 {
		goto h
	}
i:
	j = Fn26638(m, b, l1, -1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn26655(m, l2, j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = Fn26647(m, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = s
c:
	m.G0 = b - -64
	return c
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	if w != 513 {
		goto d
	}
	Fn25495(m, l0+44, 8448330, 0, l1, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if y&1 != 0 {
		goto d
	}
	z = Fn25499(m, l0, 0, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = z
	goto c
h:
	g = 95
	h = Fn27947(m, l1, g)
	a = m.M
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if q == g {
		goto k
	}
	i = 0
l:
	if i == 0 {
		goto j
	}
	goto i
k:
	i = h
	goto l
a:
	return 0
d:
	d = l0 + 44
	Fn25495(m, d, 8551376, 0, l1, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if C&1 == 0 {
		goto b
	}
	Fn25539(m, b, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	switch E {
	case 0:
		n = 9355702
		goto e
	case 1:
		goto m
	case 2:
		goto n
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Y = Fn25499(m, l0, 0, l2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	c = Y
	goto c
f:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	if G != 513 {
		goto g
	}
	Fn25495(m, d, 8448330, 0, e, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if I&1 != 0 {
		goto g
	}
	J = Fn25499(m, l0, 0, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn25523(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	c = J
	goto c
e:
	e = n
	goto f
m:
	n = f + -45
	goto e
n:
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	k = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if k != 0 {
		goto o
	}
	l = 9355702
p:
	e = l
	goto f
o:
	l = k
	goto p
g:
	Fn25495(m, d, 8551376, 0, e, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn25523(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if R&1 == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if S != 768 {
		goto b
	}
	o = Fn26638(m, b, l1, -1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn26641(m, l2, o, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn26647(m, o)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn25511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var R, b, S, T, U, V, f, y, W, z, g, A, q, X, Y, l int32
	var Z, B, r, aa, ab, h, n, C, s, D, ac, E, ad, ae, F, G int32
	var c, d, af, ag, ah, ai, aj, ak, e, al, am, an, ao, ap, aq, H int32
	var ar, I, as, J, i, t, at, K, j, L, u, au, av, o, aw, v int32
	var ax, ay, k, p, N, w, O, az, P, aA, aB, Q, x int32
	R = m.G0
	b = R - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+44))
	m.T0[T].(func(*base.Module, int32, int32, int32))(m, b+4, l2, l4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < V {
		goto b
	}
	f = b + 4
	y = 0
	W = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if W <= y {
		G = y
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	B = 0
	r = *(*int32)(unsafe.Add(a, uint32(Z+B)))
	if B <= r {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)+12))
	h = l
	n = ab + r&2147483647
c:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = n
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if C != 0 {
		goto k
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+0)))
	F = ae
l:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = F
	G = 1
h:
	if G == 0 {
		goto b
	}
	c = 1
m:
	d = *(*int32)(unsafe.Add(a, uint32(b)+28))
	af = Fn27948(m, d, 8410788)
	a = m.M
	if af == 0 {
		e = 4
		goto a
	}
	ag = Fn27948(m, d, 8783687)
	a = m.M
	if ag == 0 {
		goto n
	}
	ah = Fn27948(m, d, 8551366)
	a = m.M
	if ah == 0 {
		goto o
	}
	ai = Fn27948(m, d, 8453634)
	a = m.M
	if ai == 0 {
		goto p
	}
	aj = Fn27948(m, d, 8395508)
	a = m.M
	if aj == 0 {
		goto q
	}
	ak = Fn27948(m, d, 8470609)
	a = m.M
	if ak != 0 {
		goto d
	}
	e = 3
a:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	al = *(*int32)(unsafe.Add(a, uint32(l2)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+32))
	an = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, l2, b, l4)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ap {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if aq < 2 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(H)+328))
	if ar != 259 {
		goto r
	}
	I = 0
s:
	as = *(*int32)(unsafe.Add(a, uint32(an+I)))
	if as == 0 {
		goto d
	}
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(e+H)+600)) = uint8(J)
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(J)
d:
	i = b + 4
	t = 0
	if c < t {
		x = t
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if at <= c {
		x = t
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if K != 0 {
		goto t
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	v = *(*int32)(unsafe.Add(a, uint32(aw+c<<2)))
	if 0 <= v {
		goto u
	}
	ay = *(*int32)(unsafe.Add(a, uint32(o)+12))
	k = o
	p = ay + v&2147483647
e:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = p
	N = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if N != 0 {
		goto v
	}
	aA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+c<<2)))
	Q = aB
w:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = Q
	x = 1
g:
	if x != 0 {
		c = c + 1
		goto m
	}
b:
	m.G0 = b + 32
	return
f:
	return
i:
	g = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	A = *(*int32)(unsafe.Add(a, uint32(g)+20))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(z+0))))
	if !(q < A) {
		Y = *(*int32)(unsafe.Add(a, uint32(g)+12))
		h = g
		n = Y + q - A
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = g
	n = X + q
	goto c
j:
	aa = *(*int32)(unsafe.Add(a, uint32(l)+4))
	h = l
	n = aa + r
	goto c
k:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(C+0))))
	D = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if D <= s {
		goto x
	}
	E = s
y:
	F = E | 1610612736
	goto l
x:
	ac = *(*int32)(unsafe.Add(a, uint32(h)+28))
	E = ac + (s - D)
	goto y
n:
	e = 5
	goto a
o:
	e = 0
	goto a
p:
	e = 1
	goto a
q:
	e = 2
	goto a
r:
	I = 4
	goto s
t:
	j = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	L = *(*int32)(unsafe.Add(a, uint32(j)+20))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(K+c<<1))))
	if !(u < L) {
		av = *(*int32)(unsafe.Add(a, uint32(j)+12))
		k = j
		p = av + u - L
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = j
	p = au + u
	goto e
u:
	ax = *(*int32)(unsafe.Add(a, uint32(o)+4))
	k = o
	p = ax + v
	goto e
v:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(N+c<<1))))
	O = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if O <= w {
		goto z
	}
	P = w
A:
	Q = P | 1610612736
	goto w
z:
	az = *(*int32)(unsafe.Add(a, uint32(k)+28))
	P = az + (w - O)
	goto A
}
func Fn25609(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, A, B, k, C, l, D, n, g, E, h, o, p, F, q, G int32
	var H, r, I, i, J, j, K, s, L, t, f, u, d, N, e, O int32
	var v, P, Q, w, R, S, x, T, U, y, V, W, z, b int32
	c = 0
	if l0 == l1 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if A != B {
		b = c
		goto a
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if k&1 != 0 {
		goto c
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+12)))
	if l&1 != 0 {
		b = c
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = base.I32_extend16_s(k)
	if n < 0 {
		goto d
	}
	g = n >> 5
e:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = base.I32_extend16_s(l)
	if h < 0 {
		goto f
	}
	o = h >> 5
g:
	if g != o {
		b = c
		goto a
	}
	p = l0 + 8
	F = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if h&2 != 0 {
		goto h
	}
	q = F
i:
	G = *(*int32)(unsafe.Add(a, uint32(p)+16))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	if H&2 != 0 {
		goto j
	}
	r = G
k:
	I = Fn27942(m, r, q, g<<1)
	a = m.M
	if base.B2i32(I == 0) == 0 {
		b = c
		goto a
	}
l:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if i != J {
		b = c
		goto a
	}
	j = 1
	if i <= 0 {
		b = j
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	s = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	t = *(*int32)(unsafe.Add(a, uint32(L)))
	if s == t {
		b = j
		goto a
	}
	f = 0
	u = i
m:
	d = f + s
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	e = f + t
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if N != O {
		goto n
	}
	v = 4
	P = *(*int32)(unsafe.Add(a, uint32(d+v)))
	Q = *(*int32)(unsafe.Add(a, uint32(e+v)))
	if P != Q {
		goto o
	}
	w = 8
	R = int32(*(*uint16)(unsafe.Add(a, uint32(d+w))))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(e+w))))
	if R != S {
		goto p
	}
	x = 10
	T = int32(*(*uint16)(unsafe.Add(a, uint32(d+x))))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(e+x))))
	if T != U {
		goto q
	}
	y = 12
	V = *(*int32)(unsafe.Add(a, uint32(d+y)))
	W = *(*int32)(unsafe.Add(a, uint32(e+y)))
	if V != W {
		goto r
	}
	z = u - 1
	if z != 0 {
		f = f + 16
		u = z
		goto m
	}
	b = j
a:
	return b
b:
	return 1
c:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+12)))
	if C&1 != 0 {
		goto l
	}
	b = c
	goto a
d:
	g = D
	goto e
f:
	o = E
	goto g
h:
	q = l1 + 14
	goto i
j:
	r = l0 + 14
	goto k
n:
	return 0
o:
	return 0
p:
	return 0
q:
	return 0
r:
	return 0
}
func Fn25956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var x, f, y, g, i, d, b, h, e, j, z, k, l, n, A, o int32
	var p, B, C, D, q, r, s, E, t, u, F, G, v, w, H, I int32
	var c int32
	_, _, _ = B, F, H
	x = m.G0
	f = x - 16
	m.G0 = f
	y = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < y {
		goto b
	}
	if l1 < 2 {
		goto b
	}
	g = 1
e:
	i = 1
	d = g + i
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0+g<<(uint(i)%32)))))
	if uint32(b) <= 255 {
		goto f
	}
	v = l0 + d<<1
	w = b - 256
	H = Fn26628(m, l3, v, 0, w)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v
	c = w + d
a:
	if c < l1 {
		g = c
		goto e
	}
b:
	m.G0 = f + 16
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 1
	goto b
d:
	goto g
f:
	h = b << 2
	e = *(*int32)(unsafe.Add(a, uint32(l2+h)))
	if e == 0 {
		goto d
	}
	if l3 == e {
		goto h
	}
	if b < 0 {
		goto i
	}
j:
	s = 0
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	t = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if t < s {
		goto k
	}
	u = t >> 5
l:
	F = Fn26686(m, l3, e, s, u)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	c = d
	goto a
h:
	if l5 != 0 {
		goto d
	}
	if d == 2 {
		goto m
	}
	if b < 0 {
		goto n
	}
o:
	n = 0
	A = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	o = int32(*(*int16)(unsafe.Add(a, uint32(l4)+4)))
	if o < n {
		goto p
	}
	p = o >> 5
q:
	B = Fn26686(m, l3, l4, n, p)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	c = d
	goto a
m:
	if 0 <= b {
		c = 2
		goto a
	}
	j = 2
	*(*int32)(unsafe.Add(a, uint32(b<<(uint(j)%32)))) = 0
	c = j
	goto a
n:
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	k = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if k < 0 {
		goto r
	}
	l = k >> 5
s:
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	goto o
r:
	l = z
	goto s
p:
	p = A
	goto q
c:
	return
i:
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	q = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if q < 0 {
		goto t
	}
	r = q >> 5
u:
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	goto j
t:
	r = D
	goto u
k:
	u = E
	goto l
}
func Fn26318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, f, g, K, o, h, e, i, j, c, s, t, u, L, v, k int32
	var d, w, N, O, x, y, P, z, p, b, Q, R, S, T, U, l int32
	var V, A, W, B, C, q, D, E, X, r, F, G, Y, H, Z, I int32
	var aa, n int32
	_ = K
	J = m.G0
	f = J - 16
	m.G0 = f
	g = l3 - l2
	K = base.B2i32(g < 8)
	if g < 8 {
		goto e
	}
	o = 7
f:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
	if g < 8 {
		goto g
	}
	h = l3 - 7
h:
	e = f + 12
	if l1&192 != 128 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if i <= 0 {
		goto a
	}
	j = i - 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(h+j))))
	if uint32((c+62)&255) <= 50 {
		goto i
	}
	if j <= 0 {
		goto a
	}
	if -65 < base.I32_extend8_s(c) {
		goto a
	}
	v = l1 & 63
	k = i - 2
	d = int32(*(*uint8)(unsafe.Add(a, uint32(h+k))))
	if uint32((d+32)&255) <= 20 {
		goto j
	}
	if k <= 0 {
		goto a
	}
	if -65 < base.I32_extend8_s(d) {
		goto a
	}
	x = i - 3
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h+x))))
	if 4 < uint32((y+16)&255) {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>4))+uint32(_consts[167]))))
	z = y & 7
	if int32(uint32(P)>>(uint(z)%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	p = d<<12&258048 | z<<18 | (c<<6&4032 | v)
d:
	b = p
b:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(b) <= 65535 {
		goto k
	}
	if uint32(b) <= 1114111 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = aa - 1
c:
	m.G0 = f + 16
	return o - Q | n<<3
e:
	o = g
	goto f
g:
	h = l2
	goto h
m:
	p = -1
	goto d
a:
	goto m
i:
	if uint32(c) <= 223 {
		goto n
	}
	if uint32(c) <= 239 {
		goto o
	}
	t = c & 7
	u = int32(uint32(l1)>>4)&11 + 24328617
p:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if int32(uint32(L)>>(uint(t)%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	b = -1
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	b = l1&63 | c<<6 - 12288
	goto b
o:
	s = 5
	t = int32(uint32(l1)>>(uint(s)%32)) & s
	u = c&15 + 9209741
	goto p
j:
	if uint32(d) <= 239 {
		goto q
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>4))+uint32(_consts[167]))))
	if int32(uint32(O)>>(uint(d&7)%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	b = -1
	goto b
q:
	w = d & 15
	N = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[168]))))
	if int32(uint32(N)>>(uint(int32(uint32(c)>>5))%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	p = c<<6&4032 | w<<12 | v
	goto d
k:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(R+int32(uint32(b)>>5)&134217726))))
	n = S + b&63
	goto c
l:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if T <= b {
		goto r
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if V != 0 {
		goto s
	}
	A = 2040
t:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(l+int32(uint32(b)>>13)&524286+A))))
	B = int32(*(*int16)(unsafe.Add(a, uint32(l+int32(uint32(b)>>8)&62+W<<1))))
	C = B & 65535
	q = int32(uint32(b) >> 4)
	D = q & 31
	if 0 <= B {
		goto u
	}
	r = 1
	F = 2
	G = l + C&32767<<(uint(r)%32) + q&24<<(uint(r)%32) + int32(uint32(D)>>(uint(F)%32))&6
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	H = q & 7 << (uint(r) % 32)
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(G+H)+2)))
	I = Y<<(uint(H+F)%32)&196608 | Z
v:
	n = I + b&15
	goto c
r:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = U - 2
	goto c
s:
	A = 128
	goto t
u:
	E = 1
	X = int32(*(*uint16)(unsafe.Add(a, uint32(l+D<<(uint(E)%32)+C<<(uint(E)%32)))))
	I = X
	goto v
}
func Fn26344(m *base.Module) int32 {
	a := m.M
	var b, x, c, d, y, e, f, z, g, h, A, i, j, B, k, l int32
	var C, n, o, D, p, q, E, r, s, F, t, u, G, v, w, H int32
	b = *(*int32)(unsafe.Add(a, _consts[169]))
	if b != 0 {
		goto c
	}
d:
	c = 0
	*(*int32)(unsafe.Add(a, _consts[170])) = c
	d = *(*int32)(unsafe.Add(a, _consts[171]))
	if d == c {
		goto a
	}
	Fn26356(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	e = 0
	*(*int32)(unsafe.Add(a, _consts[171])) = e
	f = *(*int32)(unsafe.Add(a, _consts[173]))
	if f == e {
		goto a
	}
	Fn26356(m, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	g = 0
	*(*int32)(unsafe.Add(a, _consts[173])) = g
	h = *(*int32)(unsafe.Add(a, _consts[174]))
	if h == g {
		goto a
	}
	Fn26356(m, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	i = 0
	*(*int32)(unsafe.Add(a, _consts[174])) = i
	j = *(*int32)(unsafe.Add(a, _consts[175]))
	if j == i {
		goto a
	}
	Fn26356(m, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	k = 0
	*(*int32)(unsafe.Add(a, _consts[175])) = k
	l = *(*int32)(unsafe.Add(a, _consts[176]))
	if l == k {
		goto a
	}
	Fn26356(m, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	n = 0
	*(*int32)(unsafe.Add(a, _consts[176])) = n
	o = *(*int32)(unsafe.Add(a, _consts[177]))
	if o == n {
		goto a
	}
	Fn26356(m, o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	p = 0
	*(*int32)(unsafe.Add(a, _consts[177])) = p
	q = *(*int32)(unsafe.Add(a, _consts[178]))
	if q == p {
		goto a
	}
	Fn26356(m, q)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	r = 0
	*(*int32)(unsafe.Add(a, _consts[178])) = r
	s = *(*int32)(unsafe.Add(a, _consts[179]))
	if s == r {
		goto a
	}
	Fn26356(m, s)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	t = 0
	*(*int32)(unsafe.Add(a, _consts[179])) = t
	u = *(*int32)(unsafe.Add(a, _consts[180]))
	if u == t {
		goto a
	}
	Fn26356(m, u)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	v = 0
	*(*int32)(unsafe.Add(a, _consts[180])) = v
	w = *(*int32)(unsafe.Add(a, _consts[181]))
	if w == v {
		goto a
	}
	Fn26356(m, w)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[181])) = 0
a:
	*(*int32)(unsafe.Add(a, _consts[172])) = 0
	return 1
c:
	Fn26371(m, b)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		*(*int32)(unsafe.Add(a, _consts[169])) = 0
		goto d
	}
b:
	return 0
}
func Fn27073(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, w, p, aF, Q, aG, d, x, e, k, R, S, aH, T, h, aI int32
	var U, y, aJ, V, q, aK, aL, l, c, aM, W, X, Y, z, Z, aa int32
	var ab, A, ac, B, ad, C, ae, af, f, i, r, ag, ah, ai, D, aj int32
	var ak, E, s, al, F, t, u, G, am, an, ao, ap, H, I, aq, ar int32
	var n, as, v, o, at, J, j, K, aN, L, au, aO, av, aw, aP, ax int32
	var N, ay, aQ, az, aA, aR, aS, aB, aC, aD, aT, O, P, aU, aV int32
	var g, aW, aX, aE int64
	b = Fn27977(m, 160)
	a = m.M
	if b == 0 {
		goto h
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+133)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 687194767360
	p = b + 100
	if l0 != 0 {
		goto i
	}
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = aE
j:
	return b
h:
	return 0
i:
	aW = *(*int64)(unsafe.Add(a, uint32(l0)+236))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l0)+228))
	*(*int64)(unsafe.Add(a, uint32(p))) = aX
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+584))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aF
	if int32(1)<<(uint(l1)%32)&4895 != 0 {
		goto k
	}
	Q = 0
l:
	if Q == 0 {
		goto m
	}
n:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if I <= 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	ar = b + 156
	n = 0
	if aq == n {
		O = n
		goto e
	}
	as = I * 20
	v = Fn27977(m, as)
	a = m.M
	if v == 0 {
		O = n
		goto e
	}
	o = n
	at = as
	J = n
o:
	j = o + v
	K = aq + o
	aN = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aN
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(j+16))) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(j+12))) = L
	au = 8
	aO = *(*int32)(unsafe.Add(a, uint32(K+au)))
	*(*int32)(unsafe.Add(a, uint32(j+au))) = aO
	av = 4
	aw = K + av
	aP = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = Fn27951(m, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+av))) = ax
	if ax == L {
		goto p
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aw)))
	aS = Fn27955(m, aR)
	a = m.M
	aB = 1
	aC = aS + at + aB
	aD = J + aB
	if I != aD {
		o = o + 20
		at = aC
		J = aD
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = aT + aC
	O = v
e:
	P = O
q:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = P
	if P == 0 {
		goto r
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aV
	return b
k:
	Q = base.B2i32(uint32(l1) <= 12)
	goto l
m:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+732))
	if aG == 0 {
		H = 9301590
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+724))
	x = Fn27955(m, d)
	a = m.M
	e = x + 1
	k = 0
	if b == k {
		l = k
		goto b
	}
	if e == 0 {
		goto s
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if uint32(e) <= uint32(R) {
		goto t
	}
	if 1024 <= uint32(e) {
		goto u
	}
	q = Fn27977(m, 2048)
	a = m.M
	if q == 0 {
		l = k
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = q
	*(*int32)(unsafe.Add(a, uint32(q))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aL + 2048
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 2044 - e
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = x + 5
	l = 4 + q
b:
	c = l
c:
	if c == 0 {
		H = 9301590
		goto f
	}
	if (d^c)&3 != 0 {
		goto v
	}
	if d&3 == 0 {
		f = d
		i = c
		goto d
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(W)
	if W == 0 {
		goto a
	}
	X = 1
	Y = c + X
	z = d + X
	if z&3 == 0 {
		goto w
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(Z)
	if Z == 0 {
		goto a
	}
	aa = 2
	ab = c + aa
	A = d + aa
	if A&3 == 0 {
		goto x
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(ac)
	if ac == 0 {
		goto a
	}
	B = 3
	ad = c + B
	C = d + B
	if C&B == 0 {
		goto y
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(ae)
	if ae == 0 {
		goto a
	}
	af = 4
	f = d + af
	i = c + af
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	ag = -2139062144
	if (16843008-r|r)&ag != ag {
		F = f
		t = r
		u = i
		goto g
	}
	ah = f
	ai = r
	D = i
z:
	*(*int32)(unsafe.Add(a, uint32(D))) = ai
	aj = 4
	ak = D + aj
	E = ah + aj
	s = *(*int32)(unsafe.Add(a, uint32(E)))
	al = -2139062144
	if (16843008-s|s)&al == al {
		ah = E
		ai = s
		D = ak
		goto z
	}
	F = E
	t = s
	u = ak
g:
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(t)
	if t&255 == 0 {
		goto a
	}
	G = F + 1
	am = u
A:
	an = 1
	ao = am + an
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(ap)
	if ap != 0 {
		G = G + an
		am = ao
		goto A
	}
a:
	H = c
f:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = H
	goto n
s:
	c = b + 140
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = R - e
	S = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = S + e
	aH = *(*int32)(unsafe.Add(a, uint32(b)+144))
	c = S + aH
	goto c
u:
	if 4294967287 < uint32(e) {
		l = k
		goto b
	}
	T = x + 9
	h = Fn27977(m, T)
	a = m.M
	if h == 0 {
		l = k
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aI + T
	U = h + 8
	y = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if y == 0 {
		V = 0
		*(*int32)(unsafe.Add(a, uint32(b)+152)) = V
		*(*int32)(unsafe.Add(a, uint32(b)+144)) = h
		*(*int32)(unsafe.Add(a, uint32(h))) = V
		c = U
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aJ
	*(*int32)(unsafe.Add(a, uint32(y))) = h
	c = U
	goto c
v:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	F = d
	t = aM
	u = c
	goto g
w:
	f = z
	i = Y
	goto d
x:
	f = A
	i = ab
	goto d
y:
	f = C
	i = ad
	goto d
p:
	if o != 0 {
		goto B
	}
C:
	Fn27978(m, v)
	a = m.M
	P = 0
	goto q
B:
	N = j - 16
	ay = J + 1
D:
	aQ = *(*int32)(unsafe.Add(a, uint32(N)))
	Fn27978(m, aQ)
	a = m.M
	az = 1
	aA = ay - az
	if az < aA {
		N = N - 20
		ay = aA
		goto D
	}
	goto C
r:
	Fn27076(m, b)
	a = m.M
	aU = m.ExcPending
	if aU == 0 {
		return 0
	}
	return 0
}
func Fn27160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	a := m.M
	var O, b, s, l, P, Q, R, n, t, u, S, v, o, T, e, U int32
	var V, f, p, g, i, j, w, x, y, h, k, z, A, B, W, C int32
	var X, q, r, D, Y, E, F, Z, c, G, aa, ab, ac, d int32
	var H, I, J, K, ad, ae, L, af, N int64
	_ = U
	O = m.G0
	b = O - 288
	m.G0 = b
	if l0 == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+512))
	if s != -1 {
		n = s
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if l == -1 {
		goto i
	}
	if l1 == 0 {
		n = l
		goto b
	}
	Q = Fn27178(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	if Q == 0 {
		n = l
		goto b
	}
	d = 1
a:
	m.G0 = b + 288
	return d
h:
	d = -1
	goto a
b:
	if l1 != 0 {
		goto j
	}
	t = 4098
k:
	if l2 != 0 {
		goto l
	}
	u = 4097
m:
	H = l3 + 1
n:
	if l1|l2 == 0 {
		goto o
	}
	S = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+286)) = uint16(S)
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = n
	*(*uint16)(unsafe.Add(a, uint32(b)+284)) = uint16(u)
	if uint64(H) <= 1 {
		goto p
	}
	v = 16
	o = b + v
	T = m.G0
	e = T - v
	m.G0 = e
	if o != 0 {
		goto q
	}
r:
	m.G0 = e + 16
	ad = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+16))
	L = ad + ae*1000000
	if l3 <= L {
		f = 0
		goto d
	}
	af = base.I64_div_s(l3-L, int64(1000))
	f = base.I32_wrap_i64(af)
d:
	p = b + 280
	g = 1
	i = p
	j = 1
s:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if 0 <= w {
		goto t
	}
	if uint32(j) < uint32(g) {
		goto e
	}
u:
	Z = Fn12024(m, p, g, f)
	a = m.M
	c = Z
f:
	G = *(*int32)(unsafe.Add(a, _consts[50]))
	if base.B2i32(c < 0)&base.B2i32(G == 27) != 0 {
		goto n
	}
	if 0 <= c {
		d = c
		goto a
	}
	aa = Fn27317(m, G, b+16, 256)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(b))) = 8489545
	Fn27161(m, l0, 8576092, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	d = c
	goto a
i:
	Fn27161(m, l0, 8484414, 0)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		d = -1
		goto a
	}
c:
	return 0
j:
	t = 4099
	goto k
l:
	u = t
	goto m
o:
	d = 0
	goto a
p:
	if base.I32_wrap_i64(H)-1 != 0 {
		f = -1
		goto d
	}
	f = 0
	goto d
q:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	U = Fn27713(m, 0, 1000, e+8)
	a = m.M
	I = *(*int64)(unsafe.Add(a, uint32(e)+8))
	J = 1000000000
	K = base.I64_div_u_s(I, J)
	*(*int64)(unsafe.Add(a, uint32(o))) = K
	V = base.I32_div_u_s(base.I32_wrap_i64(I-K*J), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = base.I64_extend_i32_u(V)
	goto r
e:
	i = i + 8
	j = j + 1
	goto s
g:
	if x == y {
		goto u
	}
	h = Fn27977(m, 8)
	a = m.M
	if h != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = 48
	c = -1
	goto f
t:
	x = Fn12031(m, w)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(g) <= uint32(j) {
		goto g
	}
	if x != y {
		goto g
	}
	goto e
v:
	k = 0
	z = g
w:
	A = k + h
	N = *(*int64)(unsafe.Add(a, uint32(p+k)))
	*(*int64)(unsafe.Add(a, uint32(A))) = N
	B = base.I32_wrap_i64(N)
	if 0 <= B {
		goto x
	}
y:
	C = z - 1
	if C != 0 {
		k = k + 8
		z = C
		goto w
	}
	X = Fn12024(m, h, g, f)
	a = m.M
	q = h + 6
	r = b + 286
	D = 1
z:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(Y)
	E = 8
	F = D - 1
	if F != 0 {
		q = q + E
		r = r + E
		D = F
		goto z
	}
	Fn27978(m, h)
	a = m.M
	c = X
	goto f
x:
	W = Fn12031(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A))) = W
	goto y
}
func Fn27575(m *base.Module, l0 int32, l1 int64, l2 int64) int32 {
	a := m.M
	var P, d, k, v, l, n, c, w, Q, x, y, z, R, A, S, T int32
	var U, V, W, X, o, Y, Z, B, C, D, E, F, G, H, aa, p int32
	var q, I, r, s, ab, h, j, ac, J, ad, ae, t, K, b, f, af int32
	var ag, u, e, L, ah, N, i, O int32
	var ai, g, aj int64
	P = m.G0
	d = P - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = l2
	k = d + 4
	v = l0 + 8
	l = m.G0
	n = l + -64
	m.G0 = n
	*(*int64)(unsafe.Add(a, uint32(n)+56)) = l2
	c = Fn27786(m, l+-8, l+-56)
	a = m.M
	if c == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if x <= 79 {
		goto h
	}
	z = x
i:
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = 5
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	U = R<<(uint(A)%32) + S<<11 + int32(uint32(T)>>1)
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(U)
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	X = V + (z<<9 + W<<(uint(A)%32)) + 24608
	*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(X)
	o = 0
c:
	m.G0 = n - -64
	if o < 0 {
		goto j
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	B = d + 8
	C = 18
	ai = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if uint64(ai) <= uint64(l1) {
		p = C
		goto d
	}
	D = base.I32_wrap_i64(l1)
	E = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	F = *(*int32)(unsafe.Add(a, uint32(E+D<<4)+4))
	if F != 0 {
		q = F
		goto e
	}
	G = E + D<<4
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H == 0 {
		p = C
		goto d
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(G)+12)))
	if aa&1 == 0 {
		q = H
		goto e
	}
	p = 23
d:
	Fn27552(m, l0+8, p, 0)
	a = m.M
	q = 0
e:
	if q != 0 {
		goto k
	}
	N = -1
l:
	i = N
a:
	O = i
m:
	m.G0 = d + 16
	return O
g:
	*(*int32)(unsafe.Add(a, uint32(k))) = 2162688
	w = -1
	if v == 0 {
		o = w
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, _consts[50]))
	Fn27552(m, v, 18, Q)
	a = m.M
	o = w
	goto c
h:
	y = 80
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = y
	z = y
	goto i
j:
	O = -1
	goto m
k:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if I&2 != 0 {
		goto n
	}
	if I&8 != 0 {
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	h = ab + base.I32_wrap_i64(l1)<<4
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	if j == 0 {
		goto b
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(j)+84)))
	if ac != 1 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if J != 0 {
		goto p
	}
q:
	ae = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ae != 0 {
		goto b
	}
	t = l0 + 8
	if t != 0 {
		goto r
	}
s:
	i = -1
	goto a
n:
	r = l0 + 8
	if r != 0 {
		goto t
	}
u:
	i = -1
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = 25
	goto u
o:
	s = l0 + 8
	if s != 0 {
		goto v
	}
w:
	i = -1
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = 34
	goto w
b:
	K = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if K != 0 {
		e = K
		goto f
	}
	b = Fn27977(m, 104)
	a = m.M
	if b != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b
	if b != 0 {
		e = b
		goto f
	}
	u = l0 + 8
	if u != 0 {
		goto z
	}
A:
	i = -1
	goto a
p:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if ad&64 != 0 {
		goto b
	}
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = 28
	goto s
f:
	*(*uint16)(unsafe.Add(a, uint32(e)+22)) = uint16(Z)
	*(*uint16)(unsafe.Add(a, uint32(e)+20)) = uint16(Y)
	if B != 0 {
		goto B
	}
	L = 0
C:
	*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(L)
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ah | 32
	N = 0
	goto l
x:
	if j != 0 {
		goto D
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	f = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 656191
	af = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(af)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*uint16)(unsafe.Add(a, uint32(b)+64)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = -2118778880
E:
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto y
D:
	base.MemoryCopy(m, b, j, int32(104))
	goto E
z:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = 14
	goto A
B:
	aj = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(e)+96)) = aj
	L = 1
	goto C
}
func Fn27861(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, g, h, i, s, j, e, k, l, n, f, t, o, p, q int32
	var u, r, b int32
	if l1 == 0 {
		goto c
	}
	if l2 == 0 {
		goto a
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	d = base.I32_extend8_s(c)
	if 0 <= d {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, _consts[52]))
	if g != 0 {
		goto e
	}
	h = 25709480
	*(*int32)(unsafe.Add(a, _consts[52])) = h
	i = h
f:
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if s == 0 {
		goto g
	}
	j = c - 194
	if 50 < uint32(j) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[182])))
	if uint32(l2) <= 3 {
		goto h
	}
i:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	n = int32(uint32(l) >> 3)
	if 7 < uint32(n-16|(n+e>>26)) {
		goto a
	}
	f = l - 128 | e<<6
	if 0 <= f {
		goto j
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	o = t - 128
	if 63 < uint32(o) {
		goto a
	}
	p = f << 6
	q = o | p
	if 0 <= p {
		goto k
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	r = u - 128
	if 63 < uint32(r) {
		goto a
	}
	if l0 == 0 {
		b = 4
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = r | q<<6
	return 4
c:
	return 0
b:
	return b
a:
	*(*int32)(unsafe.Add(a, _consts[50])) = 25
	b = -1
	goto b
d:
	if l0 != 0 {
		goto l
	}
m:
	return base.B2i32(d != 0)
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	goto m
e:
	i = g
	goto f
g:
	if l0 == 0 {
		b = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d & 57343
	return 1
h:
	k = 6
	if e<<(uint(l2*k-k)%32) < 0 {
		goto a
	}
	goto i
j:
	if l0 == 0 {
		b = 2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	return 2
k:
	if l0 == 0 {
		b = 3
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	return 3
}
