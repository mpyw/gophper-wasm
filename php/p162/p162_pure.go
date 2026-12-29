//go:build !arm64 && !amd64

package p162

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p161"
	"math"
	"unsafe"
)

func Fn265(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, p, q, r, s, t, b, f, k, u, g, v, w, x, y, h int32
	var z, i, A, B, C, D, l, d, E, n, F, G, H, I int32
	var j, J, e, o int64
	_, _ = s, x
	c = *(*int32)(unsafe.Add(a, _consts[0]))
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
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = Fn9574(m, l0, r)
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
	d = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn11215(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = b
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
	Fn263(m, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return
i:
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	x = Fn9987(m, w, 9231871, 0)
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
	Fn11600(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn298(m *base.Module, l0 int32, l1 int32) int64 {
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
	l = Fn9498(m, s, k+s)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if k != 0 {
		goto e
	}
f:
	B = Fn28005(m, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	Fn9443(m, l)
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
func Fn385(m *base.Module, l0 int32, l1 int32) {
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
	B = Fn12689(m, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
d:
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn11522(m, D, e+-56)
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
	z = Fn12274(m, h, y, x, w, v, u, t, s, r, q, p, o, n, k, d)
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
	k = 8580673
	goto g
a:
	return
}
func Fn523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, b, g, z, j, p, A, k, B, C, D, E, F, l, G, n int32
	var H, c, d, I, q, J, r, e, K, s, t, u, h, i, v, L int32
	var N, o, O, P, w, Q, R, x, S, f int32
	y = m.G0
	b = y - 80
	m.G0 = b
	g = Fn544(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	C = Fn17028(m, l0, g, b+16, b+12)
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
	e = Fn9490(m, r&-8+24)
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
	Fn546(m, g)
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
	Fn8929(m, k, 2, 8696781, k)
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
	Fn9221(m, l3, j, p, 1, p, 8696781, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = j
	goto b
e:
	Fn546(m, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn446(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if l3 != 0 {
		goto j
	}
	n = 0
	Fn8929(m, n, 2, 8803976, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = n
	goto b
j:
	l = 0
	Fn9221(m, l3, l, 2, 1, 69, 8803976, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = l
	goto b
f:
	d = Fn9490(m, c&-8+24)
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
	N = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(L)>>4))+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(N)
	o = 1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O&15)+uint32(_consts[4]))))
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
func Fn1212(m *base.Module, l0 int32, l1 int32) {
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
	u = Fn9565(m, t, 9289049, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto c
	}
	c = Fn1568(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	y = Fn12689(m, 9165880)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = y
	i = 0
	A = Fn12479(m, c, 8709582, i, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = Fn1571(m)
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
	e = Fn1347(m, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = Fn12498(m, c, e, 8709582, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn12514(m, c, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = Fn12498(m, c, e, 8949749, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = Fn12514(m, f, g)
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
	o = Fn12498(m, c, e, 8411944, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn12514(m, f, o)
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
	Fn1206(m, 11, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn12484(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn1574(m, d)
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
	Fn1206(m, 11, 1)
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
	l = Fn12498(m, c, e, 8830037, k)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn12514(m, g, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	n = base.B2i32(l == 0)
	goto h
i:
	V = *(*int32)(unsafe.Add(a, _consts[5]))
	q = Fn1545(m, l1, V, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 9928960
	X = 2
	*(*uint8)(unsafe.Add(a, uint32(r)+24)) = uint8(X)
	Y = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = d
	goto c
}
func Fn1233(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn9530(m, 9, 1, 0, 18, e)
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
	Fn9529(m, n, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = 0
	Fn9530(m, 1, d, d, d, d)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		goto b
	}
a:
	return
e:
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn9530(m, 3, 1, Y+16, 0, e)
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
	Fn12516(m, l)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn1511(m, l, l1, u)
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
	Fn11878(m, 0, 9036108, b)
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
	Fn11878(m, 0, 9036108, b+16)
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
	z = 9909848
s:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
	Fn1206(m, 8, T)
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
func Fn1641(m *base.Module, l0 int32, l1 int32) {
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
	p = Fn9565(m, o, 8990917, d+-32)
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
	e = Fn13253(m, j)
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
	Fn13246(m, e, 8758738, 8738549, 1117)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn13246(m, e, 8653374, 8738549, 1118)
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
	Fn399(m, g, j)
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
	Fn11878(m, 0, 8510638, d+-48)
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
	Fn11878(m, 0, 9036108, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
f:
	Fn1206(m, 11, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
g:
	B = Fn400(m, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn13254(m, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn1633(m, f)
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
func Fn1784(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, U, c, g, V, W, X, Y, Z, x, aa, ab, ac, ad, ae, y int32
	var af, ag, ah, k, p, z, A, e, q, r, s, f, i, B, ai, C int32
	var D, l, t, E, F, G, j, u, H, I, aj, J, h, K, L, N int32
	var O, P, v, Q, w, n, R, d, S, ak, al, T, b int32
	o = 0
	U = m.G0
	c = U - 1072
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if g&2048 == o {
		goto d
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+304)))
	if V == 0 {
		goto d
	}
	if g&32|l2 == 0 {
		goto f
	}
	if l2 == 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1 + 304
	Y = Fn1750(m, l0, 8557393, c+32)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	if Y == -1 {
		goto i
	}
	x = 1
j:
	b = x
a:
	m.G0 = c + 1072
	return b
d:
	if g&16777216 == 0 {
		goto e
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+312)))
	if aa == 0 {
		goto e
	}
	if g&32|l2 == 0 {
		goto k
	}
	if l2 == 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1 + 312
	ad = Fn1750(m, l0, 8580673, c+16)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	if ad == -1 {
		goto n
	}
	y = 1
o:
	b = y
	goto a
f:
	b = 1
	goto a
g:
	W = Fn1753(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	if W == -1 {
		b = -1
		goto a
	}
	goto h
c:
	return 0
i:
	x = -1
	goto j
e:
	if g&16 == 0 {
		b = o
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+224)))
	if af == 0 {
		b = o
		goto a
	}
	if l2 == 0 {
		goto p
	}
q:
	k = l1 + 224
	p = c + 48
	z = 1024
	A = Fn28030(m, k, 8389093)
	a = m.M
	if A != 0 {
		goto r
	}
	v = p
	Q = z
	w = k
s:
	n = Fn28022(m, w)
	a = m.M
	if uint32(Q) <= uint32(n) {
		d = -1
		goto b
	}
	if n != 0 {
		goto t
	}
u:
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(v+n))) = uint8(R)
	d = R
b:
	if d == -1 {
		goto v
	}
	S = p
w:
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	ak = Fn1750(m, l0, 8580673, c)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	if ak == -1 {
		goto x
	}
	T = 1
y:
	b = T
	goto a
k:
	b = 1
	goto a
l:
	ab = Fn1753(m, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	if ab == -1 {
		b = -1
		goto a
	}
	goto m
n:
	y = -1
	goto o
p:
	if g&32 == 0 {
		b = 1
		goto a
	}
	ag = Fn1753(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	if ag == -1 {
		b = -1
		goto a
	}
	goto q
r:
	e = -1
	q = p
	r = z
	s = k
	f = A
z:
	i = f - s
	if uint32(r) <= uint32(i) {
		d = e
		goto b
	}
	if i != 0 {
		goto A
	}
B:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if B == 0 {
		d = e
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if ai != 63 {
		d = e
		goto b
	}
	C = r - i
	D = q + i
	l = 5
	t = f
C:
	E = l + f
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E-1))))
	if F == 0 {
		d = e
		goto b
	}
	if F != 58 {
		goto D
	}
	j = t
	u = 0
E:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(j+5))))
	if H == 0 {
		d = e
		goto b
	}
	if H != 125 {
		goto F
	}
	if B != 120 {
		d = e
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	J = aj & 73
	if J != 0 {
		goto G
	}
	h = u
H:
	if uint32(C) <= uint32(h) {
		d = e
		goto b
	}
	if h != 0 {
		goto I
	}
J:
	L = C - h
	N = h + D
	O = j + 6
	P = Fn28030(m, O, 8389093)
	a = m.M
	if P != 0 {
		q = N
		r = L
		s = O
		f = P
		goto z
	}
	v = N
	Q = L
	w = j + 6
	goto s
A:
	base.MemoryCopy(m, q, s, i)
	goto B
D:
	G = 1
	l = l + G
	t = t + G
	goto C
F:
	I = 1
	j = j + I
	u = u + I
	goto E
G:
	h = l - 5
	goto H
I:
	if J != 0 {
		goto K
	}
	K = E
L:
	base.MemoryCopy(m, D, K, h)
	goto J
K:
	K = f + 4
	goto L
t:
	base.MemoryCopy(m, v, w, n)
	goto u
v:
	S = k
	goto w
x:
	T = -1
	goto y
}
func Fn1910(m *base.Module, l0 int32, l1 int32) {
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
	c = *(*int32)(unsafe.Add(a, _consts[6]))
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
	Fn9530(m, 3, 1, a7+16, 0, k)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	return
i:
	Q = 2
	Fn9529(m, Q, Q)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	j = 0
	Fn9530(m, 1, j, j, j, j)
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
	bl = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if bl != 0 {
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7])))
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
	Fn9530(m, ah, 2, ag, af, B)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	return
v:
	bf = *(*int32)(unsafe.Add(a, _consts[6]))
	F = bf
	goto f
w:
	ae = l0 - -64
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bd == 8 {
		goto s
	}
	Fn9530(m, 9, 2, 0, 18, ae)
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
	X = *(*int32)(unsafe.Add(a, _consts[6]))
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
	Fn9530(m, 9, 1, 0, 18, k)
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
	br = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7])))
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
	bB = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(h+3088))) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[8]))) = bB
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
func Fn1930(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, d, q, A, g, B, e, b, C, D, h, E, r, F, k, l int32
	var s, t, u, i, v, j, w, G, n, H, I, J, K, L, o, x int32
	var N, O, P, Q, R, S, T, c, f, U, y, p, V int32
	z = m.G0
	d = z - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(q-3) <= 4294967293 {
		goto g
	}
	e = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[6]))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C == 8 {
		goto h
	}
	n = b
i:
	if n == 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Fn9530(m, 3, 1, I+16, 0, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	return
g:
	Fn9529(m, 1, 2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = 0
	Fn9530(m, 1, g, g, g, g)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		goto b
	}
a:
	return
d:
	if q == 1 {
		goto k
	}
	o = l0 - -64
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if x != 4 {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = S
m:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	c = *(*int32)(unsafe.Add(a, uint32(T-8)))
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if f == -1 {
		goto n
	}
	if f < -1 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[7])))
	if U != 0 {
		goto o
	}
	if 255 < uint32(f) {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[9])))
	if y != -1 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))) = f
	*(*int32)(unsafe.Add(a, uint32(c+f<<2)+uint32(_consts[8]))) = 127
c:
	p = c
f:
	V = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = V
	goto b
h:
	if b == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	h = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if h == b {
		goto d
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if E&1 != 0 {
		goto r
	}
	u = h
s:
	i = *(*int32)(unsafe.Add(a, uint32(u)+8))
	v = base.B2i32(i == b)
	if i == b {
		j = v
		goto e
	}
	if i != 0 {
		u = i
		goto s
	}
	j = v
e:
	w = j
t:
	if w != 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, _consts[6]))
	n = G
	goto i
r:
	r = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if r == 0 {
		goto u
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+288))
	k = F
	l = r - 1
v:
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	t = base.B2i32(s == b)
	if s == b {
		j = t
		goto e
	}
	if l != 0 {
		k = k + 4
		l = l - 1
		goto v
	}
	j = t
	goto e
u:
	w = 0
	goto t
j:
	Fn9530(m, 9, 1, 0, 18, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
k:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	L = *(*int32)(unsafe.Add(a, uint32(K-8)))
	p = L
	goto f
l:
	if x == 1 {
		goto w
	}
	P = Fn9553(m, o, d+12, 2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto m
	}
	Fn9530(m, 9, 2, 0, 1, o)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
w:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	O = *(*int32)(unsafe.Add(a, uint32(N-8)))
	p = O
	goto f
n:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))) = -1
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))) = f
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(c+y<<2)+uint32(_consts[8]))) = 0
	goto q
}
func Fn1976(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, s, t, G, g, H, d, b, I, J, h, K, u, L, k int32
	var l, v, w, x, i, y, j, z, N, n, O, P, Q, o, R, A int32
	var S, T, B, U, V, W, X, p, Y, C, D, e, f, q, Z, aa int32
	var r, E int32
	F = m.G0
	c = F - 16
	m.G0 = c
	s = 3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(t-s) <= 4294967293 {
		goto h
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[6]))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 8 {
		goto i
	}
	n = b
j:
	if n != 0 {
		goto k
	}
	Fn9530(m, 9, 1, 0, 18, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
h:
	Fn9529(m, 1, 2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = 0
	Fn9530(m, 1, g, g, g, g)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		goto b
	}
a:
	return
c:
	q = 0
	if f == q {
		r = q
		goto f
	}
	if 30 < uint32(e) {
		r = q
		goto f
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[10]))))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11]))) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[13]))) = aa
	r = 1
f:
	if r != 0 {
		goto l
	}
	E = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	goto b
g:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(Y-8)))
	if p != -1 {
		e = p
		f = C
		goto c
	}
	D = 3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	e = D
	f = C
	goto c
n:
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = X
	goto g
k:
	V = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Fn9530(m, 3, 1, V+16, 0, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
d:
	if t == 1 {
		goto o
	}
	o = l0 - -64
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if R == 4 {
		goto p
	}
	S = Fn9553(m, o, c+12, 2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto n
	}
	B = 0
	Fn9530(m, 9, 2, B, B, o)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
i:
	if b == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	h = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if h == b {
		goto d
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if K&1 != 0 {
		goto q
	}
	x = h
r:
	i = *(*int32)(unsafe.Add(a, uint32(x)+8))
	y = base.B2i32(i == b)
	if i == b {
		j = y
		goto e
	}
	if i != 0 {
		x = i
		goto r
	}
	j = y
e:
	z = j
s:
	if z != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, _consts[6]))
	n = N
	goto j
q:
	u = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if u == 0 {
		goto t
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)+288))
	k = L
	l = u - 1
u:
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	w = base.B2i32(v == b)
	if v == b {
		j = w
		goto e
	}
	if l != 0 {
		k = k + 4
		l = l - 1
		goto u
	}
	j = w
	goto e
t:
	z = 0
	goto s
o:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = *(*int32)(unsafe.Add(a, uint32(P-8)))
	e = 3
	f = Q
	goto c
p:
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	p = A
	goto g
l:
	E = 3
	goto m
}
func Fn2135(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, an, s, t, ao, u, ap, aq, ar, as, at, au, T, av, aw, ax int32
	var ay, az, c, aA, aB, U, aC, v, V, aD, aE, aF, aG, D, E, F int32
	var G, H, W, aH, j, X, d, f, w, x, k, aI, aJ, aK, Y, aL int32
	var Z, aM, aa, aN, ab, I, g, l, y, ac, J, n, ad, K, z, L int32
	var N, O, P, ae, aO, o, af, e, h, A, B, p, aP, aQ, aR, ag int32
	var aS, ah, aT, ai, aU, aj, Q, i, q, C, ak, R, r, al, S, am int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	if b == 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+4))
	s = base.I32_rem_s(l1, an)
	t = 0
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = base.I32_rem_s(l2, ao)
	ap = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if u < ap {
		c = t
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if aq < u {
		c = t
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if s < ar {
		c = t
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	if as < s {
		c = t
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if at != 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+u<<2)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay+s))))
	c = az
a:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if aA == c {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[7])))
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
	P = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[8])))
	ae = 0
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[7])))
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
	au = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	T = 2
	av = *(*int32)(unsafe.Add(a, uint32(au+u<<(uint(T)%32))))
	aw = *(*int32)(unsafe.Add(a, uint32(av+s<<(uint(T)%32))))
	c = aw
	goto a
j:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
	return aB
k:
	if U != 0 {
		am = c
		goto n
	}
	v = b + c<<2
	V = 16
	aD = *(*int32)(unsafe.Add(a, uint32(v+V)))
	aE = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[8])))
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
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[7])))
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
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[8]))) = H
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
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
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
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[8]))) = P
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
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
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
func Fn2415(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, v, b, w, x, y, z, o, A, B, C, g, j, D, c, E int32
	var F, p, G, H, d, k, I, J, K, L, N, h, O, q, P, r int32
	var l, s, t, n, Q, R, S, e, f, T, u, U int32
	i = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	Fn2376(m, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	z = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	if y == 8 {
		goto e
	}
	o = 0
f:
	A = Fn9566(m, x, o, 8719932, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == -1 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g = *(*int32)(unsafe.Add(a, uint32(C)))
	j = g - 16
	Fn2376(m, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(g-8)))
	if c == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = g - 12
	k = 0
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if I <= k {
		goto h
	}
	t = 0
i:
	n = t
j:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, _consts[21])) = Q
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < R {
		goto k
	}
	e = Fn28022(m, n)
	a = m.M
	f = Fn9490(m, e&-8+24)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	u = f + 16
	if e != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(e+u))) = uint8(U)
b:
	m.G0 = b + 32
	return
a:
	return
e:
	o = l0 + 16
	goto f
g:
	E = *(*int32)(unsafe.Add(a, uint32(g-12)))
	*(*int32)(unsafe.Add(a, _consts[21])) = E
	Fn2384(m, j, 8895340)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	p = 0
	Fn11878(m, p, 8895340, p)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
h:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if J != 23936248 {
		goto n
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < K {
		l = k
		goto c
	}
	switch H {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	s = 0
q:
	t = s
	goto i
n:
	*(*int32)(unsafe.Add(a, uint32(d))) = 16
	n = 0
	goto j
c:
	s = l
	goto q
d:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if O == 0 {
		l = k
		goto c
	}
	q = Fn25584(m, h)
	a = m.M
	P = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if P != 0 {
		goto r
	}
	r = 8454427
s:
	l = r
	goto c
t:
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = N + 88
	goto d
p:
	h = c + 20
	goto d
o:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	if L == 0 {
		goto t
	}
	h = c + 20
	goto d
r:
	r = q
	goto s
k:
	Fn2384(m, j, 8810084)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	base.MemoryCopy(m, u, n, e)
	goto m
}
func Fn2542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var n, o, f, p, q, x, a, g, d, e, r, s, y, h, z, t int32
	var u, A, i, B, j, C, v, b, w, k, l int32
	n = 0
	o = l1
	f = n
	p = n
b:
	q = Fn26090(m, l0)
	c = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	if q == -1 {
		goto d
	}
	a = f
	g = p
e:
	if q <= a {
		k = o
		l = g
		goto f
	}
	d = a + 1
	e = int32(*(*uint8)(unsafe.Add(c, uint32(l2+a))))
	if uint32((e+11)&255) < 205 {
		b = d
		goto a
	}
	if l3 == d {
		b = d
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(c, uint32(l2+d))))
	s = base.I32_extend8_s(r)
	if e&240 == 224 {
		goto g
	}
	if uint32(e) <= 223 {
		goto h
	}
	A = int32(*(*uint8)(unsafe.Add(c, uint32(int32(uint32(r)>>4))+uint32(_consts[22]))))
	if int32(uint32(A)>>(uint(e&7)%32))&1 == 0 {
		b = d
		goto a
	}
	i = a + 2
	if i == l3 {
		b = l3
		goto a
	}
	B = int32(*(*int8)(unsafe.Add(c, uint32(l2+i))))
	if -65 < B {
		b = i
		goto a
	}
	j = a + 3
	if j == l3 {
		b = l3
		goto a
	}
	C = int32(*(*int8)(unsafe.Add(c, uint32(l2+j))))
	if C < -64 {
		goto i
	}
	v = j
j:
	b = v
a:
	w = g + 1
	if b != a {
		a = b
		g = w
		goto e
	}
	k = 0
	l = w
f:
	if l <= k {
		o = k
		f = a
		p = l
		goto b
	}
d:
	return f
c:
	return 0
g:
	y = int32(*(*uint8)(unsafe.Add(c, uint32(e&15)+uint32(_consts[23]))))
	if int32(uint32(y)>>(uint(int32(uint32(s&224)>>5))%32))&1 == 0 {
		b = d
		goto a
	}
	h = a + 2
	if h == l3 {
		b = l3
		goto a
	}
	z = int32(*(*int8)(unsafe.Add(c, uint32(l2+h))))
	if z < -64 {
		goto k
	}
	t = h
l:
	b = t
	goto a
k:
	t = a + 3
	goto l
h:
	if s < -64 {
		goto m
	}
	u = d
n:
	b = u
	goto a
m:
	u = a + 2
	goto n
i:
	v = a + 4
	goto j
}
func Fn2773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, n, b, o, p, q, r, s, e, t, c, u, f, v, w, x int32
	var y, z, g, A, h, B, C, i, D, E, F, G, H, j, k, I int32
	var J, l int32
	_, _ = r, B
	d = 0
	n = m.G0
	b = n - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	Fn2376(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if 2 <= uint32(l2) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[24]))
	r = Fn9574(m, l3, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l3)))
	Fn2376(m, e-16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = e - 12
	Fn2368(m, b+92, b+88, l0, l1, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < f {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+92))
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	y = Fn25384(m, w, x, l2, 0, -1, b+16, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if g != 0 {
		goto e
	}
f:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < h {
		goto g
	}
	Fn2769(m, l3, y, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k <= j {
		l = j
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = k
	Fn2377(m, 0, 8926360)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	Fn11805(m, l3)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
i:
	l = -1
h:
	m.G0 = b + 96
	return l
a:
	return 0
c:
	Fn9538(m, 2, 9107092, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto i
d:
	*(*int32)(unsafe.Add(a, _consts[21])) = f
	Fn2377(m, 0, 8928145)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
e:
	Fn9443(m, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	B = Fn11852(m, b+12, 0, 9282643, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i == 0 {
		goto j
	}
	Fn2377(m, 0, i)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9443(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
j:
	Fn2377(m, 0, 8585412)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2872(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, D, c, E, j, k, F, e, l, G, n, H, I, J, h, K int32
	var L, o, N, O, p, q, r, s, t, u, v, P, Q, R, S, T int32
	var b, w, x, U, y, V, W, X, f, z, A, B, d, C, i, Y int32
	g = 0
	D = m.G0
	c = D - 16
	m.G0 = c
	Fn2376(m, g)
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
	N = Fn9553(m, h, c+8, o)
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
	Fn9530(m, s, v, 0, t, u)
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
	S = Fn2855(m, c+12, Q, R)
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
	W = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[25]))))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&126+W<<1)+uint32(_consts[26]))))
	f = b&31 + X<<2
e:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(f<<1)+uint32(_consts[26]))))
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
	Fn9529(m, k, 2)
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
	H = Fn9560(m, e, c+4, c, n)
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
	U = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[26]))))
	f = b&31 + U<<2
	goto e
o:
	if uint32(b) < 56320 {
		goto v
	}
	y = 0
w:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454+y)+uint32(_consts[26]))))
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
	*(*int32)(unsafe.Add(a, _consts[21])) = 1
	Fn2377(m, 0, 8476325)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
}
func Fn2927(m *base.Module, l0 int32) int32 {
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
func Fn3110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	k = Fn3088(m, l0, l1, l2, l3)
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
func Fn3708(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, d, f, e, g, h, n, o, p, q, r, s, t, u, c int32
	var v, w, x, y, z, A, B, C, D, E, i, F, G, H, I, J int32
	var K, L, N, O, P, Q, R, S, T, U, j, V, W, X, b, Y int32
	_ = W
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = f
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e & -65536
	g = e & 255
	if g == f {
		goto c
	}
	if 18433 <= uint32(e&65280) {
		goto f
	}
g:
	c = -1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>18)&63)+uint32(_consts[27]))))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = m.T0[x].(func(*base.Module, int32, int32) int32)(m, v, w)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y < 0 {
		b = c
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>12)&63)+uint32(_consts[27]))))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, A, B)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D < 0 {
		b = c
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g == 1 {
		goto h
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>6)&63)+uint32(_consts[27]))))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	P = m.T0[i].(func(*base.Module, int32, int32) int32)(m, N, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P < 0 {
		b = c
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	T = m.T0[S].(func(*base.Module, int32, int32) int32)(m, 61, R)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T < 0 {
		b = c
		goto b
	}
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j != 0 {
		goto i
	}
d:
	b = 0
b:
	Y = m.G0
	m.G0 = Y + 32
	return b
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	h = -1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, 13, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p < 0 {
		b = h
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, 10, r)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t < 0 {
		b = h
		goto b
	}
	goto g
a:
	return 0
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	G = m.T0[i].(func(*base.Module, int32, int32) int32)(m, 61, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G < 0 {
		b = c
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, 61, I)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if 0 <= K {
		goto c
	}
	b = c
	goto b
i:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	W = m.T0[j].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.M
	var j, o, g, k, f, d, a, p, l, q, r, y, s, t, u, v int32
	var w, x, b, e, h, n, i int32
	_ = y
	j = *(*int32)(unsafe.Add(c, uint32(l0)))
	o = *(*int32)(unsafe.Add(c, uint32(l1)))
	g = j + o
	if o == 0 {
		goto b
	}
	if l3 == 0 {
		goto b
	}
	k = l2
	f = j
e:
	d = f + 1
	a = int32(*(*int8)(unsafe.Add(c, uint32(f))))
	p = a & 255
	if 0 <= a {
		goto f
	}
	if 12 <= uint32((a+95)&255) {
		goto g
	}
	if uint32(d) < uint32(g) {
		goto c
	}
	b = d
	e = -1
a:
	*(*int32)(unsafe.Add(c, uint32(k))) = e
	h = k + 4
	if uint32(g) <= uint32(b) {
		n = h
		i = b
		goto d
	}
	if uint32(h) < uint32(l2+l3<<2) {
		k = h
		f = b
		goto e
	}
	n = h
	i = b
d:
	*(*int32)(unsafe.Add(c, uint32(l0))) = i
	*(*int32)(unsafe.Add(c, uint32(l1))) = g - i
	return (n - l2) >> 2
b:
	n = l2
	i = j
	goto d
f:
	b = d
	e = p
	goto a
c:
	q = f + 2
	r = int32(*(*uint8)(unsafe.Add(c, uint32(f)+1)))
	if 93 < uint32((r+95)&255) {
		goto h
	}
	y = base.B2i32(uint32(a) < 4294967239)
	if uint32(a) < 4294967239 {
		goto i
	}
	s = 22315952
j:
	if uint32(a) < 4294967239 {
		goto k
	}
	t = 94
l:
	if uint32(a) < 4294967239 {
		goto m
	}
	u = -18706
n:
	if uint32(a) < 4294967239 {
		goto o
	}
	v = -322
p:
	w = int32(*(*uint16)(unsafe.Add(c, uint32(s+(t*p+u+r)<<1+v))))
	if w != 0 {
		goto q
	}
	x = -1
r:
	b = q
	e = x
	goto a
g:
	l = -1
	if a == -55 {
		b = d
		e = l
		goto a
	}
	if 77 < uint32((a+80)&255) {
		b = d
		e = l
		goto a
	}
	if uint32(g) <= uint32(d) {
		b = d
		e = l
		goto a
	}
	goto c
h:
	b = q
	e = -1
	goto a
i:
	s = 22289344
	goto j
k:
	t = 190
	goto l
m:
	u = -24510
	goto n
o:
	v = -130
	goto p
q:
	x = w
	goto r
}
func Fn3872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, e, u, v, w, x, y, z, n, N, O, A, B, o, p int32
	var q, C, r, f, b, s, P, g, h, D, E, F, G, H, I, t int32
	var Q, R, J, K, i, j, L, k, l int32
	c = l1 << 1
	d = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(d-e) < uint32(c) {
		goto d
	}
	o = d
	p = e
e:
	if l1 == 0 {
		k = o
		l = p
		goto a
	}
	q = l0
	C = l1
	r = o
	f = p
	b = c - 2
f:
	s = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(s) <= 65535 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	Fn3937(m, s, 2896, l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(b) <= uint32(g-h) {
		i = g
		j = h
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	E = 1
	F = g - D - 16
	G = int32(uint32(F) >> (uint(E) % 32))
	if uint32(b) < uint32(G) {
		goto h
	}
	H = b
i:
	I = H + F
	t = Fn9507(m, D, E, I, 17)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if t == 0 {
		k = g
		l = h
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = t
	J = 16
	K = t + J
	i = K + I
	j = K + (h - R) - J
c:
	L = C - 1
	if L != 0 {
		q = q + 4
		C = L
		r = i
		f = j
		b = b - 2
		goto f
	}
	k = i
	l = j
a:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	return
d:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	v = 1
	w = d - u - 16
	x = int32(uint32(w) >> (uint(v) % 32))
	if uint32(c) < uint32(x) {
		goto j
	}
	y = c
k:
	z = y + w
	n = Fn9507(m, u, v, z, 17)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if n == 0 {
		k = d
		l = e
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = n
	A = 16
	B = n + A
	o = B + z
	p = B + (e - O) - A
	goto e
j:
	y = x
	goto k
b:
	return
g:
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(s)
	i = r
	j = f + 2
	goto c
h:
	H = G
	goto i
}
func Fn3877(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, e, t, u, v, w, x, y, n, O, P, z, A, o, p int32
	var q, B, r, f, b, C, Q, g, h, D, E, F, G, H, I, s int32
	var R, S, J, K, i, j, L, N, k, l int32
	c = l1 << 2
	d = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(d-e) < uint32(c) {
		goto d
	}
	o = d
	p = e
e:
	if l1 == 0 {
		k = o
		l = p
		goto a
	}
	q = l0
	B = l1
	r = o
	f = p
	b = c - 4
f:
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	if C != -1 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	Fn3937(m, -1, 2901, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(b) <= uint32(g-h) {
		i = g
		j = h
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	E = 1
	F = g - D - 16
	G = int32(uint32(F) >> (uint(E) % 32))
	if uint32(b) < uint32(G) {
		goto h
	}
	H = b
i:
	I = H + F
	s = Fn9507(m, D, E, I, 17)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if s == 0 {
		k = g
		l = h
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = s
	J = 16
	K = s + J
	i = K + I
	j = K + (h - S) - J
c:
	L = 4
	N = B - 1
	if N != 0 {
		q = q + L
		B = N
		r = i
		f = j
		b = b - L
		goto f
	}
	k = i
	l = j
a:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	return
d:
	t = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	u = 1
	v = d - t - 16
	w = int32(uint32(v) >> (uint(u) % 32))
	if uint32(c) < uint32(w) {
		goto j
	}
	x = c
k:
	y = x + v
	n = Fn9507(m, t, u, y, 17)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if n == 0 {
		k = d
		l = e
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = n
	z = 16
	A = n + z
	o = A + y
	p = A + (e - P) - z
	goto e
j:
	x = w
	goto k
b:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	i = r
	j = f + 4
	goto c
h:
	H = G
	goto i
}
func Fn3933(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))))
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
	C = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[28]))))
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
	F = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[28]))))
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
	I = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[28]))))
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
	L = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[28]))))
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
	P = int32(*(*int8)(unsafe.Add(a, uint32(r)+uint32(_consts[28]))))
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
	S = int32(*(*int8)(unsafe.Add(a, uint32(u)+uint32(_consts[28]))))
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
	W = int32(*(*int8)(unsafe.Add(a, uint32(x)+uint32(_consts[28]))))
	y = W
	goto r
}
func Fn3952(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, n, o, p, h, q, r, s, f, g, t, u, v, w, x int32
	var y, z, A, i, B, C, D, j, E, F, k, G, d, e, H, l int32
	var I int32
	c = m.G0
	b = c + -64
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + -4
	if o == 8 {
		goto c
	}
	h = 0
d:
	q = Fn9566(m, n, h, 9069318, c+-16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	f = *(*int32)(unsafe.Add(a, uint32(s)))
	g = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if g == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(w) <= 1 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	i = *(*int32)(unsafe.Add(a, uint32(A)))
	if i == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	E = *(*int32)(unsafe.Add(a, uint32(j)+856))
	F = *(*int32)(unsafe.Add(a, uint32(E)+112))
	k = m.T0[F].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = Fn28022(m, k)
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
	l = e + 16
	if d != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(d+l))) = uint8(I)
b:
	m.G0 = b - -64
	return
c:
	h = l0 + 16
	goto d
a:
	return
e:
	t = *(*int32)(unsafe.Add(a, uint32(f)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	Fn11878(m, 0, 8916315, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
f:
	x = *(*int32)(unsafe.Add(a, uint32(f)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	Fn11878(m, 0, 8895217, c+-48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	Fn11878(m, 0, 8895217, c+-32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
h:
	base.MemoryCopy(m, l, k, d)
	goto i
}
func Fn3960(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, n, o, p, h, q, r, s, f, g, t, u, v, w, x int32
	var y, z, A, i, B, C, D, j, E, F, k, G, d, e, H, l int32
	var I int32
	c = m.G0
	b = c + -64
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + -4
	if o == 8 {
		goto c
	}
	h = 0
d:
	q = Fn9566(m, n, h, 9069318, c+-16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	f = *(*int32)(unsafe.Add(a, uint32(s)))
	g = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if g == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(w) <= 1 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	i = *(*int32)(unsafe.Add(a, uint32(A)))
	if i == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	E = *(*int32)(unsafe.Add(a, uint32(j)+856))
	F = *(*int32)(unsafe.Add(a, uint32(E)+72))
	k = m.T0[F].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = Fn28022(m, k)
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
	l = e + 16
	if d != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(d+l))) = uint8(I)
b:
	m.G0 = b - -64
	return
c:
	h = l0 + 16
	goto d
a:
	return
e:
	t = *(*int32)(unsafe.Add(a, uint32(f)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	Fn11878(m, 0, 8916315, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
f:
	x = *(*int32)(unsafe.Add(a, uint32(f)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	Fn11878(m, 0, 8895217, c+-48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	Fn11878(m, 0, 8895217, c+-32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
h:
	base.MemoryCopy(m, l, k, d)
	goto i
}
func Fn4011(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, n, o, p, h, q, r, s, f, g, t, u, v, w, x int32
	var y, z, A, i, B, C, D, j, E, F, k, G, d, e, H, l int32
	var I int32
	c = m.G0
	b = c + -64
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + -4
	if o == 8 {
		goto c
	}
	h = 0
d:
	q = Fn9566(m, n, h, 9069318, c+-16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	f = *(*int32)(unsafe.Add(a, uint32(s)))
	g = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if g == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(w) <= 1 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	i = *(*int32)(unsafe.Add(a, uint32(A)))
	if i == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	E = *(*int32)(unsafe.Add(a, uint32(j)+856))
	F = *(*int32)(unsafe.Add(a, uint32(E)+76))
	k = m.T0[F].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = Fn28022(m, k)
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
	l = e + 16
	if d != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(d+l))) = uint8(I)
b:
	m.G0 = b - -64
	return
c:
	h = l0 + 16
	goto d
a:
	return
e:
	t = *(*int32)(unsafe.Add(a, uint32(f)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	Fn11878(m, 0, 8916315, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
f:
	x = *(*int32)(unsafe.Add(a, uint32(f)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	Fn11878(m, 0, 8895217, c+-48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	Fn11878(m, 0, 8895217, c+-32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
h:
	base.MemoryCopy(m, l, k, d)
	goto i
}
func Fn4019(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, n, o, p, h, q, r, s, d, e, t, u, v, w, x int32
	var y, z, i, A, B, C, D, f, E, F, j, G, H, k, I, J int32
	var g, K, L, l, N int32
	c = m.G0
	b = c + -64
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + -4
	if o == 8 {
		goto c
	}
	h = 0
d:
	q = Fn9566(m, n, h, 9069318, c+-16)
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
	f = Fn9498(m, 1, 8)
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
	g = Fn9498(m, 1, 12)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1
	L = *(*int32)(unsafe.Add(a, _consts[30]))
	l = Fn4122(m, L)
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
	Fn11878(m, 0, 8916315, b)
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
	Fn11878(m, 0, 8895217, c+-48)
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
	Fn11878(m, 0, 8895217, c+-32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
h:
	Fn9443(m, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn4254(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, b, x, y, z, f, e, o, g, p, q, h, c, A, r, s int32
	var B, d, C, D, i, j, t, E, F, k, u, G, l, n, v, H int32
	var I int32
	w = m.G0
	b = w - 16
	m.G0 = b
	Fn4235(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn4211(m, l0, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = (y + 7) & -8
	e = *(*int32)(unsafe.Add(a, _consts[31]))
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(f) <= uint32(o-g) {
		goto c
	}
	p = f + 16
	q = o - e
	if uint32(q) < uint32(p) {
		goto d
	}
	h = q
e:
	c = Fn9490(m, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, _consts[31])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + h
	r = c + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = r + f
	s = r
f:
	*(*int32)(unsafe.Add(a, _consts[32])) = s
	Fn11323(m, 25545976)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = Fn4226(m, l0, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn11320(m, 25545976)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	i = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j == i {
		k = i
		goto b
	}
	t = j + 16
	E = Fn28030(m, t, 8621089)
	a = m.M
	if E == 0 {
		k = i
		goto b
	}
	F = Fn28030(m, t, 9215678)
	a = m.M
	k = base.B2i32(F == 0)
b:
	*(*uint8)(unsafe.Add(a, uint32(d)+265)) = uint8(k)
	u = *(*int32)(unsafe.Add(a, uint32(d)+284))
	G = *(*int32)(unsafe.Add(a, uint32(d)+288))
	l = u + G
	n = *(*int32)(unsafe.Add(a, _consts[32]))
	if l != n {
		goto g
	}
h:
	Fn4179(m, d, 0)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		m.G0 = b + 16
		return d
	}
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(e))) = g + f
	s = g
	goto f
d:
	h = p
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	if uint32(l) < uint32(n) {
		goto i
	}
	v = 2
j:
	Fn4144(m, v, 9303638, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto h
i:
	v = 1
	goto j
}
func Fn4301(m *base.Module, l0 int32, l1 int32) {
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
	x = Fn9553(m, e, b+12, i)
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
	B = Fn9553(m, f, b+8, j)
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
	Fn9530(m, p, o, q, q, n)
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
	G = Fn11642(m, g, 0)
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
	s = Fn12054(m, I, b+4, J)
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
	Fn11806(m, c+8)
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
	Fn9529(m, 2, 4)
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
	K = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[34])) = K
	goto n
o:
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn9640(m, c, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4362(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, H, I, J, K, d, e, L, N, s, O, t, u, v, P, i int32
	var Q, b, R, S, T, w, U, x, V, W, X, y, Y, z, Z, j int32
	var aa, c, A, ab, ac, k, l, ad, B, n, C, f, g, ae, D, af int32
	var ag, E, o, F, p, h, ah, G, ai, q int32
	_ = ab
	r = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	I = Fn9498(m, H, 12)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = I
	K = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if K <= 0 {
		q = 1
		goto d
	}
	d = r
	e = r
i:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	s = m.T0[N].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	t = 0
	u = base.B2i32(s != t)
	if s == t {
		q = u
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(v)+20)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(v)+21)))
	if P == i {
		goto a
	}
	if i == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = *(*int32)(unsafe.Add(a, uint32(Q+d)))
	if i == 2 {
		goto j
	}
	V = Fn11713(m, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(X+d))) = V
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if y&64 != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	z = Y - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z != 0 {
		goto a
	}
	if y&128 == 0 {
		goto e
	}
	Fn28045(m, b)
	a = m.M
a:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if j == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	c = *(*int32)(unsafe.Add(a, uint32(aa+d)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if A == 0 {
		goto k
	}
	k = A
l:
	l = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(j)+12))
	B = *(*int32)(unsafe.Add(a, uint32(l+(ad|k)<<2)))
	if B == -1 {
		goto m
	}
	n = B + l
	C = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if C == c {
		p = n
		goto g
	}
	f = n
	g = C
n:
	ae = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if ae != k {
		goto c
	}
	if g == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)+12))
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if D != af {
		goto c
	}
	ag = Fn28009(m, g+16, c+16, D)
	a = m.M
	if ag == 0 {
		p = f
		goto g
	}
c:
	E = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if E == -1 {
		goto o
	}
	o = E + l
	F = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if F != c {
		f = o
		g = F
		goto n
	}
	p = o
g:
	h = p
h:
	if h == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(ah)+32)) = e
f:
	G = e + 1
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if G < ai {
		d = d + 12
		e = G
		goto i
	}
	q = u
d:
	return q
b:
	return 0
e:
	Fn9443(m, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	goto a
j:
	R = Fn11712(m, b, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(T+d))) = R
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if w&64 != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	x = U - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	if w&128 == 0 {
		goto e
	}
	Fn28045(m, b)
	a = m.M
	goto a
k:
	ab = Fn11774(m, c)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = ac
	goto l
m:
	h = 0
	goto h
o:
	h = 0
	goto h
}
func Fn4496(m *base.Module, l0 int32) int32 {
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
	t = *(*int32)(unsafe.Add(a, _consts[35]))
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
	Fn4497(m, b, h)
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
	Fn9443(m, b)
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
	Fn9443(m, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto h
i:
	Fn9443(m, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto j
k:
	Fn9443(m, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	goto l
m:
	Fn9443(m, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	goto n
o:
	Fn9443(m, o)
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
	Fn9443(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto r
w:
	Fn28045(m, c)
	a = m.M
	goto b
s:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	if d&G == 1 {
		goto x
	}
	r = g
y:
	Fn9443(m, r)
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
	J = Fn27172(m, I, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn27143(m, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = N
	goto y
u:
	Fn9443(m, s)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto v
}
func Fn4586(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, E, d, F, e, o, i, b, f, G, p, H, j, k, q, r int32
	var s, g, t, h, u, I, l, v, w, J, K, x, y, L, N, O int32
	var z, A, P, Q, c, R, S, T, U, B, V, W, C, D, X int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(n) {
		goto f
	}
	if n == 0 {
		goto c
	}
	e = l0 + 48
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if o == 8 {
		goto g
	}
	x = o
h:
	if x&255 == 1 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[36]))
	if y == 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Fn9530(m, 4, 1, N+16, 0, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return
f:
	Fn9529(m, 0, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = 0
	Fn9530(m, 1, d, d, d, d)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		return
	}
a:
	return
j:
	D = 0
	Fn11878(m, D, 8479709, D)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	return
d:
	R = Fn27164(m, c, 9157141)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn27143(m, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if c == 0 {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+256))
	B = U
l:
	if B == 0 {
		goto m
	}
	Fn27129(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if c == 0 {
		goto n
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+256))
	C = W
o:
	if C == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
c:
	z = *(*int32)(unsafe.Add(a, _consts[37]))
	A = 0
	Fn8929(m, A, 8192, 8911708, A)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if z == 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(z-16)))
	c = Q
	goto d
g:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	b = *(*int32)(unsafe.Add(a, _consts[36]))
	if b == 0 {
		l = i
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if f == b {
		l = i
		goto e
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if G&1 != 0 {
		goto q
	}
	s = f
r:
	g = *(*int32)(unsafe.Add(a, uint32(s)+8))
	t = base.B2i32(g == b)
	if g == b {
		h = t
		goto b
	}
	if g != 0 {
		s = g
		goto r
	}
	h = t
b:
	u = h
s:
	if u == 0 {
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	l = I
e:
	v = *(*int32)(unsafe.Add(a, uint32(l-16)))
	if v != 0 {
		c = v
		goto d
	}
	w = 0
	Fn11878(m, w, 8916859, w)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return
t:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	x = K
	goto h
q:
	p = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if p == 0 {
		goto u
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+288))
	j = H
	k = p - 1
v:
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	r = base.B2i32(q == b)
	if q == b {
		h = r
		goto b
	}
	if k != 0 {
		j = j + 4
		k = k - 1
		goto v
	}
	h = r
	goto b
u:
	u = 0
	goto s
i:
	Fn9530(m, 9, 1, 0, 19, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return
k:
	B = 1
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
n:
	C = 1
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
}
func Fn4636(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, c, B, p, C, d, D, e, b, E, F, f, G, q, H, j int32
	var k, r, s, t, g, u, h, v, I, l, J, K, L, n, N, O int32
	var P, Q, w, R, S, i, x, T, o, y, U, z, V int32
	A = m.G0
	c = A - 16
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != 2 {
		goto f
	}
	e = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[36]))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if E == 8 {
		goto g
	}
	l = b
h:
	if l == 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fn9530(m, 3, 1, K+16, 0, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
f:
	p = 2
	Fn9529(m, p, p)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = 0
	Fn9530(m, 1, d, d, d, d)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		goto b
	}
a:
	return
c:
	n = l0 - -64
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if N == 4 {
		goto j
	}
	P = Fn9553(m, n, c+12, 2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto e
	}
	w = 0
	Fn9530(m, 9, 2, w, w, n)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
g:
	if b == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if f == b {
		goto c
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if G&1 != 0 {
		goto k
	}
	t = f
l:
	g = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = base.B2i32(g == b)
	if g == b {
		h = u
		goto d
	}
	if g != 0 {
		t = g
		goto l
	}
	h = u
d:
	v = h
m:
	if v != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[36]))
	l = I
	goto h
k:
	q = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if q == 0 {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+288))
	j = H
	k = q - 1
o:
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	s = base.B2i32(r == b)
	if r == b {
		h = s
		goto d
	}
	if k != 0 {
		j = j + 4
		k = k - 1
		goto o
	}
	h = s
	goto d
n:
	v = 0
	goto m
i:
	Fn9530(m, 9, 1, 0, 18, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
e:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	i = *(*int32)(unsafe.Add(a, uint32(S-16)))
	if i == 0 {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o&3 != 0 {
		goto q
	}
	y = o
r:
	if y == 0 {
		goto s
	}
	Fn9538(m, 2, 9038239, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
j:
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	goto e
p:
	x = 0
	Fn11878(m, x, 8916859, x)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
q:
	y = 0
	goto r
s:
	if i != 0 {
		goto t
	}
	z = 1
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	goto b
t:
	U = *(*int32)(unsafe.Add(a, uint32(i)+604))
	*(*int32)(unsafe.Add(a, uint32(i)+604)) = o
	z = U
	goto u
}
func Fn4726(m *base.Module, l0 int32, l1 int32) {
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
	J = Fn9565(m, I, 8990918, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J == -1 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[38]))
	if t != 0 {
		d = t
		goto c
	}
	k = 0
	u = *(*int32)(unsafe.Add(a, _consts[39]))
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
	x = 9215587
	y = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if y != 0 {
		goto j
	}
	B = x
k:
	i = B
	j = 0
e:
	R = Fn27873(m, j)
	a = m.M
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	T = Fn27873(m, S)
	a = m.M
	if R-T != 0 {
		goto d
	}
	C = 0
	b = Fn4841(m, o, w, C, 2, C)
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
	O = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = O
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	ad = *(*int32)(unsafe.Add(a, _consts[40]))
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
	P = Fn27873(m, f)
	a = m.M
	Q = Fn27873(m, r)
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
	h = Fn9490(m, g&-8+24)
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
	Fn9443(m, b)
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
func Fn4776(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aj, b, ak, al, am, G, an, ao, q, H, ap, I, aq, ar, J, c int32
	var K, as, at, r, s, au, L, t, N, g, h, av, O, aw, ax, P int32
	var u, Q, v, i, ay, az, j, w, R, aA, S, T, x, aB, aC, U int32
	var f, k, e, aD, V, aE, y, z, W, X, Y, l, Z, n, aa, aF int32
	var ab, d, ac, aG, aH, A, B, aI, ad, C, ae, o, p, aJ, af, aK int32
	var aL, ag, D, ah, E, F, ai int32
	_, _, _ = aq, as, aG
	aj = m.G0
	b = aj - 16
	m.G0 = b
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	al = Fn9565(m, ak, 9067644, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto f
	}
	if al == -1 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	an = *(*int32)(unsafe.Add(a, uint32(G)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	q = G - ao
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	if H == 0 {
		goto l
	}
	J = H + 36
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if K == 0 {
		goto m
	}
	r = K
n:
	s = *(*int32)(unsafe.Add(a, uint32(J)+16))
	au = *(*int32)(unsafe.Add(a, uint32(J)+12))
	L = *(*int32)(unsafe.Add(a, uint32(s+(au|r)<<2)))
	if L == -1 {
		goto o
	}
	t = L + s
	N = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if N == c {
		v = t
		goto g
	}
	g = t
	h = N
p:
	av = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if av != r {
		goto c
	}
	if h == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if O != aw {
		goto c
	}
	ax = Fn28009(m, h+16, c+16, O)
	a = m.M
	if ax == 0 {
		v = g
		goto g
	}
c:
	P = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if P == -1 {
		goto q
	}
	u = P + s
	Q = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if Q != c {
		g = u
		h = Q
		goto p
	}
	v = u
g:
	i = v
h:
	if i != 0 {
		goto r
	}
	k = *(*int32)(unsafe.Add(a, uint32(q)+32))
	e = *(*int32)(unsafe.Add(a, _consts[41]))
	if k == e {
		goto i
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aD&1 != 0 {
		goto s
	}
	Y = k
t:
	l = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	Z = base.B2i32(l == e)
	if l == e {
		n = Z
		goto d
	}
	if l != 0 {
		Y = l
		goto t
	}
	n = Z
d:
	aa = n
u:
	if aa != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
a:
	m.G0 = b + 16
	return
f:
	return
l:
	ap = *(*int32)(unsafe.Add(a, _consts[42]))
	I = 0
	aq = Fn10008(m, ap, I, 8490653, I)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto f
	}
	goto a
m:
	as = Fn11774(m, c)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = at
	goto n
o:
	i = 0
	goto h
q:
	i = 0
	goto h
r:
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+106)))
	if az&4 != 0 {
		goto v
	}
	j = 3
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if R == 0 {
		f = j
		goto b
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	S = base.B2i32(aA == 47)
	T = R - S
	if uint32(T) < 5 {
		f = j
		goto b
	}
	x = w + 16 + S
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(x+4))))
	if aB^1634234414|(aC^114) != 0 {
		f = j
		goto b
	}
	if T != 5 {
		goto w
	}
x:
	f = 2
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
w:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(x)+5)))
	if base.B2i32(U == 47)|base.B2i32(U == 92) == 0 {
		f = j
		goto b
	}
	goto x
i:
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	ab = aF + 80
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ac == 0 {
		goto y
	}
	A = ac
z:
	B = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(B+(aI|A)<<2)))
	if ad == -1 {
		goto A
	}
	C = ad + B
	ae = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if ae == d {
		E = C
		goto j
	}
	o = C
	p = ae
B:
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aJ != A {
		goto e
	}
	if p == 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if af != aK {
		goto e
	}
	aL = Fn28009(m, p+16, d+16, af)
	a = m.M
	if aL == 0 {
		E = o
		goto j
	}
e:
	ag = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if ag == -1 {
		goto C
	}
	D = ag + B
	ah = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if ah != d {
		o = D
		p = ah
		goto B
	}
	E = D
j:
	F = E
k:
	if F != 0 {
		goto D
	}
	ai = 2
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ai
	goto a
s:
	V = *(*int32)(unsafe.Add(a, uint32(k)+272))
	if V == 0 {
		goto F
	}
	aE = *(*int32)(unsafe.Add(a, uint32(k)+288))
	y = aE
	z = V - 1
G:
	W = *(*int32)(unsafe.Add(a, uint32(y)))
	X = base.B2i32(W == e)
	if W == e {
		n = X
		goto d
	}
	if z != 0 {
		y = y + 4
		z = z - 1
		goto G
	}
	n = X
	goto d
F:
	aa = 0
	goto u
y:
	aG = Fn11774(m, d)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = aH
	goto z
A:
	F = 0
	goto k
C:
	F = 0
	goto k
D:
	ai = 3
	goto E
}
func Fn4782(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn9565(m, p, 9291175, c+-32)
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
	y = Fn28030(m, k, 9215678)
	a = m.M
	if y != 0 {
		n = j
		goto c
	}
	z = Fn8912(m, k)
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
	B = *(*int32)(unsafe.Add(a, _consts[43]))
	C = Fn10008(m, B, 0, 8534874, c+-48)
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
	v = *(*int32)(unsafe.Add(a, _consts[42]))
	i = 0
	w = Fn10008(m, v, i, 8490653, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
c:
	e = 0
	d = Fn9269(m, n+16, 8992232, e, e, e)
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
	Fn4779(m, h, o, 0, c+-24)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn11805(m, c+-24)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	G = *(*int32)(unsafe.Add(a, _consts[43]))
	H = Fn10008(m, G, 0, 8779713, b)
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
func Fn5516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, b, o, p, c, d, i, q, j, r, e, s, k, t, u, f int32
	var g, v, l, w, h int32
	n = m.G0
	b = n - 4112
	m.G0 = b
	o = Fn5449(m, l0, b+16, 4096, b+12)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if 0 <= o {
		goto d
	}
e:
	m.G0 = b + 4112
	return
a:
	return
d:
	if l1 == 45 {
		goto f
	}
	if l2 == 0 {
		h = 3
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = Fn9490(m, f&-8+24)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	l = g + 16
	if f != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(f+l))) = uint8(w)
	h = 262
c:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = h
	goto e
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if d != 0 {
		goto i
	}
j:
	if 0 < c {
		goto k
	}
l:
	Fn5474(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = 2
	goto c
i:
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i&64 != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	j = q - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto b
	}
	if i&128 != 0 {
		goto m
	}
	Fn9443(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 0
	goto j
m:
	Fn28045(m, d)
	a = m.M
	goto b
k:
	e = Fn9490(m, c&2147483640+24)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	k = e + 16
	if c != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = e
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(c+k))) = uint8(t)
	goto l
n:
	base.MemoryCopy(m, k, b+16, c)
	goto o
g:
	base.MemoryCopy(m, l, b+16, f)
	goto h
}
func Fn5967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	z = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[44])))
	A = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[45])))
	h = Fn5457(m, z, A)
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
	r = 9352412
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
	Fn9443(m, h)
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
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[46])))
	af = Fn11308(m, ae, b)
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
	Fn9593(m, l2+81952, 0)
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
	G = Fn28029(m, l, r)
	a = m.M
	d = G + l
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if H == 0 {
		goto k
	}
	I = Fn28017(m, d, r)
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
	L = Fn11261(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	u = e
m:
	Fn5498(m, u, c+8)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = Fn11308(m, P, c+8)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	v = 9352412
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
	S = Fn28029(m, o, v)
	a = m.M
	f = S + o
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if T == 0 {
		goto o
	}
	U = Fn28017(m, f, v)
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
	Fn11805(m, b)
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
func Fn6010(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, n, o, p, e, q, r, c, s, t, d, u, v int32
	var f, w, x, y, z, g, A, B, h, C, D, E, F, i, G int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	l = Fn9565(m, k, 8720096, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto c
	}
	o = Fn11261(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e&64 != 0 {
		goto e
	}
	c = e
f:
	if c&32 != 0 {
		goto g
	}
	d = c
h:
	if d&512 != 0 {
		goto i
	}
	f = d
j:
	switch f&7 - 1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	case 3:
		goto m
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = z & 7168
	if g != 4096 {
		goto n
	}
	Fn9598(m, l1, 9231391, 12)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h&16 != 0 {
		goto o
	}
	i = h
p:
	if i&65664 == 0 {
		goto c
	}
	Fn9598(m, l1, 8401880, 8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return
a:
	return
e:
	Fn9598(m, l1, 8493671, 8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = r
	goto f
g:
	Fn9598(m, l1, 8718544, 5)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = t
	goto h
l:
	Fn9598(m, l1, 8907126, 9)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
m:
	Fn9598(m, l1, 8789122, 7)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
k:
	Fn9598(m, l1, 8970458, 6)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
i:
	Fn9598(m, l1, 8716239, 7)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = v
	goto j
n:
	if g != 2048 {
		goto d
	}
	Fn9598(m, l1, 9231404, 14)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto d
o:
	C = *(*int32)(unsafe.Add(a, _consts[47]))
	D = *(*int32)(unsafe.Add(a, uint32(C)+84))
	Fn9596(m, l1, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = F
	goto p
}
func Fn6396(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, b, i, j, r, s, t, d, k, e, u, c, v, w, f, x int32
	var y, z, A, B, C, D, E, F, G, l, H, g, n, o, I, h int32
	var J, p int32
	var K int64
	_ = s
	q = m.G0
	b = q - 208
	m.G0 = b
	i = -1
	j = 0
d:
	if i != 1 {
		goto e
	}
	e = j
f:
	u = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if u == 1 {
		goto g
	}
	w = 1
	*(*uint8)(unsafe.Add(a, _consts[48])) = uint8(w)
	f = 0
	x = Fn10036(m, f, 25551736, b+192, f, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == -1 {
		goto h
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+200)))
	if A != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 1
b:
	B = 0
	*(*uint8)(unsafe.Add(a, _consts[48])) = uint8(B)
i:
	*(*int32)(unsafe.Add(a, _consts[49])) = e
	C = 0
	*(*uint8)(unsafe.Add(a, _consts[50])) = uint8(C)
	D = Fn6395(m, b+192)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn11805(m, b+192)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	p = D
j:
	m.G0 = b + 208
	return p
e:
	r = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if r != 1 {
		goto k
	}
	s = 25638312
	t = *(*int32)(unsafe.Add(a, _consts[49]))
	d = b + 16
	*(*int32)(unsafe.Add(a, _consts[49])) = d
	k = b + 12
	if k == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	e = t
	goto f
k:
	p = 0
	goto j
l:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	G = int32(m.ExcTag)
	K = int64(m.ExcVals[0])
	m.ExcPending = 0
	if G == 0 {
		goto m
	}
	m.ExcPending = 1
n:
	return 0
g:
	c = 0
	*(*uint8)(unsafe.Add(a, _consts[48])) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	Fn8929(m, c, 2, 8603448, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto i
h:
	Fn11805(m, b+192)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	goto b
m:
	l = int32(K)
	m.G0 = b
	H = *(*int32)(unsafe.Add(a, uint32(l+4)))
	g = *(*int32)(unsafe.Add(a, uint32(l)))
	n = b + 12
	o = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if o == 0 {
		goto c
	}
	if n == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if I == n {
		goto o
	}
	h = 0
p:
	if h == 0 {
		goto q
	}
	i = h
	j = e
	goto d
c:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	h = o
	goto p
q:
	Fn12165(m, g, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6500(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn9565(m, h, 8509706, b)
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
	c = Fn9490(m, f&-8+24)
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
	w = Fn27404(m, c+16, u, B, v, e+32, e)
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
	k = *(*int32)(unsafe.Add(a, _consts[51]))
	Fn6481(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
d:
	o = *(*int32)(unsafe.Add(a, _consts[52]))
	Fn9541(m, o, 2, 8749743, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
e:
	r = *(*int32)(unsafe.Add(a, _consts[52]))
	Fn9541(m, r, 3, 8749086, 0)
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
	Fn9443(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn6623(m *base.Module, l0 int32, l1 int32) {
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
	u = Fn9565(m, t, 8990884, b+16)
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
	Fn9535(m, 1, 34, d)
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
	n = Fn11261(m)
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
	H = Fn11291(m, n, c, b+32)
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
	k = Fn10043(m, g, h, j)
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
	l = 9357320
l:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	Fn8929(m, 0, 2, 8558421, b)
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
	l = 8937201
	goto l
g:
	p = 6
	goto h
}
func Fn6630(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, r, H, g, I, s, J, K, i, t, u, L, N, h int32
	var O, P, v, Q, R, w, S, c, j, k, x, T, e, y, U, d int32
	var z, V, W, X, Y, Z, aa, ab, ac, l, n, ad, ae, af, ag, ah int32
	var ai, o, p, A, aj, B, ak, al, am, an, ao, ap, C, D, f, aq int32
	var ar, q, E, as int32
	var at, au, av int64
	F = m.G0
	b = F - 80
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	if G != 1 {
		goto h
	}
	s = l0 + 48
	J = Fn9633(m, s, b+32, b+12, b+8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J != 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = *(*int32)(unsafe.Add(a, uint32(N)+8))
	O = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if O != 17 {
		goto e
	}
	at = *(*int64)(unsafe.Add(a, uint32(h)+16))
	au = *(*int64)(unsafe.Add(a, uint32(h+24)))
	av = int64(*(*uint8)(unsafe.Add(a, uint32(h+32))))
	if at^8031173096581656691|(au^7809632490194300780)|(av^108) != 0 {
		goto e
	}
	Fn9628(m, b+12)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	v = 0
	Fn8929(m, v, 8192, 9253467, v)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[51]))
	if R != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[53]))
	if w != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
d:
	m.G0 = b + 80
	return
h:
	r = 1
	Fn9529(m, r, r)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	g = 0
	Fn9530(m, 1, g, g, g, g)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		goto d
	}
b:
	return
i:
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if i != 0 {
		goto l
	}
	t = 9
m:
	if i != 0 {
		goto n
	}
	u = 12
o:
	Fn9530(m, t, 1, i, u, s)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	goto d
l:
	t = 2
	goto m
n:
	u = 0
	goto o
e:
	c = b + 12
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[53]))
	if k == j {
		q = j
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if x != 0 {
		goto p
	}
q:
	f = 0
c:
	if f == 0 {
		q = j
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, _consts[53]))
	Fn11315(m, aq, f)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	q = 1
f:
	if q != 0 {
		goto r
	}
	E = 2
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	Fn9628(m, b+12)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	goto d
j:
	Fn11323(m, w)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	goto k
p:
	T = *(*int32)(unsafe.Add(a, uint32(k)+16))
	e = T
	y = x * 24
t:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if U == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if z == 0 {
		goto u
	}
v:
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if W != X {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if Y != Z {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aa != ab {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if z != ac {
		goto w
	}
	f = e
	goto c
a:
	C = 24
	D = y - C
	if D != 0 {
		e = e + C
		y = D
		goto t
	}
	goto q
w:
	ap = Fn9630(m, d, c)
	a = m.M
	if ap == 0 {
		goto a
	}
	f = e
	goto c
x:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(n)+6)))
	if ad&4 == 0 {
		goto g
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l)+6)))
	if ae&4 == 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if af != ag {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ah != ai {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if o == p {
		goto y
	}
	A = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if A != aj {
		goto a
	}
	B = 16
	ak = Fn28009(m, o+B, p+B, A)
	a = m.M
	if ak != 0 {
		goto a
	}
	f = e
	goto c
u:
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if V == 0 {
		goto x
	}
	goto v
g:
	if l != n {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if al != am {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if an != ao {
		goto a
	}
	f = e
	goto c
y:
	f = e
	goto c
r:
	E = 3
	goto s
}
func Fn6674(m *base.Module, l0 int32, l1 int32) {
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
	g = Fn11261(m)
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
	q = Fn11308(m, g, b)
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
	w = Fn11308(m, v, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn11544(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn11351(m, y, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = Fn11308(m, C, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c-4)))
	F = *(*int32)(unsafe.Add(a, _consts[54]))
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
	J = Fn11308(m, I, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
f:
	m.G0 = b + 16
	return
d:
	Fn9528(m)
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
func Fn6716(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, c, r, s, t, u, h, v, f, i, j, k, w, d, x int32
	var y, z, A, l, n, o, B, g, C, D, E, F, G, H, I, J int32
	var K, p, L, e, N, O, P, Q int32
	_, _, _, _ = x, C, J, N
	q = m.G0
	b = q - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	s = Fn9565(m, r, 8720096, b+16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c-4128)))
	if u == 0 {
		goto c
	}
	f = c - 4120
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if j < i {
		goto d
	}
	l = j
	n = i
e:
	if l <= n {
		goto b
	}
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, uint32(o)+16))
	g = 0
	C = Fn11440(m, o, B, c-4108, 8893144, 5, b+32, g, g, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn11668(m, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn11805(m, b+32)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if E == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = *(*int32)(unsafe.Add(a, uint32(p)+16))
	e = 0
	N = Fn11440(m, p, L, c-4112, 8436253, 4, e, e, e, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if P < Q {
		goto f
	}
b:
	m.G0 = b + 48
	return
a:
	return
c:
	h = 0
	Fn11878(m, h, 8895340, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(k)+16))
	d = 0
	x = Fn11440(m, k, w, c-4116, 8884281, 6, d, d, d, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	l = z
	n = A
	goto e
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	I = *(*int32)(unsafe.Add(a, _consts[55]))
	J = Fn10008(m, I, 0, 8846043, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7090(m *base.Module, l0 int32, l1 int32) {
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
	aC = Fn9565(m, aB, 8720096, e+16)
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
	aF = *(*int32)(unsafe.Add(a, _consts[55]))
	aG = Fn10008(m, aF, 0, 8846043, e)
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
func Fn7118(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var X, Y, b, Z, i, aa, r, j, o, ab, s, ac, ad, t, k, u int32
	var ae, f, g, v, af, p, w, x, ag, y, ah, z, A, B, l, C int32
	var n, D, E, F, G, H, I, c, d, J, K, L, N, O, P, Q int32
	var R, S, ai, T, q, aj, U, ak, al, am, h, an, ao, ap, aq, ar int32
	var as, at, V, au, W, av, aw int32
	var e, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int64
	_ = av
	X = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = Fn9490(m, (X-int32(uint32(Y^-1)>>30)&1)<<4+112)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	i = b - -64
	Fn11602(m, i, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = r
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if j == r {
		goto c
	}
	o = i + 32
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if ab&2 == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if s == 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, _consts[56]))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+s)))
	t = ad
h:
	k = *(*int32)(unsafe.Add(a, uint32(t)))
	u = k + j<<4
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ae != 1 {
		goto i
	}
	B = j & 3
	if B != 0 {
		goto j
	}
	H = o
	I = k
k:
	if uint32((j-1)&268435455) < 3 {
		goto c
	}
	c = H
	d = I
l:
	az = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aA
	J = 24
	aB = *(*int64)(unsafe.Add(a, uint32(d+J)))
	*(*int64)(unsafe.Add(a, uint32(c+J))) = aB
	K = 16
	aC = *(*int64)(unsafe.Add(a, uint32(d+K)))
	*(*int64)(unsafe.Add(a, uint32(c+K))) = aC
	L = 40
	aD = *(*int64)(unsafe.Add(a, uint32(d+L)))
	*(*int64)(unsafe.Add(a, uint32(c+L))) = aD
	N = 32
	aE = *(*int64)(unsafe.Add(a, uint32(d+N)))
	*(*int64)(unsafe.Add(a, uint32(c+N))) = aE
	O = 48
	aF = *(*int64)(unsafe.Add(a, uint32(d+O)))
	*(*int64)(unsafe.Add(a, uint32(c+O))) = aF
	P = 56
	aG = *(*int64)(unsafe.Add(a, uint32(d+P)))
	*(*int64)(unsafe.Add(a, uint32(c+P))) = aG
	Q = -64
	R = d - Q
	if R != u {
		c = c - Q
		d = R
		goto l
	}
c:
	S = 0
	Fn11260(m, b, S, 5572, S)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, _consts[57]))
	q = l0
m:
	if q == T {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if V != 0 {
		q = V
		goto m
	}
b:
	if l1 != 0 {
		goto o
	}
e:
	return i
a:
	return 0
d:
	t = l0 + 32
	goto h
i:
	f = o
	g = k
p:
	v = 4
	af = *(*int32)(unsafe.Add(a, uint32(g+v)))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	w = 8
	x = *(*int32)(unsafe.Add(a, uint32(g+w)))
	*(*int32)(unsafe.Add(a, uint32(f+w))) = x
	*(*int32)(unsafe.Add(a, uint32(f+v))) = af
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	if x&65280 != 0 {
		goto q
	}
r:
	y = 12
	ah = *(*int32)(unsafe.Add(a, uint32(g+y)))
	*(*int32)(unsafe.Add(a, uint32(f+y))) = ah
	z = 16
	A = g + z
	if A != u {
		f = f + z
		g = A
		goto p
	}
	goto c
q:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ag + 1
	goto r
j:
	l = o
	C = B
	n = k
s:
	ax = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l))) = ay
	D = 16
	E = l + D
	F = n + D
	G = C - 1
	if G != 0 {
		l = E
		C = G
		n = F
		goto s
	}
	H = E
	I = F
	goto k
f:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W | 4
	goto b
t:
	au = *(*int32)(unsafe.Add(a, uint32(b)+52))
	W = au | 3
	goto f
g:
	goto t
n:
	if l0 == T {
		goto b
	}
	aj = Fn11258(m, l0+44, 8740551, 7)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(U)+12))
	al = *(*int32)(unsafe.Add(a, _consts[57]))
	if ak != al {
		goto u
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if am != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if h == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if an == 0 {
		goto v
	}
w:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap | 1
x:
	aq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aq != 0 {
		goto y
	}
z:
	as = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if as == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+52))
	W = at
	goto f
u:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	goto g
v:
	ao = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ao == 0 {
		goto x
	}
	goto w
y:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar | 2
	goto z
o:
	av = Fn7078(m, b, l1+-64)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn7343(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, h, u, i, v, g, w, j, k, x, y, l, n, o, p int32
	var z, A, c, q, B, C, D, f, r, d, e, E, s, F int32
	t = m.G0
	b = t - 16
	m.G0 = b
	h = 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != h {
		goto e
	}
	g = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 4 {
		goto f
	}
	k = 1
	x = Fn9553(m, g, b+12, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto g
	}
	l = k
	n = g
	o = 9
h:
	p = 0
	Fn9530(m, o, l, p, p, n)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	q = 0
	if 58 < uint32(c) {
		f = q
		goto d
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(288232575175098435))>>(uint(base.I64_extend_i32_u(c))%64)))&1 == 0 {
		f = q
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = c
	*(*int32)(unsafe.Add(a, _consts[59])) = 25667120
	B = 25667108
	C = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[60])))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, _consts[61])) = D
	f = B
d:
	if f == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	d = Fn28022(m, r)
	a = m.M
	e = Fn9490(m, d&-8+24)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	s = e + 16
	if d != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(d+s))) = uint8(F)
	goto b
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = A
	goto c
e:
	i = 1
	Fn9529(m, i, i)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		l = 0
		n = 0
		o = h
		goto h
	}
a:
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	c = j
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	base.MemoryCopy(m, s, r, d)
	goto k
}
func Fn7436(m *base.Module, l0 int32, l1 int32) {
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
	o = *(*int32)(unsafe.Add(a, _consts[51]))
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
	Fn9530(m, g, f, 0, i, h)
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
	Fn9213(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	u = 0
	O = Fn9243(m, c, 10, u, u)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto n
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = Fn9255(m, c, S)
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
	Fn9216(m, c)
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
	Fn9529(m, j, j)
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
	H = Fn9553(m, e, b+12, s)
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
	B = *(*int32)(unsafe.Add(a, _consts[62]))
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if B == C {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, _consts[63]))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if D == E {
		goto e
	}
	Fn9537(m, 1, 8869335, 0)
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
	Fn9538(m, 2, 9212670, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
n:
	Fn9216(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	v = 0
	Fn8929(m, v, 2, 9289196, v)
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
func Fn7546(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, i, j, B, C, D, d, k, l, E int64
	var F, b, e, G, c, H, n, o, p, q, I, r, s, t, f, J int32
	var u, v, w, x, K, L, N, y, z, O, A, P, Q int32
	var R float64
	g = 0
	F = m.G0
	b = F - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	e = b + 32
	G = m.G0
	c = G - 16
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, _consts[64]))
	n = Fn27780(m, H, 1, c+8)
	a = m.M
	if n != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	h = *(*int64)(unsafe.Add(a, uint32(c)+8))
	i = 1000000000
	j = base.I64_div_u_s(h, i)
	*(*int64)(unsafe.Add(a, uint32(e))) = j
	B = h - j*i
	*(*uint32)(unsafe.Add(a, uint32(e)+8)) = uint32(B)
f:
	m.G0 = c + 16
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(o) {
		goto g
	}
	C = int64(*(*int32)(unsafe.Add(a, uint32(b)+40)))
	D = *(*int64)(unsafe.Add(a, uint32(b)+32))
	d = C + D*1000000000
	if o == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if r == 3 {
		goto c
	}
	if r == 2 {
		goto b
	}
	s = 1
	t = l0 + 48
	f = Fn9550(m, t, s)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	if f != 2 {
		goto c
	}
	u = f
	v = s
	w = 9
	x = t
h:
	Fn9530(m, w, v, 0, u, x)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	m.G0 = b + 112
	return
e:
	*(*int32)(unsafe.Add(a, _consts[33])) = n
	goto f
b:
	A = 4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	k = 1000000000
	l = base.I64_div_u_s(d, k)
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(l)
	E = d - l*k
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(E)
	P = Fn11266(m, b+32, b+16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = P
	goto d
c:
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	L = Fn9116(m, b+32, 65, 8429447, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	y = b + 32
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(L+y))) = uint8(z)
	R = Fn11789(m, y, z)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = R
	goto d
g:
	p = 1
	q = 0
	Fn9529(m, q, p)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		u = 0
		v = q
		w = p
		x = 0
		goto h
	}
a:
	return
}
func Fn7610(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, h, q, r, i, s, j, c, d, t, e, u, v int32
	var f, w, x, y, z, A, B, g, k, l, C, D, E, F, G, H int32
	var I int32
	_, _, _, _ = u, A, D, F
	n = m.G0
	b = n - 192
	m.G0 = b
	if l1 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8929587
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	Fn7603(m, 2, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	m.G0 = b + 192
	return
f:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if o != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	F = Fn9116(m, b - -64, 128, 8568774, b+32)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8919302
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b - -64
	Fn7603(m, 2, b+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	p = *(*int32)(unsafe.Add(a, _consts[65]))
	if p != 0 {
		goto h
	}
	h = 9156207
i:
	Fn7600(m, h, b+48)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if r&4 != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if i == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	j = i * 24
	c = s + 20
	d = 1
j:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c-12))))
	if t == 0 {
		g = d
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == 0 {
		g = d
		goto d
	}
	if d == 0 {
		goto k
	}
l:
	f = e + 16
	w = *(*int32)(unsafe.Add(a, _consts[65]))
	if w == 0 {
		goto m
	}
	z = Fn28022(m, f)
	a = m.M
	A = Fn8990(m, f, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
e:
	g = 0
d:
	k = 24
	l = j - k
	if l != 0 {
		j = l
		c = c + k
		d = g
		goto j
	}
c:
	C = *(*int32)(unsafe.Add(a, _consts[65]))
	if C != 0 {
		goto b
	}
	D = Fn8990(m, 9330308, 11)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
h:
	h = 9296704
	goto i
a:
	return
k:
	u = Fn8990(m, 9299655, 2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto l
m:
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn7614(m, f, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn7617(m *base.Module, l0 int32, l1 int32) {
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
	l = Fn9547(m, f, 1)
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
	Fn9530(m, n, q, 0, o, p)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return
b:
	b = Fn9464(m)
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
	G = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	H = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(H)
	return
c:
	t = s + 16
	z = Fn28022(m, t)
	a = m.M
	u = Fn11257(m, 25637252, t, z)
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
	c = Fn28022(m, e)
	a = m.M
	d = Fn9490(m, c&-8+24)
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
	Fn9529(m, i, h)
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
func Fn7669(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, y, b, n, z, o, A, e, B, p, q, C, D, g, r, E int32
	var h, F, i, j, k, l, G, H, I, c, s, t, u, v, w, J int32
	var K, L, N, O, d, P, x, Q int32
	f = 0
	y = m.G0
	b = y - 4112
	m.G0 = b
	n = 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != n {
		goto d
	}
	e = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B != 6 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	g = D
f:
	r = 16
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = g + r
	F = Fn28022(m, h)
	a = m.M
	if E == F {
		goto g
	}
	i = e
	j = 9
	k = r
	l = 1
c:
	Fn9530(m, j, l, 0, k, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	m.G0 = b + 4112
	return
g:
	H = Fn8912(m, h)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto h
	}
	c = Fn27808(m, h, b+16, 4095)
	a = m.M
	if c == -1 {
		goto i
	}
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(b+16+c))) = uint8(O)
	d = Fn9490(m, c&-8+24)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	x = d + 16
	if c != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(c+x))) = uint8(Q)
	goto b
d:
	o = 1
	Fn9529(m, o, o)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		i = f
		j = n
		k = f
		l = f
		goto c
	}
a:
	return
e:
	p = 1
	q = Fn9547(m, e, p)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if q != 0 {
		g = q
		goto f
	}
	i = e
	j = 9
	k = 16
	l = p
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	s = *(*int32)(unsafe.Add(a, _consts[33]))
	t = *(*int32)(unsafe.Add(a, _consts[68]))
	if t == 0 {
		goto l
	}
	v = t
m:
	if uint32(s) <= 76 {
		goto n
	}
	w = 0
o:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[69]))))
	K = *(*int32)(unsafe.Add(a, uint32(v)+20))
	L = Fn27883(m, J+24459168, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	Fn8929(m, 0, 2, 8580673, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	u = 25711880
	*(*int32)(unsafe.Add(a, _consts[68])) = u
	v = u
	goto m
n:
	w = s
	goto o
j:
	base.MemoryCopy(m, x, b+16, c)
	goto k
}
func Fn8185(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, d, x, n, y, z, o, e, A, B, C, D, E, F, G, H int32
	var p, i, b, q, f, g, h, I, j, r, c, k, s, t, u, J int32
	var v, l int32
	w = m.G0
	d = w - 16
	m.G0 = d
	if l1 != 0 {
		goto f
	}
	i = l0
g:
	b = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if b == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(i)+44))
	if q == 0 {
		goto b
	}
	f = q - b
	switch f {
	case 0:
		goto b
	case 1:
		c = f
		k = b
		goto c
	default:
	}
	g = f
	h = b
h:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if I != 48 {
		goto i
	}
	j = 1
	r = g - j
	if uint32(j) < uint32(r) {
		g = r
		h = h + j
		goto h
	}
	c = 1
	k = f + b - 1
c:
	if c != 0 {
		goto j
	}
k:
	s = d + 4
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(s+c))) = uint8(t)
	u = Fn28006(m, s, t, 10)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	v = u | u>>31
l:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = v
m:
	l = 0
d:
	m.G0 = d + 16
	return l
f:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+172)))
	if x == 0 {
		goto n
	}
o:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if H != 0 {
		goto p
	}
	p = 0
q:
	i = l0 + p
	goto g
n:
	n = l0 + 168
	Fn8258(m, l0, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if z == 0 {
		goto e
	}
	o = -1
	e = l0 + 84
	A = Fn8244(m, e, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		l = o
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	D = Fn8262(m, e, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto e
	}
	Fn8272(m, e, 23096680)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		base.MemoryFill(m, e, int32(0), int32(84))
		l = o
		goto d
	}
a:
	return 0
e:
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+172)) = uint8(G)
	goto o
p:
	p = 84
	goto q
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 1
	goto m
i:
	if 11 < uint32(g) {
		v = -1
		goto l
	}
	c = g
	k = h
	goto c
j:
	base.MemoryCopy(m, d+4, k, c)
	goto k
}
func Fn8321(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, u, g, v, w, h, x, y, i, j, z, A, k, B, C int32
	var l, n, o, D, c, E, F, d, G, H, e, I, J, f, K, L int32
	var p, N, q, O, P, Q, r, R, s, S, T int32
	t = m.G0
	b = t - 48
	m.G0 = b
	if l0 == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if u == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(b))) = l0 + 280
	g = 2
	if l1 != 0 {
		goto e
	}
	j = g
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if l2 != 0 {
		goto g
	}
	n = g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(o)+6)))
	if D&4 == 0 {
		e = o
		goto c
	}
	c = Fn9474(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	base.MemoryCopy(m, c, F, int32(156))
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if G&64 != 0 {
		e = c
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = H + 1
	e = c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	f = 0
	Fn10039(m, e, I, J, f, 3, b, f, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if L == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	q = N - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9443(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
d:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if Q == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+32))
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	s = R - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9443(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
e:
	v = Fn28022(m, l1)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = Fn8311(m, l1, v, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if y&64 != 0 {
		goto i
	}
	i = 262
j:
	j = i
	goto f
a:
	return
i:
	i = 6
	goto j
g:
	z = Fn28022(m, l2)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = Fn8311(m, l2, z, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	C = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if C&64 != 0 {
		goto k
	}
	l = 262
l:
	n = l
	goto h
k:
	l = 6
	goto l
}
func Fn8525(m *base.Module, l0 int32, l1 int32) {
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
	p = Fn9565(m, o, 8702491, b)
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
	Fn11882(m, 8491047, 0)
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
	l = Fn27660(m, e, v, 0)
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
	Fn9543(m, 1)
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
	Fn11806(m, c+8)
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
	Fn11806(m, d+8)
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
	f = Fn27608(m, e, l, x, j)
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
	Fn9640(m, c, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto l
m:
	I = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn9640(m, d, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn9095(m *base.Module) {
	a := m.M
	var k, B, d, l, g, b, C, e, n, o, p, c, q, r, f, h int32
	var s, t, u, v, w, i, x, y, D, z, E, F, G, H, j, I int32
	var A, J int32
	k = 0
	B = m.G0
	d = B - 16
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, _consts[70]))
	g = Fn28022(m, l)
	a = m.M
	b = Fn9500(m, l, g)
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
	x = Fn11258(m, 25636648, b, v)
	a = m.M
	if x != 0 {
		goto j
	}
	z = 0
	*(*int32)(unsafe.Add(a, _consts[71])) = z
	E = *(*int32)(unsafe.Add(a, _consts[72]))
	if E != 0 {
		j = z
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	F = *(*int32)(unsafe.Add(a, _consts[74]))
	m.T0[F].(func(*base.Module, int32, int32, int32))(m, 2, 9266650, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn9443(m, b)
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
	*(*int32)(unsafe.Add(a, _consts[73])) = b
	if j != 0 {
		goto o
	}
e:
	A = *(*int32)(unsafe.Add(a, _consts[72]))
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
	*(*int32)(unsafe.Add(a, _consts[71])) = y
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
func Fn9232(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, f, s, p, h, c, i, q, j, t, u, b, k, v, w, g int32
	var l, d, r, n, x, y, e, z int32
	o = 0
	f = Fn9493(m, l1, 2, 24)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	h = f + 16
	if l1 == p {
		e = h
		goto a
	}
	if l1 != 1 {
		goto e
	}
	d = h
	r = o
f:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0+r))))
	if n != 0 {
		goto g
	}
	y = 12380
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(y)
	e = d + 2
a:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e - h
	return f
d:
	return 0
e:
	c = h
	i = o
h:
	q = l0 + i
	j = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if j != 92 {
		goto i
	}
	u = 23644
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(u)
	b = c + 2
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(q+1))))
	if k != 0 {
		goto j
	}
	w = 12380
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(w)
	g = b + 2
c:
	l = i + 2
	if l1&-2 != l {
		c = g
		i = l
		goto h
	}
	if l1&1 == 0 {
		e = g
		goto a
	}
	d = g
	r = l
	goto f
k:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(j)
	b = c + 1
	goto b
i:
	if j != 0 {
		goto k
	}
	t = 12380
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(t)
	b = c + 2
	goto b
l:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(k)
	g = b + 1
	goto c
j:
	if k != 92 {
		goto l
	}
	v = 23644
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(v)
	g = b + 2
	goto c
m:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(n)
	e = d + 1
	goto a
g:
	if n != 92 {
		goto m
	}
	x = 23644
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(x)
	e = d + 2
	goto a
}
func Fn9286(m *base.Module, l0 int32, l1 int32) {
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
	A = Fn9565(m, z, 8702608, e+-32)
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
	c = Fn9498(m, 1, 20)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 23128176
	G = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	H = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H & 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c
	I = *(*int32)(unsafe.Add(a, _consts[75]))
	q = Fn11508(m, c, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	L = Fn9262(m, K, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, _consts[76]))
	if r != 0 {
		goto i
	}
	h = 25636976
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
	T = Fn28009(m, g+16, d+16, v)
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
	Fn9220(m, c, 0, 8, 2, 1, 45, 9215471, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
f:
	Fn11505(m, q)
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
	Fn9538(m, 2, 8513708, 0)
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
	O = Fn11774(m, d)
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
	Fn9220(m, c, 0, 8, 2, 1, 45, 9224651, e+-48)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn9712(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = *(*int32)(unsafe.Add(a, _consts[77]))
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
	c = Fn9490(m, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, _consts[77])) = c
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
func Fn9730(m *base.Module, l0 int32) int32 {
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
	Fn11874(m, 1, 8786417, 0)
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
	Fn11874(m, 1, 8513603, 0)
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
	Fn9443(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
f:
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	D = *(*int32)(unsafe.Add(a, _consts[78]))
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
	d = Fn9441(m, 12)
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
	b = Fn11712(m, J, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	L = Fn11293(m, 25637332, b, c)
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
	Fn28045(m, b)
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
func Fn10204(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, g, d, o, p, q, b, h, r, s, i, j, k, t, u, v int32
	var w, x, y, z, A, B, C, D, c, E, F, e int32
	var f, G, l float64
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + n
	d = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if d == 3 {
		goto g
	}
	if uint32(d) <= 3 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = g
i:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if h != 10 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	b = B + 8
	goto i
d:
	return e + 28
g:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+o)+8)) = 2
	e = l1
	goto d
e:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = F
	goto d
h:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+p)+8)) = 3
	if d != 0 {
		e = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Fn10099(m, l0)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		goto e
	}
f:
	return 0
c:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+E)+8)) = c
	goto e
b:
	c = 3
	goto c
a:
	c = 2
	goto c
k:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if D == 0 {
		goto b
	}
	goto a
j:
	switch h - 3 {
	case 0:
		goto a
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	case 4:
	case 5:
		goto o
	case 6:
		goto p
	default:
		goto b
	}
	goto k
p:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if A == 0 {
		goto b
	}
	goto a
o:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+20))
	w = *(*int32)(unsafe.Add(a, uint32(v)+72))
	if w == 3283 {
		goto a
	}
	x = Fn11669(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto f
	}
	if x == 0 {
		goto b
	}
	goto a
n:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if 1 < uint32(j) {
		goto a
	}
	k = 3
	if j == 0 {
		c = k
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if t != 48 {
		goto a
	}
	c = k
	goto c
m:
	f = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(f, f) != 0 {
		goto q
	}
	l = f
r:
	if base.F64_eq(l, float64(0)) != 0 {
		goto b
	}
	goto a
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if r != 0 {
		goto a
	}
	goto b
q:
	Fn11645(m, 18)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto f
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)))
	l = G
	goto r
}
func Fn10288(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, u, b, v, w, f, c, x, y, h, z, A, B, i, C, D int32
	var E, F, o, G, j, H, e, p, q, r, g, k, s, I, l, J int32
	var d, K, t, L, N, O, P int32
	n = 0
	u = m.G0
	b = u - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	f = l0 + w
	c = l0 + v
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if x == n {
		e = c
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if y == 10 {
		goto d
	}
	j = c
e:
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	e = j
b:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	g = p
	k = r
	s = q
f:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + I
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l))) = g
	if k&65280 != 0 {
		goto g
	}
h:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	t = K - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t == 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if N&-1008 != 0 {
		goto a
	}
	Fn11215(m, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
a:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = b + 16
	return P + 28
d:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if z != 0 {
		goto j
	}
	o = h + 8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if G == 0 {
		e = o
		goto b
	}
	j = o
	goto e
j:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	i = Fn10107(m, c, f, 2, int32(uint32(B)>>31), b+12)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		D = *(*int32)(unsafe.Add(a, uint32(i)+4))
		E = *(*int32)(unsafe.Add(a, uint32(i)+8))
		F = *(*int32)(unsafe.Add(a, uint32(i)))
		g = F
		k = E
		s = D
		goto f
	}
c:
	return 0
g:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
	goto h
i:
	Fn11804(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn10451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, q, e, r, s, b, c, t, u, v, f, w, g, x, y, z int32
	var A, h, B, i, C, D, j, k, E, F, G, l, n, H, o, I int32
	var J, d int32
	_, _ = C, F
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
	Fn10099(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = 25638056
f:
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto g
	}
	b = l3
h:
	c = Fn11685(m, e, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if u&6 == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if v == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	g = w - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11804(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, _consts[51]))
	if z != 0 {
		goto i
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if h != 18 {
		goto j
	}
	if c == 0 {
		goto k
	}
	C = 25493620
	D = *(*int32)(unsafe.Add(a, _consts[79]))
	j = D - 1
	*(*int32)(unsafe.Add(a, _consts[79])) = j
	k = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if j == 0 {
		goto l
	}
m:
	E = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if E == 1 {
		o = k
		goto c
	}
	d = k
d:
	return d
e:
	e = l2
	goto f
a:
	return 0
g:
	Fn10101(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	b = 25638056
	goto h
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	return A
c:
	I = Fn10127(m, l0, o)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	d = I
	goto d
n:
	if c != 0 {
		goto o
	}
	F = 25493620
	G = *(*int32)(unsafe.Add(a, _consts[79]))
	l = G - 1
	*(*int32)(unsafe.Add(a, _consts[79])) = l
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if l == 0 {
		goto p
	}
q:
	H = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if H != 1 {
		d = n
		goto d
	}
	o = n
	goto c
j:
	if h == 34 {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto r
	}
	i = 3
s:
	*(*int32)(unsafe.Add(a, uint32(l0+B)+8)) = i
	return l1 + 28
r:
	i = 2
	goto s
k:
	return l1 + 56
l:
	*(*int32)(unsafe.Add(a, _consts[79])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto m
o:
	return l1 + 56
p:
	*(*int32)(unsafe.Add(a, _consts[79])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto q
}
func Fn10463(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, g, d, o, p, q, b, h, r, s, i, j, k, t, u, v int32
	var w, x, y, z, A, B, C, D, c, E, F, e int32
	var f, G, l float64
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + n
	d = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if d == 3 {
		goto g
	}
	if uint32(d) <= 3 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = g
i:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if h != 10 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	b = B + 8
	goto i
d:
	return e + 28
g:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+o)+8)) = 3
	e = l1
	goto d
e:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = F
	goto d
h:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+p)+8)) = 2
	if d != 0 {
		e = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Fn10099(m, l0)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		goto e
	}
f:
	return 0
c:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+E)+8)) = c
	goto e
b:
	c = 2
	goto c
a:
	c = 3
	goto c
k:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if D == 0 {
		goto b
	}
	goto a
j:
	switch h - 3 {
	case 0:
		goto a
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	case 4:
	case 5:
		goto o
	case 6:
		goto p
	default:
		goto b
	}
	goto k
p:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if A == 0 {
		goto b
	}
	goto a
o:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+20))
	w = *(*int32)(unsafe.Add(a, uint32(v)+72))
	if w == 3283 {
		goto a
	}
	x = Fn11669(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto f
	}
	if x == 0 {
		goto b
	}
	goto a
n:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if 1 < uint32(j) {
		goto a
	}
	k = 2
	if j == 0 {
		c = k
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if t != 48 {
		goto a
	}
	c = k
	goto c
m:
	f = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(f, f) != 0 {
		goto q
	}
	l = f
r:
	if base.F64_eq(l, float64(0)) != 0 {
		goto b
	}
	goto a
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if r != 0 {
		goto a
	}
	goto b
q:
	Fn11645(m, 18)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto f
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)))
	l = G
	goto r
}
func Fn10507(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, b, i, q, d, r, s, t, u, j, v, w, c, x, y, k int32
	var f, z, A, l, n, B, g, o, C, e, D, h int32
	var E, F int64
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + p
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = i + q
	r = *(*int32)(unsafe.Add(a, uint32(i)+12))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if int32(uint32(s)>>(uint(t<<1+6)%32))&3 != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		goto e
	}
	if f&65280 == 0 {
		e = b
		goto a
	}
	if f&255 == 10 {
		goto f
	}
	g = b
g:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = C + 1
	e = g
a:
	F = *(*int64)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(d))) = F
	h = l1
b:
	return h + 28
d:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch u {
	case 0:
		goto h
	default:
	case 10:
		goto i
	}
j:
	c = Fn9465(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	E = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = E
	k = c
k:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	h = l1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto j
i:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = v + 1
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	k = w
	goto k
c:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Fn10099(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = A
	goto b
f:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	n = l + 8
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	if B == 0 {
		e = n
		goto a
	}
	g = n
	goto g
}
func Fn10567(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, x, y, z, c, i, j, A, d, k, l, n, B, o, e, C int32
	var D, f, E, b, p, q, F, G, H, I, J, r, K, L, g, N int32
	var s, O, t, P, Q, R, h, S, u, T, v, U, V, W, X int32
	w = m.G0
	m.G0 = w - 32
	x = m.G0
	if x < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + z
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if i == 12 {
		goto f
	}
	d = c
	k = i
g:
	l = k & 255
	if l != 8 {
		goto h
	}
	o = d
i:
	e = l0 + y
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if C == 6 {
		goto j
	}
	f = Fn11650(m, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if f == 0 {
		goto a
	}
	b = f
	p = f
k:
	q = *(*int32)(unsafe.Add(a, uint32(o)))
	F = *(*int32)(unsafe.Add(a, uint32(q)+20))
	G = *(*int32)(unsafe.Add(a, uint32(F)+44))
	m.T0[G].(func(*base.Module, int32, int32, int32))(m, q, p, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if b == 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if I&64 != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	r = J - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto a
	}
	Fn9443(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
a:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if N == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	t = O - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn11804(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
c:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + R
	S = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if S == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	T = *(*int32)(unsafe.Add(a, uint32(u)))
	v = T - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn11804(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
d:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = m.G0
	m.G0 = X + 32
	return W + 28
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	d = j
	k = A
	goto g
h:
	if l != 10 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if B != 8 {
		goto a
	}
	o = n + 8
	goto i
j:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	b = 0
	p = D
	goto k
b:
	return 0
}
func Fn10825(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, f, q, r, s, b, i, t, c, j, k, e, l, u, n, v int32
	var w, x, y, o, z, d, A, B, g, C, p, D, E int32
	var F int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + h
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch q {
	case 0:
		goto e
	default:
		b = f
	case 10:
		goto f
	}
a:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = i + t
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = j - 1
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	l = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(l) <= uint32(k) {
		goto g
	}
	n = k
h:
	v = *(*int32)(unsafe.Add(a, uint32(e)+28))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v+n*20)+11)))
	if w&2 == 0 {
		goto b
	}
	Fn10093(m, e, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if y != 0 {
		goto i
	}
j:
	d = Fn9465(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149697
	F = *(*int64)(unsafe.Add(a, uint32(b)))
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = d
d:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	return E + 28
f:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	b = s + 8
	goto a
e:
	Fn10105(m, h, l0)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		b = 25638056
		goto a
	}
c:
	return 0
b:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if p&65280 == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = D + 1
	goto d
g:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if u&64 == 0 {
		goto b
	}
	n = l
	goto h
i:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
	goto j
}
func Fn10859(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10860(m, e, q, f, l1, l0)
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
	Fn11804(m, Q)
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
	Fn10322(m, b, i, l1, l0)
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
	Fn10434(m, c, r, l1, l0)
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
	Fn10434(m, c, 0, l1, l0)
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
func Fn10892(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, t, k, b, c, h, l, u, n, i, v, o, w, d, x, y int32
	var p, j, z, A, q, B, C, D, e, E, F, G, H, r, s, I int32
	var J, f, K, L, N int32
	_ = L
	g = 0
	t = m.G0
	k = 16
	b = t - k
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = l0 + k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if l == 8 {
		goto d
	}
	n = h
e:
	i = *(*int32)(unsafe.Add(a, uint32(n)))
	if c == -1 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	o = v + c
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	if w != i {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if d == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = y + 1
	p = l0 + x
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(p))) = d
b:
	m.G0 = b + 16
	return l1 + 28
d:
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	n = u + 16
	goto e
a:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(j)+128))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(z+A<<2)))
	if l != 8 {
		e = g
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if B&16 != 0 {
		e = g
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if C&16 != 0 {
		e = g
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	e = D
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn9833(m, l0+E, q, F, i, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto f
	}
	if c == -1 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	r = H + c
	s = r + 4
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if I != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l0+J)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(s))) = f
	*(*int32)(unsafe.Add(a, uint32(r))) = i
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = K + 1
	L = Fn11755(m, 25639476, b+12)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		goto b
	}
f:
	return 0
}
func Fn10939(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, p, q, r, s, t, u, v, w, x, g, y, h, i, j, z int32
	var A, d, k, B, c, e, C, f, D, E, l, n, F, G, H, o int32
	var I int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if p&2 != 0 {
		goto c
	}
	Fn11805(m, b+56)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn11805(m, b+72)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u)+5)))
	if v&16 != 0 {
		goto d
	}
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + x
	I = *(*int64)(unsafe.Add(a, uint32(g)))
	y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + h
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if j == 0 {
		goto f
	}
	d = i
	k = j
g:
	if k&255 == 10 {
		goto h
	}
	c = d
i:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	if f&65280 != 0 {
		goto j
	}
	l = f
k:
	if l&255 != 4 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if n <= F {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n
b:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if G != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	return 1
c:
	q = Fn10932(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return q
	}
a:
	return 0
d:
	Fn11872(m, 8, 8871852, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto e
f:
	Fn10105(m, h, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	d = 25638056
	k = A
	goto g
h:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	c = B + 8
	goto i
j:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = D + 1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	l = E
	goto k
l:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + H
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 1
	goto m
}
func Fn11170(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, e, C, f, l, n, o, D, i, E, b, c, F, G, H, p int32
	var I, q, J, r, s, g, K, L, t, j, d, u, v, w, N, k int32
	var x, O, h, P, y, Q, z, R, S, T, U, V, A int32
	var W int64
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + C
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if l != 7 {
		goto f
	}
	i = f
g:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if E != 4 {
		goto h
	}
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if F&4 != 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = *(*int32)(unsafe.Add(a, uint32(q+(J|b)<<2)))
	if r != -1 {
		goto j
	}
k:
	j = 0
l:
	if j == 0 {
		goto a
	}
	d = j
m:
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if u&65280 == 0 {
		h = d
		goto d
	}
	if u&255 == 10 {
		goto n
	}
	k = d
o:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
	h = k
d:
	W = *(*int64)(unsafe.Add(a, uint32(h)))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + P
	Q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(y))) = W
	A = l1
p:
	return A + 28
b:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = V
	goto p
a:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+T)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Fn10088(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Fn10587(m, i, e, 14, l1, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Fn10591(m, z, e, l1, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	goto b
f:
	if l != 10 {
		z = f
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	o = n + 8
	D = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if D != 7 {
		z = o
		goto e
	}
	i = o
	goto g
i:
	G = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(G) <= uint32(b) {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p = H + b<<4
	I = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if I != 0 {
		d = p
		goto m
	}
	goto a
j:
	s = r
q:
	g = s + q
	K = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if K != b {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if L == 0 {
		j = g
		goto l
	}
r:
	t = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if t != -1 {
		s = t
		goto q
	}
	goto k
n:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = v + 8
	N = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if N == 0 {
		h = w
		goto d
	}
	k = w
	goto o
c:
	return 0
}
func Fn11181(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, c, b, h, p, i, f, q, r, j, s, t, u, v, w, x int32
	var y, k, z, A, B, C, D, E, F, d int32
	var e, l, g, n float64
	o = m.G0
	c = o - 16
	m.G0 = c
	b = l0
f:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if h != 10 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	b = E + 8
	goto f
a:
	m.G0 = c + 16
	return d
h:
	Fn10100(m, b, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	d = 0
	goto a
g:
	switch h {
	case 0:
		goto i
	case 1, 2, 3:
		goto c
	case 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	default:
	}
	goto h
c:
	Fn11872(m, 2, 8917271, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	C = Fn11642(m, b, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	d = C
	goto a
i:
	Fn10101(m, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto c
k:
	k = 0
	Fn11872(m, 2, 8917271, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)))
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(e)<<1) {
		d = k
		goto a
	}
	if base.F64_lt(e, float64(-2.147483648e+09))|base.F64_gt(e, float64(2.147483647e+09)) != 0 {
		goto m
	}
	d = base.I32_trunc_sat_f64_s(e)
	goto a
l:
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(i)
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	q = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < q {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+12))
	j = 0
	s = Fn11638(m, f+16, r, c+12, j, 1, j, c+11)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != 4 {
		goto d
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	if u != 1 {
		goto e
	}
	if l1 == 5 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	Fn11872(m, 2, 9284728, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
e:
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = x
	goto a
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	d = p
	goto a
d:
	Fn10100(m, b, l1)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		d = i
		goto a
	}
b:
	return 0
m:
	l = float64(4.294967296e+09)
	g = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), l)), e)
	if base.F64_lt(g, float64(0)) != 0 {
		goto n
	}
	n = g
o:
	d = base.I32_trunc_sat_f64_u(n)
	goto a
n:
	n = base.F64_add(base.F64_ceil(g), l)
	goto o
}
func Fn11337(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, d, y, r, g, z, h, i, A, s, j, B, k, l, C, t int32
	var c, u, v, D, E, n, o, F, w, p, q, G, x, e, f int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	y = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	r = y & 4
	if r != 0 {
		goto d
	}
	j = -1
	if uint32(a) <= uint32(d) {
		f = j
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	k = d
	l = B + d*24 + 8
e:
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if C != 0 {
		c = k
		u = j
		goto c
	}
	t = k + 1
	if a != t {
		k = t
		l = l + 24
		goto e
	}
	f = j
a:
	return f
c:
	if uint32(a) <= uint32(c) {
		f = u
		goto a
	}
	v = a - 1
	if r != 0 {
		goto f
	}
	if c == v {
		e = a
		goto b
	}
	E = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	p = E + c*24 + 32
	q = c + 1
g:
	G = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if G == 0 {
		goto h
	}
	e = q
b:
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	f = 0
	goto a
d:
	g = -1
	if uint32(a) <= uint32(d) {
		f = g
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = d
	i = z + d<<4 + 8
i:
	A = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if A != 0 {
		c = h
		u = g
		goto c
	}
	s = h + 1
	if a != s {
		h = s
		i = i + 16
		goto i
	}
	f = g
	goto a
j:
	n = D + c<<4 + 24
	o = c + 1
k:
	F = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if F == 0 {
		goto l
	}
	e = o
	goto b
f:
	if c == v {
		e = a
		goto b
	}
	D = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	goto j
l:
	w = o + 1
	if w != a {
		n = n + 16
		o = w
		goto k
	}
	e = a
	goto b
h:
	x = q + 1
	if x != a {
		p = p + 24
		q = x
		goto g
	}
	e = a
	goto b
}
func Fn11705(m *base.Module) {
	a := m.M
	var d, e, f, j, g, h, i, b, k, c, l, n, o, p, q, r int32
	var s, t, u, v, w int32
	d = *(*int32)(unsafe.Add(a, _consts[68]))
	if d != 0 {
		goto f
	}
	e = 25711880
	*(*int32)(unsafe.Add(a, _consts[68])) = e
	f = e
g:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if j != 0 {
		goto h
	}
	v = 0
	*(*uint8)(unsafe.Add(a, _consts[82])) = uint8(v)
b:
	w = 1
	*(*uint8)(unsafe.Add(a, _consts[83])) = uint8(w)
a:
	return
f:
	f = d
	goto g
h:
	g = *(*int32)(unsafe.Add(a, _consts[68]))
	if g != 0 {
		goto i
	}
	h = 25711880
	*(*int32)(unsafe.Add(a, _consts[68])) = h
	i = h
j:
	b = Fn27881(m, 14, i)
	a = m.M
	k = 1
	*(*uint16)(unsafe.Add(a, _consts[82])) = uint16(k)
	if b == 0 {
		goto a
	}
	c = Fn28022(m, b)
	a = m.M
	if b == 9165248 {
		goto b
	}
	if c == 0 {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if l&223 != 85 {
		goto d
	}
	if c == 1 {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if n&223 != 84 {
		goto d
	}
	if c == 2 {
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if o&223 != 70 {
		goto d
	}
	if c == 3 {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if p != 45 {
		goto d
	}
	if c == 4 {
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if q != 56 {
		goto d
	}
c:
	if c == 5 {
		goto b
	}
	if b != 9162254 {
		goto e
	}
	goto b
i:
	i = g
	goto j
e:
	if c == 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if r&223 != 85 {
		goto a
	}
	if c == 1 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if s&223 != 84 {
		goto a
	}
	if c == 2 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if t&223 != 70 {
		goto a
	}
	if c == 3 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if u != 56 {
		goto a
	}
	if c == 4 {
		goto b
	}
	goto a
d:
	if b == 9162254 {
		goto b
	}
	goto e
	goto e
}
func Fn11711(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, e, j, f, n, A, g, B, k, o, h, C, D, p, l int32
	var q, r, s, c, d, E, F, t, G, H, u, I, J, v, K, L int32
	var w, x, N, y, z int32
	if l1 != 0 {
		goto c
	}
d:
	return 0
c:
	i = l0 + l1
	b = 0
	e = l1
	j = l1
e:
	f = l0 + b
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[84]))))
	if n != A {
		goto f
	}
	y = 1
	z = b + y
	if uint32(l0+z) < uint32(i) {
		b = z
		e = e - y
		j = j + 3
		goto e
	}
	goto d
f:
	g = Fn9490(m, l1+1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto g
	}
	if b == 0 {
		goto a
	}
	if b == 0 {
		goto a
	}
	base.MemoryCopy(m, g, l0, b)
a:
	if uint32(i) <= uint32(f) {
		goto b
	}
	k = g - l0
	if e&3 != 0 {
		goto h
	}
	r = f
	s = l0 + k + b
i:
	if 4294967292 < uint32(0-e) {
		goto b
	}
	c = s
	d = r
j:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[84]))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(F)
	t = 1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d+t))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[84]))))
	*(*uint8)(unsafe.Add(a, uint32(c+t))) = uint8(H)
	u = 2
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d+u))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[84]))))
	*(*uint8)(unsafe.Add(a, uint32(c+u))) = uint8(J)
	v = 3
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d+v))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[84]))))
	*(*uint8)(unsafe.Add(a, uint32(c+v))) = uint8(L)
	w = 4
	x = d + w
	if x != i {
		c = c + w
		d = x
		goto j
	}
b:
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+g))) = uint8(N)
	return g
g:
	return 0
h:
	o = j & 3
	h = f
k:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[84]))))
	*(*uint8)(unsafe.Add(a, uint32(h+k))) = uint8(D)
	p = 1
	l = h + p
	q = o - p
	if q != 0 {
		o = q
		h = l
		goto k
	}
	r = l
	s = l + k
	goto i
}
func Fn11798(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var j, c, d, a, e, f, g, h, i int32
	j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	d = j - c
	if d != 0 {
		goto a
	}
	a = c<<2 + 16
b:
	e = *(*int32)(unsafe.Add(b, uint32(l0+a)))
	f = *(*int32)(unsafe.Add(b, uint32(l1+a)))
	if e != f {
		goto c
	}
	h = 4
	if 24 < a+h {
		a = a - h
		goto b
	}
	i = 0
d:
	return i
a:
	i = d
	goto d
c:
	if uint32(e) < uint32(f) {
		goto e
	}
	g = 1
f:
	return g
e:
	g = -1
	goto f
}
func Fn11883(m *base.Module) {
	a := m.M
	var j, b, k, l, n, c, o, p, q, f, r, s, t, d, u, g int32
	var v, w, x, y, h, z, A, B, C, D, i, E, F, e, G, H int32
	var I, J int64
	_, _, _ = n, p, D
	j = m.G0
	b = j - 48
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, _consts[51]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if l == 25640040 {
		goto c
	}
	n = 25638736
	c = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	o = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	I = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	p = Fn11755(m, 25638632, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = f
	r = Fn10036(m, f, b+32, b, 1, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = c
b:
	C = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if C != 0 {
		goto c
	}
	D = 25638632
	i = *(*int32)(unsafe.Add(a, _consts[87]))
	if i <= 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, _consts[88]))
	F = *(*int32)(unsafe.Add(a, _consts[89]))
	e = E + F*(i-1)
g:
	if e != 0 {
		J = *(*int64)(unsafe.Add(a, uint32(e)))
		G = *(*int32)(unsafe.Add(a, uint32(e)+8))
		*(*int32)(unsafe.Add(a, _consts[85])) = G
		*(*int64)(unsafe.Add(a, _consts[86])) = J
		H = *(*int32)(unsafe.Add(a, _consts[87]))
		*(*int32)(unsafe.Add(a, _consts[87])) = H - 1
	}
c:
	m.G0 = b + 48
	return
a:
	return
e:
	Fn11805(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[51]))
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
	Fn11215(m, c)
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
	Fn11215(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, _consts[51])) = 0
	goto i
k:
	Fn11600(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto d
j:
	Fn11600(m, c)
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
func Fn11947(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, o, e, p, i, q, b, j, f, r, s, g, t, u, c, v int32
	var w, k, l, x, y, h, n, z int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(d)+56))
	switch o - 1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
b:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 2
	return 0
f:
	b = *(*int32)(unsafe.Add(a, uint32(d)+52))
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = j + l2
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if r&64 != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if s != 1 {
		goto c
	}
	g = Fn9496(m, b, 1, f, 24)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	u = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = u & -513
	h = g
d:
	n = h + 16
	if l2 != 0 {
		goto g
	}
h:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(n+f))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = h
	goto b
e:
	e = Fn9441(m, l2&-8+24)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 644245094401
	i = e + 16
	if l2 != 0 {
		goto i
	}
j:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+i))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = e
	goto b
a:
	return 0
i:
	base.MemoryCopy(m, i, l1, l2)
	goto j
c:
	c = Fn9441(m, f&-8+24)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = 644245094401
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = w + 1
	if k != 0 {
		goto k
	}
l:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if x&64 != 0 {
		h = c
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = y - 1
	h = c
	goto d
k:
	l = 16
	base.MemoryCopy(m, c+l, b+l, k)
	goto l
g:
	base.MemoryCopy(m, n+j, l1, l2)
	goto h
}
func Fn12116(m *base.Module) {
	a := m.M
	var H, b, I, J, q, c, r, s, t, u, v, w, K, x, y, d int32
	var L, N, O, P, z, A, e, Q, R, l, S, T, j, U, B, f int32
	var V, W, n, X, g, Y, Z, o, aa, ab, C, ac, D, ad, ae, h int32
	var k, i, p, E, F int32
	var af, G int64
	_, _ = N, P
	H = m.G0
	b = H - 16
	m.G0 = b
	I = *(*int32)(unsafe.Add(a, _consts[90]))
	J = *(*int32)(unsafe.Add(a, uint32(I+8)))
	q = *(*int32)(unsafe.Add(a, _consts[91]))
	if q <= 0 {
		goto c
	}
	c = q
d:
	r = *(*int32)(unsafe.Add(a, _consts[92]))
	if r == 0 {
		goto e
	}
	v = r
f:
	if uint32(J) < uint32(v) {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[93]))
	if w != 0 {
		goto g
	}
	x = 0
h:
	if x == 0 {
		goto b
	}
	y = m.Gophper.Fn_collect(m)
	a = m.M
	d = Fn9502(m, y)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if d == 0 {
		goto i
	}
	P = m.Gophper.Fn_take(m, d, y)
	a = m.M
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	A = 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d + A
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	e = b + A
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if Q == z {
		goto j
	}
k:
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(S)
	j = 0
l:
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U + j*12
	if j != 0 {
		goto m
	}
n:
	Fn9443(m, d)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, _consts[90]))
	h = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	if uint32(h) <= 8388608 {
		goto o
	}
	k = h
p:
	if uint32(h) < uint32(c) {
		goto q
	}
	i = 0
r:
	if uint32(k) < uint32(i) {
		goto s
	}
	p = i
t:
	if uint32(i) < 1048576 {
		goto u
	}
	E = p
v:
	if uint32(i) <= uint32(k) {
		goto w
	}
	F = p
x:
	*(*int32)(unsafe.Add(a, _consts[92])) = F + h
b:
	m.G0 = b + 16
	return
c:
	c = -1
	goto d
e:
	s = 16777217
	if uint32(s) <= uint32(c) {
		goto y
	}
	t = c
z:
	u = int32(uint32(t) >> 1)
	*(*int32)(unsafe.Add(a, _consts[92])) = u
	v = u
	goto f
y:
	t = s
	goto z
g:
	K = *(*int32)(unsafe.Add(a, uint32(w)+24))
	x = base.B2i32(K != 0)
	goto h
a:
	return
i:
	N = m.Gophper.Fn_take(m, b+3, int32(0))
	a = m.M
	Fn12124(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
A:
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(e))) = l + 4
	j = T
	goto l
j:
	R = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if 3 < uint32(R-l) {
		goto A
	}
	goto k
m:
	B = j
B:
	f = b + 4
	V = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if V == 0 {
		goto C
	}
D:
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(X)
	G = 0
E:
	g = b + 4
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if Y == 0 {
		goto F
	}
G:
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(aa)
	C = 0
H:
	Fn12137(m, G, C)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	D = B - 1
	if D != 0 {
		B = D
		goto B
	}
	goto n
I:
	af = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(f))) = n + 8
	G = af
	goto E
C:
	W = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if 7 < uint32(W-n) {
		goto I
	}
	goto D
J:
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 4
	C = ab
	goto H
F:
	Z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 3 < uint32(Z-o) {
		goto J
	}
	goto G
o:
	k = 8388608
	goto p
q:
	i = int32(uint32(c-h) >> 1)
	goto r
s:
	p = k
	goto t
u:
	E = 1048576
	goto v
w:
	F = E
	goto x
}
func Fn12133(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, N, b, c, g, u, O, P, Q, v, R, w, S, x, y, h int32
	var T, U, z, l, n, o, V, W, A, X, Y, Z, aa, e, ab, p int32
	var B, ac, C, d, D, ad, ae, i, E, af, q, F, ag, ah, ai, G int32
	var H, aj, j, I, ak, J, r, s, al, am, k, an, ao, ap, K, aq int32
	var ar, as, at, L, f int32
	_ = ar
	t = 0
	N = m.G0
	b = N - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[94]))
	if c != 0 {
		goto i
	}
	o = t
j:
	if l1 == 0 {
		goto k
	}
	A = 1
	if o^A|base.B2i32(l1 == A) != 0 {
		goto e
	}
l:
	X = Fn11595(m, l0, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	f = X
c:
	m.G0 = b + 16
	return f
i:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = 0
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if O&4 != 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = *(*int32)(unsafe.Add(a, uint32(w+(S|g)<<2)))
	if x == -1 {
		l = u
		goto d
	}
	y = x
n:
	h = y + w
	T = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if T != g {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if U != 0 {
		goto f
	}
	n = h
g:
	o = base.B2i32(n != 0)
	goto j
d:
	n = l
	goto g
m:
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(g) < uint32(P) {
		goto o
	}
p:
	n = 0
	goto g
o:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	v = Q + g<<4
	R = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if R != 0 {
		l = v
		goto d
	}
	goto p
q:
	l = u
	goto d
f:
	z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if z != -1 {
		y = z
		goto n
	}
	goto q
e:
	Z = Fn11544(m, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	e = Fn11286(m, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if o == 0 {
		f = e
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, uint32(p)+108))
	if B == 0 {
		f = e
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)+104))
	C = B
	d = ac
	D = t
r:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(p)+96)))
	if ad&4 != 0 {
		goto s
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+20))
	i = ae
	E = d + 24
t:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if af == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(q)+36))
	if F == 0 {
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if ag&1 == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(F)))
	if ah == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)+20))
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[95]))
	if H == G {
		r = G
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, _consts[96]))
	j = aj
	I = H
u:
	ak = *(*int32)(unsafe.Add(a, uint32(j+68)))
	if ak == ai {
		r = j
		goto h
	}
	J = I - 1
	if J != 0 {
		j = j + 176
		I = J
		goto u
	}
	r = 0
h:
	if r == 0 {
		goto b
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	al = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	am = *(*int32)(unsafe.Add(a, uint32(al)+20))
	k = m.T0[am].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, i, s, s, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, _consts[51]))
	if ao != 0 {
		f = e
		goto c
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if ap != 0 {
		goto v
	}
w:
	ar = Fn11293(m, e, i, k)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if k != b {
		goto b
	}
	Fn11805(m, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
b:
	L = C - 1
	if L != 0 {
		C = L
		d = E
		D = i
		goto r
	}
	f = e
	goto c
k:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	W = *(*int32)(unsafe.Add(a, uint32(V)+228))
	if W != 0 {
		goto l
	}
	goto e
a:
	return 0
s:
	i = D
	E = d + 16
	goto t
v:
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	aq = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aq + 1
	goto w
}
func Fn12399(m *base.Module, l0 int32, l1 int32) {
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
	C = Fn12249(m, f, e+28, 1)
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
	Fn12396(m, l0, 1, 9100705)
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
		o = 8783152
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
	o = 8849150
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
	Fn12393(m, l0, q, l1, t, i, i, i, i, 9315432, e)
	c = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	goto c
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
f:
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
		v = 8783152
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
	v = 8849150
bF:
	b = v
b:
	h = 0
	*(*int32)(unsafe.Add(c, uint32(e)+20)) = h
	*(*int32)(unsafe.Add(c, uint32(e)+16)) = b
	Fn12393(m, l0, 8, g, l, h, h, h, h, 9315432, e+16)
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
	b = 8705372
	goto b
dw:
	b = 8403390
	goto b
dv:
	b = 8797792
	goto b
du:
	b = 8797866
	goto b
dt:
	b = 8720747
	goto b
ds:
	b = 8914424
	goto b
dr:
	b = 8908609
	goto b
dq:
	b = 8484656
	goto b
dp:
	b = 8591578
	goto b
do:
	b = 8711045
	goto b
dn:
	b = 8436836
	goto b
dm:
	b = 8591656
	goto b
dl:
	b = 8591383
	goto b
dk:
	b = 8589915
	goto b
dj:
	b = 8392765
	goto b
di:
	b = 8722360
	goto b
dh:
	b = 8438022
	goto b
dg:
	b = 8511833
	goto b
df:
	b = 8723254
	goto b
de:
	b = 8698931
	goto b
dd:
	b = 8844622
	goto b
dc:
	b = 8817127
	goto b
db:
	b = 8899119
	goto b
da:
	b = 8510796
	goto b
c9:
	b = 8660561
	goto b
c8:
	b = 8903238
	goto b
c7:
	b = 8391061
	goto b
c6:
	b = 8396221
	goto b
c5:
	b = 8905222
	goto b
c4:
	b = 8873814
	goto b
c3:
	b = 8875556
	goto b
c2:
	b = 8839939
	goto b
c1:
	b = 8589450
	goto b
c0:
	b = 8395835
	goto b
cZ:
	b = 8873838
	goto b
cY:
	b = 8698858
	goto b
cX:
	b = 8751694
	goto b
cW:
	b = 8736943
	goto b
cV:
	b = 8533830
	goto b
cU:
	b = 8547924
	goto b
cT:
	b = 8396347
	goto b
cS:
	b = 8589069
	goto b
cR:
	b = 8712721
	goto b
cQ:
	b = 8510709
	goto b
cP:
	b = 8845017
	goto b
cO:
	b = 8510917
	goto b
cN:
	b = 8501176
	goto b
cM:
	b = 8590756
	goto b
cL:
	b = 8935961
	goto b
cK:
	b = 8543838
	goto b
cJ:
	b = 8929153
	goto b
cI:
	b = 8394606
	goto b
cH:
	b = 8849449
	goto b
cG:
	b = 8583321
	goto b
cF:
	b = 8839376
	goto b
cE:
	b = 8931064
	goto b
cD:
	b = 8592838
	goto b
bI:
	b = 8602389
	goto b
bQ:
	b = 8763428
	goto b
cB:
	b = 8392796
	goto b
cA:
	b = 8552143
	goto b
i:
	b = 8464349
	goto b
cz:
	b = 8936248
	goto b
cn:
	b = 8763089
	goto b
cy:
	b = 8751793
	goto b
cx:
	b = 8670256
	goto b
cs:
	b = 8721832
	goto b
cr:
	b = 8937337
	goto b
bE:
	b = 8464831
	goto b
bD:
	b = 8391081
	goto b
ck:
	b = 9266922
	goto b
cl:
	b = 8827326
	goto b
bR:
	b = 9287843
	goto b
bS:
	b = 9272893
	goto b
cj:
	b = 9270200
	goto b
ci:
	b = 8881637
	goto b
ca:
	b = 8908880
	goto b
bN:
	b = 9270217
	goto b
co:
	b = 8818044
	goto b
b7:
	b = 8908325
	goto b
b6:
	b = 8918549
	goto b
b8:
	b = 8916617
	goto b
cw:
	b = 8907959
	goto b
b9:
	b = 8481290
	goto b
cC:
	b = 8481430
	goto b
cp:
	b = 8908250
	goto b
ch:
	b = 9270187
	goto b
bM:
	b = 8481369
	goto b
b5:
	b = 8908404
	goto b
b4:
	b = 8908442
	goto b
ce:
	b = 8908287
	goto b
b3:
	b = 8908364
	goto b
b2:
	b = 8661045
	goto b
cd:
	b = 8661005
	goto b
b1:
	b = 8660963
	goto b
cv:
	b = 8896529
	goto b
cq:
	b = 8918363
	goto b
b0:
	b = 8661506
	goto b
bZ:
	b = 8807457
	goto b
cc:
	b = 8827872
	goto b
bY:
	b = 8826295
	goto b
cm:
	b = 9236958
	goto b
cg:
	b = 8753954
	goto b
cf:
	b = 8754105
	goto b
cb:
	b = 8460419
	goto b
bX:
	b = 8908507
	goto b
bW:
	b = 8908477
	goto b
bU:
	b = 8539076
	goto b
bV:
	b = 8908583
	goto b
ct:
	b = 8481327
	goto b
bT:
	b = 8908554
	goto b
cu:
	b = 8626875
	goto b
bP:
	b = 9270242
	goto b
bO:
	b = 8826919
	goto b
bL:
	b = 8746451
	goto b
bK:
	b = 8746413
	goto b
bJ:
	b = 8464776
	goto b
bB:
	b = 8591181
	goto b
bH:
	b = 8784159
	goto b
bG:
	b = 8783187
	goto b
}
func Fn12518(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, e, g, v, j, k, w, b, x, l, y, n, z, o, A int32
	var B, p, C, D, E, F, d, q, r, G, H, s, I, J, K, L int32
	var h, t, u int32
	var i int64
	f = 0
	if l0 == f {
		goto e
	}
	c = l0
	e = f
	g = f
f:
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if v != 18 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, _consts[97]))
	b = m.T0[w].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 18
	if k != 0 {
		goto g
	}
h:
	if j == 0 {
		goto c
	}
	n = Fn12689(m, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	if n != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if o == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, _consts[98]))
	m.T0[A].(func(*base.Module, int32))(m, o)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if p != 0 {
		goto i
	}
j:
	E = *(*int32)(unsafe.Add(a, _consts[98]))
	m.T0[E].(func(*base.Module, int32))(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	if e == 0 {
		goto k
	}
	d = e
l:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if r != 0 {
		goto m
	}
n:
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if s != 0 {
		goto o
	}
p:
	K = *(*int32)(unsafe.Add(a, _consts[98]))
	m.T0[K].(func(*base.Module, int32))(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if q != 0 {
		d = q
		goto l
	}
	u = 0
q:
	return u
e:
	return 0
c:
	if g != 0 {
		goto r
	}
	h = b
s:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if t != 0 {
		c = t
		e = h
		g = b
		goto f
	}
	u = h
	goto q
a:
	return 0
g:
	l = Fn12689(m, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto d
	}
	goto h
i:
	C = *(*int32)(unsafe.Add(a, _consts[98]))
	m.T0[C].(func(*base.Module, int32))(m, p)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto j
k:
	return 0
m:
	G = *(*int32)(unsafe.Add(a, _consts[98]))
	m.T0[G].(func(*base.Module, int32))(m, r)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto n
o:
	I = *(*int32)(unsafe.Add(a, _consts[98]))
	m.T0[I].(func(*base.Module, int32))(m, s)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	h = e
	goto s
}
func Fn12762(m *base.Module, l0 int32, l1 int32) int32 {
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
	C = 8995615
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
	Y = Fn12695(m, X, 8995615)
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
	ab = Fn12695(m, aa, 8480112)
	a = m.M
	if ab == 0 {
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ad = Fn12695(m, ac, 8460466)
	a = m.M
	if ad != 0 {
		goto n
	}
	g = b
o:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	af = Fn12695(m, ae, 8426702)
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
	aj = Fn12695(m, ai, 8816243)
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
	h = 9357320
s:
	am = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if am == 0 {
		goto t
	}
	an = Fn12761(m, h, l1+8)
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
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[99]))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[99]))))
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
	i = Fn28022(m, h)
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
func Fn12764(m *base.Module, l0 int32) int32 {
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
		a = 8631141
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
	g = 8908739
	goto c
i:
	g = 8401890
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
		a = 8771772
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
	g = 8830215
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
		a = 8929616
		b = l0 + 1
		goto a
	}
e:
	l = l0 + 1
	t = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
	switch t | 32 - 104 {
	case 0:
		a = 8930898
		b = l
		goto a
	default:
		e = d
		goto b
	case 7:
	}
	a = 8493729
	b = l
	goto a
q:
	n = l0 + 2
	v = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+2)))
	switch v | 32 - 99 {
	case 0:
		a = 8807883
		b = n
		goto a
	default:
		e = d
		goto b
	case 3:
	}
	a = 8619674
	b = n
	goto a
p:
	a = 8630958
	b = f
	goto a
o:
	a = 8868947
	b = f
	goto a
n:
	a = 8773162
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
	z = int32(*(*uint8)(unsafe.Add(c, uint32(y)+uint32(_consts[99]))))
	o = int32(*(*uint8)(unsafe.Add(c, uint32(j))))
	A = int32(*(*uint8)(unsafe.Add(c, uint32(o)+uint32(_consts[99]))))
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
func Fn12861(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, e, f, s, g, h, o, t, c, u, v, w, x, y, i int32
	var p, d, q, z, j, A, r, B, k, b, C int32
	l = 0
	if l1 <= 255 {
		goto f
	}
	if uint32(l1) < 55296 {
		goto b
	}
	if uint32(l1-57344) < 8190 {
		goto b
	}
	if uint32(l1-65536) <= 1048575 {
		goto b
	}
	return -1
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	return base.B2i32(l1 == C)
a:
	return b
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(e-100) < 37 {
		goto d
	}
	switch e - 1 {
	case 0, 3, 4:
		b = -1
		goto a
	case 1:
		goto g
	case 2:
		goto h
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto d
	default:
		k = l
	}
e:
	b = k
	goto a
f:
	if 31 < l1 {
		goto b
	}
	n = -1
	if 13 < uint32(l1) {
		b = n
		goto a
	}
	if int32(1)<<(uint(l1)%32)&9728 == 0 {
		b = n
		goto a
	}
	goto b
d:
	j = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = Fn12892(m, e, l1, j, j, A)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B == j {
		k = r
		goto e
	}
	k = base.B2i32(r == 0)
	goto e
h:
	f = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if s <= f {
		b = f
		goto a
	}
	g = f
	h = 0
	o = l
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	c = *(*int32)(unsafe.Add(a, uint32(t+h)))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = Fn12892(m, v, l1, w, x, y)
	a = m.M
	switch u {
	case 0:
		goto j
	default:
	case 2:
		goto k
	}
	if i == 0 {
		d = 1
		goto c
	}
	return 0
l:
	b = d
	goto a
c:
	q = o + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if q < z {
		g = d
		h = h + 4
		o = q
		goto i
	}
	goto l
j:
	if i != 0 {
		goto m
	}
	p = g
n:
	d = p
	goto c
k:
	if i == 0 {
		d = g
		goto c
	}
	return 0
m:
	p = 1
	goto n
}
func Fn12885(m *base.Module, l0 int32) {
	a := m.M
	var v, c, e, f, j, w, k, x, g, l, n, h, y, z, o, A int32
	var B, p, C, i, D, q, r, s, b, E, F, d, G, H, t, u int32
	v = m.G0
	c = v - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if j == 94 {
		goto d
	}
	g = j
	l = f
e:
	if g&255 == 93 {
		goto a
	}
	n = g
	h = l
f:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if y != 0 {
		goto a
	}
	if n&255 != 45 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = h + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(z) <= uint32(o-A) {
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if B != 91 {
		goto c
	}
	p = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h + p
	Fn12885(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if D == 93 {
		goto g
	}
	q = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = 8908222
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	b = 0
	E = Fn12280(m, b, b, b, b, b, 14, q, 3, b, s, r, b, i-r, 9314194, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if 0 <= E {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	d = 0
	Fn12269(m, d, d, d, 14, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = base.B2i32(e == 0)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f + 1
	Fn12887(m, l0)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
		k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		x = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
		g = x
		l = k
		goto e
	}
b:
	return
c:
	Fn12887(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if u != 93 {
		n = u
		h = t
		goto f
	}
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i + 1
	goto a
}
func Fn13028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, j, k, c, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L int32
	d = *(*int32)(unsafe.Add(a, _consts[97]))
	b = m.T0[d].(func(*base.Module, int32) int32)(m, 76)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	base.MemoryFill(m, b+4, int32(0), int32(72))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l3
	*(*int32)(unsafe.Add(a, uint32(b))) = 15
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	c = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if l4 != 0 {
		goto e
	}
	v = Fn13035(m, c+48, 10, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x + 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12269(m, y, z, A, 16, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[98]))
	m.T0[C].(func(*base.Module, int32))(m, b)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		return 0
	}
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12269(m, g, h, i, 16, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
b:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	F = Fn13035(m, E+20, 10, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F < 0 {
		goto f
	}
c:
	return b
e:
	l = Fn13035(m, c+44, 5, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if 0 <= l {
		goto b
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
	t = *(*int32)(unsafe.Add(a, _consts[98]))
	m.T0[t].(func(*base.Module, int32))(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = H + 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12269(m, I, J, K, 16, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn13183(m *base.Module, l0 int32) int32 {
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
func Fn13255(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, k, l, n, o, p, c, q, r, f, s, t, u, v, w int32
	var x, y, z, A, B, C, D, g, d, E, h int32
	var e, i int64
	j = *(*int32)(unsafe.Add(a, _consts[97]))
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
	p = *(*int32)(unsafe.Add(a, _consts[97]))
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
	z = *(*int32)(unsafe.Add(a, _consts[98]))
	m.T0[z].(func(*base.Module, int32))(m, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[98]))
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
	Fn12269(m, l, 0, n, 12, l1+136)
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
	r = *(*int32)(unsafe.Add(a, _consts[97]))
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
	t = *(*int32)(unsafe.Add(a, _consts[98]))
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
	Fn12269(m, v, 0, w, 12, l1+136)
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
func Fn13273(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, d, f, o, B, g, C, D, h, E, v, p, q, w, F int32
	var x, i, G, H, I, J, r, K, j, s, L, k, N, l, O, y int32
	var t, u, z, P, A, n, Q, b int32
	c = 0
	if l0 == c {
		b = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		b = c
		goto a
	}
	if l1 == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	K = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if K == l1 {
		goto g
	}
	if r == l1 {
		b = c
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 20 < uint32(j) {
		b = c
		goto a
	}
	if int32(1)<<(uint(j)%32)&1823226 != 0 {
		goto h
	}
	if j == 2 {
		goto e
	}
	if j != 18 {
		b = c
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if L != 18 {
		b = s
		goto a
	}
b:
	return 0
a:
	return b
e:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b = Q
	goto a
h:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if k == 0 {
		b = c
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if N != 1 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if O == 32 {
		b = c
		goto a
	}
	y = 8473025
	if l == y {
		goto j
	}
	if l == 0 {
		goto k
	}
	t = l
	u = y
l:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if z != P {
		goto m
	}
	A = 1
	if z != 0 {
		t = t + A
		u = u + A
		goto l
	}
	n = 1
c:
	if n != 0 {
		b = c
		goto a
	}
	goto e
f:
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if d == 0 {
		b = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 20 < uint32(f) {
		b = c
		goto a
	}
	if int32(1)<<(uint(f)%32)&1823226 == 0 {
		goto n
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if g == 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if D != 1 {
		goto p
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if E == 32 {
		b = c
		goto a
	}
	v = 8473025
	if h == v {
		goto q
	}
	if h == 0 {
		goto r
	}
	p = h
	q = v
s:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if w != F {
		goto t
	}
	x = 1
	if w != 0 {
		p = p + x
		q = q + x
		goto s
	}
	i = 1
d:
	if i != 0 {
		b = c
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+20))
	return I
u:
	J = *(*int32)(unsafe.Add(a, uint32(d)+20))
	return J
n:
	if f == 2 {
		goto u
	}
	if f != 18 {
		b = c
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if B == 18 {
		goto b
	}
	b = o
	goto a
o:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	return C
p:
	return g
q:
	i = 1
	goto d
r:
	i = 0
	goto d
t:
	i = 0
	goto d
g:
	return r
i:
	return k
j:
	n = 1
	goto c
k:
	n = 0
	goto c
m:
	n = 0
	goto c
}
func Fn13453(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, s, c, f, k, t, g, l, u, n, e, i, v, w, o, x int32
	var y, z, A, b, B, C, D, j, E, F, G, H, I, p, J, K int32
	var L, N, O, P, q, Q, R, S, T, U, r, V, W, X, d, Y int32
	var Z int32
	h = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)+980))
	if k == h {
		e = h
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+976))
	g = t
	l = k
d:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(g+16))))
	if l1 != u {
		goto e
	}
	e = g
c:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	if e == i {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	A = *(*int32)(unsafe.Add(a, uint32(f)+672))
	b = Fn15710(m, y, z, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if b == 0 {
		goto g
	}
	F = Fn15701(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F <= 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	L = Fn15185(m, b, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L <= 0 {
		goto i
	}
	R = Fn15705(m, b, c+12)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if 0 < R {
		d = b
		goto b
	}
	Fn15026(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn15027(m, 8988994, 5418, 8624647)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	r = 0
	Fn13998(m, l0, 80, 524294, r, r)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn15665(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	d = b
b:
	Fn15712(m, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.G0 = c + 16
	return Z
e:
	n = l - 1
	if n != 0 {
		g = g + 40
		l = n
		goto d
	}
	e = h
	goto c
f:
	Fn15026(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15027(m, 8988994, 5398, 8624647)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	o = 0
	Fn13998(m, l0, 80, 786691, o, o)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		d = i
		goto b
	}
a:
	return 0
g:
	Fn15026(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15027(m, 8988994, 5406, 8624647)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = 0
	Fn13998(m, l0, 80, 524294, j, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = j
	goto b
h:
	Fn15026(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn15027(m, 8988994, 5410, 8624647)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	p = 0
	Fn13998(m, l0, 80, 524294, p, p)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	d = b
	goto b
i:
	Fn15026(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn15027(m, 8988994, 5414, 8624647)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	q = 0
	Fn13998(m, l0, 80, 524294, q, q)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = b
	goto b
}
func Fn13715(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, e, B, C, p, q, r, D, i, j, s, t, k, l, n, b int32
	var u, f, v, E, F, d, w, G, x, H, g, I, J, y, h, K int32
	var L, N, O, c, z, A, P int32
	o = 23323700
	e = *(*int32)(unsafe.Add(a, uint32(l1)+1784))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(e)+18)))
	switch B&3 - 1 {
	case 0:
		t = o
		goto c
	case 1:
		goto f
	case 2:
		k = o
		l = 2
		goto b
	default:
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if C != 1 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if p == 0 {
		goto d
	}
	i = e + 48
	j = p
e:
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if s != 0 {
		k = j
		l = s
		goto b
	}
	A = 11
g:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = P | A
	return
b:
	n = k
	b = 11
	u = 0
h:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(f)+960))
	if v == 0 {
		c = b
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)+968))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	d = E
	w = v
i:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(d+8))))
	if F != G {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(d+36)))
	if H == 0 {
		c = b
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+24)))
	I = *(*int32)(unsafe.Add(a, uint32(f)+992))
	if uint32(g) < uint32(I+9) {
		goto k
	}
	y = 0
l:
	h = y
m:
	if h == 0 {
		c = b
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if K&b == 0 {
		c = b
		goto a
	}
	L = Fn13708(m, l1, 327694, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto n
	}
	if L == 0 {
		c = b
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = b & (O ^ -1)
a:
	z = u + 1
	if z != l {
		n = n + 2
		b = c
		u = z
		goto h
	}
	A = c
	goto g
c:
	k = t
	l = 1
	goto b
f:
	t = 23323702
	goto c
d:
	q = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if q == 0 {
		r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		D = *(*int32)(unsafe.Add(a, uint32(r)+972))
		i = r + 964
		j = D
		goto e
	}
	i = e + 40
	j = q
	goto e
j:
	x = w - 1
	if x != 0 {
		d = d + 60
		w = x
		goto i
	}
	c = b
	goto a
k:
	if !(9 <= uint32(g)) {
		y = g<<3 + 23314704
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)+220))
	h = J + g<<3 - 72
	goto m
n:
	return
}
func Fn13810(m *base.Module, l0 int32) {
	a := m.M
	var l, n, o, p, q, r, s, t, u, v, d, b, f, g, w, x int32
	var y, h, z, A, B, C, D, E, c, F, i, G, H, I, J, K int32
	var L, N, O, e, j, P, Q, k, R int32
	_, _ = n, s
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	n = Fn14297(m, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn14323(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	s = Fn14297(m, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+992))
	Fn15908(m, u, 8980751, 28)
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
	Fn15126(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+2480))
	Fn15554(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+2488))
	Fn15083(m, D)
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
	Fn15908(m, I, 8980751, 1413)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+2600))
	Fn15908(m, K, 8980751, 1414)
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
	Fn15908(m, P, 8980751, 37)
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
	Fn15908(m, l0, 8980751, 1420)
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
	Fn15908(m, x, 8980751, 136)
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
	Fn15908(m, c, 8988528, 61)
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
	Fn15911(m, l0+2520, 64)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, r, s, t, u, l, v, b, w, x, y, z, e, A, c, f int32
	var B, n, C, D, g, h, o, E, i, p, F, G, H, I, J, K int32
	var j, L, N, k, O, d int32
	q = Fn13717(m, l0)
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
	l = Fn13848(m, l0, l1)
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
	f = Fn15905(m, c, 8976935, 397)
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
	F = Fn15949(m, l1, 35, 2)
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
	J = Fn15952(m, l1, I, i, 2)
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
	Fn15026(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn15027(m, 8976935, j, 8484872)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	k = 0
	Fn13998(m, l0, 80, 786691, k, k)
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
func Fn13930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn15026(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn15027(m, 8976935, 2384, 8996811)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = 0
	Fn13998(m, l0, 47, 110, n, n)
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
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15027(m, 8976935, 2347, 8996811)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	Fn13998(m, l0, 50, 174, g, g)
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
	Fn15026(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15027(m, 8976935, 2365, 8996811)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = 0
	Fn13998(m, l0, 47, 174, k, k)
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
	Fn15026(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn15027(m, 8976935, 2373, 8996811)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = 0
	Fn13998(m, l0, 50, 110, l, l)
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
func Fn13937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, p, q, f, r, g, h, e, i, j, b, s, t, k, u, l int32
	var v, w, n, c, x, y, z, o, A int32
	var B int64
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 2048 {
		goto b
	}
	if 2 <= uint32(d) {
		goto c
	}
d:
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15027(m, 8976935, 2801, 8745304)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = 0
	Fn13998(m, l0, 50, 159, k, k)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return 0
b:
	if d == 8 {
		g = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(l0)+2500)) = g
		B = *(*int64)(unsafe.Add(a, uint32(g)))
		*(*int64)(unsafe.Add(a, uint32(l0)+2504)) = B
		return 1
	}
	Fn15026(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn15027(m, 8976935, 2791, 8745304)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	Fn13998(m, l0, 50, 159, f, f)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return 0
	}
a:
	return 0
e:
	l = e + 2
	*(*int32)(unsafe.Add(a, uint32(l1))) = l + b
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h - b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+2452))
	Fn15908(m, v, 8976935, 2806)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2452)) = 0
	n = b + 2
	c = Fn15905(m, n, 8976935, 2808)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(i)
	if b != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+2456)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+2452)) = c
	return 1
c:
	h = d - 2
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	b = i<<8 | j
	if uint32(b) <= uint32(h) {
		goto e
	}
	goto d
f:
	Fn15026(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15027(m, 8976935, 2810, 8745304)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	o = 0
	Fn13998(m, l0, 80, 786691, o, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 0
g:
	base.MemoryCopy(m, c+2, l, b)
	goto h
}
func Fn14062(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, E, F, p, q, G, i, r, s, d, f, j, e, k, t, u int32
	var H, v, I, w, x, J, y, z, b, g, h, A, K, c, B, L int32
	var N, O, P, C, D, l, n int32
	o = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	if E != 0 {
		goto h
	}
i:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q == 65536 {
		goto j
	}
	if q != 131071 {
		goto k
	}
	i = 23328560
l:
	r = 191
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if s == 0 {
		n = r
		goto c
	}
	d = o
	f = i + 12
	j = 1
	e = o
	k = s
m:
	t = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if t == 0 {
		goto n
	}
	u = m.T0[t].(func(*base.Module) int32)(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	v = Fn14038(m, l0, u)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	w = 0
	if base.B2i32(e == w)&j == w {
		goto o
	}
	if v == 0 {
		x = k
		goto d
	}
	b = d
	g = 1
	h = k
b:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if A != 0 {
		d = b
		f = f + 12
		j = g
		e = h
		k = A
		goto m
	}
	if b == 0 {
		n = r
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = b
	B = K
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	L = *(*int32)(unsafe.Add(a, uint32(B)+116))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L)+40)))
	if N&8 != 0 {
		goto q
	}
	C = 771
	if C <= c {
		goto r
	}
	D = c
s:
	l = D
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+2036)) = l
f:
	n = 0
c:
	return n
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if F != 0 {
		goto f
	}
	goto i
j:
	i = 23328496
	goto l
k:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = G
	B = p
	goto p
n:
	b = d
	g = 1
	h = 0
	goto b
a:
	return 0
g:
	b = y
	g = 0
	h = z
	goto b
d:
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	y = J
	z = x
	goto g
t:
	if j == 0 {
		y = d
		z = e
		goto g
	}
	x = e
	goto d
o:
	if v == 0 {
		goto t
	}
	b = d
	g = 1
	h = e
	goto b
q:
	if c != 256 {
		l = c
		goto e
	}
	O = Fn13775(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		l = 256
		goto e
	}
	goto f
r:
	D = C
	goto s
}
func Fn14196(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, t, d, h, u, i, v, f, j, w, x, k, l, n, b, g int32
	var o, y, p, z, q, A, B, C, r, c, D, E, F, G, e, H int32
	s = m.G0
	m.G0 = s - 32
	t = m.G0
	if t < 0 {
		goto h
	}
	if l1 != 0 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if j == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	b = f + 4
	g = j
	o = w
j:
	switch o + 4 {
	case 0:
		goto k
	default:
		r = b
		c = g
	case 5:
		goto l
	case 9:
		e = b
		goto d
	case 10:
		goto m
	}
n:
	if c == 0 {
		goto e
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if D&16 == 0 {
		goto o
	}
f:
	if l2 != 0 {
		goto e
	}
	Fn15908(m, c, 8989020, 369)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
e:
	e = r
d:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
a:
	H = m.G0
	m.G0 = H + 32
	return
h:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	q = 0
	Fn14196(m, b, q, q)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn15908(m, B, 8986391, 204)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	e = b
	goto d
g:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(p))) = z
	goto a
c:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if x == 5 {
		goto p
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l == 1 {
		p = l0
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 0 {
		goto a
	}
	b = l0
	g = n
	o = l
	goto j
i:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if l2 != 0 {
		goto q
	}
	if d == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if i == 0 {
		goto c
	}
	m.T0[i].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto a
q:
	if d == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if h == 0 {
		goto c
	}
	m.T0[h].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		goto a
	}
b:
	return
p:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == 0 {
		goto a
	}
	r = l0
	c = k
	goto n
l:
	if l1 != 0 {
		p = b
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	goto a
m:
	Fn14113(m, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	e = b
	goto d
o:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn15908(m, E, 8989020, 367)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto f
	goto f
}
func Fn14261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var l, n, e, f int64
	var t, b, d, o, g, u, p, v, w, q, x, h, y, z, i, A int32
	var B, C, j, D, k, r, E, F, s, G, c int32
	l = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o == d {
		goto f
	}
	p = o
g:
	if l2 == 0 {
		f = l
		goto c
	}
	v = Fn14106(m, b+16, b+12, b+28, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l5)+20))
	h = x & 2
	if h != 0 {
		goto d
	}
	if q == 0 {
		goto d
	}
	Fn15026(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15027(m, 8989783, 196, 8734162)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 13, 226, i, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = i
b:
	m.G0 = b + 32
	return c
f:
	g = Fn15906(m, 8, 8989783, 31)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	if g == 0 {
		c = d
		goto b
	}
	p = g
	goto g
a:
	return 0
c:
	*(*uint32)(unsafe.Add(a, uint32(p))) = uint32(f)
	c = 1
	goto b
h:
	c = d
	goto b
d:
	if q != 0 {
		goto i
	}
	k = 0
	e = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if base.B2i32(h != k)&base.B2i32(2147483647 < uint64(e)) == k {
		goto j
	}
e:
	Fn15026(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn15027(m, 8989783, 208, 8734162)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	s = 0
	Fn15028(m, 13, 223, s, s)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = k
	goto b
k:
	f = 0 - n
	goto c
i:
	n = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if uint64(n) < 2147483649 {
		goto k
	}
	Fn15026(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15027(m, 8989783, 201, 8734162)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 13, 224, j, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = j
	goto b
j:
	r = 0
	if base.B2i32(h == r)&base.B2i32(4294967295 < uint64(e)) == r {
		f = e
		goto c
	}
	goto e
	goto e
}
func Fn14375(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, B, C, D, E, e, F, G, H, j, k, b, c, p, q, I int32
	var g, l, J, K, L, N, h, r, s, O, P, Q, R, d, f, t int32
	var u, S, T, U, V, i, v, w, W, X, n, x, y, z, A, Y int32
	o = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if B == o {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = Fn15905(m, E<<3|2, 8976163, 23)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	if e == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if G != 0 {
		goto e
	}
	j = e
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 < k {
		goto g
	}
	A = j
h:
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(Y)
	return e
b:
	C = Fn15919(m, 9213763, 8976163, 22)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		return C
	}
c:
	return 0
d:
	return 0
e:
	H = 45
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(H)
	j = e + 1
	goto f
g:
	b = j
	c = k<<2 - 4
	p = k + 1
	q = o
i:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(I+c)))
	l = int32(uint32(g) >> 24)
	if q|l != 0 {
		goto j
	}
	if uint32(g) < 65536 {
		d = b
		f = g
		t = 0
		goto k
	}
	h = b
	r = g
l:
	s = int32(uint32(r)>>16) & 255
	O = int32(*(*uint8)(unsafe.Add(a, uint32(s&15)+uint32(_consts[100]))))
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(O)
	P = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s)>>4))+uint32(_consts[100]))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(P)
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = *(*int32)(unsafe.Add(a, uint32(Q+c)))
	d = 2 + h
	f = R
	t = 1
k:
	if t|f&65280 != 0 {
		goto m
	}
	if f&255 != 0 {
		i = d
		v = f
		goto a
	}
	n = d
	x = 0
n:
	y = 1
	z = p - y
	if uint32(y) < uint32(z) {
		b = n
		c = c - 4
		p = z
		q = x
		goto i
	}
	A = n
	goto h
a:
	w = v & 255
	W = int32(*(*uint8)(unsafe.Add(a, uint32(w&15)+uint32(_consts[100]))))
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(W)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w)>>4))+uint32(_consts[100]))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(X)
	n = 2 + i
	x = 1
	goto n
j:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l&15)+uint32(_consts[100]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(J)
	K = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>4))+uint32(_consts[100]))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(K)
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(L+c)))
	h = 2 + b
	r = N
	goto l
m:
	u = int32(uint32(f)>>8) & 255
	S = int32(*(*uint8)(unsafe.Add(a, uint32(u&15)+uint32(_consts[100]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(S)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u)>>4))+uint32(_consts[100]))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(T)
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int32)(unsafe.Add(a, uint32(U+c)))
	i = 2 + d
	v = V
	goto a
}
func Fn14592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, b, A, B, aH, l, aI, C, aJ, D, aK, E, aL, n, aM, F int32
	var aN, G, aO, g, c, aP, h, H, i, I, J, u, K, L, N, O int32
	var aQ, aR, P, Q, aS, aT, R, aU, aV, d, f, S, T, v, U, V int32
	var W, X, aW, aX, Y, Z, aY, aZ, aa, a0, a1, e, ab, p, o int32
	var ac, a2, a3, j, a4, ad, a5, a6, k, a7, w, q, ae, af, ag, ah int64
	var ai, x, aj, ak, al, am, an, r, ao, ap, aq, y, s, ar, as, at int64
	var au, av, z, aw, ax, ay, az, aA, t, aB, aC, aD, a8, a9, aE, aF int64
	var ba int64
	_, _ = aI, aM
	aG = m.G0
	b = aG - 112
	m.G0 = b
	if l2 == 0 {
		goto i
	}
	aK = Fn14589(m, b+56, l2)
	a = m.M
	if aK != 0 {
		goto e
	}
	o = 0
c:
	m.G0 = b + 112
	return o
e:
	if l3 == 0 {
		goto j
	}
	aO = Fn14589(m, b+8, l3)
	a = m.M
	if aO != 0 {
		goto f
	}
	o = 0
	goto c
i:
	A = 8
	B = b + A
	aH = m.G0
	l = aH - 16
	m.G0 = l
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	ac = 1000000000
	aI = Fn27780(m, 0, ac, l+A)
	a = m.M
	a2 = *(*int64)(unsafe.Add(a, uint32(l)+8))
	a3 = base.I64_div_u_s(a2, ac)
	if B != 0 {
		goto k
	}
l:
	m.G0 = l + 16
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	C = b + 56
	a4 = *(*int64)(unsafe.Add(a, uint32(b+8)))
	aJ = Fn14581(m, a4, C)
	a = m.M
	if aJ != 0 {
		goto m
	}
	D = 0
n:
	if D != 0 {
		goto e
	}
	o = 0
	goto c
k:
	*(*int64)(unsafe.Add(a, uint32(B))) = a3
	goto l
m:
	D = C
	goto n
f:
	g = b + 56
	c = 0
	aP = m.G0
	h = aP - 16
	m.G0 = h
	H = 8
	i = b + H
	I = *(*int32)(unsafe.Add(a, uint32(i)+20))
	w = base.I64_extend_i32_s(I) + 1900
	if 9999 < uint64(w) {
		d = c
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if J <= 0 {
		d = c
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)+16))
	q = base.I64_extend_i32_s(u) + 1
	if 12 < uint64(q) {
		d = c
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	L = *(*int32)(unsafe.Add(a, uint32(i)+4))
	N = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ae = int64(1) << (uint(q) % 64)
	if ae&5546 != 0 {
		x = 31
		goto g
	}
	if ae&2640 == 0 {
		goto o
	}
	x = 30
g:
	aj = base.I64_extend_i32_s(J)
	if uint64(x) < uint64(aj) {
		d = c
		goto a
	}
	if 59 < K {
		d = c
		goto a
	}
	if 59 < L {
		d = c
		goto a
	}
	if 23 < N {
		d = c
		goto a
	}
	ak = base.I64_extend_i32_s(K)
	al = base.I64_extend_i32_s(L)
	am = base.I64_extend_i32_s(N)
	if ak|(al|am) < 0 {
		d = c
		goto a
	}
	P = 1
	if P < u {
		goto p
	}
	an = 9
q:
	Q = 2
	aS = base.I32_div_u_s((base.I32_wrap_i64(an+q)*153+Q)&65535, int32(5))
	r = w - base.I64_extend_i32_u(base.B2i32(u < Q))
	if r < 0 {
		goto r
	}
	ao = r
s:
	aT = base.I32_div_s(base.I32_extend16_s(base.I32_wrap_i64(ao)), int32(400))
	ap = base.I64_extend16_s(base.I64_extend_i32_u(aT))
	aq = ap*-400 + r
	R = base.I32_extend16_s(base.I32_wrap_i64(aq))
	aU = base.I32_div_s(R, int32(4))
	aV = base.I32_div_s(R, int32(-100))
	*(*int64)(unsafe.Add(a, uint32(h+H))) = am*3600 + al*60 + ak + (aj+base.I64_extend_i32_u(aS)+ap*146097+aq*365+base.I64_extend16_s(base.I64_extend_i32_u(aU))+base.I64_extend16_s(base.I64_extend_i32_u(aV)))*86400 - 62162121600
	d = P
a:
	if d == 0 {
		p = c
		goto d
	}
	f = 0
	S = *(*int32)(unsafe.Add(a, uint32(g)+20))
	y = base.I64_extend_i32_s(S) + 1900
	if 9999 < uint64(y) {
		e = f
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if T <= 0 {
		e = f
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+16))
	s = base.I64_extend_i32_s(v) + 1
	if 12 < uint64(s) {
		e = f
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	V = *(*int32)(unsafe.Add(a, uint32(g)+4))
	W = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ar = int64(1) << (uint(s) % 64)
	if ar&5546 != 0 {
		z = 31
		goto h
	}
	if ar&2640 == 0 {
		goto t
	}
	z = 30
h:
	aw = base.I64_extend_i32_s(T)
	if uint64(z) < uint64(aw) {
		e = f
		goto b
	}
	if 59 < U {
		e = f
		goto b
	}
	if 59 < V {
		e = f
		goto b
	}
	if 23 < W {
		e = f
		goto b
	}
	ax = base.I64_extend_i32_s(U)
	ay = base.I64_extend_i32_s(V)
	az = base.I64_extend_i32_s(W)
	if ax|(ay|az) < 0 {
		e = f
		goto b
	}
	Y = 1
	if Y < v {
		goto u
	}
	aA = 9
v:
	Z = 2
	aY = base.I32_div_u_s((base.I32_wrap_i64(aA+s)*153+Z)&65535, int32(5))
	t = y - base.I64_extend_i32_u(base.B2i32(v < Z))
	if t < 0 {
		goto w
	}
	aB = t
x:
	aZ = base.I32_div_s(base.I32_extend16_s(base.I32_wrap_i64(aB)), int32(400))
	aC = base.I64_extend16_s(base.I64_extend_i32_u(aZ))
	aD = aC*-400 + t
	aa = base.I32_extend16_s(base.I32_wrap_i64(aD))
	a0 = base.I32_div_s(aa, int32(4))
	a1 = base.I32_div_s(aa, int32(-100))
	*(*int64)(unsafe.Add(a, uint32(h))) = az*3600 + ay*60 + ax + (aw+base.I64_extend_i32_u(aY)+aC*146097+aD*365+base.I64_extend16_s(base.I64_extend_i32_u(a0))+base.I64_extend16_s(base.I64_extend_i32_u(a1)))*86400 - 62162121600
	e = Y
b:
	if e == 0 {
		p = c
		goto d
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	a9 = *(*int64)(unsafe.Add(a, uint32(h)))
	aE = a8 - a9
	aF = base.I64_div_s(aE, int64(86400))
	if l1 != 0 {
		goto y
	}
z:
	ab = 1
	if l0 == 0 {
		p = ab
		goto d
	}
	*(*uint32)(unsafe.Add(a, uint32(l0))) = uint32(aF)
	p = ab
d:
	m.G0 = h + 16
	o = p
	goto c
j:
	E = b + 104
	aL = m.G0
	n = aL - 16
	m.G0 = n
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	ad = 1000000000
	aM = Fn27780(m, 0, ad, n+8)
	a = m.M
	a5 = *(*int64)(unsafe.Add(a, uint32(n)+8))
	a6 = base.I64_div_u_s(a5, ad)
	if E != 0 {
		goto A
	}
B:
	m.G0 = n + 16
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	F = b + 8
	a7 = *(*int64)(unsafe.Add(a, uint32(b+104)))
	aN = Fn14581(m, a7, F)
	a = m.M
	if aN != 0 {
		goto C
	}
	G = 0
D:
	if G != 0 {
		goto f
	}
	o = 0
	goto c
A:
	*(*int64)(unsafe.Add(a, uint32(E))) = a6
	goto B
C:
	G = F
	goto D
o:
	if q != 2 {
		d = c
		goto a
	}
	af = 28
	O = base.I32_wrap_i64(w) & 65535
	aQ = base.I32_rem_u_s(O, int32(100))
	if aQ != 0 {
		goto E
	}
	ag = af
F:
	if I&3 != 0 {
		goto G
	}
	ah = ag
H:
	aR = base.I32_rem_u_s(O, int32(400))
	if aR != 0 {
		goto I
	}
	ai = 29
J:
	x = ai
	goto g
E:
	ag = 29
	goto F
G:
	ah = af
	goto H
I:
	ai = ah
	goto J
p:
	an = 65533
	goto q
r:
	ao = r + 65137
	goto s
t:
	if s != 2 {
		e = f
		goto b
	}
	as = 28
	X = base.I32_wrap_i64(y) & 65535
	aW = base.I32_rem_u_s(X, int32(100))
	if aW != 0 {
		goto K
	}
	at = as
L:
	if S&3 != 0 {
		goto M
	}
	au = at
N:
	aX = base.I32_rem_u_s(X, int32(400))
	if aX != 0 {
		goto O
	}
	av = 29
P:
	z = av
	goto h
K:
	at = 29
	goto L
M:
	au = as
	goto N
O:
	av = au
	goto P
u:
	aA = 65533
	goto v
w:
	aB = t + 65137
	goto x
y:
	ba = aE - aF*86400
	*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(ba)
	goto z
}
func Fn14617(m *base.Module, l0 int32) {
	a := m.M
	var H, b, q, I, r, d, n, h, J, K, L, i, s, N, t, u int32
	var O, v, w, P, x, e, o, j, Q, R, S, k, T, y, z, U int32
	var A, V, B, W, C, f, p, l, X, Y, Z, g, aa, ab, ac, D int32
	var E, ad, F, G, ae, af, ag, c int32
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 3 < H {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	r = I
i:
	if 0 < r {
		goto j
	}
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if w == 0 {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	x = P
m:
	if x <= 0 {
		goto c
	}
	e = 0
n:
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = 0
	if o == j {
		k = j
		goto d
	}
	if e < 0 {
		k = j
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if Q <= e {
		k = j
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R+e<<2)))
	k = S
d:
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if T != 1 {
		goto o
	}
	c = 4
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
b:
	return
c:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 2 < V {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if B == 0 {
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(B)))
	C = W
q:
	if 0 < C {
		goto r
	}
s:
	G = 2
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ae != 0 {
		c = G
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if af != 0 {
		c = G
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ag == 2 {
		goto b
	}
	c = 0
	goto a
h:
	r = -1
	goto i
j:
	d = 0
t:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	h = 0
	if n == h {
		i = h
		goto e
	}
	if d < 0 {
		i = h
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if J <= d {
		i = h
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(n)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K+d<<2)))
	i = L
e:
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	switch s - 3 {
	case 0:
		goto u
	case 1:
		c = s
		goto a
	default:
	}
g:
	t = d + 1
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	v = O
w:
	if t < v {
		d = t
		goto t
	}
	goto k
u:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 2 < N {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
	goto g
v:
	v = -1
	goto w
l:
	x = -1
	goto m
o:
	y = e + 1
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if z == 0 {
		goto x
	}
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	A = U
y:
	if y < A {
		e = y
		goto n
	}
	goto c
x:
	A = -1
	goto y
z:
	c = 3
	goto a
p:
	C = -1
	goto q
r:
	f = 0
A:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = 0
	if p == l {
		g = l
		goto f
	}
	if f < 0 {
		g = l
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if X <= f {
		g = l
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+f<<2)))
	g = Z
f:
	aa = *(*int32)(unsafe.Add(a, uint32(g)+8))
	switch aa {
	case 0:
		goto B
	default:
	case 3, 4, 5:
		goto z
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
D:
	D = f + 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if E == 0 {
		goto E
	}
	ad = *(*int32)(unsafe.Add(a, uint32(E)))
	F = ad
F:
	if D < F {
		f = D
		goto A
	}
	goto s
B:
	ab = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ac == 0 {
		goto D
	}
	goto C
E:
	F = -1
	goto F
}
func Fn14821(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, r, b, f, o, g, s, t, c, u, v, w, p, x, y, q int32
	var z, A, B, C, D, E, F, h, G, H, I, J, K, d, L, N int32
	var O, P, Q, R, i, S, j, k, l, T, U, n int32
	e = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	f = b + 12
	o = b + 8
	if f == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if o == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(o))) = t
b:
	c = Fn14850(m, l1, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	if c == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch y - 6 {
	case 0:
		goto h
	default:
	case 10:
		goto i
	}
	Fn15026(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn15027(m, 8987195, 805, 8594244)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 16, 142, i, i)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	j = i
c:
	k = j
	l = c
d:
	Fn14824(m, l)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn14853(m, k)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	n = 0
e:
	m.G0 = b + 16
	return n
f:
	*(*int32)(unsafe.Add(a, uint32(f))) = -1
	goto b
a:
	return 0
g:
	Fn15026(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15027(m, 8987195, 777, 8594244)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	p = 0
	Fn15028(m, 16, 524304, p, p)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = 0
	l = e
	goto d
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	J = Fn16144(m, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = Fn14733(m, l1, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if d == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 1
	N = Fn14840(m, c, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		j = d
		goto c
	}
	Fn14853(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	n = c
	goto e
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	z = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	B = Fn14801(m, b+4, b, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto k
	}
	Fn15026(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn15027(m, 8987195, 787, 8594244)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 16, 142, h, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = h
	l = H
	goto d
k:
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = D
	goto e
j:
	j = 0
	goto c
}
func Fn14879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var t, b, e, u, c, j, v, k, w, x, f, y, z, A, l, g int32
	var B, C, h, n, o, p, q, r, D, E, F, G, s, H, I, J int32
	var i, K, d int32
	t = m.G0
	b = t - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e != u {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if j == 0 {
		goto e
	}
	if c != j {
		goto c
	}
e:
	if l3 == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)))
	if e != v {
		goto c
	}
	if c == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if k == 0 {
		goto b
	}
	if c == k {
		goto b
	}
c:
	Fn15026(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15027(m, 8988868, 1154, 8702883)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 16, 101, f, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = f
d:
	m.G0 = b + 16
	return d
b:
	if l2|l4 == 0 {
		goto f
	}
	l = 0
	if l5 == l {
		goto g
	}
	h = l5
	n = l
	o = e
h:
	p = 0
	q = base.B2i32(l3 != p) & base.B2i32(l4 != p)
	r = *(*int32)(unsafe.Add(a, uint32(o)+116))
	if r != 0 {
		goto i
	}
	F = Fn14889(m, l0, l1, l2, q, b+12, b+8, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	s = F
j:
	Fn14383(m, n)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		d = s
		goto d
	}
a:
	return 0
f:
	z = Fn14871(m, l0, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = z
	goto d
k:
	Fn15026(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn15027(m, 8988868, 1166, 8702883)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 16, 786691, i, i)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = i
	goto d
g:
	g = Fn14382(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if g == 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = g
	n = g
	o = C
	goto h
i:
	D = m.T0[r].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, q, b+12, b+8, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	s = D
	goto j
}
func Fn15070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	H = Fn14304(m, c, l1, l2, l3)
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
	F = Fn15097(m, E, b)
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
	e = Fn15089(m, b, l3)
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
	y = Fn14304(m, c, l1, l2, l3)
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
	v = Fn14304(m, c, 2, l2, l3)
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
	g = Fn15089(m, b, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if g <= 0 {
		d = g
		goto b
	}
	q = Fn14304(m, c, 1, l2, l3)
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
func Fn15231(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, bC, d, g, h, E, F, G, bD, ap, bE, H, q, aq, ar, as int32
	var I, at, au, J, K, av, aw, L, N, ax, O, P, ay, Q, R, az int32
	var aA, aB, aC, aD, aE, aF, aG, bF, S, aH, aI, T, aJ, U, V, aK int32
	var W, X, aL, Y, Z, aM, aN, aa, bG, bH, aO, bI, aP, e, i, ab int32
	var bJ, b, aQ, aR, r, s, bK, bL, j, k, c, ac, aS, ad, aT, l int32
	var n, aU, aV, ae, aW, aX, af, aY, aZ, a0, a1, a2, t, bM, a3, ag int32
	var a4, ah, a5, ai, a6, a7, a8, a9, ba, u, bb, bN, v, bc, bd, aj int32
	var ak, w, be, bf, bO, x, bg, bh, bP, y, bi, bj, bk, bl, o, bm int32
	var bQ, z, bn, al, am, A, bo, bp, bR, B, bq, br, bS, C, bs, bt int32
	var bu, f, bv, bT, bU, bV, D, bw, bW, bX, bx, bY, bZ, an, b0, b1 int32
	var by, b2, b3, ao, b4, b5, bz, b6, b7, bA, bB int32
	p = 0
	bC = m.G0
	d = bC - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	g = d + 12
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == p {
		goto g
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, uint32(h)+4))
	G = F - 1
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if bD&4 != 0 {
		goto h
	}
	if F == 0 {
		goto i
	}
	bF = *(*int32)(unsafe.Add(a, uint32(h)))
	S = *(*int32)(unsafe.Add(a, uint32(bF+G<<2)))
	aH = 0
	aI = 16
	T = int32(uint32(S) >> (uint(aI) % 32))
	if T != 0 {
		goto j
	}
	aJ = aH
k:
	if T != 0 {
		goto l
	}
	U = S
m:
	V = int32(uint32(U) >> 8)
	if V != 0 {
		goto n
	}
	aK = 0
o:
	if V != 0 {
		goto p
	}
	W = U
q:
	X = int32(uint32(W) >> 4)
	if X != 0 {
		goto r
	}
	aL = 0
s:
	if X != 0 {
		goto t
	}
	Y = W
u:
	Z = int32(uint32(Y) >> 2)
	if Z != 0 {
		goto v
	}
	aM = 0
w:
	if Z != 0 {
		goto x
	}
	aN = Y
y:
	aa = G<<5 | base.B2i32(S != aH) | aJ | aK | aL | aM + base.B2i32(1 < uint32(aN))
d:
	if 32769 <= aa {
		goto z
	}
	aP = l0 + 8
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(aP)))
	ab = 0
	bJ = m.G0
	b = bJ - 16
	if e != 0 {
		goto A
	}
	aQ = ab
B:
	if aQ == 0 {
		goto C
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if bK&4 == 0 {
		goto D
	}
E:
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	k = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if j < k {
		goto F
	}
	c = k
G:
	if c <= 0 {
		u = ab
		goto H
	}
	ac = s
	aS = ab
	ad = r
	aT = c
I:
	l = *(*int32)(unsafe.Add(a, uint32(ac)))
	n = *(*int32)(unsafe.Add(a, uint32(ad)))
	aU = l ^ n
	aV = 31
	ae = (l - n ^ n | aU ^ l) >> (uint(aV) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae
	aW = -1
	aX = ae ^ aW
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX
	af = (n ^ (l ^ (n - l) | aU)) >> (uint(aV) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af
	aY = af ^ aW
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aY
	aZ = 1
	a0 = aY&(ae|aS&aX) | af&aZ
	a1 = 4
	a2 = aT - aZ
	if a2 != 0 {
		ac = ac + a1
		aS = a0
		ad = ad + a1
		aT = a2
		goto I
	}
	u = a0
H:
	if j <= k {
		o = u
		goto f
	}
	bb = j - c
	if bb&1 != 0 {
		goto J
	}
	aj = u
	ak = c
K:
	if bb == 1 {
		o = aj
		goto f
	}
	w = s + ak<<2
	be = j - ak
	bf = aj
L:
	bO = *(*int32)(unsafe.Add(a, uint32(w)))
	if bO != 0 {
		goto M
	}
	x = -1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	bg = -1
	bh = x ^ bg
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bh
	bP = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if bP != 0 {
		goto O
	}
	y = bg
P:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	bi = y ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bi
	bj = 1
	bk = bi&bj | y&(bh&bj|bf&x)
	bl = be - 2
	if bl != 0 {
		w = w + 8
		be = bl
		bf = bk
		goto L
	}
	o = bk
f:
	if k <= j {
		f = o
		goto b
	}
	bm = k - c
	if bm&1 != 0 {
		goto Q
	}
	al = o
	am = c
R:
	if bm == 1 {
		f = al
		goto b
	}
	A = r + am<<2
	bo = k - am
	bp = al
S:
	bR = *(*int32)(unsafe.Add(a, uint32(A)))
	if bR != 0 {
		goto T
	}
	B = -1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	bq = -1
	br = B ^ bq
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = br
	bS = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if bS != 0 {
		goto V
	}
	C = bq
W:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	bs = C ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bs
	bt = bs | C&(br|bp&B)
	bu = bo - 2
	if bu != 0 {
		A = A + 8
		bo = bu
		bp = bt
		goto S
	}
	f = bt
b:
	bv = f
X:
	if 0 <= bv {
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bT | 36
	D = 1
c:
	if D != 0 {
		goto Y
	}
	bB = p
Z:
	m.G0 = d + 16
	return bB
g:
	*(*int32)(unsafe.Add(a, uint32(g))) = 4
	D = 1
	goto c
h:
	ap = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 0 < ap {
		goto aa
	}
	aF = E
ab:
	if F != 0 {
		goto ac
	}
	aG = 0
ad:
	aa = aG
	goto d
aa:
	bE = *(*int32)(unsafe.Add(a, uint32(h)))
	H = bE
	q = G
	aq = E
	ar = ap
	as = E
ae:
	if q != 0 {
		goto af
	}
	I = -1
ag:
	at = 0
	au = 16
	J = *(*int32)(unsafe.Add(a, uint32(H)))
	K = int32(uint32(J) >> (uint(au) % 32))
	if K != 0 {
		goto ah
	}
	av = at
ai:
	aw = 0
	if K != 0 {
		goto aj
	}
	L = J
ak:
	N = int32(uint32(L) >> 8)
	if N != 0 {
		goto al
	}
	ax = aw
am:
	if N != 0 {
		goto an
	}
	O = L
ao:
	P = int32(uint32(O) >> 4)
	if P != 0 {
		goto ap
	}
	ay = 0
aq:
	if P != 0 {
		goto ar
	}
	Q = O
as:
	R = int32(uint32(Q) >> 2)
	if R != 0 {
		goto at
	}
	az = 0
au:
	if R != 0 {
		goto av
	}
	aA = Q
aw:
	if q != 0 {
		goto ax
	}
	aB = av | base.B2i32(J != aw) | ax | ay | az + base.B2i32(1 < uint32(aA))
ay:
	aC = (I^-1)&32 + aq + aB
	aD = 1
	aE = ar - aD
	if aE != 0 {
		H = H + 4
		q = q - aD
		aq = aC
		ar = aE
		as = I
		goto ae
	}
	aF = aC
	goto ab
af:
	I = as
	goto ag
ah:
	av = au
	goto ai
aj:
	L = K
	goto ak
al:
	ax = 8
	goto am
an:
	O = N
	goto ao
ap:
	ay = 4
	goto aq
ar:
	Q = P
	goto as
at:
	az = 2
	goto au
av:
	aA = R
	goto aw
ax:
	aB = at
	goto ay
ac:
	aG = aF
	goto ad
i:
	aa = 0
	goto d
j:
	aJ = aI
	goto k
l:
	U = T
	goto m
n:
	aK = 8
	goto o
p:
	W = V
	goto q
r:
	aL = 4
	goto s
t:
	Y = X
	goto u
v:
	aM = 2
	goto w
x:
	aN = Z
	goto y
z:
	Fn15026(m)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	Fn15027(m, 8983188, 277, 8407648)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aO = 0
	Fn15028(m, 5, 103, aO, aO)
	a = m.M
	bI = m.ExcPending
	if bI == 0 {
		*(*int32)(unsafe.Add(a, uint32(g))) = 260
		D = 0
		goto c
	}
a:
	return 0
e:
	bU = Fn15754(m, aP, l1, g)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	D = bU
	goto c
A:
	aQ = i
	goto B
C:
	aR = 0
	bv = base.B2i32(e == aR) - base.B2i32(i == aR)
	goto X
az:
	t = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a3 = t - bM
	if a3 != 0 {
		f = a3
		goto b
	}
	ag = 0
	if t <= ag {
		f = ag
		goto b
	}
	a4 = t<<2 - 4
	ah = a4 + r
	a5 = t + 1
	ai = s + a4
aA:
	a6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	a7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if a6 == a7 {
		goto aB
	}
	if uint32(a7) < uint32(a6) {
		goto aC
	}
	ba = -1
aD:
	f = ba
	goto b
D:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if bL&4 == 0 {
		goto az
	}
	goto E
F:
	c = j
	goto G
aB:
	a8 = 4
	a9 = a5 - 1
	if 2 <= a9 {
		ah = ah - a8
		a5 = a9
		ai = ai - a8
		goto aA
	}
	f = ag
	goto b
aC:
	ba = 1
	goto aD
J:
	bN = *(*int32)(unsafe.Add(a, uint32(s+c<<2)))
	if bN != 0 {
		goto aE
	}
	v = -1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	bc = v ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bc
	bd = 1
	aj = bc&bd | v&u
	ak = c + bd
	goto K
aE:
	v = 0
	goto aF
M:
	x = 0
	goto N
O:
	y = 0
	goto P
Q:
	bQ = *(*int32)(unsafe.Add(a, uint32(r+c<<2)))
	if bQ != 0 {
		goto aG
	}
	z = -1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	bn = z ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bn
	al = bn | z&o
	am = c + 1
	goto R
aG:
	z = 0
	goto aH
T:
	B = 0
	goto U
V:
	C = 0
	goto W
Y:
	bw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bw&1 != 0 {
		goto aI
	}
	an = bw
aJ:
	if an&2 != 0 {
		goto aK
	}
	ao = an
aL:
	if ao&4 != 0 {
		goto aM
	}
	bA = ao
aN:
	bB = base.B2i32(bA == 0)
	goto Z
aI:
	Fn15026(m)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	Fn15027(m, 8983188, 252, 8419079)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bx = 0
	Fn15028(m, 5, 124, bx, bx)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	an = bZ
	goto aJ
aK:
	Fn15026(m)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	Fn15027(m, 8983188, 254, 8419079)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	by = 0
	Fn15028(m, 5, 123, by, by)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ao = b3
	goto aL
aM:
	Fn15026(m)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	Fn15027(m, 8983188, 256, 8419079)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	bz = 0
	Fn15028(m, 5, 122, bz, bz)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bA = b7
	goto aN
}
func Fn15237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, bc, b, af, ag, bd, e, be, l, n, o, bf, ah, bg, p, h int32
	var ai, aj, ak, q, al, am, r, s, an, ao, t, u, ap, v, w, aq int32
	var x, y, ar, as, at, au, av, aw, ax, ay, bh, z, az, aA, A, aB int32
	var B, C, aC, D, E, aD, F, G, aE, aF, i, c, f, H, I, J int32
	var bi, aG, bj, K, j, aH, aI, aJ, L, aK, aL, N, O, aM, aN, P int32
	var Q, aO, R, S, aP, T, U, aQ, aR, aS, aT, aU, aV, aW, aX, bk int32
	var V, aY, aZ, W, a0, X, Y, a1, Z, aa, a2, ab, ac, a3, a4, ad int32
	var a5, bl, bm, a6, bn, ae, bo, bp, a7, bq, k, br, bs, bt, a8, bu int32
	var bv, bw, a9, ba, bx, by, bb, bz, g int32
	d = 0
	bc = m.G0
	b = bc - 16
	m.G0 = b
	af = 8
	Fn15759(m, l0+af, b+af, d, d)
	a = m.M
	ag = b + 12
	if ag != 0 {
		goto h
	}
i:
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e == 0 {
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if be == 0 {
		goto c
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, uint32(e)+4))
	o = n - 1
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if bf&4 != 0 {
		goto j
	}
	if n == 0 {
		goto k
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(bh+o<<2)))
	az = 0
	aA = 16
	A = int32(uint32(z) >> (uint(aA) % 32))
	if A != 0 {
		goto l
	}
	aB = az
m:
	if A != 0 {
		goto n
	}
	B = z
o:
	C = int32(uint32(B) >> 8)
	if C != 0 {
		goto p
	}
	aC = 0
q:
	if C != 0 {
		goto r
	}
	D = B
s:
	E = int32(uint32(D) >> 4)
	if E != 0 {
		goto t
	}
	aD = 0
u:
	if E != 0 {
		goto v
	}
	F = D
w:
	G = int32(uint32(F) >> 2)
	if G != 0 {
		goto x
	}
	aE = 0
y:
	if G != 0 {
		goto z
	}
	aF = F
A:
	i = o<<5 | base.B2i32(z != az) | aB | aC | aD | aE + base.B2i32(1 < uint32(aF))
e:
	c = base.I32_div_s(i+7, int32(8))
	if uint32(i+14) < 15 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = 0
	I = *(*int32)(unsafe.Add(a, uint32(f)+4))
	J = I - 1
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if bi&4 != 0 {
		goto B
	}
	if I == 0 {
		goto C
	}
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	V = *(*int32)(unsafe.Add(a, uint32(bk+J<<2)))
	aY = 0
	aZ = 16
	W = int32(uint32(V) >> (uint(aZ) % 32))
	if W != 0 {
		goto D
	}
	a0 = aY
E:
	if W != 0 {
		goto F
	}
	X = V
G:
	Y = int32(uint32(X) >> 8)
	if Y != 0 {
		goto H
	}
	a1 = 0
I:
	if Y != 0 {
		goto J
	}
	Z = X
K:
	aa = int32(uint32(Z) >> 4)
	if aa != 0 {
		goto L
	}
	a2 = 0
M:
	if aa != 0 {
		goto N
	}
	ab = Z
O:
	ac = int32(uint32(ab) >> 2)
	if ac != 0 {
		goto P
	}
	a3 = 0
Q:
	if ac != 0 {
		goto R
	}
	a4 = ab
S:
	ad = J<<5 | base.B2i32(V != aY) | a0 | a1 | a2 | a3 + base.B2i32(1 < uint32(a4))
f:
	a5 = 14
	if uint32(a5) < uint32(ad+a5) {
		goto T
	}
c:
	Fn15026(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Fn15027(m, 8974406, 431, 8768749)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	a6 = 0
	Fn15028(m, 5, 102, a6, a6)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	g = d
b:
	m.G0 = b + 16
	return g
h:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(ag))) = bd
	goto i
T:
	if l1 == 0 {
		goto d
	}
	if l3 == 0 {
		goto U
	}
	k = Fn15905(m, c, 8974406, 441)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if k == 0 {
		goto V
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c < 0 {
		goto W
	}
	bt = Fn14419(m, bs, k, c, 0, 1)
	a = m.M
	a8 = bt
X:
	if 0 <= a8 {
		ba = k
		goto g
	}
	Fn15908(m, k, 8974406, 453)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
Y:
	Fn15026(m)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	Fn15027(m, 8974406, 454, 8768749)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bb = 0
	Fn15028(m, 5, 106, bb, bb)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	g = d
	goto b
j:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 0 < ah {
		goto Z
	}
	ax = l
aa:
	if n != 0 {
		goto ab
	}
	ay = 0
ac:
	i = ay
	goto e
Z:
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	p = bg
	h = o
	ai = l
	aj = ah
	ak = l
ad:
	if h != 0 {
		goto ae
	}
	q = -1
af:
	al = 0
	am = 16
	r = *(*int32)(unsafe.Add(a, uint32(p)))
	s = int32(uint32(r) >> (uint(am) % 32))
	if s != 0 {
		goto ag
	}
	an = al
ah:
	ao = 0
	if s != 0 {
		goto ai
	}
	t = r
aj:
	u = int32(uint32(t) >> 8)
	if u != 0 {
		goto ak
	}
	ap = ao
al:
	if u != 0 {
		goto am
	}
	v = t
an:
	w = int32(uint32(v) >> 4)
	if w != 0 {
		goto ao
	}
	aq = 0
ap:
	if w != 0 {
		goto aq
	}
	x = v
ar:
	y = int32(uint32(x) >> 2)
	if y != 0 {
		goto as
	}
	ar = 0
at:
	if y != 0 {
		goto au
	}
	as = x
av:
	if h != 0 {
		goto aw
	}
	at = an | base.B2i32(r != ao) | ap | aq | ar + base.B2i32(1 < uint32(as))
ax:
	au = (q^-1)&32 + ai + at
	av = 1
	aw = aj - av
	if aw != 0 {
		p = p + 4
		h = h - av
		ai = au
		aj = aw
		ak = q
		goto ad
	}
	ax = au
	goto aa
ae:
	q = ak
	goto af
ag:
	an = am
	goto ah
ai:
	t = s
	goto aj
ak:
	ap = 8
	goto al
am:
	v = u
	goto an
ao:
	aq = 4
	goto ap
aq:
	x = w
	goto ar
as:
	ar = 2
	goto at
au:
	as = y
	goto av
aw:
	at = al
	goto ax
ab:
	ay = ax
	goto ac
k:
	i = 0
	goto e
l:
	aB = aA
	goto m
n:
	B = A
	goto o
p:
	aC = 8
	goto q
r:
	D = C
	goto s
t:
	aD = 4
	goto u
v:
	F = E
	goto w
x:
	aE = 2
	goto y
z:
	aF = G
	goto A
B:
	aG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 0 < aG {
		goto ay
	}
	aW = H
az:
	if I != 0 {
		goto aA
	}
	aX = 0
aB:
	ad = aX
	goto f
ay:
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	K = bj
	j = J
	aH = H
	aI = aG
	aJ = H
aC:
	if j != 0 {
		goto aD
	}
	L = -1
aE:
	aK = 0
	aL = 16
	N = *(*int32)(unsafe.Add(a, uint32(K)))
	O = int32(uint32(N) >> (uint(aL) % 32))
	if O != 0 {
		goto aF
	}
	aM = aK
aG:
	aN = 0
	if O != 0 {
		goto aH
	}
	P = N
aI:
	Q = int32(uint32(P) >> 8)
	if Q != 0 {
		goto aJ
	}
	aO = aN
aK:
	if Q != 0 {
		goto aL
	}
	R = P
aM:
	S = int32(uint32(R) >> 4)
	if S != 0 {
		goto aN
	}
	aP = 0
aO:
	if S != 0 {
		goto aP
	}
	T = R
aQ:
	U = int32(uint32(T) >> 2)
	if U != 0 {
		goto aR
	}
	aQ = 0
aS:
	if U != 0 {
		goto aT
	}
	aR = T
aU:
	if j != 0 {
		goto aV
	}
	aS = aM | base.B2i32(N != aN) | aO | aP | aQ + base.B2i32(1 < uint32(aR))
aW:
	aT = (L^-1)&32 + aH + aS
	aU = 1
	aV = aI - aU
	if aV != 0 {
		K = K + 4
		j = j - aU
		aH = aT
		aI = aV
		aJ = L
		goto aC
	}
	aW = aT
	goto az
aD:
	L = aJ
	goto aE
aF:
	aM = aL
	goto aG
aH:
	P = O
	goto aI
aJ:
	aO = 8
	goto aK
aL:
	R = Q
	goto aM
aN:
	aP = 4
	goto aO
aP:
	T = S
	goto aQ
aR:
	aQ = 2
	goto aS
aT:
	aR = U
	goto aU
aV:
	aS = aK
	goto aW
aA:
	aX = aW
	goto aB
C:
	ad = 0
	goto f
D:
	a0 = aZ
	goto E
F:
	X = W
	goto G
H:
	a1 = 8
	goto I
J:
	Z = Y
	goto K
L:
	a2 = 4
	goto M
N:
	ab = aa
	goto O
P:
	a3 = 2
	goto Q
R:
	a4 = ac
	goto S
a:
	return 0
d:
	g = c
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ba
	goto d
aX:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c < 0 {
		goto aY
	}
	bw = Fn14419(m, bv, ae, c, 0, 1)
	a = m.M
	a9 = bw
aZ:
	if a9 < 0 {
		goto Y
	}
	ba = ae
	goto g
U:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ae == 0 {
		goto d
	}
	if uint32(c) <= uint32(l2) {
		goto aX
	}
	Fn15026(m)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Fn15027(m, 8974406, 439, 8768749)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	a7 = 0
	Fn15028(m, 5, 129, a7, a7)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	g = d
	goto b
V:
	g = d
	goto b
W:
	a8 = -1
	goto X
aY:
	a9 = -1
	goto aZ
}
func Fn15363(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = Fn14821(m, z, A, B)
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
	Fn15026(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn15027(m, 8990280, 1144, 8411171)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = 0
	Fn15028(m, 16, 786690, q, q)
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
	V = Fn15670(m, l0, 408, U)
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
	I = Fn14845(m, d, H, o, 0)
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
	Fn15026(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn15027(m, 8990280, 1150, 8411171)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	r = 0
	Fn15028(m, 16, 524304, r, r)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = 0
	goto d
n:
	Fn15026(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn15027(m, 8983728, 119, 8866228)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	s = 0
	Fn15028(m, 16, 142, s, s)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn14824(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	g = c
	goto b
}
func Fn15901(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, u, v, b, w, x, l, y, n, e, i, g, z, A, B, c int32
	var o, d, f, j, k, C, h, D, p, E, q, r, F, s, G, H int32
	var I, J, K int32
	t = Fn16111(m, 25699556, 10128)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[101]))
	if v == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[102]))
	if b == 0 {
		goto a
	}
	if l1 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[102])) = 0
g:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	n = y
i:
	if 0 < n {
		goto j
	}
k:
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l1 != 0 {
		goto l
	}
a:
	return
b:
	return
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x == 1 {
		goto g
	}
	goto a
h:
	n = -1
	goto i
j:
	e = 0
m:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	g = 0
	if i == g {
		c = g
		goto c
	}
	if e < 0 {
		c = g
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if z <= e {
		c = g
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A+e<<2)))
	c = B
c:
	if c == 0 {
		goto n
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o == 0 {
		goto o
	}
	f = o
	k = 0
	d = f
	j = k
d:
	if l1 == 0 {
		goto p
	}
q:
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if j != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
s:
	Fn15908(m, d, 8987696, 472)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if h != 0 {
		f = h
		d = f
		goto d
	}
o:
	if l1 == 0 {
		goto e
	}
	Fn15908(m, c, 8987696, 479)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
e:
	q = e + 1
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if r == 0 {
		goto t
	}
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	s = F
u:
	if q < s {
		e = q
		goto m
	}
	goto k
n:
	if l1 != 0 {
		goto a
	}
	return
v:
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if p != 0 {
		f = p
		k = d
		d = f
		j = k
		goto d
	}
	goto e
p:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if C != l0 {
		goto v
	}
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = h
	goto s
t:
	s = -1
	goto u
l:
	Fn16110(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn16515(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	Fn15908(m, b, 8987696, 484)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn16184(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, o, p, i, e, q, r, f, s, b, c, t, u, v, j, w int32
	var x, k, y, l, z, g, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, R, n, S, T, h int32
	if l0 != 0 {
		goto d
	}
	d = 23440220
e:
	if l1 != 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	i = p
	e = 0
g:
	if l2 == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	f = r
i:
	s = m.G0
	b = s - 80
	m.G0 = b
	c = Fn14198(m, 23540352)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn14113(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j == 0 {
		goto j
	}
	l = Fn16134(m, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		goto b
	}
	g = Fn14198(m, 23330376)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 5
	B = Fn17029(m, i, d, b, b+76)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto k
	}
	Fn15026(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn15027(m, 8988484, 86, 8425172)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 39, 102, n, n)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	Fn16162(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	h = 0
c:
	m.G0 = b + 80
	return h
d:
	d = l0
	goto e
f:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	i = o
	e = l1 + 4
	goto g
h:
	f = 0
	goto i
a:
	return 0
j:
	Fn15026(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15027(m, 8988484, 59, 8425172)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 39, 120, k, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
k:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	E = Fn14148(m, c+8, b, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = Fn15099(m, G, H, b, b+76, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	L = Fn14148(m, c+24, b, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto b
	}
	if e == 0 {
		h = c
		goto c
	}
	O = Fn14147(m, c+40, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto b
	}
	h = c
	goto c
}
func Fn16198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	y = Fn16192(m, x, 23471716, i, b, e, b+1024)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		d = g
		goto b
	}
	c = Fn15125(m)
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
	C = Fn15138(m, c, B, b+1024, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto c
	}
	E = Fn15133(m, c, l1, b+1100, l1, h)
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
	k = Fn15136(m, c, j+l1, b+1100)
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
	Fn15126(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn15911(m, b, 1024)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn15911(m, b+1024, 64)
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
	q = Fn16193(m, b, 1024, 0, l4)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		e = q
		goto f
	}
a:
	return 0
g:
	Fn15026(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15027(m, 8988655, 467, 8616414)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 9, 104, f, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = f
	goto b
c:
	Fn15026(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn15027(m, 8988655, 494, 8616414)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 9, 101, l, l)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = g
	goto h
}
func Fn16228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	c = Fn14139(m, 23441788, l3)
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
	z = Fn16238(m, l1, l2, k, l, 1, f, y, b+16, l5, l7, l8)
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
	H = Fn16238(m, l1, l2, k, l, 2, f, p, b, l5, l7, l8)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		q = b
		goto c
	}
	Fn15026(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn15027(m, 8976869, 66, 8419974)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 35, 106, h, h)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn15575(m, c)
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
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15027(m, 8976869, 43, 8419974)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 35, 101, e, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = e
	goto b
f:
	w = Fn14100(m, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = w
	goto g
h:
	Fn15026(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15027(m, 8976869, 57, 8419974)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 35, 107, g, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15575(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = g
	goto b
c:
	Fn15575(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn15127(m, l0, l4, b+16, q, l6)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn15911(m, b+16, 64)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn15911(m, b, 16)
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
func Fn16274(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, p, b, e, q, r, s, t, u, v, h, w, c, x, y, z int32
	var i, A, B, C, D, j, E, k, F, G, H, I, l, J, n, K int32
	var L, N, O, o, P, Q, R, f, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, g int32
	d = 0
	p = m.G0
	b = p - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = Fn16144(m, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = Fn16136(m, s)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = Fn15572(m, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if h == 0 {
		g = d
		goto c
	}
	c = Fn15082(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	B = Fn15176(m, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	j = D
f:
	if e == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	k = E
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	G = Fn15542(m, c, b+12, B, j, k, F, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G <= 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = Fn14188(m, I, b+8, 23544544)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if l < 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n == 0 {
		goto b
	}
	K = Fn15547(m, c, n, l)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K <= 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn15908(m, N, 8977770, 953)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	P = Fn15549(m, c, o, b+4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P <= 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = Fn15905(m, R, 8977770, 957)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	if f == 0 {
		goto b
	}
	T = Fn15549(m, c, f, b+4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T <= 0 {
		goto b
	}
	Fn15083(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn14152(m, W, X, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	g = 1
c:
	m.G0 = b + 16
	return g
a:
	return 0
b:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn15908(m, aa, 8977770, 970)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn15083(m, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	g = d
	goto c
d:
	Fn15026(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15027(m, 8977770, 936, 8677413)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 33, 524294, i, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
e:
	j = 0
	goto f
g:
	k = 0
	goto h
}
func Fn16631(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, g, b, u, v, k, w, x, i, y, d, h, z, A, B, e int32
	var l, n, o, c, p, C, D, E, F, G, H, I, J, j, K, L int32
	var q, N, r, O, s, P, Q, R, S, T, f int32
	t = m.G0
	g = t - 16
	m.G0 = g
	b = Fn14153(m, 3)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
	Fn15026(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15027(m, 8976548, 76, 9096097)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 34, 524301, i, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = i
b:
	m.G0 = g + 16
	return f
f:
	d = 0
g:
	h = 0
	if l2 == h {
		e = h
		goto c
	}
	if d < 0 {
		e = h
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if z <= d {
		e = h
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A+d<<2)))
	e = B
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if n == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = l
	p = n
h:
	C = *(*int32)(unsafe.Add(a, uint32(c+8)))
	D = Fn28015(m, C, o)
	a = m.M
	if D != 0 {
		goto i
	}
j:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = Fn14174(m, b, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto k
	}
	Fn15026(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn15027(m, 8976548, 85, 9096097)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 34, 524301, j, j)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn14151(m, b)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		f = j
		goto b
	}
a:
	return 0
e:
	if l2 == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = v
m:
	if 0 < k {
		goto f
	}
	f = b
	goto b
l:
	k = -1
	goto m
d:
	Fn15026(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn15027(m, 8976548, 93, 9096097)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	Fn15028(m, 34, 111, 8580673, g)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn14151(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = 0
	goto b
n:
	f = b
	goto b
k:
	N = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if N == 0 {
		goto d
	}
	r = d + 1
	if l2 == 0 {
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = O
p:
	if r < s {
		d = r
		goto g
	}
	goto n
q:
	q = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if q != 0 {
		c = c + 12
		p = q
		goto h
	}
	goto d
i:
	E = Fn28015(m, p, o)
	a = m.M
	if E != 0 {
		goto q
	}
	goto j
o:
	s = -1
	goto p
}
func Fn16983(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, i, l, I, j, J, s, K, k, L, N, t, c, d, O, n int32
	var P, Q, R, p, S, T, U, u, v, V, w, W, X, Y, Z, e int32
	var x, aa, ab, ac, y, ad, ae, af, ag, f, g, ah, o, ai, aj, ak int32
	var q, al, am, an, z, A, ao, B, ap, aq, ar, as, h, C, at, au int32
	var av, aw, D, ax, ay, az, b int32
	var E, aA, aB, aC, F, aD, aE, G, r, aF, aG int64
	_, _ = J, L
	H = m.G0
	i = H - 16
	m.G0 = i
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if s&2 != 0 {
		goto j
	}
	K = m.G0
	k = K - 16
	m.G0 = k
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	F = 1000000000
	L = Fn27780(m, 0, F, k+8)
	a = m.M
	aD = *(*int64)(unsafe.Add(a, uint32(k)+8))
	aE = base.I64_div_u_s(aD, F)
	m.G0 = k + 16
	N = *(*int32)(unsafe.Add(a, uint32(l)+20))
	G = aE
	t = N
k:
	if t&2097152 != 0 {
		goto d
	}
	r = G
l:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d = 0
	O = m.G0
	n = O - 48
	m.G0 = n
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch P - 23 {
	case 0:
		goto m
	case 1:
		goto n
	default:
		e = d
	}
b:
	m.G0 = n + 48
	if e == 0 {
		goto o
	}
	aF = *(*int64)(unsafe.Add(a, uint32(i)+8))
	if aF <= r {
		goto f
	}
	if l2 == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 11
	y = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ae = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, y, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto e
	}
	if ae == 0 {
		b = y
		goto a
	}
f:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if ag == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	g = 0
	ah = m.G0
	o = ah - 48
	m.G0 = o
	ai = *(*int32)(unsafe.Add(a, uint32(f)+4))
	switch ai - 23 {
	case 0:
		goto q
	case 1:
		goto r
	default:
		h = g
	}
c:
	m.G0 = o + 48
	if h == 0 {
		goto s
	}
	aG = *(*int64)(unsafe.Add(a, uint32(i)))
	if r <= aG {
		goto d
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+116)))
	if aw&2 != 0 {
		goto d
	}
	if l2 == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 12
	D = 0
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ay = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, D, l0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto e
	}
	if ay == 0 {
		b = D
		goto a
	}
d:
	b = 1
a:
	m.G0 = i + 16
	return b
i:
	I = m.G0
	j = I - 16
	m.G0 = j
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	E = 1000000000
	J = Fn27780(m, 0, E, j+8)
	a = m.M
	aA = *(*int64)(unsafe.Add(a, uint32(j)+8))
	aB = base.I64_div_u_s(aA, E)
	m.G0 = j + 16
	r = aB
	goto l
j:
	aC = *(*int64)(unsafe.Add(a, uint32(l)+8))
	G = aC
	t = s
	goto k
g:
	p = d
u:
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S+p))))
	U = Fn15866(m, T)
	a = m.M
	if U == 0 {
		e = d
		goto b
	}
	u = 1
	v = p + u
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	w = V - u
	if v < w {
		p = v
		goto u
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W+w))))
	if X != 90 {
		e = d
		goto b
	}
	Y = Fn14591(m, c, n)
	a = m.M
	if Y == 0 {
		e = d
		goto b
	}
	Z = Fn14580(m, n, i+8)
	a = m.M
	e = base.B2i32(Z != 0)
	goto b
n:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if R != 15 {
		e = d
		goto b
	}
	goto g
m:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if Q == 13 {
		goto g
	}
	e = d
	goto b
o:
	if l2 == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 15
	x = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ab = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, x, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto e
	}
	if ab != 0 {
		goto f
	}
	b = x
	goto a
v:
	b = 0
	goto a
e:
	return 0
p:
	b = 0
	goto a
h:
	q = g
w:
	al = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+q))))
	an = Fn15866(m, am)
	a = m.M
	if an == 0 {
		h = g
		goto c
	}
	z = 1
	A = q + z
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	B = ao - z
	if A < B {
		q = A
		goto w
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap+B))))
	if aq != 90 {
		h = g
		goto c
	}
	ar = Fn14591(m, f, o)
	a = m.M
	if ar == 0 {
		h = g
		goto c
	}
	as = Fn14580(m, o, i)
	a = m.M
	h = base.B2i32(as != 0)
	goto c
r:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if ak != 15 {
		h = g
		goto c
	}
	goto h
q:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if aj == 13 {
		goto h
	}
	h = g
	goto c
s:
	if l2 == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 16
	C = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	au = m.T0[at].(func(*base.Module, int32, int32) int32)(m, C, l0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto e
	}
	if au != 0 {
		goto d
	}
	b = C
	goto a
x:
	b = 0
	goto a
t:
	b = 0
	goto a
}
func Fn17044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, H, e, k, I, s, J, K, L, N, O, l, P, t, Q, n int32
	var f, o, i, R, S, T, b, U, u, p, V, v, w, x, y, z int32
	var W, X, Y, Z, aa, A, q, ab, B, g, r, j, ac, ad, ae, h int32
	var af, ag, ah, ai, C, D, aj, E, F, ak, G, d int32
	var al, am int64
	c = 0
	H = m.G0
	e = H - 48
	m.G0 = e
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k == c {
		d = c
		goto a
	}
	if k == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)+8))
	s = I
h:
	if s == 0 {
		goto i
	}
j:
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = am
	O = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	l = Fn16522(m, O, e+8)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if l < 0 {
		d = c
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if t == 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	n = Q
l:
	if n <= l {
		d = c
		goto a
	}
	f = l
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	i = 0
	if o == i {
		b = i
		goto c
	}
	if f < 0 {
		b = i
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R <= f {
		b = i
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S+f<<2)))
	b = T
c:
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = 256
	p = U & u
	V = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if p != V&u {
		goto n
	}
	w = Fn14155(m, b, l2)
	a = m.M
	if p != 0 {
		goto o
	}
	x = w
p:
	y = x
q:
	if y != 0 {
		d = c
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if z == 0 {
		goto r
	}
	if l3 != 0 {
		goto s
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	A = Z
	q = aa
t:
	if q == 0 {
		goto u
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	B = ab
v:
	if B <= 0 {
		goto f
	}
	g = 0
w:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	j = 0
	if r == j {
		h = j
		goto d
	}
	if g < 0 {
		h = j
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	if ac <= g {
		h = j
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+g<<2)))
	h = ae
d:
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if af == 4 {
		goto x
	}
y:
	C = g + 1
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if D == 0 {
		goto z
	}
	aj = *(*int32)(unsafe.Add(a, uint32(D)))
	E = aj
A:
	if C < E {
		g = C
		goto w
	}
f:
	F = f + 1
	if F != n {
		f = F
		goto m
	}
	d = c
a:
	m.G0 = e + 48
	return d
g:
	s = 1
	goto h
i:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if base.B2i32(K == 1) == 0 {
		d = c
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn16531(m, L)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		goto j
	}
b:
	return 0
k:
	n = -1
	goto l
B:
	if l1 != 0 {
		goto C
	}
D:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ak == 8 {
		goto E
	}
	G = 1
F:
	d = G
	goto a
n:
	if p != 0 {
		goto G
	}
	v = 1
H:
	y = v
	goto q
G:
	v = -1
	goto H
o:
	x = 0 - w
	goto p
e:
	goto B
r:
	if l3 == 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	X = Fn16890(m, l3, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if X != 0 {
		goto f
	}
	goto e
s:
	A = l3
	q = z
	goto t
u:
	B = -1
	goto v
x:
	ag = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ah = Fn16890(m, A, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if ah == 0 {
		goto e
	}
	goto y
z:
	E = -1
	goto A
C:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	goto D
E:
	G = 2
	goto F
}
func Fn17076(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, v, e, w, c, x, p, y, q, z, A, B, C, l, D, E int32
	var g, F, h, G, i, j, r, H, n, I, J, K, L, k, d, s int32
	var t, u, N, b, O, P, Q, f int32
	_ = O
	o = 0
	v = m.G0
	e = v - 16
	m.G0 = e
	if l0 == o {
		f = o
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if w != 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if E == 0 {
		goto g
	}
	g = Fn15214(m, l0, 134, 9062501, 8639068)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = Fn14296(m, 23331388)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	j = -1
	if g == i {
		n = i
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if r == 0 {
		n = i
		goto d
	}
	H = Fn16528(m, r)
	a = m.M
	n = H
d:
	if n == 0 {
		b = j
		goto b
	}
	if h == 0 {
		b = j
		goto b
	}
	I = Fn15194(m, g, h)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		b = j
		goto b
	}
	K = Fn14304(m, h, 115, 0, e+12)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K <= 0 {
		b = j
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	if l1 == 0 {
		b = d
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if t == 0 {
		goto h
	}
	if d != 0 {
		goto i
	}
j:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = N + d
	b = d
b:
	O = Fn14297(m, h)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn15206(m, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = b
c:
	m.G0 = e + 16
	return f
f:
	c = Fn14198(m, 23567048)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c == 0 {
		goto k
	}
	p = -1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if q == 0 {
		l = p
		goto e
	}
	z = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		l = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	B = Fn14188(m, c, l1, 23567048)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	l = B
e:
	Fn14193(m, c, 23567048)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		f = l
		goto c
	}
a:
	return 0
k:
	f = -1
	goto c
g:
	f = -1
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	u = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = u
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = u
	b = d
	goto b
i:
	base.MemoryCopy(m, t, s, d)
	goto j
}
func Fn17090(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, f, n, o, p, q, r, s, g, t, u, v, d, h, w, i int32
	var j, x, e, y, z, A, k, B, C, D, E, F, G, l, H, I int32
	var J, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 1
	switch l0 - f {
	case 0:
		goto d
	default:
		c = f
	case 2:
		goto f
	case 3:
		goto g
	case 14:
		goto h
	case 15:
		goto i
	case 16:
		goto j
	}
c:
	return c
b:
	c = 1
	goto c
j:
	J = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l3))) = J
	goto b
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l3))) = I
	goto b
h:
	if b == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	t = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn15908(m, u, 8979925, 146)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	if g == d {
		goto e
	}
	h = Fn15919(m, g, 8979925, 149)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	if h == 0 {
		c = d
		goto c
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if i == 0 {
		goto b
	}
	j = Fn17072(m, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	e = Fn15689(m, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if e == 0 {
		goto k
	}
	C = Fn17071(m, b+20, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15665(m, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if C != 0 {
		c = 1
		goto c
	}
	Fn15026(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn15027(m, 8979925, 81, 8994536)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 11, 786691, l, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return 0
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn14151(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn15908(m, r, 8979925, 63)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	goto b
g:
	n = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn14151(m, n)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto d
	}
a:
	return 0
k:
	Fn15026(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn15027(m, 8979925, 76, 8994536)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 11, 524294, k, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return 0
}
func Fn17281(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, s, d, b, t, e, u, f, v, g, w, h, x, i, y, j int32
	var z, k, A, l, B, n, C, o, D, p, E, q, F, r, G, H int32
	var I int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	s = c << (uint(l1) % 32)
	*(*uint8)(unsafe.Add(a, uint32(l2)+15)) = uint8(s)
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	b = 8 - l1
	t = int32(int64(d<<(uint(l1)%32)) | int64(int32(uint32(c)>>(uint(b)%32))))
	*(*uint8)(unsafe.Add(a, uint32(l2)+14)) = uint8(t)
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	u = int32(int64(e<<(uint(l1)%32)) | int64(int32(uint32(d)>>(uint(b)%32))))
	*(*uint8)(unsafe.Add(a, uint32(l2)+13)) = uint8(u)
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	v = int32(int64(f<<(uint(l1)%32)) | int64(int32(uint32(e)>>(uint(b)%32))))
	*(*uint8)(unsafe.Add(a, uint32(l2)+12)) = uint8(v)
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	w = int32(int64(g<<(uint(l1)%32)) | int64(int32(uint32(f)>>(uint(b)%32))))
	*(*uint8)(unsafe.Add(a, uint32(l2)+11)) = uint8(w)
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	x = int32(int64(h<<(uint(l1)%32)) | int64(int32(uint32(g)>>(uint(b)%32))))
	*(*uint8)(unsafe.Add(a, uint32(l2)+10)) = uint8(x)
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	y = int32(int64(i<<(uint(l1)%32)) | int64(int32(uint32(h)>>(uint(b)%32))))
	*(*uint8)(unsafe.Add(a, uint32(l2)+9)) = uint8(y)
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	z = int32(int64(j<<(uint(l1)%32)) | int64(int32(uint32(i)>>(uint(b)%32))))
	*(*uint8)(unsafe.Add(a, uint32(l2)+8)) = uint8(z)
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	A = int32(int64(k<<(uint(l1)%32)) | int64(int32(uint32(j)>>(uint(b)%32))))
	*(*uint8)(unsafe.Add(a, uint32(l2)+7)) = uint8(A)
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	B = int32(int64(l<<(uint(l1)%32)) | int64(int32(uint32(k)>>(uint(b)%32))))
	*(*uint8)(unsafe.Add(a, uint32(l2)+6)) = uint8(B)
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	C = int32(int64(n<<(uint(l1)%32)) | int64(int32(uint32(l)>>(uint(b)%32))))
	*(*uint8)(unsafe.Add(a, uint32(l2)+5)) = uint8(C)
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	D = int32(int64(o<<(uint(l1)%32)) | int64(int32(uint32(n)>>(uint(b)%32))))
	*(*uint8)(unsafe.Add(a, uint32(l2)+4)) = uint8(D)
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	E = int32(int64(p<<(uint(l1)%32)) | int64(int32(uint32(o)>>(uint(b)%32))))
	*(*uint8)(unsafe.Add(a, uint32(l2)+3)) = uint8(E)
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	F = int32(int64(q<<(uint(l1)%32)) | int64(int32(uint32(p)>>(uint(b)%32))))
	*(*uint8)(unsafe.Add(a, uint32(l2)+2)) = uint8(F)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	G = int32(int64(r<<(uint(l1)%32)) | int64(int32(uint32(q)>>(uint(b)%32))))
	*(*uint8)(unsafe.Add(a, uint32(l2)+1)) = uint8(G)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	I = int32(int64(H<<(uint(l1)%32)) | int64(int32(uint32(r)>>(uint(b)%32))))
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(I)
	return
}
func Fn17574(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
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
				Fn17569(m, b, l3, c)
				a = m.M
				Fn17569(m, b, l4, 0)
				a = m.M
				Fn17569(m, b, l5, c)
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
func Fn17613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, q, r, s, g, t, u, v, h, w, x, y, z, A, B int32
	var C, i, D, E, F, G, j, k, e, l, n, c, d, f, b, H int32
	o = m.G0
	m.G0 = o - 32
	p = m.G0
	if p < 0 {
		goto e
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if q&8 == 0 {
		goto f
	}
	if l5 == 0 {
		goto g
	}
	if uint32(l3) < uint32(l5) {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	z = m.T0[y].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, l5)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = l5
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if E&2 != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if F == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if G != 0 {
		goto j
	}
	e = l5
k:
	l = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if uint32(e) < uint32(n) {
		f = l
		goto d
	}
	c = e - n
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if d == 0 {
		goto b
	}
	if uint32(c) < uint32(d) {
		f = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = c - d
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l1 + c - d
b:
	f = 1
d:
	b = f
c:
	H = m.G0
	m.G0 = H + 32
	return b
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn15026(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn15027(m, 8980702, 458, 8792849)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 57, 114, g, g)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		b = 0
		goto c
	}
a:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto b
h:
	Fn15026(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15027(m, 8980702, 468, 8792849)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 57, 106, h, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	b = 0
	goto c
i:
	Fn15026(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15027(m, 8980702, 473, 8792849)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 57, 102, i, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	b = 0
	goto c
j:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l5-1))))
	if !(uint32(l5) <= uint32(j)) {
		k = l5 + (j ^ -1)
		*(*int32)(unsafe.Add(a, uint32(l2))) = k
		e = k
		goto k
	}
	b = 0
	goto c
}
func Fn17760(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, u, k, q, h, l, d, e, v, w, x, r, y, z, A, f int32
	var g, s, t, i, j, n, B, C, D, E, o, F, G, H, I, J int32
	var p, K, c int32
	b = 0
	u = m.G0
	k = u - 16
	m.G0 = k
	if l0 == b {
		goto g
	}
	if l1 == 0 {
		i = b
		j = b
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q == 0 {
		i = b
		j = b
		goto d
	}
	h = q
	l = l1
	d = b
	e = b
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch v - 115 {
	case 0:
		goto i
	default:
		f = d
		g = e
	case 5:
		goto j
	}
c:
	s = l + 20
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t != 0 {
		h = t
		l = s
		d = f
		e = g
		goto h
	}
	i = f
	j = g
d:
	n = 1
	if i|j == 0 {
		c = n
		goto b
	}
	if i == 0 {
		goto e
	}
	B = Fn15981(m, i, 64)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto e
	}
	Fn15026(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15027(m, 8975264, 258, 8530366)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = 0
	Fn15028(m, 57, 103, o, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = o
b:
	m.G0 = k + 16
	return c
g:
	c = 0
	goto b
f:
	Fn15026(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15027(m, 8965095, r, 8613382)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = h
	Fn15028(m, 57, 252, 8909657, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = 0
	goto b
j:
	x = Fn28015(m, 8686697, h+1)
	a = m.M
	if x != 0 {
		f = d
		g = e
		goto c
	}
	if e == 0 {
		f = d
		g = l
		goto c
	}
	r = 67
	goto f
i:
	w = Fn28015(m, 8775263, h+1)
	a = m.M
	if w != 0 {
		f = d
		g = e
		goto c
	}
	if d == 0 {
		f = l
		g = e
		goto c
	}
	r = 56
	goto f
a:
	return 0
e:
	if j == 0 {
		c = n
		goto b
	}
	G = Fn15981(m, j, 64)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		c = n
		goto b
	}
	Fn15026(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn15027(m, 8975264, 262, 8530366)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	p = 0
	Fn15028(m, 57, 103, p, p)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = p
	goto b
}
func Fn17807(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, f, d, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, c int32
	var H int64
	b = 0
	if l0 == b {
		c = b
	} else {
		if l1 == 0 {
			c = b
		} else {
			if l2 != 120 {
				c = b
			} else {
				H = *(*int64)(unsafe.Add(a, uint32(l1)))
				if H != 3564095757214632019 {
					c = b
				} else {
					e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
					f = *(*int32)(unsafe.Add(a, uint32(l0)+108))
					if e != f {
						c = b
					} else {
						d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
						if 63 < uint32(d) {
							c = b
						} else {
							*(*int32)(unsafe.Add(a, uint32(l0)+104)) = d
							g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
							*(*int32)(unsafe.Add(a, uint32(l0))) = g
							h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
							*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
							i = *(*int32)(unsafe.Add(a, uint32(l1)+24))
							*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
							j = *(*int32)(unsafe.Add(a, uint32(l1)+28))
							*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
							k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
							*(*int32)(unsafe.Add(a, uint32(l0)+16)) = k
							l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
							*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
							n = *(*int32)(unsafe.Add(a, uint32(l1)+40))
							*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n
							o = *(*int32)(unsafe.Add(a, uint32(l1)+44))
							*(*int32)(unsafe.Add(a, uint32(l0)+28)) = o
							p = *(*int32)(unsafe.Add(a, uint32(l1)+48))
							*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
							q = *(*int32)(unsafe.Add(a, uint32(l1)+52))
							*(*int32)(unsafe.Add(a, uint32(l0)+36)) = q
							r = *(*int32)(unsafe.Add(a, uint32(l1)+56))
							*(*int32)(unsafe.Add(a, uint32(l0)+40)) = r
							s = *(*int32)(unsafe.Add(a, uint32(l1)+60))
							*(*int32)(unsafe.Add(a, uint32(l0)+44)) = s
							t = *(*int32)(unsafe.Add(a, uint32(l1)+64))
							*(*int32)(unsafe.Add(a, uint32(l0)+48)) = t
							u = *(*int32)(unsafe.Add(a, uint32(l1)+68))
							*(*int32)(unsafe.Add(a, uint32(l0)+52)) = u
							v = *(*int32)(unsafe.Add(a, uint32(l1)+72))
							*(*int32)(unsafe.Add(a, uint32(l0)+56)) = v
							w = *(*int32)(unsafe.Add(a, uint32(l1)+76))
							*(*int32)(unsafe.Add(a, uint32(l0)+60)) = w
							x = *(*int32)(unsafe.Add(a, uint32(l1)+80))
							*(*int32)(unsafe.Add(a, uint32(l0)+64)) = x
							y = *(*int32)(unsafe.Add(a, uint32(l1)+84))
							*(*int32)(unsafe.Add(a, uint32(l0)+68)) = y
							z = *(*int32)(unsafe.Add(a, uint32(l1)+88))
							*(*int32)(unsafe.Add(a, uint32(l0)+72)) = z
							A = *(*int32)(unsafe.Add(a, uint32(l1)+92))
							*(*int32)(unsafe.Add(a, uint32(l0)+76)) = A
							B = *(*int32)(unsafe.Add(a, uint32(l1)+96))
							*(*int32)(unsafe.Add(a, uint32(l0)+80)) = B
							C = *(*int32)(unsafe.Add(a, uint32(l1)+100))
							*(*int32)(unsafe.Add(a, uint32(l0)+84)) = C
							D = *(*int32)(unsafe.Add(a, uint32(l1)+104))
							*(*int32)(unsafe.Add(a, uint32(l0)+88)) = D
							E = *(*int32)(unsafe.Add(a, uint32(l1)+108))
							*(*int32)(unsafe.Add(a, uint32(l0)+92)) = E
							F = *(*int32)(unsafe.Add(a, uint32(l1)+112))
							*(*int32)(unsafe.Add(a, uint32(l0)+96)) = F
							G = *(*int32)(unsafe.Add(a, uint32(l1)+116))
							*(*int32)(unsafe.Add(a, uint32(l0)+100)) = G
							c = 1
						}
					}
				}
			}
		}
	}
	return c
}
func Fn17903(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, v, l, p, q, g, e, h, f, i, w, x, y, r, z, A int32
	var B, j, c, d, s, t, C, D, E, F, G, n, H, u, I, J int32
	var K, L, N, o, O, b int32
	k = 0
	v = m.G0
	l = v - 16
	m.G0 = l
	if l0 == k {
		b = k
		goto b
	}
	p = 1
	if l1 == 0 {
		b = p
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q == 0 {
		b = p
		goto b
	}
	g = l1
	e = 0
	h = q
	f = k
	i = k
f:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch w - 115 {
	case 0:
		goto g
	default:
		j = e
		c = f
		d = i
	case 5:
		goto h
	}
c:
	s = g + 20
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t != 0 {
		g = s
		e = j
		h = t
		f = c
		i = d
		goto f
	}
	if d == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+372))
	D = Fn15981(m, d, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto d
	}
	Fn15026(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn15027(m, 8975901, 682, 8530599)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 57, 103, n, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	b = n
b:
	m.G0 = l + 16
	return b
e:
	Fn15026(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn15027(m, 8965475, r, 8614068)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = h
	Fn15028(m, 57, 252, 8909657, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	b = 0
	goto b
h:
	y = Fn28015(m, 8686697, h+1)
	a = m.M
	if y != 0 {
		j = e
		c = f
		d = i
		goto c
	}
	if e == 0 {
		j = g
		c = f
		d = g
		goto c
	}
	r = 67
	goto e
g:
	x = Fn28015(m, 8775263, h+1)
	a = m.M
	if x != 0 {
		j = e
		c = f
		d = i
		goto c
	}
	if f == 0 {
		j = e
		c = g
		d = i
		goto c
	}
	r = 56
	goto e
a:
	return 0
d:
	u = 1
	if c == 0 {
		b = u
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+372))
	J = Fn15981(m, c, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		b = u
		goto b
	}
	Fn15026(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn15027(m, 8975901, 687, 8530599)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	o = 0
	Fn15028(m, 57, 103, o, o)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	b = o
	goto b
}
func Fn18122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, c, o, b, p, q, r, s, f, t, u, g, v, w, h, i int32
	var x, y, j, z, A, B, k, C, D, E, l, F, d, G, H, n int32
	var I int32
	e = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o == -1330253538 {
		goto e
	}
	Fn15026(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn15027(m, 8977702, 779, 8616668)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 9, 116, n, n)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return 0
e:
	b = c + 4
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch p - 1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	Fn15026(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15027(m, 8977702, 802, 8616668)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 9, 133, l, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return 0
b:
	return d
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c + 24
	d = 1
	goto b
h:
	Fn15026(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15027(m, 8977702, 796, 8616668)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 9, 131, k, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = w
	h = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
	if 102400 < uint32(h) {
		d = e
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 10240 < uint32(i) {
		d = e
		goto b
	}
	if v == 0 {
		goto c
	}
	if i != 0 {
		goto c
	}
	Fn15026(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15027(m, 8977702, 813, 8616668)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 9, 121, j, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return 0
g:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if u == 0 {
		goto h
	}
	g = 1
	goto d
f:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q != 1 {
		g = 0
		goto d
	}
	Fn15026(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn15027(m, 8977702, 789, 8616668)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 9, 132, f, f)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return 0
	}
a:
	return 0
}
func Fn18975(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, w, b, q, c, g, h, i, k, l, x, y, z, r, A, B int32
	var C, n, o, d, e, s, t, u, D, E, v, F, G, p, H, I int32
	var j int32
	f = 0
	w = m.G0
	b = w - 16
	m.G0 = b
	if l0 == f {
		goto h
	}
	if l1 == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q == 0 {
		goto b
	}
	c = l1
	g = q
	h = f
	i = f
	k = f
	l = f
i:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch x - 112 {
	case 0:
		goto j
	default:
		n = h
		o = i
		d = k
		e = l
	case 3:
		goto k
	}
d:
	s = c + 20
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t != 0 {
		c = s
		g = t
		h = n
		i = o
		k = d
		l = e
		goto i
	}
	if d == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 8
	u = l0 + 40
	D = Fn15993(m, d, b+12, 32, u)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto e
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	j = v
c:
	m.G0 = b + 16
	return j
h:
	j = 0
	goto c
b:
	j = 1
	goto c
f:
	n = h
	o = i
	d = k
	e = l
	goto d
g:
	Fn15026(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15027(m, 8966070, r, 8614900)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	Fn15028(m, 57, 252, 8909657, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = 0
	goto c
k:
	z = Fn28015(m, 8934674, g+1)
	a = m.M
	if z != 0 {
		goto f
	}
	if i == 0 {
		n = h
		o = c
		d = c
		e = l
		goto d
	}
	r = 321
	goto g
j:
	y = Fn28015(m, 8549721, g+1)
	a = m.M
	if y != 0 {
		goto f
	}
	if h == 0 {
		n = c
		o = i
		d = k
		e = c
		goto d
	}
	r = 310
	goto g
a:
	return 0
e:
	if e == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15908(m, F, 8977557, 526)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	H = Fn15991(m, e, l0+4, p)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		j = p
		goto c
	}
	goto b
	goto b
}
func Fn19153(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, b, r, c, s, t, d, u, v, w, f, i, x, y, j int32
	var z, k, A, B, C, D, E, F, G, H, l, n, o, g, I, J int32
	var K, L, N, O, P, Q, h, R, e, S int32
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < 0 {
		goto d
	}
	b = Fn15906(m, 116, 8975590, 85)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
f:
	Fn15908(m, b, 8975590, 87)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = 0
b:
	S = m.G0
	m.G0 = S + 32
	return e
d:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	base.MemoryCopy(m, b, l0, int32(116))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	d = b + 8
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = Fn15784(m, c, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto h
	}
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15783(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn17138(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+16))
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn15910(m, D, E, 8975590, 103)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn15908(m, b, 8975590, 104)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		e = 0
		goto b
	}
a:
	return 0
e:
	c = Fn15782(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	if c != 0 {
		goto g
	}
	goto f
j:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if H == 0 {
		goto c
	}
	l = 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(n) <= uint32(l) {
		goto k
	}
	o = n
l:
	g = Fn15905(m, o, 8975590, 132)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	if g == 0 {
		goto m
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h == 0 {
		goto c
	}
	if h == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	base.MemoryCopy(m, g, R, h)
c:
	e = b
	goto b
h:
	f = l0 + 8
	i = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if i != 0 {
		goto n
	}
	j = 0
o:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	k = 1
p:
	if k != 0 {
		goto j
	}
	goto i
n:
	x = Fn15087(m, i)
	a = m.M
	if x != 0 {
		y = *(*int32)(unsafe.Add(a, uint32(f)+4))
		j = y
		goto o
	}
	k = 0
	goto p
k:
	o = l
	goto l
m:
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15783(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn17138(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+16))
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn15910(m, N, O, 8975590, 103)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn15908(m, b, 8975590, 104)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	e = 0
	goto b
}
func Fn19163(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, v, i, b, w, n, j, h, d, e, x, y, z, o, A, B int32
	var C, f, g, p, q, k, l, r, D, s, E, F, G, t, H, I int32
	var J, K, L, N, O, P, Q, u int32
	c = 0
	v = m.G0
	i = v - 16
	m.G0 = i
	b = Fn19165(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if b != 0 {
		goto f
	}
g:
	u = 0
h:
	m.G0 = i + 16
	return u
a:
	return 0
f:
	if l1 == 0 {
		k = c
		l = c
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if n == 0 {
		k = c
		l = c
		goto c
	}
	j = l1
	h = n
	d = c
	e = c
i:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch x - 100 {
	case 0:
		goto j
	default:
		f = d
		g = e
	case 12:
		goto k
	}
b:
	p = j + 20
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q != 0 {
		j = p
		h = q
		d = f
		e = g
		goto i
	}
	k = f
	l = g
c:
	r = b + 8
	if l0 == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = D
m:
	E = Fn17141(m, r, l, k, s)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	t = Fn15178(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if !(t <= 0) {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
		u = b
		goto h
	}
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15083(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn17138(m, b+8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn15911(m, b+32, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn15911(m, b+704, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn15908(m, b, 8975547, 155)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto g
e:
	Fn15026(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15027(m, 8965246, o, 8611061)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	Fn15028(m, 57, 252, 8909657, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto d
k:
	z = Fn28015(m, 8549721, h+1)
	a = m.M
	if z != 0 {
		f = d
		g = e
		goto b
	}
	if d == 0 {
		f = j
		g = e
		goto b
	}
	o = 55
	goto e
j:
	y = Fn28015(m, 8445725, h+1)
	a = m.M
	if y != 0 {
		f = d
		g = e
		goto b
	}
	if e == 0 {
		f = d
		g = j
		goto b
	}
	o = 44
	goto e
l:
	s = 0
	goto m
}
func Fn19682(m *base.Module, l0 int32, l1 int32) {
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
func Fn19735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
				Fn17568(m, b, l3, E)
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
func Fn19787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ao, r, b, ap, D, E, F, G, H, I, J, K, L, N, O, P int32
	var Q, s, t, R, i, u, S, T, U, V, W, c, g, v, j, d int32
	var X, w, aq, ar, k, l, Y, Z, e, as, at, aa, f, ab, h, ac int32
	var n, ad, ae, x, af, o, p, au, ag, av, ah, aw, ai, ax, aj, ak int32
	var al, am, y, z, A, ay, az, aA, q, B, an, C int32
	ao = m.G0
	r = 16
	b = ao - r
	m.G0 = b
	ap = *(*int32)(unsafe.Add(a, uint32(l5)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+7)))
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+6)))
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(E)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+5)))
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(F)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(G)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+3)))
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(H)
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(I)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(J)
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(K)
	L = 8
	N = 24
	O = G | F<<(uint(L)%32) | E<<(uint(r)%32) | D<<(uint(N)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	P = K | J<<(uint(L)%32) | I<<(uint(r)%32) | H<<(uint(N)%32)
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	Q = ap & 7
	if l2 == 0 {
		C = Q
	} else {
		s = l0
		t = l1
		R = l2
		i = Q
		u = 0
		S = O
		T = P
		for {
			if i == 0 {
				U = *(*int32)(unsafe.Add(a, uint32(b)+4))
				V = 16
				W = *(*int32)(unsafe.Add(a, uint32(b)))
				c = int32(uint32(U) >> (uint(V) % 32))
				g = U
				v = W
				j = int32(uint32(W) >> (uint(V) % 32))
				d = l3
				X = 3
				w = 5
				for {
					aq = *(*int32)(unsafe.Add(a, uint32(d+12)))
					ar = *(*int32)(unsafe.Add(a, uint32(d)))
					k = -1
					l = 65535
					Y = (ar + (j&(c^k) + v + c&g)) & l
					Z = 1
					e = Y<<(uint(Z)%32) | int32(uint32(Y)>>15)
					as = *(*int32)(unsafe.Add(a, uint32(d+8)))
					at = *(*int32)(unsafe.Add(a, uint32(d+4)))
					aa = (at + j + g&(e^k) + c&e) & l
					f = aa<<2 | int32(uint32(aa)>>14)
					ab = (as + g + c&(f^k) + e&f) & l
					h = ab<<3 | int32(uint32(ab)>>13)
					ac = (aq + c + e&(h^k) + h&f) & l
					n = ac<<5 | int32(uint32(ac)>>11)
					ad = d + 16
					ae = w - Z
					if ae != 0 {
						c = n
						g = h
						v = e
						j = f
						d = ad
						w = ae
						continue
					}
					x = X - 1
					if x != 0 {
						if x == 2 {
							af = 6
						} else {
							af = 5
						}
						o = 63
						p = 2
						au = *(*int32)(unsafe.Add(a, uint32(l3+n&o<<(uint(p)%32))))
						ag = au + e
						av = *(*int32)(unsafe.Add(a, uint32(l3+ag&o<<(uint(p)%32))))
						ah = av + f
						aw = *(*int32)(unsafe.Add(a, uint32(l3+ah&o<<(uint(p)%32))))
						ai = aw + h
						ax = *(*int32)(unsafe.Add(a, uint32(l3+ai&o<<(uint(p)%32))))
						c = ax + n
						g = ai
						v = ag
						j = ah
						d = ad
						X = x
						w = af
						continue
					}
					break
					break
				}
				aj = 65535
				ak = 16
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = h&aj | n<<(uint(ak)%32)
				*(*int32)(unsafe.Add(a, uint32(b))) = e&aj | f<<(uint(ak)%32)
				al = *(*int32)(unsafe.Add(a, uint32(b)))
				*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
				am = *(*int32)(unsafe.Add(a, uint32(b)+4))
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = am
				y = u + 1
				z = am
				A = al
			} else {
				y = u
				z = S
				A = T
			}
			ay = int32(*(*uint8)(unsafe.Add(a, uint32(b+8+i))))
			az = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
			aA = ay ^ az
			*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aA)
			q = 1
			B = (i + q) & 7
			an = R - q
			if an != 0 {
				s = s + q
				t = t + q
				R = an
				i = B
				u = y
				S = z
				T = A
				continue
			}
			break
			break
		}
		if y == 0 {
			C = B
		} else {
			*(*int32)(unsafe.Add(a, uint32(l4)+4)) = z
			*(*int32)(unsafe.Add(a, uint32(l4))) = A
			C = B
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = C
	m.G0 = b + 16
	return
}
func Fn20012(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn20005(m, l0, o, o)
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
	B = Fn20005(m, l0, 2, 0)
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
	P = Fn20013(m, c)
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
	H = Fn20007(m, j, q)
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
	V = Fn20015(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	h = V
	goto e
r:
	T = Fn20014(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	h = T
	goto e
}
func Fn20197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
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
	O = *(*int32)(unsafe.Add(a, _consts[103]))
	if O <= c {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, _consts[104]))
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
	*(*int32)(unsafe.Add(a, _consts[33])) = 8
	l = -1
d:
	if 0 <= l {
		goto k
	}
l:
	G = *(*int32)(unsafe.Add(a, _consts[33]))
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
	Q = Fn12009(m, f)
	a = m.M
	if Q != 0 {
		goto s
	}
	aa = Fn27777(m, f, l3, o)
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
	*(*int32)(unsafe.Add(a, _consts[33])) = 70
	l = -1
	goto d
k:
	t = l3
	e = l2
	g = v
	j = l1
t:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	S = *(*int32)(unsafe.Add(a, _consts[105]))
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
	V = *(*int32)(unsafe.Add(a, _consts[103]))
	if V <= d {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, _consts[104]))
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
	*(*int32)(unsafe.Add(a, _consts[33])) = 8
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
	z = *(*int32)(unsafe.Add(a, _consts[33]))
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
	X = Fn12009(m, h)
	a = m.M
	if X != 0 {
		goto A
	}
	ab = Fn27777(m, h, u, p)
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
	*(*int32)(unsafe.Add(a, _consts[33])) = 70
	n = -1
	goto f
q:
	base.MemoryFill(m, l1+k, int32(0), I)
	goto r
}
func Fn20368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, q, r, s, t, c, u, v, e, w, f, g, h, x, y int32
	var i, j, d, k, z, A, l, B, C, D, E, F, G, H, n, o int32
	var I, J, K int32
	p = m.G0
	b = p - 16
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	s = *(*int32)(unsafe.Add(a, uint32(r)+40))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	c = t + l1<<1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	e = u<<8 | v
	if uint32(s) < uint32(e+l2) {
		goto b
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	h = Fn20392(m, l0, e, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	if h != 0 {
		goto d
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	i = y - 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+24)) = uint16(i)
	j = i & 65535
	if j == 0 {
		goto e
	}
	n = (j - l1) << 1
	if n != 0 {
		goto f
	}
g:
	o = f + g
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	*(*uint8)(unsafe.Add(a, uint32(o)+3)) = uint8(I)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*uint8)(unsafe.Add(a, uint32(o)+4)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = K + 2
a:
	m.G0 = b + 16
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 80514
	*(*int32)(unsafe.Add(a, uint32(b))) = 8646157
	Fn19918(m, 11, 9006668, b)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = 11
		goto a
	}
c:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
	goto a
e:
	d = f + g
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(d)+1)) = k
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	A = *(*int32)(unsafe.Add(a, uint32(z)+40))
	l = 8
	B = int32(uint32(A) >> (uint(l) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(B)
	C = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	D = *(*int32)(unsafe.Add(a, uint32(C)+40))
	*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(D)
	E = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	F = *(*int32)(unsafe.Add(a, uint32(E)+40))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = F - (G + H) - l
	goto a
f:
	base.MemoryCopy(m, c, c+2, n)
	goto g
}
func Fn20733(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, p, i, q, r, s, c, j, d, t, k, u, v, w, e, l int32
	var g, x, y, z, A, b, n, h, B, C, D, E, F, o int32
	_, _ = q, y
	f = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if p <= f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = f + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	c = s + f*20
	j = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(c))) = 73
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if t <= d {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = d + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	e = w + d*20
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(e))) = 36
	l = d
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if x <= g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = g + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	b = A + g*20
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 96
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if 0 < h {
		goto h
	}
i:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+87)))
	if E != 0 {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	o = F + l*20
k:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = h
	return
b:
	i = 0
	q = Fn20127(m, l0, 73, i, l2, i)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto c
	}
a:
	return
d:
	k = 0
	u = Fn20127(m, l0, 36, l1, k, k)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	l = u
	goto e
f:
	y = Fn20127(m, l0, 96, l1, 0, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto g
h:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	C = 128
	*(*uint16)(unsafe.Add(a, uint32(B+h*20-18))) = uint16(C)
	goto i
j:
	o = 25704920
	goto k
}
func Fn20849(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, i, t, u, v, w, x, b, j, y, k, z, A, l, n, B int32
	var C, D, E, F, G, H, I, J, K, o, L, e, N, p, f, g int32
	var h, q, O, P, r, s, Q, R, S, T, U, c int32
	d = 0
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+50)))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+50)))
	if i != t {
		c = d
		goto a
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+52)))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+52)))
	if u != v {
		c = d
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+54)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+54)))
	if w != x {
		c = d
		goto a
	}
	if i != 0 {
		goto e
	}
f:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	T = Fn20718(m, 0, R, S, -1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	c = base.B2i32(T == 0)
a:
	return c
e:
	b = d
g:
	j = b << 1
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j+y))))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z+j))))
	if k != A {
		goto h
	}
	if k == 65534 {
		goto i
	}
j:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H+b))))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J+b))))
	if I != K {
		goto k
	}
	o = b << 2
	L = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	e = *(*int32)(unsafe.Add(a, uint32(o+L)))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	p = *(*int32)(unsafe.Add(a, uint32(N+o)))
	if p == 0 {
		goto l
	}
	if e == 0 {
		goto m
	}
	f = e
	g = p
n:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if h == q {
		goto o
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[106]))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[106]))))
	if O == P {
		goto b
	}
	return 0
h:
	return 0
i:
	l = 0
	n = b << 4
	B = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	C = *(*int32)(unsafe.Add(a, uint32(n+B)+8))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	E = *(*int32)(unsafe.Add(a, uint32(D+n)+8))
	F = Fn20718(m, l, C, E, -1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	if F != 0 {
		c = l
		goto a
	}
	goto j
c:
	return 0
k:
	return 0
d:
	s = b + 1
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+50)))
	if uint32(s) < uint32(Q) {
		b = s
		goto g
	}
	goto f
l:
	if e == 0 {
		goto d
	}
	return 0
m:
	return 0
b:
	r = 1
	f = f + r
	g = g + r
	goto n
o:
	if h == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn21015(m *base.Module, l0 int32) {
	a := m.M
	var g, h, i, d, j, t, u int64
	var k, v, b, w, l, x, n, y, e, o, f, p, c, q, r, z int32
	var s, A, B, C, D, E, F, G, H, I, J int32
	_, _ = E, G
	g = 256
	h = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+52)))
	i = h << 1
	if uint64(i) <= uint64(g) {
		goto e
	}
	d = i
f:
	if h == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[109]))
	if k == 0 {
		goto b
	}
	m.T0[k].(func(*base.Module))(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	j = d << 2
	b = Fn19930(m, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	l = base.I32_wrap_i64(j)
	if l == 0 {
		goto c
	}
	base.MemoryFill(m, b, int32(0), l)
c:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if x == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, _consts[110]))
	if n == 0 {
		goto d
	}
	m.T0[n].(func(*base.Module))(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	if b != 0 {
		goto g
	}
h:
	return
e:
	d = g
	goto f
a:
	return
g:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if o != 0 {
		goto i
	}
	if e == 0 {
		goto j
	}
k:
	A = *(*int32)(unsafe.Add(a, _consts[107]))
	if A != 0 {
		goto l
	}
m:
	I = *(*int32)(unsafe.Add(a, _consts[111]))
	m.T0[I].(func(*base.Module, int32))(m, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
j:
	*(*uint32)(unsafe.Add(a, uint32(l0)+52)) = uint32(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b
	goto h
i:
	f = 0
n:
	p = *(*int32)(unsafe.Add(a, uint32(e+f<<2)))
	if p != 0 {
		goto o
	}
p:
	s = f + 1
	if s != o {
		f = s
		goto n
	}
	goto k
o:
	c = p
q:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	u = base.I64_rem_u_s(t, d)
	r = b + base.I32_wrap_i64(u)<<2
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	if q != 0 {
		c = q
		goto q
	}
	goto p
l:
	B = *(*int32)(unsafe.Add(a, _consts[108]))
	C = m.T0[B].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 25704416
	F = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, _consts[112])) = F - C
	G = 25704452
	H = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, _consts[113])) = H - 1
	goto m
}
func Fn21241(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, r, s, t, u, j, v, w, x, b, y, z, A, B, C int32
	var h, D, E, F, i, G, H, k, I, c, l, d, e int32
	var n, o, p, q int64
	_ = E
	f = 0
	g = 7
	r = Fn19928(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		d = f
		e = g
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[107]))
	if t != 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, _consts[115]))
	k = m.T0[H].(func(*base.Module, int32) int32)(m, 2048)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if k == 0 {
		d = f
		e = g
		goto b
	}
	c = k
d:
	l = 0
	base.MemoryFill(m, c, l, int32(2048))
	d = c
	e = l
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	return e
a:
	return 0
e:
	u = *(*int32)(unsafe.Add(a, _consts[114]))
	j = m.T0[u].(func(*base.Module, int32) int32)(m, 2048)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[116]))
	if uint32(w) <= 2047 {
		goto f
	}
g:
	n = *(*int64)(unsafe.Add(a, _consts[117]))
	if n <= 0 {
		goto c
	}
	o = base.I64_extend_i32_s(j)
	p = int64(*(*uint32)(unsafe.Add(a, _consts[112])))
	if n-o <= p {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[118])) = 0
c:
	x = *(*int32)(unsafe.Add(a, _consts[115]))
	b = m.T0[x].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if b == 0 {
		d = f
		e = g
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[108]))
	A = m.T0[z].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[112]))
	h = A + C
	*(*int32)(unsafe.Add(a, _consts[112])) = h
	D = *(*int32)(unsafe.Add(a, _consts[119]))
	if uint32(D) < uint32(h) {
		goto i
	}
j:
	E = 25704452
	F = *(*int32)(unsafe.Add(a, _consts[113]))
	i = F + 1
	*(*int32)(unsafe.Add(a, _consts[113])) = i
	G = *(*int32)(unsafe.Add(a, _consts[120]))
	if uint32(i) <= uint32(G) {
		c = b
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[120])) = i
	c = b
	goto d
f:
	*(*int32)(unsafe.Add(a, _consts[116])) = 2048
	goto g
h:
	*(*int32)(unsafe.Add(a, _consts[118])) = 1
	q = *(*int64)(unsafe.Add(a, _consts[121]))
	if q == 0 {
		goto c
	}
	if p < q-o {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return 7
i:
	*(*int32)(unsafe.Add(a, _consts[119])) = h
	goto j
}
func Fn21278(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, k, b, l, n, f, o, g, p, h, q, r, s, t, u, c int32
	var v, w, i, x, j, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, e int32
	_, _ = E, G
	d = 0
	k = m.G0
	b = k - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	l = Fn19928(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if w != 0 {
		e = d
		goto b
	}
	i = l0 + 40
f:
	*(*int32)(unsafe.Add(a, uint32(i))) = 7
	e = d
b:
	m.G0 = b + 112
	return e
d:
	A = *(*int32)(unsafe.Add(a, _consts[107]))
	if A != 0 {
		goto g
	}
h:
	I = *(*int32)(unsafe.Add(a, _consts[111]))
	m.T0[I].(func(*base.Module, int32))(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	e = K
	goto b
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = 0
	y = Fn19971(m, x, c, -1, 128, j, b, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = y
	goto d
j:
	if c != 0 {
		goto d
	}
	e = d
	goto b
a:
	return 0
e:
	f = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296000000070
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 32
	Fn19933(m, b+8, l1, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(g+p))) = uint8(h)
	q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if q == h {
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	if r&4 != 0 {
		goto c
	}
	s = Fn19946(m, b+8)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = s
k:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if v != 0 {
		goto j
	}
	if c != 0 {
		goto i
	}
	i = l0 + 40
	goto f
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = u
	goto k
g:
	B = *(*int32)(unsafe.Add(a, _consts[108]))
	C = m.T0[B].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 25704416
	F = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, _consts[112])) = F - C
	G = 25704452
	H = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, _consts[113])) = H - 1
	goto h
}
func Fn21669(m *base.Module, l0 int32) int64 {
	a := m.M
	var h, Y, Z, aa, A, B, i, ab, C, D, ac, ad, ae, E, j, F int32
	var af, ag, G, H, I, c, k, d, l, J, n, o, p, q, K, ah int32
	var ai, aj, L, r, s, e, N, t, u, v, ak, al, am, f, O, an int32
	var ao, w, P, ap int32
	var Q, aq, R, x, S, y, T, U, g, V, ar, b, W, X, z int64
	h = 0
	Q = 0
	Y = m.G0
	m.G0 = Y - 32
	Z = m.G0
	if Z < h {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aa != 4 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if A == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if B == 0 {
		goto j
	}
	i = B
	R = 52
k:
	x = Fn21669(m, i)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	S = 0
	if x < S {
		goto l
	}
	y = R
m:
	if 0 <= y {
		goto n
	}
	T = S
o:
	U = T + y
	C = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if C != 0 {
		i = C
		R = U
		goto k
	}
	g = U
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = g
	V = g
p:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if D != 0 {
		goto q
	}
	b = V
r:
	if b < 0 {
		z = b
		goto d
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if ae&2 != 0 {
		z = b
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if E != 0 {
		goto s
	}
	W = Q
t:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if I != 0 {
		goto u
	}
	X = 0
v:
	z = X + (b + W) + 2
d:
	ap = m.G0
	m.G0 = ap + 32
	return z
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aq = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	V = aq
	goto p
i:
	g = Q
	goto c
j:
	g = 52
	goto c
b:
	return 0
l:
	y = x
	goto m
n:
	T = x + 52
	goto o
q:
	ac = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ar = m.T0[ac].(func(*base.Module, int32) int64)(m, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	b = ar
	goto r
s:
	j = E
	F = h
w:
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	ag = Fn28022(m, af)
	a = m.M
	G = ag + F + 2
	H = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if H != 0 {
		j = H
		F = G
		goto w
	}
	W = base.I64_extend_i32_u(G)
	goto t
u:
	c = I
	k = h
x:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	l = 8816243
	J = 12
	if d == 0 {
		goto y
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if n == 0 {
		goto z
	}
	o = d + 1
	p = l
	q = J
	K = n
A:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[122]))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[122]))))
	if ah != aj {
		goto B
	}
	L = 1
	r = p + L
	s = q - L
	e = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if e == 0 {
		t = r
		u = e
		v = s
		goto e
	}
	N = 1
	if q != N {
		o = o + N
		p = r
		q = s
		K = e
		goto A
	}
	t = r
	u = e
	v = s
e:
	if v == 0 {
		goto C
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[122]))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[122]))))
	f = base.B2i32(ak == am)
a:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if f != 0 {
		goto D
	}
f:
	ao = Fn28022(m, O)
	a = m.M
	w = ao + k + 2
E:
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if P != 0 {
		c = P
		k = w
		goto x
	}
	X = base.I64_extend_i32_u(w)
	goto v
y:
	f = base.B2i32(d|l == 0) & 1
	goto a
z:
	t = l
	u = n
	v = J
	goto e
B:
	f = 0
	goto a
C:
	f = 1
	goto a
D:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(O)+12)))
	if an == 58 {
		w = k
		goto E
	}
	goto f
	goto f
}
func Fn21696(m *base.Module, l0 int32, l1 int32) {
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
	L = 14710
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
	Fn21690(m, l1)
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
	af = Fn28030(m, N, 9296735)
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
func Fn21902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	ad = *(*int32)(unsafe.Add(a, _consts[123]))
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
	Fn21523(m, l0, 8951648, f)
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
	x = Fn21899(m, l0, ah)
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
	Fn22200(m, k)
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
	Fn22200(m, d)
	a = m.M
	an = *(*int64)(unsafe.Add(a, uint32(b)+56))
	ao = *(*int64)(unsafe.Add(a, uint32(d)))
	if an == ao {
		goto r
	}
s:
	l = l0 + 1168
	B = Fn22202(m, d, l)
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
	ac = *(*int32)(unsafe.Add(a, _consts[123]))
	if 0 < ac {
		goto p
	}
	g = e
	goto a
}
func Fn22374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, v, d, w, x, y, e, f, g, h, z, A, B, C, i, j int32
	var c, k, s, D, l, b, n, E, F, o, G, H, p, I, q, J int32
	var K, L, N, O, P, Q, R, S, t, u int32
	if l4 <= 0 {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if r == 0 {
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(l0)+352))
			d = *(*int32)(unsafe.Add(a, uint32(v)+20))
			w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
			x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
			y = *(*int32)(unsafe.Add(a, uint32(l2)))
			e = l1
			f = l3
			g = l4
			for {
				h = f << 2
				z = *(*int32)(unsafe.Add(a, uint32(w+h)))
				A = *(*int32)(unsafe.Add(a, uint32(h+x)))
				B = *(*int32)(unsafe.Add(a, uint32(h+y)))
				C = *(*int32)(unsafe.Add(a, uint32(e)))
				i = A
				j = z
				c = C
				k = B
				s = r
				for {
					D = int32(*(*uint16)(unsafe.Add(a, uint32(c+4))))
					l = 4095
					b = 2
					n = d + D&l<<(uint(b)%32)
					E = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[124])))
					F = int32(*(*uint16)(unsafe.Add(a, uint32(c+b))))
					o = d + F&l<<(uint(b)%32)
					G = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[125])))
					H = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
					p = d + H&l<<(uint(b)%32)
					I = *(*int32)(unsafe.Add(a, uint32(p)))
					q = 16
					J = int32(uint32(E+(G+I)) >> (uint(q) % 32))
					*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(J)
					K = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[126])))
					L = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[127])))
					N = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[128])))
					O = int32(uint32(K+(L+N)) >> (uint(q) % 32))
					*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(O)
					P = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[129])))
					Q = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[130])))
					R = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[126])))
					S = int32(uint32(P+(Q+R)) >> (uint(q) % 32))
					*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(S)
					t = s - 1
					if t != 0 {
						i = i + b
						j = j + b
						c = c + 6
						k = k + b
						s = t
						continue
					}
					break
					break
				}
				u = 1
				if 2 <= g {
					e = e + 4
					f = f + u
					g = g - u
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22375(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, v, d, w, x, y, e, f, g, h, z, A, B, C, i, j int32
	var c, k, s, D, l, b, n, E, F, o, G, H, p, I, q, J int32
	var K, L, N, O, P, Q, R, S, t, u int32
	if l4 <= 0 {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if r == 0 {
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(l0)+352))
			d = *(*int32)(unsafe.Add(a, uint32(v)+20))
			w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
			x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
			y = *(*int32)(unsafe.Add(a, uint32(l2)))
			e = l1
			f = l3
			g = l4
			for {
				h = f << 2
				z = *(*int32)(unsafe.Add(a, uint32(w+h)))
				A = *(*int32)(unsafe.Add(a, uint32(h+x)))
				B = *(*int32)(unsafe.Add(a, uint32(h+y)))
				C = *(*int32)(unsafe.Add(a, uint32(e)))
				i = A
				j = z
				c = C
				k = B
				s = r
				for {
					D = int32(*(*uint16)(unsafe.Add(a, uint32(c+4))))
					l = 4095
					b = 2
					n = d + D&l<<(uint(b)%32)
					E = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[124])))
					F = int32(*(*uint16)(unsafe.Add(a, uint32(c+b))))
					o = d + F&l<<(uint(b)%32)
					G = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[125])))
					H = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
					p = d + H&l<<(uint(b)%32)
					I = *(*int32)(unsafe.Add(a, uint32(p)))
					q = 16
					J = int32(uint32(E+(G+I)) >> (uint(q) % 32))
					*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(J)
					K = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[126])))
					L = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[127])))
					N = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[128])))
					O = int32(uint32(K+(L+N)) >> (uint(q) % 32))
					*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(O)
					P = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[129])))
					Q = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[130])))
					R = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[126])))
					S = int32(uint32(P+(Q+R)) >> (uint(q) % 32))
					*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(S)
					t = s - 1
					if t != 0 {
						i = i + b
						j = j + b
						c = c + 8
						k = k + b
						s = t
						continue
					}
					break
					break
				}
				u = 1
				if 2 <= g {
					e = e + 4
					f = f + u
					g = g - u
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22376(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, v, d, w, x, y, e, f, g, h, z, A, B, C, i, j int32
	var c, k, s, D, l, b, n, E, F, o, G, H, p, I, q, J int32
	var K, L, N, O, P, Q, R, S, t, u int32
	if l4 <= 0 {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if r == 0 {
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(l0)+352))
			d = *(*int32)(unsafe.Add(a, uint32(v)+20))
			w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
			x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
			y = *(*int32)(unsafe.Add(a, uint32(l2)))
			e = l1
			f = l3
			g = l4
			for {
				h = f << 2
				z = *(*int32)(unsafe.Add(a, uint32(w+h)))
				A = *(*int32)(unsafe.Add(a, uint32(h+x)))
				B = *(*int32)(unsafe.Add(a, uint32(h+y)))
				C = *(*int32)(unsafe.Add(a, uint32(e)))
				i = A
				j = z
				c = C
				k = B
				s = r
				for {
					D = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
					l = 4095
					b = 2
					n = d + D&l<<(uint(b)%32)
					E = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[124])))
					F = int32(*(*uint16)(unsafe.Add(a, uint32(c+b))))
					o = d + F&l<<(uint(b)%32)
					G = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[125])))
					H = int32(*(*uint16)(unsafe.Add(a, uint32(c+4))))
					p = d + H&l<<(uint(b)%32)
					I = *(*int32)(unsafe.Add(a, uint32(p)))
					q = 16
					J = int32(uint32(E+(G+I)) >> (uint(q) % 32))
					*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(J)
					K = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[126])))
					L = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[127])))
					N = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[128])))
					O = int32(uint32(K+(L+N)) >> (uint(q) % 32))
					*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(O)
					P = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[129])))
					Q = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[130])))
					R = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[126])))
					S = int32(uint32(P+(Q+R)) >> (uint(q) % 32))
					*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(S)
					t = s - 1
					if t != 0 {
						i = i + b
						j = j + b
						c = c + 6
						k = k + b
						s = t
						continue
					}
					break
					break
				}
				u = 1
				if 2 <= g {
					e = e + 4
					f = f + u
					g = g - u
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, v, d, w, x, y, e, f, g, h, z, A, B, C, i, j int32
	var c, k, s, D, l, b, n, E, F, o, G, H, p, I, q, J int32
	var K, L, N, O, P, Q, R, S, t, u int32
	if l4 <= 0 {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if r == 0 {
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(l0)+352))
			d = *(*int32)(unsafe.Add(a, uint32(v)+20))
			w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
			x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
			y = *(*int32)(unsafe.Add(a, uint32(l2)))
			e = l1
			f = l3
			g = l4
			for {
				h = f << 2
				z = *(*int32)(unsafe.Add(a, uint32(w+h)))
				A = *(*int32)(unsafe.Add(a, uint32(h+x)))
				B = *(*int32)(unsafe.Add(a, uint32(h+y)))
				C = *(*int32)(unsafe.Add(a, uint32(e)))
				i = A
				j = z
				c = C
				k = B
				s = r
				for {
					D = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
					l = 4095
					b = 2
					n = d + D&l<<(uint(b)%32)
					E = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[124])))
					F = int32(*(*uint16)(unsafe.Add(a, uint32(c+b))))
					o = d + F&l<<(uint(b)%32)
					G = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[125])))
					H = int32(*(*uint16)(unsafe.Add(a, uint32(c+4))))
					p = d + H&l<<(uint(b)%32)
					I = *(*int32)(unsafe.Add(a, uint32(p)))
					q = 16
					J = int32(uint32(E+(G+I)) >> (uint(q) % 32))
					*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(J)
					K = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[126])))
					L = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[127])))
					N = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[128])))
					O = int32(uint32(K+(L+N)) >> (uint(q) % 32))
					*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(O)
					P = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[129])))
					Q = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[130])))
					R = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[126])))
					S = int32(uint32(P+(Q+R)) >> (uint(q) % 32))
					*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(S)
					t = s - 1
					if t != 0 {
						i = i + b
						j = j + b
						c = c + 8
						k = k + b
						s = t
						continue
					}
					break
					break
				}
				u = 1
				if 2 <= g {
					e = e + 4
					f = f + u
					g = g - u
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, v, d, w, x, y, e, f, g, z, h, A, B, C, i, j int32
	var c, k, s, D, l, b, n, E, F, o, G, H, p, I, q, J int32
	var K, L, N, O, P, Q, R, S, t, u int32
	if l4 <= 0 {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if r == 0 {
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(l0)+352))
			d = *(*int32)(unsafe.Add(a, uint32(v)+20))
			w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
			x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
			y = *(*int32)(unsafe.Add(a, uint32(l2)))
			e = l1
			f = l3
			g = l4
			for {
				z = *(*int32)(unsafe.Add(a, uint32(e)))
				h = f << 2
				A = *(*int32)(unsafe.Add(a, uint32(w+h)))
				B = *(*int32)(unsafe.Add(a, uint32(h+x)))
				C = *(*int32)(unsafe.Add(a, uint32(h+y)))
				i = B
				j = A
				c = z + 6
				k = C
				s = r
				for {
					D = int32(*(*uint16)(unsafe.Add(a, uint32(c-4))))
					l = 4095
					b = 2
					n = d + D&l<<(uint(b)%32)
					E = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[124])))
					F = int32(*(*uint16)(unsafe.Add(a, uint32(c-b))))
					o = d + F&l<<(uint(b)%32)
					G = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[125])))
					H = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
					p = d + H&l<<(uint(b)%32)
					I = *(*int32)(unsafe.Add(a, uint32(p)))
					q = 16
					J = int32(uint32(E+(G+I)) >> (uint(q) % 32))
					*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(J)
					K = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[126])))
					L = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[127])))
					N = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[128])))
					O = int32(uint32(K+(L+N)) >> (uint(q) % 32))
					*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(O)
					P = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[129])))
					Q = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[130])))
					R = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[126])))
					S = int32(uint32(P+(Q+R)) >> (uint(q) % 32))
					*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(S)
					t = s - 1
					if t != 0 {
						i = i + b
						j = j + b
						c = c + 8
						k = k + b
						s = t
						continue
					}
					break
					break
				}
				u = 1
				if 2 <= g {
					e = e + 4
					f = f + u
					g = g - u
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22379(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, v, d, w, x, y, e, f, g, z, h, A, B, C, i, j int32
	var c, k, s, D, l, b, n, E, F, o, G, H, p, I, q, J int32
	var K, L, N, O, P, Q, R, S, t, u int32
	if l4 <= 0 {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if r == 0 {
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(l0)+352))
			d = *(*int32)(unsafe.Add(a, uint32(v)+20))
			w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
			x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
			y = *(*int32)(unsafe.Add(a, uint32(l2)))
			e = l1
			f = l3
			g = l4
			for {
				z = *(*int32)(unsafe.Add(a, uint32(e)))
				h = f << 2
				A = *(*int32)(unsafe.Add(a, uint32(w+h)))
				B = *(*int32)(unsafe.Add(a, uint32(h+x)))
				C = *(*int32)(unsafe.Add(a, uint32(h+y)))
				i = B
				j = A
				c = z + 6
				k = C
				s = r
				for {
					D = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
					l = 4095
					b = 2
					n = d + D&l<<(uint(b)%32)
					E = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[124])))
					F = int32(*(*uint16)(unsafe.Add(a, uint32(c-b))))
					o = d + F&l<<(uint(b)%32)
					G = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[125])))
					H = int32(*(*uint16)(unsafe.Add(a, uint32(c-4))))
					p = d + H&l<<(uint(b)%32)
					I = *(*int32)(unsafe.Add(a, uint32(p)))
					q = 16
					J = int32(uint32(E+(G+I)) >> (uint(q) % 32))
					*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(J)
					K = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[126])))
					L = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[127])))
					N = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[128])))
					O = int32(uint32(K+(L+N)) >> (uint(q) % 32))
					*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(O)
					P = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[129])))
					Q = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[130])))
					R = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[126])))
					S = int32(uint32(P+(Q+R)) >> (uint(q) % 32))
					*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(S)
					t = s - 1
					if t != 0 {
						i = i + b
						j = j + b
						c = c + 8
						k = k + b
						s = t
						continue
					}
					break
					break
				}
				u = 1
				if 2 <= g {
					e = e + 4
					f = f + u
					g = g - u
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22489(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, v, w, f, g, x, y, h, z, i, b, A, B, C, j, k int32
	var D, E, F, G, c, l, H, I, n, o, p, J, K, L, q, r int32
	var N, O, d, P, Q, e, s, t, R int32
	var S int64
	Fn22491(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 0 {
		goto c
	}
	Fn22490(m, l0, 127, 7)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	g = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = f + g
	x = 255
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(x)
	y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	h = y - g
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = h
	if h != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b = *(*int32)(unsafe.Add(a, uint32(i)+24))
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	B = m.T0[A].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto e
	}
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = F
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	c = G
g:
	l = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c + l
	H = l1 - 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(H)
	I = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	n = I - l
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = n
	if n != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	p = *(*int32)(unsafe.Add(a, uint32(o)+24))
	J = *(*int32)(unsafe.Add(a, uint32(p)+12))
	K = m.T0[J].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto h
	}
i:
	S = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = S
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	P = *(*int32)(unsafe.Add(a, uint32(d)+316))
	if P == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = 0
b:
	return
a:
	return
d:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	c = z
	goto g
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = 24
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	m.T0[D].(func(*base.Module, int32))(m, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto f
h:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = 24
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	m.T0[N].(func(*base.Module, int32))(m, q)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto i
j:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+244))
	if Q <= 0 {
		goto b
	}
	e = l0 + 52
	s = 0
k:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	t = s + 1
	R = *(*int32)(unsafe.Add(a, uint32(d)+244))
	if t < R {
		e = e + 4
		s = t
		goto k
	}
	goto b
	goto b
}
func Fn22517(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, d, r, s, e, t, u, v, f, g, w, x, y, h, i int32
	var j, z, A, c, B, C, D, k, l, E, F, G, H, I, J, n int32
	var K, o, L, p int32
	q = m.G0
	b = q - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if s != 0 {
		goto c
	}
	if d == 8 {
		goto b
	}
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 15
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f != 205 {
		goto e
	}
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if uint32(i) <= uint32(h) {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+424))
	k = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if k != 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = 15
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	m.T0[G].(func(*base.Module, int32))(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+424))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	n = J
k:
	m.T0[n].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, b+12, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = o + L
	p = o
l:
	m.G0 = b + 16
	return p
c:
	if uint32(d-9) < 4294967289 {
		goto d
	}
	goto b
a:
	return 0
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 20
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto f
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = 123
	z = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.T0[z].(func(*base.Module, int32, int32))(m, l0, -1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	p = 0
	goto l
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	m.T0[B].(func(*base.Module, int32))(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto i
j:
	n = k
	goto k
}
func Fn22556(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, e, d, v, w, x, y, f, g, h, i, z, A, B, C, D int32
	var E, F, j, b, k, l, q, G, n, H, o, r, I, J, c, K int32
	var s, L, N, O, P, Q, t, u int32
	if l4 <= 0 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		if p == 0 {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l0)+324))
			d = *(*int32)(unsafe.Add(a, uint32(l0)+456))
			v = *(*int32)(unsafe.Add(a, uint32(d)+32))
			w = *(*int32)(unsafe.Add(a, uint32(d)+28))
			x = *(*int32)(unsafe.Add(a, uint32(d)+24))
			y = *(*int32)(unsafe.Add(a, uint32(d)+20))
			f = l2
			g = l3
			h = l4
			for {
				i = f << 2
				z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
				A = *(*int32)(unsafe.Add(a, uint32(i+z)))
				B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				C = *(*int32)(unsafe.Add(a, uint32(B+i)))
				D = *(*int32)(unsafe.Add(a, uint32(l1)))
				E = *(*int32)(unsafe.Add(a, uint32(D+i)))
				F = *(*int32)(unsafe.Add(a, uint32(g)))
				j = A
				b = F
				k = C
				l = E
				q = p
				for {
					G = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
					n = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
					H = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
					o = 2
					r = H << (uint(o) % 32)
					I = *(*int32)(unsafe.Add(a, uint32(y+r)))
					J = int32(*(*uint8)(unsafe.Add(a, uint32(n+(e+I)))))
					*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(J)
					c = 1
					K = *(*int32)(unsafe.Add(a, uint32(w+r)))
					s = G << (uint(o) % 32)
					L = *(*int32)(unsafe.Add(a, uint32(v+s)))
					N = int32(*(*uint8)(unsafe.Add(a, uint32(n+(e+(K+L)>>16)))))
					*(*uint8)(unsafe.Add(a, uint32(b+c))) = uint8(N)
					O = *(*int32)(unsafe.Add(a, uint32(s+x)))
					P = int32(*(*uint8)(unsafe.Add(a, uint32(n+(e+O)))))
					Q = 255
					*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(Q)
					*(*uint8)(unsafe.Add(a, uint32(b+o))) = uint8(P)
					t = q - c
					if t != 0 {
						j = j + c
						b = b + 4
						k = k + c
						l = l + c
						q = t
						continue
					}
					break
					break
				}
				u = 1
				if 2 <= h {
					f = f + u
					g = g + 4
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
func Fn22558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, e, d, v, w, x, y, f, g, h, i, z, A, B, C, D int32
	var E, F, j, b, k, l, q, G, n, o, H, r, I, J, c, K int32
	var s, L, N, O, P, Q, t, u int32
	if l4 <= 0 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		if p == 0 {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l0)+324))
			d = *(*int32)(unsafe.Add(a, uint32(l0)+456))
			v = *(*int32)(unsafe.Add(a, uint32(d)+32))
			w = *(*int32)(unsafe.Add(a, uint32(d)+28))
			x = *(*int32)(unsafe.Add(a, uint32(d)+24))
			y = *(*int32)(unsafe.Add(a, uint32(d)+20))
			f = l2
			g = l3
			h = l4
			for {
				i = f << 2
				z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
				A = *(*int32)(unsafe.Add(a, uint32(i+z)))
				B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				C = *(*int32)(unsafe.Add(a, uint32(B+i)))
				D = *(*int32)(unsafe.Add(a, uint32(l1)))
				E = *(*int32)(unsafe.Add(a, uint32(D+i)))
				F = *(*int32)(unsafe.Add(a, uint32(g)))
				j = A
				b = F
				k = C
				l = E
				q = p
				for {
					G = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
					n = 2
					o = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
					H = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
					r = H << (uint(n) % 32)
					I = *(*int32)(unsafe.Add(a, uint32(y+r)))
					J = int32(*(*uint8)(unsafe.Add(a, uint32(o+(e+I)))))
					*(*uint8)(unsafe.Add(a, uint32(b+n))) = uint8(J)
					c = 1
					K = *(*int32)(unsafe.Add(a, uint32(w+r)))
					s = G << (uint(n) % 32)
					L = *(*int32)(unsafe.Add(a, uint32(v+s)))
					N = int32(*(*uint8)(unsafe.Add(a, uint32(o+(e+(K+L)>>16)))))
					*(*uint8)(unsafe.Add(a, uint32(b+c))) = uint8(N)
					O = *(*int32)(unsafe.Add(a, uint32(s+x)))
					P = int32(*(*uint8)(unsafe.Add(a, uint32(o+(e+O)))))
					Q = 255
					*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(Q)
					*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(P)
					t = q - c
					if t != 0 {
						j = j + c
						b = b + 4
						k = k + c
						l = l + c
						q = t
						continue
					}
					break
					break
				}
				u = 1
				if 2 <= h {
					f = f + u
					g = g + 4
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
func Fn22559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, e, d, v, w, x, y, f, g, h, i, z, A, B, C, D int32
	var E, F, j, b, k, l, q, G, n, H, o, r, I, J, K, s int32
	var L, N, O, P, Q, c, t, u int32
	if l4 <= 0 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		if p == 0 {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l0)+324))
			d = *(*int32)(unsafe.Add(a, uint32(l0)+456))
			v = *(*int32)(unsafe.Add(a, uint32(d)+32))
			w = *(*int32)(unsafe.Add(a, uint32(d)+28))
			x = *(*int32)(unsafe.Add(a, uint32(d)+24))
			y = *(*int32)(unsafe.Add(a, uint32(d)+20))
			f = l2
			g = l3
			h = l4
			for {
				i = f << 2
				z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
				A = *(*int32)(unsafe.Add(a, uint32(i+z)))
				B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				C = *(*int32)(unsafe.Add(a, uint32(B+i)))
				D = *(*int32)(unsafe.Add(a, uint32(l1)))
				E = *(*int32)(unsafe.Add(a, uint32(D+i)))
				F = *(*int32)(unsafe.Add(a, uint32(g)))
				j = A
				b = F
				k = C
				l = E
				q = p
				for {
					G = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
					n = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
					H = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
					o = 2
					r = H << (uint(o) % 32)
					I = *(*int32)(unsafe.Add(a, uint32(y+r)))
					J = int32(*(*uint8)(unsafe.Add(a, uint32(n+(e+I)))))
					*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(J)
					K = *(*int32)(unsafe.Add(a, uint32(w+r)))
					s = G << (uint(o) % 32)
					L = *(*int32)(unsafe.Add(a, uint32(v+s)))
					N = int32(*(*uint8)(unsafe.Add(a, uint32(n+(e+(K+L)>>16)))))
					*(*uint8)(unsafe.Add(a, uint32(b+o))) = uint8(N)
					O = *(*int32)(unsafe.Add(a, uint32(s+x)))
					P = int32(*(*uint8)(unsafe.Add(a, uint32(n+(e+O)))))
					Q = 255
					*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(Q)
					c = 1
					*(*uint8)(unsafe.Add(a, uint32(b+c))) = uint8(P)
					t = q - c
					if t != 0 {
						j = j + c
						b = b + 4
						k = k + c
						l = l + c
						q = t
						continue
					}
					break
					break
				}
				u = 1
				if 2 <= h {
					f = f + u
					g = g + 4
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
func Fn22560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, e, d, v, w, x, y, f, g, h, i, z, A, B, C, D int32
	var E, F, j, b, k, l, q, G, c, n, H, o, r, I, J, K int32
	var s, L, N, O, P, Q, t, u int32
	if l4 <= 0 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		if p == 0 {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l0)+324))
			d = *(*int32)(unsafe.Add(a, uint32(l0)+456))
			v = *(*int32)(unsafe.Add(a, uint32(d)+32))
			w = *(*int32)(unsafe.Add(a, uint32(d)+28))
			x = *(*int32)(unsafe.Add(a, uint32(d)+24))
			y = *(*int32)(unsafe.Add(a, uint32(d)+20))
			f = l2
			g = l3
			h = l4
			for {
				i = f << 2
				z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
				A = *(*int32)(unsafe.Add(a, uint32(i+z)))
				B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				C = *(*int32)(unsafe.Add(a, uint32(B+i)))
				D = *(*int32)(unsafe.Add(a, uint32(l1)))
				E = *(*int32)(unsafe.Add(a, uint32(D+i)))
				F = *(*int32)(unsafe.Add(a, uint32(g)))
				j = A
				b = F
				k = C
				l = E
				q = p
				for {
					G = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
					c = 1
					n = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
					H = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
					o = 2
					r = H << (uint(o) % 32)
					I = *(*int32)(unsafe.Add(a, uint32(y+r)))
					J = int32(*(*uint8)(unsafe.Add(a, uint32(n+(e+I)))))
					*(*uint8)(unsafe.Add(a, uint32(b+c))) = uint8(J)
					K = *(*int32)(unsafe.Add(a, uint32(w+r)))
					s = G << (uint(o) % 32)
					L = *(*int32)(unsafe.Add(a, uint32(v+s)))
					N = int32(*(*uint8)(unsafe.Add(a, uint32(n+(e+(K+L)>>16)))))
					*(*uint8)(unsafe.Add(a, uint32(b+o))) = uint8(N)
					O = *(*int32)(unsafe.Add(a, uint32(s+x)))
					P = int32(*(*uint8)(unsafe.Add(a, uint32(n+(e+O)))))
					Q = 255
					*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(Q)
					*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(P)
					t = q - c
					if t != 0 {
						j = j + c
						b = b + 4
						k = k + c
						l = l + c
						q = t
						continue
					}
					break
					break
				}
				u = 1
				if 2 <= h {
					f = f + u
					g = g + 4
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
func Fn22608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
func Fn22723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, c, p, j, d, q, r, G, e, k, s, t, u, v int32
	var w, H, f, l, x, y, z, n, A, B, C, I, g, o, D, E int32
	var F int32
	h = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if b <= h {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	p = 1
	j = c << (uint(p) % 32)
	if b != p {
		goto c
	}
	A = h
d:
	if c == 0 {
		goto a
	}
	B = A << 2
	C = *(*int32)(unsafe.Add(a, uint32(i+B)))
	I = *(*int32)(unsafe.Add(a, uint32(B+l2)))
	g = C
	o = I
e:
	D = 2
	E = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	*(*uint16)(unsafe.Add(a, uint32(g+D))) = uint16(E)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(E)
	F = g + 4
	if uint32(F) < uint32(C+j) {
		g = F
		o = o + D
		goto e
	}
a:
	return
c:
	d = h
f:
	if c == 0 {
		goto b
	}
	q = d << 2
	r = *(*int32)(unsafe.Add(a, uint32(i+q)))
	G = *(*int32)(unsafe.Add(a, uint32(q+l2)))
	e = r
	k = G
g:
	s = 2
	t = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	*(*uint16)(unsafe.Add(a, uint32(e+s))) = uint16(t)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(t)
	u = e + 4
	if uint32(u) < uint32(r+j) {
		e = u
		k = k + s
		goto g
	}
	if c == 0 {
		goto b
	}
	v = (d | 1) << 2
	w = *(*int32)(unsafe.Add(a, uint32(i+v)))
	H = *(*int32)(unsafe.Add(a, uint32(v+l2)))
	f = w
	l = H
h:
	x = 2
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	*(*uint16)(unsafe.Add(a, uint32(f+x))) = uint16(y)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(y)
	z = f + 4
	if uint32(z) < uint32(w+j) {
		f = z
		l = l + x
		goto h
	}
b:
	n = d + 2
	if n != b&2147483646 {
		d = n
		goto f
	}
	if b&1 == 0 {
		goto a
	}
	A = n
	goto d
}
func Fn22929(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn22974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int64 {
	a := m.M
	var d, I, c int64
	var J, b, K, o, u, L, v, N, g, w, O, P, Q, R, S, T int32
	var U, V, W, e, X, Y, Z, x, p, q, aa, f, ab, ac, h, ad int32
	var y, ae, r, i, af, z, ag, j, k, ah, A, ai, s, l, aj, B int32
	var ak, n, C, D, E, t, al, am, an, ao, ap, aq, ar, as, at, F int32
	var G, H int32
	d = 0
	J = m.G0
	b = J - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	K = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < K {
		c = d
		goto a
	}
	if uint32(l2) < 12 {
		goto c
	}
	o = 12
	u = b + 40
	if 0 <= l2 {
		goto e
	}
	v = 1
	N = base.I32_div_s(l2+v, o)
	g = N - v
f:
	if u != 0 {
		goto g
	}
h:
	w = l1 + g
	*(*int32)(unsafe.Add(a, uint32(b+44))) = w
	if base.B2i32(g < 0)^base.B2i32(w < l1) == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	c = d
a:
	m.G0 = b + 48
	return c
c:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+232))
	m.T0[P].(func(*base.Module, int32, int32, int32))(m, b+28, l0, l4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < R {
		c = d
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+44))
	T = Fn22976(m, b+28, S, l4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+28))
	W = *(*int32)(unsafe.Add(a, uint32(b)+40))
	e = Fn22975(m, V, base.F64_convert_i32_s(T+W*29), 1, l4)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < Y {
		c = d
		goto a
	}
	Z = m.G0
	x = 16
	p = Z - x
	m.G0 = p
	q = 0
	aa = m.G0
	f = aa - x
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	ab = *(*int32)(unsafe.Add(a, uint32(l4)))
	if q < ab {
		t = q
		goto d
	}
	ac = Fn25788(m, e, 719162, f+12)
	a = m.M
	if ac != 0 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if 0 <= h {
		goto j
	}
	y = -1
	ae = base.I32_div_u_s(h^y, int32(146097))
	r = ae ^ y
k:
	i = r*-146097 + h
	if 0 <= i {
		goto l
	}
	z = -1
	ag = base.I32_div_u_s(i^z, int32(36524))
	j = ag ^ z
m:
	k = j*-36524 + i
	if 0 <= k {
		goto n
	}
	A = -1
	ai = base.I32_div_u_s(k^A, int32(1461))
	s = ai ^ A
o:
	l = s*-1461 + k
	if 0 <= l {
		goto p
	}
	B = -1
	ak = base.I32_div_u_s(l^B, int32(365))
	n = ak ^ B
q:
	C = 4
	D = base.B2i32(j != C) & base.B2i32(n != C)
	if D != 0 {
		goto r
	}
	E = 366
s:
	*(*uint16)(unsafe.Add(a, uint32(p+14))) = uint16(E)
	t = j*100 + r*400 + s<<2 + n + D
d:
	m.G0 = f + 16
	m.G0 = p + 16
	Fn22977(m, b+12, b+28, t, e, l4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < am {
		c = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if an == ao-1 {
		goto t
	}
u:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ar = Fn22975(m, aq, base.F64_convert_i32_s(e+25), 1, l4)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < at {
		c = d
		goto a
	}
	F = ar
v:
	G = F - 1
	H = G + 2440588
	*(*int32)(unsafe.Add(a, uint32(b+8))) = H
	if 0^base.B2i32(H < G) != 0 {
		goto w
	}
	I = int64(*(*int32)(unsafe.Add(a, uint32(b)+8)))
	c = I
	goto a
e:
	L = base.I32_div_s(l2, o)
	g = L
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(u))) = l2 - o*g
	goto h
b:
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	t = q
	goto d
j:
	ad = base.I32_div_u_s(h, int32(146097))
	r = ad
	goto k
l:
	af = base.I32_div_u_s(i, int32(36524))
	j = af
	goto m
n:
	ah = base.I32_div_u_s(k, int32(1461))
	s = ah
	goto o
p:
	aj = base.I32_div_u_s(l, int32(365))
	n = aj
	goto q
r:
	E = n*65171 + l + 1
	goto s
t:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if ap == l3 {
		F = e
		goto v
	}
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	c = d
	goto a
}
func Fn22975(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) int32 {
	a := m.M
	var g, o, b, p, c, q, r, s, t, u, v, k, w, d, x, y int32
	var z, A, B, C, D, E, h int32
	var i, l, e, F, j, f float64
	var n int64
	g = 0
	o = m.G0
	b = o - 80
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l3)))
	if g < p {
		h = g
		goto c
	}
	i = base.F64_mul(l1, float64(8.64e+07))
	c = b + 8
	if l0 != 0 {
		goto d
	}
	l = base.F64_add(i, float64(-2.88e+07))
e:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = n
	*(*float64)(unsafe.Add(a, uint32(c))) = l
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = n
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(k)
	e = math.Float64frombits(uint64(0x7ff8000000000000))
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*float64)(unsafe.Add(a, uint32(b))) = float64(0)
	w = m.G0
	d = w - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 23889036
	F = *(*float64)(unsafe.Add(a, uint32(b)))
	j = Fn22957(m, c, d+12, F, float64(29.530588853), l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.G0 = d + 16
	y = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < y {
		f = float64(0)
		goto b
	}
	if l0 != 0 {
		goto f
	}
	f = base.F64_floor(base.F64_div(base.F64_add(j, float64(2.88e+07)), float64(8.64e+07)))
b:
	h = base.I32_trunc_sat_f64_s(f)
c:
	m.G0 = b + 80
	return h
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+24))
	m.T0[r].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, l0, i, 0, b+8, b, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < t {
		h = g
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = base.F64_sub(i, base.F64_convert_i32_s(u+v))
	goto e
a:
	return 0
f:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+24))
	m.T0[A].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, l0, j, 0, b+76, b+72, l3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < C {
		f = float64(0)
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = base.F64_floor(base.F64_div(base.F64_add(j, base.F64_convert_i32_s(D+E)), float64(8.64e+07)))
	goto b
}
func Fn23136(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	a := m.M
	var s, b, l, t, u, v, w, i, n, c, x, d, k, j, y, o int32
	var z, A, B, C, p, D, E, F, e, f, q, g, G, r, H, I int32
	var J, K, L int32
	var h int64
	_, _, _ = x, I, K
	s = m.G0
	b = s - 400
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if l == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if u != -1 {
		goto c
	}
	if 4294967294 < uint64(l1+2147483647) {
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[14]))))
	if v&1 == 0 {
		goto c
	}
	Fn23130(m, l0, base.I32_wrap_i64(l1), base.I32_wrap_i64(int64(uint64(l1)>>63)), l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	m.G0 = b + 400
	return l2
e:
	Fn26696(m, l2)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto d
	}
a:
	return 0
c:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = i
	n = 8
	c = b + n
	*(*int32)(unsafe.Add(a, uint32(c))) = 23897712
	x = Fn23272(m, b+12)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = i
	*(*uint8)(unsafe.Add(a, uint32(c)+148)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = b + 160
	*(*uint8)(unsafe.Add(a, uint32(c)+136)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(c))) = 23913396
	d = b + 296
	h = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = h
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(k)
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(k)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = h
	*(*uint16)(unsafe.Add(a, uint32(d)+56)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(d))) = 23910404
	j = b + 360
	y = 17
	*(*uint8)(unsafe.Add(a, uint32(j)+10)) = uint8(y)
	o = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+8)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(j))) = 23905156
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = 9357320
	Fn23613(m, d, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Fn23654(m, A+752, c, b+380)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if 0 < C {
		goto b
	}
	p = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 0
	E = Fn23298(m, c, l3, b+380)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if p < 0 {
		goto f
	}
	e = p >> 5
g:
	if e == 0 {
		goto b
	}
	if E == 0 {
		goto b
	}
	f = b + 384
	q = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(f))) = 23897860
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	if e == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	G = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if G == -1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if r == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e + r
	H = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = H + e
b:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 24309368
	I = Fn23295(m, c, b+384, b+380)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn23827(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto d
f:
	e = D
	goto g
}
func Fn23275(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, c, r, s, t, u, v, w, x, y, b, d, e, z, f, A int32
	var g, B, C, h, D, E, F, i, G, H, j, I, J, K, k, l int32
	var n, L, N, o, O, P, p int32
	var Q int64
	q = m.G0
	c = q - 144
	m.G0 = c
	if l0 == l1 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if r == 1 {
		goto e
	}
f:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if y != 0 {
		goto g
	}
	b = 40
h:
	d = b << 1
	if 41 <= b {
		goto i
	}
	if d == 0 {
		goto c
	}
	i = 4
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if H != 0 {
		goto j
	}
	j = l1 + i
k:
	l = l0 + i
	n = j
l:
	if d == 0 {
		goto c
	}
	base.MemoryCopy(m, l, n, d)
c:
	if b == 0 {
		goto d
	}
	if b == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if N != 0 {
		goto m
	}
	o = l0 + 84
n:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if P != 0 {
		goto o
	}
	p = l1 + 84
p:
	base.MemoryCopy(m, o, p, b)
d:
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+124))
	*(*int64)(unsafe.Add(a, uint32(l0)+124)) = Q
b:
	m.G0 = c + 144
	return
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn25474(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Fn25474(m, u)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		w = 0
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(w)
		goto f
	}
a:
	return
g:
	b = x
	goto h
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = f
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if K != 0 {
		goto r
	}
	k = l1 + 4
s:
	l = e
	n = k
	goto l
i:
	e = Fn25472(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = Fn25472(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if f != 0 {
		goto t
	}
	g = 0
u:
	if g != 0 {
		goto q
	}
	Fn25474(m, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn25474(m, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = c + 12
	*(*int64)(unsafe.Add(a, uint32(h)+124)) = 20
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(D)
	Fn23275(m, l0, c+12)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn23273(m, c+12)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
t:
	g = e
	goto u
j:
	j = G
	goto k
r:
	k = J
	goto s
m:
	o = L
	goto n
o:
	p = O
	goto p
}
func Fn23298(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, A, b, c, B, g, C, D, E, F, G, H, I, d, p, h int32
	var q, r, J, K, s, t, f, i, u, v, j, w, k, x, y, z int32
	var l, n int32
	var o int64
	e = 0
	A = m.G0
	b = A - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c == -1 {
		n = e
		goto a
	}
	if 14 <= uint32(c) {
		goto e
	}
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(B)
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	g = 2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	E = Fn23297(m, l0, b, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto f
	}
	if E != 0 {
		goto g
	}
	if c != 1 {
		l = e
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if I != 0 {
		l = e
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if p <= 0 {
		k = d
		goto c
	}
	h = p + d
	q = d + 1
	if q < h {
		goto h
	}
	r = q
i:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if K != 0 {
		goto j
	}
	s = l0 + 88
k:
	t = 0
	f = d
l:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f+s))))
	switch i - 32 {
	case 0, 6:
		j = 1
		goto d
	default:
	}
	u = base.B2i32(i == 34)
	if i == 34 {
		j = u
		goto d
	}
	v = 1
	if (t^v)&v == 0 {
		k = f
		goto c
	}
	j = u
d:
	w = f + 1
	if w < h {
		t = j
		f = w
		goto l
	}
	k = r
c:
	x = k - d
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	y = x
	z = 0
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = y
	l = z
b:
	n = l
a:
	m.G0 = b + 32
	return n
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	n = e
	goto a
f:
	return 0
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = G
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = H
	z = 1
	goto m
h:
	r = h
	goto i
j:
	s = J
	goto k
}
func Fn23532(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = Fn26433(m, 15621, 15622, 16072, b+12)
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
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = 15819
	F = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	r = F
k:
	Fn26448(m, r, d, e, b+12)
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
	Fn26450(m, u, d, 1, b+12)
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
	t = Fn26433(m, 15621, 15622, 0, b+12)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = t
	u = t
	goto n
}
func Fn23559(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, y, b, z, A, n, o, f, g, B, j, k, C, l, p, c int32
	var q, r, s, e, d, D, E, F, G, H, I, J, K, t, L, N int32
	var O, P, Q, R, S, T, h, u, v, U, w, x, V, W, X int32
	_, _, _, _, _, _, _, _ = E, G, I, L, O, Q, S, W
	i = 0
	y = m.G0
	b = y - 16
	m.G0 = b
	z = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if n < i {
		goto g
	}
	o = n >> 5
h:
	if o <= 0 {
		goto d
	}
	f = i
	g = i
i:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if j < 0 {
		goto j
	}
	k = j >> 5
k:
	if uint32(k) <= uint32(g) {
		e = 65535
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if j&2 != 0 {
		goto l
	}
	l = C
m:
	p = l + g<<1
	c = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if c&63488 != 55296 {
		e = c
		goto b
	}
	if c&1024 == 0 {
		goto n
	}
	if g <= 0 {
		e = c
		goto b
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(p-2))))
	if s&64512 != 55296 {
		e = c
		goto b
	}
	e = c + s<<10 - 56613888
b:
	d = e
o:
	switch d - 37 {
	case 0, 6, 8:
		goto e
	case 1, 3, 4, 5, 7:
		goto f
	case 2:
		goto p
	default:
	}
	if d == 164 {
		goto e
	}
	if d != 8240 {
		goto f
	}
e:
	if f == 0 {
		goto q
	}
	I = Fn26725(m, l0, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	h = f
c:
	if uint32(d) < 65536 {
		goto r
	}
	u = 2
s:
	v = u + g
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if w < 0 {
		goto t
	}
	x = w >> 5
u:
	if v < x {
		f = h
		g = v
		goto i
	}
	if h == 0 {
		goto d
	}
	V = 39
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(V)
	W = Fn26695(m, l0, b+14, 0, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	m.G0 = b + 16
	return
g:
	o = A
	goto h
p:
	S = Fn26695(m, l0, 23908462, 0, -1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 23908462
	h = f
	goto c
f:
	if f == 2 {
		goto v
	}
	Q = Fn26725(m, l0, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	h = f
	goto c
j:
	k = B
	goto k
l:
	l = l1 + 6
	goto m
n:
	q = g + 1
	if q == k {
		e = c
		goto b
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l+q<<1))))
	if r&64512 != 56320 {
		e = c
		goto b
	}
	d = c<<10 + r - 56613888
	goto o
q:
	D = 39
	*(*uint16)(unsafe.Add(a, uint32(b)+10)) = uint16(D)
	E = Fn26695(m, l0, b+10, 0, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn26725(m, l0, d)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		h = 2
		goto c
	}
a:
	return
v:
	K = 39
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(K)
	t = 0
	L = Fn26695(m, l0, b+12, t, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn26725(m, l0, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	h = t
	goto c
r:
	u = 1
	goto s
t:
	x = U
	goto u
}
func Fn23666(m *base.Module, l0 int32, l1 int64, l2 int32) {
	a := m.M
	var b, A, h, B, C, c, n, o, p, i, d, D, e, E, F, G int32
	var j, k, q, r, l, s, t, H, u, v, w, f, x, I, y, g int32
	var z, J, K, L, N, O, P int32
	_ = N
	b = 0
	A = m.G0
	h = A - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 40
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0))) = l0 + 9
	Fn25468(m, l0, l1, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if uint64(l1) < 1001 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < C {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if c <= 0 {
		goto d
	}
	n = c & 3
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 4 <= uint32(c) {
		goto e
	}
	q = b
	r = b
f:
	l = r + o
	s = q
	t = n
g:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	u = s + base.B2i32(H == 48)
	v = 1
	w = t - v
	if w != 0 {
		l = l + v
		s = u
		t = w
		goto g
	}
	f = u
c:
	if f != c-1 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if I != 49 {
		goto a
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = y
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(y)
	g = h + 8
	z = 8876699
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	J = Fn28022(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = J
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	L = *(*int32)(unsafe.Add(a, uint32(g)+4))
	N = Fn25464(m, l0, K, L, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	Fn25468(m, l0, base.I64_extend_i32_s(f), l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
a:
	m.G0 = h + 16
	return
b:
	return
d:
	f = b
	goto c
e:
	p = b
	i = b
h:
	d = i + o
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	e = 48
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	j = p + base.B2i32(D == e) + base.B2i32(E == e) + base.B2i32(F == e) + base.B2i32(G == e)
	k = i + 4
	if c&2147483644 != k {
		p = j
		i = k
		goto h
	}
	if n == 0 {
		f = j
		goto c
	}
	q = j
	r = k
	goto f
}
func Fn23757(m *base.Module, l0 int32) int32 {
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
	V = Fn28009(m, A, z, h<<1)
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
	Y = Fn26703(m, c, 0, d+12, o)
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
	ag = Fn28009(m, L, K, q<<1)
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
	ak = Fn26714(m, c)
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
func Fn23868(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	al = Fn26720(m, l0+4, l1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+400)) = l0 + 72
	Fn23869(m, l0, l2)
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
	Fn23869(m, l0, l2)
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
func Fn24157(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, g, k, A, l, B, b, n, o, p, q, r int64
	var e, s, t, u, C, D, v, E, F, G, H, I, c, J, K, L int32
	var N, O, h, w, P, Q, x, i, f, d, y, z, R int32
	j = base.I64_extend_i32_s(l1)
	g = j*33 - 64294557
	k = 12053
	if 0 <= g {
		goto c
	}
	l = 1
	B = base.I64_div_s(g+l, k)
	b = B - l
d:
	if uint64(b-2147483647) <= 18446744069414584319 {
		goto e
	}
	n = b + 1
	e = base.I32_wrap_i64(n)
	s = e << 3
	t = s + 21
	u = 33
	if 0 <= t {
		goto f
	}
	D = base.I32_div_s(s+22, u)
	v = D - 1
g:
	o = base.I64_extend_i32_u(v) + b*365
	E = int32(*(*uint8)(unsafe.Add(a, _consts[131])))
	if E != 0 {
		goto h
	}
	p = 0
i:
	if p <= b {
		goto j
	}
	q = o
k:
	c = base.I32_wrap_i64(j - 1948320 - q)
	if c == 365 {
		goto l
	}
	if 215 < c {
		goto a
	}
	h = c
	w = e
m:
	P = base.I32_div_s(h, int32(31))
	x = h
	i = w
	f = P
n:
	d = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+100)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*uint8)(unsafe.Add(a, uint32(l0)+119)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = i
	y = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+101)) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	*(*uint8)(unsafe.Add(a, uint32(l0)+123)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = f
	*(*uint16)(unsafe.Add(a, uint32(l0)+105)) = uint16(y)
	z = x + d
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = z
	R = int32(*(*int16)(unsafe.Add(a, uint32(f<<(uint(d)%32))+uint32(_consts[132]))))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = z - R
	return
c:
	A = base.I64_div_s(g, k)
	b = A
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	return
f:
	C = base.I32_div_s(t, u)
	v = C
	goto g
a:
	Q = base.I32_div_u_s(c-6, int32(30))
	x = c
	i = e
	f = Q
	goto n
h:
	p = 1502
	goto i
j:
	F = Fn24152(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = Fn26618(m, F, base.I32_wrap_i64(b))
	a = m.M
	I = m.ExcPending
	if I == 0 {
		q = o - base.I64_extend_i32_u(base.B2i32(H != 0))
		goto k
	}
b:
	return
l:
	J = int32(*(*uint8)(unsafe.Add(a, _consts[131])))
	if J != 0 {
		goto o
	}
	r = 0
p:
	if n < r {
		goto a
	}
	K = Fn24152(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	N = Fn26618(m, K, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N == 0 {
		goto a
	}
	h = 0
	w = base.I32_wrap_i64(b) + 2
	goto m
o:
	r = 1502
	goto p
}
func Fn24460(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	E = Fn27102(m, l0+472, d+1, l2)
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
	Fn27093(m, l0+452, d, x^-1, l2)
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
func Fn24605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, o, p, c, q, r, h, d, s, t, u, v, w, x, i int32
	var y, z, A, B, C, j, D, k, E, F, G, H, l, e, I, f int32
	var J, n, K, L, N, O int32
	_, _ = K, N
	g = m.G0
	b = g + -64
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+24))
	c = Fn25753(m, p, l1, l2, 0, l4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < r {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if 0 < h {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s <= d {
		goto e
	}
	i = d
f:
	y = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(i+y))) = uint8(z)
g:
	A = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = A + 1
h:
	if l1 == c {
		goto i
	}
	B = Fn24565(m, 0, l1, (c-l1)>>1, l3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = B
j:
	if l2 != 0 {
		goto k
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if D == 0 {
		goto b
	}
	k = -1
l:
	E = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309316
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+24))
	Fn25754(m, G, c, l2, b, k, l4)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	e = base.I32_extend16_s(l)
	if l&17 != 0 {
		f = 0
		goto c
	}
	if e&2 != 0 {
		f = g + -58
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = I
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e < 0 {
		goto m
	}
	n = e >> 5
n:
	K = Fn24565(m, j, f, n, l3)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn26714(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	m.G0 = b - -64
	return
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = h - 1
	goto h
e:
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+24))
	v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l3, 1, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	i = x
	goto f
i:
	j = 0
	goto j
k:
	if l2 == c {
		goto b
	}
	k = (l2 - c) >> 1
	goto l
m:
	n = J
	goto n
}
func Fn24780(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, X, b, Y, Z, l, C, aa, D, n, o, c, ab, ac, ad, ae int32
	var af, ag, p, E, q, ah, j, ai, r, s, aj, e, F, t, G, ak int32
	var u, k, v, H, I, J, d, al, K, w, am, f, an, x, y, L int32
	var N, z, O, A, P, Q, R, S, T, g, U, h, ao, V, W, i int32
	var ap, aq int32
	_, _ = ao, ap
	B = 0
	X = m.G0
	b = X - 80
	m.G0 = b
	Y = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(Y)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24309316
	if l0 == B {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	l = Z
e:
	C = -1
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aa {
		i = C
		goto a
	}
	if l <= 0 {
		i = C
		goto a
	}
	D = 2147483647
	n = l
	o = B
f:
	c = int32(uint32(n+o) >> 1)
	if c == D {
		goto g
	}
	ab = Fn26849(m, l0, c, b+12, l2)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ad {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn26706(m, b+16, 1, b+8, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	p = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+20)))
	if E&1 != 0 {
		goto i
	}
	q = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p < q {
		goto j
	}
	j = p >> 5
k:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+32))
	r = base.I32_extend16_s(E)
	if r&2 != 0 {
		goto l
	}
	s = ai
m:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if r < 0 {
		goto n
	}
	e = r >> 5
o:
	F = 0
	if F < e {
		goto p
	}
	t = F
q:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if G&1 != 0 {
		g = 255
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = base.I32_extend16_s(G)
	if u < 0 {
		goto r
	}
	k = u >> 5
s:
	if q < k {
		goto t
	}
	v = k
u:
	H = k - v
	if j < H {
		goto v
	}
	I = H
w:
	J = 0
	if J <= j {
		goto x
	}
	d = J
y:
	if s == 0 {
		goto z
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	K = e & (e >> 31) << 1
	w = s + K
	if t < 0 {
		goto A
	}
	f = t
B:
	an = base.B2i32(d < f)
	x = base.B2i32(f < d) - an
	if d < f {
		goto C
	}
	y = f
D:
	if y <= 0 {
		g = x
		goto b
	}
	if u&2 != 0 {
		goto E
	}
	L = al
F:
	N = v<<1 + L
	if N == w {
		g = x
		goto b
	}
	z = N
	O = y + 1
	A = w
G:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if P == Q {
		goto H
	}
	g = int32(uint32(P-Q)>>15) | 1
b:
	U = base.I32_extend8_s(g)
I:
	h = U
J:
	ao = base.B2i32(h < 0)
	if h < 0 {
		goto K
	}
	V = c
L:
	if h < 0 {
		goto M
	}
	W = n
N:
	if h != 0 {
		D = c
		n = W
		o = V
		goto f
	}
	i = c
a:
	ap = Fn26714(m, b+16)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	m.G0 = b + 80
	return i
d:
	l = 0
	goto e
g:
	i = -1
	goto a
c:
	return 0
h:
	i = -1
	goto a
i:
	h = (p ^ -1) & 1
	goto J
j:
	j = ah
	goto k
l:
	s = b + 22
	goto m
n:
	e = aj
	goto o
p:
	t = e
	goto q
r:
	k = ak
	goto s
t:
	v = q
	goto u
v:
	I = j
	goto w
x:
	d = I
	goto y
z:
	U = base.I32_extend8_s(base.B2i32(d != 0))
	goto I
A:
	am = Fn26959(m, w+K)
	a = m.M
	f = am
	goto B
C:
	y = d
	goto D
E:
	L = l1 + 6
	goto F
H:
	R = 2
	S = 1
	T = O - S
	if S < T {
		z = z + R
		O = T
		A = A + R
		goto G
	}
	g = x
	goto b
K:
	V = o
	goto L
M:
	W = c
	goto N
}
func Fn25056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aA = Fn25052(m, l0, l1, l2, l3)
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
	aL = Fn23674(m, c+16)
	a = m.M
	aM = Fn26034(m, c+8, aL)
	a = m.M
	a5 = *(*int64)(unsafe.Add(a, uint32(aM)))
	*(*int64)(unsafe.Add(a, uint32(c))) = a5
	E = Fn25040(m, l2, c, l3)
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
	G = 9357320
x:
	aO = Fn26034(m, h, G)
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
	aX = Fn23674(m, d+16)
	a = m.M
	aY = Fn26034(m, d+8, aX)
	a = m.M
	a7 = *(*int64)(unsafe.Add(a, uint32(aY)))
	*(*int64)(unsafe.Add(a, uint32(d))) = a7
	H = Fn25040(m, l2, d, l3)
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
	J = 9357320
B:
	a0 = Fn26034(m, j, J)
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
	Fn25055(m, g, l0, l2, l3)
	a = m.M
	Fn25055(m, b+8, l1, l2, l3)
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
	ba = *(*float64)(unsafe.Add(a, uint32(C)+uint32(_consts[133])))
	aa = p >> 31
	ah = Fn27915(m, ba, base.F64_convert_i32_u(p^aa-aa))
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
	bd = *(*float64)(unsafe.Add(a, uint32(D)+uint32(_consts[133])))
	ac = s >> 31
	ao = Fn27915(m, bd, base.F64_convert_i32_u(s^ac-ac))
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
func Fn25097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	c = Fn25472(m, 360)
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
	Fn26066(m, c, n, u, l1, l4)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309316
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
	v = Fn26718(m, b, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if v == 0 {
		goto r
	}
	L = Fn26084(m, c, v, d, 3, l4)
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
	Fn26064(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < T {
		goto e
	}
	U = Fn25096(m, l0, b, l3, l4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
e:
	W = Fn26714(m, b)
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
	Fn26064(m, c)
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
	Fn26064(m, c)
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
func Fn25431(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, t, b, u, v, c, j, d, w, k, l, x, n, y, z, A int32
	var g, o, p, e, q, f, r, B, C, s, D, E, F, G int32
	var h int64
	_, _, _ = B, D, F
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < i {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if 0 < t {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b != u {
		goto e
	}
	if b != 0 {
		goto f
	}
	c = 1024
g:
	if 536870911 < uint32(c) {
		goto h
	}
	j = c << 3
i:
	d = Fn25472(m, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if d == 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if k <= 0 {
		goto c
	}
	l = k << 3
	if l == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryCopy(m, d, x, l)
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	z = *(*int32)(unsafe.Add(a, uint32(l3)))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = A
	o = z
	p = d
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g + 1
	if 0 < o {
		goto b
	}
	h = *(*int64)(unsafe.Add(a, uint32(l1)))
	e = base.I32_wrap_i64(int64(uint64(h) >> 32))
	if 65536 <= e {
		goto n
	}
	q = p + g<<3
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if 256 <= e {
		goto o
	}
	s = r
p:
	D = Fn25467(m, f, base.I32_extend8_s(e), l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(q))) = s
	F = Fn25464(m, f, base.I32_wrap_i64(h), e, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 30
	return
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = b
	o = i
	p = v
	goto m
f:
	c = b << 2
	goto g
h:
	j = -1
	goto i
a:
	return
k:
	Fn24939(m, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto l
n:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 8
	return
o:
	B = Fn25467(m, f, base.I32_extend8_s(base.I32_wrap_i64(int64(uint64(h)>>40))), l3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	s = r ^ -1
	goto p
}
func Fn25551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	aS = Fn28015(m, ae, 8549101)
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
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[134]))) = ah
	ai = Fn25472(m, ah<<(uint(ag)%32))
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[135]))) = ai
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
	a8 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[135])))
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
	aT = Fn28015(m, ae, 8549050)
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
func Fn25569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var r, b, s, c, t, u, v, f, w, g, h, i, j, d, x, k int32
	var e, l, y, z, A, B, C, D, E, F, G, H, n, I, o, p int32
	var J, K, L, N, O, P, Q, R, S, T, U, q, V, W, X, Y int32
	var Z int32
	_, _, _, _, _, _, _ = B, D, J, L, O, T, Y
	r = m.G0
	b = r - 80
	m.G0 = b
	s = Fn28015(m, l1, 8412208)
	a = m.M
	if s == 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	if Q != 513 {
		goto d
	}
	Fn25562(m, l0+44, 8448460, l1, l2, l3)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if S&1 != 0 {
		goto d
	}
	if l4 != 0 {
		goto b
	}
	T = Fn25566(m, l0, 5, l3)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return l3
g:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	c = Fn26705(m, b+12, l2, -1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = Fn26747(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = l0 + 4
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	switch w {
	case 0:
		e = 9357320
		goto c
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	y = Fn26392(m, u, l, 1, b+8, b+76)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if 0 < A {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if G&1 != 0 {
		goto k
	}
l:
	n = 0
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	o = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if o < n {
		goto m
	}
	p = o >> 5
n:
	J = Fn26711(m, l3, n, p, y, 0, F)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if l4 == 0 {
		goto o
	}
p:
	O = Fn26714(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
c:
	l = e
	goto e
h:
	e = l0 + 23
	goto c
i:
	g = *(*int32)(unsafe.Add(a, uint32(f)+28))
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if h != 0 {
		e = h
		goto c
	}
	i = 9357320
	j = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if j != 0 {
		goto q
	}
	d = i
r:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if x == 64 {
		goto s
	}
	k = d
t:
	l = k
	goto e
q:
	d = j
	goto r
s:
	k = i
	goto t
j:
	B = Fn26720(m, l3, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn26714(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
k:
	H = 2
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(H)
	goto l
m:
	p = I
	goto n
o:
	L = Fn25566(m, l0, 5, l3)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto p
d:
	q = l0 + 44
	V = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if V == 768 {
		goto u
	}
	Fn25562(m, q, 8545271, l1, l2, l3)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
f:
	if l4 != 0 {
		goto b
	}
	Y = Fn25566(m, l0, 5, l3)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
u:
	Fn25561(m, q, 8545271, l1, l2, l3)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn25578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	af = Fn28015(m, d, 8410798)
	a = m.M
	if af == 0 {
		e = 4
		goto a
	}
	ag = Fn28015(m, d, 8784608)
	a = m.M
	if ag == 0 {
		goto n
	}
	ah = Fn28015(m, d, 8551562)
	a = m.M
	if ah == 0 {
		goto o
	}
	ai = Fn28015(m, d, 8453792)
	a = m.M
	if ai == 0 {
		goto p
	}
	aj = Fn28015(m, d, 8395518)
	a = m.M
	if aj == 0 {
		goto q
	}
	ak = Fn28015(m, d, 8470767)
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
func Fn25676(m *base.Module, l0 int32, l1 int32) int32 {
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
	I = Fn28009(m, r, q, g<<1)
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
func Fn25924(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, q, D, E, F, r, s, t, u, G, H, I, J, K, L, g int32
	var v, w, x, h, i, j, d, b, y, k, N, O, P, l, n, z int32
	var e, Q, R, c, f, S, T, o, A, B, p int32
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(C)+4))
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+112))
	F = *(*int32)(unsafe.Add(a, uint32(E)+24))
	r = F + 3
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = r - 1
	if s < t {
		goto f
	}
g:
	return 0
f:
	u = s
h:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+112))
	I = *(*int32)(unsafe.Add(a, uint32(H)+28))
	if u < I {
		goto i
	}
	g = r
j:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = v
	x = v
k:
	h = x + 1
	if g <= h {
		B = h
		goto a
	}
	i = h
l:
	if q <= 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = i
	d = 1
n:
	b = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = d - 1
	if k < b {
		l = b
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if N <= k {
		l = b
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(y)+12))
	P = *(*int32)(unsafe.Add(a, uint32(O+k<<2)))
	l = P
b:
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	z = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e < 0 {
		c = b
		goto c
	}
	if z <= e {
		c = b
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)+16))
	R = *(*int32)(unsafe.Add(a, uint32(Q+e<<2)))
	c = R
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f < 0 {
		o = c
		goto d
	}
	if z <= f {
		o = c
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)+16))
	T = *(*int32)(unsafe.Add(a, uint32(S+f<<2)))
	o = T ^ c
d:
	A = o & 65535
	if A == 0 {
		goto o
	}
e:
	if A != 0 {
		w = e
		x = f
		goto k
	}
	return 1
i:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+112))
	L = *(*int32)(unsafe.Add(a, uint32(K)+28))
	g = L
	goto j
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = B
	p = w + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	if p < t {
		u = p
		goto h
	}
	goto g
m:
	j = i + 1
	if j < g {
		i = j
		goto l
	}
	B = j
	goto a
o:
	if d < q {
		d = d + 1
		goto n
	}
	goto e
	goto e
}
func Fn26023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	H = Fn26695(m, l3, v, 0, w)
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
	F = Fn26753(m, l3, e, s, u)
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
	B = Fn26753(m, l3, l4, n, p)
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
func Fn26540(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, c, b, f, g, h, l, e, n, q, i, j, r, s, o, t int32
	var u, v, w, d, p int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0))) = l1
		return 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = k
	h = 0
	b = f
	g = h
e:
	if l2 != 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	w = Fn28015(m, c, v)
	a = m.M
	d = w
a:
	if 0 <= d {
		goto g
	}
c:
	if g == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = b
	return 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	return 1
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if p != 0 {
		f = p
		h = b
		b = f
		g = h
		goto e
	}
	goto i
g:
	if d != 0 {
		goto b
	}
	return 0
f:
	l = Fn28022(m, c)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	n = Fn28022(m, e)
	a = m.M
	q = base.B2i32(l != 1)
	if l != 1 {
		goto d
	}
	if n != 1 {
		goto d
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if i == j {
		goto j
	}
	if i == 120 {
		goto b
	}
	if j == 120 {
		goto c
	}
	d = base.I32_extend8_s(i) - base.I32_extend8_s(j)
	goto a
d:
	if q == 0 {
		goto k
	}
	if n == 1 {
		goto l
	}
	o = Fn28015(m, c, e)
	a = m.M
	if o == 0 {
		goto m
	}
	t = Fn28015(m, e, 24308106)
	a = m.M
	if t == 0 {
		goto b
	}
	u = Fn28015(m, c, 24308106)
	a = m.M
	if u != 0 {
		d = o
		goto a
	}
	goto c
j:
	return 0
k:
	r = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	d = r - 117
	goto a
l:
	s = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	d = 117 - s
	goto a
m:
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = b
	return 1
}
func Fn26706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, r, f, g, h, s, t, u, v, w, i, j, k, x, y int32
	var z, A, l, n, o, B, C, e, p, D, b, q int32
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if c&16 == 0 {
		goto g
	}
h:
	return
g:
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d == 0 {
		goto i
	}
	if l3 < -1 {
		goto c
	}
	if base.B2i32(l1 == 0)&base.B2i32(l3 == -1) != 0 {
		goto c
	}
	if l1 == 0 {
		goto a
	}
	if l3 == -1 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(d+l3<<1))))
	if v == 0 {
		goto a
	}
c:
	if c&4 == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = w - 4
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j - k
	if j != k {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn25474(m, x-4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
d:
	z = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(z)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	return
i:
	if c&4 == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = r - 4
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	h = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g - h
	if g != h {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn25474(m, s-4)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
e:
	u = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(u)
	return
b:
	return
a:
	if c&4 == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = A - 4
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n - o
	if n != o {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn25474(m, B-4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
f:
	if l3 == -1 {
		goto j
	}
	b = l3
k:
	if b <= 1023 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	q = 65512
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + base.B2i32(l1 != 0)
	goto h
j:
	e = 0
n:
	p = e + 2
	D = int32(*(*uint16)(unsafe.Add(a, uint32(d+e))))
	if D != 0 {
		e = p
		goto n
	}
	b = (p - 2) >> 1
	goto k
l:
	q = b<<5 | 8
	goto m
}
func Fn26964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, g, t, u, v, w, x, y, z, h, A, B, i, C, I, c int32
	var j, D, J, d, K, k, l, n, E, o, F, G, p, H, q, r int32
	var f, s, e int32
	b = 0
	if l0 == b {
		e = b
		goto a
	}
	if l1 < -1 {
		e = b
		goto a
	}
	if l2 == 0 {
		e = b
		goto a
	}
	if l3 < -1 {
		e = b
		goto a
	}
	if l3&l1 < 0 {
		goto e
	}
	if l1 < 0 {
		goto f
	}
	c = l1
g:
	if l3 < 0 {
		goto h
	}
	d = l3
i:
	K = base.B2i32(c < d)
	k = base.B2i32(d < c) - K
	if l0 == l2 {
		f = k
		goto b
	}
	if c < d {
		goto j
	}
	l = d
k:
	if l == 0 {
		f = k
		goto b
	}
	n = l2
	E = l << 1
	o = l0
l:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if F == G {
		goto m
	}
	q = G
	r = F
c:
	f = r&65535 - q
b:
	s = f
d:
	e = s
a:
	return e
e:
	if l0 == l2 {
		s = 0
		goto d
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	if g != t {
		q = t
		r = g
		goto c
	}
	u = l2
	v = l0
	w = g
n:
	x = 0
	if w&65535 == x {
		s = x
		goto d
	}
	y = 2
	z = v + y
	h = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	A = u + y
	B = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if h == B {
		u = A
		v = z
		w = h
		goto n
	}
	q = B
	r = h
	goto c
f:
	i = b
o:
	C = i + 2
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l0+i))))
	if I != 0 {
		i = C
		goto o
	}
	c = (C - 2) >> 1
	goto g
h:
	j = 0
p:
	D = j + 2
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l2+j))))
	if J != 0 {
		j = D
		goto p
	}
	d = (D - 2) >> 1
	goto i
j:
	l = c
	goto k
m:
	p = 2
	H = E - p
	if H != 0 {
		n = n + p
		E = H
		o = o + p
		goto l
	}
	f = k
	goto b
}
func Fn27079(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, C, b, e, D, E, h, i, F, o, j, k, G, p, H, I int32
	var J, K, q, L, N, l, c, f, r, O, s, t, n, u, P, v int32
	var w, Q, x, y, R, z, A, B, S, d int32
	g = 0
	C = m.G0
	b = C - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if D != 0 {
		goto e
	}
	if e <= 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = E
	i = g
f:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if l1 == F {
		l = e
		c = i
		goto c
	}
	o = i + 1
	if e != o {
		h = h + 4
		i = o
		goto f
	}
b:
	d = 0
a:
	m.G0 = b + 16
	return d
c:
	f = 1
	if l <= c {
		d = f
		goto a
	}
	r = c << 2
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = *(*int32)(unsafe.Add(a, uint32(r+O)))
	t = l - 1
	if uint32(c) < uint32(t) {
		goto g
	}
	A = t
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	if s == 0 {
		d = f
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if B == 0 {
		d = f
		goto a
	}
	m.T0[B].(func(*base.Module, int32))(m, s)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto d
	}
	d = f
	goto a
i:
	j = g
	k = g
j:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(G+j)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	J = m.T0[H].(func(*base.Module, int32, int32) int32)(m, b+4, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	if J != 0 {
		goto k
	}
	q = k + 1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if q < L {
		j = j + 4
		k = q
		goto j
	}
	goto b
e:
	if e <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	goto i
k:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = N
	c = k
	goto c
d:
	return 0
g:
	n = r
	u = c
l:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = P + n
	w = 4
	Q = *(*int32)(unsafe.Add(a, uint32(v+w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = Q
	x = 1
	y = u + x
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = R - x
	if y < z {
		n = n + w
		u = y
		goto l
	}
	A = z
	goto h
}
func Fn27140(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, w, p, aF, Q, aG, d, x, e, k, R, S, aH, T, h, aI int32
	var U, y, aJ, V, q, aK, aL, l, c, aM, W, X, Y, z, Z, aa int32
	var ab, A, ac, B, ad, C, ae, af, f, i, r, ag, ah, ai, D, aj int32
	var ak, E, s, al, F, t, u, G, am, an, ao, ap, H, I, aq, ar int32
	var n, as, v, o, at, J, j, K, aN, L, au, aO, av, aw, aP, ax int32
	var N, ay, aQ, az, aA, aR, aS, aB, aC, aD, aT, O, P, aU, aV int32
	var g, aW, aX, aE int64
	b = Fn28044(m, 160)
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
	v = Fn28044(m, as)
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
	ax = Fn28018(m, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+av))) = ax
	if ax == L {
		goto p
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aw)))
	aS = Fn28022(m, aR)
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
		H = 9303208
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+724))
	x = Fn28022(m, d)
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
	q = Fn28044(m, 2048)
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
		H = 9303208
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
	h = Fn28044(m, T)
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
	Fn28045(m, v)
	a = m.M
	P = 0
	goto q
B:
	N = j - 16
	ay = J + 1
D:
	aQ = *(*int32)(unsafe.Add(a, uint32(N)))
	Fn28045(m, aQ)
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
	Fn27143(m, b)
	a = m.M
	aU = m.ExcPending
	if aU == 0 {
		return 0
	}
	return 0
}
func Fn27141(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, h, i, j, r, k, l, s, n, b, t, o, f, u, p, e int32
	var v, w, q, g, d int32
	c = 0
	if l0 == c {
		d = c
		goto a
	}
	if l1 == 0 {
		goto c
	}
	if l2 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	i = base.I32_rem_s(h, int32(8))
	if i == 0 {
		goto b
	}
	j = 8 - i
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = j + h
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = r - j
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if uint32(l1) <= uint32(k) {
		goto d
	}
	if 1024 <= uint32(l1) {
		goto e
	}
	e = Fn28044(m, 2048)
	a = m.M
	if e == 0 {
		d = c
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = e
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = w + 2048
	if l2 != 0 {
		goto f
	}
	q = 2044
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = q - l1
	if l2 != 0 {
		goto h
	}
	g = 4
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = g + l1
	d = g + e
a:
	return d
c:
	return l0 + 140
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = k - l1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = l + l1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	return l + s
e:
	if 4294967287 < uint32(l1) {
		d = c
		goto a
	}
	n = l1 + 8
	b = Fn28044(m, n)
	a = m.M
	if b == 0 {
		d = c
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = t + n
	o = b + 8
	f = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if f == 0 {
		p = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+152)) = p
		*(*int32)(unsafe.Add(a, uint32(l0)+144)) = b
		*(*int32)(unsafe.Add(a, uint32(b))) = p
		return o
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	return o
f:
	q = 2040
	goto g
h:
	g = 8
	goto i
}
func Fn27221(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, h, e, f, k, l, n, v, o, w, p, b, x, q, y, r int32
	var c, z, s, d, t, g, A, B, C, D, u, E, F, i int32
	j = 0
	h = *(*int32)(unsafe.Add(a, uint32(l1)+636))
	if uint32(l0) <= uint32(h) {
		i = j
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	f = l0 - e
	k = *(*int32)(unsafe.Add(a, uint32(l1)+648))
	if e < k {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+644)) = 0
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+640)) = 0
f:
	if uint32(f) <= uint32(h) {
		i = j
		goto a
	}
	p = h
g:
	b = p << 1
	if 0 < b {
		goto h
	}
i:
	if uint32(b) < uint32(f) {
		goto b
	}
	if b <= 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+632))
	q = Fn28047(m, x, b)
	a = m.M
	if q == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+636)) = b
	*(*int32)(unsafe.Add(a, uint32(l1)+632)) = q
	return 0
a:
	return i
d:
	if e <= 0 {
		goto f
	}
	l = k - e
	if l != 0 {
		goto j
	}
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+648))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	*(*int32)(unsafe.Add(a, uint32(l1)+648)) = v - o
	w = *(*int32)(unsafe.Add(a, uint32(l1)+644))
	*(*int32)(unsafe.Add(a, uint32(l1)+644)) = w - o
	goto e
j:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+632))
	base.MemoryCopy(m, n, e+n, l)
	goto k
h:
	if uint32(b) < uint32(f) {
		p = b
		goto g
	}
	goto i
b:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+636))
	r = y
l:
	c = r - -8192
	if 0 < c {
		goto m
	}
n:
	if uint32(c) < uint32(f) {
		goto c
	}
	if c <= 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+632))
	s = Fn28047(m, z, c)
	a = m.M
	if s == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+636)) = c
	*(*int32)(unsafe.Add(a, uint32(l1)+632)) = s
	return 0
m:
	if uint32(c) < uint32(f) {
		r = c
		goto l
	}
	goto n
c:
	d = l1 + 724
	t = 9315895
	g = Fn28022(m, t)
	a = m.M
	A = Fn27257(m, d, g)
	a = m.M
	if A != 0 {
		goto o
	}
p:
	i = -1
	goto a
o:
	if g != 0 {
		goto q
	}
r:
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = D + g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = u
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(E+u))) = uint8(F)
	goto p
q:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	base.MemoryCopy(m, B+C, t, g)
	goto r
}
func Fn27413(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, f, c, b, k, g, l, h, d, n, i, e, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D int32
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = 8
	b = 255
	k = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(c)%32))&b)+uint32(_consts[136]))))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g&b)+uint32(_consts[136]))))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = 16
	n = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>(uint(d)%32))&b)+uint32(_consts[136]))))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = 24
	o = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(e)%32)))+uint32(_consts[136]))))
	*(*int32)(unsafe.Add(a, uint32(l0))) = j ^ (k<<(uint(c)%32) | l | n<<(uint(d)%32) | o<<(uint(e)%32))
	p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f&b)+uint32(_consts[136]))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>(uint(c)%32))&b)+uint32(_consts[136]))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(d)%32))&b)+uint32(_consts[136]))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g)>>(uint(e)%32)))+uint32(_consts[136]))))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p ^ (q | r<<(uint(c)%32) | s<<(uint(d)%32) | t<<(uint(e)%32))
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h&b)+uint32(_consts[136]))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(c)%32))&b)+uint32(_consts[136]))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g)>>(uint(d)%32))&b)+uint32(_consts[136]))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(e)%32)))+uint32(_consts[136]))))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u ^ (v | w<<(uint(c)%32) | x<<(uint(d)%32) | y<<(uint(e)%32))
	z = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i&b)+uint32(_consts[136]))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g)>>(uint(c)%32))&b)+uint32(_consts[136]))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(d)%32))&b)+uint32(_consts[136]))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>(uint(e)%32)))+uint32(_consts[136]))))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = z ^ (A | B<<(uint(c)%32) | C<<(uint(d)%32) | D<<(uint(e)%32))
	return
}
func Fn27414(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, f, c, b, k, g, l, h, d, n, i, e, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D int32
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = 8
	b = 255
	k = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(c)%32))&b)+uint32(_consts[137]))))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g&b)+uint32(_consts[137]))))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = 16
	n = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>(uint(d)%32))&b)+uint32(_consts[137]))))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = 24
	o = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(e)%32)))+uint32(_consts[137]))))
	*(*int32)(unsafe.Add(a, uint32(l0))) = j ^ (k<<(uint(c)%32) | l | n<<(uint(d)%32) | o<<(uint(e)%32))
	p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i&b)+uint32(_consts[137]))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g)>>(uint(c)%32))&b)+uint32(_consts[137]))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(d)%32))&b)+uint32(_consts[137]))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>(uint(e)%32)))+uint32(_consts[137]))))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p ^ (q | r<<(uint(c)%32) | s<<(uint(d)%32) | t<<(uint(e)%32))
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h&b)+uint32(_consts[137]))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(c)%32))&b)+uint32(_consts[137]))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g)>>(uint(d)%32))&b)+uint32(_consts[137]))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(e)%32)))+uint32(_consts[137]))))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u ^ (v | w<<(uint(c)%32) | x<<(uint(d)%32) | y<<(uint(e)%32))
	z = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f&b)+uint32(_consts[137]))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>(uint(c)%32))&b)+uint32(_consts[137]))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(d)%32))&b)+uint32(_consts[137]))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g)>>(uint(e)%32)))+uint32(_consts[137]))))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = z ^ (A | B<<(uint(c)%32) | C<<(uint(d)%32) | D<<(uint(e)%32))
	return
}
func Fn27607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, l, I, J, h, j, ar, as, r, K, L, N, at, e, O, au int32
	var s, t, P, Q, f, R, av, n, b, aw, ax, ay, az, S, T, aA int32
	var u, v, U, aB, aC, aD, V, aE, aF, W, X, w, i, x, Y, Z int32
	var aa, ab, ac, d, ad, o, ae, aG, aH, aI, c, af, ag, ah, aJ, aK int32
	var aL, aM, ai, aj, y, aN, ak, aO, z, A, al, am, an, ao, p, q int32
	var g, aP, aQ, B, aR, aS, k int32
	var C, aT, D, aU, E, ap, aV, aW, aX, F, G, H, aY int64
	aq = m.G0
	l = aq - 16
	m.G0 = l
	I = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	J = l + 14
	if I != 0 {
		goto p
	}
q:
	L = 0
	Fn27619(m, 0, 9, L)
	a = m.M
	e = L
f:
	if e == 0 {
		goto r
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l)+14)))
	if uint32(O) < 5 {
		goto s
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if au != 1 {
		goto t
	}
	C = base.I64_extend_i32_u(O) & 65535
	s = 0
	if 4294967295 < uint64(C) {
		n = s
		goto c
	}
	if e == 0 {
		goto u
	}
	Q = Fn28044(m, 24)
	a = m.M
	if Q == 0 {
		n = s
		goto c
	}
	f = Q
	R = e
v:
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = R
	av = 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(av)
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(base.B2i32(e == 0))
	n = f
c:
	b = n
w:
	if b == 0 {
		goto x
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aw != 1 {
		goto g
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+16))
	D = aT + 1
	if D == 0 {
		goto g
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(D) <= uint64(aU) {
		goto y
	}
g:
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ax)
h:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if az != 1 {
		goto i
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551611 < uint64(E) {
		goto i
	}
	ap = E + 4
	aV = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(ap) <= uint64(aV) {
		goto z
	}
i:
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(S)
	u = S
j:
	v = 0
	U = Fn13342(m, v, v, v)
	a = m.M
	if l2 != 0 {
		goto A
	}
	V = U
B:
	if u != V {
		goto C
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aE == 1 {
		goto D
	}
	F = 0
E:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aF != 1 {
		goto k
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+16))
	H = G + F&65535
	if uint64(H) < uint64(G) {
		goto k
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(H) <= uint64(aY) {
		goto F
	}
k:
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(W)
	w = W
l:
	i = base.I32_wrap_i64(F) & 65535
	x = 0
	if i != 0 {
		goto G
	}
H:
	c = 0
a:
	if c == 0 {
		goto I
	}
	if l3 == 0 {
		q = c
		g = l2
		goto d
	}
	af = 0
	if c != 0 {
		goto J
	}
	ag = af
K:
	if ag == 0 {
		goto L
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if ah == aJ {
		goto M
	}
	ai = af
N:
	aj = ai
O:
	if aj != 0 {
		q = c
		g = l2
		goto d
	}
	y = 1
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aN == y {
		p = y
		goto e
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if ak == 0 {
		p = y
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	z = aO
	A = ak - 1
P:
	al = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	am = 0
	an = base.B2i32(am <= al)
	if al < am {
		p = an
		goto e
	}
	ao = 1
	if A != 0 {
		z = z + ao
		A = A - ao
		goto P
	}
	p = an
e:
	if p == 0 {
		q = c
		g = l2
		goto d
	}
	q = 0
	g = c
d:
	if g != 0 {
		goto Q
	}
R:
	B = q
m:
	if b != 0 {
		goto S
	}
T:
	k = B
b:
	m.G0 = l + 16
	return k
U:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(h)+10)))
	if J != 0 {
		goto V
	}
W:
	if N&65535 == 0 {
		goto X
	}
	at = *(*int32)(unsafe.Add(a, uint32(h)+12))
	e = at
	goto f
p:
	h = I
	j = 0
Y:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(h)+8)))
	if ar != l1 {
		r = j
		goto n
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if 768&as == 0 {
		r = j
		goto n
	}
	if 0 <= j {
		goto U
	}
	r = j + 1
n:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if K != 0 {
		h = K
		j = r
		goto Y
	}
	goto q
V:
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(N)
	goto W
X:
	e = 24458080
	goto f
r:
	k = l2
	goto b
s:
	k = l2
	goto b
t:
	k = l2
	goto b
u:
	t = Fn28044(m, base.I32_wrap_i64(C))
	a = m.M
	if t == 0 {
		n = s
		goto c
	}
	P = Fn28044(m, 24)
	a = m.M
	if P != 0 {
		f = P
		R = t
		goto v
	}
	Fn28045(m, t)
	a = m.M
	b = 0
	goto w
x:
	k = l2
	goto b
y:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ay == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	goto h
z:
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if T != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
		aA = *(*int32)(unsafe.Add(a, uint32(T+base.I32_wrap_i64(E))))
		u = aA
		goto j
	}
	u = 0
	goto j
A:
	aB = *(*int32)(unsafe.Add(a, uint32(l2)))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	aD = Fn13342(m, U, aB, aC)
	a = m.M
	V = aD
	goto B
C:
	B = l2
	goto m
D:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aX = *(*int64)(unsafe.Add(a, uint32(b)+16))
	F = aW - aX
	goto E
F:
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if X != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
		w = X + base.I32_wrap_i64(G)
		goto l
	}
	w = 0
	goto l
G:
	Y = 1
	switch int32(0) {
	case 0:
		goto Z
	case 1:
		goto aa
	case 2:
		goto ab
	default:
		ab = Y
		ac = Y
	}
ac:
	d = Fn28044(m, 20)
	a = m.M
	if d == 0 {
		goto ad
	}
	o = Fn28044(m, i+1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o == 0 {
		goto ae
	}
	if i != 0 {
		goto af
	}
ag:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ae
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(i)
	*(*uint8)(unsafe.Add(a, uint32(i+o))) = uint8(ae)
	if ab != 0 {
		goto ah
	}
	aG = Fn27746(m, d, ac)
	a = m.M
	if aG != 5 {
		goto ai
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn28045(m, aH)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn28045(m, aI)
	a = m.M
	Fn28045(m, d)
	a = m.M
	Fn27619(m, x, 18, 0)
	a = m.M
	goto H
o:
	ab = 0
	ac = aa
	goto ac
Z:
	aa = 2
	goto o
ab:
	Z = 0
	Fn27619(m, x, 18, Z)
	a = m.M
	c = Z
	goto a
aa:
	aa = 4
	goto o
ad:
	ad = 0
	Fn27619(m, x, 14, ad)
	a = m.M
	c = ad
	goto a
ae:
	Fn28045(m, d)
	a = m.M
	c = 0
	goto a
af:
	base.MemoryCopy(m, o, w, i)
	goto ag
ah:
	c = d
	goto a
ai:
	c = d
	goto a
I:
	B = l2
	goto m
J:
	ag = l2
	goto K
L:
	aj = base.B2i32(l2 == c)
	goto O
M:
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	aM = Fn28009(m, aK, aL, ah)
	a = m.M
	ai = base.B2i32(aM == 0)
	goto N
Q:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn28045(m, aP)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn28045(m, aQ)
	a = m.M
	Fn28045(m, g)
	a = m.M
	goto R
S:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aR == 1 {
		goto aj
	}
ak:
	Fn28045(m, b)
	a = m.M
	goto T
aj:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn28045(m, aS)
	a = m.M
	goto ak
}
func Fn27743(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var aO, Q, aP, aQ, aR, R, aS, aT, aU, aV, S, aW int64
	var p, aX, T, q, U, aY, aZ, V, W, a0, r, h, X, a1, a2, i int32
	var Y, a3, f, s, Z, aa, a4, a5, t, g, a6, a7, b, u, ab, ac int32
	var ad, ae, v, af, ag, ah, w, a8, a9, ba, ai, aj, d, x, y, z int32
	var bb, bc, bd, ak, A, l, B, C, al, am, D, an, j, ao, be, bf int32
	var ap, bg, aq, ar, as, E, c, n, at, au, av, F, aw, ax, ay, G int32
	var bh, bi, bj, az, aA, e, H, I, J, bk, bl, bm, aB, K, o, L int32
	var N, aC, aD, O, aE, k, aF, bn, bo, aG, bp, aH, aI, aJ, aK, bq int32
	var P, aL, br, aM, bs, aN int32
	aO = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if uint64(aO) <= uint64(l1) {
		goto r
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	T = base.I32_wrap_i64(l1)
	q = aX + T<<4
	U = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if U != 0 {
		goto s
	}
	if l2 != 0 {
		goto a
	}
t:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(q)+12)))
	if aZ != 1 {
		goto a
	}
	V = 0
u:
	W = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if a0 == W {
		f = W
		goto c
	}
	r = 8
	h = l0 + r
	X = Fn27608(m, l0, l1, r, h)
	a = m.M
	if X == 0 {
		goto v
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(X)+48))
	a2 = Fn27738(m, a1, 0, r, h)
	a = m.M
	i = a2
w:
	if i == 0 {
		aN = -1
		goto g
	}
	Y = 0
	Q = Fn27661(m, l0, i, Y, Y)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto h
	}
	if Q < 0 {
		f = i
		goto c
	}
	if l1 == Q {
		f = i
		goto c
	}
	if h != 0 {
		goto x
	}
y:
	return -1
r:
	p = l0 + 8
	if p != 0 {
		goto z
	}
A:
	return -1
z:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = 18
	goto A
g:
	return aN
a:
	aK = T << 4
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	P = *(*int32)(unsafe.Add(a, uint32(aK+bq)+4))
	if P != 0 {
		goto B
	}
C:
	aL = 0
	br = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aM = br + aK
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = aL
	Fn27745(m, aM)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto h
	}
	aN = aL
	goto g
s:
	if l2 != 0 {
		goto a
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aY&2 == 0 {
		goto t
	}
	V = 1
	goto u
c:
	if V == 0 {
		g = 0
		goto i
	}
	s = 0
	Z = l0 + 8
	aa = Fn27608(m, l0, l1, s, Z)
	a = m.M
	if aa == s {
		goto D
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(aa)+48))
	a5 = Fn27738(m, a4, 0, s, Z)
	a = m.M
	t = a5
E:
	if t != 0 {
		g = t
		goto i
	}
	return -1
v:
	i = 0
	goto w
h:
	return 0
x:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = 10
	goto y
i:
	if f == 0 {
		goto j
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	a7 = Fn27653(m, a6, f, l1, 0, l0+8)
	a = m.M
	if a7 != 0 {
		goto j
	}
	return -1
D:
	t = 0
	goto E
j:
	if g == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	u = l0 + 8
	if g != 0 {
		goto F
	}
	ab = 0
G:
	if ab == 0 {
		goto H
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if aP == 0 {
		goto d
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ad == 0 {
		goto I
	}
	ae = ad
	v = g + 1
	af = 5381
J:
	ag = af*33 + ae&255
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ah != 0 {
		ae = ah
		v = v + 1
		af = ag
		goto J
	}
	w = ag
K:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)))
	ba = base.I32_rem_u_s(w, a9)
	ai = a8 + ba<<2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aj == 0 {
		goto d
	}
	x = aj
	z = 0
	d = x
	y = z
L:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if bb != w {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	bd = Fn28015(m, g, bc)
	a = m.M
	if bd != 0 {
		goto k
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if aQ == -1 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = -1
e:
	E = 1
l:
	if E != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	n = 0
	if f != 0 {
		goto N
	}
	at = n
O:
	if at == 0 {
		goto P
	}
	aT = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if aT == 0 {
		goto f
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if au == 0 {
		goto Q
	}
	av = au
	F = f + 1
	aw = 5381
R:
	ax = aw*33 + av&255
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ay != 0 {
		av = ay
		F = F + 1
		aw = ax
		goto R
	}
	G = ax
S:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	bj = base.I32_rem_u_s(G, bi)
	az = bh + bj<<2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if aA == 0 {
		goto f
	}
	H = aA
	J = 0
	e = H
	I = J
T:
	bk = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if bk != G {
		goto m
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	bm = Fn28015(m, f, bl)
	a = m.M
	if bm != 0 {
		goto m
	}
	aU = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if aU == -1 {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = -1
b:
	return -1
F:
	ab = b
	goto G
H:
	ac = 0
	Fn27619(m, u, 18, ac)
	a = m.M
	E = ac
	goto l
n:
	E = 0
	goto l
d:
	Fn27619(m, u, 9, 0)
	a = m.M
	goto n
I:
	w = 5381
	goto K
k:
	as = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if as != 0 {
		x = as
		z = d
		d = x
		y = z
		goto L
	}
	goto d
M:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if y != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak
W:
	Fn28045(m, d)
	a = m.M
	aR = *(*int64)(unsafe.Add(a, uint32(b)+8))
	R = aR - 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(A) < 257 {
		goto e
	}
	if base.F64_ge(base.F64_convert_i64_u(R), base.F64_mul(base.F64_convert_i32_u(A), float64(0.01))) != 0 {
		goto e
	}
	l = int32(uint32(A) >> 1)
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if l != B {
		goto X
	}
Y:
	ar = 1
Z:
	if ar != 0 {
		goto e
	}
	goto n
V:
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = ak
	goto W
X:
	C = Fn28046(m, l, 4)
	a = m.M
	if C == 0 {
		goto aa
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aS = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if aS == 0 {
		goto o
	}
	if B == 0 {
		goto o
	}
	D = 0
ab:
	an = *(*int32)(unsafe.Add(a, uint32(am+D<<2)))
	if an != 0 {
		goto ac
	}
ad:
	aq = D + 1
	if aq != B {
		D = aq
		goto ab
	}
o:
	Fn28045(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	goto Y
aa:
	al = 0
	Fn27619(m, u, 14, al)
	a = m.M
	ar = al
	goto Z
ac:
	j = an
ae:
	ao = *(*int32)(unsafe.Add(a, uint32(j)+24))
	be = *(*int32)(unsafe.Add(a, uint32(j)+28))
	bf = base.I32_rem_u_s(be, l)
	ap = C + bf<<2
	bg = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = bg
	*(*int32)(unsafe.Add(a, uint32(ap))) = j
	if ao != 0 {
		j = ao
		goto ae
	}
	goto ad
N:
	at = c
	goto O
P:
	Fn27619(m, n, 18, 0)
	a = m.M
	goto b
p:
	goto b
f:
	Fn27619(m, n, 9, 0)
	a = m.M
	goto p
Q:
	G = 5381
	goto S
m:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if aJ != 0 {
		H = aJ
		J = e
		e = H
		I = J
		goto T
	}
	goto f
U:
	aB = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if I != 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = aB
ag:
	Fn28045(m, e)
	a = m.M
	aV = *(*int64)(unsafe.Add(a, uint32(c)+8))
	S = aV - 1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = S
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(K) < 257 {
		goto b
	}
	if base.F64_ge(base.F64_convert_i64_u(S), base.F64_mul(base.F64_convert_i32_u(K), float64(0.01))) != 0 {
		goto b
	}
	o = int32(uint32(K) >> 1)
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if o != L {
		goto ah
	}
ai:
	aI = 1
aj:
	if aI != 0 {
		goto b
	}
	goto p
af:
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = aB
	goto ag
ah:
	N = Fn28046(m, o, 4)
	a = m.M
	if N == 0 {
		goto ak
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aW = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if aW == 0 {
		goto q
	}
	if L == 0 {
		goto q
	}
	O = 0
al:
	aE = *(*int32)(unsafe.Add(a, uint32(aD+O<<2)))
	if aE != 0 {
		goto am
	}
an:
	aH = O + 1
	if aH != L {
		O = aH
		goto al
	}
q:
	Fn28045(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = N
	goto ai
ak:
	aC = 0
	Fn27619(m, n, 14, aC)
	a = m.M
	aI = aC
	goto aj
am:
	k = aE
ao:
	aF = *(*int32)(unsafe.Add(a, uint32(k)+24))
	bn = *(*int32)(unsafe.Add(a, uint32(k)+28))
	bo = base.I32_rem_u_s(bn, o)
	aG = N + bo<<2
	bp = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = bp
	*(*int32)(unsafe.Add(a, uint32(aG))) = k
	if aF != 0 {
		k = aF
		goto ao
	}
	goto an
B:
	Fn27603(m, P)
	a = m.M
	Fn28045(m, P)
	a = m.M
	goto C
}
