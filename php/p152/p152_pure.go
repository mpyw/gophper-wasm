//go:build !arm64 && !amd64

package p152

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p151"
	"unsafe"
)

func Fn203(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, b, C, D, l, d, e, E, n, F, G, j, o, c, H, p int32
	var q, r, s, t, u, I, v, w, x, J, K, y, f, g, L, z int32
	var N, k int32
	var h, i, A int64
	_ = G
	B = m.G0
	b = B - 16
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch C - 1 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
	}
f:
	m.G0 = b + 16
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	goto f
d:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = Fn27955(m, y)
	a = m.M
	g = Fn9485(m, f&-8+24)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	z = g + 16
	if f != 0 {
		goto g
	}
h:
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(f+z))) = uint8(N)
	k = g
	goto b
c:
	h = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	i = base.I64_rem_s(h, int64(60))
	G = base.B2i32(i == 0)
	if i == 0 {
		goto i
	}
	j = 10
j:
	o = j - 1
	c = Fn9485(m, o&8+24)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	p = base.I32_wrap_i64(i)
	q = 31
	r = p >> (uint(q) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p ^ r - r
	A = base.I64_div_s(h, int64(3600))
	s = base.I32_wrap_i64(A)
	t = s >> (uint(q) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s ^ t - t
	if h < 0 {
		goto k
	}
	u = 43
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	I = base.I32_div_s(base.I32_extend16_s(base.I32_wrap_i64(h-A*3600)), int32(60))
	v = base.I32_extend16_s(I)
	w = v >> 31
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v ^ w - w
	if i == 0 {
		goto m
	}
	x = 8949278
n:
	J = Fn9111(m, c+16, j, x, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	k = c
	goto b
e:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(D)))
	d = Fn27955(m, l)
	a = m.M
	e = Fn9485(m, d&-8+24)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	n = e + 16
	if d != 0 {
		goto o
	}
p:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(d+n))) = uint8(F)
	k = e
	goto b
a:
	return
o:
	base.MemoryCopy(m, n, l, d)
	goto p
i:
	j = 7
	goto j
k:
	u = 45
	goto l
m:
	x = 8949266
	goto n
g:
	base.MemoryCopy(m, z, y, f)
	goto h
}
func Fn453(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, N, s, O, f, P, c, t, n, b, g, Q, u, R, o, p int32
	var v, w, x, h, y, i, z, S, T, A, U, B, V, C, W, X int32
	var Y, D, j, e, q, Z, E, r, aa, F, ab, G, ac, H, I, ad int32
	var d, J, ae, k, af, ag, K, ah, ai, L, aj int32
	l = 0
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if N != 2 {
		goto g
	}
	c = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if t == 8 {
		goto h
	}
	A = t
i:
	if A&255 == 6 {
		goto j
	}
	B = Fn9542(m, c, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if B != 0 {
		D = B
		goto d
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	if C == 0 {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(C)+4))
	Fn9525(m, 5, 1, X+16, 0, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return
g:
	s = 2
	Fn9524(m, s, s)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	f = 0
	Fn9525(m, 1, f, f, f, f)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		return
	}
a:
	return
b:
	q = Fn516(m, j, e, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if q == 0 {
		goto l
	}
	E = 0
	r = Fn526(m, l0 - -64, 1, E, E, 2)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if r == 0 {
		goto m
	}
	F = Fn16958(m, q, r)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if 0 <= F {
		goto e
	}
	G = Fn14949(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if G == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	if H == 0 {
		goto n
	}
	d = H
o:
	J = G
p:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+64))
	k = base.I32_rem_s(ae+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = k
	af = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if af == k {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(d+k<<2))) = J
	K = Fn14949(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if K != 0 {
		J = K
		goto p
	}
e:
	Fn15598(m, r)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	L = F
s:
	if e != 0 {
		goto t
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = L
	return
d:
	j = 0
	e = D
	goto b
h:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	if b == 0 {
		j = n
		e = l
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if g == b {
		j = n
		e = l
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if Q&1 != 0 {
		goto u
	}
	x = g
v:
	h = *(*int32)(unsafe.Add(a, uint32(x)+8))
	y = base.B2i32(h == b)
	if h == b {
		i = y
		goto c
	}
	if h != 0 {
		x = h
		goto v
	}
	i = y
c:
	z = i
w:
	if z != 0 {
		goto x
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	A = T
	goto i
u:
	u = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if u == 0 {
		goto y
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)+288))
	o = R
	p = u - 1
z:
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	w = base.B2i32(v == b)
	if v == b {
		i = w
		goto c
	}
	if p != 0 {
		o = o + 4
		p = p - 1
		goto z
	}
	i = w
	goto c
y:
	z = 0
	goto w
x:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	j = S
	e = l
	goto b
j:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	D = U
	goto d
k:
	Fn9525(m, 9, 1, 0, 34, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	return
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	return
m:
	L = -1
	goto s
n:
	I = Fn9514(m, 1, 72)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = I
	d = I
	goto o
q:
	ag = base.I32_rem_s(base.I32_extend8_s(k+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = ag
	goto r
t:
	Fn17028(m, q)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn573(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, b, f, o, g, p, q, j, r, s, t, u, v, k, w, x int32
	var l, y, n, h, z, i, A, c, B, C, D, e int32
	var E, F, G, H, I, J int64
	d = m.G0
	b = d + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l3<<2)+uint32(_consts[2])))
	if l4 != 0 {
		goto d
	}
	g = 0
	p = Fn9626(m, l2, g, g, g, d+-24, d+-4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if v == 0 {
		goto f
	}
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if x == 25637016 {
		goto h
	}
i:
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if h != 0 {
		goto j
	}
k:
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if i != 0 {
		goto l
	}
m:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	switch l3 - 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = B
	E = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = F
c:
	e = 0
b:
	m.G0 = b - -64
	return e
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	Fn9216(m, l0, 0, 2, 1, 41, 8531655, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		e = -1
		goto b
	}
a:
	return 0
e:
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if j != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	Fn11871(m, 8724887, d+-48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = -1
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	Fn11871(m, 8579007, d+-32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9438(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = -1
	goto b
f:
	k = Fn9493(m, 1, 64)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = k
	goto g
h:
	l = Fn9469(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+40))
	base.MemoryCopy(m, l, n, int32(156))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	goto i
j:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = z + 1
	goto k
l:
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = A + 1
	goto m
o:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = D
	I = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = J
	goto c
n:
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = C
	G = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = H
	goto c
}
func Fn620(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var f, a, c, n, o, p, q, r, s, t, g, u, h, v, i, j int32
	var w, k, x, e, y, z, d, l, A int32
	f = 0
	a = l0
a:
	c = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	switch c - 112 {
	case 0:
		goto e
	case 1, 2, 3, 4, 5, 6:
		goto f
	case 7:
		goto g
	default:
	}
	if c == 0 {
		g = f
		goto c
	}
f:
	if uint32((c-125)&255) <= 1 {
		goto h
	}
	switch c - 85 {
	case 0, 1, 2, 3, 4, 5, 9, 10, 11:
		goto i
	case 6, 7, 8, 12:
		goto j
	default:
	case 52, 53, 57, 58:
		goto k
	case 69, 71, 73, 75, 77:
		goto l
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[3]))))
	d = a + z
	if l1 == 0 {
		a = d
		goto a
	}
	if 55 < uint32((c-29)&255) {
		a = d
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(d-1))))
	if uint32(l) < 192 {
		a = d
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l&63)+uint32(_consts[4]))))
	a = d + A
	goto a
b:
	y = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[3]))))
	a = y + (a + e)
	goto a
l:
	x = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	e = x
	goto b
j:
	j = 2
	w = int32(*(*uint8)(unsafe.Add(b, uint32(a)+3)))
	if uint32((w-15)&255) < uint32(j) {
		goto m
	}
	k = 0
n:
	e = k
	goto b
i:
	h = 2
	v = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	if uint32((v-15)&255) < uint32(h) {
		goto o
	}
	i = 0
p:
	e = i
	goto b
q:
	u = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[3]))))
	a = a + u
	goto a
c:
	return g
g:
	p = int32(*(*uint8)(unsafe.Add(b, uint32(a)+6)))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(a)+5)))
	a = p + (a + q<<8)
	goto a
e:
	n = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	a = n + (a + o<<8)
	goto a
d:
	g = a
	goto c
h:
	if l2 < f {
		goto d
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[3]))))
	a = a + r
	goto a
k:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(a)+4)))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(a)+3)))
	if s|t<<8 != l2 {
		goto q
	}
	goto d
o:
	i = h
	goto p
m:
	k = j
	goto n
}
func Fn854(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, c, i, j, w, x, g, k, l, y, z, A, B, n, o, C int32
	var f, b, D, E, F, G, d, H, I, J, p, K, q, L, r, N int32
	var s, O, e, t, u, h, P int32
	var Q int64
	_ = I
	v = m.G0
	c = v - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(i) {
		goto f
	}
	if i == 0 {
		goto g
	}
	g = l0 + 48
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if k != 4 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	o = n
i:
	if o < 0 {
		goto j
	}
	f = *(*int32)(unsafe.Add(a, _consts[5]))
	b = Fn9460(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(E)
	Q = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	F = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = Fn11639(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = Fn11407(m, b, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if p&64 != 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	q = K - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto c
	}
	if p&128 != 0 {
		goto k
	}
	Fn9438(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if r&64 != 0 {
		e = f
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	s = N - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		e = f
		goto b
	}
	if r&128 != 0 {
		goto l
	}
	Fn9438(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	e = f
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
d:
	m.G0 = c + 16
	return
e:
	Fn9525(m, t, h, 0, h, u)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto d
f:
	j = 1
	Fn9524(m, 0, j)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		t = j
		u = 0
		h = 0
		goto e
	}
a:
	return
g:
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	e = x
	goto b
h:
	l = 1
	if k == l {
		goto m
	}
	z = Fn9548(m, g, c+12, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		t = 9
		u = g
		h = l
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = B
	goto i
m:
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	e = y
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = 2147483647
	Fn9533(m, 1, 8958312, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto d
k:
	Fn27978(m, d)
	a = m.M
	goto c
l:
	Fn27978(m, b)
	a = m.M
	e = f
	goto b
}
func Fn952(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c7, b, c8, c9, da, d, db, U, aC, aD, aE, aF, aG, aH, V, dc int32
	var aI, aJ, aK, aL, aM, aN, dd, aO, aP, aQ, W, aR, aS, aT, X, de int32
	var aU, aV, aW, aX, aY, aZ, df, a0, a1, a2, Y, a3, a4, a5, Z, dg int32
	var a6, a7, a8, a9, ba, bb, dh, bc, bd, be, aa, e, bf, h, bg, di int32
	var f, bh, J, bi, ab, bj, bk, bl, bm, bn, bo, ac, bp, bq, br, bs int32
	var bt, bu, bv, bw, bx, ad, p, K, by, bz, bA, bB, ae, af, dj, bC int32
	var bD, bE, v, j, k, ag, bF, dk, ah, ai, aj, ak, l, w, bG, n int32
	var i, o, bH, bI, bJ, bK, q, x, bL, c, bM, dl, bN, bO, dm, bP int32
	var bQ, bR, y, r, al, bS, L, bT, bU, bV, bW, z, s, bX, bY, bZ int32
	var b0, b1, b2, b3, am, b4, dn, do, b5, b6, dp, b7, dq, b8, A, N int32
	var B, b9, ca, dr, cb, cc, cd, ce, cf, cg, C, O, ch, ci, cj, ck int32
	var cl, cm, cn, co, cp, an, P, cq, ao, cr, ap, aq, cs, ct, ds, cu int32
	var cv, cw, ar, as, Q, at, au, av, R, D, t, aw, cx, cy, cz, cA int32
	var E, u, cB, ax, S, F, T, cC, cD, cE, g, cF, dt, du, cG, ay int32
	var cH, cI, cJ, cK, cL, cM, dv, cN, dw, cO, cP, cQ, az, cR, cS, cT int32
	var cU, cV, cW, aA, dx, cX, cY, cZ, c0, c1, c2, dy, c3, c4, c5, G int32
	var dz, dA, aB, H, I, dB, c6, dC int32
	_ = dl
	c7 = m.G0
	b = c7 - 32
	m.G0 = b
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	c9 = Fn9560(m, c8, 8712409, b)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto h
	}
	if c9 != -1 {
		goto p
	}
q:
	m.G0 = b + 32
	return
h:
	return
p:
	d = *(*int32)(unsafe.Add(a, uint32(b)+28))
	db = *(*int32)(unsafe.Add(a, uint32(b)+24))
	switch db - 1 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	default:
	}
	az = 0
	if 3758128430 <= uint32(d-536838867) {
		goto w
	}
	c3 = az
	c4 = az
	c5 = az
x:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = c3
	*(*int32)(unsafe.Add(a, uint32(b+20))) = c4
	*(*int32)(unsafe.Add(a, uint32(b+16))) = c5
y:
	G = 9901600
c:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dA = *(*int32)(unsafe.Add(a, uint32(G+dz<<2)))
	aB = dA
z:
	H = Fn27955(m, aB)
	a = m.M
	I = Fn9485(m, H&-8+24)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(I))) = 94489280513
	c6 = I + 16
	if H != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	dC = 0
	*(*uint8)(unsafe.Add(a, uint32(H+c6))) = uint8(dC)
	goto q
v:
	ay = 0
	if 4294962183 <= uint32(d-2380953) {
		goto C
	}
	cO = ay
	cP = ay
	cQ = ay
D:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = cP
	*(*int32)(unsafe.Add(a, uint32(b+20))) = cQ
	*(*int32)(unsafe.Add(a, uint32(b+16))) = cO
	G = 9901536
	goto c
u:
	aa = b + 12
	e = b + 20
	bf = 16
	h = b + bf
	bg = 0
	di = m.G0
	f = di - bf
	m.G0 = f
	if uint32(d-324542847) <= 3970772446 {
		goto E
	}
	J = base.I32_div_u_s(d-347687, int32(6940))
	bi = J*45971 + 31524
	ab = 16
	bj = int32(uint32(bi)>>(uint(ab)%32)) + J*2744
	bk = 25920
	bl = base.I32_div_u_s(bj, bk)
	bm = (bl*39616+bj)<<(uint(ab)%32) | bi&65535
	bn = base.I32_div_u_s(bm, bk)
	bo = bn*-25920 + bm
	ac = bn | bl<<(uint(ab)%32)
	bp = d - 354627
	if ac < bp {
		goto F
	}
	p = ac
	K = bo
	by = J
G:
	bz = d - 348071
	if p <= bz {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	dk = base.I32_rem_u_s(p, int32(7))
	ah = p
	ai = K
	aj = dk
	ak = bg
i:
	l = ah
	w = ai
	bG = 1
	n = aj
	i = ak
I:
	o = d - 347997
	if w <= 19439 {
		goto J
	}
	bI = 1
	bJ = l + bI
	bK = n + bI
	if bK == 7 {
		bL = bJ
		goto K
	}
	q = bJ
	x = bK
d:
	if 5 < uint32(x) {
		c = q
		goto j
	}
	if int32(1)<<(uint(x)%32)&41 == 0 {
		c = q
		goto j
	}
	bL = q
K:
	c = bL + 1
j:
	bM = by * 19
	if c <= o {
		goto L
	}
	bY = bM + i
	*(*int32)(unsafe.Add(a, uint32(aa))) = bY
	if uint32(c) <= uint32(d-347820) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 7
	am = o - c
	*(*int32)(unsafe.Add(a, uint32(h))) = am + 207
	b4 = 1
	dn = base.I32_rem_s(bY-b4, int32(19))
	if b4<<(uint(dn)%32)&337060 != 0 {
		goto N
	}
	if -207 < am {
		goto b
	}
	b6 = -2
O:
	dp = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = dp + b6
	b7 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b7 + 30
	if -30 < b7 {
		goto b
	}
	dq = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = dq - 1
	b8 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b8 + 29
	if -29 < b8 {
		goto b
	}
	A = 0
	N = l - 365
	B = base.I32_div_s(N+310, int32(6940))
	if 324194849 < N {
		C = A
		O = A
		goto k
	}
	b9 = B*45971 + 31524
	ca = int32(uint32(b9) >> 16)
	dr = base.I32_div_u_s(ca^2147483640, int32(2744))
	if uint32(dr) < uint32(B) {
		C = A
		O = A
		goto k
	}
	cb = ca + B*2744
	cc = 25920
	cd = base.I32_div_u_s(cb, cc)
	ce = 16
	cf = b9&65535 | (cd*39616+cb)<<(uint(ce)%32)
	cg = base.I32_div_u_s(cf, cc)
	C = cg | cd<<(uint(ce)%32)
	O = cg*-25920 + cf
k:
	ch = N - 6630
	if C < ch {
		goto P
	}
	P = C
	cq = B
	ao = O
Q:
	cr = N - 74
	if cr < P {
		at = A
		au = P
		av = ao
		goto l
	}
	ap = 0
	aq = 9901728
	cs = P
	ct = ao
R:
	ds = *(*int32)(unsafe.Add(a, uint32(aq)))
	cu = ds*765433 + ct
	cv = 25920
	cw = base.I32_div_s(cu, cv)
	ar = cu - cw*cv
	as = ap + 1
	Q = cs + cw
	if 16 < uint32(ap) {
		at = as
		au = Q
		av = ar
		goto l
	}
	if Q <= cr {
		ap = as
		aq = aq + 4
		cs = Q
		ct = ar
		goto R
	}
	at = as
	au = Q
	av = ar
l:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = cq
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	*(*int32)(unsafe.Add(a, uint32(f+12))) = au
	*(*int32)(unsafe.Add(a, uint32(f+8))) = av
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	t = base.I32_rem_s(D, int32(7))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aw <= 19439 {
		goto S
	}
	cy = 1
	cz = D + cy
	cA = t + cy
	if cA == 7 {
		cB = cz
		goto T
	}
	E = cA
	u = cz
e:
	if 5 < uint32(E) {
		ax = u
		goto m
	}
	if int32(1)<<(uint(E)%32)&41 == 0 {
		ax = u
		goto m
	}
	cB = u
T:
	ax = cB + 1
m:
	S = c
	F = ax
f:
	T = o - F
	cC = T - 29
	cD = S - F
	if base.B2i32(cD != 385)&base.B2i32(cD != 355) == 0 {
		goto U
	}
	if T <= 58 {
		goto V
	}
	cE = -58
W:
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	g = cE + T
a:
	*(*int32)(unsafe.Add(a, uint32(h))) = g
b:
	m.G0 = f + 16
	cF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cF <= 0 {
		aB = 9355702
		goto z
	}
	dt = base.I32_rem_u_s(cF-1, int32(19))
	du = *(*int32)(unsafe.Add(a, uint32(dt<<2)+uint32(_consts[8])))
	if du == 13 {
		goto X
	}
	cG = 9901872
Y:
	G = cG
	goto c
t:
	Y = 0
	if 3758128467 <= uint32(d-536838830) {
		goto Z
	}
	bc = Y
	bd = Y
	be = Y
aa:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = bc
	*(*int32)(unsafe.Add(a, uint32(b+20))) = be
	*(*int32)(unsafe.Add(a, uint32(b+16))) = bd
	G = 9901664
	goto c
s:
	W = 0
	if 3758128467 <= uint32(d-536838830) {
		goto ab
	}
	a0 = W
	a1 = W
	a2 = W
ac:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = a0
	*(*int32)(unsafe.Add(a, uint32(b+20))) = a2
	*(*int32)(unsafe.Add(a, uint32(b+16))) = a1
	goto y
r:
	U = 0
	if 3758128430 <= uint32(d-536838867) {
		goto ad
	}
	aO = U
	aP = U
	aQ = U
ae:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = aO
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aP
	*(*int32)(unsafe.Add(a, uint32(b+16))) = aQ
	G = 9901664
	goto c
ad:
	aC = d<<2 + 128179
	aD = 146097
	aE = base.I32_div_u_s(aC, aD)
	aF = aC - aE*aD | 3
	aG = 1461
	aH = base.I32_div_u_s(aF, aG)
	V = aF - aH*aG
	dc = base.B2i32(1223 < uint32(V))
	aI = aH + aE*100 + dc
	if uint32(aI) < 4801 {
		goto af
	}
	aJ = -4800
ag:
	aK = 2
	aL = int32(uint32(V)>>(uint(aK)%32))*5 + aK
	aM = base.I32_div_u_s(aL&65535, int32(153))
	if 1223 < uint32(V) {
		goto ah
	}
	aN = 3
ai:
	dd = base.I32_div_u_s((aL-aM*153)&255, int32(5))
	aO = aJ + aI
	aP = aM + aN
	aQ = dd + 1
	goto ae
af:
	aJ = -4801
	goto ag
ah:
	aN = -9
	goto ai
ab:
	aR = d<<2 + 128331
	aS = 1461
	aT = base.I32_div_u_s(aR, aS)
	X = aR - aT*aS
	de = base.B2i32(1223 < uint32(X))
	aU = aT + de
	if uint32(aU) < 4801 {
		goto aj
	}
	aV = -4800
ak:
	aW = 2
	aX = int32(uint32(X)>>(uint(aW)%32))*5 + aW
	aY = base.I32_div_u_s(aX&65535, int32(153))
	if 1223 < uint32(X) {
		goto al
	}
	aZ = 3
am:
	df = base.I32_div_u_s((aX-aY*153)&255, int32(5))
	a0 = aV + aU
	a1 = df + 1
	a2 = aY + aZ
	goto ac
aj:
	aV = -4801
	goto ak
al:
	aZ = -9
	goto am
Z:
	a3 = d<<2 + 128331
	a4 = 1461
	a5 = base.I32_div_u_s(a3, a4)
	Z = a3 - a5*a4
	dg = base.B2i32(1223 < uint32(Z))
	a6 = a5 + dg
	if uint32(a6) < 4801 {
		goto an
	}
	a7 = -4800
ao:
	a8 = 2
	a9 = int32(uint32(Z)>>(uint(a8)%32))*5 + a8
	ba = base.I32_div_u_s(a9&65535, int32(153))
	if 1223 < uint32(Z) {
		goto ap
	}
	bb = 3
aq:
	dh = base.I32_div_u_s((a9-ba*153)&255, int32(5))
	bc = a7 + a6
	bd = dh + 1
	be = ba + bb
	goto aa
an:
	a7 = -4801
	goto ao
ap:
	bb = -9
	goto aq
E:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(aa))) = bh
	*(*int32)(unsafe.Add(a, uint32(e))) = bh
	g = bg
	goto a
F:
	bq = ac
	br = bo
	bs = J
ar:
	bt = br + 179876755
	bu = 25920
	bv = base.I32_div_s(bt, bu)
	bw = bt - bv*bu
	bx = bs + 1
	ad = bq + bv
	if ad < bp {
		bq = ad
		br = bw
		bs = bx
		goto ar
	}
	p = ad
	K = bw
	by = bx
	goto G
H:
	bA = p
	bB = K
	ae = 0
	af = 9901728
as:
	dj = *(*int32)(unsafe.Add(a, uint32(af)))
	bC = dj*765433 + bB
	bD = 25920
	bE = base.I32_div_s(bC, bD)
	v = bC - bE*bD
	j = ae + 1
	k = bA + bE
	if 16 < uint32(ae) {
		goto at
	}
	if k <= bz {
		bA = k
		bB = v
		ae = j
		af = af + 4
		goto as
	}
at:
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	ag = base.I32_rem_s(k, int32(7))
	if 18 < uint32(j) {
		ah = k
		ai = v
		aj = ag
		ak = j
		goto i
	}
	bF = 0
	if int32(1)<<(uint(j)%32)&337060 == bF {
		ah = k
		ai = v
		aj = ag
		ak = j
		goto i
	}
	l = k
	w = v
	bG = bF
	n = ag
	i = j
	goto I
J:
	if base.B2i32(n == 2)&bG&base.B2i32(9924 <= w) != 0 {
		goto au
	}
	if w < 16789 {
		goto av
	}
	if int32(base.Ui32(int32(149833))>>(uint(i)%32))&base.B2i32(uint32(i) < 18)&base.B2i32(n == 1) == 0 {
		q = l
		x = n
		goto d
	}
au:
	bH = 1
	q = l + bH
	x = n + bH
	goto d
av:
	q = l
	x = n
	goto d
L:
	*(*int32)(unsafe.Add(a, uint32(aa))) = bM + i + 1
	if o < c+59 {
		goto aw
	}
	dm = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[8])))
	bP = dm*765433 + w
	bQ = 25920
	bR = base.I32_div_s(bP, bQ)
	y = bR + l
	r = base.I32_rem_s(y, int32(7))
	al = bP - bR*bQ
	if al <= 19439 {
		goto ax
	}
	bU = 1
	bV = y + bU
	bW = r + bU
	if bW == 7 {
		bX = bV
		goto ay
	}
	z = bW
	s = bV
g:
	if 5 < uint32(z) {
		S = s
		F = c
		goto f
	}
	if int32(1)<<(uint(z)%32)&41 == 0 {
		S = s
		F = c
		goto f
	}
	bX = s
ay:
	S = bX + 1
	F = c
	goto f
aw:
	dl = base.B2i32(o < c+30)
	if o < c+30 {
		goto az
	}
	bN = 2
aA:
	*(*int32)(unsafe.Add(a, uint32(e))) = bN
	if o < c+30 {
		goto aB
	}
	bO = -348026
aC:
	g = d + bO - c
	goto a
az:
	bN = 1
	goto aA
aB:
	bO = -347996
	goto aC
ax:
	if uint32(i) < 18 {
		goto aD
	}
	bS = -18
aE:
	L = bS + i
	if al < 9924 {
		goto n
	}
	if r != 2 {
		goto n
	}
	if (int32(base.Ui32(int32(187227))>>(uint(L)%32))|base.B2i32(18 < uint32(L)))&1 != 0 {
		goto aF
	}
n:
	if al < 16789 {
		z = r
		s = y
		goto g
	}
	if int32(base.Ui32(int32(149833))>>(uint(L)%32))&base.B2i32(uint32(L) < 18)&base.B2i32(r == 1) == 0 {
		z = r
		s = y
		goto g
	}
aF:
	bT = 1
	z = r + bT
	s = y + bT
	goto g
aD:
	bS = 1
	goto aE
M:
	bZ = d - 347967
	if uint32(c) < uint32(bZ) {
		goto aG
	}
	b0 = d - 347937
	if uint32(c) < uint32(b0) {
		goto aH
	}
	b1 = d - 347908
	if uint32(c) < uint32(b1) {
		goto aI
	}
	b2 = d - 347878
	if uint32(c) < uint32(b2) {
		goto aJ
	}
	b3 = d - 347849
	if uint32(c) < uint32(b3) {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 8
	g = d - c - 347819
	goto a
aG:
	*(*int32)(unsafe.Add(a, uint32(e))) = 13
	g = bZ - c
	goto a
aH:
	*(*int32)(unsafe.Add(a, uint32(e))) = 12
	g = b0 - c
	goto a
aI:
	*(*int32)(unsafe.Add(a, uint32(e))) = 11
	g = b1 - c
	goto a
aJ:
	*(*int32)(unsafe.Add(a, uint32(e))) = 10
	g = b2 - c
	goto a
aK:
	*(*int32)(unsafe.Add(a, uint32(e))) = 9
	g = b3 - c
	goto a
N:
	if -207 < am {
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = do - 1
	b5 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b5 + 30
	if b5 <= -30 {
		b6 = -1
		goto O
	}
	goto b
P:
	ci = C
	cj = B
	ck = O
aL:
	cl = ck + 179876755
	cm = 25920
	cn = base.I32_div_s(cl, cm)
	co = cl - cn*cm
	cp = cj + 1
	an = cn + ci
	if an < ch {
		ci = an
		cj = cp
		ck = co
		goto aL
	}
	P = an
	cq = cp
	ao = co
	goto Q
S:
	if aw < 9924 {
		goto o
	}
	if t != 2 {
		goto o
	}
	if (int32(base.Ui32(int32(187227))>>(uint(R)%32))|base.B2i32(18 < uint32(R)))&1 != 0 {
		goto aM
	}
o:
	if aw < 16789 {
		E = t
		u = D
		goto e
	}
	if int32(base.Ui32(int32(149833))>>(uint(R)%32))&base.B2i32(uint32(R) < 18)&base.B2i32(t == 1) == 0 {
		E = t
		u = D
		goto e
	}
aM:
	cx = 1
	E = t + cx
	u = D + cx
	goto e
V:
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	g = cC
	goto a
U:
	if 59 < T {
		cE = -59
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	g = cC
	goto a
X:
	cG = 9901808
	goto Y
C:
	cH = 2
	cI = d<<(uint(cH)%32) + 823
	cJ = 65535
	cK = 1461
	cL = base.I32_div_u_s(cI&cJ, cK)
	cM = (cI - cL*cK) & cJ
	dv = base.I32_div_u_s(cM, int32(120))
	cN = 1
	dw = base.I32_rem_u_s(int32(uint32(cM)>>(uint(cH)%32)), int32(30))
	cO = dw + cN
	cP = cL
	cQ = dv + cN
	goto D
w:
	cR = d<<2 + 128179
	cS = 146097
	cT = base.I32_div_u_s(cR, cS)
	cU = cR - cT*cS | 3
	cV = 1461
	cW = base.I32_div_u_s(cU, cV)
	aA = cU - cW*cV
	dx = base.B2i32(1223 < uint32(aA))
	cX = cW + cT*100 + dx
	if uint32(cX) < 4801 {
		goto aN
	}
	cY = -4800
aO:
	cZ = 2
	c0 = int32(uint32(aA)>>(uint(cZ)%32))*5 + cZ
	c1 = base.I32_div_u_s(c0&65535, int32(153))
	if 1223 < uint32(aA) {
		goto aP
	}
	c2 = 3
aQ:
	dy = base.I32_div_u_s((c0-c1*153)&255, int32(5))
	c3 = cY + cX
	c4 = c1 + c2
	c5 = dy + 1
	goto x
aN:
	cY = -4801
	goto aO
aP:
	c2 = -9
	goto aQ
A:
	base.MemoryCopy(m, c6, aB, H)
	goto B
}
func Fn960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var l, n, o, p, f, q, r, F, s, t, u, v, w, x, j, g int32
	var G, H, y, I, z, J, K, h, i, d, b, A, B, C, D, e int32
	var c, E, k int32
	l = 0
	n = l0 - 1
	o = 19
	p = base.I32_div_u_s(n, o)
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = n - p*o
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 46713 < f {
		goto e
	}
	q = f*45971 + 31524
	r = int32(uint32(q) >> 16)
	F = base.I32_div_u_s(r^2147483640, int32(2744))
	if uint32(F) < uint32(f) {
		j = l
		g = 0
		goto b
	}
	s = r + f*2744
	t = 25920
	u = base.I32_div_u_s(s, t)
	v = 16
	w = q&65535 | (u*39616+s)<<(uint(v)%32)
	x = base.I32_div_u_s(w, t)
	j = x | u<<(uint(v)%32)
	g = x*-25920 + w
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = j
	*(*int32)(unsafe.Add(a, uint32(l4))) = g
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	H = *(*int32)(unsafe.Add(a, uint32(G<<2)+uint32(_consts[9])))
	y = H*765433 + g
	*(*int32)(unsafe.Add(a, uint32(l4))) = y
	I = *(*int32)(unsafe.Add(a, uint32(l3)))
	z = 25920
	J = base.I32_div_s(y, z)
	*(*int32)(unsafe.Add(a, uint32(l3))) = I + J
	K = *(*int32)(unsafe.Add(a, uint32(l4)))
	h = base.I32_rem_s(K, z)
	*(*int32)(unsafe.Add(a, uint32(l4))) = h
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = *(*int32)(unsafe.Add(a, uint32(l3)))
	b = base.I32_rem_s(d, int32(7))
	if h <= 19439 {
		goto f
	}
	B = 1
	C = d + B
	D = b + B
	if D == 7 {
		E = C
		goto g
	}
	e = D
	c = C
a:
	if 5 < uint32(e) {
		k = c
		goto c
	}
	if int32(1)<<(uint(e)%32)&41 == 0 {
		k = c
		goto c
	}
	E = c
g:
	k = E + 1
c:
	*(*int32)(unsafe.Add(a, uint32(l5))) = k
	return
e:
	j = l
	g = 0
	goto b
f:
	if h < 9924 {
		goto d
	}
	if b != 2 {
		goto d
	}
	if (int32(base.Ui32(int32(187227))>>(uint(i)%32))|base.B2i32(18 < uint32(i)))&1 != 0 {
		goto h
	}
d:
	if h < 16789 {
		e = b
		c = d
		goto a
	}
	if int32(base.Ui32(int32(149833))>>(uint(i)%32))&base.B2i32(uint32(i) < 18)&base.B2i32(b == 1) == 0 {
		e = b
		c = d
		goto a
	}
h:
	A = 1
	e = b + A
	c = d + A
	goto a
}
func Fn1088(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, b, Q, R, S, d, u, T, U, V, W, v, e, w, x, c int32
	var f, y, z, l, X, A, B, Y, C, Z, g, s, D, E, F, h int32
	var n, o, p, aa, t, q, ab, i, G, H, ac, ad, I, J, K, ae int32
	var af, L, N, r, ag, j, k, ah, O, ai, aj, ak, al int32
	P = m.G0
	b = P - 32
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	R = Fn9560(m, Q, 8712409, b+16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(a, uint32(d-16)))
	if u == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(W)+40))
	if v != 0 {
		goto i
	}
	e = 9355702
j:
	w = 0
	if e == w {
		goto k
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if x == 0 {
		goto l
	}
	c = e
	f = x
	y = w
m:
	z = c + 1
	if 0 <= base.I32_extend8_s(f) {
		g = z
		goto d
	}
	l = -1
	X = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	if -65 < X {
		h = l
		goto c
	}
	A = c + 2
	B = 224
	if f&B != B {
		g = A
		goto d
	}
	Y = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	if -65 < Y {
		h = l
		goto c
	}
	C = 240
	if f&C == C {
		goto n
	}
	g = c + 3
d:
	s = y + 1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if D != 0 {
		c = g
		f = D
		y = s
		goto m
	}
	E = 0
	if E < s {
		goto o
	}
	F = E
p:
	h = F
c:
	n = h
f:
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if o < 0 {
		goto q
	}
r:
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if 0 <= t {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(d-12)))
	if q == 0 {
		i = q
		goto e
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(q)+24)))
	if ab == 2 {
		goto g
	}
	i = q
e:
	if i != 0 {
		goto s
	}
t:
	H = 9908232
u:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(H)+9)))
	Fn1201(m, 1, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 32
	return
a:
	return
h:
	T = *(*int32)(unsafe.Add(a, uint32(d)+16))
	U = *(*int32)(unsafe.Add(a, uint32(T)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	Fn11869(m, 0, 9034556, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
i:
	e = v
	goto j
k:
	n = -1
	goto f
l:
	n = 0
	goto f
n:
	if f&248 != 240 {
		h = l
		goto c
	}
	Z = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	if -65 < Z {
		h = l
		goto c
	}
	g = c + 4
	goto d
o:
	F = s
	goto p
g:
	if uint32(n) < uint32(o) {
		goto v
	}
	L = n - o
	if uint32(t) < uint32(L) {
		goto w
	}
	N = L
x:
	r = Fn12641(m, e, o, N)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if r != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	al = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = al
	goto b
q:
	p = *(*int32)(unsafe.Add(a, uint32(d-12)))
	if p == 0 {
		i = p
		goto e
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(p)+24)))
	if aa != 2 {
		i = p
		goto e
	}
	goto r
s:
	G = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if G != 0 {
		H = G
		goto u
	}
	goto t
v:
	I = *(*int32)(unsafe.Add(a, uint32(d-12)))
	if I != 0 {
		goto z
	}
A:
	K = 9908232
B:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(K)+9)))
	Fn1201(m, 1, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
z:
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if J != 0 {
		K = J
		goto B
	}
	goto A
w:
	N = t
	goto x
y:
	j = Fn27955(m, r)
	a = m.M
	k = Fn9485(m, j&-8+24)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	O = k + 16
	if j != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(j+O))) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	aj = *(*int32)(unsafe.Add(a, _consts[11]))
	m.T0[aj].(func(*base.Module, int32))(m, r)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
C:
	base.MemoryCopy(m, O, r, j)
	goto D
}
func Fn1139(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, e, b, x, y, z, A, n, o, p, B, C, D, E, q, r int32
	var F, G, H, d, I, s, J, f, K, L, c, N, O, P, Q, t int32
	var i, R, u, j, S, T, l, U, V, v, W, X, g, Y, Z, k int32
	var h, aa int32
	w = 0
	e = m.G0
	b = e + -64
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*uint8)(unsafe.Add(a, uint32(b)+59)) = uint8(w)
	y = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e + -5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + -4
	z = Fn9560(m, x, 8989365, e+-32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = n - 16
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	q = *(*int32)(unsafe.Add(a, uint32(E)))
	r = *(*int32)(unsafe.Add(a, uint32(q-16)))
	if r == 0 {
		goto h
	}
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	switch I - 9 {
	case 0, 4:
		goto i
	default:
	}
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	K = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if f == K {
		goto j
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+59)))
	c = Fn1536(m, 0, d, f, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if c == 0 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if O != 2 {
		h = c
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if P == 0 {
		h = c
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if Q != 0 {
		h = c
		goto c
	}
	if f == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if t == 0 {
		goto e
	}
	i = t
l:
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if R == 1 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if u != 0 {
		i = u
		goto l
	}
e:
	j = 0
n:
	S = *(*int32)(unsafe.Add(a, uint32(d)+36))
	T = *(*int32)(unsafe.Add(a, uint32(S)+8))
	l = Fn12480(m, j, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if l != 0 {
		goto o
	}
f:
	v = *(*int32)(unsafe.Add(a, uint32(d)+36))
	W = *(*int32)(unsafe.Add(a, uint32(v)+8))
	X = *(*int32)(unsafe.Add(a, uint32(v)+12))
	g = Fn1552(m, j, W, e+-12, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if j != 0 {
		k = g
		goto d
	}
	if g == 0 {
		k = g
		goto d
	}
	Fn365(m, f, g)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	k = g
d:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = k
	h = c
c:
	Fn1506(m, h, l1, o)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
b:
	m.G0 = b - -64
	return
a:
	return
g:
	B = *(*int32)(unsafe.Add(a, uint32(n)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	Fn11869(m, 0, 9034556, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
h:
	F = *(*int32)(unsafe.Add(a, uint32(q)+16))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	Fn11869(m, 0, 9034556, e+-48)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
i:
	s = 0
	Fn8924(m, s, 2, 8902527, s)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	h = d
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	j = i
	goto n
o:
	V = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if V != 0 {
		k = l
		goto d
	}
	goto f
	goto f
}
func Fn1144(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, J, b, K, o, L, e, p, q, r, N, O, d, f, P, Q int32
	var s, t, R, g, h, i, j, S, u, k, l, v, T, U, V, w int32
	var x, y, W, X, Y, n, z, A, B, C, Z, aa, ab, ac, D, ad int32
	var ae, af, ag, ah, E, F, ai, aj, ak, G, H, I, al, am, an, ao int32
	var ap, aq, ar, as int32
	c = 0
	J = m.G0
	b = J - 16
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if K != 2 {
		goto h
	}
	e = l0 + 48
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if p != 6 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	d = O
b:
	f = l0 - -64
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if P == 6 {
		goto j
	}
	s = 2
	t = Fn9542(m, f, s)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if t != 0 {
		u = t
		goto c
	}
	g = 4
	h = f
	i = s
	j = 9
d:
	Fn9525(m, j, i, 0, g, h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
e:
	m.G0 = b + 16
	return
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = k - 16
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	y = Fn1549(m, d, u, b+12, b+8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if y == 0 {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(k-12)))
	if G != 0 {
		goto m
	}
f:
	I = 9908232
n:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(I)+9)))
	Fn1201(m, y, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ao = *(*int32)(unsafe.Add(a, _consts[11]))
	m.T0[ao].(func(*base.Module, int32))(m, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
g:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ar = *(*int32)(unsafe.Add(a, _consts[11]))
	m.T0[ar].(func(*base.Module, int32))(m, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto e
h:
	o = 2
	Fn9524(m, o, o)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		g = c
		h = c
		i = c
		j = 1
		goto d
	}
a:
	return
i:
	q = 1
	if p == q {
		d = c
		goto b
	}
	r = Fn9542(m, e, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if r != 0 {
		d = r
		goto b
	}
	g = 5
	h = e
	i = q
	j = 9
	goto d
j:
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	u = Q
	goto c
k:
	T = *(*int32)(unsafe.Add(a, uint32(k)+16))
	U = *(*int32)(unsafe.Add(a, uint32(T)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	Fn11869(m, 0, 9034556, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto e
l:
	X = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+12))
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n == 0 {
		goto o
	}
	z = Fn27955(m, n)
	a = m.M
	A = 0
	if A < z {
		goto p
	}
	B = A
q:
	C = B
r:
	Z = Fn1345(m, Y+8, n, C, d)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(w)+80))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	D = Fn12158(m, ab, ac, -1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if D == 0 {
		goto s
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ag = *(*int32)(unsafe.Add(a, _consts[11]))
	m.T0[ag].(func(*base.Module, int32))(m, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	E = D
t:
	F = Fn12430(m, w, Z, E)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if F == 0 {
		goto u
	}
	Fn1506(m, F, l1, l)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto g
o:
	C = 0
	goto r
p:
	B = z
	goto q
s:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = ae
	goto t
u:
	Fn1201(m, 11, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto g
m:
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if H != 0 {
		I = H
		goto n
	}
	goto f
	goto f
}
func Fn1326(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, e, D, f, k, E, F, l, n, s, G, t, u, v, o int32
	var p, H, q, w, h, c, r, I, J, K, L, x, N, O, P, Q int32
	var R, S, T, U, V, y, W, X, Y, Z, aa, ab, ac, ad, z, A int32
	var ae, af, ag, ah, ai, aj, ak, al, B, am, an, ao, ap, aq, ar, as int32
	var at, C, au, av, aw, ax, ay, az, aA, aB, i, d int32
	var j int64
	if l2 != 0 {
		goto g
	}
	g = 9154512
h:
	b = l1
	e = l1
f:
	D = m.G0
	f = D - 32
	m.G0 = f
	k = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if k != 0 {
		goto i
	}
j:
	F = Fn27947(m, e, base.I32_extend8_s(k))
	a = m.M
	h = F
e:
	m.G0 = f + 32
	c = h - e + e
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch r - 34 {
	case 0:
		goto k
	case 1, 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 27:
		i = b
		goto c
	case 4:
		goto l
	case 26:
		goto m
	case 28:
		goto n
	default:
	}
	if r == 194 {
		goto o
	}
	if r != 0 {
		i = b
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, I, b, c-b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return K
g:
	g = 9272418
	goto h
p:
	return d
b:
	goto p
c:
	b = i
	e = c + 1
	goto f
d:
	i = c + 1
	goto c
n:
	C = -1
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aw = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, au, b, c-b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		d = C
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aA = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, ay, 9155434, 4)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		d = C
		goto b
	}
	goto d
m:
	B = -1
	am = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ao = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, am, b, c-b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		d = B
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	as = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, aq, 9155429, 4)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto d
	}
	d = B
	goto b
k:
	A = -1
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, ae, b, c-b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		d = A
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ak = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, ai, 9155422, 6)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		d = A
		goto b
	}
	goto d
o:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if V != 160 {
		i = b
		goto c
	}
	y = -1
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, W, b, c-b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		d = y
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, aa, 9155479, 6)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		d = y
		goto b
	}
	z = c + 2
	b = z
	e = z
	goto f
l:
	x = -1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, N, b, c-b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		d = x
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, R, 9155486, 5)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		d = x
		goto b
	}
	goto d
q:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(f))) = j
	l = g + 1
	n = k
r:
	s = f + int32(uint32(n)>>3)&28
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	t = 1
	*(*int32)(unsafe.Add(a, uint32(s))) = int32(int64(G) | int64(t<<(uint(n)%32)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if u != 0 {
		l = l + t
		n = u
		goto r
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if v == 0 {
		h = e
		goto e
	}
	o = e
	p = v
s:
	H = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(p)>>3)&28)))
	if int32(uint32(H)>>(uint(p)%32))&1 != 0 {
		h = o
		goto e
	}
	q = o + 1
	w = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if w != 0 {
		o = q
		p = w
		goto s
	}
	h = q
	goto e
i:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if E != 0 {
		goto q
	}
	goto j
a:
	return 0
}
func Fn1350(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, Y, c, z, p, q, d, g, A, r, Z, aa, h, ab, s, B int32
	var C, D, e, b, ac, E, F, G, ad, ae, t, u, af, H, v, I int32
	var i, j, ag, J, ah, ai, K, w, L, x, k, y, aj, N, ak, al int32
	var am, an, O, ao, ap, P, aq, Q, l, R, S, T, U, V, W, f int32
	var n, ar, as, at, X int32
	_, _, _ = ad, al, ar
	o = 0
	Y = m.G0
	c = Y - 16
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if z == o {
		goto b
	}
	p = l0 + 8
	q = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	d = z
	g = o
	A = o
g:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn365(m, Z, d)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	h = Fn1349(m, l0, l1, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if s == 0 {
		goto h
	}
	B = Fn27955(m, s)
	a = m.M
	C = 0
	if C < B {
		goto i
	}
	D = C
j:
	e = D
k:
	b = Fn9485(m, e&-8+24)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	E = b + 16
	if e != 0 {
		goto l
	}
m:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(e+E))) = uint8(F)
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if G == F {
		goto n
	}
	t = G
o:
	u = *(*int32)(unsafe.Add(a, uint32(p)+16))
	af = *(*int32)(unsafe.Add(a, uint32(p)+12))
	H = *(*int32)(unsafe.Add(a, uint32(u+(af|t)<<2)))
	if H == -1 {
		goto p
	}
	v = H + u
	I = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if I == b {
		x = v
		goto d
	}
	i = v
	j = I
q:
	ag = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ag != t {
		goto c
	}
	if j == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if J != ah {
		goto c
	}
	ai = Fn27942(m, j+16, b+16, J)
	a = m.M
	if ai == 0 {
		x = i
		goto d
	}
c:
	K = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if K == -1 {
		goto r
	}
	w = K + u
	L = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if L != b {
		i = w
		j = L
		goto q
	}
	x = w
d:
	k = x
e:
	if k == 0 {
		goto s
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	O = an
t:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ao&64 != 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	P = ap - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P != 0 {
		goto f
	}
	Fn9438(m, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
f:
	if g != 0 {
		goto u
	}
	Q = h
v:
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if l == 0 {
		goto w
	}
	if l == 0 {
		goto x
	}
	R = Fn27955(m, l)
	a = m.M
	S = 0
	if S < R {
		goto y
	}
	T = S
z:
	U = T
A:
	V = l
	W = U
B:
	if h != 0 {
		goto C
	}
	f = g
D:
	if h != 0 {
		goto E
	}
	n = A
F:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	ar = Fn11290(m, O, V, W, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if r != 0 {
		d = r
		g = f
		A = n
		goto g
	}
	if f == 0 {
		goto b
	}
	if q == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)+28))
	X = 0
	*(*int32)(unsafe.Add(a, uint32(at)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = X
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = n
b:
	m.G0 = c + 16
	return
a:
	return
h:
	e = 0
	goto k
i:
	D = B
	goto j
l:
	base.MemoryCopy(m, E, s, e)
	goto m
n:
	ad = Fn11765(m, b)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = ae
	goto o
p:
	k = 0
	goto e
r:
	k = 0
	goto e
s:
	y = Fn9462(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	N = 0
	Fn11252(m, y, N, 726, N)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	al = Fn11284(m, p, b, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	O = y
	goto t
u:
	Q = g
	goto v
w:
	V = 9355702
	W = 0
	goto B
x:
	U = 0
	goto A
y:
	T = R
	goto z
C:
	f = Q
	goto D
E:
	n = h
	goto F
}
func Fn1502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, c, x, f, ar, y, N, as, at, z, A, au, O, B, P, i int32
	var j, av, Q, aw, ax, R, C, S, D, k, ay, T, az, aA, E, F int32
	var aB, U, G, V, l, n, aC, W, aD, aE, X, H, Y, I, o, aF int32
	var p, aG, Z, aH, aa, ab, aI, aJ, g, q, ac, aK, r, aL, ad, aM int32
	var aN, aO, aP, e, aQ, ae, af, ag, s, aR, ah, aS, ai, aj, aT, aU int32
	var h, t, ak, aV, u, aW, al, aX, aY, aZ, a0, d, b, v, a1, a2 int32
	var am, a3, J, a4, a5, a6, a7, a8, K, a9, ba, bb, an, bc, ao, bd int32
	var L, be, bf, bg, bh, bi, bj, bk, bl, bm, ap, bn, bo, bp, w int32
	_, _, _ = as, az, bl
	aq = m.G0
	c = aq - 16
	m.G0 = c
	x = l0 - 8
	f = *(*int32)(unsafe.Add(a, uint32(x)))
	if f == 0 {
		goto d
	}
	if l3 != 0 {
		goto t
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if T == 0 {
		goto u
	}
	E = T
v:
	F = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	U = *(*int32)(unsafe.Add(a, uint32(F+(aB|E)<<2)))
	if U == -1 {
		goto w
	}
	G = U + F
	V = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if V == l1 {
		I = G
		goto k
	}
	l = G
	n = V
x:
	aC = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aC != E {
		goto e
	}
	if n == 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if W != aD {
		goto e
	}
	aE = Fn27942(m, n+16, l1+16, W)
	a = m.M
	if aE == 0 {
		I = l
		goto k
	}
e:
	X = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if X == -1 {
		goto y
	}
	H = X + F
	Y = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if Y != l1 {
		l = H
		n = Y
		goto x
	}
	I = H
k:
	o = I
l:
	if o == 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aG = m.G0
	Z = aG - 16
	m.G0 = Z
	aH = *(*int32)(unsafe.Add(a, uint32(p)+112))
	if aH != 0 {
		goto z
	}
A:
	ab = 0
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aI != 0 {
		e = ab
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aJ == 0 {
		e = ab
		goto a
	}
	e = -1
a:
	m.G0 = Z + 16
	b = e
	v = aF
m:
	a1 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if a1 == 0 {
		goto B
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ao
	bd = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bd
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if ao&65280 != 0 {
		goto C
	}
D:
	bf = *(*int32)(unsafe.Add(a, _consts[13]))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	bi = Fn10065(m, b, c, int32(uint32(bh)>>31))
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	if bi == 0 {
		goto E
	}
	bk = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bl = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, l0-16, c)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	ap = l2
F:
	Fn11796(m, c)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	w = ap
f:
	m.G0 = c + 16
	return w
d:
	bo = Fn11554(m, l0, l1, l2, l3)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	w = bo
	goto f
n:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aR = m.G0
	ah = aR - 16
	m.G0 = ah
	aS = *(*int32)(unsafe.Add(a, uint32(s)+112))
	if aS != 0 {
		goto G
	}
H:
	aj = 0
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aT != 0 {
		d = aj
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aU == 0 {
		d = aj
		goto c
	}
	d = -1
c:
	m.G0 = ah + 16
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = d
	b = d
	v = ag
	goto m
I:
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af != 0 {
		b = af
		v = y
		goto m
	}
	ag = y
	goto n
J:
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(l3))) = aQ
	ag = ae
	goto n
t:
	ar = *(*int32)(unsafe.Add(a, uint32(l3)))
	if f == ar {
		goto K
	}
L:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if N == 0 {
		goto M
	}
	z = N
N:
	A = *(*int32)(unsafe.Add(a, uint32(f)+16))
	au = *(*int32)(unsafe.Add(a, uint32(f)+12))
	O = *(*int32)(unsafe.Add(a, uint32(A+(au|z)<<2)))
	if O == -1 {
		goto O
	}
	B = O + A
	P = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if P == l1 {
		D = B
		goto o
	}
	i = B
	j = P
P:
	av = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if av != z {
		goto g
	}
	if j == 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if Q != aw {
		goto g
	}
	ax = Fn27942(m, j+16, l1+16, Q)
	a = m.M
	if ax == 0 {
		D = i
		goto o
	}
g:
	R = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if R == -1 {
		goto Q
	}
	C = R + A
	S = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if S != l1 {
		i = C
		j = S
		goto P
	}
	D = C
o:
	k = D
p:
	if k != 0 {
		goto J
	}
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(l3)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = ay
	goto d
K:
	y = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if y != 0 {
		goto I
	}
	goto L
M:
	as = Fn11765(m, l1)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = at
	goto N
O:
	k = 0
	goto p
Q:
	k = 0
	goto p
u:
	az = Fn11765(m, l1)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = aA
	goto v
w:
	o = 0
	goto l
y:
	o = 0
	goto l
R:
	g = *(*int32)(unsafe.Add(a, uint32(aa)))
	q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if q&14 == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, _consts[14]))
	if ac == 0 {
		goto S
	}
	r = ac
T:
	aL = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if aL == r {
		goto h
	}
	if q&8 != 0 {
		goto U
	}
V:
	if q&4 != 0 {
		goto W
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g)+32))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+20))
	aP = Fn11543(m, aO, r)
	a = m.M
	if aP == 0 {
		goto q
	}
h:
	e = g
	goto a
z:
	aa = Fn11323(m, p+88, l1)
	a = m.M
	if aa != 0 {
		goto R
	}
	goto A
q:
	e = -1
	goto a
S:
	aK = Fn10026(m)
	a = m.M
	r = aK
	goto T
U:
	ad = Fn11542(m, r, p, l1)
	a = m.M
	if ad != 0 {
		goto X
	}
	if q&1 != 0 {
		goto h
	}
	goto V
X:
	e = ad
	goto a
W:
	aM = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if aM != p {
		e = 0
		goto a
	}
	goto q
Y:
	h = *(*int32)(unsafe.Add(a, uint32(ai)))
	t = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if t&14 == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, _consts[14]))
	if ak == 0 {
		goto Z
	}
	u = ak
aa:
	aW = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if aW == u {
		goto i
	}
	if t&8 != 0 {
		goto ab
	}
ac:
	if t&4 != 0 {
		goto ad
	}
	aY = *(*int32)(unsafe.Add(a, uint32(h)+32))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+20))
	a0 = Fn11543(m, aZ, u)
	a = m.M
	if a0 == 0 {
		goto r
	}
i:
	d = h
	goto c
G:
	ai = Fn11323(m, s+88, l1)
	a = m.M
	if ai != 0 {
		goto Y
	}
	goto H
r:
	d = -1
	goto c
Z:
	aV = Fn10026(m)
	a = m.M
	u = aV
	goto aa
ab:
	al = Fn11542(m, u, s, l1)
	a = m.M
	if al != 0 {
		goto ae
	}
	if t&1 != 0 {
		goto i
	}
	goto ac
ae:
	d = al
	goto c
ad:
	aX = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if aX != s {
		d = 0
		goto c
	}
	goto r
B:
	if b == 0 {
		goto j
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if a2&28 == 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, _consts[14]))
	if am == 0 {
		goto af
	}
	J = am
ag:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if J == a4 {
		goto ah
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if a5&8 == 0 {
		goto ai
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+20))
	a8 = Fn11543(m, a7, J)
	a = m.M
	K = a8
s:
	if K != 0 {
		goto j
	}
	Fn10064(m, b, 8405037)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	w = 25636040
	goto f
j:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	an = 16
	Fn10061(m, bb+an, l1+an)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	w = 25636040
	goto f
af:
	a3 = Fn10026(m)
	a = m.M
	J = a3
	goto ag
ah:
	K = 1
	goto s
ai:
	K = 0
	goto s
b:
	return 0
C:
	be = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = be + 1
	goto D
E:
	ap = 25636040
	goto F
}
func Fn1523(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var T, x, i, j, y, z, U, f, A, B, d, o, k, V, p, q int32
	var g, C, r, D, s, E, t, F, G, H, u, W, I, v, J, K int32
	var l, X, e, Y, n, Z, aa, ab, ac, L, N, ad, ae, O, P, af int32
	var ag, ah, ai, h, aj, Q, ak, al, am, an, ao, c int32
	var b, R, w, S float64
	T = m.G0
	x = 16
	i = T - x
	m.G0 = i
	j = l0 - x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if y == 10 {
		goto g
	}
	f = l1
	A = y
h:
	switch A&255 - 4 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	an = *(*int32)(unsafe.Add(a, uint32(am)+4))
	Fn11870(m, an, f, 3)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	c = 0
b:
	m.G0 = i + 16
	return c
j:
	b = *(*float64)(unsafe.Add(a, uint32(f)))
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(b)<<1) {
		goto l
	}
	if base.F64_lt(b, float64(-2.147483648e+09))|base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		goto m
	}
	h = base.I32_trunc_sat_f64_s(b)
f:
	if base.F64_lt(b, float64(-2.147483648e+09)) != 0 {
		goto d
	}
	if base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		goto d
	}
	if base.F64_eq(b, base.F64_convert_i32_s(h)) != 0 {
		goto d
	}
	Fn11643(m, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
d:
	Q = 0
	if h < Q {
		c = Q
		goto b
	}
	ak = Fn1336(m, j)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	c = base.B2i32(h < ak)
	goto b
i:
	O = 0
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if P < O {
		c = O
		goto b
	}
	af = Fn1336(m, j)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	c = base.B2i32(P < af)
	goto b
k:
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	o = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if 57 < o {
		n = d
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if o <= 47 {
		goto n
	}
o:
	p = d + 16
	q = i + 12
	g = 0
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	r = base.B2i32(C == 45)
	D = p + r
	s = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	if base.B2i32(s == 48)&base.B2i32(2 <= uint32(k)) != 0 {
		e = g
		goto c
	}
	E = k - r
	if 10 < E {
		e = g
		goto c
	}
	if base.B2i32(E == 10)&base.B2i32(51 <= s) != 0 {
		e = g
		goto c
	}
	t = s - 48
	*(*int32)(unsafe.Add(a, uint32(q))) = t
	if C == 45 {
		goto p
	}
	F = 1
q:
	if k != F {
		goto r
	}
	l = t
s:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if X == 45 {
		goto t
	}
	if l < 0 {
		e = g
		goto c
	}
u:
	e = 1
c:
	if e != 0 {
		goto v
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	n = Y
e:
	Z = *(*int32)(unsafe.Add(a, uint32(B)+36))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	ab = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, B, n, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	c = ab
	goto b
g:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	f = z + 8
	A = U
	goto h
v:
	L = 0
	N = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if N < L {
		c = L
		goto b
	}
	ad = Fn1336(m, j)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	c = base.B2i32(N < ad)
	goto b
n:
	if o != 45 {
		n = d
		goto e
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if uint32((V-58)&255) < 246 {
		n = d
		goto e
	}
	goto o
p:
	F = 2
	goto q
r:
	G = r ^ -1 + k
	H = t
	u = D + 1
w:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	I = (W - 48) & 255
	if 9 < uint32(I) {
		e = g
		goto c
	}
	v = H*10 + I
	*(*int32)(unsafe.Add(a, uint32(q))) = v
	J = 1
	K = G - J
	if K != 0 {
		G = K
		H = v
		u = u + J
		goto w
	}
	l = v
	goto s
t:
	if l-1 < 0 {
		e = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 0 - l
	goto u
a:
	return 0
l:
	Fn11644(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	h = 0
	goto f
m:
	Fn11644(m, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	R = float64(4.294967296e+09)
	w = base.F64_copysign(base.F64_sub(b, base.F64_mul(base.F64_trunc(base.F64_mul(b, float64(2.3283064365386963e-10))), R)), b)
	if base.F64_lt(w, float64(0)) != 0 {
		goto x
	}
	S = w
y:
	h = base.I32_trunc_sat_f64_u(S)
	goto f
x:
	S = base.F64_add(base.F64_ceil(w), R)
	goto y
}
func Fn1579(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ae, n, o, aH, g, y, aI, z, A, af, aJ, ag, ah, ai, B, C int32
	var aK, D, aj, E, F, ak, aL, G, al, aM, b, p, q, r, aN, d int32
	var H, aO, aP, I, J, am, aQ, an, ao, ap, K, L, aR, N, aq, s int32
	var e, O, aS, aT, aU, P, k, Q, R, S, aV, aW, ar, as, aX, at int32
	var aY, aZ, l, T, h, a0, i, t, a1, j, U, a2, V, W, au, a3 int32
	var av, aw, ax, X, Y, a4, Z, ay, aa, ab, az, a5, ac, aA, a6, u int32
	var aB, f, ad, aC, aD, a7, a8, a9, ba, aE, c, bb, bc, bd, be, aF int32
	var bf, bg, aG int32
	var v, w, x int64
	ae = m.G0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = *(*int32)(unsafe.Add(a, _consts[15]))
	aH = m.G0
	g = aH - 32
	v = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(g))) = v
	y = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if y == 0 {
		goto m
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if aI != 0 {
		goto n
	}
	F = 0
o:
	ak = F + 1
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l1+F))))
	if aL == y {
		F = ak
		goto o
	}
	G = ak - 1
c:
	al = G + l1
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if aM == 0 {
		u = n
		goto a
	}
	if n == 0 {
		u = n
		goto a
	}
	b = al
	p = o
	q = n
	r = ae
p:
	aN = m.G0
	d = aN - 32
	m.G0 = d
	H = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if H != 0 {
		goto q
	}
r:
	aP = Fn27947(m, b, base.I32_extend8_s(H))
	a = m.M
	s = aP
b:
	m.G0 = d + 32
	e = s - b
	if l2 != 0 {
		goto s
	}
	aZ = Fn11250(m, l0, b, e)
	a = m.M
	l = aZ
	T = r
d:
	h = b + e
	if l == 0 {
		i = q
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if a0 == 0 {
		i = q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	i = q - 1
e:
	t = *(*int32)(unsafe.Add(a, _consts[15]))
	a1 = m.G0
	j = a1 - 32
	x = 0
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(j))) = x
	U = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if U == 0 {
		goto t
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if a2 != 0 {
		goto u
	}
	ab = 0
v:
	az = ab + 1
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(h+ab))))
	if a5 == U {
		ab = az
		goto v
	}
	ac = az - 1
f:
	aA = ac + h
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if a6 == 0 {
		u = i
		goto a
	}
	if i != 0 {
		b = aA
		p = t
		q = i
		r = T
		goto p
	}
	u = i
a:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aB == 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ad = 24
	aC = aB * ad
	aD = aC - ad
	a7 = base.I32_div_u_s(aD, ad)
	if a7&1 == 0 {
		goto w
	}
	aE = f
x:
	if uint32(aD) < 24 {
		goto g
	}
	c = aE
y:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if bb == 0 {
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if bc != 0 {
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c+20)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
h:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(c+32))))
	if be == 0 {
		goto i
	}
	aF = c + 24
	bf = *(*int32)(unsafe.Add(a, uint32(aF)))
	if bf != 0 {
		goto i
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c+44)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = bg
i:
	aG = c + 48
	if aG != aC+f {
		c = aG
		goto y
	}
g:
	m.G0 = ae
	return base.B2i32(u == 0)
m:
	G = 0
	goto c
n:
	z = o + 1
	A = y
z:
	af = g + int32(uint32(A)>>3)&28
	aJ = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(af))) = int32(int64(aJ) | int64(ag<<(uint(A)%32)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ah != 0 {
		z = z + ag
		A = ah
		goto z
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ai == 0 {
		E = l1
		goto j
	}
	B = l1
	C = ai
A:
	aK = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(C)>>3)&28)))
	if int32(uint32(aK)>>(uint(C)%32))&1 == 0 {
		E = B
		goto j
	}
	D = B + 1
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aj != 0 {
		B = D
		C = aj
		goto A
	}
	E = D
j:
	G = E - l1
	goto c
B:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(d))) = w
	I = p + 1
	J = H
C:
	am = d + int32(uint32(J)>>3)&28
	aQ = *(*int32)(unsafe.Add(a, uint32(am)))
	an = 1
	*(*int32)(unsafe.Add(a, uint32(am))) = int32(int64(aQ) | int64(an<<(uint(J)%32)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ao != 0 {
		I = I + an
		J = ao
		goto C
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ap == 0 {
		s = b
		goto b
	}
	K = b
	L = ap
D:
	aR = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(L)>>3)&28)))
	if int32(uint32(aR)>>(uint(L)%32))&1 != 0 {
		s = K
		goto b
	}
	N = K + 1
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if aq != 0 {
		K = N
		L = aq
		goto D
	}
	s = N
	goto b
q:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if aO != 0 {
		goto B
	}
	goto r
s:
	O = e + 1
	aS = base.B2i32(uint32(O) < 32769)
	if aS == 0 {
		goto E
	}
	P = r - (e+16)&-16
	m.G0 = P
	k = P
	Q = P
F:
	if e != 0 {
		goto G
	}
H:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(k+e))) = uint8(aX)
	at = Fn11250(m, l0, k, e)
	a = m.M
	if uint32(O) < 32769 {
		l = at
		T = Q
		goto d
	}
	Fn9438(m, k)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto I
	}
	l = at
	T = Q
	goto d
E:
	aT = Fn9485(m, O)
	a = m.M
	aU = m.ExcPending
	if aU == 0 {
		k = aT
		Q = r
		goto F
	}
I:
	return 0
G:
	R = b
	S = k
J:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+uint32(_consts[16]))))
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(aW)
	ar = 1
	as = R + ar
	if uint32(as) < uint32(b+e) {
		R = as
		S = S + ar
		goto J
	}
	goto H
t:
	ac = 0
	goto f
u:
	V = t + 1
	W = U
K:
	au = j + int32(uint32(W)>>3)&28
	a3 = *(*int32)(unsafe.Add(a, uint32(au)))
	av = 1
	*(*int32)(unsafe.Add(a, uint32(au))) = int32(int64(a3) | int64(av<<(uint(W)%32)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if aw != 0 {
		V = V + av
		W = aw
		goto K
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ax == 0 {
		aa = h
		goto k
	}
	X = h
	Y = ax
L:
	a4 = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(Y)>>3)&28)))
	if int32(uint32(a4)>>(uint(Y)%32))&1 == 0 {
		aa = X
		goto k
	}
	Z = X + 1
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if ay != 0 {
		X = Z
		Y = ay
		goto L
	}
	aa = Z
k:
	ac = aa - h
	goto f
w:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if a8 == 0 {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a9 != 0 {
		goto l
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f))) = ba
l:
	aE = f + 24
	goto x
}
func Fn1673(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, c, f, o, h, p, j, v, w, x, y, z, q, A, B int32
	var C, b, k, r, D, E, F, G, H, l, I, J, g, K, L, N int32
	var O, s, P, i, Q, n, R, S, d, T, U, e, V int32
	t = m.G0
	m.G0 = t - 32
	u = m.G0
	if u < 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(f)+16))
	h = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if h == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1127
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = o
	e = h
a:
	V = m.G0
	m.G0 = V + 32
	return e
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(f)+12))
	j = *(*int32)(unsafe.Add(a, uint32(p)+40))
	if j == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = Fn2963(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1127
	U = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = U
	e = d
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1127
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = *(*int32)(unsafe.Add(a, uint32(p)+48))
	x = *(*int32)(unsafe.Add(a, uint32(w)+24))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, v, x, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if B&4 != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if C != 0 {
		goto c
	}
	if q != 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	r = *(*int32)(unsafe.Add(a, uint32(k)+12))
	D = *(*int32)(unsafe.Add(a, uint32(r)+48))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if E == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1127
	l = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if l != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = Fn2963(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = g
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = L
	N = *(*int32)(unsafe.Add(a, uint32(r)+48))
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	s = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = s
	P = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = P
	i = g
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	e = i
	goto a
b:
	return 0
c:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if n == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	e = R
	goto a
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if F != 0 {
		G = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, uint32(l0))) = G
		H = *(*int32)(unsafe.Add(a, uint32(b)))
		e = H
		goto a
	}
	e = 0
	goto a
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = I
	i = l
	goto i
j:
	e = 0
	goto a
}
func Fn1787(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b int64
	var f, g, h, i, j, k, l, n, o, p, q, r, d, s, c, t int32
	var u, v, w, x, y, z, A, B, C, D, e, E, F, G int32
	b = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if f&8 != 0 {
		goto d
	}
	if b != 0 {
		goto e
	}
f:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if E&64 == 0 {
		goto c
	}
g:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	G = F ^ -1
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(G)
c:
	return 0
d:
	if b != 0 {
		goto h
	}
i:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if s&64 != 0 {
		goto g
	}
	goto c
h:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	switch g&7 - 1 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	default:
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	d = h & base.I32_wrap_i64(b)
a:
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(d)
	goto i
p:
	if b&65535 == 0 {
		goto q
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	r = base.I32_rem_u_s(q, base.I32_wrap_i64(b)&65535)
	d = r
	goto a
o:
	if b&65535 == 0 {
		goto r
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	p = base.I32_div_u_s(o, base.I32_wrap_i64(b)&65535)
	d = p
	goto a
n:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	d = n * base.I32_wrap_i64(b)
	goto a
m:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	d = l - base.I32_wrap_i64(b)
	goto a
l:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	d = k + base.I32_wrap_i64(b)
	goto a
k:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	d = j ^ base.I32_wrap_i64(b)
	goto a
j:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	d = i | base.I32_wrap_i64(b)
	goto a
r:
	return -1
q:
	return -1
e:
	c = base.I32_wrap_i64(b)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	switch t&7 - 1 {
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
	case 5:
		goto x
	case 6:
		goto y
	default:
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	e = u & c
b:
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(e)
	goto f
y:
	if c&65535 == 0 {
		goto z
	}
	C = int32(*(*int16)(unsafe.Add(a, uint32(l0))))
	D = base.I32_rem_s(C, base.I32_extend16_s(c))
	e = D
	goto b
x:
	if c&65535 == 0 {
		goto A
	}
	A = int32(*(*int16)(unsafe.Add(a, uint32(l0))))
	B = base.I32_div_s(A, base.I32_extend16_s(c))
	e = B
	goto b
w:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	e = z * c
	goto b
v:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	e = y - c
	goto b
u:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	e = x + c
	goto b
t:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	e = w ^ c
	goto b
s:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	e = v | c
	goto b
A:
	return -1
z:
	return -1
}
func Fn1808(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, u, b, h, p, v, i, w, x, q, y, z, e, r, A, s int32
	var B, C, j, k, l, n, D, E, d, f, F, g, o, G, H, I int32
	var J, t, K, L, N int32
	c = 0
	u = m.G0
	b = u - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 516
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(h-4) <= 4294967292 {
		goto g
	}
	if h == 1 {
		d = c
		goto b
	}
	i = l0 - -64
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if w == 4 {
		goto h
	}
	q = 2
	y = Fn9548(m, i, b+12, q)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto d
	}
	j = 9
	k = i
	l = q
	n = 0
e:
	Fn9525(m, j, l, 0, n, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
f:
	m.G0 = b + 16
	return
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(f-512) < 12 {
		goto c
	}
	if f == 1024 {
		goto c
	}
	if uint32(f-256) < 22 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	Fn8924(m, 0, 2, 8958707, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto f
i:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	d = E
	goto b
g:
	p = 1
	Fn9524(m, p, 3)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		j = p
		k = c
		l = c
		n = 0
		goto e
	}
a:
	return
d:
	if h != 3 {
		d = c
		goto b
	}
	e = l0 + 80
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if r == 7 {
		goto i
	}
	if r == 4 {
		goto j
	}
	s = 3
	B = Fn9548(m, e, b+8, s)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		d = c
		goto b
	}
	j = 9
	k = e
	l = s
	n = 8
	goto e
h:
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	goto d
j:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	d = c
	goto b
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if o&255 == 7 {
		goto k
	}
	if o&65280 != 0 {
		goto l
	}
m:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	t = o
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn1806(m, l1, K, d, L, 3)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto f
k:
	G = Fn11278(m, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	t = 775
	goto n
l:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
	goto m
}
func Fn2322(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, f, q, r, s, t, e, g, u, i, v, j, w, x, k int32
	var c, d, y, l, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, n, N, o, O, P, Q, R, S, T, U, V, W, h, X, Y int32
	var Z, aa, ab int32
	_, _, _, _, _, _, _ = w, B, F, O, R, V, aa
	p = m.G0
	b = p - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto c
	}
	s = Fn11253(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	e = f - 16
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if u != 0 {
		goto d
	}
	n = g
e:
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	o = 0
	O = Fn10001(m, o, o, 8894567, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	m.G0 = b + 32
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
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = Fn11300(m, Q, b+8)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4
	T = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = Fn11300(m, U, b+8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	h = Fn11536(m, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = Y + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = Fn11300(m, Z, b+8)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
d:
	i = f - 8
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if v&1 != 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	c = Fn27955(m, k)
	a = m.M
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
		goto h
	}
i:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(c+l))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = Fn11300(m, A, b+8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = Fn11300(m, E, b+8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+20))
	J = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, e, b+28, b+8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	n = L
	goto e
g:
	j = 0
	w = Fn9980(m, j, 8894512, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
h:
	base.MemoryCopy(m, l, k, c)
	goto i
}
func Fn2391(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, v, g, i, w, p, j, x, k, b, y, q, r, h, z, l int32
	var A, s, B, n, t, C, e, D, E, f, F, G, d, H, u, I int32
	var J, c int32
	o = 0
	v = m.G0
	g = v - 16
	m.G0 = g
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if i&1 != 0 {
		c = o
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = base.I32_extend16_s(i)
	if p < 0 {
		goto e
	}
	j = p >> 5
f:
	if 715827883 <= j {
		goto g
	}
	if uint32(i) <= 31 {
		goto h
	}
	k = j * 3
	b = Fn9485(m, k&-8+24)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	r = b + 16
	h = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if h&17 != 0 {
		l = q
		goto c
	}
	if h&2 != 0 {
		l = l0 + 6
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = z
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h < 0 {
		goto i
	}
	s = h >> 5
j:
	Fn26912(m, r, k+1, g+12, l, s, -1, l1)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < B {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)+12))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if D&64 != 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if E != 1 {
		goto d
	}
	f = Fn9490(m, b, 1, e, 24)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	G = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = G & -513
	c = f
a:
	m.G0 = g + 16
	return c
e:
	j = w
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	c = o
	goto a
h:
	x = *(*int32)(unsafe.Add(a, _consts[10]))
	c = x
	goto a
b:
	return 0
i:
	s = A
	goto j
k:
	n = 0
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t&64 != 0 {
		c = n
		goto a
	}
	if t&128 != 0 {
		goto l
	}
	Fn9438(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	c = n
	goto a
l:
	Fn27978(m, b)
	a = m.M
	c = n
	goto a
d:
	d = Fn9485(m, e&-8+24)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	u = e + 1
	if u != 0 {
		goto m
	}
n:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if I&64 != 0 {
		c = d
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J - 1
	c = d
	goto a
m:
	base.MemoryCopy(m, d+16, r, u)
	goto n
}
func Fn2506(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, d, b, z, A, B, C, h, D, E, F, i, j, G, H, k int32
	var I, l, J, n, K, L, N, g, o, p, O, q, r, P, Q, R int32
	var s, c, t, S, u, T, v, w, x, U, V, y, f, W, X, Y int32
	var Z, aa int32
	e = 0
	d = m.G0
	b = d + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	Fn2371(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	C = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(d+-32))) = d + -12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d + -20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d + -4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d + -8
	if B == 8 {
		goto d
	}
	h = 0
e:
	D = Fn9561(m, A, h, 9286300, d+-48)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D == -1 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+44))
	i = *(*int32)(unsafe.Add(a, uint32(F)))
	j = i - 32
	Fn2371(m, j)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(i-24)))
	if H == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if l == 0 {
		goto g
	}
	n = Fn11630(m, l, d+-21)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
	if L == 1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(u) < uint32(n) {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if T != 0 {
		goto j
	}
	v = 0
k:
	w = u
	x = v
l:
	U = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn2507(m, j, U, w, x, 0, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if y == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(y)))
	W = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if W != 0 {
		goto m
	}
	Fn11797(m, f+8)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 4
	aa = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aa
c:
	m.G0 = b - -64
	return
b:
	return
d:
	h = l0 + 16
	goto e
f:
	k = 0
	Fn11869(m, k, 8597651, k)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto c
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+56))
	w = J
	x = 0
	goto l
h:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if o == 10 {
		goto n
	}
	q = g
	r = o
o:
	switch r&255 - 2 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto u
	case 6:
		goto v
	case 7:
		goto w
	case 8, 9, 13, 15:
		goto x
	case 10:
		goto y
	case 11:
		goto z
	case 12:
		goto A
	case 14:
		goto B
	case 16:
		goto C
	case 17:
		goto D
	default:
		s = 8710061
	}
E:
	c = s
a:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	if N == 8 {
		goto F
	}
	t = 3
G:
	Fn9532(m, t, 8678729, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	goto c
C:
	s = 8704188
	goto E
q:
	c = 8779819
	goto a
p:
	c = 8799752
	goto a
x:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	c = 8493834
	goto a
B:
	c = 8894789
	goto a
A:
	c = 8890053
	goto a
u:
	c = 8414624
	goto a
z:
	c = 8837936
	goto a
y:
	c = 8838188
	goto a
w:
	c = 8868385
	goto a
t:
	c = 8757634
	goto a
s:
	c = 8493975
	goto a
r:
	c = 8459706
	goto a
v:
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+16))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	c = R + 16
	goto a
n:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	q = p + 8
	r = O
	goto o
F:
	t = 2
	goto G
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
j:
	v = d + -16
	goto k
m:
	X = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn9634(m, f, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn2651(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, v, b, w, x, n, y, e, z, A, o, B, C, f, D, E int32
	var p, F, G, g, H, I, q, J, K, h, i, r, s, t, u, L int32
	var j, k, d, N, O, P, Q, R, S, l, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad int32
	_ = Y
	c = 0
	v = m.G0
	b = v - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	Fn2371(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != 3 {
		goto e
	}
	e = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 4 {
		goto f
	}
	o = 1
	B = Fn9548(m, e, b+12, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		h = e
		i = o
		goto c
	}
g:
	f = l0 - -64
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if D == 4 {
		goto h
	}
	p = 2
	F = Fn9548(m, f, b+8, p)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		h = f
		i = p
		goto c
	}
i:
	g = l0 + 80
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if H == 4 {
		goto j
	}
	q = 3
	J = Fn9548(m, g, b+4, q)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto d
	}
	h = g
	i = q
c:
	r = h
	s = i
	t = 9
k:
	u = 0
	Fn9525(m, t, s, u, u, r)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
d:
	j = *(*int32)(unsafe.Add(a, _consts[18]))
	k = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	d = Fn25405(m, 256)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if d == 0 {
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l = Fn23250(m, d, Q, R, S, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	V = Fn2649(m, l, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto m
	}
n:
	X = *(*int32)(unsafe.Add(a, _consts[20]))
	Y = Fn9569(m, l1, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint8)(unsafe.Add(a, _consts[19])) = uint8(k)
	*(*int32)(unsafe.Add(a, _consts[18])) = j
	*(*int32)(unsafe.Add(a, uint32(aa-8))) = d
	goto b
e:
	n = 3
	Fn9524(m, n, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	r = c
	s = c
	t = 1
	goto k
f:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	goto g
h:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	goto i
j:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	goto d
m:
	*(*int32)(unsafe.Add(a, _consts[18])) = j
	*(*uint8)(unsafe.Add(a, _consts[19])) = uint8(k)
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	m.T0[ac].(func(*base.Module, int32))(m, l)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
l:
	O = Fn2649(m, d, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = j
	*(*uint8)(unsafe.Add(a, _consts[19])) = uint8(k)
	goto b
}
func Fn2657(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, x, b, y, z, A, B, o, C, D, E, h, i, F, p, q int32
	var r, G, s, c, e, H, j, k, t, u, l, I, J, v, K, w int32
	var L, N, f, g, d, O, P, Q, R, S, T, U, V int32
	n = 0
	x = m.G0
	b = x - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	Fn2371(m, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	B = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 156
	if A == 8 {
		goto d
	}
	o = 0
e:
	C = Fn9561(m, z, o, 8719011, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == -1 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = *(*int32)(unsafe.Add(a, uint32(E)))
	i = h - 16
	Fn2371(m, i)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	p = h - 8
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+156))
	c = h - 12
	e = Fn24994(m, q, s, b+16, 64, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	j = b + 16
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 15 {
		f = e
		g = k
		d = j
		goto c
	}
	if e < 64 {
		f = e
		g = k
		d = j
		goto c
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	u = e + 1
	l = Fn9488(m, u, 2, t)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	v = Fn24994(m, J, s, l, u, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if w <= 0 {
		goto g
	}
	Fn9438(m, l)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	f = v
	g = N
	d = j
c:
	*(*int32)(unsafe.Add(a, _consts[22])) = g
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < O {
		goto h
	}
	Q = Fn2365(m, d, f, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if b+16 != d {
		goto i
	}
j:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[22])) = T
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < U {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q
b:
	m.G0 = b + 160
	return
a:
	return
d:
	o = l0 + 16
	goto e
f:
	r = 0
	Fn11869(m, r, 8597536, r)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
g:
	f = v
	g = w
	d = l
	goto c
h:
	Fn2379(m, i, 8782789)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	Fn9438(m, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto j
k:
	Fn2379(m, i, 9163981)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2730(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, z, b, A, l, n, B, h, C, o, p, D, E, q, r, s int32
	var t, F, G, u, H, c, v, I, J, w, K, L, N, O, P, Q int32
	var d, x, R, S, i, T, j, y, U, e, f, V, W, k int32
	_ = O
	g = 0
	z = m.G0
	b = z - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	Fn2371(m, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(l) {
		goto e
	}
	if l == 0 {
		goto c
	}
	h = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C == 4 {
		goto f
	}
	p = 1
	D = Fn9548(m, h, b+12, p)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto g
	}
	q = 9
	r = h
	s = p
h:
	t = 0
	Fn9525(m, q, s, t, t, r)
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
	c = l0 + 16
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn2371(m, v-40)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(v-32)))
	if J == 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = *(*int32)(unsafe.Add(a, _consts[23]))
	O = Fn9569(m, l1, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = Q - 8
	x = Fn9468(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	Fn11458(m, x)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = T
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = i
	if y&65280 != 0 {
		goto j
	}
k:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = 0
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = 1944
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = 20840752
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(V)+80)) = f
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+112)) = L
	*(*int32)(unsafe.Add(a, uint32(k)+116)) = W - 40
	goto b
d:
	if uint32(u) < 3 {
		goto c
	}
	Fn9533(m, 1, 9026885, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = G
	goto d
e:
	n = 1
	Fn9524(m, 0, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	q = n
	r = g
	s = 0
	goto h
f:
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	u = o
	goto d
i:
	w = 0
	Fn11869(m, w, 8586021, w)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
j:
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = U + 1
	goto k
}
func Fn2753(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, y, z, A, B, C, D, E, F, G, g, l, H, n, I, o int32
	var J, K, L, N, O, P, i, p, j, q, d, Q, R, S, T, U int32
	var V, W, k, r, s, e, h, f, t, X, Y, Z, aa, u int32
	var c, v, ab, w, ac, ad, ae, af, ag, x int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	c = base.I64_extend_i32_s(l1)
	v = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if v <= c {
		goto e
	}
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	z = *(*int32)(unsafe.Add(a, uint32(y)+24))
	A = m.T0[z].(func(*base.Module, int32, int64, int32) int32)(m, b, c, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		h = -1
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+40))
	g = C
d:
	l = 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g + l
	H = *(*int32)(unsafe.Add(a, uint32(b)+48))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(H+g<<(uint(l)%32)))))
	if n&63488 != 55296 {
		e = n
		goto b
	}
	Fn26919(m, b, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+40))
	J = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if J <= o {
		goto g
	}
	i = o
h:
	p = 1
	j = i + p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	q = *(*int32)(unsafe.Add(a, uint32(b)+48))
	d = int32(*(*uint16)(unsafe.Add(a, uint32(q+i<<(uint(p)%32)))))
	if d&64512 != 55296 {
		e = d
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if Q <= j {
		goto i
	}
	k = j
	r = q
j:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r+k<<1))))
	if s&64512 != 56320 {
		e = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k + 1
	e = d<<10 + s - 56613888
b:
	h = e
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = h
	if h != -1 {
		goto k
	}
	u = -1
l:
	return u
m:
	w = c - v
	ac = int64(*(*int32)(unsafe.Add(a, uint32(b)+28)))
	if w <= ac {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+52))
	E = *(*int32)(unsafe.Add(a, uint32(D)+44))
	F = m.T0[E].(func(*base.Module, int32, int64) int32)(m, b, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = F
	goto d
e:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if c < ab {
		goto m
	}
	goto f
a:
	return 0
n:
	g = base.I32_wrap_i64(w)
	goto d
g:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+16))
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	L = *(*int32)(unsafe.Add(a, uint32(K)+24))
	N = m.T0[L].(func(*base.Module, int32, int64, int32) int32)(m, b, ad, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		h = -1
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+40))
	i = P
	goto h
i:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+16))
	R = *(*int32)(unsafe.Add(a, uint32(b)+52))
	S = *(*int32)(unsafe.Add(a, uint32(R)+24))
	T = m.T0[S].(func(*base.Module, int32, int64, int32) int32)(m, b, ae, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		e = d
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+48))
	W = *(*int32)(unsafe.Add(a, uint32(b)+40))
	k = W
	r = V
	goto j
k:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	t = *(*int32)(unsafe.Add(a, uint32(f)+40))
	X = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if t <= X {
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)+52))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+40))
	ag = m.T0[Z].(func(*base.Module, int32) int64)(m, f)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	x = ag
p:
	u = base.I32_wrap_i64(x)
	goto l
o:
	af = *(*int64)(unsafe.Add(a, uint32(f)+32))
	x = af + base.I64_extend_i32_u(t)
	goto p
}
func Fn2850(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, v, e, g, d, l, w, n, o, x, p, i, y, q, r, s int32
	var j, h, t, z, u, b, c, A, k, B int32
	if l1 == 0 {
		k = l2
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if f < 0 {
		goto e
	}
	e = int32(*(*int8)(unsafe.Add(a, uint32(l1)+16)))
	g = e & 255
	d = 1
	if 0 <= e {
		b = g
		c = d
		goto a
	}
	if f == 1 {
		goto f
	}
	if 4294967264 <= uint32(e) {
		goto g
	}
	if uint32(e) < 4294967234 {
		goto h
	}
	h = d
	t = g & 31
i:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1+16+h))))
	u = (z ^ -128) & 255
	if 63 < uint32(u) {
		goto j
	}
	b = t<<6 | u
	c = h + 1
a:
	if c == f {
		k = b
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = 1
	Fn2372(m, 0, 9219614)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	return -1
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	return 0
d:
	*(*int32)(unsafe.Add(a, _consts[22])) = 1
	Fn2372(m, 0, 8844689)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	return -1
b:
	if uint32(k) < 1114112 {
		goto k
	}
	goto d
e:
	*(*int32)(unsafe.Add(a, _consts[22])) = 1
	Fn2372(m, 0, 9219779)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		return -1
	}
c:
	return 0
f:
	b = -1
	c = d
	goto a
g:
	if uint32(e) <= 4294967279 {
		goto l
	}
	if 4294967284 < uint32(e) {
		goto m
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	x = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(o)>>4))+uint32(_consts[24]))))
	p = g - 240
	if int32(uint32(x)>>(uint(p)%32))&1 == 0 {
		goto n
	}
	i = 2
	if f == i {
		goto o
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+18)))
	q = y ^ -128
	if 63 < uint32(q&255) {
		goto p
	}
	r = q
	s = o&63 | p<<6
	j = 3
q:
	if j == f {
		goto d
	}
	h = j
	t = r&255 | s<<6
	goto i
l:
	l = g & 15
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[25]))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	if int32(uint32(w)>>(uint(int32(uint32(n)>>5))%32))&1 != 0 {
		r = n & 63
		s = l
		j = 2
		goto q
	}
	b = -1
	c = d
	goto a
m:
	b = -1
	c = d
	goto a
n:
	b = -1
	c = d
	goto a
o:
	b = -1
	c = i
	goto a
p:
	b = -1
	c = i
	goto a
h:
	b = -1
	c = d
	goto a
j:
	b = -1
	c = h
	goto a
}
func Fn2983(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, l, c, h, e, d, n, f, o, p, x, q, g, y, r, z int32
	var A, s, B, i, t, j, u, v, C, k, D, w, E, F, G int32
	b = (l2 + 3) & -4
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l)))
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = l1 - 4
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(h) < uint32(d) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	f = h - d
	if n+f != l1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = b + f
	if uint32(p) < uint32(o) {
		goto d
	}
	if f == 4 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = (d - h + o) & -4
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
b:
	if uint32(b) < uint32(d) {
		goto f
	}
	k = Fn2981(m, l0, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if k == 0 {
		goto g
	}
	if d == 0 {
		goto c
	}
	if d == 0 {
		goto c
	}
	base.MemoryCopy(m, k, l1, d)
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn2955(m, w, w+4, E, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = G - 1
	return k
d:
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
		*(*int32)(unsafe.Add(a, uint32(e))) = b
		return l1
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f - 4
	return 0
e:
	x = *(*int32)(unsafe.Add(a, uint32(l)+8))
	q = (b + x + 7) & -4
	g = Fn3530(m, n, q)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if g == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	r = 4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b + r
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	return g + r
a:
	return 0
h:
	return 0
f:
	if b == 0 {
		goto i
	}
	i = (d - b) & -4
	if uint32(i) < 5 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	t = l1 + i
	j = 4
	u = i - j
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn2955(m, v, v+j, u, t+j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return l1
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A - 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn2955(m, s, s+4, d, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return 0
j:
	return l1
g:
	return 0
}
func Fn3276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, j, k, c, l, v, n, w, o, x, p, y, f, b, g, h int32
	var i, q, r, s, t, z, u, A, e int32
	d = l3
	if uint32(d) <= 127 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d != 8254 {
		goto d
	}
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + n
	w = 126
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(w)
	return n
c:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = j + k
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(d)
	return k
e:
	if uint32(l2) < uint32(c+2) {
		e = 254
		goto a
	}
	if uint32(d-65377) <= 62 {
		goto f
	}
	f = 255
	if d == 8722 {
		goto g
	}
	b = d
h:
	if 65510 < uint32(b) {
		e = f
		goto a
	}
	if uint32(b) <= 13261 {
		goto i
	}
	if uint32(b) < 19968 {
		e = f
		goto a
	}
	if uint32(b) < 40865 {
		goto j
	}
	if uint32(b) < 63785 {
		e = f
		goto a
	}
	if b == 65510 {
		e = f
		goto a
	}
	g = 25473984
	h = -127570
b:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(h+(g+b<<1)))))
	if i == 65535 {
		e = f
		goto a
	}
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + q
	r = 94
	s = base.I32_div_u_s(i&65535, r)
	t = 95
	z = s - t
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(z)
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + q
	A = i - s*r - t
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(A)
k:
	e = 2
a:
	return base.I32_extend8_s(e)
d:
	if d != 165 {
		goto e
	}
	l = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + l
	v = 92
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(v)
	return l
f:
	o = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + o
	x = 142
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(x)
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + o
	y = d - -64
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(y)
	goto k
g:
	b = 65293
	goto h
i:
	if uint32(b-167) < 939 {
		goto l
	}
	if uint32(b) <= 8207 {
		e = f
		goto a
	}
	g = 25422064
	h = -16416
	goto b
l:
	g = 25420176
	h = -334
	goto b
j:
	g = 25432176
	h = -39936
	goto b
}
func Fn3617(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, J, b, n, o, K, i, L, N, p, q, O, c, j, r, s int32
	var t, P, u, v, w, x, y, z, A, Q, R, f, g, S, T, B int32
	var U, V, W, X, k, C, D, l, Y, E, F, G, h, H, Z, aa int32
	var ab, I, ac, e int32
	d = 0
	J = m.G0
	b = J - 528
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(n-3) <= 4294967293 {
		goto g
	}
	i = l0 + 48
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L == 6 {
		goto h
	}
	p = 1
	q = Fn9542(m, i, p)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if q != 0 {
		c = q
		goto d
	}
	u = i
	v = p
	w = 4
i:
	x = 9
	y = u
	z = w
	A = v
j:
	Fn9525(m, x, A, 0, z, y)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
e:
	m.G0 = b + 528
	return
b:
	g = Fn3616(m, f, 2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if g == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)+20))
	B = T & 7
	if B != 0 {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 4 < uint32(W-21) {
		goto f
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if X&2 == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k == 0 {
		goto l
	}
	C = c + 16
	D = k
	l = C
m:
	Y = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	E = D - base.B2i32(Y < -64)
	F = l + 1
	if uint32(F) < uint32(C+k) {
		D = E
		l = F
		goto m
	}
	e = E
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	goto e
n:
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	f = R
	goto b
g:
	o = 1
	Fn9524(m, o, 2)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		x = o
		y = d
		z = d
		A = d
		goto j
	}
a:
	return
d:
	if n == 1 {
		f = d
		goto b
	}
	j = l0 - -64
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if r == 6 {
		goto n
	}
	if r == 1 {
		f = d
		goto b
	}
	s = 2
	t = Fn9542(m, j, s)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if t != 0 {
		f = t
		goto b
	}
	u = j
	v = s
	w = 5
	goto i
h:
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	c = N
	goto d
k:
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = base.I32_div_u_s(U, B)
	e = V
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 16
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	if G == h {
		e = h
		goto c
	}
	H = h
o:
	Z = *(*int32)(unsafe.Add(a, uint32(g)+32))
	aa = m.T0[Z].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b+12, b+8, b+16, 128, b+4)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	I = aa + H
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ac != 0 {
		H = I
		goto o
	}
	e = I
	goto c
l:
	e = 0
	goto c
}
func Fn4133(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, o, p, q, h, r, s, t, u, v, i, w, x, j, y int32
	var k, z, l, A, e, f, B, C, D, E, F, G, H, g, I, J int32
	var K, d, L, N, n, O, P, Q, R, S, T, U, V, W, X int32
	c = m.G0
	b = c + -64
	m.G0 = b
	if l2 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	v = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c + -4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c + -8
	if u == 8 {
		goto e
	}
	i = 0
f:
	w = Fn9561(m, t, i, 8701677, c+-32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if 4294967292 < uint32(j-4) {
		l = j
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if y == 8 {
		goto g
	}
	k = 2
h:
	Fn9533(m, k, 9089484, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	m.G0 = b - -64
	return
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e = *(*int32)(unsafe.Add(a, uint32(A)))
	f = *(*int32)(unsafe.Add(a, uint32(e-8)))
	if f == 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(E) <= 1 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	I = *(*int32)(unsafe.Add(a, uint32(g)+48))
	m.T0[I].(func(*base.Module, int32, int32, int32))(m, g, l, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if K&1 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	if d == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+856))
	N = *(*int32)(unsafe.Add(a, uint32(L)+68))
	n = m.T0[N].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+856))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+76))
	R = m.T0[Q].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+856))
	U = *(*int32)(unsafe.Add(a, uint32(T)+72))
	V = m.T0[U].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn4094(m, R, n, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	q = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + -4
	if p == 8 {
		goto k
	}
	h = 0
l:
	r = Fn9561(m, o, h, 9067766, c+-16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	l = l2
	goto c
k:
	h = l0 + 16
	goto l
a:
	return
e:
	i = l0 + 16
	goto f
g:
	k = 1
	goto h
i:
	B = *(*int32)(unsafe.Add(a, uint32(e)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	Fn11869(m, 0, 8914978, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
j:
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	Fn11869(m, 0, 8893983, c+-48)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4439(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, x, b, c, y, z, n, A, d, o, B, e, C, p, D, q int32
	var E, F, r, G, H, I, f, J, K, L, g, N, O, P, h, Q int32
	var R, S, T, U, i, j, V, W, X, Y, k, Z, aa, s, ab, ac int32
	var ad, ae, af, ag, t, ah, ai, aj, ak, al, am, u, an, ao, l, ap int32
	var aq, ar, as, at, au, v, av, aw, ax, ay, az, aA int32
	_, _, _ = K, S, ar
	w = m.G0
	m.G0 = w - 32
	x = m.G0
	if x < 0 {
		goto f
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c != 0 {
		goto g
	}
h:
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if g != 0 {
		goto i
	}
j:
	h = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if h != 0 {
		goto k
	}
l:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if U&2 != 0 {
		goto b
	}
	i = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if j == i {
		k = i
		goto c
	}
	V = *(*int32)(unsafe.Add(a, _consts[28]))
	W = *(*int32)(unsafe.Add(a, uint32(j)+8))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(V+W<<2))))
	if X&1 != 0 {
		k = i
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(j)+5)))
	k = base.B2i32(Y&2 == 0)
c:
	if k == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	s = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(s)+856))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+36))
	ad = m.T0[ac].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto b
	}
m:
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	t = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(t)+856))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+32))
	aj = m.T0[ai].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	u = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(u)+856))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+28))
	l = m.T0[ao].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if l != 0 {
		goto n
	}
d:
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	v = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(v)+856))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+36))
	ax = m.T0[aw].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		goto m
	}
b:
	Fn9438(m, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = m.G0
	m.G0 = aA + 32
	return 1
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if y != 0 {
		goto o
	}
	f = c
p:
	J = *(*int32)(unsafe.Add(a, uint32(f)+108))
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, f, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	goto h
o:
	z = *(*int32)(unsafe.Add(a, uint32(c)+60))
	n = m.T0[z].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if n != 0 {
		goto q
	}
r:
	G = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9438(m, G)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(b)+4))
		f = I
		goto p
	}
a:
	return 0
q:
	d = 0
	o = n
s:
	B = *(*int32)(unsafe.Add(a, uint32(b)+40))
	e = B + d
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e+9))))
	if C == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	q = D - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn11795(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
e:
	r = o - 1
	if r != 0 {
		d = d + 16
		o = r
		goto s
	}
	goto r
i:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+16)))
	if O&1 != 0 {
		goto t
	}
	Fn9438(m, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	goto j
t:
	Fn27978(m, g)
	a = m.M
	goto u
k:
	Q = *(*int32)(unsafe.Add(a, uint32(h)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+48))
	S = m.T0[R].(func(*base.Module, int32, int32) int32)(m, h, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto l
n:
	aq = *(*int32)(unsafe.Add(a, uint32(l)+108))
	ar = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, l, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4666(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, D, c, E, d, b, F, G, e, H, q, I, k, l, r, s int32
	var t, f, u, g, v, J, n, K, h, L, w, N, O, x, i, P int32
	var Q, R, S, T, o, y, z, A, U, V, j, W, B, C, X, Y int32
	var Z, aa, ab, ac, ad, ae, af int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p&-2 != 2 {
		goto g
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[29]))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if F == 8 {
		goto h
	}
	n = b
i:
	if n != 0 {
		goto j
	}
	Fn9525(m, 9, 1, 0, 18, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return
g:
	Fn9524(m, 2, 3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = 0
	Fn9525(m, 1, c, c, c, c)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		return
	}
a:
	return
e:
	if p == 2 {
		j = 0
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if y == 3 {
		j = 1
		goto b
	}
	if y != 2 {
		goto k
	}
	j = 0
b:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(W-16)))
	if B == 0 {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if Y == 0 {
		goto m
	}
	aa = Fn11253(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aa
	ac = Fn4665(m, B, o, l1, j)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == -1 {
		goto n
	}
o:
	return
j:
	S = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Fn9525(m, 3, 1, S+16, 0, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	return
c:
	h = l0 - -64
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if L != 6 {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if x != 0 {
		i = x
		goto f
	}
	o = 0
	goto e
h:
	if b == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	e = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if e == b {
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if H&1 != 0 {
		goto q
	}
	t = e
r:
	f = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = base.B2i32(f == b)
	if f == b {
		g = u
		goto d
	}
	if f != 0 {
		t = f
		goto r
	}
	g = u
d:
	v = g
s:
	if v != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[29]))
	n = J
	goto i
q:
	q = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if q == 0 {
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+288))
	k = I
	l = q - 1
u:
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	s = base.B2i32(r == b)
	if r == b {
		g = s
		goto d
	}
	if l != 0 {
		k = k + 4
		l = l - 1
		goto u
	}
	g = s
	goto d
t:
	v = 0
	goto s
f:
	P = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Q = Fn27955(m, i+16)
	a = m.M
	if P == Q {
		o = i
		goto e
	}
	Fn9525(m, 9, 2, 0, 16, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return
p:
	w = Fn9542(m, h, 2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if w != 0 {
		i = w
		goto f
	}
	Fn9525(m, 9, 2, 0, 16, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return
k:
	z = l0 + 80
	A = Fn9545(m, z, 3)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if A != 2 {
		j = base.B2i32(A != 0)
		goto b
	}
	Fn9525(m, 9, 3, 0, 2, z)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	return
l:
	C = 0
	Fn11869(m, C, 8915501, C)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	return
m:
	Fn9538(m, 2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return
n:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11314(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto o
}
func Fn4763(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, r, b, s, t, u, h, v, w, d, x, i, y, z, e, A int32
	var B, j, C, D, E, k, F, G, c, H, I, l, J, K, L, f int32
	var n, N, o, O, P, p, Q, R, S, q, T, U int32
	_, _, _, _, _, _ = y, C, F, J, Q, T
	g = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	t = Fn9560(m, s, 9286849, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(h)+20))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	d = *(*int32)(unsafe.Add(a, uint32(h-w)))
	if d == 0 {
		goto e
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(d)+228)))
	A = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if A != 1 {
		goto c
	}
	if e&128 != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[32]))
	j = 0
	C = Fn10001(m, B, j, 8402311, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
e:
	x = *(*int32)(unsafe.Add(a, _consts[30]))
	i = 0
	y = Fn10001(m, x, i, 8490495, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
c:
	if e&32 != 0 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if c == 0 {
		f = c
		goto d
	}
	if c != 8192 {
		goto g
	}
	L = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if L == 0 {
		goto h
	}
	f = 2097152
d:
	if e&64 != 0 {
		goto i
	}
	n = 1
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+24))
	o = Fn4746(m, d, n, N, f)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if o == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	goto b
f:
	E = *(*int32)(unsafe.Add(a, _consts[32]))
	k = 0
	F = Fn10001(m, E, k, 8667288, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
l:
	S = *(*int32)(unsafe.Add(a, _consts[30]))
	q = 0
	T = Fn10001(m, S, q, 9189839, q)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
h:
	P = *(*int32)(unsafe.Add(a, _consts[30]))
	p = 0
	Q = Fn10001(m, P, p, 8727595, p)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
g:
	if c != 4096 {
		goto l
	}
	H = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if H != 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, _consts[30]))
	l = 0
	J = Fn10001(m, I, l, 8727453, l)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
m:
	f = 1048576
	goto d
i:
	n = 2
	goto j
}
func Fn4798(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, b, H, I, J, p, K, L, d, e, N, q, O, P, Q, R int32
	var S, T, r, U, V, s, W, t, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, u, ai, c, v, aj, ak, i, j, al, w, k, x, f int32
	var g, am, y, an, ao, z, l, A, n, h, ap, o, B, aq, ar, as int32
	var C, at, D, au, av, E, aw, ax, ay, az, aA, aB, F, aC, aD, aE int32
	var aF, aG int32
	_, _, _, _, _, _, _ = O, U, X, af, aj, aA, aD
	G = m.G0
	b = G - 48
	m.G0 = b
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 40
	I = Fn9560(m, H, 8389964, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = *(*int32)(unsafe.Add(a, uint32(p)+20))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	d = p - L
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto g
	}
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if Q != 1 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+88))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R)+228)))
	if S&128 != 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, _consts[30]))
	r = 0
	U = Fn10001(m, T, r, 8401616, r)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
g:
	N = *(*int32)(unsafe.Add(a, _consts[30]))
	q = 0
	O = Fn10001(m, N, q, 8490946, q)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
d:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(e)+106)))
	if s&32 != 0 {
		goto h
	}
	if s&256 != 0 {
		goto i
	}
	B = e
j:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ar = Fn4783(m, B+24, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	at = int32(*(*uint16)(unsafe.Add(a, uint32(C)+106)))
	D = 2
	au = at | D
	*(*uint16)(unsafe.Add(a, uint32(C)+106)) = uint16(au)
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(av)+88))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(E)+228)))
	ax = aw | D
	*(*uint16)(unsafe.Add(a, uint32(E)+228)) = uint16(ax)
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+88))
	aA = Fn4818(m, az, b+44)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if F == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	aC = *(*int32)(unsafe.Add(a, _consts[35]))
	aD = Fn10001(m, aC, 0, 8580213, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn9438(m, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
h:
	W = *(*int32)(unsafe.Add(a, _consts[30]))
	t = 0
	X = Fn10001(m, W, t, 8994694, t)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
i:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z
	aa = Fn4880(m, b+44)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == -1 {
		goto k
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+44))
	u = ah + 36
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	c = *(*int32)(unsafe.Add(a, uint32(ai)+48))
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v == 0 {
		goto l
	}
	i = v
m:
	j = *(*int32)(unsafe.Add(a, uint32(u)+16))
	al = *(*int32)(unsafe.Add(a, uint32(u)+12))
	w = *(*int32)(unsafe.Add(a, uint32(j+(al|i)<<2)))
	if w == -1 {
		goto n
	}
	k = w + j
	x = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if x == c {
		n = k
		goto e
	}
	f = k
	g = x
o:
	am = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if am != i {
		goto c
	}
	if g == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if y != an {
		goto c
	}
	ao = Fn27942(m, g+16, c+16, y)
	a = m.M
	if ao == 0 {
		n = f
		goto e
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if z == -1 {
		goto p
	}
	l = z + j
	A = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if A != c {
		f = l
		g = A
		goto o
	}
	n = l
e:
	h = n
f:
	if h != 0 {
		goto q
	}
	o = 0
r:
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	B = o
	goto j
k:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ad
	ae = *(*int32)(unsafe.Add(a, _consts[35]))
	af = Fn10001(m, ae, 0, 8787063, b+16)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
l:
	aj = Fn11765(m, c)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = ak
	goto m
n:
	h = 0
	goto f
p:
	h = 0
	goto f
q:
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	o = ap
	goto r
}
func Fn5332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, y, b, z, n, A, g, B, C, o, p, D, q, r, E, h int32
	var i, j, k, F, e, l, G, H, I, s, J, t, K, d, u, L int32
	var N, v, O, P, Q, w, R, S, T, x, U, V, f int32
	c = 0
	y = m.G0
	b = y - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(c)
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != 2 {
		goto f
	}
	g = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 6 {
		goto g
	}
	o = 1
	p = Fn9542(m, g, o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if p != 0 {
		q = p
		goto d
	}
	h = g
	i = 4
	j = o
	k = 9
e:
	Fn9525(m, k, j, 0, i, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = -1
b:
	m.G0 = b + 32
	return f
h:
	e = *(*int32)(unsafe.Add(a, uint32(r)))
	l = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if l == 0 {
		f = -1
		goto b
	}
	Fn5440(m, b+16, l+2, 9106677, 10)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn5481(m, b+16, q, l1, l4)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn5476(m, b+16, l)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if s != 0 {
		goto i
	}
j:
	U = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l2))) = U
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l3))) = V
	f = 0
	goto b
f:
	n = 2
	Fn9524(m, n, n)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		h = c
		i = c
		j = c
		k = 1
		goto e
	}
a:
	return 0
d:
	r = l0 - -64
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if E == 7 {
		goto h
	}
	h = r
	i = 6
	j = 2
	k = 9
	goto e
g:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	q = C
	goto d
i:
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if l4 != 0 {
		goto k
	}
	t = 0
l:
	K = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d = K
	u = s
m:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	switch L {
	case 0:
		goto c
	default:
		v = d
	case 10:
		goto n
	}
o:
	Fn5482(m, b+16, v, l1, t)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if l4 == 0 {
		goto c
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l4))))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(b)+14)))
	if P == Q {
		goto c
	}
	w = 0
	Fn8924(m, w, 2, 8454546, w)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9438(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = -1
	goto b
k:
	t = b + 14
	goto l
c:
	x = u - 1
	if x != 0 {
		d = d + (J<<1&8 ^ 24)
		u = x
		goto m
	}
	goto j
n:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	v = N + 8
	goto o
}
func Fn5464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, b, h, l, n, e, o, c, f, p, d, q, i, r, s, j int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, g int32
	var I int64
	_, _, _ = v, A, G
	k = m.G0
	b = k - 32
	m.G0 = b
	h = -1
	l = Fn5451(m, l1, b+28, b+24)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l < 0 {
		g = h
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	switch e - 36 {
	case 0:
		goto d
	default:
	case 6:
		goto e
	case 7, 9:
		goto f
	case 22:
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	z = *(*int32)(unsafe.Add(a, _consts[36]))
	A = Fn10001(m, z, 0, 9318662, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = h
c:
	m.G0 = b + 32
	return g
a:
	return 0
b:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+120)))
	if D == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(l4)))
	G = Fn11301(m, F, b+8)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
i:
	g = 0
	goto c
f:
	Fn5511(m, l1, e, l2, b+8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
e:
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if 0 <= j {
		goto j
	}
	if l3 != 0 {
		goto k
	}
	x = Fn11253(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	goto b
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = Fn5452(m, l1, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if f == 0 {
		goto l
	}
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
		goto m
	}
n:
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	Fn9438(m, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	goto b
m:
	base.MemoryCopy(m, i, f, c)
	goto n
j:
	t = Fn11253(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	v = Fn5509(m, l1, base.I64_extend_i32_u(j), l2, b+8)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	goto b
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E
	I = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	goto i
}
func Fn5508(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	a := m.M
	var y, b, z, A, B, C, D, E, F, G, j, l, H, I, d, n int32
	var J, e, f, K, L, N, o, O, p, P, q, r, i, Q, R, s int32
	var k, g, S, h, T, U, V, W, c, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, t, ah, u, ai, v, aj, w, ak, x, al, am int32
	_, _ = F, Y
	y = m.G0
	b = y - 32
	m.G0 = b
	if 0 <= l2 {
		goto e
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+158)))
	if z != 1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
b:
	m.G0 = b + 32
	return 0
e:
	A = Fn11253(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	if l3 == 0 {
		goto i
	}
	D = Fn11253(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	F = Fn5509(m, l1, l2, 0, b+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	l = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if l != 0 {
		goto j
	}
k:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if aj == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	x = ak - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11795(m, al)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		goto b
	}
a:
	return 0
i:
	Fn5457(m, l1, l0, base.I32_wrap_i64(l2), 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
j:
	H = *(*int32)(unsafe.Add(a, uint32(j)+8))
	I = *(*int32)(unsafe.Add(a, uint32(j)+16))
	d = I
	n = l
l:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if J == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = 0
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if K&4 != 0 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+16))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	q = *(*int32)(unsafe.Add(a, uint32(p+(P|f)<<2)))
	if q == -1 {
		k = f
		goto d
	}
	r = q
n:
	i = r + p
	Q = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if Q != f {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if R != 0 {
		goto f
	}
	g = i
g:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if S == 6 {
		goto o
	}
	V = Fn11646(m, g)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = V
h:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = Fn11311(m, X, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn11317(m, aa, 4161)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = Fn11321(m, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn9579(m, l0, c+16, af, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if t&64 != 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	u = ah - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto c
	}
	if t&128 != 0 {
		goto p
	}
	Fn9438(m, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
c:
	v = n - 1
	if v != 0 {
		d = d + (H<<1&8 ^ 24)
		n = v
		goto l
	}
	goto k
d:
	g = k
	goto g
m:
	L = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(f) < uint32(L) {
		goto q
	}
r:
	g = 0
	goto g
q:
	N = *(*int32)(unsafe.Add(a, uint32(e)+16))
	o = N + 0
	O = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if O != 0 {
		k = o
		goto d
	}
	goto r
s:
	k = f
	goto d
f:
	s = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if s != -1 {
		r = s
		goto n
	}
	goto s
o:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if T&64 != 0 {
		c = h
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = U + 1
	c = h
	goto h
p:
	Fn27978(m, c)
	a = m.M
	goto c
}
func Fn5509(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, p, q, r, g, s, t, h, u, v, w, x, y, z, c int32
	var e, A, d, B, i, C, D, E, F, G, f, H, I, J, K, L int32
	var N, O, P, Q, j int32
	var k, l, n int64
	_, _, _, _, _ = s, w, F, L, P
	o = m.G0
	b = o - 32
	m.G0 = b
	if 0 < l1 {
		goto e
	}
f:
	j = 0
g:
	m.G0 = b + 32
	return j
e:
	k = l1 + 1
h:
	p = Fn5451(m, l0, b+24, b+28)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p < 0 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+24))
	switch h - 36 {
	case 0:
		goto j
	default:
	case 6:
		goto k
	case 7, 9:
		goto l
	case 22:
		goto m
	}
b:
	l = 1
	n = k - l
	if l < n {
		k = n
		goto h
	}
	goto f
a:
	return 0
i:
	r = *(*int32)(unsafe.Add(a, _consts[36]))
	g = 0
	s = Fn10001(m, r, g, 9319783, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = -1
	goto g
k:
	f = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 0 <= f {
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+158)))
	if H != 1 {
		goto c
	}
	Fn9587(m, l3)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
j:
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	e = Fn5452(m, l0, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if e == 0 {
		goto n
	}
	d = Fn9485(m, c&-8+24)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	i = d + 16
	if c != 0 {
		goto o
	}
p:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	Fn9438(m, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
q:
	E = *(*int32)(unsafe.Add(a, uint32(l3)))
	F = Fn11300(m, E, b+8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
m:
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn9586(m, l3, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
l:
	Fn5511(m, l0, h, l2, b+8)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)))
	w = Fn11300(m, v, b+8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	goto q
o:
	base.MemoryCopy(m, i, e, c)
	goto p
c:
	J = Fn11253(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	if 0 < f {
		goto r
	}
d:
	O = *(*int32)(unsafe.Add(a, uint32(l3)))
	P = Fn11300(m, O, b+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
r:
	L = Fn5509(m, l0, base.I64_extend_i32_u(f), l2, b+8)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5607(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, q, b, r, s, t, h, u, v, i, w, x, d, c, y, z int32
	var A, B, C, D, E, j, e, f, k, F, G, H, I, l, J, K int32
	var n, L, N, o, O, p, P, Q int32
	var R int64
	_ = G
	g = 0
	q = m.G0
	b = q - 80
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	t = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 12
	if s == 8 {
		goto d
	}
	h = g
e:
	u = Fn9561(m, r, h, 8719011, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if w == 8 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 80
	return
d:
	h = l0 + 16
	goto e
a:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	c = Fn9460(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 38654705664
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(z)
	R = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = R
	A = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	C = Fn11253(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < E {
		goto j
	}
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+40))
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	p = O - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn11795(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
g:
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	d = *(*int32)(unsafe.Add(a, uint32(x-8)))
	if d != 0 {
		goto i
	}
	goto h
j:
	j = 0
	e = j
	f = j
	k = g
k:
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = Fn10029(m, F+e, b+40, b - -64, 1, b+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(I+f)))
	J = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn9579(m, l1, l+16, J, b - -64)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	n = k + 1
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if n < L {
		e = e + 16
		f = f + 4
		k = n
		goto k
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	if N == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn5609(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, q, b, r, s, t, h, u, v, i, w, x, d, c, y, z int32
	var A, B, C, D, E, F, j, e, f, k, G, H, I, J, l, K int32
	var L, n, N, O, o, P, p, Q, R int32
	_ = H
	g = 0
	q = m.G0
	b = q - 80
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	t = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 12
	if s == 8 {
		goto d
	}
	h = g
e:
	u = Fn9561(m, r, h, 8719011, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if w == 8 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 80
	return
d:
	h = l0 + 16
	goto e
a:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	c = Fn9459(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+22)) = uint8(z)
	A = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = A
	B = int32(*(*uint16)(unsafe.Add(a, _consts[41])))
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(B)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	D = Fn11253(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < F {
		goto j
	}
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+40))
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	p = P - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn11795(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
g:
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	d = *(*int32)(unsafe.Add(a, uint32(x-8)))
	if d != 0 {
		goto i
	}
	goto h
j:
	j = 0
	e = j
	f = j
	k = g
k:
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = Fn10029(m, G+e, b+40, b - -64, 1, b+16)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(J+f)))
	K = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn9579(m, l1, l+16, K, b - -64)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = k + 1
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if n < N {
		e = e + 16
		f = f + 4
		k = n
		goto k
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	if O == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn5902(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var S, b, e, i, p, T, g, U, q, V, j, r, s, k, l, t int32
	var u, W, v, w, x, y, z, A, B, c, d, C, D, X, E, F int32
	var Y, G, H, Z, I, J, aa, K, L, n, N, ab, ac, ad, ae, h int32
	var o, af, O, ag, ah, ai, aj, ak, al, am, P, an, ao, ap, aq, ar int32
	var as, at, au, av, aw, f, ax, ay, az, Q, aA, R, aB, aC, aD int32
	var aE, aF, aG, aH, aI int64
	_ = aq
	S = m.G0
	b = S - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	if e <= 1 {
		goto e
	}
	g = Fn9485(m, e<<4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[13]))
	V = *(*int32)(unsafe.Add(a, uint32(q)+28))
	if uint32(V) < uint32(e) {
		n = -1
		goto c
	}
	j = 0
	if e == j {
		n = j
		goto c
	}
	r = q + 48
	s = e & 3
	if s == 0 {
		goto f
	}
	k = g
	l = r
	t = s
g:
	aE = *(*int64)(unsafe.Add(a, uint32(l)))
	u = 8
	W = *(*int32)(unsafe.Add(a, uint32(l+u)))
	*(*int32)(unsafe.Add(a, uint32(k+u))) = W
	*(*int64)(unsafe.Add(a, uint32(k))) = aE
	v = 16
	w = l + v
	x = k + v
	y = t - 1
	if y != 0 {
		k = x
		l = w
		t = y
		goto g
	}
	z = x
	A = w
	B = e & -4
h:
	if uint32(e) < 4 {
		n = j
		goto c
	}
	c = z
	d = A
	C = B
i:
	aF = *(*int64)(unsafe.Add(a, uint32(d)))
	D = 8
	X = *(*int32)(unsafe.Add(a, uint32(d+D)))
	*(*int32)(unsafe.Add(a, uint32(c+D))) = X
	*(*int64)(unsafe.Add(a, uint32(c))) = aF
	E = 16
	aG = *(*int64)(unsafe.Add(a, uint32(d+E)))
	F = 24
	Y = *(*int32)(unsafe.Add(a, uint32(d+F)))
	*(*int32)(unsafe.Add(a, uint32(c+F))) = Y
	*(*int64)(unsafe.Add(a, uint32(c+E))) = aG
	G = 32
	aH = *(*int64)(unsafe.Add(a, uint32(d+G)))
	H = 40
	Z = *(*int32)(unsafe.Add(a, uint32(d+H)))
	*(*int32)(unsafe.Add(a, uint32(c+H))) = Z
	*(*int64)(unsafe.Add(a, uint32(c+G))) = aH
	I = 48
	aI = *(*int64)(unsafe.Add(a, uint32(d+I)))
	J = 56
	aa = *(*int32)(unsafe.Add(a, uint32(d+J)))
	*(*int32)(unsafe.Add(a, uint32(c+J))) = aa
	*(*int64)(unsafe.Add(a, uint32(c+I))) = aI
	K = -64
	L = C - 4
	if L != 0 {
		c = c - K
		d = d - K
		C = L
		goto i
	}
	n = j
c:
	if n == -1 {
		goto j
	}
	ad = Fn5307(m, g+16, e-1, b+8, b+12)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto k
	}
l:
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if O != 0 {
		goto m
	}
n:
	Fn9438(m, g)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
e:
	p = 0
	Fn8924(m, p, 2, 9222373, p)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		goto b
	}
a:
	return
f:
	z = g
	A = r
	B = e
	goto h
j:
	N = 0
	Fn8924(m, N, 2, 9216443, N)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn9438(m, g)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	Fn9438(m, g)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(al)+120)))
	if am == 1 {
		goto p
	}
	P = -1
q:
	an = Fn5909(m, h, o, aj, ak, P)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an < 0 {
		goto r
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(au)+120)))
	if av != 1 {
		goto s
	}
	f = Fn9459(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(f))) = 4251
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+172)))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(az)
	Q = i - 17756
	aA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aA == 0 {
		goto t
	}
	R = i - 17752
	aB = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(R))) = f
d:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9438(m, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
k:
	h = i - 83312
	o = Fn5837(m, h, g)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if 0 <= o {
		goto o
	}
	goto l
m:
	Fn9438(m, O)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto n
p:
	P = 43
	goto q
r:
	ap = *(*int32)(unsafe.Add(a, _consts[42]))
	aq = Fn9980(m, ap, 8851016, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9438(m, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
s:
	Fn5956(m, l0, l1, h, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto d
t:
	*(*int32)(unsafe.Add(a, uint32(Q))) = f
	*(*int32)(unsafe.Add(a, uint32(i-17752))) = f
	goto d
}
func Fn6124(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, x, y, b, k, z, A, l, B, C, D, E, g, F, G, n int32
	var H, I, J, o, K, c, p, L, N, d, h, O, i, P, Q, q int32
	var R, j, S, T, e, U, r, s, V, f, W, t, X, Y, Z, aa int32
	var u, v int32
	_ = Z
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(y-16)))
	if b == 0 {
		goto e
	}
	C = Fn9565(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if E == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if g&1 != 0 {
		goto g
	}
	n = g
h:
	if n == 0 {
		goto i
	}
j:
	I = Fn11253(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	o = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if o == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c = K
	p = o * 24
k:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if L == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+20)))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if h&4 != 0 {
		goto l
	}
	if h&16 == 0 {
		goto b
	}
m:
	i = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if i&1 != 0 {
		goto n
	}
	q = i
o:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	j = q + R<<4
	S = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if S == 12 {
		goto p
	}
	e = j
q:
	U = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if r != 0 {
		goto r
	}
	s = U & 33554431
s:
	if s != 0 {
		goto b
	}
	if r == 10 {
		goto t
	}
	f = e
u:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if W != 0 {
		goto v
	}
w:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = Fn11285(m, Y, N, f)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
b:
	u = 24
	v = p - u
	if v != 0 {
		c = c + u
		p = v
		goto k
	}
c:
	return
d:
	Fn9523(m)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		return
	}
a:
	return
e:
	k = *(*int32)(unsafe.Add(a, _consts[43]))
	if k != 0 {
		goto x
	}
y:
	l = 0
	Fn11869(m, l, 8491073, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return
x:
	z = *(*int32)(unsafe.Add(a, uint32(k)+16))
	A = *(*int32)(unsafe.Add(a, _consts[44]))
	if z == A {
		goto c
	}
	goto y
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23159960
	return
g:
	F = *(*int32)(unsafe.Add(a, _consts[45]))
	G = *(*int32)(unsafe.Add(a, uint32(F+g)))
	n = G
	goto h
i:
	Fn11577(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto j
l:
	if h&16 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if O == b {
		goto m
	}
	goto b
n:
	P = *(*int32)(unsafe.Add(a, _consts[45]))
	Q = *(*int32)(unsafe.Add(a, uint32(P+i)))
	q = Q
	goto o
p:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	e = T
	goto q
r:
	s = 0
	goto s
t:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	f = V + 8
	goto u
v:
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	X = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = X + 1
	goto w
}
func Fn6150(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, c, L, N, O, P, e, s, Q, R, t, S, T, u, U, v int32
	var w, V, W, d, x, X, f, y, Y, k, Z, aa, ab, ac, ad, z int32
	var A, b, B, ae, af, l, n, ag, C, o, D, g, h, ah, E, ai int32
	var aj, F, p, G, q, i, ak, r, j, al, H, I, J, am, an int32
	_ = ae
	K = m.G0
	c = K - 16
	m.G0 = c
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	N = Fn9560(m, L, 9051863, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N == -1 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(P-16)))
	if e == 0 {
		goto i
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	if T&1 == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+176))
	if u == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, _consts[45]))
	v = *(*int32)(unsafe.Add(a, uint32(U+u)))
	if v != 0 {
		goto j
	}
k:
	V = Fn9563(m, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	d = V
e:
	x = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if x != 0 {
		goto l
	}
m:
	b = *(*int32)(unsafe.Add(a, uint32(c)+12))
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if B == 0 {
		goto n
	}
	l = B
o:
	n = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = *(*int32)(unsafe.Add(a, uint32(n+(ag|l)<<2)))
	if C == -1 {
		goto p
	}
	o = C + n
	D = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if D == b {
		q = o
		goto f
	}
	g = o
	h = D
q:
	ah = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if ah != l {
		goto c
	}
	if h == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if E != ai {
		goto c
	}
	aj = Fn27942(m, h+16, b+16, E)
	a = m.M
	if aj == 0 {
		q = g
		goto f
	}
c:
	F = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if F == -1 {
		goto r
	}
	p = F + n
	G = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if G != b {
		g = p
		h = G
		goto q
	}
	q = p
f:
	i = q
g:
	if i == 0 {
		goto s
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	j = *(*int32)(unsafe.Add(a, uint32(r)))
	al = *(*int32)(unsafe.Add(a, uint32(r)+4))
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	if H&65280 == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if I&15 != 8 {
		goto t
	}
	J = 0
u:
	if J == 0 {
		goto v
	}
	Fn11800(m, l1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	return
b:
	return
i:
	s = *(*int32)(unsafe.Add(a, _consts[43]))
	if s != 0 {
		goto w
	}
x:
	t = 0
	Fn11869(m, t, 8491073, t)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	goto a
w:
	Q = *(*int32)(unsafe.Add(a, uint32(s)+16))
	R = *(*int32)(unsafe.Add(a, _consts[44]))
	if Q == R {
		goto a
	}
	goto x
d:
	d = e + 132
	goto e
j:
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if w != 0 {
		d = w
		goto e
	}
	goto k
l:
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = X
	y = x * 24
y:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if Y == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if Z != 11 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f+20)))
	ab = *(*int32)(unsafe.Add(a, uint32(k)+24))
	ac = Fn9564(m, k, aa, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if ac != 0 {
		goto a
	}
h:
	z = 24
	A = y - z
	if A != 0 {
		f = f + z
		y = A
		goto y
	}
	goto m
n:
	ae = Fn11765(m, b)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = af
	goto o
p:
	i = 0
	goto g
r:
	i = 0
	goto g
s:
	Fn11863(m, 8192, 8500566, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
t:
	J = I & 128
	goto u
v:
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = am + 1
	goto a
}
func Fn6237(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var W, X, Y, v, w, Z, aa, x, ab, ac, ad, y, z, ae, e, A int32
	var af, b, h, ag, d, ah, B, C, D, l, E, n, f, g, o, ai int32
	var aj, F, G, H, i, j, ak, al, am, c, I, an, J, K, L, p int32
	var q, N, ao, O, ap, P, r, Q, s, aq, t, ar, R, as, at, au int32
	var u, S, k, av, aw, T, ax, ay, az, U, V int32
	_, _ = at, ay
	W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if W != 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(Y-16)))
	if v == 0 {
		goto j
	}
	ac = Fn11253(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
	y = *(*int32)(unsafe.Add(a, _consts[46]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if z == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(y)+16))
	e = ae
	A = z * 24
k:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if af != 0 {
		goto l
	}
m:
	U = 24
	V = A - U
	if V != 0 {
		e = e + U
		A = V
		goto k
	}
d:
	return
i:
	Fn9523(m)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		return
	}
a:
	return
j:
	w = *(*int32)(unsafe.Add(a, _consts[43]))
	if w != 0 {
		goto n
	}
o:
	x = 0
	Fn11869(m, x, 8491073, x)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	return
n:
	Z = *(*int32)(unsafe.Add(a, uint32(w)+16))
	aa = *(*int32)(unsafe.Add(a, _consts[44]))
	if Z == aa {
		goto d
	}
	goto o
l:
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	h = *(*int32)(unsafe.Add(a, uint32(e+20)))
	ag = m.G0
	d = ag - 16
	m.G0 = d
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ah != 1 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if B == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)+20))
	D = *(*int32)(unsafe.Add(a, uint32(v)+20))
	l = 0
	E = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if E == l {
		i = D
		j = l
		goto c
	}
	n = C + 1
	f = D
	g = E
p:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if o == 0 {
		goto q
	}
	if g == o {
		goto e
	}
	ai = Fn27806(m, g)
	a = m.M
	aj = Fn27806(m, o)
	a = m.M
	if ai == aj {
		goto e
	}
	i = f
	j = g
c:
	ak = Fn27806(m, j)
	a = m.M
	al = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	am = Fn27806(m, al)
	a = m.M
	if ak-am != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(h)+12))
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	an = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if c != an {
		t = h
		goto f
	}
	J = 16
	K = I + J
	L = h + J
	if K == L {
		goto r
	}
	if c == 0 {
		goto g
	}
	p = K
	q = L
	N = c
s:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[16]))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[16]))))
	if O == P {
		goto t
	}
	s = O - P
h:
	if s != 0 {
		t = h
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = aq
f:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ar&268435456 != 0 {
		goto u
	}
	R = 25549336
v:
	as = *(*int32)(unsafe.Add(a, uint32(R)))
	at = Fn9569(m, d, as)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(u-8))) = 0
	*(*int32)(unsafe.Add(a, uint32(u-16))) = b
	*(*int32)(unsafe.Add(a, uint32(u-12))) = b
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(S)+32)) = k
	av = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if av&64 != 0 {
		goto w
	}
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aw + 1
	T = 262
x:
	*(*int32)(unsafe.Add(a, uint32(S)+40)) = T
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = Fn11285(m, ax, t, d)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	goto m
y:
	i = G
	j = l
	goto c
q:
	i = f
	j = g
	goto c
e:
	F = 1
	G = f + F
	H = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if H != 0 {
		n = n + F
		f = G
		g = H
		goto p
	}
	goto y
r:
	s = 0
	goto h
g:
	s = base.B2i32(uint32(c) < uint32(c)) - base.B2i32(uint32(c) < uint32(c))
	goto h
t:
	r = 1
	Q = N - r
	if Q != 0 {
		p = p + r
		q = q + r
		N = Q
		goto s
	}
	goto g
u:
	R = 25549332
	goto v
w:
	T = 6
	goto x
}
func Fn6261(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, b, w, x, y, c, j, z, A, k, B, C, D, E, F, l int32
	var G, g, d, h, H, I, i, e, J, n, o, p, K, L, q, N int32
	var O, P, Q, f, r, R, s, S, T, U, V, t, u, W int32
	_, _ = S, U
	v = m.G0
	b = v - 16
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(y-16)))
	if c == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if D == 0 {
		goto h
	}
	E = Fn11253(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if G == 0 {
		goto b
	}
	g = l
	d = 0
	h = 32
i:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if uint32(I) <= uint32(d) {
		f = -1
		goto c
	}
	i = g + d*24
	e = *(*int32)(unsafe.Add(a, uint32(i)+40))
	J = *(*int32)(unsafe.Add(a, uint32(i)+44))
	n = *(*int32)(unsafe.Add(a, uint32(i)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if n&65280 == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if o&15 != 8 {
		goto j
	}
	p = 0
k:
	if p == 0 {
		goto l
	}
	Fn11800(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
d:
	q = 0
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if N != 11 {
		f = q
		goto c
	}
	O = Fn10028(m, b, H)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		f = q
		goto c
	}
	Fn11796(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = -1
c:
	if f == -1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(R+h)))
	if s != 0 {
		goto m
	}
	U = Fn11300(m, r, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
e:
	t = d + 1
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if uint32(t) < uint32(W) {
		g = u
		d = t
		h = h + 24
		goto i
	}
b:
	m.G0 = b + 16
	return
f:
	Fn9523(m)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto b
	}
a:
	return
g:
	j = *(*int32)(unsafe.Add(a, _consts[43]))
	if j != 0 {
		goto n
	}
o:
	k = 0
	Fn11869(m, k, 8491073, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
n:
	z = *(*int32)(unsafe.Add(a, uint32(j)+16))
	A = *(*int32)(unsafe.Add(a, _consts[44]))
	if z == A {
		goto b
	}
	goto o
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23159960
	goto b
j:
	p = o & 128
	goto k
l:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = K + 1
	goto d
m:
	S = Fn11284(m, r, s, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn6327(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, n, o, p, q, r, s, t, u, v, w, f, d int32
	var e, x, g, h, y, c, z, A, B, C, D, E, F, G, i, H int32
	var I, J int64
	_, _, _ = q, u, D
	j = m.G0
	b = j - 304
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	l = Fn9560(m, k, 9289584, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if o == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[48]))
	if p == 2 {
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if t != 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8738133
	u = Fn9111(m, b+48, 256, 8462089, b+16)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn6315(m, b+48)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 304
	return
a:
	return
c:
	f = *(*int32)(unsafe.Add(a, _consts[47]))
	d = *(*int32)(unsafe.Add(a, uint32(f)+12))
	e = Fn9485(m, d&-8+24)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	g = e + 16
	if d != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(d+g))) = uint8(h)
	y = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if y == h {
		goto b
	}
	c = Fn9461(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 73014444032
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+33)) = uint8(A)
	I = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = I
	J = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = J
	B = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(B)
	C = *(*int32)(unsafe.Add(a, uint32(b)+44))
	D = Fn11407(m, c, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if F&64 != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	i = G - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto b
	}
	Fn9438(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8738133
	q = Fn9111(m, b+48, 256, 8776032, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn6317(m, 2, b+48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto e
f:
	base.MemoryCopy(m, g, f+16, d)
	goto g
}
func Fn6448(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, al, am, w, x, y, z, A, B, C, an, i, ao, e, ap, aq int32
	var b, ar, D, s, as, E, n, t, at, F, au, av, G, o, H, aw int32
	var f, g, I, ax, u, J, K, ay, L, az, N, O, P, p, Q, q int32
	var R, S, T, U, V, W, c, d, X, Y, Z, aa, ab, ac, ad, ae int32
	var h, aA, af, aB, aC, aD, aE, j, aF, k, aG, aH, l, aI, aJ, aK int32
	var ag, ah, r, aL, ai, aj, aM, aN, aO, aP, ak, aQ, aR int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int64
	v = 0
	al = m.G0
	m.G0 = al - 32
	am = m.G0
	if am < v {
		goto g
	}
	w = 0
	x = l0 - 72
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == w {
		i = w
		goto b
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(y)))
	if A == z {
		i = z
		goto b
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if C == B {
		i = B
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(C)+4))
	i = base.B2i32(an&-5 == 9)
b:
	ao = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b = Fn9485(m, (ap-int32(uint32(aq^-1)>>30)&1)<<4+120)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	D = 72
	base.MemoryFill(m, b, int32(0), D)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	s = b + D
	Fn11593(m, s, e)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	E = 0
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = E
	n = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if n == E {
		goto c
	}
	t = b + 104
	at = int32(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	if at&2 == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+176))
	if F == 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, _consts[45]))
	av = *(*int32)(unsafe.Add(a, uint32(au+F)))
	G = av
h:
	o = *(*int32)(unsafe.Add(a, uint32(G)))
	H = o + n<<4
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aw != 1 {
		goto i
	}
	P = n & 3
	if P != 0 {
		goto j
	}
	V = t
	W = o
k:
	if uint32((n-1)&268435455) < 3 {
		goto c
	}
	c = V
	d = W
l:
	aU = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aV
	X = 24
	aW = *(*int64)(unsafe.Add(a, uint32(d+X)))
	*(*int64)(unsafe.Add(a, uint32(c+X))) = aW
	Y = 16
	aX = *(*int64)(unsafe.Add(a, uint32(d+Y)))
	*(*int64)(unsafe.Add(a, uint32(c+Y))) = aX
	Z = 40
	aY = *(*int64)(unsafe.Add(a, uint32(d+Z)))
	*(*int64)(unsafe.Add(a, uint32(c+Z))) = aY
	aa = 32
	aZ = *(*int64)(unsafe.Add(a, uint32(d+aa)))
	*(*int64)(unsafe.Add(a, uint32(c+aa))) = aZ
	ab = 48
	a0 = *(*int64)(unsafe.Add(a, uint32(d+ab)))
	*(*int64)(unsafe.Add(a, uint32(c+ab))) = a0
	ac = 56
	a1 = *(*int64)(unsafe.Add(a, uint32(d+ac)))
	*(*int64)(unsafe.Add(a, uint32(c+ac))) = a1
	ad = -64
	ae = d - ad
	if ae != H {
		c = c - ad
		d = ae
		goto l
	}
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0-68)))
	if i != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	if h == 0 {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aD + 1
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	j = aE
e:
	aF = *(*int32)(unsafe.Add(a, uint32(l0-48)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aF
	k = *(*int32)(unsafe.Add(a, uint32(l0-56)))
	if k != 0 {
		goto o
	}
p:
	l = *(*int32)(unsafe.Add(a, uint32(l0-52)))
	if l != 0 {
		goto q
	}
r:
	aK = *(*int32)(unsafe.Add(a, uint32(l0-44)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aK
	ag = *(*int32)(unsafe.Add(a, uint32(x)))
	if ag != 0 {
		goto s
	}
	ak = 0
t:
	Fn392(m, b, ak, 0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
u:
	aR = m.G0
	m.G0 = aR + 32
	return s
g:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	G = e + 32
	goto h
i:
	f = t
	g = o
v:
	I = 4
	ax = *(*int32)(unsafe.Add(a, uint32(g+I)))
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	J = 8
	K = *(*int32)(unsafe.Add(a, uint32(g+J)))
	*(*int32)(unsafe.Add(a, uint32(f+J))) = K
	*(*int32)(unsafe.Add(a, uint32(f+I))) = ax
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if K&65280 != 0 {
		goto w
	}
x:
	L = 12
	az = *(*int32)(unsafe.Add(a, uint32(g+L)))
	*(*int32)(unsafe.Add(a, uint32(f+L))) = az
	N = 16
	O = g + N
	if O != H {
		f = f + N
		g = O
		goto v
	}
	goto c
w:
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ay + 1
	goto x
j:
	p = t
	Q = P
	q = o
y:
	aS = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(p))) = aT
	R = 16
	S = p + R
	T = q + R
	U = Q - 1
	if U != 0 {
		p = S
		Q = U
		q = T
		goto y
	}
	V = S
	W = T
	goto k
m:
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	af = Fn12459(m, aA, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn394(m, b, af)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	j = af
	goto e
n:
	j = v
	goto e
o:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aG&64 == 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	goto p
z:
	aH = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aH + 1
	goto A
q:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if aI&64 == 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	goto r
B:
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aJ + 1
	goto C
s:
	if i != 0 {
		goto D
	}
	aN = *(*int32)(unsafe.Add(a, uint32(ag)))
	aO = Fn12463(m, aN, j, 1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	ak = aO
	goto t
D:
	if j == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ah == 0 {
		goto f
	}
	r = ah
E:
	aL = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if aL == 1 {
		goto F
	}
	ai = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if ai != 0 {
		r = ai
		goto E
	}
f:
	aj = 0
G:
	Fn392(m, b, aj, 0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto u
F:
	aj = r
	goto G
}
func Fn6919(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, O, b, o, P, p, Q, q, R, r, s, t, u, S, d, c int32
	var T, U, V, v, W, X, e, Y, Z, aa, w, ab, x, ac, y, z int32
	var h, ad, ae, A, j, f, af, ag, ah, B, ai, aj, ak, al, am, an int32
	var ao, C, ap, aq, k, D, ar, as, at, E, au, F, av, G, H, i int32
	var aw, ax, I, l, g, ay, az, aA, J, aB, aC, aD, K, L, aE, aF int32
	var aG, aH, N, aI, aJ, aK, aL, aM, aN, aO, aP int32
	_, _, _, _, _, _ = W, ai, ap, aB, aI, aO
	n = 0
	O = m.G0
	b = O - 80
	m.G0 = b
	o = 1
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if P != o {
		goto i
	}
	q = l0 + 48
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if R == 7 {
		goto j
	}
	r = q
	s = 9
	t = 6
	u = 1
k:
	Fn9525(m, s, u, 0, t, r)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
j:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	T = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if T != 2 {
		goto l
	}
	e = 0
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if Y&4 != 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = *(*int32)(unsafe.Add(a, uint32(x+(ac|e)<<2)))
	if y == -1 {
		j = e
		goto c
	}
	z = y
n:
	h = z + x
	ad = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ad != e {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if ae != 0 {
		goto e
	}
	f = h
f:
	if f != 0 {
		goto o
	}
p:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	B = 0
	ai = Fn10001(m, B, B, 8492129, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
i:
	p = 1
	Fn9524(m, p, p)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		r = n
		s = o
		t = n
		u = 0
		goto k
	}
a:
	return
l:
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	v = 0
	W = Fn10001(m, v, v, 8492129, b - -64)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
q:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn9568(m, d, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, _consts[43]))
	if am != 0 {
		goto r
	}
	k = 1
	D = 0
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ar&4 != 0 {
		goto s
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = *(*int32)(unsafe.Add(a, uint32(F+(av|k)<<2)))
	if G == -1 {
		l = D
		goto d
	}
	H = G
t:
	i = H + F
	aw = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aw != k {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if ax != 0 {
		goto g
	}
	g = i
h:
	if g != 0 {
		goto u
	}
v:
	az = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aA
	J = 0
	aB = Fn10001(m, J, J, 8492129, b+16)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
c:
	f = j
	goto f
m:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(e) < uint32(Z) {
		goto w
	}
x:
	f = 0
	goto f
w:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = aa + 0
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if ab != 0 {
		j = w
		goto c
	}
	goto x
y:
	j = e
	goto c
e:
	A = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if A != -1 {
		z = A
		goto n
	}
	goto y
o:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if af == 7 {
		goto q
	}
	goto p
r:
	an = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ao
	C = 0
	ap = Fn10001(m, C, C, 8492129, b+48)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
z:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	K = 16
	L = d - K
	aE = Fn6920(m, aD, L, l0+K, 1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		goto A
	}
	aK = *(*int32)(unsafe.Add(a, _consts[43]))
	if aK != 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(L)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+20)))
	if aM&1 == 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, _consts[53]))
	aO = Fn9980(m, aN, 9222753, 0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
d:
	g = l
	goto h
s:
	as = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(k) < uint32(as) {
		goto B
	}
C:
	g = 0
	goto h
B:
	at = *(*int32)(unsafe.Add(a, uint32(c)+16))
	E = at + 16
	au = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if au != 0 {
		l = E
		goto d
	}
	goto C
D:
	l = D
	goto d
g:
	I = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if I != -1 {
		H = I
		goto t
	}
	goto D
u:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ay == 7 {
		goto z
	}
	goto v
A:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aH
	N = 0
	aI = Fn10001(m, N, N, 8492129, b+32)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7036(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, x, y, z, b, A, k, B, C, e, f, D, E, F, G, l int32
	var H, I, c, J, g, K, n, L, h, o, N, p, O, P, Q, R int32
	var q, r, S, i, s, t, u, T, j, v, U, d, V, W int32
	var X int64
	w = m.G0
	m.G0 = w - 32
	x = m.G0
	if x < 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 0 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = *(*int32)(unsafe.Add(a, uint32(b-48)))
	if A == -1 {
		goto h
	}
	Fn6971(m, b-120)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = b - 96
	f = *(*int32)(unsafe.Add(a, uint32(e)))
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
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(l)+64))
	I = *(*int32)(unsafe.Add(a, uint32(H)+8))
	c = m.T0[I].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b-80))) = n
	*(*int32)(unsafe.Add(a, uint32(b-84))) = K
	*(*int32)(unsafe.Add(a, uint32(b-88))) = g
	if n&65280 == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = L + 1
d:
	h = b - 72
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, uint32(o)+64))
	p = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if p != 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(b-56)))
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	q = 4
j:
	*(*int32)(unsafe.Add(a, uint32(b+-64))) = q
b:
	r = b - 80
	S = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if S != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
c:
	W = m.G0
	m.G0 = W + 32
	return
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn9523(m)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto c
	}
a:
	return
h:
	k = 0
	Fn11869(m, k, 8922423, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
i:
	m.T0[p].(func(*base.Module, int32, int32))(m, o, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, _consts[43]))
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
	goto j
k:
	i = b - 88
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s&65280 == 0 {
		d = i
		goto e
	}
	if s&255 == 10 {
		goto l
	}
	j = i
m:
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = U + 1
	d = j
e:
	X = *(*int64)(unsafe.Add(a, uint32(d)))
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(l1))) = X
	goto c
l:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	u = t + 8
	T = int32(*(*uint8)(unsafe.Add(a, uint32(t)+17)))
	if T == 0 {
		d = u
		goto e
	}
	j = u
	goto m
}
func Fn7375(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, U, e, v, V, w, W, i, X, x, y, Y, Z, l, z, aa int32
	var n, ab, o, p, q, r, ac, ad, ae, A, af, d, f, B, ag, ah int32
	var ai, s, t, j, aj, ak, C, D, E, al, F, am, G, H, u, I int32
	var J, g, an, ao, ap, aq, ar, as, at, au, h, K, L, N, O, P int32
	var av, aw, ax, ay, az, b, aA, Q, aB, R, aC, c, aD, S, aE, T int32
	var aF int32
	_, _ = aq, ar
	k = 0
	U = m.G0
	e = U - 16
	m.G0 = e
	v = 1
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if V != v {
		goto j
	}
	i = l0 + 48
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if X != 6 {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	l = Z
l:
	z = 16
	aa = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = l + z
	ab = Fn27955(m, n)
	a = m.M
	if aa == ab {
		goto m
	}
	o = 9
	p = i
	q = 1
	r = z
f:
	Fn9525(m, o, q, 0, r, p)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
c:
	m.G0 = e + 16
	return
m:
	ad = Fn8907(m, n)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto n
	}
	A = 0
	af = m.G0
	d = af - 160
	m.G0 = d
	f = -1
	B = Fn27732(m, n, d+156, 25709128, 25709132, 1)
	a = m.M
	if B == f {
		h = f
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, _consts[54]))
	ah = Fn27730(m, B, ag, d+8, 0)
	a = m.M
	if ah == -1 {
		h = f
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if ai&61440 != 16384 {
		goto o
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+156))
	t = Fn27955(m, s)
	a = m.M
	j = *(*int32)(unsafe.Add(a, _consts[54]))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aj != 46 {
		goto g
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if ak != 0 {
		goto g
	}
	C = 1
	D = t + C
	G = D
	H = D
	u = A
	I = C
	J = 0
p:
	g = Fn27977(m, G+J+1)
	a = m.M
	if g == 0 {
		goto q
	}
	an = 47
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(an)
	ao = Fn27949(m, g+1, s)
	a = m.M
	if u != 0 {
		goto r
	}
s:
	if I == 0 {
		goto t
	}
u:
	ar = 25525180
	as = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = g
	at = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if at != 0 {
		goto v
	}
w:
	au = 1
	*(*uint8)(unsafe.Add(a, _consts[56])) = uint8(au)
	h = 0
b:
	m.G0 = d + 160
	if h != 0 {
		goto x
	}
	b = *(*int32)(unsafe.Add(a, _consts[57]))
	if b == 0 {
		goto h
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if aA == 47 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if Q&64 != 0 {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	R = aB - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	if R != 0 {
		goto d
	}
	if Q&128 != 0 {
		goto y
	}
	Fn9438(m, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, _consts[57])) = 0
h:
	c = *(*int32)(unsafe.Add(a, _consts[58]))
	if c == 0 {
		goto i
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aD == 47 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if S&64 != 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	T = aE - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto e
	}
	if S&128 != 0 {
		goto z
	}
	Fn9438(m, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, _consts[58])) = 0
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
j:
	w = 1
	Fn9524(m, w, w)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		o = v
		p = k
		q = k
		r = k
		goto f
	}
a:
	return
k:
	x = 1
	y = Fn9542(m, i, x)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if y != 0 {
		l = y
		goto l
	}
	o = 9
	p = i
	q = x
	r = 16
	goto f
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
o:
	*(*int32)(unsafe.Add(a, _consts[59])) = 54
	h = f
	goto b
g:
	E = t + 1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	F = base.B2i32(al != 0)
	am = Fn27955(m, j)
	a = m.M
	G = E + F
	H = E
	u = F
	I = A
	J = am
	goto p
q:
	*(*int32)(unsafe.Add(a, _consts[59])) = 48
	h = f
	goto b
r:
	ap = 47
	*(*uint8)(unsafe.Add(a, uint32(g+H))) = uint8(ap)
	goto s
t:
	aq = Fn27949(m, ao+t+u, j)
	a = m.M
	goto u
v:
	Fn27978(m, as)
	a = m.M
	goto w
x:
	K = *(*int32)(unsafe.Add(a, _consts[59]))
	L = *(*int32)(unsafe.Add(a, _consts[60]))
	if L == 0 {
		goto A
	}
	O = L
B:
	if uint32(K) <= 76 {
		goto C
	}
	P = 0
D:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[61]))))
	aw = *(*int32)(unsafe.Add(a, uint32(O)+20))
	ax = Fn27816(m, av+24457136, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	ay = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ay
	Fn8924(m, 0, 2, 9242550, e)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
A:
	N = 25709480
	*(*int32)(unsafe.Add(a, _consts[60])) = N
	O = N
	goto B
C:
	P = K
	goto D
y:
	Fn27978(m, b)
	a = m.M
	goto d
z:
	Fn27978(m, c)
	a = m.M
	goto e
}
func Fn7383(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aM, fg, d, bE, fh, bF, fi, X, fj, bG, bH, fk, fl, B, bI, fm int32
	var e, fn, aN, aO, aP, aQ, fo, f, k, fp, q, bJ, aR, bK, fq, bL int32
	var Y, C, bM, fr, aS, bN, bO, bP, Z, fs, bQ, bR, aT, bS, ft, bT int32
	var aa, D, bU, fu, aU, bV, bW, bX, ab, fv, bY, bZ, aV, b0, fw, b1 int32
	var ac, E, b2, fx, aW, b3, b4, b5, ad, fy, b6, b7, aX, b8, fz, b9 int32
	var ae, F, ca, fA, aY, cb, cc, cd, fB, ce, fC, cf, o, s, aZ, u int32
	var cg, ch, ci, cj, a0, ck, cl, cm, a1, cn, co, cp, cq, cr, cs, ct int32
	var cu, cv, cw, cx, cy, cz, cA, cB, af, ag, a2, ah, a3, cC, cD, fD int32
	var a4, cE, cF, G, ai, aj, a5, cG, a6, cH, cI, cJ, cK, cL, v, ak int32
	var cM, g, fE, cN, fF, cO, fG, cP, fH, cQ, fI, cR, fJ, cS, fK, cT int32
	var fL, fM, cU, cV, cW, l, cX, a7, cY, fN, cZ, al, H, c0, fO, a8 int32
	var c1, c2, c3, am, fP, c4, c5, a9, c6, fQ, c7, an, I, c8, fR, ba int32
	var c9, da, db, ao, fS, dc, dd, bb, de, fT, df, ap, J, dg, fU, bc int32
	var dh, di, dj, aq, fV, dk, dl, bd, dm, fW, dn, ar, K, do, fX, be int32
	var dp, dq, dr, fY, b, w, fZ, ds, f0, f1, h, i, f2, r, dt, bf int32
	var du, f3, dv, as, L, dw, f4, bg, dx, dy, dz, at, f5, dA, dB, bh int32
	var dC, f6, dD, au, N, dE, f7, bi, dF, dG, dH, av, f8, dI, dJ, bj int32
	var dK, f9, dL, aw, O, dM, ga, bk, dN, dO, dP, ax, gb, dQ, dR, bl int32
	var dS, gc, dT, ay, P, dU, gd, bm, dV, dW, dX, ge, dY, gf, dZ, p int32
	var t, bn, x, d0, d1, d2, d3, bo, d4, d5, d6, bp, d7, d8, d9, ea int32
	var eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, az, aA, bq, aB, br int32
	var em, en, gg, bs, eo, ep, Q, aC, aD, bt, eq, bu, er, es, et, eu int32
	var ev, y, aE, ew, j, gh, ex, gi, ey, gj, ez, gk, eA, gl, eB, gm int32
	var eC, gn, eD, gp, gq, eE, eF, eG, n, eH, bv, eI, gr, eJ, aF, R int32
	var eK, gs, bw, eL, eM, eN, aG, gt, eO, eP, bx, eQ, gu, eR, aH, S int32
	var eS, gv, by, eT, eU, eV, aI, gw, eW, eX, bz, eY, gx, eZ, aJ, T int32
	var e0, gy, bA, e1, e2, e3, aK, gz, e4, e5, bB, e6, gA, e7, aL, U int32
	var e8, gB, bC, e9, fa, fb, gC, c, z, gD, fc, gE, gF, fd, bD, V int32
	var W, gG, fe, gH, ff, gI int32
	var A int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fr, fu, fx, fA, fO, fR, fU, fX, f4, f7, ga, gd, gs, gv, gy, gB
	aM = 0
	fg = m.G0
	d = fg - 304
	m.G0 = d
	bE = 1
	fh = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if fh != bE {
		goto t
	}
	X = l0 + 48
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if fj != 6 {
		goto u
	}
	fl = *(*int32)(unsafe.Add(a, uint32(X)))
	B = fl
v:
	bI = 16
	fm = *(*int32)(unsafe.Add(a, uint32(B)+12))
	e = B + bI
	fn = Fn27955(m, e)
	a = m.M
	if fm == fn {
		goto w
	}
	aN = X
	aO = 9
	aP = bI
	aQ = 1
j:
	Fn9525(m, aO, aQ, 0, aP, aN)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto c
	}
k:
	m.G0 = d + 304
	return
w:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(d)+288)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+296)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+256)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+264)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+272)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+280)) = A
	f = d + 256 | 8
	k = 0
	fp = m.G0
	q = fp - 16
	switch int32(1) {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = 5
	w = -1
d:
	if w != 0 {
		goto z
	}
	h = d + 288 | 4
	i = 0
	f2 = m.G0
	r = f2 - 16
	switch i {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = 5
	z = -1
e:
	if z == 0 {
		goto C
	}
	gD = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+288)) = uint16(gD)
	fc = 0
	gE = Fn12028(m, d+288, d, 255, fc, fc, 8)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto c
	}
	fd = gE
D:
	if fd != 0 {
		goto E
	}
	bD = d
F:
	V = Fn27955(m, bD)
	a = m.M
	W = Fn9485(m, V&-8+24)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(W))) = 94489280513
	fe = W + 16
	if V != 0 {
		goto G
	}
H:
	gH = 0
	*(*uint8)(unsafe.Add(a, uint32(V+fe))) = uint8(gH)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = W
	goto k
t:
	bF = 1
	Fn9524(m, bF, bF)
	a = m.M
	fi = m.ExcPending
	if fi == 0 {
		aN = aM
		aO = bE
		aP = aM
		aQ = aM
		goto j
	}
c:
	return
u:
	bG = 1
	bH = Fn9542(m, X, bG)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto c
	}
	if bH != 0 {
		B = bH
		goto v
	}
	aN = X
	aO = 9
	aP = 16
	aQ = bG
	goto j
C:
	ff = 0
	Fn8924(m, ff, 2, 8510798, ff)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto k
a:
	w = b
	goto d
y:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ce == 58 {
		goto I
	}
	cf = e
J:
	o = 0
	s = cf
	aZ = ce
	u = -1
K:
	cg = 0
	if base.B2i32(aZ&255 == 58)&base.B2i32(u < cg) == cg {
		goto L
	}
	a1 = 1
	cn = 0
	*(*uint16)(unsafe.Add(a, uint32(q|o&7<<(uint(a1)%32)))) = uint16(cn)
	co = s + a1
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if cp == cn {
		goto M
	}
	if o != 7 {
		cU = cp
		cV = co
		cW = o
		goto l
	}
N:
	w = 0
	goto d
x:
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	aR = bJ - 48
	if 9 < uint32(aR) {
		b = k
		goto a
	}
	bK = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if 9 < uint32(bK-48) {
		goto O
	}
	if bJ == 48 {
		b = k
		goto a
	}
	fq = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	bL = 48
	Y = fq - bL
	C = 10
	bM = aR*C + bK - bL
	fr = base.B2i32(uint32(Y) < uint32(C))
	if uint32(Y) < uint32(C) {
		goto P
	}
	aS = bM
Q:
	if 255 < uint32(aS) {
		b = k
		goto a
	}
	if uint32(Y) < uint32(C) {
		goto R
	}
	bN = 2
S:
	bO = aS
	bP = bN
T:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bO)
	Z = e + bP
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if fs != 46 {
		b = k
		goto a
	}
	bQ = Z + 1
	bR = int32(*(*int8)(unsafe.Add(a, uint32(bQ))))
	aT = bR - 48
	if 9 < uint32(aT) {
		b = k
		goto a
	}
	bS = int32(*(*int8)(unsafe.Add(a, uint32(Z)+2)))
	if 9 < uint32(bS-48) {
		goto U
	}
	if bR == 48 {
		b = k
		goto a
	}
	ft = int32(*(*int8)(unsafe.Add(a, uint32(Z)+3)))
	bT = 48
	aa = ft - bT
	D = 10
	bU = aT*D + bS - bT
	fu = base.B2i32(uint32(aa) < uint32(D))
	if uint32(aa) < uint32(D) {
		goto V
	}
	aU = bU
W:
	if 255 < uint32(aU) {
		b = k
		goto a
	}
	if uint32(aa) < uint32(D) {
		goto X
	}
	bV = 2
Y:
	bW = aU
	bX = bV
Z:
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(bW)
	ab = bX + bQ
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if fv != 46 {
		b = k
		goto a
	}
	bY = ab + 1
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(bY))))
	aV = bZ - 48
	if 9 < uint32(aV) {
		b = k
		goto a
	}
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(ab)+2)))
	if 9 < uint32(b0-48) {
		goto aa
	}
	if bZ == 48 {
		b = k
		goto a
	}
	fw = int32(*(*int8)(unsafe.Add(a, uint32(ab)+3)))
	b1 = 48
	ac = fw - b1
	E = 10
	b2 = aV*E + b0 - b1
	fx = base.B2i32(uint32(ac) < uint32(E))
	if uint32(ac) < uint32(E) {
		goto ab
	}
	aW = b2
ac:
	if 255 < uint32(aW) {
		b = k
		goto a
	}
	if uint32(ac) < uint32(E) {
		goto ad
	}
	b3 = 2
ae:
	b4 = aW
	b5 = b3
af:
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(b4)
	ad = b5 + bY
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if fy != 46 {
		b = k
		goto a
	}
	b6 = ad + 1
	b7 = int32(*(*int8)(unsafe.Add(a, uint32(b6))))
	aX = b7 - 48
	if 9 < uint32(aX) {
		b = k
		goto a
	}
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(ad)+2)))
	if uint32(b8-48) <= 9 {
		goto ag
	}
	cc = aX
	cd = 1
ah:
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(cc)
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(b6+cd))))
	w = base.B2i32(fB == 0)
	goto d
O:
	bO = aR
	bP = 1
	goto T
P:
	aS = Y + bM*C
	goto Q
R:
	bN = 3
	goto S
U:
	bW = aT
	bX = 1
	goto Z
V:
	aU = aa + bU*D
	goto W
X:
	bV = 3
	goto Y
aa:
	b4 = aV
	b5 = 1
	goto af
ab:
	aW = ac + b2*E
	goto ac
ad:
	b3 = 3
	goto ae
ag:
	if b7 == 48 {
		b = k
		goto a
	}
	fz = int32(*(*int8)(unsafe.Add(a, uint32(ad)+3)))
	b9 = 48
	ae = fz - b9
	F = 10
	ca = aX*F + b8 - b9
	fA = base.B2i32(uint32(ae) < uint32(F))
	if uint32(ae) < uint32(F) {
		goto ai
	}
	aY = ca
aj:
	if 255 < uint32(aY) {
		b = k
		goto a
	}
	if uint32(ae) < uint32(F) {
		goto ak
	}
	cb = 2
al:
	cc = aY
	cd = cb
	goto ah
ai:
	aY = ae + ca*F
	goto aj
ak:
	cb = 3
	goto al
I:
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if fC == 58 {
		cf = B + 17
		goto J
	}
	w = 0
	goto d
am:
	l = 0
	cX = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	a7 = cX - 48
	if 9 < uint32(a7) {
		b = l
		goto a
	}
	cY = int32(*(*int8)(unsafe.Add(a, uint32(v)+1)))
	if 9 < uint32(cY-48) {
		goto an
	}
	if cX == 48 {
		b = l
		goto a
	}
	fN = int32(*(*int8)(unsafe.Add(a, uint32(v)+2)))
	cZ = 48
	al = fN - cZ
	H = 10
	c0 = a7*H + cY - cZ
	fO = base.B2i32(uint32(al) < uint32(H))
	if uint32(al) < uint32(H) {
		goto ao
	}
	a8 = c0
ap:
	if 255 < uint32(a8) {
		b = l
		goto a
	}
	if uint32(al) < uint32(H) {
		goto aq
	}
	c1 = 2
ar:
	c2 = a8
	c3 = c1
as:
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(c2)
	am = v + c3
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if fP != 46 {
		b = l
		goto a
	}
	c4 = am + 1
	c5 = int32(*(*int8)(unsafe.Add(a, uint32(c4))))
	a9 = c5 - 48
	if 9 < uint32(a9) {
		b = l
		goto a
	}
	c6 = int32(*(*int8)(unsafe.Add(a, uint32(am)+2)))
	if 9 < uint32(c6-48) {
		goto at
	}
	if c5 == 48 {
		b = l
		goto a
	}
	fQ = int32(*(*int8)(unsafe.Add(a, uint32(am)+3)))
	c7 = 48
	an = fQ - c7
	I = 10
	c8 = a9*I + c6 - c7
	fR = base.B2i32(uint32(an) < uint32(I))
	if uint32(an) < uint32(I) {
		goto au
	}
	ba = c8
av:
	if 255 < uint32(ba) {
		b = l
		goto a
	}
	if uint32(an) < uint32(I) {
		goto aw
	}
	c9 = 2
ax:
	da = ba
	db = c9
ay:
	*(*uint8)(unsafe.Add(a, uint32(f)+13)) = uint8(da)
	ao = db + c4
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if fS != 46 {
		b = l
		goto a
	}
	dc = ao + 1
	dd = int32(*(*int8)(unsafe.Add(a, uint32(dc))))
	bb = dd - 48
	if 9 < uint32(bb) {
		b = l
		goto a
	}
	de = int32(*(*int8)(unsafe.Add(a, uint32(ao)+2)))
	if 9 < uint32(de-48) {
		goto az
	}
	if dd == 48 {
		b = l
		goto a
	}
	fT = int32(*(*int8)(unsafe.Add(a, uint32(ao)+3)))
	df = 48
	ap = fT - df
	J = 10
	dg = bb*J + de - df
	fU = base.B2i32(uint32(ap) < uint32(J))
	if uint32(ap) < uint32(J) {
		goto aA
	}
	bc = dg
aB:
	if 255 < uint32(bc) {
		b = l
		goto a
	}
	if uint32(ap) < uint32(J) {
		goto aC
	}
	dh = 2
aD:
	di = bc
	dj = dh
aE:
	*(*uint8)(unsafe.Add(a, uint32(f)+14)) = uint8(di)
	aq = dj + dc
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if fV != 46 {
		b = l
		goto a
	}
	dk = aq + 1
	dl = int32(*(*int8)(unsafe.Add(a, uint32(dk))))
	bd = dl - 48
	if 9 < uint32(bd) {
		b = l
		goto a
	}
	dm = int32(*(*int8)(unsafe.Add(a, uint32(aq)+2)))
	if uint32(dm-48) <= 9 {
		goto aF
	}
	dq = bd
	dr = 1
aG:
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(dq)
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(dk+dr))))
	b = base.B2i32(fY == 0)
	goto a
l:
	o = o + 1
	s = cV
	aZ = cU
	u = cW
	goto K
aH:
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+1)))
	cU = fM
	cV = a2 + 1
	cW = u
	goto l
f:
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	g = 8
	fE = cM<<(uint(g)%32) | int32(uint32(cM)>>(uint(g)%32))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(fE)
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(q)+2)))
	fF = cN<<(uint(g)%32) | int32(uint32(cN)>>(uint(g)%32))
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(fF)
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	fG = cO<<(uint(g)%32) | int32(uint32(cO)>>(uint(g)%32))
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(fG)
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(q)+6)))
	fH = cP<<(uint(g)%32) | int32(uint32(cP)>>(uint(g)%32))
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(fH)
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(q)+8)))
	fI = cQ<<(uint(g)%32) | int32(uint32(cQ)>>(uint(g)%32))
	*(*uint16)(unsafe.Add(a, uint32(f)+8)) = uint16(fI)
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(q)+10)))
	fJ = cR<<(uint(g)%32) | int32(uint32(cR)>>(uint(g)%32))
	*(*uint16)(unsafe.Add(a, uint32(f)+10)) = uint16(fJ)
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(q)+12)))
	fK = cS<<(uint(g)%32) | int32(uint32(cS)>>(uint(g)%32))
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(fK)
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(q)+14)))
	fL = cT<<(uint(g)%32) | int32(uint32(cT)>>(uint(g)%32))
	*(*uint16)(unsafe.Add(a, uint32(f)+14)) = uint16(fL)
	if ak == 0 {
		goto am
	}
	w = 1
	goto d
m:
	cG = 1
	a6 = q + a5<<(uint(cG)%32)
	cH = (G-a5)<<(uint(cG)%32) + 2
	if cH != 0 {
		goto aI
	}
aJ:
	if 6 < G {
		v = ai
		ak = aj
		goto f
	}
	cI = 1
	cJ = 7 - G
	if cJ <= cI {
		goto aK
	}
	cK = cJ
aL:
	cL = cK << 1
	if cL == 0 {
		v = ai
		ak = aj
		goto f
	}
	base.MemoryFill(m, a6, int32(0), cL)
	v = ai
	ak = aj
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(q|o&7<<1))) = uint16(af)
	a2 = s + ag
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if ah == 0 {
		goto aM
	}
	a3 = 0
	if o == 7 {
		b = a3
		goto a
	}
	if ah == 58 {
		goto aH
	}
	if ah != 46 {
		b = a3
		goto a
	}
	if base.B2i32(u < 0)&base.B2i32(uint32(o) <= 5) != 0 {
		b = a3
		goto a
	}
	cC = 1
	cD = o + cC
	fD = 0
	*(*uint16)(unsafe.Add(a, uint32(q|cD&7<<(uint(cC)%32)))) = uint16(fD)
	a4 = cD
n:
	cE = 0
	cF = base.B2i32(ah == cE)
	if u < cE {
		v = s
		ak = cF
		goto f
	}
	G = a4
	ai = s
	aj = cF
	a5 = u
	goto m
o:
	cr = 4
	cs = cq + a0<<(uint(cr)%32)
	ct = int32(*(*int8)(unsafe.Add(a, uint32(s)+2)))
	cu = ct - 48
	if 10 <= uint32(cu) {
		goto aN
	}
	cw = cu
aO:
	cx = cs<<(uint(cr)%32) + cw
	cy = int32(*(*int8)(unsafe.Add(a, uint32(s)+3)))
	cz = cy - 48
	if 10 <= uint32(cz) {
		goto aP
	}
	cB = cz
aQ:
	af = cx<<4 + cB
	ag = 4
	goto g
aR:
	cq = cm - 87
	goto o
L:
	ch = base.I32_extend8_s(aZ)
	ci = ch - 48
	if 10 <= uint32(ci) {
		goto aS
	}
	a0 = ci
aT:
	ck = int32(*(*int8)(unsafe.Add(a, uint32(s)+1)))
	cl = ck - 48
	if uint32(cl) < 10 {
		cq = cl
		goto o
	}
	cm = ck | 32
	if uint32(cm-97) <= 5 {
		goto aR
	}
	af = a0
	ag = 1
	goto g
aS:
	cj = ch | 32
	if 5 < uint32(cj-97) {
		goto N
	}
	a0 = cj - 87
	goto aT
M:
	G = o
	ai = co
	aj = a1
	a5 = o
	goto m
aU:
	af = cx
	ag = 3
	goto g
aV:
	af = cs
	ag = 2
	goto g
aN:
	cv = ct | 32
	if 5 < uint32(cv-97) {
		goto aV
	}
	cw = cv - 87
	goto aO
aP:
	cA = cy | 32
	if 5 < uint32(cA-97) {
		goto aU
	}
	cB = cA - 87
	goto aQ
aM:
	if 0 <= u {
		a4 = o
		goto n
	}
	if o == 7 {
		a4 = o
		goto n
	}
	w = 0
	goto d
aI:
	base.MemoryCopy(m, a6-G<<1+14, a6, cH)
	goto aJ
aK:
	cK = cI
	goto aL
an:
	c2 = a7
	c3 = 1
	goto as
ao:
	a8 = al + c0*H
	goto ap
aq:
	c1 = 3
	goto ar
at:
	da = a9
	db = 1
	goto ay
au:
	ba = an + c8*I
	goto av
aw:
	c9 = 3
	goto ax
az:
	di = bb
	dj = 1
	goto aE
aA:
	bc = ap + dg*J
	goto aB
aC:
	dh = 3
	goto aD
aF:
	if dl == 48 {
		b = l
		goto a
	}
	fW = int32(*(*int8)(unsafe.Add(a, uint32(aq)+3)))
	dn = 48
	ar = fW - dn
	K = 10
	do = bd*K + dm - dn
	fX = base.B2i32(uint32(ar) < uint32(K))
	if uint32(ar) < uint32(K) {
		goto aW
	}
	be = do
aX:
	if 255 < uint32(be) {
		b = l
		goto a
	}
	if uint32(ar) < uint32(K) {
		goto aY
	}
	dp = 2
aZ:
	dq = be
	dr = dp
	goto aG
aW:
	be = ar + do*K
	goto aX
aY:
	dp = 3
	goto aZ
z:
	fZ = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+256)) = uint16(fZ)
	ds = 0
	f0 = Fn12028(m, d+256, d, 255, ds, ds, 8)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto c
	}
	fd = f0
	goto D
b:
	z = c
	goto e
B:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if dY == 58 {
		goto a0
	}
	dZ = e
a1:
	p = 0
	t = dZ
	bn = dY
	x = -1
a2:
	d0 = 0
	if base.B2i32(bn&255 == 58)&base.B2i32(x < d0) == d0 {
		goto a3
	}
	bp = 1
	d7 = 0
	*(*uint16)(unsafe.Add(a, uint32(r|p&7<<(uint(bp)%32)))) = uint16(d7)
	d8 = t + bp
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if d9 == d7 {
		goto a4
	}
	if p != 7 {
		eE = d9
		eF = d8
		eG = p
		goto p
	}
a5:
	z = 0
	goto e
A:
	dt = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	bf = dt - 48
	if 9 < uint32(bf) {
		c = i
		goto b
	}
	du = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if 9 < uint32(du-48) {
		goto a6
	}
	if dt == 48 {
		c = i
		goto b
	}
	f3 = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	dv = 48
	as = f3 - dv
	L = 10
	dw = bf*L + du - dv
	f4 = base.B2i32(uint32(as) < uint32(L))
	if uint32(as) < uint32(L) {
		goto a7
	}
	bg = dw
a8:
	if 255 < uint32(bg) {
		c = i
		goto b
	}
	if uint32(as) < uint32(L) {
		goto a9
	}
	dx = 2
ba:
	dy = bg
	dz = dx
bb:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(dy)
	at = e + dz
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if f5 != 46 {
		c = i
		goto b
	}
	dA = at + 1
	dB = int32(*(*int8)(unsafe.Add(a, uint32(dA))))
	bh = dB - 48
	if 9 < uint32(bh) {
		c = i
		goto b
	}
	dC = int32(*(*int8)(unsafe.Add(a, uint32(at)+2)))
	if 9 < uint32(dC-48) {
		goto bc
	}
	if dB == 48 {
		c = i
		goto b
	}
	f6 = int32(*(*int8)(unsafe.Add(a, uint32(at)+3)))
	dD = 48
	au = f6 - dD
	N = 10
	dE = bh*N + dC - dD
	f7 = base.B2i32(uint32(au) < uint32(N))
	if uint32(au) < uint32(N) {
		goto bd
	}
	bi = dE
be:
	if 255 < uint32(bi) {
		c = i
		goto b
	}
	if uint32(au) < uint32(N) {
		goto bf
	}
	dF = 2
bg:
	dG = bi
	dH = dF
bh:
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(dG)
	av = dH + dA
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if f8 != 46 {
		c = i
		goto b
	}
	dI = av + 1
	dJ = int32(*(*int8)(unsafe.Add(a, uint32(dI))))
	bj = dJ - 48
	if 9 < uint32(bj) {
		c = i
		goto b
	}
	dK = int32(*(*int8)(unsafe.Add(a, uint32(av)+2)))
	if 9 < uint32(dK-48) {
		goto bi
	}
	if dJ == 48 {
		c = i
		goto b
	}
	f9 = int32(*(*int8)(unsafe.Add(a, uint32(av)+3)))
	dL = 48
	aw = f9 - dL
	O = 10
	dM = bj*O + dK - dL
	ga = base.B2i32(uint32(aw) < uint32(O))
	if uint32(aw) < uint32(O) {
		goto bj
	}
	bk = dM
bk:
	if 255 < uint32(bk) {
		c = i
		goto b
	}
	if uint32(aw) < uint32(O) {
		goto bl
	}
	dN = 2
bm:
	dO = bk
	dP = dN
bn:
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(dO)
	ax = dP + dI
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if gb != 46 {
		c = i
		goto b
	}
	dQ = ax + 1
	dR = int32(*(*int8)(unsafe.Add(a, uint32(dQ))))
	bl = dR - 48
	if 9 < uint32(bl) {
		c = i
		goto b
	}
	dS = int32(*(*int8)(unsafe.Add(a, uint32(ax)+2)))
	if uint32(dS-48) <= 9 {
		goto bo
	}
	dW = bl
	dX = 1
bp:
	*(*uint8)(unsafe.Add(a, uint32(h)+3)) = uint8(dW)
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(dQ+dX))))
	z = base.B2i32(ge == 0)
	goto e
a6:
	dy = bf
	dz = 1
	goto bb
a7:
	bg = as + dw*L
	goto a8
a9:
	dx = 3
	goto ba
bc:
	dG = bh
	dH = 1
	goto bh
bd:
	bi = au + dE*N
	goto be
bf:
	dF = 3
	goto bg
bi:
	dO = bj
	dP = 1
	goto bn
bj:
	bk = aw + dM*O
	goto bk
bl:
	dN = 3
	goto bm
bo:
	if dR == 48 {
		c = i
		goto b
	}
	gc = int32(*(*int8)(unsafe.Add(a, uint32(ax)+3)))
	dT = 48
	ay = gc - dT
	P = 10
	dU = bl*P + dS - dT
	gd = base.B2i32(uint32(ay) < uint32(P))
	if uint32(ay) < uint32(P) {
		goto bq
	}
	bm = dU
br:
	if 255 < uint32(bm) {
		c = i
		goto b
	}
	if uint32(ay) < uint32(P) {
		goto bs
	}
	dV = 2
bt:
	dW = bm
	dX = dV
	goto bp
bq:
	bm = ay + dU*P
	goto br
bs:
	dV = 3
	goto bt
a0:
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if gf == 58 {
		dZ = B + 17
		goto a1
	}
	z = 0
	goto e
bu:
	n = 0
	eH = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	bv = eH - 48
	if 9 < uint32(bv) {
		c = n
		goto b
	}
	eI = int32(*(*int8)(unsafe.Add(a, uint32(y)+1)))
	if 9 < uint32(eI-48) {
		goto bv
	}
	if eH == 48 {
		c = n
		goto b
	}
	gr = int32(*(*int8)(unsafe.Add(a, uint32(y)+2)))
	eJ = 48
	aF = gr - eJ
	R = 10
	eK = bv*R + eI - eJ
	gs = base.B2i32(uint32(aF) < uint32(R))
	if uint32(aF) < uint32(R) {
		goto bw
	}
	bw = eK
bx:
	if 255 < uint32(bw) {
		c = n
		goto b
	}
	if uint32(aF) < uint32(R) {
		goto by
	}
	eL = 2
bz:
	eM = bw
	eN = eL
bA:
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(eM)
	aG = y + eN
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if gt != 46 {
		c = n
		goto b
	}
	eO = aG + 1
	eP = int32(*(*int8)(unsafe.Add(a, uint32(eO))))
	bx = eP - 48
	if 9 < uint32(bx) {
		c = n
		goto b
	}
	eQ = int32(*(*int8)(unsafe.Add(a, uint32(aG)+2)))
	if 9 < uint32(eQ-48) {
		goto bB
	}
	if eP == 48 {
		c = n
		goto b
	}
	gu = int32(*(*int8)(unsafe.Add(a, uint32(aG)+3)))
	eR = 48
	aH = gu - eR
	S = 10
	eS = bx*S + eQ - eR
	gv = base.B2i32(uint32(aH) < uint32(S))
	if uint32(aH) < uint32(S) {
		goto bC
	}
	by = eS
bD:
	if 255 < uint32(by) {
		c = n
		goto b
	}
	if uint32(aH) < uint32(S) {
		goto bE
	}
	eT = 2
bF:
	eU = by
	eV = eT
bG:
	*(*uint8)(unsafe.Add(a, uint32(h)+13)) = uint8(eU)
	aI = eV + eO
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if gw != 46 {
		c = n
		goto b
	}
	eW = aI + 1
	eX = int32(*(*int8)(unsafe.Add(a, uint32(eW))))
	bz = eX - 48
	if 9 < uint32(bz) {
		c = n
		goto b
	}
	eY = int32(*(*int8)(unsafe.Add(a, uint32(aI)+2)))
	if 9 < uint32(eY-48) {
		goto bH
	}
	if eX == 48 {
		c = n
		goto b
	}
	gx = int32(*(*int8)(unsafe.Add(a, uint32(aI)+3)))
	eZ = 48
	aJ = gx - eZ
	T = 10
	e0 = bz*T + eY - eZ
	gy = base.B2i32(uint32(aJ) < uint32(T))
	if uint32(aJ) < uint32(T) {
		goto bI
	}
	bA = e0
bJ:
	if 255 < uint32(bA) {
		c = n
		goto b
	}
	if uint32(aJ) < uint32(T) {
		goto bK
	}
	e1 = 2
bL:
	e2 = bA
	e3 = e1
bM:
	*(*uint8)(unsafe.Add(a, uint32(h)+14)) = uint8(e2)
	aK = e3 + eW
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if gz != 46 {
		c = n
		goto b
	}
	e4 = aK + 1
	e5 = int32(*(*int8)(unsafe.Add(a, uint32(e4))))
	bB = e5 - 48
	if 9 < uint32(bB) {
		c = n
		goto b
	}
	e6 = int32(*(*int8)(unsafe.Add(a, uint32(aK)+2)))
	if uint32(e6-48) <= 9 {
		goto bN
	}
	fa = bB
	fb = 1
bO:
	*(*uint8)(unsafe.Add(a, uint32(h)+15)) = uint8(fa)
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(e4+fb))))
	c = base.B2i32(gC == 0)
	goto b
p:
	p = p + 1
	t = eF
	bn = eE
	x = eG
	goto a2
bP:
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+1)))
	eE = gq
	eF = bq + 1
	eG = x
	goto p
h:
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	j = 8
	gh = ew<<(uint(j)%32) | int32(uint32(ew)>>(uint(j)%32))
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(gh)
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(r)+2)))
	gi = ex<<(uint(j)%32) | int32(uint32(ex)>>(uint(j)%32))
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(gi)
	ey = int32(*(*uint16)(unsafe.Add(a, uint32(r)+4)))
	gj = ey<<(uint(j)%32) | int32(uint32(ey)>>(uint(j)%32))
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(gj)
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(r)+6)))
	gk = ez<<(uint(j)%32) | int32(uint32(ez)>>(uint(j)%32))
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(gk)
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(r)+8)))
	gl = eA<<(uint(j)%32) | int32(uint32(eA)>>(uint(j)%32))
	*(*uint16)(unsafe.Add(a, uint32(h)+8)) = uint16(gl)
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(r)+10)))
	gm = eB<<(uint(j)%32) | int32(uint32(eB)>>(uint(j)%32))
	*(*uint16)(unsafe.Add(a, uint32(h)+10)) = uint16(gm)
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(r)+12)))
	gn = eC<<(uint(j)%32) | int32(uint32(eC)>>(uint(j)%32))
	*(*uint16)(unsafe.Add(a, uint32(h)+12)) = uint16(gn)
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(r)+14)))
	gp = eD<<(uint(j)%32) | int32(uint32(eD)>>(uint(j)%32))
	*(*uint16)(unsafe.Add(a, uint32(h)+14)) = uint16(gp)
	if aE == 0 {
		goto bu
	}
	z = 1
	goto e
q:
	eq = 1
	bu = r + bt<<(uint(eq)%32)
	er = (Q-bt)<<(uint(eq)%32) + 2
	if er != 0 {
		goto bQ
	}
bR:
	if 6 < Q {
		y = aC
		aE = aD
		goto h
	}
	es = 1
	et = 7 - Q
	if et <= es {
		goto bS
	}
	eu = et
bT:
	ev = eu << 1
	if ev == 0 {
		y = aC
		aE = aD
		goto h
	}
	base.MemoryFill(m, bu, int32(0), ev)
	y = aC
	aE = aD
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(r|p&7<<1))) = uint16(az)
	bq = t + aA
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if aB == 0 {
		goto bU
	}
	br = 0
	if p == 7 {
		c = br
		goto b
	}
	if aB == 58 {
		goto bP
	}
	if aB != 46 {
		c = br
		goto b
	}
	if base.B2i32(x < 0)&base.B2i32(uint32(p) <= 5) != 0 {
		c = br
		goto b
	}
	em = 1
	en = p + em
	gg = 0
	*(*uint16)(unsafe.Add(a, uint32(r|en&7<<(uint(em)%32)))) = uint16(gg)
	bs = en
r:
	eo = 0
	ep = base.B2i32(aB == eo)
	if x < eo {
		y = t
		aE = ep
		goto h
	}
	Q = bs
	aC = t
	aD = ep
	bt = x
	goto q
s:
	eb = 4
	ec = ea + bo<<(uint(eb)%32)
	ed = int32(*(*int8)(unsafe.Add(a, uint32(t)+2)))
	ee = ed - 48
	if 10 <= uint32(ee) {
		goto bV
	}
	eg = ee
bW:
	eh = ec<<(uint(eb)%32) + eg
	ei = int32(*(*int8)(unsafe.Add(a, uint32(t)+3)))
	ej = ei - 48
	if 10 <= uint32(ej) {
		goto bX
	}
	el = ej
bY:
	az = eh<<4 + el
	aA = 4
	goto i
bZ:
	ea = d6 - 87
	goto s
a3:
	d1 = base.I32_extend8_s(bn)
	d2 = d1 - 48
	if 10 <= uint32(d2) {
		goto b0
	}
	bo = d2
b1:
	d4 = int32(*(*int8)(unsafe.Add(a, uint32(t)+1)))
	d5 = d4 - 48
	if uint32(d5) < 10 {
		ea = d5
		goto s
	}
	d6 = d4 | 32
	if uint32(d6-97) <= 5 {
		goto bZ
	}
	az = bo
	aA = 1
	goto i
b0:
	d3 = d1 | 32
	if 5 < uint32(d3-97) {
		goto a5
	}
	bo = d3 - 87
	goto b1
a4:
	Q = p
	aC = d8
	aD = bp
	bt = p
	goto q
b2:
	az = eh
	aA = 3
	goto i
b3:
	az = ec
	aA = 2
	goto i
bV:
	ef = ed | 32
	if 5 < uint32(ef-97) {
		goto b3
	}
	eg = ef - 87
	goto bW
bX:
	ek = ei | 32
	if 5 < uint32(ek-97) {
		goto b2
	}
	el = ek - 87
	goto bY
bU:
	if 0 <= x {
		bs = p
		goto r
	}
	if p == 7 {
		bs = p
		goto r
	}
	z = 0
	goto e
bQ:
	base.MemoryCopy(m, bu-Q<<1+14, bu, er)
	goto bR
bS:
	eu = es
	goto bT
bv:
	eM = bv
	eN = 1
	goto bA
bw:
	bw = aF + eK*R
	goto bx
by:
	eL = 3
	goto bz
bB:
	eU = bx
	eV = 1
	goto bG
bC:
	by = aH + eS*S
	goto bD
bE:
	eT = 3
	goto bF
bH:
	e2 = bz
	e3 = 1
	goto bM
bI:
	bA = aJ + e0*T
	goto bJ
bK:
	e1 = 3
	goto bL
bN:
	if e5 == 48 {
		c = n
		goto b
	}
	gA = int32(*(*int8)(unsafe.Add(a, uint32(aK)+3)))
	e7 = 48
	aL = gA - e7
	U = 10
	e8 = bB*U + e6 - e7
	gB = base.B2i32(uint32(aL) < uint32(U))
	if uint32(aL) < uint32(U) {
		goto b4
	}
	bC = e8
b5:
	if 255 < uint32(bC) {
		c = n
		goto b
	}
	if uint32(aL) < uint32(U) {
		goto b6
	}
	e9 = 2
b7:
	fa = bC
	fb = e9
	goto bO
b4:
	bC = aL + e8*U
	goto b5
b6:
	e9 = 3
	goto b7
E:
	bD = e
	goto F
G:
	base.MemoryCopy(m, fe, bD, V)
	goto H
}
func Fn7428(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, G, c, l, n, H, d, I, o, p, J, q, e, r, K, L int32
	var s, t, u, v, f, g, h, i, N, O, P, Q, R, S, w, x int32
	var T, b, y, z, j, U, A, V, B, W, C, X, Y, D, E, Z int32
	var aa, ab, F, ac int32
	k = 0
	G = m.G0
	c = G - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l-3) <= 4294967293 {
		goto g
	}
	d = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I != 6 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q != 0 {
		e = q
		goto e
	}
	s = 0
i:
	if l == 1 {
		goto f
	}
	t = l0 - -64
	u = 9
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if v == u {
		goto j
	}
	if v == 1 {
		goto f
	}
	f = u
	g = t
	h = 15
	i = 2
b:
	Fn9525(m, f, i, 0, h, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	return
d:
	y = s + 16
	z = 0
	j = Fn9259(m, y, z, z)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if j != 0 {
		goto k
	}
l:
	Fn9209(m, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	B = 0
	Fn8924(m, B, 2, 8602498, B)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
f:
	Fn9208(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[62]))
	if w != 0 {
		b = w
		goto d
	}
	x = Fn9266(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = x
	b = x
	goto d
j:
	Fn9208(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, _consts[63]))
	Q = Fn11503(m, t, 8435288, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	b = Q
	goto d
g:
	n = 1
	Fn9524(m, n, 2)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		f = n
		g = k
		h = k
		i = k
		goto b
	}
a:
	return
e:
	r = 16
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = Fn27955(m, e+r)
	a = m.M
	if K == L {
		s = e
		goto i
	}
	f = 9
	g = d
	h = r
	i = 1
	goto b
h:
	o = 1
	p = Fn9542(m, d, o)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if p != 0 {
		e = p
		goto e
	}
	f = 9
	g = d
	h = 16
	i = o
	goto b
m:
	C = *(*int32)(unsafe.Add(a, uint32(A)+24))
	if C == 0 {
		goto n
	}
	aa = m.T0[C].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, y, 8, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto o
	}
	F = 2
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = F
	Fn9209(m, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto c
k:
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	if A != 0 {
		goto m
	}
	goto l
n:
	Fn9209(m, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	D = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if D != 0 {
		goto q
	}
	E = 8602608
r:
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	Fn8924(m, 0, 2, 8760359, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
q:
	E = D
	goto r
o:
	F = 3
	goto p
}
func Fn7434(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, n, F, g, G, o, p, H, q, h, r, I, J, s, i, t int32
	var K, u, v, L, w, j, N, O, x, y, z, A, b, c, d, e int32
	var P, Q, R, S, T, U, B, C, V, f, l, D, W, X, Y, Z int32
	var aa, ab, ac, E, ad int32
	k = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n&-2 != 2 {
		goto h
	}
	g = l0 + 48
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G != 6 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if q != 0 {
		h = q
		goto d
	}
	s = 0
j:
	i = l0 - -64
	t = 16
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if K != 6 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w != 0 {
		j = w
		goto e
	}
	x = 0
l:
	if n == 2 {
		goto f
	}
	y = l0 + 80
	z = 9
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if A == z {
		goto m
	}
	if A == 1 {
		goto f
	}
	b = y
	c = z
	d = 15
	e = 3
b:
	Fn9525(m, c, e, 0, d, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return
c:
	l = s + 16
	D = 0
	W = Fn9259(m, l, D, D)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 25491428 {
		goto g
	}
	Y = Fn8907(m, l)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto g
	}
	Fn9209(m, f)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
f:
	Fn9208(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[62]))
	if B != 0 {
		f = B
		goto c
	}
	C = Fn9266(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = C
	f = C
	goto c
m:
	Fn9208(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, _consts[63]))
	S = Fn11503(m, y, 8435288, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = S
	goto c
h:
	Fn9524(m, 2, 3)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		b = k
		c = 1
		d = k
		e = k
		goto b
	}
a:
	return
d:
	r = 16
	I = *(*int32)(unsafe.Add(a, uint32(h)+12))
	J = Fn27955(m, h+r)
	a = m.M
	if I == J {
		s = h
		goto j
	}
	b = g
	c = 9
	d = r
	e = 1
	goto b
i:
	o = 1
	p = Fn9542(m, g, o)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if p != 0 {
		h = p
		goto d
	}
	b = g
	c = 9
	d = 16
	e = o
	goto b
e:
	N = *(*int32)(unsafe.Add(a, uint32(j)+12))
	O = Fn27955(m, j+16)
	a = m.M
	if N == O {
		x = j
		goto l
	}
	b = i
	c = 9
	d = t
	e = 2
	goto b
k:
	u = 2
	v = Fn9542(m, i, u)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if v != 0 {
		j = v
		goto e
	}
	b = i
	c = 9
	d = t
	e = u
	goto b
g:
	ab = Fn7435(m, l, x+16, 0, f)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto n
	}
	E = 3
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	Fn9209(m, f)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	return
n:
	E = 2
	goto o
}
func Fn7756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, ae, b, C, D, E, af, ag, F, ah, ai, aj, f, ak, al, am int32
	var an, g, n, G, o, H, r, ao, h, ap, I, aq, s, ar, as, i int32
	var c, J, at, K, au, L, av, N, t, j, d, u, v, aw, w, ax int32
	var x, ay, O, P, az, p, y, Q, R, S, aA, aB, T, aC, aD, U int32
	var aE, V, W, aF, aG, X, aH, aI, Y, aJ, Z, aa, aK, ab, ac, q int32
	var z, aL, k, aM, ad, aN, A, aO, aP, l, B int32
	e = 0
	ae = m.G0
	b = ae - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	C = 16
	if l4 == e {
		goto k
	}
	D = 8599444
	E = 8455771
	af = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	ag = Fn27955(m, D)
	a = m.M
	F = Fn11250(m, af, D, ag)
	a = m.M
	if F == 0 {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(F)))
	ai = Fn27955(m, E)
	a = m.M
	aj = Fn11250(m, ah, E, ai)
	a = m.M
	f = aj
m:
	if f == 0 {
		g = C
		n = e
		goto c
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ak == 4 {
		goto n
	}
	am = Fn11633(m, f, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	g = am
	n = 1
c:
	G = 8389058
	o = b + 44
	if l1 != 0 {
		r = l1
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	if H != 0 {
		r = H
		goto f
	}
	i = 0
d:
	if i == 0 {
		B = e
		goto g
	}
	c = i
	J = e
o:
	if l2 != 0 {
		goto p
	}
	K = J
q:
	if l3 != 0 {
		goto r
	}
	L = 0
s:
	if base.B2i32(K != g)&base.B2i32(L != g) == 0 {
		goto t
	}
u:
	N = Fn27955(m, c)
	a = m.M
	if N != 0 {
		goto v
	}
	S = c
w:
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(aA)
	if l2 == 0 {
		goto h
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	T = Fn9149(m, c, 0, aB&1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if T != 0 {
		goto x
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if U != 0 {
		goto y
	}
	V = 0
z:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	W = 0
	Fn9215(m, W, V, 8, 2, W, 22, 9232743, b+16)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
h:
	if l3 == 0 {
		goto i
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	X = Fn9149(m, c, 0, aG&1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if X != 0 {
		goto A
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if Y != 0 {
		goto B
	}
	Z = 0
C:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	aa = 0
	Fn9215(m, aa, Z, 8, 2, aa, 22, 9232743, b)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
i:
	ab = 0
	ac = 8389058
	q = b + 44
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if z != 0 {
		goto D
	}
	l = 0
e:
	if l != 0 {
		c = l
		J = ab
		goto o
	}
	B = ab
g:
	m.G0 = b + 48
	return B
k:
	g = C
	n = e
	goto c
l:
	f = 0
	goto m
n:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	g = al
	n = 1
	goto c
a:
	return 0
f:
	ao = Fn27962(m, r, G)
	a = m.M
	h = ao + r
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ap == 0 {
		goto E
	}
	aq = Fn27950(m, h, G)
	a = m.M
	s = aq + h
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ar != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	i = h
	goto d
E:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = I
	i = I
	goto d
F:
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(as)
	*(*int32)(unsafe.Add(a, uint32(o))) = s + 1
	i = h
	goto d
p:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = at
	goto q
r:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	L = au
	goto s
t:
	if n != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 16
	Fn11863(m, 8192, 8883379, b+32)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto u
G:
	B = -1
	goto g
v:
	t = N
	j = c
	d = c
H:
	u = t - 1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if v == 43 {
		goto I
	}
	if uint32(u) < 2 {
		goto b
	}
	if v != 37 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	ax = Fn27805(m, w)
	a = m.M
	if ax == 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	ay = Fn27805(m, x)
	a = m.M
	if ay == 0 {
		goto b
	}
	O = 6
	P = 9
	az = int32(uint32(x)>>(uint(O)%32))*P + (x&15 | (int32(uint32(w)>>(uint(O)%32))*P+w)<<4)
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(az)
	p = t - 3
	y = d + 2
j:
	Q = 1
	R = j + Q
	if p != 0 {
		t = p
		j = R
		d = y + Q
		goto H
	}
	S = R
	goto w
I:
	aw = 32
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(aw)
	p = u
	y = d
	goto j
b:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(v)
	p = u
	y = d
	goto j
x:
	Fn9155(m, l0+8, T)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto h
y:
	aE = *(*int32)(unsafe.Add(a, uint32(U)+16))
	V = aE
	goto z
A:
	Fn9155(m, l0+24, X)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto i
B:
	aJ = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	Z = aJ
	goto C
D:
	aL = Fn27962(m, z, ac)
	a = m.M
	k = aL + z
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aM == 0 {
		goto J
	}
	aN = Fn27950(m, k, ac)
	a = m.M
	A = aN + k
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aO != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	l = k
	goto e
J:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	l = ad
	goto e
K:
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(aP)
	*(*int32)(unsafe.Add(a, uint32(q))) = A + 1
	l = k
	goto e
}
func Fn7854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, Z, j, aa, p, q, D, ab, r, s, ac, f, t, b, g, h int32
	var ad, u, ae, E, F, G, H, v, af, I, J, k, l, n, o, K int32
	var L, N, O, P, Q, R, c, d, w, S, x, y, z, T, U, V int32
	var A, W, B, X, e, i, ag, Y, ah int32
	_ = af
	C = 0
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if Z == C {
		goto f
	}
	j = l0 + l1 - 1
g:
	if uint32(j) < uint32(l0) {
		goto h
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	p = j - 1
	if aa == 47 {
		j = p
		goto g
	}
	q = p + 2
	D = p + 1
	if uint32(D) <= uint32(l0) {
		c = l0
		d = q
		goto a
	}
	r = D
i:
	s = r - 1
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ac != 47 {
		goto j
	}
	c = r
	d = q
a:
	w = d - c
	if l2 == 0 {
		e = w
		goto b
	}
	if uint32(w) <= uint32(l3) {
		e = w
		goto b
	}
	S = d - l3
	x = 0
	if l3 == x {
		B = x
		goto c
	}
	y = S
	z = l2
	T = l3
k:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if U == V {
		goto l
	}
	B = U - V
c:
	if B != 0 {
		goto m
	}
	X = S
n:
	e = X - c
b:
	i = Fn9485(m, e&-8+24)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	Y = i + 16
	if e != 0 {
		goto p
	}
q:
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(Y+e))) = uint8(ah)
	return i
r:
	f = l0
	t = l1
	b = l0
	g = C
	h = l0
s:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ad == 0 {
		goto d
	}
	u = Fn27861(m, 0, b, t)
	a = m.M
	switch u {
	case 0:
		N = f
		O = b
		P = g
		Q = h
		goto t
	case 1:
		goto u
	default:
	}
	if u < 0 {
		goto v
	}
	I = u
w:
	if g != 0 {
		goto x
	}
	J = b
y:
	k = J
	l = I
	n = h
	o = 1
e:
	K = b + l
	L = t - l
	if L != 0 {
		f = k
		t = L
		b = K
		g = o
		h = n
		goto s
	}
	N = k
	O = K
	P = o
	Q = n
t:
	if P == 1 {
		goto z
	}
	R = Q
A:
	c = N
	d = R
	goto a
f:
	if l1 != 0 {
		goto r
	}
	c = l0
	d = l0
	goto a
h:
	ab = *(*int32)(unsafe.Add(a, _consts[10]))
	return ab
j:
	if uint32(l0) < uint32(s) {
		r = s
		goto i
	}
	c = l0
	d = q
	goto a
d:
	if g != 0 {
		goto B
	}
	G = b
C:
	H = 1
	k = G
	l = H
	n = h
	o = H
	goto e
u:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ae != 47 {
		goto d
	}
	E = 1
	if g == E {
		goto D
	}
	F = h
E:
	k = f
	l = E
	n = F
	o = 0
	goto e
D:
	F = b
	goto E
B:
	G = f
	goto C
v:
	v = 0
	af = Fn27861(m, v, v, v)
	a = m.M
	I = 1
	goto w
x:
	J = f
	goto y
z:
	R = O
	goto A
l:
	A = 1
	W = T - A
	if W != 0 {
		y = y + A
		z = z + A
		T = W
		goto k
	}
	B = x
	goto c
m:
	X = d
	goto n
o:
	return 0
p:
	base.MemoryCopy(m, Y, c, e)
	goto q
}
func Fn7984(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, p, g, k, d, c, q, r, s, t, h, l, u, n, v, w int32
	var i, x, e, y, z, j, f, A, o, B, C int32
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
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(w)
	i = 0
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if x != 1 {
		j = i
		goto c
	}
	e = Fn9490(m, b, 1, i, 24)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
		z = *(*int32)(unsafe.Add(a, uint32(e)+4))
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = z & -513
		return e
	}
b:
	return 0
c:
	f = Fn9485(m, j&-8+24)
	a = m.M
	A = m.ExcPending
	if A != 0 {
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
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if B&64 == 0 {
		goto i
	}
j:
	return f
e:
	k = l0
	d = g
k:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if c == 32 {
		goto l
	}
	if uint32((c-58)&255) < 7 {
		goto a
	}
	if base.B2i32(uint32(c) < 48)&base.B2i32(uint32((c-47)&255) < 254) != 0 {
		goto a
	}
	if 122 < uint32(c) {
		goto a
	}
	if base.B2i32(c == 95)|base.B2i32(uint32((c-97)&255) < 250) != 0 {
		goto m
	}
a:
	r = 37
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(r)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c&15)+uint32(_consts[65]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(s)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>4))+uint32(_consts[65]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(t)
	h = d + 3
n:
	l = k + 1
	if uint32(l) < uint32(l0+l1) {
		k = l
		d = h
		goto k
	}
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(u)
	n = h - g
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if v&64 != 0 {
		j = n
		goto c
	}
	i = n
	goto f
d:
	h = d + 1
	goto n
l:
	q = 43
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(q)
	goto d
m:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(c)
	goto d
g:
	base.MemoryCopy(m, f+16, g, o)
	goto h
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = C - 1
	goto j
}
func Fn8053(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ab, ac, cQ, I, am, an, eM, f, cR, cS, cT, eN, cU, cV, cW, cX int32
	var cY, cZ, c0, c1, j, ao, ap, aq, ar, as, at, au, av, c2, aw, o int32
	var p, b, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, J, eO, eP, aN, c3, aO, c4, K, aP, ad, aQ, L, aR, c5 int32
	var aS, y, aT, ae, aU, c6, aV, z, aW, N, aX, eQ, eR, c7, c8, c9 int32
	var da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp int32
	var dq, dr, eS, aY, A, B, x, w, ds, eT, g, dt, du, eU, eV, eW int32
	var eX, eY, eZ, e0, e1, e2, k, aZ, a0, a1, a2, a3, a4, a5, a6, dv int32
	var a7, q, r, c, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj int32
	var bk, bl, bm, bn, O, e3, e4, bo, dw, bp, dx, P, bq, af, br, Q int32
	var bs, dy, bt, C, bu, ag, bv, dz, bw, D, bx, R, by, e5, e6, dA int32
	var dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, bz, bA int32
	var e7, h, dP, dQ, dR, e8, dS, dT, dU, dV, dW, dX, dY, dZ, l, bB int32
	var bC, bD, bE, bF, bG, bH, bI, d0, bJ, s, t, d, bK, bL, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, S, e9, fa, b0 int32
	var d1, b1, d2, T, b2, ah, b3, U, b4, d3, b5, E, b6, ai, b7, d4 int32
	var b8, F, b9, V, ca, fb, fc, d5, d6, d7, d8, d9, ea, eb, ec, ed int32
	var ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, cb, cc, W int32
	var cd, er, ce, fd, i, es, et, fe, ff, fg, fh, fi, fj, fk, fl, fm int32
	var n, cf, cg, ch, ci, cj, ck, cl, cm, eu, cn, u, v, e, co, cp int32
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, X, fn int32
	var fo, cE, ev, cF, ew, Y, cG, aj, cH, Z, cI, ex, cJ, G, cK, ak int32
	var cL, ey, cM, H, cN, aa, cO, fp, fq, ez, eA, eB, eC, eD, eE, eF int32
	var eG, eH, eI, eJ, eK, eL, al, cP int32
	var fr, fs, ft, fu, fv, fw, fx, fy int64
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if ab != 0 {
		goto d
	}
	A = l0
	B = l1
e:
	if 64 <= uint32(B) {
		goto f
	}
	eq = A
	cb = B
g:
	if cb == 0 {
		goto h
	}
	cc = eq
	W = cb
a:
	cd = l2 + 44
	er = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if W != 0 {
		goto i
	}
j:
	ce = W + er
	if uint32(ce) < 64 {
		cP = ce
		goto b
	}
	fd = m.G0
	i = fd - 256
	m.G0 = i
	es = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	et = es + 64
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = et
	if uint32(et) < uint32(es) {
		goto k
	}
l:
	ff = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	fg = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	fh = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	fi = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	fj = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	fk = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	fl = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = cd
	cf = ff
	cg = fg
	ch = fh
	ci = fi
	cj = fj
	ck = fk
	cl = fl
	cm = fm
	eu = 16
m:
	cn = *(*int32)(unsafe.Add(a, uint32(n)))
	u = 16
	v = -16711936
	e = 8
	*(*int32)(unsafe.Add(a, uint32(i))) = int32(uint32((cn^base.I32_rotr(cn, u))&v)>>(uint(e)%32)) ^ base.I32_rotr(cn, e)
	co = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = int32(uint32((co^base.I32_rotr(co, u))&v)>>(uint(e)%32)) ^ base.I32_rotr(co, e)
	cp = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = int32(uint32((cp^base.I32_rotr(cp, u))&v)>>(uint(e)%32)) ^ base.I32_rotr(cp, e)
	cq = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = int32(uint32((cq^base.I32_rotr(cq, u))&v)>>(uint(e)%32)) ^ base.I32_rotr(cq, e)
	cr = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = int32(uint32((cr^base.I32_rotr(cr, u))&v)>>(uint(e)%32)) ^ base.I32_rotr(cr, e)
	cs = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = int32(uint32((cs^base.I32_rotr(cs, u))&v)>>(uint(e)%32)) ^ base.I32_rotr(cs, e)
	ct = *(*int32)(unsafe.Add(a, uint32(n)+24))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = int32(uint32((ct^base.I32_rotr(ct, u))&v)>>(uint(e)%32)) ^ base.I32_rotr(ct, e)
	cu = *(*int32)(unsafe.Add(a, uint32(n)+28))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = int32(uint32((cu^base.I32_rotr(cu, u))&v)>>(uint(e)%32)) ^ base.I32_rotr(cu, e)
	cv = *(*int32)(unsafe.Add(a, uint32(n)+32))
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = int32(uint32((cv^base.I32_rotr(cv, u))&v)>>(uint(e)%32)) ^ base.I32_rotr(cv, e)
	cw = *(*int32)(unsafe.Add(a, uint32(n)+36))
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = int32(uint32((cw^base.I32_rotr(cw, u))&v)>>(uint(e)%32)) ^ base.I32_rotr(cw, e)
	cx = *(*int32)(unsafe.Add(a, uint32(n)+40))
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = int32(uint32((cx^base.I32_rotr(cx, u))&v)>>(uint(e)%32)) ^ base.I32_rotr(cx, e)
	cy = *(*int32)(unsafe.Add(a, uint32(n)+44))
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = int32(uint32((cy^base.I32_rotr(cy, u))&v)>>(uint(e)%32)) ^ base.I32_rotr(cy, e)
	cz = *(*int32)(unsafe.Add(a, uint32(n)+48))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = int32(uint32((cz^base.I32_rotr(cz, u))&v)>>(uint(e)%32)) ^ base.I32_rotr(cz, e)
	cA = *(*int32)(unsafe.Add(a, uint32(n)+52))
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = int32(uint32((cA^base.I32_rotr(cA, u))&v)>>(uint(e)%32)) ^ base.I32_rotr(cA, e)
	cB = *(*int32)(unsafe.Add(a, uint32(n)+56))
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = int32(uint32((cB^base.I32_rotr(cB, u))&v)>>(uint(e)%32)) ^ base.I32_rotr(cB, e)
	cC = *(*int32)(unsafe.Add(a, uint32(n)+60))
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = int32(uint32((cC^base.I32_rotr(cC, u))&v)>>(uint(e)%32)) ^ base.I32_rotr(cC, e)
	cD = 0
n:
	X = i + cD
	fn = *(*int32)(unsafe.Add(a, uint32(X)))
	fo = *(*int32)(unsafe.Add(a, uint32(X+36)))
	cE = *(*int32)(unsafe.Add(a, uint32(X+56)))
	ev = 4
	cF = *(*int32)(unsafe.Add(a, uint32(X+ev)))
	*(*int32)(unsafe.Add(a, uint32(X - -64))) = fn + (fo + (base.I32_rotl(cE, int32(15)) ^ base.I32_rotl(cE, int32(13)) ^ int32(uint32(cE)>>10))) + (base.I32_rotl(cF, int32(25)) ^ base.I32_rotl(cF, int32(14)) ^ int32(uint32(cF)>>3))
	ew = cD + ev
	if ew != 192 {
		cD = ew
		goto n
	}
	cG = cl
	cH = ch
	cI = ck
	cJ = cj
	cK = ci
	cL = 0
	cM = cf
	cN = cm
	cO = cg
	Y = cG
	aj = cH
	Z = cI
	ex = cJ
	G = cK
	ak = cL
	ey = cM
	H = cN
	aa = cO
o:
	fp = *(*int32)(unsafe.Add(a, uint32(i+ak)))
	fq = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[66])))
	ez = fp + (fq + (ey + (aa ^ (aa^aj)&G) + (base.I32_rotl(G, int32(26)) ^ base.I32_rotl(G, int32(21)) ^ base.I32_rotl(G, int32(7)))))
	eA = ez + (base.I32_rotl(H, int32(30)) ^ base.I32_rotl(H, int32(19)) ^ base.I32_rotl(H, int32(10)) + (H&(Y^Z) ^ Y&Z))
	eB = ez + ex
	eC = ak + 4
	if eC != 256 {
		cG = H
		cH = G
		cI = Y
		cJ = Z
		cK = eB
		cL = eC
		cM = aa
		cN = eA
		cO = aj
		Y = cG
		aj = cH
		Z = cI
		ex = cJ
		G = cK
		ak = cL
		ey = cM
		H = cN
		aa = cO
		goto o
	}
	eD = cf + aa
	eE = cg + aj
	eF = G + ch
	eG = eB + ci
	eH = Z + cj
	eI = Y + ck
	eJ = H + cl
	eK = cm + eA
	eL = eu - 16
	if eL != 0 {
		n = n - -64
		cf = eD
		cg = eE
		ch = eF
		ci = eG
		cj = eH
		ck = eI
		cl = eJ
		cm = eK
		eu = eL
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = eD
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = eE
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = eF
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = eG
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = eH
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = eI
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = eJ
	*(*int32)(unsafe.Add(a, uint32(l2))) = eK
	m.G0 = i + 256
	al = ce + -64
	if al == 0 {
		cP = al
		goto b
	}
	base.MemoryCopy(m, cd, l2+108, al)
	cP = al
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = cP
h:
	return
d:
	ac = l2 + 44
	cQ = 128 - ab
	if uint32(cQ) < uint32(l1) {
		goto p
	}
	I = l1
q:
	if I != 0 {
		goto r
	}
s:
	am = I + ab
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = am
	if uint32(am) < 65 {
		goto c
	}
	an = am & -64
	eM = m.G0
	f = eM - 256
	m.G0 = f
	cR = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	cS = cR + an
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = cS
	cT = int32(uint32(an) >> 2)
	if uint32(cS) < uint32(cR) {
		goto t
	}
u:
	cU = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	cV = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	cW = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	cX = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	cY = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cT != 0 {
		goto v
	}
	dk = cU
	dl = cV
	dm = cW
	dn = cX
	do = cY
	dp = cZ
	dq = c0
	dr = c1
w:
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = dk
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = dl
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = dm
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = dn
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = do
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = dp
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = dq
	*(*int32)(unsafe.Add(a, uint32(l2))) = dr
	m.G0 = f + 256
	eS = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	aY = eS & 63
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = aY
	if aY == 0 {
		goto c
	}
	base.MemoryCopy(m, ac, ac+an, aY)
c:
	A = l0 + I
	B = l1 - I
	goto e
p:
	I = cQ
	goto q
r:
	base.MemoryCopy(m, ab+ac, l0, I)
	goto s
t:
	eN = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = eN + 1
	goto u
v:
	j = ac
	ao = cU
	ap = cV
	aq = cW
	ar = cX
	as = cY
	at = cZ
	au = c0
	av = c1
	c2 = cT
x:
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	o = 16
	p = -16711936
	b = 8
	*(*int32)(unsafe.Add(a, uint32(f))) = int32(uint32((aw^base.I32_rotr(aw, o))&p)>>(uint(b)%32)) ^ base.I32_rotr(aw, b)
	ax = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = int32(uint32((ax^base.I32_rotr(ax, o))&p)>>(uint(b)%32)) ^ base.I32_rotr(ax, b)
	ay = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = int32(uint32((ay^base.I32_rotr(ay, o))&p)>>(uint(b)%32)) ^ base.I32_rotr(ay, b)
	az = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = int32(uint32((az^base.I32_rotr(az, o))&p)>>(uint(b)%32)) ^ base.I32_rotr(az, b)
	aA = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = int32(uint32((aA^base.I32_rotr(aA, o))&p)>>(uint(b)%32)) ^ base.I32_rotr(aA, b)
	aB = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = int32(uint32((aB^base.I32_rotr(aB, o))&p)>>(uint(b)%32)) ^ base.I32_rotr(aB, b)
	aC = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = int32(uint32((aC^base.I32_rotr(aC, o))&p)>>(uint(b)%32)) ^ base.I32_rotr(aC, b)
	aD = *(*int32)(unsafe.Add(a, uint32(j)+28))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = int32(uint32((aD^base.I32_rotr(aD, o))&p)>>(uint(b)%32)) ^ base.I32_rotr(aD, b)
	aE = *(*int32)(unsafe.Add(a, uint32(j)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = int32(uint32((aE^base.I32_rotr(aE, o))&p)>>(uint(b)%32)) ^ base.I32_rotr(aE, b)
	aF = *(*int32)(unsafe.Add(a, uint32(j)+36))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = int32(uint32((aF^base.I32_rotr(aF, o))&p)>>(uint(b)%32)) ^ base.I32_rotr(aF, b)
	aG = *(*int32)(unsafe.Add(a, uint32(j)+40))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = int32(uint32((aG^base.I32_rotr(aG, o))&p)>>(uint(b)%32)) ^ base.I32_rotr(aG, b)
	aH = *(*int32)(unsafe.Add(a, uint32(j)+44))
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = int32(uint32((aH^base.I32_rotr(aH, o))&p)>>(uint(b)%32)) ^ base.I32_rotr(aH, b)
	aI = *(*int32)(unsafe.Add(a, uint32(j)+48))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = int32(uint32((aI^base.I32_rotr(aI, o))&p)>>(uint(b)%32)) ^ base.I32_rotr(aI, b)
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+52))
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = int32(uint32((aJ^base.I32_rotr(aJ, o))&p)>>(uint(b)%32)) ^ base.I32_rotr(aJ, b)
	aK = *(*int32)(unsafe.Add(a, uint32(j)+56))
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = int32(uint32((aK^base.I32_rotr(aK, o))&p)>>(uint(b)%32)) ^ base.I32_rotr(aK, b)
	aL = *(*int32)(unsafe.Add(a, uint32(j)+60))
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = int32(uint32((aL^base.I32_rotr(aL, o))&p)>>(uint(b)%32)) ^ base.I32_rotr(aL, b)
	aM = 0
y:
	J = f + aM
	eO = *(*int32)(unsafe.Add(a, uint32(J)))
	eP = *(*int32)(unsafe.Add(a, uint32(J+36)))
	aN = *(*int32)(unsafe.Add(a, uint32(J+56)))
	c3 = 4
	aO = *(*int32)(unsafe.Add(a, uint32(J+c3)))
	*(*int32)(unsafe.Add(a, uint32(J - -64))) = eO + (eP + (base.I32_rotl(aN, int32(15)) ^ base.I32_rotl(aN, int32(13)) ^ int32(uint32(aN)>>10))) + (base.I32_rotl(aO, int32(25)) ^ base.I32_rotl(aO, int32(14)) ^ int32(uint32(aO)>>3))
	c4 = aM + c3
	if c4 != 192 {
		aM = c4
		goto y
	}
	aP = au
	aQ = aq
	aR = at
	aS = as
	aT = ar
	aU = 0
	aV = ao
	aW = av
	aX = ap
	K = aP
	ad = aQ
	L = aR
	c5 = aS
	y = aT
	ae = aU
	c6 = aV
	z = aW
	N = aX
z:
	eQ = *(*int32)(unsafe.Add(a, uint32(f+ae)))
	eR = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[66])))
	c7 = eQ + (eR + (c6 + (N ^ (N^ad)&y) + (base.I32_rotl(y, int32(26)) ^ base.I32_rotl(y, int32(21)) ^ base.I32_rotl(y, int32(7)))))
	c8 = c7 + (base.I32_rotl(z, int32(30)) ^ base.I32_rotl(z, int32(19)) ^ base.I32_rotl(z, int32(10)) + (z&(K^L) ^ K&L))
	c9 = c7 + c5
	da = ae + 4
	if da != 256 {
		aP = z
		aQ = y
		aR = K
		aS = L
		aT = c9
		aU = da
		aV = N
		aW = c8
		aX = ad
		K = aP
		ad = aQ
		L = aR
		c5 = aS
		y = aT
		ae = aU
		c6 = aV
		z = aW
		N = aX
		goto z
	}
	db = ao + N
	dc = ap + ad
	dd = y + aq
	de = c9 + ar
	df = L + as
	dg = K + at
	dh = z + au
	di = av + c8
	dj = c2 - 16
	if dj != 0 {
		j = j - -64
		ao = db
		ap = dc
		aq = dd
		ar = de
		as = df
		at = dg
		au = dh
		av = di
		c2 = dj
		goto x
	}
	dk = db
	dl = dc
	dm = dd
	dn = de
	do = df
	dp = dg
	dq = dh
	dr = di
	goto w
f:
	if A&3 != 0 {
		goto A
	}
	bA = B & -64
	e7 = m.G0
	h = e7 - 256
	m.G0 = h
	dP = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	dQ = dP + bA
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = dQ
	dR = int32(uint32(bA) >> 2)
	if uint32(dQ) < uint32(dP) {
		goto B
	}
C:
	dS = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	dT = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	dU = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	dV = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	dW = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if dR != 0 {
		goto D
	}
	ei = dS
	ej = dT
	ek = dU
	el = dV
	em = dW
	en = dX
	eo = dY
	ep = dZ
E:
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = ei
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = ej
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = ek
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = el
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = em
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = en
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = eo
	*(*int32)(unsafe.Add(a, uint32(l2))) = ep
	m.G0 = h + 256
	eq = A + bA
	cb = B & 63
	goto g
A:
	if B == 64 {
		goto F
	}
	x = l2 + 44
	w = A
	ds = B
G:
	fr = *(*int64)(unsafe.Add(a, uint32(w)+56))
	*(*int64)(unsafe.Add(a, uint32(x)+56)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(w)+48))
	*(*int64)(unsafe.Add(a, uint32(x)+48)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(w)+40))
	*(*int64)(unsafe.Add(a, uint32(x)+40)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(w)+32))
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(x))) = fy
	eT = m.G0
	g = eT - 256
	m.G0 = g
	dt = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	du = dt + 64
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = du
	if uint32(du) < uint32(dt) {
		goto H
	}
I:
	eV = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	eW = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	eX = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	eY = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	eZ = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	e1 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = x
	aZ = eV
	a0 = eW
	a1 = eX
	a2 = eY
	a3 = eZ
	a4 = e0
	a5 = e1
	a6 = e2
	dv = 16
J:
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	q = 16
	r = -16711936
	c = 8
	*(*int32)(unsafe.Add(a, uint32(g))) = int32(uint32((a7^base.I32_rotr(a7, q))&r)>>(uint(c)%32)) ^ base.I32_rotr(a7, c)
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = int32(uint32((a8^base.I32_rotr(a8, q))&r)>>(uint(c)%32)) ^ base.I32_rotr(a8, c)
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = int32(uint32((a9^base.I32_rotr(a9, q))&r)>>(uint(c)%32)) ^ base.I32_rotr(a9, c)
	ba = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = int32(uint32((ba^base.I32_rotr(ba, q))&r)>>(uint(c)%32)) ^ base.I32_rotr(ba, c)
	bb = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = int32(uint32((bb^base.I32_rotr(bb, q))&r)>>(uint(c)%32)) ^ base.I32_rotr(bb, c)
	bc = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = int32(uint32((bc^base.I32_rotr(bc, q))&r)>>(uint(c)%32)) ^ base.I32_rotr(bc, c)
	bd = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = int32(uint32((bd^base.I32_rotr(bd, q))&r)>>(uint(c)%32)) ^ base.I32_rotr(bd, c)
	be = *(*int32)(unsafe.Add(a, uint32(k)+28))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = int32(uint32((be^base.I32_rotr(be, q))&r)>>(uint(c)%32)) ^ base.I32_rotr(be, c)
	bf = *(*int32)(unsafe.Add(a, uint32(k)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = int32(uint32((bf^base.I32_rotr(bf, q))&r)>>(uint(c)%32)) ^ base.I32_rotr(bf, c)
	bg = *(*int32)(unsafe.Add(a, uint32(k)+36))
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = int32(uint32((bg^base.I32_rotr(bg, q))&r)>>(uint(c)%32)) ^ base.I32_rotr(bg, c)
	bh = *(*int32)(unsafe.Add(a, uint32(k)+40))
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = int32(uint32((bh^base.I32_rotr(bh, q))&r)>>(uint(c)%32)) ^ base.I32_rotr(bh, c)
	bi = *(*int32)(unsafe.Add(a, uint32(k)+44))
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = int32(uint32((bi^base.I32_rotr(bi, q))&r)>>(uint(c)%32)) ^ base.I32_rotr(bi, c)
	bj = *(*int32)(unsafe.Add(a, uint32(k)+48))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = int32(uint32((bj^base.I32_rotr(bj, q))&r)>>(uint(c)%32)) ^ base.I32_rotr(bj, c)
	bk = *(*int32)(unsafe.Add(a, uint32(k)+52))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = int32(uint32((bk^base.I32_rotr(bk, q))&r)>>(uint(c)%32)) ^ base.I32_rotr(bk, c)
	bl = *(*int32)(unsafe.Add(a, uint32(k)+56))
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = int32(uint32((bl^base.I32_rotr(bl, q))&r)>>(uint(c)%32)) ^ base.I32_rotr(bl, c)
	bm = *(*int32)(unsafe.Add(a, uint32(k)+60))
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = int32(uint32((bm^base.I32_rotr(bm, q))&r)>>(uint(c)%32)) ^ base.I32_rotr(bm, c)
	bn = 0
K:
	O = g + bn
	e3 = *(*int32)(unsafe.Add(a, uint32(O)))
	e4 = *(*int32)(unsafe.Add(a, uint32(O+36)))
	bo = *(*int32)(unsafe.Add(a, uint32(O+56)))
	dw = 4
	bp = *(*int32)(unsafe.Add(a, uint32(O+dw)))
	*(*int32)(unsafe.Add(a, uint32(O - -64))) = e3 + (e4 + (base.I32_rotl(bo, int32(15)) ^ base.I32_rotl(bo, int32(13)) ^ int32(uint32(bo)>>10))) + (base.I32_rotl(bp, int32(25)) ^ base.I32_rotl(bp, int32(14)) ^ int32(uint32(bp)>>3))
	dx = bn + dw
	if dx != 192 {
		bn = dx
		goto K
	}
	bq = a5
	br = a1
	bs = a4
	bt = a3
	bu = a2
	bv = 0
	bw = aZ
	bx = a6
	by = a0
	P = bq
	af = br
	Q = bs
	dy = bt
	C = bu
	ag = bv
	dz = bw
	D = bx
	R = by
L:
	e5 = *(*int32)(unsafe.Add(a, uint32(g+ag)))
	e6 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[66])))
	dA = e5 + (e6 + (dz + (R ^ (R^af)&C) + (base.I32_rotl(C, int32(26)) ^ base.I32_rotl(C, int32(21)) ^ base.I32_rotl(C, int32(7)))))
	dB = dA + (base.I32_rotl(D, int32(30)) ^ base.I32_rotl(D, int32(19)) ^ base.I32_rotl(D, int32(10)) + (D&(P^Q) ^ P&Q))
	dC = dA + dy
	dD = ag + 4
	if dD != 256 {
		bq = D
		br = C
		bs = P
		bt = Q
		bu = dC
		bv = dD
		bw = R
		bx = dB
		by = af
		P = bq
		af = br
		Q = bs
		dy = bt
		C = bu
		ag = bv
		dz = bw
		D = bx
		R = by
		goto L
	}
	dE = aZ + R
	dF = a0 + af
	dG = C + a1
	dH = dC + a2
	dI = Q + a3
	dJ = P + a4
	dK = D + a5
	dL = a6 + dB
	dM = dv - 16
	if dM != 0 {
		k = k - -64
		aZ = dE
		a0 = dF
		a1 = dG
		a2 = dH
		a3 = dI
		a4 = dJ
		a5 = dK
		a6 = dL
		dv = dM
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = dE
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = dF
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = dG
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = dH
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = dI
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = dJ
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = dK
	*(*int32)(unsafe.Add(a, uint32(l2))) = dL
	m.G0 = g + 256
	dN = -64
	dO = w - dN
	bz = ds + dN
	if 64 < uint32(bz) {
		w = dO
		ds = bz
		goto G
	}
	cc = dO
	W = bz
	goto a
F:
	cc = A
	W = 64
	goto a
H:
	eU = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = eU + 1
	goto I
B:
	e8 = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = e8 + 1
	goto C
D:
	l = A
	bB = dS
	bC = dT
	bD = dU
	bE = dV
	bF = dW
	bG = dX
	bH = dY
	bI = dZ
	d0 = dR
M:
	bJ = *(*int32)(unsafe.Add(a, uint32(l)))
	s = 16
	t = -16711936
	d = 8
	*(*int32)(unsafe.Add(a, uint32(h))) = int32(uint32((bJ^base.I32_rotr(bJ, s))&t)>>(uint(d)%32)) ^ base.I32_rotr(bJ, d)
	bK = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = int32(uint32((bK^base.I32_rotr(bK, s))&t)>>(uint(d)%32)) ^ base.I32_rotr(bK, d)
	bL = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = int32(uint32((bL^base.I32_rotr(bL, s))&t)>>(uint(d)%32)) ^ base.I32_rotr(bL, d)
	bM = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = int32(uint32((bM^base.I32_rotr(bM, s))&t)>>(uint(d)%32)) ^ base.I32_rotr(bM, d)
	bN = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = int32(uint32((bN^base.I32_rotr(bN, s))&t)>>(uint(d)%32)) ^ base.I32_rotr(bN, d)
	bO = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = int32(uint32((bO^base.I32_rotr(bO, s))&t)>>(uint(d)%32)) ^ base.I32_rotr(bO, d)
	bP = *(*int32)(unsafe.Add(a, uint32(l)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = int32(uint32((bP^base.I32_rotr(bP, s))&t)>>(uint(d)%32)) ^ base.I32_rotr(bP, d)
	bQ = *(*int32)(unsafe.Add(a, uint32(l)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = int32(uint32((bQ^base.I32_rotr(bQ, s))&t)>>(uint(d)%32)) ^ base.I32_rotr(bQ, d)
	bR = *(*int32)(unsafe.Add(a, uint32(l)+32))
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = int32(uint32((bR^base.I32_rotr(bR, s))&t)>>(uint(d)%32)) ^ base.I32_rotr(bR, d)
	bS = *(*int32)(unsafe.Add(a, uint32(l)+36))
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = int32(uint32((bS^base.I32_rotr(bS, s))&t)>>(uint(d)%32)) ^ base.I32_rotr(bS, d)
	bT = *(*int32)(unsafe.Add(a, uint32(l)+40))
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = int32(uint32((bT^base.I32_rotr(bT, s))&t)>>(uint(d)%32)) ^ base.I32_rotr(bT, d)
	bU = *(*int32)(unsafe.Add(a, uint32(l)+44))
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = int32(uint32((bU^base.I32_rotr(bU, s))&t)>>(uint(d)%32)) ^ base.I32_rotr(bU, d)
	bV = *(*int32)(unsafe.Add(a, uint32(l)+48))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = int32(uint32((bV^base.I32_rotr(bV, s))&t)>>(uint(d)%32)) ^ base.I32_rotr(bV, d)
	bW = *(*int32)(unsafe.Add(a, uint32(l)+52))
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = int32(uint32((bW^base.I32_rotr(bW, s))&t)>>(uint(d)%32)) ^ base.I32_rotr(bW, d)
	bX = *(*int32)(unsafe.Add(a, uint32(l)+56))
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = int32(uint32((bX^base.I32_rotr(bX, s))&t)>>(uint(d)%32)) ^ base.I32_rotr(bX, d)
	bY = *(*int32)(unsafe.Add(a, uint32(l)+60))
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = int32(uint32((bY^base.I32_rotr(bY, s))&t)>>(uint(d)%32)) ^ base.I32_rotr(bY, d)
	bZ = 0
N:
	S = h + bZ
	e9 = *(*int32)(unsafe.Add(a, uint32(S)))
	fa = *(*int32)(unsafe.Add(a, uint32(S+36)))
	b0 = *(*int32)(unsafe.Add(a, uint32(S+56)))
	d1 = 4
	b1 = *(*int32)(unsafe.Add(a, uint32(S+d1)))
	*(*int32)(unsafe.Add(a, uint32(S - -64))) = e9 + (fa + (base.I32_rotl(b0, int32(15)) ^ base.I32_rotl(b0, int32(13)) ^ int32(uint32(b0)>>10))) + (base.I32_rotl(b1, int32(25)) ^ base.I32_rotl(b1, int32(14)) ^ int32(uint32(b1)>>3))
	d2 = bZ + d1
	if d2 != 192 {
		bZ = d2
		goto N
	}
	b2 = bH
	b3 = bD
	b4 = bG
	b5 = bF
	b6 = bE
	b7 = 0
	b8 = bB
	b9 = bI
	ca = bC
	T = b2
	ah = b3
	U = b4
	d3 = b5
	E = b6
	ai = b7
	d4 = b8
	F = b9
	V = ca
O:
	fb = *(*int32)(unsafe.Add(a, uint32(h+ai)))
	fc = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[66])))
	d5 = fb + (fc + (d4 + (V ^ (V^ah)&E) + (base.I32_rotl(E, int32(26)) ^ base.I32_rotl(E, int32(21)) ^ base.I32_rotl(E, int32(7)))))
	d6 = d5 + (base.I32_rotl(F, int32(30)) ^ base.I32_rotl(F, int32(19)) ^ base.I32_rotl(F, int32(10)) + (F&(T^U) ^ T&U))
	d7 = d5 + d3
	d8 = ai + 4
	if d8 != 256 {
		b2 = F
		b3 = E
		b4 = T
		b5 = U
		b6 = d7
		b7 = d8
		b8 = V
		b9 = d6
		ca = ah
		T = b2
		ah = b3
		U = b4
		d3 = b5
		E = b6
		ai = b7
		d4 = b8
		F = b9
		V = ca
		goto O
	}
	d9 = bB + V
	ea = bC + ah
	eb = E + bD
	ec = d7 + bE
	ed = U + bF
	ee = T + bG
	ef = F + bH
	eg = bI + d6
	eh = d0 - 16
	if eh != 0 {
		l = l - -64
		bB = d9
		bC = ea
		bD = eb
		bE = ec
		bF = ed
		bG = ee
		bH = ef
		bI = eg
		d0 = eh
		goto M
	}
	ei = d9
	ej = ea
	ek = eb
	el = ec
	em = ed
	en = ee
	eo = ef
	ep = eg
	goto E
i:
	base.MemoryCopy(m, er+cd, cc, W)
	goto j
k:
	fe = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = fe + 1
	goto l
}
func Fn8665(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, d, t, u, v, w, g, x, y, h, i, z, e, j, A, B int32
	var C, D, E, k, b, l, F, f, n, G, H, I, J, K, o, c int32
	var p, L, N, O, P, Q, R, S, T, q, U, r int32
	_ = P
	s = m.G0
	d = s - 16
	m.G0 = d
	if l1 == 33 {
		goto c
	}
	r = 1
d:
	m.G0 = d + 16
	return r
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	u = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if u == 0 {
		goto e
	}
f:
	e = Fn27955(m, l2)
	a = m.M
	j = e&-8 + 24
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+860)))
	if A == 1 {
		goto g
	}
	D = Fn9485(m, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = 22
	b = D
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	l = b + 16
	if e != 0 {
		goto i
	}
j:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(e+l))) = uint8(F)
	f = Fn27955(m, l3)
	a = m.M
	n = f&-8 + 24
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+860)))
	if G == 1 {
		goto k
	}
	J = Fn9485(m, n)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	o = 22
	c = J
l:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	p = c + 16
	if f != 0 {
		goto m
	}
n:
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(f+p))) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	N = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	O = *(*int32)(unsafe.Add(a, uint32(N)+24))
	P = Fn11285(m, O, b, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if R&64 != 0 {
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+860)))
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	q = T - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q != 0 {
		goto b
	}
	if S&1 != 0 {
		goto o
	}
	Fn9438(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	r = 0
	goto d
e:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+860)))
	w = *(*int32)(unsafe.Add(a, _consts[67]))
	g = m.T0[w].(func(*base.Module, int32, int32) int32)(m, 44, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = g
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+860)))
	if h != 0 {
		goto p
	}
	i = 1104
q:
	Fn11252(m, g, 0, i, h)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto f
	}
a:
	return 0
p:
	i = 6800
	goto q
g:
	B = Fn9436(m, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = 150
	b = B
	goto h
i:
	base.MemoryCopy(m, l, l2, e)
	goto j
k:
	H = Fn9436(m, n)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	o = 150
	c = H
	goto l
m:
	base.MemoryCopy(m, p, l3, f)
	goto n
o:
	Fn27978(m, b)
	a = m.M
	goto b
}
func Fn8872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var t, u, v, w, x, y, z, A, B, C, e, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, c, f, d, g, h, i, j int32
	var k, S, l, n, o, p, q, r, T, s, b int32
	var U, V, W, X int64
	t = Fn8885(m, l1, l2, l0, l3, l4)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(l7) < uint32(e) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(G)+56))
	I = m.T0[H].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l1, l2, l6, e, l3, l4)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 1 {
		goto f
	}
	c = 0
	f = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if f != 1 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, _consts[69]))
	if d == 0 {
		goto c
	}
	g = l8 << 2
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[70])))
	i = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[71])))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if i != j {
		goto g
	}
h:
	if h == j {
		goto c
	}
	l = d + h<<3
	V = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = V + 1
c:
	if l3 == 0 {
		b = c
		goto b
	}
	if f == 0 {
		b = c
		goto b
	}
	n = l8 << 2
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[70])))
	p = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[71])))
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	if p != q {
		goto i
	}
j:
	if q == o {
		b = c
		goto b
	}
	s = l3 + o<<3
	X = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = X + 1
	b = c
b:
	return b
a:
	return 0
d:
	v = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	m.T0[w].(func(*base.Module, int32, int32))(m, l5, 6)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l4)+520))
	if y != 0 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[72]))
	A = *(*int32)(unsafe.Add(a, uint32(l4)+556))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	m.T0[B].(func(*base.Module, int32, int32, int32, int32))(m, l4, 2006, 9209277, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return 1
e:
	D = *(*int32)(unsafe.Add(a, uint32(l4)+556))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	m.T0[E].(func(*base.Module, int32, int32, int32, int32))(m, l4, 2035, 9209277, 8772502)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return 1
f:
	K = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	m.T0[L].(func(*base.Module, int32, int32))(m, l5, 6)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[72]))
	P = *(*int32)(unsafe.Add(a, uint32(l4)+556))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	m.T0[Q].(func(*base.Module, int32, int32, int32, int32))(m, l4, 2006, 9209277, O)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return 1
g:
	k = d + i<<3
	U = *(*int64)(unsafe.Add(a, uint32(k)+8))
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = U + base.I64_extend_i32_u(S+4)
	goto h
i:
	r = l3 + p<<3
	W = *(*int64)(unsafe.Add(a, uint32(r)+8))
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = W + base.I64_extend_i32_u(T+4)
	goto j
}
func Fn8929(m *base.Module) {
	a := m.M
	var b, q, h, C, D, i, r, j, s, E, t, k, c, l, f, F int32
	var n, u, G, v, w, x, y, d, H, o, z, p, A, g, I, J int32
	var K, L, N, B, O int32
	var e int64
	b = *(*int32)(unsafe.Add(a, _consts[73]))
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	h = b + 16
	C = *(*int32)(unsafe.Add(a, _consts[74]))
	m.T0[C].(func(*base.Module, int32, int32, int32))(m, b+256, h, 4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	i = 0
d:
	r = i << 2
	j = *(*int32)(unsafe.Add(a, uint32(b+20+r)))
	if j == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	if s == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[75])))
	k = j
	l = s
	t = k
	c = l
e:
	f = t + E - 4
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	n = q ^ F ^ f
	u = 8
	if int32(uint32((n^base.I32_rotr(n, int32(16)))&-16711936)>>(uint(u)%32))^base.I32_rotr(n, u) != c {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	v = 8
	*(*int32)(unsafe.Add(a, uint32(f))) = G ^ (int32(uint32((c^base.I32_rotr(c, int32(16)))&-16711936)>>(uint(v)%32)) ^ base.I32_rotr(c, v)) ^ f
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if w != 0 {
		k = c
		l = w
		t = k
		c = l
		goto e
	}
b:
	x = i + 1
	if x != 30 {
		i = x
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if y != 0 {
		goto g
	}
c:
	B = 0
	Fn7451(m, 1, B, B)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		return
	}
a:
	return
f:
	Fn9435(m, 8903246)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn9435(m, 8903246)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn9435(m, 8903246)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d = y
j:
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = q ^ H
	z = d + 12
	p = o ^ z
	A = 8
	g = int32(uint32((p^base.I32_rotr(p, int32(16)))&-16711936)>>(uint(A)%32)) ^ base.I32_rotr(p, A)
	if g&2097151 != 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if I != g {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J ^ o
	if o != z {
		d = g
		goto j
	}
	goto c
	goto c
}
func Fn9061(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, b, d, l, y, z, A, B, n, c, C, i, o, j, D, k int32
	var E, F, p, G, q, r, s, e, H, I, J, t, K, L, f, N int32
	var O, u, P, Q, R, S, T, g, U, V, v, W, w, X int32
	var h int64
	_, _ = E, S
	x = m.G0
	b = x - 1056
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, _consts[76]))
	if d == 0 {
		goto a
	}
	l = 0
	y = Fn9248(m, d, l, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = h
	A = Fn9237(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A != 0 {
		goto c
	}
e:
	n = 1024
	base.MemoryFill(m, b, int32(0), n)
	c = Fn9235(m, d, b, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if c <= 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	if i != 0 {
		goto f
	}
	k = c
g:
	E = Fn11736(m, b+1024, k, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	G = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = p
	r = k
	s = G
h:
	if c != 0 {
		goto i
	}
j:
	e = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = r
	H = *(*int32)(unsafe.Add(a, _consts[77]))
	if H != 0 {
		goto k
	}
	K = Fn9062(m, l1, b+1024, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K != 0 {
		goto l
	}
	if c != 1024 {
		goto c
	}
	P = Fn9237(m, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P == 0 {
		goto e
	}
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	if R == 0 {
		goto a
	}
	S = Fn9062(m, l1, b+1024, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	if g == 0 {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if U&64 != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	v = V - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	if v != 0 {
		goto a
	}
	Fn9438(m, g)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
a:
	m.G0 = b + 1056
	return
b:
	return
d:
	Fn9438(m, w)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	goto a
f:
	o = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = o + c
	D = *(*int32)(unsafe.Add(a, uint32(b)+1028))
	if uint32(j) < uint32(D) {
		q = i
		r = j
		s = o
		goto h
	}
	k = j
	goto g
i:
	base.MemoryCopy(m, q+s+16, b, c)
	goto j
k:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if I&64 != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	t = J - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		goto a
	}
	w = e
	goto d
l:
	f = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	if f == 0 {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if N&64 != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	u = O - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u == 0 {
		w = f
		goto d
	}
	goto a
	goto a
}
func Fn9092(m *base.Module) {
	a := m.M
	var e, o, f, b, g, p, h, i, j, q, r, s, t, u, k, v int32
	var w, x, y, z, l, A, B, n, C, D int32
	var c, d int64
	_, _, _, _ = o, q, A, C
	e = 0
	o = 25634384
	*(*uint8)(unsafe.Add(a, _consts[78])) = uint8(e)
	*(*int32)(unsafe.Add(a, _consts[79])) = 7181
	*(*int32)(unsafe.Add(a, _consts[80])) = 8
	*(*int32)(unsafe.Add(a, _consts[81])) = e
	*(*int64)(unsafe.Add(a, _consts[82])) = 0
	f = 1
	*(*uint8)(unsafe.Add(a, _consts[83])) = uint8(f)
	c = 0
	*(*int64)(unsafe.Add(a, _consts[84])) = c
	*(*int64)(unsafe.Add(a, _consts[85])) = c
	b = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = b
	*(*int32)(unsafe.Add(a, _consts[76])) = b
	*(*int64)(unsafe.Add(a, _consts[87])) = c
	*(*int32)(unsafe.Add(a, _consts[88])) = 1000
	*(*int32)(unsafe.Add(a, _consts[89])) = b
	*(*uint8)(unsafe.Add(a, _consts[90])) = uint8(b)
	*(*int64)(unsafe.Add(a, _consts[91])) = c
	*(*uint16)(unsafe.Add(a, _consts[92])) = uint16(b)
	*(*int64)(unsafe.Add(a, _consts[93])) = c
	*(*int32)(unsafe.Add(a, _consts[94])) = b
	g = *(*int32)(unsafe.Add(a, _consts[95]))
	if g != 0 {
		goto d
	}
e:
	h = 0
f:
	d = 0
	*(*int64)(unsafe.Add(a, _consts[96])) = d
	i = 0
	*(*uint8)(unsafe.Add(a, _consts[97])) = uint8(i)
	*(*int32)(unsafe.Add(a, _consts[98])) = i
	*(*uint8)(unsafe.Add(a, _consts[99])) = uint8(h)
	*(*int64)(unsafe.Add(a, _consts[100])) = d
	*(*int64)(unsafe.Add(a, _consts[101])) = d
	*(*int64)(unsafe.Add(a, _consts[102])) = d
	*(*int64)(unsafe.Add(a, _consts[103])) = d
	j = *(*int32)(unsafe.Add(a, _consts[104]))
	if j != 0 {
		goto g
	}
h:
	s = *(*int32)(unsafe.Add(a, _consts[105]))
	if s != 0 {
		goto i
	}
j:
	l = *(*int32)(unsafe.Add(a, _consts[106]))
	if l != 0 {
		goto k
	}
l:
	n = *(*int32)(unsafe.Add(a, _consts[107]))
	if n != 0 {
		goto m
	}
c:
	return
d:
	p = Fn27948(m, g, 9125114)
	a = m.M
	if p == 0 {
		h = f
		goto f
	}
	goto e
g:
	q = m.T0[j].(func(*base.Module) int32)(m)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto h
	}
a:
	return
i:
	t = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	if t != 1 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[109]))
	if u == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[95]))
	if k == 0 {
		goto b
	}
	v = Fn27948(m, k, 9018969)
	a = m.M
	if v != 0 {
		goto b
	}
	Fn9090(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
n:
	x = *(*int32)(unsafe.Add(a, _consts[110]))
	y = m.T0[x].(func(*base.Module) int32)(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[111])) = y
	goto j
b:
	*(*int32)(unsafe.Add(a, _consts[112])) = 0
	goto n
k:
	A = m.T0[l].(func(*base.Module) int32)(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto l
m:
	C = m.T0[n].(func(*base.Module) int32)(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn9667(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, e, h, f, i, j, g, b, l, c, n, o, p, d, q int32
	k = l0
	e = *(*int32)(unsafe.Add(a, _consts[113]))
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 16 <= uint32(h-f) {
		goto b
	}
	i = 32
	j = h - e
	if uint32(j) <= uint32(i) {
		goto c
	}
	g = j
d:
	b = Fn9485(m, g)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, _consts[113])) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + g
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 32
	c = b + 16
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	n = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	if l1 != 0 {
		goto g
	}
	if l2 == 0 {
		d = 25635608
		goto a
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	switch p + -64 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	d = l2 + 4
a:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 16
	c = f
	goto f
c:
	g = i
	goto d
e:
	return 0
g:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	switch o + -64 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	d = l1 + 4
	goto a
k:
	d = l1 + 20
	goto a
j:
	d = l1 + 20
	goto a
i:
	d = l2 + 20
	goto a
h:
	d = l2 + 20
	goto a
}
func Fn9765(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, S, b, w, T, x, U, e, y, z, A, B, V, W, X, C int32
	var Y, k, l, n, o, Z, f, aa, ab, D, p, q, r, ac, E, c int32
	var F, ad, g, G, ae, d, H, af, I, J, s, t, K, u, L, N int32
	var v, h, ag, ah, O, ai, aj, ak, P, Q, al, am, i, an, ao, R int32
	var ap, aq, ar int32
	_, _ = aj, aq
	j = 0
	S = m.G0
	b = S - 16
	m.G0 = b
	w = 1
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if T != w {
		goto i
	}
	e = l0 + 48
	y = 9
	z = 32
	A = 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B != 6 {
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	C = Fn10037(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if C != 0 {
		f = C
		goto c
	}
	k = y
	l = e
	n = z
	o = A
d:
	Fn9525(m, k, o, 0, n, l)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
e:
	m.G0 = b + 16
	return
c:
	aa = Fn11253(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aa
	D = *(*int32)(unsafe.Add(a, _consts[13]))
	if D != 0 {
		goto k
	}
l:
	c = 0
f:
	F = *(*int32)(unsafe.Add(a, uint32(f)+64))
	if F != 0 {
		goto m
	}
n:
	al = *(*int32)(unsafe.Add(a, _consts[114]))
	if f != al {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, _consts[115]))
	i = *(*int32)(unsafe.Add(a, uint32(am)+100))
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	an = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if an&64 != 0 {
		goto o
	}
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ao + 1
	R = 262
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = Fn11301(m, ap, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto e
i:
	x = 1
	Fn9524(m, x, x)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		k = w
		l = j
		n = j
		o = j
		goto d
	}
a:
	return
j:
	if B != 8 {
		k = y
		l = e
		n = z
		o = A
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+16))
	f = W
	goto c
k:
	p = D
q:
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if q != 0 {
		goto r
	}
s:
	E = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if E != 0 {
		p = E
		goto q
	}
	goto l
r:
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ac != 1 {
		c = r
		goto f
	}
	if r != 0 {
		c = r
		goto f
	}
	goto s
m:
	ad = *(*int32)(unsafe.Add(a, uint32(f)+60))
	g = ad
	G = F * 24
t:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	if ae == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if H&1 != 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if af == c {
		goto g
	}
	if H&4 != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if I != 0 {
		goto u
	}
	J = d
v:
	s = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if s != 0 {
		goto w
	}
x:
	if c == 0 {
		goto y
	}
	u = c
z:
	L = base.B2i32(s == u)
	if L == 0 {
		goto A
	}
B:
	v = L
h:
	if v == 0 {
		goto b
	}
g:
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ag&64 != 0 {
		goto C
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ah + 1
	O = 262
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = Fn11301(m, ai, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
b:
	P = 24
	Q = G - P
	if Q != 0 {
		g = g + P
		G = Q
		goto t
	}
	goto n
u:
	J = I
	goto v
w:
	t = s
E:
	if c == t {
		goto F
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if K != 0 {
		t = K
		goto E
	}
	goto x
F:
	v = 1
	goto h
y:
	v = 0
	goto h
A:
	N = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if N != 0 {
		u = N
		goto z
	}
	goto B
C:
	O = 6
	goto D
o:
	R = 6
	goto p
}
func Fn9773(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, b, d, z, g, A, B, C, j, D, k, E, F, e, c, l int32
	var n, G, o, H, h, I, J, p, K, q, L, r, s, N, O, P int32
	var Q, R, S, T, U, f, t, u, v, w, i, x, V int32
	y = m.G0
	b = y - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if z == 6 {
		e = l1
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	if g&65280 != 0 {
		goto h
	}
	j = g
i:
	if j&255 == 6 {
		goto j
	}
	k = Fn9554(m, b, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if k != 0 {
		e = b
		c = k
		goto b
	}
	Fn9530(m, 1, 4, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	x = b
k:
	Fn11796(m, x)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
l:
	m.G0 = b + 16
	return
b:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if l == 3 {
		h = 1
		goto d
	}
	if l != 2 {
		goto m
	}
	h = 0
d:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if I&32 == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[116]))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(J) <= uint32(int32(uint32(p-1)>>2)) {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, _consts[45]))
	q = *(*int32)(unsafe.Add(a, uint32(K+p)))
	if q == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if L&11 == 8 {
		goto n
	}
	r = 2
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
e:
	if e != b {
		goto l
	}
	x = e
	goto k
h:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = B + 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	j = C
	goto i
j:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	e = b
	c = D
	goto b
a:
	return
m:
	n = Fn9546(m, l2, 2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if n != 2 {
		goto p
	}
	o = 2
	Fn9530(m, o, o, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto e
p:
	h = base.B2i32(n != 0)
	goto d
c:
	if h == 0 {
		goto q
	}
	T = Fn10037(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	f = T
f:
	t = 2
	if f == 0 {
		i = t
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if u&8 == 0 {
		i = t
		goto g
	}
	v = 3
	if u&v != 0 {
		goto r
	}
	w = v
s:
	i = w
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	goto e
n:
	r = 3
	goto o
q:
	s = *(*int32)(unsafe.Add(a, _consts[46]))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if N == 92 {
		goto t
	}
	R = Fn11251(m, s, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = R
	goto f
t:
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	P = Fn11249(m, s, c+17, O-1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = P
	goto f
r:
	w = 2
	goto s
}
func Fn9807(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, D, c, f, E, o, p, F, q, G, r, H, I, s, J, k int32
	var e, h, K, t, L, l, n, u, v, w, i, x, j, y, N, O int32
	var P, Q, R, S, d, T, U, V, W, z, A, B, X, C, Y, b int32
	g = 0
	D = m.G0
	c = D - 32
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if f&8388608 == g {
		goto h
	}
	if l1 == 0 {
		goto f
	}
	if f&16 == 0 {
		goto g
	}
i:
	p = 0
	Fn11863(m, 2, 9159910, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	b = p
a:
	m.G0 = c + 32
	return b
b:
	if l2 == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l2 == T {
		goto d
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if U != 1 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	Fn11863(m, 2, 9160192, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	b = 0
	goto a
g:
	k = 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if e == 0 {
		d = k
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if h == e {
		d = k
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if K&1 != 0 {
		goto j
	}
	w = h
k:
	i = *(*int32)(unsafe.Add(a, uint32(w)+8))
	x = base.B2i32(i == e)
	if i == e {
		j = x
		goto e
	}
	if i != 0 {
		w = i
		goto k
	}
	j = x
e:
	y = j
l:
	if y != 0 {
		d = k
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = O
	Fn11863(m, 2, 9160275, c+16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	b = 0
	goto a
m:
	if f&131072 == 0 {
		d = g
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if I == 0 {
		d = g
		goto b
	}
	s = 0
	Fn11863(m, 2, 9159750, s)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	b = s
	goto a
f:
	q = 1
	if f&16 != 0 {
		d = q
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if G == 0 {
		d = q
		goto b
	}
	r = 0
	Fn11863(m, 2, 9160069, r)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	b = r
	goto a
n:
	if o == 0 {
		goto m
	}
	goto f
h:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = E & 536870912
	if l1 == 0 {
		goto n
	}
	if f&16 != 0 {
		goto i
	}
	if o == 0 {
		d = g
		goto b
	}
	goto g
c:
	return 0
j:
	t = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if t == 0 {
		goto o
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)+288))
	l = L
	n = t - 1
p:
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	v = base.B2i32(u == e)
	if u == e {
		j = v
		goto e
	}
	if n != 0 {
		l = l + 4
		n = n - 1
		goto p
	}
	j = v
	goto e
o:
	y = 0
	goto l
d:
	z = 1
	if d == 0 {
		b = z
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l2 == A {
		b = z
		goto a
	}
	if A == 0 {
		goto q
	}
	C = 0
	Fn11863(m, 2, 9159986, C)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	b = C
	goto a
q:
	B = 0
	Fn11863(m, 2, 9159825, B)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	b = B
	goto a
}
func Fn9944(m *base.Module, l0 int32) {
	a := m.M
	var b, t, u, j, v, k, w, x, e, y, z, l, A, f, B, C int32
	var n, D, c, E, F, o, G, H, I, J, K, L, i, N, p, g int32
	var O, P, q, h, Q, R, r, d, S, T, s, U, V, W int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if t&1 == 0 {
		goto j
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if L == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	p = N - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	if p != 0 {
		goto h
	}
	Fn27978(m, i)
	a = m.M
h:
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if g == 0 {
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if O&64 != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	q = P - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	if q != 0 {
		goto b
	}
	Fn27978(m, g)
	a = m.M
b:
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if h == 0 {
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if Q&64 != 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	r = R - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	if r != 0 {
		goto c
	}
	Fn27978(m, h)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if d == 0 {
		goto d
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if S&64 != 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	s = T - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto d
	}
	Fn11312(m, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if V&128 != 0 {
		goto k
	}
	Fn9438(m, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	Fn27978(m, b)
	a = m.M
	return
j:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if u == 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	k = v - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
i:
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e == 0 {
		goto e
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if y&64 != 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	l = z - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l != 0 {
		goto e
	}
	Fn9438(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if f == 0 {
		goto f
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if B&64 != 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	n = C - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		goto f
	}
	Fn9438(m, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if c == 0 {
		goto g
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if E&64 != 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	o = F - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto g
	}
	Fn11312(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if H&128 != 0 {
		goto l
	}
	Fn9438(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
g:
	Fn9438(m, b)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		return
	}
a:
	return
l:
	Fn27978(m, c)
	a = m.M
	Fn9438(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return
k:
	Fn27978(m, d)
	a = m.M
	Fn27978(m, b)
	a = m.M
	return
}
func Fn9982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, p, q, g, c, h, r, s, t, u, v, w, x, d, i int32
	var y, z, A, B, C, D, E, F, j, G, e, k, H, l, n, I int32
	var J, K, L, N, O, P, f int32
	var Q, R int64
	o = m.G0
	b = o - 16
	m.G0 = b
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if p&64 == 0 {
		goto f
	}
	g = 6
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(h)+280))
	if r != 0 {
		goto h
	}
	Fn11797(m, c+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1
i:
	x = *(*int32)(unsafe.Add(a, _consts[43]))
	if x == 0 {
		goto c
	}
	f = -1
b:
	m.G0 = b + 16
	return f
c:
	if l2 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	y = *(*int32)(unsafe.Add(a, uint32(i)+280))
	if y != 0 {
		goto j
	}
	Fn11797(m, d - -64)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = E
	Q = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = Q
k:
	F = *(*int32)(unsafe.Add(a, _consts[43]))
	if F == 0 {
		goto d
	}
	f = -1
	goto b
f:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = q + 1
	g = 262
	goto g
h:
	s = *(*int32)(unsafe.Add(a, _consts[115]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+112))
	Fn9644(m, h, c, t, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn11796(m, b)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		goto i
	}
a:
	return 0
d:
	if l3 == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)))
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = G + 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(e)+16))
	H = *(*int32)(unsafe.Add(a, uint32(k)+280))
	if H != 0 {
		goto l
	}
	Fn11797(m, e+128)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+136)) = O
	*(*int64)(unsafe.Add(a, uint32(e)+128)) = R
m:
	P = *(*int32)(unsafe.Add(a, _consts[43]))
	if P == 0 {
		goto e
	}
	f = -1
	goto b
j:
	z = *(*int32)(unsafe.Add(a, _consts[115]))
	A = *(*int32)(unsafe.Add(a, uint32(z)+108))
	Fn9644(m, i, d, A, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn11796(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto k
e:
	f = 0
	goto b
l:
	l = *(*int32)(unsafe.Add(a, _consts[117]))
	if l != 0 {
		goto n
	}
	n = k
o:
	I = *(*int32)(unsafe.Add(a, _consts[115]))
	J = *(*int32)(unsafe.Add(a, uint32(I)+104))
	Fn9644(m, n, e, J, l3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn11796(m, l3)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto m
n:
	n = l
	goto o
}
func Fn10169(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, e, v, f, w, x, b, c, l, y, h, z, A, n, B, i int32
	var C, D, E, F, o, d, G, p, j, H, q, I, r, k, J, K int32
	var s, L, N, t, O, P, Q, R, g int32
	_ = P
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if w != 6 {
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if x != 6 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if n == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = l + n
	d = Fn9485(m, o&-8+24)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	p = d + 16
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j != 0 {
		goto g
	}
h:
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = H + 1
	if q != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = E&F&512 | 22
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + I
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	k = r
d:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 262
	g = l1
b:
	return g + 28
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if J == 0 {
		goto k
	}
	s = f
l:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if L == 0 {
		goto m
	}
	t = e
n:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = Fn11668(m, l0+O, s, t)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = R
	goto b
e:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + y
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if z&64 == 0 {
		A = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(b))) = A + 1
		k = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 6
	g = l1
	goto b
f:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + B
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if C&64 == 0 {
		D = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = D + 1
		k = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 6
	g = l1
	goto b
a:
	return 0
g:
	base.MemoryCopy(m, p, c+16, j)
	goto h
i:
	base.MemoryCopy(m, p+j, b+16, q)
	goto j
k:
	Fn10091(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	s = 25636024
	goto l
m:
	Fn10093(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	t = 25636024
	goto n
}
func Fn10275(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, w, x, b, y, i, z, A, c, B, C, j, D, E, F int32
	var G, q, H, d, e, I, J, f, k, K, r, L, N, s, O, P int32
	var Q, g, R, S, h, l, T, t, U, V, n, W, u, X, v, Y int32
	var Z, aa int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = l0 + o
	w = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if w == 0 {
		goto e
	}
	b = p
f:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + y
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if z == 12 {
		goto g
	}
	c = i
h:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if B == 0 {
		g = c
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if C == 10 {
		goto i
	}
	d = c
j:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if I == 10 {
		goto k
	}
	f = b
l:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	K = *(*int32)(unsafe.Add(a, uint32(f)+4))
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if r&65280 != 0 {
		goto m
	}
n:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	s = N - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s == 0 {
		goto o
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if P&-1008 != 0 {
		goto a
	}
	Fn11207(m, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
a:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + V
	W = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if W == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	v = X - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn11795(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
d:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	return aa + 28
e:
	Fn10097(m, o, l0)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		b = 25636024
		goto f
	}
b:
	return 0
g:
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	c = A
	goto h
c:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if R == 10 {
		goto p
	}
	h = b
q:
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	T = *(*int32)(unsafe.Add(a, uint32(h)+4))
	t = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	if t&65280 == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = U + 1
	goto a
i:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if D != 0 {
		goto r
	}
	q = j + 8
	H = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if H == 0 {
		g = q
		goto c
	}
	d = q
	goto j
r:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	Fn10100(m, c, b, 8, int32(uint32(F)>>31))
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto a
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	f = J + 8
	goto l
m:
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = L + 1
	goto n
o:
	Fn11795(m, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	goto a
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	h = S + 8
	goto q
}
func Fn10495(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, x, b, y, k, f, l, z, n, A, B, C, g, o, p, D int32
	var c, q, r, E, F, d, G, H, s, I, h, J, t, K, u, L int32
	var N, O, i, e, P, Q, R, v, S, T, w, U int32
	var V, W, X int64
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = j + x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = y - 1
	f = *(*int32)(unsafe.Add(a, uint32(j)+12))
	l = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(l) <= uint32(k) {
		goto d
	}
	n = k
e:
	A = *(*int32)(unsafe.Add(a, uint32(f)+28))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A+n*20)+11)))
	if B&6 == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + C
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if o == 12 {
		goto f
	}
	c = g
	q = o
g:
	if q&255 == 10 {
		goto h
	}
	d = Fn9460(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
	V = *(*int64)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	s = d
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if J == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	u = K - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn11795(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
a:
	return l1 + 28
c:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + O
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if P == 10 {
		goto j
	}
	X = *(*int64)(unsafe.Add(a, uint32(i)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	goto a
d:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if z&64 == 0 {
		goto c
	}
	n = l
	goto e
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	c = p
	q = D
	goto g
h:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	s = F
	goto i
b:
	return 0
j:
	W = *(*int64)(unsafe.Add(a, uint32(e)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	v = R - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v == 0 {
		goto k
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if T == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	U = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = U + 1
	goto a
k:
	Fn9481(m, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, c, t, e, u, b, v, f, g, w, h, x, y, z, A, i int32
	var B, j, C, D, E, k, l, F, G, H, n, I, J, K, L, N int32
	var o, O, P, p, Q, R, S, T, U, V, W, q, X, r, Y, d int32
	_ = C
	s = m.G0
	c = s - 16
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(t)+16))
	u = *(*int32)(unsafe.Add(a, uint32(e)+256))
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, e, l0, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[43]))
	if f != 0 {
		goto f
	}
	g = b
g:
	if g == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(b)+64))
	l = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if l != 0 {
		goto i
	}
	n = k
j:
	I = *(*int32)(unsafe.Add(a, uint32(n)+4))
	J = m.T0[I].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, _consts[43]))
	if L == 0 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	o = N - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto l
	}
	Fn11591(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	W = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+W)+8)) = 0
	d = 1
b:
	m.G0 = c + 16
	return d
a:
	return 0
f:
	g = 0
	goto g
h:
	if b != 0 {
		goto m
	}
	i = f
n:
	if i == 0 {
		goto o
	}
p:
	E = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+E)+8)) = 0
	d = 1
	goto b
m:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	h = w - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if h == 0 {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if y&-1008 != 0 {
		goto e
	}
	Fn11207(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
e:
	A = *(*int32)(unsafe.Add(a, _consts[43]))
	i = A
	goto n
q:
	Fn11591(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
o:
	B = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	j = 0
	C = Fn10001(m, j, j, 8586347, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto p
k:
	q = -1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	X = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	r = l3 + X
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(r))) = b
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+Y)+12)) = q
	d = base.B2i32(J != 0)
	goto b
l:
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if U&-1008 != 0 {
		goto d
	}
	Fn11207(m, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto d
r:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	p = P - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p == 0 {
		goto s
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if R&-1008 != 0 {
		goto c
	}
	Fn11207(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
c:
	T = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+T)+8)) = 0
	d = 1
	goto b
i:
	m.T0[l].(func(*base.Module, int32))(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[43]))
	if G != 0 {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+64))
	n = H
	goto j
s:
	Fn11591(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn10618(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, v, b, o, p, q, w, x, h, r, y, z, f, A, s, B int32
	var d, i, c, C, D, j, E, F, G, e, H, I, g, J, K, L int32
	var N, O, k, t, l, P, Q, R, S, u, T, U int32
	var V int64
	n = 0
	v = m.G0
	b = v - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = l0 + o
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if q == n {
		goto e
	}
	h = p
	r = q
f:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r&255 == 6 {
		goto g
	}
	s = Fn11646(m, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	d = s
	i = s
h:
	c = l0 + z
	C = *(*int32)(unsafe.Add(a, uint32(f)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)+36))
	j = m.T0[D].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, i, 1, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if j == 0 {
		goto i
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if O != 15 {
		k = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
a:
	if d == 0 {
		goto c
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if R&64 != 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	u = S - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto c
	}
	Fn9438(m, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
c:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = b + 16
	return U + 28
e:
	Fn10097(m, o, l0)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
		h = 25636024
		r = x
		goto f
	}
b:
	return 0
g:
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	d = n
	i = A
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	t = y & 3
	if t == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if P&33554431 == 0 {
		goto a
	}
	Fn10096(m, c, k, l, t)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	goto a
i:
	F = *(*int32)(unsafe.Add(a, uint32(f)+20))
	G = *(*int32)(unsafe.Add(a, uint32(F)+20))
	e = m.T0[G].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, i, 1, b, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if c == e {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, _consts[43]))
	if N == 0 {
		k = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
j:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if I != 10 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if J != 1 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(g)+8))
	K = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(e))) = V
	Fn9481(m, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10869(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, b, u, d, v, e, l, n, w, o, g, x, y, z, A, h int32
	var B, C, c, i, D, E, f, F, G, H, j, I, J, p, K, L int32
	var N, O, q, P, Q, k, R, r, S, s, T, U, V int32
	t = m.G0
	b = t - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + v
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if l != 8 {
		goto f
	}
	o = e
g:
	g = *(*int32)(unsafe.Add(a, uint32(o)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if x != 6 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	c = 0
	i = y
i:
	D = *(*int32)(unsafe.Add(a, uint32(g)+20))
	E = *(*int32)(unsafe.Add(a, uint32(D)+36))
	f = m.T0[E].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, i, 2, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if f != 0 {
		goto j
	}
	Fn10862(m, g, i, b, l1, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	if c == 0 {
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if N&64 != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	q = O - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto b
	}
	Fn9438(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + Q
	R = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if R == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	s = S - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn11795(m, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
e:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = b + 16
	return V + 28
h:
	h = Fn11641(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if h != 0 {
		c = h
		i = h
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+C)+8)) = 0
	goto b
d:
	Fn10314(m, e, d, l1, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
k:
	Fn10091(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto d
f:
	switch l {
	case 0:
		goto k
	default:
		goto d
	case 10:
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if w != 8 {
		goto d
	}
	o = n + 8
	goto g
a:
	return 0
j:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if G == 15 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j == 0 {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if J&33554431 != 0 {
		goto n
	}
	p = 0
o:
	Fn10428(m, f, p, l1, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
l:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+H)+8)) = 1
	goto c
m:
	Fn10428(m, f, 0, l1, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto c
n:
	p = j
	goto o
}
func Fn10876(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, l, F, G, b, H, I, g, J, n, K, o, L, N, O, P int32
	var Q, d, R, p, S, h, i, q, r, s, e, t, f, u, c, T int32
	var j, U, v, V, w, W, X, Y, Z, x, aa, y, ab, ac, z, A int32
	var ad, ae, af, B, C, ag, D, ah, ai, k int32
	_, _ = ab, ae
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + E
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F != 8 {
		c = 0
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = Fn10044(m, 0, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if b == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	d = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if b == d {
		c = 1
		goto c
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if R&1 != 0 {
		goto i
	}
	s = d
j:
	e = *(*int32)(unsafe.Add(a, uint32(s)+8))
	t = base.B2i32(e == b)
	if e == b {
		f = t
		goto b
	}
	if e != 0 {
		s = e
		goto j
	}
	f = t
b:
	u = f
k:
	c = u
c:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + T
	U = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if U == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	V = *(*int32)(unsafe.Add(a, uint32(v)))
	w = V - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn11795(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	Y = *(*int32)(unsafe.Add(a, _consts[43]))
	if Y != 0 {
		goto l
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if x != 18 {
		goto m
	}
	if c != 0 {
		goto n
	}
	ab = 25491588
	ac = *(*int32)(unsafe.Add(a, _consts[119]))
	z = ac - 1
	*(*int32)(unsafe.Add(a, _consts[119])) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if z == 0 {
		goto o
	}
p:
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	if ad == 1 {
		D = A
		goto e
	}
	k = A
f:
	return k
a:
	return 0
h:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if J == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	o = K - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn11795(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
g:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+O)+8)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	return P
i:
	p = *(*int32)(unsafe.Add(a, uint32(d)+272))
	if p == 0 {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+288))
	h = S
	i = p - 1
r:
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	r = base.B2i32(q == b)
	if q == b {
		f = r
		goto b
	}
	if i != 0 {
		h = h + 4
		i = i - 1
		goto r
	}
	f = r
	goto b
q:
	u = 0
	goto k
l:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	return Z
e:
	ah = Fn10119(m, l0, D)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	k = ah
	goto f
s:
	if c == 0 {
		goto t
	}
	ae = 25491588
	af = *(*int32)(unsafe.Add(a, _consts[119]))
	B = af - 1
	*(*int32)(unsafe.Add(a, _consts[119])) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if B == 0 {
		goto u
	}
v:
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	if ag != 1 {
		k = C
		goto f
	}
	D = C
	goto e
m:
	if x == 34 {
		goto s
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto w
	}
	y = 2
x:
	*(*int32)(unsafe.Add(a, uint32(l0+aa)+8)) = y
	return l1 + 28
w:
	y = 3
	goto x
n:
	return l1 + 56
o:
	*(*int32)(unsafe.Add(a, _consts[119])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto p
t:
	return l1 + 56
u:
	*(*int32)(unsafe.Add(a, _consts[119])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto v
}
func Fn10975(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, b, z, l, A, B, C, n, D, o, f, e, E, F, G, H int32
	var I, J, K, L, N, p, O, P, d, c, Q, q, R, h, S, T int32
	var U, V, W, i, X, Y, j, Z, aa, r, s, t, ab, k, u, ac int32
	var g, ad, v, w, x, ae int32
	var af int64
	_ = J
	y = m.G0
	b = y - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = z & -4
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if A != 1 {
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch B {
	case 0:
		goto i
	case 1:
		goto c
	default:
	}
b:
	p = Fn10095(m, b+20, l, 2, l1, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if p == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = P
	c = p
e:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if Q&28 == 0 {
		j = c
		goto f
	}
	q = *(*int32)(unsafe.Add(a, _consts[14]))
	if q == 0 {
		goto j
	}
	h = q
k:
	S = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if h == S {
		goto l
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if T&8 == 0 {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+32))
	V = *(*int32)(unsafe.Add(a, uint32(U)+20))
	W = Fn11543(m, V, h)
	a = m.M
	i = W
g:
	if i != 0 {
		j = c
		goto f
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if X == 8 {
		goto n
	}
	Fn10064(m, d, 8405026)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
d:
	j = 25636024
f:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Z))) = j
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = aa
	x = 12
o:
	*(*int32)(unsafe.Add(a, uint32(l0+w)+8)) = x
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = b + 32
	return ae + 28
n:
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r&65280 == 0 {
		g = c
		goto h
	}
	if r&255 == 10 {
		goto p
	}
	k = c
q:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ac + 1
	g = k
h:
	ad = *(*int32)(unsafe.Add(a, uint32(g)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0+v))) = af
	w = v
	x = ad
	goto o
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	o = D + l
	f = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if f == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(o+8)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if E != 0 {
		d = e
		c = f
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if F&33554431 == 0 {
		d = e
		c = f
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+20))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = Fn9852(m, I, b+28, b+24, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	Fn11869(m, 0, 8656150, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto d
i:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = 1
	if uint32(n) < uint32(C&15-n) {
		goto b
	}
	goto c
a:
	return 0
j:
	R = Fn10026(m)
	a = m.M
	h = R
	goto k
l:
	i = 1
	goto g
m:
	i = 0
	goto g
p:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = s + 8
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if ab == 0 {
		g = t
		goto h
	}
	k = t
	goto q
}
func Fn11193(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, G, b, u, H, v, I, j, c, J, K, f, L, w, N, k int32
	var l, x, y, z, g, A, h, B, O, n, C, P, o, p, q, r int32
	var s, Q, R, S, T, d, U, V, W, X, Y, D, E, Z, aa, ab int32
	var F, ac, t, ad, ae int32
	var i int64
	e = 0
	G = m.G0
	b = G - 32
	m.G0 = b
	u = 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if H != u {
		goto f
	}
	j = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[121]))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J == 8 {
		goto g
	}
	n = c
h:
	C = 1
	if n == 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = 3
	p = j
	q = P + 16
	r = C
	s = 0
d:
	Fn9525(m, o, r, q, s, p)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
e:
	m.G0 = b + 32
	return
b:
	R = *(*int32)(unsafe.Add(a, _consts[122]))
	if R != 0 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if U == 2 {
		goto k
	}
l:
	W = *(*int32)(unsafe.Add(a, _consts[123]))
	Fn11869(m, W, 8933685, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto e
f:
	v = 1
	Fn9524(m, v, v)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		o = u
		p = e
		q = e
		r = e
		s = 0
		goto d
	}
a:
	return
g:
	if c == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	f = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if f == c {
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if L&1 != 0 {
		goto m
	}
	z = f
n:
	g = *(*int32)(unsafe.Add(a, uint32(z)+8))
	A = base.B2i32(g == c)
	if g == c {
		h = A
		goto c
	}
	if g != 0 {
		z = g
		goto n
	}
	h = A
c:
	B = h
o:
	if B != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[121]))
	n = O
	goto h
m:
	w = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if w == 0 {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+288))
	k = N
	l = w - 1
q:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	y = base.B2i32(x == c)
	if x == c {
		h = y
		goto c
	}
	if l != 0 {
		k = k + 4
		l = l - 1
		goto q
	}
	h = y
	goto c
p:
	B = 0
	goto o
i:
	o = 9
	p = j
	q = e
	r = C
	s = 18
	goto d
j:
	S = *(*int32)(unsafe.Add(a, _consts[123]))
	Fn11869(m, S, 8434147, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto e
r:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+184))
	D = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(Y)+32)) = D
	E = *(*int32)(unsafe.Add(a, _consts[124]))
	if E != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, _consts[124])) = d
	Z = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = Z
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(aa)
	ab = *(*int32)(unsafe.Add(a, uint32(d)+108))
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	F = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	if F&65280 != 0 {
		goto u
	}
v:
	Fn11188(m, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	V = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if V == 0 {
		goto r
	}
	goto l
s:
	*(*int32)(unsafe.Add(a, uint32(E)+180)) = D
	goto t
u:
	ad = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ad + 1
	goto v
}
func Fn11218(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, w, d, x, g, l, y, h, i, e, n, o, p, b, z, A int32
	var B, C, D, E, F, G, H, j, q, k, I, c, J, K, L, N int32
	var O, r, P, s, Q, t, u, R, S int32
	var f int64
	v = m.G0
	m.G0 = v - 32
	w = m.G0
	if w < 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, _consts[126]))
	x = 1
	*(*uint8)(unsafe.Add(a, _consts[127])) = uint8(x)
	g = *(*int32)(unsafe.Add(a, _consts[128]))
	l = *(*int32)(unsafe.Add(a, _consts[129]))
	if g != l {
		goto e
	}
f:
	k = 0
	*(*uint8)(unsafe.Add(a, _consts[127])) = uint8(k)
	I = m.G0
	c = I - 32
	m.G0 = c
	J = *(*int32)(unsafe.Add(a, uint32(d)+184))
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = k
	K = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = K
	L = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = L
	N = *(*int32)(unsafe.Add(a, uint32(d)+104))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = k
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	Fn11188(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	S = m.G0
	m.G0 = S + 32
	return
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if r == 26 {
		goto i
	}
	t = b
	u = r
j:
	if u&-1008 != 0 {
		goto b
	}
	Fn11207(m, t)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	goto g
e:
	y = *(*int32)(unsafe.Add(a, _consts[130]))
	h = g << 2
	i = g
	e = y
k:
	n = h + e
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = 3
	if o&p != p {
		j = e
		goto c
	}
	b = o & -4
	*(*int32)(unsafe.Add(a, uint32(n))) = b
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if z&1 != 0 {
		j = e
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[128])) = i
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A | 256
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 1
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	m.T0[D].(func(*base.Module, int32))(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = F - 1
	G = *(*int32)(unsafe.Add(a, _consts[126]))
	if G != d {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, _consts[130]))
	j = H
c:
	q = i + 1
	if l != q {
		h = h + 4
		i = q
		e = j
		goto k
	}
	goto f
a:
	return
i:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if P&2 == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = s
	u = Q
	goto j
	goto b
}
func Fn11266(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b0, W, b1, X, b2, b3, b4, b5, b6, b7, b8, J, b9, aC, Y, K int32
	var L, N, c, k, aD, ca, aE, aF, aG, cb, aH, aI, aJ, Z, aK, v int32
	var aa, cc, aL, cd, ce, ab, cf, cg, aM, ch, aN, aO, ci, aP, cj, aQ int32
	var ac, ad, aR, aS, ck, aT, O, aU, cl, aV, aW, aX, aY, d, cm, cn int32
	var co, cp, aZ, cq, a0, a1, cr, w, x, cs, a2, P, a3, a4, ct, cu int32
	var a5, cv, cw, cx, a6, cy, cz, Q, a7, ae, cA, cB, a8, cC, cD, cE int32
	var af, ag, a9, cF, b, e, y, cG, ba, l, bb, ah, n, i, bc, bd int32
	var cH, cI, be, cJ, cK, cL, bf, cM, ai, aj, bg, bh, bi, z, ak, bj int32
	var bk, cN, cO, al, bl, bm, bn, bo, am, o, A, cP, an, bp, bq, B int32
	var cQ, ao, br, bs, ap, bt, aq, bu, j, bv, C, D, f, p, bw, bx int32
	var cR, cS, by, cT, cU, cV, bz, cW, g, R, E, ar, bA, bB, as, cX int32
	var bC, F, cY, cZ, c0, S, q, c1, bD, c2, c3, bE, c4, bF, h, at int32
	var c5, au, bG, bH, av, T, G, r, c6, aw, bI, bJ, H, c7, ax, bK int32
	var bL, ay, bM, bN, U, s, bO, bP, bQ, az, bR, aA, bS, I, V, c8 int32
	var bT, t, aB, bU, bV, c9, da, db, bW, u, dc, bX, dd, de, bY, df int32
	var bZ int32
	var dg, dh, di, dj, dk int64
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	W = b0 << 5
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if b2&128 != 0 {
		goto r
	}
	if l1 != 0 {
		goto s
	}
	b7 = Fn9485(m, W)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto b
	}
	J = b7
f:
	if J == 0 {
		goto t
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b9 & -5
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Y = J + aC<<3
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = Y
	K = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = K - aC<<1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if L == K {
		goto g
	}
	if L == 1 {
		goto u
	}
	N = K
	c = Y
	k = X
v:
	aD = 8
	ca = *(*int32)(unsafe.Add(a, uint32(k+aD)))
	dg = *(*int64)(unsafe.Add(a, uint32(k)))
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(c+20))) = aE
	aF = 16
	*(*int32)(unsafe.Add(a, uint32(c+aF))) = N
	*(*int32)(unsafe.Add(a, uint32(c+aD))) = ca
	*(*int64)(unsafe.Add(a, uint32(c))) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(k+aF)))
	aG = 24
	cb = *(*int32)(unsafe.Add(a, uint32(k+aG)))
	*(*int32)(unsafe.Add(a, uint32(c+44))) = aE
	*(*int32)(unsafe.Add(a, uint32(c+40))) = N + 1
	aH = 32
	*(*int32)(unsafe.Add(a, uint32(c+aH))) = cb
	*(*int64)(unsafe.Add(a, uint32(c+aG))) = dh
	aI = k + aH
	aJ = c + 48
	Z = N + 2
	if Z != L&-2 {
		N = Z
		c = aJ
		k = aI
		goto v
	}
	if L&1 == 0 {
		goto g
	}
	aK = Z
	v = aJ
	aa = aI
w:
	di = *(*int64)(unsafe.Add(a, uint32(aa)))
	cc = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = aK
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = cc
	*(*int64)(unsafe.Add(a, uint32(v))) = di
g:
	aL = X + b1<<2
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if cd&128 != 0 {
		goto x
	}
	Fn9438(m, aL)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto b
	}
y:
	ab = 0
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if cf == ab {
		goto z
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a0 = cq << 2
	a1 = 0 - a0
	if a1 != 0 {
		goto A
	}
B:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if x == cs {
		goto C
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if cz == 0 {
		goto D
	}
	Q = 0
	a7 = ab
E:
	ae = Q + w
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(ae+16)))
	a8 = (cA | cB) << 2
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(a8+cC)))
	*(*int32)(unsafe.Add(a, uint32(ae+12))) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(cE+a8))) = Q
	af = a7 + 1
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(ag) <= uint32(af) {
		goto F
	}
	a9 = Q + 24
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(ae+32))))
	if cF != 0 {
		Q = a9
		a7 = af
		goto E
	}
	b = ag
	e = af
	y = a9 + w
G:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if cG == 0 {
		goto H
	}
	bi = *(*int32)(unsafe.Add(a, _consts[131]))
	if bi == 0 {
		aq = b
		goto h
	}
	z = *(*int32)(unsafe.Add(a, _consts[132]))
	ak = 12
	bj = bi * ak
	bk = bj - ak
	cN = base.I32_div_u_s(bk, ak)
	if cN&1 == 0 {
		goto I
	}
	bo = z
	am = b
J:
	if uint32(bk) < 12 {
		aq = am
		goto h
	}
	o = bo
	A = am
K:
	cP = *(*int32)(unsafe.Add(a, uint32(o)))
	if l0 == cP {
		goto L
	}
	B = A
M:
	cQ = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if l0 == cQ {
		goto N
	}
	ap = B
O:
	bt = o + 24
	if bt != z+bj {
		o = bt
		A = ap
		goto K
	}
	aq = ap
h:
	bu = e + 1
	if uint32(b) <= uint32(bu) {
		I = e
		goto c
	}
	j = y
	bv = b
	C = bu
	D = aq
	f = e
	p = y
P:
	bw = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if bw != 0 {
		goto Q
	}
	bQ = j
	az = bv
	bR = D
	aA = f
R:
	bS = C + 1
	if uint32(bS) < uint32(az) {
		j = bQ
		bv = az
		C = bS
		D = bR
		f = aA
		p = p + 24
		goto P
	}
	I = aA
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = I
	V = I
S:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if c8 == 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, _consts[131]))
	if bT == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[132]))
	aB = 12
	bU = bT * aB
	bV = bU - aB
	c9 = base.I32_div_u_s(bV, aB)
	if c9&1 == 0 {
		goto T
	}
	bW = t
U:
	if uint32(bV) < 12 {
		goto a
	}
	u = bW
V:
	dc = *(*int32)(unsafe.Add(a, uint32(u)))
	if dc != l0 {
		goto i
	}
	bX = u + 4
	dd = *(*int32)(unsafe.Add(a, uint32(bX)))
	if dd != x {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = V
i:
	de = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if de != l0 {
		goto j
	}
	bY = u + 16
	df = *(*int32)(unsafe.Add(a, uint32(bY)))
	if df != x {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = V
j:
	bZ = u + 24
	if bZ != bU+t {
		u = bZ
		goto V
	}
a:
	return 0
r:
	b3 = Fn9436(m, W)
	a = m.M
	b4 = m.ExcPending
	if b4 == 0 {
		J = b3
		goto f
	}
b:
	return 0
s:
	b5 = Fn9497(m, W)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto b
	}
	J = b5
	goto f
t:
	return -1
u:
	aK = K
	v = Y
	aa = X
	goto w
x:
	Fn27978(m, aL)
	a = m.M
	goto y
z:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if cg&8 != 0 {
		goto a
	}
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aM
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aN = ch << 2
	aO = aM - aN
	if aO != 0 {
		goto W
	}
X:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aP
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if cj == aP {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[131]))
	if aQ == 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, _consts[132]))
	ad = 12
	aR = aQ * ad
	aS = aR - ad
	ck = base.I32_div_u_s(aS, ad)
	aT = (ck + 1) & 3
	if aT != 0 {
		goto Y
	}
	aY = ac
Z:
	if uint32(aS) < 36 {
		goto a
	}
	d = aY
aa:
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	if l0 == cm {
		goto ab
	}
ac:
	cn = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if l0 == cn {
		goto ad
	}
ae:
	co = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if l0 == co {
		goto af
	}
ag:
	cp = *(*int32)(unsafe.Add(a, uint32(d+36)))
	if l0 == cp {
		goto ah
	}
ai:
	aZ = d + 48
	if aZ != aR+ac {
		d = aZ
		goto aa
	}
	goto a
W:
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	base.MemoryFill(m, ci+aN, int32(255), aO)
	goto X
Y:
	O = ac
	aU = aT * 12
aj:
	cl = *(*int32)(unsafe.Add(a, uint32(O)))
	if l0 == cl {
		goto ak
	}
al:
	aV = 12
	aW = O + aV
	aX = aU - aV
	if aX != 0 {
		O = aW
		aU = aX
		goto aj
	}
	aY = aW
	goto Z
ak:
	*(*int32)(unsafe.Add(a, uint32(O+4))) = 0
	goto al
ab:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 0
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = 0
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(d+28))) = 0
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(d+40))) = 0
	goto ai
A:
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	base.MemoryFill(m, cr+a0, int32(255), a1)
	goto B
C:
	a2 = 0
	P = a2
	a3 = a2
am:
	a4 = P + w
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(a4+16)))
	a5 = (ct | cu) << 2
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(a5+cv)))
	*(*int32)(unsafe.Add(a, uint32(a4+12))) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(cx+a5))) = P
	a6 = a3 + 1
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(a6) < uint32(cy) {
		P = P + 24
		a3 = a6
		goto am
	}
	goto a
F:
	V = ag
	goto S
D:
	b = x
	e = ab
	y = w
	goto G
H:
	ba = e + 1
	if uint32(b) <= uint32(ba) {
		I = e
		goto c
	}
	l = y + 24
	bb = b
	ah = ba
	n = e
	i = y
an:
	bc = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bc != 0 {
		goto ao
	}
	ai = bb
	aj = n
	bg = i
ap:
	bh = ah + 1
	if uint32(bh) < uint32(ai) {
		l = l + 24
		bb = ai
		ah = bh
		n = aj
		i = bg
		goto an
	}
	I = aj
	goto c
ao:
	dj = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bc
	*(*int64)(unsafe.Add(a, uint32(i))) = dj
	bd = *(*int32)(unsafe.Add(a, uint32(l+16)))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bd
	cH = *(*int32)(unsafe.Add(a, uint32(l+20)))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	be = (bd | cI) << 2
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(be+cJ)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(cL+be))) = n * 24
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(bf) <= uint32(n) {
		goto k
	}
	if uint32(ah) < uint32(bf) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = n
k:
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ai = cM
	aj = n + 1
	bg = i + 24
	goto ap
I:
	cO = *(*int32)(unsafe.Add(a, uint32(z)))
	if l0 == cO {
		goto aq
	}
	bn = b
ar:
	bo = z + 12
	am = bn
	goto J
aq:
	al = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if uint32(al) < uint32(b) {
		goto as
	}
	bl = b
at:
	if uint32(e) < uint32(al) {
		goto au
	}
	bm = b
av:
	bn = bm
	goto ar
as:
	bl = al
	goto at
au:
	bm = bl
	goto av
L:
	an = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if uint32(an) < uint32(A) {
		goto aw
	}
	bp = A
ax:
	if uint32(e) < uint32(an) {
		goto ay
	}
	bq = A
az:
	B = bq
	goto M
aw:
	bp = an
	goto ax
ay:
	bq = bp
	goto az
N:
	ao = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if uint32(ao) < uint32(B) {
		goto aA
	}
	br = B
aB:
	if uint32(e) < uint32(ao) {
		goto aC
	}
	bs = B
aD:
	ap = bs
	goto O
aA:
	br = ao
	goto aB
aC:
	bs = br
	goto aD
Q:
	dk = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bw
	*(*int64)(unsafe.Add(a, uint32(j))) = dk
	bx = *(*int32)(unsafe.Add(a, uint32(p)+40))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = bx
	cR = *(*int32)(unsafe.Add(a, uint32(p)+44))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	by = (bx | cS) << 2
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(by+cT)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(cV+by))) = f * 24
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(bz) <= uint32(f) {
		goto l
	}
	if uint32(C) < uint32(bz) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = f
l:
	if uint32(C) < uint32(D) {
		goto aE
	}
	g = *(*int32)(unsafe.Add(a, _consts[132]))
	R = 12
	E = g + R
	ar = *(*int32)(unsafe.Add(a, _consts[131]))
	bA = ar * R
	bB = g + bA
	as = bA - R
	cX = base.I32_div_u_s(as, R)
	bC = cX & 1
	F = D
aF:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if cY == 0 {
		goto m
	}
	if ar == 0 {
		goto aG
	}
	if bC != 0 {
		S = g
		goto d
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if cZ != l0 {
		S = E
		goto d
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if c0 != F {
		S = E
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f
	S = E
d:
	if uint32(as) < 12 {
		goto m
	}
	q = S
aH:
	c1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if c1 != l0 {
		goto n
	}
	bD = q + 4
	c2 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if c2 != F {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = f
n:
	c3 = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if c3 != l0 {
		goto o
	}
	bE = q + 16
	c4 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if c4 != F {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = f
o:
	bF = q + 24
	if bF != bB {
		q = bF
		goto aH
	}
m:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ar == 0 {
		goto aI
	}
	at = F + 1
	if bC != 0 {
		av = g
		T = h
		goto p
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if c5 != l0 {
		av = E
		T = h
		goto p
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(au) < uint32(h) {
		goto aJ
	}
	bG = h
aK:
	if uint32(au) < uint32(at) {
		goto aL
	}
	bH = bG
aM:
	av = E
	T = bH
p:
	if uint32(as) < 12 {
		U = h
		s = T
		goto e
	}
	G = T
	r = av
aN:
	c6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if l0 == c6 {
		goto aO
	}
	H = G
aP:
	c7 = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if l0 == c7 {
		goto aQ
	}
	ay = H
aR:
	bM = r + 24
	if bM != bB {
		G = ay
		r = bM
		goto aN
	}
	U = h
	s = ay
e:
	if uint32(s) <= uint32(C) {
		F = s
		goto aF
	}
	bO = U
	bP = s
aS:
	bQ = j + 24
	az = bO
	bR = bP
	aA = f + 1
	goto R
aE:
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bO = cW
	bP = D
	goto aS
aG:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	U = bN
	s = bN
	goto e
aI:
	U = h
	s = h
	goto e
aJ:
	bG = au
	goto aK
aL:
	bH = h
	goto aM
aO:
	aw = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if uint32(aw) < uint32(G) {
		goto aT
	}
	bI = G
aU:
	if uint32(aw) < uint32(at) {
		goto aV
	}
	bJ = bI
aW:
	H = bJ
	goto aP
aT:
	bI = aw
	goto aU
aV:
	bJ = G
	goto aW
aQ:
	ax = *(*int32)(unsafe.Add(a, uint32(r+16)))
	if uint32(ax) < uint32(H) {
		goto aX
	}
	bK = H
aY:
	if uint32(ax) < uint32(at) {
		goto aZ
	}
	bL = bK
a0:
	ay = bL
	goto aR
aX:
	bK = ax
	goto aY
aZ:
	bL = H
	goto a0
T:
	da = *(*int32)(unsafe.Add(a, uint32(t)))
	if da != l0 {
		goto q
	}
	db = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if db != x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = V
q:
	bW = t + 12
	goto U
}
func Fn11306(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, e, F, k, l, f, n, o, G, H, h, i, I, g, b, p int32
	var q, r, c, j, s, t, J, K, u, v, w, d, L, x, y, z int32
	var N, A, B, C, D, O, P, Q, R int32
	var S int64
	E = m.G0
	e = E - 16
	m.G0 = e
	F = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	k = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = F - k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = l - k
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = 24
	G = base.I32_div_u_s((l1-n)>>4*o, o)
	if f != G {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	if f == 0 {
		b = f
		goto b
	}
	h = l<<4 + n - 24
	i = f
c:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if I != 0 {
		b = i
		goto b
	}
	g = i - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g
	if g != 0 {
		h = h - 16
		i = g
		goto c
	}
	b = g
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(p) < uint32(b) {
		goto d
	}
	q = b
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = q
	if H&16711680 == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[131]))
	if r == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[132]))
	j = 12
	s = r * j
	t = s - j
	J = base.I32_div_u_s(t, j)
	if J&1 == 0 {
		goto f
	}
	w = c
g:
	if uint32(t) < 12 {
		goto a
	}
	d = w
h:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if l0 == L {
		goto i
	}
j:
	N = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if l0 == N {
		goto k
	}
l:
	D = d + 24
	if D != c+s {
		d = D
		goto h
	}
a:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if O != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
n:
	m.G0 = e + 16
	return
d:
	q = p
	goto e
f:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if l0 == K {
		goto o
	}
p:
	w = c + 12
	goto g
o:
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(u) < uint32(b) {
		goto q
	}
	v = b
r:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	goto p
q:
	v = u
	goto r
i:
	x = d + 4
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(y) < uint32(b) {
		goto s
	}
	z = b
t:
	*(*int32)(unsafe.Add(a, uint32(x))) = z
	goto j
s:
	z = y
	goto t
k:
	A = d + 16
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(B) < uint32(b) {
		goto u
	}
	C = b
v:
	*(*int32)(unsafe.Add(a, uint32(A))) = C
	goto l
u:
	C = B
	goto v
m:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = P
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(e))) = S
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[Q].(func(*base.Module, int32))(m, e)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		goto n
	}
	return
}
func Fn11568(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, u, b, f, v, h, w, x, y, e, z, A, B, i, j int32
	var k, C, l, D, E, F, n, G, H, o, p, c, I, d, J, q int32
	var K, L, N, g, r int32
	s = *(*int32)(unsafe.Add(a, _consts[133]))
	if s != 0 {
		goto b
	}
	b = 25637016
c:
	f = 2
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v&536877136 | 278529
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 25637172
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	y = *(*int32)(unsafe.Add(a, _consts[134]))
	if y == -1 {
		goto d
	}
	e = 3
e:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if z == 2 {
		goto f
	}
	k = e
g:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if C != 2 {
		goto h
	}
	l = l0 + 104
i:
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if E == 2 {
		goto j
	}
	n = 0
k:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if G == 2 {
		goto l
	}
	o = 0
m:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	p = l1 + 16
	c = Fn27955(m, p)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != I {
		goto n
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if L&64 != 0 {
		g = l1
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = N + 1
	g = l1
a:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 25640912
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	return b
b:
	t = Fn9493(m, 1, 156)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		b = t
		goto c
	}
o:
	return 0
d:
	e = f
	goto e
f:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	i = A + B
	if uint32(e) < uint32(i) {
		goto p
	}
	j = e
q:
	k = j
	goto g
p:
	j = i
	goto q
h:
	l = 25641172
	goto i
j:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	n = F
	goto k
l:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	o = H
	goto m
n:
	d = Fn9485(m, c&-8+24)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	q = d + 16
	if c != 0 {
		goto r
	}
s:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(c+q))) = uint8(K)
	g = d
	goto a
r:
	base.MemoryCopy(m, q, p, c)
	goto s
}
func Fn11707(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, E, b, p, F, G, q, r, H, I, s, J, t, f, K, u int32
	var e, v, w, x, L, N, O, P, g, Q, h, i, j, y, z, A int32
	var k, B, l, c int32
	var C int64
	var n, R, S, T, o, D float64
	d = 0
	E = m.G0
	b = E - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	p = l0 + 16
	F = int32(*(*int8)(unsafe.Add(a, uint32(l0)+16)))
	if 57 < F {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = 0
	r = Fn11629(m, p, G, b+20, b+8, q, b+28, q)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto d
	}
	if r == 0 {
		goto a
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(l1)+16)))
	if 57 < I {
		goto a
	}
	s = 16
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = 0
	f = Fn11629(m, l1+s, J, b+s, b, t, b+24, t)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	if f == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if e == 0 {
		goto c
	}
	if e != u {
		goto c
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+8))
	R = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(base.F64_sub(n, R), float64(0)) != 0 {
		goto c
	}
	if base.B2i32(e == 1)&base.F64_gt(n, float64(9.007199254740991e+15)) != 0 {
		goto a
	}
	if e != -1 {
		goto c
	}
	if base.F64_lt(n, float64(-9.007199254740991e+15)) != 0 {
		goto a
	}
c:
	v = 5
	w = base.B2i32(r == v)
	x = 0
	if base.B2i32(w == x)&base.B2i32(f != v) == x {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c = base.B2i32(O == P)
b:
	m.G0 = b + 32
	return c
a:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g != Q {
		c = d
		goto b
	}
	h = 0
	if g == h {
		l = h
		goto e
	}
	i = p
	j = l1 + 16
	y = g
g:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if z == A {
		goto h
	}
	l = z - A
e:
	c = base.B2i32(l == 0)
	goto b
d:
	return 0
f:
	if w == 0 {
		goto i
	}
	if f != 5 {
		goto j
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+8))
	D = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_eq(o, D) != 0 {
		goto k
	}
l:
	c = base.F64_eq(o, D)
	goto b
i:
	if u == 0 {
		S = *(*float64)(unsafe.Add(a, uint32(b)))
		L = *(*int32)(unsafe.Add(a, uint32(b)+20))
		c = base.F64_eq(S, base.F64_convert_i32_s(L))
		goto b
	}
	c = d
	goto b
j:
	if e == 0 {
		T = *(*float64)(unsafe.Add(a, uint32(b)+8))
		N = *(*int32)(unsafe.Add(a, uint32(b)+16))
		c = base.F64_eq(T, base.F64_convert_i32_s(N))
		goto b
	}
	c = d
	goto b
k:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(o)<<1) {
		goto a
	}
	goto l
h:
	k = 1
	B = y - k
	if B != 0 {
		i = i + k
		j = j + k
		y = B
		goto g
	}
	l = h
	goto e
}
func Fn11711(m *base.Module, l0 int64) int32 {
	a := m.M
	var I, c, J, d, K, t, j, L, u, k, f, v, w, N, l, O int32
	var P, x, n, Q, y, z, g, o, A, B, R, p, e, b, S, C int32
	var T, D int32
	var q, h, E, r, F, i, G, s, H int64
	I = m.G0
	c = I - 32
	m.G0 = c
	if uint64(l0) <= 9 {
		goto a
	}
	d = c + 20
	if l0 < 0 {
		goto b
	}
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(P)
	if uint64(l0) < 4294967296 {
		goto c
	}
	i = l0
	x = d
d:
	n = x - 1
	G = 10
	s = base.I64_div_u_s(i, G)
	Q = base.I32_wrap_i64(i-s*G) | 48
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(Q)
	if 42949672959 < uint64(i) {
		i = s
		x = n
		goto d
	}
	H = s
	y = n
e:
	z = y
	g = base.I32_wrap_i64(H)
f:
	o = z - 1
	A = 10
	B = base.I32_div_u_s(g, A)
	R = g - B*A | 48
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(R)
	if 9 < uint32(g) {
		z = o
		g = B
		goto f
	}
	p = o
g:
	e = d - p
	b = Fn9485(m, e&-8+24)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	C = b + 16
	if e != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 534
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(e+C))) = uint8(T)
	D = b
k:
	m.G0 = c + 32
	return D
a:
	J = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(l0)<<2)+uint32(_consts[135])))
	D = J
	goto k
b:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(K)
	q = 0 - l0
	if uint64(q) < 4294967296 {
		goto l
	}
	h = q
	t = d
m:
	j = t - 1
	E = 10
	r = base.I64_div_u_s(h, E)
	L = base.I32_wrap_i64(h-r*E) | 48
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(L)
	if 42949672959 < uint64(h) {
		h = r
		t = j
		goto m
	}
	F = r
	u = j
n:
	k = u - 1
	f = base.I32_wrap_i64(F)
o:
	v = 10
	w = base.I32_div_u_s(f, v)
	N = f - w*v | 48
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(N)
	l = k - 1
	if 9 < uint32(f) {
		k = l
		f = w
		goto o
	}
	O = 45
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(O)
	p = l
	goto g
l:
	F = q
	u = d
	goto n
c:
	H = l0
	y = d
	goto e
h:
	return 0
i:
	base.MemoryCopy(m, C, p, e)
	goto j
}
func Fn11816(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, Y, Z, b, u, aa, ab, ac, v, ad, w, ae, x, y, f, af int32
	var ag, z, k, g, A, c, B, ah, h, C, ai, D, d, E, aj, ak int32
	var al, F, am, G, an, H, I, i, ao, ap, J, l, n, K, aq, ar int32
	var as, L, at, au, o, av, aw, ax, p, ay, N, O, P, az, aA, aB int32
	var Q, aC, R, aD, S, T, j, aE, aF, U, q, r, V, aG, aH, aI int32
	var W, aJ, aK, s, aL, aM, aN, t, aO, X, aP int32
	_ = Z
	e = 25637248
	Y = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, _consts[137])) = Y
	Z = 25637200
	b = int32(uint32(l0) >> 3)
	u = 0
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[138])))
	if aa&4 != 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, _consts[139]))
	ae = *(*int32)(unsafe.Add(a, _consts[140]))
	x = *(*int32)(unsafe.Add(a, uint32(w+(ae|b)<<2)))
	if x == -1 {
		k = u
		goto b
	}
	y = x
n:
	f = y + w
	af = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if af != b {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if ag != 0 {
		goto f
	}
	g = f
g:
	if g == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	c = A & -4
	switch A&3 - 1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
a:
	X = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = X
	aP = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (aP - X) >> 4
	return
b:
	g = k
	goto g
m:
	ab = *(*int32)(unsafe.Add(a, _consts[141]))
	if uint32(b) < uint32(ab) {
		goto q
	}
r:
	g = 0
	goto g
q:
	ac = *(*int32)(unsafe.Add(a, _consts[139]))
	v = ac + b<<4
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if ad != 0 {
		k = v
		goto b
	}
	goto r
s:
	k = u
	goto b
f:
	z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if z != -1 {
		y = z
		goto n
	}
	goto s
o:
	P = 0
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if az&4 != 0 {
		goto t
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = *(*int32)(unsafe.Add(a, uint32(R+(aD|b)<<2)))
	if S == -1 {
		q = P
		goto c
	}
	T = S
u:
	j = T + R
	aE = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if aE != b {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if aF != 0 {
		goto h
	}
	r = j
i:
	V = *(*int32)(unsafe.Add(a, _consts[137]))
	aG = *(*int32)(unsafe.Add(a, _consts[142]))
	if V == aG {
		goto v
	}
	W = V
w:
	*(*int32)(unsafe.Add(a, uint32(W))) = r
	aJ = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = 13
	aK = *(*int32)(unsafe.Add(a, _consts[137]))
	s = aK + 16
	*(*int32)(unsafe.Add(a, _consts[137])) = s
	aL = *(*int32)(unsafe.Add(a, _consts[142]))
	if aL == s {
		goto x
	}
	t = s
y:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(t))) = c + 48
	aO = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, _consts[137])) = aO + 16
	goto a
p:
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if B == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h = ah
	C = B * 24
z:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	if ai == 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if D&3 != 1 {
		goto j
	}
	d = D & -4
	E = 0
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aj&4 != 0 {
		goto A
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+16))
	an = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = *(*int32)(unsafe.Add(a, uint32(G+(an|b)<<2)))
	if H == -1 {
		l = E
		goto d
	}
	I = H
B:
	i = I + G
	ao = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ao != b {
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if ap != 0 {
		goto k
	}
	n = i
l:
	K = *(*int32)(unsafe.Add(a, _consts[137]))
	aq = *(*int32)(unsafe.Add(a, _consts[142]))
	if K == aq {
		goto C
	}
	L = K
D:
	*(*int32)(unsafe.Add(a, uint32(L))) = n
	at = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = 13
	au = *(*int32)(unsafe.Add(a, _consts[137]))
	o = au + 16
	*(*int32)(unsafe.Add(a, _consts[137])) = o
	av = *(*int32)(unsafe.Add(a, _consts[142]))
	if av == o {
		goto E
	}
	p = o
F:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(p))) = d + 48
	ay = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, _consts[137])) = ay + 16
j:
	N = 24
	O = C - N
	if O != 0 {
		h = h + N
		C = O
		goto z
	}
	goto a
d:
	n = l
	goto l
A:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(b) < uint32(ak) {
		goto G
	}
H:
	n = 0
	goto l
G:
	al = *(*int32)(unsafe.Add(a, uint32(d)+16))
	F = al + b<<4
	am = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if am != 0 {
		l = F
		goto d
	}
	goto H
I:
	l = E
	goto d
k:
	J = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if J != -1 {
		I = J
		goto B
	}
	goto I
C:
	Fn11217(m, e)
	a = m.M
	ar = m.ExcPending
	if ar == 0 {
		as = *(*int32)(unsafe.Add(a, _consts[137]))
		L = as
		goto D
	}
e:
	return
E:
	Fn11217(m, e)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, _consts[137]))
	p = ax
	goto F
c:
	r = q
	goto i
t:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(b) < uint32(aA) {
		goto J
	}
K:
	r = 0
	goto i
J:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Q = aB + b<<4
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	if aC != 0 {
		q = Q
		goto c
	}
	goto K
L:
	q = P
	goto c
h:
	U = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if U != -1 {
		T = U
		goto u
	}
	goto L
v:
	Fn11217(m, e)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, _consts[137]))
	W = aI
	goto w
x:
	Fn11217(m, e)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, _consts[137]))
	t = aN
	goto y
}
func Fn11895(m *base.Module) {
	a := m.M
	var f, n, b, c, o, g, d, p, h, e, q, r, s, t, u, v int32
	var w, x, y, z, A, i, B, C, D, E, F, G, H, j, I, J int32
	var K, L, N, O, k, P, Q, R, S, T, l, U, V, W, X, Y int32
	_, _, _, _, _, _ = u, w, y, N, S, X
	f = 0
	n = m.G0
	b = n - 96
	m.G0 = b
	c = Fn9264(m, 8674384, 8990680, f, f, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = 0
	d = Fn9264(m, 8437782, 8989422, g, g, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = 0
	e = Fn9264(m, 8581696, 8989422, h, h, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
f:
	if d != 0 {
		goto g
	}
h:
	if e == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+84))
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = t | 512
	if c == 0 {
		goto b
	}
	if d != 0 {
		goto i
	}
b:
	if c != 0 {
		goto j
	}
k:
	if d != 0 {
		goto l
	}
c:
	if e == 0 {
		goto d
	}
	y = Fn9230(m, e, 3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
d:
	m.G0 = b + 96
	return
a:
	return
e:
	r = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = r | 512
	goto f
g:
	s = *(*int32)(unsafe.Add(a, uint32(d)+84))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = s | 512
	goto h
i:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(c)+64)))
	i = 16
	B = A | i
	*(*uint16)(unsafe.Add(a, uint32(c)+64)) = uint16(B)
	C = *(*int32)(unsafe.Add(a, uint32(c)+88))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(d)+64)))
	E = D | i
	*(*uint16)(unsafe.Add(a, uint32(d)+64)) = uint16(E)
	*(*int32)(unsafe.Add(a, _consts[143])) = c
	F = *(*int32)(unsafe.Add(a, uint32(d)+88))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(e)+64)))
	H = G | i
	*(*uint16)(unsafe.Add(a, uint32(e)+64)) = uint16(H)
	j = 265
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 265
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	I = *(*int32)(unsafe.Add(a, uint32(e)+88))
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	J = *(*int32)(unsafe.Add(a, _consts[144]))
	K = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, 9073179, 5, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	N = Fn9946(m, b - -64)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	P = *(*int32)(unsafe.Add(a, _consts[144]))
	Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, 9018675, 6, k)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q
	S = Fn9946(m, b+32)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	U = *(*int32)(unsafe.Add(a, _consts[144]))
	V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, 9053446, 6, l)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	X = Fn9946(m, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto d
j:
	u = Fn9230(m, c, 3)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto k
l:
	w = Fn9230(m, d, 3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn12201(m *base.Module, l0 int32) {
	a := m.M
	var u, ae, b, C, af, D, E, ag, h, o, d, i, p, ah, F, c int32
	var j, q, ai, G, v, w, H, I, r, aj, x, e, s, ak, J, f int32
	var k, g, K, L, al, am, N, O, P, Q, R, S, y, an, T, U int32
	var ao, l, V, z, n, ap, aq, W, ar, as, X, at, au, Y, av, aw int32
	var A, Z, t, aa, ax, ay, ab, ac, B, ad, az, aA int32
	u = 0
	ae = m.G0
	b = ae - 128
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, _consts[145]))
	if l0 == u {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if af == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[146]))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 80
	E = b + 120
	ag = m.G0
	h = ag - 16
	m.G0 = h
	o = *(*int32)(unsafe.Add(a, uint32(E)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(d) <= uint32(i) {
		c = d
		goto d
	}
	p = d
h:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	switch ah - 10 {
	case 0, 3:
		goto i
	default:
		c = p
	}
d:
	if o <= 0 {
		goto e
	}
	if uint32(c) <= uint32(i) {
		goto e
	}
	j = c
	q = 0
j:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch ai - 10 {
	case 0, 3:
		goto k
	default:
	}
	G = 1
	v = q + G
	w = j - G
	if base.B2i32(v < o)&base.B2i32(uint32(i) < uint32(w)) != 0 {
		j = w
		q = v
		goto j
	}
	I = c - v
	r = w
l:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	switch aj - 10 {
	case 0, 3:
		goto m
	default:
		x = I
		e = r
	}
f:
	if uint32(d) <= uint32(e) {
		f = e
		goto b
	}
	s = e
n:
	ak = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if -65 < ak {
		f = s
		goto b
	}
	J = s + 1
	if J != d {
		s = J
		goto n
	}
	f = e + (d - x)
b:
	k = f
	g = 0
o:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if int32(1)<<(uint(K)%32)&9217 != 0 {
		goto p
	}
	L = 0
q:
	if L != 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = al - k
	am = Fn12639(m, k, h+12)
	a = m.M
	if am < 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+12))
	O = N + g
	if o < O {
		goto c
	}
	k = k + N
	g = O
	goto o
a:
	m.G0 = b + 128
	return
r:
	y = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if y != 0 {
		goto s
	}
t:
	T = 0
	U = b + 32
	*(*uint8)(unsafe.Add(a, uint32(U+y))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	m.T0[C].(func(*base.Module, int32, int32, int32))(m, D, 9313814, b+16)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if 0 < l {
		goto u
	}
	B = T
v:
	ad = b + 32
	az = 94
	*(*uint16)(unsafe.Add(a, uint32(ad+B))) = uint16(az)
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = B + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	m.T0[C].(func(*base.Module, int32, int32, int32))(m, D, 9313814, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto g
	}
	goto a
w:
	c = i
	goto d
i:
	F = p - 1
	if uint32(i) < uint32(F) {
		p = F
		goto h
	}
	goto w
e:
	x = c
	e = c
	goto f
k:
	H = c - q
	if q == 0 {
		x = H
		e = j
		goto f
	}
	I = H
	r = j
	goto l
m:
	f = r + 1
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(E))) = g
	*(*int32)(unsafe.Add(a, uint32(b+124))) = f
	P = d - f
	Q = o - 1
	if g < Q {
		goto y
	}
	R = Q
z:
	if P < g {
		goto A
	}
	S = R
B:
	*(*int32)(unsafe.Add(a, uint32(b+116))) = S
	m.G0 = h + 16
	goto r
c:
	goto x
p:
	L = base.B2i32(uint32(K) <= 13)
	goto q
y:
	R = g
	goto z
A:
	S = P
	goto B
s:
	an = *(*int32)(unsafe.Add(a, uint32(b)+124))
	base.MemoryCopy(m, b+32, an, y)
	goto t
g:
	return
u:
	V = l & 3
	if 4 <= uint32(l) {
		goto C
	}
	Z = u
D:
	t = b + 32 + Z
	aa = V
E:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ax != 9 {
		goto F
	}
G:
	ab = 1
	ac = aa - ab
	if ac != 0 {
		t = t + ab
		aa = ac
		goto E
	}
H:
	B = l
	goto v
C:
	z = u
I:
	n = b + 32 + z
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ap != 9 {
		goto J
	}
K:
	W = n + 1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if ar != 9 {
		goto L
	}
M:
	X = n + 2
	at = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if at != 9 {
		goto N
	}
O:
	Y = n + 3
	av = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if av != 9 {
		goto P
	}
Q:
	A = z + 4
	if l&2147483644 != A {
		z = A
		goto I
	}
	if V == 0 {
		goto H
	}
	Z = A
	goto D
J:
	aq = 32
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(aq)
	goto K
L:
	as = 32
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(as)
	goto M
N:
	au = 32
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(au)
	goto O
P:
	aw = 32
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(aw)
	goto Q
F:
	ay = 32
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(ay)
	goto G
}
func Fn12282(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, w, c, x, y, z, A, k, B, C, D, E, F, G, H, I int32
	var J, K, L, N, l, e, b, d, g, n, h, o, p, q, i, O int32
	var r, P, Q, R, S, T, U, V, f, s, W, X, Y, t, j, u int32
	var Z int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	w = *(*int32)(unsafe.Add(a, _consts[147]))
	c = m.T0[w].(func(*base.Module, int32) int32)(m, 10)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	A = *(*int32)(unsafe.Add(a, uint32(z)+16))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if 10 <= uint32((k-48)&255) {
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(k)
	Fn12334(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	F = *(*int32)(unsafe.Add(a, uint32(E)+16))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if G != 46 {
		goto f
	}
	J = 46
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(J)
	Fn12334(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	N = *(*int32)(unsafe.Add(a, uint32(L)+16))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if 9 < uint32((l-48)&255) {
		goto g
	}
	if v&524288 != 0 {
		goto h
	}
	e = 50000
i:
	b = 10
	d = c
	g = 2
	n = l
j:
	h = g + 1
	if h < b {
		goto k
	}
	if 0 < b {
		goto l
	}
	i = 1
m:
	O = *(*int32)(unsafe.Add(a, _consts[148]))
	r = m.T0[O].(func(*base.Module, int32, int32) int32)(m, d, i)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if r != 0 {
		f = r
		s = i
		goto b
	}
	Fn12324(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, _consts[11]))
	m.T0[R].(func(*base.Module, int32))(m, d)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		return 0
	}
a:
	return 0
d:
	Fn12324(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return 0
e:
	B = *(*int32)(unsafe.Add(a, _consts[11]))
	m.T0[B].(func(*base.Module, int32))(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return 0
f:
	H = *(*int32)(unsafe.Add(a, _consts[11]))
	m.T0[H].(func(*base.Module, int32))(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return 0
c:
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(j+u))) = uint8(Z)
	return j
g:
	j = c
	u = 2
	goto c
h:
	e = 10000000
	goto i
n:
	j = f
	u = h
	goto c
b:
	*(*uint8)(unsafe.Add(a, uint32(f+g))) = uint8(n)
	Fn12334(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+16))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if uint32((t-48)&255) < 10 {
		b = s
		d = f
		g = h
		n = t
		goto j
	}
	goto n
k:
	f = d
	s = b
	goto b
o:
	Fn12329(m, l0, 110, 8692965)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[11]))
	m.T0[U].(func(*base.Module, int32))(m, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	return 0
l:
	if uint32(e) <= uint32(b) {
		goto o
	}
	o = 1
	p = int32(uint32(b+o) >> (uint(o) % 32))
	if e-p < b {
		goto p
	}
	q = p + b
q:
	i = q
	goto m
p:
	q = e
	goto q
}
func Fn12439(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, Q, g, R, h, i, t, u, j, v, k, S, w, x, p int32
	var y, z, T, U, V, W, q, A, e, l, X, B, n, C, o, Y int32
	var D, E, r, F, Z, G, aa, H, b, ab, ac, ad, I, ae, af, s int32
	var J, K, L, ag, N, O, P, ah, f, ai, aj, ak, al int32
	c = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d != 0 {
		goto j
	}
	g = c
k:
	if l1 != 0 {
		goto l
	}
	h = c
m:
	if g == 0 {
		b = c
		goto b
	}
	if g == h {
		b = c
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == 0 {
		e = c
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 7 < uint32(t) {
		e = c
		goto c
	}
	if int32(1)<<(uint(t)%32)&166 == 0 {
		e = c
		goto c
	}
	u = -1
	if i == 0 {
		p = u
		goto f
	}
	j = g
n:
	if j == 0 {
		p = u
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if v != 0 {
		goto o
	}
p:
	x = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if x != 0 {
		j = x
		goto n
	}
	p = 0
f:
	y = p
q:
	if y == 0 {
		e = c
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h != 0 {
		goto r
	}
	V = Fn12622(m, z)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	q = V
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	if q != 0 {
		goto t
	}
	A = -1
u:
	e = A
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l == 0 {
		b = e
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 1 < uint32(X-3) {
		b = e
		goto b
	}
	B = -1
	if l == 0 {
		r = B
		goto g
	}
	n = g
v:
	if n == 0 {
		r = B
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if C != 0 {
		goto w
	}
x:
	E = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if E != 0 {
		n = E
		goto v
	}
	r = 0
g:
	F = r
y:
	if F == 0 {
		b = e
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	G = Fn12622(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = G
	if G != 0 {
		goto z
	}
	H = -1
A:
	b = H
b:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch ab - 2 {
	case 0:
		goto B
	default:
	case 3:
		goto C
	case 12:
		goto D
	case 15:
		goto E
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	return b
j:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+80))
	g = Q
	goto k
l:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	h = R
	goto m
o:
	k = v
F:
	if uint32(i) < uint32(k+20) {
		goto G
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if !(uint32(S) < uint32(i)) {
		y = 1
		goto q
	}
G:
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if w != 0 {
		k = w
		goto F
	}
	goto p
r:
	T = Fn12158(m, h, z, -1)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		q = T
		goto s
	}
d:
	return 0
t:
	A = 0
	goto u
w:
	o = C
H:
	if uint32(l) < uint32(o+20) {
		goto I
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if !(uint32(Y) < uint32(l)) {
		F = 1
		goto y
	}
I:
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	if D != 0 {
		o = D
		goto H
	}
	goto x
z:
	H = e
	goto A
E:
	Fn12440(m, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto d
	}
	goto a
D:
	if d == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if l0 == aj {
		goto J
	}
K:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if ak != l0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	return b
C:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = I
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	if l1 == I {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if ae == 0 {
		goto L
	}
M:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 == 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if J == 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)+48))
	if K == 0 {
		goto h
	}
	L = Fn12230(m, K, s)
	a = m.M
	if L != 0 {
		f = L
		goto i
	}
h:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if ag == 1 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if N == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+48))
	if O == 0 {
		goto e
	}
	P = Fn12230(m, O, s)
	a = m.M
	if P != 0 {
		f = P
		goto i
	}
e:
	ah = Fn12167(m, s)
	a = m.M
	f = ah
i:
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	ai = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ai
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	return b
B:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ac == 0 {
		goto a
	}
	Fn12556(m, d, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	return b
L:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if af == 0 {
		goto a
	}
	goto M
J:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 0
	goto K
}
func Fn12492(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, G, c, H, r, I, s, J, t, K, L, u, N, O, P, Q int32
	var v, w, d, e, h, i, j, x, R, y, f, k, l, n, z, S int32
	var A, g, B, T, b, U, C, V, D, W, E, X, Y, F, Z, aa int32
	var ab, ac int32
	var o, p int64
	q = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if q == 0 {
		goto h
	}
	w = q
i:
	d = w
d:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if l2 != h {
		goto k
	}
l:
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if k == l1 {
		goto m
	}
	if k == 0 {
		goto n
	}
	if l1 == 0 {
		goto o
	}
	l = k
	n = l1
p:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if z != S {
		goto q
	}
	A = 1
	if z != 0 {
		l = l + A
		n = n + A
		goto p
	}
	g = 1
b:
	if g == 0 {
		d = e
		goto d
	}
	return e
h:
	G = *(*int32)(unsafe.Add(a, _consts[147]))
	c = m.T0[G].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if c != 0 {
		goto r
	}
s:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = v
	return v
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	w = c
	goto i
a:
	return 0
r:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = o
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 18
	r = Fn12622(m, 8873668)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	if r != 0 {
		goto u
	}
v:
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, _consts[11]))
	m.T0[N].(func(*base.Module, int32))(m, u)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
e:
	P = *(*int32)(unsafe.Add(a, _consts[11]))
	m.T0[P].(func(*base.Module, int32))(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto s
u:
	s = Fn12622(m, 8708488)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	if s != 0 {
		goto t
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, _consts[11]))
	m.T0[K].(func(*base.Module, int32))(m, t)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto v
j:
	B = 0
	T = *(*int32)(unsafe.Add(a, _consts[147]))
	b = m.T0[T].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if b != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	return B
k:
	if h == l2 {
		goto y
	}
	if h == 0 {
		goto z
	}
	if l2 == 0 {
		goto A
	}
	i = h
	j = l2
B:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if x != R {
		goto C
	}
	y = 1
	if x != 0 {
		i = i + y
		j = j + y
		goto B
	}
	f = 1
c:
	if f == 0 {
		d = e
		goto d
	}
	goto l
y:
	f = 1
	goto c
z:
	f = 0
	goto c
A:
	f = 0
	goto c
C:
	f = 0
	goto c
m:
	g = 1
	goto b
n:
	g = 0
	goto b
o:
	g = 0
	goto b
q:
	g = 0
	goto b
w:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 18
	if l1 != 0 {
		goto D
	}
E:
	if l2 == 0 {
		goto F
	}
	D = Fn12622(m, l2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	if D != 0 {
		goto G
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if E == 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, _consts[11]))
	m.T0[X].(func(*base.Module, int32))(m, E)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if F != 0 {
		goto H
	}
g:
	ab = *(*int32)(unsafe.Add(a, _consts[11]))
	m.T0[ab].(func(*base.Module, int32))(m, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto x
D:
	C = Fn12622(m, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	if C == 0 {
		goto f
	}
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	return b
G:
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	return b
H:
	Z = *(*int32)(unsafe.Add(a, _consts[11]))
	m.T0[Z].(func(*base.Module, int32))(m, F)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn12809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, p, c, q, b, r, h, s, t, u, v, j, i, l, w, g int32
	var x, y, n, z, A, k, B, C, o, D, E, F, G, H, I, J int32
	var d int32
	var e int64
	_ = B
	f = 0
	p = m.G0
	c = p - 224
	m.G0 = c
	if l0 == f {
		d = f
		goto b
	}
	if l1 == 0 {
		d = f
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[147]))
	b = m.T0[q].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 1
	if l3 != 0 {
		goto d
	}
e:
	u = Fn12622(m, 9226329)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = u
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	B = Fn27917(m, c+16, 199, 8563407, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+215)) = uint8(o)
	D = Fn12622(m, c+16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	F = Fn12806(m, l0, l1, l2, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F < 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = I + 1
	if l2 != 0 {
		d = l2
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = J
b:
	m.G0 = c + 224
	return d
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	h = 0
	Fn12202(m, h, h, h, 14, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = f
	goto b
h:
	j = Fn27955(m, l3)
	a = m.M
	i = Fn27955(m, 9226329)
	a = m.M
	l = j + i
	w = *(*int32)(unsafe.Add(a, _consts[147]))
	g = m.T0[w].(func(*base.Module, int32) int32)(m, l+2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if g == 0 {
		goto i
	}
	if i != 0 {
		goto j
	}
k:
	n = g + i
	z = 124
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(z)
	if j != 0 {
		goto l
	}
m:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(g+l+1))) = uint8(A)
	k = g
	goto f
d:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if t != 0 {
		goto h
	}
	goto e
i:
	Fn12792(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = f
	goto b
j:
	base.MemoryCopy(m, g, int32(9226329), i)
	goto k
l:
	base.MemoryCopy(m, n+1, l3, j)
	goto m
g:
	Fn12792(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = o
	goto b
}
func Fn13312(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, z, j, k, l, q, A, B, C, D, E, F, G, H, I, J int32
	var c, K, L, g, r, n, s, N, O, P, o, e, Q, f, R, S int32
	var T, U, V, W, d, X, Y, h, t, p, u, Z, v, i int32
	var w, x, y int64
	b = l0 + 112
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	k = Fn27977(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = k
	l = Fn27977(m, j<<1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l
	if l != 0 {
		goto g
	}
	q = 0
h:
	if q == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 0
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = w
	B = Fn13289(m, b, 31)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto e
	}
	if B == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn27978(m, D)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn27978(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	Fn13308(m, l0, -4, 8397341)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto e
	}
	return -1
f:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if G != -1 {
		goto j
	}
k:
	if b == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if I == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if J == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if c == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if K != b {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 31 < uint32(L-16180) {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = g
	x = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if r != 0 {
		goto l
	}
m:
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 32768
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -4294967296
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 16180
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[149]))) = -4294967295
	n = c + 1332
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = n
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = s
	N = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = base.B2i32(N != -1)
	return s
g:
	q = k
	goto h
i:
	Fn27978(m, l)
	a = m.M
	Fn27978(m, k)
	a = m.M
	Fn13308(m, l0, -4, 8397341)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		return -1
	}
e:
	return 0
n:
	O = Fn13313(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto e
	}
	if O == -1 {
		i = -1
		goto d
	}
	o = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if e == o {
		i = o
		goto d
	}
	if uint32(e) <= 3 {
		goto o
	}
p:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(e) < 4 {
		goto c
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if R != 31 {
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if S != 139 {
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if T != 8 {
		goto c
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if 31 < uint32(U) {
		goto c
	}
	if b == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if V == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if W == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if d == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if X != b {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 31 < uint32(Y-16180) {
		goto b
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = h
	y = 0
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if t != 0 {
		goto q
	}
r:
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 32768
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = -4294967296
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 16180
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[149]))) = -4294967295
	p = d + 1332
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = p
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 4294967296
	return 0
j:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if H != 0 {
		goto n
	}
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r & 1
	goto m
d:
	return i
o:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if Q != 0 {
		i = o
		goto d
	}
	goto p
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	if e != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = Z
	i = v
	goto d
q:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t & 1
	goto r
s:
	base.MemoryCopy(m, u, f, e)
	goto t
}
func Fn13611(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, s, b, t, u, v, w, x, y, z, A, B, C, D, E, F int32
	var G, H, l, c, I, n, J, o, K, e, L, N, f, O, g, P int32
	var Q, R, S, h, i, T, U, V, j, W, p, q, r, X, Y, Z int32
	var d int32
	k = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	t = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	if t != 0 {
		d = 1
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+2228))
	x = Fn13428(m, u, v, b+28, b+24, b+16, b+12, b+20, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	Fn13508(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+668)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l0)+672))
	Fn13507(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+672)) = F
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+676)) = G
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+680)) = H
	l = 4
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if c == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = I & 983047
f:
	if n == 6 {
		g = l
		goto c
	}
	if c == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = J & 983047
h:
	if o == 7 {
		g = l
		goto c
	}
	if c == 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = K
j:
	if 0 <= e {
		g = e
		goto c
	}
	Fn14959(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn14960(m, 8986465, 295, 8722719)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = 0
	Fn13931(m, l0, 80, 786691, f, f)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = f
b:
	m.G0 = b + 32
	return d
a:
	return 0
d:
	Fn13930(m, l0, 80)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = 0
	goto b
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	Fn13355(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	h = (R + (g + P)) << 1
	i = Fn15838(m, h, 8986465, 303)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if i == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+664)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+660)) = h
	p = 32
	q = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	X = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Y = Fn13612(m, l0, 8672256, 13, l0+228, p, l0+260, p, q, q, r+72, X, i, h, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	d = Y
	goto b
e:
	n = 0
	goto f
g:
	o = 0
	goto h
i:
	e = 0
	goto j
k:
	Fn14959(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn14960(m, 8986465, 304, 8722719)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	j = 0
	Fn13931(m, l0, 80, 524303, j, j)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	d = j
	goto b
}
func Fn13981(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, n, o, p, e, q, r, f, s, t, u, g, v, w, x, y int32
	var h, z, A, B, c, C, D, E, i, F, G, H, I, J, K, L int32
	var j, N, O, P, Q, R, d, S, T, k, U, V, W, X, Y, l int32
	var Z, aa int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, uint32(n)+116))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o)+40)))
	if p&8 != 0 {
		goto f
	}
	if b == 0 {
		goto b
	}
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14960(m, 8987079, 793, 8970447)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = 0
	Fn13931(m, l0, 50, 103, g, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return 0
b:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	if w == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+664))
	if B != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	if c != 0 {
		goto h
	}
i:
	Fn14959(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn14960(m, 8983094, 26, 8970478)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 20, 133, i, i)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = 0
d:
	if d == 0 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	W = *(*int32)(unsafe.Add(a, uint32(V)+116))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W)+40)))
	if X&8 == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if Y != 256 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(l)+268)))
	aa = Z + 1
	*(*uint16)(unsafe.Add(a, uint32(l)+268)) = uint16(aa)
e:
	return 3
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if base.B2i32(e == 256)&base.B2i32(b != 2) == 0 {
		goto k
	}
l:
	Fn14959(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn14960(m, 8987079, 788, 8970447)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	Fn13931(m, l0, 50, 103, f, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return 0
k:
	if e == 256 {
		goto b
	}
	if b == 0 {
		goto b
	}
	goto l
a:
	return 0
g:
	Fn14959(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn14960(m, 8987079, 800, 8970447)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = 0
	Fn13931(m, l0, 10, 133, h, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return 0
c:
	if A != 0 {
		goto m
	}
	j = 17
n:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = *(*int32)(unsafe.Add(a, uint32(N)+116))
	P = *(*int32)(unsafe.Add(a, uint32(O)+8))
	Q = m.T0[P].(func(*base.Module, int32, int32) int32)(m, l0, j)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = base.B2i32(Q != 0)
	goto d
o:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	*(*int32)(unsafe.Add(a, uint32(c)+716)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = *(*int32)(unsafe.Add(a, uint32(H)+116))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.T0[J].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto c
	}
	d = 0
	goto d
h:
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if C != 0 {
		goto o
	}
	goto i
m:
	j = 33
	goto n
j:
	Fn14959(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn14960(m, 8987079, 806, 8970447)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	k = 0
	Fn13931(m, l0, 80, 786691, k, k)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	return 0
}
func Fn14010(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, g, b, h, i, j, k, c, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	switch e - 21 {
	case 0:
		goto b
	default:
	case 2:
		goto c
	case 3:
		goto d
	case 4:
		goto e
	case 6:
		goto f
	case 7:
		goto g
	case 8:
		goto h
	case 16:
		goto i
	case 17:
		goto j
	case 18:
		goto k
	case 19:
		goto l
	case 20:
		goto m
	case 23:
		goto n
	case 25:
		goto o
	case 29:
		goto p
	}
	Fn14959(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn14960(m, 8977723, 1247, 8847231)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = 0
	Fn13931(m, l0, 80, 236, b, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
o:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 24
	*(*int32)(unsafe.Add(a, uint32(l1))) = 9355
	return 1
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 8
	*(*int32)(unsafe.Add(a, uint32(l1))) = 9381
	return 1
p:
	*(*int32)(unsafe.Add(a, uint32(l2))) = -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	return 1
l:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 20
	*(*int32)(unsafe.Add(a, uint32(l1))) = 9354
	return 1
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 22
	*(*int32)(unsafe.Add(a, uint32(l1))) = 9380
	return 1
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 9379
	return 1
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 14
	*(*int32)(unsafe.Add(a, uint32(l1))) = 9378
	return 1
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 13
	*(*int32)(unsafe.Add(a, uint32(l1))) = 9377
	return 1
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 12
	*(*int32)(unsafe.Add(a, uint32(l1))) = 9376
	return 1
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 15
	*(*int32)(unsafe.Add(a, uint32(l1))) = 9352
	return 1
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 11
	*(*int32)(unsafe.Add(a, uint32(l1))) = 9375
	return 1
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	*(*int32)(unsafe.Add(a, uint32(l1))) = 9374
	return 1
b:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	return 1
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 3
	*(*int32)(unsafe.Add(a, uint32(l1))) = 9373
	return 1
k:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(a, uint32(i)+116))
	k = *(*int32)(unsafe.Add(a, uint32(j)+40))
	*(*int32)(unsafe.Add(a, uint32(l2))) = 257
	if k&8 != 0 {
		goto q
	}
	c = 9347
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	return 1
a:
	return 0
q:
	c = 9346
	goto r
}
func Fn14273(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, f, p, q, r, s, t, u, g, v, w, h, d, b, x int32
	var y, i, z, A, j, k, B, C, D, E, F, G, H, c, I, J int32
	var e, K, l int32
	if l2 < 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	r = *(*int32)(unsafe.Add(a, uint32(q)+40))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if base.B2i32(s == 1) == 0 {
		goto e
	}
	w = m.G0
	h = 240
	d = w - h
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	base.MemoryFill(m, d, int32(0), h)
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = x & -16
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if y == 0 {
		goto f
	}
	i = -104
	if b == 0 {
		c = i
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if z == 0 {
		c = i
		goto b
	}
	if l1 != 0 {
		goto c
	}
	if l2 == 0 {
		goto c
	}
	c = -125
b:
	m.G0 = d + 240
	if 0 <= c {
		goto g
	}
	Fn14959(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn14960(m, 8978009, 1294, 8786965)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 32, e-c, e, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	l = -1
h:
	return l
d:
	Fn14959(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn14960(m, 8978009, 1283, 8786965)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 32, 125, f, f)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		return -1
	}
a:
	return 0
e:
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14960(m, 8978009, 1288, 8786965)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 32, 786704, g, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return -1
f:
	c = -120
	goto b
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if A == 0 {
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	base.MemoryFill(m, d+128, int32(0), int32(112))
	j = d + 16
	k = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if k != 0 {
		goto i
	}
	base.MemoryFill(m, j, int32(0), int32(112))
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	C = *(*int32)(unsafe.Add(a, uint32(b)+16))
	D = Fn14277(m, b, d, 240)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 240 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = H | 10
	c = -112
	goto b
i:
	base.MemoryCopy(m, j, k, int32(112))
	goto j
k:
	F = Fn14277(m, b, l1, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == l2 {
		c = l2
		goto b
	}
	goto l
g:
	l = c
	goto h
}
func Fn14309(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, av, f, l, n, aw, J, ax, o, g, K, L, N, p, O, P int32
	var q, r, Q, R, s, t, S, u, v, T, w, x, U, V, W, X int32
	var Y, Z, aa, ab, ay, y, ac, ad, z, ae, A, B, af, C, D, ag int32
	var E, F, ah, ai, G, aj, az, aA, ak, al, b, aB, am, c, aC, d int32
	var aD, aE, aF, aG, aH, h, aI, i, an, aJ, ao, aK, ap, H, aL, aq int32
	var ar, aM, j, as, I, aN, at, aO, aP, aQ, k, aR, aS, aT, au int32
	e = 0
	av = m.G0
	f = av - 32
	m.G0 = f
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = l - 1
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aw&4 != 0 {
		goto f
	}
	if l == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(ay+n<<2)))
	ac = 0
	ad = 16
	z = int32(uint32(y) >> (uint(ad) % 32))
	if z != 0 {
		goto h
	}
	ae = ac
i:
	if z != 0 {
		goto j
	}
	A = y
k:
	B = int32(uint32(A) >> 8)
	if B != 0 {
		goto l
	}
	af = 0
m:
	if B != 0 {
		goto n
	}
	C = A
o:
	D = int32(uint32(C) >> 4)
	if D != 0 {
		goto p
	}
	ag = 0
q:
	if D != 0 {
		goto r
	}
	E = C
s:
	F = int32(uint32(E) >> 2)
	if F != 0 {
		goto t
	}
	ah = 0
u:
	if F != 0 {
		goto v
	}
	ai = E
w:
	G = n<<5 | base.B2i32(y != ac) | ae | af | ag | ah + base.B2i32(1 < uint32(ai))
d:
	aj = G * 3
	az = base.I32_div_s(aj, int32(10))
	aA = base.I32_div_s(aj, int32(1000))
	ak = az + aA
	al = base.I32_div_s(ak+2, int32(9))
	b = Fn15743(m, al+1, 4, 8974637, 66)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	am = ak + 5
	c = Fn15838(m, am, 8974637, 67)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if c == 0 {
		k = e
		goto b
	}
	if b == 0 {
		k = e
		goto b
	}
	d = Fn14343(m, l0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if d == 0 {
		k = e
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aE == 0 {
		goto x
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aG != 0 {
		goto y
	}
	h = c
z:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aI == 0 {
		goto A
	}
	i = 0
B:
	if al < i>>2 {
		goto c
	}
	an = Fn14428(m, d, 1000000000)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i+b))) = an
	if an == -1 {
		goto c
	}
	ao = i + 4
	aK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if base.B2i32(aK == 0) == 0 {
		i = ao
		goto B
	}
	ap = ao + b
C:
	H = ap - 4
	aL = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aL
	aq = c + am
	ar = Fn14270(m, h, aq-h, 8433155, f+16)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if ar < 0 {
		goto c
	}
	if b == H {
		goto e
	}
	j = ar + h
	as = H
D:
	I = as - 4
	aN = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	at = Fn14270(m, j, aq-j, 8430015, f)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if at < 0 {
		goto c
	}
	if b != I {
		j = j + at
		as = I
		goto D
	}
e:
	Fn15841(m, b, 8974637, 110)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Fn14339(m, d)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	au = c
E:
	m.G0 = f + 32
	return au
f:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 0 < J {
		goto F
	}
	aa = e
G:
	if l != 0 {
		goto H
	}
	ab = 0
I:
	G = ab
	goto d
F:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = ax
	g = n
	K = e
	L = J
	N = e
J:
	if g != 0 {
		goto K
	}
	p = -1
L:
	O = 0
	P = 16
	q = *(*int32)(unsafe.Add(a, uint32(o)))
	r = int32(uint32(q) >> (uint(P) % 32))
	if r != 0 {
		goto M
	}
	Q = O
N:
	R = 0
	if r != 0 {
		goto O
	}
	s = q
P:
	t = int32(uint32(s) >> 8)
	if t != 0 {
		goto Q
	}
	S = R
R:
	if t != 0 {
		goto S
	}
	u = s
T:
	v = int32(uint32(u) >> 4)
	if v != 0 {
		goto U
	}
	T = 0
V:
	if v != 0 {
		goto W
	}
	w = u
X:
	x = int32(uint32(w) >> 2)
	if x != 0 {
		goto Y
	}
	U = 0
Z:
	if x != 0 {
		goto aa
	}
	V = w
ab:
	if g != 0 {
		goto ac
	}
	W = Q | base.B2i32(q != R) | S | T | U + base.B2i32(1 < uint32(V))
ad:
	X = (p^-1)&32 + K + W
	Y = 1
	Z = L - Y
	if Z != 0 {
		o = o + 4
		g = g - Y
		K = X
		L = Z
		N = p
		goto J
	}
	aa = X
	goto G
K:
	p = N
	goto L
M:
	Q = P
	goto N
O:
	s = r
	goto P
Q:
	S = 8
	goto R
S:
	u = t
	goto T
U:
	T = 4
	goto V
W:
	w = v
	goto X
Y:
	U = 2
	goto Z
aa:
	V = x
	goto ab
ac:
	W = O
	goto ad
H:
	ab = aa
	goto I
g:
	G = 0
	goto d
h:
	ae = ad
	goto i
j:
	A = z
	goto k
l:
	af = 8
	goto m
n:
	C = B
	goto o
p:
	ag = 4
	goto q
r:
	E = D
	goto s
t:
	ah = 2
	goto u
v:
	ai = F
	goto w
a:
	return 0
b:
	Fn15841(m, b, 8974637, 110)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn14339(m, k)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn15841(m, c, 8974637, 114)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	au = e
	goto E
c:
	k = d
	goto b
x:
	aF = 48
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aF)
	goto e
y:
	aH = 45
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aH)
	h = c + 1
	goto z
A:
	ap = b
	goto C
}
func Fn15066(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, v, e, w, x, k, y, z, A, B, l, C, n, D, E, f int32
	var F, G, H, I, g, J, h, o, K, c, L, p, q, N, O, i int32
	var P, Q, r, s, R, t, S, T, j, U, V, W, u, X, b int32
	d = 0
	v = m.G0
	e = v - 16
	m.G0 = e
	if l4 < d {
		goto d
	}
	if l2 != 0 {
		goto e
	}
	Fn14959(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn14960(m, 8986275, 776, 8792437)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	u = 0
	Fn14961(m, 6, 786690, u, u)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	b = d
b:
	m.G0 = e + 16
	return b
d:
	Fn14959(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn14960(m, 8986275, 769, 8792437)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 6, 221, k, k)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		b = d
		goto b
	}
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if z != 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(n)+36))
	if G == 0 {
		goto h
	}
	h = 0
	if l0 == h {
		c = h
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o == 0 {
		c = h
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = K
c:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(L)+56))
	if p != 0 {
		goto i
	}
j:
	Fn14959(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn14960(m, 8986275, 798, 8792437)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 6, 189, i, i)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	b = i
	goto b
f:
	Fn14959(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn14960(m, 8986275, 782, 8792437)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 6, 148, l, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	b = d
	goto b
g:
	Fn14959(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn14960(m, 8986275, 787, 8792437)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 6, 131, f, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	b = f
	goto b
h:
	Fn14959(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn14960(m, 8986275, 791, 8792437)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 6, 131, g, g)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	b = g
	goto b
k:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if c != 1 {
		goto l
	}
	r = 0
m:
	s = m.T0[p].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, Q, l1, e+12, r+l4, l3, l4)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if s == 0 {
		b = q
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if t < 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = t
	b = s
	goto b
i:
	q = 0
	if q < c {
		goto k
	}
	goto j
l:
	r = c
	goto m
n:
	Fn14959(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn14960(m, 8986275, 807, 8792437)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 6, 189, j, j)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	b = j
	goto b
}
func Fn15428(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, c, q, r, f, s, t, u, v, w, g, x, y, z, A, B int32
	var h, C, i, D, E, d, F, G, H, I, J, K, L, N, O, e int32
	var P, Q, R, j, S, T, U, k, V, W, X, Y, l, Z, aa, ab int32
	var ac, n, ad, o, ae, af, b int32
	p = m.G0
	c = p - 16
	m.G0 = c
	if l0 == 0 {
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if t&8 != 0 {
		goto d
	}
e:
	Fn14959(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn14960(m, 8985245, 386, 8419633)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 6, 150, g, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	b = -2
b:
	m.G0 = c + 16
	return b
c:
	Fn14959(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn14960(m, 8985245, 381, 8419633)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 6, 786690, f, f)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		b = -1
		goto b
	}
a:
	return 0
f:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = *(*int32)(unsafe.Add(a, uint32(y)+28))
	if z == 0 {
		goto g
	}
	i = -1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = Fn15646(m, D, l1, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if d == 0 {
		b = i
		goto b
	}
	G = Fn15630(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn15645(m, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if G <= 0 {
		b = i
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = Fn15458(m, K, N, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	if e == 0 {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = Fn15592(m, l1, T, c+12, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn15461(m, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if k == 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+28))
	n = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, aa, k)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if n <= 0 {
		b = n
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = o + 1
	if base.B2i32(0 < o) == 0 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	Fn15598(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = l1
	b = 1
	goto b
d:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if u != 0 {
		goto f
	}
	goto e
g:
	Fn14959(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn14960(m, 8985245, 391, 8419633)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 6, 150, h, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	b = -2
	goto b
h:
	Fn14959(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn14960(m, 8985245, 419, 8419633)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 6, 199, j, j)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	b = -1
	goto b
i:
	Fn14959(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn14960(m, 8985245, 429, 8419633)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 6, 786691, l, l)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	b = -1
	goto b
j:
	b = -1
	goto b
}
func Fn15509(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, s, t, u, i, v, j, w, c, b, x, y, z, k, A, B int32
	var l, C, D, E, F, h, G, n, g, H, I, J, K, L, N, O int32
	var P, Q, o, R, S, T, U, V, W, X, p, d, e, Y, Z, aa int32
	var ab, q, ac, r int32
	f = Fn14131(m, 23328664)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	j = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	b = Fn14131(m, 23439756)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l1 <= 0 {
		goto e
	}
	l = l1
f:
	C = Fn14032(m, B, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto g
	}
	n = 0
	g = Fn15838(m, 8, 8985468, 53)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if g == 0 {
		goto h
	}
	I = Fn16293(m, l2, g, 8, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I <= 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn14085(m, K, g, 8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn14092(m, b, 23439756, c+12)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto j
	}
	Fn14126(m, b, 23439756)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = Fn16067(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = Fn14173(m, f, T, 16, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		q = 1
		goto k
	}
	p = 0
l:
	d = p
	e = 0
b:
	Fn15841(m, e, 8985468, 76)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn14126(m, d, 23439756)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn14084(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	q = 0
k:
	m.G0 = c + 16
	if q != 0 {
		goto m
	}
	Fn14172(m, f)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	r = 0
n:
	return r
a:
	return 0
c:
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14960(m, 8985468, 97, 8419465)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 13, 524299, i, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return 0
d:
	Fn14959(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn14960(m, 8985468, 39, 8419609)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 13, 524301, k, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	p = j
	goto l
e:
	l = 2048
	goto f
g:
	Fn14959(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn14960(m, 8985468, 45, 8419609)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 13, 524301, h, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = b
	e = h
	goto b
h:
	d = b
	e = n
	goto b
i:
	d = b
	e = g
	goto b
j:
	Fn14959(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn14960(m, 8985468, 65, 8419609)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	o = 0
	Fn14961(m, 13, 524301, o, o)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = b
	e = n
	goto b
m:
	r = f
	goto n
}
func Fn15659(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var k, l, c, n, b, o, p, q, r, s, d, t, u, e, v, w int32
	var x, y, z, A, B, f, C, D, E, g, F, G, H, I, h, J int32
	var K, L, N, O, i, P, Q, j, R int32
	if l3 != 15 {
		goto f
	}
	if l1 == -1 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto c
	}
	if b&2048 != 0 {
		goto g
	}
h:
	if b&49648 != 0 {
		goto i
	}
j:
	if b&1536 != 0 {
		goto k
	}
l:
	if b&6 != 0 {
		goto m
	}
n:
	if b&12288 == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if s == 0 {
		goto c
	}
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto o
	}
	w = Fn15611(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn15464(m, d, w)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto d
	}
	Fn14959(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn14960(m, 8987182, 1196, 8995661)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 6, 148, f, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return -1
f:
	Fn14959(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn14960(m, 8987182, 1183, 8995661)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 0
	Fn14961(m, 6, 147, c, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return -2
	}
a:
	return 0
d:
	if l2 == -1 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if G&l2 != 0 {
		goto e
	}
	Fn14959(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn14960(m, 8987182, 1207, 8995661)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 6, 148, h, h)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return -1
c:
	Fn14959(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn14960(m, 8987182, 1202, 8995661)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 6, 147, g, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return -2
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o != 0 {
		goto b
	}
	goto h
i:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if p != 0 {
		goto b
	}
	goto j
k:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if q != 0 {
		goto b
	}
	goto l
m:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if r != 0 {
		goto b
	}
	goto n
o:
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14960(m, 8987182, 1191, 8995661)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 6, 147, e, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return -2
e:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn15841(m, K, 8987182, 1237)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn15841(m, N, 8987182, 1238)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 0
	if l4 == 0 {
		goto p
	}
	i = Fn15855(m, l4, l5, 8987182, 1220)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = i
	if i == 0 {
		return 0
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l5
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	j = 1
	R = Q | j
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(R)
	return j
}
func Fn15842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, r, s, g, f, t, u, v, h, w, x, i, y, z, j, A int32
	var B, k, l, C, D, E, n, F, G, o, H, d, I, p, J, q int32
	var c, b, K int32
	e = 0
	r = m.G0
	m.G0 = r - 32
	s = m.G0
	if s < e {
		goto i
	}
	if l0 == 0 {
		goto j
	}
	if l2 == 0 {
		goto k
	}
	if uint32(l2) < uint32(l1) {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, _consts[150]))
	if k != 10107 {
		goto m
	}
	D = int32(*(*uint8)(unsafe.Add(a, _consts[151])))
	if D == 0 {
		goto n
	}
o:
	n = Fn27977(m, l2)
	a = m.M
	if n != 0 {
		d = n
		goto d
	}
p:
	if l3 != 0 {
		goto e
	}
	if l4 != 0 {
		goto e
	}
	b = 0
b:
	K = m.G0
	m.G0 = K + 32
	return b
i:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = c
	goto b
j:
	g = *(*int32)(unsafe.Add(a, _consts[150]))
	if g != 10107 {
		goto q
	}
	if l2 == 0 {
		c = e
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(a, _consts[151])))
	if u == 0 {
		goto r
	}
s:
	h = Fn27977(m, l2)
	a = m.M
	if h != 0 {
		c = h
		goto c
	}
t:
	if l3 != 0 {
		goto f
	}
	if l4 != 0 {
		goto f
	}
	b = 0
	goto b
q:
	f = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, l2, l3, l4)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if l2 == 0 {
		c = f
		goto c
	}
	if f == 0 {
		goto t
	}
	c = f
	goto c
a:
	return 0
r:
	v = 1
	*(*uint8)(unsafe.Add(a, _consts[151])) = uint8(v)
	goto s
f:
	Fn14959(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn14960(m, l3, l4, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 15, 786688, i, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	b = 0
	goto b
g:
	Fn27978(m, l0)
	a = m.M
	c = q
	goto c
k:
	if l1 != 0 {
		goto u
	}
v:
	j = *(*int32)(unsafe.Add(a, _consts[152]))
	if j == 10109 {
		q = e
		goto g
	}
	m.T0[j].(func(*base.Module, int32, int32, int32))(m, l0, l3, l4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	b = 0
	goto b
u:
	Fn15844(m, l0, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto v
l:
	Fn15844(m, l0+l2, l1-l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	b = l0
	goto b
d:
	if l1 != 0 {
		goto w
	}
x:
	if l1 != 0 {
		goto y
	}
h:
	p = *(*int32)(unsafe.Add(a, _consts[152]))
	if p == 10109 {
		q = d
		goto g
	}
	m.T0[p].(func(*base.Module, int32, int32, int32))(m, l0, l3, l4)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	b = d
	goto b
m:
	l = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, l2, l3, l4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if l == 0 {
		goto p
	}
	d = l
	goto d
n:
	E = 1
	*(*uint8)(unsafe.Add(a, _consts[151])) = uint8(E)
	goto o
e:
	Fn14959(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn14960(m, l3, l4, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = 0
	Fn14961(m, 15, 786688, o, o)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	b = 0
	goto b
w:
	base.MemoryCopy(m, d, l0, l1)
	goto x
y:
	Fn15844(m, l0, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn15922(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ar, as, C, at, D, au, av, E, aw, ax, ay, az, aA, F, aB, G int32
	var e, f, g, aC, H, aD, h, c, I, J, K, i, L, N, j, k int32
	var O, P, l, n, Q, o, p, R, q, r, S, T, U, V, W, X int32
	var Y, Z, aE, s, aa, ab, t, ac, u, v, ad, w, x, ae, y, z int32
	var af, ag, A, aF, ah, ai, aj, d, B, b, ak, aG, al, aH, aI, am int32
	var aJ, aK, an, aL, aM, ao, aN, aO, aP, ap, aQ, aR, aS, aT, aq, aU int32
	if l0 == 0 {
		goto e
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = D
	if l1 == D {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ax != 2 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.B2i32(ay != 0) == 0 {
		goto b
	}
	Fn14959(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn14960(m, 8977195, 1127, 9074506)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	F = 0
	Fn14961(m, 15, 129, F, F)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	return 0
e:
	Fn14959(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn14960(m, 8977195, 1118, 9074506)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	C = 0
	Fn14961(m, 15, 786690, C, C)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		return 0
	}
a:
	return 0
f:
	Fn14959(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn14960(m, 8977195, 1123, 9074506)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	E = 0
	Fn14961(m, 15, 786690, E, E)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	return 0
b:
	G = 1
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = f - G
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aC&4 != 0 {
		goto g
	}
	if f == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(aE+g<<2)))
	aa = 0
	ab = 16
	t = int32(uint32(s) >> (uint(ab) % 32))
	if t != 0 {
		goto i
	}
	ac = aa
j:
	if t != 0 {
		goto k
	}
	u = s
l:
	v = int32(uint32(u) >> 8)
	if v != 0 {
		goto m
	}
	ad = 0
n:
	if v != 0 {
		goto o
	}
	w = u
p:
	x = int32(uint32(w) >> 4)
	if x != 0 {
		goto q
	}
	ae = 0
r:
	if x != 0 {
		goto s
	}
	y = w
t:
	z = int32(uint32(y) >> 2)
	if z != 0 {
		goto u
	}
	af = 0
v:
	if z != 0 {
		goto w
	}
	ag = y
x:
	A = g<<5 | base.B2i32(s != aa) | ac | ad | ae | af + base.B2i32(1 < uint32(ag))
c:
	aF = base.I32_div_s(A+7, int32(8))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = 1
	aj = aF + base.B2i32(ah == ai)
	if uint32(aj) <= uint32(ai) {
		goto y
	}
	d = aj
z:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if B == 0 {
		goto A
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(d) <= uint32(b) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	Fn14959(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn14960(m, 8977195, 1166, 9074506)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aq = 0
	Fn14961(m, 15, 116, aq, aq)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	return 0
g:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < H {
		goto C
	}
	Y = e
D:
	if f != 0 {
		goto E
	}
	Z = 0
F:
	A = Z
	goto c
C:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = aD
	c = g
	I = e
	J = H
	K = e
G:
	if c != 0 {
		goto H
	}
	i = -1
I:
	L = 0
	N = 16
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	k = int32(uint32(j) >> (uint(N) % 32))
	if k != 0 {
		goto J
	}
	O = L
K:
	P = 0
	if k != 0 {
		goto L
	}
	l = j
M:
	n = int32(uint32(l) >> 8)
	if n != 0 {
		goto N
	}
	Q = P
O:
	if n != 0 {
		goto P
	}
	o = l
Q:
	p = int32(uint32(o) >> 4)
	if p != 0 {
		goto R
	}
	R = 0
S:
	if p != 0 {
		goto T
	}
	q = o
U:
	r = int32(uint32(q) >> 2)
	if r != 0 {
		goto V
	}
	S = 0
W:
	if r != 0 {
		goto X
	}
	T = q
Y:
	if c != 0 {
		goto Z
	}
	U = O | base.B2i32(j != P) | Q | R | S + base.B2i32(1 < uint32(T))
aa:
	V = (i^-1)&32 + I + U
	W = 1
	X = J - W
	if X != 0 {
		h = h + 4
		c = c - W
		I = V
		J = X
		K = i
		goto G
	}
	Y = V
	goto D
H:
	i = K
	goto I
J:
	O = N
	goto K
L:
	l = k
	goto M
N:
	Q = 8
	goto O
P:
	o = n
	goto Q
R:
	R = 4
	goto S
T:
	q = p
	goto U
V:
	S = 2
	goto W
X:
	T = r
	goto Y
Z:
	U = L
	goto aa
E:
	Z = Y
	goto F
h:
	A = 0
	goto c
i:
	ac = ab
	goto j
k:
	u = t
	goto l
m:
	ad = 8
	goto n
o:
	w = v
	goto p
q:
	ae = 4
	goto r
s:
	y = x
	goto t
u:
	af = 2
	goto v
w:
	ag = z
	goto x
y:
	d = G
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	return 1
B:
	switch ah - 1 {
	case 0:
		goto ab
	case 1:
		goto ac
	default:
	}
	Fn14959(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn14960(m, 8977195, 1159, 9074506)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	ap = 0
	Fn14961(m, 15, 129, ap, ap)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	return 0
d:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aR
	return 1
ab:
	if b < 0 {
		goto ad
	}
	aK = Fn14352(m, l1, B, b, 1, 0)
	a = m.M
	an = aK
ae:
	if 0 <= an {
		goto d
	}
	Fn14959(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn14960(m, 8977195, 1154, 9074506)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	ao = 0
	Fn14961(m, 15, 127, ao, ao)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	return 0
ac:
	if b < 0 {
		goto af
	}
	ak = 1
	aG = Fn14352(m, l1, B, b, ak, ak)
	a = m.M
	al = aG
ag:
	if 0 <= al {
		goto d
	}
	Fn14959(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn14960(m, 8977195, 1148, 9074506)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	am = 0
	Fn14961(m, 15, 127, am, am)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	return 0
af:
	al = -1
	goto ag
ad:
	an = -1
	goto ae
}
func Fn16317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, q, b, r, s, t, u, v, e, w, f, x, y, z, A, B int32
	var g, h, C, D, i, E, F, G, j, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, k, V, l, n, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, o, c, ag, p int32
	d = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = Fn16077(m, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 912 {
		goto e
	}
	f = Fn16361(m, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	y = Fn16362(m, f, b+12, b+16, b+20, b+28)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto f
	}
g:
	Fn14959(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn14960(m, 8982197, 558, 8415889)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 4, 149, j, j)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	c = -1
c:
	Fn16346(m, f)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	p = c
h:
	m.G0 = b + 32
	return p
a:
	return 0
e:
	Fn14959(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn14960(m, 8982197, 551, 8415889)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 4, 155, e, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	p = -1
	goto h
d:
	n = -1
	W = Fn16395(m, l, 6)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W <= 0 {
		c = n
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aa = Fn16400(m, Y, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa <= 0 {
		c = n
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ae = Fn16398(m, ac, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae <= 0 {
		goto i
	}
	o = 1
j:
	c = o
	goto c
k:
	if l3 != 0 {
		goto l
	}
	N = Fn15656(m, l1, b+28)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N <= 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(b)+28))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if Q == S {
		l = l1
		goto d
	}
	Fn14959(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn14960(m, 8982197, 571, 8415889)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 4, 158, k, k)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if A < 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if B == 1 {
		goto k
	}
	g = 139
	h = 604
n:
	Fn14959(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn14960(m, 8982197, h, 8699498)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 4, g, i, i)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto g
m:
	g = 150
	h = 596
	goto n
l:
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = Fn15479(m, l0, b+24, I, l3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	l = L
	goto d
i:
	o = -1
	goto j
}
func Fn16596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, c, i, p, j, q, r, e, s, t, u, k, v, w, x, y int32
	var z, f, A, B, C, l, D, E, F, G, H, g, I, J, K, n int32
	var L, N, O, P, Q, h, R, S, T, o, U, V, W, X, b int32
	d = m.G0
	c = d + -64
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i != 0 {
		goto c
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if j != 0 {
		goto e
	}
f:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if r != 0 {
		goto g
	}
h:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if z != 0 {
		goto i
	}
j:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if H != 0 {
		goto k
	}
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if Q != 0 {
		goto m
	}
n:
	b = 1
b:
	m.G0 = c - -64
	return b
c:
	Fn16582(m, l2, i, l3)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		goto d
	}
a:
	return 0
e:
	Fn16583(m, l2, 8523729, j, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l3
	e = 0
	s = Fn14268(m, l2, 9297379, d+-16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s <= 0 {
		b = e
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u != 0 {
		goto o
	}
	k = 9106000
p:
	v = Fn14245(m, l2, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v <= 0 {
		b = e
		goto b
	}
	x = Fn14245(m, l2, 9355080)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x <= 0 {
		b = e
		goto b
	}
	goto h
o:
	k = 9102907
	goto p
i:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l3
	f = 0
	A = Fn14268(m, l2, 9295666, d+-32)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A <= 0 {
		b = f
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if C != 0 {
		goto q
	}
	l = 9106000
r:
	D = Fn14245(m, l2, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D <= 0 {
		b = f
		goto b
	}
	F = Fn14245(m, l2, 9355080)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F <= 0 {
		b = f
		goto b
	}
	goto j
q:
	l = 9102907
	goto r
k:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	g = 0
	I = Fn14268(m, l2, 9295708, d+-48)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I <= 0 {
		b = g
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if K != 0 {
		goto s
	}
	n = 9106000
t:
	L = Fn14245(m, l2, n)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L <= 0 {
		b = g
		goto b
	}
	O = Fn14245(m, l2, 9355080)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O <= 0 {
		b = g
		goto b
	}
	goto l
s:
	n = 9102907
	goto t
m:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(c))) = l3
	h = 0
	R = Fn14268(m, l2, 9295602, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R <= 0 {
		b = h
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if T != 0 {
		goto u
	}
	o = 9106000
v:
	U = Fn14245(m, l2, o)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U <= 0 {
		b = h
		goto b
	}
	W = Fn14245(m, l2, 9355080)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W <= 0 {
		b = h
		goto b
	}
	goto n
u:
	o = 9102907
	goto v
}
func Fn16632(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, b, t, u, v, k, w, l, n, f, d, g, x, y, z, e int32
	var A, B, h, C, D, E, F, G, H, i, I, J, K, L, N, O int32
	var j, P, Q, R, S, o, p, q, T, r, U, V, c int32
	_, _, _, _, _ = t, D, J, Q, U
	s = m.G0
	b = s - 80
	m.G0 = b
	if l1 == 0 {
		c = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l2
	t = Fn14268(m, l0, 9337070, b - -64)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch v {
	case 0:
		goto e
	case 1:
		goto f
	default:
		c = 0
	}
b:
	m.G0 = b + 80
	return c
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b))) = l2 + 2
	U = Fn14268(m, l0, 9304461, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	c = 1
	goto b
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	l = w
h:
	if l <= 0 {
		c = 1
		goto b
	}
	n = l2 + 2
	f = 0
i:
	d = 0
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if g == d {
		e = d
		goto c
	}
	if f < 0 {
		e = d
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if x <= f {
		e = d
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y+f<<2)))
	e = z
c:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	switch A {
	case 0:
		goto j
	case 1:
		goto k
	default:
		c = d
		goto b
	}
g:
	l = -1
	goto h
l:
	c = o
	goto b
d:
	o = 1
	p = f + o
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if q == 0 {
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	r = T
n:
	if p < r {
		f = p
		goto i
	}
	goto l
k:
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	i = Fn16791(m, 0, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if i == 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n
	J = Fn14268(m, l0, 9225402, b+48)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn15841(m, i, 8985825, 89)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	j = Fn16791(m, 0, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if j == 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	Q = Fn14268(m, l0, 9313814, b+32)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn15841(m, j, 8985825, 93)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto d
j:
	B = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = Fn16791(m, 0, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if h == 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	D = Fn14268(m, l0, 9308076, b+16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn15841(m, h, 8985825, 83)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto d
m:
	r = -1
	goto n
}
func Fn16663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, n, b, o, i, d, f, p, q, g, r, s, t, c, u, v int32
	var w, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int32
	var N, O, P, Q, R, S, T, U, V, W, j, k, X, l, e int32
	_, _, _, _, _, _, _, _, _ = v, y, A, C, E, I, L, R, T
	h = 0
	n = m.G0
	b = n - 96
	m.G0 = b
	if l1 == h {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = o
e:
	if i <= 0 {
		e = 1
		goto b
	}
	d = l3 + 4
	f = h
f:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l3
	p = Fn14268(m, l2, 9336807, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p <= 0 {
		goto g
	}
	g = 0
	if l1 == g {
		c = g
		goto c
	}
	if f < 0 {
		c = g
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r <= f {
		c = g
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s+f<<2)))
	c = t
c:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if u != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	C = Fn14268(m, l2, 9329629, b+48)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	E = Fn14268(m, l2, 9296424, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn14099(m, l2, c+4)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G <= 0 {
		goto j
	}
	I = Fn14245(m, l2, 9355080)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if K != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	T = Fn14268(m, l2, 9329654, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
l:
	V = Fn14245(m, l2, 9355080)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V <= 0 {
		e = 0
		goto b
	}
	j = 1
	k = f + j
	if l1 == 0 {
		goto m
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = X
n:
	if k < l {
		f = k
		goto f
	}
	e = j
b:
	m.G0 = b + 96
	return e
d:
	i = -1
	goto e
a:
	return 0
g:
	e = 0
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	v = Fn14268(m, l2, 9336943, b - -64)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = Fn16809(m, l2, x, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn14245(m, l2, 9355080)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto i
j:
	e = 0
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	L = Fn14268(m, l2, 9297397, b+16)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+20))
	P = Fn16634(m, l2, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P <= 0 {
		goto o
	}
	R = Fn14245(m, l2, 9355080)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto l
o:
	e = 0
	goto b
m:
	l = -1
	goto n
}
func Fn16750(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, K, j, b, L, e, k, N, O, P, d, q, r, s, t, u int32
	var v, w, Q, x, y, R, z, A, S, B, C, T, U, D, c, V int32
	var W, l, X, Y, f, g, h, Z, aa, E, ab, ac, i, n, ad, ae int32
	var af, o, ag, ah, F, ai, G, H, aj, ak, al, I, am, an, J, ao int32
	var ap int32
	_, _ = ag, ak
	p = 0
	if l2 == p {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = K
j:
	b = Fn16445(m, j)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if b != 0 {
		goto k
	}
l:
	if b != 0 {
		goto m
	}
	Fn14959(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn14960(m, 8979824, 310, 8473120)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	J = 0
	Fn14961(m, 34, 524303, J, J)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	return 0
g:
	Fn16460(m, b, 301)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	return 0
i:
	j = -1
	goto j
a:
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10632
	goto l
m:
	if 0 < j {
		goto n
	}
o:
	return b
n:
	e = p
p:
	k = 0
	if l2 == k {
		d = k
		goto d
	}
	if e < 0 {
		d = k
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	if N <= e {
		d = k
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O+e<<2)))
	d = P
d:
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = 8596938
	s = Fn27955(m, r)
	a = m.M
	t = Fn27958(m, q, r, s)
	a = m.M
	if t != 0 {
		goto q
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(q+s))))
	v = base.B2i32(u != 46) & base.B2i32(u != 0)
r:
	if v != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if w == 0 {
		goto e
	}
	Q = Fn27948(m, w, 8400684)
	a = m.M
	if Q != 0 {
		goto e
	}
	x = 127
	y = 346
	if l1 == 0 {
		goto s
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if R&1 != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if z == 0 {
		goto t
	}
	A = Fn16846(m, z, 85, -1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if A < 0 {
		goto b
	}
	B = 126
	C = 354
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)+56))
	D = Fn16883(m, U, A)
	a = m.M
	if D == 0 {
		goto u
	}
	c = Fn16688(m, D)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if c == 0 {
		goto v
	}
	if c == 0 {
		goto w
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	l = W
x:
	X = Fn16449(m, b, l)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto y
	}
	f = c
	g = 524303
	h = 360
c:
	Fn14959(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn14960(m, 8979824, h, 8596608)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	E = 0
	Fn14961(m, 34, g, E, E)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn16448(m, f)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto g
b:
	I = e + 1
	if I != j {
		e = I
		goto p
	}
	goto o
e:
	G = 0
	H = Fn16749(m, G, l1, d, G)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if H == 0 {
		goto g
	}
	ak = Fn16457(m, b, H)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
q:
	v = t
	goto r
y:
	if 0 < l {
		goto z
	}
h:
	Fn16448(m, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
s:
	f = 0
	g = x
	h = y
	goto c
t:
	f = 0
	g = x
	h = y
	goto c
u:
	f = 0
	g = B
	h = C
	goto c
v:
	f = 0
	g = B
	h = C
	goto c
w:
	l = -1
	goto x
z:
	i = 0
A:
	n = 0
	if c == n {
		o = n
		goto f
	}
	if i < 0 {
		o = n
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if ad <= i {
		o = n
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae+i<<2)))
	o = af
f:
	ag = Fn16457(m, b, o)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	F = i + 1
	if l != F {
		i = F
		goto A
	}
	goto h
	goto h
}
func Fn16806(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, C, e, q, r, D, g, s, l, E, F, t, d, u, G, h int32
	var n, H, I, v, f, w, J, i, x, o, K, y, L, z, A, j int32
	var N, k, B, p, O, c int32
	b = 0
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	e = l1
	q = b
	r = C
f:
	if base.B2i32(uint32(base.I32_extend8_s(r)-48) < 10) == 0 {
		c = b
		goto a
	}
	D = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	g = D + q*10 - 48
	if 255 < uint32(g) {
		c = b
		goto a
	}
	s = e + 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if l == 0 {
		goto b
	}
	if l == 46 {
		goto b
	}
	if g != 0 {
		e = s
		q = g
		r = l
		goto f
	}
	c = b
a:
	return c
g:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(g)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	if E != 46 {
		c = b
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	t = 0
	d = e + 4
	u = F
h:
	if base.B2i32(uint32(base.I32_extend8_s(u)-48) < 10) == 0 {
		c = b
		goto a
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(d-2))))
	h = G + t*10 - 48
	if 255 < uint32(h) {
		c = b
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d-1))))
	if n == 0 {
		goto c
	}
	if n == 46 {
		goto c
	}
	if h != 0 {
		t = h
		d = d + 1
		u = n
		goto h
	}
	c = b
	goto a
b:
	goto g
i:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(h)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d-1))))
	if H != 46 {
		c = b
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	v = 0
	f = d
	w = I
j:
	if base.B2i32(uint32(base.I32_extend8_s(w)-48) < 10) == 0 {
		c = b
		goto a
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	i = J + v*10 - 48
	if 255 < uint32(i) {
		c = b
		goto a
	}
	x = f + 1
	o = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if o == 0 {
		goto d
	}
	if o == 46 {
		goto d
	}
	if i != 0 {
		v = i
		f = x
		w = o
		goto j
	}
	c = b
	goto a
c:
	goto i
k:
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(i)
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	if K != 46 {
		c = b
		goto a
	}
	y = f + 2
	L = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	z = 0
	A = L
	j = y
l:
	if base.B2i32(uint32(base.I32_extend8_s(A)-48) < 10) == 0 {
		c = b
		goto a
	}
	N = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	k = N + z*10 - 48
	if 255 < uint32(k) {
		c = b
		goto a
	}
	B = j + 1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if p == 0 {
		goto e
	}
	if p == 46 {
		goto e
	}
	if k != 0 {
		z = k
		A = p
		j = B
		goto l
	}
	c = b
	goto a
d:
	goto k
m:
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(k)
	O = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	c = base.B2i32(O == 0)
	goto a
e:
	goto m
}
func Fn17536(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, i, t, u, v, w, x, j, y, z, A, B, k, C, l int32
	var D, E, F, G, d, H, n, I, J, K, L, e, N, o, p, O int32
	var P, q, Q, r, R, S, f, T, U, V, g, W, X, Y, h, Z int32
	var c int32
	s = m.G0
	b = s - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i != 0 {
		goto e
	}
f:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j != 0 {
		goto g
	}
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l == 0 {
		goto c
	}
	D = Fn15912(m, l, l0+84)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto c
	}
	Fn14959(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn14960(m, 8979176, 634, 8529328)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 57, 103, d, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = d
b:
	m.G0 = b + 16
	return c
i:
	Fn14959(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn14960(m, 8979176, 626, 8529328)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 57, 103, h, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	c = h
	goto b
j:
	Fn14959(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn14960(m, 8979176, 616, 8529328)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 57, 103, g, g)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = g
	goto b
e:
	t = Fn15912(m, i, b+12)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto j
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = v&254 | base.B2i32(w != 0)
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(x)
	goto f
a:
	return 0
g:
	y = Fn15912(m, j, b+8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto i
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if B != 0 {
		goto k
	}
	k = 0
l:
	C = A&127 | k
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(C)
	goto h
k:
	k = -128
	goto l
c:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if n == 0 {
		goto d
	}
	I = Fn15912(m, n, l0+96)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto d
	}
	Fn14959(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn14960(m, 8979176, 641, 8529328)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 57, 103, e, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	c = e
	goto b
d:
	o = 1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if p == 0 {
		c = o
		goto b
	}
	O = Fn15912(m, p, b+4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto m
	}
	r = 650
n:
	Fn14959(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn14960(m, 8979176, r, 8529328)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 57, 103, f, f)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	c = f
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = q
	c = o
	goto b
m:
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(q) <= uint32(Q-1) {
		goto o
	}
	r = 654
	goto n
}
func Fn17638(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, aw, b, h, O, P, Q, R, u, J, S, v, w, l, T, ax int32
	var U, n, V, e, ay, f, x, W, X, Y, Z, y, K, aa, z, A int32
	var o, ab, az, ac, p, ad, aA, aB, aC, aD, aE, ae, aF, aG, af, g int32
	var B, ag, ah, ai, aj, C, L, ak, D, E, q, al, aH, am, r, an int32
	var F, i, ao, ap, aq, ar, G, N, as, H, I, s, at, aI, au, t int32
	var av, aJ, aK, aL, aM, d int32
	var j, k int64
	_, _, _, _ = ay, aC, aJ, aK
	c = 0
	aw = m.G0
	b = aw - 96
	m.G0 = b
	if l0 == c {
		d = c
		goto a
	}
	if l1 != 48 {
		d = c
		goto a
	}
	h = 48
	O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = P + 384
	if uint32(Q) < uint32(P) {
		goto g
	}
	R = O
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = R + 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if u != 0 {
		goto i
	}
	w = l2
	l = h
j:
	T = int32(uint32(l) >> 6)
	if T != 0 {
		goto k
	}
	U = w
	n = l
l:
	if n == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = n
	if n == 0 {
		goto c
	}
	base.MemoryCopy(m, l0+24, U, n)
c:
	V = 1
m:
	if V == 0 {
		d = c
		goto a
	}
	e = l0 + 92
	ay = Fn17519(m, e, l2, 48)
	a = m.M
	j = 3906369333256140342
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	f = 48
	x = b + f
	W = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Y = X + 384
	if uint32(Y) < uint32(X) {
		goto n
	}
	Z = W
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Z + 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if y != 0 {
		goto p
	}
	A = x
	o = f
q:
	ab = int32(uint32(o) >> 6)
	if ab != 0 {
		goto r
	}
	ac = A
	p = o
s:
	if p == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = p
	if p == 0 {
		goto d
	}
	base.MemoryCopy(m, l0+24, ac, p)
d:
	ad = 1
t:
	if ad == 0 {
		d = c
		goto a
	}
	aA = Fn17628(m, b+32, l0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	if aA == 0 {
		d = c
		goto a
	}
	aC = Fn17519(m, e, b+48, 40)
	a = m.M
	aD = Fn17522(m, b, e)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	if aD == 0 {
		d = c
		goto a
	}
	base.MemoryFill(m, l0+16, int32(0), int32(76))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1167088121787636991
	base.MemoryFill(m, l0+112, int32(0), int32(76))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1009589776
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(e))) = -1167088121787636991
	ae = 48
	aF = Fn17625(m, l0, l2, ae)
	a = m.M
	if aF == 0 {
		goto u
	}
	aG = Fn17523(m, l0+92, l2, ae)
	a = m.M
	af = aG
v:
	if af <= 0 {
		d = c
		goto a
	}
	k = 6655295901103053916
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	g = 48
	B = b + g
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ai = ah + 384
	if uint32(ai) < uint32(ah) {
		goto w
	}
	aj = ag
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ai
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aj + 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if C != 0 {
		goto y
	}
	E = B
	q = g
z:
	al = int32(uint32(q) >> 6)
	if al != 0 {
		goto A
	}
	am = E
	r = q
B:
	if r == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = r
	if r == 0 {
		goto e
	}
	base.MemoryCopy(m, l0+24, am, r)
e:
	an = 1
C:
	if an == 0 {
		d = c
		goto a
	}
	F = b + 32
	i = 16
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aq = ap + 128
	if uint32(aq) < uint32(ap) {
		goto D
	}
	ar = ao
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ar + 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if G != 0 {
		goto F
	}
	I = F
	s = i
G:
	at = int32(uint32(s) >> 6)
	if at != 0 {
		goto H
	}
	au = I
	t = s
I:
	if t == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = t
	if t == 0 {
		goto f
	}
	base.MemoryCopy(m, l0+24, au, t)
f:
	av = 1
J:
	if av == 0 {
		d = c
		goto a
	}
	aJ = Fn17519(m, e, b+48, 40)
	a = m.M
	aK = Fn17519(m, e, b, 20)
	a = m.M
	Fn15844(m, b+32, 16)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	Fn15844(m, b, 20)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	d = 1
a:
	m.G0 = b + 96
	return d
g:
	R = O + 1
	goto h
k:
	Fn17626(m, l0, w, T)
	a = m.M
	U = w + l&-64
	n = l & 63
	goto l
K:
	base.MemoryCopy(m, S, l2, h)
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = ax + h
	V = 1
	goto m
i:
	J = l0 + 24
	S = J + u
	if uint32(h+u|h) < 64 {
		goto K
	}
	v = 64 - u
	if v != 0 {
		goto L
	}
M:
	Fn17626(m, l0, J, 1)
	a = m.M
	base.MemoryFill(m, J, int32(0), int32(68))
	w = l2 + v
	l = h - v
	goto j
L:
	base.MemoryCopy(m, S, l2, v)
	goto M
n:
	Z = W + 1
	goto o
r:
	Fn17626(m, l0, A, ab)
	a = m.M
	ac = A + o&-64
	p = o & 63
	goto s
N:
	base.MemoryCopy(m, aa, x, f)
	az = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = az + f
	ad = 1
	goto t
p:
	K = l0 + 24
	aa = K + y
	if uint32(f+y|f) < 64 {
		goto N
	}
	z = 64 - y
	if z != 0 {
		goto O
	}
P:
	Fn17626(m, l0, K, 1)
	a = m.M
	base.MemoryFill(m, K, int32(0), int32(68))
	A = x + z
	o = f - z
	goto q
O:
	base.MemoryCopy(m, aa, x, z)
	goto P
b:
	return 0
u:
	af = 0
	goto v
w:
	aj = ag + 1
	goto x
A:
	Fn17626(m, l0, E, al)
	a = m.M
	am = E + q&-64
	r = q & 63
	goto B
Q:
	base.MemoryCopy(m, ak, B, g)
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = aH + g
	an = 1
	goto C
y:
	L = l0 + 24
	ak = L + C
	if uint32(g+C|g) < 64 {
		goto Q
	}
	D = 64 - C
	if D != 0 {
		goto R
	}
S:
	Fn17626(m, l0, L, 1)
	a = m.M
	base.MemoryFill(m, L, int32(0), int32(68))
	E = B + D
	q = g - D
	goto z
R:
	base.MemoryCopy(m, ak, B, D)
	goto S
D:
	ar = ao + 1
	goto E
H:
	Fn17626(m, l0, I, at)
	a = m.M
	au = I + s&-64
	t = s & 63
	goto I
T:
	base.MemoryCopy(m, as, F, i)
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = aI + i
	av = 1
	goto J
F:
	N = l0 + 24
	as = N + G
	if uint32(i+G|i) < 64 {
		goto T
	}
	H = 64 - G
	if H != 0 {
		goto U
	}
V:
	Fn17626(m, l0, N, 1)
	a = m.M
	base.MemoryFill(m, N, int32(0), int32(68))
	I = F + H
	s = i - H
	goto G
U:
	base.MemoryCopy(m, as, F, H)
	goto V
}
func Fn17801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	var f, g, h, i, d, j, e, k, l, n, o, p, q, r, s, t int64
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J int64
	var K, L, N int64
	b = 0
	if l0 == b {
		c = b
	} else {
		if l2 == 0 {
			c = b
		} else {
			if l3 != 424 {
				c = b
			} else {
				f = *(*int64)(unsafe.Add(a, uint32(l2)))
				if f != 3564118898783765835 {
					c = b
				} else {
					g = *(*int64)(unsafe.Add(a, uint32(l2)+8))
					if g != base.I64_extend_i32_u(l1) {
						c = b
					} else {
						h = *(*int64)(unsafe.Add(a, uint32(l2)+16))
						i = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+372)))
						if h != i {
							c = b
						} else {
							d = *(*int64)(unsafe.Add(a, uint32(l2)+24))
							j = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+368)))
							if d != j {
								c = b
							} else {
								e = *(*int64)(unsafe.Add(a, uint32(l2)+32))
								if uint64(d) < uint64(e) {
									c = b
								} else {
									*(*uint32)(unsafe.Add(a, uint32(l0)+376)) = uint32(e)
									k = *(*int64)(unsafe.Add(a, uint32(l2)+40))
									l = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+380)))
									if k != l {
										c = b
									} else {
										n = *(*int64)(unsafe.Add(a, uint32(l2)+48))
										*(*uint32)(unsafe.Add(a, uint32(l0)+396)) = uint32(n)
										o = *(*int64)(unsafe.Add(a, uint32(l2)+56))
										*(*int64)(unsafe.Add(a, uint32(l0))) = o
										p = *(*int64)(unsafe.Add(a, uint32(l2)+64))
										*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
										q = *(*int64)(unsafe.Add(a, uint32(l2)+72))
										*(*int64)(unsafe.Add(a, uint32(l0)+16)) = q
										r = *(*int64)(unsafe.Add(a, uint32(l2)+80))
										*(*int64)(unsafe.Add(a, uint32(l0)+24)) = r
										s = *(*int64)(unsafe.Add(a, uint32(l2)+88))
										*(*int64)(unsafe.Add(a, uint32(l0)+32)) = s
										t = *(*int64)(unsafe.Add(a, uint32(l2)+96))
										*(*int64)(unsafe.Add(a, uint32(l0)+40)) = t
										u = *(*int64)(unsafe.Add(a, uint32(l2)+104))
										*(*int64)(unsafe.Add(a, uint32(l0)+48)) = u
										v = *(*int64)(unsafe.Add(a, uint32(l2)+112))
										*(*int64)(unsafe.Add(a, uint32(l0)+56)) = v
										w = *(*int64)(unsafe.Add(a, uint32(l2)+120))
										*(*int64)(unsafe.Add(a, uint32(l0)+64)) = w
										x = *(*int64)(unsafe.Add(a, uint32(l2)+128))
										*(*int64)(unsafe.Add(a, uint32(l0)+72)) = x
										y = *(*int64)(unsafe.Add(a, uint32(l2)+136))
										*(*int64)(unsafe.Add(a, uint32(l0)+80)) = y
										z = *(*int64)(unsafe.Add(a, uint32(l2)+144))
										*(*int64)(unsafe.Add(a, uint32(l0)+88)) = z
										A = *(*int64)(unsafe.Add(a, uint32(l2)+152))
										*(*int64)(unsafe.Add(a, uint32(l0)+96)) = A
										B = *(*int64)(unsafe.Add(a, uint32(l2)+160))
										*(*int64)(unsafe.Add(a, uint32(l0)+104)) = B
										C = *(*int64)(unsafe.Add(a, uint32(l2)+168))
										*(*int64)(unsafe.Add(a, uint32(l0)+112)) = C
										D = *(*int64)(unsafe.Add(a, uint32(l2)+176))
										*(*int64)(unsafe.Add(a, uint32(l0)+120)) = D
										E = *(*int64)(unsafe.Add(a, uint32(l2)+184))
										*(*int64)(unsafe.Add(a, uint32(l0)+128)) = E
										F = *(*int64)(unsafe.Add(a, uint32(l2)+192))
										*(*int64)(unsafe.Add(a, uint32(l0)+136)) = F
										G = *(*int64)(unsafe.Add(a, uint32(l2)+200))
										*(*int64)(unsafe.Add(a, uint32(l0)+144)) = G
										H = *(*int64)(unsafe.Add(a, uint32(l2)+208))
										*(*int64)(unsafe.Add(a, uint32(l0)+152)) = H
										I = *(*int64)(unsafe.Add(a, uint32(l2)+216))
										*(*int64)(unsafe.Add(a, uint32(l0)+160)) = I
										J = *(*int64)(unsafe.Add(a, uint32(l2)+224))
										*(*int64)(unsafe.Add(a, uint32(l0)+168)) = J
										K = *(*int64)(unsafe.Add(a, uint32(l2)+232))
										*(*int64)(unsafe.Add(a, uint32(l0)+176)) = K
										L = *(*int64)(unsafe.Add(a, uint32(l2)+240))
										*(*int64)(unsafe.Add(a, uint32(l0)+184)) = L
										N = *(*int64)(unsafe.Add(a, uint32(l2)+248))
										*(*int64)(unsafe.Add(a, uint32(l0)+192)) = N
										base.MemoryCopy(m, l0+200, l2+256, int32(168))
										c = 1
									}
								}
							}
						}
					}
				}
			}
		}
	}
	return c
}
func Fn17924(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var K, b, c, e, p, L, N, O, q, d, f, g, r, s, P, h int32
	var i, t, u, v, Q, w, x, j, y, z, A, B, k, C, D, R int32
	var E, l, F, G, S, H, n, I, o, J, T int32
	var U, V, W, X int64
	K = m.G0
	b = K - 48
	m.G0 = b
	U = *(*int64)(unsafe.Add(a, uint32(l3)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	c = l0
	e = l4
a:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	L = p + 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(p)
	N = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, b, l5, l6)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N == 0 {
		goto c
	}
	q = 23647536
	d = 128
d:
	f = q
	g = 0
e:
	r = f + 2
	s = g + d<<1
	P = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	h = s
	i = g
f:
	t = c + h
	u = c + i
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	w = Q * P
	x = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(w)*5039)>>24))*62207 + w
	j = base.I32_extend16_s(x - 3329)
	y = 0
	if y < j {
		goto g
	}
	z = y
h:
	A = j>>15&x | z
	B = v - A
	k = base.I32_extend16_s(B)
	C = 0
	if C < k {
		goto i
	}
	D = C
j:
	R = int32(uint32(k)>>15)&(B+3329) | D
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(R)
	E = v + A
	l = base.I32_extend16_s(E - 3329)
	F = 0
	if F < l {
		goto k
	}
	G = F
l:
	S = int32(uint32(l)>>15)&E | G
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(S)
	H = 2
	n = h + H
	I = i + H
	if uint32(c+I) < uint32(c+s) {
		h = n
		i = I
		goto f
	}
	if n-2 < 510 {
		f = r
		g = n
		goto e
	}
	if 3 < uint32(d) {
		q = r
		d = int32(uint32(d) >> 1)
		goto d
	}
	o = 1
	if o < e {
		c = c + 512
		e = e - o
		goto a
	}
	J = o
m:
	Fn15844(m, b, 33)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		m.G0 = b + 48
		return J
	}
b:
	return 0
c:
	J = 0
	goto m
g:
	z = j
	goto h
i:
	D = k
	goto j
k:
	G = l
	goto l
}
func Fn18555(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, p, c, q, r, d, s, t, l, u, v, n, w, h, x, y int32
	var z, A, B, i, C, o, e, D, j, k, E, F, g, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, b int32
	f = 0
	p = m.G0
	c = p - 128
	m.G0 = c
	q = Fn18556(m, l0, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		b = f
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if d == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch v - 1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		b = f
	}
b:
	m.G0 = c + 128
	return b
a:
	return 0
d:
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14960(m, 8984167, 943, 8778059)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 57, 129, l, l)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	b = f
	goto b
f:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ab = Fn18557(m, d, T, U, V, W, X, Y, Z, aa, l1, l2)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	b = ab
	goto b
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(n)+4))
	h = w
h:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = Fn15111(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if e <= 0 {
		b = f
		goto b
	}
	if i != 0 {
		goto i
	}
	j = e
j:
	if i != 0 {
		goto k
	}
	k = 23680448
l:
	if o == 0 {
		goto m
	}
	g = Fn15015(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	H = Fn15022(m, g, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H <= 0 {
		goto c
	}
	J = Fn15025(m, g, c, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if 0 < J {
		goto n
	}
c:
	Fn15016(m, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	b = f
	goto b
g:
	h = 0
	goto h
i:
	j = B
	goto j
k:
	k = i
	goto l
m:
	E = Fn18543(m, h, d, 23680448, e, k, j, l1, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	b = E
	goto b
n:
	Fn15016(m, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn18557(m, d, o, C, A, z, y, x, c, e, c - -64, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		b = f
		goto b
	}
	Q = Fn18543(m, h, d, c - -64, e, k, j, l1, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn15844(m, c - -64, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	b = Q
	goto b
}
func Fn18706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var p, e, q, f, r, s, t, u, v, i, w, x, y, z, j, A int32
	var g, d, B, C, D, E, c, F, k, G, H, I, l, J, K, L int32
	var N, h, O, P, n, Q, R, S, T, U, V, W, X, o, Y, b int32
	p = m.G0
	e = p - 32
	m.G0 = e
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q == 1 {
		goto c
	}
	Fn14959(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn14960(m, 8980018, 675, 8789629)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	o = 0
	Fn14961(m, 57, 125, o, o)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	b = -2
b:
	m.G0 = e + 32
	return b
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l1 == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if uint32(s) < uint32(t) {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if x != l4 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = e + 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d))) = 8990353
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+76))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = Fn15371(m, B, D, 1, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if c != 0 {
		goto g
	}
h:
	l = 0
	Fn15372(m, l)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	b = l
	goto b
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l2))) = r
	b = 1
	goto b
e:
	Fn14959(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn14960(m, 8980018, 622, 8631011)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 57, 142, 8711399, i)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		b = i
		goto b
	}
a:
	return 0
f:
	Fn14959(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn14960(m, 8980018, 626, 8631011)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 57, 158, 8410293, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	b = j
	goto b
i:
	if g != 0 {
		goto j
	}
k:
	Fn14959(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn14960(m, 8980018, 153, 8406633)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 57, 220, h, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn15372(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	b = h
	goto b
g:
	k = 0
	G = Fn15376(m, c, e+12, k, k)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if 0 < G {
		goto i
	}
	Fn15372(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto h
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = Fn18704(m, l0, l1, n, c, n, Q, l3, g+9)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l2))) = U
	Fn15372(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	b = 1
	goto b
j:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if K&1 != 0 {
		goto l
	}
	goto k
m:
	Fn15372(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	b = 0
	goto b
}
func Fn18800(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, r, g, s, t, h, u, v, i, w, x, j, y, z, k int32
	var A, B, C, D, E, F, G, H, I, J, K, L, N, O, l, P int32
	var Q, n, R, S, T, o, U, V, W, f, X, Y, p, Z, aa, ab int32
	var q, c, d, ac, ad int32
	e = 0
	b = Fn15889(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		goto d
	}
	s = Fn15897(m, b, 8762804, g, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto d
	}
	c = 0
	d = e
c:
	Fn15947(m, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn15890(m, b)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		return d
	}
a:
	return 0
f:
	return 0
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h == 0 {
		goto g
	}
	u = Fn15897(m, b, 8494271, h, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		c = 0
		d = e
		goto c
	}
g:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j == 0 {
		goto b
	}
	y = Fn15897(m, b, 8808760, j, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if A == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if B == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if C == 0 {
		goto b
	}
	D = Fn15894(m, b, 8631466, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	G = Fn15894(m, b, 9004428, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	J = Fn15894(m, b, 8993355, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	N = Fn15894(m, b, 8610331, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l != 0 {
		goto j
	}
k:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if n != 0 {
		goto l
	}
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if o == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	V = Fn15898(m, b, 8587029, o, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto b
	}
m:
	f = Fn15899(m, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = Fn14819(m, f, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if p == 0 {
		c = f
		d = 0
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	Fn14786(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = p
	c = f
	d = 1
	goto c
b:
	q = 0
	c = q
	d = q
	goto c
h:
	w = Fn15897(m, b, 8624315, i, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto m
	}
	c = 0
	d = e
	goto c
i:
	c = 0
	d = e
	goto c
j:
	P = Fn15894(m, b, 8584809, l)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto b
	}
	goto k
l:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	S = Fn15898(m, b, 8933146, n, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	goto e
	goto e
}
func Fn19070(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var f, c, K, i, L, z, p, A, N, a, q, B, C, g, O, D int32
	var P, Q, R, j, d, r, k, s, t, E, F, S, T, U, G, H int32
	var u, l, v, n, V, w, W, X, x, I, Y, Z, aa, J, y, o int32
	var h, e int32
	f = 0
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	K = m.G0
	i = K - 2048
	m.G0 = i
	L = *(*int32)(unsafe.Add(b, uint32(c)+132))
	if L == -1 {
		e = f
		goto a
	}
	if l2 == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(b, uint32(c)))
	p = 0
	if z == p {
		a = p
		goto e
	}
	A = *(*int32)(unsafe.Add(b, uint32(z)))
	if A == 0 {
		a = p
		goto e
	}
	N = *(*int32)(unsafe.Add(b, uint32(A)+4))
	a = N
e:
	if a == 0 {
		e = f
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+132))
	if 0 < q {
		goto f
	}
	j = l1
	d = l2
g:
	r = base.I32_div_u_s(d-1, a)
	k = base.I32_div_s(int32(2048), a)
	if k != 0 {
		goto h
	}
	if uint32(d) <= uint32(a) {
		o = j
		h = d
		goto c
	}
	x = j
	I = d
i:
	Y = *(*int32)(unsafe.Add(b, uint32(c)))
	Z = Fn15104(m, Y, c+68, x, a)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if Z <= 0 {
		e = f
		goto a
	}
	J = x + a
	y = I - a
	if uint32(a) < uint32(y) {
		x = J
		I = y
		goto i
	}
	o = J
	h = y
c:
	if h != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(b, uint32(c)+132)) = h
d:
	e = 1
a:
	m.G0 = i + 2048
	return e
f:
	B = c + 100
	C = a - q
	if uint32(l2) < uint32(C) {
		goto l
	}
	g = C
m:
	if g != 0 {
		goto n
	}
o:
	O = *(*int32)(unsafe.Add(b, uint32(c)+132))
	*(*int32)(unsafe.Add(b, uint32(c)+132)) = O + g
	D = l2 - g
	if D == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(b, uint32(c)))
	Q = Fn15104(m, P, c+68, B, a)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q <= 0 {
		e = f
		goto a
	}
	j = g + l1
	d = D
	goto g
l:
	g = l2
	goto m
n:
	base.MemoryCopy(m, q+B, l1, g)
	goto o
b:
	return 0
h:
	if uint32(k) < uint32(r) {
		goto p
	}
	l = j
	v = d
	n = r
q:
	if n == 0 {
		o = l
		h = v
		goto c
	}
	V = *(*int32)(unsafe.Add(b, uint32(c)))
	w = a * n
	W = Fn15104(m, V, i, l, w)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W <= 0 {
		e = f
		goto a
	}
	if a != 0 {
		goto r
	}
s:
	o = w + l
	h = v - w
	goto c
p:
	s = a * k
	t = j
	E = d
	F = r
t:
	S = *(*int32)(unsafe.Add(b, uint32(c)))
	T = Fn15104(m, S, i, t, s)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T <= 0 {
		e = f
		goto a
	}
	G = s + t
	H = E - s
	u = F - k
	if uint32(k) < uint32(u) {
		t = G
		E = H
		F = u
		goto t
	}
	l = G
	v = H
	n = u
	goto q
r:
	base.MemoryCopy(m, c+68, i+(n-1)*a, a)
	goto s
j:
	base.MemoryCopy(m, c+100, o, h)
	goto k
}
func Fn19858(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, c, d, b, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, e, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q int32
	_, _, _, _ = s, u, K, N
	if l1 != 0 {
		goto f
	}
g:
	return
f:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < f {
		goto h
	}
i:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(z) <= uint32(l1) {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(A) <= uint32(l1) {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(l1) < uint32(C) {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = l1
	return
h:
	c = l1 + 4
	d = 0
k:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b == 0 {
		goto b
	}
	if l0 == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(g) <= uint32(b) {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(h) <= uint32(b) {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(b) < uint32(j) {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = b
b:
	e = d + 1
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e < y {
		c = c + 4
		d = e
		goto k
	}
	goto i
d:
	o = *(*int32)(unsafe.Add(a, _consts[153]))
	if o != 0 {
		goto m
	}
n:
	w = *(*int32)(unsafe.Add(a, _consts[154]))
	m.T0[w].(func(*base.Module, int32))(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if l == 0 {
		goto d
	}
	Fn19856(m, l0, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
l:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = b
	goto b
a:
	return
m:
	p = *(*int32)(unsafe.Add(a, _consts[155]))
	q = m.T0[p].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 25702016
	t = *(*int32)(unsafe.Add(a, _consts[156]))
	*(*int32)(unsafe.Add(a, _consts[156])) = t - q
	u = 25702052
	v = *(*int32)(unsafe.Add(a, _consts[157]))
	*(*int32)(unsafe.Add(a, _consts[157])) = v - 1
	goto n
c:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if E != 0 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, _consts[153]))
	if G != 0 {
		goto p
	}
q:
	P = *(*int32)(unsafe.Add(a, _consts[154]))
	m.T0[P].(func(*base.Module, int32))(m, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto g
j:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l1
	return
o:
	Fn19856(m, l0, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return
p:
	H = *(*int32)(unsafe.Add(a, _consts[155]))
	I = m.T0[H].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = 25702016
	L = *(*int32)(unsafe.Add(a, _consts[156]))
	*(*int32)(unsafe.Add(a, _consts[156])) = L - I
	N = 25702052
	O = *(*int32)(unsafe.Add(a, _consts[157]))
	*(*int32)(unsafe.Add(a, _consts[157])) = O - 1
	goto q
}
func Fn20306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, p, b, j, q, r, s, t, u, v, w, x, c, k, l, y int32
	var z, A, B, C, d, e, n, o, D, E, F, G, g, h, H, I int32
	var J, K, L, N, O, i, P, Q, R, S int32
	var T, U, V, W int64
	f = 0
	p = m.G0
	b = p - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	T = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if r&32 == f {
		goto h
	}
i:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	if v&32 == 0 {
		goto j
	}
k:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(b)+56)))
	l = 514
	if k&l != l {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+58)))
	if y != c&255 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+48))
	d = c
	e = z
c:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	o = 514
	if n&o != o {
		goto d
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if D != d&255 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = E
l:
	if e == 0 {
		goto e
	}
	if g != 0 {
		goto m
	}
e:
	h = 0
	if l3 == h {
		i = h
		goto f
	}
	H = 7
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(H)
	i = h
f:
	P = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if P != 0 {
		goto n
	}
o:
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if R != 0 {
		goto p
	}
g:
	m.G0 = b + 80
	return i
h:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(b)+56)))
	t = s&36863 | 16384
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(t)
	goto i
j:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	x = w&36863 | 16384
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(x)
	goto k
b:
	if k&1 != 0 {
		d = c
		e = 0
		goto c
	}
	A = Fn19870(m, b+40, c&255)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		C = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
		d = C
		e = A
		goto c
	}
a:
	return 0
m:
	I = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	J = *(*int32)(unsafe.Add(a, uint32(b)+52))
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	N = m.T0[L].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, I, J, e, K, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	i = N
	goto f
d:
	if n&1 != 0 {
		goto e
	}
	F = Fn19870(m, b, d&255)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = F
	goto l
n:
	Fn19982(m, b+40)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto o
p:
	Fn19982(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn20590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var A, l, c, d, B, C, f, n, o, g, D, h, E, i, j, k int32
	var p, F, G, q, r, s, H, t, u, v, e, I, J, w, x, K int32
	var L, y, N, b, z int32
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+43)))
	if A == 2 {
		goto d
	}
	if l1 == 0 {
		goto e
	}
	if l2 != 0 {
		goto f
	}
	l = 129
g:
	c = l1
	d = 0
h:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if B != l {
		b = d
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if l4&C == 0 {
		b = d
		goto a
	}
	if l2 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if f == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	if n <= 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o <= 0 {
		goto j
	}
	g = 0
k:
	D = *(*int32)(unsafe.Add(a, uint32(l2+g<<4)+12))
	h = 0
l:
	E = *(*int32)(unsafe.Add(a, uint32(f+4+h<<2)))
	i = D
	j = E
m:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if k == p {
		goto n
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[158]))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[158]))))
	if F != G {
		goto o
	}
p:
	q = 1
	i = i + q
	j = j + q
	goto m
d:
	return -1
e:
	return 0
f:
	l = 130
	goto g
q:
	return b
a:
	z = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if z != 0 {
		c = z
		d = b
		goto h
	}
	goto q
b:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if H != 0 {
		b = -1
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if t != 0 {
		goto r
	}
	u = l0
s:
	v = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if v != 0 {
		goto t
	}
u:
	x = Fn20769(m, l0, c, l5, l6)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto v
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(L)+68)) = -1
	if x != 0 {
		y = x
		goto c
	}
	b = d
	goto a
i:
	b = d
	goto a
j:
	b = d
	goto a
w:
	b = d
	goto a
x:
	s = g + 1
	if s != n {
		g = s
		goto k
	}
	goto w
o:
	r = h + 1
	if r != o {
		h = r
		goto l
	}
	goto x
n:
	if k != 0 {
		goto p
	}
	goto b
c:
	N = *(*int32)(unsafe.Add(a, uint32(y+l3<<2)+16))
	b = N | d
	goto a
r:
	u = t
	goto s
t:
	e = v
y:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == I {
		goto z
	}
A:
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if w != 0 {
		e = w
		goto y
	}
	goto u
z:
	J = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if J == l6 {
		y = e
		goto c
	}
	goto A
v:
	return 0
}
func Fn20656(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, x, V, y, z, W, A, X, Y, g, Z, aa, l, B, ab, ac int32
	var ad, ae, h, i, n, C, o, af, D, E, ag, F, ah, ai, aj, ak int32
	var G, al, am, p, b, an, j, ao, H, q, I, r, ap, aq, ar, as int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, J, aF, s, aG int32
	var aH, e, aI, aJ, c, aK, k, aL, K, t, L, u, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, N, a2, v, a3 int32
	var a4, f, O, P, Q, R, w, S, T, a5 int32
	var U int64
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if x == 176 {
		goto p
	}
	y = x
q:
	z = y & 255
	if z != 177 {
		goto r
	}
	A = d
s:
	X = *(*int32)(unsafe.Add(a, uint32(A)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	g = Y
t:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if Z&16 != 0 {
		goto u
	}
	l = 0
v:
	U = base.I64_extend_i32_s(g) + 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if B != 0 {
		goto w
	}
	ad = Fn19863(m, U)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto x
	}
	h = ad
y:
	if h != 0 {
		goto z
	}
A:
	return h
p:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	y = V
	goto q
r:
	if z != 139 {
		g = 1
		goto t
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+20))
	A = W
	goto s
u:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	l = aa
	goto v
w:
	ab = Fn19876(m, B, U)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		h = ab
		goto y
	}
x:
	return 0
z:
	if 0 < g {
		goto B
	}
C:
	a5 = 0
	*(*uint8)(unsafe.Add(a, uint32(g+h))) = uint8(a5)
	goto A
B:
	i = 8
	n = h
	C = g
D:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if o == 176 {
		goto E
	}
	D = o
F:
	E = D & 255
	if E != 177 {
		goto G
	}
	F = d
H:
	ah = *(*int32)(unsafe.Add(a, uint32(F)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ai < 2 {
		p = d
		goto e
	}
	if o != 139 {
		goto I
	}
J:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+20))
	G = ak
K:
	al = *(*int32)(unsafe.Add(a, uint32(G)+20))
	am = *(*int32)(unsafe.Add(a, uint32(al+i)))
	p = am
e:
	b = p
a:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	j = an
L:
	switch j - 139 {
	case 0:
		goto M
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 32, 34, 35, 36, 37:
		goto c
	case 29:
		goto N
	case 31:
		goto O
	case 33:
		goto P
	case 38:
		goto f
	case 39:
		goto Q
	default:
	}
	if j == 36 {
		goto R
	}
c:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(b)+5)))
	if aD&1056 != 0 {
		goto S
	}
	if j == 176 {
		goto T
	}
U:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	s = aF
g:
	e = base.I32_extend8_s(s)
h:
	if l == 0 {
		w = e
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+i)))
	c = aJ
b:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	k = aK
V:
	switch k - 139 {
	case 0:
		goto W
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 32, 34, 35, 36, 37:
		goto d
	case 29:
		goto X
	case 31:
		goto Y
	case 33:
		goto Z
	case 38:
		goto j
	case 39:
		goto aa
	default:
	}
	if k == 36 {
		goto ab
	}
d:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+5)))
	if a0&1056 != 0 {
		goto ac
	}
	if k == 176 {
		goto ad
	}
ae:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	v = a2
k:
	f = base.I32_extend8_s(v)
l:
	if e < 65 {
		goto m
	}
	if f < 65 {
		goto m
	}
	O = 67
	if 66 < uint32(f) {
		goto af
	}
	P = 65
ag:
	if 66 < uint32(e) {
		goto ah
	}
	Q = P
ai:
	w = Q
i:
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(w)
	S = 1
	T = C - S
	if T != 0 {
		i = i + 16
		n = n + S
		C = T
		goto D
	}
	goto C
E:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	D = af
	goto F
G:
	if E != 139 {
		p = d
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+20))
	F = ag
	goto H
I:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if aj != 139 {
		G = d
		goto K
	}
	goto J
R:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aH = Fn20414(m, aG, 0)
	a = m.M
	e = base.I32_extend8_s(aH)
	goto h
f:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+8)))
	b = aC
	goto a
P:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aA != 88 {
		goto c
	}
	goto f
Q:
	av = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	ay = int32(*(*int16)(unsafe.Add(a, uint32(b)+32)))
	az = *(*int32)(unsafe.Add(a, uint32(ax+ay<<4+8)))
	b = az
	goto a
M:
	as = *(*int32)(unsafe.Add(a, uint32(b)+20))
	at = *(*int32)(unsafe.Add(a, uint32(as)+20))
	au = *(*int32)(unsafe.Add(a, uint32(at+8)))
	b = au
	goto a
n:
	I = 68
	r = int32(*(*int16)(unsafe.Add(a, uint32(b)+32)))
	if r < 0 {
		s = I
		goto g
	}
	ap = int32(*(*int16)(unsafe.Add(a, uint32(q)+34)))
	if ap <= r {
		s = I
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq+r*12)+5)))
	e = base.I32_extend8_s(ar)
	goto h
O:
	H = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if H == 0 {
		goto c
	}
	q = H
	goto n
N:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+44))
	q = ao
	goto n
S:
	aE = *(*int32)(unsafe.Add(a, uint32(b+12)))
	b = aE
	goto a
T:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if J != 176 {
		j = J
		goto L
	}
	goto U
ab:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a4 = Fn20414(m, a3, 0)
	a = m.M
	f = base.I32_extend8_s(a4)
	goto l
j:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+8)))
	c = aZ
	goto b
Z:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aX != 88 {
		goto d
	}
	goto j
aa:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	aV = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	aW = *(*int32)(unsafe.Add(a, uint32(aU+aV<<4+8)))
	c = aW
	goto b
W:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	c = aR
	goto b
o:
	L = 68
	u = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	if u < 0 {
		v = L
		goto k
	}
	aM = int32(*(*int16)(unsafe.Add(a, uint32(t)+34)))
	if aM <= u {
		v = L
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN+u*12)+5)))
	f = base.I32_extend8_s(aO)
	goto l
Y:
	K = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if K == 0 {
		goto d
	}
	t = K
	goto o
X:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+44))
	t = aL
	goto o
ac:
	a1 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	c = a1
	goto b
ad:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if N != 176 {
		k = N
		goto V
	}
	goto ae
m:
	if f < 65 {
		goto aj
	}
	R = f
ak:
	w = R | 64
	goto i
af:
	P = O
	goto ag
ah:
	Q = O
	goto ai
aj:
	R = e
	goto ak
}
func Fn20715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, c, i, s, t, j, u, d, k, g, v, e, w, x, y, z int32
	var l, A, B, f, C, D, n, h, E, F, G, H, b, I, o, J int32
	var K, p, L, N, q, O, P int32
	var Q int64
	_, _ = x, O
	r = m.G0
	c = r - 32
	m.G0 = c
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if i == 44 {
		goto c
	}
	d = l2
	k = i
d:
	switch k&255 - 45 {
	case 0, 9:
		goto e
	default:
	}
a:
	m.G0 = c + 32
	return
e:
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if v != 168 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 14044
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 14045
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	w = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(w)
	if e != 0 {
		goto f
	}
g:
	l = Fn20085(m, l0, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if l != 0 {
		goto h
	}
i:
	f = int32(*(*int16)(unsafe.Add(a, uint32(g)+32)))
	if f < 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(D+f*12)+5)))
	if uint32(n) < 66 {
		goto a
	}
	if l5 != 0 {
		goto j
	}
	if 62 < uint32(f) {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = Q & base.I64_rotl(int64(-2), base.I64_extend_i32_u(f))
	goto a
c:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	Fn20715(m, l0, l1, s, l3, l4, l5)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		j = *(*int32)(unsafe.Add(a, uint32(l2)+12))
		u = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
		d = j
		k = u
		goto d
	}
b:
	return
f:
	x = Fn20461(m, c+4, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	if z == 0 {
		goto a
	}
	goto g
h:
	B = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if B != 14047 {
		goto a
	}
	goto i
j:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h != 0 {
		goto k
	}
	G = Fn19863(m, 24)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	b = G
l:
	if b == 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+12)))
	if e != 0 {
		goto m
	}
	p = 0
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(n)
	L = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(base.B2i32(I&72 != 0))
	N = int32(*(*int16)(unsafe.Add(a, uint32(g)+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	q = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	if q != 0 {
		goto a
	}
	O = Fn20515(m, l0, 14138, l0+84)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto a
k:
	E = Fn19876(m, h, 24)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	b = E
	goto l
m:
	o = 0
	J = Fn20498(m, h, e, o, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	p = J
	goto n
}
func Fn20747(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, l, E, s, t, F, u, G, H, I, J, v, K, L, f, n int32
	var o, b, N, g, O, w, p, x, q, P, Q, R, S, T, U, V int32
	var W, X, Y, Z, aa, ab, ac, ad, ae, y, af, r, ag, ah, c, z int32
	var h, i, d, j, ai, A, B, aj, k, C, ak, al, D int32
	if l1 != 0 {
		goto m
	}
n:
	return
m:
	e = 0
o:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l == 176 {
		goto p
	}
	s = l
q:
	t = s & 255
	if t != 177 {
		goto r
	}
	u = l0
s:
	G = *(*int32)(unsafe.Add(a, uint32(u)+20))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H < 2 {
		f = l0
		goto g
	}
	if l != 139 {
		goto t
	}
u:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	v = J
v:
	K = *(*int32)(unsafe.Add(a, uint32(v)+20))
	L = *(*int32)(unsafe.Add(a, uint32(K+e<<4)+8))
	f = L
g:
	n = l2 + e
	o = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	b = f
a:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	g = N
w:
	switch g - 139 {
	case 0:
		goto x
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 32, 34, 35, 36, 37:
		goto c
	case 29:
		goto y
	case 31:
		goto z
	case 33:
		goto A
	case 38:
		goto h
	case 39:
		goto B
	default:
	}
	if g == 36 {
		goto C
	}
c:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(b)+5)))
	if ad&1056 != 0 {
		goto D
	}
	if g == 176 {
		goto E
	}
F:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	r = af
i:
	c = base.I32_extend8_s(r)
j:
	if o < 65 {
		goto k
	}
	if c < 65 {
		goto k
	}
	if 66 < uint32(o) {
		goto d
	}
	if 66 < uint32(c) {
		goto d
	}
e:
	al = 65
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(al)
b:
	D = e + 1
	if D != l1 {
		e = D
		goto o
	}
	goto n
p:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	s = E
	goto q
r:
	if t != 139 {
		f = l0
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = F
	goto s
t:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if I != 139 {
		v = l0
		goto v
	}
	goto u
C:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ah = Fn20414(m, ag, 0)
	a = m.M
	c = base.I32_extend8_s(ah)
	goto j
h:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	b = ac
	goto a
A:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aa != 88 {
		goto c
	}
	goto h
B:
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	W = *(*int32)(unsafe.Add(a, uint32(V)+20))
	X = *(*int32)(unsafe.Add(a, uint32(W)+20))
	Y = int32(*(*int16)(unsafe.Add(a, uint32(b)+32)))
	Z = *(*int32)(unsafe.Add(a, uint32(X+Y<<4+8)))
	b = Z
	goto a
x:
	S = *(*int32)(unsafe.Add(a, uint32(b)+20))
	T = *(*int32)(unsafe.Add(a, uint32(S)+20))
	U = *(*int32)(unsafe.Add(a, uint32(T+8)))
	b = U
	goto a
l:
	x = 68
	q = int32(*(*int16)(unsafe.Add(a, uint32(b)+32)))
	if q < 0 {
		r = x
		goto i
	}
	P = int32(*(*int16)(unsafe.Add(a, uint32(p)+34)))
	if P <= q {
		r = x
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q+q*12)+5)))
	c = base.I32_extend8_s(R)
	goto j
z:
	w = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if w == 0 {
		goto c
	}
	p = w
	goto l
y:
	O = *(*int32)(unsafe.Add(a, uint32(b)+44))
	p = O
	goto l
D:
	ae = *(*int32)(unsafe.Add(a, uint32(b+12)))
	b = ae
	goto a
E:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if y != 176 {
		g = y
		goto w
	}
	goto F
d:
	h = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if h == 65 {
		goto e
	}
	i = 0
	d = f
G:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if 2 <= uint32(j-173) {
		goto H
	}
	if j == 174 {
		goto I
	}
	C = i
J:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = C
	d = ak
	goto G
k:
	if c < 65 {
		goto K
	}
	z = c
L:
	if z&-65 == 1 {
		goto e
	}
	goto d
K:
	z = o
	goto L
H:
	if j == 176 {
		goto M
	}
	A = j
N:
	B = A & 255
	switch B - 154 {
	case 0, 2:
		goto O
	case 1:
		goto P
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto b
	case 14:
		goto Q
	default:
	}
	if B != 118 {
		goto b
	}
	k = base.B2i32(i == 0) & base.B2i32(h == 66)
f:
	if k == 0 {
		goto b
	}
	goto e
Q:
	if h < 67 {
		goto b
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(d)+32)))
	k = int32(uint32(aj) >> 15)
	goto f
P:
	k = i ^ 1
	goto f
O:
	k = base.B2i32(66 < h)
	goto f
M:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	A = ai
	goto N
I:
	C = 1
	goto J
}
func Fn20801(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, E, F, G, r, H, I, J, e, f, K, L, N, s, O int32
	var P, Q, R, d, t, l, g, u, n, o, v, w, x, y, p, z int32
	var h, i, j, A, B, k, S, T, U, q, V, W, X int32
	var C, D int64
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	c = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c&63)+uint32(_consts[159]))))
	switch E - 1 {
	case 0, 1, 3:
		goto g
	case 2:
		goto h
	default:
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(q)+17)))
	if V&144 != 0 {
		goto i
	}
	X = 1
	*(*uint16)(unsafe.Add(a, uint32(q)+16)) = uint16(X)
c:
	return
h:
	s = 514
	if c&s != s {
		goto d
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if O != 1 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = P
j:
	if d == 0 {
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if t == 0 {
		goto k
	}
	l = d
	g = d
	u = t
l:
	n = l + 1
	o = int32(*(*int8)(unsafe.Add(a, uint32(l)+1)))
	if uint32(u&255) < 192 {
		goto m
	}
	if -65 < o {
		goto n
	}
	v = n
	w = g
o:
	x = 1
	y = w + x
	p = v + x
	z = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	if z < -64 {
		v = p
		w = y
		goto o
	}
	h = p
	i = y
	j = z
e:
	if j != 0 {
		l = h
		g = i
		u = j
		goto l
	}
	A = h
	B = i
p:
	D = base.I64_extend_i32_s(A - B)
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if S&144 != 0 {
		goto q
	}
	U = 4
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(U)
	*(*int64)(unsafe.Add(a, uint32(k))) = D
	return
g:
	if c&2 == 0 {
		goto f
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if F != 1 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = G
b:
	C = base.I64_extend_i32_s(e)
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if K&144 != 0 {
		goto r
	}
	N = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(N)
	*(*int64)(unsafe.Add(a, uint32(f))) = C
	return
f:
	if c&16 != 0 {
		goto s
	}
	if c&1 != 0 {
		e = 0
		goto b
	}
	I = Fn19987(m, b, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	e = I
	goto b
s:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c&1024 == 0 {
		e = r
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	e = H + r
	goto b
a:
	return
r:
	Fn19920(m, f, C)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return
d:
	if c&1 != 0 {
		goto c
	}
	Q = Fn19870(m, b, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = Q
	goto j
k:
	A = d
	B = d
	goto p
m:
	h = n
	i = g
	j = o
	goto e
n:
	h = n
	i = g
	j = o
	goto e
q:
	Fn19920(m, k, D)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	return
i:
	Fn19922(m, q)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	return
}
func Fn20903(m *base.Module, l0 int32) {
	a := m.M
	var I, J, K, g, L, h, i, N, j, e, k, l, n, o, p, O int32
	var P, Q, R, q, r, S, T, s, t, d, u, U, V, W, v, w int32
	var X, x, y, Y, z, Z, aa, ab, ac, ad, A, B, ae, af, ag, ah int32
	var f, ai, C, D, aj int32
	var E, b, F, c, G, H, ak, al int64
	var am float64
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if I != 0 {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if J == 0 {
		goto c
	}
	E = *(*int64)(unsafe.Add(a, uint32(l0)))
	if 464269060800000 <= uint64(E) {
		goto d
	}
	F = base.I64_div_u_s(E+43200000, int64(86400000))
	g = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i64_u(F), float64(32044.75)), float64(36524.25)))
	L = base.I32_div_s(g+48, int32(-4))
	h = base.I32_wrap_i64(F) + g + L + 1498
	i = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i32_s(h), float64(-122.1)), float64(365.25)))
	N = base.I32_div_u_s(i&32767*36525, int32(100))
	j = h - N
	e = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(j), float64(30.6001)))
	if e < 14 {
		goto e
	}
	k = -13
f:
	l = k + e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j - base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(e), float64(30.6001)))
	if 2 < l {
		goto g
	}
	n = -4715
h:
	o = n + i
	p = 8
i:
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(l0+p))) = o
b:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+42)))
	if P == 0 {
		goto j
	}
k:
	return
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294969296
	o = 1
	p = 16
	goto i
d:
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	K = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(K)
	goto b
e:
	k = -1
	goto f
g:
	n = -4716
	goto h
j:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if Q != 0 {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if R == 0 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(r-10000) < 4294952583 {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = r
	t = S
	d = T
n:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if u&1 == 0 {
		goto o
	}
m:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	U = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(U)
p:
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+42)) = uint8(af)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	ah = ag & 254
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(ah)
	ak = *(*int64)(unsafe.Add(a, uint32(l0)))
	al = base.I64_rem_s(ak+43200000, int64(86400000))
	f = base.I32_wrap_i64(al)
	ai = base.I32_div_s(f, int32(3600000))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ai
	C = 60000
	D = base.I32_div_s(f, C)
	aj = base.I32_rem_s(base.I32_extend16_s(D), int32(60))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aj
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = base.F64_div(base.F64_convert_i32_s(f-D*C), float64(1000))
	goto k
a:
	goto p
o:
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(V)
	W = base.B2i32(d < 3)
	if d < 3 {
		goto q
	}
	v = d
r:
	w = 306001
	X = base.I32_div_s(v*w+w, int32(10000))
	x = s - W
	y = 100
	Y = base.I32_div_u_s(x*36525+172251900, y)
	z = (x + 4800) & 65535
	Z = base.I32_div_u_s(z, y)
	aa = base.I32_div_u_s(z, int32(400))
	G = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(t+X+Y-Z+aa+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+42)))
	if ab == 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	am = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	H = base.I64_extend_i32_s(ac*60000+ad*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(am, float64(1000)), float64(0.5))) + G)
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if A == 0 {
		goto a
	}
	B = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+41)) = uint16(B)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = B
	ae = u&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(ae)
	*(*int64)(unsafe.Add(a, uint32(l0))) = H - base.I64_extend_i32_s(A*60000)
	goto a
l:
	q = 1
	s = 2000
	t = q
	d = q
	goto n
q:
	v = d + 12
	goto r
}
func Fn20937(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, k, r, s, t, u, b, c, l, n, v, w, o, x, y, e int32
	var z, g, h, i, p, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P int32
	var f, Q, j, R, S, q, T int64
	d = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = int32(*(*int16)(unsafe.Add(a, uint32(k)+16)))
	if d <= r {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b = u
g:
	if b != 0 {
		goto h
	}
i:
	return
f:
	s = Fn20016(m, l0, 128)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		b = s
		goto g
	}
a:
	return
h:
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c == 0 {
		goto c
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	n = 514
	if l&n != n {
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if v != 1 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = w
j:
	if e == 0 {
		goto c
	}
	z = Fn27955(m, e)
	a = m.M
	g = e
	h = z & 1073741823
	i = 0
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if p == 0 {
		goto k
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if uint64(f) < 2 {
		goto b
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(Q) <= uint64(f) {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f + 1
	D = 44
	*(*uint8)(unsafe.Add(a, uint32(p+base.I32_wrap_i64(f)))) = uint8(D)
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	if i == 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	L = 64
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(L)
	S = *(*int64)(unsafe.Add(a, uint32(b)+8))
	q = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if uint64(S) <= uint64(q+1) {
		goto n
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = 64
	*(*uint8)(unsafe.Add(a, uint32(O+base.I32_wrap_i64(q)))) = uint8(P)
	T = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T + 1
	goto i
c:
	g = 0
	h = d
	i = 1
	goto e
d:
	o = 1
	if l&o != 0 {
		g = d
		h = d
		i = o
		goto e
	}
	x = Fn19870(m, c, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = x
	goto j
k:
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 100
	B = 31488
	*(*uint16)(unsafe.Add(a, uint32(b)+25)) = uint16(B)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 26
	goto b
l:
	Fn20404(m, b, 44)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
m:
	Fn20406(m, b, g, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+16))
	R = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(R) <= uint64(j) {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j + 1
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = 58
	*(*uint8)(unsafe.Add(a, uint32(G+base.I32_wrap_i64(j)))) = uint8(H)
p:
	I = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn20917(m, b, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return
o:
	Fn20404(m, b, 58)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto p
n:
	Fn20377(m, b, 9136402, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	return
}
func Fn21022(m *base.Module, l0 int32) int32 {
	a := m.M
	var D, c, q, d, g, e, r, f, s, h, i, j, t, E, F, u int32
	var v, w, G, k, H, b, x, I, J, K, y, L, z, l, N, A int32
	var O, P, B, Q, R, C, n, S, o, p int32
	D = m.G0
	c = D - 16
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if g == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+44))
	if r == 0 {
		k = e
		goto a
	}
	f = r
i:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if s == 0 {
		goto f
	}
	h = s
	i = e
j:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if j == t {
		goto k
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[158]))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[158]))))
	if E != F {
		goto f
	}
l:
	u = 1
	h = h + u
	i = i + u
	goto j
b:
	m.G0 = c + 16
	return p
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+76)) = 0
	p = o
	goto b
g:
	x = l0 + 76
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if I != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = b + 12
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = K
n:
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d != 0 {
		goto o
	}
	z = 0
p:
	l = m.T0[y].(func(*base.Module, int32, int32, int32, int32) int32)(m, L, z, g-base.B2i32(g != 0), x)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	switch l {
	case 0:
		goto q
	default:
	case 7:
		o = l
		goto c
	}
	Fn21031(m, l0, 8583667, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto d
	}
	o = l
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	Fn21031(m, l0, 8571651, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto d
	}
	o = 1
	goto c
e:
	w = *(*int32)(unsafe.Add(a, uint32(q)+48))
	if w != 0 {
		b = w
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	k = G
	goto a
r:
	k = e
	goto a
f:
	v = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if v != 0 {
		f = v
		goto i
	}
	goto r
k:
	if j != 0 {
		goto l
	}
	b = f
	goto g
d:
	return 0
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = b + 24
	J = *(*int32)(unsafe.Add(a, uint32(b)+28))
	y = J
	goto n
q:
	A = 0
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if O != 0 {
		p = A
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if P != 14161 {
		n = 0
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(x)))
	Q = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if Q != 0 {
		n = 0
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if R != 0 {
		goto s
	}
	C = 66
t:
	n = C
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = n
	p = A
	goto b
o:
	z = d + 4
	goto p
s:
	C = 65
	goto t
}
func Fn21059(m *base.Module, l0 int32) {
	a := m.M
	var i, f, g, j int64
	var b, k, l, h, c, n, o, p, q, r, s, t, u, v, w, d int32
	var x, y, z, A, B, C, D, E, F, G, e, H, I, J, K, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int32
	_, _, _, _, _, _, _, _ = r, t, B, D, L, O, W, Y
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	i = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	if 0 < i {
		goto d
	}
e:
	h = l0 + 20
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if d != 0 {
		goto h
	}
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e != 0 {
		goto j
	}
k:
	S = *(*int32)(unsafe.Add(a, _consts[153]))
	if S != 0 {
		goto l
	}
m:
	aa = *(*int32)(unsafe.Add(a, _consts[154]))
	m.T0[aa].(func(*base.Module, int32))(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto c
d:
	b = l0 + 56
	f = 0
n:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn21060(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = f + 1
	j = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	if g < j {
		b = b + 4
		f = g
		goto n
	}
	goto e
a:
	return
f:
	n = *(*int32)(unsafe.Add(a, _consts[153]))
	if n != 0 {
		goto o
	}
p:
	v = *(*int32)(unsafe.Add(a, _consts[154]))
	m.T0[v].(func(*base.Module, int32))(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto g
o:
	o = *(*int32)(unsafe.Add(a, _consts[155]))
	p = m.T0[o].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 25702016
	s = *(*int32)(unsafe.Add(a, _consts[156]))
	*(*int32)(unsafe.Add(a, _consts[156])) = s - p
	t = 25702052
	u = *(*int32)(unsafe.Add(a, _consts[157]))
	*(*int32)(unsafe.Add(a, _consts[157])) = u - 1
	goto p
h:
	x = *(*int32)(unsafe.Add(a, _consts[153]))
	if x != 0 {
		goto q
	}
r:
	F = *(*int32)(unsafe.Add(a, _consts[154]))
	m.T0[F].(func(*base.Module, int32))(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto i
q:
	y = *(*int32)(unsafe.Add(a, _consts[155]))
	z = m.T0[y].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = 25702016
	C = *(*int32)(unsafe.Add(a, _consts[156]))
	*(*int32)(unsafe.Add(a, _consts[156])) = C - z
	D = 25702052
	E = *(*int32)(unsafe.Add(a, _consts[157]))
	*(*int32)(unsafe.Add(a, _consts[157])) = E - 1
	goto r
j:
	H = *(*int32)(unsafe.Add(a, _consts[153]))
	if H != 0 {
		goto s
	}
t:
	Q = *(*int32)(unsafe.Add(a, _consts[154]))
	m.T0[Q].(func(*base.Module, int32))(m, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto k
s:
	I = *(*int32)(unsafe.Add(a, _consts[155]))
	J = m.T0[I].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = 25702016
	N = *(*int32)(unsafe.Add(a, _consts[156]))
	*(*int32)(unsafe.Add(a, _consts[156])) = N - J
	O = 25702052
	P = *(*int32)(unsafe.Add(a, _consts[157]))
	*(*int32)(unsafe.Add(a, _consts[157])) = P - 1
	goto t
l:
	T = *(*int32)(unsafe.Add(a, _consts[155]))
	U = m.T0[T].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = 25702016
	X = *(*int32)(unsafe.Add(a, _consts[156]))
	*(*int32)(unsafe.Add(a, _consts[156])) = X - U
	Y = 25702052
	Z = *(*int32)(unsafe.Add(a, _consts[157]))
	*(*int32)(unsafe.Add(a, _consts[157])) = Z - 1
	goto m
}
func Fn21173(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	a := m.M
	var c, d, l, e, J, n, b, K, o, p, q, r, f, g, L, s int32
	var h, t, u, v, N, w, i, x, y, O, z, P, A, j, B, k int32
	var Q, R, S, C, D, E, F, G, H, I int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = base.I64_div_u_s(l3, base.I64_extend_i32_s(l2))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	J = base.B2i32(e == 4)
	if e == 4 {
		goto c
	}
	n = 3
d:
	if l <= 16 {
		goto e
	}
	b = int32(uint32(l-8) >> (uint(n) % 32))
f:
	R = base.I64_rem_u_s(Q, base.I64_extend_i32_u(b))
	if J&base.B2i32(4294967296 <= uint64(l3)) != 0 {
		k = 2
		goto b
	}
	if l3 == 0 {
		goto g
	}
	o = 8
	p = int32(uint32((d^base.I32_rotr(d, int32(16)))&-16711936)>>(uint(o)%32)) ^ base.I32_rotr(d, o)
	if l1 == 0 {
		goto h
	}
i:
	r = base.I32_wrap_i64(R)
	f = p + 1
	g = 8
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = int32(uint32((f^base.I32_rotr(f, int32(16)))&-16711936)>>(uint(g)%32)) ^ base.I32_rotr(f, g)
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = L + g
	if e != 4 {
		goto j
	}
	i = r
	x = b + 1
k:
	y = s + i<<2
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if O != 0 {
		goto l
	}
	j = base.I32_wrap_i64(l3)
	B = 8
	*(*int32)(unsafe.Add(a, uint32(y))) = int32(uint32((j^base.I32_rotr(j, int32(16)))&-16711936)>>(uint(B)%32)) ^ base.I32_rotr(j, B)
a:
	k = 0
b:
	return k
c:
	n = 2
	goto d
e:
	b = 1
	goto f
g:
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(K)
	goto a
h:
	q = 1
	if int32(uint32(b)>>(uint(q)%32)) <= p {
		k = q
		goto b
	}
	goto i
m:
	C = 56
	D = 65280
	E = 40
	F = 16711680
	G = 24
	H = 4278190080
	I = 8
	*(*int64)(unsafe.Add(a, uint32(u))) = l3<<(uint(C)%64) | l3&D<<(uint(E)%64) | (l3&F<<(uint(G)%64) | l3&H<<(uint(I)%64)) | (int64(uint64(l3)>>(uint(I)%64))&H | int64(uint64(l3)>>(uint(G)%64))&F | (int64(uint64(l3)>>(uint(E)%64))&D | int64(uint64(l3)>>(uint(C)%64))))
	goto a
j:
	h = r
	t = b + 1
n:
	u = s + h<<3
	S = *(*int64)(unsafe.Add(a, uint32(u)))
	if S == 0 {
		goto m
	}
	v = 1
	N = base.I32_rem_u_s(h+v, b)
	w = t - v
	if w != 0 {
		h = N
		t = w
		goto n
	}
	goto a
l:
	z = 1
	P = base.I32_rem_u_s(i+z, b)
	A = x - z
	if A != 0 {
		i = P
		x = A
		goto k
	}
	goto a
	goto a
}
func Fn21178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var t, u, v, h, i, w, e, c, T, x, U, y, V, z, W, j int32
	var A, B, C, D, E, k, l, F, X, G, H, I, f, n, J, d int32
	var Y, Z, aa, o, p, q, K, L, N, r, O, s, P, g, ab, ac int32
	var b, ad, Q, R, ae, S int32
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = t
	if l0 != 0 {
		goto e
	}
	S = t
f:
	return S
e:
	if l3 <= 0 {
		goto g
	}
	u = l3 & 3
	v = 13
	if 4 <= uint32(l3) {
		goto h
	}
	D = v
	E = l3
i:
	k = D
	l = l2 + E - 1
	F = u
j:
	X = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	G = X ^ k<<3 ^ k
	H = 1
	I = F - H
	if I != 0 {
		k = G
		l = l - H
		F = I
		goto j
	}
	f = G
a:
	n = l0 + (l1^f<<3^f)&511<<2
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if J != 0 {
		goto k
	}
l:
	g = l3 + 16
	ab = Fn19861(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if ab == 0 {
		goto m
	}
n:
	if g != 0 {
		goto o
	}
	Q = 0
p:
	return Q
g:
	f = 13
	goto a
h:
	h = v
	i = l3
	w = l3 & 2147483644
q:
	e = i + (l2 - 4)
	c = 3
	T = int32(*(*int8)(unsafe.Add(a, uint32(e+c))))
	x = T ^ h<<(uint(c)%32) ^ h
	U = int32(*(*int8)(unsafe.Add(a, uint32(e+2))))
	y = x<<(uint(c)%32) ^ U ^ x
	V = int32(*(*int8)(unsafe.Add(a, uint32(e+1))))
	z = y<<(uint(c)%32) ^ V ^ y
	W = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	j = z<<(uint(c)%32) ^ W ^ z
	A = 4
	B = i - A
	C = w - A
	if C != 0 {
		h = j
		i = B
		w = C
		goto q
	}
	if u == 0 {
		f = j
		goto a
	}
	D = j
	E = B
	goto i
k:
	d = J
r:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Y != l1 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Z != l3 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	o = 0
	if l3 == o {
		s = o
		goto d
	}
	p = aa
	q = l2
	K = l3
s:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if L == N {
		goto t
	}
	s = L - N
d:
	if s == 0 {
		*(*int32)(unsafe.Add(a, uint32(l4))) = 1
		return 0
	}
c:
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if P != 0 {
		d = P
		goto r
	}
	goto l
t:
	r = 1
	O = K - r
	if O != 0 {
		p = p + r
		q = q + r
		K = O
		goto s
	}
	s = o
	goto d
u:
	if g != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l3
	R = b + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	if l3 != 0 {
		goto x
	}
y:
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(n))) = b
	S = 0
	goto f
b:
	return 0
m:
	b = Fn19863(m, base.I64_extend_i32_u(g))
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if b != 0 {
		goto u
	}
	goto n
o:
	Q = 7
	goto p
v:
	base.MemoryFill(m, b, int32(0), g)
	goto w
x:
	base.MemoryCopy(m, R, l2, l3)
	goto y
}
func Fn21179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, n, B, o, c, p, q, r, s, e, t, C, D, u, E, F int32
	var f, g, G, H, v, h, i, w, I, J, x, K, L, j, k, N int32
	var O, l, y, z, b, P, A int32
	d = 0
	if l1&1 == d {
		goto d
	}
	A = d
e:
	return A
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < n {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i != w {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = 7
	K = Fn19861(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K != 0 {
		b = x
		goto a
	}
	if i != 0 {
		goto h
	}
	j = 64
i:
	k = Fn19865(m, J, base.I64_extend_i32_u(j<<2))
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if k == 0 {
		b = x
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = O
	y = k
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l + 1
	z = 0
	*(*int32)(unsafe.Add(a, uint32(y+l<<2))) = z
	b = z
a:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = P + 1
	A = b
	goto e
f:
	if l4 <= 0 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = l4 - 1
	c = o
l:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c+B))))
	q = p - 9
	if 23 < uint32(q) {
		goto c
	}
	if int32(1)<<(uint(q)%32)&8388627 == 0 {
		goto c
	}
	if 0 < c {
		c = c - 1
		goto l
	}
	r = -1
m:
	s = 0
	if r == o {
		b = s
		goto a
	}
	switch p - 46 {
	case 0, 12:
		goto n
	default:
		b = s
		goto a
	}
k:
	b = d
	goto a
o:
	r = c
	goto m
c:
	goto o
n:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e != t {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = 7
	E = Fn19861(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E != 0 {
		b = u
		goto a
	}
	if e != 0 {
		goto q
	}
	f = 64
r:
	g = Fn19865(m, D, base.I64_extend_i32_u(f<<2))
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if g == 0 {
		b = u
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = g
	h = H
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h + 1
	*(*int32)(unsafe.Add(a, uint32(v+h<<2))) = n
	b = 0
	goto a
p:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = C
	h = t
	goto s
b:
	return 0
q:
	f = e << 1
	goto r
g:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = w
	y = I
	goto j
h:
	j = i << 1
	goto i
}
func Fn21809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var i, C, b, D, o, p, q, E, r, s, j, t, k, l, n, u int32
	var e, d, F, v, f, w, G, g, x, H, y, z, I, J, h, K int32
	var A, L, N, c int32
	var B, O, P int64
	i = 0
	C = m.G0
	b = C - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if D&1 != 0 {
		c = 23
		goto a
	}
	switch l2 - 1 {
	case 0, 1:
		goto g
	case 2:
		goto h
	default:
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l5))) = l4
d:
	c = 0
a:
	m.G0 = b + 16
	return c
i:
	L = Fn21810(m, l1, j, t, 2, l3, l4, b+12)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	c = L
	goto a
e:
	if l4 == 0 {
		goto d
	}
	e = l3
	d = l4
j:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+204)))
	if F&1 != 0 {
		goto d
	}
	if uint32(d) < uint32(n) {
		goto k
	}
	v = n
l:
	if u != 0 {
		goto m
	}
	f = v
n:
	if l2 == 1 {
		goto o
	}
	z = Fn21810(m, l1, l, k, l2, e, f, b+12)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if z != 0 {
		c = z
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = J
p:
	K = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = K + h
	A = d - h
	if A != 0 {
		e = e + h
		d = A
		goto j
	}
	goto d
q:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+292))
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	if l2 == 2 {
		goto i
	}
	k = t
	l = j
	n = 16384
	u = i
	goto e
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+336))
	if j != 0 {
		goto q
	}
	goto c
h:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+300))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+340))
	if p == 0 {
		goto r
	}
	r = o
	s = p
s:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	k = r
	l = s
	n = i
	u = 1
	goto e
r:
	if o == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+336))
	if q == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+300))
	r = E
	s = q
	goto s
k:
	v = d
	goto l
m:
	f = d
	goto n
o:
	w = 0
	B = *(*int64)(unsafe.Add(a, uint32(l1)+752))
	if B == 0 {
		g = w
		goto f
	}
	O = *(*int64)(unsafe.Add(a, uint32(l1)+1296))
	if base.I64_extend_i32_u(f) <= B-O {
		g = w
		goto f
	}
	Fn21447(m, l1, 8773735, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	g = 63
f:
	if g != 0 {
		c = g
		goto a
	}
	x = Fn21810(m, l1, l, k, 1, e, f, b+12)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if x != 0 {
		c = x
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(l1)+1296))
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l1)+1296)) = P + base.I64_extend_i32_u(y)
	h = y
	goto p
b:
	return 0
}
func Fn22234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var C, b, D, h, c, n, o, i, d, E, F, G, j, p, q, H int32
	var r, I, e, s, t, k, J, f, K, L, N, O, u, v, P, w int32
	var l, g, x, Q, y, R, S, T, z, U, A, B int32
	C = m.G0
	b = C - 1024
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if l1 == D {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 8922260
	B = -2
g:
	m.G0 = b + 1024
	return B
a:
	if l4 == 0 {
		goto h
	}
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	y = Q + l
	if y != 0 {
		goto j
	}
k:
	if x != 0 {
		goto l
	}
m:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if T == 0 {
		goto n
	}
o:
	B = g
	goto g
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 9236320
	l = w
	g = -3
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = l2
	h = *(*int32)(unsafe.Add(a, uint32(l3)))
	c = *(*int32)(unsafe.Add(a, uint32(l5)))
	if l4 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = b
	n = 1024
	if uint32(n) <= uint32(c) {
		goto q
	}
	o = c
r:
	i = o
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = i
	d = c - i
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+448)))
	if E == 0 {
		goto c
	}
	if h == 0 {
		goto c
	}
	F = int32(*(*int8)(unsafe.Add(a, uint32(l2))))
	if F < 0 {
		w = d
		goto b
	}
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+448)) = uint8(G)
c:
	j = l0 + 232
	if d != 0 {
		goto t
	}
	p = 4
u:
	q = Fn13291(m, j, p)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto d
	}
	if q != 0 {
		l = d
		g = q
		goto a
	}
	r = d
v:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	e = I + r
	if l4 == 0 {
		goto w
	}
	k = e
x:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = k
	f = e - k
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+448)))
	if K == 0 {
		goto e
	}
	if J == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	N = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	if N < 0 {
		w = f
		goto b
	}
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+448)) = uint8(O)
e:
	if f != 0 {
		goto y
	}
	u = 4
z:
	v = Fn13291(m, j, u)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	if v == 0 {
		r = f
		goto v
	}
	l = f
	g = v
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = h
	i = c
	goto s
q:
	o = n
	goto r
t:
	p = 0
	goto u
d:
	return 0
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = b
	s = 1024
	if uint32(s) <= uint32(e) {
		goto A
	}
	t = e
B:
	k = t
	goto x
A:
	t = s
	goto B
y:
	u = 0
	goto z
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = 0
	goto i
j:
	R = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = R - y
	goto k
l:
	S = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = S - x
	goto m
n:
	z = g + 7
	if uint32(z) <= 9 {
		goto C
	}
	A = 8865744
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = A
	goto o
C:
	U = *(*int32)(unsafe.Add(a, uint32(z<<2)+uint32(_consts[160])))
	A = U
	goto D
}
func Fn22371(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var k, l, V, c, s, t, d, u, v, w, n, o, p, q, x, e int32
	var y, z, A, B, C, D, f, b, E, F, G, g, H, I, h, J int32
	var i, j, K, L, N, O, P, Q, R, S, W, T, r, X, U, Y int32
	var Z, aa int32
	k = int32(*(*int16)(unsafe.Add(a, uint32(l2))))
	l = int32(*(*int16)(unsafe.Add(a, uint32(l3))))
	*(*int32)(unsafe.Add(a, uint32(l4))) = k - l
	V = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	c = l5 - 1
	if c == 0 {
	} else {
		s = c & 3
		if s != 0 {
			t = l4
			d = 0
			u = k
			v = l
			w = c
			for {
				n = t + 4
				o = 2
				p = int32(*(*int16)(unsafe.Add(a, uint32(l3+d+o))))
				q = int32(*(*int16)(unsafe.Add(a, uint32(l2+d+o))))
				*(*int32)(unsafe.Add(a, uint32(n))) = v - (u + p) + q
				x = w - 1
				e = d + o
				if s<<1 != e {
					t = n
					d = e
					u = q
					v = p
					w = x
					continue
				}
				break
				break
			}
			y = l2 + e
			z = l3 + e
			A = n
			B = q
			C = p
			D = x
		} else {
			y = l2
			z = l3
			A = l4
			B = k
			C = l
			D = c
		}
		if uint32(l5-2) < 3 {
		} else {
			f = 0
			b = A + 16
			E = B
			F = C
			G = D
			for {
				g = z + f
				H = 2
				I = int32(*(*int16)(unsafe.Add(a, uint32(g+H))))
				h = y + f
				J = int32(*(*int16)(unsafe.Add(a, uint32(h+H))))
				*(*int32)(unsafe.Add(a, uint32(b-12))) = F - (E + I) + J
				i = 8
				j = 4
				K = int32(*(*int16)(unsafe.Add(a, uint32(g+j))))
				L = int32(*(*int16)(unsafe.Add(a, uint32(h+j))))
				*(*int32)(unsafe.Add(a, uint32(b-i))) = I - (J + K) + L
				N = 6
				O = int32(*(*int16)(unsafe.Add(a, uint32(g+N))))
				P = int32(*(*int16)(unsafe.Add(a, uint32(h+N))))
				*(*int32)(unsafe.Add(a, uint32(b-j))) = K - (L + O) + P
				Q = int32(*(*int16)(unsafe.Add(a, uint32(h+i))))
				R = int32(*(*int16)(unsafe.Add(a, uint32(g+i))))
				*(*int32)(unsafe.Add(a, uint32(b))) = Q + (O - (P + R))
				S = G - j
				if S != 0 {
					f = f + i
					b = b + 16
					E = Q
					F = R
					G = S
					continue
				}
				break
				break
			}
		}
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if W == 0 {
	} else {
		T = V + l1<<2
		r = T + 52
		X = *(*int32)(unsafe.Add(a, uint32(r)))
		U = X - 1
		*(*int32)(unsafe.Add(a, uint32(r))) = U
		if U != 0 {
		} else {
			Y = *(*int32)(unsafe.Add(a, uint32(l0)+200))
			Z = *(*int32)(unsafe.Add(a, uint32(l0)+264))
			aa = base.I32_div_u_s(Y, Z)
			*(*int32)(unsafe.Add(a, uint32(r))) = aa
			*(*int32)(unsafe.Add(a, uint32(T+12))) = 15021
		}
	}
	return
}
func Fn22381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var k, l, V, c, s, t, d, u, v, w, n, o, p, q, x, e int32
	var y, z, A, B, C, D, f, b, E, F, G, g, H, I, h, J int32
	var i, j, K, L, N, O, P, Q, R, S, W, T, r, X, U, Y int32
	var Z, aa int32
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	*(*int32)(unsafe.Add(a, uint32(l4))) = k - l
	V = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	c = l5 - 1
	if c == 0 {
	} else {
		s = c & 3
		if s != 0 {
			t = l4
			d = 0
			u = k
			v = l
			w = c
			for {
				n = t + 4
				o = 2
				p = int32(*(*uint16)(unsafe.Add(a, uint32(l3+d+o))))
				q = int32(*(*uint16)(unsafe.Add(a, uint32(l2+d+o))))
				*(*int32)(unsafe.Add(a, uint32(n))) = v - (u + p) + q
				x = w - 1
				e = d + o
				if s<<1 != e {
					t = n
					d = e
					u = q
					v = p
					w = x
					continue
				}
				break
				break
			}
			y = l2 + e
			z = l3 + e
			A = n
			B = q
			C = p
			D = x
		} else {
			y = l2
			z = l3
			A = l4
			B = k
			C = l
			D = c
		}
		if uint32(l5-2) < 3 {
		} else {
			f = 0
			b = A + 16
			E = B
			F = C
			G = D
			for {
				g = z + f
				H = 2
				I = int32(*(*uint16)(unsafe.Add(a, uint32(g+H))))
				h = y + f
				J = int32(*(*uint16)(unsafe.Add(a, uint32(h+H))))
				*(*int32)(unsafe.Add(a, uint32(b-12))) = F - (E + I) + J
				i = 8
				j = 4
				K = int32(*(*uint16)(unsafe.Add(a, uint32(g+j))))
				L = int32(*(*uint16)(unsafe.Add(a, uint32(h+j))))
				*(*int32)(unsafe.Add(a, uint32(b-i))) = I - (J + K) + L
				N = 6
				O = int32(*(*uint16)(unsafe.Add(a, uint32(g+N))))
				P = int32(*(*uint16)(unsafe.Add(a, uint32(h+N))))
				*(*int32)(unsafe.Add(a, uint32(b-j))) = K - (L + O) + P
				Q = int32(*(*uint16)(unsafe.Add(a, uint32(h+i))))
				R = int32(*(*uint16)(unsafe.Add(a, uint32(g+i))))
				*(*int32)(unsafe.Add(a, uint32(b))) = Q + (O - (P + R))
				S = G - j
				if S != 0 {
					f = f + i
					b = b + 16
					E = Q
					F = R
					G = S
					continue
				}
				break
				break
			}
		}
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if W == 0 {
	} else {
		T = V + l1<<2
		r = T + 52
		X = *(*int32)(unsafe.Add(a, uint32(r)))
		U = X - 1
		*(*int32)(unsafe.Add(a, uint32(r))) = U
		if U != 0 {
		} else {
			Y = *(*int32)(unsafe.Add(a, uint32(l0)+200))
			Z = *(*int32)(unsafe.Add(a, uint32(l0)+264))
			aa = base.I32_div_u_s(Y, Z)
			*(*int32)(unsafe.Add(a, uint32(r))) = aa
			*(*int32)(unsafe.Add(a, uint32(T+12))) = 15032
		}
	}
	return
}
func Fn22468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, u, g, h, i, H, v, w, j, b, k, x, e, l, y, z int32
	var f, n, A, o, p, B, q, C, D, r, c, E, s, t, I, F int32
	var G int32
	if l4 <= 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if d == 0 {
		goto a
	}
	u = d & 3
	g = l2
	h = l3
	i = l4
b:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(H+g<<2)))
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	j = 0
	if base.B2i32(uint32(d) < 4) == j {
		goto c
	}
	C = w
	D = j
d:
	r = D + v
	c = C
	E = u
e:
	s = 1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint8)(unsafe.Add(a, uint32(c+s))) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(c+2))) = uint8(t)
	I = 255
	*(*uint8)(unsafe.Add(a, uint32(c+3))) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(t)
	F = E - s
	if F != 0 {
		r = r + s
		c = c + 4
		E = F
		goto e
	}
f:
	G = 1
	if 2 <= i {
		g = g + G
		h = h + 4
		i = i - G
		goto b
	}
a:
	return
c:
	b = w
	k = j
g:
	x = 1
	e = k + v
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(b+x))) = uint8(l)
	y = 2
	*(*uint8)(unsafe.Add(a, uint32(b+y))) = uint8(l)
	z = 3
	f = 255
	*(*uint8)(unsafe.Add(a, uint32(b+z))) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(l)
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e+x))))
	*(*uint8)(unsafe.Add(a, uint32(b+5))) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b+6))) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b+7))) = uint8(f)
	A = 4
	*(*uint8)(unsafe.Add(a, uint32(b+A))) = uint8(n)
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e+y))))
	*(*uint8)(unsafe.Add(a, uint32(b+9))) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b+10))) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b+11))) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(b+8))) = uint8(o)
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e+z))))
	*(*uint8)(unsafe.Add(a, uint32(b+13))) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(b+14))) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(b+15))) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(b+12))) = uint8(p)
	B = b + 16
	q = k + A
	if d&-4 != q {
		b = B
		k = q
		goto g
	}
	if u == 0 {
		goto f
	}
	C = B
	D = q
	goto d
}
func Fn22471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, u, g, h, i, H, v, w, j, b, k, x, e, l, y, z int32
	var f, n, A, o, p, B, q, C, D, r, c, E, s, t, I, F int32
	var G int32
	if l4 <= 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if d == 0 {
		goto a
	}
	u = d & 3
	g = l2
	h = l3
	i = l4
b:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(H+g<<2)))
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	j = 0
	if base.B2i32(uint32(d) < 4) == j {
		goto c
	}
	C = w
	D = j
d:
	r = D + v
	c = C
	E = u
e:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint8)(unsafe.Add(a, uint32(c+3))) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(c+2))) = uint8(s)
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(c+t))) = uint8(s)
	I = 255
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(I)
	F = E - t
	if F != 0 {
		r = r + t
		c = c + 4
		E = F
		goto e
	}
f:
	G = 1
	if 2 <= i {
		g = g + G
		h = h + 4
		i = i - G
		goto b
	}
a:
	return
c:
	b = w
	k = j
g:
	x = 3
	e = k + v
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(b+x))) = uint8(l)
	y = 2
	*(*uint8)(unsafe.Add(a, uint32(b+y))) = uint8(l)
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(b+z))) = uint8(l)
	f = 255
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(f)
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e+z))))
	*(*uint8)(unsafe.Add(a, uint32(b+7))) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b+6))) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b+5))) = uint8(n)
	A = 4
	*(*uint8)(unsafe.Add(a, uint32(b+A))) = uint8(f)
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e+y))))
	*(*uint8)(unsafe.Add(a, uint32(b+11))) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b+10))) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b+9))) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b+8))) = uint8(f)
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e+x))))
	*(*uint8)(unsafe.Add(a, uint32(b+15))) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(b+14))) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(b+13))) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(b+12))) = uint8(f)
	B = b + 16
	q = k + A
	if d&-4 != q {
		b = B
		k = q
		goto g
	}
	if u == 0 {
		goto f
	}
	C = B
	D = q
	goto d
}
func Fn22472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, u, g, h, i, H, v, w, j, b, k, x, e, l, y, z int32
	var f, n, A, o, p, B, q, C, D, r, c, E, s, t, I, F int32
	var G int32
	if l4 <= 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if d == 0 {
		goto a
	}
	u = d & 3
	g = l2
	h = l3
	i = l4
b:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(H+g<<2)))
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	j = 0
	if base.B2i32(uint32(d) < 4) == j {
		goto c
	}
	C = w
	D = j
d:
	r = D + v
	c = C
	E = u
e:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint8)(unsafe.Add(a, uint32(c+2))) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(c+3))) = uint8(s)
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(c+t))) = uint8(s)
	I = 255
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(I)
	F = E - t
	if F != 0 {
		r = r + t
		c = c + 4
		E = F
		goto e
	}
f:
	G = 1
	if 2 <= i {
		g = g + G
		h = h + 4
		i = i - G
		goto b
	}
a:
	return
c:
	b = w
	k = j
g:
	x = 2
	e = k + v
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(b+x))) = uint8(l)
	y = 3
	*(*uint8)(unsafe.Add(a, uint32(b+y))) = uint8(l)
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(b+z))) = uint8(l)
	f = 255
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(f)
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e+z))))
	*(*uint8)(unsafe.Add(a, uint32(b+6))) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b+7))) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b+5))) = uint8(n)
	A = 4
	*(*uint8)(unsafe.Add(a, uint32(b+A))) = uint8(f)
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e+x))))
	*(*uint8)(unsafe.Add(a, uint32(b+10))) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b+11))) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b+9))) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b+8))) = uint8(f)
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e+y))))
	*(*uint8)(unsafe.Add(a, uint32(b+14))) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(b+15))) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(b+13))) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(b+12))) = uint8(f)
	B = b + 16
	q = k + A
	if d&-4 != q {
		b = B
		k = q
		goto g
	}
	if u == 0 {
		goto f
	}
	C = B
	D = q
	goto d
}
func Fn22593(m *base.Module, l0 int32) {
	a := m.M
	var o, p, b, q, d, r, s, t, e, u, v, w, x, y, z, A int32
	var B, C, D, f, E, F, G, H, I, J, K, L, N, O, P, Q int32
	var R, S, T, U, V, W, X, Y, Z, g, aa, h, ab, ac, ad, i int32
	var ae, af, ag, c, j, ah, k, l, ai, aj, ak, al, n, am int32
	o = m.G0
	m.G0 = o - 32
	p = m.G0
	if p < 0 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q != 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if x == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if y != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if z == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if A == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	B = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+460)) = B
b:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+448))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.T0[H].(func(*base.Module, int32))(m, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+428))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	m.T0[K].(func(*base.Module, int32))(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if N != 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if O == 0 {
		goto h
	}
i:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	m.T0[T].(func(*base.Module, int32))(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if V != 0 {
		goto j
	}
k:
	g = 0
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aa != 0 {
		goto l
	}
	h = g
m:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.T0[ac].(func(*base.Module, int32, int32))(m, l0, h)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	i = g
n:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+424))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.T0[af].(func(*base.Module, int32, int32))(m, l0, i)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ah != 0 {
		goto o
	}
	k = 1
p:
	l = j + k
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if ai == 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	if ak != 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if al != 0 {
		goto q
	}
	n = 1
r:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n + l
c:
	am = m.G0
	m.G0 = am + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	r = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.T0[s].(func(*base.Module, int32, int32))(m, l0, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = 2
	u = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.T0[v].(func(*base.Module, int32, int32))(m, l0, e)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		i = e
		goto n
	}
a:
	return
d:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if C != 0 {
		goto s
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 46
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	m.T0[E].(func(*base.Module, int32))(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
s:
	D = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+460)) = D
	goto b
h:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+456))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	m.T0[Q].(func(*base.Module, int32))(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto i
j:
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.T0[Y].(func(*base.Module, int32, int32))(m, l0, W)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto k
l:
	h = 3
	goto m
o:
	k = 2
	goto p
q:
	n = 2
	goto r
}
func Fn22737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, c, e, q, f, J, K, L, N, O, P, g, h, i, r, Q int32
	var R, d, j, k, s, l, n, S, b, T, U, V, W, X, Y, Z int32
	var aa, ab, t, u, v, w, x, y, z, A, o, B, C, D, E, F int32
	var G, H, I int32
	p = 0
	if l3 <= p {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	e = *(*int32)(unsafe.Add(a, uint32(c)+52))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if q != 0 {
		goto b
	}
	x = l3 & 7
	if 8 <= uint32(l3) {
		goto c
	}
	C = e
d:
	D = x
	E = C
e:
	F = 1
	G = (E + F) & 15
	H = D - F
	if H != 0 {
		D = H
		E = G
		goto e
	}
	I = G
f:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = I
a:
	return
b:
	f = *(*int32)(unsafe.Add(a, uint32(c)+28))
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	K = *(*int32)(unsafe.Add(a, uint32(f)+4))
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	N = *(*int32)(unsafe.Add(a, uint32(c)+64))
	O = *(*int32)(unsafe.Add(a, uint32(c)+60))
	P = *(*int32)(unsafe.Add(a, uint32(c)+56))
	g = e
	h = p
g:
	i = g << 6
	r = h << 2
	Q = *(*int32)(unsafe.Add(a, uint32(l2+r)))
	R = *(*int32)(unsafe.Add(a, uint32(r+l1)))
	d = R
	j = Q
	k = 0
	s = q
h:
	l = 2
	n = k << (uint(l) % 32)
	S = *(*int32)(unsafe.Add(a, uint32(i+O+n)))
	b = 1
	T = int32(*(*int16)(unsafe.Add(a, uint32(d+l))))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(K+S<<(uint(b)%32)+T<<(uint(b)%32)))))
	V = *(*int32)(unsafe.Add(a, uint32(n+(i+P))))
	W = int32(*(*int16)(unsafe.Add(a, uint32(d))))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(L+V<<(uint(b)%32)+W<<(uint(b)%32)))))
	Y = *(*int32)(unsafe.Add(a, uint32(n+(N+i))))
	Z = int32(*(*int16)(unsafe.Add(a, uint32(d+4))))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(J+Y<<(uint(b)%32)+Z<<(uint(b)%32)))))
	ab = U + X + aa
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(ab)
	t = s - b
	if t != 0 {
		d = d + 6
		j = j + l
		k = (k + b) & 15
		s = t
		goto h
	}
	u = 1
	v = (g + u) & 15
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = v
	w = h + u
	if w != l3 {
		g = v
		h = w
		goto g
	}
	goto a
c:
	y = e & 15
	z = l3 & 2147483640
i:
	A = 8
	o = y ^ A
	B = z - A
	if B != 0 {
		y = o
		z = B
		goto i
	}
	if x == 0 {
		I = o
		goto f
	}
	C = o
	goto d
}
func Fn24361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, aa, b, ab, F, ac, ad, ae, af, ag, ah, z, ai, G, aj, H int32
	var I, ak, al, am, f, J, i, j, K, e, k, l, n, c, o, L int32
	var g, an, p, A, q, h, r, ao, ap, B, aq, s, C, N, O, P int32
	var Q, R, S, T, d, U, V, W, ar, as, t, u, v, w, x, y int32
	var X, Y, at, au, Z, D, av, aw, ax, ay int32
	_, _, _, _, _ = af, ak, at, av, ax
	E = l1
	aa = m.G0
	b = aa - 128
	m.G0 = b
	ab = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+68)) = uint16(ab)
	F = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	ac = int32(uint32(E) >> 16)
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ac)
	ad = Fn26628(m, b - -64, b, 0, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(E)
	af = Fn26628(m, ad, b, 0, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(ah)
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	z = Fn26074(m, l2, 1, b, l3)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	G = 0
	aj = *(*int32)(unsafe.Add(a, uint32(z)+8))
	H = int32(*(*int16)(unsafe.Add(a, uint32(z)+4)))
	if H < G {
		goto e
	}
	I = H >> 5
f:
	ak = Fn26686(m, b - -64, z, G, I)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < am {
		D = -1
		goto d
	}
	f = int32(*(*int16)(unsafe.Add(a, uint32(l0)+240)))
	J = 5
	i = f >> (uint(J) % 32)
	j = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(b)+68)))
	e = base.I32_extend16_s(K)
	k = e >> (uint(J) % 32)
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	n = l0 + 236
	if K&1 != 0 {
		t = e
		u = l
		v = k
		w = f
		x = i
		y = j
		goto c
	}
	if e < 0 {
		goto g
	}
	c = k
h:
	if c < 0 {
		t = e
		u = l
		v = k
		w = f
		x = i
		y = j
		goto c
	}
	o = c & (c >> 31)
	L = c - o
	if uint32(c) < uint32(L) {
		goto i
	}
	g = L
j:
	if g == 0 {
		t = e
		u = l
		v = k
		w = f
		x = i
		y = j
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if e&2 != 0 {
		goto k
	}
	p = an
l:
	A = 0
	if f < A {
		goto m
	}
	q = i
n:
	h = -1
	if g == 0 {
		d = h
		goto b
	}
	if o < 0 {
		d = h
		goto b
	}
	if p == 0 {
		d = h
		goto b
	}
	r = int32(*(*int16)(unsafe.Add(a, uint32(n)+4)))
	if r&1 != 0 {
		d = h
		goto b
	}
	if g < 0 {
		goto o
	}
p:
	ap = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if r&2 != 0 {
		goto q
	}
	B = ap
r:
	aq = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if r < 0 {
		goto s
	}
	s = r >> 5
t:
	if A < s {
		goto u
	}
	C = s
v:
	N = s - C
	if q < N {
		goto w
	}
	O = N
x:
	P = 0
	if P <= q {
		goto y
	}
	Q = P
z:
	R = 1
	S = Fn26890(m, B+C<<1, Q, p+o<<(uint(R)%32), g)
	a = m.M
	if S != 0 {
		goto A
	}
	T = -1
B:
	d = T
b:
	if 0 <= d {
		D = d
		goto d
	}
	U = int32(*(*int16)(unsafe.Add(a, uint32(b)+68)))
	V = 5
	W = int32(*(*int16)(unsafe.Add(a, uint32(l0)+240)))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	as = *(*int32)(unsafe.Add(a, uint32(b)+72))
	t = U
	u = as
	v = U >> (uint(V) % 32)
	w = W
	x = W >> (uint(V) % 32)
	y = ar
c:
	X = 0
	if t < X {
		goto C
	}
	Y = v
D:
	at = Fn26686(m, n, b - -64, X, Y)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if w < 0 {
		goto E
	}
	Z = x
F:
	D = Z
d:
	av = Fn26647(m, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = Fn26647(m, b - -64)
	a = m.M
	ay = m.ExcPending
	if ay == 0 {
		m.G0 = b + 128
		return D
	}
a:
	return 0
e:
	I = aj
	goto f
g:
	c = l
	goto h
i:
	g = c
	goto j
k:
	p = b + 70
	goto l
m:
	q = j
	goto n
o:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(p+o<<1))))
	if ao == 0 {
		d = h
		goto b
	}
	goto p
q:
	B = l0 + 242
	goto r
s:
	s = aq
	goto t
u:
	C = A
	goto v
w:
	O = q
	goto x
y:
	Q = O
	goto z
A:
	T = (S - B) >> (uint(R) % 32)
	goto B
C:
	Y = u
	goto D
E:
	Z = y
	goto F
}
func Fn24640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var L, ah, b, ai, x, c, N, o, h, p, i, aj, d, q, ak, y int32
	var al, O, P, z, am, A, r, an, Q, R, ao, S, ap, B, s, T int32
	var aq, U, ar, as, f, at, j, t, V, W, X, au, av, aw, ax, ay int32
	var g, k, az, e, u, aA, C, aB, Y, Z, D, aC, E, v, aD, aa int32
	var ab, aE, ac, aF, F, w, ad, aG, ae, aH, aI, l, G, H, I, aJ int32
	var aK, n, J, K, af, aL, aM, aN, aO, aP, aQ, aR, ag, aS, aT int32
	_, _, _, _, _, _ = ao, at, aw, aE, aJ, aS
	L = 0
	ah = m.G0
	b = ah - 208
	m.G0 = b
	ai = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+148)) = uint16(ai)
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 24307284
	x = base.B2i32(l2 == 7)
	if l4 <= x {
		goto e
	}
	c = l3 + x<<6
	N = -1
	o = x
	h = L
	p = L
m:
	i = 0
	aj = m.G0
	d = aj - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	q = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if q&17 != 0 {
		y = i
		goto f
	}
	if q&2 != 0 {
		y = l0 + 6
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = ak
f:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q < 0 {
		goto n
	}
	O = q >> 5
o:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	z = base.I32_extend16_s(P)
	if P&17 != 0 {
		A = i
		goto g
	}
	if z&2 != 0 {
		goto p
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+16))
	A = am
g:
	r = 0
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z < r {
		goto q
	}
	Q = z >> 5
r:
	R = 0
	ao = Fn26873(m, y+l1<<1, O-l1, A, Q, R, d+8, d+4, d+12)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if B < R {
		goto s
	}
	s = B >> 5
t:
	if S != s {
		goto u
	}
v:
	as = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = as
b:
	m.G0 = d + 16
	at = base.B2i32(h < f)
	if h < f {
		goto w
	}
	j = h
x:
	if h < f {
		goto y
	}
	t = N
z:
	if l5 != 0 {
		goto A
	}
	n = t
	J = j
	K = p
B:
	af = o + 1
	if l4 != af {
		c = c - -64
		N = n
		o = af
		h = J
		p = K
		goto m
	}
	if n < 0 {
		goto e
	}
	if 23 < l2 {
		goto h
	}
	if l2 != 2 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l6)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL-4)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	aO = *(*int32)(unsafe.Add(a, _consts[161]))
	if aN != aO {
		goto c
	}
	if n != 13 {
		goto c
	}
	Fn22825(m, l6, 2, 6)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
i:
	if l5 == 0 {
		goto h
	}
	Fn22825(m, l6, 22, K)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
h:
	ag = l1 + J
C:
	aS = Fn26647(m, b+144)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	m.G0 = b + 208
	return ag
e:
	ag = 0 - l1
	goto C
n:
	O = al
	goto o
p:
	A = c + 6
	goto g
q:
	Q = an
	goto r
s:
	s = ap
	goto t
u:
	if s == 0 {
		f = r
		goto b
	}
	T = s - 1
	if S != T {
		f = r
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if B&2 != 0 {
		goto D
	}
	U = aq
E:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1+U))))
	if ar != 46 {
		f = r
		goto b
	}
	goto v
D:
	U = c + 6
	goto E
w:
	j = f
	goto x
y:
	t = o
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	V = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(V)
	W = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(V)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W
	X = 1
	Fn25954(m, b+8, l5, X, X, b+140)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn25955(m, b+8, c, b+76, b+140)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = Fn25953(m, b+8)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if 0 < ay {
		G = t
		H = j
		I = p
		goto j
	}
	g = b + 76
	k = 0
	az = m.G0
	e = az - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	u = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if u&17 != 0 {
		C = k
		goto k
	}
	if u&2 != 0 {
		C = l0 + 6
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = aA
k:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 0 {
		goto F
	}
	Y = u >> 5
G:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	D = base.I32_extend16_s(Z)
	if Z&17 != 0 {
		E = k
		goto l
	}
	if D&2 != 0 {
		goto H
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g)+16))
	E = aC
l:
	v = 0
	aD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if D < v {
		goto I
	}
	aa = D >> 5
J:
	ab = 0
	aE = Fn26873(m, C+l1<<1, Y-l1, E, aa, ab, e+8, e+4, e+12)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	F = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if F < ab {
		goto K
	}
	w = F >> 5
L:
	if ac != w {
		goto M
	}
N:
	aI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	l = aI
d:
	m.G0 = e + 16
	if l <= j {
		G = t
		H = j
		I = p
		goto j
	}
	G = o
	H = l
	I = 1
j:
	aJ = Fn26647(m, b+76)
	a = m.M
	aK = m.ExcPending
	if aK == 0 {
		n = G
		J = H
		K = I
		goto B
	}
a:
	return 0
F:
	Y = aB
	goto G
H:
	E = b + 82
	goto l
I:
	aa = aD
	goto J
K:
	w = aF
	goto L
M:
	if w == 0 {
		l = v
		goto d
	}
	ad = w - 1
	if ac != ad {
		l = v
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if F&2 != 0 {
		goto O
	}
	ae = aG
P:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(ad<<1+ae))))
	if aH != 46 {
		l = v
		goto d
	}
	goto N
O:
	ae = b + 82
	goto P
c:
	Fn22825(m, l6, l2, n+base.B2i32(l2 == 1))
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn24728(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aZ, b, a0, a1, a2, ab, i, j, u, k, a3, v, a4, l, ac, ad int32
	var w, ae, af, ag, ah, ai, aj, c, a5, ak, x, a6, d, a7, al, y int32
	var n, z, am, an, ao, A, ap, B, C, a8, a9, D, E, ba, aq, o int32
	var ar, bb, F, G, bc, p, H, as, at, au, av, aw, ax, I, bd, be int32
	var ay, q, J, bf, e, bg, az, K, r, aA, aB, L, aC, aD, aE, N int32
	var aF, O, P, bh, bi, bj, bk, bl, bm, aG, Q, f, bn, g, bo, aH int32
	var R, s, S, aI, aJ, aK, T, aL, U, V, bp, bq, br, bs, bt, bu int32
	var aM, bv, aN, aO, bw, bx, by, bz, aP, aQ, bA, h, bB, aR, W, t int32
	var aS, aT, X, aU, Y, aV, Z, aa, bC, bD, aW, bE, aX, aY, bF, bG int32
	var bH, bI, bJ, bK int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = a8, bd, bh, bj, bl, bp, br, bt, bw, by, bC, bF, bH, bJ
	aZ = m.G0
	b = aZ - 144
	m.G0 = b
	Fn26629(m, l1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < a1 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ab = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if ab < 0 {
		goto g
	}
	i = ab >> 5
h:
	j = i & (i >> 31)
	u = i - j
	k = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if k&1 != 0 {
		c = -1
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k&2 != 0 {
		goto j
	}
	v = a3
k:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k < 0 {
		goto l
	}
	l = k >> 5
m:
	if j < l {
		goto n
	}
	ac = l
o:
	ad = 0
	if ad <= j {
		goto p
	}
	w = ad
q:
	ae = l - w
	if u < ae {
		goto r
	}
	af = ae
s:
	ag = 0
	if ag <= u {
		goto t
	}
	ah = ag
u:
	ai = Fn26890(m, v+w<<1, ah, 23939138, 2)
	a = m.M
	if ai != 0 {
		goto v
	}
	aj = -1
w:
	c = aj
i:
	if c < 0 {
		goto x
	}
	a5 = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(a5)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 24307284
	ak = 16
	x = 0
	a6 = m.G0
	d = a6 - ak
	m.G0 = d
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	al = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	y = base.I32_extend16_s(al)
	if y < x {
		goto y
	}
	n = y >> 5
z:
	if x < n {
		goto A
	}
	z = n
B:
	if al&17 == 0 {
		goto C
	}
D:
	B = -2
	C = l0 + 6
c:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = C + z<<1
	a8 = Fn26636(m, b+ak, 0, d+12, B)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a9
	m.G0 = d + 16
	D = b + 16
	E = 0
	ba = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aq = int32(*(*int16)(unsafe.Add(a, uint32(b)+20)))
	if aq < E {
		goto E
	}
	o = aq >> 5
F:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(D)+4)))
	if ar&1 != 0 {
		goto G
	}
	bb = *(*int32)(unsafe.Add(a, uint32(D)+16))
	F = base.I32_extend16_s(ar)
	if F&2 != 0 {
		goto H
	}
	G = bb
I:
	bc = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if F < 0 {
		goto J
	}
	p = F >> 5
K:
	if E < p {
		goto L
	}
	H = p
M:
	as = p - H
	if o < as {
		goto N
	}
	at = as
O:
	au = 0
	if au <= o {
		goto P
	}
	av = au
Q:
	aw = Fn26895(m, G+H<<1, 72, av)
	a = m.M
	if aw != 0 {
		goto R
	}
	ax = -1
S:
	I = ax
T:
	bd = Fn26647(m, b+16)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if 0 <= I {
		goto U
	}
V:
	aG = 16
	Q = 0
	f = c + 2
	bn = m.G0
	g = bn - aG
	m.G0 = g
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	R = base.I32_extend16_s(aH)
	if R < Q {
		goto W
	}
	s = R >> 5
X:
	if Q < s {
		goto Y
	}
	S = s
Z:
	if aH&17 == 0 {
		goto aa
	}
ab:
	U = -2
	V = l0 + 6
d:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = V + S<<1
	bp = Fn26636(m, b+aG, 0, g+12, U)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bq
	m.G0 = g + 16
	br = Fn26641(m, l1, b+16, 0)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = Fn26647(m, b+16)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	aM = 0
	bv = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aN = int32(*(*int16)(unsafe.Add(a, uint32(b)+84)))
	if aN < aM {
		goto ac
	}
	aO = aN >> 5
ad:
	bw = Fn26686(m, l1, b+80, aM, aO)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = Fn26628(m, l1, 23939144, 0, -1)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 23939144
	aP = 16
	aQ = 2147483647
	bA = m.G0
	h = bA - aP
	m.G0 = h
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	W = base.I32_extend16_s(aR)
	if W < 0 {
		goto ae
	}
	t = W >> 5
af:
	if f < t {
		goto ag
	}
	aS = t
ah:
	aT = 0
	if aT <= f {
		goto ai
	}
	X = aT
aj:
	if aR&17 == 0 {
		goto ak
	}
al:
	Z = -2
	aa = l0 + 6
e:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aa + X<<1
	bC = Fn26636(m, b+aP, 0, h+12, Z)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bD
	m.G0 = h + 16
	aW = 0
	bE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aX = int32(*(*int16)(unsafe.Add(a, uint32(b)+20)))
	if aX < aW {
		goto am
	}
	aY = aX >> 5
an:
	bF = Fn26686(m, l1, b+16, aW, aY)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = Fn26647(m, b+16)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = Fn26647(m, b+80)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
b:
	m.G0 = b + 144
	return
a:
	return
g:
	i = a2
	goto h
j:
	v = l0 + 6
	goto k
l:
	l = a4
	goto m
n:
	ac = j
	goto o
p:
	w = ac
	goto q
r:
	af = u
	goto s
t:
	ah = af
	goto u
v:
	aj = (ai - v) >> 1
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto b
y:
	n = a7
	goto z
A:
	z = x
	goto B
C:
	am = n - z
	if c < am {
		goto ao
	}
	an = am
ap:
	ao = 0
	if ao <= c {
		goto aq
	}
	A = ao
ar:
	if y&2 != 0 {
		goto as
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ap != 0 {
		B = A
		C = ap
		goto c
	}
	goto D
ao:
	an = c
	goto ap
aq:
	A = an
	goto ar
as:
	B = A
	C = l0 + 6
	goto c
E:
	o = ba
	goto F
G:
	I = -1
	goto T
H:
	G = b + 22
	goto I
J:
	p = bc
	goto K
L:
	H = E
	goto M
N:
	at = o
	goto O
P:
	av = at
	goto Q
R:
	ax = (aw - G) >> 1
	goto S
U:
	ay = 16
	q = I + 1
	J = c - q
	bf = m.G0
	e = bf - ay
	m.G0 = e
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	K = base.I32_extend16_s(az)
	if K < 0 {
		goto at
	}
	r = K >> 5
au:
	if q < r {
		goto av
	}
	aA = r
aw:
	aB = 0
	if aB <= q {
		goto ax
	}
	L = aB
ay:
	if az&17 == 0 {
		goto az
	}
aA:
	O = -2
	P = l0 + 6
f:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = P + L<<1
	bh = Fn26636(m, b+ay, 0, e+12, O)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bi
	m.G0 = e + 16
	bj = Fn26655(m, b+80, b+16)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = Fn26647(m, b+16)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto V
at:
	r = bg
	goto au
av:
	aA = q
	goto aw
ax:
	L = aA
	goto ay
az:
	aC = r - L
	if J < aC {
		goto aB
	}
	aD = aC
aC:
	aE = 0
	if aE <= J {
		goto aD
	}
	N = aE
aE:
	if K&2 != 0 {
		goto aF
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aF != 0 {
		O = N
		P = aF
		goto f
	}
	goto aA
aB:
	aD = J
	goto aC
aD:
	N = aD
	goto aE
aF:
	O = N
	P = l0 + 6
	goto f
W:
	s = bo
	goto X
Y:
	S = Q
	goto Z
aa:
	aI = s - S
	if f < aI {
		goto aG
	}
	aJ = aI
aH:
	aK = 0
	if aK <= f {
		goto aI
	}
	T = aK
aJ:
	if R&2 != 0 {
		goto aK
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aL != 0 {
		U = T
		V = aL
		goto d
	}
	goto ab
aG:
	aJ = f
	goto aH
aI:
	T = aJ
	goto aJ
aK:
	U = T
	V = l0 + 6
	goto d
ac:
	aO = bv
	goto ad
ae:
	t = bB
	goto af
ag:
	aS = f
	goto ah
ai:
	X = aS
	goto aj
ak:
	aU = t - X
	if aQ < aU {
		goto aL
	}
	Y = aU
aM:
	if W&2 != 0 {
		goto aN
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aV != 0 {
		Z = Y
		aa = aV
		goto e
	}
	goto al
aL:
	Y = aQ
	goto aM
aN:
	Z = Y
	aa = l0 + 6
	goto e
am:
	aY = bE
	goto an
}
func Fn25379(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, z, c, A, B, C, D, k, l, n, o, p, E, i, q, r int32
	var e, s, F, t, G, f, j, u, d, g, H, I, J, v, h, K int32
	var L, w, x, N, y int32
	b = l1
	z = m.G0
	c = z - 16
	m.G0 = c
	if uint32(b) <= 64 {
		goto c
	}
	if 16777216 <= uint32(b) {
		goto d
	}
	if uint32(b) <= 6911 {
		goto e
	}
	l = int32(uint32(b) >> 16)
	if uint32(b) <= 1179647 {
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(l)
	n = 126
	o = c + 13
	p = 3
g:
	E = int32(uint32(b) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(E)
	i = p
	q = n
h:
	*(*uint8)(unsafe.Add(a, uint32(c+11+i))) = uint8(b)
	r = 1
	e = i + r
	s = q << (uint(r) % 32)
i:
	F = s | l2
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(F)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if t == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = G + e
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j < f {
		goto j
	}
	w = j
	x = t
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = f
	if e == 0 {
		goto a
	}
	base.MemoryCopy(m, x+(w-f), c+11, e)
a:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	y = N
l:
	m.G0 = c + 16
	return y
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+60))
	C = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, b<<1+32|l2)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		y = C
		goto l
	}
b:
	return 0
d:
	k = 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = int32(uint32((b^base.I32_rotr(b, int32(16)))&-16711936)>>(uint(k)%32)) ^ base.I32_rotr(b, k)
	e = 5
	s = 254
	goto i
e:
	i = 1
	q = int32(uint32(b)>>8) + 81
	goto h
f:
	n = l + 108
	o = c + 12
	p = 2
	goto g
j:
	u = j
m:
	d = u << 1
	if d <= f {
		u = d
		goto m
	}
	g = Fn25405(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if g == 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h != 0 {
		goto o
	}
p:
	Fn25407(m, v)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
	w = d
	x = g
	goto k
n:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn25407(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 0
	goto a
o:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	base.MemoryCopy(m, g+(d-h), v+(K-h), h)
	goto p
}
func Fn25840(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, aD, v, aE, J, K, d, w, L, aF, n, N, aG, aH, aI, aJ int32
	var aK, O, aL, P, aM, Q, R, aN, j, x, aO, e, aP, aQ, o, p int32
	var aR, y, z, aS, A, S, c, T, U, V, h, W, X, aT, B, aU int32
	var Y, Z, f, C, aa, aV, q, ab, aW, aX, aY, aZ, a0, ac, a1, ad int32
	var a2, ae, af, a3, k, D, a4, i, a5, r, a6, a7, ag, ah, ai, a8 int32
	var E, a9, aj, ak, g, F, al, ba, s, am, bb, bc, bd, be, bf, an int32
	var bg, ao, bh, ap, aq, bi, l, G, bj, b, ar, as, at, bk, H, bl int32
	var bm, au, av, bn, bo, I, bp, aw, bq, br, bs, bt, ax, ay, az, bu int32
	var t, aA, bv, bw, aB, aC int32
	var bx, by, bz, bA int64
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(v)+8))
	J = int32(*(*int16)(unsafe.Add(a, uint32(v)+4)))
	if J < 0 {
		goto s
	}
	K = J >> 5
t:
	if K <= u {
		goto u
	}
	d = Fn26664(m, v, u)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d&-2048 == 55296 {
		goto v
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aI = Fn26667(m, aG, aH, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aI
	switch d - 10 {
	case 0:
		goto w
	case 1, 2:
		goto x
	case 3:
		goto e
	default:
	}
	if d == 133 {
		goto e
	}
	if d == 8232 {
		goto e
	}
x:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	e = d
b:
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(aP)
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if e == 39 {
		goto y
	}
	r = e
z:
	if r == -1 {
		goto l
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if a6 != 0 {
		goto A
	}
	ag = l0 + 12
	if r != 35 {
		I = r
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+8))
B:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	aj = int32(*(*int16)(unsafe.Add(a, uint32(E)+4)))
	if aj < 0 {
		goto C
	}
	ak = aj >> 5
D:
	if ak <= ai {
		goto E
	}
	g = Fn26664(m, E, ai)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g&-2048 == 55296 {
		goto F
	}
	bb = *(*int32)(unsafe.Add(a, uint32(F)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bd = Fn26667(m, bb, bc, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bd
	switch g - 10 {
	case 0:
		goto G
	case 1, 2:
		goto H
	case 3:
		goto f
	default:
	}
	if g == 133 {
		goto f
	}
	if g == 8232 {
		goto f
	}
H:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = be + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	b = g
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	ar = 1
	as = b + ar
	if ar<<(uint(as)%32)&18433 != 0 {
		goto I
	}
	at = 0
J:
	if at != 0 {
		goto n
	}
	if b == 8232 {
		goto n
	}
	if b != 133 {
		goto B
	}
n:
	bk = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bk-1 <= ah {
		I = b
		goto m
	}
	H = ah
K:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn26682(m, bl+20, H, 32)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto o
	}
	au = 1
	av = H + au
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if av < bn-au {
		H = av
		goto K
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = bo
m:
	if I != 92 {
		goto l
	}
	bp = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(bp)
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+16))
	bs = Fn26657(m, br, ag)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = bs
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aw != ax {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(az)))
	if 0 < bu {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = 66049
	t = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	if t == 0 {
		goto h
	}
	aA = 0
	*(*uint16)(unsafe.Add(a, uint32(t)+40)) = uint16(aA)
	*(*uint16)(unsafe.Add(a, uint32(t)+8)) = uint16(aA)
	bA = *(*int64)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(t))) = bA
h:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bv + (ax - aw)
l:
	return
s:
	K = aE
	goto t
u:
	e = -1
	goto b
v:
	L = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 0 < aF {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = 12
	n = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if n == 0 {
		goto M
	}
	N = 0
	*(*uint16)(unsafe.Add(a, uint32(n)+40)) = uint16(N)
	*(*uint16)(unsafe.Add(a, uint32(n)+8)) = uint16(N)
	bx = *(*int64)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(n))) = bx
	e = -1
	goto b
L:
	e = -1
	goto b
M:
	e = -1
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	e = d
	goto b
e:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = O
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	P = aL + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = P
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aM == O {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 0 < aN {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = 66056
	j = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if j == 0 {
		goto p
	}
	x = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+40)) = uint16(x)
	*(*uint16)(unsafe.Add(a, uint32(j)+8)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(j))) = P
p:
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(aO)
	goto i
w:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aK == 13 {
		goto i
	}
	goto e
N:
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(bw)
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aB != 0 {
		goto O
	}
	aC = 40
P:
	*(*int32)(unsafe.Add(a, uint32(l1))) = aC
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(base.B2i32(aB == 0))
	return
y:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(o)+8))
	y = int32(*(*int16)(unsafe.Add(a, uint32(o)+4)))
	if y < 0 {
		goto Q
	}
	z = y >> 5
R:
	if uint32(z) <= uint32(p) {
		h = 65535
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if y&2 != 0 {
		goto S
	}
	A = aS
T:
	S = A + p<<1
	c = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	if c&63488 != 55296 {
		h = c
		goto a
	}
	if c&1024 == 0 {
		goto U
	}
	if p <= 0 {
		h = c
		goto a
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(S-2))))
	if V&64512 != 55296 {
		h = c
		goto a
	}
	h = c + V<<10 - 56613888
a:
	W = h
V:
	if W != 39 {
		goto N
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(B)+8))
	Y = int32(*(*int16)(unsafe.Add(a, uint32(B)+4)))
	if Y < 0 {
		goto W
	}
	Z = Y >> 5
X:
	if Z <= X {
		goto Y
	}
	f = Fn26664(m, B, X)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f&-2048 == 55296 {
		goto Z
	}
	aW = *(*int32)(unsafe.Add(a, uint32(C)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aY = Fn26667(m, aW, aX, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aY
	switch f - 10 {
	case 0:
		goto aa
	case 1, 2:
		goto ab
	case 3:
		goto g
	default:
	}
	if f == 133 {
		goto g
	}
	if f == 8232 {
		goto g
	}
ab:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aZ + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	i = f
d:
	a5 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(a5)
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	r = i
	goto z
Q:
	z = aR
	goto R
S:
	A = o + 6
	goto T
U:
	T = p + 1
	if T == z {
		h = c
		goto a
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(A+T<<1))))
	if U&64512 != 56320 {
		h = c
		goto a
	}
	W = c<<10 + U - 56613888
	goto V
W:
	Z = aU
	goto X
Y:
	i = -1
	goto d
Z:
	aa = *(*int32)(unsafe.Add(a, uint32(C)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 0 < aV {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = 12
	q = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if q == 0 {
		goto ad
	}
	ab = 0
	*(*uint16)(unsafe.Add(a, uint32(q)+40)) = uint16(ab)
	*(*uint16)(unsafe.Add(a, uint32(q)+8)) = uint16(ab)
	by = *(*int64)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(q))) = by
	i = -1
	goto d
ac:
	i = -1
	goto d
ad:
	i = -1
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	i = f
	goto d
g:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ac
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ad = a1 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ad
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if a2 == ac {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 0 < a3 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = 66056
	k = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if k == 0 {
		goto q
	}
	D = 0
	*(*uint16)(unsafe.Add(a, uint32(k)+40)) = uint16(D)
	*(*uint16)(unsafe.Add(a, uint32(k)+8)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
q:
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(a4)
	goto j
aa:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if a0 == 13 {
		goto j
	}
	goto g
A:
	a7 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(a7)
	return
C:
	ak = a9
	goto D
E:
	b = -1
	goto c
F:
	al = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(al)))
	if 0 < ba {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = 12
	s = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if s == 0 {
		goto af
	}
	am = 0
	*(*uint16)(unsafe.Add(a, uint32(s)+40)) = uint16(am)
	*(*uint16)(unsafe.Add(a, uint32(s)+8)) = uint16(am)
	bz = *(*int64)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(s))) = bz
	b = -1
	goto c
ae:
	b = -1
	goto c
af:
	b = -1
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	b = g
	goto c
f:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = an
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ao = bg + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ao
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if bh == an {
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 0 < bi {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = 66056
	l = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	if l == 0 {
		goto r
	}
	G = 0
	*(*uint16)(unsafe.Add(a, uint32(l)+40)) = uint16(G)
	*(*uint16)(unsafe.Add(a, uint32(l)+8)) = uint16(G)
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
r:
	bj = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(bj)
	goto k
G:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bf == 13 {
		goto k
	}
	goto f
I:
	at = base.B2i32(uint32(as) <= 14)
	goto J
o:
	return
O:
	aC = 41
	goto P
}
func Fn25989(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, C, i, j, k, b, l, n, D, f, o, d, g, E, F, G int32
	var H, p, q, c, r, I, J, K, L, N, O, P, Q, R, S, T int32
	var s, U, t, e, h, u, v, w, V, W, x, y, X, Y, Z, aa int32
	var ab, ac, ad, z, ae, A, af int32
	_, _ = L, Z
	B = m.G0
	m.G0 = B - 32
	C = m.G0
	if C < 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	j = i<<2 + l0
	k = 12
	b = *(*int32)(unsafe.Add(a, uint32(j+k)))
	l = l0 + k
	if b != 0 {
		goto d
	}
	n = l
e:
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	f = j + 8
	o = i
f:
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 <= g {
		goto b
	}
	if D <= g {
		goto g
	}
h:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+20))
	m.T0[G].(func(*base.Module, int32, int32))(m, d, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	p = 1
	q = o - p
	if p < q {
		f = f - 4
		o = q
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	r = c - 1
	if b == 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+20))
	m.T0[P].(func(*base.Module, int32, int32))(m, b, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
j:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l0+r<<1+60))))
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+60))
	s = m.T0[T].(func(*base.Module, int32, int32) int32)(m, l1, R)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	if 2 <= c {
		goto k
	}
l:
	af = m.G0
	m.G0 = af + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	n = b + 8
	goto e
g:
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	if g <= E {
		goto b
	}
	goto h
a:
	return
i:
	I = *(*int32)(unsafe.Add(a, uint32(l0+r<<2+40)))
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+68))
	L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, l1, I, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto j
k:
	t = 1
	e = c<<2 + l0 + 32
	h = c<<(uint(t)%32) + l0 + 56
	u = s
	v = c - t
m:
	w = *(*int32)(unsafe.Add(a, uint32(e-24)))
	if w == 0 {
		goto n
	}
	W = *(*int32)(unsafe.Add(a, uint32(w)+8))
	x = u - W
	y = 0
o:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+68))
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, l1, x, y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+60))
	z = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, l1, ab)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z
	A = v - 1
	if 0 < A {
		e = e - 4
		h = h - 2
		u = z
		v = A
		goto m
	}
	goto l
n:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	x = V
	y = 1
	goto o
}
func Fn26323(m *base.Module) int32 {
	a := m.M
	var b, r, s, d, t, e, u, f, v, g, w, h, x, i, y, j int32
	var z, k, A, l, B, n, C, o, D, c, p, E, F, q int32
c:
	b = *(*int32)(unsafe.Add(a, _consts[162]))
	if b != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, _consts[163]))
	if d != 0 {
		goto e
	}
f:
	e = *(*int32)(unsafe.Add(a, _consts[164]))
	if e != 0 {
		goto g
	}
h:
	f = *(*int32)(unsafe.Add(a, _consts[165]))
	if f != 0 {
		goto i
	}
j:
	g = *(*int32)(unsafe.Add(a, _consts[166]))
	if g != 0 {
		goto k
	}
l:
	h = *(*int32)(unsafe.Add(a, _consts[167]))
	if h != 0 {
		goto m
	}
n:
	i = *(*int32)(unsafe.Add(a, _consts[168]))
	if i != 0 {
		goto o
	}
p:
	j = *(*int32)(unsafe.Add(a, _consts[169]))
	if j != 0 {
		goto q
	}
r:
	k = *(*int32)(unsafe.Add(a, _consts[170]))
	if k != 0 {
		goto s
	}
t:
	l = *(*int32)(unsafe.Add(a, _consts[171]))
	if l != 0 {
		goto u
	}
v:
	n = *(*int32)(unsafe.Add(a, _consts[172]))
	if n != 0 {
		goto w
	}
x:
	o = *(*int32)(unsafe.Add(a, _consts[173]))
	if o != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, _consts[174])) = 0
	c = *(*int32)(unsafe.Add(a, _consts[175]))
	if c != 0 {
		goto A
	}
B:
	q = 0
	*(*int32)(unsafe.Add(a, _consts[176])) = q
	*(*int32)(unsafe.Add(a, _consts[175])) = q
	return 1
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[162])) = r
	Fn24872(m, b)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto c
	}
a:
	return 0
e:
	Fn26328(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[163])) = 0
	goto f
g:
	Fn26328(m, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[164])) = 0
	goto h
i:
	Fn26328(m, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[165])) = 0
	goto j
k:
	Fn26328(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[166])) = 0
	goto l
m:
	Fn26328(m, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[167])) = 0
	goto n
o:
	Fn26328(m, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[168])) = 0
	goto p
q:
	Fn26328(m, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[169])) = 0
	goto r
s:
	Fn26328(m, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[170])) = 0
	goto t
u:
	Fn26328(m, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[171])) = 0
	goto v
w:
	Fn26328(m, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[172])) = 0
	goto x
y:
	Fn26371(m, o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[173])) = 0
	goto z
A:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p != 0 {
		goto C
	}
b:
	Fn24872(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto B
C:
	Fn26371(m, p)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn26343(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, p, q, r, s, t, e, b, u, f, v, g, w, h, x, i int32
	var y, j, z, k, A, l, B, n, C, o, D, E, F, G, c, H int32
	var I int32
	var J, K, L int64
	d = Fn26355(m, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q <= 0 {
		goto d
	}
e:
	return
c:
	return
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	H = *(*int32)(unsafe.Add(a, _consts[177]))
	Fn27779(m, H)
	a = m.M
	Fn26125(m, 23, 18016)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	return
d:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	J = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(d))) = K
	L = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = L
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = s
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(r)
	Fn26494(m, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[178]))
	if e == 0 {
		goto f
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if b == u {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[179]))
	if f == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if v == b {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[180]))
	if g == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if w == b {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[181]))
	if h == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if x == b {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[182]))
	if i == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if y == b {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[183]))
	if j == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if z == b {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[184]))
	if k == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if A == b {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[185]))
	if l == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if B == b {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[186]))
	if n == 0 {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if C == b {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[187]))
	if o == 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if D == b {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[177]))
	Fn27779(m, E)
	a = m.M
p:
	Fn25407(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	goto e
f:
	c = 25707328
	goto a
b:
	F = *(*int32)(unsafe.Add(a, _consts[177]))
	Fn27779(m, F)
	a = m.M
	goto p
g:
	c = 25707332
	goto a
h:
	c = 25707336
	goto a
i:
	c = 25707340
	goto a
j:
	c = 25707344
	goto a
k:
	c = 25707348
	goto a
l:
	c = 25707352
	goto a
m:
	c = 25707356
	goto a
n:
	c = 25707360
	goto a
o:
	c = 25707364
	goto a
}
func Fn26524(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, G, H, t, u, o, v, w, d, I, b, J, x, y, h, z int32
	var p, K, i, j, A, f, q, e, L, c, N, B, k, C, D, r int32
	var O, l, n, E, g, s int32
	_, _ = K, O
	if uint32(l1) <= 255 {
		goto d
	}
	if uint32(l1) <= 2047 {
		goto e
	}
	if base.B2i32(l1&-8192 != 57344)&base.B2i32(55296 <= uint32(l1)) == 0 {
		goto f
	}
	if 1114111 < uint32(l1) {
		s = 0
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+848))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+828))
	L = *(*int32)(unsafe.Add(a, uint32(q+e<<2)))
	if l1 < L {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+844))
	if c <= e {
		g = c
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(q+c<<2-4)))
	if N <= l1 {
		g = c
		goto a
	}
	B = (e + c) >> 1
	if B == e {
		g = c
		goto a
	}
	k = B
	C = e
	D = c
h:
	r = *(*int32)(unsafe.Add(a, uint32(q+k<<2)))
	O = base.B2i32(l1 < r)
	if l1 < r {
		goto i
	}
	l = k
j:
	if l1 < r {
		goto k
	}
	n = D
l:
	E = (l + n) >> 1
	if l != E {
		k = E
		C = l
		D = n
		goto h
	}
	g = n
a:
	s = g & 1
c:
	return base.I32_extend8_s(s)
d:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0+l1)+4)))
	return base.I32_extend8_s(F)
e:
	G = *(*int32)(unsafe.Add(a, uint32(l0+l1&63<<2)+264))
	return base.I32_extend8_s(int32(uint32(G)>>(uint(int32(uint32(l1)>>6))%32)) & 1)
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0+int32(uint32(l1)>>4)&252)+520))
	t = int32(uint32(l1) >> 12)
	u = int32(uint32(H)>>(uint(t)%32)) & 65537
	if uint32(u) <= 1 {
		s = u
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+848))
	v = 2
	w = l0 + t<<(uint(v)%32)
	d = *(*int32)(unsafe.Add(a, uint32(w)+776))
	I = *(*int32)(unsafe.Add(a, uint32(o+d<<(uint(v)%32))))
	if l1 < I {
		goto m
	}
	b = *(*int32)(unsafe.Add(a, uint32(w+780)))
	if b <= d {
		f = b
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(o+b<<2-4)))
	if J <= l1 {
		f = b
		goto b
	}
	x = (d + b) >> 1
	if x == d {
		f = b
		goto b
	}
	y = d
	h = x
	z = b
n:
	p = *(*int32)(unsafe.Add(a, uint32(o+h<<2)))
	K = base.B2i32(l1 < p)
	if l1 < p {
		goto o
	}
	i = h
p:
	if l1 < p {
		goto q
	}
	j = z
r:
	A = (i + j) >> 1
	if i != A {
		y = i
		h = A
		z = j
		goto n
	}
	f = j
b:
	return base.I32_extend8_s(f & 1)
m:
	f = d
	goto b
o:
	i = y
	goto p
q:
	j = h
	goto r
g:
	g = e
	goto a
i:
	l = C
	goto j
k:
	n = k
	goto l
}
func Fn26787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var r, G, b, H, I, J, K, c, u, v, h, f, i, L, w, j int32
	var N, x, y, d, O, k, g, l, z, n, A, P, B, C, o, s int32
	var p, t, D, Q, e, q, R, E, F, S, T, U, V int32
	_, _ = I, U
	r = 0
	G = m.G0
	b = G - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l5)+52)) = r
	H = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(r)
	if r < l3 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	if l4 == 0 {
		goto i
	}
	O = Fn27955(m, l4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
j:
	E = b + 4
	F = b
k:
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	U = Fn25397(m, l5, S, T, l6)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	m.G0 = b + 16
	return
a:
	q = b + 8
	*(*int32)(unsafe.Add(a, uint32(q))) = e
	if e == 0 {
		goto l
	}
	R = Fn27955(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = R
m:
	E = b + 12
	F = q
	goto k
b:
	if uint32(c) <= uint32(k) {
		e = l4
		goto a
	}
	g = k
	l = l4
n:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if z == 0 {
		e = l
		goto a
	}
	if uint32(c) <= uint32(g) {
		o = g
		goto d
	}
	n = g
	A = c - g
o:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if P == 47 {
		goto p
	}
	B = 1
	C = A - B
	if C != 0 {
		n = n + B
		A = C
		goto o
	}
	o = c
d:
	s = z
	p = l
q:
	t = s & 255
	if t == 0 {
		goto e
	}
	if t == 47 {
		goto e
	}
	D = p + 1
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	s = Q
	p = D
	goto q
h:
	I = Fn25397(m, l5, l2, l3, l6)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < K {
		e = l4
		goto a
	}
	c = l2 + l3
	if l1 <= 0 {
		k = l2
		goto b
	}
	u = l0 + l1
	v = l2 + l3
	h = l0
	f = l2
f:
	i = h + 1
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if L != 47 {
		goto r
	}
s:
	if uint32(c) <= uint32(f) {
		d = f
		goto g
	}
	w = v - f
	j = f
t:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if N == 47 {
		goto u
	}
	x = 1
	y = w - x
	if y != 0 {
		w = y
		j = j + x
		goto t
	}
	d = v
g:
	if uint32(u) <= uint32(i) {
		k = d
		goto b
	}
	if uint32(d) < uint32(c) {
		h = i
		f = d
		goto f
	}
	k = d
	goto b
c:
	return
r:
	if uint32(i) < uint32(u) {
		h = i
		goto f
	}
	goto s
u:
	d = j + 1
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	goto j
v:
	e = p + base.B2i32(s&255 == 47)
	goto a
p:
	o = n + 1
	goto d
w:
	if uint32(o) < uint32(c) {
		g = o
		l = p + base.B2i32(t == 47)
		goto n
	}
	goto v
e:
	goto w
l:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 0
	goto m
}
func Fn26837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, k, l, e, n, f, o, g, E, p, F, G, q, r, s int32
	var t, h, H, I, u, v, i, w, J, x, y, z, A, B, j, K int32
	var C, D, L, b int32
	c = -1
	if l2 < 0 {
		b = c
		goto a
	}
	d = l1 & 268435455
	switch int32(uint32(l1)>>28) - 2 {
	case 0:
		goto b
	default:
		b = c
	case 2:
		goto c
	case 3:
		goto d
	}
a:
	return b
c:
	if d == 0 {
		b = c
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = y + d<<2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A <= l2 {
		b = c
		goto a
	}
	B = z + 4
	if l3 != 0 {
		goto e
	}
f:
	D = 2
	L = *(*int32)(unsafe.Add(a, uint32(B+A<<(uint(D)%32)+l2<<(uint(D)%32))))
	b = L
	goto a
d:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = G + d<<1
	r = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if uint32(r) <= uint32(l2) {
		b = c
		goto a
	}
	s = q + 2
	if l3 != 0 {
		goto g
	}
h:
	v = 1
	i = int32(*(*uint16)(unsafe.Add(a, uint32(s+l2<<(uint(v)%32)+r<<(uint(v)%32)))))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if w <= i {
		goto i
	}
	x = i
j:
	return x | 1610612736
b:
	if d == 0 {
		b = c
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = k + d<<2
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if uint32(e) <= uint32(l2) {
		b = c
		goto a
	}
	n = l + 2
	f = 1
	if l3 != 0 {
		goto k
	}
l:
	F = *(*int32)(unsafe.Add(a, uint32(n+e<<(uint(f)%32)+(e^-1)&f<<(uint(f)%32)+l2<<2)))
	return F
k:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(n+l2<<1))))
	if g < o {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = E + g - o
n:
	*(*int32)(unsafe.Add(a, uint32(l3))) = p
	goto l
m:
	p = g + k
	goto n
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(s+l2<<1))))
	if h < t {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = I + h - t
p:
	*(*int32)(unsafe.Add(a, uint32(l3))) = u
	goto h
o:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = H + h
	goto p
i:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J + (i - w)
	goto j
e:
	j = *(*int32)(unsafe.Add(a, uint32(B+l2<<2)))
	if 0 <= j {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = K + j&2147483647
r:
	*(*int32)(unsafe.Add(a, uint32(l3))) = C
	goto f
q:
	C = j + y
	goto r
}
func Fn26844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, g, c, v, w, j, x, k, l, h, y, z, n, A, o, B int32
	var e, i, C, D, E, p, q, F, r, G, s, H, t, u, I, J int32
	var d, K, L, N, b int32
	f = 0
	g = m.G0
	c = g + -64
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l3)))
	if f < v {
		b = f
		goto a
	}
	if l0 == 0 {
		goto f
	}
	if l1 == 0 {
		goto j
	}
	if 0 <= l2 {
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	b = f
a:
	m.G0 = c - -64
	return b
g:
	w = Fn27955(m, l0)
	a = m.M
	j = Fn27943(m, l0, 45, w+1)
	a = m.M
	if j == 0 {
		goto k
	}
	l = j
l:
	h = 1
	switch l - l0 - 3 {
	case 0:
		goto m
	default:
		e = h
	case 4:
		goto n
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	i = Fn26845(m, l0, l1, l2, l3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if i != 0 {
		b = i
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < D {
		b = i
		goto a
	}
	Fn25569(m, g+-60, l0, g+-4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if p < q {
		goto h
	}
	if q == -124 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = Fn26845(m, F, l1, l2, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	s = 0
	H = *(*int32)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(r == s)&base.B2i32(H <= s)&e != 0 {
		goto i
	}
	d = r
c:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if K == 0 {
		b = d
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn25407(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	b = d
	goto a
j:
	if l2 != 0 {
		goto f
	}
	goto g
e:
	n = Fn25714(m, 4106, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if n == -1 {
		goto o
	}
	o = 0
	B = *(*int32)(unsafe.Add(a, uint32(l3)))
	if o < B {
		b = o
		goto a
	}
	if l2 == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	b = 1
	goto a
k:
	x = Fn27955(m, l0)
	a = m.M
	k = Fn27943(m, l0, 95, x+1)
	a = m.M
	if k == 0 {
		goto e
	}
	l = k
	goto l
m:
	z = Fn27955(m, l0)
	a = m.M
	if uint32(z) <= 8 {
		e = h
		goto d
	}
	goto e
n:
	y = Fn27955(m, l0)
	a = m.M
	if y != 11 {
		e = h
		goto d
	}
	goto e
b:
	return 0
o:
	e = 0
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 15
	b = 1
	goto a
i:
	t = 0
	u = Fn25714(m, 4106, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if u == -1 {
		d = t
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < J {
		d = t
		goto c
	}
	if l2 == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
r:
	d = 1
	goto c
h:
	if e == 0 {
		d = p
		goto c
	}
	goto i
q:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 15
	goto r
}
func Fn27207(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aB, b, z, A, B, h, o, p, C, W, D, X, q, r, Y, E int32
	var aC, F, Z, G, H, aD, aa, aE, ab, i, I, aF, J, K, L, j int32
	var s, t, N, ac, O, ad, k, aG, ae, aH, af, aI, c, aJ, ag, ah int32
	var ai, P, f, Q, l, aj, R, ak, al, u, v, am, an, aK, ao, ap int32
	var S, g, T, n, aq, U, ar, as, w, x, at, au, aL, y, av, aM int32
	var aw, ax, aN, ay, aO, aP, V, e, az, aQ, aR, aA, aS, d int32
	aB = m.G0
	b = aB - 80
	m.G0 = b
	z = l1
	A = 9213902
	B = 7
m:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if h == o {
		W = h
		goto g
	}
	if uint32((h-65)&255) < 26 {
		goto n
	}
	p = h
o:
	if uint32((o-65)&255) < 26 {
		goto p
	}
	C = o
q:
	if p == C {
		W = p
		goto g
	}
	X = p - C
r:
	if X != 0 {
		goto s
	}
	k = l1 + 8
t:
	aG = Fn27950(m, k, 9272398)
	a = m.M
	ae = aG + k
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if aH != 0 {
		goto u
	}
	af = 0
v:
	if af != 0 {
		goto w
	}
	c = Fn27963(m, k, 9212478)
	a = m.M
	if c == 0 {
		goto x
	}
	ag = c + 13
	ah = 8659285
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if ai == 0 {
		goto y
	}
	P = c + 14
	f = ah
	Q = 19
	l = ai
z:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if l != aj {
		u = f
		v = l
		goto d
	}
	if aj == 0 {
		u = f
		v = l
		goto d
	}
	if Q == 0 {
		u = f
		v = l
		goto d
	}
	R = 1
	ak = f + R
	al = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if al != 0 {
		P = P + R
		f = ak
		Q = Q - R
		l = al
		goto z
	}
	u = ak
	v = 0
d:
	am = u
	an = v
A:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if an-aK != 0 {
		goto B
	}
	y = c + 33
C:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if av == 0 {
		goto h
	}
	if av == 47 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Fn27161(m, l0, 8417095, b+16)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	d = 0
a:
	m.G0 = b + 80
	return d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l1
	Fn27161(m, l0, 9040905, b - -64)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	d = 0
	goto a
i:
	X = 0
	goto r
g:
	if W == 0 {
		goto i
	}
	D = 1
	if B != 0 {
		z = z + D
		A = A + D
		B = B - D
		goto m
	}
	goto i
n:
	p = h | 32
	goto o
p:
	C = o | 32
	goto q
s:
	q = 9093261
	r = 0
	Fn27733(m)
	a = m.M
	Y = Fn27947(m, q, 61)
	a = m.M
	if q == Y {
		goto F
	}
	E = Y - q
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[188]))))
	if aC != 0 {
		i = r
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[189]))
	if F == 0 {
		i = r
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if Z == 0 {
		i = r
		goto c
	}
	G = Z
	H = F + 4
G:
	aD = Fn27958(m, q, G, E)
	a = m.M
	if aD == 0 {
		goto H
	}
I:
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if ab != 0 {
		G = ab
		H = H + 4
		goto G
	}
	i = r
c:
	I = i
J:
	if I == 0 {
		goto e
	}
	aF = Fn27948(m, I, 9114665)
	a = m.M
	if aF != 0 {
		goto e
	}
	J = l1
	K = 9214043
	L = 6
K:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if j == s {
		ac = j
		goto j
	}
	if uint32((j-65)&255) < 26 {
		goto L
	}
	t = j
M:
	if uint32((s-65)&255) < 26 {
		goto N
	}
	N = s
O:
	if t == N {
		ac = t
		goto j
	}
	ad = t - N
P:
	if ad != 0 {
		goto e
	}
	k = l1 + 7
	goto t
F:
	I = 0
	goto J
Q:
	i = aa + 1
	goto c
H:
	aa = G + E
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if aE == 61 {
		goto Q
	}
	goto I
k:
	ad = 0
	goto P
j:
	if ac == 0 {
		goto k
	}
	O = 1
	if L != 0 {
		J = J + O
		K = K + O
		L = L - O
		goto K
	}
	goto k
L:
	t = j | 32
	goto M
N:
	N = s | 32
	goto O
u:
	af = ae
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	Fn27161(m, l0, 8502995, b+48)
	a = m.M
	aI = m.ExcPending
	if aI == 0 {
		d = 0
		goto a
	}
b:
	return 0
x:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	Fn27161(m, l0, 9087645, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	d = 0
	goto a
h:
	aP = Fn27955(m, l1)
	a = m.M
	V = aP + 1
	e = Fn27977(m, V)
	a = m.M
	if e == 0 {
		goto l
	}
	if V == 0 {
		goto l
	}
	base.MemoryCopy(m, e, l1, V)
l:
	if e == 0 {
		goto R
	}
	aR = Fn27955(m, y)
	a = m.M
	aA = aR + 1
	if aA == 0 {
		d = e
		goto a
	}
	base.MemoryCopy(m, e+(c-l1), e+(y-l1), aA)
	d = e
	goto a
D:
	aw = 47
	ax = Fn27947(m, k, aw)
	a = m.M
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if aN == aw {
		goto S
	}
	ay = 0
T:
	if ay == c {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	Fn27161(m, l0, 8494970, b+32)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	d = 0
	goto a
y:
	am = ah
	an = 0
	goto A
B:
	ao = 8595947
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if ap == 0 {
		goto U
	}
	S = c + 14
	g = ao
	T = 25
	n = ap
V:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if n != aq {
		w = g
		x = n
		goto f
	}
	if aq == 0 {
		w = g
		x = n
		goto f
	}
	if T == 0 {
		w = g
		x = n
		goto f
	}
	U = 1
	ar = g + U
	as = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if as != 0 {
		S = S + U
		g = ar
		T = T - U
		n = as
		goto V
	}
	w = ar
	x = 0
f:
	at = w
	au = x
W:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if au-aL != 0 {
		goto E
	}
	y = c + 39
	goto C
U:
	at = ao
	au = 0
	goto W
S:
	ay = ax
	goto T
R:
	az = 0
	Fn27161(m, l0, 8397341, az)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	d = az
	goto a
}
func Fn27267(m *base.Module, l0 int32) int32 {
	b := m.M
	var s, c, w, x, t, y, e, f, z, a, g, h, i, j, u, A int32
	var B, k, l, n, o, p, v, C, D, q, r, d int32
	s = int32(*(*int8)(unsafe.Add(b, uint32(l0))))
	c = s & 255
	if s < 0 {
		goto c
	}
	a = c
d:
	if a == 0 {
		goto e
	}
	g = -1
	if uint32(a) < 32 {
		d = g
		goto a
	}
	if 1114111 < uint32(a) {
		d = g
		goto a
	}
	if uint32(a-127) < 33 {
		d = g
		goto a
	}
	if uint32(a-918000) < 4294049469 {
		goto f
	}
	h = 0
	i = 333
g:
	j = base.I32_div_s(h+i, int32(2))
	u = j << 3
	A = *(*int32)(unsafe.Add(b, uint32(u)+uint32(_consts[190])))
	if uint32(A) < uint32(a) {
		goto h
	}
	B = *(*int32)(unsafe.Add(b, uint32(u)+uint32(_consts[191])))
	if uint32(B) <= uint32(a) {
		goto i
	}
	k = h
	l = j - 1
j:
	if k <= l {
		h = k
		i = l
		goto g
	}
	if uint32(a-262142) < 4294709506 {
		goto k
	}
	n = 0
	o = 121
l:
	p = base.I32_div_s(n+o, int32(2))
	v = p << 3
	C = *(*int32)(unsafe.Add(b, uint32(v)+uint32(_consts[192])))
	if uint32(C) < uint32(a) {
		goto m
	}
	D = *(*int32)(unsafe.Add(b, uint32(v)+uint32(_consts[193])))
	if uint32(D) <= uint32(a) {
		goto n
	}
	q = n
	r = p - 1
o:
	if q <= r {
		n = q
		o = r
		goto l
	}
	d = 1
a:
	return d
c:
	if c&224 == 192 {
		goto p
	}
	if c&240 == 224 {
		goto q
	}
	if c&248 != 240 {
		goto r
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	t = 63
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	e = 3
	f = c<<18&1835008 | x&t<<12 | y&t<<6
b:
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0+e))))
	a = f | z&63
	goto d
p:
	e = 1
	f = c << 6 & 1984
	goto b
q:
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	e = 2
	f = c<<12&61440 | w&63<<6
	goto b
r:
	return -1
e:
	return 0
f:
	return 1
h:
	k = j + 1
	l = i
	goto j
i:
	return 0
k:
	return 1
m:
	q = p + 1
	r = o
	goto o
n:
	return 2
}
