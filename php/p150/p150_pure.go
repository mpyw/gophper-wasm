//go:build !arm64 && !amd64

package p150

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p149"
	"unsafe"
)

func Fn217(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, w, b, i, x, j, y, g, z, A, k, l, B, n, o, p int32
	var q, C, c, D, r, s, d, E, t, F, h, u, G, H, v, I int32
	var J, K, L, N, O, P, Q, e, R, S, T, U, V, W, X, Y int32
	_ = P
	f = 0
	w = m.G0
	b = w - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	i = 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != i {
		goto e
	}
	g = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 6 {
		goto f
	}
	k = 1
	l = Fn9542(m, g, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l != 0 {
		c = l
		goto b
	}
	n = g
	o = k
	p = 9
	q = 4
g:
	Fn9525(m, p, o, 0, q, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
h:
	m.G0 = b + 32
	return
b:
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if r != 0 {
		goto i
	}
	s = 9748244
j:
	d = Fn288(m, c+16, D, b+28, s)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	F = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if 0 < F {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if J != 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if K != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if L == 0 {
		goto l
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	Fn8924(m, 0, 2, 8505008, b+16)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
d:
	Fn320(m, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn329(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto h
e:
	j = 1
	Fn9524(m, j, j)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		n = f
		o = f
		p = i
		q = 0
		goto g
	}
a:
	return
f:
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	c = A
	goto b
i:
	s = r
	goto j
k:
	h = *(*int32)(unsafe.Add(a, uint32(t)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	G = *(*int32)(unsafe.Add(a, uint32(h)+4))
	H = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	if u != 0 {
		goto m
	}
	v = 32
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = base.I32_extend8_s(v)
	Fn8924(m, 0, 2, 8577844, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
m:
	v = u
	goto n
l:
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	P = Fn9569(m, l1, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = Fn325(m, d+72)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e-16))) = R
	T = 257
	*(*uint16)(unsafe.Add(a, uint32(e-8))) = uint16(T)
	*(*int32)(unsafe.Add(a, uint32(e-12))) = 1
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if U&64 == 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(e-4))) = c
	goto d
o:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = V + 1
	goto p
}
func Fn291(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	a := m.M
	var l, n, e, h, B, o, b, C, p, D, c, i, f, g, q, E int32
	var F, j, r, s, t, u, d, v, w, G, H, I, J, x, k, y int32
	var z int32
	var K, A int64
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if 245 < uint32((n-58)&255) {
		goto b
	}
	e = l + 1
	h = n
f:
	switch h - 43 {
	case 0, 2:
		goto b
	case 1:
		goto c
	default:
	}
	if h != 0 {
		goto c
	}
	Fn289(m, l0, 519, 8997642)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	A = 0
g:
	return A
b:
	b = Fn9493(m, 1, l2+2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	p = 43
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(p)
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = D
	i = p
h:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch f - 43 {
	case 0:
		y = i
		goto e
	default:
	case 2:
		goto i
	}
	if uint32((f-58)&255) <= 245 {
		goto j
	}
	s = c
	t = f
k:
	u = t
	d = 1
l:
	v = s + d
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	*(*uint8)(unsafe.Add(a, uint32(d+b))) = uint8(u)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if 9 < uint32((w-48)&255) {
		goto m
	}
	if uint32(d) < uint32(l2) {
		u = w
		d = d + 1
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, _consts[2])) = 0
	K = Fn27938(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn9438(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 68 {
		A = K
		goto g
	}
	Fn289(m, l0, 550, 8845023)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if uint32((o-58)&255) < 246 {
		e = e + 1
		h = o
		goto f
	}
	goto b
a:
	return 0
e:
	z = c + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	c = z
	i = y
	goto h
i:
	x = 43
	if i&255 == x {
		goto n
	}
	k = x
o:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(k)
	y = k
	goto e
j:
	g = c + 1
	q = f
p:
	if q == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	r = g + 1
	if uint32((j-58)&255) < 246 {
		g = r
		q = j
		goto p
	}
	s = r - 1
	t = j
	goto k
q:
	Fn9438(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn289(m, l0, 519, 8997642)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto d
n:
	k = 45
	goto o
}
func Fn627(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var a, r, e, s, t, g, u, v, f, h, w, i, x, j, y, c int32
	var k, z, l, n, A, o, p, d, q int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if l4 == 0 {
		c = a
		goto b
	}
	if uint32(a) < 192 {
		c = a
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	e = r & 63
	if a&32 == 0 {
		goto d
	}
	if a&16 == 0 {
		goto e
	}
	if a&8 == 0 {
		goto f
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	f = 63
	h = v & f
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+3)))
	i = w & f
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	j = x & f
	if a&4 == 0 {
		goto g
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+5)))
	c = y&63 | (a<<30&1073741824 | e<<24 | j<<18 | i<<12 | h<<6)
b:
	if l1 == 2 {
		goto h
	}
	n = 1
	switch c - 10 {
	case 0, 1, 2:
		d = n
		goto a
	case 3:
		goto i
	default:
	}
	if uint32(c-8232) < 2 {
		goto j
	}
	if c == 133 {
		goto k
	}
	return 0
d:
	c = a<<6&1984 | e
	goto b
e:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	c = s&63 | (a<<12&61440 | e<<6)
	goto b
f:
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+3)))
	g = 63
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	c = t&g | (a<<18&1835008 | e<<12 | u&g<<6)
	goto b
g:
	c = a<<24&50331648 | e<<18 | j<<12 | i<<6 | h
	goto b
c:
	return q
a:
	*(*int32)(unsafe.Add(b, uint32(l3))) = d
	q = 1
	goto c
h:
	k = 1
	switch c - 10 {
	case 0:
		d = k
		goto a
	default:
		q = 0
		goto c
	case 3:
	}
	if uint32(l2-1) <= uint32(l0) {
		d = k
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	if z == 10 {
		goto l
	}
	l = 1
m:
	d = l
	goto a
l:
	l = 2
	goto m
j:
	d = 3
	goto a
k:
	if l4 != 0 {
		goto n
	}
	p = 1
o:
	d = p
	goto a
i:
	if uint32(l2-1) <= uint32(l0) {
		d = n
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	if A == 10 {
		goto p
	}
	o = 1
q:
	d = o
	goto a
p:
	o = 2
	goto q
n:
	p = 2
	goto o
}
func Fn770(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, g, b, o, t, k, c, u, v, w, p, q, x, y, z, e int32
	var A, B, h, C, D, f, E, r, F, G, i, H, I, l, s, J int32
	var K, n int32
	var d int64
	_, _ = v, y
	j = 0
	g = m.G0
	b = g + -64
	m.G0 = b
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 435
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 436
	o = Fn13277(m, g+-56, l3, 8, l2, 9, j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if o == 0 {
		goto e
	}
	l = o
f:
	if uint32(l-3) < 4294967287 {
		goto g
	}
	s = 2 - l
h:
	J = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	Fn8924(m, 0, 2, 8580213, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	n = j
b:
	m.G0 = b - -64
	return n
a:
	return 0
e:
	k = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_convert_i32_u(l1), float64(1.015))) + 23
	c = Fn9497(m, k&-8+24)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if c == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	p = c + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	q = Fn13281(m, g+-56, 4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn13278(m, g+-56)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if q == 1 {
		goto j
	}
	Fn9438(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	l = q
	goto f
i:
	v = Fn13278(m, g+-56)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	n = j
	goto b
j:
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if A&64 != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if B != 1 {
		goto c
	}
	h = Fn9490(m, c, 1, e, 24)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	D = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = D & -513
	i = h
d:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(e+i)+16)) = uint8(H)
	n = i
	goto b
c:
	f = Fn9485(m, e&-8+24)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	r = e + 1
	if r != 0 {
		goto k
	}
l:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if F&64 != 0 {
		i = f
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = G - 1
	i = f
	goto d
k:
	base.MemoryCopy(m, f+16, p, r)
	goto l
g:
	s = 9
	goto h
}
func Fn848(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, D, b, h, i, E, d, F, G, j, k, H, e, l, f, n int32
	var o, p, I, J, q, r, s, t, u, v, w, K, x, L, y, N int32
	var g, z, A, B, O, C, P, Q, R, S, T, U, V, W, X, Y int32
	c = 0
	D = m.G0
	b = D - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(h-3) <= 4294967293 {
		goto g
	}
	d = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if F == 6 {
		goto h
	}
	j = 1
	k = Fn9542(m, d, j)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if k != 0 {
		e = k
		goto c
	}
	q = d
	r = j
	s = 4
i:
	t = 9
	u = q
	v = r
	w = s
j:
	Fn9525(m, t, v, 0, w, u)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	m.G0 = b + 288
	return
b:
	z = 16
	*(*int32)(unsafe.Add(a, _consts[4])) = b + z
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	B = e + z
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	C = 0
	P = Fn905(m, b+280, B, B+O, C, C, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto k
	}
	S = Fn904(m, b+280, A)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto l
	}
	Fn9533(m, 1, 9211118, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
e:
	Fn890(m, b+280)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[4])) = 0
	goto d
f:
	if 0 <= y {
		g = b + 284
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2147483647
	Fn9533(m, 2, 8958312, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto d
m:
	L = *(*int32)(unsafe.Add(a, uint32(b)+284))
	y = L
	goto f
n:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = x
	y = x
	goto f
g:
	i = 1
	Fn9524(m, i, 2)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		t = i
		u = c
		v = c
		w = 0
		goto j
	}
a:
	return
c:
	l = 25531780
	if h == 1 {
		g = l
		goto b
	}
	f = l0 - -64
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if n == 4 {
		goto n
	}
	o = 1
	if n == o {
		goto o
	}
	p = 2
	I = Fn9548(m, f, b+284, p)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto m
	}
	q = f
	r = p
	s = o
	goto i
h:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	e = G
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	g = l
	goto b
k:
	Fn9533(m, 1, 8922241, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto e
l:
	U = *(*int32)(unsafe.Add(a, uint32(b)+280))
	V = Fn896(m, U, A)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = V
	goto e
}
func Fn1001(m *base.Module, l0 int32) {
	a := m.M
	var o, b, p, q, r, s, t, u, v, w, x, y, z, A, B, C int32
	var D, E, F, G, H, I, J, K, L, N, O, P, Q, R, S, T int32
	var U, V, W, X, g, Y, h, Z, i, e, c, aa, ab, j, ac, k int32
	var ad, l, f, d, ae, n, af, ag, ah int32
	_, _, _, _, _, _, _, _, _, _, _, _ = q, t, w, z, C, F, I, L, P, S, V, ag
	o = m.G0
	b = o - 192
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 1
	q = Fn21860(m, p, 43, b+176)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	t = Fn21860(m, s, 41, b+160)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l0 + 192
	w = Fn21860(m, v, 10010, b+144)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 639
	z = Fn21860(m, y, 20011, b+128)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l0
	C = Fn21860(m, B, 10001, b+112)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 640
	F = Fn21860(m, E, 20012, b+96)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l0
	I = Fn21860(m, H, 10009, b+80)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 641
	L = Fn21860(m, K, 20079, b - -64)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	P = Fn21860(m, O, 10029, b+48)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 120
	S = Fn21860(m, R, 92, b+32)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 20
	V = Fn21860(m, U, 68, b+16)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, _consts[5]))
	g = Fn11250(m, X, 8829996, 14)
	a = m.M
	if g != 0 {
		goto c
	}
	e = 0
d:
	if e != 0 {
		goto e
	}
	c = 0
f:
	if c != 0 {
		goto g
	}
h:
	ab = *(*int32)(unsafe.Add(a, _consts[5]))
	j = Fn11250(m, ab, 8635521, 11)
	a = m.M
	if j != 0 {
		goto i
	}
	f = 0
j:
	if f != 0 {
		goto k
	}
	d = 0
l:
	if d == 0 {
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ae == 0 {
		goto b
	}
	n = d
m:
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	ag = Fn21860(m, af, 10065, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
b:
	m.G0 = b + 192
	return
a:
	return
c:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	h = *(*int32)(unsafe.Add(a, uint32(Y+20)))
	Z = *(*int32)(unsafe.Add(a, _consts[6]))
	if h != 0 {
		goto n
	}
	i = Z
o:
	e = i
	goto d
n:
	i = h
	goto o
e:
	c = e + 16
	goto f
g:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aa != 0 {
		n = c
		goto m
	}
	goto h
i:
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	k = *(*int32)(unsafe.Add(a, uint32(ac+20)))
	ad = *(*int32)(unsafe.Add(a, _consts[6]))
	if k != 0 {
		goto p
	}
	l = ad
q:
	f = l
	goto j
p:
	l = k
	goto q
k:
	d = f + 16
	goto l
}
func Fn1217(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, B, f, k, C, l, D, h, E, F, n, o, G, p, q, r int32
	var s, H, i, j, t, u, I, J, K, L, N, b, O, P, v, Q int32
	var R, S, T, U, V, w, c, x, y, W, X, d, e, Y, z, A int32
	var Z, aa int32
	g = 0
	B = m.G0
	f = B - 16
	m.G0 = f
	k = 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if C != k {
		goto e
	}
	h = l0 + 48
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if E == 6 {
		goto f
	}
	n = 1
	o = Fn9542(m, h, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if o != 0 {
		i = o
		goto c
	}
	p = 9
	q = h
	r = n
	s = 4
g:
	Fn9525(m, p, r, 0, s, q)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.G0 = f + 16
	return
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = j - 16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u == 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	N = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b = Fn1218(m, t, L, i+16, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if b != 0 {
		goto i
	}
j:
	y = *(*int32)(unsafe.Add(a, uint32(j-12)))
	if y == 0 {
		goto d
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(y)+24)))
	if W != 2 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
e:
	l = 1
	Fn9524(m, l, l)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		p = k
		q = g
		r = g
		s = 0
		goto g
	}
a:
	return
f:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	i = F
	goto c
h:
	I = *(*int32)(unsafe.Add(a, uint32(j)+16))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	Fn11869(m, 0, 9034556, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
k:
	d = Fn27955(m, c)
	a = m.M
	e = Fn9485(m, d&-8+24)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	z = e + 16
	if d != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(d+z))) = uint8(A)
	if x == A {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, _consts[7]))
	m.T0[Z].(func(*base.Module, int32))(m, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
i:
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch P - 2 {
	case 0:
		goto n
	default:
	case 16:
		goto o
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+48))
	w = V
p:
	c = w
	x = g
q:
	if c != 0 {
		goto k
	}
	goto j
o:
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	w = U
	goto p
n:
	v = 1
	Q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	S = Fn12422(m, Q, R, v)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	c = S
	x = v
	goto q
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	X = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = X
	goto b
l:
	base.MemoryCopy(m, z, c, d)
	goto m
}
func Fn1234(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, K, b, L, N, O, n, t, P, Q, R, S, u, v, T, o int32
	var g, h, c, w, x, p, U, y, q, r, z, V, A, i, W, B int32
	var d, X, Y, C, D, j, E, Z, F, k, G, H, aa, ab, l, e int32
	var f, ac, I, J, ad, ae int32
	s = 0
	K = m.G0
	b = K - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 36
	N = Fn9560(m, L, 8580226, b+16)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, uint32(n-16)))
	if t == 0 {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+44))
	u = n - 12
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v != 0 {
		goto l
	}
	o = 0
m:
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	h = *(*int32)(unsafe.Add(a, uint32(b)+32))
	c = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if o != 0 {
		goto n
	}
	w = c
o:
	if S != 0 {
		goto p
	}
	x = w
q:
	p = Fn12486(m, g, h, x)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if p != 0 {
		l = p
		goto f
	}
	if o != 0 {
		goto d
	}
	y = 9212347
	if c == y {
		goto r
	}
	if c == 0 {
		goto s
	}
	q = c
	r = y
t:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if z != V {
		goto u
	}
	A = 1
	if z != 0 {
		q = q + A
		r = r + A
		goto t
	}
	i = 1
e:
	if i == 0 {
		goto d
	}
	if g == 0 {
		goto c
	}
	if h != 0 {
		goto v
	}
w:
	B = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if B == 0 {
		goto c
	}
	d = B
x:
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if X != 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Y == 0 {
		goto g
	}
	k = d
h:
	if k == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if G != 0 {
		l = G
		goto f
	}
d:
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if H == 0 {
		goto i
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(H)+24)))
	if aa != 2 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
b:
	m.G0 = b + 48
	return
a:
	return
k:
	P = *(*int32)(unsafe.Add(a, uint32(n)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	Fn11869(m, 0, 9034556, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
l:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(v)+24)))
	o = base.B2i32(T == 2)
	goto m
n:
	w = 0
	goto o
p:
	x = c
	goto q
f:
	e = Fn27955(m, l)
	a = m.M
	f = Fn9485(m, e&-8+24)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	I = f + 16
	if e != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(e+I))) = uint8(J)
	if p == J {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, _consts[7]))
	m.T0[ad].(func(*base.Module, int32))(m, l)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
r:
	i = 1
	goto e
s:
	i = 0
	goto e
u:
	i = 0
	goto e
c:
	k = 0
	goto h
A:
	D = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if D == 0 {
		goto c
	}
	j = D
B:
	E = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if E == 0 {
		goto j
	}
	Z = Fn12625(m, h, E)
	a = m.M
	if Z == 0 {
		goto j
	}
	k = j
	goto h
v:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if W != 0 {
		goto A
	}
	goto w
g:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if C != 0 {
		d = C
		goto x
	}
	goto c
j:
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if F != 0 {
		j = F
		goto B
	}
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	ab = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab
	goto b
y:
	base.MemoryCopy(m, I, l, e)
	goto z
}
func Fn1333(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, C, X, b, Y, t, j, f, u, D, Z, aa, E, ab, g, F int32
	var v, G, w, x, H, ac, I, h, ad, k, ae, af, d, ag, i, e int32
	var l, J, ah, ai, aj, K, ak, L, al, N, O, n, am, an, P, y int32
	var o, ao, ap, p, aq, c, ar, as, at, au, av, aw, ax, ay, az, aA int32
	var aB, Q, R, aC, z, aD, aE, aF, aG, S, aH, aI, q, aJ, aK, T int32
	var aL, A, r, U, aM, V, aN, aO, aP, aQ, W int32
	var B int64
	_ = aH
	s = 0
	if l0 == s {
		b = s
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if C == 0 {
		b = s
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	b = X
f:
	if b == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	j = 0
	f = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if f == j {
		g = j
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if t == u {
		goto m
	}
	if u&1 != 0 {
		goto n
	}
	D = u
o:
	if D != 0 {
		g = j
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aa = Fn12625(m, Z, t)
	a = m.M
	if aa == 0 {
		g = j
		goto b
	}
	E = 1
	ab = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if ab != 0 {
		g = E
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = t
	g = E
b:
	F = g
p:
	if F != 0 {
		goto q
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = Fn1332(m, l0, b, aK, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if T != 0 {
		A = T
		r = b
		goto c
	}
	return -1
l:
	Fn1201(m, 11, 1)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		return -1
	}
a:
	return 0
g:
	return W
c:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(U)+8))
	V = aM + 1
	if V != 0 {
		goto r
	}
s:
	Fn1555(m, r)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aP = Fn1488(m, aO, A, r, 0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	W = aP - 1
	goto g
m:
	F = 1
	goto p
n:
	D = 0
	goto o
q:
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = 8790727
	if v == G {
		goto t
	}
	if v == 0 {
		goto u
	}
	w = v
	x = G
v:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if H != ac {
		goto w
	}
	I = 1
	if H != 0 {
		w = w + I
		x = x + I
		goto v
	}
	h = 1
d:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = Fn1332(m, l0, b, ad, base.B2i32(h != 0))
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if k == 0 {
		W = -1
		goto g
	}
	if h == 0 {
		A = k
		r = b
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ag = m.G0
	i = ag - 16
	m.G0 = i
	e = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if e == 0 {
		goto h
	}
	l = base.I32_rotl(b, int32(29))
	J = 0
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ah&4 != 0 {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+16))
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	N = *(*int32)(unsafe.Add(a, uint32(L+(al|l)<<2)))
	if N == -1 {
		y = J
		goto e
	}
	O = N
y:
	n = O + L
	am = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if am != l {
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if an != 0 {
		goto i
	}
	o = n
j:
	if o == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	q = ao
k:
	m.G0 = i + 16
	if q != 0 {
		A = k
		r = q
		goto c
	}
	Fn12410(m, k)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	return -1
t:
	h = 1
	goto d
u:
	h = 0
	goto d
w:
	h = 0
	goto d
h:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+32))
	p = Fn12432(m, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if p == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = b
	c = Fn9436(m, 24)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	B = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(c))) = B
	as = *(*int32)(unsafe.Add(a, uint32(b)+36))
	at = *(*int32)(unsafe.Add(a, uint32(as)+12))
	au = Fn12622(m, at)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = au
	aw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	ay = Fn12622(m, ax)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d | 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 18
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	aA = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn365(m, aA, c)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if Q == 0 {
		goto A
	}
	S = Q
B:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	aH = Fn11299(m, S, base.I32_rotl(b, int32(29)), i)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	q = p
	goto k
e:
	o = y
	goto j
x:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(l) < uint32(ai) {
		goto C
	}
D:
	o = 0
	goto j
C:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	K = aj + l<<4
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if ak != 0 {
		y = K
		goto e
	}
	goto D
E:
	y = J
	goto e
i:
	P = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if P != -1 {
		O = P
		goto y
	}
	goto E
z:
	q = 0
	goto k
A:
	R = Fn9462(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = R
	z = 0
	Fn11252(m, R, z, z, z)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+60))
	Fn11264(m, aE)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+60))
	S = aG
	goto B
r:
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = V
	goto s
}
func Fn1524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, f, O, P, x, Q, c, y, z, R, g, A, d, o, j, S int32
	var p, q, h, B, r, C, s, D, t, E, F, G, u, T, H, v int32
	var I, J, k, U, e, V, l, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var n, af, ag, ah, ai, aj, ak, al, am, an, i int32
	var b, K, w, L float64
	N = m.G0
	f = N - 16
	m.G0 = f
	if l1 == 0 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0-16)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if y == 10 {
		goto h
	}
	g = l1
	A = y
i:
	switch A&255 - 4 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	Fn11870(m, ai, g, l2)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	i = 0
c:
	m.G0 = f + 16
	return i
g:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	x = 0
	Fn11869(m, x, 9033727, f)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		i = x
		goto c
	}
a:
	return 0
m:
	ak = *(*int32)(unsafe.Add(a, uint32(f)+12))
	al = *(*int32)(unsafe.Add(a, uint32(c)+36))
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	m.T0[am].(func(*base.Module, int32, int32, int32))(m, c, ak, l3)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	i = l3
	goto c
k:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	b = *(*float64)(unsafe.Add(a, uint32(g)))
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(b)<<1) {
		goto n
	}
	if base.F64_lt(b, float64(-2.147483648e+09))|base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		goto o
	}
	n = base.I32_trunc_sat_f64_s(b)
f:
	if base.F64_lt(b, float64(-2.147483648e+09)) != 0 {
		goto d
	}
	if base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		goto d
	}
	if base.F64_eq(b, base.F64_convert_i32_s(n)) != 0 {
		goto d
	}
	Fn11643(m, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
d:
	m.T0[ac].(func(*base.Module, int32, int32, int32))(m, c, n, l3)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	i = l3
	goto c
j:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	m.T0[Z].(func(*base.Module, int32, int32, int32))(m, c, X, l3)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	i = l3
	goto c
l:
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	o = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if 57 < o {
		l = d
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if o <= 47 {
		goto p
	}
q:
	p = d + 16
	q = f + 12
	h = 0
	B = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	r = base.B2i32(B == 45)
	C = p + r
	s = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	if base.B2i32(s == 48)&base.B2i32(2 <= uint32(j)) != 0 {
		e = h
		goto b
	}
	D = j - r
	if 10 < D {
		e = h
		goto b
	}
	if base.B2i32(D == 10)&base.B2i32(51 <= s) != 0 {
		e = h
		goto b
	}
	t = s - 48
	*(*int32)(unsafe.Add(a, uint32(q))) = t
	if B == 45 {
		goto r
	}
	E = 1
s:
	if j != E {
		goto t
	}
	k = t
u:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if U == 45 {
		goto v
	}
	if k < 0 {
		e = h
		goto b
	}
w:
	e = 1
b:
	if e != 0 {
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	l = V
e:
	Fn1446(m, c, l, 0, l3)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	i = l3
	goto c
h:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	g = z + 8
	A = R
	goto i
p:
	if o != 45 {
		l = d
		goto e
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if uint32((S-58)&255) < 246 {
		l = d
		goto e
	}
	goto q
r:
	E = 2
	goto s
t:
	F = r ^ -1 + j
	G = t
	u = C + 1
x:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	H = (T - 48) & 255
	if 9 < uint32(H) {
		e = h
		goto b
	}
	v = G*10 + H
	*(*int32)(unsafe.Add(a, uint32(q))) = v
	I = 1
	J = F - I
	if J != 0 {
		F = J
		G = v
		u = u + I
		goto x
	}
	k = v
	goto u
v:
	if k-1 < 0 {
		e = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 0 - k
	goto w
n:
	Fn11644(m, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	n = 0
	goto f
o:
	Fn11644(m, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	K = float64(4.294967296e+09)
	w = base.F64_copysign(base.F64_sub(b, base.F64_mul(base.F64_trunc(base.F64_mul(b, float64(2.3283064365386963e-10))), K)), b)
	if base.F64_lt(w, float64(0)) != 0 {
		goto y
	}
	L = w
z:
	n = base.I32_trunc_sat_f64_u(L)
	goto f
y:
	L = base.F64_add(base.F64_ceil(w), K)
	goto z
}
func Fn1788(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b int64
	var n, c, o, p, q, r, s, t, u, v, w, x, y, d, z, A int32
	var B, C, D, E, F, G, g, h, k, H, i, j, l, I, e, J int32
	var K, f int32
	b = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if n&8 != 0 {
		goto e
	}
	if b != 0 {
		goto f
	}
g:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if J&64 == 0 {
		goto d
	}
h:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = K ^ -1
d:
	f = 0
c:
	return f
e:
	if b != 0 {
		goto i
	}
j:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if z&64 != 0 {
		goto h
	}
	goto d
i:
	c = base.I32_wrap_i64(b)
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	switch o&7 - 1 {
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
	default:
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = p & c
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	goto j
q:
	if c == 0 {
		goto r
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = base.I32_rem_u_s(x, c)
	d = y
	goto a
p:
	if c == 0 {
		goto s
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = base.I32_div_u_s(v, c)
	d = w
	goto a
o:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = u * c
	goto a
n:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = t - c
	goto a
m:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = s + c
	goto a
l:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = r ^ c
	goto a
k:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = q | c
	goto a
s:
	return -1
r:
	return -1
f:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	switch A&7 - 1 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	case 4:
		goto x
	case 5:
		goto y
	case 6:
		goto z
	default:
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = B & base.I32_wrap_i64(b)
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	goto g
z:
	i = -1
	j = base.I32_wrap_i64(b)
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if base.B2i32(j == i)&base.B2i32(l == -2147483648) != 0 {
		f = i
		goto c
	}
	if j == 0 {
		f = i
		goto c
	}
	I = base.I32_rem_s(l, j)
	e = I
	goto b
y:
	g = -1
	h = base.I32_wrap_i64(b)
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if base.B2i32(h == g)&base.B2i32(k == -2147483648) != 0 {
		f = g
		goto c
	}
	if h == 0 {
		f = g
		goto c
	}
	H = base.I32_div_s(k, h)
	e = H
	goto b
x:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = G * base.I32_wrap_i64(b)
	goto b
w:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = F - base.I32_wrap_i64(b)
	goto b
v:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = E + base.I32_wrap_i64(b)
	goto b
u:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = D ^ base.I32_wrap_i64(b)
	goto b
t:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = C | base.I32_wrap_i64(b)
	goto b
}
func Fn1826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, z, r, b, s, t, n, A, c, B, d, C, g, o, h, p int32
	var u, v, D, i, w, E, j, q, k, x, y, F, e, G, H int32
	var f int64
	l = 0
	z = m.G0
	r = 1024
	b = z - r
	m.G0 = b
	base.MemoryFill(m, b, l, r)
	f = 4294967297
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	s = 1
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = s
	if l1&4096 != 0 {
		goto c
	}
d:
	if l1&8192 != 0 {
		goto e
	}
f:
	if l1&16384 != 0 {
		goto g
	}
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c = Fn9485(m, A&-8+24)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	d = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if g == d {
		e = d
		goto a
	}
	o = c + 16
	if g != 1 {
		goto i
	}
	k = d
	x = l
j:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n+16+x))))
	F = *(*int32)(unsafe.Add(a, uint32(b+y<<2)))
	if F == 0 {
		e = k
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(k+o))) = uint8(y)
	e = k + 1
a:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(e+c)+16)) = uint8(G)
	Fn11796(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 1024
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 2
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 3
	goto f
g:
	t = 4
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = t
	goto h
b:
	return 0
i:
	h = d
	p = l
k:
	u = p + n
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u+16))))
	D = *(*int32)(unsafe.Add(a, uint32(b+v<<2)))
	if D != 0 {
		goto l
	}
	i = h
m:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(u+17))))
	E = *(*int32)(unsafe.Add(a, uint32(b+w<<2)))
	if E != 0 {
		goto n
	}
	j = i
o:
	q = p + 2
	if g&-2 != q {
		h = j
		p = q
		goto k
	}
	if g&1 == 0 {
		e = j
		goto a
	}
	k = j
	x = q
	goto j
l:
	*(*uint8)(unsafe.Add(a, uint32(h+o))) = uint8(v)
	i = h + 1
	goto m
n:
	*(*uint8)(unsafe.Add(a, uint32(i+o))) = uint8(w)
	j = i + 1
	goto o
}
func Fn1958(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, I, j, J, v, K, k, c, L, N, l, O, w, P, p, q int32
	var x, y, z, n, A, o, B, Q, r, C, R, s, S, T, D, U int32
	var V, t, W, E, X, e, f, g, h, i, Y, Z, aa, ab, b, ac int32
	var ad, ae, F int32
	var af, u, G float64
	var ag, ah, ai, aj int64
	var H float32
	d = 0
	I = m.G0
	j = I - 16
	m.G0 = j
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if J != 3 {
		goto g
	}
	k = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[9]))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L == 8 {
		goto h
	}
	r = c
i:
	C = 1
	if r == 0 {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(r)+4))
	e = 0
	f = k
	g = C
	h = R + 16
	i = 3
a:
	Fn9525(m, i, g, h, e, f)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
k:
	m.G0 = j + 16
	return
e:
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z-8)))
	ab = m.G0
	b = ab - 48
	m.G0 = b
	ag = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	ac = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac
	ah = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	H = base.F32_demote_f64(G)
	*(*float32)(unsafe.Add(a, uint32(b)+16)) = H
	ad = Fn1980(m, aa, b, base.F32_add(H, float32(8)), float32(0))
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	m.G0 = b + 48
	if ad == 1 {
		goto l
	}
	F = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = F
	goto k
g:
	v = 3
	Fn9524(m, v, v)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		e = 0
		f = d
		g = d
		h = d
		i = 1
		goto a
	}
b:
	return
c:
	s = l0 - -64
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if S == 4 {
		goto n
	}
	D = 2
	U = Fn9548(m, s, j+12, D)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if U != 0 {
		goto f
	}
	e = 0
	f = s
	g = D
	h = d
	i = 9
	goto a
h:
	if c == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	l = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if l == c {
		goto c
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if O&1 != 0 {
		goto o
	}
	z = l
p:
	n = *(*int32)(unsafe.Add(a, uint32(z)+8))
	A = base.B2i32(n == c)
	if n == c {
		o = A
		goto d
	}
	if n != 0 {
		z = n
		goto p
	}
	o = A
d:
	B = o
q:
	if B != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, _consts[9]))
	r = Q
	goto i
o:
	w = *(*int32)(unsafe.Add(a, uint32(l)+272))
	if w == 0 {
		goto r
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)+288))
	p = P
	q = w - 1
s:
	x = *(*int32)(unsafe.Add(a, uint32(p)))
	y = base.B2i32(x == c)
	if x == c {
		o = y
		goto d
	}
	if q != 0 {
		p = p + 4
		q = q - 1
		goto s
	}
	o = y
	goto d
r:
	B = 0
	goto q
j:
	e = 18
	f = k
	g = C
	h = d
	i = 9
	goto a
f:
	t = l0 + 80
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if W == 5 {
		goto t
	}
	E = 3
	u = Fn9551(m, t, E)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if base.F64_eq(u, u) != 0 {
		G = u
		goto e
	}
	e = 20
	f = t
	g = E
	h = d
	i = 9
	goto a
n:
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = T
	goto f
t:
	af = *(*float64)(unsafe.Add(a, uint32(t)))
	G = af
	goto e
l:
	F = 3
	goto m
}
func Fn2274(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, c, h, b, i, t, j, k, u, v, Z, w, x, y, aa, z int32
	var A, B, C, ab, l, D, n, E, F, ac, G, H, I, e, J, K int32
	var L, N, o, f, O, ad, P, ae, Q, R, S, T, p, af, U, V int32
	var q, d, W, X, Y, r, g int64
	s = 0
	c = l0 + 104
	h = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	b = h & 7
	i = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	t = l2 << 3
	q = base.I64_extend_i32_u(t)
	j = s
	k = s
	d = q
b:
	if base.B2i32(j == 0)&base.B2i32(d == 0) != 0 {
		goto a
	}
	u = l0 + k
	v = u + 95
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	w = Z + (base.I32_wrap_i64(d)&255 + j)
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(w)
	x = int32(uint32(w) >> 8)
	W = int64(uint64(d) >> 8)
	if base.B2i32(x == 0)&base.B2i32(W == 0) != 0 {
		goto a
	}
	y = u + 94
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	z = aa + (base.I32_wrap_i64(W)&255 + x)
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(z)
	A = k - 2
	if A != -32 {
		j = int32(uint32(z) >> 8)
		k = A
		d = int64(uint64(d) >> 16)
		goto b
	}
a:
	B = 0
	if 9 <= uint32(t) {
		goto c
	}
	N = B
	o = h
	f = i
	g = q
d:
	if g != 0 {
		goto e
	}
f:
	U = f
	V = o + base.I32_wrap_i64(g)
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = V
	return
c:
	C = 8 - b
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(i+c))))
	l = B
	D = h
	n = i
	E = ab
	X = q
h:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l))))
	ac = E | int32(uint32(F)>>(uint(b)%32))
	*(*uint8)(unsafe.Add(a, uint32(n+c))) = uint8(ac)
	G = D + C
	if G != 512 {
		goto i
	}
	Fn2275(m, l0)
	a = m.M
	H = 0
	I = H
	e = H
j:
	J = F << (uint(C) % 32)
	*(*uint8)(unsafe.Add(a, uint32(e+c))) = uint8(J)
	K = l + 1
	L = I + b
	Y = 8
	r = X - Y
	if uint64(Y) < uint64(r) {
		l = K
		D = L
		n = e
		E = J
		X = r
		goto h
	}
	N = K
	o = L
	f = e
	g = r
	goto d
i:
	I = G
	e = n + 1
	goto j
k:
	Q = 8 - b
	R = o + Q
	if R != 512 {
		goto l
	}
	Fn2275(m, l0)
	a = m.M
	S = 0
	T = S
	p = S
m:
	af = P << (uint(Q) % 32)
	*(*uint8)(unsafe.Add(a, uint32(p+c))) = uint8(af)
	U = p
	V = T + b
	goto g
e:
	O = f + c
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1+N))))
	ae = ad | int32(uint32(P)>>(uint(b)%32))
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(ae)
	if g == 8 {
		goto k
	}
	goto f
l:
	T = R
	p = f + 1
	goto m
}
func Fn2344(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, d, b, T, U, V, u, h, W, i, X, j, Y, k, l, Z int32
	var aa, v, w, x, y, z, ab, c, A, f, ac, B, e, n, ad, C int32
	var D, E, F, o, p, G, H, I, ae, J, q, af, K, g, r, ag int32
	var ah, ai, aj, s, ak, L, N, O, P, Q, al, am, R, an, ao, ap int32
	var S int32
	_, _ = ad, ae
	t = 0
	d = m.G0
	b = d + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d+-32))) = d + -8
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d + -4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d + -24
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d + -20
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d + -16
	U = Fn9560(m, T, 9287069, d+-48)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == -1 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(Z) < 64 {
		v = u
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 64
	Fn8924(m, 0, 2, 8518105, b)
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
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if 0 <= w {
		L = w
		goto e
	}
	x = d + -12
	y = *(*int32)(unsafe.Add(a, uint32(b)+48))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ab = m.G0
	c = ab - 32
	m.G0 = c
	A = -1
	*(*int32)(unsafe.Add(a, uint32(x))) = A
	f = Fn27809(m, 20812000, v)
	a = m.M
	if f == A {
		goto k
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, _consts[2])) = e
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = y + 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z
	if z == e {
		K = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 24
	n = 8
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	ad = Fn27811(m, f, c+20, c+16, c+12, c+n)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if C == n {
		q = e
		goto g
	}
	D = 0
	E = C
	F = e
l:
	o = int32(uint32(8-E)>>2) + F
	if D&1 != 0 {
		q = o
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8
	if p != 0 {
		goto m
	}
	G = 0
n:
	if p != 0 {
		goto o
	}
	H = 0
p:
	I = 8
	ae = Fn27811(m, f, G, H, c+12, c+I)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if J != I {
		D = base.B2i32(p == 0)
		E = J
		F = o
		goto l
	}
	q = o
g:
	af = *(*int32)(unsafe.Add(a, _consts[2]))
	switch af {
	case 0, 1:
		K = q
		goto f
	default:
	case 25:
		goto q
	case 28:
		g = 5
		goto c
	}
	g = 6
c:
	Fn27813(m, f)
	a = m.M
	r = g
r:
	m.G0 = c + 32
	if r != 0 {
		goto s
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	s = ai + aj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	if 0 <= s {
		L = s
		goto e
	}
	Fn9533(m, 3, 9235878, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
j:
	h = *(*int32)(unsafe.Add(a, _consts[15]))
	if h != 0 {
		goto t
	}
u:
	i = *(*int32)(unsafe.Add(a, _consts[16]))
	if i != 0 {
		goto v
	}
w:
	j = *(*int32)(unsafe.Add(a, _consts[17]))
	if j != 0 {
		goto x
	}
y:
	k = 9164328
h:
	l = k
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	v = l
	goto d
t:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if W != 0 {
		l = h
		goto z
	}
	goto u
v:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if X != 0 {
		k = i
		goto h
	}
	goto w
x:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if Y != 0 {
		k = j
		goto h
	}
	goto y
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)+44))
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if O == 0 {
		goto A
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Q = 16
	al = *(*int32)(unsafe.Add(a, uint32(P)+12))
	am = *(*int32)(unsafe.Add(a, uint32(b)+60))
	R = Fn2345(m, d+-28, P+Q, al, N+Q, O, L, am, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn2340(m, R, 20812000, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if R != 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if S == -1 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = S
	goto b
k:
	ac = *(*int32)(unsafe.Add(a, _consts[2]))
	if ac == 28 {
		goto B
	}
	B = 1
C:
	r = B
	goto r
B:
	B = 2
	goto C
f:
	*(*int32)(unsafe.Add(a, uint32(x))) = K
	g = 0
	goto c
m:
	G = c + 20
	goto n
o:
	H = c + 16
	goto p
q:
	g = 4
	goto c
s:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn2340(m, r, 20812000, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2403(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, b, u, v, f, w, g, x, y, z, A, h, B, C, i, j int32
	var D, k, l, E, n, F, o, e, G, p, c, H, q, I, r, s int32
	var d int32
	var J float64
	var K, L, N, O, P int64
	t = m.G0
	b = t - 16
	m.G0 = b
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if u != 6 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(g)+12))
	y = Fn2409(m, g+16, int32(uint32(x)>>1), b+12, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	switch y {
	case 0:
		goto f
	default:
	case 4:
		goto g
	case 5:
		goto h
	}
i:
	if l0 == l1 {
		j = l1
		goto c
	}
	d = l1
b:
	m.G0 = b + 16
	return d
e:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if v == 0 {
		d = l0
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = w + 1
	d = l0
	goto b
c:
	Fn11796(m, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	k = 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = Fn2365(m, l+16, int32(uint32(E)>>(uint(k)%32)), b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if n == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	r = 262
	s = l1
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
	d = s
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	goto i
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	i = 4
	goto d
f:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if A != 0 {
		goto l
	}
m:
	j = l0
	goto c
h:
	J = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(l1))) = J
	i = 5
	goto d
a:
	return 0
l:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = B + 1
	goto m
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn2371(m, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if o <= 0 {
		goto n
	}
	p = o
o:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
	c = Fn9464(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(q)
	K = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = K
	L = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = L
	N = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = N
	O = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = O
	P = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = P
	I = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = I
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 188978561024
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	r = k
	s = q
	goto k
n:
	p = 7
	goto o
}
func Fn2660(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, y, b, z, A, B, C, p, q, D, E, h, F, G, i, j int32
	var H, r, s, t, I, c, e, J, k, l, u, v, n, K, L, w int32
	var N, x, O, P, f, g, d, Q, R, S, T, U, V, W, X int32
	o = 0
	y = m.G0
	b = y - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	Fn2371(m, o)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	C = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	p = 16
	*(*int32)(unsafe.Add(a, uint32(b))) = b + p
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	if B == 8 {
		goto d
	}
	q = 0
e:
	D = Fn9561(m, A, q, 8719011, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 29 <= uint32(h) {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	i = *(*int32)(unsafe.Add(a, uint32(G)))
	j = i - 16
	Fn2371(m, j)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	r = i - 8
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s == 0 {
		goto g
	}
	c = i - 12
	e = Fn24996(m, s, h, b+20, 4, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	k = b + 20
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l != 15 {
		f = e
		g = l
		d = k
		goto c
	}
	if uint32(e) < 4 {
		f = e
		g = l
		d = k
		goto c
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	v = e + 1
	n = Fn9488(m, v, 2, u)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	w = Fn24996(m, L, h, n, v, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if x <= 0 {
		goto h
	}
	Fn9438(m, n)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	f = w
	g = P
	d = k
c:
	*(*int32)(unsafe.Add(a, _consts[26])) = g
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < Q {
		goto i
	}
	S = Fn2365(m, d, f, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if d != b+20 {
		goto j
	}
k:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[26])) = V
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < W {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = S
b:
	m.G0 = b + 32
	return
a:
	return
d:
	q = l0 + p
	goto e
f:
	Fn2376(m, 1, 8781816)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	t = 0
	Fn11869(m, t, 8597536, t)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
h:
	f = w
	g = x
	d = n
	goto c
i:
	Fn2379(m, j, 8781789)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	Fn9438(m, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto k
l:
	Fn2379(m, j, 9163981)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var l, c, b, t, f, u, v, w, n, x, o, y, p, z, A, B int32
	var q, C, D, E, F, h, i, r, G, s, H, I, J, K, L, N int32
	var O, P, j, k, g, Q, R, S, T, U, d, V, W, X, Y, Z int32
	var aa, ab, ac, ad, e int32
	_, _, _, _ = H, J, V, X
	l = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	Fn2371(m, l)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = l0 - 16
	Fn2371(m, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if l1 != 0 {
		goto f
	}
	q = l0 - 4
	C = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	E = Fn26779(m, C, l2, D, l0-12)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E
	h = l2
	i = l
g:
	r = l0 - 12
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, _consts[26])) = G
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if 0 < s {
		goto h
	}
	if l4 != 0 {
		goto d
	}
	if s&-2 != -128 {
		goto d
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	g = c + -8
	if g == j {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if Q <= 0 {
		goto j
	}
k:
	d = 0
b:
	if l1 == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	X = Fn11843(m, c+-4, 0, 8565628, c+-48)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
e:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn2379(m, f, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9438(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 1
	e = l3
c:
	m.G0 = b - -64
	return e
a:
	return 0
f:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if v == 0 {
		goto m
	}
	o = l0 - 4
	y = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	p = l1 + 16
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	A = Fn26792(m, y, p, z, l0-12)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A
	h = 0
	i = p
	goto g
m:
	if l5 != 0 {
		goto n
	}
	n = 0
	Fn11873(m, 8391652, n)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = n
	goto c
n:
	Fn9538(m, l5)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = 0
	goto c
h:
	if l1 == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	J = Fn11843(m, c+-4, 0, 9261690, c+-16)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
p:
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn2379(m, f, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9438(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 1
	e = l3
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	H = Fn11843(m, c+-4, 0, 8953839, c+-32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto p
d:
	Fn2833(m, l3, f)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	e = l3
	goto c
i:
	d = 0
	goto b
j:
	if k == 0 {
		goto q
	}
	switch j {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	goto k
q:
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	d = 0
	goto b
s:
	T = *(*int32)(unsafe.Add(a, uint32(k)+12))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	d = U
	goto b
r:
	R = *(*int32)(unsafe.Add(a, uint32(k)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	d = S
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	V = Fn11843(m, c+-4, 0, 8565582, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn3058(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, I, b, J, K, i, g, j, L, p, N, q, O, P, r, Q int32
	var R, k, d, S, T, U, s, V, W, t, u, h, v, w, X, Y int32
	var x, y, l, Z, e, z, aa, ab, n, A, B, f, ac, ad, ae, af int32
	var ag, C, ah, ai, D, E, F, o, G, aj, ak, al, am, an, ao, H int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b = Fn3028(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if g != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	p = i
h:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 7
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	q = b + 8
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	r = Fn3111(m, l1, q, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if r != 0 {
		goto i
	}
	R = 20856144
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(k+d-1))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[27]))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[27]))))
	V = *(*int32)(unsafe.Add(a, _consts[28]))
	W = base.I32_rem_u_s(T*(s*s)+d, V)
	t = W << 4
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[29])))
	if u == 0 {
		goto d
	}
	h = t + 20856160
	v = u
j:
	w = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if d == w {
		goto k
	}
	if uint32(d) < uint32(w) {
		goto d
	}
l:
	Y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	x = Y << 4
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[30])))
	if y != 0 {
		h = R + x
		v = y
		goto j
	}
d:
	l = 0
m:
	if l != 0 {
		goto n
	}
	e = 0
o:
	if e == 0 {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 11 < uint32(n) {
		goto b
	}
	A = int32(1) << (uint(n) % 32)
	if A&2596 == 0 {
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	af = Fn3008(m, ad, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto e
	}
	C = 12
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = C
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(ah)+51)) = uint8(ai)
	return C
a:
	return 0
f:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	return 1
g:
	j = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if j != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = b
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = L
	goto h
r:
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = b
	goto s
i:
	H = r
t:
	return H
k:
	X = Fn3001(m, v, k, d)
	a = m.M
	if X == 0 {
		goto l
	}
	l = h
	goto m
n:
	Z = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = Z
	goto o
p:
	z = 12
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = z
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(aa)+51)) = uint8(ab)
	return z
e:
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	H = ao
	goto t
b:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	G = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = Fn3107(m, l0, l1, e+20, l2, aj)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto e
	}
	Fn3067(m, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = o
	goto b
u:
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 262144 <= uint32(f) {
		goto v
	}
	E = 512
	if D != 1 {
		goto w
	}
	F = f&511 | E
x:
	o = F
	goto c
q:
	if A&1280 == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = *(*int32)(unsafe.Add(a, uint32(B)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ac != 0 {
		goto u
	}
	o = f&261632 + 512 | f&-261633
	goto c
v:
	if D != 1 {
		goto b
	}
	o = f&-261633 | 512
	goto c
w:
	F = E
	goto x
}
func Fn3106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, h, ad, ae, l, af, ag, C, f, d, s, D, E, o, F, t int32
	var G, H, i, I, p, J, K, L, N, u, v, w, b, n, ah, ai int32
	var O, P, g, e, x, Q, R, q, S, y, T, U, j, V, r, W int32
	var X, Y, Z, z, A, B, c, aj, aa, ab, k int32
	ac = m.G0
	h = ac - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l2
	if uint32(l3) < uint32(l2+3) {
		goto f
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	if uint32(ad|ae<<8-49088) < 4294959296 {
		goto f
	}
	l = Fn3083(m, l0, l1, l2, l3)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto g
	}
	if l == 0 {
		goto n
	}
	if uint32(l3) <= uint32(l) {
		goto h
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ag != 40 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 2
	k = l + 1
d:
	m.G0 = h + 16
	return k
f:
	C = h + 8
	f = *(*int32)(unsafe.Add(a, uint32(C)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32(d) <= 223 {
		goto o
	}
	if uint32(d) <= 239 {
		goto p
	}
	i = 2097151
	if 244 < uint32(d) {
		b = i
		goto a
	}
	I = f + 3
	if uint32(l3) <= uint32(I) {
		b = i
		goto a
	}
	p = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	switch d - 240 {
	case 0:
		goto q
	default:
	case 4:
		goto r
	}
	if -65 < p {
		b = i
		goto a
	}
i:
	J = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	if -65 < J {
		b = i
		goto a
	}
	K = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	if -65 < K {
		b = i
		goto a
	}
	L = 6
	N = 63
	u = K
	v = 4
	w = (d<<(uint(L)%32)&448|p&N)<<12 | J&N<<(uint(L)%32)
j:
	*(*int32)(unsafe.Add(a, uint32(C))) = v + f
	b = w | u&63
a:
	if b == 2097151 {
		goto c
	}
	if uint32(b) <= 12271 {
		goto s
	}
	if uint32(b) < 12289 {
		goto e
	}
	if uint32(b) <= 64975 {
		goto t
	}
	if uint32(b) < 65008 {
		goto e
	}
	if uint32(b) < 65534 {
		goto c
	}
	if uint32(b-65536) < 1048576 {
		goto c
	}
e:
	if uint32(b-8255) < 2 {
		goto c
	}
	if 1 < uint32(b-8204) {
		goto u
	}
c:
	n = Fn3083(m, l0, l1, l2, l3)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto g
	}
	if n == 0 {
		goto v
	}
	if uint32(l3) <= uint32(n) {
		goto k
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ai != 40 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 2
	k = n + 1
	goto d
g:
	return 0
n:
	k = 0
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 1
	k = l
	goto d
u:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l2
	O = int32(*(*int8)(unsafe.Add(a, uint32(l2))))
	if 0 <= O {
		goto w
	}
	P = h + 12
	g = *(*int32)(unsafe.Add(a, uint32(P)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32(e) <= 223 {
		goto x
	}
	if uint32(e) <= 239 {
		goto y
	}
	j = 2097151
	if 244 < uint32(e) {
		c = j
		goto b
	}
	V = g + 3
	if uint32(l3) <= uint32(V) {
		c = j
		goto b
	}
	r = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	switch e - 240 {
	case 0:
		goto z
	default:
	case 4:
		goto A
	}
	if -65 < r {
		c = j
		goto b
	}
l:
	W = int32(*(*int8)(unsafe.Add(a, uint32(g)+2)))
	if -65 < W {
		c = j
		goto b
	}
	X = int32(*(*int8)(unsafe.Add(a, uint32(V))))
	if -65 < X {
		c = j
		goto b
	}
	Y = 6
	Z = 63
	z = X
	A = 4
	B = (e<<(uint(Y)%32)&448|r&Z)<<12 | W&Z<<(uint(Y)%32)
m:
	*(*int32)(unsafe.Add(a, uint32(P))) = A + g
	c = B | z&63
b:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aa = c
	ab = aj
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 12
	k = ab
	goto d
o:
	s = 2097151
	if uint32(d) < 194 {
		b = s
		goto a
	}
	D = f + 1
	if uint32(l3) <= uint32(D) {
		b = s
		goto a
	}
	E = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	if -65 < E {
		b = s
		goto a
	}
	u = E
	v = 2
	w = d << 6 & 1984
	goto j
p:
	o = 2097151
	F = f + 2
	if uint32(l3) <= uint32(F) {
		b = o
		goto a
	}
	t = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	if d == 224 {
		goto C
	}
	if -65 < t {
		b = o
		goto a
	}
D:
	G = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	if -65 < G {
		b = o
		goto a
	}
	H = 6
	u = G
	v = 3
	w = (d<<(uint(H)%32)&960 | t&63) << (uint(H) % 32)
	goto j
C:
	if 224 <= uint32((t - -64)&255) {
		goto D
	}
	b = o
	goto a
r:
	if p <= -113 {
		goto i
	}
	b = i
	goto a
q:
	if 208 <= uint32((p - -64)&255) {
		goto i
	}
	b = i
	goto a
s:
	if uint32(b) <= 8191 {
		goto E
	}
	if uint32(b) < 8304 {
		goto e
	}
	if 4294964624 <= uint32(b-11264) {
		goto e
	}
	goto c
E:
	if 894 < uint32(b) {
		goto c
	}
	if 645 <= uint32(b-248) {
		goto e
	}
	goto c
t:
	if 4294960896 <= uint32(b-63744) {
		goto e
	}
	goto c
v:
	k = 0
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 1
	k = n
	goto d
w:
	aa = O
	ab = l2 + 1
	goto B
x:
	x = 2097151
	if uint32(e) < 194 {
		c = x
		goto b
	}
	Q = g + 1
	if uint32(l3) <= uint32(Q) {
		c = x
		goto b
	}
	R = int32(*(*int8)(unsafe.Add(a, uint32(Q))))
	if -65 < R {
		c = x
		goto b
	}
	z = R
	A = 2
	B = e << 6 & 1984
	goto m
y:
	q = 2097151
	S = g + 2
	if uint32(l3) <= uint32(S) {
		c = q
		goto b
	}
	y = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	if e == 224 {
		goto F
	}
	if -65 < y {
		c = q
		goto b
	}
G:
	T = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	if -65 < T {
		c = q
		goto b
	}
	U = 6
	z = T
	A = 3
	B = (e<<(uint(U)%32)&960 | y&63) << (uint(U) % 32)
	goto m
F:
	if 224 <= uint32((y - -64)&255) {
		goto G
	}
	c = q
	goto b
A:
	if r <= -113 {
		goto l
	}
	c = j
	goto b
z:
	if 208 <= uint32((r - -64)&255) {
		goto l
	}
	c = j
	goto b
}
func Fn3236(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, b, e, s, t, c, d, f, l, u, g, n, v, w, x int32
	var y, h, o, z, p, q, A, r, B, C, D, i int32
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(j) < uint32(l2) {
		goto d
	}
e:
	return 0
d:
	k = j
f:
	b = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(b) <= 127 {
		goto g
	}
	if 65511 < uint32(b) {
		goto a
	}
	if uint32(b) <= 13277 {
		goto h
	}
	if uint32(b) < 19968 {
		goto a
	}
	if uint32(b) < 55204 {
		goto i
	}
	if uint32(b) < 63744 {
		goto a
	}
	if b == 65511 {
		goto a
	}
	c = 25332112
	d = -127488
b:
	f = int32(*(*uint16)(unsafe.Add(a, uint32(d+(c+b<<1)))))
	if f != 65535 {
		goto j
	}
a:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(u) < uint32(g+n) {
		goto l
	}
	if g != 0 {
		goto m
	}
n:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + x
c:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = D + 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	if uint32(i) < uint32(l2) {
		k = i
		goto f
	}
	goto e
g:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e != s {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
		t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*uint8)(unsafe.Add(a, uint32(t+e))) = uint8(b)
		goto c
	}
	return 15
j:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(y) < uint32(h+2) {
		goto o
	}
	o = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + o
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = 190
	q = base.I32_div_u_s(f&65535, p)
	A = q - 127
	*(*uint8)(unsafe.Add(a, uint32(z+h))) = uint8(A)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r + o
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = f - q*p + 65
	*(*uint8)(unsafe.Add(a, uint32(r+B))) = uint8(C)
	goto c
h:
	if uint32(b-161) < 945 {
		goto p
	}
	if uint32(b) <= 8212 {
		goto a
	}
	c = 25251488
	d = -16426
	goto b
p:
	c = 25249584
	d = -322
	goto b
i:
	c = 25261632
	d = -39936
	goto b
k:
	return 1
l:
	return 15
m:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+n, l, g)
	goto n
o:
	return 15
}
func Fn3434(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, c, k, l, n, f, o, p, q, g, r, s, d, t, u int32
	var v, w, x, y, z, A, B, C, D, E, F, G, H, I, h, b int32
	var J int32
	var e int64
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < 0 {
		goto d
	}
	if l1 == l2 {
		goto e
	}
	c = l1
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch k {
	case 0:
		goto g
	default:
	case 9, 10, 12, 13, 32:
		goto h
	case 47:
		goto i
	case 61:
		goto j
	case 62:
		goto k
	}
l:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if A&16 == 0 {
		goto m
	}
n:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	E = Fn3352(m, C, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2582
	G = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	I = *(*int32)(unsafe.Add(a, uint32(H)+28))
	*(*int32)(unsafe.Add(a, uint32(I))) = c
	b = c
a:
	J = m.G0
	m.G0 = J + 32
	return b
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b = l1
	goto a
p:
	b = l2
	goto a
c:
	goto p
h:
	h = c + 1
	if h != l2 {
		c = h
		goto f
	}
	goto c
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if w != 1 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn3114(m, x, y, 16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	b = l2
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2511
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if l&16 == 0 {
		goto q
	}
r:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f)+44)))
	if o&1 != 0 {
		goto s
	}
	g = f
t:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, l0, g, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	if d == 0 {
		goto u
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(d))) = e
	v = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = v
	b = c + 1
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2584
	b = c + 1
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2548
	b = c + 1
	goto a
q:
	Fn3365(m, l0)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto r
	}
b:
	return 0
s:
	Fn3366(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	g = q
	goto t
u:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if u != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	b = l2
	goto a
m:
	Fn3365(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto a
}
func Fn3634(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, Q, b, t, u, R, e, S, T, v, w, U, f, g, x, y int32
	var z, V, A, B, C, D, E, F, G, W, X, d, H, Y, I, h int32
	var Z, J, aa, K, L, i, j, k, l, n, o, N, ab, ac, p, q int32
	var r, O, s, ad, P int32
	c = 0
	Q = m.G0
	b = Q - 528
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(t-3) <= 4294967293 {
		goto f
	}
	e = l0 + 48
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if S == 6 {
		goto g
	}
	v = 1
	w = Fn9542(m, e, v)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if w != 0 {
		f = w
		goto c
	}
	A = e
	B = v
	C = 4
h:
	D = 9
	E = A
	F = C
	G = B
i:
	Fn9525(m, D, G, 0, F, E)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	m.G0 = b + 528
	return
b:
	H = Fn3616(m, d, 2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if H == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 16
	I = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	if I != 0 {
		goto j
	}
	P = c
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = P
	goto d
l:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	d = X
	goto b
f:
	u = 1
	Fn9524(m, u, 2)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		D = u
		E = c
		F = c
		G = c
		goto i
	}
a:
	return
c:
	if t == 1 {
		d = c
		goto b
	}
	g = l0 - -64
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if x == 6 {
		goto l
	}
	if x == 1 {
		d = c
		goto b
	}
	y = 2
	z = Fn9542(m, g, y)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if z != 0 {
		d = z
		goto b
	}
	A = g
	B = y
	C = 5
	goto h
g:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	f = T
	goto c
j:
	h = c
m:
	Z = *(*int32)(unsafe.Add(a, uint32(H)+32))
	J = m.T0[Z].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b+12, b+8, b+16, 128, b+4)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if J != 0 {
		goto n
	}
	s = h
o:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ad != 0 {
		h = s
		goto m
	}
	P = s
	goto k
n:
	K = J
	L = h
p:
	i = 1
	j = K - i
	k = *(*int32)(unsafe.Add(a, uint32(b+16+j<<2)))
	if uint32(k) < 4352 {
		r = i
		goto e
	}
	l = 126
	n = 0
q:
	o = int32(uint32(l+n) >> 1)
	N = o << 3
	ab = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[31])))
	if uint32(k) < uint32(ab) {
		goto r
	}
	ac = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[32])))
	if uint32(k) <= uint32(ac) {
		goto s
	}
	p = l
	q = o + 1
t:
	if uint32(q) < uint32(p) {
		l = p
		n = q
		goto q
	}
	r = i
e:
	O = L + r
	if j != 0 {
		K = j
		L = O
		goto p
	}
	s = O
	goto o
r:
	p = o
	q = n
	goto t
s:
	r = 2
	goto e
}
func Fn3950(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, o, b, p, q, r, g, s, t, u, d, f, v, w, x, y int32
	var z, A, B, c, h, C, D, E, i, F, G, H, I, J, K, L int32
	var N, j, O, P, Q, R, S, k, T, U, V, W, X, l, Y, Z int32
	var aa, ab, ac, n, ad, ae, af, ag, ah int32
	e = 0
	o = m.G0
	b = o - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	r = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 84
	if q == 8 {
		goto d
	}
	g = e
e:
	s = Fn9561(m, p, g, 9287076, b+48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+92))
	d = *(*int32)(unsafe.Add(a, uint32(u)))
	f = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if f == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(y) <= 1 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	G = *(*int32)(unsafe.Add(a, uint32(b)+84))
	H = *(*int32)(unsafe.Add(a, uint32(i)+856))
	I = *(*int32)(unsafe.Add(a, uint32(H)+208))
	J = m.T0[I].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, 1, F, G)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 1 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 96
	return
d:
	g = l0 + 16
	goto e
a:
	return
f:
	v = *(*int32)(unsafe.Add(a, uint32(d)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	Fn11869(m, 0, 8914978, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
g:
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	Fn11869(m, 0, 8893983, b+16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
h:
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	Fn11869(m, 0, 8893983, b+32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
i:
	L = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if L&1 == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(j)+856))
	P = *(*int32)(unsafe.Add(a, uint32(O)+68))
	Q = m.T0[P].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(k)+856))
	U = *(*int32)(unsafe.Add(a, uint32(T)+76))
	V = m.T0[U].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(l)+856))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+68))
	aa = m.T0[Z].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(n)+856))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+72))
	af = m.T0[ae].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn4094(m, V, aa, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn4058(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, p, b, q, r, s, g, t, u, v, d, e, w, x, y, z int32
	var A, B, C, c, h, D, E, F, G, H, i, I, j, J, K, L int32
	var N, O, P, Q, k, R, S, T, U, V, l, W, X, Y, Z, aa int32
	var n, ab, ac, ad, ae, af, o, ag, ah, ai, aj, ak int32
	f = 0
	p = m.G0
	b = p - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	s = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 68
	if r == 8 {
		goto d
	}
	g = f
e:
	t = Fn9561(m, q, g, 8556645, b+48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(v)))
	e = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if e == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(z) <= 1 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if G == 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	K = *(*int32)(unsafe.Add(a, uint32(j)+856))
	L = *(*int32)(unsafe.Add(a, uint32(K)+216))
	N = m.T0[L].(func(*base.Module, int32, int32) int32)(m, j, J)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 1 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 80
	return
d:
	g = l0 + 16
	goto e
a:
	return
f:
	w = *(*int32)(unsafe.Add(a, uint32(d)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	Fn11869(m, 0, 8914978, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
g:
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	Fn11869(m, 0, 8893983, b+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
h:
	D = *(*int32)(unsafe.Add(a, uint32(d)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	Fn11869(m, 0, 8893983, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
i:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if H == 8 {
		goto k
	}
	i = 2
l:
	Fn9538(m, i)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
k:
	i = 1
	goto l
j:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if P&1 == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(k)+856))
	S = *(*int32)(unsafe.Add(a, uint32(R)+68))
	T = m.T0[S].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(l)+856))
	X = *(*int32)(unsafe.Add(a, uint32(W)+76))
	Y = m.T0[X].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(n)+856))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+68))
	ad = m.T0[ac].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(o)+856))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+72))
	ai = m.T0[ah].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn4094(m, Y, ad, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn4059(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, p, b, q, r, s, g, t, u, v, d, e, w, x, y, z int32
	var A, B, C, c, h, D, E, F, G, H, i, I, j, J, K, L int32
	var N, O, P, Q, k, R, S, T, U, V, l, W, X, Y, Z, aa int32
	var n, ab, ac, ad, ae, af, o, ag, ah, ai, aj, ak int32
	f = 0
	p = m.G0
	b = p - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	s = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 68
	if r == 8 {
		goto d
	}
	g = f
e:
	t = Fn9561(m, q, g, 8556645, b+48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(v)))
	e = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if e == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(z) <= 1 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if G == 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	K = *(*int32)(unsafe.Add(a, uint32(j)+856))
	L = *(*int32)(unsafe.Add(a, uint32(K)+220))
	N = m.T0[L].(func(*base.Module, int32, int32) int32)(m, j, J)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 1 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 80
	return
d:
	g = l0 + 16
	goto e
a:
	return
f:
	w = *(*int32)(unsafe.Add(a, uint32(d)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	Fn11869(m, 0, 8914978, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
g:
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	Fn11869(m, 0, 8893983, b+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
h:
	D = *(*int32)(unsafe.Add(a, uint32(d)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	Fn11869(m, 0, 8893983, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
i:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if H == 8 {
		goto k
	}
	i = 2
l:
	Fn9538(m, i)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
k:
	i = 1
	goto l
j:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if P&1 == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(k)+856))
	S = *(*int32)(unsafe.Add(a, uint32(R)+68))
	T = m.T0[S].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(l)+856))
	X = *(*int32)(unsafe.Add(a, uint32(W)+76))
	Y = m.T0[X].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(n)+856))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+68))
	ad = m.T0[ac].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(o)+856))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+72))
	ai = m.T0[ah].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn4094(m, Y, ad, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn4271(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, b, I, J, K, n, e, f, o, L, N, p, q, r, O, s int32
	var g, t, u, d, h, v, P, w, Q, i, R, x, y, z, A, B int32
	var j, S, T, U, V, C, W, X, c, Y, Z, aa, ab, ac, k, D int32
	var ad, ae, E, af, ag, F, ah, G, H int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if l == 0 {
		goto g
	}
	b = l
a:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if I != l1 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	n = J + K
	if n != 0 {
		goto h
	}
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if r == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if O == 0 {
		goto d
	}
	s = 0
	g = s
	t = r
	u = s
j:
	d = g << 3
	h = g
	v = t
k:
	P = *(*int32)(unsafe.Add(a, uint32(d+v)))
	w = Fn10036(m, P, 0, 128)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = *(*int32)(unsafe.Add(a, uint32(i+d+4)))
	if w == R {
		goto l
	}
	if w != 0 {
		goto c
	}
	z = 1
	A = h + z
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(A) < uint32(B) {
		g = A
		t = i
		u = z
		goto j
	}
	if B == 0 {
		goto a
	}
m:
	j = 0
	k = j
	D = j
n:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+k)))
	E = 0
	af = Fn10036(m, ae, E, E)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if af == 0 {
		G = j
		goto e
	}
	F = D + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(F) < uint32(ah) {
		k = k + 8
		D = F
		goto n
	}
	goto a
g:
	return 0
o:
	return 0
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H != 0 {
		b = H
		goto a
	}
	goto o
p:
	return G
h:
	e = l2
	f = b + 28
	o = n
q:
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if L != N {
		goto c
	}
	p = 4
	q = o - 1
	if q != 0 {
		e = e + p
		f = f + p
		o = q
		goto q
	}
	goto i
e:
	goto p
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+20))
	T = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn11859(m, S, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, _consts[35]))
	C = *(*int32)(unsafe.Add(a, uint32(V)+44))
	W = *(*int32)(unsafe.Add(a, _consts[36]))
	if uint32(W) < uint32(C) {
		goto r
	}
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+4)))
	if Z&32 == 0 {
		G = c
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, _consts[37]))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa+ac))) = c
	return c
s:
	if u == 0 {
		goto d
	}
	if y == 0 {
		goto a
	}
	goto m
b:
	return 0
l:
	x = h + 1
	y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(x) < uint32(y) {
		d = d + 8
		h = x
		v = i
		goto k
	}
	goto s
r:
	Fn11878(m, C)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	goto f
	goto f
}
func Fn4370(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, z, b, f, r, A, g, s, B, C, t, u, D, h, i, j int32
	var k, E, F, d, c, v, G, H, I, J, l, K, L, n, N, o int32
	var O, w, x, p, P, Q, R, y, q, S, T, U, V, W int32
	e = 0
	z = m.G0
	b = z - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(f) {
		goto g
	}
	if f == 0 {
		d = e
		goto b
	}
	g = 1
	s = l0 + 48
	B = Fn9541(m, s, b+12, g, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto h
	}
	t = 2
	if f != t {
		goto i
	}
	u = l0 - -64
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if D == 7 {
		goto j
	}
	h = 6
	i = u
	j = t
	k = 9
e:
	Fn9525(m, k, j, 0, h, i)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = c - 24
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if G == 0 {
		goto k
	}
	l = c - 80
	K = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	L = int32(*(*uint16)(unsafe.Add(a, _consts[39])))
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(L)
	n = c - 48
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	o = c - 44
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if w == 0 {
		goto l
	}
	p = w
m:
	if d == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if P == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(p)+188))
	if Q != 0 {
		goto d
	}
	Fn9533(m, 2, 8583958, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
j:
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	d = F
	goto b
g:
	r = 0
	Fn9524(m, r, 2)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		h = r
		i = e
		j = e
		k = 1
		goto e
	}
a:
	return
h:
	h = 0
	i = s
	j = 1
	k = g
	goto e
i:
	d = 0
	goto b
k:
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 16
	Fn11869(m, 0, 8893807, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
l:
	x = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	p = x
	goto m
d:
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	y = c - 88
	q = 0
	S = Fn4366(m, y, l1, 8, q, q, q)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	*(*int32)(unsafe.Add(a, uint32(o))) = O
	goto c
n:
	U = Fn27948(m, l, 9209722)
	a = m.M
	if U != 0 {
		goto p
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto o
p:
	V = *(*int32)(unsafe.Add(a, uint32(v)))
	Fn4327(m, V, y)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn4717(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ab, c, ac, ad, ae, af, ag, ah, ai, C, aj, ak, D, o, E, p int32
	var q, al, F, am, d, G, H, I, J, r, f, s, g, t, an, ao int32
	var u, K, L, N, h, i, ap, aq, ar, O, e, as, at, v, P, au int32
	var av, aw, Q, ax, w, ay, az, b, aA, aB, aC, R, S, aD, aE, x int32
	var y, aF, T, z, U, j, k, aG, V, aH, aI, W, A, X, B, l int32
	var Y, aJ, n, aK, aL, Z, aM, aN, aa, aO, aP int32
	_ = aD
	ab = m.G0
	c = ab - 16
	m.G0 = c
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if ac != 1 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, _consts[42]))
	ae = *(*int32)(unsafe.Add(a, _consts[43]))
	if ad|ae&8 == 0 {
		goto n
	}
o:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	ah = Fn9556(m, ag, 8631466, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if ah == -1 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aj == 47 {
		goto a
	}
	ak = Fn27963(m, C, 9214126)
	a = m.M
	if ak != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[44]))
	if D != 0 {
		d = D
		goto c
	}
	o = 0
	E = *(*int32)(unsafe.Add(a, _consts[45]))
	if E == o {
		d = o
		goto c
	}
	p = E
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if q != 0 {
		goto q
	}
r:
	F = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if F != 0 {
		p = F
		goto p
	}
	d = o
c:
	if d == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(G) < 7 {
		goto a
	}
	H = d + 16
	I = 9214035
	J = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if J != 0 {
		goto s
	}
	N = I
t:
	h = N
	i = 0
d:
	ap = Fn27806(m, i)
	a = m.M
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	ar = Fn27806(m, aq)
	a = m.M
	if ap-ar != 0 {
		goto a
	}
	O = 0
	e = Fn4836(m, H, G, O, 2, O)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if e == 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)+12))
	v = 0
	P = Fn4877(m, e+16, at, v, v, v)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if av&64 != 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = aw - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		goto f
	}
	Fn9438(m, e)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
f:
	if P == 0 {
		goto g
	}
	w = P + 36
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b = Fn4834(m, ay, az, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if aB == 47 {
		goto u
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if S == 0 {
		goto v
	}
	x = S
w:
	y = *(*int32)(unsafe.Add(a, uint32(w)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(w)+12))
	T = *(*int32)(unsafe.Add(a, uint32(y+(aF|x)<<2)))
	if T == -1 {
		goto x
	}
	z = T + y
	U = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if U == b {
		B = z
		goto h
	}
	j = z
	k = U
y:
	aG = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if aG != x {
		goto e
	}
	if k == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if V != aH {
		goto e
	}
	aI = Fn27942(m, k+16, b+16, V)
	a = m.M
	if aI == 0 {
		B = j
		goto h
	}
e:
	W = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if W == -1 {
		goto z
	}
	A = W + y
	X = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if X != b {
		j = A
		k = X
		goto y
	}
	B = A
h:
	l = B
i:
	if l != 0 {
		Y = l
		goto j
	}
	n = 0
k:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aK&64 != 0 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = aL - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	if Z != 0 {
		goto l
	}
	Fn9438(m, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
l:
	if n == 0 {
		goto g
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(n)+106)))
	if aN&8 != 0 {
		goto A
	}
	aa = 3
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aa
m:
	m.G0 = c + 16
	return
a:
	aO = *(*int32)(unsafe.Add(a, _consts[46]))
	m.T0[aO].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	goto m
n:
	af = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if af&8 != 0 {
		goto a
	}
	goto o
b:
	return
C:
	am = *(*int32)(unsafe.Add(a, uint32(q)+104))
	d = am
	goto c
q:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if al != 1 {
		goto C
	}
	goto r
s:
	r = d + 17
	f = I
	s = 6
	g = J
D:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if t == 0 {
		h = f
		i = g
		goto d
	}
	if s == 0 {
		h = f
		i = g
		goto d
	}
	if g != t {
		goto E
	}
F:
	u = 1
	K = f + u
	L = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if L != 0 {
		r = r + u
		f = K
		s = s - u
		g = L
		goto D
	}
	N = K
	goto t
E:
	an = Fn27806(m, g)
	a = m.M
	ao = Fn27806(m, t)
	a = m.M
	if an != ao {
		h = f
		i = g
		goto d
	}
	goto F
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto m
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	n = aJ
	goto k
u:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = Fn11250(m, w, b+17, aC-1)
	a = m.M
	if R != 0 {
		Y = R
		goto j
	}
	n = 0
	goto k
v:
	aD = Fn11765(m, b)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = aE
	goto w
x:
	l = 0
	goto i
z:
	l = 0
	goto i
A:
	aa = 2
	goto B
}
func Fn4718(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ab, c, ac, ad, ae, af, ag, ah, ai, C, aj, ak, D, o, E, p int32
	var q, al, F, am, d, G, H, I, J, r, f, s, g, t, an, ao int32
	var u, K, L, N, h, i, ap, aq, ar, O, e, as, at, v, P, au int32
	var av, aw, Q, ax, w, ay, az, b, aA, aB, aC, R, S, aD, aE, x int32
	var y, aF, T, z, U, j, k, aG, V, aH, aI, W, A, X, B, l int32
	var Y, aJ, n, aK, aL, Z, aM, aN, aa, aO, aP int32
	_ = aD
	ab = m.G0
	c = ab - 16
	m.G0 = c
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if ac != 1 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, _consts[42]))
	ae = *(*int32)(unsafe.Add(a, _consts[43]))
	if ad|ae&8 == 0 {
		goto n
	}
o:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	ah = Fn9556(m, ag, 8631466, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if ah == -1 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aj == 47 {
		goto a
	}
	ak = Fn27963(m, C, 9214126)
	a = m.M
	if ak != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[44]))
	if D != 0 {
		d = D
		goto c
	}
	o = 0
	E = *(*int32)(unsafe.Add(a, _consts[45]))
	if E == o {
		d = o
		goto c
	}
	p = E
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if q != 0 {
		goto q
	}
r:
	F = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if F != 0 {
		p = F
		goto p
	}
	d = o
c:
	if d == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(G) < 7 {
		goto a
	}
	H = d + 16
	I = 9214035
	J = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if J != 0 {
		goto s
	}
	N = I
t:
	h = N
	i = 0
d:
	ap = Fn27806(m, i)
	a = m.M
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	ar = Fn27806(m, aq)
	a = m.M
	if ap-ar != 0 {
		goto a
	}
	O = 0
	e = Fn4836(m, H, G, O, 2, O)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if e == 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)+12))
	v = 0
	P = Fn4877(m, e+16, at, v, v, v)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if av&64 != 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = aw - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		goto f
	}
	Fn9438(m, e)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
f:
	if P == 0 {
		goto g
	}
	w = P + 36
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b = Fn4834(m, ay, az, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if aB == 47 {
		goto u
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if S == 0 {
		goto v
	}
	x = S
w:
	y = *(*int32)(unsafe.Add(a, uint32(w)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(w)+12))
	T = *(*int32)(unsafe.Add(a, uint32(y+(aF|x)<<2)))
	if T == -1 {
		goto x
	}
	z = T + y
	U = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if U == b {
		B = z
		goto h
	}
	j = z
	k = U
y:
	aG = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if aG != x {
		goto e
	}
	if k == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if V != aH {
		goto e
	}
	aI = Fn27942(m, k+16, b+16, V)
	a = m.M
	if aI == 0 {
		B = j
		goto h
	}
e:
	W = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if W == -1 {
		goto z
	}
	A = W + y
	X = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if X != b {
		j = A
		k = X
		goto y
	}
	B = A
h:
	l = B
i:
	if l != 0 {
		Y = l
		goto j
	}
	n = 0
k:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aK&64 != 0 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = aL - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	if Z != 0 {
		goto l
	}
	Fn9438(m, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
l:
	if n == 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(n)+92))
	if aN != 0 {
		goto A
	}
	aa = 2
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aa
m:
	m.G0 = c + 16
	return
a:
	aO = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[aO].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	goto m
n:
	af = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if af&8 != 0 {
		goto a
	}
	goto o
b:
	return
C:
	am = *(*int32)(unsafe.Add(a, uint32(q)+104))
	d = am
	goto c
q:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if al != 1 {
		goto C
	}
	goto r
s:
	r = d + 17
	f = I
	s = 6
	g = J
D:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if t == 0 {
		h = f
		i = g
		goto d
	}
	if s == 0 {
		h = f
		i = g
		goto d
	}
	if g != t {
		goto E
	}
F:
	u = 1
	K = f + u
	L = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if L != 0 {
		r = r + u
		f = K
		s = s - u
		g = L
		goto D
	}
	N = K
	goto t
E:
	an = Fn27806(m, g)
	a = m.M
	ao = Fn27806(m, t)
	a = m.M
	if an != ao {
		h = f
		i = g
		goto d
	}
	goto F
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto m
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	n = aJ
	goto k
u:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = Fn11250(m, w, b+17, aC-1)
	a = m.M
	if R != 0 {
		Y = R
		goto j
	}
	n = 0
	goto k
v:
	aD = Fn11765(m, b)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = aE
	goto w
x:
	l = 0
	goto i
z:
	l = 0
	goto i
A:
	aa = 3
	goto B
}
func Fn5395(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var h, E, b, F, o, G, i, H, I, p, q, J, r, s, K, j int32
	var k, l, n, L, t, N, u, O, c, P, v, Q, R, S, T, U int32
	var V, W, w, X, x, d, y, z, e, Y, Z, aa, f, A, B, C int32
	var ab, ac, ad, D, ae, af, g int32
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
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	N = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if N == 0 {
		goto i
	}
	c = Fn5356(m, t)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if c == 0 {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Fn5440(m, b, R+3, 9082561, 7)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn5481(m, b, r, l1, l4)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn5441(m, b, 9050782, 6)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Fn5476(m, b, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if w != 0 {
		goto k
	}
l:
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l3))) = af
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
	u = 0
	Fn8924(m, u, 2, 8887813, u)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = -1
	goto b
j:
	v = 0
	Fn8924(m, v, 2, 8836979, v)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	g = -1
	goto b
k:
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	x = 0
	d = X
	y = w
	z = x
	e = x
m:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if Y&4 != 0 {
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = Z
	A = aa
	B = e
	C = d + 24
o:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ab == 0 {
		goto c
	}
	if f != 0 {
		goto p
	}
	Fn5476(m, b, A)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
c:
	D = y - 1
	if D != 0 {
		d = C
		y = D
		z = f
		e = B
		goto m
	}
	goto l
n:
	f = z
	A = e
	B = e + 1
	C = d + 16
	goto o
p:
	Fn5479(m, b, f)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5409(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var c, g, a, d, h, i, j, k, l, e, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, f int32
	c = 0
	g = m.G0
	a = g - 112
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = 0
	d = -1
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = d
	*(*uint8)(unsafe.Add(b, uint32(a)+55)) = uint8(c)
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a+40))) = a + 55
	*(*int32)(unsafe.Add(b, uint32(a+36))) = a + 56
	*(*int32)(unsafe.Add(b, uint32(a+32))) = a - -64
	*(*int32)(unsafe.Add(b, uint32(a+28))) = a + 80
	*(*int32)(unsafe.Add(b, uint32(a+24))) = a + 60
	*(*int32)(unsafe.Add(b, uint32(a+20))) = a + 68
	*(*int32)(unsafe.Add(b, uint32(a+16))) = a + 84
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = a + 72
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 88
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = a + 76
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 92
	i = Fn9560(m, h, 8991396, a)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != -1 {
		goto c
	}
	f = d
d:
	m.G0 = a + 112
	return f
a:
	return 0
c:
	k = int32(*(*uint8)(unsafe.Add(b, uint32(a)+55)))
	l = *(*int32)(unsafe.Add(b, uint32(a)+56))
	if 0 < l {
		goto e
	}
	e = 5
f:
	Fn5440(m, a+96, k+e, 9076661, 10)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(a)+92))
	p = *(*int32)(unsafe.Add(b, uint32(a)+76))
	Fn5480(m, a+96, o, p, l1, l4)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(a)+88))
	s = *(*int32)(unsafe.Add(b, uint32(a)+72))
	Fn5441(m, a+96, r, s)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(a)+84))
	v = *(*int32)(unsafe.Add(b, uint32(a)+68))
	Fn5441(m, a+96, u, v)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(a)+60))
	Fn5476(m, a+96, x)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(a)+80))
	A = *(*int32)(unsafe.Add(b, uint32(a)+64))
	Fn5441(m, a+96, z, A)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(a)+56))
	if 0 < C {
		goto g
	}
h:
	G = int32(*(*uint8)(unsafe.Add(b, uint32(a)+55)))
	if G == 1 {
		goto i
	}
b:
	*(*int32)(unsafe.Add(b, uint32(l5))) = -559038242
	I = *(*int32)(unsafe.Add(b, uint32(a)+100))
	*(*int32)(unsafe.Add(b, uint32(l3))) = I
	J = *(*int32)(unsafe.Add(b, uint32(a)+96))
	*(*int32)(unsafe.Add(b, uint32(l2))) = J
	f = 0
	goto d
e:
	e = 7
	goto f
g:
	Fn5441(m, a+96, 9022587, 5)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(a)+56))
	Fn5476(m, a+96, E)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto h
i:
	Fn5441(m, a+96, 9120406, 6)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var d, H, b, e, p, f, I, g, J, K, q, r, L, s, h, N int32
	var O, t, u, P, v, i, Q, R, w, S, T, x, y, z, j, A int32
	var B, C, U, V, c, D, W, X, Y, Z, aa, ab, ac, ad, E, F int32
	var k, l, n, o, ae, G int32
	d = 0
	H = m.G0
	b = H - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = 3
	if l4 != 0 {
		goto g
	}
	f = p
h:
	if base.B2i32(uint32(p) <= uint32(e))&base.B2i32(uint32(e) <= uint32(f)) == 0 {
		goto i
	}
	g = l0 + 48
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J == 6 {
		goto j
	}
	q = 1
	r = Fn9542(m, g, q)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if r == 0 {
		E = g
		F = q
		goto c
	}
	s = r
k:
	h = l0 - -64
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if N == 6 {
		goto l
	}
	t = 2
	u = Fn9542(m, h, t)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if u == 0 {
		E = h
		F = t
		goto c
	}
	v = u
m:
	i = l0 + 80
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if Q == 4 {
		goto n
	}
	w = 3
	S = Fn9548(m, i, b+12, w)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto d
	}
	x = i
	y = w
	z = 9
o:
	k = z
	l = x
	n = y
	o = 0
e:
	Fn9525(m, k, n, 0, o, l)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	G = -1
p:
	m.G0 = b + 32
	return G
c:
	k = 9
	l = E
	n = F
	o = 4
	goto e
d:
	if l4 == 0 {
		c = d
		goto b
	}
	if e == 3 {
		c = d
		goto b
	}
	j = l0 + 96
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if A != 6 {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	c = V
b:
	if c != 0 {
		goto r
	}
	D = 3
s:
	Fn5440(m, b+16, D, l2, l3)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn5481(m, b+16, s, l1, l7)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn5479(m, b+16, v)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5476(m, b+16, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if c != 0 {
		goto t
	}
f:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l5))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l6))) = ad
	G = 0
	goto p
g:
	f = 4
	goto h
i:
	Fn9524(m, 3, f)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		x = 0
		y = d
		z = 1
		goto o
	}
a:
	return 0
j:
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	s = K
	goto k
l:
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	v = O
	goto m
n:
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R
	goto d
q:
	if A == 1 {
		c = d
		goto b
	}
	B = 4
	C = Fn9542(m, j, B)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if C != 0 {
		c = C
		goto b
	}
	k = 9
	l = j
	n = B
	o = 5
	goto e
r:
	D = 4
	goto s
t:
	Fn5479(m, b+16, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn5431(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, b, p, q, r, s, t, d, e, u, j, v, g, k, l, w int32
	var c, x, y, z, A, B, C, D, E, F, h, G, H, f, I, i int32
	var J, n, K, L int32
	var N int64
	_ = G
	o = m.G0
	b = o - 32
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	q = Fn9560(m, p, 8580241, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	if s == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+28))
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	l = b + 8
	w = m.G0
	c = w - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	x = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	switch x - 1 {
	case 0:
		goto f
	default:
		h = 0
	case 3:
		goto g
	}
c:
	m.G0 = c + 16
	if h == 0 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if I != 10 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+8))
	J = *(*int32)(unsafe.Add(a, uint32(f)+12))
	n = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	if n&65280 != 0 {
		goto j
	}
k:
	Fn11796(m, b+8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = *(*int32)(unsafe.Add(a, uint32(b)+24))
	e = Fn9485(m, d&-8+24)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	j = e + 16
	if d != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(d+j))) = uint8(v)
	goto b
l:
	base.MemoryCopy(m, j, t, d)
	goto m
g:
	E = Fn2930(m, l, g, k, 1, 512)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = base.B2i32(E == 0)
	goto c
f:
	y = Fn8012(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	A = Fn8018(m, l, c+12, g+k, c+8)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn8013(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = A
	goto c
h:
	G = Fn9980(m, l3, 8589684, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	N = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	goto b
j:
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = K + 1
	goto k
}
func Fn5602(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, t, b, u, v, w, j, x, y, k, z, A, c, d, e, B int32
	var l, C, D, n, E, F, G, f, o, g, h, H, I, J, K, p int32
	var L, N, q, O, P, r, Q, s, R, S int32
	_ = I
	i = 0
	t = m.G0
	b = t - 80
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(i)
	w = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	if v == 8 {
		goto d
	}
	j = i
e:
	x = Fn9561(m, u, j, 8989365, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == -1 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if z == 8 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 80
	return
d:
	j = l0 + 16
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
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	l = e + 16
	if d != 0 {
		goto j
	}
k:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(d+l))) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if D != 0 {
		goto l
	}
	n = 2
m:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	E = Fn11253(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < G {
		goto n
	}
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	s = Q - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn11795(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
g:
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	c = *(*int32)(unsafe.Add(a, uint32(A-8)))
	if c != 0 {
		goto i
	}
	goto h
j:
	base.MemoryCopy(m, l, l2, d)
	goto k
l:
	n = 3
	goto m
n:
	f = 0
	o = f
	g = f
	h = f
o:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = Fn10029(m, H+g, b+40, b - -64, 1, b+16)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = *(*int32)(unsafe.Add(a, uint32(K+h)))
	L = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn9579(m, l1, p+16, L, b - -64)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	q = o + 1
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if q < O {
		o = q
		g = g + 16
		h = h + 4
		goto o
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	if P == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn5630(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, d, q, r, c, s, t, e, u, g, v, w, x, y, h int32
	var z, i, A, B, C, j, D, k, E, F, G, l, H, n, I, J int32
	var K, o, L, p, N, O int32
	var P, Q, R int64
	_ = w
	f = m.G0
	b = f + -64
	m.G0 = b
	d = Fn9459(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1145323859
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	c = Fn9462(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 103079215104
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(t)
	P = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = P
	Q = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Q
	R = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	e = Fn9485(m, l1&-8+24)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	g = e + 16
	if l1 != 0 {
		goto f
	}
g:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+g))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	w = Fn10029(m, l2, f+-16, f+-32, 2, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	if y == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+48))
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	i = z - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn11795(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if C == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	k = D - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11795(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if G == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	n = H - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
d:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if K == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+32))
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	p = L - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11795(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
e:
	m.G0 = b - -64
	return
a:
	return
f:
	base.MemoryCopy(m, g, l0, l1)
	goto g
}
func Fn6028(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, v, w, l, e, f, n, x, y, o, z, p, A, q, B int32
	var C, D, E, F, g, r, G, d, H, I, h, J, K, i, L, N int32
	var O, P, c, s, Q, R, j, k, t, S, T, U int32
	var V, W int64
	_ = D
	u = m.G0
	b = u - 48
	m.G0 = b
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if v&8 != 0 {
		goto e
	}
	l = 0
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(e-16)))
	if f == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e-24))))
	if A != 0 {
		goto h
	}
	g = f
i:
	if p != 0 {
		goto j
	}
	r = 0
k:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	if G&4 == 0 {
		i = g
		goto c
	}
	d = Fn9469(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+28))
	base.MemoryCopy(m, d, I, int32(156))
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if J&64 != 0 {
		i = d
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = K + 1
	i = d
c:
	L = *(*int32)(unsafe.Add(a, uint32(b)+40))
	N = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn10032(m, i, L, N, b+8, p, r, l, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if P != 10 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if s == 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s - 1
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	t = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	S = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if t&65280 == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = T + 1
b:
	U = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = U
	W = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1))) = W
d:
	m.G0 = b + 48
	return
e:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	l = w
	goto f
g:
	n = *(*int32)(unsafe.Add(a, _consts[53]))
	if n != 0 {
		goto m
	}
n:
	o = 0
	Fn11869(m, o, 8491073, o)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto d
m:
	x = *(*int32)(unsafe.Add(a, uint32(n)+16))
	y = *(*int32)(unsafe.Add(a, _consts[54]))
	if x == y {
		goto d
	}
	goto n
a:
	return
h:
	q = *(*int32)(unsafe.Add(a, uint32(e-32)))
	B = *(*int32)(unsafe.Add(a, uint32(q)+20))
	C = *(*int32)(unsafe.Add(a, uint32(B)+84))
	D = m.T0[C].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, q, b+36, b+28, b+40, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	g = F
	goto i
j:
	r = l0 + 48
	goto k
l:
	V = *(*int64)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	Fn9481(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6029(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, u, v, w, e, f, n, x, y, o, z, A, p, q, B int32
	var C, D, E, F, g, G, H, d, I, J, h, K, L, i, N, O int32
	var j, P, Q, c, r, R, S, k, l, s, T, U, V int32
	var W, X int64
	_ = D
	t = m.G0
	b = t - 48
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	v = Fn9560(m, u, 8744695, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == -1 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(e-16)))
	if f == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e-24))))
	if A != 0 {
		goto f
	}
	g = f
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)+44))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	if H&4 == 0 {
		i = g
		goto d
	}
	d = Fn9469(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, d, J, int32(156))
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if K&64 != 0 {
		i = d
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = L + 1
	i = d
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)+36))
	O = *(*int32)(unsafe.Add(a, uint32(b)+32))
	j = 0
	Fn10032(m, i, N, O, b+8, j, j, G, j)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if Q != 10 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r == 1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r - 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	s = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	T = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if s&65280 == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = U + 1
b:
	V = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = V
	X = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1))) = X
c:
	m.G0 = b + 48
	return
a:
	return
e:
	n = *(*int32)(unsafe.Add(a, _consts[53]))
	if n != 0 {
		goto i
	}
j:
	o = 0
	Fn11869(m, o, 8491073, o)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto c
i:
	x = *(*int32)(unsafe.Add(a, uint32(n)+16))
	y = *(*int32)(unsafe.Add(a, _consts[54]))
	if x == y {
		goto c
	}
	goto j
f:
	p = 32
	q = *(*int32)(unsafe.Add(a, uint32(e-p)))
	B = *(*int32)(unsafe.Add(a, uint32(q)+20))
	C = *(*int32)(unsafe.Add(a, uint32(B)+84))
	D = m.T0[C].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, q, b+p, b+24, b+36, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g = F
	goto g
h:
	W = *(*int64)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	Fn9481(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6181(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var T, d, U, s, V, g, W, e, t, c, u, h, X, v, Y, o int32
	var p, w, x, y, i, z, j, A, Z, B, aa, C, ab, D, ac, ad int32
	var ae, E, F, G, H, af, k, I, ag, ah, ai, aj, b, ak, al, am int32
	var an, ao, ap, f, J, aq, ar, K, as, at, L, au, q, r, N, O int32
	var P, l, Q, n, R, S int32
	_, _ = ai, an
	T = m.G0
	d = T - 32
	m.G0 = d
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if U != 1 {
		goto i
	}
	e = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if t == 8 {
		goto j
	}
	B = t
k:
	if B&255 == 6 {
		goto l
	}
	C = Fn9542(m, e, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if C != 0 {
		k = C
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[55]))
	if D == 0 {
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(D)+4))
	Fn9525(m, 5, 1, ad+16, 0, e)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
b:
	m.G0 = d + 32
	return
i:
	s = 1
	Fn9524(m, s, s)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = 0
	Fn9525(m, 1, g, g, g, g)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		goto b
	}
a:
	return
f:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if ak&1 == 0 {
		goto n
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(ap-16)))
	if f == 0 {
		goto o
	}
	if f != b {
		goto p
	}
q:
	S = 3
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = S
	goto b
c:
	I = Fn10037(m, k)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if I != 0 {
		b = I
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	ah = *(*int32)(unsafe.Add(a, _consts[54]))
	ai = Fn10001(m, ah, 0, 8440650, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
g:
	G = *(*int32)(unsafe.Add(a, uint32(F-16)))
	if G != 0 {
		b = G
		goto f
	}
	H = 0
	Fn11869(m, H, 8491005, H)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
h:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if E != 0 {
		F = E
		goto g
	}
	k = 0
	goto c
j:
	c = *(*int32)(unsafe.Add(a, _consts[55]))
	if c == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	h = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if h == c {
		F = u
		goto g
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if X&1 != 0 {
		goto s
	}
	y = h
t:
	i = *(*int32)(unsafe.Add(a, uint32(y)+8))
	z = base.B2i32(i == c)
	if i == c {
		j = z
		goto d
	}
	if i != 0 {
		y = i
		goto t
	}
	j = z
d:
	A = j
u:
	if A != 0 {
		goto h
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	B = Z
	goto k
s:
	v = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if v == 0 {
		goto v
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)+288))
	o = Y
	p = v - 1
w:
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	x = base.B2i32(w == c)
	if w == c {
		j = x
		goto d
	}
	if p != 0 {
		o = o + 4
		p = p - 1
		goto w
	}
	j = x
	goto d
v:
	A = 0
	goto u
l:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	k = aa
	goto c
m:
	Fn9525(m, 9, 1, 0, 34, e)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
n:
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = al
	am = *(*int32)(unsafe.Add(a, _consts[54]))
	an = Fn10001(m, am, 0, 8874863, d+16)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
o:
	J = *(*int32)(unsafe.Add(a, _consts[53]))
	if J != 0 {
		goto x
	}
y:
	K = 0
	Fn11869(m, K, 8491073, K)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
x:
	aq = *(*int32)(unsafe.Add(a, uint32(J)+16))
	ar = *(*int32)(unsafe.Add(a, _consts[54]))
	if aq == ar {
		goto b
	}
	goto y
p:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if at&1 != 0 {
		goto z
	}
	P = f
A:
	l = *(*int32)(unsafe.Add(a, uint32(P)+8))
	Q = base.B2i32(l == b)
	if l == b {
		n = Q
		goto e
	}
	if l != 0 {
		P = l
		goto A
	}
	n = Q
e:
	R = n
B:
	if R == 0 {
		S = 2
		goto r
	}
	goto q
z:
	L = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if L == 0 {
		goto C
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)+288))
	q = au
	r = L - 1
D:
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	O = base.B2i32(N == b)
	if N == b {
		n = O
		goto e
	}
	if r != 0 {
		q = q + 4
		r = r - 1
		goto D
	}
	n = O
	goto e
C:
	R = 0
	goto B
}
func Fn6721(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, F, b, G, H, r, I, J, l, K, s, n, o, p, L, k int32
	var t, u, v, w, c, h, N, x, O, y, P, f, Q, R, z, S int32
	var T, g, A, B, C, U, V, W, X, D, Y, q, i, j, Z, E int32
	var aa, d int32
	e = 0
	F = m.G0
	b = F - 16
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if G != 0 {
		d = e
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	switch H {
	case 0, 2:
		goto f
	case 1:
		goto g
	default:
		d = e
	}
a:
	m.G0 = b + 16
	return d
g:
	J = 47
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(J)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	if K != 23125776 {
		goto c
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	n = b + 12
	o = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if o == s {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+56))
	if p == 0 {
		goto d
	}
	if n == 0 {
		v = p
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(o)+60))
	t = L
	u = p
i:
	*(*int32)(unsafe.Add(a, uint32(n))) = t
	v = u
h:
	w = v
j:
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c == 0 {
		goto k
	}
	h = Fn9485(m, c&-8+24)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	x = h + 16
	if c != 0 {
		goto l
	}
m:
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(c+x))) = uint8(O)
	y = l0 - -64
	P = Fn27955(m, y)
	a = m.M
	g = h
	A = c
	B = y
	C = P
n:
	U = Fn11779(m, g+16, A, b+11, 1, B, C)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = U
	W = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if W&64 != 0 {
		d = e
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	D = X - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
		d = e
		goto a
	}
	Fn9438(m, g)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	d = e
	goto a
f:
	r = 0
	Fn11869(m, r, 8894106, r)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		d = -1
		goto a
	}
b:
	return 0
e:
	i = Fn27955(m, q)
	a = m.M
	j = Fn9485(m, i&-8+24)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	E = j + 16
	if i != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(i+E))) = uint8(aa)
	d = e
	goto a
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == 0 {
		goto q
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if Q&64 == 0 {
		goto r
	}
s:
	z = l0 - -64
	S = Fn27955(m, z)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = f
	A = T
	B = z
	C = S
	goto n
d:
	k = 0
	if n == k {
		w = k
		goto j
	}
	t = k
	u = k
	goto i
k:
	q = l0 - -64
	goto e
l:
	base.MemoryCopy(m, x, w, c)
	goto m
q:
	q = l0 - -64
	goto e
r:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = R + 1
	goto s
o:
	base.MemoryCopy(m, E, q, i)
	goto p
}
func Fn6915(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, g, t, u, v, j, w, x, f, y, d, z, A, B, C int32
	var D, E, F, h, G, k, H, i, e, I, J, c, K, L, N, O int32
	var l, P, Q, n, R, o, S, T, U, V, W, X, Y, p, Z, q int32
	var r, aa, ab int32
	_, _ = U, W
	s = m.G0
	b = s - 48
	m.G0 = b
	g = l1 - 16
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if 1073741824 <= uint32(t) {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if j != 0 {
		f = j
		goto b
	}
	w = Fn11534(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = w
b:
	y = *(*int32)(unsafe.Add(a, uint32(f)+24))
	d = Fn11256(m, y+3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn11320(m, d, f, 1894)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	B = *(*int32)(unsafe.Add(a, uint32(l1-12)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	Fn6886(m, l0, 8537363, 5, d, b+32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E&1 | 2
	Fn6886(m, l0, 8903309, 11, d, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = Fn11253(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	H = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if H != 0 {
		goto e
	}
f:
	Fn6886(m, l0, 8630766, 4, d, b+16)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.G0 = b + 48
	return d
d:
	u = Fn11495(m, l1)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		f = u
		goto b
	}
a:
	return 0
e:
	i = k
	e = 0
g:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	J = *(*int32)(unsafe.Add(a, uint32(i)+28))
	c = I + J*e
	K = *(*int32)(unsafe.Add(a, _consts[56]))
	if K == l0 {
		goto h
	}
	W = Fn11302(m, h, e, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if Y == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = Z + 1
c:
	q = e + 1
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	aa = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if uint32(q) < uint32(aa) {
		i = r
		e = q
		goto g
	}
	goto f
h:
	L = Fn11253(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if O != 0 {
		goto i
	}
j:
	Fn9579(m, b, 8998211, 4, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	n = c + 16
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if R != 0 {
		goto k
	}
l:
	Fn9579(m, b, 8393050, 8, n)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn11302(m, h, e, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto c
i:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = P + 1
	goto j
k:
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = S + 1
	goto l
}
func Fn7143(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, b, i, aa, C, j, D, e, k, E, F, ab, l, ac, ad, f int32
	var G, n, H, I, ae, o, p, c, q, af, J, r, K, s, g, L int32
	var N, ag, t, ah, ai, O, h, u, P, Q, aj, v, w, d, ak, x int32
	var y, z, R, al, S, am, T, A, U, B, V, W, X, Y int32
	Z = m.G0
	b = Z - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i != 0 {
		goto c
	}
	C = b + 31
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j < 0 {
		goto d
	}
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(ad)
	f = j
	G = C
e:
	n = G - 1
	H = 10
	I = base.I32_div_u_s(f, H)
	ae = f - I*H | 48
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(ae)
	if 9 < uint32(f) {
		f = I
		G = n
		goto e
	}
	o = n
f:
	p = o
	c = C - o
g:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if q != 0 {
		goto h
	}
	J = b + 19
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if r < 0 {
		goto i
	}
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(ai)
	O = J
	h = r
j:
	u = O - 1
	P = 10
	Q = base.I32_div_u_s(h, P)
	aj = h - Q*P | 48
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(aj)
	if 9 < uint32(h) {
		O = u
		h = Q
		goto j
	}
	v = u
k:
	w = v
	d = J - v
l:
	if p == w {
		goto m
	}
	ak = base.B2i32(uint32(c) < uint32(d))
	if uint32(c) < uint32(d) {
		goto n
	}
	x = d
o:
	if x == 0 {
		goto a
	}
	y = p
	z = w
	R = x
p:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[57]))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[57]))))
	if S == T {
		goto q
	}
	B = S - T
b:
	m.G0 = b + 32
	V = 0 - B
	if V != 0 {
		goto r
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = base.B2i32(uint32(X) < uint32(W)) - base.B2i32(uint32(W) < uint32(X))
s:
	return Y
c:
	aa = *(*int32)(unsafe.Add(a, uint32(i)+12))
	p = i + 16
	c = aa
	goto g
d:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(D)
	e = D - j
	k = b + 30
t:
	E = 10
	F = base.I32_div_u_s(e, E)
	ab = e - F*E | 48
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(ab)
	l = k - 1
	if 9 < uint32(e) {
		e = F
		k = l
		goto t
	}
	ac = 45
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(ac)
	o = l
	goto f
h:
	af = *(*int32)(unsafe.Add(a, uint32(q)+12))
	w = q + 16
	d = af
	goto l
i:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(K)
	s = b + 18
	g = K - r
u:
	L = 10
	N = base.I32_div_u_s(g, L)
	ag = g - N*L | 48
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(ag)
	t = s - 1
	if 9 < uint32(g) {
		s = t
		g = N
		goto u
	}
	ah = 45
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(ah)
	v = t
	goto k
m:
	B = 0
	goto b
a:
	B = base.B2i32(uint32(d) < uint32(c)) - ak
	goto b
n:
	x = c
	goto o
q:
	A = 1
	U = R - A
	if U != 0 {
		y = y + A
		z = z + A
		R = U
		goto p
	}
	goto a
r:
	Y = V
	goto s
}
func Fn7339(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, w, b, x, y, z, A, n, B, o, g, C, h, D, p, E int32
	var F, G, d, q, H, i, e, j, I, J, k, r, K, s, L, t int32
	var c, N, u, O, P, v, Q int32
	var f int64
	l = 0
	w = m.G0
	b = w - 112
	m.G0 = b
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	y = Fn9560(m, x, 9226164, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != -1 {
		goto c
	}
d:
	m.G0 = b + 112
	return
a:
	return
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 25637016 {
		goto e
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if g != 0 {
		goto g
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if h != 0 {
		goto i
	}
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if p == 0 {
		goto b
	}
	E = Fn9488(m, p, 16, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G == 0 {
		goto b
	}
	d = 4
	q = l
k:
	H = *(*int32)(unsafe.Add(a, uint32(b)+28))
	i = H + d
	e = 4
	j = *(*int32)(unsafe.Add(a, uint32(i-e)))
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	J = *(*int32)(unsafe.Add(a, uint32(b)+100))
	k = J + d
	r = *(*int32)(unsafe.Add(a, uint32(i+e)))
	*(*int32)(unsafe.Add(a, uint32(k+e))) = r
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	*(*int32)(unsafe.Add(a, uint32(k-e))) = j
	if r&65280 != 0 {
		goto l
	}
m:
	s = q + 1
	L = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if uint32(s) < uint32(L) {
		d = d + 16
		q = s
		goto k
	}
b:
	t = *(*int32)(unsafe.Add(a, _consts[58]))
	if t != 0 {
		goto n
	}
	c = Fn9460(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = c
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 5668
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 32
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	Fn9052(m, 5669)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, _consts[58]))
	v = P
o:
	Fn11514(m, v, b+80)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto d
e:
	n = Fn9469(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	base.MemoryCopy(m, n, o, int32(156))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = C + 1
	goto h
i:
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = D + 1
	goto j
l:
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = K + 1
	goto m
n:
	v = t
	goto o
}
func Fn7546(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, b, t, u, v, R, S, T, U, V, W, X, Y, e, w, x int32
	var y, g, c, d, z, Z, h, A, aa, i, B, ab, j, C, ac, k int32
	var D, ad, l, E, ae, F, G, af, H, ag, ah, ai, I, J, f, K int32
	var aj, n, o, p, L, N, O, q, P, r, ak, al, Q int32
	s = 5381
	if 8 <= uint32(l1) {
		goto h
	}
	c = l0
	d = s
	z = l1
i:
	switch z - 1 {
	case 0:
		F = c
		G = d
		goto a
	case 1:
		l = c
		E = d
		goto b
	case 2:
		k = c
		D = d
		goto c
	case 3:
		j = c
		C = d
		goto d
	case 4:
		i = c
		B = d
		goto e
	case 5:
		h = c
		A = d
		goto f
	case 6:
		goto j
	default:
		H = d
	}
k:
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	ai = base.I32_rem_u_s(H|-2147483648, ah)
	I = *(*int32)(unsafe.Add(a, uint32(ag+ai<<2)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J != 0 {
		goto l
	}
m:
	return -1
h:
	b = l0
	t = s
	u = l1
n:
	v = 7
	R = int32(*(*int8)(unsafe.Add(a, uint32(b+v))))
	S = int32(*(*int8)(unsafe.Add(a, uint32(b+6))))
	T = int32(*(*int8)(unsafe.Add(a, uint32(b+5))))
	U = int32(*(*int8)(unsafe.Add(a, uint32(b+4))))
	V = int32(*(*int8)(unsafe.Add(a, uint32(b+3))))
	W = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	X = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	Y = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	e = 33
	w = R + (S+(T+(U+(V+(W+(X+(Y+t*e)*e)*e)*e)*e)*e)*e)*e
	x = 8
	y = b + x
	g = u - x
	if uint32(v) < uint32(g) {
		b = y
		t = w
		u = g
		goto n
	}
	c = y
	d = w
	z = g
	goto i
a:
	af = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	H = af + G*33
	goto k
b:
	ae = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	F = l + 1
	G = ae + E*33
	goto a
c:
	ad = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	l = k + 1
	E = ad + D*33
	goto b
d:
	ac = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	k = j + 1
	D = ac + C*33
	goto c
e:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	j = i + 1
	C = ab + B*33
	goto d
f:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	i = h + 1
	B = aa + A*33
	goto e
j:
	Z = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	h = c + 1
	A = Z + d*33
	goto f
l:
	f = I + 16
	K = J
o:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(f-12))))
	if l1 != aj {
		goto p
	}
	n = 0
	if l1 == n {
		r = n
		goto g
	}
	o = l0
	p = K
	L = l1
q:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if N == O {
		goto r
	}
	r = N - O
g:
	if r == 0 {
		ak = *(*int32)(unsafe.Add(a, uint32(f-8)))
		*(*int32)(unsafe.Add(a, uint32(l3))) = ak
		al = *(*int32)(unsafe.Add(a, uint32(f-4)))
		*(*int32)(unsafe.Add(a, uint32(l4))) = al
		return 0
	}
p:
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if Q != 0 {
		f = f + 16
		K = Q
		goto o
	}
	goto m
r:
	q = 1
	P = L - q
	if P != 0 {
		o = o + q
		p = p + q
		L = P
		goto q
	}
	r = n
	goto g
}
func Fn7550(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, L, c, h, q, N, l, O, P, r, s, Q, n, g, o, R int32
	var S, t, T, U, p, u, v, w, V, W, d, x, y, z, A, B int32
	var X, i, j, k, C, D, E, F, Y, b, e, G, Z, H, aa, I int32
	var J, ab, ac, K int32
	f = 0
	L = m.G0
	c = L - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 11
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(h-5) <= 4294967291 {
		goto h
	}
	l = l0 + 48
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if O == 6 {
		goto i
	}
	r = 1
	s = Fn9542(m, l, r)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if s != 0 {
		n = s
		goto d
	}
	i = l
	j = 4
	k = r
c:
	C = 9
	D = i
	E = j
	F = k
j:
	Fn9525(m, C, F, 0, E, D)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	return
b:
	G = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if G == 0 {
		goto k
	}
	H = 16
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if b != 0 {
		goto l
	}
	I = 0
m:
	J = Fn7548(m, n+H, G, l2, aa, I, e, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if ac&64 != 0 {
		goto n
	}
	K = 262
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = K
	goto e
p:
	b = d
	e = base.B2i32(B != 0)
	goto b
q:
	b = d
	e = 0
	goto b
h:
	q = 1
	Fn9524(m, q, 4)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		C = q
		D = f
		E = 0
		F = f
		goto j
	}
a:
	return
d:
	g = 1
	if h == g {
		b = f
		e = g
		goto b
	}
	o = l0 - -64
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if R == 4 {
		goto r
	}
	t = 2
	T = Fn9548(m, o, c+12, t)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto f
	}
	i = o
	j = 0
	k = t
	goto c
i:
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	n = P
	goto d
f:
	if uint32(h) < 3 {
		b = f
		e = g
		goto b
	}
	p = l0 + 80
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if u != 6 {
		goto s
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	d = W
g:
	if h != 4 {
		b = d
		e = g
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if x == 3 {
		b = d
		e = g
		goto b
	}
	y = 2
	if x == y {
		goto q
	}
	z = 4
	A = l0 + 96
	B = Fn9545(m, A, z)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if B != 2 {
		goto p
	}
	i = A
	j = y
	k = z
	goto c
r:
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S
	goto f
s:
	if u == 1 {
		d = f
		goto g
	}
	v = 3
	w = Fn9542(m, p, v)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if w != 0 {
		d = w
		goto g
	}
	i = p
	j = 5
	k = v
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	Z = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	goto e
l:
	I = b + H
	goto m
n:
	K = 6
	goto o
}
func Fn7556(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var Z, b, aa, ab, ac, k, ad, l, ae, af, h, n, y, g, z, ag int32
	var A, ah, c, B, C, D, ai, aj, ak, al, am, an, ao, ap, e, d int32
	var E, f, o, aq, p, F, ar, q, G, as, r, H, at, s, I, au int32
	var t, J, av, K, L, aw, N, O, P, ax, i, u, ay, az, v, w int32
	var Q, R, S, x, T, U, V, W, X, aA, aB, aC, Y, aD, aE, aF int32
	var j, aG int32
	var aH, aI int64
	_ = aE
	Z = m.G0
	b = Z - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	aa = Fn7557(m, l0, l1, l2, l3, l5, 20, 1, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn11796(m, 25552312)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[59])) = k
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[60])) = ad
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[61])) = l
	if k&65280 != 0 {
		goto k
	}
l:
	if k&255 == 0 {
		goto d
	}
	af = m.G0
	h = af - 16
	m.G0 = h
	n = -1
	y = *(*int32)(unsafe.Add(a, _consts[45]))
	if y == 0 {
		j = n
		goto b
	}
	g = y
m:
	z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if z != 0 {
		goto n
	}
o:
	A = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if A != 0 {
		g = A
		goto m
	}
	j = n
b:
	m.G0 = h + 16
	if j != -1 {
		goto d
	}
	Fn11796(m, b)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
d:
	m.G0 = b + 16
	return aa
a:
	return 0
k:
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ae + 1
	goto l
p:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(g)+26)))
	if ah&16 == 0 {
		goto q
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)+36))
	aE = Fn11293(m, aD, 8615899, 20, b)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
r:
	j = 0
	goto b
n:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ag != 1 {
		goto p
	}
	goto o
q:
	c = 8615899
	B = 20
	C = 5381
s:
	D = 7
	ai = int32(*(*int8)(unsafe.Add(a, uint32(c+D))))
	aj = int32(*(*int8)(unsafe.Add(a, uint32(c+6))))
	ak = int32(*(*int8)(unsafe.Add(a, uint32(c+5))))
	al = int32(*(*int8)(unsafe.Add(a, uint32(c+4))))
	am = int32(*(*int8)(unsafe.Add(a, uint32(c+3))))
	an = int32(*(*int8)(unsafe.Add(a, uint32(c+2))))
	ao = int32(*(*int8)(unsafe.Add(a, uint32(c+1))))
	ap = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	e = 33
	d = ai + (aj+(ak+(al+(am+(an+(ao+(ap+C*e)*e)*e)*e)*e)*e)*e)*e
	E = 8
	f = c + E
	o = B - E
	if uint32(D) < uint32(o) {
		c = f
		B = o
		C = d
		goto s
	}
	switch o - 1 {
	case 0:
		K = f
		L = d
		goto e
	case 1:
		t = f
		J = d
		goto f
	case 2:
		s = f
		I = d
		goto g
	case 3:
		r = f
		H = d
		goto h
	case 4:
		q = f
		G = d
		goto i
	case 5:
		p = f
		F = d
		goto j
	case 6:
		goto t
	default:
		N = d
	}
u:
	O = *(*int32)(unsafe.Add(a, uint32(g)+12))
	P = *(*int32)(unsafe.Add(a, uint32(O)+60))
	if P != 0 {
		goto v
	}
w:
	j = n
	goto b
e:
	aw = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	N = aw + L*33
	goto u
f:
	av = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	K = t + 1
	L = av + J*33
	goto e
g:
	au = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	t = s + 1
	J = au + I*33
	goto f
h:
	at = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	s = r + 1
	I = at + H*33
	goto g
i:
	as = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	r = q + 1
	H = as + G*33
	goto h
j:
	ar = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	q = p + 1
	G = ar + F*33
	goto i
t:
	aq = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	p = c + 9
	F = aq + d*33
	goto j
v:
	ax = *(*int32)(unsafe.Add(a, uint32(O)+80))
	i = 0
x:
	u = *(*int32)(unsafe.Add(a, uint32(i+ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if ay != N|-2147483648 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if az != 20 {
		goto c
	}
	v = u + 16
	w = 8615899
	Q = 20
y:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if R == S {
		goto z
	}
	U = R - S
A:
	if U != 0 {
		goto c
	}
	V = g + i<<2
	W = V + 48
	aH = *(*int64)(unsafe.Add(a, uint32(W)))
	X = V + 56
	aA = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aA
	*(*int64)(unsafe.Add(a, uint32(h))) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(X))) = aB
	*(*int64)(unsafe.Add(a, uint32(W))) = aI
	Fn11796(m, h)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto r
c:
	Y = i + 4
	if P<<2 != Y {
		i = Y
		goto x
	}
	goto w
z:
	x = 1
	T = Q - x
	if T != 0 {
		v = v + x
		w = w + x
		Q = T
		goto y
	}
	U = 0
	goto A
}
func Fn7663(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, U, V, q, j, r, W, s, X, Y, Z, t, d, u, aa, v int32
	var ab, ac, ad, ae, w, b, x, af, y, ag, ah, ai, aj, z, A, e int32
	var B, C, ak, k, D, al, am, E, l, F, an, G, ao, ap, aq, H int32
	var f, I, ar, J, as, at, au, av, K, c, L, aw, N, ax, ay, az int32
	var aA, O, P, g, Q, R, aB, aC, aD, aE, n, S, h, aF, aG, o int32
	var T, i, aH int32
	var aI, aJ int64
	p = 0
	U = m.G0
	m.G0 = U - 32
	V = m.G0
	if V < p {
		goto k
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+101)))
	if q != 0 {
		goto l
	}
m:
	if l2 == 3 {
		goto i
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if A == 0 {
		goto i
	}
	e = l0 + 54
	B = 0
	C = A
n:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ak == l1 {
		goto o
	}
	o = C
p:
	T = B + 1
	if uint32(T) < uint32(o) {
		e = e + 3
		B = T
		C = o
		goto n
	}
i:
	i = 1
g:
	aH = m.G0
	m.G0 = aH + 32
	return i
k:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	j = p
q:
	r = l0 + 102 + j<<1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if l1 != W {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if l1 != X {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if Y != 0 {
		goto r
	}
s:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+166)))
	if t == 0 {
		goto c
	}
	d = l0 + 176
	u = t
t:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d-8))))
	if s != aa {
		goto u
	}
	aI = *(*int64)(unsafe.Add(a, uint32(d-4)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aI
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ab == 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ac == 0 {
		goto d
	}
	i = 0
	goto g
a:
	z = j + 1
	if z != q {
		j = z
		goto q
	}
	goto m
d:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+264)))
	if w == 0 {
		goto a
	}
	b = l0 + 267
	x = w
v:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b-2))))
	if s != af {
		goto w
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ag
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b-1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ai == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aj == 0 {
		goto a
	}
	i = 0
	goto g
c:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ad == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ae != 0 {
		goto a
	}
	goto d
r:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if Z != 0 {
		goto c
	}
	goto s
u:
	v = u - 1
	if v != 0 {
		d = d + 12
		u = v
		goto t
	}
	goto c
w:
	y = x - 1
	if y != 0 {
		b = b + 3
		x = y
		goto v
	}
	goto a
o:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e-1))))
	D = 0
	al = m.G0
	m.G0 = al - 32
	am = m.G0
	if am < D {
		goto x
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+101)))
	if E != 0 {
		goto y
	}
z:
	if l2+1 == 3 {
		goto j
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if P == 0 {
		goto j
	}
	g = l0 + 54
	Q = 0
	R = P
A:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aB == k {
		goto B
	}
	n = R
C:
	S = Q + 1
	if uint32(S) < uint32(n) {
		g = g + 3
		Q = S
		R = n
		goto A
	}
j:
	h = 1
h:
	aF = m.G0
	m.G0 = aF + 32
	if h == 0 {
		goto D
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	o = aG
	goto p
x:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	l = D
E:
	F = l0 + 102 + l<<1
	an = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if k != an {
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if k != ao {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ap != 0 {
		goto F
	}
G:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+166)))
	if H == 0 {
		goto e
	}
	f = l0 + 176
	I = H
H:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(f-8))))
	if G != ar {
		goto I
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(f-4)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if as == 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if at == 0 {
		goto f
	}
	h = 0
	goto h
b:
	O = l + 1
	if O != E {
		l = O
		goto E
	}
	goto z
f:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+264)))
	if K == 0 {
		goto b
	}
	c = l0 + 267
	L = K
J:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c-2))))
	if G != aw {
		goto K
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ax
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c-1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if az == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aA == 0 {
		goto b
	}
	h = 0
	goto h
e:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if au == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if av != 0 {
		goto b
	}
	goto f
F:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aq != 0 {
		goto e
	}
	goto G
I:
	J = I - 1
	if J != 0 {
		f = f + 12
		I = J
		goto H
	}
	goto e
K:
	N = L - 1
	if N != 0 {
		c = c + 3
		L = N
		goto J
	}
	goto b
B:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(g-1))))
	aD = Fn7663(m, l0, aC, l2+2)
	a = m.M
	if aD != 0 {
		aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
		n = aE
		goto C
	}
	h = 0
	goto h
D:
	i = 0
	goto g
}
func Fn7836(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, h, t, k, u, v, w, n, x, o, y, z, i, c, f int32
	var d, l, p, A, j, e, B, C, D, E, g, F, q, r, G int32
	s = m.G0
	b = s - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if t == 6 {
		i = l1
		c = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	if k&65280 != 0 {
		goto e
	}
	n = k
f:
	if n&255 == 6 {
		goto g
	}
	o = Fn9554(m, b, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if o != 0 {
		i = b
		c = o
		goto b
	}
	Fn9530(m, 1, 4, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	r = b
h:
	Fn11796(m, r)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
i:
	m.G0 = b + 16
	return
b:
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f == 0 {
		goto j
	}
	d = 0
k:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d+(c+f+15)))))
	if 32 < uint32(l) {
		goto l
	}
	if l&59 == 9 {
		goto d
	}
	switch l {
	case 0, 10, 11, 12, 32:
		goto d
	default:
	}
l:
	if d != 0 {
		goto m
	}
j:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if D&64 != 0 {
		g = c
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 1
	g = c
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	F = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if F&64 != 0 {
		goto n
	}
	q = 262
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	if i != b {
		goto i
	}
	r = i
	goto h
e:
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = v + 1
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	n = w
	goto f
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	i = b
	c = x
	goto b
a:
	return
m:
	j = d + f
	e = Fn9485(m, j&-8+24)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	if j != 0 {
		goto p
	}
q:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(e+f+d+16))) = uint8(C)
	g = e
	goto c
r:
	A = *(*int32)(unsafe.Add(a, _consts[6]))
	g = A
	goto c
d:
	p = d - 1
	if f+p != 0 {
		d = p
		goto k
	}
	goto r
p:
	base.MemoryCopy(m, e+16, c+16, j)
	goto q
n:
	q = 6
	goto o
}
func Fn7852(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, L, o, N, p, g, O, P, q, r, Q, s, t, u, v, R int32
	var c, S, T, w, x, h, y, z, A, B, C, i, D, U, e, b int32
	var V, j, W, X, k, E, F, f, G, H, Y, I, d, Z, l, aa int32
	var J, K, ab, ac int32
	n = 1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if L != n {
		goto d
	}
	g = l0 + 48
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if O == 6 {
		goto e
	}
	q = 1
	r = Fn9542(m, g, q)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if r != 0 {
		c = r
		goto b
	}
	s = q
	t = 9
	u = g
	v = 4
f:
	Fn9525(m, t, s, 0, v, u)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return
b:
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if S == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w == 0 {
		goto h
	}
	x = c + 16
	h = x
i:
	y = 0
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32((z-123)&255) < 181 {
		i = y
		goto c
	}
	A = z - 58
	if uint32(A&255) <= 38 {
		goto j
	}
k:
	B = 1
	C = h + B
	if uint32(C) < uint32(x+w) {
		h = C
		goto i
	}
	i = B
c:
	D = i
l:
	if D == 0 {
		goto m
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = Fn9485(m, e&-8+24)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	j = b + 16
	if e != 0 {
		goto n
	}
o:
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(e+j))) = uint8(W)
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = X
p:
	E = b + k
	F = E + 15
	f = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if f == 57 {
		goto q
	}
	if base.B2i32(f != 122)&base.B2i32(f != 90) != 0 {
		goto r
	}
	G = f - 25
s:
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(G)
	H = k - 1
	if H != 0 {
		k = H
		goto p
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = Y + 1
	d = Fn9485(m, I&-8+24)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l != 0 {
		goto t
	}
u:
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(d+l+17))) = uint8(aa)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if J == 48 {
		goto v
	}
	K = J
w:
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(K)
	Fn9438(m, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	return
d:
	o = 1
	Fn9524(m, o, o)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		p = 0
		s = p
		t = n
		u = 0
		v = p
		goto f
	}
a:
	return
e:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	c = P
	goto b
g:
	Fn9538(m, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	return
h:
	D = 1
	goto l
j:
	if base.I32_wrap_i64(int64(base.Ui64(int64(541165879423))>>(uint(base.I64_extend_i32_u(A))%64)))&1 != 0 {
		i = y
		goto c
	}
	goto k
m:
	Fn9533(m, 1, 8518332, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	return
n:
	base.MemoryCopy(m, j, c+16, e)
	goto o
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	ac = f + 1
	*(*uint8)(unsafe.Add(a, uint32(E+15))) = uint8(ac)
	return
q:
	G = 48
	goto s
t:
	base.MemoryCopy(m, d+17, j, l)
	goto u
v:
	K = 49
	goto w
}
func Fn7891(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, T, p, c, U, V, q, r, W, s, X, t, d, Y int32
	var Z, u, v, aa, e, f, ab, ac, w, x, ad, g, h, ae, af, y int32
	var z, ag, i, j, A, B, C, D, ah, k, ai, E, F, G, H, I int32
	var aj, ak, J, l, K, al, L, N, O, P, Q, R, S, am, an, ao int32
	var ap, aq int32
	n = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(b) <= 2 {
		goto h
	}
	if b != 3 {
		goto i
	}
	d = l0 + 48
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Y == 6 {
		goto j
	}
	u = 1
	v = Fn9542(m, d, u)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if v == 0 {
		i = d
		j = u
		goto b
	}
	e = v
k:
	f = l0 - -64
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ab == 6 {
		goto l
	}
	w = 2
	x = Fn9542(m, f, w)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if x == 0 {
		i = f
		j = w
		goto b
	}
	g = x
m:
	h = l0 + 80
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ae == 6 {
		goto n
	}
	y = 3
	z = Fn9542(m, h, y)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if z != 0 {
		k = z
		goto c
	}
	i = h
	j = y
b:
	A = 4
	B = i
	C = j
	D = 9
o:
	Fn9525(m, D, C, 0, A, B)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	return
p:
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	Fn7893(m, l1, l, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	ao = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ao
	return
q:
	an = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if an != 0 {
		goto p
	}
	goto d
e:
	Fn9525(m, S, R, 0, P, Q)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	return
f:
	P = O
	Q = L
	R = N
	S = 9
	goto e
g:
	K = l0 - -64
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if al == 7 {
		goto q
	}
	L = K
	N = 2
	O = 6
	goto f
h:
	if b != 2 {
		goto r
	}
	c = l0 + 48
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if U == 6 {
		goto s
	}
	q = 1
	r = Fn9542(m, c, q)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if r != 0 {
		l = r
		goto g
	}
	L = c
	N = q
	O = 4
	goto f
r:
	o = 2
	Fn9524(m, o, o)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		p = 0
		P = p
		Q = p
		R = n
		S = 1
		goto e
	}
a:
	return
s:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	l = V
	goto g
c:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ai == 0 {
		goto d
	}
	E = 16
	F = *(*int32)(unsafe.Add(a, uint32(g)+12))
	G = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if uint32(F) < uint32(G) {
		goto t
	}
	H = G
u:
	I = Fn7892(m, e, g+E, k+E, H)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	ak = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if ak&64 != 0 {
		goto v
	}
	J = 262
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = J
	return
i:
	s = 3
	Fn9524(m, s, s)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	t = 0
	A = t
	B = t
	C = n
	D = 1
	goto o
j:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	e = Z
	goto k
l:
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	g = ac
	goto m
n:
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	k = af
	goto c
t:
	H = F
	goto u
v:
	J = 6
	goto w
}
func Fn8023(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, W, b, X, o, Y, Z, aa, ab, A, ac, B, ad, ae, p, e int32
	var d, C, af, ag, q, r, ah, D, s, E, h, i, ai, F, aj, ak int32
	var G, t, H, u, j, al, am, an, I, v, J, w, f, g, x, ao int32
	var ap, K, L, N, k, l, aq, ar, as, at, au, O, P, y, av, aw int32
	var Q, ax, R, ay, az, n, aA, S, aB, aC, aD, aE, aF, aG, T, U int32
	var aH, V, aI, aJ, c int32
	_ = af
	z = 0
	W = m.G0
	b = W - 32
	m.G0 = b
	X = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if X == z {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	o = -1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = Fn9852(m, Y, b+28, b+24, b+20)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if Z == -1 {
		goto l
	}
	p = l0 + 88
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if e == 0 {
		goto m
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if al == 42 {
		goto n
	}
o:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = an + 16
	v = 0
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if J == v {
		k = I
		l = v
		goto c
	}
	w = e + 1
	f = I
	g = J
p:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if x == 0 {
		goto q
	}
	if g == x {
		goto e
	}
	ao = Fn27806(m, g)
	a = m.M
	ap = Fn27806(m, x)
	a = m.M
	if ao == ap {
		goto e
	}
	k = f
	l = g
c:
	aq = Fn27806(m, l)
	a = m.M
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	as = Fn27806(m, ar)
	a = m.M
	if aq-as == 0 {
		goto f
	}
	c = 0
a:
	m.G0 = b + 32
	return c
k:
	c = z
	goto a
b:
	return 0
l:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if ab == 0 {
		c = o
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	B = ac - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		c = o
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9438(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	c = o
	goto a
g:
	y = *(*int32)(unsafe.Add(a, uint32(P)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(y)+5)))
	if av&2 == 0 {
		goto r
	}
	aC = *(*int32)(unsafe.Add(a, uint32(y)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	Fn8924(m, 0, 2, 9031485, b)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if aG == 0 {
		goto s
	}
	T = -1
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(U)))
	V = aH - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if V != 0 {
		c = T
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9438(m, aI)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	c = T
	goto a
m:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if C == 0 {
		goto t
	}
	q = C
u:
	r = *(*int32)(unsafe.Add(a, uint32(p)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(p)+12))
	D = *(*int32)(unsafe.Add(a, uint32(r+(ah|q)<<2)))
	if D == -1 {
		goto v
	}
	s = D + r
	E = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if E == d {
		u = s
		goto h
	}
	h = s
	i = E
w:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ai != q {
		goto d
	}
	if i == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if F != aj {
		goto d
	}
	ak = Fn27942(m, i+16, d+16, F)
	a = m.M
	if ak == 0 {
		u = h
		goto h
	}
d:
	G = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if G == -1 {
		goto x
	}
	t = G + r
	H = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if H != d {
		h = t
		i = H
		goto w
	}
	u = t
h:
	j = u
i:
	if j != 0 {
		P = j
		goto g
	}
	c = 0
	goto a
t:
	af = Fn11765(m, d)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q = ag
	goto u
v:
	j = 0
	goto i
x:
	j = 0
	goto i
f:
	at = *(*int32)(unsafe.Add(a, uint32(b)+24))
	au = *(*int32)(unsafe.Add(a, uint32(b)+20))
	O = Fn11250(m, p, at, au)
	a = m.M
	if O != 0 {
		P = O
		goto g
	}
	c = 0
	goto a
n:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if am == 0 {
		goto f
	}
	goto o
y:
	k = L
	l = v
	goto c
q:
	k = f
	l = g
	goto c
e:
	K = 1
	L = f + K
	N = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if N != 0 {
		w = w + K
		f = L
		g = N
		goto p
	}
	goto y
r:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if aw == 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = ax - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9438(m, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
j:
	n = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if aA&64 == 0 {
		S = 1
		aB = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = aB + S
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		c = S
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	c = 1
	goto a
s:
	c = -1
	goto a
}
func Fn8065(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, b, n, e, C, c, f, D, E, o, F, G, g, H, I, p int32
	var q, J, d, h, K, L, r, N, O, i, P, Q, j, R, S, k int32
	var l, s, t, u, v, w, x, y, T, U, V, W, X, z, A, Y int32
	var Z int32
	B = m.G0
	b = B - 16
	m.G0 = b
	n = -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(e-5) <= 4294967292 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D == 4 {
		goto g
	}
	o = 1
	F = Fn9548(m, f, b+12, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		k = f
		l = o
		goto c
	}
h:
	g = l0 - -64
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if H == 6 {
		goto i
	}
	p = 2
	q = Fn9542(m, g, p)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if q != 0 {
		d = q
		goto d
	}
	v = 9
	w = g
	x = p
	y = 4
j:
	Fn9525(m, v, x, 0, y, w)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
k:
	m.G0 = b + 16
	return
b:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 4
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = U
	Fn11796(m, c+48)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if W&64 != 0 {
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = X + 1
	z = 262
m:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = z
	A = 4
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = A
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = A
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = Z
	goto k
e:
	v = u
	w = s
	x = t
	y = 0
	goto j
f:
	Fn9524(m, 2, 4)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		s = 0
		t = 0
		u = 1
		goto e
	}
a:
	return
c:
	s = k
	t = l
	u = 9
	goto e
g:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	goto h
d:
	if e == 2 {
		goto b
	}
	h = l0 + 80
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if K == 4 {
		goto n
	}
	r = 3
	N = Fn9548(m, h, b+8, r)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		k = h
		l = r
		goto c
	}
o:
	if e != 4 {
		goto b
	}
	i = l0 + 96
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if P == 4 {
		goto p
	}
	j = 4
	R = Fn9548(m, i, b+j, j)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto b
	}
	k = i
	l = j
	goto c
i:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	d = I
	goto d
n:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	goto o
p:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	goto b
l:
	z = 6
	goto m
}
func Fn8134(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, u, K, v, L, k, w, x, y, N, z, A, B, C, O, D int32
	var E, P, Q, b, f, R, i, l, c, d, S, n, T, U, V, W int32
	var X, Y, o, Z, p, aa, q, e, r, ab, ac, ad, F, G, H, h int32
	var j, ae, af, ag, g, I, ah, ai, s, aj, J, ak int32
	_ = af
	t = 0
	u = 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if K != u {
		goto m
	}
	k = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 6 {
		goto n
	}
	x = 1
	if w == x {
		goto g
	}
	y = Fn9542(m, k, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if y != 0 {
		b = y
		goto h
	}
	z = 9
	A = k
	B = x
	C = 5
o:
	Fn9525(m, z, B, 0, C, A)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return
d:
	return
i:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	if J&65280 == 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ak + 1
	goto d
h:
	f = 0
	R = m.G0
	i = R - 16
	m.G0 = i
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l == f {
		g = f
		goto b
	}
	c = b + 16
	d = c + l
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if S == 91 {
		goto p
	}
	o = 0
	Z = m.G0
	p = Z - 16
	m.G0 = p
	if c == o {
		q = o
		goto j
	}
	if d == 0 {
		q = o
		goto j
	}
	aa = Fn8241(m, p+12, c, d)
	a = m.M
	q = base.B2i32(aa == 0)
j:
	m.G0 = p + 16
	if q == 1 {
		g = f
		goto b
	}
	if c == 0 {
		goto q
	}
	if d == 0 {
		goto r
	}
	if uint32(d) <= uint32(c) {
		h = 1
		goto c
	}
	e = c
s:
	r = 0
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch ab - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		F = e
		goto k
	default:
		h = r
	case 4:
		goto t
	}
c:
	j = h
e:
	if j == 1 {
		g = f
		goto b
	}
f:
	*(*int32)(unsafe.Add(a, uint32(i))) = 8439047
	ae = *(*int32)(unsafe.Add(a, _consts[62]))
	af = Fn10001(m, ae, 0, 8921822, i)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	g = -1
b:
	m.G0 = i + 16
	if g == -1 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(I)+16))
	Fn9650(m, ah, I, 8439047, 4, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto i
g:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = *(*int32)(unsafe.Add(a, uint32(E)+16))
	Fn9646(m, P, E, 8439047, 4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto i
n:
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if D != 0 {
		b = D
		goto h
	}
	goto g
m:
	v = 1
	Fn9524(m, v, v)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		z = u
		A = t
		B = t
		C = 0
		goto o
	}
a:
	return
p:
	n = d - 1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if T != 93 {
		goto f
	}
	if l == 1 {
		goto l
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if U|32 != 118 {
		goto l
	}
	V = Fn8286(m, b+17, n, 23095016)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto f
	}
	g = f
	goto b
l:
	X = Fn8285(m, b+17, n, 23095016)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto f
	}
	g = f
	goto b
q:
	j = 0
	goto e
r:
	j = 0
	goto e
u:
	h = G
	goto c
k:
	G = 1
	H = F + G
	if uint32(H) < uint32(d) {
		e = H
		goto s
	}
	goto u
t:
	if d-e < 3 {
		goto v
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	switch ac - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		goto w
	default:
		h = r
		goto c
	}
v:
	j = 0
	goto e
w:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	switch ad - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		F = e + 2
		goto k
	default:
		h = r
		goto c
	}
}
func Fn8181(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, r, K, L, e, N, O, P, Q, R, S, T, U, s, b, t int32
	var u, v, V, W, X, g, w, x, h, y, z, i, f, A, Y, Z int32
	var j, B, k, C, c, aa, ab, l, D, n, d, ac, E, o, p, ad int32
	var ae, F, G, q, H, af, ag, I int32
	if l1 != 0 {
		goto e
	}
	b = l0
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	u = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if u != 0 {
		goto g
	}
	if t != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 6
	ag = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ag
	I = 0
i:
	return I
e:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+172)))
	if J == 0 {
		goto j
	}
k:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if U != 0 {
		goto l
	}
	s = 0
m:
	b = l0 + s
	goto f
j:
	r = l0 + 168
	Fn8253(m, l0, r)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if L == 0 {
		goto b
	}
	e = l0 + 84
	N = Fn8239(m, e, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		I = -1
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	Q = Fn8257(m, e, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto b
	}
	Fn8267(m, e, 23095016)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		base.MemoryFill(m, e, int32(0), int32(84))
		return -1
	}
a:
	return 0
b:
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+172)) = uint8(T)
	goto k
l:
	s = 84
	goto m
g:
	if t == 0 {
		goto n
	}
	z = u
	i = 1
o:
	f = z
	A = i
p:
	Y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	B = A + Y - Z + base.B2i32(j != 0)
	if j != 0 {
		f = j
		A = B
		goto p
	}
	k = B
	C = i
q:
	c = Fn9485(m, k&-8+24)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	if C != 0 {
		goto r
	}
	l = c + 16
s:
	D = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if D == 0 {
		q = l
		goto c
	}
	n = l
	d = D
t:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	o = ac - E
	if o != 0 {
		goto u
	}
v:
	p = n + o
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ad == 0 {
		q = p
		goto c
	}
	ae = 47
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(ae)
	F = p + 1
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if G != 0 {
		n = F
		d = G
		goto t
	}
	q = F
c:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	return H
n:
	if b == 0 {
		goto w
	}
	v = 1
	V = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if V != 0 {
		g = v
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if W != 0 {
		g = v
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+28))
	g = base.B2i32(X != 0)
d:
	w = g
x:
	x = 0
	h = base.B2i32(w != x)
	y = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if y == x {
		k = h
		C = h
		goto q
	}
	z = y
	i = h
	goto o
w:
	w = 0
	goto x
r:
	ab = 47
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ab)
	l = c + 17
	goto s
u:
	base.MemoryCopy(m, n, E, o)
	goto v
h:
	af = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l2))) = af
	return 0
}
func Fn8489(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, s, b, t, u, v, i, w, x, d, y, z, A, c, B, j int32
	var C, e, k, D, l, E, F, G, H, n, o, I, J, K, p, L int32
	var N, q, f, r, O, P, Q, R, S, g, T int32
	var U int64
	_ = G
	h = 0
	s = m.G0
	b = s - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = h
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 168
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 164
	u = Fn9560(m, t, 8701671, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+164))
	w = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if w == 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = Fn8907(m, i+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+164))
	c = Fn8905(m, A+16, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if c == 0 {
		goto h
	}
	e = d - 32
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k)+14)))
	if D != 1 {
		goto c
	}
	l = 0
	Fn11869(m, l, 8915667, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn9438(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	m.G0 = b + 176
	return
a:
	return
f:
	Fn9538(m, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	j = 0
	Fn8924(m, j, 2, 8395825, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
c:
	G = Fn8490(m, e, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if n&24 != 0 {
		f = n
		goto d
	}
	o = b + 16
	base.MemoryFill(m, o, int32(0), int32(144))
	I = Fn12064(m, c, o)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto i
	}
j:
	K = *(*int32)(unsafe.Add(a, uint32(b)+168))
	f = K
d:
	r = Fn27596(m, c, f, b+172)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if r != 0 {
		goto k
	}
e:
	Fn9438(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	R = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(l1))) = R
	goto b
l:
	p = 0
	Fn8924(m, p, 8192, 8911761, p)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+168))
	q = N | 8
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = q
	f = q
	goto d
i:
	U = *(*int64)(unsafe.Add(a, uint32(b)+64))
	if U == 0 {
		goto l
	}
	goto j
m:
	*(*int32)(unsafe.Add(a, uint32(d-24))) = c
	S = Fn27955(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d-20))) = S
	g = Fn9493(m, 1, 16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
k:
	P = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if P == 0 {
		goto m
	}
	goto e
	goto e
}
func Fn8835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, w, b, k, x, y, z, i, l, n, o, A, B, p, C, d int32
	var D, h, q, r, E, F, j, s, t, G, H, I, e, f, J, K int32
	var u, L, v, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, g int32
	_, _, _, _ = O, R, V, Z
	c = 0
	w = m.G0
	b = w - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	if l2 != 0 {
		goto c
	}
	i = c
	l = k
d:
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if n != 0 {
		goto e
	}
	o = c
f:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = 0
	C = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = Fn9276(m, A, B, p, 2, C, o, p, b+40, b+36)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+44))
	q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if d != 0 {
		goto g
	}
	r = 1
h:
	if r != 0 {
		goto i
	}
	if h != 0 {
		goto j
	}
k:
	V = 25636480
	W = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = 0
	X = *(*int32)(unsafe.Add(a, uint32(d)+88))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+8))
	Z = Fn11311(m, 25636440, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = W
	ab = *(*int32)(unsafe.Add(a, uint32(d)+88))
	Fn9438(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = 0
	g = d
b:
	m.G0 = b + 48
	return g
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	x = Fn11843(m, b+44, 0, 8631455, b)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		z = *(*int32)(unsafe.Add(a, uint32(l0)))
		i = x
		l = z
		goto d
	}
a:
	return 0
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(n)
	o = b + 16
	goto f
g:
	r = q
	goto h
i:
	if h != 0 {
		goto l
	}
	j = q
m:
	s = 2002
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	if j != 0 {
		goto n
	}
	t = 8752469
o:
	G = *(*int32)(unsafe.Add(a, uint32(l4)+556))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	m.T0[H].(func(*base.Module, int32, int32, int32, int32))(m, l4, s, 9209277, t)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if f == e {
		g = e
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if J&64 != 0 {
		g = e
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	u = K - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u != 0 {
		g = e
		goto b
	}
	Fn9438(m, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = e
	goto b
l:
	Fn9438(m, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+40))
	j = F
	goto m
n:
	t = j + 16
	goto o
j:
	v = Fn11250(m, 25636484, h, i)
	a = m.M
	if v != 0 {
		goto p
	}
q:
	T = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn9438(m, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto k
p:
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	O = 25636524
	P = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	R = Fn11310(m, 25636484, Q, i)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[65])) = P
	Fn27978(m, N)
	a = m.M
	goto q
}
func Fn9210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, s, t, u, v, l, w, c, x, y, z, A, B, C int32
	var D, E, F, G, H, I, J, K, L, N, O, n, o, P, Q, p int32
	var R, S, T, h, U, f, V, W, q, X, Y, Z, r, aa, g, ab int32
	var ac, i, ad, ae, j, af, ag, k, ah, ai int32
	_ = y
	d = m.G0
	b = d + -64
	m.G0 = b
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	if l0 == 0 {
		goto d
	}
	n = 8701267
	o = 8603814
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Q = Fn27955(m, n)
	a = m.M
	p = Fn11250(m, P, n, Q)
	a = m.M
	if p == 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	S = Fn27955(m, o)
	a = m.M
	T = Fn11250(m, R, o, S)
	a = m.M
	h = T
i:
	if h == 0 {
		goto d
	}
	Fn9207(m, d+-40, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	V = Fn9626(m, h, f, f, f, d+-20, d+-24)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(r)+6)))
	if aa&4 == 0 {
		j = r
		goto e
	}
	g = Fn9469(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+44))
	base.MemoryCopy(m, g, ac, int32(156))
	i = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ad&64 != 0 {
		j = g
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ae + 1
	j = g
e:
	af = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+52))
	k = 0
	Fn10032(m, j, af, ag, k, 1, d+-40, k, k)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
c:
	Fn11796(m, d+-40)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
d:
	m.G0 = b - -64
	return
g:
	if l3 == 0 {
		goto b
	}
	w = m.G0
	c = w - 32
	m.G0 = c
	x = *(*int32)(unsafe.Add(a, _consts[66]))
	y = Fn9569(m, c+16, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[66]))
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9650(m, A, B, 8848424, 7, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[66]))
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn9649(m, E, F, 8866045, 4, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn9207(m, c, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[66]))
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn9645(m, J, K, 8515591, 6, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn11796(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn10004(m, c+16)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.G0 = c + 32
	goto b
f:
	e = l1
k:
	s = *(*int32)(unsafe.Add(a, uint32(e)+16))
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u + 16
	Fn8924(m, t, s, 8580213, d+-48)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if l != 0 {
		e = l
		goto k
	}
	goto b
a:
	return
h:
	h = 0
	goto i
j:
	q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if q == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	Fn11871(m, 8579039, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9438(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn9831(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, W, d, b, h, i, X, C, f, D, n, c, j, o, Y, p int32
	var q, E, Z, F, aa, G, r, H, s, I, k, ab, ac, J, t, u int32
	var K, ad, L, ae, N, v, O, w, af, e, ag, P, x, y, Q, ah int32
	var R, ai, S, z, T, A, aj, B, U, V, ak, al, g, am, an int32
	l = 0
	W = m.G0
	d = W - 32
	m.G0 = d
	b = l0 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h == l {
		f = l
		goto c
	}
	i = h
i:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i+(b-1)))))
	if 92 != X {
		goto j
	}
	f = b + i - 1
c:
	D = f + 1
	if f != 0 {
		goto k
	}
	n = b
l:
	if f != 0 {
		goto m
	}
	c = h
n:
	j = 23141208
	o = 8704188
o:
	Y = *(*int32)(unsafe.Add(a, uint32(j-4)))
	if Y == c {
		goto p
	}
q:
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if I != 0 {
		j = j + 8
		o = I
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch k {
	case 0:
		goto a
	case 1:
		goto r
	default:
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(k+b-2))))
	if ac == 24412 {
		g = 9182560
		goto b
	}
	if k == 3 {
		goto s
	}
	e = k
t:
	if 4 <= uint32(e) {
		goto u
	}
	if e == 2 {
		goto v
	}
	B = e
w:
	if uint32(B) < 3 {
		goto a
	}
	U = B
x:
	V = U + b - 3
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(V+2))))
	if ak^26972|(al^115) != 0 {
		goto a
	}
y:
	g = 9173589
b:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l1
	Fn11863(m, 8192, g, d+16)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto d
	}
a:
	m.G0 = d + 32
	return
j:
	C = i - 1
	if C != 0 {
		i = C
		goto i
	}
	f = l
	goto c
k:
	n = D
	goto l
m:
	c = h + b - D
	goto n
z:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	Fn11865(m, 64, 8896996, d)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if n == o {
		goto A
	}
	if c == 0 {
		goto e
	}
	p = n
	q = o
	E = c
B:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[57]))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[57]))))
	if F == G {
		goto C
	}
	s = F - G
f:
	if s == 0 {
		goto z
	}
	goto q
A:
	s = 0
	goto f
e:
	s = base.B2i32(uint32(c) < uint32(c)) - base.B2i32(uint32(c) < uint32(c))
	goto f
C:
	r = 1
	H = E - r
	if H != 0 {
		p = p + r
		q = q + r
		E = H
		goto B
	}
	goto e
r:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ab != 95 {
		goto a
	}
	g = 9182560
	goto b
s:
	J = 8483757
	if b == J {
		goto D
	}
	t = b
	u = J
	K = 3
E:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[57]))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[57]))))
	if L == N {
		goto F
	}
	w = L - N
g:
	if w == 0 {
		g = 9173547
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = af
	goto t
D:
	w = 0
	goto g
G:
	w = 0
	goto g
F:
	v = 1
	O = K - v
	if O != 0 {
		t = t + v
		u = u + v
		K = O
		goto E
	}
	goto G
u:
	ag = *(*int32)(unsafe.Add(a, uint32(e+b-4)))
	if ag != 1952803932 {
		U = e
		goto x
	}
	g = 9173547
	goto b
v:
	P = 8534897
	if b == P {
		goto H
	}
	x = b
	y = P
	Q = 2
I:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[57]))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[57]))))
	if R == S {
		goto J
	}
	A = R - S
h:
	if A == 0 {
		goto y
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = aj
	goto w
H:
	A = 0
	goto h
K:
	A = 0
	goto h
J:
	z = 1
	T = Q - z
	if T != 0 {
		x = x + z
		y = y + z
		Q = T
		goto I
	}
	goto K
d:
	return
}
func Fn9862(m *base.Module, l0 int32) {
	a := m.M
	var d, g, r, h, b, s, i, j, t, u, R, v, w, x, S, y int32
	var k, l, z, n, T, c, U, A, f, B, C, o, D, E, F, G int32
	var H, I, J, p, q, e, K, L, N, O, P, Q int32
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(d)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1)) = uint16(d)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == d {
		goto a
	}
	r = 12
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(r) <= uint32(h) {
		goto c
	}
	b = h
d:
	if h == 0 {
		c = d
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h != 1 {
		goto e
	}
	z = s
	n = d
f:
	T = *(*int32)(unsafe.Add(a, uint32(g+n*20)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = int32(int64(int32(uint32(T)>>19)&192<<(uint(n<<1+2)%32)) | int64(z))
	c = b
b:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if U&64 == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(g+c*20)+8))
	if A&100663296 == 0 {
		goto a
	}
	if 11 < uint32(c) {
		goto a
	}
	f = int32(uint32(A)>>19) & 192
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = (0 - b) & 3
	if C != 0 {
		goto g
	}
	p = c
	q = B
h:
	if 3 <= uint32(b-9) {
		goto i
	}
	Q = q
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q
a:
	return
c:
	b = r
	goto d
e:
	i = g + 28
	j = 2
	t = s
	u = d
k:
	R = *(*int32)(unsafe.Add(a, uint32(i-20)))
	v = 19
	w = 192
	x = int32(int64(int32(uint32(R)>>(uint(v)%32))&w<<(uint(j)%32)) | int64(t))
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	y = 2
	k = int32(int64(int32(uint32(S)>>(uint(v)%32))&w<<(uint(j+y)%32)) | int64(x))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	l = u + y
	if b&14 != l {
		i = i + 40
		j = j + 4
		t = k
		u = l
		goto k
	}
	if b&1 == 0 {
		c = b
		goto b
	}
	z = k
	n = l
	goto f
g:
	o = c<<1 + 2
	D = c
	E = B
	F = C
l:
	G = 1
	H = D + G
	I = int32(int64(E) | int64(f<<(uint(o)%32)))
	J = F - G
	if J != 0 {
		o = o + 2
		D = H
		E = I
		F = J
		goto l
	}
	p = H
	q = I
	goto h
i:
	e = p<<1 + 8
	K = q
	L = p - 12
m:
	N = 4
	O = int32(int64(int32(int64(int32(int64(int32(int64(K)|int64(f<<(uint(e-6)%32))))|int64(f<<(uint(e-N)%32))))|int64(f<<(uint(e-2)%32)))) | int64(f<<(uint(e)%32)))
	P = L + N
	if P != 0 {
		e = e + 8
		K = O
		L = P
		goto m
	}
	Q = O
	goto j
}
func Fn9926(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, e, f, q, r, s, t, u, v, w, c, x, y int32
	var z, A, B, C, g, D, E, F, h, G, H, I, J, K, L, d int32
	var N, i, j, O, P, Q, R, S, T, U, k, l, V, W int32
	n = m.G0
	b = n - 48
	m.G0 = b
	Fn9866(m, l1+8)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn9866(m, l1+12)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if q != 64 {
		goto b
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if r != 64 {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if s != 6 {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if t != 6 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	c = Fn9878(m, v, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn9873(m, l0+8, c, u)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto e
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if E&64 != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	h = F - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto b
	}
	Fn9438(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	Fn9922(m, b+24, f, 512)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[67]))
	if uint32(b) <= uint32(I) {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, _consts[68]))
	Fn9904(m, b, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn9905(m, J, b, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = Fn9860(m, l0, 181, 0, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	switch l2 {
	case 0, 3:
		goto g
	default:
	}
h:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if j != 1 {
		goto i
	}
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+25)) = uint8(P)
	Q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	R = Fn9917(m, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = R
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+25)))
	if T == 1 {
		goto j
	}
k:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+26)))
	if U != 1 {
		goto c
	}
j:
	k = *(*int32)(unsafe.Add(a, _consts[69]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = l + 8
c:
	m.G0 = b + 48
	return
a:
	return
f:
	Fn9876(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn11865(m, 64, 8825482, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(A)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if B&64 != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	g = C - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto c
	}
	Fn9438(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
g:
	i = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(i)
	goto h
i:
	*(*uint8)(unsafe.Add(a, uint32(d)+25)) = uint8(j)
	O = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = O
	goto k
}
func Fn10076(m *base.Module, l0 int32) {
	a := m.M
	var e, G, n, b, f, H, I, c, o, J, p, q, K, g, r, L int32
	var j, N, s, O, P, t, u, h, Q, R, v, S, T, U, V, W int32
	var X, Y, w, x, Z, aa, ab, k, ac, y, z, ad, ae, A, af, i int32
	var ag, l, B, ah, ai, C, aj, ak, D, al, d, E, am, F, an int32
	e = 0
	G = m.G0
	n = 32
	b = G - n
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = m.G0
	c = I - n
	m.G0 = c
	o = b + 28
	J = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(o))) = J
	if f == e {
		i = e
		goto c
	}
	p = 9
	if f == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if q == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)+16))
	g = K
	r = q << 4
f:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	if L == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if N != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)+4))
	O = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if O != p {
		goto d
	}
	P = Fn27942(m, s+16, 8877975, p)
	a = m.M
	if P == 0 {
		h = j
		goto g
	}
d:
	t = 16
	u = r - t
	if u != 0 {
		g = g + t
		r = u
		goto f
	}
e:
	h = 0
g:
	if h == 0 {
		i = e
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if Q == 0 {
		i = e
		goto c
	}
	R = *(*int32)(unsafe.Add(a, _consts[6]))
	v = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	S = *(*int32)(unsafe.Add(a, _consts[70]))
	T = Fn9719(m, c+16, S, h, H, v)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != -1 {
		goto h
	}
	A = -1
i:
	Fn11796(m, c+16)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	i = A
c:
	m.G0 = c + 32
	if i == -1 {
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ag == 1 {
		goto j
	}
	l = 512
k:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if B != 0 {
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	Fn11863(m, l, 9030891, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	d = D
m:
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if E&64 != 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	F = am - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto b
	}
	if E&128 != 0 {
		goto n
	}
	Fn9438(m, d)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
h:
	V = *(*int32)(unsafe.Add(a, _consts[70]))
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	X = *(*int32)(unsafe.Add(a, _consts[71]))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+112))
	w = 0
	x = Fn9653(m, V, W, Y, w, w)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if aa == 6 {
		goto o
	}
	k = R
p:
	ac = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	if ac != 0 {
		goto q
	}
	y = 9355702
r:
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	z = 0
	ad = Fn11845(m, z, 9030192, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	A = z
	goto i
o:
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	k = ab
	goto p
q:
	y = 9298037
	goto r
j:
	l = 2
	goto k
l:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ah
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	Fn11863(m, l, 9030779, b+16)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	d = C
	goto m
n:
	Fn27978(m, d)
	a = m.M
	goto b
}
func Fn10435(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, g, c, r, s, h, i, t, u, v, w, b, j, x, k, l int32
	var y, z, A, B, C, D, E, F, G, H, I, J, K, d, L, N int32
	var O, P, n, Q, o, R, S, e int32
	var f, T, p float64
	_, _ = r, O
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + q
	c = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if c == 3 {
		goto g
	}
	if uint32(c) <= 3 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = g
i:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if j != 10 {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	b = G + 8
	goto i
d:
	return e
e:
	R = Fn10119(m, l0, o)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	e = R
	goto d
g:
	r = 25491588
	s = *(*int32)(unsafe.Add(a, _consts[72]))
	h = s - 1
	*(*int32)(unsafe.Add(a, _consts[72])) = h
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 0 {
		goto k
	}
l:
	t = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if t == 1 {
		o = i
		goto e
	}
	e = i
	goto d
k:
	*(*int32)(unsafe.Add(a, _consts[72])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto l
h:
	if c != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Fn10091(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[53]))
	if v != 0 {
		w = *(*int32)(unsafe.Add(a, uint32(l0)))
		return w
	}
m:
	return l1 + 28
c:
	return 0
f:
	L = *(*int32)(unsafe.Add(a, _consts[53]))
	if L != 0 {
		goto n
	}
	O = 25491588
	P = *(*int32)(unsafe.Add(a, _consts[72]))
	n = P - 1
	*(*int32)(unsafe.Add(a, _consts[72])) = n
	if n == 0 {
		goto o
	}
p:
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if Q != 1 {
		e = d
		goto d
	}
	o = d
	goto e
a:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = K
	goto f
b:
	d = l1 + 28
	goto f
q:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if J != 0 {
		goto a
	}
	goto b
r:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if I == 0 {
		goto b
	}
	goto a
j:
	switch j - 3 {
	case 0:
		goto a
	case 1:
		goto q
	case 2:
		goto s
	case 3:
		goto t
	case 4:
	case 5:
		goto u
	case 6:
		goto v
	default:
		goto b
	}
	goto r
v:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if F != 0 {
		goto a
	}
	goto b
u:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+20))
	B = *(*int32)(unsafe.Add(a, uint32(A)+72))
	if B == 3283 {
		goto a
	}
	C = Fn11660(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	if C != 0 {
		goto a
	}
	goto b
t:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if 1 < uint32(l) {
		goto a
	}
	if l == 0 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if y != 48 {
		goto a
	}
	goto b
s:
	f = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(f, f) != 0 {
		goto w
	}
	p = f
x:
	if base.F64_ne(p, float64(0)) != 0 {
		goto a
	}
	goto b
w:
	Fn11636(m, 18)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)))
	p = T
	goto x
n:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	return N
o:
	*(*int32)(unsafe.Add(a, _consts[72])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto p
}
func Fn10617(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, u, b, v, w, x, f, h, y, z, p, A, d, i, c, B int32
	var C, j, D, E, F, e, G, H, g, I, J, K, L, N, k, q int32
	var l, O, P, Q, R, r, S, T, n, U, s, V, t, W, X, Y int32
	var Z int64
	o = 0
	u = m.G0
	b = u - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = l0 + w
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if y == 6 {
		goto f
	}
	p = Fn11646(m, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = p
	i = p
g:
	c = l0 + x
	B = *(*int32)(unsafe.Add(a, uint32(f)+20))
	C = *(*int32)(unsafe.Add(a, uint32(B)+36))
	j = m.T0[C].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, i, 1, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if j == 0 {
		goto h
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if N != 15 {
		k = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
a:
	if d == 0 {
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if Q&64 != 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	r = R - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		goto c
	}
	Fn9438(m, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
c:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + T
	U = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if U == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(n)))
	V = *(*int32)(unsafe.Add(a, uint32(s)))
	t = V - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn11795(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
e:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = b + 16
	return Y + 28
f:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	d = o
	i = z
	goto g
b:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	q = v & 3
	if q == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if O&33554431 == 0 {
		goto a
	}
	Fn10096(m, c, k, l, q)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto a
h:
	E = *(*int32)(unsafe.Add(a, uint32(f)+20))
	F = *(*int32)(unsafe.Add(a, uint32(E)+20))
	e = m.T0[F].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, i, 1, b, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if c == e {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, _consts[53]))
	if L == 0 {
		k = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
i:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if H != 10 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if I != 1 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(g)+8))
	J = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(e))) = Z
	Fn9481(m, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10819(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, d, y, c, z, A, B, C, h, D, i, E, j, F, G, H int32
	var I, J, K, L, k, l, N, O, n, P, e, Q, o, R, S, T int32
	var p, U, V, W, q, r, X, s, t, Y, Z, aa, u, b, ab, ac int32
	var ad, f, ae, v, af, w, ag, ah, ai, g int32
	x = m.G0
	d = x - 32
	m.G0 = d
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + y
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if z == 6 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if 0 <= I {
		goto h
	}
i:
	W = *(*int32)(unsafe.Add(a, _consts[53]))
	if W == 0 {
		goto j
	}
k:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ac)+8)) = 0
c:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + ad
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if ae == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	w = af - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn11795(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
d:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = ai + 28
e:
	m.G0 = d + 32
	return g
g:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + C
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if D == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	j = E - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn9438(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
f:
	g = l1 + 28
	goto e
b:
	return 0
h:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if J == 1 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = n
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = P
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = e
	if n&65280 != 0 {
		goto m
	}
n:
	o = Fn9543(m, d+16, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if o != 0 {
		goto o
	}
	Fn11796(m, d+16)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	goto i
l:
	Fn11863(m, 8192, 8911315, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = l0 + L
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 4
	l = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	N = *(*int32)(unsafe.Add(a, _consts[53]))
	if N == l {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = O
	goto e
m:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = Q + 1
	goto n
o:
	S = *(*int32)(unsafe.Add(a, uint32(o)+12))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = l0 + T
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(p))) = S
	Fn11796(m, d+16)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	goto c
j:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if q == 10 {
		goto p
	}
	s = c
	t = q
q:
	switch t&255 - 2 {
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
	case 5:
		goto w
	case 6:
		goto x
	case 7:
		goto y
	case 8, 9, 13, 15:
		goto z
	case 10:
		goto A
	case 11:
		goto B
	case 12:
		goto C
	case 14:
		goto D
	case 16:
		goto E
	case 17:
		goto F
	default:
		u = 8710061
	}
G:
	b = u
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	Fn11871(m, 8680682, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	goto k
E:
	u = 8704188
	goto G
s:
	b = 8779819
	goto a
r:
	b = 8799752
	goto a
z:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	b = 8493834
	goto a
D:
	b = 8894789
	goto a
C:
	b = 8890053
	goto a
w:
	b = 8414624
	goto a
B:
	b = 8837936
	goto a
A:
	b = 8838188
	goto a
y:
	b = 8868385
	goto a
v:
	b = 8757634
	goto a
u:
	b = 8493975
	goto a
t:
	b = 8459706
	goto a
x:
	Y = *(*int32)(unsafe.Add(a, uint32(s)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	b = aa + 16
	goto a
p:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	s = r + 8
	t = X
	goto q
}
func Fn10820(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, c, z, e, i, j, k, A, B, C, D, l, g, E, F, d int32
	var G, H, I, J, K, n, o, L, N, h, O, p, P, q, Q, R int32
	var S, r, T, U, V, s, t, W, u, v, X, Y, Z, w, b, aa int32
	var ab, ac, ad, ae, af, x, f int32
	y = m.G0
	c = y - 32
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + z
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if i != 6 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = l0 + af
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(x))) = ae
	f = l1 + 28
c:
	m.G0 = c + 32
	return f
f:
	if i != 10 {
		g = e
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	k = j + 8
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if A != 6 {
		g = k
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + D
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l))) = C
	f = l1 + 28
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if E == 0 {
		goto g
	}
	d = g
h:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if 0 <= H {
		goto i
	}
j:
	V = *(*int32)(unsafe.Add(a, _consts[53]))
	if V == 0 {
		goto k
	}
l:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ab)+8)) = 0
e:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = ac + 28
	goto c
g:
	Fn10091(m, l0)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		d = 25636024
		goto h
	}
b:
	return 0
i:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if I == 1 {
		goto m
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	if p&65280 != 0 {
		goto n
	}
o:
	q = Fn9543(m, c+16, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if q != 0 {
		goto p
	}
	Fn11796(m, c+16)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	goto j
m:
	Fn11863(m, 8192, 8911315, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + K
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 4
	o = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	L = *(*int32)(unsafe.Add(a, _consts[53]))
	if L == o {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = N
	goto c
n:
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = P + 1
	goto o
p:
	R = *(*int32)(unsafe.Add(a, uint32(q)+12))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + S
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(r))) = R
	Fn11796(m, c+16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	goto e
k:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if s == 10 {
		goto q
	}
	u = d
	v = s
r:
	switch v&255 - 2 {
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
	case 7:
		goto z
	case 8, 9, 13, 15:
		goto A
	case 10:
		goto B
	case 11:
		goto C
	case 12:
		goto D
	case 14:
		goto E
	case 16:
		goto F
	case 17:
		goto G
	default:
		w = 8710061
	}
H:
	b = w
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	Fn11871(m, 8680682, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	goto l
F:
	w = 8704188
	goto H
t:
	b = 8779819
	goto a
s:
	b = 8799752
	goto a
A:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	b = 8493834
	goto a
E:
	b = 8894789
	goto a
D:
	b = 8890053
	goto a
x:
	b = 8414624
	goto a
C:
	b = 8837936
	goto a
B:
	b = 8838188
	goto a
z:
	b = 8868385
	goto a
w:
	b = 8757634
	goto a
v:
	b = 8493975
	goto a
u:
	b = 8459706
	goto a
y:
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	b = Z + 16
	goto a
q:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	u = t + 8
	v = W
	goto r
}
func Fn10852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, b, q, r, s, c, t, u, v, h, w, x, y, z, A, i int32
	var j, k, B, e, l, C, d, D, E, F, G, H, I, J, K, f int32
	var n, L, g, N, O, P, Q, R, S, o, T, U, V, W, X int32
	_ = Q
	p = m.G0
	b = p - 32
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = q + 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = *(*int32)(unsafe.Add(a, uint32(r)+20))
	c = m.T0[s].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, 0, l2, b+16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[53]))
	if u != 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i&65280 == 0 {
		d = c
		goto d
	}
	if i&255 == 10 {
		goto h
	}
	e = c
i:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = C + 1
	d = e
d:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	if G&1 == 0 {
		goto j
	}
	Fn11695(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
k:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if J == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	f = l4 + K
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = L
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if n&65280 == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = N + 1
e:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	P = *(*int32)(unsafe.Add(a, uint32(O)+24))
	Q = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, b, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = S - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	if o == 0 {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if U&-1008 != 0 {
		goto b
	}
	Fn11207(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	Fn11796(m, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if c != b+16 {
		goto c
	}
	Fn11796(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
c:
	m.G0 = b + 32
	return
a:
	return
g:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = v - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	if h == 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if x&-1008 != 0 {
		goto f
	}
	Fn11207(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
f:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if z == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(l4+A)+8)) = 1
	goto c
m:
	Fn11591(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto f
h:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = j + 8
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if B == 0 {
		d = k
		goto d
	}
	e = k
	goto i
j:
	Fn11693(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto k
l:
	Fn11591(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10859(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, b, u, d, v, e, l, n, w, o, g, x, y, z, A, h int32
	var B, C, D, c, i, E, F, f, G, H, I, J, j, K, L, p int32
	var N, O, P, Q, q, R, S, k, T, r, U, s, V, W, X int32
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
	E = *(*int32)(unsafe.Add(a, uint32(g)+20))
	F = *(*int32)(unsafe.Add(a, uint32(E)+36))
	f = m.T0[F].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, i, 2, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if f != 0 {
		goto j
	}
	Fn10852(m, g, i, b, l1, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	if c == 0 {
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if P&64 != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	q = Q - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto b
	}
	Fn9438(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + S
	T = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if T == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	s = U - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn11795(m, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
e:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = b + 16
	return X + 28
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
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if C&6 == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+D)+8)) = 0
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
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if H == 15 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j == 0 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if L&33554431 != 0 {
		goto n
	}
	p = 0
o:
	Fn10426(m, f, p, l1, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto c
l:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if I == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+J)+8)) = 1
	goto c
m:
	Fn10426(m, f, 0, l1, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
n:
	p = j
	goto o
}
func Fn10864(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, b, x, g, y, z, d, n, o, A, B, e, p, q, C, r int32
	var h, D, E, i, F, G, H, c, j, I, J, f, K, L, N, k int32
	var O, P, s, Q, R, S, T, t, U, V, l, W, u, X, v, Y int32
	var Z, aa int32
	w = m.G0
	b = w - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if y == 12 {
		goto g
	}
	d = g
h:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + n
	A = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if A == 0 {
		goto i
	}
	e = o
j:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if p != 8 {
		goto k
	}
	r = d
l:
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if D == 6 {
		goto m
	}
	i = Fn11641(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if i != 0 {
		c = i
		j = i
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+G)+8)) = 0
b:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + V
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if W == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	v = X - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn11795(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
e:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = b + 16
	return aa + 28
g:
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	d = z
	goto h
i:
	Fn10097(m, n, l0)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		e = 25636024
		goto j
	}
a:
	return 0
d:
	I = *(*int32)(unsafe.Add(a, uint32(h)+20))
	J = *(*int32)(unsafe.Add(a, uint32(I)+36))
	f = m.T0[J].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, j, 2, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if f != 0 {
		goto n
	}
	Fn10862(m, h, j, b, l1, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
c:
	if c == 0 {
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if S&64 != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	t = T - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		goto b
	}
	Fn9438(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
f:
	Fn10314(m, d, e, l1, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
k:
	if p != 10 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if C != 8 {
		goto f
	}
	r = q + 8
	goto l
m:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	c = 0
	j = E
	goto d
n:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if L == 15 {
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k == 0 {
		goto p
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if P&33554431 != 0 {
		goto q
	}
	s = 0
r:
	Fn10428(m, f, s, l1, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
o:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+N)+8)) = 1
	goto c
p:
	Fn10428(m, f, 0, l1, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto c
q:
	s = k
	goto r
}
func Fn10898(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, h, i, j, z, A, e, k, B, f, C, b, l, n, D int32
	var o, E, F, G, H, I, J, p, K, d, L, N, q, O, r, P int32
	var Q, s, t, R, S, T, u, v, U, w, V, W, g, c, X int32
	_, _ = P, S
	x = m.G0
	m.G0 = x - 32
	y = m.G0
	if y < 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + h
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if j == 0 {
		goto g
	}
	e = i
	k = j
h:
	if k&255 == 6 {
		goto i
	}
	f = Fn11641(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if f == 0 {
		d = 1
		goto j
	}
	b = f
	l = f
k:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	o = D & 1
	E = *(*int32)(unsafe.Add(a, uint32(n)+20))
	F = *(*int32)(unsafe.Add(a, uint32(E)+40))
	G = m.T0[F].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, l, o, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if I&64 != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	p = J - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		goto c
	}
	Fn9438(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	d = base.B2i32(G == o)
j:
	L = *(*int32)(unsafe.Add(a, _consts[53]))
	if L != 0 {
		goto l
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if q != 18 {
		goto m
	}
	if d == 0 {
		goto n
	}
	P = 25491588
	Q = *(*int32)(unsafe.Add(a, _consts[72]))
	s = Q - 1
	*(*int32)(unsafe.Add(a, _consts[72])) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if s == 0 {
		goto o
	}
p:
	R = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if R == 1 {
		w = t
		goto d
	}
	g = t
e:
	c = g
b:
	X = m.G0
	m.G0 = X + 32
	return c
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10097(m, h, l0)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		A = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
		e = 25636024
		k = A
		goto h
	}
a:
	return 0
i:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	b = 0
	l = B
	goto k
l:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = N
	goto b
d:
	V = Fn10119(m, l0, w)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = V
	goto e
q:
	if d != 0 {
		goto r
	}
	S = 25491588
	T = *(*int32)(unsafe.Add(a, _consts[72]))
	u = T - 1
	*(*int32)(unsafe.Add(a, _consts[72])) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if u == 0 {
		goto s
	}
t:
	U = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if U != 1 {
		g = v
		goto e
	}
	w = v
	goto d
m:
	if q == 34 {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto u
	}
	r = 3
v:
	*(*int32)(unsafe.Add(a, uint32(l0+O)+8)) = r
	c = l1 + 28
	goto b
u:
	r = 2
	goto v
n:
	c = l1 + 56
	goto b
o:
	*(*int32)(unsafe.Add(a, _consts[72])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto p
r:
	c = l1 + 56
	goto b
s:
	*(*int32)(unsafe.Add(a, _consts[72])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto t
}
func Fn11002(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, b, S, e, T, U, V, d, W, s, X, Y, Z, t, u, v int32
	var w, aa, k, l, x, ab, y, ac, z, ad, f, A, ae, af, n, o int32
	var ag, B, p, C, g, h, ah, D, ai, aj, E, q, F, r, i, ak int32
	var G, al, am, j, an, ao, H, ap, aq, ar, as, at, au, av, I, aw int32
	var ax, ay, az, J, K, aA, L, N, aB, aC, aD, O, c, P, aE, aF int32
	var Q, aG, aH int32
	_ = ae
	R = m.G0
	b = R - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + S
j:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch T {
	case 0:
		goto k
	default:
	case 7:
		goto l
	case 8:
		goto m
	case 10:
		goto n
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if J == 10 {
		goto o
	}
	L = e
	N = J
p:
	switch N&255 - 2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto v
	case 6:
		goto w
	case 7:
		goto x
	case 8, 9, 13, 15:
		goto y
	case 10:
		goto z
	case 11:
		goto A
	case 12:
		goto B
	case 14:
		goto C
	case 16:
		goto D
	case 17:
		goto E
	default:
		O = 8710061
	}
F:
	c = O
a:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	if az != 0 {
		goto G
	}
	P = 8456438
H:
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	Fn11871(m, 8677385, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
c:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = l0 + aF
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = 4
	aG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = b + 32
	return aH + 28
k:
	Fn10091(m, l0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	goto e
n:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	e = ax + 8
	goto j
m:
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	W = *(*int32)(unsafe.Add(a, uint32(d)+20))
	s = *(*int32)(unsafe.Add(a, uint32(W)+76))
	if s == 0 {
		goto f
	}
	X = m.T0[s].(func(*base.Module, int32, int32) int32)(m, d, b+28)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if X == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, _consts[53]))
	if Z == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto c
l:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = V
	goto c
f:
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	v = *(*int32)(unsafe.Add(a, _consts[75]))
	w = *(*int32)(unsafe.Add(a, uint32(u)+272))
	if w == t {
		goto I
	}
	aa = *(*int32)(unsafe.Add(a, uint32(u)+288))
	k = aa
	l = w - 1
J:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	ab = base.B2i32(x == v)
	if x == v {
		goto K
	}
	if l != 0 {
		k = k + 4
		l = l - 1
		goto J
	}
K:
	y = ab
L:
	if y == 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+16))
	z = ac + 44
	ad = *(*int32)(unsafe.Add(a, _consts[71]))
	f = *(*int32)(unsafe.Add(a, uint32(ad)+304))
	A = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if A == 0 {
		goto M
	}
	n = A
N:
	o = *(*int32)(unsafe.Add(a, uint32(z)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(z)+12))
	B = *(*int32)(unsafe.Add(a, uint32(o+(ag|n)<<2)))
	if B == -1 {
		goto O
	}
	p = B + o
	C = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if C == f {
		r = p
		goto g
	}
	g = p
	h = C
P:
	ah = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if ah != n {
		goto d
	}
	if h == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if D != ai {
		goto d
	}
	aj = Fn27942(m, h+16, f+16, D)
	a = m.M
	if aj == 0 {
		r = g
		goto g
	}
d:
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if E == -1 {
		goto Q
	}
	q = E + o
	F = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if F != f {
		g = q
		h = F
		goto P
	}
	r = q
g:
	i = r
h:
	if i != 0 {
		goto R
	}
	G = t
S:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = al + 1
	am = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = 0
	Fn10032(m, G, d, am, b+8, j, j, j, j)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	H = ao - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H == 0 {
		goto T
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aq&-1008 != 0 {
		goto i
	}
	Fn11207(m, d)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
i:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if as == 4 {
		goto U
	}
	au = Fn11633(m, b+8, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	I = au
V:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	Fn11796(m, b+8)
	a = m.M
	aw = m.ExcPending
	if aw == 0 {
		goto c
	}
b:
	return 0
I:
	y = 0
	goto L
M:
	ae = Fn11765(m, f)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(f)+8))
	n = af
	goto N
O:
	i = 0
	goto h
Q:
	i = 0
	goto h
R:
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	G = ak
	goto S
T:
	Fn11591(m, d)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	goto i
U:
	at = *(*int32)(unsafe.Add(a, uint32(b)+8))
	I = at
	goto V
D:
	O = 8704188
	goto F
r:
	c = 8779819
	goto a
q:
	c = 8799752
	goto a
y:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	c = 8493834
	goto a
C:
	c = 8894789
	goto a
B:
	c = 8890053
	goto a
v:
	c = 8414624
	goto a
A:
	c = 8837936
	goto a
z:
	c = 8838188
	goto a
x:
	c = 8868385
	goto a
u:
	c = 8757634
	goto a
t:
	c = 8493975
	goto a
s:
	c = 8459706
	goto a
w:
	aB = *(*int32)(unsafe.Add(a, uint32(L)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	c = aD + 16
	goto a
o:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(K)+16)))
	L = K + 8
	N = aA
	goto p
G:
	P = 8768677
	goto H
}
func Fn11039(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, r, s, t, j, c, d, e, u, v, f, w, x, y, b, z int32
	var A, B, g, C, k, D, l, E, F, G, H, I, J, K, L, N int32
	var h, O, n, P, o, Q, R, S, T, p, U, V, W, q, X int32
	_ = S
	i = 0
	r = m.G0
	m.G0 = r - 32
	s = m.G0
	if s < i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + t
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if d&6 != 0 {
		goto g
	}
	switch d - 1 {
	case 0:
		goto h
	default:
		b = i
	case 7:
		goto i
	}
a:
	z = *(*int32)(unsafe.Add(a, _consts[53]))
	if z != 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, _consts[76]))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<2)))
	m.T0[J].(func(*base.Module, int32, int32))(m, j, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if L&6 == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + N
	O = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if O == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	o = P - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn11795(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
c:
	S = 25491588
	T = *(*int32)(unsafe.Add(a, _consts[72]))
	p = T - 1
	*(*int32)(unsafe.Add(a, _consts[72])) = p
	if p == 0 {
		goto k
	}
l:
	U = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if U == 1 {
		goto m
	}
e:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = W + 28
n:
	X = m.G0
	m.G0 = X + 32
	return q
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if d == 2 {
		goto o
	}
	e = l0 + c
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if u != 10 {
		b = e
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	b = v + 8
	goto a
o:
	b = l0 + c
	goto a
i:
	f = l0 + c
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch w {
	case 0:
		goto p
	default:
		b = f
		goto a
	case 10:
		goto q
	}
h:
	b = c
	goto a
q:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	b = y + 8
	goto a
p:
	Fn10097(m, c, l0)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		b = 25636024
		goto a
	}
b:
	return 0
j:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if A&6 == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + B
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if C == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	l = D - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn11795(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
d:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = G
	goto n
k:
	*(*int32)(unsafe.Add(a, _consts[72])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto l
m:
	Fn10106(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn11672(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, N, d, O, l, e, f, P, n, x, o, y, p, Q, z, R int32
	var A, q, B, g, S, T, C, D, E, U, V, h, b, c, i, j int32
	var k, W, r, F, s, G, t, X, H, Y, I, u, J, v, Z, aa int32
	var K, ab, ac, ad, L, ae int32
	w = 0
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if N == 6 {
		goto g
	}
	g = Fn11646(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if T == 6 {
		goto h
	}
	C = g
	D = g
i:
	E = Fn11646(m, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	h = C
	b = D
	c = E
	i = E
j:
	if i == h {
		v = w
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(h)+12))
	k = *(*int32)(unsafe.Add(a, uint32(i)+12))
	W = base.B2i32(uint32(j) < uint32(k))
	if uint32(j) < uint32(k) {
		goto k
	}
	r = k
l:
	if r == 0 {
		goto b
	}
	F = 16
	s = i + F
	G = r
	t = h + F
m:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[57]))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[57]))))
	if H == I {
		goto n
	}
	v = H - I
e:
	if b == 0 {
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Z&64 != 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	K = aa - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		goto c
	}
	Fn9438(m, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
c:
	if c == 0 {
		goto d
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ac&64 != 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	L = ad - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto d
	}
	Fn9438(m, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
d:
	return v
h:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = g
	b = g
	c = w
	i = V
	goto j
g:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if O != 6 {
		C = d
		D = 0
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l == d {
		goto o
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l)+12))
	P = base.B2i32(uint32(e) < uint32(f))
	if uint32(e) < uint32(f) {
		goto p
	}
	n = f
q:
	if n == 0 {
		goto f
	}
	x = 16
	o = l + x
	y = n
	p = d + x
r:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[57]))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[57]))))
	if z == A {
		goto s
	}
	return z - A
o:
	return 0
f:
	return base.B2i32(uint32(f) < uint32(e)) - P
p:
	n = e
	goto q
s:
	q = 1
	B = y - q
	if B != 0 {
		o = o + q
		y = B
		p = p + q
		goto r
	}
	goto f
a:
	return 0
b:
	v = base.B2i32(uint32(k) < uint32(j)) - W
	goto e
k:
	r = j
	goto l
n:
	u = 1
	J = G - u
	if J != 0 {
		s = s + u
		G = J
		t = t + u
		goto m
	}
	goto b
	goto b
}
func Fn11703(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, j, b, k, l, o, B, p, C, D, E, F, q, d, r int32
	var n, s, h, G, H, i, t, u, e, f, I, J, v, K, L, w int32
	var N, O, x, P, Q, y, z, R, A, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c != 0 {
		goto b
	}
c:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if S&64 == 0 {
		goto d
	}
e:
	return l0
b:
	g = l0 + 16
	j = g + c
	b = 0
	k = c
f:
	l = g + b
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[57]))))
	if o != B {
		goto g
	}
	A = b + 1
	if uint32(g+A) < uint32(j) {
		b = A
		k = k + 3
		goto f
	}
	goto c
g:
	p = c&-8 + 24
	if l1 != 0 {
		goto h
	}
	E = Fn9485(m, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto i
	}
	q = 22
	d = E
j:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	r = d + 16
	if b != 0 {
		goto k
	}
l:
	if uint32(j) <= uint32(l) {
		goto a
	}
	n = d + b
	if (c-b)&3 != 0 {
		goto m
	}
	t = l
	u = n + 16
n:
	if 4294967292 < uint32(b-c) {
		goto a
	}
	e = u
	f = t
o:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[57]))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(J)
	v = 1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f+v))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[57]))))
	*(*uint8)(unsafe.Add(a, uint32(e+v))) = uint8(L)
	w = 2
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f+w))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[57]))))
	*(*uint8)(unsafe.Add(a, uint32(e+w))) = uint8(O)
	x = 3
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f+x))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[57]))))
	*(*uint8)(unsafe.Add(a, uint32(e+x))) = uint8(Q)
	y = 4
	z = f + y
	if z != j {
		e = e + y
		f = z
		goto o
	}
a:
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(r+c))) = uint8(R)
	return d
h:
	C = Fn9436(m, p)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		q = 150
		d = C
		goto j
	}
i:
	return 0
k:
	base.MemoryCopy(m, r, g, b)
	goto l
m:
	s = g + b
	h = 0
p:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h+s))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[57]))))
	*(*uint8)(unsafe.Add(a, uint32(h+n+16))) = uint8(H)
	i = h + 1
	if k&3 != i {
		h = i
		goto p
	}
	t = i + s
	u = i + n + 16
	goto n
d:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = T + 1
	goto e
}
func Fn12188(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var r, F, e, s, a, c, f, d, g, G, H, t, u, v, I, J int32
	var K, w, x, y, j, k, L, l, N, O, P, z, h, i, A, n int32
	var o, p, B, q, C, D, E int32
	r = *(*int32)(unsafe.Add(b, uint32(l4)))
	if r < 2 {
		o = l1
		p = l3
		goto d
	}
	F = *(*int32)(unsafe.Add(b, uint32(l2)))
	e = l1 + F
	s = l3 + r&-2
	a = l1
	c = l3
e:
	f = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	g = f | d<<8
	if uint32(g) <= 127 {
		goto f
	}
	if uint32(d) <= 7 {
		goto g
	}
	if d&248 != 216 {
		goto h
	}
	w = -2
	if d&220 != 216 {
		q = w
		goto b
	}
	if s-c < 4 {
		o = a
		p = c
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(c)+3)))
	if x&252 != 220 {
		q = w
		goto b
	}
	if e-a < 4 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	j = 63
	k = 128
	L = y&j | k
	*(*uint8)(unsafe.Add(b, uint32(a)+3)) = uint8(L)
	l = y | x<<8 + g<<10 - 56613888
	N = int32(uint32(l)>>18) | 240
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(N)
	O = int32(uint32(l)>>6)&j | k
	*(*uint8)(unsafe.Add(b, uint32(a)+2)) = uint8(O)
	P = int32(uint32(l)>>12)&j | k
	*(*uint8)(unsafe.Add(b, uint32(a)+1)) = uint8(P)
	z = 4
	h = z
	i = z
c:
	A = i + a
	n = c + h
	if uint32(n) < uint32(s) {
		a = A
		c = n
		goto e
	}
	o = A
	p = n
d:
	B = o - l1
	C = B
	D = p
	E = B
i:
	*(*int32)(unsafe.Add(b, uint32(l2))) = C
	*(*int32)(unsafe.Add(b, uint32(l4))) = D - l3
	return E
b:
	C = a - l1
	D = c
	E = q
	goto i
a:
	q = -3
	goto b
f:
	if uint32(e) <= uint32(a) {
		goto a
	}
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(f)
	h = 2
	i = 1
	goto c
g:
	if e-a < 2 {
		goto a
	}
	G = f&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(a)+1)) = uint8(G)
	H = int32(uint32(g)>>6) | 192
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(H)
	t = 2
	h = t
	i = t
	goto c
h:
	if e-a < 3 {
		goto a
	}
	u = 63
	v = 128
	I = f&u | v
	*(*uint8)(unsafe.Add(b, uint32(a)+2)) = uint8(I)
	J = int32(uint32(d)>>4) | 224
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(J)
	K = int32(uint32(g)>>6)&u | v
	*(*uint8)(unsafe.Add(b, uint32(a)+1)) = uint8(K)
	h = 2
	i = 3
	goto c
}
func Fn12190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var r, F, e, s, a, c, f, d, g, G, H, t, u, v, I, J int32
	var K, w, x, y, j, k, L, l, N, O, P, z, h, i, A, n int32
	var o, p, B, q, C, D, E int32
	r = *(*int32)(unsafe.Add(b, uint32(l4)))
	if r < 2 {
		o = l1
		p = l3
		goto d
	}
	F = *(*int32)(unsafe.Add(b, uint32(l2)))
	e = l1 + F
	s = l3 + r&-2
	a = l1
	c = l3
e:
	f = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	g = f | d<<8
	if uint32(g) <= 127 {
		goto f
	}
	if uint32(d) <= 7 {
		goto g
	}
	if d&248 != 216 {
		goto h
	}
	w = -2
	if d&220 != 216 {
		q = w
		goto b
	}
	if s-c < 4 {
		o = a
		p = c
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	if x&252 != 220 {
		q = w
		goto b
	}
	if e-a < 4 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(c)+3)))
	j = 63
	k = 128
	L = y&j | k
	*(*uint8)(unsafe.Add(b, uint32(a)+3)) = uint8(L)
	l = y | x<<8 + g<<10 - 56613888
	N = int32(uint32(l)>>18) | 240
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(N)
	O = int32(uint32(l)>>6)&j | k
	*(*uint8)(unsafe.Add(b, uint32(a)+2)) = uint8(O)
	P = int32(uint32(l)>>12)&j | k
	*(*uint8)(unsafe.Add(b, uint32(a)+1)) = uint8(P)
	z = 4
	h = z
	i = z
c:
	A = i + a
	n = c + h
	if uint32(n) < uint32(s) {
		a = A
		c = n
		goto e
	}
	o = A
	p = n
d:
	B = o - l1
	C = B
	D = p
	E = B
i:
	*(*int32)(unsafe.Add(b, uint32(l2))) = C
	*(*int32)(unsafe.Add(b, uint32(l4))) = D - l3
	return E
b:
	C = a - l1
	D = c
	E = q
	goto i
a:
	q = -3
	goto b
f:
	if uint32(e) <= uint32(a) {
		goto a
	}
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(f)
	h = 2
	i = 1
	goto c
g:
	if e-a < 2 {
		goto a
	}
	G = f&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(a)+1)) = uint8(G)
	H = int32(uint32(g)>>6) | 192
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(H)
	t = 2
	h = t
	i = t
	goto c
h:
	if e-a < 3 {
		goto a
	}
	u = 63
	v = 128
	I = f&u | v
	*(*uint8)(unsafe.Add(b, uint32(a)+2)) = uint8(I)
	J = int32(uint32(d)>>4) | 224
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(J)
	K = int32(uint32(g)>>6)&u | v
	*(*uint8)(unsafe.Add(b, uint32(a)+1)) = uint8(K)
	h = 2
	i = 3
	goto c
}
func Fn12295(m *base.Module, l0 int32) {
	a := m.M
	var s, e, f, C, D, t, E, F, G, H, b, I, J, K, g, u int32
	var v, w, L, x, N, O, k, l, P, n, h, y, i, o, d, Q int32
	var p, q, z, A, r, R, B, S, c, j, T, U, V, W int32
	_, _ = G, Q
	s = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if s <= 0 {
		goto f
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if I != 0 {
		goto g
	}
	Fn12291(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
d:
	if b == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if O == 0 {
		goto a
	}
	k = 0
	if l0 == k {
		c = k
		goto b
	}
	if b == 0 {
		c = k
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l != 0 {
		goto h
	}
	r = 0
i:
	if uint32(r) < uint32(l) {
		goto j
	}
e:
	c = 0
b:
	if c == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	T = *(*int32)(unsafe.Add(a, uint32(j)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = T
	U = *(*int32)(unsafe.Add(a, uint32(j)+36))
	V = *(*int32)(unsafe.Add(a, uint32(j)+16))
	W = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U + V - W
a:
	return
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	f = *(*int32)(unsafe.Add(a, uint32(e)+16))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if C != 60 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if D != 47 {
		goto a
	}
	t = 2
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = f + t
	E = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = E + t
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if F != 0 {
		goto a
	}
	G = Fn12331(m, l0)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		return
	}
c:
	return
g:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	Fn12299(m, l0, J+s<<4-16)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if g <= 0 {
		goto d
	}
	u = 1
	v = g - u
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if g != u {
		goto k
	}
	x = 0
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = x
	*(*int32)(unsafe.Add(a, uint32(w+v<<2))) = 0
	goto d
k:
	L = *(*int32)(unsafe.Add(a, uint32(w+g<<2-8)))
	x = L
	goto l
h:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	n = l
	h = 1
m:
	y = 1
	i = int32(uint32(n-h)>>(uint(y)%32)) + h
	o = i - y
	d = *(*int32)(unsafe.Add(a, uint32(P+o*20)))
	Q = base.B2i32(uint32(d) < uint32(b))
	if b == d {
		goto n
	}
	if uint32(d) < uint32(b) {
		goto o
	}
	p = h
p:
	if uint32(b) < uint32(d) {
		goto q
	}
	q = n
r:
	if uint32(p) <= uint32(q) {
		n = q
		h = p
		goto m
	}
n:
	if uint32(d) < uint32(b) {
		goto s
	}
	z = o
t:
	if i != 0 {
		goto u
	}
	A = 0
v:
	r = A
	goto i
o:
	p = i + 1
	goto p
q:
	q = o
	goto r
s:
	z = i
	goto t
u:
	A = z
	goto v
j:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	B = R + r*20
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if S == b {
		c = B
		goto b
	}
	goto e
	goto e
}
func Fn12316(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var l, d, n, o, p, D, q, r, E, F, s, G, H, I, J, K int32
	var c, L, N, O, P, g, h, e, Q, R, t, a, S, u, i, T int32
	var U, V, v, j, w, f, x, y, z, W, A, B, X, Y, C, Z int32
	var aa, k int32
	_ = I
	if l0 == 0 {
		goto d
	}
	if l1 == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if 0 < l {
		goto i
	}
j:
	G = Fn12245(m, l0, l1)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G < 0 {
		goto e
	}
	I = Fn12302(m, l0)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	K = m.G0
	c = K - 16
	m.G0 = c
	if l0 != 0 {
		goto k
	}
	j = 0
l:
	m.G0 = c + 16
	w = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if w <= 0 {
		k = j
		goto f
	}
	f = w
m:
	x = 1
	y = f - x
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = y
	z = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if f != x {
		goto n
	}
	A = 0
o:
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = A
	B = z + y<<2
	X = *(*int32)(unsafe.Add(b, uint32(B)))
	*(*int32)(unsafe.Add(b, uint32(B))) = 0
	Fn12343(m, X)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if 0 < C {
		f = C
		goto m
	}
	k = j
f:
	return k
e:
	Fn12343(m, l1)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	k = 0
	goto f
d:
	Fn12329(m, l0, 115, 0)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	goto e
i:
	d = l
p:
	n = 1
	o = d - n
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = o
	p = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if d != n {
		goto q
	}
	q = 0
r:
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = q
	r = p + o<<2
	E = *(*int32)(unsafe.Add(b, uint32(r)))
	*(*int32)(unsafe.Add(b, uint32(r))) = 0
	Fn12343(m, E)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if 0 < s {
		d = s
		goto p
	}
	goto j
q:
	D = *(*int32)(unsafe.Add(b, uint32(p+d<<2-8)))
	q = D
	goto r
b:
	return 0
k:
	L = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if L == 0 {
		goto s
	}
t:
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	v = Q
u:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 0
	j = v
	goto l
g:
	R = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	if R == 0 {
		goto v
	}
w:
	U = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	Fn12417(m, U)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	v = 0
	goto u
s:
	N = *(*int32)(unsafe.Add(b, uint32(l0)+288))
	if N == 0 {
		goto x
	}
y:
	P = *(*int32)(unsafe.Add(b, uint32(l0)+396))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+388))
	if P != 3 {
		e = 0
		goto c
	}
	h = 1
	if uint32(g-h) < 2 {
		e = h
		goto c
	}
	if uint32(g-115) < 2 {
		e = h
		goto c
	}
	e = base.B2i32(uint32(g-1500) < 100)
c:
	if e != 0 {
		goto g
	}
	goto t
x:
	O = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if O == 0 {
		goto g
	}
	goto y
v:
	switch int32(0) {
	case 0:
		goto z
	case 1, 2, 9, 10, 11, 12, 13, 14, 15, 16, 21, 25, 26, 27, 28, 29, 30, 34, 39, 40, 41, 44, 46, 52, 57, 62, 64, 65, 67, 71, 75, 76, 86, 89, 90, 92, 93, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 110, 111, 112:
		goto A
	case 3:
		goto B
	case 4:
		goto C
	case 5:
		t = 8782231
		goto D
	case 6:
		goto E
	case 7:
		goto F
	case 8:
		goto G
	case 17:
		goto H
	case 18:
		goto I
	case 19:
		goto J
	case 20:
		goto K
	case 22:
		goto L
	case 23:
		goto M
	case 24:
		goto N
	case 31:
		goto O
	case 32:
		goto P
	case 33:
		goto Q
	case 35, 36:
		goto R
	case 37:
		goto S
	case 38:
		goto T
	case 42:
		goto U
	case 43:
		goto V
	case 45:
		goto W
	case 47:
		goto X
	case 48:
		goto Y
	case 49:
		goto Z
	case 50:
		goto aa
	case 51:
		goto ab
	case 53:
		goto ac
	case 54:
		goto ad
	case 55:
		goto ae
	case 56:
		goto af
	case 58:
		goto ag
	case 59:
		goto ah
	case 60:
		goto ai
	case 61:
		goto aj
	case 63:
		goto ak
	case 66:
		goto al
	case 68:
		goto am
	case 69:
		goto an
	case 70:
		goto ao
	case 72:
		goto ap
	case 73:
		goto aq
	case 74:
		goto ar
	case 77:
		goto as
	case 78:
		goto at
	case 79:
		goto au
	case 80:
		goto av
	case 81:
		goto aw
	case 82:
		goto ax
	case 83:
		goto ay
	case 84:
		goto az
	case 85:
		goto aA
	case 87:
		goto aB
	case 88:
		goto aC
	case 91:
		goto aD
	case 94:
		goto aE
	case 95:
		goto aF
	case 109:
		goto aG
	case 113:
		goto aH
	case 114:
		goto h
	case 115:
		goto aI
	case 116:
		goto aJ
	case 117:
		goto aK
	default:
	}
	switch int32(-1499) {
	case 0:
		goto aL
	case 1:
		goto aM
	case 2:
		goto aN
	case 3:
		goto aO
	case 4:
		goto aP
	case 5:
		goto aQ
	case 6:
		goto aR
	case 7:
		goto aS
	case 8:
		goto aT
	case 9:
		goto aU
	case 10:
		goto aV
	case 11:
		goto aW
	case 12:
		goto aX
	case 13:
		goto aY
	case 14:
		goto aZ
	case 15:
		goto h
	case 16:
		goto a0
	case 17:
		goto a1
	case 18:
		goto a2
	case 19:
		goto a3
	case 20:
		goto a4
	case 21:
		goto a5
	case 22:
		goto a6
	case 23:
		goto a7
	case 24:
		goto a8
	case 25:
		goto a9
	case 26:
		goto ba
	case 27:
		goto bb
	case 28:
		goto bc
	case 29:
		goto bd
	case 30:
		goto be
	case 31:
		goto bf
	case 32:
		goto bg
	case 33:
		goto bh
	case 34:
		goto bi
	case 35:
		goto bj
	case 36:
		goto bk
	case 37:
		goto bl
	case 38:
		goto bm
	case 39:
		goto bn
	case 40:
		goto bo
	case 41:
		goto bp
	case 42:
		goto bq
	case 43:
		goto br
	case 44:
		goto bs
	case 45:
		goto bt
	case 46:
		goto bu
	case 47:
		goto bv
	case 48:
		goto bw
	case 49:
		goto bx
	case 50:
		goto by
	case 51:
		goto bz
	case 52:
		goto bA
	case 53:
		goto bB
	case 54:
		goto bC
	case 55:
		goto bD
	case 56:
		goto bE
	case 57:
		goto bF
	default:
	}
A:
	t = 8847984
D:
	a = t
a:
	S = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 8589549
	*(*int32)(unsafe.Add(b, uint32(c))) = a
	if S != 0 {
		goto bG
	}
	u = 1
bH:
	i = 0
	Fn12326(m, l0, u, 1, 3, 8589549, i, i, i, 9312218, c)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	goto w
bF:
	a = 8704451
	goto a
bE:
	a = 8403380
	goto a
bD:
	a = 8796871
	goto a
bC:
	a = 8796945
	goto a
bB:
	a = 8719826
	goto a
bA:
	a = 8913087
	goto a
bz:
	a = 8907313
	goto a
by:
	a = 8484498
	goto a
bx:
	a = 8590991
	goto a
bw:
	a = 8710124
	goto a
bv:
	a = 8436728
	goto a
bu:
	a = 8591069
	goto a
bt:
	a = 8590796
	goto a
bs:
	a = 8589328
	goto a
br:
	a = 8392755
	goto a
bq:
	a = 8721439
	goto a
bp:
	a = 8437914
	goto a
bo:
	a = 8511675
	goto a
bn:
	a = 8722333
	goto a
bm:
	a = 8698073
	goto a
bl:
	a = 8843456
	goto a
bk:
	a = 8816206
	goto a
bj:
	a = 8897885
	goto a
bi:
	a = 8510638
	goto a
bh:
	a = 8659806
	goto a
bg:
	a = 8902004
	goto a
bf:
	a = 8391051
	goto a
be:
	a = 8396211
	goto a
bd:
	a = 8903988
	goto a
bc:
	a = 8872648
	goto a
bb:
	a = 8874390
	goto a
ba:
	a = 8838796
	goto a
a9:
	a = 8588863
	goto a
a8:
	a = 8395825
	goto a
a7:
	a = 8872672
	goto a
a6:
	a = 8698000
	goto a
a5:
	a = 8750773
	goto a
a4:
	a = 8736022
	goto a
a3:
	a = 8533634
	goto a
a2:
	a = 8547728
	goto a
a1:
	a = 8396337
	goto a
a0:
	a = 8588482
	goto a
aZ:
	a = 8711800
	goto a
aY:
	a = 8510551
	goto a
aX:
	a = 8843851
	goto a
aW:
	a = 8510759
	goto a
aV:
	a = 8501018
	goto a
aU:
	a = 8590169
	goto a
aT:
	a = 8934476
	goto a
aS:
	a = 8543642
	goto a
aR:
	a = 8927668
	goto a
aQ:
	a = 8394596
	goto a
aP:
	a = 8848283
	goto a
aO:
	a = 8582861
	goto a
aN:
	a = 8838233
	goto a
aM:
	a = 8929579
	goto a
aL:
	a = 8592251
	goto a
G:
	a = 8601802
	goto a
O:
	a = 8762507
	goto a
aJ:
	a = 8392786
	goto a
aI:
	a = 8551947
	goto a
h:
	a = 8464191
	goto a
aH:
	a = 8934763
	goto a
av:
	a = 8762168
	goto a
aG:
	a = 8750872
	goto a
aF:
	a = 8669475
	goto a
aA:
	a = 8720911
	goto a
az:
	a = 8935852
	goto a
C:
	a = 8464673
	goto a
B:
	a = 8391071
	goto a
as:
	a = 9265304
	goto a
at:
	a = 8826196
	goto a
P:
	a = 9286225
	goto a
Q:
	a = 9271275
	goto a
ar:
	a = 9268582
	goto a
aq:
	a = 8880471
	goto a
ai:
	a = 8907543
	goto a
L:
	a = 9268599
	goto a
aw:
	a = 8817123
	goto a
af:
	a = 8907029
	goto a
ae:
	a = 8917191
	goto a
ag:
	a = 8915280
	goto a
aE:
	a = 8906663
	goto a
ah:
	a = 8481132
	goto a
aK:
	a = 8481272
	goto a
ax:
	a = 8906954
	goto a
ap:
	a = 9268569
	goto a
K:
	a = 8481211
	goto a
ad:
	a = 8907108
	goto a
ac:
	a = 8907146
	goto a
am:
	a = 8906991
	goto a
ab:
	a = 8907068
	goto a
aa:
	a = 8660290
	goto a
al:
	a = 8660250
	goto a
Z:
	a = 8660208
	goto a
aD:
	a = 8895295
	goto a
ay:
	a = 8917005
	goto a
Y:
	a = 8660751
	goto a
X:
	a = 8806536
	goto a
ak:
	a = 8826742
	goto a
W:
	a = 8825374
	goto a
au:
	a = 9235406
	goto a
ao:
	a = 8753033
	goto a
an:
	a = 8753184
	goto a
aj:
	a = 8460261
	goto a
V:
	a = 8907211
	goto a
U:
	a = 8907181
	goto a
S:
	a = 8538880
	goto a
T:
	a = 8907287
	goto a
aB:
	a = 8481169
	goto a
R:
	a = 8907258
	goto a
aC:
	a = 8626288
	goto a
N:
	a = 9268624
	goto a
M:
	a = 8825789
	goto a
J:
	a = 8745530
	goto a
I:
	a = 8745492
	goto a
H:
	a = 8464618
	goto a
z:
	a = 8590594
	goto a
F:
	a = 8783238
	goto a
E:
	a = 8782266
	goto a
bG:
	u = 5
	goto bH
n:
	W = *(*int32)(unsafe.Add(b, uint32(z+f<<2-8)))
	A = W
	goto o
}
func Fn12317(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, v, w, j, x, y, k, c, l, z, n, o, A, B, C, d int32
	var D, E, F, G, p, H, q, r, e, I, s, J, f, g, h, K int32
	var L, t, u, N, O, i, P, Q, R, S int32
	b = Fn12356(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if b == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if w != 0 {
		goto h
	}
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l1 & c
	l = int32(uint32(l1) >> (uint(c) % 32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l & c
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = int32(uint32(l1)>>7) & c
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = int32(uint32(l1)>>4) & c
	z = *(*int32)(unsafe.Add(a, uint32(b)+360))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = z&8087648 | l1&133921791
	n = 8
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l&6 | int32(uint32(l1)>>24)&n
	o = l1 ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = int32(uint32(o)>>12) & c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = int32(uint32(o)>>(uint(n)%32)) & c
i:
	if l0 == 0 {
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if A != 45 {
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if B != 0 {
		goto b
	}
	if b != 0 {
		goto j
	}
	t = 0
k:
	u = t
l:
	i = u
m:
	if i == 0 {
		goto n
	}
	Q = Fn12316(m, b, i)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn12355(m, b)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		return Q
	}
a:
	return 0
g:
	return 0
h:
	if b == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 1
	j = l1 & 256
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = base.B2i32(int32(uint32(j)>>8) == 0)
	x = *(*int32)(unsafe.Add(a, uint32(b)+360))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = x&6889572 | l1&74000869
	if j != 0 {
		goto p
	}
q:
	if l1&524288 == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if k == 0 {
		goto c
	}
	Fn12155(m, k, 0)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = 0
o:
	goto i
p:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(y)+72)) = 8811
	goto q
b:
	N = Fn12344(m, b, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	i = N
	goto m
j:
	C = *(*int32)(unsafe.Add(a, uint32(b)+360))
	d = Fn12593(m, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	E = Fn12588(m, d, 0, int32(uint32(C)>>21)&8)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto r
	}
	p = Fn12347(m, d, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if p != 0 {
		goto s
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = -1
	q = 2
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(b)+496))
	if r != 0 {
		goto t
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	I = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if I != -554844497 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+124))
	if s == 0 {
		goto e
	}
	f = 0
	g = s
	h = 4
f:
	K = *(*int32)(unsafe.Add(a, uint32(h+b)))
	Fn12202(m, g, f, K, 1, b+384)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	u = 0
	goto l
s:
	t = p
	goto k
r:
	Fn12594(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto d
t:
	f = 0
	g = r
	h = 500
	goto f
e:
	J = *(*int32)(unsafe.Add(a, uint32(e)+88))
	f = J
	g = 0
	h = 4
	goto f
n:
	Fn12355(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return 0
}
func Fn12348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, j, b, A, B, f, C, k, D, l, E, n, F, G, H, o int32
	var I, J, K, L, c, N, p, q, O, P, Q, d, r, R, s, t int32
	var h, S, u, T, v, w, x, y, z, U, V, i int32
	var g int64
	_ = G
	e = 0
	if l0 == e {
		i = e
		goto c
	}
	if l1 == 0 {
		i = e
		goto c
	}
	if l3&6 == 2 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, _consts[77]))
	c = m.T0[L].(func(*base.Module, int32) int32)(m, 36)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
g:
	d = 0
b:
	if d != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = -1
	s = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+496))
	if t != 0 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(h)+108))
	if S == -554844497 {
		goto k
	}
d:
	T = *(*int32)(unsafe.Add(a, uint32(h)+88))
	v = 0
	w = T
l:
	x = v
	y = w
	z = 4
m:
	U = *(*int32)(unsafe.Add(a, uint32(l0+z)))
	Fn12202(m, x, y, U, 1, l0+384)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	return 0
c:
	return i
n:
	i = r
	goto c
e:
	j = 0
	b = Fn12593(m, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if b == 0 {
		d = j
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[77]))
	f = m.T0[B].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if f == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(f))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8840
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8841
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	d = b
	goto b
a:
	return 0
o:
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if k != 0 {
		goto p
	}
q:
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l != 0 {
		goto r
	}
s:
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n != 0 {
		goto t
	}
u:
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if o != 0 {
		goto v
	}
w:
	J = *(*int32)(unsafe.Add(a, _consts[7]))
	m.T0[J].(func(*base.Module, int32))(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = 0
	goto b
p:
	Fn12135(m, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto q
r:
	Fn12184(m, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto s
t:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	G = m.T0[n].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto u
v:
	Fn12135(m, o)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto w
f:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(c))) = g
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = -1
	p = 1
	q = Fn12133(m, l1, l2, int32(uint32(l3)>>(uint(p)%32))&p)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	if q != 0 {
		d = c
		goto b
	}
	P = *(*int32)(unsafe.Add(a, _consts[7]))
	m.T0[P].(func(*base.Module, int32))(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto g
h:
	r = Fn12347(m, d, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if r != 0 {
		goto n
	}
	goto i
j:
	x = t
	y = e
	z = 500
	goto m
k:
	u = *(*int32)(unsafe.Add(a, uint32(h)+124))
	if u != 0 {
		v = u
		w = e
		goto l
	}
	goto d
	goto d
}
func Fn12753(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, J, b, u, K, L, f, N, v, O, h, P, i, w, o, p int32
	var x, Q, y, j, z, A, k, R, S, T, U, V, W, X, B, q int32
	var r, C, Y, D, l, E, Z, e, n, s, t, F, aa, G, g, ab int32
	var ac, ad, ae, af, ag, ah, ai, H, aj, ak, al, am, an, I, ao, ap int32
	var aq, d int32
	c = 0
	J = m.G0
	b = J - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	if l0 == c {
		d = c
		goto b
	}
	if l1 == 0 {
		d = c
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if u == 0 {
		d = c
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if K != 0 {
		d = c
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if L != 1 {
		d = c
		goto b
	}
	f = Fn12400(m, l1, b+12)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if f == 0 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i == 0 {
		goto k
	}
	B = 8527451
	if i == B {
		goto l
	}
	if i == 0 {
		goto m
	}
	q = i
	r = B
n:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if C != Y {
		goto o
	}
	D = 1
	if C != 0 {
		q = q + D
		r = r + D
		goto n
	}
	l = 1
e:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if l != 0 {
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ag = Fn12453(m, E, af, b+8)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag < 0 {
		goto q
	}
h:
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if H == 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ak = *(*int32)(unsafe.Add(a, uint32(H)+8))
	al = Fn12469(m, aj, f, ak, b+4)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if 0 <= al {
		goto c
	}
	Fn12732(m, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if I == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, _consts[7]))
	m.T0[ao].(func(*base.Module, int32))(m, I)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
f:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = aq
b:
	m.G0 = b + 16
	return d
a:
	return 0
j:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if v != 0 {
		goto r
	}
	h = 0
	Fn12202(m, h, h, h, 1, h)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	d = c
	goto b
r:
	Fn12324(m, v)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto s
k:
	w = 8527451
	if l1 == w {
		goto t
	}
	if l1 == 0 {
		goto u
	}
	o = l1
	p = w
v:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if x != Q {
		goto w
	}
	y = 1
	if x != 0 {
		o = o + y
		p = p + y
		goto v
	}
	j = 1
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j != 0 {
		goto x
	}
	V = Fn12469(m, z, l1, 0, b+4)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if 0 <= V {
		goto f
	}
	Fn12732(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto f
t:
	j = 1
	goto g
u:
	j = 0
	goto g
w:
	j = 0
	goto g
x:
	A = z + 48
y:
	k = *(*int32)(unsafe.Add(a, uint32(A)))
	if k == 0 {
		d = c
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if R != 0 {
		A = k
		goto y
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)+8))
	T = Fn12752(m, l0, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	d = T
	goto b
l:
	l = 1
	goto e
m:
	l = 0
	goto e
o:
	l = 0
	goto e
p:
	Z = *(*int32)(unsafe.Add(a, uint32(E)+48))
	e = Z
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	if e == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if n == 0 {
		goto i
	}
	if n == f {
		goto A
	}
	if n == 0 {
		goto B
	}
	if f == 0 {
		goto C
	}
	s = n
	t = f
D:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if F != aa {
		goto E
	}
	G = 1
	if F != 0 {
		s = s + G
		t = t + G
		goto D
	}
	g = 1
d:
	if g == 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ac = Fn12752(m, l0, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	goto c
i:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	e = ae
	goto z
A:
	g = 1
	goto d
B:
	g = 0
	goto d
C:
	g = 0
	goto d
E:
	g = 0
	goto d
q:
	Fn12732(m, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn12931(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var Q, b, R, S, T, U, V, o, W, v, X, w, f, Y, Z, aa int32
	var g, ab, x, h, i, ac, y, z, p, A, q, B, C, j, r, d int32
	var ad, k, ae, af, D, ag, ah, e, ai, aj, ak, al, am, an, E, ao int32
	var ap, aq, F, G, ar, as, at, s, l, H, au, av, aw, ax, I, ay int32
	var J, t, az, aA, aB, aC, aD, K, aE, aF, aG, L, aH, aI, aJ, N int32
	var aK, aL, aM, u, n, aN, aO, aP, aQ, aR, aS, O, aT, P, c int32
	Q = m.G0
	b = Q - 16
	m.G0 = b
	if l0 == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if R != 0 {
		goto f
	}
	S = Fn12622(m, 9297755)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn12636(m, S, 8434297)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	o = Fn12636(m, U, 9343065)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	v = -1
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch X - 1 {
	case 0:
		goto p
	case 1:
		w = 1818
		goto g
	default:
	}
q:
	if o == 0 {
		c = v
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, _consts[7]))
	m.T0[Z].(func(*base.Module, int32))(m, o)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	c = v
b:
	m.G0 = b + 16
	return c
f:
	if l3 == 0 {
		goto r
	}
	g = l3
s:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	x = ab - 9
	if 23 < uint32(x) {
		goto h
	}
	if int32(1)<<(uint(x)%32)&8388627 == 0 {
		goto h
	}
	g = g + 1
	goto s
a:
	return 0
g:
	f = 0
	Fn12930(m, l0, 2, w, f, f, o, 8656966, f, f, f)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto q
p:
	w = 3069
	goto g
i:
	if r != 0 {
		c = r
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	d = Fn12398(m, l3, b+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if k != 0 {
		goto t
	}
	K = 0
	if l1 == K {
		goto u
	}
	if l3 == 0 {
		goto v
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = Fn12625(m, K, aE)
	a = m.M
	if aF != 0 {
		goto w
	}
x:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	aI = Fn12237(m, aH)
	a = m.M
	if aI < 2 {
		goto y
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	N = Fn12230(m, aJ, 9272401)
	a = m.M
	if N == 0 {
		u = 0
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(N)+52))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+44))
	aM = Fn12230(m, aL, l3)
	a = m.M
	u = aM
j:
	n = u
d:
	if n == 0 {
		goto k
	}
	if l5 != 0 {
		goto z
	}
	c = 0
	goto b
r:
	r = -1
	goto i
h:
	h = 1
	i = Fn12257(m, g, -1, h)
	a = m.M
	if i == 0 {
		j = h
		goto c
	}
	if g == i {
		j = h
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ac == 58 {
		goto A
	}
	A = i
B:
	q = A
C:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	C = B - 9
	if 23 < uint32(C) {
		goto l
	}
	if int32(1)<<(uint(C)%32)&8388627 == 0 {
		goto l
	}
	q = q + 1
	goto C
c:
	r = j
	goto i
A:
	y = 1
	z = i + y
	p = Fn12257(m, z, -1, y)
	a = m.M
	if p == 0 {
		j = h
		goto c
	}
	if z == p {
		j = h
		goto c
	}
	A = p
	goto B
l:
	j = base.B2i32(B&255 != 0)
	goto c
z:
	aR = Fn12622(m, l3)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	O = Fn13092(m, aR, 0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = O
	if O != 0 {
		goto D
	}
	P = -1
E:
	c = P
	goto b
k:
	c = 1
	goto b
m:
	aP = *(*int32)(unsafe.Add(a, _consts[7]))
	m.T0[aP].(func(*base.Module, int32))(m, d)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto k
F:
	aN = *(*int32)(unsafe.Add(a, _consts[7]))
	m.T0[aN].(func(*base.Module, int32))(m, k)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto m
t:
	if l0 != 0 {
		goto G
	}
	if l2 == 0 {
		goto F
	}
	D = Fn12479(m, l2, k)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if D == 0 {
		goto H
	}
	ah = *(*int32)(unsafe.Add(a, uint32(D)+8))
	e = ah
I:
	if e != 0 {
		goto J
	}
H:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aj = *(*int32)(unsafe.Add(a, _consts[7]))
	m.T0[aj].(func(*base.Module, int32))(m, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto m
J:
	if l1 == 0 {
		goto K
	}
	if d == 0 {
		goto L
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = Fn12625(m, e, al)
	a = m.M
	if am != 0 {
		goto M
	}
N:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	ap = Fn12237(m, ao)
	a = m.M
	if ap < 2 {
		goto O
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if e != 0 {
		goto P
	}
	F = 9272401
Q:
	G = Fn12230(m, aq, F)
	a = m.M
	if G == 0 {
		s = 0
		goto n
	}
	ar = *(*int32)(unsafe.Add(a, uint32(G)+52))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+44))
	at = Fn12230(m, as, d)
	a = m.M
	s = at
n:
	l = s
e:
	if l == 0 {
		t = 1
		goto o
	}
	H = 0
	if l5 == H {
		t = H
		goto o
	}
	au = Fn12622(m, d)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = Fn12622(m, e)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	I = Fn13092(m, au, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = I
	if I != 0 {
		goto R
	}
	J = -1
S:
	t = J
o:
	az = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aA = *(*int32)(unsafe.Add(a, _consts[7]))
	m.T0[aA].(func(*base.Module, int32))(m, az)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, _consts[7]))
	m.T0[aC].(func(*base.Module, int32))(m, d)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	c = t
	goto b
G:
	ae = Fn12932(m, l0, k)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	e = ae
	goto I
K:
	l = 0
	goto e
L:
	l = 0
	goto e
M:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	E = Fn12230(m, an, d)
	a = m.M
	if E != 0 {
		s = E
		goto n
	}
	goto N
O:
	l = 0
	goto e
P:
	F = e
	goto Q
R:
	J = 0
	goto S
u:
	n = 0
	goto d
v:
	n = 0
	goto d
w:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	L = Fn12230(m, aG, l3)
	a = m.M
	if L != 0 {
		u = L
		goto j
	}
	goto x
y:
	n = 0
	goto d
D:
	P = 0
	goto E
}
func Fn12948(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, c, G, g, H, t, j, k, l, u, v, n, i, o, I int32
	var w, J, K, L, f, x, N, O, P, Q, R, S, T, U, V, W int32
	var y, X, z, Y, p, q, Z, A, aa, ab, ac, ad, ae, af, B, ag int32
	var C, ah, r, s, ai, D, aj, ak, e, d, al, am int32
	var E, F int64
	_, _ = T, ac
	h = m.G0
	b = h + -64
	m.G0 = b
	c = Fn12456(m, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if c == 0 {
		goto h
	}
	g = c
i:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	t = H - 9
	if 23 < uint32(t) {
		goto d
	}
	if int32(1)<<(uint(t)%32)&8388627 == 0 {
		goto d
	}
	g = g + 1
	goto i
b:
	if d != 0 {
		goto j
	}
e:
	m.G0 = b - -64
	return e
a:
	return 0
f:
	if i == 0 {
		goto k
	}
	if i <= 0 {
		e = i
		d = c
		goto b
	}
	ac = Fn13090(m, 23)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	Fn12939(m, h+-4, l0, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+60))
	B = Fn12636(m, af, 9266486)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	C = Fn12636(m, B, 9343065)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = F
	r = 3037
	s = 0
	Fn12946(m, l0, l1, r, 2, s, s, s, C, h+-32)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		e = r
		d = c
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, _consts[7]))
	m.T0[aj].(func(*base.Module, int32))(m, D)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	e = r
	d = c
	goto b
h:
	i = -1
	goto f
d:
	j = 1
	k = Fn12257(m, g, -1, j)
	a = m.M
	if k == 0 {
		n = j
		goto c
	}
	if g == k {
		n = j
		goto c
	}
	l = k
l:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	v = u - 9
	if 23 < uint32(v) {
		goto g
	}
	if int32(1)<<(uint(v)%32)&8388627 == 0 {
		goto g
	}
	l = l + 1
	goto l
c:
	i = n
	goto f
g:
	n = base.B2i32(u&255 != 0)
	goto c
k:
	o = 0
	I = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if I == 2 {
		e = o
		d = c
		goto b
	}
	w = Fn13097(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if w != 0 {
		goto m
	}
	f = c
n:
	x = Fn12549(m, l1, f)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if x < 0 {
		goto o
	}
	if x != 0 {
		e = o
		d = f
		goto b
	}
	T = Fn13090(m, 23)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	Fn12939(m, h+-4, l0, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	y = Fn12636(m, W, 9268509)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	z = Fn12636(m, y, 9343065)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = E
	p = 3037
	q = 0
	Fn12946(m, l0, l1, p, 2, q, q, q, z, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		e = p
		d = f
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, _consts[7]))
	m.T0[aa].(func(*base.Module, int32))(m, A)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	e = p
	d = f
	goto b
m:
	K = *(*int32)(unsafe.Add(a, _consts[7]))
	m.T0[K].(func(*base.Module, int32))(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = w
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = O + 1
	P = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12202(m, P, Q, R, 16, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	e = o
	d = f
	goto b
j:
	al = *(*int32)(unsafe.Add(a, _consts[7]))
	m.T0[al].(func(*base.Module, int32))(m, d)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn13031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, s, t, u, v, f, w, x, j, b, y, z, A, k, l, n int32
	var B, C, D, E, F, g, G, H, I, J, K, L, h, N, O, o int32
	var c, P, Q, R, p, d, S, T, U, V, i, q, W, e int32
	if l3 == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	if r != 1 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+88))
	if 29 < uint32(k) {
		goto c
	}
	if int32(1)<<(uint(k)%32)&543358976 == 0 {
		goto c
	}
	l = 0
	n = Fn13098(m, l3, l2, l, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if 0 <= n {
		goto i
	}
	C = Fn12622(m, 9297755)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn12636(m, C, 8782843)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = Fn12636(m, E, 9343065)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch H - 1 {
	case 0:
		goto j
	case 1:
		p = 1818
		goto d
	default:
	}
k:
	if g == 0 {
		e = -1
		goto b
	}
	T = *(*int32)(unsafe.Add(a, _consts[7]))
	m.T0[T].(func(*base.Module, int32))(m, g)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	return -1
g:
	return -1
b:
	return e
h:
	s = Fn12622(m, 9297755)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = Fn12636(m, s, 8811556)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = Fn12636(m, u, 9343065)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch x - 1 {
	case 0:
		goto l
	case 1:
		j = 1818
		goto e
	default:
	}
m:
	if f == 0 {
		e = -1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[7]))
	m.T0[z].(func(*base.Module, int32))(m, f)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		return -1
	}
a:
	return 0
e:
	b = 0
	Fn12930(m, l0, 2, j, b, b, f, 8784061, b, b, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto m
l:
	j = 3069
	goto e
i:
	if n == 0 {
		e = l
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	if V&64 != 0 {
		goto n
	}
	i = 1824
o:
	q = 0
	Fn12950(m, l0, i, l1, l3, q, l2, q)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	e = i
	goto b
d:
	d = 0
	Fn12930(m, l0, 2, p, d, d, g, 8784061, d, d, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto k
j:
	p = 3069
	goto d
c:
	I = Fn12622(m, 9297755)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn12636(m, I, 9001783)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = Fn12636(m, K, 9343065)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch O - 1 {
	case 0:
		goto p
	case 1:
		o = 1818
		goto f
	default:
	}
q:
	if h == 0 {
		e = -1
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[7]))
	m.T0[Q].(func(*base.Module, int32))(m, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return -1
f:
	c = 0
	Fn12930(m, l0, 2, o, c, c, h, 8784061, c, c, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto q
p:
	o = 3069
	goto f
n:
	i = 1825
	goto o
}
func Fn13077(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, f, A, B, d, C, g, D, b, r, s, E, t, l, F, e int32
	var h, u, G, c, H, I, n, J, v, w, i, x, y, K, L, N int32
	var O, j, o, P, z, Q int32
	var k, p int64
	q = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if f != 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, _consts[77]))
	d = m.T0[B].(func(*base.Module, int32) int32)(m, 36)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	k = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(d))) = k
	b = d
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if r != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = b
	s = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if s != 0 {
		goto i
	}
j:
	t = 0
	l = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if l == t {
		j = q
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if F == 0 {
		j = q
		goto b
	}
	e = t
	h = l
k:
	u = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if u == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[77]))
	c = m.T0[G].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = p
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	if e != 0 {
		goto l
	}
	n = c
m:
	J = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = J
	v = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if v != 0 {
		e = n
		h = v
		goto k
	}
	j = n
b:
	o = j
n:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	if o == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Q
	return z
d:
	A = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	b = f
	goto f
a:
	return 0
e:
	g = 0
	Fn12202(m, g, g, g, 17, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return -1
g:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	goto h
i:
	Fn12722(m, s)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto j
p:
	w = 0
	if e == w {
		o = w
		goto n
	}
	i = e
q:
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	y = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if y != 0 {
		goto r
	}
s:
	N = *(*int32)(unsafe.Add(a, _consts[7]))
	m.T0[N].(func(*base.Module, int32))(m, i)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if x != 0 {
		i = x
		goto q
	}
	j = 0
	goto b
c:
	goto p
l:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	n = e
	goto m
r:
	K = *(*int32)(unsafe.Add(a, _consts[7]))
	m.T0[K].(func(*base.Module, int32))(m, y)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto s
o:
	Fn12927(m, l0, 8492350, 8434252)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return -1
}
func Fn13081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var v, c, j, w, e, f, x, y, z, k, l, g, A, h, n, d int32
	var o, b, B, C, D, E, p, F, G, H, I, J, K, L, N, i int32
	var q, O, P, r, Q, R, s, S, t, u, T int32
	v = m.G0
	c = v - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	j = Fn12622(m, 9006304)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	if 0 < l3 {
		goto c
	}
	t = j
d:
	u = Fn12636(m, t, 9006167)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = u
		m.G0 = c + 16
		return u
	}
a:
	return 0
c:
	e = l2
	f = 0
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = Fn12636(m, x, 9272111)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if l4 == 0 {
		goto f
	}
	D = Fn13072(m, l, 3, c+12, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	p = D
g:
	if p == 0 {
		goto h
	}
	Fn12927(m, l0, 8869504, 8782297)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = Fn12636(m, K, 9137611)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	i = L
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	if f < l3-1 {
		goto j
	}
	q = 9272111
k:
	O = Fn12636(m, i, q)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = O
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if r != 0 {
		goto l
	}
m:
	s = f + 1
	if l3 != s {
		e = e + 4
		f = s
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = S
	goto d
f:
	g = *(*int32)(unsafe.Add(a, uint32(k)))
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if A == 1 {
		goto n
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if d&64 != 0 {
		goto o
	}
	if d&128 != 0 {
		goto p
	}
	if d&256 == 0 {
		goto q
	}
	if d&16777216 != 0 {
		goto r
	}
	if d&33554432 != 0 {
		goto s
	}
	o = 3
t:
	b = o
b:
	B = Fn13072(m, l, b, c+12, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	p = B
	goto g
n:
	h = 1
	n = *(*int32)(unsafe.Add(a, uint32(g)+88))
	switch n - h {
	case 0:
		b = h
		goto b
	case 1:
		goto u
	default:
	}
	if n == 46 {
		b = h
		goto b
	}
	b = 3
	goto b
u:
	b = 2
	goto b
o:
	b = 3
	goto b
p:
	b = 0
	goto b
q:
	b = -1
	goto b
r:
	b = 1
	goto b
s:
	o = 2
	goto t
h:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = Fn12636(m, F, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	i = H
	goto i
j:
	q = 9298032
	goto k
l:
	Q = *(*int32)(unsafe.Add(a, _consts[7]))
	m.T0[Q].(func(*base.Module, int32))(m, r)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto m
}
func Fn13114(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, q, r, s, h, i, d, j, k, t, u, e, H, v, w int32
	var x, l, y, z, A, c, B, C, D, n, o, p, E, I, F, f int32
	var G int32
	b = l1
e:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	q = g - 9
	if int32(1)<<(uint(q)%32)&8388627 != 0 {
		goto f
	}
	r = 0
g:
	if r != 0 {
		goto h
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if s != 0 {
		goto i
	}
	D = b
	n = g
j:
	o = 0
	if n&255 == o {
		f = o
		goto a
	}
	p = D + 1
	E = n
k:
	switch E & 255 {
	case 0:
		f = o
		goto a
	default:
	case 9, 10, 13, 32:
		goto l
	}
	if l2 != 0 {
		goto m
	}
	F = -1
n:
	f = F
a:
	return f
o:
	if l2 != 0 {
		goto p
	}
	G = 1
q:
	return G
f:
	r = base.B2i32(uint32(q) <= 23)
	goto g
h:
	b = b + 1
	goto e
i:
	h = l0
	i = b
	d = s
	j = g
r:
	k = j & 255
	switch k {
	case 0:
		goto o
	default:
	case 9, 10, 13, 32:
		goto s
	}
	l = d & 255
	y = l - 9
	if 23 < uint32(y) {
		goto c
	}
	if int32(1)<<(uint(y)%32)&8388627 == 0 {
		goto c
	}
	if 33 <= uint32(j&255) {
		goto t
	}
	if l2 != 0 {
		goto u
	}
	A = 1
v:
	return A
w:
	D = c
	n = B
	goto j
b:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if C != 0 {
		h = h + 1
		i = c
		d = C
		j = B
		goto r
	}
	goto w
s:
	t = d&255 - 9
	if 23 < uint32(t) {
		goto d
	}
	if int32(1)<<(uint(t)%32)&8388627 == 0 {
		goto d
	}
	u = i
x:
	e = u + 1
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	v = H - 9
	if 23 < uint32(v) {
		c = e
		goto b
	}
	if int32(1)<<(uint(v)%32)&8388627 != 0 {
		u = e
		goto x
	}
	c = e
	goto b
d:
	if uint32(d&255) <= 31 {
		goto y
	}
	if l2 != 0 {
		goto z
	}
	x = 1
A:
	return x
y:
	if l2 != 0 {
		goto B
	}
	w = -1
C:
	return w
B:
	w = 1
	goto C
z:
	x = -1
	goto A
c:
	if uint32(l) < uint32(k) {
		goto D
	}
	if l != k {
		f = 1
		goto a
	}
	c = i + 1
	goto b
t:
	if l2 != 0 {
		goto E
	}
	z = -1
F:
	return z
E:
	z = 1
	goto F
u:
	A = -1
	goto v
D:
	return -1
l:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	p = p + 1
	E = I
	goto k
m:
	F = 1
	goto n
p:
	G = -1
	goto q
}
func Fn13133(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, F, e, b, G, H, n, I, J, h, K, i, j, L, o, N int32
	var O, p, P, q, Q, R, r, S, s, f, T, l, U, V, d, W int32
	var X, Y, Z, aa, ab, t, u, v, w, x, y, k, z, A, ac, ad int32
	var ae, af, B, C, D, ag, E, ah, c int32
	_, _, _ = G, W, Z
	g = 0
	F = m.G0
	e = F - 32
	m.G0 = e
	if l0 == g {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	h = J
f:
	if h == 0 {
		f = g
		goto c
	}
	if h == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i = K
h:
	if i == 0 {
		f = g
		goto c
	}
	j = -1
	L = *(*int32)(unsafe.Add(a, uint32(i)+4))
	switch L {
	case 0, 3:
		f = g
		goto c
	case 1:
		goto i
	default:
		c = j
	}
a:
	m.G0 = e + 32
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(e))) = 9348724
	b = 0
	G = Fn12213(m, b, b, b, b, b, 25, 1, 3, b, b, b, b, b, 8580213, e)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		c = -1
		goto a
	}
b:
	return 0
c:
	T = *(*int32)(unsafe.Add(a, _consts[77]))
	l = m.T0[T].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l))) = 68719476736
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Z = Fn12526(m, Y, l)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ab != 0 {
		goto k
	}
	D = f
l:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = Fn12618(m, ag, 9225754)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if E < 0 {
		goto m
	}
	c = E + D
	goto a
e:
	h = 0
	goto f
g:
	i = 0
	goto h
i:
	o = Fn13129(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if o < 0 {
		c = j
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = Fn12618(m, O, 9154849)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if p < 0 {
		c = j
		goto a
	}
	q = o + p
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Q != 0 {
		goto n
	}
	s = q
o:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 3
	f = s
	goto c
n:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = Fn12618(m, R, 9355080)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if r < 0 {
		c = j
		goto a
	}
	s = q + r
	goto o
j:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 9347869
	d = 0
	W = Fn12213(m, d, d, d, V, d, 25, 2, 3, d, d, d, d, d, 8580213, e+16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	c = -1
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if t == 0 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = u
	w = -1
q:
	x = w + 1
	y = *(*int32)(unsafe.Add(a, uint32(v)))
	if y != u {
		v = y
		w = x
		goto q
	}
	k = x
r:
	if k <= 0 {
		goto s
	}
	if k != 1 {
		goto t
	}
	C = 0
u:
	D = f + C
	goto l
p:
	k = -1
	goto r
s:
	c = -1
	goto a
t:
	z = k - 1
	A = z
v:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ae = Fn12618(m, ac, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if ae == -1 {
		c = -1
		goto a
	}
	B = A - 1
	if B != 0 {
		A = B
		goto v
	}
	C = z
	goto u
m:
	c = -1
	goto a
}
func Fn13384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, j, b, k, c, f, d, t, u, v, h, w, l, x, i, n int32
	var o, y, p, z, q, A, B, C, D, E, F, G, r, H, I, J int32
	var K, L, g, e, N, O, P int32
	s = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	j = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if j&456 != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = *(*int32)(unsafe.Add(a, uint32(H)+116))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	K = m.T0[J].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, r+72, l1, l2, r+4)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = base.B2i32(K != 0)
	e = l2
b:
	if l1 == 0 {
		goto d
	}
	if l3 != 0 {
		goto f
	}
	Fn15844(m, l1, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if P == 0 {
		goto g
	}
h:
	return g
e:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+712))
	k = j & 8
	if k != 0 {
		goto i
	}
	c = l2
j:
	f = b + c + 4
	d = Fn15838(m, f, 8987442, 5310)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d == 0 {
		goto k
	}
	l = 8
	x = c<<(uint(l)%32) | int32(uint32(c&65280)>>(uint(l)%32))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(x)
	i = d + 2
	if k != 0 {
		goto l
	}
	if l2 == 0 {
		goto c
	}
	base.MemoryCopy(m, i, l1, l2)
c:
	n = c + i
	o = 8
	y = b<<(uint(o)%32) | int32(uint32(b&65280)>>(uint(o)%32))
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(y)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+708))
	if b != 0 {
		goto m
	}
n:
	Fn15843(m, p, b, 8987442, 5325)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+708)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = *(*int32)(unsafe.Add(a, uint32(A)+116))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	D = m.T0[C].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, q+72, d, f, q+4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto o
	}
	Fn15843(m, d, f, 8987442, 5335)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = 1
	e = c
	goto b
i:
	c = b
	goto j
a:
	return 0
k:
	Fn14959(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn14960(m, 8987442, 5312, 8483348)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 0
	Fn13931(m, l0, 80, 524303, h, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = h
	e = c
	goto b
l:
	if b == 0 {
		goto c
	}
	base.MemoryFill(m, i, int32(0), b)
	goto c
m:
	base.MemoryCopy(m, n+2, p, b)
	goto n
o:
	Fn15843(m, d, f, 8987442, 5331)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = 0
	e = c
	goto b
f:
	Fn15843(m, l1, e, 8987442, 5354)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto d
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+700)) = 0
	goto h
}
func Fn13864(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, c, o, p, f, g, q, r, h, s, d, i, t, u, j, v int32
	var b, k, w, x, y, l, z, n, A, B, C, D, E int32
	var F, G, H, I, J, K, L, N int64
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 2 <= uint32(e) {
		goto d
	}
e:
	Fn14959(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn14960(m, 8975409, 2401, 8719555)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 0
	Fn13931(m, l0, 50, 159, h, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return 0
f:
	d = p<<8 | o
	i = *(*int32)(unsafe.Add(a, uint32(l0)+2256))
	if uint32(i) <= uint32(d) {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+1900))
	if d == 0 {
		goto h
	}
	if b != 0 {
		goto b
	}
	Fn14959(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn14960(m, 8975409, 2424, 8719555)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = 0
	Fn13931(m, l0, 80, 786691, l, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return 0
d:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	f = 2
	g = e - f
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + f
	if g == 0 {
		goto f
	}
	goto e
a:
	return 0
g:
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14960(m, 8975409, 2406, 8719555)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = 0
	Fn13931(m, l0, 47, 114, j, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return 0
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	switch A - 3 {
	case 0, 4:
		goto i
	default:
	}
c:
	F = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+1072)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+1064)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+1056)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+1048)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+1040)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+1032)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+1024)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+1016)) = N
j:
	Fn13588(m, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+952)) = 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+1900))
	*(*int32)(unsafe.Add(a, uint32(l0)+1900)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1896)) = E
	if d != 0 {
		goto k
	}
l:
	return 1
h:
	if b != 0 {
		goto m
	}
	k = 0
n:
	if k != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+952)) = 1
	Fn13588(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1900)) = 0
	return 1
m:
	k = base.B2i32(i != 2)
	goto n
i:
	B = *(*int32)(unsafe.Add(a, uint32(n)+756))
	if B != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+756))
	if C != 0 {
		goto j
	}
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+2236)) = 0
	goto l
}
func Fn13875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var b, e, l, v, f, w, x, h, g, n, j, i, o, y, p, q int32
	var r, k, z, A, c, s, t, u, B, d int32
	b = l2
	e = 0
	if l5 != 0 {
		goto e
	}
	l = 1
f:
	if l == 0 {
		d = e
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	f = v + 68
	w = base.B2i32(b != 18)
	if b != 18 {
		goto c
	}
	if l0 == 0 {
		goto c
	}
	if l3&128 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	if x != 0 {
		d = e
		goto a
	}
c:
	h = 1
	if b <= 13171 {
		goto g
	}
	if b <= 65036 {
		goto h
	}
	if b == 65037 {
		g = h
		goto b
	}
	if b == 65281 {
		g = h
		goto b
	}
d:
	g = 0
b:
	if 65535 < uint32(b) {
		d = e
		goto a
	}
	if w&g != 0 {
		d = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	j = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if j != 0 {
		goto i
	}
j:
	r = 36
	k = Fn15840(m, n, j*r+r, 8974993, 515)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto k
	}
	if k == 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	A = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = k + A*36
	s = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l7
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l8
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l6
	if l0 != 0 {
		goto l
	}
	t = 4
m:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(b)
	u = 1
	B = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = B + u
	d = u
a:
	return d
e:
	l = l4
	goto f
g:
	switch b {
	case 0, 1, 5, 10, 11, 12, 13, 14, 16, 18, 19, 20, 21, 22, 23, 27, 35, 41, 42, 43, 44, 45, 47, 49, 51:
		g = h
		goto b
	default:
		goto d
	}
h:
	if b == 13172 {
		g = h
		goto b
	}
	if b != 64768 {
		goto d
	}
	g = h
	goto b
i:
	i = n
	o = j
n:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if y == b {
		goto o
	}
p:
	q = o - 1
	if q != 0 {
		i = i + 36
		o = q
		goto n
	}
	goto j
o:
	if l1 == 2 {
		d = e
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if l1 == p {
		d = e
		goto a
	}
	if p == 2 {
		d = e
		goto a
	}
	goto p
k:
	return 0
l:
	t = s
	goto m
}
func Fn14325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, b, c, d, E, q, F, G, H, I, f, J, r, K, s, L int32
	var t, N, u, O, v, P, w, x, Q, R, S, g, h, i, j, e int32
	var k, T, U, V, y, W, X, Y, z, Z, l, n, o, A, aa, ab int32
	var ac, ad, B, ae, af, ag, ah, ai, C, aj, D int32
	p = 0
	if l3 <= p {
		goto b
	}
	if 4 <= uint32(l3) {
		goto c
	}
	h = l0
	i = l1
	j = l2
	e = l3
	k = p
d:
	if e&1 != 0 {
		goto e
	}
	W = h
	X = i
	Y = j
	z = k
	Z = e
f:
	if e == 1 {
		D = z
		goto a
	}
	l = W
	n = X
	o = Y
	A = z
	aa = Z
g:
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	ac = ab - A
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ac - ad
	B = 4
	ae = *(*int32)(unsafe.Add(a, uint32(n+B)))
	af = base.B2i32(uint32(ac) < uint32(ad)) + base.B2i32(uint32(ab) < uint32(A))
	ag = ae - af
	ah = *(*int32)(unsafe.Add(a, uint32(o+B)))
	*(*int32)(unsafe.Add(a, uint32(l+B))) = ag - ah
	ai = base.B2i32(uint32(ag) < uint32(ah)) + base.B2i32(uint32(ae) < uint32(af))
	C = 8
	aj = aa - 2
	if aj != 0 {
		l = l + C
		n = n + C
		o = o + C
		A = ai
		aa = aj
		goto g
	}
	D = ai
a:
	return D
b:
	return 0
c:
	b = l0
	c = l1
	d = l2
	E = l3
	q = p
h:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = F - q
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b))) = G - H
	if uint32(F) < uint32(q) {
		goto i
	}
	I = 0
j:
	f = 4
	J = *(*int32)(unsafe.Add(a, uint32(c+f)))
	r = I - base.B2i32(uint32(G) < uint32(H)) + J
	K = *(*int32)(unsafe.Add(a, uint32(d+f)))
	*(*int32)(unsafe.Add(a, uint32(b+4))) = r - K
	s = 8
	L = *(*int32)(unsafe.Add(a, uint32(c+s)))
	t = L - base.B2i32(uint32(r) < uint32(K)) - base.B2i32(uint32(J) < uint32(r))
	N = *(*int32)(unsafe.Add(a, uint32(d+s)))
	*(*int32)(unsafe.Add(a, uint32(b+s))) = t - N
	u = 12
	O = *(*int32)(unsafe.Add(a, uint32(c+u)))
	v = O - base.B2i32(uint32(t) < uint32(N)) - base.B2i32(uint32(L) < uint32(t))
	P = *(*int32)(unsafe.Add(a, uint32(d+u)))
	*(*int32)(unsafe.Add(a, uint32(b+u))) = v - P
	w = base.B2i32(uint32(v) < uint32(P)) + base.B2i32(uint32(O) < uint32(v))
	x = 16
	Q = b + x
	R = d + x
	S = c + x
	g = E - f
	if uint32(f) <= uint32(g) {
		b = Q
		c = S
		d = R
		E = g
		q = w
		goto h
	}
	if g == 0 {
		D = w
		goto a
	}
	h = Q
	i = S
	j = R
	e = g
	k = w
	goto d
i:
	I = -1
	goto j
e:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	U = T - k
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(h))) = U - V
	y = 4
	W = h + y
	X = i + y
	Y = j + y
	z = base.B2i32(uint32(U) < uint32(V)) + base.B2i32(uint32(T) < uint32(k))
	Z = e - 1
	goto f
}
func Fn14720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, j, k, l, n, o, p, q, r, s, t, u, v, w, x, y int32
	var z, A, B, C, D, E, F, G, H, I, J, K, L, N, O, P int32
	var Q, R, d, S, T, U, V, e, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, f, ai, aj, ak, al, am, an, ao, ap, aq, g, ar int32
	var as, at, au, av, h, aw, ax, ay, az, i, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, c, aK int32
	b = 0
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < b {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+128))
	r = m.T0[q].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l, n, o, l4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		c = b
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+128))
	y = m.T0[x].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, t, u, v, l4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		c = b
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+132))
	E = m.T0[D].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, A, B, l4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		c = b
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+132))
	K = m.T0[J].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, G, H, l4)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		c = b
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Q = Fn14684(m, N, O, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		c = b
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+132))
	U = m.T0[T].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, d, l4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		c = b
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+128))
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, e, W, e, l4)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		c = b
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+128))
	ag = m.T0[af].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, ab, ac, ad, l4)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		c = b
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aj = Fn14684(m, f, f, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		c = b
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+132))
	ap = m.T0[ao].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, al, am, l4)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		c = b
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+128))
	au = m.T0[at].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, g, g, ar, l4)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		c = b
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+132))
	ay = m.T0[ax].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, h, h, l4)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		c = b
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+128))
	aD = m.T0[aC].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, i, i, aA, l4)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		c = b
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aI = Fn14684(m, aF, aG, aH)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	c = base.B2i32(aI != 0)
b:
	aK = m.G0
	m.G0 = aK + 32
	return c
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn15026(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, f, x, y, g, z, A, B, C, h, D, E, F, G, i int32
	var H, I, J, K, j, L, d, k, N, e, l, n, O, o, P, Q int32
	var p, q, R, S, T, r, s, U, t, V, W, X, Y, Z, u, aa int32
	var c int32
	var v, ab, ac int64
	w = m.G0
	b = w - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l2
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if A == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if E == 0 {
		goto f
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if I&8 != 0 {
		goto g
	}
	d = b + 32
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(d))) = 8685915
	k = b + 12
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 0
	v = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(k))) = v
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	ab = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = ac
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if base.B2i32(l != 256)&base.B2i32(l != 128) != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if n == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+20))
	o = *(*int32)(unsafe.Add(a, uint32(O)+136))
	if o == 0 {
		goto b
	}
	P = m.T0[o].(func(*base.Module, int32, int32) int32)(m, n, b+32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	r = P
h:
	s = 0
	if r < s {
		u = s
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = U
j:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	W = *(*int32)(unsafe.Add(a, uint32(b)+76))
	X = *(*int32)(unsafe.Add(a, uint32(t)+56))
	Y = m.T0[X].(func(*base.Module, int32, int32, int32, int32) int32)(m, V, l1, b+76, W)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	u = Y
i:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aa | 2048
	c = u
c:
	m.G0 = b + 80
	return c
d:
	Fn14959(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn14960(m, 8975110, 348, 9098893)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 6, 218, g, g)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		c = g
		goto c
	}
a:
	return 0
e:
	Fn14959(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn14960(m, 8975110, 353, 9098893)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 6, 188, h, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = h
	goto c
f:
	Fn14959(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn14960(m, 8975110, 358, 9098893)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 6, 188, i, i)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = i
	goto c
g:
	Fn14959(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn14960(m, 8975110, 363, 9098893)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 6, 188, j, j)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = j
	goto c
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if q == 0 {
		t = p
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	S = m.T0[q].(func(*base.Module, int32, int32) int32)(m, R, b+32)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	r = S
	goto h
}
func Fn15354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var A, B, e, C, b, D, f, E, F, g, G, H, h, I, J, i int64
	var K, L, j, N, O, k, P, Q, l, R, S, n, T, U, o, V int64
	var W, p, X, Y, q, Z, aa, r, ab, ac, s, t, ad, u, ae, v int64
	var w int64
	var x, c, d, af, y, ag, z int32
	A = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	B = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	e = A - B
	*(*uint32)(unsafe.Add(a, uint32(l0))) = uint32(e)
	C = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	b = 32
	D = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	f = C + e>>(uint(b)%64) - D
	*(*uint32)(unsafe.Add(a, uint32(l0)+4)) = uint32(f)
	E = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	F = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	g = E + f>>(uint(b)%64) - F
	*(*uint32)(unsafe.Add(a, uint32(l0)+8)) = uint32(g)
	G = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	H = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	h = G + g>>(uint(b)%64) - H
	*(*uint32)(unsafe.Add(a, uint32(l0)+12)) = uint32(h)
	I = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	J = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	i = I + h>>(uint(b)%64) - J
	*(*uint32)(unsafe.Add(a, uint32(l0)+16)) = uint32(i)
	K = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	L = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	j = K + i>>(uint(b)%64) - L
	*(*uint32)(unsafe.Add(a, uint32(l0)+20)) = uint32(j)
	N = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	O = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	k = N + j>>(uint(b)%64) - O
	*(*uint32)(unsafe.Add(a, uint32(l0)+24)) = uint32(k)
	P = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	Q = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	l = P + k>>(uint(b)%64) - Q
	*(*uint32)(unsafe.Add(a, uint32(l0)+28)) = uint32(l)
	R = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+32)))
	S = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+32)))
	n = R + l>>(uint(b)%64) - S
	*(*uint32)(unsafe.Add(a, uint32(l0)+32)) = uint32(n)
	T = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+36)))
	U = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+36)))
	o = T + n>>(uint(b)%64) - U
	*(*uint32)(unsafe.Add(a, uint32(l0)+36)) = uint32(o)
	V = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+40)))
	W = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+40)))
	p = V + o>>(uint(b)%64) - W
	*(*uint32)(unsafe.Add(a, uint32(l0)+40)) = uint32(p)
	X = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+44)))
	Y = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+44)))
	q = X + p>>(uint(b)%64) - Y
	*(*uint32)(unsafe.Add(a, uint32(l0)+44)) = uint32(q)
	Z = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+48)))
	aa = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+48)))
	r = Z + q>>(uint(b)%64) - aa
	*(*uint32)(unsafe.Add(a, uint32(l0)+48)) = uint32(r)
	ab = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+52)))
	ac = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+52)))
	s = ab + r>>(uint(b)%64) - ac
	*(*uint32)(unsafe.Add(a, uint32(l0)+52)) = uint32(s)
	x = l3 + base.I32_wrap_i64(int64(uint64(s)>>(uint(b)%64)))
	c = 0
	t = 0
	for {
		d = l0 + c
		af = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
		ad = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
		u = base.I64_extend_i32_u(af&x) + (t + ad)
		*(*uint32)(unsafe.Add(a, uint32(d))) = uint32(u)
		y = d + 4
		ag = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79])))
		ae = int64(*(*uint32)(unsafe.Add(a, uint32(y))))
		v = 32
		w = base.I64_extend_i32_u(ag&x) + (ae + int64(uint64(u)>>(uint(v)%64)))
		*(*uint32)(unsafe.Add(a, uint32(y))) = uint32(w)
		z = c + 8
		if z != 56 {
			c = z
			t = int64(uint64(w) >> (uint(v) % 64))
			continue
		}
		break
		break
	}
	return
}
func Fn15482(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, b, l, t, u, n, v, c, w, x, d, y, z, g, A, o int32
	var h, B, C, D, E, F, p, i, G, q, j, f, H, I, J, K int32
	var L, r, k, N, O, P, Q, R, S, T, U, V, W, X, e int32
	_, _ = H, U
	s = m.G0
	b = s - 32
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l&2048 != 0 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if w != 128 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if x == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if d != 0 {
		goto h
	}
c:
	Fn14959(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn14960(m, 8978150, 419, 8717659)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 6, 134, g, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = g
b:
	m.G0 = b + 32
	return e
g:
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14960(m, 8978150, 411, 8717659)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 6, 188, n, n)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		e = 0
		goto b
	}
a:
	return 0
h:
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if o != 0 {
		goto i
	}
	h = 9355702
j:
	B = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if B == 0 {
		goto k
	}
	p = 0
	if l1 == p {
		goto l
	}
	if l&512 != 0 {
		goto m
	}
	i = Fn15649(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
	q = c
o:
	j = q
	f = i
d:
	H = Fn14963(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+80))
	K = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if l1 != 0 {
		goto p
	}
	r = p
q:
	k = m.T0[J].(func(*base.Module, int32, int32, int32, int32) int32)(m, K, l1, l2, r)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if k != 0 {
		goto e
	}
	O = Fn14965(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto e
	}
	Fn14959(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn14960(m, 8978150, 442, 8717659)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S
	Fn14961(m, 6, 234, 8561245, b+16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
e:
	U = Fn14966(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if l1 == 0 {
		goto f
	}
	if f != 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = W | 2048
	e = k
	goto b
i:
	h = o
	goto j
k:
	Fn14959(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn14960(m, 8978150, 426, 8717659)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	Fn14961(m, 6, 237, 8561245, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = 0
	goto b
l:
	j = c
	f = 0
	goto d
m:
	j = c
	f = 0
	goto d
n:
	q = i
	goto o
p:
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = L
	goto q
f:
	Fn15645(m, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	e = k
	goto b
}
func Fn15914(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, o, c, p, q, j, r, s, e, f, t, u, v, g, h, w int32
	var x, y, k, z, A, B, l, C, D, E, i, F, G, H, n, I int32
	var b int32
	d = 0
	o = m.G0
	c = o - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	if l0 == d {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch s - 1 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
	}
	Fn14959(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn14960(m, 8977195, 695, 9191506)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 15, 129, n, n)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	b = d
b:
	m.G0 = c + 16
	return b
c:
	Fn14959(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn14960(m, 8977195, 631, 9191506)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 15, 786690, j, j)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		b = d
		goto b
	}
a:
	return 0
f:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if C == 8 {
		goto h
	}
	Fn14959(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn14960(m, 8977195, 691, 9191506)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 15, 130, i, i)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	b = i
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 4
	g = 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == 0 {
		b = g
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch w - 4 {
	case 0:
		goto i
	default:
	case 4:
		goto j
	}
	A = Fn15915(m, l0, c+12)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	b = A
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 4
	e = 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == 0 {
		b = e
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch t - 4 {
	case 0:
		goto k
	default:
	case 4:
		goto l
	}
	u = Fn15915(m, l0, c+12)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	b = u
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 8
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(l1)
	b = e
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(f))) = l1
	b = e
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 8
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(l1)
	b = g
	goto b
i:
	if 0 <= l1 {
		goto m
	}
	Fn14959(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn14960(m, 8977195, 663, 9191506)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 15, 126, k, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	b = 0
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(h))) = l1
	b = g
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 8
	b = 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 8
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_u(l1)
	b = 1
	goto b
}
func Fn15973(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, b, g, A, B, k, C, D, p, E, c, F, G, H, I, J int32
	var q, K, r, L, N, s, O, t, P, u, l, Q, R, S, T, v int32
	var U, n, d, o, h, V, W, X, e, Y, Z, aa, ab, w, x, i int32
	var j, ac, ad, ae, y, af, ag, f int32
	_ = aa
	z = m.G0
	b = z - 16
	m.G0 = b
	g = -1
	if l0 == 0 {
		f = g
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if A != 0 {
		goto h
	}
i:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	c = Fn15762(m, E, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if c != 0 {
		goto j
	}
	Fn14959(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn14960(m, 8984816, 335, 8805532)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	s = 0
	Fn14961(m, 15, 786691, s, s)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	t = l0 + 16
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	u = P + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	*(*int32)(unsafe.Add(a, uint32(b+12))) = u
k:
	l = 1
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < Q {
		goto l
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	T = S & 253
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(T)
	if l2 == 0 {
		i = l
		goto c
	}
	if c == 0 {
		i = l
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v == 0 {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	n = U
n:
	if n <= 0 {
		j = l
		goto e
	}
	d = 0
o:
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = 0
	if o == h {
		e = h
		goto d
	}
	if d < 0 {
		e = h
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if V <= d {
		e = h
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W+d<<2)))
	e = X
d:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aa = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, l0, Y)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	w = 1
	x = d + w
	if n != x {
		d = x
		goto o
	}
	j = w
e:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < ac {
		y = j
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn14934(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if j&1 != 0 {
		goto g
	}
p:
	Fn15965(m, l0, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
g:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = ag
b:
	m.G0 = b + 16
	return f
h:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	k = Fn15762(m, B, 5)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if k != 0 {
		goto q
	}
	p = 0
r:
	if p == 0 {
		f = g
		goto b
	}
	goto i
a:
	return 0
q:
	D = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if l0 == D {
		goto s
	}
t:
	p = 1
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	goto t
j:
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if base.B2i32(H == 1) == 0 {
		f = g
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if base.B2i32(J == 1) != 0 {
		q = l0 + 16
		K = *(*int32)(unsafe.Add(a, uint32(q)))
		r = K + -1
		*(*int32)(unsafe.Add(a, uint32(q))) = r
		*(*int32)(unsafe.Add(a, uint32(b+12))) = r
		goto k
	}
	f = g
	goto b
f:
	if y&1 != 0 {
		goto g
	}
	goto p
c:
	if c == 0 {
		y = i
		goto f
	}
	j = i
	goto e
l:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	i = base.B2i32(l1 == 0) | (R ^ 1)
	goto c
m:
	n = -1
	goto n
}
func Fn16259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, I, c, g, q, d, r, J, s, i, t, u, e, v, w, f int32
	var j, k, x, y, K, z, L, l, N, O, A, h, B, b, P, Q int32
	var R, C, D, E, S, T, F, U, n, G, V, W, X, Y, Z, o int32
	var H, aa int32
	p = 0
	I = *(*int32)(unsafe.Add(a, uint32(l3)))
	c = Fn27955(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3))) = I + c
	if c != 0 {
		goto c
	}
	f = p
d:
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = f & 255
	x = base.B2i32(k != 0)
	if uint32(j) <= uint32(x) {
		goto e
	}
	if k != 0 {
		goto f
	}
	h = j
g:
	B = 1
	if uint32(h) < uint32(x+c+B) {
		goto h
	}
	b = c
i:
	if b != 0 {
		goto j
	}
	D = h
k:
	if f&255 != 0 {
		goto l
	}
m:
	if uint32(c) <= uint32(b) {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	if W != 1 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(Y)
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z + 1
	o = l2
	H = -1
n:
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aa + H
b:
	return
c:
	g = l0
	q = c
	d = p
o:
	r = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if uint32(r) <= 127 {
		goto p
	}
	s = 0
q:
	if s != 0 {
		e = d
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if i == 46 {
		e = d
		goto a
	}
	if i == 95 {
		e = d
		goto a
	}
	if d&255 != 0 {
		goto r
	}
	t = 39
s:
	if i == 39 {
		goto t
	}
	u = t
u:
	e = u
a:
	v = 1
	w = q - v
	if w != 0 {
		g = g + v
		q = w
		d = e
		goto o
	}
	f = e
	goto d
p:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[80]))))
	s = base.B2i32(7&J != 0)
	goto q
r:
	t = d
	goto s
t:
	u = 34
	goto u
e:
	if k != 0 {
		goto v
	}
	y = 0
w:
	o = l3
	H = y
	goto n
v:
	y = 2
	goto w
f:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j != 1 {
		goto x
	}
	z = 0
y:
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(z)
	L = *(*int32)(unsafe.Add(a, uint32(l3)))
	l = 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = L + l
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = N + l
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	A = O - l
	*(*int32)(unsafe.Add(a, uint32(l2))) = A
	h = A
	goto g
x:
	z = f
	goto y
h:
	b = h - B
	goto i
j:
	if b != 0 {
		goto z
	}
A:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q + b
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	C = R - b
	*(*int32)(unsafe.Add(a, uint32(l2))) = C
	D = C
	goto k
z:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, P, l0, b)
	goto A
l:
	switch D {
	case 0:
		n = l3
		G = 1
		goto B
	case 1:
		E = 0
		goto C
	default:
	}
	E = f
C:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(E)
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = T + F
	U = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = U + F
	n = l2
	G = -1
B:
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = V + G
	goto m
}
func Fn16516(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, A, B, g, C, b, D, E, F, G, H, h, I, r, s, J int32
	var e, t, K, L, N, O, u, v, P, f, w, Q, x, R, S, T int32
	var i, U, V, j, W, y, k, X, Y, Z, z, aa, ab, ac, ad, ae int32
	var af, l, ag, c, d, n, o, p, ah, ai, aj int32
	_ = ai
	q = 0
	if l1 == q {
		goto e
	}
	b = Fn14229(m, 23329300)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if b != 0 {
		goto f
	}
g:
	Fn14959(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn14960(m, 8985100, 188, 8830391)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 11, 524320, h, h)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = h
	d = b
b:
	n = 0
	o = c
	p = d
c:
	Fn16973(m, n)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn14230(m, p)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	return o
e:
	Fn14959(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn14960(m, 8985100, 181, 8830391)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 11, 786690, g, g)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		c = g
		d = q
		goto b
	}
a:
	return 0
h:
	switch l2 - 1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	Fn14959(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn14960(m, 8985100, 225, 8830391)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 11, 100, l, l)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	c = l
	d = b
	goto b
f:
	E = Fn14237(m, b, 108, 3, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if 0 < E {
		goto h
	}
	goto g
j:
	y = 0
	k = Fn14480(m, 23564504, b, y)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if k == 0 {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ac = Fn16865(m, ab, k)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	n = k
	o = ac
	p = b
	goto c
i:
	r = 0
	s = Fn16121(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if s != 0 {
		goto l
	}
	f = r
m:
	w = Fn14952(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if w < 0 {
		goto n
	}
	x = 8388607
o:
	if x&w != 108 {
		goto d
	}
	if f == 0 {
		goto d
	}
	Fn14946(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	c = f
	d = b
	goto b
l:
	e = s
	t = r
p:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = Fn16865(m, K, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto q
	}
	Fn16973(m, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	u = t + 1
	v = Fn16121(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if v != 0 {
		e = v
		t = u
		goto p
	}
	f = u
	goto m
q:
	n = e
	o = 0
	p = b
	goto c
d:
	Fn14959(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if f == 0 {
		goto r
	}
	Fn14960(m, 8985100, 203, 8830391)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 11, 524297, j, j)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = j
	d = b
	goto b
n:
	x = 2147483647
	goto o
r:
	Fn14960(m, 8985100, 201, 8830391)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 11, 137, i, i)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	c = i
	d = b
	goto b
k:
	Fn14959(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn14960(m, 8985100, 220, 8830391)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	z = 0
	Fn14961(m, 11, 137, z, z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	c = y
	d = b
	goto b
}
func Fn16655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b, n, o, d, p, q, r, s, t, e, u, v, w, x, y int32
	var z, A, f, B, C, g, D, E, F, G, H, I, J, K, h, L int32
	var N, i, O, P, Q, R, S, T, U, V, j, W, X, k, Y, Z int32
	var aa, ab, l int32
	_, _, _, _, _, _, _, _, _, _, _ = s, w, z, B, F, I, L, Q, T, W, aa
	c = m.G0
	b = c + -64
	m.G0 = b
	if l1 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	s = Fn14268(m, l2, 9297628, c+-16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = Fn14242(m, l2, u, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if y == 0 {
		goto e
	}
	z = Fn14242(m, l2, 9355080, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = l1 + 4
f:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	B = Fn14268(m, l2, 9297663, c+-32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	D = *(*int32)(unsafe.Add(a, uint32(g)+8))
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	F = Fn14242(m, l2, D, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
e:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if H == 0 {
		goto g
	}
	I = Fn14242(m, l2, 9355080, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	h = l1 + 8
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	L = Fn14268(m, l2, 9295440, c+-48)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	O = *(*int32)(unsafe.Add(a, uint32(i)+8))
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	Q = Fn14242(m, l2, O, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
g:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if S == 0 {
		goto b
	}
	T = Fn14242(m, l2, 9355080, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	j = l1 + 12
i:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	W = Fn14268(m, l2, 9297593, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	aa = Fn14242(m, l2, Y, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	l = 1
j:
	m.G0 = b - -64
	return l
c:
	Fn14959(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn14960(m, 8975066, 99, 8703931)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 34, 524550, d, d)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		l = d
		goto j
	}
a:
	return 0
k:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if V == 0 {
		goto b
	}
	j = l1 + 12
	goto i
l:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if K == 0 {
		goto k
	}
	h = l1 + 8
	goto h
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if r == 0 {
		goto l
	}
	f = l1 + 4
	goto f
}
func Fn16867(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, y, b, h, n, z, d, A, B, C, D, o, p, E, F, G int32
	var H, I, q, r, J, s, K, L, t, N, c, l, O, P, u, f int32
	var i, Q, R, S, g, T, j, v, U, V, W, X, Y, w, Z, x int32
	var e int32
	k = 0
	y = m.G0
	b = y - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = Fn16861(m, l0, 2, l1, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if n < 0 {
		e = k
		goto c
	}
	d = Fn16444(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if d != 0 {
		goto f
	}
g:
	if n == 0 {
		e = d
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)+80))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if base.B2i32(C == 1) == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if o != 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c = N
j:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b + 8
	l = Fn16456(m, c, b+152, b+4)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if l < 0 {
		goto b
	}
	if c == 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	u = P
l:
	if u <= l {
		goto b
	}
	f = l
m:
	i = 0
	if c == i {
		g = i
		goto d
	}
	if f < 0 {
		g = i
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if Q <= f {
		g = i
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R+f<<2)))
	g = S
d:
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if T != 2 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+4))
	v = *(*int32)(unsafe.Add(a, uint32(j)+68))
	*(*int32)(unsafe.Add(a, uint32(j)+68)) = v + 1
	if base.B2i32(0 < v) == 0 {
		goto n
	}
	V = Fn16457(m, d, j)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto e
	}
	Fn16973(m, j)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn16460(m, d, 221)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	e = 0
c:
	m.G0 = b + 160
	return e
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 10686
	goto g
h:
	Fn16448(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = 0
	goto c
b:
	e = d
	goto c
i:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if p != 0 {
		goto o
	}
p:
	F = Fn16986(m, l1, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F < 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = H
	r = I
q:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 34359738376
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 20
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	s = Fn15783(m, q, b+8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = s
	if s == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(b+152)))
	t = *(*int32)(unsafe.Add(a, uint32(L)))
	if t != 0 {
		c = t
		goto j
	}
	goto b
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if E == 0 {
		q = o
		r = p
		goto q
	}
	goto p
k:
	u = -1
	goto l
e:
	w = f + 1
	if c == 0 {
		goto r
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	x = Z
s:
	if w < x {
		f = w
		goto m
	}
	goto b
n:
	Fn16460(m, d, 221)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	e = 0
	goto c
r:
	x = -1
	goto s
}
func Fn17182(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, f, t, j, u, U, V, W, X, Y, b, v, w, k, Z, aa int32
	var x, c, g, y, z, ab, A, ac, B, ad, ae, l, n, o, C, af int32
	var ag, D, E, p int32
	var q, F, d, r, e, G, h, H, I, i, J, K, L, N, O, P int64
	var Q, R, S, T, ah, ai, aj, ak int64
	s = 0
	q = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	F = 3
	d = q << (uint(F) % 64)
	r = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	e = r << (uint(F) % 64)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if f != 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+368))
	if W == 0 {
		b = s
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	m.T0[X].(func(*base.Module, int32, int32))(m, l0 - -64, l0+96)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	b = s
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = e
	v = l0 + 380
	w = v + b
	G = 40
	h = 65280
	H = 24
	I = int64(uint64(d) >> (uint(H) % 64))
	i = 16711680
	J = 8
	K = int64(uint64(d) >> (uint(J) % 64))
	L = 4278190080
	N = 255
	O = 11
	P = 27
	Q = 32
	R = 56
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = int64(uint64(d)>>(uint(G)%64))&h | (I&i | K&L | (I&N|(K&h|(q<<(uint(O)%64)&i|q<<(uint(P)%64))))<<(uint(Q)%64)) | int64(uint64(d)>>(uint(R)%64))
	S = int64(uint64(e) >> (uint(H) % 64))
	T = int64(uint64(e) >> (uint(J) % 64))
	*(*int64)(unsafe.Add(a, uint32(w))) = int64(uint64(e)>>(uint(G)%64))&h | (S&i | T&L | (S&N|(T&h|(r<<(uint(O)%64)&i|r<<(uint(P)%64))))<<(uint(Q)%64)) | int64(uint64(e)>>(uint(R)%64))
	k = l0 - -64
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	m.T0[Z].(func(*base.Module, int32, int32, int32, int32))(m, k, l0+96, v, b+16)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	ai = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = ah ^ ai
	aj = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	ak = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = aj ^ ak
	x = -1
	if l1 == 0 {
		p = x
		goto c
	}
	if 16 < uint32(l2) {
		p = x
		goto c
	}
	c = 0
	if l2 == c {
		goto e
	}
	if l2 != 1 {
		goto f
	}
	o = c
	C = c
g:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(k+o))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1+o))))
	D = C | (af ^ ag)
h:
	E = D
i:
	p = E
c:
	return p
d:
	t = l0 + 380
	j = (f + 15) & -16
	u = j - f
	if u != 0 {
		goto j
	}
k:
	if j != 48 {
		b = j
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	m.T0[U].(func(*base.Module, int32, int32, int32, int32))(m, l0 - -64, l0+96, t, 48)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	b = 0
	goto a
j:
	base.MemoryFill(m, t+f, int32(0), u)
	goto k
b:
	return 0
e:
	E = 0
	goto i
f:
	g = c
	y = c
l:
	z = k + g
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	A = l1 + g
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	B = 1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(z+B))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(A+B))))
	l = y | (ab ^ ac) | (ad ^ ae)
	n = g + 2
	if l2&-2 != n {
		g = n
		y = l
		goto l
	}
	if l2&1 == 0 {
		D = l
		goto h
	}
	o = n
	C = l
	goto g
}
func Fn18815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, j, o, p, ac, b, ad, B, q, C, ae, D, E, r, F, s int32
	var G, af, H, I, t, J, u, K, ag, L, N, v, O, P, Q, ah int32
	var R, ai, aj, ak, al, h, i, S, T, am, w, U, an, x, ao, ap int32
	var aq, ar, as, at, f, y, V, au, k, av, aw, W, z, X, ax, Y int32
	var Z, g, ay, az, aA, aB, aa, aC, aD, aE, ab, l, n, d, e, aF int32
	var A int32
	c = 0
	if l0 == c {
		A = c
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j == 0 {
		A = c
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p == 0 {
		f = c
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	b = Fn14312(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if b == 0 {
		goto k
	}
	if l1 == 0 {
		goto l
	}
	O = c
	P = c
	Q = c
m:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	R = Fn14826(m, j, p, ah, l4, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if R == 0 {
		d = b
		e = c
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l4)))
	ak = Fn15902(m, l1, Q, 8990353, aj, R)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		d = b
		e = c
		goto b
	}
	h = O
	i = P
n:
	if h|i == 0 {
		f = b
		goto c
	}
	S = 0
	if h != 0 {
		goto o
	}
	w = S
p:
	if i != 0 {
		goto q
	}
	x = S
r:
	ao = Fn14807(m, j, p, w, x, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		d = b
		e = c
		goto b
	}
	if h != 0 {
		goto s
	}
t:
	if i == 0 {
		f = b
		goto c
	}
	as = Fn15903(m, l1, i, 8400425, x)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		d = b
		e = c
		goto b
	}
	f = b
c:
	y = 1
	if l3 == 0 {
		d = f
		e = y
		goto b
	}
	if o == 0 {
		d = f
		e = y
		goto b
	}
	V = Fn14794(m, j)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if V <= 0 {
		n = f
		goto d
	}
	k = int32(uint32(V+7) >> 3)
	if l1 != 0 {
		goto u
	}
	if l2 == 0 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	if W == 0 {
		goto g
	}
	z = l2
	X = W
v:
	ax = Fn27948(m, 8426733, X)
	a = m.M
	if ax == 0 {
		goto w
	}
	Y = z + 20
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z != 0 {
		z = Y
		X = Z
		goto v
	}
g:
	g = 0
x:
	if g != 0 {
		goto y
	}
	ab = 1
z:
	l = ab
e:
	if l != 0 {
		d = f
		e = y
		goto b
	}
	n = f
d:
	d = n
	e = 0
b:
	Fn14316(m, d)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	A = e
f:
	return A
a:
	return 0
k:
	d = 0
	e = c
	goto b
l:
	if l2 == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	if B == 0 {
		goto h
	}
	q = l2
	C = B
A:
	ae = Fn27948(m, 8990353, C)
	a = m.M
	if ae == 0 {
		goto B
	}
	D = q + 20
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E != 0 {
		q = D
		C = E
		goto A
	}
h:
	r = 0
C:
	if l2 == 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	if F == 0 {
		goto i
	}
	s = l2
	G = F
D:
	af = Fn27948(m, 8416127, G)
	a = m.M
	if af == 0 {
		goto E
	}
	H = s + 20
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I != 0 {
		s = H
		G = I
		goto D
	}
i:
	t = 0
F:
	if l2 == 0 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	if J == 0 {
		goto j
	}
	u = l2
	K = J
G:
	ag = Fn27948(m, 8400425, K)
	a = m.M
	if ag == 0 {
		goto H
	}
	L = u + 20
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N != 0 {
		u = L
		K = N
		goto G
	}
j:
	v = 0
I:
	if r == 0 {
		h = t
		i = v
		goto n
	}
	O = t
	P = v
	Q = r
	goto m
B:
	r = q
	goto C
E:
	t = s
	goto F
H:
	v = u
	goto I
o:
	T = Fn14319(m, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if T == 0 {
		n = b
		goto d
	}
	w = T
	goto p
q:
	U = Fn14319(m, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if U == 0 {
		n = b
		goto d
	}
	x = U
	goto r
s:
	aq = Fn15903(m, l1, h, 8416127, w)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		d = b
		e = c
		goto b
	}
	goto t
u:
	av = Fn15896(m, l1, o, k)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	l = av
	goto e
w:
	g = z
	goto x
y:
	ay = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ay == 0 {
		goto J
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(az) < uint32(k) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = k
	aD = Fn15922(m, g, o)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	ab = aD
	goto z
J:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = k
	l = 1
	goto e
K:
	Fn14959(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn14960(m, 8976401, 82, 8936614)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aa = 0
	Fn14961(m, 15, 116, aa, aa)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	l = 0
	goto e
}
func Fn19212(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, A, s, v, d, b, h, i, j, k, l, n, B, C, D, E int32
	var w, x, F, t, G, u, H, I, J, o, p, q, e, f, g, y int32
	var z, K, L, N, O, P, Q, R, r int32
	c = 0
	A = m.G0
	s = A - 16
	m.G0 = s
	if l0 == c {
		r = c
		goto b
	}
	if l1 == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v == 0 {
		goto d
	}
	d = l1
	b = v
	h = c
	i = c
	j = c
	k = c
	l = c
	n = c
i:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch B - 109 {
	case 0:
		goto j
	default:
		o = h
		p = i
		q = j
		e = k
		f = l
		g = n
	case 6:
		goto k
	}
c:
	y = d + 20
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z != 0 {
		d = y
		b = z
		h = o
		i = p
		j = q
		k = e
		l = f
		n = g
		goto i
	}
	if f == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = Fn15909(m, f, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto g
	}
	r = 0
b:
	m.G0 = s + 16
	return r
d:
	r = 1
	goto b
e:
	o = h
	p = i
	q = j
	e = k
	f = l
	g = n
	goto c
f:
	Fn14959(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn14960(m, 8966943, u, 8613510)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = b
	Fn14961(m, 57, 252, 8908320, s)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	r = 0
	goto b
k:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if D != 116 {
		goto e
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	switch E - 97 {
	case 0:
		goto l
	default:
		o = h
		p = i
		q = j
		e = k
		f = l
		g = n
		goto c
	case 17:
		goto m
	}
j:
	C = Fn27948(m, 8443726, b+1)
	a = m.M
	if C != 0 {
		goto e
	}
	if h == 0 {
		o = d
		p = i
		q = j
		e = d
		f = l
		g = n
		goto c
	}
	u = 46
	goto f
m:
	G = Fn27948(m, 8737316, b+3)
	a = m.M
	if G != 0 {
		goto e
	}
	if i == 0 {
		o = h
		p = d
		q = j
		e = k
		f = l
		g = d
		goto c
	}
	u = 76
	goto f
l:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if w != 116 {
		goto n
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if x != 101 {
		goto o
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	t = F
h:
	if t != 0 {
		goto e
	}
	if j == 0 {
		o = h
		p = i
		q = d
		e = k
		f = d
		g = n
		goto c
	}
	u = 65
	goto f
n:
	t = 116 - w
	goto h
o:
	t = 101 - x
	goto h
a:
	return 0
g:
	if g == 0 {
		goto p
	}
	O = Fn15914(m, g, 1024)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		r = 0
		goto b
	}
p:
	if e == 0 {
		goto d
	}
	Q = Fn15914(m, e, 128)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto d
	}
	r = 0
	goto b
}
func Fn19582(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, B, q, s, d, b, h, i, j, l, n, C, D, E, F, G int32
	var H, I, t, J, r, K, L, N, o, e, p, f, g, u, v, w int32
	var x, y, O, P, Q, R, S, z, T, U, A, V, W, k int32
	c = 0
	B = m.G0
	q = B - 16
	m.G0 = q
	if l0 == c {
		k = c
		goto c
	}
	if l1 == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s == 0 {
		goto d
	}
	d = l1
	b = s
	h = c
	i = c
	j = c
	l = c
	n = c
h:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch C - 97 {
	case 0:
		goto i
	default:
		o = h
		e = i
		p = j
		f = l
		g = n
	case 3:
		goto j
	}
e:
	u = d + 20
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v != 0 {
		d = u
		b = v
		h = o
		i = e
		j = p
		l = f
		n = g
		goto h
	}
	if f != 0 {
		goto k
	}
l:
	if g == 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	R = Fn15914(m, g, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if R != 0 {
		goto g
	}
	k = 0
c:
	m.G0 = q + 16
	return k
d:
	k = 1
	goto c
a:
	o = h
	e = i
	p = j
	f = l
	g = n
	goto e
f:
	Fn14959(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	Fn14960(m, 8966286, r, 8613203)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = b
	Fn14961(m, 57, 252, 8908320, q)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	k = 0
	goto c
j:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if E != 105 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if F != 103 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if G != 101 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if H != 115 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if I != 116 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if t != 0 {
		goto m
	}
	if i == 0 {
		o = h
		e = d
		p = j
		f = l
		g = n
		goto e
	}
	r = 90
	goto f
i:
	D = Fn27948(m, 8893004, b+1)
	a = m.M
	if D != 0 {
		goto a
	}
	if h == 0 {
		o = d
		e = i
		p = j
		f = d
		g = n
		goto e
	}
	r = 46
	goto f
m:
	if t != 45 {
		goto a
	}
	J = Fn27948(m, 8773817, b+7)
	a = m.M
	if J != 0 {
		goto a
	}
	if j == 0 {
		o = h
		e = i
		p = d
		f = l
		g = d
		goto e
	}
	r = 81
	goto f
b:
	return 0
k:
	w = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if x != 0 {
		goto n
	}
	y = w
o:
	O = Fn15929(m, f, y, x)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O == 0 {
		k = w
		goto c
	}
	goto l
n:
	y = l0 + 63
	goto o
g:
	if e == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if z != 0 {
		goto p
	}
	A = l0 + 13
q:
	V = Fn15927(m, e, A)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V != 0 {
		goto d
	}
	k = 0
	goto c
p:
	T = Fn15109(m, z)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	A = T
	goto q
}
func Fn19630(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var al, H, d, am, P, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, I, J, ac, ad, ae, C, K, b, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, l, e, c, aD, f, aE, g int32
	var aF, h, i, aG, aH, aI, n, aJ, aK, aL, aM, o, aN, aO, aP, aQ int32
	var p, aR, aS, aT, aU, q, aV, aW, aX, aY, r, aZ, a0, a1, a2, s int32
	var a3, a4, a5, a6, t, a7, a8, a9, ba, u, bb, bc, bd, be, v, bf int32
	var bg, bh, bi, w, bj, bk, bl, bm, x, bn, bo, bp, bq, y, br, bs int32
	var bt, bu, z, bv, bw, bx, by, A, bz, bA, bB, bC, B, bD, bE, bF int32
	var bG, bH, bI, D, af, ag, E, F, j, k, L, bJ, bK, bL, G, N int32
	var ah, ai, bM, aj, bN, ak, bO, bP, bQ, bR, O int32
	al = m.G0
	H = 16
	d = al - H
	m.G0 = d
	am = *(*int32)(unsafe.Add(a, uint32(l5)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+7)))
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(P)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+6)))
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(Q)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+5)))
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(R)
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(S)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+3)))
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(T)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+2)))
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(U)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(V)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(W)
	X = 24
	Y = 8
	Z = P | (R<<(uint(H)%32) | S<<(uint(X)%32) | Q<<(uint(Y)%32))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Z
	aa = T | (V<<(uint(H)%32) | W<<(uint(X)%32) | U<<(uint(Y)%32))
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	ab = am & 7
	if l2 == 0 {
		O = ab
	} else {
		I = l0
		J = l1
		ac = l2
		ad = Z
		ae = aa
		C = ab
		K = 0
		for {
			if C == 0 {
				b = l3 + 72
				an = *(*int32)(unsafe.Add(a, uint32(l3)+60))
				ao = *(*int32)(unsafe.Add(a, uint32(l3)+56))
				ap = *(*int32)(unsafe.Add(a, uint32(l3)+52))
				aq = *(*int32)(unsafe.Add(a, uint32(l3)+48))
				ar = *(*int32)(unsafe.Add(a, uint32(l3)+44))
				as = *(*int32)(unsafe.Add(a, uint32(l3)+40))
				at = *(*int32)(unsafe.Add(a, uint32(l3)+36))
				au = *(*int32)(unsafe.Add(a, uint32(l3)+32))
				av = *(*int32)(unsafe.Add(a, uint32(l3)+28))
				aw = *(*int32)(unsafe.Add(a, uint32(l3)+24))
				ax = *(*int32)(unsafe.Add(a, uint32(l3)+20))
				ay = *(*int32)(unsafe.Add(a, uint32(l3)+16))
				az = *(*int32)(unsafe.Add(a, uint32(l3)+12))
				aA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
				aB = *(*int32)(unsafe.Add(a, uint32(l3)))
				aC = *(*int32)(unsafe.Add(a, uint32(d)))
				l = aB ^ aC
				e = 14
				c = 1020
				aD = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(l)>>(uint(e)%32))&c)+1024))
				f = 22
				aE = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(l)>>(uint(f)%32))&c)))
				g = 6
				aF = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(l)>>(uint(g)%32))&c)+2048))
				h = 255
				i = 2
				aG = *(*int32)(unsafe.Add(a, uint32(b+l&h<<(uint(i)%32))+3072))
				aH = *(*int32)(unsafe.Add(a, uint32(l3)+4))
				aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
				n = aD + aE ^ aF + aG ^ (aH ^ aI)
				aJ = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(n)>>(uint(e)%32))&c)+1024))
				aK = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(n)>>(uint(f)%32))&c)))
				aL = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(n)>>(uint(g)%32))&c)+2048))
				aM = *(*int32)(unsafe.Add(a, uint32(b+n&h<<(uint(i)%32))+3072))
				o = aA ^ (aJ + aK ^ aL + aM) ^ l
				aN = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(o)>>(uint(e)%32))&c)+1024))
				aO = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(o)>>(uint(f)%32))&c)))
				aP = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(o)>>(uint(g)%32))&c)+2048))
				aQ = *(*int32)(unsafe.Add(a, uint32(b+o&h<<(uint(i)%32))+3072))
				p = az ^ (aN + aO ^ aP + aQ) ^ n
				aR = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(p)>>(uint(e)%32))&c)+1024))
				aS = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(p)>>(uint(f)%32))&c)))
				aT = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(p)>>(uint(g)%32))&c)+2048))
				aU = *(*int32)(unsafe.Add(a, uint32(b+p&h<<(uint(i)%32))+3072))
				q = ay ^ (aR + aS ^ aT + aU) ^ o
				aV = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(q)>>(uint(e)%32))&c)+1024))
				aW = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(q)>>(uint(f)%32))&c)))
				aX = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(q)>>(uint(g)%32))&c)+2048))
				aY = *(*int32)(unsafe.Add(a, uint32(b+q&h<<(uint(i)%32))+3072))
				r = ax ^ (aV + aW ^ aX + aY) ^ p
				aZ = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(r)>>(uint(e)%32))&c)+1024))
				a0 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(r)>>(uint(f)%32))&c)))
				a1 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(r)>>(uint(g)%32))&c)+2048))
				a2 = *(*int32)(unsafe.Add(a, uint32(b+r&h<<(uint(i)%32))+3072))
				s = aw ^ (aZ + a0 ^ a1 + a2) ^ q
				a3 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(s)>>(uint(e)%32))&c)+1024))
				a4 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(s)>>(uint(f)%32))&c)))
				a5 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(s)>>(uint(g)%32))&c)+2048))
				a6 = *(*int32)(unsafe.Add(a, uint32(b+s&h<<(uint(i)%32))+3072))
				t = av ^ (a3 + a4 ^ a5 + a6) ^ r
				a7 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(t)>>(uint(e)%32))&c)+1024))
				a8 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(t)>>(uint(f)%32))&c)))
				a9 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(t)>>(uint(g)%32))&c)+2048))
				ba = *(*int32)(unsafe.Add(a, uint32(b+t&h<<(uint(i)%32))+3072))
				u = au ^ (a7 + a8 ^ a9 + ba) ^ s
				bb = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(u)>>(uint(e)%32))&c)+1024))
				bc = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(u)>>(uint(f)%32))&c)))
				bd = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(u)>>(uint(g)%32))&c)+2048))
				be = *(*int32)(unsafe.Add(a, uint32(b+u&h<<(uint(i)%32))+3072))
				v = at ^ (bb + bc ^ bd + be) ^ t
				bf = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(v)>>(uint(e)%32))&c)+1024))
				bg = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(v)>>(uint(f)%32))&c)))
				bh = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(v)>>(uint(g)%32))&c)+2048))
				bi = *(*int32)(unsafe.Add(a, uint32(b+v&h<<(uint(i)%32))+3072))
				w = as ^ (bf + bg ^ bh + bi) ^ u
				bj = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(w)>>(uint(e)%32))&c)+1024))
				bk = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(w)>>(uint(f)%32))&c)))
				bl = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(w)>>(uint(g)%32))&c)+2048))
				bm = *(*int32)(unsafe.Add(a, uint32(b+w&h<<(uint(i)%32))+3072))
				x = ar ^ (bj + bk ^ bl + bm) ^ v
				bn = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(x)>>(uint(e)%32))&c)+1024))
				bo = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(x)>>(uint(f)%32))&c)))
				bp = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(x)>>(uint(g)%32))&c)+2048))
				bq = *(*int32)(unsafe.Add(a, uint32(b+x&h<<(uint(i)%32))+3072))
				y = aq ^ (bn + bo ^ bp + bq) ^ w
				br = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(y)>>(uint(e)%32))&c)+1024))
				bs = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(y)>>(uint(f)%32))&c)))
				bt = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(y)>>(uint(g)%32))&c)+2048))
				bu = *(*int32)(unsafe.Add(a, uint32(b+y&h<<(uint(i)%32))+3072))
				z = ap ^ (br + bs ^ bt + bu) ^ x
				bv = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(z)>>(uint(e)%32))&c)+1024))
				bw = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(z)>>(uint(f)%32))&c)))
				bx = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(z)>>(uint(g)%32))&c)+2048))
				by = *(*int32)(unsafe.Add(a, uint32(b+z&h<<(uint(i)%32))+3072))
				A = ao ^ (bv + bw ^ bx + by) ^ y
				bz = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(A)>>(uint(e)%32))&c)+1024))
				bA = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(A)>>(uint(f)%32))&c)))
				bB = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(A)>>(uint(g)%32))&c)+2048))
				bC = *(*int32)(unsafe.Add(a, uint32(b+A&h<<(uint(i)%32))+3072))
				B = an ^ (bz + bA ^ bB + bC) ^ z
				bD = *(*int32)(unsafe.Add(a, uint32(b+B&h<<(uint(i)%32))+3072))
				bE = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(B)>>(uint(g)%32))&c)+2048))
				bF = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(B)>>(uint(e)%32))&c)+1024))
				bG = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(B)>>(uint(f)%32))&c)))
				bH = *(*int32)(unsafe.Add(a, uint32(l3)+64))
				bI = *(*int32)(unsafe.Add(a, uint32(l3)+68))
				*(*int32)(unsafe.Add(a, uint32(d))) = bI ^ B
				*(*int32)(unsafe.Add(a, uint32(d)+4)) = bH ^ (bD + (bE ^ (bG + bF))) ^ A
				D = *(*int32)(unsafe.Add(a, uint32(d)))
				af = 16
				ag = -16711936
				E = 8
				*(*int32)(unsafe.Add(a, uint32(d)+8)) = int32(uint32((D^base.I32_rotr(D, af))&ag)>>(uint(E)%32)) ^ base.I32_rotr(D, E)
				F = *(*int32)(unsafe.Add(a, uint32(d)+4))
				*(*int32)(unsafe.Add(a, uint32(d)+12)) = int32(uint32((F^base.I32_rotr(F, af))&ag)>>(uint(E)%32)) ^ base.I32_rotr(F, E)
				j = F
				k = D
				L = K + 1
			} else {
				j = ad
				k = ae
				L = K
			}
			bJ = int32(*(*uint8)(unsafe.Add(a, uint32(d+8+C))))
			bK = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
			bL = bJ ^ bK
			*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(bL)
			G = 1
			N = (C + G) & 7
			ah = ac - G
			if ah != 0 {
				I = I + G
				J = J + G
				ac = ah
				ad = j
				ae = k
				C = N
				K = L
				continue
			}
			break
			break
		}
		if L == 0 {
			O = N
		} else {
			*(*uint8)(unsafe.Add(a, uint32(l4)+7)) = uint8(j)
			*(*uint8)(unsafe.Add(a, uint32(l4)+3)) = uint8(k)
			ai = 8
			bM = int32(uint32(j) >> (uint(ai) % 32))
			*(*uint8)(unsafe.Add(a, uint32(l4)+6)) = uint8(bM)
			aj = 16
			bN = int32(uint32(j) >> (uint(aj) % 32))
			*(*uint8)(unsafe.Add(a, uint32(l4)+5)) = uint8(bN)
			ak = 24
			bO = int32(uint32(j) >> (uint(ak) % 32))
			*(*uint8)(unsafe.Add(a, uint32(l4)+4)) = uint8(bO)
			bP = int32(uint32(k) >> (uint(ai) % 32))
			*(*uint8)(unsafe.Add(a, uint32(l4)+2)) = uint8(bP)
			bQ = int32(uint32(k) >> (uint(aj) % 32))
			*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(bQ)
			bR = int32(uint32(k) >> (uint(ak) % 32))
			*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(bR)
			O = N
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = O
	m.G0 = d + 16
	return
}
func Fn19631(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dz, x, b, do, dp, c7, di, dj, dq, dA, dr, dk, dB, dC, ds, dl int32
	var dD, dt, dm, dE, du, dv, dw, c8, c, dF, dG, dH, dI, dJ, dK, dL int32
	var dM, dN, dO, dP, dQ, dR, dS, dT, dU, ax, y, n, dV, z, dW, A int32
	var dX, B, C, dY, dZ, d0, ay, d1, d2, d3, d4, az, d5, d6, d7, d8 int32
	var aA, d9, ea, eb, ec, aB, ed, ee, ef, eg, aC, eh, ei, ej, ek, aD int32
	var el, em, en, eo, aE, ep, eq, er, es, aF, et, eu, ev, ew, aG, ex int32
	var ey, ez, eA, aH, eB, eC, eD, eE, aI, eF, eG, eH, eI, aJ, eJ, eK int32
	var eL, eM, aK, eN, eO, eP, eQ, aL, eR, eS, eT, eU, aM, eV, eW, eX int32
	var eY, eZ, e0, c9, d, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb int32
	var fc, fd, fe, ff, fg, aN, D, o, fh, E, fi, F, fj, G, H, fk int32
	var fl, fm, aO, fn, fo, fp, fq, aP, fr, fs, ft, fu, aQ, fv, fw, fx int32
	var fy, aR, fz, fA, fB, fC, aS, fD, fE, fF, fG, aT, fH, fI, fJ, fK int32
	var aU, fL, fM, fN, fO, aV, fP, fQ, fR, fS, aW, fT, fU, fV, fW, aX int32
	var fX, fY, fZ, f0, aY, f1, f2, f3, f4, aZ, f5, f6, f7, f8, a0, f9 int32
	var ga, gb, gc, a1, gd, ge, gf, gg, a2, gh, gi, gj, gk, gl, gm, da int32
	var e, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC int32
	var gD, a3, I, p, gE, J, gF, K, gG, L, N, gH, gI, gJ, a4, gK int32
	var gL, gM, gN, a5, gO, gP, gQ, gR, a6, gS, gT, gU, gV, a7, gW, gX int32
	var gY, gZ, a8, g0, g1, g2, g3, a9, g4, g5, g6, g7, ba, g8, g9, ha int32
	var hb, bb, hc, hd, he, hf, bc, hg, hh, hi, hj, bd, hk, hl, hm, hn int32
	var be, ho, hp, hq, hr, bf, hs, ht, hu, hv, bg, hw, hx, hy, hz, bh int32
	var hA, hB, hC, hD, bi, hE, hF, hG, hH, hI, hJ, db, f, hK, hL, hM int32
	var hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, bj, O, q int32
	var h0, P, h1, Q, h2, R, S, h3, h4, h5, bk, h6, h7, h8, h9, bl int32
	var ia, ib, ic, id, bm, ie, ig, ih, ii, bn, ij, ik, il, im, bo, in int32
	var io, ip, iq, bp, ir, is, it, iu, bq, iv, iw, ix, iy, br, iz, iA int32
	var iB, iC, bs, iD, iE, iF, iG, bt, iH, iI, iJ, iK, bu, iL, iM, iN int32
	var iO, bv, iP, iQ, iR, iS, bw, iT, iU, iV, iW, bx, iX, iY, iZ, i0 int32
	var by, i1, i2, i3, i4, i5, i6, dc, g, i7, i8, i9, ja, jb, jc, jd int32
	var je, jf, jg, jh, ji, jj, jk, jl, jm, bz, T, r, jn, U, jo, V int32
	var jp, W, X, jq, jr, js, bA, jt, ju, jv, jw, bB, jx, jy, jz, jA int32
	var bC, jB, jC, jD, jE, bD, jF, jG, jH, jI, bE, jJ, jK, jL, jM, bF int32
	var jN, jO, jP, jQ, bG, jR, jS, jT, jU, bH, jV, jW, jX, jY, bI, jZ int32
	var j0, j1, j2, bJ, j3, j4, j5, j6, bK, j7, j8, j9, ka, bL, kb, kc int32
	var kd, ke, bM, kf, kg, kh, ki, bN, kj, kk, kl, km, bO, kn, ko, kp int32
	var kq, kr, ks, dd, h, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD int32
	var kE, kF, kG, kH, kI, bP, Y, s, kJ, Z, kK, aa, kL, ab, ac, kM int32
	var kN, kO, bQ, kP, kQ, kR, kS, bR, kT, kU, kV, kW, bS, kX, kY, kZ int32
	var k0, bT, k1, k2, k3, k4, bU, k5, k6, k7, k8, bV, k9, la, lb, lc int32
	var bW, ld, le, lf, lg, bX, lh, li, lj, lk, bY, ll, lm, ln, lo, bZ int32
	var lp, lq, lr, ls, b0, lt, lu, lv, lw, b1, lx, ly, lz, lA, b2, lB int32
	var lC, lD, lE, b3, lF, lG, lH, lI, b4, lJ, lK, lL, lM, lN, lO, de int32
	var i, lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l3, l4, l5, l6 int32
	var l7, b5, ad, t, l8, ae, l9, af, ma, ag, ah, mb, mc, md, b6, me int32
	var mf, mg, mh, b7, mi, mj, mk, ml, b8, mm, mn, mo, mp, b9, mq, mr int32
	var ms, mt, ca, mu, mv, mw, mx, cb, my, mz, mA, mB, cc, mC, mD, mE int32
	var mF, cd, mG, mH, mI, mJ, ce, mK, mL, mM, mN, cf, mO, mP, mQ, mR int32
	var cg, mS, mT, mU, mV, ch, mW, mX, mY, mZ, ci, m0, m1, m2, m3, cj int32
	var m4, m5, m6, m7, ck, m8, m9, na, nb, nc, nd, df, j, ne, nf, ng int32
	var nh, ni, nj, nk, nl, nm, nn, no, np, nq, nr, ns, nt, cl, ai, u int32
	var nu, aj, nv, ak, nw, al, am, nx, ny, nz, cm, nA, nB, nC, nD, cn int32
	var nE, nF, nG, nH, co, nI, nJ, nK, nL, cp, nM, nN, nO, nP, cq, nQ int32
	var nR, nS, nT, cr, nU, nV, nW, nX, cs, nY, nZ, n0, n1, ct, n2, n3 int32
	var n4, n5, cu, n6, n7, n8, n9, cv, oa, ob, oc, od, cw, oe, of, og int32
	var oh, cx, oi, oj, ok, ol, cy, om, on, oo, op, cz, oq, or, os, ot int32
	var cA, ou, ov, ow, ox, oy, oz, dg, k, oA, oB, oC, oD, oE, oF, oG int32
	var oH, oI, oJ, oK, oL, oM, oN, oO, oP, cB, an, v, oQ, ao, oR, ap int32
	var oS, aq, ar, oT, oU, oV, cC, oW, oX, oY, oZ, cD, o0, o1, o2, o3 int32
	var cE, o4, o5, o6, o7, cF, o8, o9, pa, pb, cG, pc, pd, pe, pf, cH int32
	var pg, ph, pi, pj, cI, pk, pl, pm, pn, cJ, po, pp, pq, pr, cK, ps int32
	var pt, pu, pv, cL, pw, px, py, pz, cM, pA, pB, pC, pD, cN, pE, pF int32
	var pG, pH, cO, pI, pJ, pK, pL, cP, pM, pN, pO, pP, cQ, pQ, pR, pS int32
	var pT, pU, pV, dn, dx, dh, l, pW, pX, pY, pZ, p0, p1, p2, p3, p4 int32
	var p5, p6, p7, p8, p9, qa, qb, cR, as, w, qc, at, qd, au, qe, av int32
	var aw, qf, qg, qh, cS, qi, qj, qk, ql, cT, qm, qn, qo, qp, cU, qq int32
	var qr, qs, qt, cV, qu, qv, qw, qx, cW, qy, qz, qA, qB, cX, qC, qD int32
	var qE, qF, cY, qG, qH, qI, qJ, cZ, qK, qL, qM, qN, c0, qO, qP, qQ int32
	var qR, c1, qS, qT, qU, qV, c2, qW, qX, qY, qZ, c3, q0, q1, q2, q3 int32
	var c4, q4, q5, q6, q7, c5, q8, q9, ra, rb, c6, rc, rd, re, rf, rg int32
	var rh, dy int32
	var ri, rj, rk, rl, rm, rn, ro, rp, rq, rr int64
	dz = m.G0
	x = dz - 16
	m.G0 = x
	b = l0 + 128
	base.MemoryCopy(m, b, int32(23720776), int32(4168))
	do = 72
	if do <= l2 {
		dp = do
	} else {
		dp = l2
	}
	c7 = l1 + dp
	di = l1
	dj = 0
	for {
		dq = b + dj
		dA = *(*int32)(unsafe.Add(a, uint32(dq)))
		dr = di + 1
		if uint32(dr) < uint32(c7) {
			dk = dr
		} else {
			dk = l1
		}
		dB = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
		dC = int32(*(*uint8)(unsafe.Add(a, uint32(di))))
		ds = dk + 1
		if uint32(ds) < uint32(c7) {
			dl = ds
		} else {
			dl = l1
		}
		dD = int32(*(*uint8)(unsafe.Add(a, uint32(dl))))
		dt = dl + 1
		if uint32(dt) < uint32(c7) {
			dm = dt
		} else {
			dm = l1
		}
		dE = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
		*(*int32)(unsafe.Add(a, uint32(dq))) = dA ^ ((dB<<8|dC<<16|dD)<<8 | dE)
		du = dm + 1
		if uint32(du) < uint32(c7) {
			dv = du
		} else {
			dv = l1
		}
		dw = dj + 4
		if dw != 72 {
			di = dv
			dj = dw
			continue
		}
		break
		break
	}
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 0
	c8 = x + 8
	c = l0 + 200
	dF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dL = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dN = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(b)))
	dU = *(*int32)(unsafe.Add(a, uint32(c8)))
	ax = dT ^ dU
	y = 14
	n = 1020
	dV = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ax)>>(uint(y)%32))&n)+1024))
	z = 22
	dW = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ax)>>(uint(z)%32))&n)))
	A = 6
	dX = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ax)>>(uint(A)%32))&n)+2048))
	B = 255
	C = 2
	dY = *(*int32)(unsafe.Add(a, uint32(c+ax&B<<(uint(C)%32))+3072))
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	ay = dV + dW ^ dX + dY ^ (dZ ^ d0)
	d1 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ay)>>(uint(y)%32))&n)+1024))
	d2 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ay)>>(uint(z)%32))&n)))
	d3 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ay)>>(uint(A)%32))&n)+2048))
	d4 = *(*int32)(unsafe.Add(a, uint32(c+ay&B<<(uint(C)%32))+3072))
	az = dS ^ (d1 + d2 ^ d3 + d4) ^ ax
	d5 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(az)>>(uint(y)%32))&n)+1024))
	d6 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(az)>>(uint(z)%32))&n)))
	d7 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(az)>>(uint(A)%32))&n)+2048))
	d8 = *(*int32)(unsafe.Add(a, uint32(c+az&B<<(uint(C)%32))+3072))
	aA = dR ^ (d5 + d6 ^ d7 + d8) ^ ay
	d9 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aA)>>(uint(y)%32))&n)+1024))
	ea = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aA)>>(uint(z)%32))&n)))
	eb = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aA)>>(uint(A)%32))&n)+2048))
	ec = *(*int32)(unsafe.Add(a, uint32(c+aA&B<<(uint(C)%32))+3072))
	aB = dQ ^ (d9 + ea ^ eb + ec) ^ az
	ed = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aB)>>(uint(y)%32))&n)+1024))
	ee = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aB)>>(uint(z)%32))&n)))
	ef = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aB)>>(uint(A)%32))&n)+2048))
	eg = *(*int32)(unsafe.Add(a, uint32(c+aB&B<<(uint(C)%32))+3072))
	aC = dP ^ (ed + ee ^ ef + eg) ^ aA
	eh = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aC)>>(uint(y)%32))&n)+1024))
	ei = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aC)>>(uint(z)%32))&n)))
	ej = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aC)>>(uint(A)%32))&n)+2048))
	ek = *(*int32)(unsafe.Add(a, uint32(c+aC&B<<(uint(C)%32))+3072))
	aD = dO ^ (eh + ei ^ ej + ek) ^ aB
	el = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aD)>>(uint(y)%32))&n)+1024))
	em = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aD)>>(uint(z)%32))&n)))
	en = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aD)>>(uint(A)%32))&n)+2048))
	eo = *(*int32)(unsafe.Add(a, uint32(c+aD&B<<(uint(C)%32))+3072))
	aE = dN ^ (el + em ^ en + eo) ^ aC
	ep = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aE)>>(uint(y)%32))&n)+1024))
	eq = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aE)>>(uint(z)%32))&n)))
	er = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aE)>>(uint(A)%32))&n)+2048))
	es = *(*int32)(unsafe.Add(a, uint32(c+aE&B<<(uint(C)%32))+3072))
	aF = dM ^ (ep + eq ^ er + es) ^ aD
	et = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aF)>>(uint(y)%32))&n)+1024))
	eu = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aF)>>(uint(z)%32))&n)))
	ev = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aF)>>(uint(A)%32))&n)+2048))
	ew = *(*int32)(unsafe.Add(a, uint32(c+aF&B<<(uint(C)%32))+3072))
	aG = dL ^ (et + eu ^ ev + ew) ^ aE
	ex = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aG)>>(uint(y)%32))&n)+1024))
	ey = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aG)>>(uint(z)%32))&n)))
	ez = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aG)>>(uint(A)%32))&n)+2048))
	eA = *(*int32)(unsafe.Add(a, uint32(c+aG&B<<(uint(C)%32))+3072))
	aH = dK ^ (ex + ey ^ ez + eA) ^ aF
	eB = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aH)>>(uint(y)%32))&n)+1024))
	eC = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aH)>>(uint(z)%32))&n)))
	eD = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aH)>>(uint(A)%32))&n)+2048))
	eE = *(*int32)(unsafe.Add(a, uint32(c+aH&B<<(uint(C)%32))+3072))
	aI = dJ ^ (eB + eC ^ eD + eE) ^ aG
	eF = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aI)>>(uint(y)%32))&n)+1024))
	eG = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aI)>>(uint(z)%32))&n)))
	eH = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aI)>>(uint(A)%32))&n)+2048))
	eI = *(*int32)(unsafe.Add(a, uint32(c+aI&B<<(uint(C)%32))+3072))
	aJ = dI ^ (eF + eG ^ eH + eI) ^ aH
	eJ = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aJ)>>(uint(y)%32))&n)+1024))
	eK = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aJ)>>(uint(z)%32))&n)))
	eL = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aJ)>>(uint(A)%32))&n)+2048))
	eM = *(*int32)(unsafe.Add(a, uint32(c+aJ&B<<(uint(C)%32))+3072))
	aK = dH ^ (eJ + eK ^ eL + eM) ^ aI
	eN = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aK)>>(uint(y)%32))&n)+1024))
	eO = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aK)>>(uint(z)%32))&n)))
	eP = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aK)>>(uint(A)%32))&n)+2048))
	eQ = *(*int32)(unsafe.Add(a, uint32(c+aK&B<<(uint(C)%32))+3072))
	aL = dG ^ (eN + eO ^ eP + eQ) ^ aJ
	eR = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aL)>>(uint(y)%32))&n)+1024))
	eS = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aL)>>(uint(z)%32))&n)))
	eT = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aL)>>(uint(A)%32))&n)+2048))
	eU = *(*int32)(unsafe.Add(a, uint32(c+aL&B<<(uint(C)%32))+3072))
	aM = dF ^ (eR + eS ^ eT + eU) ^ aK
	eV = *(*int32)(unsafe.Add(a, uint32(c+aM&B<<(uint(C)%32))+3072))
	eW = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aM)>>(uint(A)%32))&n)+2048))
	eX = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aM)>>(uint(y)%32))&n)+1024))
	eY = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aM)>>(uint(z)%32))&n)))
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(c8))) = e0 ^ aM
	*(*int32)(unsafe.Add(a, uint32(c8)+4)) = eZ ^ (eV + (eW ^ (eY + eX))) ^ aL
	ri = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = ri
	c9 = x + 8
	d = l0 + 200
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	fa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	fb = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fe = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ff = *(*int32)(unsafe.Add(a, uint32(b)))
	fg = *(*int32)(unsafe.Add(a, uint32(c9)))
	aN = ff ^ fg
	D = 14
	o = 1020
	fh = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aN)>>(uint(D)%32))&o)+1024))
	E = 22
	fi = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aN)>>(uint(E)%32))&o)))
	F = 6
	fj = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aN)>>(uint(F)%32))&o)+2048))
	G = 255
	H = 2
	fk = *(*int32)(unsafe.Add(a, uint32(d+aN&G<<(uint(H)%32))+3072))
	fl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	aO = fh + fi ^ fj + fk ^ (fl ^ fm)
	fn = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aO)>>(uint(D)%32))&o)+1024))
	fo = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aO)>>(uint(E)%32))&o)))
	fp = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aO)>>(uint(F)%32))&o)+2048))
	fq = *(*int32)(unsafe.Add(a, uint32(d+aO&G<<(uint(H)%32))+3072))
	aP = fe ^ (fn + fo ^ fp + fq) ^ aN
	fr = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aP)>>(uint(D)%32))&o)+1024))
	fs = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aP)>>(uint(E)%32))&o)))
	ft = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aP)>>(uint(F)%32))&o)+2048))
	fu = *(*int32)(unsafe.Add(a, uint32(d+aP&G<<(uint(H)%32))+3072))
	aQ = fd ^ (fr + fs ^ ft + fu) ^ aO
	fv = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aQ)>>(uint(D)%32))&o)+1024))
	fw = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aQ)>>(uint(E)%32))&o)))
	fx = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aQ)>>(uint(F)%32))&o)+2048))
	fy = *(*int32)(unsafe.Add(a, uint32(d+aQ&G<<(uint(H)%32))+3072))
	aR = fc ^ (fv + fw ^ fx + fy) ^ aP
	fz = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aR)>>(uint(D)%32))&o)+1024))
	fA = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aR)>>(uint(E)%32))&o)))
	fB = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aR)>>(uint(F)%32))&o)+2048))
	fC = *(*int32)(unsafe.Add(a, uint32(d+aR&G<<(uint(H)%32))+3072))
	aS = fb ^ (fz + fA ^ fB + fC) ^ aQ
	fD = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aS)>>(uint(D)%32))&o)+1024))
	fE = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aS)>>(uint(E)%32))&o)))
	fF = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aS)>>(uint(F)%32))&o)+2048))
	fG = *(*int32)(unsafe.Add(a, uint32(d+aS&G<<(uint(H)%32))+3072))
	aT = fa ^ (fD + fE ^ fF + fG) ^ aR
	fH = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aT)>>(uint(D)%32))&o)+1024))
	fI = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aT)>>(uint(E)%32))&o)))
	fJ = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aT)>>(uint(F)%32))&o)+2048))
	fK = *(*int32)(unsafe.Add(a, uint32(d+aT&G<<(uint(H)%32))+3072))
	aU = e9 ^ (fH + fI ^ fJ + fK) ^ aS
	fL = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aU)>>(uint(D)%32))&o)+1024))
	fM = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aU)>>(uint(E)%32))&o)))
	fN = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aU)>>(uint(F)%32))&o)+2048))
	fO = *(*int32)(unsafe.Add(a, uint32(d+aU&G<<(uint(H)%32))+3072))
	aV = e8 ^ (fL + fM ^ fN + fO) ^ aT
	fP = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aV)>>(uint(D)%32))&o)+1024))
	fQ = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aV)>>(uint(E)%32))&o)))
	fR = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aV)>>(uint(F)%32))&o)+2048))
	fS = *(*int32)(unsafe.Add(a, uint32(d+aV&G<<(uint(H)%32))+3072))
	aW = e7 ^ (fP + fQ ^ fR + fS) ^ aU
	fT = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aW)>>(uint(D)%32))&o)+1024))
	fU = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aW)>>(uint(E)%32))&o)))
	fV = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aW)>>(uint(F)%32))&o)+2048))
	fW = *(*int32)(unsafe.Add(a, uint32(d+aW&G<<(uint(H)%32))+3072))
	aX = e6 ^ (fT + fU ^ fV + fW) ^ aV
	fX = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aX)>>(uint(D)%32))&o)+1024))
	fY = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aX)>>(uint(E)%32))&o)))
	fZ = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aX)>>(uint(F)%32))&o)+2048))
	f0 = *(*int32)(unsafe.Add(a, uint32(d+aX&G<<(uint(H)%32))+3072))
	aY = e5 ^ (fX + fY ^ fZ + f0) ^ aW
	f1 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aY)>>(uint(D)%32))&o)+1024))
	f2 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aY)>>(uint(E)%32))&o)))
	f3 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aY)>>(uint(F)%32))&o)+2048))
	f4 = *(*int32)(unsafe.Add(a, uint32(d+aY&G<<(uint(H)%32))+3072))
	aZ = e4 ^ (f1 + f2 ^ f3 + f4) ^ aX
	f5 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aZ)>>(uint(D)%32))&o)+1024))
	f6 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aZ)>>(uint(E)%32))&o)))
	f7 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aZ)>>(uint(F)%32))&o)+2048))
	f8 = *(*int32)(unsafe.Add(a, uint32(d+aZ&G<<(uint(H)%32))+3072))
	a0 = e3 ^ (f5 + f6 ^ f7 + f8) ^ aY
	f9 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(a0)>>(uint(D)%32))&o)+1024))
	ga = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(a0)>>(uint(E)%32))&o)))
	gb = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(a0)>>(uint(F)%32))&o)+2048))
	gc = *(*int32)(unsafe.Add(a, uint32(d+a0&G<<(uint(H)%32))+3072))
	a1 = e2 ^ (f9 + ga ^ gb + gc) ^ aZ
	gd = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(a1)>>(uint(D)%32))&o)+1024))
	ge = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(a1)>>(uint(E)%32))&o)))
	gf = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(a1)>>(uint(F)%32))&o)+2048))
	gg = *(*int32)(unsafe.Add(a, uint32(d+a1&G<<(uint(H)%32))+3072))
	a2 = e1 ^ (gd + ge ^ gf + gg) ^ a0
	gh = *(*int32)(unsafe.Add(a, uint32(d+a2&G<<(uint(H)%32))+3072))
	gi = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(a2)>>(uint(F)%32))&o)+2048))
	gj = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(a2)>>(uint(D)%32))&o)+1024))
	gk = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(a2)>>(uint(E)%32))&o)))
	gl = *(*int32)(unsafe.Add(a, uint32(b)+64))
	gm = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(c9))) = gm ^ a2
	*(*int32)(unsafe.Add(a, uint32(c9)+4)) = gl ^ (gh + (gi ^ (gk + gj))) ^ a1
	rj = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = rj
	da = x + 8
	e = l0 + 200
	gn = *(*int32)(unsafe.Add(a, uint32(b)+60))
	gp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	gr = *(*int32)(unsafe.Add(a, uint32(b)+48))
	gs = *(*int32)(unsafe.Add(a, uint32(b)+44))
	gt = *(*int32)(unsafe.Add(a, uint32(b)+40))
	gu = *(*int32)(unsafe.Add(a, uint32(b)+36))
	gv = *(*int32)(unsafe.Add(a, uint32(b)+32))
	gw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	gx = *(*int32)(unsafe.Add(a, uint32(b)+24))
	gy = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gC = *(*int32)(unsafe.Add(a, uint32(b)))
	gD = *(*int32)(unsafe.Add(a, uint32(da)))
	a3 = gC ^ gD
	I = 14
	p = 1020
	gE = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a3)>>(uint(I)%32))&p)+1024))
	J = 22
	gF = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a3)>>(uint(J)%32))&p)))
	K = 6
	gG = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a3)>>(uint(K)%32))&p)+2048))
	L = 255
	N = 2
	gH = *(*int32)(unsafe.Add(a, uint32(e+a3&L<<(uint(N)%32))+3072))
	gI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(da)+4))
	a4 = gE + gF ^ gG + gH ^ (gI ^ gJ)
	gK = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a4)>>(uint(I)%32))&p)+1024))
	gL = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a4)>>(uint(J)%32))&p)))
	gM = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a4)>>(uint(K)%32))&p)+2048))
	gN = *(*int32)(unsafe.Add(a, uint32(e+a4&L<<(uint(N)%32))+3072))
	a5 = gB ^ (gK + gL ^ gM + gN) ^ a3
	gO = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a5)>>(uint(I)%32))&p)+1024))
	gP = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a5)>>(uint(J)%32))&p)))
	gQ = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a5)>>(uint(K)%32))&p)+2048))
	gR = *(*int32)(unsafe.Add(a, uint32(e+a5&L<<(uint(N)%32))+3072))
	a6 = gA ^ (gO + gP ^ gQ + gR) ^ a4
	gS = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a6)>>(uint(I)%32))&p)+1024))
	gT = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a6)>>(uint(J)%32))&p)))
	gU = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a6)>>(uint(K)%32))&p)+2048))
	gV = *(*int32)(unsafe.Add(a, uint32(e+a6&L<<(uint(N)%32))+3072))
	a7 = gz ^ (gS + gT ^ gU + gV) ^ a5
	gW = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a7)>>(uint(I)%32))&p)+1024))
	gX = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a7)>>(uint(J)%32))&p)))
	gY = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a7)>>(uint(K)%32))&p)+2048))
	gZ = *(*int32)(unsafe.Add(a, uint32(e+a7&L<<(uint(N)%32))+3072))
	a8 = gy ^ (gW + gX ^ gY + gZ) ^ a6
	g0 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a8)>>(uint(I)%32))&p)+1024))
	g1 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a8)>>(uint(J)%32))&p)))
	g2 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a8)>>(uint(K)%32))&p)+2048))
	g3 = *(*int32)(unsafe.Add(a, uint32(e+a8&L<<(uint(N)%32))+3072))
	a9 = gx ^ (g0 + g1 ^ g2 + g3) ^ a7
	g4 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a9)>>(uint(I)%32))&p)+1024))
	g5 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a9)>>(uint(J)%32))&p)))
	g6 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a9)>>(uint(K)%32))&p)+2048))
	g7 = *(*int32)(unsafe.Add(a, uint32(e+a9&L<<(uint(N)%32))+3072))
	ba = gw ^ (g4 + g5 ^ g6 + g7) ^ a8
	g8 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ba)>>(uint(I)%32))&p)+1024))
	g9 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ba)>>(uint(J)%32))&p)))
	ha = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ba)>>(uint(K)%32))&p)+2048))
	hb = *(*int32)(unsafe.Add(a, uint32(e+ba&L<<(uint(N)%32))+3072))
	bb = gv ^ (g8 + g9 ^ ha + hb) ^ a9
	hc = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bb)>>(uint(I)%32))&p)+1024))
	hd = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bb)>>(uint(J)%32))&p)))
	he = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bb)>>(uint(K)%32))&p)+2048))
	hf = *(*int32)(unsafe.Add(a, uint32(e+bb&L<<(uint(N)%32))+3072))
	bc = gu ^ (hc + hd ^ he + hf) ^ ba
	hg = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bc)>>(uint(I)%32))&p)+1024))
	hh = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bc)>>(uint(J)%32))&p)))
	hi = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bc)>>(uint(K)%32))&p)+2048))
	hj = *(*int32)(unsafe.Add(a, uint32(e+bc&L<<(uint(N)%32))+3072))
	bd = gt ^ (hg + hh ^ hi + hj) ^ bb
	hk = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bd)>>(uint(I)%32))&p)+1024))
	hl = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bd)>>(uint(J)%32))&p)))
	hm = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bd)>>(uint(K)%32))&p)+2048))
	hn = *(*int32)(unsafe.Add(a, uint32(e+bd&L<<(uint(N)%32))+3072))
	be = gs ^ (hk + hl ^ hm + hn) ^ bc
	ho = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(be)>>(uint(I)%32))&p)+1024))
	hp = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(be)>>(uint(J)%32))&p)))
	hq = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(be)>>(uint(K)%32))&p)+2048))
	hr = *(*int32)(unsafe.Add(a, uint32(e+be&L<<(uint(N)%32))+3072))
	bf = gr ^ (ho + hp ^ hq + hr) ^ bd
	hs = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bf)>>(uint(I)%32))&p)+1024))
	ht = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bf)>>(uint(J)%32))&p)))
	hu = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bf)>>(uint(K)%32))&p)+2048))
	hv = *(*int32)(unsafe.Add(a, uint32(e+bf&L<<(uint(N)%32))+3072))
	bg = gq ^ (hs + ht ^ hu + hv) ^ be
	hw = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bg)>>(uint(I)%32))&p)+1024))
	hx = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bg)>>(uint(J)%32))&p)))
	hy = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bg)>>(uint(K)%32))&p)+2048))
	hz = *(*int32)(unsafe.Add(a, uint32(e+bg&L<<(uint(N)%32))+3072))
	bh = gp ^ (hw + hx ^ hy + hz) ^ bf
	hA = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bh)>>(uint(I)%32))&p)+1024))
	hB = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bh)>>(uint(J)%32))&p)))
	hC = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bh)>>(uint(K)%32))&p)+2048))
	hD = *(*int32)(unsafe.Add(a, uint32(e+bh&L<<(uint(N)%32))+3072))
	bi = gn ^ (hA + hB ^ hC + hD) ^ bg
	hE = *(*int32)(unsafe.Add(a, uint32(e+bi&L<<(uint(N)%32))+3072))
	hF = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bi)>>(uint(K)%32))&p)+2048))
	hG = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bi)>>(uint(I)%32))&p)+1024))
	hH = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bi)>>(uint(J)%32))&p)))
	hI = *(*int32)(unsafe.Add(a, uint32(b)+64))
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(da))) = hJ ^ bi
	*(*int32)(unsafe.Add(a, uint32(da)+4)) = hI ^ (hE + (hF ^ (hH + hG))) ^ bh
	rk = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = rk
	db = x + 8
	f = l0 + 200
	hK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hN = *(*int32)(unsafe.Add(a, uint32(b)+48))
	hO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	hP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	hR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	hS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	hT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	hU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	hV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	hW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	hY = *(*int32)(unsafe.Add(a, uint32(b)))
	hZ = *(*int32)(unsafe.Add(a, uint32(db)))
	bj = hY ^ hZ
	O = 14
	q = 1020
	h0 = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bj)>>(uint(O)%32))&q)+1024))
	P = 22
	h1 = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bj)>>(uint(P)%32))&q)))
	Q = 6
	h2 = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bj)>>(uint(Q)%32))&q)+2048))
	R = 255
	S = 2
	h3 = *(*int32)(unsafe.Add(a, uint32(f+bj&R<<(uint(S)%32))+3072))
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h5 = *(*int32)(unsafe.Add(a, uint32(db)+4))
	bk = h0 + h1 ^ h2 + h3 ^ (h4 ^ h5)
	h6 = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bk)>>(uint(O)%32))&q)+1024))
	h7 = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bk)>>(uint(P)%32))&q)))
	h8 = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bk)>>(uint(Q)%32))&q)+2048))
	h9 = *(*int32)(unsafe.Add(a, uint32(f+bk&R<<(uint(S)%32))+3072))
	bl = hX ^ (h6 + h7 ^ h8 + h9) ^ bj
	ia = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bl)>>(uint(O)%32))&q)+1024))
	ib = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bl)>>(uint(P)%32))&q)))
	ic = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bl)>>(uint(Q)%32))&q)+2048))
	id = *(*int32)(unsafe.Add(a, uint32(f+bl&R<<(uint(S)%32))+3072))
	bm = hW ^ (ia + ib ^ ic + id) ^ bk
	ie = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bm)>>(uint(O)%32))&q)+1024))
	ig = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bm)>>(uint(P)%32))&q)))
	ih = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bm)>>(uint(Q)%32))&q)+2048))
	ii = *(*int32)(unsafe.Add(a, uint32(f+bm&R<<(uint(S)%32))+3072))
	bn = hV ^ (ie + ig ^ ih + ii) ^ bl
	ij = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bn)>>(uint(O)%32))&q)+1024))
	ik = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bn)>>(uint(P)%32))&q)))
	il = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bn)>>(uint(Q)%32))&q)+2048))
	im = *(*int32)(unsafe.Add(a, uint32(f+bn&R<<(uint(S)%32))+3072))
	bo = hU ^ (ij + ik ^ il + im) ^ bm
	in = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bo)>>(uint(O)%32))&q)+1024))
	io = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bo)>>(uint(P)%32))&q)))
	ip = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bo)>>(uint(Q)%32))&q)+2048))
	iq = *(*int32)(unsafe.Add(a, uint32(f+bo&R<<(uint(S)%32))+3072))
	bp = hT ^ (in + io ^ ip + iq) ^ bn
	ir = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bp)>>(uint(O)%32))&q)+1024))
	is = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bp)>>(uint(P)%32))&q)))
	it = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bp)>>(uint(Q)%32))&q)+2048))
	iu = *(*int32)(unsafe.Add(a, uint32(f+bp&R<<(uint(S)%32))+3072))
	bq = hS ^ (ir + is ^ it + iu) ^ bo
	iv = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bq)>>(uint(O)%32))&q)+1024))
	iw = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bq)>>(uint(P)%32))&q)))
	ix = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bq)>>(uint(Q)%32))&q)+2048))
	iy = *(*int32)(unsafe.Add(a, uint32(f+bq&R<<(uint(S)%32))+3072))
	br = hR ^ (iv + iw ^ ix + iy) ^ bp
	iz = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(br)>>(uint(O)%32))&q)+1024))
	iA = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(br)>>(uint(P)%32))&q)))
	iB = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(br)>>(uint(Q)%32))&q)+2048))
	iC = *(*int32)(unsafe.Add(a, uint32(f+br&R<<(uint(S)%32))+3072))
	bs = hQ ^ (iz + iA ^ iB + iC) ^ bq
	iD = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bs)>>(uint(O)%32))&q)+1024))
	iE = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bs)>>(uint(P)%32))&q)))
	iF = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bs)>>(uint(Q)%32))&q)+2048))
	iG = *(*int32)(unsafe.Add(a, uint32(f+bs&R<<(uint(S)%32))+3072))
	bt = hP ^ (iD + iE ^ iF + iG) ^ br
	iH = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bt)>>(uint(O)%32))&q)+1024))
	iI = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bt)>>(uint(P)%32))&q)))
	iJ = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bt)>>(uint(Q)%32))&q)+2048))
	iK = *(*int32)(unsafe.Add(a, uint32(f+bt&R<<(uint(S)%32))+3072))
	bu = hO ^ (iH + iI ^ iJ + iK) ^ bs
	iL = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bu)>>(uint(O)%32))&q)+1024))
	iM = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bu)>>(uint(P)%32))&q)))
	iN = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bu)>>(uint(Q)%32))&q)+2048))
	iO = *(*int32)(unsafe.Add(a, uint32(f+bu&R<<(uint(S)%32))+3072))
	bv = hN ^ (iL + iM ^ iN + iO) ^ bt
	iP = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bv)>>(uint(O)%32))&q)+1024))
	iQ = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bv)>>(uint(P)%32))&q)))
	iR = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bv)>>(uint(Q)%32))&q)+2048))
	iS = *(*int32)(unsafe.Add(a, uint32(f+bv&R<<(uint(S)%32))+3072))
	bw = hM ^ (iP + iQ ^ iR + iS) ^ bu
	iT = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bw)>>(uint(O)%32))&q)+1024))
	iU = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bw)>>(uint(P)%32))&q)))
	iV = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bw)>>(uint(Q)%32))&q)+2048))
	iW = *(*int32)(unsafe.Add(a, uint32(f+bw&R<<(uint(S)%32))+3072))
	bx = hL ^ (iT + iU ^ iV + iW) ^ bv
	iX = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bx)>>(uint(O)%32))&q)+1024))
	iY = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bx)>>(uint(P)%32))&q)))
	iZ = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bx)>>(uint(Q)%32))&q)+2048))
	i0 = *(*int32)(unsafe.Add(a, uint32(f+bx&R<<(uint(S)%32))+3072))
	by = hK ^ (iX + iY ^ iZ + i0) ^ bw
	i1 = *(*int32)(unsafe.Add(a, uint32(f+by&R<<(uint(S)%32))+3072))
	i2 = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(by)>>(uint(Q)%32))&q)+2048))
	i3 = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(by)>>(uint(O)%32))&q)+1024))
	i4 = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(by)>>(uint(P)%32))&q)))
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(db))) = i6 ^ by
	*(*int32)(unsafe.Add(a, uint32(db)+4)) = i5 ^ (i1 + (i2 ^ (i4 + i3))) ^ bx
	rl = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = rl
	dc = x + 8
	g = l0 + 200
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ja = *(*int32)(unsafe.Add(a, uint32(b)+48))
	jb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	jc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jd = *(*int32)(unsafe.Add(a, uint32(b)+36))
	je = *(*int32)(unsafe.Add(a, uint32(b)+32))
	jf = *(*int32)(unsafe.Add(a, uint32(b)+28))
	jg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	jh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ji = *(*int32)(unsafe.Add(a, uint32(b)+16))
	jj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	jk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	jl = *(*int32)(unsafe.Add(a, uint32(b)))
	jm = *(*int32)(unsafe.Add(a, uint32(dc)))
	bz = jl ^ jm
	T = 14
	r = 1020
	jn = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bz)>>(uint(T)%32))&r)+1024))
	U = 22
	jo = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bz)>>(uint(U)%32))&r)))
	V = 6
	jp = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bz)>>(uint(V)%32))&r)+2048))
	W = 255
	X = 2
	jq = *(*int32)(unsafe.Add(a, uint32(g+bz&W<<(uint(X)%32))+3072))
	jr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	js = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	bA = jn + jo ^ jp + jq ^ (jr ^ js)
	jt = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bA)>>(uint(T)%32))&r)+1024))
	ju = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bA)>>(uint(U)%32))&r)))
	jv = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bA)>>(uint(V)%32))&r)+2048))
	jw = *(*int32)(unsafe.Add(a, uint32(g+bA&W<<(uint(X)%32))+3072))
	bB = jk ^ (jt + ju ^ jv + jw) ^ bz
	jx = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bB)>>(uint(T)%32))&r)+1024))
	jy = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bB)>>(uint(U)%32))&r)))
	jz = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bB)>>(uint(V)%32))&r)+2048))
	jA = *(*int32)(unsafe.Add(a, uint32(g+bB&W<<(uint(X)%32))+3072))
	bC = jj ^ (jx + jy ^ jz + jA) ^ bA
	jB = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bC)>>(uint(T)%32))&r)+1024))
	jC = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bC)>>(uint(U)%32))&r)))
	jD = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bC)>>(uint(V)%32))&r)+2048))
	jE = *(*int32)(unsafe.Add(a, uint32(g+bC&W<<(uint(X)%32))+3072))
	bD = ji ^ (jB + jC ^ jD + jE) ^ bB
	jF = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bD)>>(uint(T)%32))&r)+1024))
	jG = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bD)>>(uint(U)%32))&r)))
	jH = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bD)>>(uint(V)%32))&r)+2048))
	jI = *(*int32)(unsafe.Add(a, uint32(g+bD&W<<(uint(X)%32))+3072))
	bE = jh ^ (jF + jG ^ jH + jI) ^ bC
	jJ = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bE)>>(uint(T)%32))&r)+1024))
	jK = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bE)>>(uint(U)%32))&r)))
	jL = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bE)>>(uint(V)%32))&r)+2048))
	jM = *(*int32)(unsafe.Add(a, uint32(g+bE&W<<(uint(X)%32))+3072))
	bF = jg ^ (jJ + jK ^ jL + jM) ^ bD
	jN = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bF)>>(uint(T)%32))&r)+1024))
	jO = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bF)>>(uint(U)%32))&r)))
	jP = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bF)>>(uint(V)%32))&r)+2048))
	jQ = *(*int32)(unsafe.Add(a, uint32(g+bF&W<<(uint(X)%32))+3072))
	bG = jf ^ (jN + jO ^ jP + jQ) ^ bE
	jR = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bG)>>(uint(T)%32))&r)+1024))
	jS = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bG)>>(uint(U)%32))&r)))
	jT = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bG)>>(uint(V)%32))&r)+2048))
	jU = *(*int32)(unsafe.Add(a, uint32(g+bG&W<<(uint(X)%32))+3072))
	bH = je ^ (jR + jS ^ jT + jU) ^ bF
	jV = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bH)>>(uint(T)%32))&r)+1024))
	jW = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bH)>>(uint(U)%32))&r)))
	jX = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bH)>>(uint(V)%32))&r)+2048))
	jY = *(*int32)(unsafe.Add(a, uint32(g+bH&W<<(uint(X)%32))+3072))
	bI = jd ^ (jV + jW ^ jX + jY) ^ bG
	jZ = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bI)>>(uint(T)%32))&r)+1024))
	j0 = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bI)>>(uint(U)%32))&r)))
	j1 = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bI)>>(uint(V)%32))&r)+2048))
	j2 = *(*int32)(unsafe.Add(a, uint32(g+bI&W<<(uint(X)%32))+3072))
	bJ = jc ^ (jZ + j0 ^ j1 + j2) ^ bH
	j3 = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bJ)>>(uint(T)%32))&r)+1024))
	j4 = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bJ)>>(uint(U)%32))&r)))
	j5 = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bJ)>>(uint(V)%32))&r)+2048))
	j6 = *(*int32)(unsafe.Add(a, uint32(g+bJ&W<<(uint(X)%32))+3072))
	bK = jb ^ (j3 + j4 ^ j5 + j6) ^ bI
	j7 = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bK)>>(uint(T)%32))&r)+1024))
	j8 = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bK)>>(uint(U)%32))&r)))
	j9 = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bK)>>(uint(V)%32))&r)+2048))
	ka = *(*int32)(unsafe.Add(a, uint32(g+bK&W<<(uint(X)%32))+3072))
	bL = ja ^ (j7 + j8 ^ j9 + ka) ^ bJ
	kb = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bL)>>(uint(T)%32))&r)+1024))
	kc = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bL)>>(uint(U)%32))&r)))
	kd = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bL)>>(uint(V)%32))&r)+2048))
	ke = *(*int32)(unsafe.Add(a, uint32(g+bL&W<<(uint(X)%32))+3072))
	bM = i9 ^ (kb + kc ^ kd + ke) ^ bK
	kf = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bM)>>(uint(T)%32))&r)+1024))
	kg = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bM)>>(uint(U)%32))&r)))
	kh = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bM)>>(uint(V)%32))&r)+2048))
	ki = *(*int32)(unsafe.Add(a, uint32(g+bM&W<<(uint(X)%32))+3072))
	bN = i8 ^ (kf + kg ^ kh + ki) ^ bL
	kj = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bN)>>(uint(T)%32))&r)+1024))
	kk = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bN)>>(uint(U)%32))&r)))
	kl = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bN)>>(uint(V)%32))&r)+2048))
	km = *(*int32)(unsafe.Add(a, uint32(g+bN&W<<(uint(X)%32))+3072))
	bO = i7 ^ (kj + kk ^ kl + km) ^ bM
	kn = *(*int32)(unsafe.Add(a, uint32(g+bO&W<<(uint(X)%32))+3072))
	ko = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bO)>>(uint(V)%32))&r)+2048))
	kp = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bO)>>(uint(T)%32))&r)+1024))
	kq = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bO)>>(uint(U)%32))&r)))
	kr = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ks = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(dc))) = ks ^ bO
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = kr ^ (kn + (ko ^ (kq + kp))) ^ bN
	rm = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = rm
	dd = x + 8
	h = l0 + 200
	kt = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ku = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kv = *(*int32)(unsafe.Add(a, uint32(b)+52))
	kw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	kx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ky = *(*int32)(unsafe.Add(a, uint32(b)+40))
	kz = *(*int32)(unsafe.Add(a, uint32(b)+36))
	kA = *(*int32)(unsafe.Add(a, uint32(b)+32))
	kB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	kC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	kD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	kE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	kF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	kG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	kH = *(*int32)(unsafe.Add(a, uint32(b)))
	kI = *(*int32)(unsafe.Add(a, uint32(dd)))
	bP = kH ^ kI
	Y = 14
	s = 1020
	kJ = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bP)>>(uint(Y)%32))&s)+1024))
	Z = 22
	kK = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bP)>>(uint(Z)%32))&s)))
	aa = 6
	kL = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bP)>>(uint(aa)%32))&s)+2048))
	ab = 255
	ac = 2
	kM = *(*int32)(unsafe.Add(a, uint32(h+bP&ab<<(uint(ac)%32))+3072))
	kN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kO = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	bQ = kJ + kK ^ kL + kM ^ (kN ^ kO)
	kP = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bQ)>>(uint(Y)%32))&s)+1024))
	kQ = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bQ)>>(uint(Z)%32))&s)))
	kR = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bQ)>>(uint(aa)%32))&s)+2048))
	kS = *(*int32)(unsafe.Add(a, uint32(h+bQ&ab<<(uint(ac)%32))+3072))
	bR = kG ^ (kP + kQ ^ kR + kS) ^ bP
	kT = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bR)>>(uint(Y)%32))&s)+1024))
	kU = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bR)>>(uint(Z)%32))&s)))
	kV = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bR)>>(uint(aa)%32))&s)+2048))
	kW = *(*int32)(unsafe.Add(a, uint32(h+bR&ab<<(uint(ac)%32))+3072))
	bS = kF ^ (kT + kU ^ kV + kW) ^ bQ
	kX = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bS)>>(uint(Y)%32))&s)+1024))
	kY = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bS)>>(uint(Z)%32))&s)))
	kZ = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bS)>>(uint(aa)%32))&s)+2048))
	k0 = *(*int32)(unsafe.Add(a, uint32(h+bS&ab<<(uint(ac)%32))+3072))
	bT = kE ^ (kX + kY ^ kZ + k0) ^ bR
	k1 = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bT)>>(uint(Y)%32))&s)+1024))
	k2 = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bT)>>(uint(Z)%32))&s)))
	k3 = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bT)>>(uint(aa)%32))&s)+2048))
	k4 = *(*int32)(unsafe.Add(a, uint32(h+bT&ab<<(uint(ac)%32))+3072))
	bU = kD ^ (k1 + k2 ^ k3 + k4) ^ bS
	k5 = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bU)>>(uint(Y)%32))&s)+1024))
	k6 = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bU)>>(uint(Z)%32))&s)))
	k7 = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bU)>>(uint(aa)%32))&s)+2048))
	k8 = *(*int32)(unsafe.Add(a, uint32(h+bU&ab<<(uint(ac)%32))+3072))
	bV = kC ^ (k5 + k6 ^ k7 + k8) ^ bT
	k9 = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bV)>>(uint(Y)%32))&s)+1024))
	la = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bV)>>(uint(Z)%32))&s)))
	lb = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bV)>>(uint(aa)%32))&s)+2048))
	lc = *(*int32)(unsafe.Add(a, uint32(h+bV&ab<<(uint(ac)%32))+3072))
	bW = kB ^ (k9 + la ^ lb + lc) ^ bU
	ld = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bW)>>(uint(Y)%32))&s)+1024))
	le = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bW)>>(uint(Z)%32))&s)))
	lf = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bW)>>(uint(aa)%32))&s)+2048))
	lg = *(*int32)(unsafe.Add(a, uint32(h+bW&ab<<(uint(ac)%32))+3072))
	bX = kA ^ (ld + le ^ lf + lg) ^ bV
	lh = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bX)>>(uint(Y)%32))&s)+1024))
	li = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bX)>>(uint(Z)%32))&s)))
	lj = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bX)>>(uint(aa)%32))&s)+2048))
	lk = *(*int32)(unsafe.Add(a, uint32(h+bX&ab<<(uint(ac)%32))+3072))
	bY = kz ^ (lh + li ^ lj + lk) ^ bW
	ll = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bY)>>(uint(Y)%32))&s)+1024))
	lm = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bY)>>(uint(Z)%32))&s)))
	ln = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bY)>>(uint(aa)%32))&s)+2048))
	lo = *(*int32)(unsafe.Add(a, uint32(h+bY&ab<<(uint(ac)%32))+3072))
	bZ = ky ^ (ll + lm ^ ln + lo) ^ bX
	lp = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bZ)>>(uint(Y)%32))&s)+1024))
	lq = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bZ)>>(uint(Z)%32))&s)))
	lr = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bZ)>>(uint(aa)%32))&s)+2048))
	ls = *(*int32)(unsafe.Add(a, uint32(h+bZ&ab<<(uint(ac)%32))+3072))
	b0 = kx ^ (lp + lq ^ lr + ls) ^ bY
	lt = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(b0)>>(uint(Y)%32))&s)+1024))
	lu = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(b0)>>(uint(Z)%32))&s)))
	lv = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(b0)>>(uint(aa)%32))&s)+2048))
	lw = *(*int32)(unsafe.Add(a, uint32(h+b0&ab<<(uint(ac)%32))+3072))
	b1 = kw ^ (lt + lu ^ lv + lw) ^ bZ
	lx = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(b1)>>(uint(Y)%32))&s)+1024))
	ly = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(b1)>>(uint(Z)%32))&s)))
	lz = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(b1)>>(uint(aa)%32))&s)+2048))
	lA = *(*int32)(unsafe.Add(a, uint32(h+b1&ab<<(uint(ac)%32))+3072))
	b2 = kv ^ (lx + ly ^ lz + lA) ^ b0
	lB = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(b2)>>(uint(Y)%32))&s)+1024))
	lC = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(b2)>>(uint(Z)%32))&s)))
	lD = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(b2)>>(uint(aa)%32))&s)+2048))
	lE = *(*int32)(unsafe.Add(a, uint32(h+b2&ab<<(uint(ac)%32))+3072))
	b3 = ku ^ (lB + lC ^ lD + lE) ^ b1
	lF = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(b3)>>(uint(Y)%32))&s)+1024))
	lG = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(b3)>>(uint(Z)%32))&s)))
	lH = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(b3)>>(uint(aa)%32))&s)+2048))
	lI = *(*int32)(unsafe.Add(a, uint32(h+b3&ab<<(uint(ac)%32))+3072))
	b4 = kt ^ (lF + lG ^ lH + lI) ^ b2
	lJ = *(*int32)(unsafe.Add(a, uint32(h+b4&ab<<(uint(ac)%32))+3072))
	lK = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(b4)>>(uint(aa)%32))&s)+2048))
	lL = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(b4)>>(uint(Y)%32))&s)+1024))
	lM = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(b4)>>(uint(Z)%32))&s)))
	lN = *(*int32)(unsafe.Add(a, uint32(b)+64))
	lO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(dd))) = lO ^ b4
	*(*int32)(unsafe.Add(a, uint32(dd)+4)) = lN ^ (lJ + (lK ^ (lM + lL))) ^ b3
	rn = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = rn
	de = x + 8
	i = l0 + 200
	lP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	lQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	lR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	lS = *(*int32)(unsafe.Add(a, uint32(b)+48))
	lT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	lU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	lV = *(*int32)(unsafe.Add(a, uint32(b)+36))
	lW = *(*int32)(unsafe.Add(a, uint32(b)+32))
	lX = *(*int32)(unsafe.Add(a, uint32(b)+28))
	lY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	l3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	l4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l6 = *(*int32)(unsafe.Add(a, uint32(b)))
	l7 = *(*int32)(unsafe.Add(a, uint32(de)))
	b5 = l6 ^ l7
	ad = 14
	t = 1020
	l8 = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(b5)>>(uint(ad)%32))&t)+1024))
	ae = 22
	l9 = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(b5)>>(uint(ae)%32))&t)))
	af = 6
	ma = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(b5)>>(uint(af)%32))&t)+2048))
	ag = 255
	ah = 2
	mb = *(*int32)(unsafe.Add(a, uint32(i+b5&ag<<(uint(ah)%32))+3072))
	mc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	md = *(*int32)(unsafe.Add(a, uint32(de)+4))
	b6 = l8 + l9 ^ ma + mb ^ (mc ^ md)
	me = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(b6)>>(uint(ad)%32))&t)+1024))
	mf = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(b6)>>(uint(ae)%32))&t)))
	mg = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(b6)>>(uint(af)%32))&t)+2048))
	mh = *(*int32)(unsafe.Add(a, uint32(i+b6&ag<<(uint(ah)%32))+3072))
	b7 = l5 ^ (me + mf ^ mg + mh) ^ b5
	mi = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(b7)>>(uint(ad)%32))&t)+1024))
	mj = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(b7)>>(uint(ae)%32))&t)))
	mk = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(b7)>>(uint(af)%32))&t)+2048))
	ml = *(*int32)(unsafe.Add(a, uint32(i+b7&ag<<(uint(ah)%32))+3072))
	b8 = l4 ^ (mi + mj ^ mk + ml) ^ b6
	mm = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(b8)>>(uint(ad)%32))&t)+1024))
	mn = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(b8)>>(uint(ae)%32))&t)))
	mo = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(b8)>>(uint(af)%32))&t)+2048))
	mp = *(*int32)(unsafe.Add(a, uint32(i+b8&ag<<(uint(ah)%32))+3072))
	b9 = l3 ^ (mm + mn ^ mo + mp) ^ b7
	mq = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(b9)>>(uint(ad)%32))&t)+1024))
	mr = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(b9)>>(uint(ae)%32))&t)))
	ms = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(b9)>>(uint(af)%32))&t)+2048))
	mt = *(*int32)(unsafe.Add(a, uint32(i+b9&ag<<(uint(ah)%32))+3072))
	ca = lZ ^ (mq + mr ^ ms + mt) ^ b8
	mu = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(ca)>>(uint(ad)%32))&t)+1024))
	mv = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(ca)>>(uint(ae)%32))&t)))
	mw = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(ca)>>(uint(af)%32))&t)+2048))
	mx = *(*int32)(unsafe.Add(a, uint32(i+ca&ag<<(uint(ah)%32))+3072))
	cb = lY ^ (mu + mv ^ mw + mx) ^ b9
	my = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(cb)>>(uint(ad)%32))&t)+1024))
	mz = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(cb)>>(uint(ae)%32))&t)))
	mA = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(cb)>>(uint(af)%32))&t)+2048))
	mB = *(*int32)(unsafe.Add(a, uint32(i+cb&ag<<(uint(ah)%32))+3072))
	cc = lX ^ (my + mz ^ mA + mB) ^ ca
	mC = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(cc)>>(uint(ad)%32))&t)+1024))
	mD = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(cc)>>(uint(ae)%32))&t)))
	mE = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(cc)>>(uint(af)%32))&t)+2048))
	mF = *(*int32)(unsafe.Add(a, uint32(i+cc&ag<<(uint(ah)%32))+3072))
	cd = lW ^ (mC + mD ^ mE + mF) ^ cb
	mG = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(cd)>>(uint(ad)%32))&t)+1024))
	mH = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(cd)>>(uint(ae)%32))&t)))
	mI = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(cd)>>(uint(af)%32))&t)+2048))
	mJ = *(*int32)(unsafe.Add(a, uint32(i+cd&ag<<(uint(ah)%32))+3072))
	ce = lV ^ (mG + mH ^ mI + mJ) ^ cc
	mK = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(ce)>>(uint(ad)%32))&t)+1024))
	mL = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(ce)>>(uint(ae)%32))&t)))
	mM = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(ce)>>(uint(af)%32))&t)+2048))
	mN = *(*int32)(unsafe.Add(a, uint32(i+ce&ag<<(uint(ah)%32))+3072))
	cf = lU ^ (mK + mL ^ mM + mN) ^ cd
	mO = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(cf)>>(uint(ad)%32))&t)+1024))
	mP = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(cf)>>(uint(ae)%32))&t)))
	mQ = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(cf)>>(uint(af)%32))&t)+2048))
	mR = *(*int32)(unsafe.Add(a, uint32(i+cf&ag<<(uint(ah)%32))+3072))
	cg = lT ^ (mO + mP ^ mQ + mR) ^ ce
	mS = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(cg)>>(uint(ad)%32))&t)+1024))
	mT = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(cg)>>(uint(ae)%32))&t)))
	mU = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(cg)>>(uint(af)%32))&t)+2048))
	mV = *(*int32)(unsafe.Add(a, uint32(i+cg&ag<<(uint(ah)%32))+3072))
	ch = lS ^ (mS + mT ^ mU + mV) ^ cf
	mW = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(ch)>>(uint(ad)%32))&t)+1024))
	mX = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(ch)>>(uint(ae)%32))&t)))
	mY = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(ch)>>(uint(af)%32))&t)+2048))
	mZ = *(*int32)(unsafe.Add(a, uint32(i+ch&ag<<(uint(ah)%32))+3072))
	ci = lR ^ (mW + mX ^ mY + mZ) ^ cg
	m0 = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(ci)>>(uint(ad)%32))&t)+1024))
	m1 = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(ci)>>(uint(ae)%32))&t)))
	m2 = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(ci)>>(uint(af)%32))&t)+2048))
	m3 = *(*int32)(unsafe.Add(a, uint32(i+ci&ag<<(uint(ah)%32))+3072))
	cj = lQ ^ (m0 + m1 ^ m2 + m3) ^ ch
	m4 = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(cj)>>(uint(ad)%32))&t)+1024))
	m5 = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(cj)>>(uint(ae)%32))&t)))
	m6 = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(cj)>>(uint(af)%32))&t)+2048))
	m7 = *(*int32)(unsafe.Add(a, uint32(i+cj&ag<<(uint(ah)%32))+3072))
	ck = lP ^ (m4 + m5 ^ m6 + m7) ^ ci
	m8 = *(*int32)(unsafe.Add(a, uint32(i+ck&ag<<(uint(ah)%32))+3072))
	m9 = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(ck)>>(uint(af)%32))&t)+2048))
	na = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(ck)>>(uint(ad)%32))&t)+1024))
	nb = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(ck)>>(uint(ae)%32))&t)))
	nc = *(*int32)(unsafe.Add(a, uint32(b)+64))
	nd = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(de))) = nd ^ ck
	*(*int32)(unsafe.Add(a, uint32(de)+4)) = nc ^ (m8 + (m9 ^ (nb + na))) ^ cj
	ro = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ro
	df = x + 8
	j = l0 + 200
	ne = *(*int32)(unsafe.Add(a, uint32(b)+60))
	nf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ng = *(*int32)(unsafe.Add(a, uint32(b)+52))
	nh = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ni = *(*int32)(unsafe.Add(a, uint32(b)+44))
	nj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	nk = *(*int32)(unsafe.Add(a, uint32(b)+36))
	nl = *(*int32)(unsafe.Add(a, uint32(b)+32))
	nm = *(*int32)(unsafe.Add(a, uint32(b)+28))
	nn = *(*int32)(unsafe.Add(a, uint32(b)+24))
	no = *(*int32)(unsafe.Add(a, uint32(b)+20))
	np = *(*int32)(unsafe.Add(a, uint32(b)+16))
	nq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	nr = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ns = *(*int32)(unsafe.Add(a, uint32(b)))
	nt = *(*int32)(unsafe.Add(a, uint32(df)))
	cl = ns ^ nt
	ai = 14
	u = 1020
	nu = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cl)>>(uint(ai)%32))&u)+1024))
	aj = 22
	nv = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cl)>>(uint(aj)%32))&u)))
	ak = 6
	nw = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cl)>>(uint(ak)%32))&u)+2048))
	al = 255
	am = 2
	nx = *(*int32)(unsafe.Add(a, uint32(j+cl&al<<(uint(am)%32))+3072))
	ny = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nz = *(*int32)(unsafe.Add(a, uint32(df)+4))
	cm = nu + nv ^ nw + nx ^ (ny ^ nz)
	nA = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cm)>>(uint(ai)%32))&u)+1024))
	nB = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cm)>>(uint(aj)%32))&u)))
	nC = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cm)>>(uint(ak)%32))&u)+2048))
	nD = *(*int32)(unsafe.Add(a, uint32(j+cm&al<<(uint(am)%32))+3072))
	cn = nr ^ (nA + nB ^ nC + nD) ^ cl
	nE = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cn)>>(uint(ai)%32))&u)+1024))
	nF = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cn)>>(uint(aj)%32))&u)))
	nG = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cn)>>(uint(ak)%32))&u)+2048))
	nH = *(*int32)(unsafe.Add(a, uint32(j+cn&al<<(uint(am)%32))+3072))
	co = nq ^ (nE + nF ^ nG + nH) ^ cm
	nI = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(co)>>(uint(ai)%32))&u)+1024))
	nJ = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(co)>>(uint(aj)%32))&u)))
	nK = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(co)>>(uint(ak)%32))&u)+2048))
	nL = *(*int32)(unsafe.Add(a, uint32(j+co&al<<(uint(am)%32))+3072))
	cp = np ^ (nI + nJ ^ nK + nL) ^ cn
	nM = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cp)>>(uint(ai)%32))&u)+1024))
	nN = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cp)>>(uint(aj)%32))&u)))
	nO = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cp)>>(uint(ak)%32))&u)+2048))
	nP = *(*int32)(unsafe.Add(a, uint32(j+cp&al<<(uint(am)%32))+3072))
	cq = no ^ (nM + nN ^ nO + nP) ^ co
	nQ = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cq)>>(uint(ai)%32))&u)+1024))
	nR = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cq)>>(uint(aj)%32))&u)))
	nS = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cq)>>(uint(ak)%32))&u)+2048))
	nT = *(*int32)(unsafe.Add(a, uint32(j+cq&al<<(uint(am)%32))+3072))
	cr = nn ^ (nQ + nR ^ nS + nT) ^ cp
	nU = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cr)>>(uint(ai)%32))&u)+1024))
	nV = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cr)>>(uint(aj)%32))&u)))
	nW = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cr)>>(uint(ak)%32))&u)+2048))
	nX = *(*int32)(unsafe.Add(a, uint32(j+cr&al<<(uint(am)%32))+3072))
	cs = nm ^ (nU + nV ^ nW + nX) ^ cq
	nY = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cs)>>(uint(ai)%32))&u)+1024))
	nZ = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cs)>>(uint(aj)%32))&u)))
	n0 = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cs)>>(uint(ak)%32))&u)+2048))
	n1 = *(*int32)(unsafe.Add(a, uint32(j+cs&al<<(uint(am)%32))+3072))
	ct = nl ^ (nY + nZ ^ n0 + n1) ^ cr
	n2 = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(ct)>>(uint(ai)%32))&u)+1024))
	n3 = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(ct)>>(uint(aj)%32))&u)))
	n4 = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(ct)>>(uint(ak)%32))&u)+2048))
	n5 = *(*int32)(unsafe.Add(a, uint32(j+ct&al<<(uint(am)%32))+3072))
	cu = nk ^ (n2 + n3 ^ n4 + n5) ^ cs
	n6 = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cu)>>(uint(ai)%32))&u)+1024))
	n7 = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cu)>>(uint(aj)%32))&u)))
	n8 = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cu)>>(uint(ak)%32))&u)+2048))
	n9 = *(*int32)(unsafe.Add(a, uint32(j+cu&al<<(uint(am)%32))+3072))
	cv = nj ^ (n6 + n7 ^ n8 + n9) ^ ct
	oa = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cv)>>(uint(ai)%32))&u)+1024))
	ob = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cv)>>(uint(aj)%32))&u)))
	oc = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cv)>>(uint(ak)%32))&u)+2048))
	od = *(*int32)(unsafe.Add(a, uint32(j+cv&al<<(uint(am)%32))+3072))
	cw = ni ^ (oa + ob ^ oc + od) ^ cu
	oe = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cw)>>(uint(ai)%32))&u)+1024))
	of = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cw)>>(uint(aj)%32))&u)))
	og = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cw)>>(uint(ak)%32))&u)+2048))
	oh = *(*int32)(unsafe.Add(a, uint32(j+cw&al<<(uint(am)%32))+3072))
	cx = nh ^ (oe + of ^ og + oh) ^ cv
	oi = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cx)>>(uint(ai)%32))&u)+1024))
	oj = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cx)>>(uint(aj)%32))&u)))
	ok = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cx)>>(uint(ak)%32))&u)+2048))
	ol = *(*int32)(unsafe.Add(a, uint32(j+cx&al<<(uint(am)%32))+3072))
	cy = ng ^ (oi + oj ^ ok + ol) ^ cw
	om = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cy)>>(uint(ai)%32))&u)+1024))
	on = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cy)>>(uint(aj)%32))&u)))
	oo = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cy)>>(uint(ak)%32))&u)+2048))
	op = *(*int32)(unsafe.Add(a, uint32(j+cy&al<<(uint(am)%32))+3072))
	cz = nf ^ (om + on ^ oo + op) ^ cx
	oq = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cz)>>(uint(ai)%32))&u)+1024))
	or = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cz)>>(uint(aj)%32))&u)))
	os = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cz)>>(uint(ak)%32))&u)+2048))
	ot = *(*int32)(unsafe.Add(a, uint32(j+cz&al<<(uint(am)%32))+3072))
	cA = ne ^ (oq + or ^ os + ot) ^ cy
	ou = *(*int32)(unsafe.Add(a, uint32(j+cA&al<<(uint(am)%32))+3072))
	ov = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cA)>>(uint(ak)%32))&u)+2048))
	ow = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cA)>>(uint(ai)%32))&u)+1024))
	ox = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cA)>>(uint(aj)%32))&u)))
	oy = *(*int32)(unsafe.Add(a, uint32(b)+64))
	oz = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(df))) = oz ^ cA
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = oy ^ (ou + (ov ^ (ox + ow))) ^ cz
	rp = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = rp
	dg = x + 8
	k = l0 + 200
	oA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	oB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	oD = *(*int32)(unsafe.Add(a, uint32(b)+48))
	oE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	oF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	oG = *(*int32)(unsafe.Add(a, uint32(b)+36))
	oH = *(*int32)(unsafe.Add(a, uint32(b)+32))
	oI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	oJ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	oK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	oL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	oM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	oN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	oO = *(*int32)(unsafe.Add(a, uint32(b)))
	oP = *(*int32)(unsafe.Add(a, uint32(dg)))
	cB = oO ^ oP
	an = 14
	v = 1020
	oQ = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cB)>>(uint(an)%32))&v)+1024))
	ao = 22
	oR = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cB)>>(uint(ao)%32))&v)))
	ap = 6
	oS = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cB)>>(uint(ap)%32))&v)+2048))
	aq = 255
	ar = 2
	oT = *(*int32)(unsafe.Add(a, uint32(k+cB&aq<<(uint(ar)%32))+3072))
	oU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oV = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	cC = oQ + oR ^ oS + oT ^ (oU ^ oV)
	oW = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cC)>>(uint(an)%32))&v)+1024))
	oX = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cC)>>(uint(ao)%32))&v)))
	oY = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cC)>>(uint(ap)%32))&v)+2048))
	oZ = *(*int32)(unsafe.Add(a, uint32(k+cC&aq<<(uint(ar)%32))+3072))
	cD = oN ^ (oW + oX ^ oY + oZ) ^ cB
	o0 = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cD)>>(uint(an)%32))&v)+1024))
	o1 = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cD)>>(uint(ao)%32))&v)))
	o2 = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cD)>>(uint(ap)%32))&v)+2048))
	o3 = *(*int32)(unsafe.Add(a, uint32(k+cD&aq<<(uint(ar)%32))+3072))
	cE = oM ^ (o0 + o1 ^ o2 + o3) ^ cC
	o4 = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cE)>>(uint(an)%32))&v)+1024))
	o5 = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cE)>>(uint(ao)%32))&v)))
	o6 = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cE)>>(uint(ap)%32))&v)+2048))
	o7 = *(*int32)(unsafe.Add(a, uint32(k+cE&aq<<(uint(ar)%32))+3072))
	cF = oL ^ (o4 + o5 ^ o6 + o7) ^ cD
	o8 = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cF)>>(uint(an)%32))&v)+1024))
	o9 = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cF)>>(uint(ao)%32))&v)))
	pa = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cF)>>(uint(ap)%32))&v)+2048))
	pb = *(*int32)(unsafe.Add(a, uint32(k+cF&aq<<(uint(ar)%32))+3072))
	cG = oK ^ (o8 + o9 ^ pa + pb) ^ cE
	pc = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cG)>>(uint(an)%32))&v)+1024))
	pd = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cG)>>(uint(ao)%32))&v)))
	pe = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cG)>>(uint(ap)%32))&v)+2048))
	pf = *(*int32)(unsafe.Add(a, uint32(k+cG&aq<<(uint(ar)%32))+3072))
	cH = oJ ^ (pc + pd ^ pe + pf) ^ cF
	pg = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cH)>>(uint(an)%32))&v)+1024))
	ph = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cH)>>(uint(ao)%32))&v)))
	pi = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cH)>>(uint(ap)%32))&v)+2048))
	pj = *(*int32)(unsafe.Add(a, uint32(k+cH&aq<<(uint(ar)%32))+3072))
	cI = oI ^ (pg + ph ^ pi + pj) ^ cG
	pk = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cI)>>(uint(an)%32))&v)+1024))
	pl = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cI)>>(uint(ao)%32))&v)))
	pm = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cI)>>(uint(ap)%32))&v)+2048))
	pn = *(*int32)(unsafe.Add(a, uint32(k+cI&aq<<(uint(ar)%32))+3072))
	cJ = oH ^ (pk + pl ^ pm + pn) ^ cH
	po = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cJ)>>(uint(an)%32))&v)+1024))
	pp = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cJ)>>(uint(ao)%32))&v)))
	pq = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cJ)>>(uint(ap)%32))&v)+2048))
	pr = *(*int32)(unsafe.Add(a, uint32(k+cJ&aq<<(uint(ar)%32))+3072))
	cK = oG ^ (po + pp ^ pq + pr) ^ cI
	ps = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cK)>>(uint(an)%32))&v)+1024))
	pt = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cK)>>(uint(ao)%32))&v)))
	pu = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cK)>>(uint(ap)%32))&v)+2048))
	pv = *(*int32)(unsafe.Add(a, uint32(k+cK&aq<<(uint(ar)%32))+3072))
	cL = oF ^ (ps + pt ^ pu + pv) ^ cJ
	pw = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cL)>>(uint(an)%32))&v)+1024))
	px = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cL)>>(uint(ao)%32))&v)))
	py = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cL)>>(uint(ap)%32))&v)+2048))
	pz = *(*int32)(unsafe.Add(a, uint32(k+cL&aq<<(uint(ar)%32))+3072))
	cM = oE ^ (pw + px ^ py + pz) ^ cK
	pA = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cM)>>(uint(an)%32))&v)+1024))
	pB = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cM)>>(uint(ao)%32))&v)))
	pC = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cM)>>(uint(ap)%32))&v)+2048))
	pD = *(*int32)(unsafe.Add(a, uint32(k+cM&aq<<(uint(ar)%32))+3072))
	cN = oD ^ (pA + pB ^ pC + pD) ^ cL
	pE = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cN)>>(uint(an)%32))&v)+1024))
	pF = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cN)>>(uint(ao)%32))&v)))
	pG = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cN)>>(uint(ap)%32))&v)+2048))
	pH = *(*int32)(unsafe.Add(a, uint32(k+cN&aq<<(uint(ar)%32))+3072))
	cO = oC ^ (pE + pF ^ pG + pH) ^ cM
	pI = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cO)>>(uint(an)%32))&v)+1024))
	pJ = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cO)>>(uint(ao)%32))&v)))
	pK = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cO)>>(uint(ap)%32))&v)+2048))
	pL = *(*int32)(unsafe.Add(a, uint32(k+cO&aq<<(uint(ar)%32))+3072))
	cP = oB ^ (pI + pJ ^ pK + pL) ^ cN
	pM = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cP)>>(uint(an)%32))&v)+1024))
	pN = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cP)>>(uint(ao)%32))&v)))
	pO = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cP)>>(uint(ap)%32))&v)+2048))
	pP = *(*int32)(unsafe.Add(a, uint32(k+cP&aq<<(uint(ar)%32))+3072))
	cQ = oA ^ (pM + pN ^ pO + pP) ^ cO
	pQ = *(*int32)(unsafe.Add(a, uint32(k+cQ&aq<<(uint(ar)%32))+3072))
	pR = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cQ)>>(uint(ap)%32))&v)+2048))
	pS = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cQ)>>(uint(an)%32))&v)+1024))
	pT = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cQ)>>(uint(ao)%32))&v)))
	pU = *(*int32)(unsafe.Add(a, uint32(b)+64))
	pV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(dg))) = pV ^ cQ
	*(*int32)(unsafe.Add(a, uint32(dg)+4)) = pU ^ (pQ + (pR ^ (pT + pS))) ^ cP
	rq = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = rq
	dn = l0 + 204
	dx = -2
	for {
		dh = x + 8
		l = l0 + 200
		pW = *(*int32)(unsafe.Add(a, uint32(b)+60))
		pX = *(*int32)(unsafe.Add(a, uint32(b)+56))
		pY = *(*int32)(unsafe.Add(a, uint32(b)+52))
		pZ = *(*int32)(unsafe.Add(a, uint32(b)+48))
		p0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
		p1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
		p2 = *(*int32)(unsafe.Add(a, uint32(b)+36))
		p3 = *(*int32)(unsafe.Add(a, uint32(b)+32))
		p4 = *(*int32)(unsafe.Add(a, uint32(b)+28))
		p5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
		p6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
		p7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
		p8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
		p9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
		qa = *(*int32)(unsafe.Add(a, uint32(b)))
		qb = *(*int32)(unsafe.Add(a, uint32(dh)))
		cR = qa ^ qb
		as = 14
		w = 1020
		qc = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(cR)>>(uint(as)%32))&w)+1024))
		at = 22
		qd = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(cR)>>(uint(at)%32))&w)))
		au = 6
		qe = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(cR)>>(uint(au)%32))&w)+2048))
		av = 255
		aw = 2
		qf = *(*int32)(unsafe.Add(a, uint32(l+cR&av<<(uint(aw)%32))+3072))
		qg = *(*int32)(unsafe.Add(a, uint32(b)+4))
		qh = *(*int32)(unsafe.Add(a, uint32(dh)+4))
		cS = qc + qd ^ qe + qf ^ (qg ^ qh)
		qi = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(cS)>>(uint(as)%32))&w)+1024))
		qj = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(cS)>>(uint(at)%32))&w)))
		qk = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(cS)>>(uint(au)%32))&w)+2048))
		ql = *(*int32)(unsafe.Add(a, uint32(l+cS&av<<(uint(aw)%32))+3072))
		cT = p9 ^ (qi + qj ^ qk + ql) ^ cR
		qm = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(cT)>>(uint(as)%32))&w)+1024))
		qn = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(cT)>>(uint(at)%32))&w)))
		qo = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(cT)>>(uint(au)%32))&w)+2048))
		qp = *(*int32)(unsafe.Add(a, uint32(l+cT&av<<(uint(aw)%32))+3072))
		cU = p8 ^ (qm + qn ^ qo + qp) ^ cS
		qq = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(cU)>>(uint(as)%32))&w)+1024))
		qr = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(cU)>>(uint(at)%32))&w)))
		qs = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(cU)>>(uint(au)%32))&w)+2048))
		qt = *(*int32)(unsafe.Add(a, uint32(l+cU&av<<(uint(aw)%32))+3072))
		cV = p7 ^ (qq + qr ^ qs + qt) ^ cT
		qu = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(cV)>>(uint(as)%32))&w)+1024))
		qv = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(cV)>>(uint(at)%32))&w)))
		qw = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(cV)>>(uint(au)%32))&w)+2048))
		qx = *(*int32)(unsafe.Add(a, uint32(l+cV&av<<(uint(aw)%32))+3072))
		cW = p6 ^ (qu + qv ^ qw + qx) ^ cU
		qy = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(cW)>>(uint(as)%32))&w)+1024))
		qz = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(cW)>>(uint(at)%32))&w)))
		qA = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(cW)>>(uint(au)%32))&w)+2048))
		qB = *(*int32)(unsafe.Add(a, uint32(l+cW&av<<(uint(aw)%32))+3072))
		cX = p5 ^ (qy + qz ^ qA + qB) ^ cV
		qC = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(cX)>>(uint(as)%32))&w)+1024))
		qD = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(cX)>>(uint(at)%32))&w)))
		qE = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(cX)>>(uint(au)%32))&w)+2048))
		qF = *(*int32)(unsafe.Add(a, uint32(l+cX&av<<(uint(aw)%32))+3072))
		cY = p4 ^ (qC + qD ^ qE + qF) ^ cW
		qG = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(cY)>>(uint(as)%32))&w)+1024))
		qH = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(cY)>>(uint(at)%32))&w)))
		qI = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(cY)>>(uint(au)%32))&w)+2048))
		qJ = *(*int32)(unsafe.Add(a, uint32(l+cY&av<<(uint(aw)%32))+3072))
		cZ = p3 ^ (qG + qH ^ qI + qJ) ^ cX
		qK = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(cZ)>>(uint(as)%32))&w)+1024))
		qL = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(cZ)>>(uint(at)%32))&w)))
		qM = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(cZ)>>(uint(au)%32))&w)+2048))
		qN = *(*int32)(unsafe.Add(a, uint32(l+cZ&av<<(uint(aw)%32))+3072))
		c0 = p2 ^ (qK + qL ^ qM + qN) ^ cY
		qO = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(c0)>>(uint(as)%32))&w)+1024))
		qP = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(c0)>>(uint(at)%32))&w)))
		qQ = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(c0)>>(uint(au)%32))&w)+2048))
		qR = *(*int32)(unsafe.Add(a, uint32(l+c0&av<<(uint(aw)%32))+3072))
		c1 = p1 ^ (qO + qP ^ qQ + qR) ^ cZ
		qS = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(c1)>>(uint(as)%32))&w)+1024))
		qT = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(c1)>>(uint(at)%32))&w)))
		qU = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(c1)>>(uint(au)%32))&w)+2048))
		qV = *(*int32)(unsafe.Add(a, uint32(l+c1&av<<(uint(aw)%32))+3072))
		c2 = p0 ^ (qS + qT ^ qU + qV) ^ c0
		qW = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(c2)>>(uint(as)%32))&w)+1024))
		qX = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(c2)>>(uint(at)%32))&w)))
		qY = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(c2)>>(uint(au)%32))&w)+2048))
		qZ = *(*int32)(unsafe.Add(a, uint32(l+c2&av<<(uint(aw)%32))+3072))
		c3 = pZ ^ (qW + qX ^ qY + qZ) ^ c1
		q0 = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(c3)>>(uint(as)%32))&w)+1024))
		q1 = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(c3)>>(uint(at)%32))&w)))
		q2 = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(c3)>>(uint(au)%32))&w)+2048))
		q3 = *(*int32)(unsafe.Add(a, uint32(l+c3&av<<(uint(aw)%32))+3072))
		c4 = pY ^ (q0 + q1 ^ q2 + q3) ^ c2
		q4 = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(c4)>>(uint(as)%32))&w)+1024))
		q5 = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(c4)>>(uint(at)%32))&w)))
		q6 = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(c4)>>(uint(au)%32))&w)+2048))
		q7 = *(*int32)(unsafe.Add(a, uint32(l+c4&av<<(uint(aw)%32))+3072))
		c5 = pX ^ (q4 + q5 ^ q6 + q7) ^ c3
		q8 = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(c5)>>(uint(as)%32))&w)+1024))
		q9 = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(c5)>>(uint(at)%32))&w)))
		ra = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(c5)>>(uint(au)%32))&w)+2048))
		rb = *(*int32)(unsafe.Add(a, uint32(l+c5&av<<(uint(aw)%32))+3072))
		c6 = pW ^ (q8 + q9 ^ ra + rb) ^ c4
		rc = *(*int32)(unsafe.Add(a, uint32(l+c6&av<<(uint(aw)%32))+3072))
		rd = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(c6)>>(uint(au)%32))&w)+2048))
		re = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(c6)>>(uint(as)%32))&w)+1024))
		rf = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(c6)>>(uint(at)%32))&w)))
		rg = *(*int32)(unsafe.Add(a, uint32(b)+64))
		rh = *(*int32)(unsafe.Add(a, uint32(b)+68))
		*(*int32)(unsafe.Add(a, uint32(dh))) = rh ^ c6
		*(*int32)(unsafe.Add(a, uint32(dh)+4)) = rg ^ (rc + (rd ^ (rf + re))) ^ c5
		rr = *(*int64)(unsafe.Add(a, uint32(x)+8))
		*(*int64)(unsafe.Add(a, uint32(dn-4))) = rr
		dy = dx + 2
		if uint32(dy) < 1022 {
			dn = dn + 8
			dx = dy
			continue
		}
		break
		break
	}
	m.G0 = x + 16
	return 1
}
func Fn19645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aI, N, c, aJ, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, O, P, aj, ak, al, l, Q, aK, aL, aM, aN, aO, am, aP, aQ int32
	var n, d, e, aR, f, b, aS, g, aT, h, aU, an, aV, aW, o, aX int32
	var aY, aZ, a0, ao, a1, p, a2, a3, a4, a5, ap, a6, a7, q, a8, a9 int32
	var ba, bb, aq, bc, bd, r, be, bf, bg, bh, ar, bi, s, bj, bk, bl int32
	var bm, as, bn, bo, t, bp, bq, br, bs, at, bt, bu, u, bv, bw, bx int32
	var by, au, bz, v, bA, bB, bC, bD, av, bE, bF, w, bG, bH, bI, bJ int32
	var aw, bK, bL, x, bM, bN, bO, bP, R, bQ, y, bR, bS, bT, bU, S int32
	var bV, bW, bX, bY, z, A, B, bZ, C, i, b0, D, b1, E, b2, ax int32
	var b3, b4, F, b5, b6, b7, b8, ay, b9, G, ca, cb, cc, cd, az, ce int32
	var cf, H, cg, ch, ci, cj, aA, aB, I, aC, aD, J, K, j, k, T int32
	var ck, cl, cm, L, U, aE, aF, cn, aG, co, aH, cp, cq, cr, cs, V int32
	aI = m.G0
	N = 16
	c = aI - N
	m.G0 = c
	aJ = *(*int32)(unsafe.Add(a, uint32(l5)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+7)))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(W)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+6)))
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(X)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+5)))
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(Y)
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(Z)
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+3)))
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(aa)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+2)))
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(ab)
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(ac)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ad)
	ae = 24
	af = 8
	ag = W | (Y<<(uint(N)%32) | Z<<(uint(ae)%32) | X<<(uint(af)%32))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ag
	ah = aa | (ac<<(uint(N)%32) | ad<<(uint(ae)%32) | ab<<(uint(af)%32))
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	ai = aJ & 7
	if l2 == 0 {
		V = ai
	} else {
		O = l0
		P = l1
		aj = l2
		ak = ag
		al = ah
		l = ai
		Q = 0
		for {
			if l == 0 {
				aK = *(*int32)(unsafe.Add(a, uint32(l3)+88))
				aL = *(*int32)(unsafe.Add(a, uint32(l3)+64))
				aM = *(*int32)(unsafe.Add(a, uint32(l3)+40))
				aN = *(*int32)(unsafe.Add(a, uint32(l3)+16))
				aO = *(*int32)(unsafe.Add(a, uint32(c)))
				am = *(*int32)(unsafe.Add(a, uint32(c)+4))
				aP = *(*int32)(unsafe.Add(a, uint32(l3)))
				aQ = *(*int32)(unsafe.Add(a, uint32(l3)+4))
				n = base.I32_rotl(am+aP, aQ)
				d = 255
				e = 2
				aR = *(*int32)(unsafe.Add(a, uint32(n&d<<(uint(e)%32))+uint32(_consts[81])))
				f = 6
				b = 1020
				aS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(n)>>(uint(f)%32))&b)+uint32(_consts[82])))
				g = 22
				aT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(n)>>(uint(g)%32))&b)+uint32(_consts[83])))
				h = 14
				aU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(n)>>(uint(h)%32))&b)+uint32(_consts[84])))
				an = aO ^ (aR ^ aS - aT + aU)
				aV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
				aW = *(*int32)(unsafe.Add(a, uint32(l3)+12))
				o = base.I32_rotl(an^aV, aW)
				aX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(h)%32))&b)+uint32(_consts[84])))
				aY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(g)%32))&b)+uint32(_consts[83])))
				aZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(f)%32))&b)+uint32(_consts[82])))
				a0 = *(*int32)(unsafe.Add(a, uint32(o&d<<(uint(e)%32))+uint32(_consts[81])))
				ao = aX ^ (aY + (aZ - a0)) ^ am
				a1 = *(*int32)(unsafe.Add(a, uint32(l3)+20))
				p = base.I32_rotl(aN-ao, a1)
				a2 = *(*int32)(unsafe.Add(a, uint32(p&d<<(uint(e)%32))+uint32(_consts[81])))
				a3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(f)%32))&b)+uint32(_consts[82])))
				a4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(g)%32))&b)+uint32(_consts[83])))
				a5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(h)%32))&b)+uint32(_consts[84])))
				ap = a2 + a3 ^ a4 - a5 ^ an
				a6 = *(*int32)(unsafe.Add(a, uint32(l3)+24))
				a7 = *(*int32)(unsafe.Add(a, uint32(l3)+28))
				q = base.I32_rotl(ap+a6, a7)
				a8 = *(*int32)(unsafe.Add(a, uint32(q&d<<(uint(e)%32))+uint32(_consts[81])))
				a9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(f)%32))&b)+uint32(_consts[82])))
				ba = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(g)%32))&b)+uint32(_consts[83])))
				bb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(h)%32))&b)+uint32(_consts[84])))
				aq = a8 ^ a9 - ba + bb ^ ao
				bc = *(*int32)(unsafe.Add(a, uint32(l3)+32))
				bd = *(*int32)(unsafe.Add(a, uint32(l3)+36))
				r = base.I32_rotl(aq^bc, bd)
				be = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(h)%32))&b)+uint32(_consts[84])))
				bf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(g)%32))&b)+uint32(_consts[83])))
				bg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(f)%32))&b)+uint32(_consts[82])))
				bh = *(*int32)(unsafe.Add(a, uint32(r&d<<(uint(e)%32))+uint32(_consts[81])))
				ar = be ^ (bf + (bg - bh)) ^ ap
				bi = *(*int32)(unsafe.Add(a, uint32(l3)+44))
				s = base.I32_rotl(aM-ar, bi)
				bj = *(*int32)(unsafe.Add(a, uint32(s&d<<(uint(e)%32))+uint32(_consts[81])))
				bk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(f)%32))&b)+uint32(_consts[82])))
				bl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(g)%32))&b)+uint32(_consts[83])))
				bm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(h)%32))&b)+uint32(_consts[84])))
				as = bj + bk ^ bl - bm ^ aq
				bn = *(*int32)(unsafe.Add(a, uint32(l3)+48))
				bo = *(*int32)(unsafe.Add(a, uint32(l3)+52))
				t = base.I32_rotl(as+bn, bo)
				bp = *(*int32)(unsafe.Add(a, uint32(t&d<<(uint(e)%32))+uint32(_consts[81])))
				bq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(f)%32))&b)+uint32(_consts[82])))
				br = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(g)%32))&b)+uint32(_consts[83])))
				bs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(h)%32))&b)+uint32(_consts[84])))
				at = bp ^ bq - br + bs ^ ar
				bt = *(*int32)(unsafe.Add(a, uint32(l3)+56))
				bu = *(*int32)(unsafe.Add(a, uint32(l3)+60))
				u = base.I32_rotl(at^bt, bu)
				bv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(h)%32))&b)+uint32(_consts[84])))
				bw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(g)%32))&b)+uint32(_consts[83])))
				bx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(f)%32))&b)+uint32(_consts[82])))
				by = *(*int32)(unsafe.Add(a, uint32(u&d<<(uint(e)%32))+uint32(_consts[81])))
				au = bv ^ (bw + (bx - by)) ^ as
				bz = *(*int32)(unsafe.Add(a, uint32(l3)+68))
				v = base.I32_rotl(aL-au, bz)
				bA = *(*int32)(unsafe.Add(a, uint32(v&d<<(uint(e)%32))+uint32(_consts[81])))
				bB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(f)%32))&b)+uint32(_consts[82])))
				bC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(g)%32))&b)+uint32(_consts[83])))
				bD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(h)%32))&b)+uint32(_consts[84])))
				av = bA + bB ^ bC - bD ^ at
				bE = *(*int32)(unsafe.Add(a, uint32(l3)+72))
				bF = *(*int32)(unsafe.Add(a, uint32(l3)+76))
				w = base.I32_rotl(av+bE, bF)
				bG = *(*int32)(unsafe.Add(a, uint32(w&d<<(uint(e)%32))+uint32(_consts[81])))
				bH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(f)%32))&b)+uint32(_consts[82])))
				bI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(g)%32))&b)+uint32(_consts[83])))
				bJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(h)%32))&b)+uint32(_consts[84])))
				aw = bG ^ bH - bI + bJ ^ au
				bK = *(*int32)(unsafe.Add(a, uint32(l3)+80))
				bL = *(*int32)(unsafe.Add(a, uint32(l3)+84))
				x = base.I32_rotl(aw^bK, bL)
				bM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(h)%32))&b)+uint32(_consts[84])))
				bN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(g)%32))&b)+uint32(_consts[83])))
				bO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(f)%32))&b)+uint32(_consts[82])))
				bP = *(*int32)(unsafe.Add(a, uint32(x&d<<(uint(e)%32))+uint32(_consts[81])))
				R = bM ^ (bN + (bO - bP)) ^ av
				bQ = *(*int32)(unsafe.Add(a, uint32(l3)+92))
				y = base.I32_rotl(aK-R, bQ)
				bR = *(*int32)(unsafe.Add(a, uint32(y&d<<(uint(e)%32))+uint32(_consts[81])))
				bS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(f)%32))&b)+uint32(_consts[82])))
				bT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(g)%32))&b)+uint32(_consts[83])))
				bU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(h)%32))&b)+uint32(_consts[84])))
				S = bR + bS ^ bT - bU ^ aw
				bV = *(*int32)(unsafe.Add(a, uint32(l3)+128))
				if bV != 0 {
					aA = R
					aB = S
				} else {
					bW = *(*int32)(unsafe.Add(a, uint32(l3)+112))
					bX = *(*int32)(unsafe.Add(a, uint32(l3)+96))
					bY = *(*int32)(unsafe.Add(a, uint32(l3)+100))
					z = base.I32_rotl(bX+S, bY)
					A = 255
					B = 2
					bZ = *(*int32)(unsafe.Add(a, uint32(z&A<<(uint(B)%32))+uint32(_consts[81])))
					C = 6
					i = 1020
					b0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(C)%32))&i)+uint32(_consts[82])))
					D = 22
					b1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(D)%32))&i)+uint32(_consts[83])))
					E = 14
					b2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(E)%32))&i)+uint32(_consts[84])))
					ax = bZ ^ b0 - b1 + b2 ^ R
					b3 = *(*int32)(unsafe.Add(a, uint32(l3)+104))
					b4 = *(*int32)(unsafe.Add(a, uint32(l3)+108))
					F = base.I32_rotl(ax^b3, b4)
					b5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(E)%32))&i)+uint32(_consts[84])))
					b6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(D)%32))&i)+uint32(_consts[83])))
					b7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(C)%32))&i)+uint32(_consts[82])))
					b8 = *(*int32)(unsafe.Add(a, uint32(F&A<<(uint(B)%32))+uint32(_consts[81])))
					ay = b5 ^ (b6 + (b7 - b8)) ^ S
					b9 = *(*int32)(unsafe.Add(a, uint32(l3)+116))
					G = base.I32_rotl(bW-ay, b9)
					ca = *(*int32)(unsafe.Add(a, uint32(G&A<<(uint(B)%32))+uint32(_consts[81])))
					cb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(C)%32))&i)+uint32(_consts[82])))
					cc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(D)%32))&i)+uint32(_consts[83])))
					cd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(E)%32))&i)+uint32(_consts[84])))
					az = ca + cb ^ cc - cd ^ ax
					ce = *(*int32)(unsafe.Add(a, uint32(l3)+120))
					cf = *(*int32)(unsafe.Add(a, uint32(l3)+124))
					H = base.I32_rotl(az+ce, cf)
					cg = *(*int32)(unsafe.Add(a, uint32(H&A<<(uint(B)%32))+uint32(_consts[81])))
					ch = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(C)%32))&i)+uint32(_consts[82])))
					ci = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(D)%32))&i)+uint32(_consts[83])))
					cj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(E)%32))&i)+uint32(_consts[84])))
					aA = az
					aB = cg ^ ch - ci + cj ^ ay
				}
				*(*int32)(unsafe.Add(a, uint32(c))) = aB
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = aA
				I = *(*int32)(unsafe.Add(a, uint32(c)))
				aC = 16
				aD = -16711936
				J = 8
				*(*int32)(unsafe.Add(a, uint32(c)+8)) = int32(uint32((I^base.I32_rotr(I, aC))&aD)>>(uint(J)%32)) ^ base.I32_rotr(I, J)
				K = *(*int32)(unsafe.Add(a, uint32(c)+4))
				*(*int32)(unsafe.Add(a, uint32(c)+12)) = int32(uint32((K^base.I32_rotr(K, aC))&aD)>>(uint(J)%32)) ^ base.I32_rotr(K, J)
				j = K
				k = I
				T = Q + 1
			} else {
				j = ak
				k = al
				T = Q
			}
			ck = int32(*(*uint8)(unsafe.Add(a, uint32(c+8+l))))
			cl = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
			cm = ck ^ cl
			*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(cm)
			L = 1
			U = (l + L) & 7
			aE = aj - L
			if aE != 0 {
				O = O + L
				P = P + L
				aj = aE
				ak = j
				al = k
				l = U
				Q = T
				continue
			}
			break
			break
		}
		if T == 0 {
			V = U
		} else {
			*(*uint8)(unsafe.Add(a, uint32(l4)+7)) = uint8(j)
			*(*uint8)(unsafe.Add(a, uint32(l4)+3)) = uint8(k)
			aF = 8
			cn = int32(uint32(j) >> (uint(aF) % 32))
			*(*uint8)(unsafe.Add(a, uint32(l4)+6)) = uint8(cn)
			aG = 16
			co = int32(uint32(j) >> (uint(aG) % 32))
			*(*uint8)(unsafe.Add(a, uint32(l4)+5)) = uint8(co)
			aH = 24
			cp = int32(uint32(j) >> (uint(aH) % 32))
			*(*uint8)(unsafe.Add(a, uint32(l4)+4)) = uint8(cp)
			cq = int32(uint32(k) >> (uint(aF) % 32))
			*(*uint8)(unsafe.Add(a, uint32(l4)+2)) = uint8(cq)
			cr = int32(uint32(k) >> (uint(aG) % 32))
			*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(cr)
			cs = int32(uint32(k) >> (uint(aH) % 32))
			*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(cs)
			V = U
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = V
	m.G0 = c + 16
	return
}
func Fn19696(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ag, bl, q, b, bm, bn, bo, g, ah, bp, bq, ai, br, aj, bs, ak int32
	var bt, al, bu, am, bv, an, bw, ao, bx, ap, by, aq, bz, ar, bA, as int32
	var bB, at, bC, au, bD, av, r, y, z, A, B, C, D, E, d, j int32
	var k, l, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, e, c, bE int32
	var aH, bF, bG, aI, bH, aJ, bI, aK, bJ, aL, bK, aM, bL, aN, bM, aO int32
	var bN, aP, bO, aQ, bP, aR, bQ, aS, bR, aT, bS, aU, bT, aV, s, F int32
	var G, H, I, J, K, L, f, n, o, p, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, h, i, N, a7, O, a8, t, P, Q, R, S int32
	var T, a9, U, ba, V, bb, bU, u, bc, W, v, bV, bd, bW, X, be int32
	var w, Y, Z, aa, ab, ac, bf, ad, bg, ae, bh, bX, x, bi, af, bY int32
	var bZ, bj, b0 int32
	var b1, bk, b2 int64
	ag = 0
	bl = m.G0
	q = bl - 224
	m.G0 = q
	b = l0 + 128
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if bm&2 == ag {
		goto c
	}
d:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	g = 8
	ah = bo << (uint(g) % 32)
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ah | bp
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	ai = bq << (uint(g) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	aj = ai | br
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	ak = bs << (uint(g) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	al = ak | bt
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	am = bu << (uint(g) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	an = am | bv
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	ao = bw << (uint(g) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ao
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	ap = ao | bx
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ap
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	aq = by << (uint(g) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aq
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	ar = aq | bz
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ar
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	as = bA << (uint(g) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = as
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	at = as | bB
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = at
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	au = bC << (uint(g) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = au
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	av = au | bD
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = av
	r = -160
	y = al
	z = an
	A = aj
	B = ap
	C = ar
	D = at
	E = av
e:
	d = b + r
	j = 9
	k = 7
	l = 65535
	aw = (D<<(uint(j)%32) | int32(uint32(E)>>(uint(k)%32))) & l
	*(*int32)(unsafe.Add(a, uint32(d+212))) = aw
	ax = (C<<(uint(j)%32) | int32(uint32(D)>>(uint(k)%32))) & l
	*(*int32)(unsafe.Add(a, uint32(d+208))) = ax
	ay = (B<<(uint(j)%32) | int32(uint32(C)>>(uint(k)%32))) & l
	*(*int32)(unsafe.Add(a, uint32(d+204))) = ay
	az = (z<<(uint(j)%32) | int32(uint32(B)>>(uint(k)%32))) & l
	*(*int32)(unsafe.Add(a, uint32(d+200))) = az
	aA = (y<<(uint(j)%32) | int32(uint32(z)>>(uint(k)%32))) & l
	*(*int32)(unsafe.Add(a, uint32(d+196))) = aA
	*(*int32)(unsafe.Add(a, uint32(d+192))) = (A<<(uint(j)%32) | int32(uint32(y)>>(uint(k)%32))) & l
	if r != 0 {
		goto f
	}
g:
	m.G0 = q + 224
	return 1
h:
	e = 8
	c = q + e
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	aH = bE << (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aH | bF
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	aI = bG << (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aI
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	aJ = aI | bH
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aJ
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	aK = bI << (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aK
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	aL = aK | bJ
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aL
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	aM = bK << (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aM
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	aN = aM | bL
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aN
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	aO = bM << (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aO
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	aP = aO | bN
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aP
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	aQ = bO << (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aQ
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	aR = aQ | bP
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aR
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	aS = bQ << (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aS
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	aT = aS | bR
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aT
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	aU = bS << (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aU
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	aV = aU | bT
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aV
	s = -160
	F = aL
	G = aN
	H = aJ
	I = aP
	J = aR
	K = aT
	L = aV
i:
	f = c + s
	n = 9
	o = 7
	p = 65535
	aW = (K<<(uint(n)%32) | int32(uint32(L)>>(uint(o)%32))) & p
	*(*int32)(unsafe.Add(a, uint32(f+212))) = aW
	aX = (J<<(uint(n)%32) | int32(uint32(K)>>(uint(o)%32))) & p
	*(*int32)(unsafe.Add(a, uint32(f+208))) = aX
	aY = (I<<(uint(n)%32) | int32(uint32(J)>>(uint(o)%32))) & p
	*(*int32)(unsafe.Add(a, uint32(f+204))) = aY
	aZ = (G<<(uint(n)%32) | int32(uint32(I)>>(uint(o)%32))) & p
	*(*int32)(unsafe.Add(a, uint32(f+200))) = aZ
	a0 = (F<<(uint(n)%32) | int32(uint32(G)>>(uint(o)%32))) & p
	*(*int32)(unsafe.Add(a, uint32(f+196))) = a0
	*(*int32)(unsafe.Add(a, uint32(f+192))) = (H<<(uint(n)%32) | int32(uint32(F)>>(uint(o)%32))) & p
	if s != 0 {
		goto j
	}
	h = q + 200
	i = b
	N = ag
k:
	a7 = 0
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if O == a7 {
		W = a7
		goto a
	}
	a8 = base.I32_rem_s(int32(65537), O)
	if a8 == 0 {
		W = 1
		goto a
	}
	P = O
	R = 1
	T = a8
	U = 0
	V = 65537
	t = P
	Q = R
	S = T
	a9 = U
	ba = V
l:
	bb = base.I32_rem_s(t, S)
	bU = base.I32_div_s(ba, t)
	u = a9 - Q*bU
	if bb != 0 {
		P = S
		R = u
		T = bb
		U = Q
		V = t
		t = P
		Q = R
		S = T
		a9 = U
		ba = V
		goto l
	}
	if u < 0 {
		goto m
	}
	bc = u
n:
	W = bc
a:
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	v = 0
	bV = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bd = 65535
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = (v - bV) & bd
	bW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = (v - bW) & bd
	X = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if X == v {
		af = v
		goto b
	}
	be = base.I32_rem_s(int32(65537), X)
	if be == 0 {
		af = 1
		goto b
	}
	Y = X
	aa = 1
	ac = be
	ad = 0
	ae = 65537
	w = Y
	Z = aa
	ab = ac
	bf = ad
	bg = ae
o:
	bh = base.I32_rem_s(w, ab)
	bX = base.I32_div_s(bg, w)
	x = bf - Z*bX
	if bh != 0 {
		Y = ab
		aa = x
		ac = bh
		ad = Z
		ae = w
		w = Y
		Z = aa
		ab = ac
		bf = ad
		bg = ae
		goto o
	}
	if x < 0 {
		goto p
	}
	bi = x
q:
	af = bi
b:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = af
	if N != 8 {
		goto r
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+4))
	bk = 32
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = base.I64_rotl(b1, bk)
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+196))
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = base.I64_rotl(b2, bk)
	Fn15844(m, q+8, 216)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto s
	}
	goto g
c:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if 1 < uint32(bn-3) {
		goto h
	}
	goto d
f:
	aB = *(*int32)(unsafe.Add(a, uint32(d+160)))
	aC = 9
	aD = 7
	aE = 65535
	aF = (aB<<(uint(aC)%32) | int32(uint32(A)>>(uint(aD)%32))) & aE
	*(*int32)(unsafe.Add(a, uint32(d+220))) = aF
	aG = (E<<(uint(aC)%32) | int32(uint32(aB)>>(uint(aD)%32))) & aE
	*(*int32)(unsafe.Add(a, uint32(d+216))) = aG
	r = r + 32
	y = az
	z = ay
	A = aA
	B = ax
	C = aw
	D = aG
	E = aF
	goto e
j:
	a1 = *(*int32)(unsafe.Add(a, uint32(f+160)))
	a2 = 9
	a3 = 7
	a4 = 65535
	a5 = (a1<<(uint(a2)%32) | int32(uint32(H)>>(uint(a3)%32))) & a4
	*(*int32)(unsafe.Add(a, uint32(f+220))) = a5
	a6 = (L<<(uint(a2)%32) | int32(uint32(a1)>>(uint(a3)%32))) & a4
	*(*int32)(unsafe.Add(a, uint32(f+216))) = a6
	s = s + 32
	F = aZ
	G = aY
	H = a0
	I = aX
	J = aW
	K = a6
	L = a5
	goto i
m:
	bc = u + 65537
	goto n
p:
	bi = x + 65537
	goto q
r:
	bY = *(*int32)(unsafe.Add(a, uint32(h-8)))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(h-4)))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = bZ
	bj = 24
	h = h - bj
	i = i + bj
	N = N + 1
	goto k
s:
	return 0
}
func Fn19874(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var k, l, d, n, o, p, q, e, r, s, N, t, u, v, w, x int32
	var y int32
	var O, P, z, A, Q, f, B, c, g, b, C, D, h, E, F, G int64
	var H, I, i, J, j, K, L int64
	if l0 < 0 {
		goto b
	}
	if uint32(l0) <= 26 {
		goto c
	}
	p = 27
	q = base.I32_div_u_s(l0, p)
	e = q + 13
	z = *(*int64)(unsafe.Add(a, uint32(e<<3)+uint32(_consts[85])))
	r = l0 - q*p
	if r != 0 {
		u = r
		f = z
		v = e
		goto a
	}
	A = z
	s = e
d:
	N = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	return A
a:
	B = *(*int64)(unsafe.Add(a, uint32(u<<3)+uint32(_consts[86])))
	c = 4294967295
	g = B & c
	b = 32
	C = int64(uint64(f) >> (uint(b) % 64))
	D = g * C
	h = int64(uint64(B) >> (uint(b) % 64))
	E = f & c
	F = h * E
	G = E * g
	H = int64(*(*uint32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[87]))))
	I = h * H
	i = D&c + F&c + int64(uint64(G)>>(uint(b)%64)) + int64(uint64(I)>>(uint(b)%64)) + int64(uint64(G&c+I&c+int64(uint64(g*H)>>(uint(b)%64)))>>(uint(b)%64))
	w = base.I32_wrap_i64(i)
	J = h * C
	j = J&c + int64(uint64(D)>>(uint(b)%64)) + int64(uint64(F)>>(uint(b)%64)) + J&-4294967296 + int64(uint64(i)>>(uint(b)%64))
	if 0 <= j {
		goto e
	}
	L = j
	y = w
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	return L
g:
	t = 12 - d
	Q = *(*int64)(unsafe.Add(a, uint32(t<<3)+uint32(_consts[85])))
	u = 27 - n
	f = Q
	v = t
	goto a
b:
	if l0 == -1 {
		goto h
	}
	k = 0 - l0
	l = 27
	d = base.I32_div_u_s(k, l)
	n = k - d*l
	if n != 0 {
		goto g
	}
	o = 13 - d
	O = *(*int64)(unsafe.Add(a, uint32(o<<3)+uint32(_consts[85])))
	A = O
	s = o
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = -858993460
	return -3689348814741910324
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	P = *(*int64)(unsafe.Add(a, uint32(l0<<3)+uint32(_consts[86])))
	return P
e:
	K = 1
	x = 1
	L = int64(uint64(i)>>31)&K | j<<(uint(K)%64)
	y = w<<(uint(x)%32) | x
	goto f
}
func Fn19967(m *base.Module, l0 int32) {
	a := m.M
	var h, b, y, z, A, B, i, C, D, j, e, E, k, F, l, c int32
	var d, G, n, H, I, J, K, L, N, O, P, Q, R, S, f, T int32
	var o, g, U, V, p, q, r, s, W, X, t, u, Y, Z, aa, v int32
	var w, x, ab, ac, ad int32
	var ae int64
	_, _ = N, P
	h = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(h)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if y == h {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+192))
	if 2 <= A {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l != 0 {
		goto f
	}
g:
	U = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if l0 == U {
		goto h
	}
	p = 2
	q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if q != p {
		t = q
		goto i
	}
	r = p
	s = 65407
j:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	X = W & s
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(X)
	t = r
i:
	u = t - 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	if u != 0 {
		goto c
	}
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(Y)
c:
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(Z)
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if aa != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(v)+72))
	x = *(*int32)(unsafe.Add(a, uint32(w)+20))
	Fn19910(m, w)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(x)+228))
	ae = *(*int64)(unsafe.Add(a, uint32(ac)+16))
	if ae != 0 {
		goto a
	}
	Fn19974(m, x)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
a:
	return
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if B != l0 {
		goto d
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	C = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	D = C & 65343
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(D)
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == i {
		goto d
	}
	e = j
k:
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(E)
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if k != 0 {
		e = k
		goto k
	}
d:
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(F)
	return
f:
	c = l
	d = b + 76
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if l0 != G {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if H == 1 {
		o = d
		g = n
		goto n
	}
	I = *(*int32)(unsafe.Add(a, _consts[88]))
	if I != 0 {
		goto o
	}
p:
	R = *(*int32)(unsafe.Add(a, _consts[89]))
	m.T0[R].(func(*base.Module, int32))(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	f = d
q:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	o = f
	g = T
n:
	if g != 0 {
		c = g
		d = o
		goto l
	}
	goto g
m:
	f = c + 12
	goto q
o:
	J = *(*int32)(unsafe.Add(a, _consts[90]))
	K = m.T0[J].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		N = 25702016
		O = *(*int32)(unsafe.Add(a, _consts[91]))
		*(*int32)(unsafe.Add(a, _consts[91])) = O - K
		P = 25702052
		Q = *(*int32)(unsafe.Add(a, _consts[92]))
		*(*int32)(unsafe.Add(a, _consts[92])) = Q - 1
		goto p
	}
b:
	return
h:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(b)+44))
	r = V
	s = 65343
	goto j
}
func Fn20153(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, e, c, d, h, p, i, q, f, r, s, t, u int32
	var v, w, x, y, z, A, B, j, k, C, g, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	_, _, _, _, _, _ = w, y, H, J, S, U
	l = m.G0
	m.G0 = l - 32
	n = m.G0
	if n < 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if o == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[93]))
	if e <= 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[94]))
	d = c
	h = e
e:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if b != p {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if q != 1 {
		goto a
	}
	f = e - 1
	*(*int32)(unsafe.Add(a, _consts[93])) = f
	r = *(*int32)(unsafe.Add(a, uint32(c+f<<2)))
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if f != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[88]))
	if s != 0 {
		goto g
	}
h:
	A = *(*int32)(unsafe.Add(a, _consts[89]))
	m.T0[A].(func(*base.Module, int32))(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = 0
a:
	j = *(*int32)(unsafe.Add(a, uint32(b)+48))
	k = 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j - k
	if j <= k {
		goto i
	}
j:
	Y = m.G0
	m.G0 = Y + 32
	return 0
d:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	i = h - 1
	if i != 0 {
		d = d + 4
		h = i
		goto e
	}
	goto a
g:
	t = *(*int32)(unsafe.Add(a, _consts[90]))
	u = m.T0[t].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		w = 25702016
		x = *(*int32)(unsafe.Add(a, _consts[91]))
		*(*int32)(unsafe.Add(a, _consts[91])) = x - u
		y = 25702052
		z = *(*int32)(unsafe.Add(a, _consts[92]))
		*(*int32)(unsafe.Add(a, _consts[92])) = z - 1
		goto h
	}
b:
	return 0
i:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if C&1 == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if g == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[88]))
	if D != 0 {
		goto k
	}
l:
	L = *(*int32)(unsafe.Add(a, _consts[89]))
	m.T0[L].(func(*base.Module, int32))(m, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
c:
	O = *(*int32)(unsafe.Add(a, _consts[88]))
	if O != 0 {
		goto m
	}
n:
	W = *(*int32)(unsafe.Add(a, _consts[89]))
	m.T0[W].(func(*base.Module, int32))(m, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	goto j
k:
	E = *(*int32)(unsafe.Add(a, _consts[90]))
	F = m.T0[E].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = 25702016
	I = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[91])) = I - F
	J = 25702052
	K = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, _consts[92])) = K - 1
	goto l
m:
	P = *(*int32)(unsafe.Add(a, _consts[90]))
	Q = m.T0[P].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	S = 25702016
	T = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[91])) = T - Q
	U = 25702052
	V = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, _consts[92])) = V - 1
	goto n
}
func Fn20194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, U, V, d, e, h, f, u, i, j, v, w, c, k, l, x int32
	var y, g, z, n, W, o, X, A, B, b, C, p, Y, Z, D, E int32
	var aa, ab, F, G, ac, ad, H, I, ae, af, J, K, ag, ah, L, N int32
	var ai, aj, O, P, ak, al, Q, R, am, an, q, S, T, r, s int32
	t = 0
	if l3 == t {
		d = t
		e = 0
	} else {
		U = *(*int32)(unsafe.Add(a, uint32(l3)+4))
		V = *(*int32)(unsafe.Add(a, uint32(l3)))
		d = U
		e = V
	}
	h = l1 + l2
	if l0 == 0 {
		f = l1
		u = e
		i = d
		for {
			j = *(*int32)(unsafe.Add(a, uint32(f+4)))
			v = 16
			w = -16711936
			c = 8
			k = *(*int32)(unsafe.Add(a, uint32(f)))
			l = u + i + (int32(uint32((k^base.I32_rotr(k, v))&w)>>(uint(c)%32)) ^ base.I32_rotr(k, c))
			x = int32(uint32((j^base.I32_rotr(j, v))&w)>>(uint(c)%32)) ^ base.I32_rotr(j, c) + i + l
			y = f + c
			if uint32(y) < uint32(h) {
				f = y
				u = l
				i = x
				continue
			}
			break
			break
		}
		r = l
		s = x
	} else {
		if l2&63 != 0 {
			g = l1
			z = e
			n = d
			for {
				W = *(*int32)(unsafe.Add(a, uint32(g)))
				o = W + (z + n)
				X = *(*int32)(unsafe.Add(a, uint32(g+4)))
				A = o + (X + n)
				B = g + 8
				if uint32(B) < uint32(h) {
					g = B
					z = o
					n = A
					continue
				}
				break
				break
			}
			r = o
			s = A
		} else {
			b = l1
			C = e
			p = d
			for {
				Y = *(*int32)(unsafe.Add(a, uint32(b+4)))
				Z = *(*int32)(unsafe.Add(a, uint32(b)))
				D = Z + (C + p)
				E = Y + p + D
				aa = *(*int32)(unsafe.Add(a, uint32(b+12)))
				ab = *(*int32)(unsafe.Add(a, uint32(b+8)))
				F = D + ab + E
				G = E + aa + F
				ac = *(*int32)(unsafe.Add(a, uint32(b+20)))
				ad = *(*int32)(unsafe.Add(a, uint32(b+16)))
				H = F + ad + G
				I = G + ac + H
				ae = *(*int32)(unsafe.Add(a, uint32(b+28)))
				af = *(*int32)(unsafe.Add(a, uint32(b+24)))
				J = H + af + I
				K = I + ae + J
				ag = *(*int32)(unsafe.Add(a, uint32(b+36)))
				ah = *(*int32)(unsafe.Add(a, uint32(b+32)))
				L = J + ah + K
				N = K + ag + L
				ai = *(*int32)(unsafe.Add(a, uint32(b+44)))
				aj = *(*int32)(unsafe.Add(a, uint32(b+40)))
				O = L + aj + N
				P = N + ai + O
				ak = *(*int32)(unsafe.Add(a, uint32(b+52)))
				al = *(*int32)(unsafe.Add(a, uint32(b+48)))
				Q = O + al + P
				R = P + ak + Q
				am = *(*int32)(unsafe.Add(a, uint32(b+60)))
				an = *(*int32)(unsafe.Add(a, uint32(b+56)))
				q = Q + an + R
				S = R + am + q
				T = b - -64
				if uint32(T) < uint32(h) {
					b = T
					C = q
					p = S
					continue
				}
				break
				break
			}
			r = q
			s = S
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l4))) = r
	return
}
func Fn20302(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, g, n, o, p, x, y, z, q, r, d, h, s, i, e int32
	var A, B, f, j, C, D, E, F, t, G, u, H, I, J, k, l int32
	var K, v, L, c int32
	w = m.G0
	b = w - 48
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	o = n + 1
	p = g + o
	x = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	q = *(*int32)(unsafe.Add(a, uint32(z)+40))
	r = q - l1
	h = x<<8 | y
	i = o
	d = h
	s = i
c:
	if r < d {
		goto d
	}
	e = d + g
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	f = A<<8 | B - l1
	if 0 <= f {
		goto e
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	k = I | J<<8
	if uint32(d) < uint32(k) {
		h = k
		i = d
		d = h
		s = i
		goto c
	}
	l = 0
	if k == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 75019
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8645452
	Fn19851(m, 11, 9005116, b+32)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 11
	c = l
a:
	m.G0 = b + 48
	return c
d:
	v = 0
	if d <= q-4 {
		c = v
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 75026
	*(*int32)(unsafe.Add(a, uint32(b))) = 8645452
	Fn19851(m, 11, 9005116, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 11
	c = v
	goto a
e:
	if uint32(f) <= 3 {
		goto f
	}
	t = d + f
	if uint32(r) < uint32(t) {
		goto g
	}
	u = 8
	H = f<<(uint(u)%32) | int32(uint32(f&65280)>>(uint(u)%32))
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(H)
	c = t + g
	goto a
f:
	j = g + n
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j)+7)))
	if 57 < uint32(C) {
		c = 0
		goto a
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	*(*uint16)(unsafe.Add(a, uint32(g+s))) = uint16(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j)+7)))
	F = E + f
	*(*uint8)(unsafe.Add(a, uint32(j)+7)) = uint8(F)
	c = e
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 75004
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8645452
	Fn19851(m, 11, 9005116, b+16)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = 11
		c = 0
		goto a
	}
b:
	return 0
}
func Fn20332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aA, f, aB, aC, k, G, H, I, b, c, t, J, u, K, L, i int32
	var N, l, O, v, P, Q, w, n, R, S, T, U, V, aD, W, X int32
	var g, o, Y, Z, aa, d, e, x, ab, y, ac, ad, j, ae, p, af int32
	var z, ag, ah, A, q, ai, aj, ak, al, am, aE, an, ao, h, aF, ap int32
	var aq, ar, B, C, D, as, at, au, E, av, r, s, aG, aw, aH, aI int32
	var aJ, aK, aL, aM, ax, F int32
	var ay, az int64
	aA = m.G0
	f = aA - 16
	m.G0 = f
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	k = int32(*(*int8)(unsafe.Add(a, uint32(l2)+1)))
	if 0 <= k {
		g = k
		goto c
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(l2)+2)))
	H = G & 255
	if 0 <= G {
		goto g
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(l2)+3)))
	if 0 <= I {
		goto h
	}
	b = l2 + 1
	c = f + 8
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	J = base.I32_extend8_s(t)
	if 0 <= J {
		goto i
	}
	u = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	if 0 <= u {
		goto j
	}
	K = u & 255
	L = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	i = (L&127 | t<<14) & 2080895
	if 0 <= L {
		goto k
	}
	N = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	l = (N&127 | K<<14) & 2080895
	if 0 <= N {
		goto l
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	v = O | i<<14
	P = base.I32_extend8_s(O)
	if 0 <= P {
		goto m
	}
	Q = int32(*(*int8)(unsafe.Add(a, uint32(b)+5)))
	w = Q&255 | l<<14
	n = l | i<<7
	if 0 <= Q {
		goto n
	}
	R = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
	S = R&255 | v<<14
	if 0 <= R {
		goto o
	}
	T = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
	U = T&255 | w<<14
	V = S & 2080895
	if 0 <= T {
		goto p
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	W = 15
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(U<<8&532709120|(aD|V<<(uint(W)%32))) | base.I64_extend_i32_u(int32(uint32(P)>>3)&W|n<<4)<<32
a:
	ay = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if 4294967296 <= uint64(ay) {
		goto q
	}
	X = base.I32_wrap_i64(ay)
r:
	g = X
c:
	o = int32(*(*int8)(unsafe.Add(a, uint32(l4)+1)))
	if 0 <= o {
		h = o
		goto d
	}
	Y = int32(*(*int8)(unsafe.Add(a, uint32(l4)+2)))
	Z = Y & 255
	if 0 <= Y {
		goto s
	}
	aa = int32(*(*int8)(unsafe.Add(a, uint32(l4)+3)))
	if 0 <= aa {
		goto t
	}
	d = l4 + 1
	e = f + 8
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ab = base.I32_extend8_s(x)
	if 0 <= ab {
		goto u
	}
	y = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if 0 <= y {
		goto v
	}
	ac = y & 255
	ad = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	j = (ad&127 | x<<14) & 2080895
	if 0 <= ad {
		goto w
	}
	ae = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	p = (ae&127 | ac<<14) & 2080895
	if 0 <= ae {
		goto x
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	z = af | j<<14
	ag = base.I32_extend8_s(af)
	if 0 <= ag {
		goto y
	}
	ah = int32(*(*int8)(unsafe.Add(a, uint32(d)+5)))
	A = ah&255 | p<<14
	q = p | j<<7
	if 0 <= ah {
		goto z
	}
	ai = int32(*(*int8)(unsafe.Add(a, uint32(d)+6)))
	aj = ai&255 | z<<14
	if 0 <= ai {
		goto A
	}
	ak = int32(*(*int8)(unsafe.Add(a, uint32(d)+7)))
	al = ak&255 | A<<14
	am = aj & 2080895
	if 0 <= ak {
		goto B
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	an = 15
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(al<<8&532709120|(aE|am<<(uint(an)%32))) | base.I64_extend_i32_u(int32(uint32(ag)>>3)&an|q<<4)<<32
b:
	az = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if 4294967296 <= uint64(az) {
		goto C
	}
	ao = base.I32_wrap_i64(az)
D:
	h = ao
d:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(aF)+28))
	if g < h {
		goto E
	}
	aq = h
F:
	ar = base.I32_div_s(aq-13, int32(2))
	B = 0
	if ar == B {
		r = B
		goto e
	}
	C = l2 + aC
	D = l4 + aB
	as = ar
G:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if at == au {
		goto H
	}
	r = at - au
e:
	if r != 0 {
		goto I
	}
	s = g - h
J:
	if s == 0 {
		goto K
	}
	aL = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if aM != 0 {
		goto L
	}
	ax = s
M:
	F = ax
f:
	m.G0 = f + 16
	return F
g:
	g = k&127<<7 | H
	goto c
h:
	g = H<<7&16256 | k&127<<14 | I
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(t)
	goto a
j:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(u)&255 | base.I64_extend_i32_u(J)&127<<7
	goto a
k:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(i | K<<7&16256)
	goto a
l:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(l | i<<7)
	goto a
m:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(v|l<<7) | base.I64_extend_i32_u(int32(uint32(i)>>18))<<32
	goto a
n:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(w|v<<7&266354560) | base.I64_extend_i32_u(int32(uint32(n)>>18))<<32
	goto a
o:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(S&-266354561|w<<7&266354560) | base.I64_extend_i32_u(int32(uint32(n)>>11))<<32
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(U&-266354561|V<<7) | base.I64_extend_i32_u(int32(uint32(n)>>4))<<32
	goto a
q:
	X = -1
	goto r
s:
	h = o&127<<7 | Z
	goto d
t:
	h = Z<<7&16256 | o&127<<14 | aa
	goto d
u:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(x)
	goto b
v:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(y)&255 | base.I64_extend_i32_u(ab)&127<<7
	goto b
w:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(j | ac<<7&16256)
	goto b
x:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(p | j<<7)
	goto b
y:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(z|p<<7) | base.I64_extend_i32_u(int32(uint32(j)>>18))<<32
	goto b
z:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(A|z<<7&266354560) | base.I64_extend_i32_u(int32(uint32(q)>>18))<<32
	goto b
A:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(aj&-266354561|A<<7&266354560) | base.I64_extend_i32_u(int32(uint32(q)>>11))<<32
	goto b
B:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(al&-266354561|am<<7) | base.I64_extend_i32_u(int32(uint32(q)>>4))<<32
	goto b
C:
	ao = -1
	goto D
E:
	aq = g
	goto F
H:
	E = 1
	av = as - E
	if av != 0 {
		C = C + E
		D = D + E
		as = av
		goto G
	}
	r = B
	goto e
I:
	s = r
	goto J
K:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(ap)+6)))
	if uint32(aG) < 2 {
		F = 0
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aH == 0 {
		goto N
	}
O:
	aJ = Fn20265(m, l3, l2, aw, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto P
	}
	F = aJ
	goto f
N:
	Fn20279(m, l5, l4, aw)
	a = m.M
	aI = m.ExcPending
	if aI == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = 1
		goto O
	}
P:
	return 0
L:
	ax = 0 - s
	goto M
}
func Fn20338(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, b, n, o, p, C, D, E, q, F, G, r, i, c, H, j int32
	var I, J, k, K, s, L, t, d, u, e, v, N, O, P, w, Q int32
	var h int32
	var f, l, x, R, y, z, S, A, g, T int64
	B = m.G0
	b = B - 16
	m.G0 = b
	f = *(*int64)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if n != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	l = base.I64_extend_i32_s(o)
	x = base.I64_rem_s(f, l)
	if x == 0 {
		goto e
	}
	r = o
f:
	i = base.I32_wrap_i64(x)
	c = r - i
	if l1 <= c {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l1 <= j {
		goto h
	}
	if j < 64 {
		goto i
	}
	A = base.I64_extend_i32_s(j) << 1
j:
	g = A
k:
	if g < base.I64_extend_i32_s(l1) {
		g = g << 1
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = Fn19865(m, J, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if k == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = k
	*(*uint32)(unsafe.Add(a, uint32(l0)+16)) = uint32(g)
	s = k
m:
	if c != 0 {
		goto n
	}
o:
	T = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T + base.I64_extend_i32_s(c)
	t = l1 - c
	if 0 < t {
		goto p
	}
q:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l2))) = Q
c:
	h = 0
b:
	m.G0 = b + 16
	return h
d:
	*(*int64)(unsafe.Add(a, uint32(l0))) = f + base.I64_extend_i32_s(l1)
	*(*int32)(unsafe.Add(a, uint32(l2))) = n + base.I32_wrap_i64(f)
	goto c
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	R = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	y = R - f
	if y < l {
		goto r
	}
	z = l
s:
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+8))
	q = m.T0[E].(func(*base.Module, int32, int32, int32, int64) int32)(m, p, C, base.I32_wrap_i64(z), f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if q != 0 {
		h = q
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	r = G
	goto f
r:
	z = y
	goto s
a:
	return 0
g:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l2))) = H + i
	S = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = S + base.I64_extend_i32_s(l1)
	goto c
h:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	s = I
	goto m
i:
	A = 128
	goto j
l:
	h = 7
	goto b
n:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	base.MemoryCopy(m, s, L+i, c)
	goto o
p:
	d = t
t:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if d < u {
		goto u
	}
	e = u
v:
	v = Fn20338(m, l0, e, b+12)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if v != 0 {
		h = v
		goto b
	}
	if e != 0 {
		goto w
	}
x:
	w = d - e
	if 0 < w {
		d = w
		goto t
	}
	goto q
u:
	e = d
	goto v
w:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	base.MemoryCopy(m, O+(l1-d), P, e)
	goto x
}
func Fn20365(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var t, u, h, v, w, x, y, z, i, A, B, C, c, D, E, F int32
	var G, H, d, I, J, K, e, L, N, O, P, f, j, b, k, Q int32
	var R, l, S, g, T, n, U int32
	var o, p, q, r, s int64
	_, _ = J, Q
	t = m.G0
	m.G0 = t - 32
	u = m.G0
	if u < 0 {
		goto e
	}
	h = Fn20080(m, l0, 9245745)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if h != 0 {
		goto f
	}
	if l0 != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, _consts[88]))
	if y != 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, _consts[95]))
	O = m.T0[N].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = O
i:
	if f != 0 {
		b = f
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	j = 7
j:
	n = j
k:
	U = m.G0
	m.G0 = U + 32
	return n
e:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(l4))) = b
	Q = Fn20084(m, l0, 2, k)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	l = *(*int32)(unsafe.Add(a, uint32(l3)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if S == 98 {
		goto l
	}
	g = 1
m:
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(g)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l+g)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(base.B2i32(T == 116))
	n = 0
	goto k
a:
	return 0
f:
	j = h
	goto j
g:
	w = Fn19876(m, l0, 20)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = w
	goto i
h:
	z = *(*int32)(unsafe.Add(a, _consts[96]))
	i = m.T0[z].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[97]))
	if uint32(B) <= 19 {
		goto n
	}
o:
	o = *(*int64)(unsafe.Add(a, _consts[98]))
	if o <= 0 {
		goto c
	}
	p = base.I64_extend_i32_s(i)
	q = int64(*(*uint32)(unsafe.Add(a, _consts[91])))
	if o-p <= q {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[99])) = 0
c:
	C = *(*int32)(unsafe.Add(a, _consts[95]))
	c = m.T0[C].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, _consts[90]))
	F = m.T0[E].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[91]))
	d = F + H
	*(*int32)(unsafe.Add(a, _consts[91])) = d
	I = *(*int32)(unsafe.Add(a, _consts[100]))
	if uint32(I) < uint32(d) {
		goto q
	}
r:
	J = 25702052
	K = *(*int32)(unsafe.Add(a, _consts[92]))
	e = K + 1
	*(*int32)(unsafe.Add(a, _consts[92])) = e
	L = *(*int32)(unsafe.Add(a, _consts[101]))
	if uint32(e) <= uint32(L) {
		b = c
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[101])) = e
	b = c
	goto b
n:
	*(*int32)(unsafe.Add(a, _consts[97])) = 20
	goto o
p:
	*(*int32)(unsafe.Add(a, _consts[99])) = 1
	r = *(*int64)(unsafe.Add(a, _consts[102]))
	if r == 0 {
		goto c
	}
	if q < r-p {
		goto c
	}
	goto d
q:
	*(*int32)(unsafe.Add(a, _consts[100])) = d
	goto r
l:
	g = 2
	goto m
}
func Fn20533(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, p, q, b, r, f, s, g, t, h, c, i, u, v, w, x int32
	var y, j, k, z, e, A, B, C, D, E, l, F, G, H, I, J int32
	var K, L, N, O, P, Q, n, R, S, T, U int32
	var d int64
	_ = P
	o = m.G0
	m.G0 = o - 32
	p = m.G0
	if p < 0 {
		goto c
	}
	if l2 == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if q != 0 {
		goto a
	}
	b = l2
d:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if r&3 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if f == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 63 < s {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if g != 0 {
		goto e
	}
f:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if h != 44 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn20533(m, l0, l1, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if n == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if T == 0 {
		b = n
		goto d
	}
a:
	U = m.G0
	m.G0 = U + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	t = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if t != 0 {
		goto a
	}
	goto f
g:
	if h != 20 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i = *(*int32)(unsafe.Add(a, uint32(c)+24))
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 1 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if v&8 != 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i)+21)))
	if w&4 != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if y != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+28))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	e = Fn20017(m, k, base.I64_extend_i32_u(z<<2+8))
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if e == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
	Fn20560(m, l0, c, -1, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	Fn19878(m, k, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 2048
	E = 156
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(E)
	l = *(*int32)(unsafe.Add(a, uint32(c)+24))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+23)))
	G = F | 4
	*(*uint8)(unsafe.Add(a, uint32(l)+23)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = *(*int32)(unsafe.Add(a, uint32(c)+24))
	J = Fn20445(m, l0, H, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = J
	if j != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	P = Fn20515(m, l0, 14103, c)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		goto a
	}
b:
	return
h:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	N = Fn20420(m, l0, 44, L, j)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	goto i
}
func Fn20806(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, z, e, A, s, k, b, c, l, n, B, C, t, f, D, E int32
	var F, G, d, g, o, H, I, h, u, v, J, K, L, p, q, N int32
	var O, P, Q, i, w, r, R, S, T int32
	var U, V, j int64
	var x float64
	_ = G
	y = Fn19861(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto d
	}
	e = Fn19863(m, base.I64_extend_i32_s(l1<<2|1))
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	if 0 < l1 {
		goto g
	}
	r = e
h:
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(R)
	Fn20004(m, l0, e, base.I64_extend_i32_s(r-e), 14029, 16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return
d:
	Fn19997(m, l0)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		return
	}
a:
	return
g:
	s = l1
	k = l2
	b = e
i:
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if l&36 != 0 {
		goto j
	}
	if l&8 != 0 {
		goto k
	}
	n = 0
	if l&18 == n {
		o = n
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if B == 0 {
		o = n
		goto e
	}
	C = m.G0
	t = 16
	f = C - t
	m.G0 = f
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	G = Fn20042(m, D, f+8, E, F)
	a = m.M
	V = *(*int64)(unsafe.Add(a, uint32(f)+8))
	m.G0 = f + t
	j = V
f:
	if 1114111 < uint64(j) {
		goto l
	}
	d = base.I32_wrap_i64(j)
	g = d & 2097151
	if 127 < uint32(g) {
		goto m
	}
	o = g
e:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(o)
	i = b + 1
b:
	w = s - 1
	if w != 0 {
		s = w
		k = k + 4
		b = i
		goto i
	}
	r = i
	goto h
n:
	p = 63
	q = 128
	N = d&p | q
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(N)
	O = int32(uint32(d)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(O)
	P = int32(uint32(d)>>6)&p | q
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(P)
	Q = int32(uint32(d)>>12)&p | q
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(Q)
	i = b + 4
	goto b
c:
	u = 63
	v = 128
	J = h&u | v
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(J)
	K = int32(uint32(h)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(K)
	L = int32(uint32(h)>>6)&u | v
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(L)
	i = b + 3
	goto b
m:
	if uint32(g) <= 2047 {
		goto o
	}
	if 65535 < uint32(g) {
		goto n
	}
	h = g
	goto c
j:
	U = *(*int64)(unsafe.Add(a, uint32(c)))
	j = U
	goto f
k:
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_gt(base.F64_abs(x), float64(9.223372036854775e+18)) == 0 {
		j = base.I64_trunc_sat_f64_s(x)
		goto f
	}
	h = 65533
	goto c
l:
	h = 65533
	goto c
o:
	H = d&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(H)
	I = int32(uint32(d)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(I)
	i = b + 2
	goto b
}
func Fn21050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, z, A, B, o, b, C, p, q, d, r, s, e, h, i, f int32
	var j, D, t, g, u, v, k, l, E, c, w, x, F, G, H, I int32
	var J, K, L, N, O, P, Q, R int32
	var y int64
	_, _ = L, O
	n = 0
	z = Fn27955(m, l1)
	a = m.M
	A = Fn19861(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto d
	}
	y = base.I64_extend_i32_u(z) + 1
	b = Fn19863(m, y)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
	*(*int32)(unsafe.Add(a, uint32(l3))) = p
	if b != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	return 0
e:
	q = base.I32_wrap_i64(y)
	if q != 0 {
		goto g
	}
h:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch d - 34 {
	case 0, 5:
		goto b
	case 1, 2, 3, 4:
		goto i
	default:
	}
	switch d - 91 {
	case 0, 5:
		goto b
	default:
	}
i:
	c = 0
j:
	w = c + l1
	x = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	if 0 <= x {
		goto k
	}
l:
	c = c + 1
	goto j
a:
	return 0
d:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	*(*int32)(unsafe.Add(a, uint32(l3))) = o
	goto f
g:
	base.MemoryCopy(m, b, l1, q)
	goto h
b:
	r = 1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if s == 0 {
		k = r
		l = n
		goto c
	}
	if d == 91 {
		goto m
	}
	e = d
n:
	h = r
	i = s
	f = n
o:
	j = h + 1
	if e != i&255 {
		goto p
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b+j))))
	if e != D {
		goto q
	}
	t = e
	g = h + 2
r:
	*(*uint8)(unsafe.Add(a, uint32(b+f))) = uint8(t)
	u = f + 1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g+b))))
	if v != 0 {
		h = g
		i = v
		f = u
		goto o
	}
	k = g
	l = u
c:
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(b+l))) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	return k + l1
m:
	e = 93
	goto n
p:
	t = i
	g = j
	goto r
q:
	k = j
	l = f
	goto c
s:
	if c != 0 {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, _consts[88]))
	if H != 0 {
		goto u
	}
v:
	Q = *(*int32)(unsafe.Add(a, _consts[89]))
	m.T0[Q].(func(*base.Module, int32))(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return 0
k:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[103]))))
	if F == 0 {
		goto s
	}
	goto l
t:
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(c+b))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	return w
u:
	I = *(*int32)(unsafe.Add(a, _consts[90]))
	J = m.T0[I].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = 25702016
	N = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[91])) = N - J
	O = 25702052
	P = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, _consts[92])) = P - 1
	goto v
}
func Fn21293(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, b, s, c, t, u, v, i, j, e, w, f, g, d, x, y int32
	var z, k, l, A, h, n, o, p, B, q, C, D, E, F, G, H int32
	r = m.G0
	b = r - 320
	m.G0 = b
	if l0 == 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if s&8 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if c != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[104]))
	if v <= 0 {
		goto a
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i+l1<<2+192)))
	if j != 0 {
		goto f
	}
	if c != 0 {
		goto g
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	Fn21455(m, l0, 9006095, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
a:
	m.G0 = b + 320
	return
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if t <= 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[104]))
	if 0 < u {
		goto e
	}
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	e = Fn21616(m, b - -64, 255, 9005920, b+48)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if e != 255 {
		goto h
	}
	p = 9224904
i:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if B&8 == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if q != 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, _consts[104]))
	if E <= 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b - -64
	Fn21455(m, l0, 8559507, b+16)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		goto a
	}
b:
	return
h:
	f = 255 - e
	g = b - -64 + e
	d = j
l:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	if x&1 != 0 {
		goto m
	}
	k = 9290076
n:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	l = Fn21616(m, g, f, 9005187, b+32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	h = f - l
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if n == 0 {
		goto o
	}
	if h != 0 {
		f = h
		g = g + l
		d = n
		goto l
	}
o:
	if h != 0 {
		goto p
	}
	o = 9224904
q:
	p = o
	goto i
m:
	k = 9355702
	goto n
p:
	o = 9355702
	goto q
j:
	C = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if C <= 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[104]))
	if 0 < D {
		goto k
	}
	goto a
g:
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if G <= 0 {
		goto a
	}
	goto c
	goto c
}
func Fn21544(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, w, b, c, f, l, n, o, x, y, p, s, t, u, z, A int32
	var v, g, h, i, j, B, C, D, E, F, G, k, e, d, q int32
	r = 0
	w = m.G0
	b = w - 16
	m.G0 = b
	if l1 == r {
		goto h
	}
	c = l0
	f = l1
i:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(l)
	if uint32(f) < 3 {
		goto b
	}
	if l&255 != 37 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((n-48)&255) < 10 {
		goto e
	}
	switch n - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto e
	default:
	}
b:
	v = 1
	g = f - v
	h = l
	i = c + v
j:
	if uint32((h-48)&255) < 10 {
		goto a
	}
	if uint32((h&-33-65)&255) < 26 {
		goto a
	}
	j = h & 255
	switch j - 43 {
	case 0:
		goto k
	case 1:
		goto f
	case 2, 3:
		goto a
	default:
	}
	if j == 126 {
		goto a
	}
	if j != 95 {
		goto f
	}
a:
	B = Fn22102(m, l2, b+15, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	k = i
	e = g
	d = B
d:
	if e == 0 {
		q = d
		goto g
	}
	if d == 0 {
		c = k
		f = e
		goto i
	}
	q = d
g:
	m.G0 = b + 16
	return q
h:
	q = r
	goto g
e:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32((o-48)&255) < 10 {
		goto l
	}
	switch o - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		goto b
	}
l:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[105]))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[105]))))
	p = x&15 | y<<4
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(p)
	s = 3
	t = f - s
	u = c + s
	if p&255 != 43 {
		g = t
		h = p
		i = u
		goto j
	}
	z = Fn22102(m, l2, 9131087, 3)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		k = u
		e = t
		d = z
		goto d
	}
c:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	F = Fn22104(m, l2, 9014778, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	k = i
	e = g
	d = F
	goto d
k:
	D = Fn22103(m, l2, 9208342)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	k = i
	e = g
	d = D
	goto d
}
func Fn21705(m *base.Module, l0 int32, l1 int64) {
	b := m.M
	var j, a, f, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A, g, B int32
	var d, h, c, i, e, C, D int64
	_, _, _, _, _, _, _ = l, o, q, s, u, x, z
	j = m.G0
	a = j - 128
	m.G0 = a
	if l1 <= 0 {
		goto c
	}
	d = base.I64_div_u_s(l1, int64(3600))
	if uint64(l1) <= 359999 {
		goto d
	}
	e = base.I64_div_u_s(l1, int64(86400))
	if uint64(l1) <= 8639999 {
		goto e
	}
	if uint64(l1) <= 86399999 {
		goto f
	}
	if uint64(l1) <= 2591999999 {
		goto g
	}
	if uint64(l1) <= 3153599999999 {
		goto h
	}
	g = 7
	base.MemoryCopy(m, l0, int32(8415572), g)
	B = 0
	*(*uint8)(unsafe.Add(b, uint32(l0+g))) = uint8(B)
a:
	m.G0 = a + 128
	return
c:
	f = 7
	base.MemoryCopy(m, l0, int32(9298429), f)
	k = 0
	*(*uint8)(unsafe.Add(b, uint32(l0+f))) = uint8(k)
	goto a
d:
	h = d*-3600 + l1
	c = base.I64_div_s(h, int64(60))
	if uint64(l1) <= 35999 {
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
	q = Fn21616(m, l0, 8, 8698832, a+48)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
i:
	i = c*-60 + h
	if 3600 <= uint64(l1) {
		goto j
	}
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = i
	*(*int64)(unsafe.Add(b, uint32(a))) = c
	o = Fn21616(m, l0, 8, 8885453, a)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto a
j:
	*(*int64)(unsafe.Add(b, uint32(a+32))) = i
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = d
	l = Fn21616(m, l0, 8, 8885434, a+16)
	b = m.M
	n = m.ExcPending
	if n == 0 {
		goto a
	}
b:
	return
e:
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = e
	C = base.I64_div_s(e*-86400+l1, int64(3600))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = C
	s = Fn21616(m, l0, 8, 8740794, a - -64)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto a
f:
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = e
	u = Fn21616(m, l0, 8, 8935953, a+80)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto a
g:
	w = base.I32_div_u_s(base.I32_wrap_i64(l1), int32(2592000))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = base.I64_extend_i32_u(w)
	x = Fn21616(m, l0, 8, 8698825, a+96)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto a
h:
	D = base.I64_div_u_s(l1, int64(31536000))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = D
	z = Fn21616(m, l0, 8, 8411993, a+112)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn21810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var i, d, b, j, n, c, e, k, y, o, p, q, r, f, z, s int32
	var l, h, A, B, C, D, t, E, F, G, u, H, I, J, K, L int32
	var N, O, P, v, Q, R, S, T, w, U, x, V, W, g int32
	i = 0
	d = m.G0
	b = d + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l6))) = i
	j = d + -8
	n = 16389
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(i)
	if l0 == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c == 0 {
		goto c
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(c)+84)))
	if e == 0 {
		goto g
	}
	k = e << 1
h:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(k+(c+84)))))
	if n == y {
		goto c
	}
	o = k - 2
	if o != 0 {
		k = o
		goto h
	}
	if 14 < uint32(e) {
		goto c
	}
	p = e
i:
	q = 1
	*(*uint16)(unsafe.Add(a, uint32(c+p<<(uint(q)%32))+86)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	r = e + q
	*(*uint16)(unsafe.Add(a, uint32(c)+84)) = uint16(r)
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(r)
c:
	f = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, 1, l5, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	s = d + -8
	l = int32(*(*uint16)(unsafe.Add(a, uint32(s)+4)))
	if l == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(s)))
	if h == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if A != 764702 {
		goto d
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(h)+84)))
	if uint32(B) < uint32(l) {
		goto d
	}
	C = l - 1
	*(*uint16)(unsafe.Add(a, uint32(h)+84)) = uint16(C)
d:
	if l0 == 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if D&8 == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if t != 0 {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, _consts[106]))
	if G <= 0 {
		goto b
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l3
	if l3 == 3 {
		goto l
	}
	u = 8411934
m:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	Fn21457(m, l0, 8428227, d+-32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	if f != -1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l5
	Fn21447(m, l0, 8539914, d+-48)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = 23
e:
	m.G0 = b - -64
	return g
g:
	p = i
	goto i
a:
	return 0
j:
	E = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if E <= 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[106]))
	if 0 < F {
		goto k
	}
	goto b
l:
	u = 8616863
	goto m
o:
	if f != l5 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = l5
	g = 0
	goto e
n:
	if f != 268435457 {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = *(*int32)(unsafe.Add(a, uint32(I)+36))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+24)))
	if K&16 != 0 {
		goto q
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+204)))
	O = N | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+204)) = uint8(O)
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if P&8 == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if v != 0 {
		goto r
	}
	S = *(*int32)(unsafe.Add(a, _consts[106]))
	if S <= 0 {
		goto f
	}
s:
	Fn21457(m, l0, 8469458, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
f:
	w = Fn21902(m, l0, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if w != 0 {
		goto t
	}
	x = 81
u:
	g = x
	goto e
q:
	Fn21447(m, l0, 8900585, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = 23
	goto e
r:
	Q = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if Q <= 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, _consts[106]))
	if 0 < R {
		goto s
	}
	goto f
t:
	x = w
	goto u
p:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	Fn21447(m, l0, 8428164, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = 23
	goto e
}
func Fn21879(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, F, d, v, G, w, e, x, i, f, n, H, I, h, b, o int32
	var J, y, K, g, p, L, z, A, c, j, k, N, B, O, P, Q int32
	var q, r int32
	var R, S, s, T, U, t, C, D, E, u int64
	l = 0
	F = m.G0
	d = F - 16
	m.G0 = d
	v = -1
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if G == l {
		goto f
	}
	w = l0 + 8
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	S = *(*int64)(unsafe.Add(a, uint32(w)))
	s = R - S
	if 9223372036853 < s {
		goto g
	}
	if s < -9223372036853 {
		goto h
	}
	T = int64(*(*int32)(unsafe.Add(a, uint32(l1)+8)))
	U = int64(*(*int32)(unsafe.Add(a, uint32(w)+8)))
	t = T + s*1000000 - U
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		goto i
	}
	A = 0
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	q = l
	r = v
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = r
	m.G0 = d + 16
	return q
f:
	q = l
	r = v
	goto d
g:
	t = 9223372036854775807
	goto c
h:
	t = int64(-9223372036854775807 - 1)
	goto c
a:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(k))) = N
	B = k
l:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	P = O & 254
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	Q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	q = 1
	r = Q
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	C = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if C != int64(-9223372036854775807-1) {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = e
	j = K
	goto a
b:
	L = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(p))) = L
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = z
	if u <= t {
		c = g
		j = z
		goto a
	}
	A = g
	goto j
m:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if x == 0 {
		goto n
	}
	i = e
	f = x
	n = d + 8
o:
	D = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if D == int64(-9223372036854775807-1) {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if I != 0 {
		h = f
		goto e
	}
	g = f
	p = n
	u = D
	goto b
n:
	g = e
	p = d + 8
	u = C
	goto b
q:
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	c = b
	j = y
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(n))) = h
	b = *(*int32)(unsafe.Add(a, uint32(h)))
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	E = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if E != int64(-9223372036854775807-1) {
		goto r
	}
	goto q
p:
	h = i
	goto e
r:
	if o == 0 {
		g = b
		p = h
		u = E
		goto b
	}
	i = b
	f = o
	n = h
	goto o
k:
	B = j
	goto l
}
func Fn21894(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, n, c, b, f, o, p, q, r, s, t, u, v, h, w, x int32
	var y, g, i, j, z, A, B, k, C, D, E, F, l, G, H, I int32
	var J, K, L, N, O, d int32
	var P, Q, R, S int64
	e = 0
	n = m.G0
	c = n - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	if f&65536 != 0 {
		goto h
	}
i:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+440)))
	if q&8 == 0 {
		goto d
	}
	P = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	Q = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+176)))
	if P != 0-Q {
		goto d
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	if r&1 == 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+36))
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if u&-1073741821 != 0 {
		goto e
	}
d:
	if f&8 == 0 {
		d = e
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	S = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+176)))
	if R != 0-S {
		d = e
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if v&8 == 0 {
		g = f
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if h != 0 {
		goto l
	}
m:
	Fn21450(m, l0, 8489382, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	g = y
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+2076)) = g & -9
e:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2074)))
	j = i + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+2074)) = uint8(j)
	if 5 <= uint32(i) {
		goto n
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if B&8 == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if k != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j & 255
	Fn21450(m, l0, 9242879, c+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
g:
	E = *(*int32)(unsafe.Add(a, uint32(l0+1920)+4))
	F = *(*int32)(unsafe.Add(a, _consts[107]))
	l = m.T0[F].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	if l == 0 {
		goto q
	}
	if b == 0 {
		goto b
	}
	switch int32(1) {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	default:
	}
b:
	L = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = L | 256
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	O = N&65407 | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+277)) = uint16(O)
	d = 0
a:
	m.G0 = c + 32
	return d
h:
	o = *(*int32)(unsafe.Add(a, uint32(b)+36))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if p&-1073479677 == 0 {
		d = e
		goto a
	}
	goto i
j:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+277)))
	if s&2 == 0 {
		goto e
	}
	goto k
l:
	w = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if w <= 0 {
		g = f
		goto f
	}
	goto m
c:
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(c))) = 5
	Fn21447(m, l0, 8625013, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+2074)) = uint8(A)
	d = 55
	goto a
o:
	C = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if C <= 0 {
		goto g
	}
	goto p
q:
	d = 27
	goto a
t:
	J = Fn21317(m, b)
	a = m.M
	if J != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = K | 4
	goto b
s:
	I = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = I | 4
	goto b
r:
	H = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = H & -5
	goto b
}
func Fn21914(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, aO, N, k, l, O, P, aP, aQ, f, Q, n, aR, aS, R, S int32
	var T, aT, o, U, aU, p, aV, q, aW, V, aX, r, aY, W, aZ, s int32
	var X, t, u, v, Y, Z, a0, w, aa, ab, g, x, ac, b, d, ad int32
	var ae, af, a1, a2, a3, ag, a4, a5, a6, ah, a7, a8, ai, a9, ba, bb int32
	var aj, bc, bd, be, y, z, A, ak, B, al, am, bf, C, an, ao, ap int32
	var aq, i, ar, bg, bh, bi, bj, bk, as, at, bl, bm, D, au, av, bn int32
	var E, aw, ax, h, F, ay, c, e, az, aA, aB, bo, bp, bq, aC, br int32
	var bs, bt, aD, bu, bv, aE, bw, bx, by, aF, bz, bA, bB, G, H, I int32
	var aG, J, aH, aI, bC, K, aJ, aK, aL, aM, j, aN, bD, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, bM int32
	L = 0
	if l2 == L {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+62)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[108]))))
	O = l & l1
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<2)))
	if P == 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = O
	Q = P
	n = L
f:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(f+aQ))))
	if uint32(aR) < uint32(n&255) {
		goto b
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(f+aP))))
	if aS == l1 {
		goto g
	}
	R = 1
	S = (f + R) & l
	T = *(*int32)(unsafe.Add(a, uint32(N+S<<2)))
	if T != 0 {
		f = S
		Q = T
		n = n + R
		goto f
	}
b:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+60)))
	if uint32(aT) <= uint32(l) {
		goto c
	}
	if 7 < uint32(k) {
		goto d
	}
	o = 1
	U = k + o
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(U&255)+uint32(_consts[108]))))
	p = aU + o
	aV = *(*int32)(unsafe.Add(a, _consts[109]))
	q = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, o, p*6)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if q == 0 {
		goto d
	}
	V = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+60)) = uint16(V)
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+62)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+62)) = uint8(U)
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = q + p<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p + W
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[108]))))
	s = V
	X = 0
h:
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<2)))
	if t != 0 {
		goto i
	}
j:
	as = X + 1
	at = as & 255
	if uint32(at) <= uint32(aZ) {
		s = at
		X = as
		goto h
	}
	if r == l0+12 {
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, _consts[110]))
	m.T0[bl].(func(*base.Module, int32))(m, r)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
c:
	D = 0
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+62)))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[108]))))
	E = bn & l1
	aw = au + E<<2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if ax == D {
		goto k
	}
	h = l1
	F = l2
	ay = au
	c = E
	e = D
	az = av
	aA = aw
	aB = ax
l:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo+c))))
	if uint32(bp) < uint32(e&255) {
		goto m
	}
	G = h
	H = F
	I = ay
	aG = e
	J = az
n:
	aH = 1
	aI = aG + aH
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[108]))))
	K = bC & (c + aH)
	aJ = I + K<<2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if aK != 0 {
		h = G
		F = H
		ay = I
		c = K
		e = aI
		az = J
		aA = aJ
		aB = aK
		goto l
	}
	aL = G
	aM = H
	j = K
	aN = aI
o:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(bD+j))) = uint8(aL)
	bE = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bE+j<<2))) = aM
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(bF+j))) = uint8(aN)
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+60)))
	bH = bG + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+60)) = uint16(bH)
	return 0
e:
	Fn21915(m, l0, l1, 0)
	a = m.M
	aO = m.ExcPending
	if aO == 0 {
		return 0
	}
a:
	return 0
d:
	bL = *(*int32)(unsafe.Add(a, _consts[110]))
	m.T0[bL].(func(*base.Module, int32))(m, l2)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	return 27
g:
	bI = *(*int32)(unsafe.Add(a, _consts[110]))
	m.T0[bI].(func(*base.Module, int32))(m, Q)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bK+f&255<<2))) = l2
	return 0
i:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(s+aY))))
	v = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+62)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[108]))))
	w = a0 & u
	aa = Y + w<<2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ab == v {
		goto p
	}
	g = u
	x = t
	ac = Y
	b = w
	d = v
	ad = Z
	ae = aa
	af = ab
q:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1+b))))
	if uint32(a2) < uint32(d&255) {
		goto r
	}
	y = g
	z = x
	A = ac
	ak = d
	B = ad
s:
	al = 1
	am = ak + al
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[108]))))
	C = bf & (b + al)
	an = A + C<<2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if ao != 0 {
		g = y
		x = z
		ac = A
		b = C
		d = am
		ad = B
		ae = an
		af = ao
		goto q
	}
	ap = y
	aq = z
	i = C
	ar = am
t:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(bg+i))) = uint8(ap)
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bh+i<<2))) = aq
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(bi+i))) = uint8(ar)
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+60)))
	bk = bj + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+60)) = uint16(bk)
	goto j
p:
	ap = u
	aq = t
	i = w
	ar = v
	goto t
r:
	*(*int32)(unsafe.Add(a, uint32(ae))) = x
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ag = a3 + b
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	a5 = a4 ^ d
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(a5)
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ah = a6 + b
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(d)
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = a8 + b
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	ba = a9 ^ g
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(ba)
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aj = bb + b
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(g)
	bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+62)))
	y = g ^ bc
	z = af
	A = bd
	ak = d ^ a7
	B = be
	goto s
k:
	aL = l1
	aM = l2
	j = E
	aN = D
	goto o
m:
	*(*int32)(unsafe.Add(a, uint32(aA))) = F
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aC = bq + c
	br = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	bs = br ^ e
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(bs)
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aD = bt + c
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(e)
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aE = bv + c
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	bx = bw ^ h
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(bx)
	by = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aF = by + c
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(h)
	bA = *(*int32)(unsafe.Add(a, uint32(l0)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+62)))
	G = h ^ bz
	H = aB
	I = bA
	aG = e ^ bu
	J = bB
	goto n
}
func Fn22061(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, F, f, d, G, H, s, I, j, J, e, K, g, t, k, h int32
	var u, l, n, v, L, N, O, w, x, y, z, P, o, A, B, Q int32
	var R, i, S, T, U, V, p, q, W, C, X, Y, Z, aa, ab, D int32
	var ac, E, ad, ae, af, ag, r, ah, ai, aj, ak, b int32
	c = 0
	F = m.G0
	f = F - 16
	m.G0 = f
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch l2 - 12 {
	case 0, 1:
		goto g
	default:
	case 3:
		goto h
	}
i:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if r == 0 {
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+52))
	aj = m.T0[ai].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, r, l1, l2, l3, l4)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	b = aj
a:
	m.G0 = f + 16
	return b
h:
	D = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(l4))) = D
	if l1 == 0 {
		b = c
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if ac&8 == 0 {
		b = c
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if E != 0 {
		goto k
	}
l:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if af <= 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	Fn21452(m, l1, l0, 9263556, f)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	b = c
	goto a
g:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	s = 10
	if H&s == s {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = l1
	j = *(*int32)(unsafe.Add(a, _consts[111]))
	if j != 23808756 {
		p = j
		q = d
		goto d
	}
	J = *(*int32)(unsafe.Add(a, _consts[112]))
	if J == 0 {
		p = j
		q = d
		goto d
	}
	e = Fn21677(m, 9119441)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[112]))
	if e == 0 {
		i = g
		goto c
	}
	if g == 0 {
		i = g
		goto c
	}
	t = g
	k = 25519140
m:
	h = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if e == 0 {
		goto e
	}
	if h == 0 {
		goto e
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if u != 0 {
		goto n
	}
	z = h
o:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	o = base.B2i32(P == 0)
f:
	if o == 0 {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	i = Q
c:
	*(*int32)(unsafe.Add(a, _consts[111])) = i
	S = *(*int32)(unsafe.Add(a, _consts[110]))
	m.T0[S].(func(*base.Module, int32))(m, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, _consts[111]))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = U
	q = V
d:
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = W
	if l2 == 12 {
		goto q
	}
	C = 4194347
r:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+52))
	Z = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, q, C)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		*(*int32)(unsafe.Add(a, uint32(l4)+4)) = Z
		ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		*(*int32)(unsafe.Add(a, uint32(ab)+36)) = I
		b = c
		goto a
	}
b:
	return 0
s:
	R = *(*int32)(unsafe.Add(a, _consts[112]))
	i = R
	goto c
e:
	o = base.B2i32(e|h == 0)
	goto f
n:
	l = e + 1
	n = h
	v = u
t:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[113]))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[113]))))
	if L != O {
		goto u
	}
	w = 1
	x = n + w
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if y != 0 {
		l = l + w
		n = x
		v = y
		goto t
	}
	z = x
	goto o
u:
	o = 0
	goto f
p:
	A = k + 4
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B != 0 {
		t = B
		k = A
		goto m
	}
	goto s
q:
	C = 4194349
	goto r
k:
	ad = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if ad <= 0 {
		b = c
		goto a
	}
	goto l
j:
	b = 48
	goto a
}
func Fn22221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, e, p, q, D, E, k, F, r, G, H, s, I, c, f, J int32
	var K, b, L, N, i, t, l, d, n, j, g, O, P, Q, u, v int32
	var R, S, w, x, T, y, U, V, W, X, Y, Z, o, z, aa, ab int32
	var A, ac, h int32
	var B int64
	C = m.G0
	e = C - 16
	m.G0 = e
	p = *(*int32)(unsafe.Add(a, uint32(l0)+792))
	if uint32(l2) < uint32(p) {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if aa == 0 {
		goto h
	}
i:
	h = -4
c:
	m.G0 = e + 16
	return h
d:
	Fn22180(m, l0, g)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = 0
	h = A
	goto c
g:
	q = p + (l2 ^ -1)
	D = *(*int32)(unsafe.Add(a, uint32(l3)))
	if uint32(q) < uint32(D) {
		goto j
	}
k:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	k = Fn22207(m, l0, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if k == 0 {
		goto l
	}
	if k == 1 {
		goto m
	}
	z = k
n:
	h = z
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(l3))) = q
	goto k
a:
	return 0
l:
	r = l1 - l2
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = r
	G = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+820))
	s = Fn22234(m, l0, G, H+l2, e+12, 0, l3)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if s != 1 {
		o = s
		goto e
	}
	c = l0 + 232
	f = -2
	if c == 0 {
		d = f
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if J == 0 {
		d = f
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if K == 0 {
		d = f
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if b == 0 {
		d = f
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if L != c {
		d = f
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 31 < uint32(N-16180) {
		d = f
		goto b
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if t != 0 {
		goto o
	}
p:
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32768
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 16180
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = -4294967295
	l = b + 1332
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	d = i
b:
	if d == 0 {
		goto q
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if Y == 0 {
		goto r
	}
s:
	o = -7
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = 0
	h = o
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = t & 1
	goto p
q:
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	j = l2 + n + 1
	g = Fn22183(m, l0, j)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if g != 0 {
		goto t
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if W == 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = 0
	h = -4
	goto c
t:
	if j != 0 {
		goto w
	}
x:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+820))
	u = l2 + g
	v = Fn22234(m, l0, P, Q+l2, e+12, u, l3)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if v != 1 {
		A = v
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)))
	if n != S {
		A = -7
		goto d
	}
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(n+u))) = uint8(w)
	x = *(*int32)(unsafe.Add(a, uint32(l0)+820))
	if l2 == w {
		goto f
	}
	if l2 == 0 {
		goto f
	}
	base.MemoryCopy(m, g, x, l2)
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+824)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+820)) = g
	Fn22180(m, l0, x)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	y = 1
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if r == U {
		o = y
		goto e
	}
	Fn22175(m, l0, 8997806)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = 0
	h = y
	goto c
w:
	base.MemoryFill(m, g, int32(0), j)
	goto x
u:
	X = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = X
	goto v
r:
	Z = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = Z
	goto s
m:
	z = -7
	goto n
h:
	ab = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = ab
	goto i
}
func Fn22499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, H, t, g, h, i, u, v, j, c, b, w, k, x, f, l int32
	var y, n, z, o, p, A, q, B, C, r, d, D, s, I, E, F int32
	var G int32
	if l4 <= 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if e == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = e & 3
	g = l2
	h = l3
	i = l4
b:
	u = *(*int32)(unsafe.Add(a, uint32(H+g<<2)))
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	j = 0
	if base.B2i32(uint32(e) < 4) == j {
		goto c
	}
	B = v
	C = j
d:
	r = u + C<<1
	d = B
	D = t
e:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	I = 4095
	*(*uint16)(unsafe.Add(a, uint32(d+6))) = uint16(I)
	*(*uint16)(unsafe.Add(a, uint32(d+4))) = uint16(s)
	E = 2
	*(*uint16)(unsafe.Add(a, uint32(d+E))) = uint16(s)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(s)
	F = D - 1
	if F != 0 {
		r = r + E
		d = d + 8
		D = F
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
	c = u
	b = v
	w = j
g:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	x = 6
	f = 4095
	*(*uint16)(unsafe.Add(a, uint32(b+x))) = uint16(f)
	l = 4
	*(*uint16)(unsafe.Add(a, uint32(b+l))) = uint16(k)
	y = 2
	*(*uint16)(unsafe.Add(a, uint32(b+y))) = uint16(k)
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(k)
	n = int32(*(*uint16)(unsafe.Add(a, uint32(c+y))))
	*(*uint16)(unsafe.Add(a, uint32(b+14))) = uint16(f)
	*(*uint16)(unsafe.Add(a, uint32(b+12))) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(b+10))) = uint16(n)
	z = 8
	*(*uint16)(unsafe.Add(a, uint32(b+z))) = uint16(n)
	o = int32(*(*uint16)(unsafe.Add(a, uint32(c+l))))
	*(*uint16)(unsafe.Add(a, uint32(b+22))) = uint16(f)
	*(*uint16)(unsafe.Add(a, uint32(b+20))) = uint16(o)
	*(*uint16)(unsafe.Add(a, uint32(b+18))) = uint16(o)
	*(*uint16)(unsafe.Add(a, uint32(b+16))) = uint16(o)
	p = int32(*(*uint16)(unsafe.Add(a, uint32(c+x))))
	*(*uint16)(unsafe.Add(a, uint32(b+30))) = uint16(f)
	*(*uint16)(unsafe.Add(a, uint32(b+28))) = uint16(p)
	*(*uint16)(unsafe.Add(a, uint32(b+26))) = uint16(p)
	*(*uint16)(unsafe.Add(a, uint32(b+24))) = uint16(p)
	A = b + 32
	q = w + l
	if e&-4 != q {
		c = c + z
		b = A
		w = q
		goto g
	}
	if t == 0 {
		goto f
	}
	B = A
	C = q
	goto d
}
func Fn22523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, H, t, g, h, i, u, v, j, c, b, w, x, k, l, y int32
	var f, n, z, o, p, A, q, B, C, r, d, D, E, s, I, F int32
	var G int32
	if l4 <= 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if e == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = e & 3
	g = l2
	h = l3
	i = l4
b:
	u = *(*int32)(unsafe.Add(a, uint32(H+g<<2)))
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	j = 0
	if base.B2i32(uint32(e) < 4) == j {
		goto c
	}
	B = v
	C = j
d:
	r = u + C<<1
	d = B
	D = t
e:
	E = 2
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	*(*uint16)(unsafe.Add(a, uint32(d+E))) = uint16(s)
	*(*uint16)(unsafe.Add(a, uint32(d+4))) = uint16(s)
	I = 65535
	*(*uint16)(unsafe.Add(a, uint32(d+6))) = uint16(I)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(s)
	F = D - 1
	if F != 0 {
		r = r + E
		d = d + 8
		D = F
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
	c = u
	b = v
	w = j
g:
	x = 2
	k = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	*(*uint16)(unsafe.Add(a, uint32(b+x))) = uint16(k)
	l = 4
	*(*uint16)(unsafe.Add(a, uint32(b+l))) = uint16(k)
	y = 6
	f = 65535
	*(*uint16)(unsafe.Add(a, uint32(b+y))) = uint16(f)
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(k)
	n = int32(*(*uint16)(unsafe.Add(a, uint32(c+x))))
	*(*uint16)(unsafe.Add(a, uint32(b+10))) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(b+12))) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(b+14))) = uint16(f)
	z = 8
	*(*uint16)(unsafe.Add(a, uint32(b+z))) = uint16(n)
	o = int32(*(*uint16)(unsafe.Add(a, uint32(c+l))))
	*(*uint16)(unsafe.Add(a, uint32(b+18))) = uint16(o)
	*(*uint16)(unsafe.Add(a, uint32(b+20))) = uint16(o)
	*(*uint16)(unsafe.Add(a, uint32(b+22))) = uint16(f)
	*(*uint16)(unsafe.Add(a, uint32(b+16))) = uint16(o)
	p = int32(*(*uint16)(unsafe.Add(a, uint32(c+y))))
	*(*uint16)(unsafe.Add(a, uint32(b+26))) = uint16(p)
	*(*uint16)(unsafe.Add(a, uint32(b+28))) = uint16(p)
	*(*uint16)(unsafe.Add(a, uint32(b+30))) = uint16(f)
	*(*uint16)(unsafe.Add(a, uint32(b+24))) = uint16(p)
	A = b + 32
	q = w + l
	if e&-4 != q {
		c = c + z
		b = A
		w = q
		goto g
	}
	if t == 0 {
		goto f
	}
	B = A
	C = q
	goto d
}
func Fn22525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, H, t, g, h, i, u, v, j, c, b, w, x, k, l, y int32
	var f, n, z, o, p, A, q, B, C, r, d, D, s, E, I, F int32
	var G int32
	if l4 <= 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if e == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = e & 3
	g = l2
	h = l3
	i = l4
b:
	u = *(*int32)(unsafe.Add(a, uint32(H+g<<2)))
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	j = 0
	if base.B2i32(uint32(e) < 4) == j {
		goto c
	}
	B = v
	C = j
d:
	r = u + C<<1
	d = B
	D = t
e:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	*(*uint16)(unsafe.Add(a, uint32(d+6))) = uint16(s)
	*(*uint16)(unsafe.Add(a, uint32(d+4))) = uint16(s)
	E = 2
	*(*uint16)(unsafe.Add(a, uint32(d+E))) = uint16(s)
	I = 65535
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(I)
	F = D - 1
	if F != 0 {
		r = r + E
		d = d + 8
		D = F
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
	c = u
	b = v
	w = j
g:
	x = 6
	k = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	*(*uint16)(unsafe.Add(a, uint32(b+x))) = uint16(k)
	l = 4
	*(*uint16)(unsafe.Add(a, uint32(b+l))) = uint16(k)
	y = 2
	*(*uint16)(unsafe.Add(a, uint32(b+y))) = uint16(k)
	f = 65535
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(f)
	n = int32(*(*uint16)(unsafe.Add(a, uint32(c+y))))
	*(*uint16)(unsafe.Add(a, uint32(b+14))) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(b+12))) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(b+10))) = uint16(n)
	z = 8
	*(*uint16)(unsafe.Add(a, uint32(b+z))) = uint16(f)
	o = int32(*(*uint16)(unsafe.Add(a, uint32(c+l))))
	*(*uint16)(unsafe.Add(a, uint32(b+22))) = uint16(o)
	*(*uint16)(unsafe.Add(a, uint32(b+20))) = uint16(o)
	*(*uint16)(unsafe.Add(a, uint32(b+18))) = uint16(o)
	*(*uint16)(unsafe.Add(a, uint32(b+16))) = uint16(f)
	p = int32(*(*uint16)(unsafe.Add(a, uint32(c+x))))
	*(*uint16)(unsafe.Add(a, uint32(b+30))) = uint16(p)
	*(*uint16)(unsafe.Add(a, uint32(b+28))) = uint16(p)
	*(*uint16)(unsafe.Add(a, uint32(b+26))) = uint16(p)
	*(*uint16)(unsafe.Add(a, uint32(b+24))) = uint16(f)
	A = b + 32
	q = w + l
	if e&-4 != q {
		c = c + z
		b = A
		w = q
		goto g
	}
	if t == 0 {
		goto f
	}
	B = A
	C = q
	goto d
}
func Fn22526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, H, t, g, h, i, u, v, j, c, b, w, k, l, x, y int32
	var f, n, z, o, p, A, q, B, C, r, d, D, s, E, I, F int32
	var G int32
	if l4 <= 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if e == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = e & 3
	g = l2
	h = l3
	i = l4
b:
	u = *(*int32)(unsafe.Add(a, uint32(H+g<<2)))
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	j = 0
	if base.B2i32(uint32(e) < 4) == j {
		goto c
	}
	B = v
	C = j
d:
	r = u + C<<1
	d = B
	D = t
e:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	*(*uint16)(unsafe.Add(a, uint32(d+4))) = uint16(s)
	*(*uint16)(unsafe.Add(a, uint32(d+6))) = uint16(s)
	E = 2
	*(*uint16)(unsafe.Add(a, uint32(d+E))) = uint16(s)
	I = 65535
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(I)
	F = D - 1
	if F != 0 {
		r = r + E
		d = d + 8
		D = F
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
	c = u
	b = v
	w = j
g:
	k = 4
	l = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	*(*uint16)(unsafe.Add(a, uint32(b+k))) = uint16(l)
	x = 6
	*(*uint16)(unsafe.Add(a, uint32(b+x))) = uint16(l)
	y = 2
	*(*uint16)(unsafe.Add(a, uint32(b+y))) = uint16(l)
	f = 65535
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(f)
	n = int32(*(*uint16)(unsafe.Add(a, uint32(c+y))))
	*(*uint16)(unsafe.Add(a, uint32(b+12))) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(b+14))) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(b+10))) = uint16(n)
	z = 8
	*(*uint16)(unsafe.Add(a, uint32(b+z))) = uint16(f)
	o = int32(*(*uint16)(unsafe.Add(a, uint32(c+k))))
	*(*uint16)(unsafe.Add(a, uint32(b+20))) = uint16(o)
	*(*uint16)(unsafe.Add(a, uint32(b+22))) = uint16(o)
	*(*uint16)(unsafe.Add(a, uint32(b+18))) = uint16(o)
	*(*uint16)(unsafe.Add(a, uint32(b+16))) = uint16(f)
	p = int32(*(*uint16)(unsafe.Add(a, uint32(c+x))))
	*(*uint16)(unsafe.Add(a, uint32(b+28))) = uint16(p)
	*(*uint16)(unsafe.Add(a, uint32(b+30))) = uint16(p)
	*(*uint16)(unsafe.Add(a, uint32(b+26))) = uint16(p)
	*(*uint16)(unsafe.Add(a, uint32(b+24))) = uint16(f)
	A = b + 32
	q = w + k
	if e&-4 != q {
		c = c + z
		b = A
		w = q
		goto g
	}
	if t == 0 {
		goto f
	}
	B = A
	C = q
	goto d
}
func Fn23033(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var at, c, au, av, aw, ax, ay, az, D, aA, z, A, aB, B, d, E int32
	var n, b, aC, F, aD, aE, aF, x, G, H, I, J, K, aG, L, N int32
	var aH, O, y, C, P, Q, aI, o, aJ, aK, R, S, T, aL, aM, e int32
	var aN, U, p, aO, V, W, X, aP, aQ, f, aR, q, aS, aT, Y, Z int32
	var aa, aU, aV, g, aW, r, aX, aY, ab, ac, ad, aZ, a0, h, a1, s int32
	var a2, a3, ae, af, ag, a4, a5, i, a6, t, a7, a8, ah, ai, aj, a9 int32
	var ba, j, bb, u, bc, bd, ak, al, am, be, bf, k, bg, v, bh, bi int32
	var an, ao, ap, bj, bk, l, bl, w, bm, bn, aq, ar, as, bo, bp, bq int32
	var br int32
	_, _, _, _, _, _, _, _, _, _, _, _ = aw, ay, aL, aP, aU, aZ, a4, a9, be, bj, bo, bq
	at = m.G0
	c = at + -64
	m.G0 = c
	switch l1 - 8 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	if 28 < l1 {
		goto b
	}
	ay = Fn26653(m, l0+l1<<6+4, l2)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if l1 == 4 {
		goto i
	}
	if 8 < uint32(l1-18) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1924)) = -1
b:
	m.G0 = c - -64
	return
e:
	aw = Fn26653(m, l0+l1<<6+4, l2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
h:
	av = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+2425)) = uint8(av)
	goto e
g:
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+2424)) = uint8(au)
	goto e
a:
	return
i:
	D = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	z = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if z < D {
		goto j
	}
	A = z >> 5
k:
	if uint32(A) <= uint32(D) {
		n = 65535
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if z&2 != 0 {
		goto l
	}
	B = aB
m:
	d = int32(*(*uint16)(unsafe.Add(a, uint32(B+0))))
	if d&63488 != 55296 {
		n = d
		goto c
	}
	if d&1024 == 0 {
		goto n
	}
	n = d
c:
	b = n
o:
	if uint32(b) <= 55295 {
		goto p
	}
	if uint32(b) <= 65535 {
		goto q
	}
	if 1114111 < uint32(b) {
		x = 4756
		goto d
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[117]))))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&126+aE<<1)+uint32(_consts[118]))))
	x = b&31 + aF<<2
d:
	G = 1
	H = int32(*(*uint16)(unsafe.Add(a, uint32(x<<(uint(G)%32))+uint32(_consts[118]))))
	if 704 <= uint32(H) {
		goto r
	}
	I = int32(uint32(H)>>6) - G
s:
	if I != 0 {
		goto f
	}
	J = 0
	K = 2147483647
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if L&2 != 0 {
		goto t
	}
	N = aG
u:
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	O = base.I32_extend16_s(L)
	if O < 0 {
		goto v
	}
	y = O >> 5
w:
	if J < y {
		goto x
	}
	C = y
y:
	P = y - C
	if K < P {
		goto z
	}
	Q = P
A:
	aI = Fn26901(m, N+C<<1, Q)
	a = m.M
	if aI != 1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1924)) = b
	o = b + 1
	aJ = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(aJ)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24307284
	if uint32(o) <= 65535 {
		goto B
	}
	if 1114111 < uint32(o) {
		goto C
	}
	aK = int32(uint32(o)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(aK)
	R = o&1023 | -9216
	S = 8
	T = 66
D:
	*(*uint16)(unsafe.Add(a, uint32(c+S))) = uint16(R)
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(T)
C:
	aL = Fn26655(m, l0+1156, c)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	e = Fn26647(m, c)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	U = 2
	p = b + U
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(U)
	*(*int32)(unsafe.Add(a, uint32(e))) = 24307284
	if uint32(p) <= 65535 {
		goto E
	}
	if 1114111 < uint32(p) {
		goto F
	}
	aO = int32(uint32(p)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(aO)
	V = p&1023 | -9216
	W = 8
	X = 66
G:
	*(*uint16)(unsafe.Add(a, uint32(e+W))) = uint16(V)
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(X)
F:
	aP = Fn26655(m, l0+1220, e)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	f = Fn26647(m, e)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	q = b + 3
	aS = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(aS)
	*(*int32)(unsafe.Add(a, uint32(f))) = 24307284
	if uint32(q) <= 65535 {
		goto H
	}
	if 1114111 < uint32(q) {
		goto I
	}
	aT = int32(uint32(q)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(aT)
	Y = q&1023 | -9216
	Z = 8
	aa = 66
J:
	*(*uint16)(unsafe.Add(a, uint32(f+Z))) = uint16(Y)
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(aa)
I:
	aU = Fn26655(m, l0+1284, f)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	g = Fn26647(m, f)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	r = b + 4
	aX = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(aX)
	*(*int32)(unsafe.Add(a, uint32(g))) = 24307284
	if uint32(r) <= 65535 {
		goto K
	}
	if 1114111 < uint32(r) {
		goto L
	}
	aY = int32(uint32(r)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(aY)
	ab = r&1023 | -9216
	ac = 8
	ad = 66
M:
	*(*uint16)(unsafe.Add(a, uint32(g+ac))) = uint16(ab)
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(ad)
L:
	aZ = Fn26655(m, l0+1348, g)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	h = Fn26647(m, g)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	s = b + 5
	a2 = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(a2)
	*(*int32)(unsafe.Add(a, uint32(h))) = 24307284
	if uint32(s) <= 65535 {
		goto N
	}
	if 1114111 < uint32(s) {
		goto O
	}
	a3 = int32(uint32(s)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(a3)
	ae = s&1023 | -9216
	af = 8
	ag = 66
P:
	*(*uint16)(unsafe.Add(a, uint32(h+af))) = uint16(ae)
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(ag)
O:
	a4 = Fn26655(m, l0+1412, h)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	i = Fn26647(m, h)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	t = b + 6
	a7 = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(a7)
	*(*int32)(unsafe.Add(a, uint32(i))) = 24307284
	if uint32(t) <= 65535 {
		goto Q
	}
	if 1114111 < uint32(t) {
		goto R
	}
	a8 = int32(uint32(t)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(a8)
	ah = t&1023 | -9216
	ai = 8
	aj = 66
S:
	*(*uint16)(unsafe.Add(a, uint32(i+ai))) = uint16(ah)
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(aj)
R:
	a9 = Fn26655(m, l0+1476, i)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	j = Fn26647(m, i)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	u = b + 7
	bc = 2
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(bc)
	*(*int32)(unsafe.Add(a, uint32(j))) = 24307284
	if uint32(u) <= 65535 {
		goto T
	}
	if 1114111 < uint32(u) {
		goto U
	}
	bd = int32(uint32(u)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(bd)
	ak = u&1023 | -9216
	al = 8
	am = 66
V:
	*(*uint16)(unsafe.Add(a, uint32(j+al))) = uint16(ak)
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(am)
U:
	be = Fn26655(m, l0+1540, j)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	k = Fn26647(m, j)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	v = b + 8
	bh = 2
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(bh)
	*(*int32)(unsafe.Add(a, uint32(k))) = 24307284
	if uint32(v) <= 65535 {
		goto W
	}
	if 1114111 < uint32(v) {
		goto X
	}
	bi = int32(uint32(v)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(bi)
	an = v&1023 | -9216
	ao = 8
	ap = 66
Y:
	*(*uint16)(unsafe.Add(a, uint32(k+ao))) = uint16(an)
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(ap)
X:
	bj = Fn26655(m, l0+1604, k)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	l = Fn26647(m, k)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	w = b + 9
	bm = 2
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(bm)
	*(*int32)(unsafe.Add(a, uint32(l))) = 24307284
	if uint32(w) <= 65535 {
		goto Z
	}
	if 1114111 < uint32(w) {
		goto aa
	}
	bn = int32(uint32(w)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(bn)
	aq = w&1023 | -9216
	ar = 8
	as = 66
ab:
	*(*uint16)(unsafe.Add(a, uint32(l+ar))) = uint16(aq)
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(as)
aa:
	bo = Fn26655(m, l0+1668, l)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = Fn26647(m, l)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+1924)) = -1
	goto b
j:
	A = aA
	goto k
l:
	B = l2 + 6
	goto m
n:
	if 1 == A {
		n = d
		goto c
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(B+2))))
	if E&64512 != 56320 {
		n = d
		goto c
	}
	b = d<<10 + E - 56613888
	goto o
p:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[118]))))
	x = b&31 + aC<<2
	goto d
q:
	if uint32(b) < 56320 {
		goto ac
	}
	F = 0
ad:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454+F)+uint32(_consts[118]))))
	x = b&31 + aD<<2
	goto d
ac:
	F = 640
	goto ad
r:
	I = -1
	goto s
t:
	N = l2 + 6
	goto u
v:
	y = aH
	goto w
x:
	C = J
	goto y
z:
	Q = K
	goto A
B:
	R = o
	S = 6
	T = 34
	goto D
E:
	V = p
	W = 6
	X = 34
	goto G
H:
	Y = q
	Z = 6
	aa = 34
	goto J
K:
	ab = r
	ac = 6
	ad = 34
	goto M
N:
	ae = s
	af = 6
	ag = 34
	goto P
Q:
	ah = t
	ai = 6
	aj = 34
	goto S
T:
	ak = u
	al = 6
	am = 34
	goto V
W:
	an = v
	ao = 6
	ap = 34
	goto Y
Z:
	aq = w
	ar = 6
	as = 34
	goto ab
}
func Fn23050(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = b, d, f, h, j, l, o, q, s, u, w, y, A, C, E, G
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = I, K, N, P, R, T, V, X, Z, ab, ad, af, ah, aj, al, an
	*(*int32)(unsafe.Add(a, uint32(l0)+1852)) = 23910368
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23910512
	b = Fn26647(m, l0+2048)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn26647(m, l0+1984)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn26647(m, l0+1920)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn26647(m, l0+1856)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1588)) = 23910368
	j = Fn26647(m, l0+1784)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn26647(m, l0+1720)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn26647(m, l0+1656)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn26647(m, l0+1592)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1324)) = 23910368
	s = Fn26647(m, l0+1520)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = Fn26647(m, l0+1456)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn26647(m, l0+1392)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn26647(m, l0+1328)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1060)) = 23910368
	A = Fn26647(m, l0+1256)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn26647(m, l0+1192)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn26647(m, l0+1128)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn26647(m, l0+1064)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+796)) = 23910368
	I = Fn26647(m, l0+992)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn26647(m, l0+928)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn26647(m, l0+864)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn26647(m, l0+800)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+532)) = 23910368
	R = Fn26647(m, l0+728)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = Fn26647(m, l0+664)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = Fn26647(m, l0+600)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn26647(m, l0+536)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = 23910368
	Z = Fn26647(m, l0+464)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = Fn26647(m, l0+400)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = Fn26647(m, l0+336)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn26647(m, l0+272)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 23910368
	ah = Fn26647(m, l0+200)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = Fn26647(m, l0+136)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = Fn26647(m, l0+72)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = Fn26647(m, l0+8)
	a = m.M
	ao = m.ExcPending
	if ao == 0 {
		return l0
	}
a:
	return 0
}
func Fn23461(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, E, c, q, F, r, G, s, d, e, t, u, v, j, k, w int32
	var H, x, f, I, J, y, z, K, A, L, g, N, b, B, l, O int32
	var P, Q, n, h, C, o, R, S, T, p, U, V, W, D int32
	i = 0
	E = m.G0
	c = E - 16
	m.G0 = c
	if l1 == i {
		goto b
	}
	if l2 < 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if q != 0 {
		goto e
	}
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if r != 0 {
		goto g
	}
h:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	if l2 == s {
		b = i
		goto c
	}
	d = 0
	e = i
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if d != 0 {
		goto j
	}
	j = 0
k:
	k = t + j<<4 + 16
	w = j
l:
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	x = 1
	f = w + x
	switch H - x {
	case 0:
		b = e
		goto c
	default:
		k = k + 16
		w = f
		goto l
	case 4:
		goto m
	}
b:
	m.G0 = c + 16
	return
e:
	Fn26386(m, q)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		goto f
	}
a:
	return
g:
	Fn26386(m, r)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto h
c:
	if l2 <= b {
		goto b
	}
	B = l2 - b
	if B&1 != 0 {
		goto n
	}
	n = b
o:
	if B == 1 {
		goto b
	}
	h = l1 + n<<2
	C = l2 - n
p:
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if o != 0 {
		goto q
	}
r:
	p = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if p != 0 {
		goto s
	}
d:
	D = C - 2
	if D != 0 {
		h = h + 8
		C = D
		goto p
	}
	goto b
t:
	b = g
	goto c
j:
	u = *(*int32)(unsafe.Add(a, uint32(t+d<<4)+12))
	if d < u {
		goto u
	}
	v = d
v:
	j = v
	goto k
u:
	v = u
	goto v
m:
	if f-1 <= -2 {
		b = e
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1+e<<2)))
	Fn23458(m, l0, f, I, c+12)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if y == 0 {
		goto w
	}
	A = y
x:
	Fn26383(m, A, f, 1, c+12)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = e + 1
	if l2 <= g {
		b = g
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if N <= 0 {
		d = f
		e = g
		goto i
	}
	goto t
w:
	z = Fn26366(m, 15598, 15599, 0, c+12)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = z
	A = z
	goto x
n:
	l = *(*int32)(unsafe.Add(a, uint32(l1+b<<2)))
	if l != 0 {
		goto y
	}
z:
	n = b + 1
	goto o
y:
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	m.T0[P].(func(*base.Module, int32))(m, l)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto z
q:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	m.T0[S].(func(*base.Module, int32))(m, o)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto r
s:
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	m.T0[V].(func(*base.Module, int32))(m, p)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn23685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Q, R, c, k, S, l, n, T, U, e, V, o, W, b, X, Y int32
	var x, Z, p, aa, y, h, i, z, ab, q, j, r, A, B, C, f int32
	var ac, D, ad, s, t, E, F, u, G, v, H, I, J, K, L, g int32
	var ae, d, af, w, ag, ah, ai, aj, ak, N, al, am, an, ao, ap, aq int32
	var ar, as, at, au, O, av, aw, ax, ay, az, aA, aB, aC, aD, aE, P int32
	var aF int32
	var aG int64
	_, _, _, _, _, _, _ = am, ar, at, av, ax, az, aD
	Q = 0
	R = m.G0
	c = R - 864
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(l0)+2116)) = uint8(Q)
	k = Fn23058(m, c+128, l2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	l = l0 + 4
	n = 0
e:
	T = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[119])))
	U = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+68)) = uint16(U)
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 24307284
	e = Fn26706(m, c, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	o = c - -64
	W = m.G0
	b = W - 96
	m.G0 = b
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	x = Fn26376(m, Y, e)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if x != 0 {
		O = x
		goto c
	}
	p = 0
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	y = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if y < p {
		goto f
	}
	h = y >> 5
g:
	i = 5
	z = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if z&1 != 0 {
		g = 255
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	q = base.I32_extend16_s(z)
	if q < 0 {
		goto h
	}
	j = q >> 5
i:
	if p < j {
		goto j
	}
	r = j
k:
	A = j - r
	if h < A {
		goto l
	}
	B = A
m:
	C = 0
	if C <= h {
		goto n
	}
	f = C
o:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = 23891860
	ad = base.B2i32(f < i)
	s = base.B2i32(i < f) - ad
	if f < i {
		goto p
	}
	t = i
q:
	if t <= 0 {
		g = s
		goto b
	}
	if q&2 != 0 {
		goto r
	}
	E = ac
s:
	F = r<<1 + E
	if F == D {
		g = s
		goto b
	}
	u = F
	G = t + 1
	v = D
t:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if H == I {
		goto u
	}
	g = int32(uint32(H-I)>>15) | 1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23891860
	if base.I32_extend8_s(g) != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 23891872
	ap = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(ap)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 24307284
	aG = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	Fn26687(m, b+24, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = Fn26655(m, o, b+24)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = Fn26647(m, b+24)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
x:
	m.G0 = b + 96
	ax = Fn26653(m, c - -64, o)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = Fn26647(m, e)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn23803(m, c - -64, k, 0, l3)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn23684(m, l, k, l3)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = Fn26647(m, c - -64)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	P = n + 1
	if P != 8 {
		l = l + 264
		n = P
		goto e
	}
	Fn23049(m, k)
	a = m.M
	aF = m.ExcPending
	if aF == 0 {
		m.G0 = c + 864
		return
	}
a:
	return
c:
	av = Fn26653(m, o, O)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto x
f:
	h = aa
	goto g
h:
	j = ab
	goto i
j:
	r = p
	goto k
l:
	B = h
	goto m
n:
	f = B
	goto o
p:
	t = f
	goto q
r:
	E = e + 6
	goto s
u:
	J = 2
	K = 1
	L = G - K
	if K < L {
		u = u + J
		G = L
		v = v + J
		goto t
	}
	g = s
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 23891860
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = b + 24
	af = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(af)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24307284
	w = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if w == 0 {
		goto y
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(w+10))))
	if ah != 0 {
		goto z
	}
	aj = 168
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = w
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(aj)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 6
d:
	ak = *(*int32)(unsafe.Add(a, uint32(ae)))
	N = Fn26376(m, ak, d)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = Fn26647(m, d)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	if N != 0 {
		O = N
		goto c
	}
	goto w
y:
	ag = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(ag)
	goto d
z:
	ai = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(ai)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	goto d
}
func Fn24465(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var s, N, e, t, C, O, P, Q, p, R, S, q, u, v, w, T int32
	var U, V, f, D, x, y, W, X, Y, b, E, Z, aa, ab, c, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, F, am, z, G, H, g, I int32
	var A, an, ao, ap, h, d, aq, ar, j, k, as, at, au, av, aw, ax int32
	var l int32
	var B, n, J, K, L, o, i, r float64
	s = 0
	N = m.G0
	e = N - 16
	m.G0 = e
	t = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if t == s {
		l = s
		goto b
	}
	C = 0
	O = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if O <= C {
		p = C
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(t)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(P+0)))
	p = Q
i:
	B = *(*float64)(unsafe.Add(a, uint32(p)))
	if l2 == 0 {
		goto d
	}
	if base.F64_ne(l1, B) != 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(p)+12))
	S = *(*int32)(unsafe.Add(a, uint32(p)+8))
	j = R
	r = B
	k = S
e:
	as = *(*int32)(unsafe.Add(a, uint32(k)+68))
	at = *(*int32)(unsafe.Add(a, uint32(j)+68))
	if as != at {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(k)+72))
	av = *(*int32)(unsafe.Add(a, uint32(j)+72))
	if au != av {
		goto f
	}
	aw = Fn24465(m, l0, r, 0, l3, l4, l5)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto c
	}
	l = aw
b:
	m.G0 = e + 16
	return l
f:
	*(*int32)(unsafe.Add(a, uint32(l4))) = k
	*(*float64)(unsafe.Add(a, uint32(l3))) = r
	*(*int32)(unsafe.Add(a, uint32(l5))) = j
	l = 1
	goto b
d:
	if base.F64_gt(l1, B) == 0 {
		l = s
		goto b
	}
	q = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	w = v - 1
	if w < q {
		f = q
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if T <= w {
		f = q
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(u)+12))
	V = *(*int32)(unsafe.Add(a, uint32(U+w<<2)))
	f = V
g:
	n = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.F64_eq(n, l1) != 0 {
		goto j
	}
	D = q
k:
	if D != 0 {
		d = f
		i = n
		goto a
	}
	if base.F64_gt(l1, n) != 0 {
		goto l
	}
	if v < 2 {
		d = f
		i = n
		goto a
	}
	g = v - 2
m:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	A = 0
	if g < A {
		h = A
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if an <= g {
		h = A
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+g<<2)))
	h = ap
h:
	o = *(*float64)(unsafe.Add(a, uint32(h)))
	if g <= 0 {
		d = h
		i = o
		goto a
	}
	if base.F64_gt(l1, o) != 0 {
		d = h
		i = o
		goto a
	}
	if base.B2i32(l2 != 0)&base.F64_eq(l1, o) == 0 {
		g = g - 1
		goto m
	}
	d = h
	i = o
a:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j = aq
	r = i
	k = ar
	goto e
j:
	D = l2
	goto k
l:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if x == 0 {
		d = f
		i = n
		goto a
	}
	y = 0
	W = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if W <= y {
		b = y
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(X+0)))
	b = Y
n:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Z = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if Z <= 1 {
		c = 0
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	c = ab
o:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+68))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+72))
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+40))
	ag = m.T0[af].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, b, l1, ac, ad, l2, e+8)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+40))
	F = m.T0[al].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, c, l1, ai, aj, l2, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	if ag|F == 0 {
		l = y
		goto b
	}
	J = *(*float64)(unsafe.Add(a, uint32(e)+8))
	K = *(*float64)(unsafe.Add(a, uint32(e)))
	z = base.B2i32(F == 0) | base.F64_gt(J, K)
	if z != 0 {
		goto p
	}
	G = c
q:
	if z != 0 {
		goto r
	}
	L = K
s:
	if z != 0 {
		goto t
	}
	H = b
u:
	j = G
	r = L
	k = H
	goto e
c:
	return 0
p:
	G = b
	goto q
r:
	L = J
	goto s
t:
	H = c
	goto u
}
func Fn26152(m *base.Module) int32 {
	a := m.M
	var J, d, K, L, o, N, O, P, Q, R, p, q, r, s, t, u int32
	var S, v, e, k, T, w, f, l, g, b, U, V, W, X, Y, Z int32
	var x, aa, y, ab, ac, h, z, A, B, C, D, ad, E, i, n, ae int32
	var F, j, G, af, H, ag, ah, ai, aj, I, ak, c, al int32
	J = m.G0
	d = J - 16
	m.G0 = d
	K = *(*int32)(unsafe.Add(a, _consts[120]))
	if K != 0 {
		goto f
	}
g:
	Q = *(*int32)(unsafe.Add(a, _consts[121]))
	if Q != 0 {
		goto h
	}
i:
	m.G0 = d + 16
	H = *(*int32)(unsafe.Add(a, _consts[121]))
	if H == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if ag != 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, _consts[121]))
	Fn26371(m, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[121])) = 0
b:
	aj = 0
	*(*uint16)(unsafe.Add(a, _consts[122])) = uint16(aj)
	I = *(*int32)(unsafe.Add(a, _consts[123]))
	if I != 0 {
		goto j
	}
k:
	c = 0
	*(*int32)(unsafe.Add(a, _consts[124])) = c
	*(*int32)(unsafe.Add(a, _consts[125])) = c
	*(*uint8)(unsafe.Add(a, _consts[126])) = uint8(c)
	*(*uint8)(unsafe.Add(a, _consts[127])) = uint8(c)
	*(*int32)(unsafe.Add(a, _consts[128])) = c
	al = *(*int32)(unsafe.Add(a, _consts[121]))
	return base.B2i32(al == c)
f:
	Fn26494(m, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[120]))
	if o == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[120])) = 0
	O = *(*int32)(unsafe.Add(a, _consts[129]))
	Fn27779(m, O)
	a = m.M
	Fn26128(m, o)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
m:
	goto g
a:
	return 0
l:
	N = *(*int32)(unsafe.Add(a, _consts[129]))
	Fn27779(m, N)
	a = m.M
	goto m
h:
	Fn26494(m, 25707048)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	p = 1
n:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = -1
	q = *(*int32)(unsafe.Add(a, _consts[121]))
	r = d + 12
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = s + 1
	u = *(*int32)(unsafe.Add(a, uint32(q)+28))
	if u <= t {
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	v = 12
	e = S + s*v + v
	k = t
p:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 <= T {
		goto q
	}
	w = k + 1
	if w < u {
		e = e + 12
		k = w
		goto p
	}
	f = 0
c:
	if f == 0 {
		goto r
	}
	l = f
	g = 0
s:
	b = *(*int32)(unsafe.Add(a, uint32(l)+4))
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if U == 0 {
		goto t
	}
	h = g + 1
d:
	z = *(*int32)(unsafe.Add(a, _consts[121]))
	A = d + 12
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = B + 1
	D = *(*int32)(unsafe.Add(a, uint32(z)+28))
	if D <= C {
		goto u
	}
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	E = 12
	i = ad + B*E + E
	n = C
v:
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 0 <= ae {
		goto w
	}
	F = n + 1
	if F < D {
		i = i + 12
		n = F
		goto v
	}
	j = 0
e:
	if j != 0 {
		l = j
		g = h
		goto s
	}
	G = 0
	if p&base.B2i32(G < h) != 0 {
		p = G
		goto n
	}
r:
	af = *(*int32)(unsafe.Add(a, _consts[130]))
	Fn27779(m, af)
	a = m.M
	goto i
o:
	f = 0
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(r))) = k
	f = e
	goto c
t:
	V = *(*int32)(unsafe.Add(a, _consts[121]))
	Fn26387(m, V, l)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(X)
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if Y != 0 {
		h = g
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	x = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if x != 0 {
		goto x
	}
y:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if y != 0 {
		goto z
	}
A:
	Fn25407(m, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	h = g
	goto d
x:
	m.T0[x].(func(*base.Module, int32))(m, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto y
z:
	Fn26356(m, y)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto A
u:
	j = 0
	goto e
w:
	*(*int32)(unsafe.Add(a, uint32(A))) = n
	j = i
	goto e
j:
	Fn25407(m, I)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[123])) = 0
	goto k
}
func Fn26708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, y, c, q, z, b, d, A, g, B, C, i, D, E, F, G int32
	var H, I, r, J, j, K, L, N, k, O, P, Q, R, S, T, e int32
	var l, U, V, W, f, X, Y, s, t, u, v, n, Z, w, o, x int32
	var aa, ab, ac, ad, p, ae, af, ag int32
	_, _, _, _, _, _, _ = B, D, H, L, O, S, ac
	h = 0
	y = m.G0
	c = y - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	q = c + 12
	z = m.G0
	b = z - 48
	m.G0 = b
	d = c + 8
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if h < A {
		goto j
	}
	g = l3 & 224
	if g == 0 {
		goto e
	}
	if l1 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	f = 0
b:
	m.G0 = b + 48
	if f == 0 {
		goto k
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	switch Y {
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
j:
	f = 0
	goto b
e:
	if l1 != 0 {
		f = l1
		goto b
	}
	if g != 64 {
		goto n
	}
	if l2 != 0 {
		goto o
	}
	k = 0
	O = Fn25527(m, b+12, 9355702, k, k, k)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
p:
	Q = Fn25339(m, b+12, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn25523(m, b+12)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = Q
d:
	l = *(*int32)(unsafe.Add(a, uint32(q)))
	if l != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(q))) = e
	f = e
	goto b
f:
	e = 0
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto f
n:
	if g != 32 {
		goto t
	}
	r = Fn25405(m, 116)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if r != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	goto f
t:
	if g != 0 {
		goto s
	}
	if l2 != 0 {
		goto v
	}
	i = 0
	D = Fn25527(m, b+12, 9355702, i, i, i)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
w:
	F = Fn25334(m, b+12, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn25523(m, b+12)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = F
	goto d
v:
	B = Fn25528(m, b+12, l2)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto w
	}
a:
	return
u:
	j = Fn25340(m, r)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+112)) = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = 24326764
	e = j
	goto d
o:
	L = Fn25528(m, b+12, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto p
q:
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	m.T0[V].(func(*base.Module, int32))(m, l)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto r
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if p != 0 {
		goto x
	}
h:
	m.G0 = c + 16
	return
k:
	Fn26629(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto g
i:
	aa = Fn26874(m, x)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn26700(m, l0, aa, l3, f, 18110)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto g
c:
	x = o
	goto i
l:
	o = l2 + 19
	goto c
m:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if t != 0 {
		o = t
		goto c
	}
	u = 9355702
	v = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if v != 0 {
		goto y
	}
	n = u
z:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if Z == 64 {
		goto A
	}
	w = n
B:
	x = w
	goto i
y:
	n = v
	goto z
A:
	w = u
	goto B
x:
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	m.T0[af].(func(*base.Module, int32))(m, p)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn27061(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var W, b, X, D, c, Y, d, e, Z, aa, ab, ac, ad, ae, af, n int32
	var E, ag, ah, o, F, G, H, I, J, ai, f, g, p, q, K, r int32
	var L, N, s, h, i, j, t, u, v, k, l, O, P, w, Q, R int32
	var S, x, y, aj, ak, T, al, am, an, z, U, V, A, B, ao, C int32
	var ap, aq, ar, as int32
	_ = ak
	W = m.G0
	b = W - 304
	m.G0 = b
	X = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+400)))
	if X == 3 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	z = am + an*20
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	if U == 1 {
		goto l
	}
	V = 4
m:
	A = *(*int32)(unsafe.Add(a, uint32(z+V)))
	B = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if B != 0 {
		goto n
	}
o:
	C = 9191819
p:
	if U == 1 {
		goto c
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ap == 0 {
		goto c
	}
	aq = Fn27948(m, A, l1)
	a = m.M
	if aq == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	Fn27192(m, l0+724, 9296911, b+32)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
d:
	m.G0 = b + 304
	return
k:
	D = 48
	c = b + D
	Y = m.G0
	d = Y - D
	m.G0 = d
	e = l0 + 400
	if e == 0 {
		goto e
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if Z != 3 {
		goto e
	}
	if c == 0 {
		goto b
	}
	if c == 0 {
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if aa != 0 {
		goto f
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if ab == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l0 + 403
	ac = Fn27314(m, c, 255, 8559822, d+16)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	n = ac
q:
	if n < 0 {
		goto g
	}
	if n < 255 {
		goto b
	}
g:
	if c != 0 {
		goto r
	}
b:
	T = 48
	m.G0 = d + T
	*(*int32)(unsafe.Add(a, uint32(b))) = b + T
	Fn27192(m, l0+724, 9297153, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto d
e:
	E = 0
	ag = Fn12028(m, e, E, E, c, 255, 2)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto g
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 402
	ae = Fn27314(m, c, 255, 8580213, d)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		n = ae
		goto q
	}
a:
	return
r:
	o = 9137611
	F = 254
	if (c^o)&3 != 0 {
		goto s
	}
	G = int32(*(*uint8)(unsafe.Add(a, _consts[131])))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(G)
	if G == 0 {
		goto t
	}
	H = b + 49
	I = 253
	J = 9137612
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if ai == 0 {
		h = H
		i = J
		j = I
		goto h
	}
	f = H
	g = J
	p = I
u:
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	K = -2139062144
	if (16843008-q|q)&K != K {
		t = f
		u = g
		v = p
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	r = 4
	L = f + r
	N = g + r
	s = p - r
	if 3 < uint32(s) {
		f = L
		g = N
		p = s
		goto u
	}
	h = L
	i = N
	j = s
h:
	if j == 0 {
		x = h
		y = i
		goto j
	}
	t = h
	u = i
	v = j
i:
	k = t
	l = u
	O = v
v:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(P)
	if P == 0 {
		x = k
		y = l
		goto j
	}
	w = 1
	Q = k + w
	R = l + w
	S = O - w
	if S != 0 {
		k = Q
		l = R
		O = S
		goto v
	}
	x = Q
	y = R
j:
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(aj)
	ak = Fn27955(m, y)
	a = m.M
	goto b
s:
	h = c
	i = o
	j = F
	goto h
t:
	t = c
	u = o
	v = F
	goto i
l:
	V = 8
	goto m
n:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if ao != 0 {
		C = B
		goto p
	}
	goto o
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	Fn27192(m, l0+724, 9296963, b+16)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn27082(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, aG, aH, aI, aJ, R, aK, b, x, aL, y, S, T, k, U, r int32
	var l, V, z, h, A, aM, B, W, aN, X, Y, aO, Z, C, aa, aP int32
	var ab, ac, aQ, aR, ad, ae, af, aS, D, E, aT, aU, aV, aW, aX, d int32
	var F, f, n, ag, ah, aY, ai, i, aZ, aj, G, a0, ak, s, a1, a2 int32
	var o, c, a3, al, am, an, H, ao, ap, aq, I, ar, J, as, K, at int32
	var au, g, j, t, av, aw, ax, L, ay, az, N, u, aA, O, v, w int32
	var P, aB, aC, aD, aE, Q, a4, p, aF, a5 int32
	var e, a6, a7 int64
	q = *(*int32)(unsafe.Add(a, uint32(l0)+680))
	if q != 0 {
		goto i
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+684)))
	if aI == 0 {
		goto j
	}
k:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+736))
	if 0 <= R {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+736)) = 0
n:
	b = Fn27977(m, 160)
	a = m.M
	if b == 0 {
		goto o
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = e
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+133)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(x)
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 687194767360
	a6 = *(*int64)(unsafe.Add(a, uint32(l0)+228))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l0)+236))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = a7
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+584))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aL
	y = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if x < y {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 7
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+732))
	if aV == 0 {
		Q = 9301590
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+724))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+736))
	d = aW + aX
	F = Fn27955(m, d)
	a = m.M
	f = F + 1
	n = 0
	if b == n {
		o = n
		goto b
	}
	if f == 0 {
		goto r
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if uint32(f) <= uint32(ag) {
		goto s
	}
	if 1024 <= uint32(f) {
		goto t
	}
	s = Fn27977(m, 2048)
	a = m.M
	if s == 0 {
		o = n
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = s
	*(*int32)(unsafe.Add(a, uint32(s))) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a2 + 2048
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 2044 - f
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = F + 5
	o = 4 + s
b:
	c = o
c:
	if c == 0 {
		Q = 9301590
		goto f
	}
	if (d^c)&3 != 0 {
		goto u
	}
	if d&3 == 0 {
		g = d
		j = c
		goto d
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(al)
	if al == 0 {
		goto a
	}
	am = 1
	an = c + am
	H = d + am
	if H&3 == 0 {
		goto v
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(ao)
	if ao == 0 {
		goto a
	}
	ap = 2
	aq = c + ap
	I = d + ap
	if I&3 == 0 {
		goto w
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(ar)
	if ar == 0 {
		goto a
	}
	J = 3
	as = c + J
	K = d + J
	if K&J == 0 {
		goto x
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(at)
	if at == 0 {
		goto a
	}
	au = 4
	g = d + au
	j = c + au
d:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	av = -2139062144
	if (16843008-t|t)&av != av {
		O = g
		v = t
		w = j
		goto g
	}
	aw = g
	ax = t
	L = j
y:
	*(*int32)(unsafe.Add(a, uint32(L))) = ax
	ay = 4
	az = L + ay
	N = aw + ay
	u = *(*int32)(unsafe.Add(a, uint32(N)))
	aA = -2139062144
	if (16843008-u|u)&aA == aA {
		aw = N
		ax = u
		L = az
		goto y
	}
	O = N
	v = u
	w = az
g:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(v)
	if v&255 == 0 {
		goto a
	}
	P = O + 1
	aB = w
z:
	aC = 1
	aD = aB + aC
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(aE)
	if aE != 0 {
		P = P + aC
		aB = aD
		goto z
	}
a:
	Q = c
f:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = Q
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+728))
	*(*int32)(unsafe.Add(a, uint32(l0)+736)) = a4
	p = b
e:
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+684)) = uint8(aF)
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+688))
	*(*int32)(unsafe.Add(a, uint32(l0)+688)) = aF
	*(*int32)(unsafe.Add(a, uint32(l0)+680)) = a5
	return p
i:
	aG = *(*int32)(unsafe.Add(a, uint32(q)+28))
	if aG != 7 {
		p = q
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+728))
	*(*int32)(unsafe.Add(a, uint32(l0)+736)) = aH
	p = q
	goto e
j:
	Fn27161(m, l0, 8838468, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ == 0 {
		goto k
	}
A:
	return 0
l:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+728))
	if uint32(R) < uint32(aK) {
		goto n
	}
	goto m
o:
	p = 25521520
	goto e
p:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	T = b + 156
	k = 0
	if S == k {
		D = k
		goto h
	}
	U = y * 20
	r = Fn27977(m, U)
	a = m.M
	if r == 0 {
		D = k
		goto h
	}
	l = k
	V = U
	z = k
B:
	h = l + r
	A = S + l
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(h+16))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(h+12))) = B
	W = 8
	aN = *(*int32)(unsafe.Add(a, uint32(A+W)))
	*(*int32)(unsafe.Add(a, uint32(h+W))) = aN
	X = 4
	Y = A + X
	aO = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = Fn27951(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+X))) = Z
	if Z == B {
		goto C
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	aR = Fn27955(m, aQ)
	a = m.M
	ad = 1
	ae = aR + V + ad
	af = z + ad
	if y != af {
		l = l + 20
		V = ae
		z = af
		goto B
	}
	aS = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aS + ae
	D = r
h:
	E = D
D:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = E
	if E == 0 {
		goto E
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aU
	goto q
C:
	if l != 0 {
		goto F
	}
G:
	Fn27978(m, r)
	a = m.M
	E = 0
	goto D
F:
	C = h - 16
	aa = z + 1
H:
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	Fn27978(m, aP)
	a = m.M
	ab = 1
	ac = aa - ab
	if ab < ac {
		C = C - 20
		aa = ac
		goto H
	}
	goto G
E:
	Fn27076(m, b)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto A
	}
	p = 25521520
	goto e
r:
	c = b + 140
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ag - f
	ah = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ah + f
	aY = *(*int32)(unsafe.Add(a, uint32(b)+144))
	c = ah + aY
	goto c
t:
	if 4294967287 < uint32(f) {
		o = n
		goto b
	}
	ai = F + 9
	i = Fn27977(m, ai)
	a = m.M
	if i == 0 {
		o = n
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aZ + ai
	aj = i + 8
	G = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if G == 0 {
		ak = 0
		*(*int32)(unsafe.Add(a, uint32(b)+152)) = ak
		*(*int32)(unsafe.Add(a, uint32(b)+144)) = i
		*(*int32)(unsafe.Add(a, uint32(i))) = ak
		c = aj
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(i))) = a0
	*(*int32)(unsafe.Add(a, uint32(G))) = i
	c = aj
	goto c
u:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	O = d
	v = a3
	w = c
	goto g
v:
	g = H
	j = an
	goto d
w:
	g = I
	j = aq
	goto d
x:
	g = K
	j = as
	goto d
}
func Fn27174(m *base.Module, l0 int32) int32 {
	a := m.M
	var E, b, h, F, G, H, p, I, J, i, K, L, N, O, q, P int32
	var r, k, s, l, f, g, t, u, v, Q, w, R, x, d, S, y int32
	var T, z, e, U, A, n, o, V, W, X, Y, Z, aa, ab, ac, B int32
	var C, ad, ae, af, ag, ah, ai, j, aj, ak, al, D, c int32
	E = m.G0
	b = E - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	*(*int32)(unsafe.Add(a, uint32(l0)+644)) = h
	F = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	if h < F {
		goto j
	}
	p = -1
k:
	if p != 0 {
		goto c
	}
l:
	I = Fn27152(m, b+8, 4, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if i <= 3 {
		goto m
	}
	q = i - 4
	P = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	if P-r < q {
		goto n
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	switch X - 65 {
	case 0:
		goto o
	default:
	case 13:
		goto p
	case 18:
		goto q
	case 34:
		goto r
	case 35:
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = 1
	c = -1
b:
	m.G0 = b + 16
	return c
c:
	c = 0
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+644)) = h + 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+h))))
	*(*uint8)(unsafe.Add(a, uint32(b+15))) = uint8(H)
	p = 0
	goto k
a:
	return 0
m:
	K = int32(*(*int8)(unsafe.Add(a, uint32(b)+15)))
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	Fn27161(m, l0, 8956628, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn27081(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = 2
	Fn27042(m, l0, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 1
	c = -2
	goto b
n:
	k = 0
	s = q + r
	l = *(*int32)(unsafe.Add(a, uint32(l0)+636))
	if uint32(s) <= uint32(l) {
		n = k
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	g = s - f
	t = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	if f < t {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+644)) = 0
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+640)) = 0
u:
	if uint32(g) <= uint32(l) {
		n = k
		goto d
	}
	x = l
v:
	d = x << 1
	if 0 < d {
		goto w
	}
x:
	if uint32(d) < uint32(g) {
		goto e
	}
	if d <= 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	y = Fn27980(m, S, d)
	a = m.M
	if y == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+636)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+632)) = y
	o = 0
h:
	if o == 0 {
		c = k
		goto b
	}
	Fn27081(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = 2
	Fn27042(m, l0, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 1
	c = -2
	goto b
d:
	o = n
	goto h
s:
	if f <= 0 {
		goto u
	}
	u = t - f
	if u != 0 {
		goto y
	}
z:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	*(*int32)(unsafe.Add(a, uint32(l0)+648)) = Q - w
	R = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	*(*int32)(unsafe.Add(a, uint32(l0)+644)) = R - w
	goto t
y:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	base.MemoryCopy(m, v, f+v, u)
	goto z
w:
	if uint32(d) < uint32(g) {
		x = d
		goto v
	}
	goto x
e:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+636))
	z = T
A:
	e = z - -8192
	if 0 < e {
		goto B
	}
C:
	if uint32(e) < uint32(g) {
		goto f
	}
	if e <= 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	A = Fn27980(m, U, e)
	a = m.M
	if A == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+636)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+632)) = A
	o = 0
	goto h
B:
	if uint32(e) < uint32(g) {
		z = e
		goto A
	}
	goto C
f:
	Fn27193(m, l0+724, 9314277)
	a = m.M
	n = -1
	goto d
g:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+684)))
	if af != 1 {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if ag != 1 {
		goto i
	}
	c = -2
	goto b
p:
	C = 0
	ad = Fn27170(m, l0, C)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		c = C
		goto b
	}
	goto g
r:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	if ac == 6 {
		goto D
	}
	B = 1
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = B
	c = -1
	goto b
q:
	aa = Fn27171(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto g
	}
	goto c
o:
	Y = Fn27169(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto g
	}
	goto c
D:
	B = 4
	goto E
i:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	Fn27155(m, l0, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	*(*int32)(unsafe.Add(a, uint32(l0)+644)) = j
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	if j < aj {
		goto F
	}
	D = -1
G:
	if D == 0 {
		goto l
	}
	goto c
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+644)) = j + 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak+j))))
	*(*uint8)(unsafe.Add(a, uint32(b+15))) = uint8(al)
	D = 0
	goto G
}
func Fn27313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, b, q, r, z, A, l, s, t, B, C, D, E, g, F int32
	var h, c, i, n, G, d, u, v, H, I, o, w, x, J, K, L int32
	var N, j, k, y, O, p int32
	e = l1
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l0 == 0 {
		c = e
		i = f
		goto d
	}
	if f <= 0 {
		c = e
		i = f
		goto d
	}
	if e == 0 {
		y = f
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l3)))
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q == 0 {
		g = b
		goto f
	}
	if uint32(b) < uint32(q) {
		g = b
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if r == 0 {
		goto j
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+20)))
	if A != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if b == l {
		goto b
	}
	s = b - l
	t = Fn27911(m, l, 1, s, r)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = t + C
	if s == t {
		goto b
	}
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+20)) = uint8(D)
b:
	E = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	g = E
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = g + 1
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(e)
k:
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	h = F - 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	if 0 < h {
		y = h
		goto e
	}
	c = 0
	i = h
d:
	n = base.B2i32(c != 0)
	if n < i {
		goto l
	}
m:
	if c == 0 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)))
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u == 0 {
		j = d
		goto h
	}
	if uint32(d) < uint32(u) {
		j = d
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if v == 0 {
		goto n
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+20)))
	if I != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if d == o {
		goto c
	}
	w = d - o
	x = Fn27911(m, o, 1, w, v)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = x + K
	if x == w {
		goto c
	}
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+20)) = uint8(L)
c:
	N = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	j = N
h:
	*(*int32)(unsafe.Add(a, uint32(l3))) = j + 1
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(c)
o:
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < k {
		goto p
	}
	if 0 <= k {
		goto g
	}
	p = k + 1
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
g:
	return
e:
	Fn27312(m, l0, y, l3)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	p = 0
	goto i
j:
	z = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = z + 1
	goto k
a:
	return
l:
	Fn27312(m, 32, i-n, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	goto m
n:
	H = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = H + 1
	goto o
p:
	p = k - 1
	goto i
}
func Fn27349(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, b, g, n, o, p, q, B, k, C, h, r, s, D, l, t int32
	var E, e, c, F, i, G, H, I, u, J, f, d, K, j, L, N int32
	var O, v, w, P int32
	var Q, x, R, y, z, S, T, U, V, W, X, Y, Z, aa int64
	A = m.G0
	b = A + -64
	m.G0 = b
	if 191 < uint32((l2-65)&255) {
		Q = *(*int64)(unsafe.Add(a, uint32(l0+80)))
		if Q == 0 {
			g = l0 + 352
			n = *(*int32)(unsafe.Add(a, uint32(g)))
			if 129 <= uint32(n) {
				o = l0 - -64
				x = *(*int64)(unsafe.Add(a, uint32(o)))
				*(*int64)(unsafe.Add(a, uint32(o))) = x + 128
				p = l0 + 72
				R = *(*int64)(unsafe.Add(a, uint32(p)))
				*(*int64)(unsafe.Add(a, uint32(p))) = R + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(x)))
				q = l0 + 96
				Fn27348(m, l0, q)
				a = m.M
				B = *(*int32)(unsafe.Add(a, uint32(g)))
				k = B - 128
				*(*int32)(unsafe.Add(a, uint32(g))) = k
				if k != 0 {
					base.MemoryCopy(m, q, l0+224, k)
				} else {
				}
				C = *(*int32)(unsafe.Add(a, uint32(g)))
				h = C
			} else {
				h = n
			}
			r = l0 - -64
			y = *(*int64)(unsafe.Add(a, uint32(r)))
			z = y + base.I64_extend_i32_u(h)
			*(*int64)(unsafe.Add(a, uint32(r))) = z
			s = l0 + 72
			S = *(*int64)(unsafe.Add(a, uint32(s)))
			*(*int64)(unsafe.Add(a, uint32(s))) = S + base.I64_extend_i32_u(base.B2i32(uint64(z) < uint64(y)))
			D = int32(*(*uint8)(unsafe.Add(a, uint32(l0+356))))
			if D != 0 {
				*(*int64)(unsafe.Add(a, uint32(l0+88))) = -1
			} else {
			}
			*(*int64)(unsafe.Add(a, uint32(l0+80))) = -1
			l = l0 + 96
			t = 256 - h
			if t != 0 {
				base.MemoryFill(m, h+l, int32(0), t)
			} else {
			}
			Fn27348(m, l0, l)
			a = m.M
			T = *(*int64)(unsafe.Add(a, uint32(l0)))
			*(*int64)(unsafe.Add(a, uint32(b))) = T
			U = *(*int64)(unsafe.Add(a, uint32(l0+8)))
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
			V = *(*int64)(unsafe.Add(a, uint32(l0+16)))
			*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
			W = *(*int64)(unsafe.Add(a, uint32(l0+24)))
			*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
			X = *(*int64)(unsafe.Add(a, uint32(l0+32)))
			*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
			Y = *(*int64)(unsafe.Add(a, uint32(l0+40)))
			*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
			Z = *(*int64)(unsafe.Add(a, uint32(l0+48)))
			*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
			aa = *(*int64)(unsafe.Add(a, uint32(l0+56)))
			*(*int64)(unsafe.Add(a, uint32(b)+56)) = aa
			if l2 != 0 {
				base.MemoryCopy(m, l1, b, l2)
			} else {
			}
			E = m.G0
			e = E - 16
			*(*int32)(unsafe.Add(a, uint32(e)+12)) = l0
			c = 0
			for {
				F = *(*int32)(unsafe.Add(a, uint32(e)+12))
				i = 0
				*(*uint8)(unsafe.Add(a, uint32(F+c))) = uint8(i)
				G = *(*int32)(unsafe.Add(a, uint32(e)+12))
				*(*uint8)(unsafe.Add(a, uint32(G+c+1))) = uint8(i)
				H = *(*int32)(unsafe.Add(a, uint32(e)+12))
				*(*uint8)(unsafe.Add(a, uint32(H+c+2))) = uint8(i)
				I = *(*int32)(unsafe.Add(a, uint32(e)+12))
				*(*uint8)(unsafe.Add(a, uint32(I+c+3))) = uint8(i)
				u = c + 4
				if 64 != u {
					c = u
					continue
				}
				break
				break
			}
			J = m.G0
			f = J - 16
			*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
			d = 0
			for {
				K = *(*int32)(unsafe.Add(a, uint32(f)+12))
				j = 0
				*(*uint8)(unsafe.Add(a, uint32(K+d))) = uint8(j)
				L = *(*int32)(unsafe.Add(a, uint32(f)+12))
				*(*uint8)(unsafe.Add(a, uint32(L+d+1))) = uint8(j)
				N = *(*int32)(unsafe.Add(a, uint32(f)+12))
				*(*uint8)(unsafe.Add(a, uint32(N+d+2))) = uint8(j)
				O = *(*int32)(unsafe.Add(a, uint32(f)+12))
				*(*uint8)(unsafe.Add(a, uint32(O+d+3))) = uint8(j)
				v = d + 4
				if 256 != v {
					d = v
					continue
				}
				break
				break
			}
			w = 0
		} else {
			w = -1
		}
		m.G0 = b - -64
		return w
	}
	Fn27482(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn27750(m *base.Module) {
	a := m.M
	var x, c, y, z, f, A, n, B, C, o, g, D, E, F, d, G int32
	var p, q, h, r, s, i, e, H, t, b, I, u, J, k, j, K int32
	var v, l int32
	var w int64
	x = m.G0
	c = x - 16
	m.G0 = c
	y = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	if y&1 != 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	if z&1 != 0 {
		goto a
	}
	f = 3
h:
	A = m.Wasi_snapshot_preview1.Fd_prestat_get(m, f, c+8)
	a = m.M
	n = A & 65535
	if n != 0 {
		goto i
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if C == 0 {
		goto j
	}
k:
	f = f + 1
	goto h
a:
	m.G0 = c + 16
	return
d:
	Fn27720(m, 70)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn27720(m, 71)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	goto l
i:
	if n != 8 {
		goto e
	}
	B = 1
	*(*uint8)(unsafe.Add(a, _consts[133])) = uint8(B)
	goto a
j:
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = Fn27977(m, o+1)
	a = m.M
	if g == 0 {
		goto d
	}
	D = m.Wasi_snapshot_preview1.Fd_prestat_dir_name(m, f, g, o)
	a = m.M
	if D&65535 != 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(g+E))) = uint8(F)
	d = *(*int32)(unsafe.Add(a, _consts[134]))
	G = *(*int32)(unsafe.Add(a, _consts[135]))
	if d == G {
		goto m
	}
n:
	b = g
b:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch I - 46 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
q:
	J = Fn27955(m, b)
	a = m.M
	k = J + 1
	j = Fn27977(m, k)
	a = m.M
	if j == 0 {
		goto f
	}
	if k == 0 {
		goto f
	}
	base.MemoryCopy(m, j, b, k)
f:
	if j == 0 {
		l = -1
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[134])) = d + 1
	K = *(*int32)(unsafe.Add(a, _consts[136]))
	v = K + d<<3
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(v))) = j
	l = 0
g:
	Fn27978(m, g)
	a = m.M
	if l != 0 {
		goto d
	}
	goto k
m:
	p = *(*int32)(unsafe.Add(a, _consts[136]))
	q = 8
	if d != 0 {
		goto r
	}
	h = 4
s:
	w = base.I64_extend_i32_u(q) * base.I64_extend_i32_u(h)
	r = base.I32_wrap_i64(w)
	if uint32(q|h) < 65536 {
		i = r
		goto t
	}
	if base.I32_wrap_i64(int64(uint64(w)>>32)) != 0 {
		goto u
	}
	s = r
v:
	i = s
t:
	e = Fn27977(m, i)
	a = m.M
	if e == 0 {
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e-4))))
	if H&3 == 0 {
		goto c
	}
	if i == 0 {
		goto c
	}
	base.MemoryFill(m, e, int32(0), i)
c:
	if e == 0 {
		l = -1
		goto g
	}
	t = d << 3
	if t != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, _consts[135])) = h
	*(*int32)(unsafe.Add(a, _consts[136])) = e
	Fn27978(m, p)
	a = m.M
	goto n
r:
	h = d << 1
	goto s
u:
	s = -1
	goto v
w:
	base.MemoryCopy(m, e, p, t)
	goto x
o:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if u == 0 {
		b = b + 1
		goto b
	}
	if u != 47 {
		goto q
	}
	b = b + 2
	goto b
p:
	b = b + 1
	goto b
}
