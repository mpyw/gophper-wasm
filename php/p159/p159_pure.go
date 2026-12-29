//go:build !arm64 && !amd64

package p159

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p158"
	"math"
	"unsafe"
)

func Fn470(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, q, H, e, I, c, r, l, b, f, J, s, K, n, o, t int32
	var u, v, g, w, h, x, L, N, y, O, z, P, A, Q, R, S int32
	var B, i, d, C, D, E, F, T, G, U, j, p, V, W, X, Y int32
	var Z, aa int32
	k = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(q-3) <= 4294967293 {
		goto g
	}
	c = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if r == 8 {
		goto h
	}
	y = r
i:
	if y&255 == 6 {
		goto j
	}
	z = Fn9547(m, c, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if z != 0 {
		B = z
		goto e
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	if A == 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(A)+4))
	Fn9530(m, 5, 1, R+16, 0, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return
g:
	Fn9529(m, 1, 2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = 0
	Fn9530(m, 1, e, e, e, e)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		return
	}
a:
	return
b:
	C = 1
	if q == C {
		j = C
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if D == 3 {
		j = 1
		goto c
	}
	if D != 2 {
		goto l
	}
	j = 0
c:
	p = Fn530(m, i, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if p == 0 {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)+16))
	X = Fn11261(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = X
	Fn514(m, l1, 0, W, j)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if d != 0 {
		goto n
	}
f:
	return
e:
	i = 0
	d = B
	goto b
h:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	if b == 0 {
		i = l
		d = k
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if f == b {
		i = l
		d = k
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if J&1 != 0 {
		goto o
	}
	v = f
p:
	g = *(*int32)(unsafe.Add(a, uint32(v)+8))
	w = base.B2i32(g == b)
	if g == b {
		h = w
		goto d
	}
	if g != 0 {
		v = g
		goto p
	}
	h = w
d:
	x = h
q:
	if x != 0 {
		goto r
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	y = N
	goto i
o:
	s = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if s == 0 {
		goto s
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)+288))
	n = K
	o = s - 1
t:
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	u = base.B2i32(t == b)
	if t == b {
		h = u
		goto d
	}
	if o != 0 {
		n = n + 4
		o = o - 1
		goto t
	}
	h = u
	goto d
s:
	x = 0
	goto q
r:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	i = L
	d = k
	goto b
j:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	B = O
	goto e
k:
	Fn9530(m, 9, 1, 0, 34, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return
l:
	E = l0 - -64
	F = Fn9550(m, E, 2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if F != 2 {
		j = base.B2i32(F != 0)
		goto c
	}
	G = 2
	Fn9530(m, 9, G, 0, G, E)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	return
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
n:
	Fn17088(m, p)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn571(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, c, C, b, i, f, D, e, E, F, g, d, j, k, G, H int32
	var l, n, o, p, I, J, q, K, L, N, h, O, r, P, Q, R int32
	var S, T, s, U, V, W, X, Y, t, Z int32
	var u, v, w int64
	var x, aa, y, z, A float32
	_ = E
	B = m.G0
	c = B - 48
	m.G0 = c
	if l1&16 == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	b = Fn15875(m, l0+24, C)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = c + 32
	D = m.G0
	e = D - 16
	m.G0 = e
	if f != 0 {
		goto d
	}
e:
	m.G0 = e + 16
	g = *(*int32)(unsafe.Add(a, uint32(c)+32))
	d = *(*int32)(unsafe.Add(a, uint32(i)+76))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	x = float32(0)
	aa = *(*float32)(unsafe.Add(a, uint32(d)+12))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = base.I32_div_s(k, G)
	y = base.F32_sub(aa, base.F32_convert_i32_s((g-j)*H))
	if base.F32_lt(y, x) != 0 {
		goto g
	}
	z = y
h:
	A = base.F32_add(z, float32(1))
	*(*float32)(unsafe.Add(a, uint32(d)+12)) = A
	if base.F32_gt(A, base.F32_convert_i32_s(k)) == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1
	l = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if l == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if n == 0 {
		goto c
	}
	o = 8703260
	p = 8725128
	I = *(*int32)(unsafe.Add(a, uint32(n)+8))
	J = Fn28022(m, o)
	a = m.M
	q = Fn11258(m, I, o, J)
	a = m.M
	if q == 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	L = Fn28022(m, p)
	a = m.M
	N = Fn11258(m, K, p, L)
	a = m.M
	h = N
j:
	if h == 0 {
		goto c
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(b)+64)))
	r = 16
	P = O | r
	*(*uint16)(unsafe.Add(a, uint32(b)+64)) = uint16(P)
	Q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Q | 128
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 265
	R = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R
	S = Fn10036(m, 0, h, c, 1, c+r)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S == -1 {
		goto k
	}
l:
	V = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V ^ 128
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if W == 3 {
		goto m
	}
n:
	Fn11805(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
a:
	m.G0 = c + 48
	return
d:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	E = Fn27780(m, 0, 1000, e+8)
	a = m.M
	u = *(*int64)(unsafe.Add(a, uint32(e)+8))
	v = 1000000000
	w = base.I64_div_u_s(u, v)
	*(*int64)(unsafe.Add(a, uint32(f))) = w
	F = base.I32_div_u_s(base.I32_wrap_i64(u-w*v), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(F)
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	goto a
g:
	z = x
	goto h
c:
	t = 0
	Fn9221(m, b, t, 2, 1, 60, 8610375, t)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	goto a
i:
	h = 0
	goto j
b:
	return
k:
	s = 0
	Fn9221(m, b, s, 2, 1, 78, 8725616, s)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	goto l
m:
	X = *(*int32)(unsafe.Add(a, uint32(i)+76))
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = 0
	goto n
}
func Fn590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, b, t, c, u, i, v, j, k, l, w, d, x, y, g, z int32
	var A, h, B, C, n, D, E, o, p, F, G, H, I, q, J, r int32
	var K, L, e, f int32
	var N int64
	s = m.G0
	b = s - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 265
	t = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	if l2 != 0 {
		goto d
	}
	j = 1
e:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l)+6)))
	if w&4 == k {
		h = l
		goto c
	}
	d = Fn9474(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, d, y, int32(156))
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if z&64 != 0 {
		h = d
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = A + 1
	h = d
c:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = 0
	Fn10039(m, h, B, C, b, j, b+16, n, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if l2 != 0 {
		goto f
	}
g:
	o = -1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch p {
	case 0:
		e = p
		f = o
		goto b
	case 1:
		goto h
	default:
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if F == 8 {
		goto i
	}
	q = 0
j:
	if q == 0 {
		goto k
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l4))) = N
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = L
	f = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = e
	m.G0 = b + 48
	return f
d:
	c = Fn9490(m, l3&-8+24)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	i = c + 16
	if l3 != 0 {
		goto l
	}
m:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+i))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	j = 2
	goto e
a:
	return 0
l:
	base.MemoryCopy(m, i, l2, l3)
	goto m
f:
	Fn11805(m, b+32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto g
h:
	e = 1
	f = 0
	goto b
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+16))
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	q = base.B2i32(H == I)
	goto j
k:
	Fn11805(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	r = 0
	Fn11880(m, 8710717, r)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = r
	f = o
	goto b
}
func Fn1015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, b, s, c, t, j, u, v, w, x, d, y, k, z, A, B int32
	var l, C, e, f, D, E, F, n, G, H, I, J, o, K, p, h int32
	var L, i, N, g int32
	var q int64
	r = m.G0
	b = r - 16
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s != 0 {
		goto e
	}
f:
	l = 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if C == l {
		g = l
		goto b
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	f = Fn9632(m, l1, e, e, e, l0, b+12)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if f == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	if J == 25639048 {
		goto h
	}
i:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h != 0 {
		goto j
	}
k:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i == 0 {
		g = f
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = N + 1
	g = f
b:
	m.G0 = b + 16
	return g
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	j = t - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if v&-1008 != 0 {
		goto c
	}
	Fn11215(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	Fn9628(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	k = y - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k == 0 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if A&-1008 != 0 {
		goto d
	}
	Fn11215(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto f
l:
	Fn11600(m, c)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		goto c
	}
a:
	return 0
m:
	Fn11600(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto d
g:
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	if E == 0 {
		goto n
	}
o:
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9443(m, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	g = f
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	if l2 != 0 {
		goto p
	}
	n = 3
q:
	Fn9537(m, n, 8579387, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto o
p:
	n = 2
	goto q
h:
	o = Fn9474(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, o, p, int32(156))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	goto i
j:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = L + 1
	goto k
}
func Fn1024(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, H, q, I, d, J, e, b, K, L, f, N, r, O, j, k int32
	var s, t, u, g, v, h, w, P, l, Q, R, S, x, T, U, n int32
	var y, V, W, c, z, i, A, X, Y, Z, B, C, o, D, E, aa int32
	var ab, F, ac, ad, G int32
	p = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if H != 2 {
		goto e
	}
	e = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[4]))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if K == 8 {
		goto f
	}
	l = b
g:
	if l == 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fn9530(m, 3, 1, R+16, 0, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return
e:
	q = 2
	Fn9529(m, q, q)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	d = 0
	Fn9530(m, 1, d, d, d, d)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		return
	}
a:
	return
b:
	x = l0 - -64
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if T != 7 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if y != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
f:
	if b == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if f == b {
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if N&1 != 0 {
		goto l
	}
	u = f
m:
	g = *(*int32)(unsafe.Add(a, uint32(u)+8))
	v = base.B2i32(g == b)
	if g == b {
		h = v
		goto c
	}
	if g != 0 {
		u = g
		goto m
	}
	h = v
c:
	w = h
n:
	if w != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, _consts[4]))
	l = P
	goto g
l:
	r = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if r == 0 {
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)+288))
	j = O
	k = r - 1
p:
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	t = base.B2i32(s == b)
	if s == b {
		h = t
		goto c
	}
	if k != 0 {
		j = j + 4
		k = k - 1
		goto p
	}
	h = t
	goto c
o:
	w = 0
	goto n
h:
	Fn9530(m, 9, 1, 0, 18, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return
i:
	Fn9530(m, 9, 2, 0, 6, x)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	return
j:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+16))
	c = W
	z = y
	i = p
	A = p
q:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if X&4 != 0 {
		goto r
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	B = Z
	C = i
	o = Y
	D = c + 24
s:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if E == 0 {
		goto d
	}
	if o != 0 {
		goto t
	}
	if E == 10 {
		goto u
	}
	F = c
v:
	ac = Fn1014(m, V-504, B, F, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != -1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
r:
	B = i
	C = i + 1
	o = A
	D = c + 16
	goto s
d:
	G = z - 1
	if G != 0 {
		c = D
		z = G
		i = C
		A = o
		goto q
	}
	goto k
t:
	Fn9538(m, 2, 8646816, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	return
u:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	F = ab + 8
	goto v
}
func Fn1100(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Q, b, R, S, T, h, r, U, V, W, s, t, c, u, v, d int32
	var e, w, x, i, X, y, z, Y, A, Z, f, n, B, C, D, g int32
	var j, k, E, F, G, H, aa, ab, o, l, ac, I, J, ad, ae, K int32
	var af, ag, ah, L, p, q, N, O, ai, P, aj, ak, al, am, an, ao int32
	Q = m.G0
	b = Q - 32
	m.G0 = b
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	S = Fn9565(m, R, 8713330, b+16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(h-16)))
	if r == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+40))
	if t != 0 {
		goto h
	}
	c = 9357320
i:
	u = 0
	if c == u {
		goto j
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if v == 0 {
		goto k
	}
	d = c
	e = v
	w = u
l:
	x = d + 1
	if 0 <= base.I32_extend8_s(e) {
		f = x
		goto d
	}
	i = -1
	X = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	if -65 < X {
		g = i
		goto c
	}
	y = d + 2
	z = 224
	if e&z != z {
		f = y
		goto d
	}
	Y = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	if -65 < Y {
		g = i
		goto c
	}
	A = 240
	if e&A == A {
		goto m
	}
	f = d + 3
d:
	n = w + 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if B != 0 {
		d = f
		e = B
		w = n
		goto l
	}
	C = 0
	if C < n {
		goto n
	}
	D = C
o:
	g = D
c:
	j = g
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	E = 0
	if base.B2i32(E <= k)&base.B2i32(k <= j) == E {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if 0 <= o {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(h-12)))
	if l != 0 {
		goto q
	}
r:
	if l != 0 {
		goto s
	}
t:
	J = 9909848
u:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(J)+9)))
	Fn1206(m, 1, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 32
	return
a:
	return
g:
	U = *(*int32)(unsafe.Add(a, uint32(h)+16))
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	Fn11878(m, 0, 9036108, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
h:
	c = t
	goto i
j:
	j = -1
	goto e
k:
	j = 0
	goto e
m:
	if e&248 != 240 {
		g = i
		goto c
	}
	Z = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	if -65 < Z {
		g = i
		goto c
	}
	f = d + 4
	goto d
n:
	D = n
	goto o
p:
	F = *(*int32)(unsafe.Add(a, uint32(h-12)))
	if F != 0 {
		goto v
	}
w:
	H = 9909848
x:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(H)+9)))
	Fn1206(m, 1, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
v:
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if G != 0 {
		H = G
		goto x
	}
	goto w
f:
	if k == 0 {
		goto y
	}
	af = Fn12708(m, c, 0, k)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
	L = af
	p = ah
z:
	q = j - p
	if uint32(o) < uint32(q) {
		goto A
	}
	N = q
B:
	O = Fn12708(m, c, N+p, q)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	P = Fn12703(m, L, O)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn12540(m, s, P)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, _consts[5]))
	m.T0[al].(func(*base.Module, int32))(m, O)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, _consts[5]))
	m.T0[an].(func(*base.Module, int32))(m, P)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
q:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l)+24)))
	if ac == 2 {
		goto f
	}
	goto r
s:
	I = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if I != 0 {
		J = I
		goto u
	}
	goto t
y:
	K = 0
	L = K
	p = K
	goto z
A:
	N = o
	goto B
}
func Fn1142(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, I, c, s, J, t, K, d, L, u, v, N, w, e, x, O int32
	var P, h, i, j, k, Q, l, f, y, z, R, S, T, n, b, A int32
	var B, o, U, p, C, D, E, F, V, W, X, G, Y, Z, q, aa int32
	var H, ab, ac, ad, ae, af, r, ag, ah int32
	g = 0
	I = m.G0
	c = I - 16
	m.G0 = c
	s = 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if J != s {
		goto g
	}
	d = l0 + 48
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L != 6 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if w != 0 {
		e = w
		goto e
	}
	l = 0
i:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = f - 16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(z)))
	b = l + 16
	if b == 0 {
		goto k
	}
	A = 1
	B = 0
	o = Fn12324(m, b, -1, B)
	a = m.M
	if o == B {
		p = A
		goto f
	}
	if b == o {
		p = A
		goto f
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	p = base.B2i32(U&255 != 0)
f:
	C = p
l:
	if C != 0 {
		goto m
	}
	X = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if X != 13 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(f-12)))
	if G == 0 {
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(G)+24)))
	if Y != 2 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)+12))
	q = Fn11711(m, b, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if q != 0 {
		goto n
	}
	H = b
o:
	ab = Fn12493(m, n, H)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn9443(m, q)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	r = ab
p:
	if r == 0 {
		goto q
	}
	Fn1511(m, r, l1, y)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
d:
	Fn9530(m, h, k, 0, j, i)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
g:
	t = 1
	Fn9529(m, t, t)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		h = s
		i = g
		j = g
		k = g
		goto d
	}
a:
	return
e:
	x = 16
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	P = Fn28022(m, e+x)
	a = m.M
	if O == P {
		l = e
		goto i
	}
	h = 9
	i = d
	j = x
	k = 1
	goto d
h:
	u = 1
	v = Fn9547(m, d, u)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if v != 0 {
		e = v
		goto e
	}
	h = 9
	i = d
	j = 16
	k = u
	goto d
j:
	R = *(*int32)(unsafe.Add(a, uint32(f)+16))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	Fn11878(m, 0, 9036108, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
k:
	C = -1
	goto l
m:
	D = *(*int32)(unsafe.Add(a, uint32(f-12)))
	if D != 0 {
		goto r
	}
s:
	F = 9909848
t:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(F)+9)))
	Fn1206(m, 5, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
r:
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if E != 0 {
		F = E
		goto t
	}
	goto s
c:
	ae = Fn12493(m, n, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	r = ae
	goto p
n:
	H = q
	goto o
q:
	Fn1206(m, 11, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1256(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, d, b, F, k, G, r, c, H, I, J, K, e, s, L, N int32
	var t, O, u, P, Q, l, v, R, f, n, g, h, w, i, x, S int32
	var T, y, o, z, U, p, A, B, q, C, j, V, D, W, X, Y int32
	var Z, aa int32
	_ = Z
	E = m.G0
	d = E - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if F&8 != 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = r - 16
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if H == 0 {
		goto i
	}
	if b != 0 {
		goto j
	}
	e = 0
k:
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s == 0 {
		goto l
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(s)+24)))
	if N&65535 == 2 {
		goto m
	}
	t = 25535640
n:
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	u = O
o:
	P = Fn1497(m, e, b, u)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto b
	}
	l = 0
	if c == l {
		f = l
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if v == 0 {
		f = l
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	f = R
c:
	n = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if n == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if b == 0 {
		q = g
		goto d
	}
	if g == 0 {
		q = g
		goto d
	}
	h = g
p:
	w = b
	i = e
q:
	x = 8
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i+x))))
	if S == x {
		goto r
	}
e:
	A = w - 1
	if A != 0 {
		w = A
		i = i + 16
		goto q
	}
	q = h
d:
	C = q
s:
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)+8))
	D = V + 1
	if D == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = D
f:
	W = Fn1491(m, j, n, e, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = Fn1493(m, Y, W, n, C)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	return
h:
	k = 0
	Fn9530(m, 10, b, k, k, k)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		goto b
	}
a:
	return
i:
	I = *(*int32)(unsafe.Add(a, uint32(r)+16))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	Fn11878(m, 0, 9036108, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
j:
	e = l0 + 48
	goto k
l:
	L = *(*int32)(unsafe.Add(a, _consts[6]))
	u = L
	goto o
m:
	t = 25535688
	goto n
t:
	C = 0
	goto s
u:
	B = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if B != 0 {
		h = B
		goto p
	}
	goto t
r:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	y = T - 16
	o = 0
	if y == o {
		p = o
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == 0 {
		p = o
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	p = U
g:
	if p == h {
		goto u
	}
	goto e
	goto e
}
func Fn1698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, b, f, o, p, q, g, r, s, t, d, e, u, v, h, c int32
	var i, w, j, x, y, z, A, B, k, C int32
	var l, D float64
	_ = z
	n = m.G0
	b = n - 16
	m.G0 = b
	if uint32(l2) <= 1 {
		goto d
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if p != 18761 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	if uint32(l2) < 8 {
		goto c
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = u
	c = v
f:
	if base.B2i32(h == 42)&base.B2i32(7 < uint32(c)) == 0 {
		goto g
	}
	if uint32(l2) < uint32(c) {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = y | 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1 + l2
	z = Fn1706(m, l0, l1+c, b+4, l3, 3, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	l = *(*float64)(unsafe.Add(a, uint32(l0)+72))
	if base.F64_eq(l, float64(0)) != 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(a, uint32(l0)+56))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*float32)(unsafe.Add(a, uint32(l0)+64)) = base.F32_demote_f64(base.F64_div(base.F64_mul(D, base.F64_convert_i32_u(B)), l))
a:
	m.G0 = b + 16
	return
d:
	f = 0
	Fn1691(m, f, l0, 2, 8605039, f)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto a
	}
b:
	return
c:
	k = 0
	Fn1691(m, k, l0, 2, 9249745, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto a
e:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if q != 19789 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 1
	if uint32(l2) <= 7 {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	d = 8
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = s | t<<(uint(d)%32)
	c = int32(uint32((e^base.I32_rotr(e, int32(16)))&-16711936)>>(uint(d)%32)) ^ base.I32_rotr(e, d)
	goto f
i:
	g = 0
	Fn1691(m, g, l0, 2, 8605069, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
g:
	i = 0
	Fn1691(m, i, l0, 2, 9249745, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
h:
	j = 0
	Fn1691(m, j, l0, 2, 8450486, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn2481(m *base.Module, l0 int32) int32 {
	a := m.M
	var X, e, f, Y, Z, b, aa, h, ab, r, k, p, ac, s, ad, ae int32
	var t, l, u, af, i, j, v, ag, q, w, x, ah, y, ai, z, A int32
	var B, n, C, o, D, E, F, G, H, I, c, d, J, K, L, N int32
	var O, P, Q, R, S, T, aj, ak, al, U, am, an, V, ao, ap, aq int32
	var ar, as, at, au, av, aw, W, ax, ay, az, aA, aB, aC, aD, aE int32
	var g, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int64
	_, _ = az, aC
	X = m.G0
	e = X - 16
	m.G0 = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+24))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b = Fn9490(m, (Y-int32(uint32(Z^-1)>>30)&1)<<4+104)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	h = b + 56
	Fn11602(m, h, f)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = r
	k = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if k == r {
		goto b
	}
	p = b + 88
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	if ac&2 == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+176))
	if s == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, _consts[7]))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+s)))
	t = ae
e:
	l = *(*int32)(unsafe.Add(a, uint32(t)))
	u = l + k<<4
	af = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if af != 1 {
		goto f
	}
	B = k & 3
	if B != 0 {
		goto g
	}
	H = p
	I = l
h:
	if uint32((k-1)&268435455) < 3 {
		goto b
	}
	c = H
	d = I
i:
	aH = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aI
	J = 24
	aJ = *(*int64)(unsafe.Add(a, uint32(d+J)))
	*(*int64)(unsafe.Add(a, uint32(c+J))) = aJ
	K = 16
	aK = *(*int64)(unsafe.Add(a, uint32(d+K)))
	*(*int64)(unsafe.Add(a, uint32(c+K))) = aK
	L = 40
	aL = *(*int64)(unsafe.Add(a, uint32(d+L)))
	*(*int64)(unsafe.Add(a, uint32(c+L))) = aL
	N = 32
	aM = *(*int64)(unsafe.Add(a, uint32(d+N)))
	*(*int64)(unsafe.Add(a, uint32(c+N))) = aM
	O = 48
	aN = *(*int64)(unsafe.Add(a, uint32(d+O)))
	*(*int64)(unsafe.Add(a, uint32(c+O))) = aN
	P = 56
	aO = *(*int64)(unsafe.Add(a, uint32(d+P)))
	*(*int64)(unsafe.Add(a, uint32(c+P))) = aO
	Q = -64
	R = d - Q
	if R != u {
		c = c - Q
		d = R
		goto i
	}
b:
	S = b + 48
	if S != 0 {
		goto j
	}
	T = 25538388
k:
	*(*int64)(unsafe.Add(a, uint32(T))) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ak = Fn11257(m, aj+44, 8726250, 11)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	am = Fn11257(m, U+44, 8726262, 13)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V
	ao = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = V
	ap = *(*int32)(unsafe.Add(a, uint32(l0-56)))
	aq = Fn2373(m, ap, e+12)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	as = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if as <= 0 {
		goto l
	}
d:
	W = 0
	Fn11878(m, W, 8599006, W)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
m:
	m.G0 = e + 16
	return h
a:
	return 0
c:
	t = f + 32
	goto e
f:
	i = p
	j = l
n:
	v = 4
	ag = *(*int32)(unsafe.Add(a, uint32(j+v)))
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	w = 8
	x = *(*int32)(unsafe.Add(a, uint32(j+w)))
	*(*int32)(unsafe.Add(a, uint32(i+w))) = x
	*(*int32)(unsafe.Add(a, uint32(i+v))) = ag
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	if x&65280 != 0 {
		goto o
	}
p:
	y = 12
	ai = *(*int32)(unsafe.Add(a, uint32(j+y)))
	*(*int32)(unsafe.Add(a, uint32(i+y))) = ai
	z = 16
	A = j + z
	if A != u {
		i = i + z
		j = A
		goto n
	}
	goto b
o:
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ah + 1
	goto p
g:
	n = p
	C = B
	o = l
q:
	aF = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(n))) = aG
	D = 16
	E = n + D
	F = o + D
	G = C - 1
	if G != 0 {
		n = E
		C = G
		o = F
		goto q
	}
	H = E
	I = F
	goto h
j:
	T = S
	goto k
r:
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	az = Fn2468(m, b, ay)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = Fn2468(m, b, aB)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn11608(m, h, l0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto m
l:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0-52)))
	au = Fn2373(m, at, e+12)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
	aw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aw <= 0 {
		goto r
	}
	goto d
	goto d
}
func Fn2498(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, F, G, H, I, q, J, c, K, d, b, L, N, e, O, r int32
	var P, l, n, s, t, u, f, v, g, w, Q, o, R, S, T, h int32
	var p, x, U, y, V, W, X, i, j, z, A, Y, B, Z, C, aa int32
	var D, ab, E, ac, ad, ae, af int32
	k = 0
	F = m.G0
	m.G0 = F - 32
	G = m.G0
	if G < k {
		goto f
	}
	Fn2376(m, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if I != 2 {
		goto g
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[8]))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L == 8 {
		goto h
	}
	o = b
i:
	if o == 0 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Fn9530(m, 3, 1, S+16, 0, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	af = m.G0
	m.G0 = af + 32
	return
f:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	q = 2
	Fn9529(m, q, q)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	c = 0
	Fn9530(m, 1, c, c, c, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
c:
	h = l0 - -64
	p = 0
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if x != 8 {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	i = X
	j = k
d:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = z - 32
	Fn2376(m, A)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	B = z - 24
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	if Z == 0 {
		goto l
	}
	D = Fn2564(m, i, j, A, 2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if D == 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(B)))
	ac = *(*int32)(unsafe.Add(a, uint32(E)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	m.T0[ad].(func(*base.Module, int32, int32))(m, E, D)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
h:
	if b == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	e = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if e == b {
		goto c
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if O&1 != 0 {
		goto n
	}
	u = e
o:
	f = *(*int32)(unsafe.Add(a, uint32(u)+8))
	v = base.B2i32(f == b)
	if f == b {
		g = v
		goto e
	}
	if f != 0 {
		u = f
		goto o
	}
	g = v
e:
	w = g
p:
	if w != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, _consts[8]))
	o = Q
	goto i
n:
	r = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if r == 0 {
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+288))
	l = P
	n = r - 1
r:
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	t = base.B2i32(s == b)
	if s == b {
		g = t
		goto e
	}
	if n != 0 {
		l = l + 4
		n = n - 1
		goto r
	}
	g = t
	goto e
q:
	w = 0
	goto p
j:
	Fn9530(m, 9, 1, 0, 18, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
k:
	switch x - 1 {
	case 0:
		i = p
		j = k
		goto d
	default:
	case 5:
		goto s
	}
	y = Fn9547(m, h, 2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if y != 0 {
		i = p
		j = y
		goto d
	}
	Fn9530(m, 9, 2, 0, 35, h)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
s:
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	i = p
	j = U
	goto d
l:
	C = 0
	Fn11878(m, C, 8598238, C)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2513(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, B, c, C, k, l, D, h, E, F, n, o, G, p, q, r int32
	var s, H, d, t, i, I, J, u, K, L, N, e, j, O, P, v int32
	var w, Q, x, y, R, S, T, z, b, U, A, V, f, W, X, Y int32
	var Z, aa int32
	g = 0
	B = m.G0
	c = B - 16
	m.G0 = c
	Fn2376(m, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(k-3) <= 4294967293 {
		goto f
	}
	h = l0 + 48
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if E == 6 {
		goto g
	}
	n = 1
	o = Fn9547(m, h, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if o != 0 {
		d = o
		goto d
	}
	p = 9
	q = h
	r = 4
	s = n
h:
	Fn9530(m, p, s, 0, r, q)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
c:
	m.G0 = c + 16
	return
b:
	return
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = t - 32
	Fn2376(m, i)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(t-24)))
	if J == 0 {
		goto i
	}
	if k == 1 {
		goto j
	}
	e = l0 - -64
	j = Fn11639(m, e, c+11)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	if P == 1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if j == -1 {
		goto e
	}
	if uint32(j) <= uint32(A) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
f:
	l = 1
	Fn9529(m, l, 2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	p = l
	q = g
	r = g
	s = g
	goto h
g:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	d = F
	goto d
i:
	u = 0
	Fn11878(m, u, 8598238, u)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto c
j:
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn2512(m, i, d+16, L, 0, 1, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	goto c
k:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if v == 10 {
		goto l
	}
	x = e
	y = v
m:
	switch y&255 - 2 {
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
		z = 8710982
	}
C:
	b = z
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	Fn9537(m, 2, 8679510, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	goto c
A:
	z = 8705109
	goto C
o:
	b = 8780740
	goto a
n:
	b = 8800673
	goto a
v:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	b = 8493992
	goto a
z:
	b = 8896023
	goto a
y:
	b = 8891287
	goto a
s:
	b = 8414685
	goto a
x:
	b = 8839066
	goto a
w:
	b = 8839331
	goto a
u:
	b = 8869551
	goto a
r:
	b = 8758555
	goto a
q:
	b = 8494133
	goto a
p:
	b = 8459864
	goto a
t:
	R = *(*int32)(unsafe.Add(a, uint32(x)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+16))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	b = T + 16
	goto a
l:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	x = w + 8
	y = Q
	goto m
e:
	Fn2512(m, i, d+16, A, c+12, 1, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	W = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if W != 0 {
		goto D
	}
	Fn11806(m, f+8)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 4
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aa
	goto c
D:
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn9640(m, f, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn2519(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, C, b, D, j, k, l, E, g, n, o, p, F, q, h, G int32
	var d, e, i, r, H, s, I, J, K, L, N, O, P, Q, R, S int32
	var t, T, u, v, U, V, w, W, x, X, Y, y, z, A, B, Z int32
	var f int32
	_, _ = K, X
	c = 0
	C = m.G0
	b = C - 48
	m.G0 = b
	Fn2376(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(j) {
		goto f
	}
	if j == 0 {
		d = c
		e = c
		goto b
	}
	g = l0 + 48
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if n != 6 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if q != 0 {
		h = q
		goto d
	}
	d = c
	e = c
b:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = i - 16
	Fn2376(m, r)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	s = i - 8
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if I != 0 {
		goto h
	}
	if 157 <= uint32(d) {
		goto i
	}
	if d != 0 {
		goto j
	}
	R = Fn2387(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	t = R
k:
	Fn25605(m, b+12, t)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	u = 12
	v = i - u
	U = Fn23190(m, b+u, v)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = U
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w <= 0 {
		goto l
	}
	Fn2381(m, w, 8587776)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	x = -1
m:
	X = Fn25590(m, b+12)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	f = x
c:
	m.G0 = b + 48
	return f
a:
	return 0
e:
	Fn9530(m, y, B, 0, z, A)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	f = -1
	goto c
f:
	k = 1
	l = 0
	Fn9529(m, l, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	y = k
	z = c
	A = l
	B = c
	goto e
d:
	G = *(*int32)(unsafe.Add(a, uint32(h)+12))
	d = G
	e = h + 16
	goto b
g:
	o = 1
	if n == o {
		d = c
		e = c
		goto b
	}
	p = Fn9547(m, g, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if p != 0 {
		h = p
		goto d
	}
	y = 9
	z = 5
	A = g
	B = o
	goto e
h:
	Fn2382(m, r, 1, 8873261)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = -1
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = 156
	K = Fn11852(m, b+12, 0, 8518154, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn2381(m, 1, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9443(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = -1
	goto c
j:
	t = e
	goto k
l:
	x = 0
	goto m
}
func Fn2522(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, r, b, s, t, g, u, h, v, d, w, x, i, j, y, k int32
	var l, n, o, z, e, A, B, C, D, E, F, G, H, I, J, p int32
	var K, L, N, O, P, q, f, Q, R, S, T int32
	_, _, _ = B, Q, S
	c = 0
	r = m.G0
	b = r - 144
	m.G0 = b
	s = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	Fn2376(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != g {
		goto e
	}
	d = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 6 {
		goto f
	}
	i = 1
	j = Fn9547(m, d, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if j != 0 {
		e = j
		goto b
	}
	k = d
	l = i
	n = 9
	o = 4
g:
	Fn9530(m, n, l, 0, o, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	S = Fn26714(m, b+80)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		m.G0 = b + 144
		return
	}
a:
	return
b:
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	B = Fn2395(m, b+80, e+16, A, b+76)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, _consts[9])) = D
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if 0 < E {
		goto h
	}
	Fn23202(m, b+12, b+80)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, _consts[9])) = H
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if 0 < I {
		goto i
	}
	p = Fn2396(m, b+12, b+76)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, _consts[9])) = L
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if 0 < N {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	P = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if P&64 != 0 {
		goto k
	}
	q = 262
l:
	f = q
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	Q = Fn26714(m, b+12)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
e:
	h = 1
	Fn9529(m, h, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = c
	l = c
	n = g
	o = 0
	goto g
f:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	e = x
	goto b
h:
	Fn2377(m, 0, 8758236)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
i:
	Fn2377(m, 0, 8643478)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = 2
	goto d
j:
	Fn2377(m, 0, 9165414)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	f = 2
	goto d
k:
	q = 6
	goto l
}
func Fn2581(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, t, b, u, j, v, k, w, f, x, y, l, n, z, o, p int32
	var q, r, A, g, B, h, C, D, E, F, c, G, H, I, J, d int32
	var K, s, L, i, N, O int32
	_ = N
	e = 0
	t = m.G0
	b = t - 80
	m.G0 = b
	Fn2376(m, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != j {
		goto d
	}
	f = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 6 {
		goto e
	}
	l = 1
	n = Fn9547(m, f, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if n != 0 {
		g = n
		goto b
	}
	o = f
	p = l
	q = 9
	r = 4
f:
	Fn9530(m, q, p, 0, r, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
g:
	m.G0 = b + 80
	return
a:
	return
b:
	B = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	h = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 24309316
	C = Fn2395(m, b+8, g+16, B, b+72)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == -1 {
		goto h
	}
	c = Fn24776(m, b+8, b+77, 3, b+72)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, _consts[9])) = H
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if 0 < I {
		goto i
	}
	d = Fn9490(m, c&-8+24)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	s = d + 16
	if c != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(c+s))) = uint8(L)
	i = 262
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	N = Fn26714(m, b+8)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto g
d:
	k = 1
	Fn9529(m, k, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	o = e
	p = e
	q = j
	r = 0
	goto f
e:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	g = y
	goto b
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn2381(m, E, 9174817)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	i = h
	goto c
i:
	Fn2377(m, 0, 8673526)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	i = h
	goto c
j:
	base.MemoryCopy(m, s, b+77, c)
	goto k
}
func Fn2618(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, s, b, t, u, v, w, i, x, y, z, c, j, A, k, B int32
	var l, C, D, E, n, F, d, e, o, G, H, I, p, J, q, f int32
	var r, K, g, L, N, O, P, Q, R int32
	h = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	Fn2376(m, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	w = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 28
	if v == 8 {
		goto d
	}
	i = 0
e:
	x = Fn9566(m, u, i, 8389722, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == -1 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = *(*int32)(unsafe.Add(a, uint32(z)))
	j = c - 16
	Fn2376(m, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = c - 8
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if B == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if 24 <= uint32(D) {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+28))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	o = 2
	if uint32(o) <= uint32(e-o) {
		goto h
	}
	p = 0
	Fn8929(m, p, 8192, 8944032, p)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if e == 3 {
		goto i
	}
	q = -1
j:
	f = q
c:
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	K = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g = c - 12
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+36))
	m.T0[N].(func(*base.Module, int32, int32, int32, int32))(m, r, K, f, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, _consts[9])) = P
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 < Q {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 32
	return
a:
	return
d:
	i = l0 + 16
	goto e
f:
	l = 0
	Fn11878(m, l, 8622578, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
g:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if E == 8 {
		goto l
	}
	n = 2
m:
	Fn9538(m, n, 8890048, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
l:
	n = 1
	goto m
h:
	if e == 4 {
		goto n
	}
	H = Fn11642(m, d, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	f = H
	goto c
n:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	f = G
	goto c
i:
	q = 1
	goto j
k:
	Fn2384(m, j, 8711206)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2628(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, c, b, v, w, x, y, j, z, A, B, C, k, D, E, f int32
	var l, F, n, o, G, H, g, I, J, K, L, p, N, O, q, r int32
	var s, h, d, e, P, t, Q, u, R, S int32
	_ = R
	i = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	Fn2376(m, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	y = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(b))) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c + -4
	if x == 8 {
		goto f
	}
	j = 0
g:
	z = Fn9566(m, w, j, 8719932, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == -1 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if 2 <= uint32(B) {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f = *(*int32)(unsafe.Add(a, uint32(E)))
	l = f - 16
	Fn2376(m, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if n == 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	g = f - 12
	Fn22939(m, c+-44, n, H, g)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, _consts[9])) = J
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 < K {
		goto j
	}
	p = c + -44
	N = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	switch N {
	case 0:
		s = 9357320
		goto c
	case 1:
		goto k
	case 2:
		goto l
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	m.G0 = b - -64
	return
f:
	j = l0 + 16
	goto g
h:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if C == 8 {
		goto m
	}
	k = 2
n:
	Fn9538(m, k, 9114832, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
m:
	k = 1
	goto n
i:
	o = 0
	Fn11878(m, o, 8622578, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	R = Fn25590(m, c+-44)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
j:
	Fn2384(m, l, 8924711)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	u = 2
	goto d
e:
	d = Fn28022(m, h)
	a = m.M
	e = Fn9490(m, d&-8+24)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	t = e + 16
	if d != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(d+t))) = uint8(Q)
	u = 262
	goto d
c:
	h = s
	goto e
k:
	s = c + -25
	goto c
l:
	O = *(*int32)(unsafe.Add(a, uint32(p)+28))
	q = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if q != 0 {
		goto q
	}
	r = 9357320
r:
	h = r
	goto e
q:
	r = q
	goto r
o:
	base.MemoryCopy(m, t, h, d)
	goto p
}
func Fn2762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, r, d, s, k, l, n, g, h, t, c, u, o, v, w, x int32
	var i, y, z, A, B, p, b, C, q, D, E, F, j, G, H, I int32
	var J, e int32
	f = 0
	r = m.G0
	d = r - 16
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	if f < s {
		e = f
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	if k <= 0 {
		goto d
	}
	if l1 != 0 {
		goto e
	}
	l = 0
f:
	n = l1 & 7
	if n != 0 {
		goto g
	}
	g = 0
h:
	if uint32(l-g) <= 123 {
		goto i
	}
	if l1 == 0 {
		goto j
	}
	b = Fn25408(m, l1+g, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(b))) = 20842584
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	if l0 == b {
		e = b
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	E = Fn26992(m, 0, D, d+12)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	j = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if j != 0 {
		goto k
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = 4294967295
	J = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = J
	e = b
b:
	m.G0 = d + 16
	return e
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 132
	e = f
	goto b
e:
	l = k
	goto f
g:
	g = 8 - n
	goto h
i:
	h = Fn25472(m, 124)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if h != 0 {
		goto l
	}
	p = 7
m:
	*(*int32)(unsafe.Add(a, uint32(l3))) = p
	e = h
	goto b
a:
	return 0
l:
	c = Fn25408(m, h, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(c))) = 20842584
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	if l0 != c {
		goto n
	}
o:
	p = -126
	goto m
n:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	w = Fn26992(m, 0, v, d+8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = w
	i = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if i != 0 {
		goto p
	}
q:
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = 4294967295
	B = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = B
	goto o
p:
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	m.T0[z].(func(*base.Module, int32))(m, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto q
j:
	e = 0
	goto b
k:
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	m.T0[H].(func(*base.Module, int32))(m, j)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3461(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, b, d, v, w, n, g, h, o, e, x, p, i, y, z, A int32
	var B, q, r, j, c, k, s, f, C, t, l int32
	u = base.B2i32(uint32(l2) <= uint32(l1))
	if uint32(l2) <= uint32(l1) {
		goto b
	}
	b = 0
c:
	d = l1 + b
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	w = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[11])))
	if w == 255 {
		goto d
	}
	q = b + 1
	if l1+q != l2 {
		b = q
		goto c
	}
	if u == 0 {
		goto e
	}
f:
	return l2
b:
	return l1
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(n) < uint32(g+b) {
		goto h
	}
	i = g
i:
	if b != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b + i
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if y == 59 {
		goto l
	}
m:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	return d
h:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	o = n - h
	e = Fn3535(m, h, o+b+4096)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = e
	if e == 0 {
		goto g
	}
	p = e + (g - h)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = e + o + b + 4096
	i = p
	goto i
a:
	return 0
j:
	base.MemoryCopy(m, i, l1, b)
	goto k
l:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3119(m, z, d, 48)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto m
e:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	c = l2 - l1
	if uint32(r) < uint32(j+c) {
		goto n
	}
	l = j
o:
	if c != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c + l
	return l2
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	goto f
n:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	s = c + r - k + 4096
	f = Fn3535(m, k, s)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = f
	if f == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = f + s
	t = f + (j - k)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = t
	l = t
	goto o
p:
	base.MemoryCopy(m, l, l1, c)
	goto q
}
func Fn3550(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, x, j, y, e, z, c, A, B, k, C, D, f, l, n, g int32
	var T, U, E, F, G, V, d, W, X, H, I, o, p, b, q, Y int32
	var r, J, Z, K, L, aa, s, t, ab, N, u, O, ac, P, ad, h int32
	var Q, R, ae, v, af, S, ag, i int32
	w = 0
	if l3 != 0 {
		i = l3
		goto b
	}
	x = l0 + l1<<2
	if l1 != 0 {
		goto g
	}
	k = w
h:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[12])))
	D = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[13])))
	if uint32(C) < uint32(D+k+2) {
		goto i
	}
	I = D
j:
	if l1 != 0 {
		goto k
	}
	v = I
l:
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[13]))) = v + 1
	af = 46
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(af)
	S = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[13])))
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(S)
	i = S
b:
	return i
g:
	j = l0
	y = w
m:
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(e) < 128 {
		c = 1
		goto c
	}
	if uint32(e) < 2048 {
		c = 2
		goto c
	}
	if uint32(e) < 65536 {
		c = 3
		goto c
	}
	if uint32(e) < 1114112 {
		goto n
	}
	z = 0
o:
	c = z
c:
	if c == 0 {
		goto p
	}
	A = c + y
	B = j + 4
	if uint32(B) < uint32(x) {
		j = B
		y = A
		goto m
	}
	k = A
	goto h
n:
	z = 4
	goto o
p:
	return 12
i:
	f = 2
	l = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[14])))
	n = k + (C-l)<<(uint(f)%32) + f
	if l2 == l {
		goto q
	}
	G = Fn3535(m, l, n)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto e
	}
	if G == 0 {
		i = f
		goto b
	}
	d = G
f:
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[12]))) = d + n
	W = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[14]))) = d
	X = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[13])))
	H = d + (X - W)
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[13]))) = H
	I = H
	goto j
q:
	g = Fn3534(m, n)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto e
	}
	if g == 0 {
		i = f
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[13])))
	E = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[14])))
	F = U - E
	if F == 0 {
		d = g
		goto f
	}
	base.MemoryCopy(m, g, E, F)
	d = g
	goto f
e:
	return 0
k:
	o = l0
r:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[12])))
	b = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(b) <= 127 {
		goto s
	}
	if uint32(b) <= 2047 {
		goto t
	}
	if uint32(b) <= 65535 {
		goto u
	}
	if 1114111 < uint32(b) {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[13])))
	if uint32(p) < uint32(s+4) {
		goto a
	}
	t = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[13]))) = s + t
	ab = int32(uint32(b)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(ab)
	N = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[13]))) = N + t
	u = 63
	O = 128
	ac = int32(uint32(b)>>12)&u | O
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(ac)
	P = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[13]))) = P + t
	ad = int32(uint32(b)>>6)&u | O
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(ad)
	h = b&u | -128
d:
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[13]))) = Q + 1
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(h)
a:
	R = o + 4
	if uint32(R) < uint32(x) {
		o = R
		goto r
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[13])))
	v = ae
	goto l
s:
	h = b
	goto d
t:
	q = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[13])))
	if uint32(p) < uint32(q+2) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[13]))) = q + 1
	Y = int32(uint32(b)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(Y)
	h = b&63 | -128
	goto d
u:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[13])))
	if uint32(p) < uint32(r+3) {
		goto a
	}
	J = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[13]))) = r + J
	Z = int32(uint32(b)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(Z)
	K = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[13]))) = K + J
	L = 63
	aa = int32(uint32(b)>>6)&L | 128
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(aa)
	h = b&L | -128
	goto d
	goto a
}
func Fn3707(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, c, l, f, g, n, o, p, q, r, s, t, u, v, h int32
	var d, e, w, x, y, z, A, B, C, D, E, F, i, G, H, I int32
	var J, K, L, N, O, P, Q, b, R int32
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	switch c & 255 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	f = c & -256
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = f
	if 18433 <= uint32(c&65280) {
		goto g
	}
	h = f
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = h + 1024
	d = -1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>18)&63)+uint32(_consts[15]))))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, w, x)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z < 0 {
		b = d
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>12)&63)+uint32(_consts[15]))))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = m.T0[D].(func(*base.Module, int32, int32) int32)(m, B, C)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E < 0 {
		b = d
		goto b
	}
	i = e | l0&255
	G = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>6)&63)+uint32(_consts[15]))))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	J = m.T0[I].(func(*base.Module, int32, int32) int32)(m, G, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J < 0 {
		b = d
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(i&63)+uint32(_consts[15]))))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	P = m.T0[O].(func(*base.Module, int32, int32) int32)(m, L, N)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P < 0 {
		b = d
		goto b
	}
c:
	b = 0
b:
	R = m.G0
	m.G0 = R + 32
	return b
d:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = c + 1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l | l0<<8&65280
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = c | 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0 << 16 & 16711680
	goto c
g:
	g = -1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, 13, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p < 0 {
		b = g
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, 10, r)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t < 0 {
		b = g
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	h = v & -65281
	goto h
a:
	return 0
}
func Fn3709(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, k, l, g, h, i, n, o, p, q, b, r, s, t, e, u int32
	var f, v, w, x, y, z, A, B, C, D, E, F, G, c, j, H int32
	d = 0
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < d {
		goto e
	}
	g = l0 - 9
	if int32(1)<<(uint(g)%32)&8388627 != 0 {
		goto f
	}
	h = 0
g:
	if h != 0 {
		c = d
		goto a
	}
	if l0 == 61 {
		c = d
		goto a
	}
	i = l0 - 65
	if uint32(i) < 26 {
		b = i
		goto b
	}
	if uint32(l0-97) <= 25 {
		goto h
	}
	if uint32(l0-48) <= 9 {
		goto i
	}
	switch l0 - 43 {
	case 0:
		b = 62
		goto b
	default:
	case 4:
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, -1, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	j = p >> 31
k:
	H = m.G0
	m.G0 = H + 32
	return j
e:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = c
	goto k
f:
	h = base.B2i32(uint32(g) <= 23)
	goto g
b:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	switch r {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	e = -1
	u = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	f = u | b
	v = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, int32(uint32(f)>>16)&255, v)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	if x < 0 {
		c = e
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, int32(uint32(f)>>8)&255, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	if B < 0 {
		c = e
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = m.T0[E].(func(*base.Module, int32, int32) int32)(m, f&255, D)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	if F < 0 {
		c = e
		goto a
	}
d:
	c = 0
	goto a
h:
	b = l0 - 71
	goto b
i:
	b = l0 + 4
	goto b
j:
	b = 63
	goto b
c:
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 3
	t = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = t | b<<6
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 2
	s = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = s | b<<12
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = b << 18
	goto d
}
func Fn3712(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, k, e, l, b, f, g, c, h, i, j int32
	if uint32(l0-9400) <= 270 {
		goto a
	}
	if uint32(l0-9964) <= 375 {
		goto b
	}
	j = 0
c:
	return j
a:
	switch l0 - 9408 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	if uint32(l0-9541) <= 5 {
		goto f
	}
	if l0 == 9660 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[18]))))
	if 57344 < uint32(b) {
		goto h
	}
	f = b
i:
	if 61440 < uint32(b) {
		goto j
	}
	g = f
k:
	return g
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 127479
	return 127482
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 127466
	return 127480
f:
	d = l0 << 1
	k = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[16]))))
	e = 127397
	*(*int32)(unsafe.Add(a, uint32(l1))) = k + e
	l = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[17]))))
	return l + e
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 35
	return 8419
h:
	f = b | 983040
	goto i
j:
	g = b | 65536
	goto k
b:
	if l0 == 10064 {
		goto l
	}
	if uint32(l0-10150) <= 8 {
		goto m
	}
	if l0 != 10288 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 48
	return 8419
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 127471
	return 127477
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0 - 10101
	return 8419
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[19]))))
	if 57344 < uint32(c) {
		goto p
	}
	h = c
q:
	if 61440 < uint32(c) {
		goto r
	}
	i = h
s:
	j = i
	goto c
n:
	if l0 != 10231 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 127482
	return 127480
p:
	h = c | 983040
	goto q
r:
	i = c | 65536
	goto s
}
func Fn3887(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, g, u, v, w, x, y, z, o, O, P, A, B, p, q int32
	var r, C, b, s, c, d, Q, R, S, T, h, i, D, E, F, G int32
	var H, I, t, U, V, J, K, j, k, L, N, l, n int32
	e = l1 << 2
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(f-g) < uint32(e) {
		goto d
	}
	p = g
	q = f
e:
	if l1 == 0 {
		l = p
		n = q
		goto a
	}
	r = l0
	C = l1
	b = p
	s = q
	c = e - 4
f:
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(d) <= 1114111 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	Fn3937(m, d, 2913, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(c) <= uint32(h-i) {
		j = i
		k = h
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	E = 1
	F = h - D - 16
	G = int32(uint32(F) >> (uint(E) % 32))
	if uint32(c) < uint32(G) {
		goto h
	}
	H = c
i:
	I = H + F
	t = Fn9507(m, D, E, I, 17)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if t == 0 {
		l = i
		n = h
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = t
	J = 16
	K = t + J
	j = K + (i - V) - J
	k = K + I
c:
	L = 4
	N = C - 1
	if N != 0 {
		r = r + L
		C = N
		b = j
		s = k
		c = c - L
		goto f
	}
	l = j
	n = k
a:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	return
d:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	v = 1
	w = f - u - 16
	x = int32(uint32(w) >> (uint(v) % 32))
	if uint32(e) < uint32(x) {
		goto j
	}
	y = e
k:
	z = y + w
	o = Fn9507(m, u, v, z, 17)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if o == 0 {
		l = g
		n = f
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = o
	A = 16
	B = o + A
	p = B + (g - P) - A
	q = B + z
	goto e
j:
	y = x
	goto k
b:
	return
g:
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(d)
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(Q)
	R = int32(uint32(d) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(R)
	S = int32(uint32(d) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(S)
	j = b + 4
	k = s
	goto c
h:
	H = G
	goto i
}
func Fn3890(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, g, u, v, w, x, y, z, o, O, P, A, B, p, q int32
	var r, C, b, s, c, d, Q, R, S, T, h, i, D, E, F, G int32
	var H, I, t, U, V, J, K, j, k, L, N, l, n int32
	e = l1 << 2
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(f-g) < uint32(e) {
		goto d
	}
	p = g
	q = f
e:
	if l1 == 0 {
		l = p
		n = q
		goto a
	}
	r = l0
	C = l1
	b = p
	s = q
	c = e - 4
f:
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(d) <= 1114111 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	Fn3937(m, d, 2914, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(c) <= uint32(h-i) {
		j = i
		k = h
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	E = 1
	F = h - D - 16
	G = int32(uint32(F) >> (uint(E) % 32))
	if uint32(c) < uint32(G) {
		goto h
	}
	H = c
i:
	I = H + F
	t = Fn9507(m, D, E, I, 17)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if t == 0 {
		l = i
		n = h
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = t
	J = 16
	K = t + J
	j = K + (i - V) - J
	k = K + I
c:
	L = 4
	N = C - 1
	if N != 0 {
		r = r + L
		C = N
		b = j
		s = k
		c = c - L
		goto f
	}
	l = j
	n = k
a:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	return
d:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	v = 1
	w = f - u - 16
	x = int32(uint32(w) >> (uint(v) % 32))
	if uint32(e) < uint32(x) {
		goto j
	}
	y = e
k:
	z = y + w
	o = Fn9507(m, u, v, z, 17)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if o == 0 {
		l = g
		n = f
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = o
	A = 16
	B = o + A
	p = B + (g - P) - A
	q = B + z
	goto e
j:
	y = x
	goto k
b:
	return
g:
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(d)
	R = int32(uint32(d) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(R)
	S = int32(uint32(d) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(S)
	j = b + 4
	k = s
	goto c
h:
	H = G
	goto i
}
func Fn4020(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, n, o, p, g, q, r, s, e, f, t, u, v, w, x int32
	var y, z, d, h, A, B, C, D, E, F, G, i, H, I, J, K int32
	var j, L, N, O, P, k, Q, R, S, T, l, U, V, W, X, Y int32
	var Z, aa, ab int32
	c = m.G0
	b = c + -64
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c + -4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c + -12
	if o == 8 {
		goto d
	}
	g = 0
e:
	q = Fn9566(m, n, g, 8556841, c+-32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	f = *(*int32)(unsafe.Add(a, uint32(e-8)))
	if f == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if w == 0 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	C = *(*int32)(unsafe.Add(a, uint32(h)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, h, A, B)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa-8)))
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b - -64
	return
d:
	g = l0 + 16
	goto e
a:
	return
f:
	t = *(*int32)(unsafe.Add(a, uint32(e)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	Fn11878(m, 0, 8916315, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
g:
	x = *(*int32)(unsafe.Add(a, uint32(e)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	Fn11878(m, 0, 8895217, c+-48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
h:
	G = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if G&1 == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(i)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+108))
	J = m.T0[I].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	L = *(*int32)(unsafe.Add(a, uint32(j)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+116))
	O = m.T0[N].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = *(*int32)(unsafe.Add(a, uint32(k)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+108))
	S = m.T0[R].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	U = *(*int32)(unsafe.Add(a, uint32(l)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+112))
	W = m.T0[V].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn4099(m, O, S, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn4347(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, t, d, h, u, i, v, w, b, e, x, y, j, k, z, l int32
	var n, o, p, A, f, B, C, D, E, F, q, c, G, r, H, I int32
	var J, K, L, N, O, P, Q, R, s, S, T, U int32
	g = 0
	t = m.G0
	d = t - 16
	m.G0 = d
	h = 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != h {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(w-8)))
	e = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 6 {
		goto g
	}
	j = 1
	k = Fn9547(m, e, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if k != 0 {
		f = k
		goto c
	}
	l = 9
	n = e
	o = j
	p = 4
h:
	Fn9530(m, l, o, 0, p, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	return
c:
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if B == 0 {
		goto i
	}
	D = int32(*(*uint16)(unsafe.Add(a, _consts[22])))
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(D)
	E = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if F != 0 {
		goto j
	}
k:
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if K == 0 {
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	s = m.T0[R].(func(*base.Module, int32, int32) int32)(m, b, f)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if s == -1 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	goto b
f:
	i = 1
	Fn9529(m, i, i)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		l = h
		n = g
		o = g
		p = 0
		goto h
	}
a:
	return
g:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	f = y
	goto c
i:
	Fn9543(m, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
j:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	c = *(*int32)(unsafe.Add(a, uint32(b)+92))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	r = G - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r == q {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if I&-1008 != 0 {
		goto d
	}
	Fn11215(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto k
n:
	Fn11600(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto d
l:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	N = *(*int32)(unsafe.Add(a, uint32(L)+16))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 16
	Fn11878(m, 0, 8895041, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
m:
	T = Fn28015(m, b+32, 9211274)
	a = m.M
	if T != 0 {
		goto o
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	Fn4332(m, b, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn4780(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var V, b, W, X, Y, x, Z, aa, e, k, ab, y, ac, ad, ae, af int32
	var ag, z, ah, ai, A, c, B, aj, ak, l, n, al, C, o, D, f int32
	var g, am, E, an, ao, F, p, G, q, h, H, I, ap, aq, ar, as int32
	var at, au, av, aw, ax, ay, J, d, K, az, aA, r, s, aB, L, t int32
	var N, i, j, aC, O, aD, aE, P, u, Q, v, w, R, aF, S, T int32
	var aG, aH, aI, aJ, U, aK, aL, aM, aN, aO int32
	_, _, _, _, _, _, _ = ac, ah, aj, aw, az, aI, aL
	V = m.G0
	b = V - 48
	m.G0 = b
	W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 40
	X = Fn9565(m, W, 9067644, b+32)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == -1 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(x)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	e = x - aa
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto j
	}
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if ae != 1 {
		goto e
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(k)+228)))
	if af&128 != 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, _consts[25]))
	z = 0
	ah = Fn10008(m, ag, z, 8401626, z)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
j:
	ab = *(*int32)(unsafe.Add(a, _consts[25]))
	y = 0
	ac = Fn10008(m, ab, y, 8490653, y)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
e:
	A = k + 36
	c = *(*int32)(unsafe.Add(a, uint32(b)+40))
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if B == 0 {
		goto k
	}
	l = B
l:
	n = *(*int32)(unsafe.Add(a, uint32(A)+16))
	al = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = *(*int32)(unsafe.Add(a, uint32(n+(al|l)<<2)))
	if C == -1 {
		goto m
	}
	o = C + n
	D = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if D == c {
		q = o
		goto f
	}
	f = o
	g = D
n:
	am = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if am != l {
		goto c
	}
	if g == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if E != an {
		goto c
	}
	ao = Fn28009(m, g+16, c+16, E)
	a = m.M
	if ao == 0 {
		q = f
		goto f
	}
c:
	F = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if F == -1 {
		goto o
	}
	p = F + n
	G = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if G != c {
		f = p
		g = G
		goto n
	}
	q = p
f:
	h = q
g:
	if h == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H)+106)))
	if I&4 != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+229)))
	if aq&1 != 0 {
		goto p
	}
	S = H
	T = I
q:
	aG = T&65529 | 4
	*(*uint16)(unsafe.Add(a, uint32(S)+106)) = uint16(aG)
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	aI = Fn4823(m, aH, b+44)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if U == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	aK = *(*int32)(unsafe.Add(a, _consts[26]))
	aL = Fn10008(m, aK, 0, 8580673, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn9443(m, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
k:
	aj = Fn11774(m, c)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = ak
	goto l
m:
	h = 0
	goto g
o:
	h = 0
	goto g
p:
	ar = Fn4885(m, e)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == -1 {
		goto r
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	J = ay + 36
	d = *(*int32)(unsafe.Add(a, uint32(b)+40))
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if K == 0 {
		goto s
	}
	r = K
t:
	s = *(*int32)(unsafe.Add(a, uint32(J)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(J)+12))
	L = *(*int32)(unsafe.Add(a, uint32(s+(aB|r)<<2)))
	if L == -1 {
		goto u
	}
	t = L + s
	N = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if N == d {
		v = t
		goto h
	}
	i = t
	j = N
v:
	aC = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aC != r {
		goto d
	}
	if j == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if O != aD {
		goto d
	}
	aE = Fn28009(m, j+16, d+16, O)
	a = m.M
	if aE == 0 {
		v = i
		goto h
	}
d:
	P = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if P == -1 {
		goto w
	}
	u = P + s
	Q = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if Q != d {
		i = u
		j = Q
		goto v
	}
	v = u
h:
	w = v
i:
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(R)+106)))
	S = R
	T = aF
	goto q
r:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = au
	av = *(*int32)(unsafe.Add(a, _consts[26]))
	aw = Fn10008(m, av, 0, 8787984, b+16)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
s:
	az = Fn11774(m, d)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = aA
	goto t
u:
	w = 0
	goto i
w:
	w = 0
	goto i
}
func Fn4926(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, x, b, k, l, y, e, z, n, o, A, p, f, q, B, C int32
	var r, g, D, E, s, F, G, h, i, j, t, u, v, w, H, c int32
	var I, J, K, L, N, O, P, Q, R int32
	d = 0
	x = m.G0
	b = x - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(k-3) <= 4294967293 {
		goto f
	}
	e = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z != 6 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if p != 0 {
		f = p
		goto d
	}
	r = 0
h:
	if k == 1 {
		goto c
	}
	g = l0 - -64
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if D == 4 {
		goto i
	}
	s = 2
	F = Fn9553(m, g, b+12, s)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto c
	}
	h = g
	i = s
	j = 0
e:
	t = 9
	u = h
	v = i
	w = j
j:
	Fn9530(m, t, v, 0, w, u)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	c = Fn8910(m, r+16, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if c == 0 {
		goto k
	}
	J = Fn8909(m, c, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = Fn12075(m, c, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn9443(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if O != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
f:
	l = 1
	Fn9529(m, l, 2)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		t = l
		u = d
		v = d
		w = d
		goto j
	}
a:
	return
d:
	q = 16
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	C = Fn28022(m, f+q)
	a = m.M
	if B == C {
		r = f
		goto h
	}
	h = e
	i = 1
	j = q
	goto e
g:
	n = 1
	o = Fn9547(m, e, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if o != 0 {
		f = o
		goto d
	}
	h = e
	i = n
	j = 16
	goto e
i:
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	*(*int32)(unsafe.Add(a, _consts[27])) = 29
	goto b
l:
	Fn9443(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	*(*int32)(unsafe.Add(a, _consts[27])) = 63
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	R = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[27])) = R
	goto b
}
func Fn4939(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, x, b, y, h, z, f, A, B, i, C, D, j, k, l, n int32
	var E, d, F, G, H, o, I, J, p, q, K, r, s, L, N, O int32
	var t, c, P, Q, u, R, v, S, g, w int32
	e = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 2 {
		goto h
	}
	f = l0 - -64
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if A == 4 {
		goto i
	}
	i = 2
	C = Fn9553(m, f, b+28, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C != 0 {
		goto d
	}
	j = f
	k = i
	l = 9
j:
	n = 0
	Fn9530(m, l, k, n, n, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
c:
	m.G0 = b + 32
	return
d:
	d = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch F - 4 {
	case 0:
		goto k
	default:
	case 5:
		goto l
	}
	I = Fn9553(m, d, b+24, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if I != 0 {
		goto e
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if p == 10 {
		goto m
	}
	r = d
	s = p
n:
	switch s&255 - 2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	case 5:
		goto t
	case 6:
		goto u
	case 7:
		goto v
	case 8, 9, 13, 15:
		goto w
	case 10:
		goto x
	case 11:
		goto y
	case 12:
		goto z
	case 14:
		goto A
	case 16:
		goto B
	case 17:
		goto C
	default:
		t = 8710982
	}
D:
	c = t
a:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	Fn9537(m, 1, 8681845, b+16)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto c
h:
	h = 2
	Fn9529(m, h, h)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		j = e
		k = e
		l = 1
		goto j
	}
b:
	return
i:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	goto d
f:
	if u < 0 {
		goto E
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 21 <= uint32(v) {
		goto F
	}
	S = int32(*(*int16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[29]))))
	g = S
G:
	if 0 <= g {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, _consts[28]))
	if w == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	*(*int32)(unsafe.Add(a, _consts[27])) = w
	goto c
e:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	u = Q
	goto f
k:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	u = o
	goto f
l:
	G = Fn4921(m, d, b+24)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G != -1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
B:
	t = 8705109
	goto D
p:
	c = 8780740
	goto a
o:
	c = 8800673
	goto a
w:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	c = 8493992
	goto a
A:
	c = 8896023
	goto a
z:
	c = 8891287
	goto a
t:
	c = 8414685
	goto a
y:
	c = 8839066
	goto a
x:
	c = 8839331
	goto a
v:
	c = 8869551
	goto a
s:
	c = 8758555
	goto a
r:
	c = 8494133
	goto a
q:
	c = 8459864
	goto a
u:
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+16))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	c = O + 16
	goto a
m:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	r = q + 8
	s = K
	goto n
E:
	*(*int32)(unsafe.Add(a, uint32(b))) = 2147483647
	Fn8929(m, 0, 2, 8959761, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	*(*int32)(unsafe.Add(a, _consts[27])) = 8
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	goto c
F:
	*(*int32)(unsafe.Add(a, _consts[28])) = 28
	g = -1
	goto G
}
func Fn4976(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, x, f, g, y, b, n, o, p, q, h, z, A, B, e, C int32
	var r, i, D, s, j, t, u, k, E, F, G, l, H, v, w, I int32
	var J, K, c int32
	var L, N, O int64
	d = 0
	x = m.G0
	f = x - 16
	m.G0 = f
	L = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = L
	g = l2 - l1
	y = m.G0
	b = y - 32
	m.G0 = b
	n = f + 8
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	q = d
	h = d
d:
	z = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m.T0[z].(func(*base.Module, int32, int32))(m, b+16, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	if B != 0 {
		c = d
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+16))
	e = int32(int64(base.I32_wrap_i64(N)<<(uint(h<<3)%32)) | int64(q))
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	r = C + h
	if uint32(r) < 4 {
		q = e
		h = r
		goto d
	}
	if g == -1 {
		goto e
	}
	i = g + 1
	if i&g == 0 {
		goto f
	}
	D = base.I32_rem_u_s(int32(-1), i)
	s = -2 - D
	if uint32(e) <= uint32(s) {
		w = e
		goto c
	}
	j = 1
g:
	t = 0
	u = t
	k = t
h:
	E = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m.T0[E].(func(*base.Module, int32, int32))(m, b+16, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	if G != 0 {
		c = d
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+16))
	l = int32(int64(base.I32_wrap_i64(O)<<(uint(k<<3)%32)) | int64(u))
	H = *(*int32)(unsafe.Add(a, uint32(b)+24))
	v = H + k
	if uint32(v) < 4 {
		u = l
		k = v
		goto h
	}
	if uint32(l) <= uint32(s) {
		w = l
		goto c
	}
	if j != 50 {
		j = j + 1
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 50
	J = *(*int32)(unsafe.Add(a, _consts[30]))
	Fn11878(m, J, 8501934, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	c = d
a:
	m.G0 = b + 32
	m.G0 = f + 16
	return c + l1
b:
	return 0
e:
	c = e
	goto a
f:
	c = e & g
	goto a
c:
	I = base.I32_rem_u_s(w, i)
	c = I
	goto a
}
func Fn5208(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, f, b, o, p, q, g, r, s, h, t, u, d, v, w, x int32
	var y, z, A, i, j, B, C, c, D, E, k, F, e, G, l, H int32
	_ = w
	n = m.G0
	f = 16
	b = n - f
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	q = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if p == 8 {
		goto d
	}
	g = 0
e:
	r = Fn9566(m, o, g, 9069318, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if t == 8 {
		goto f
	}
g:
	v = *(*int32)(unsafe.Add(a, _consts[32]))
	w = Fn9987(m, v, 8413250, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
h:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(d)+120)))
	if i&1 != 0 {
		goto i
	}
	if i == 0 {
		goto j
	}
k:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if D != 10 {
		goto l
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = H + 1
	goto b
d:
	g = l0 + f
	goto e
a:
	return
m:
	y = Fn5550(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if 0 <= y {
		goto h
	}
	Fn5017(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto c
f:
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	d = *(*int32)(unsafe.Add(a, uint32(u-8)))
	if d != 0 {
		goto m
	}
	goto g
i:
	j = 0
	Fn8929(m, j, 1, 9289875, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	C = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+120)) = uint16(C)
	goto k
l:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if k&65280 == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 1
	goto b
}
func Fn5342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var q, a, r, f, s, t, g, c, h, i, j, k, d, l, n, o int32
	var p, u, v, w, x, y, e int32
	q = m.G0
	a = q - 80
	m.G0 = a
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a+52))) = a + 56
	*(*int32)(unsafe.Add(b, uint32(a+48))) = a + 68
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = a + 60
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = a + 72
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = a - -64
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = a + 76
	f = -1
	s = Fn9565(m, r, 8509706, a+32)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		e = f
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(a)+72))
	c = *(*int32)(unsafe.Add(b, uint32(a)+60))
	if 1 < uint32(c) {
		goto e
	}
	if c != 1 {
		goto b
	}
	h = 43
	i = 45
f:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if base.B2i32(h != j)&base.B2i32(i != j) != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(a)+68))
	d = *(*int32)(unsafe.Add(b, uint32(a)+56))
	if 1 < uint32(d) {
		goto g
	}
	if d != 1 {
		goto b
	}
	l = 45
	n = 43
h:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if n == o {
		goto d
	}
	if o == l {
		goto d
	}
b:
	p = 0
	Fn8929(m, p, 2, 9272474, p)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = f
c:
	m.G0 = a + 80
	return e
a:
	return 0
d:
	*(*int32)(unsafe.Add(b, uint32(a+16))) = k
	*(*int32)(unsafe.Add(b, uint32(a+20))) = d
	v = *(*int32)(unsafe.Add(b, uint32(a)+76))
	*(*int32)(unsafe.Add(b, uint32(a))) = v
	w = *(*int32)(unsafe.Add(b, uint32(a)+64))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = w
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = g
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	x = Fn5476(m, l1, l5, l3, l2, 8509744, a)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l4))) = x
	e = 0
	goto c
e:
	h = 91
	i = 40
	goto f
g:
	l = 40
	n = 91
	goto h
}
func Fn5935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, n, e, o, p, q, r, s, t, g, u, v, c int32
	var h, w, x, y, z, A, B, C, D, E, F, G, d, H, f, I int32
	var i, J, K, L, N, O int32
	var P int64
	_, _, _ = x, D, N
	j = m.G0
	b = j - 32
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[33])))
	if k == 36 {
		goto c
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l2)+uint32(_consts[35]))) = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
f:
	g = 16
	u = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[35])))
	v = m.G0
	c = v - g
	m.G0 = c
	h = Fn11261(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	x = Fn11308(m, h, b+g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn11261(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	Fn9577(m, c, 8738019, 6, u)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	D = Fn11308(m, C, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.G0 = c + 16
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F)+120)))
	if G != 1 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[36])))
	N = Fn11308(m, L, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
h:
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[35])))
	Fn5464(m, q, e, r, b+16)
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
	goto f
c:
	l = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[34])))
	n = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[35])))
	e = Fn5457(m, l, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e != 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[33])))
	if p == 36 {
		goto e
	}
	goto d
a:
	return
g:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if H != 10 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if i&65280 != 0 {
		goto j
	}
k:
	Fn11805(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
i:
	P = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto b
j:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
	goto k
}
func Fn6178(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, R, b, s, S, T, t, U, u, V, v, W, w, j, X, x int32
	var d, Y, y, Z, k, l, z, A, B, e, C, f, D, aa, n, ab int32
	var ac, E, F, G, H, ad, ae, g, I, af, ag, ah, J, ai, K, aj int32
	var L, N, h, ak, al, O, o, p, am, i, c, an, ao, P, ap, q int32
	var aq, Q, ar int32
	_ = ae
	r = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(R-16)))
	if b == r {
		goto i
	}
	u = 1
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if V != u {
		goto j
	}
	j = l0 + 48
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if X != 8 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	d = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if b != d {
		goto k
	}
	n = x
l:
	ab = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ab < 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return
a:
	return
i:
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	if s != 0 {
		goto n
	}
o:
	t = 0
	Fn11878(m, t, 8491231, t)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	return
n:
	S = *(*int32)(unsafe.Add(a, uint32(s)+16))
	T = *(*int32)(unsafe.Add(a, _consts[37]))
	if S == T {
		goto a
	}
	goto o
b:
	return
m:
	ae = 25638692
	g = *(*int32)(unsafe.Add(a, uint32(n)+8))
	I = 0
	af = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if af&4 != 0 {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, _consts[39]))
	aj = *(*int32)(unsafe.Add(a, _consts[40]))
	L = *(*int32)(unsafe.Add(a, uint32(K+(aj|g)<<2)))
	if L == -1 {
		o = I
		goto c
	}
	N = L
q:
	h = N + K
	ak = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ak != g {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if al != 0 {
		goto f
	}
	p = h
g:
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	i = am + 24
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if an != 10 {
		goto r
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	if Q&65280 == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ar + 1
	goto a
h:
	Fn9530(m, G, H, E, 0, F)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	return
j:
	v = 1
	Fn9529(m, v, v)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	w = 0
	E = w
	F = r
	G = u
	H = w
	goto h
e:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	E = ac + 16
	F = j
	G = 3
	H = 1
	goto h
k:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if Y&1 != 0 {
		goto s
	}
	B = d
t:
	e = *(*int32)(unsafe.Add(a, uint32(B)+8))
	C = base.B2i32(e == b)
	if e == b {
		f = C
		goto d
	}
	if e != 0 {
		B = e
		goto t
	}
	f = C
d:
	D = f
u:
	if D == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	n = aa
	goto l
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)+272))
	if y == 0 {
		goto v
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+288))
	k = Z
	l = y - 1
w:
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	A = base.B2i32(z == b)
	if z == b {
		f = A
		goto d
	}
	if l != 0 {
		k = k + 4
		l = l - 1
		goto w
	}
	f = A
	goto d
v:
	D = 0
	goto u
c:
	p = o
	goto g
p:
	ag = *(*int32)(unsafe.Add(a, _consts[41]))
	if uint32(g) < uint32(ag) {
		goto x
	}
y:
	p = 0
	goto g
x:
	ah = *(*int32)(unsafe.Add(a, _consts[39]))
	J = ah + g<<4
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if ai != 0 {
		o = J
		goto c
	}
	goto y
z:
	o = I
	goto c
f:
	O = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if O != -1 {
		N = O
		goto q
	}
	goto z
r:
	ao = *(*int32)(unsafe.Add(a, uint32(i)+4))
	P = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if P&65280 == 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ap + 1
	return
}
func Fn6181(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, s, t, u, c, h, v, w, i, x, y, z, A, B, d int32
	var j, k, C, l, D, E, e, F, G, n, H, I, J, g, o, f int32
	var K, L, p, N, O, P, Q, R, q, S int32
	_, _ = I, Q
	r = m.G0
	b = r - 16
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(u-16)))
	if c == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+276))
	if y == 0 {
		goto e
	}
	z = Fn11261(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	B = *(*int32)(unsafe.Add(a, uint32(c)+276))
	if B == 0 {
		goto b
	}
	d = 0
	j = 0
f:
	k = 6
	C = *(*int32)(unsafe.Add(a, uint32(c)+292))
	l = C + d
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	E = *(*int32)(unsafe.Add(a, uint32(l+4)))
	e = Fn10055(m, D, E, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if G&268435456 != 0 {
		goto g
	}
	n = 25551368
h:
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	I = Fn9574(m, b, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(g-8))) = 0
	*(*int32)(unsafe.Add(a, uint32(g-16))) = e
	*(*int32)(unsafe.Add(a, uint32(g-12))) = e
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = f
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if K&64 != 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = L + 1
	p = 262
j:
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = p
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(c)+292))
	P = *(*int32)(unsafe.Add(a, uint32(O+d)))
	Q = Fn11293(m, N, P, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	q = j + 1
	S = *(*int32)(unsafe.Add(a, uint32(c)+276))
	if uint32(q) < uint32(S) {
		d = d + 8
		j = q
		goto f
	}
b:
	m.G0 = b + 16
	return
c:
	Fn9528(m)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto b
	}
a:
	return
d:
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	if h != 0 {
		goto k
	}
l:
	i = 0
	Fn11878(m, i, 8491231, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
k:
	v = *(*int32)(unsafe.Add(a, uint32(h)+16))
	w = *(*int32)(unsafe.Add(a, _consts[37]))
	if v == w {
		goto b
	}
	goto l
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23161624
	goto b
g:
	n = 25551364
	goto h
i:
	p = k
	goto j
}
func Fn6214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, b, n, o, p, q, i, r, s, t, u, v, w, x, y, z int32
	var A, j, B, C, e, D, k, f, c, l, E, g, F, G, H, I int32
	var J, h int32
	_, _, _, _ = p, u, z, I
	d = m.G0
	b = d + -64
	m.G0 = b
	if l0 == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i&16 != 0 {
		goto g
	}
	if i&512 != 0 {
		goto h
	}
	j = 0
	B = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	C = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if C == 4550 {
		h = j
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	k = *(*int32)(unsafe.Add(a, _consts[42]))
	if base.B2i32(D == 1)&base.B2i32(k != e) != 0 {
		g = 0
		goto d
	}
	f = e
e:
	c = *(*int32)(unsafe.Add(a, uint32(f)+8))
	l = base.B2i32(c == 0)
	if c == 0 {
		g = l
		goto d
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if E != 1 {
		f = c
		goto e
	}
	if c == k {
		f = c
		goto e
	}
	g = l
d:
	if g != 0 {
		h = j
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = G
	H = *(*int32)(unsafe.Add(a, _consts[37]))
	I = Fn10008(m, H, 0, 9034538, d+-48)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
a:
	h = -1
c:
	m.G0 = b - -64
	return h
f:
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	o = *(*int32)(unsafe.Add(a, _consts[37]))
	p = Fn10008(m, o, 0, 9033491, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		goto a
	}
b:
	return 0
g:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	t = *(*int32)(unsafe.Add(a, _consts[37]))
	u = Fn10008(m, t, 0, 9033399, d+-16)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto a
h:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	y = *(*int32)(unsafe.Add(a, _consts[37]))
	z = Fn10008(m, y, 0, 9033093, d+-32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6311(m *base.Module) int32 {
	a := m.M
	var q, c, r, s, t, j, u, v, w, k, x, y, z, A, h, i int32
	var B, b, d, C, D, E, g, F, G, e, H, l, n, o, p, I int32
	var J, K, f int32
	q = m.G0
	c = q - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	r = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if r != 10 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[45]))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if t != 7 {
		goto c
	}
	j = Fn8040(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	v = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if v == 1 {
		goto e
	}
f:
	k = 8
	x = *(*int32)(unsafe.Add(a, _consts[45]))
	Fn8035(m, c+k, x+k, c+4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn8042(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h == 0 {
		goto c
	}
	i = 0
	B = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*uint8)(unsafe.Add(a, uint32(h+B)+16)) = uint8(i)
	b = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b == i {
		f = i
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(C) <= uint32(d) {
		goto g
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if D&64 != 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if E != 1 {
		goto d
	}
	g = Fn9495(m, b, 1, d, 24)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	G = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = G & -513
	f = g
b:
	m.G0 = c + 16
	return f
c:
	K = *(*int32)(unsafe.Add(a, _consts[44]))
	f = K
	goto b
a:
	return 0
e:
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+48)) = uint8(w)
	goto f
g:
	f = b
	goto b
d:
	e = Fn9490(m, d&-8+24)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(d) < uint32(l) {
		goto h
	}
	n = l
i:
	o = n + 1
	if o != 0 {
		goto j
	}
k:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if I&64 != 0 {
		f = e
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J - 1
	f = e
	goto b
h:
	n = d
	goto i
j:
	p = 16
	base.MemoryCopy(m, e+p, b+p, o)
	goto k
}
func Fn6337(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, c, i, j, k, l, e, n, o, p, q, r, s, b, t, u int32
	var v, w, d, x, y, z, A, B, f, C, D, E, g, F int32
	var G, H int64
	_ = y
	h = m.G0
	c = h - 16
	m.G0 = c
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(i)
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 11
	k = Fn9565(m, j, 9289260, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	if e != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[48]))
	if n != 2 {
		goto c
	}
	Fn6322(m, 2, 8777136)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
b:
	m.G0 = c + 16
	return
a:
	return
c:
	if e != 0 {
		goto d
	}
	q = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if q&1 == 0 {
		goto d
	}
	Fn6320(m, 8462466)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	s = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	if e != 0 {
		goto b
	}
	b = Fn9466(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 85899345920
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(u)
	G = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	v = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = Fn11648(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn11415(m, b, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if A&64 != 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	f = B - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto e
	}
	Fn9443(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
e:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if D&64 != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	g = E - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	if g != 0 {
		goto b
	}
	Fn9443(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6359(m *base.Module) {
	a := m.M
	var r, b, e, s, c, t, u, v, w, d, x, g, y, h, z, A int32
	var B, C, i, D, E, F, f, G, H, j, I, k, J, K, L, N int32
	var O, l, P, n, Q, R, S int32
	var o, p, q, T, U, V, W int64
	_, _, _, _ = t, J, N, Q
	r = m.G0
	b = r - 1168
	m.G0 = b
	e = b - -64
	s = m.G0
	c = s - 16
	m.G0 = c
	if e != 0 {
		goto b
	}
c:
	m.G0 = c + 16
	T = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	v = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(v)
	U = *(*int64)(unsafe.Add(a, uint32(b)+64))
	w = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U + base.I64_extend_i32_s(w*60)
	d = b + 608
	V = *(*int64)(unsafe.Add(a, uint32(b+56)))
	x = Fn27849(m, V, d)
	a = m.M
	if x < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 24460886
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 0
	g = d
e:
	if g == 0 {
		goto f
	}
	h = b + 80 | 9
	z = *(*int32)(unsafe.Add(a, uint32(b)+616))
	*(*int32)(unsafe.Add(a, uint32(b+32))) = z
	W = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b+36))) = base.I64_rotl(W, int64(32))
	A = *(*int32)(unsafe.Add(a, uint32(b)+620))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	B = *(*int32)(unsafe.Add(a, uint32(b)+628))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B + 1900
	C = *(*int32)(unsafe.Add(a, uint32(b)+632))
	i = 2
	D = *(*int32)(unsafe.Add(a, uint32(C<<(uint(i)%32))+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int32)(unsafe.Add(a, uint32(b)+624))
	F = *(*int32)(unsafe.Add(a, uint32(E<<(uint(i)%32))+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	f = Fn9114(m, b+656, 512, 9026400, b+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if f != 0 {
		goto g
	}
h:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(h+f))) = uint8(H)
i:
	j = b + 80
	I = Fn28022(m, j)
	a = m.M
	k = 1
	J = Fn9100(m, j, I, k, k)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(b))) = L * 60
	N = Fn9116(m, b+80, 513, 8952514, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	l = b + 80
	P = Fn28022(m, l)
	a = m.M
	n = 1
	Q = Fn9100(m, l, P, n, n)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn6360(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.G0 = b + 1168
	return
b:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	t = Fn27780(m, 0, 1000, c+8)
	a = m.M
	o = *(*int64)(unsafe.Add(a, uint32(c)+8))
	p = 1000000000
	q = base.I64_div_u_s(o, p)
	*(*int64)(unsafe.Add(a, uint32(e))) = q
	u = base.I32_div_u_s(base.I32_wrap_i64(o-q*p), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(u)
	goto c
d:
	*(*int32)(unsafe.Add(a, _consts[28])) = 61
	g = 0
	goto e
f:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+89)) = uint8(y)
	goto i
a:
	return
g:
	base.MemoryCopy(m, h, b+656, f)
	goto h
}
func Fn6384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, b, d, C, k, l, D, E, h, F, i, G, e, c, H, I int32
	var n, o, p, J, f, K, L, q, N, r, s, t, u, v, w, O int32
	var P, Q, R, S, x, T, j, U, V, y, W, X, z, Y, Z, g int32
	var A, aa int64
	_ = aa
	B = m.G0
	b = B - 160
	m.G0 = b
	base.MemoryFill(m, b+16, int32(0), int32(144))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn6385(m, d, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if l < 0 {
		g = k
		goto b
	}
	D = Fn12044(m, l, b+16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		g = k
		goto b
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+64))
	h = base.I32_wrap_i64(A)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	if A == 0 {
		goto g
	}
	i = Fn9490(m, h&-8+24)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	e = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	c = *(*int32)(unsafe.Add(a, uint32(d)+20))
	H = base.B2i32(c < e)
	if c < e {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, _consts[57]))
	if I <= c {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, _consts[58]))
	if n == 0 {
		goto h
	}
	o = n + c*20
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if 0 <= p {
		f = p
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if J != 1 {
		f = c
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = 8
d:
	L = *(*int32)(unsafe.Add(a, uint32(d)+20))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = Fn12026(m, L, q+16, N)
	a = m.M
	if h != r {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	Y = *(*int32)(unsafe.Add(a, uint32(z)+12))
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(z+Y)+16)) = uint8(Z)
	g = e
b:
	m.G0 = b + 160
	return g
a:
	return 0
g:
	F = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = F
	g = 0
	goto b
c:
	K = Fn12009(m, f)
	a = m.M
	if K != 0 {
		goto j
	}
	aa = Fn27777(m, f, 0, e)
	a = m.M
	goto d
e:
	if H == 0 {
		f = c
		goto c
	}
	goto d
h:
	f = c
	goto c
j:
	*(*int32)(unsafe.Add(a, _consts[28])) = 70
	goto d
i:
	if r == -1 {
		goto k
	}
	x = 0
	Fn8929(m, x, 2, 8899589, x)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
l:
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if U&64 != 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	y = V - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	if y != 0 {
		goto f
	}
	Fn9443(m, j)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
f:
	X = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = X
	g = -1
	goto b
k:
	s = *(*int32)(unsafe.Add(a, _consts[28]))
	t = *(*int32)(unsafe.Add(a, _consts[59]))
	if t == 0 {
		goto m
	}
	v = t
n:
	if uint32(s) <= 76 {
		goto o
	}
	w = 0
p:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[60]))))
	P = *(*int32)(unsafe.Add(a, uint32(v)+20))
	Q = Fn27883(m, O+24459168, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	R = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	Fn8929(m, 0, 2, 9243072, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto l
m:
	u = 25711880
	*(*int32)(unsafe.Add(a, _consts[59])) = u
	v = u
	goto n
o:
	w = s
	goto p
}
func Fn6868(m *base.Module, l0 int32) int32 {
	a := m.M
	var I, h, d, v, i, l, j, J, n, o, g, w, p, x, q, y int32
	var r, z, A, B, s, K, C, t, D, E, k, L, e, N, O, P int32
	var f, Q, R, S, T, U, V, F, W, X, Y, c int32
	var b, G, u, H float64
	I = m.G0
	h = I - 16
	m.G0 = h
	d = l0
f:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if v != 10 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	d = S + 8
	goto f
a:
	m.G0 = h + 16
	return c
h:
	c = 1
	goto a
i:
	c = 0
	goto a
c:
	F = 0
	W = *(*int32)(unsafe.Add(a, _consts[61]))
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	Fn11879(m, X, d, F)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
	c = F
	goto a
j:
	Fn10095(m, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+8))
	c = V
	goto a
g:
	switch v - 2 {
	case 0:
		goto i
	case 1:
		goto h
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	default:
		goto c
	case 7:
	}
	goto j
k:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	c = R
	goto a
l:
	b = *(*float64)(unsafe.Add(a, uint32(d)))
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(b)<<1) {
		goto n
	}
	if base.F64_lt(b, float64(-2.147483648e+09))|base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		goto o
	}
	f = base.I32_trunc_sat_f64_s(b)
e:
	if base.F64_lt(b, float64(-2.147483648e+09)) != 0 {
		c = f
		goto a
	}
	if base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		c = f
		goto a
	}
	if base.F64_eq(b, base.F64_convert_i32_s(f)) != 0 {
		c = f
		goto a
	}
	Fn11652(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	c = f
	goto a
m:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	l = int32(*(*int8)(unsafe.Add(a, uint32(i)+16)))
	if 57 < l {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if l <= 47 {
		goto p
	}
q:
	n = i + 16
	o = h + 12
	g = 0
	w = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	p = base.B2i32(w == 45)
	x = n + p
	q = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	if base.B2i32(q == 48)&base.B2i32(2 <= uint32(j)) != 0 {
		e = g
		goto b
	}
	y = j - p
	if 10 < y {
		e = g
		goto b
	}
	if base.B2i32(y == 10)&base.B2i32(51 <= q) != 0 {
		e = g
		goto b
	}
	r = q - 48
	*(*int32)(unsafe.Add(a, uint32(o))) = r
	if w == 45 {
		goto r
	}
	z = 1
s:
	if j != z {
		goto t
	}
	k = r
u:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if L == 45 {
		goto v
	}
	if k < 0 {
		e = g
		goto b
	}
w:
	e = 1
b:
	if e == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c = N
	goto a
p:
	if l != 45 {
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if uint32((J-58)&255) <= 245 {
		goto c
	}
	goto q
r:
	z = 2
	goto s
t:
	A = p ^ -1 + j
	B = r
	s = x + 1
x:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	C = (K - 48) & 255
	if 9 < uint32(C) {
		e = g
		goto b
	}
	t = B*10 + C
	*(*int32)(unsafe.Add(a, uint32(o))) = t
	D = 1
	E = A - D
	if E != 0 {
		A = E
		B = t
		s = s + D
		goto x
	}
	k = t
	goto u
v:
	if k-1 < 0 {
		e = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0 - k
	goto w
n:
	Fn11653(m, b)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		f = 0
		goto e
	}
d:
	return 0
o:
	Fn11653(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	G = float64(4.294967296e+09)
	u = base.F64_copysign(base.F64_sub(b, base.F64_mul(base.F64_trunc(base.F64_mul(b, float64(2.3283064365386963e-10))), G)), b)
	if base.F64_lt(u, float64(0)) != 0 {
		goto y
	}
	H = u
z:
	f = base.I32_trunc_sat_f64_u(H)
	goto e
y:
	H = base.F64_add(base.F64_ceil(u), G)
	goto z
}
func Fn7094(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var I, b, r, J, K, L, d, e, N, O, P, s, Q, t, R, u int32
	var v, j, S, T, w, n, f, g, o, x, U, V, W, y, X, z int32
	var Y, A, B, k, Z, aa, C, p, h, ab, ac, ad, ae, af, l, ag int32
	var ah, ai, aj, D, ak, al, c, i, E, F, am, an, ao, ap, aq, ar int32
	var G, as, at, q, H, au, av int32
	_, _, _ = ae, ai, ao
	I = m.G0
	b = I - 16
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	K = Fn9565(m, J, 8745616, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = 0
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if N&4 != 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	u = *(*int32)(unsafe.Add(a, uint32(t+(R|e)<<2)))
	if u == -1 {
		n = e
		goto c
	}
	v = u
l:
	j = v + t
	S = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if S != e {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if T != 0 {
		goto f
	}
	f = j
g:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = 1
	x = 0
	U = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if U&4 != 0 {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	A = *(*int32)(unsafe.Add(a, uint32(z+(Y|o)<<2)))
	if A == -1 {
		p = x
		goto d
	}
	B = A
n:
	k = B + z
	Z = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if Z != o {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if aa != 0 {
		goto h
	}
	h = k
i:
	if f == 0 {
		goto e
	}
	if h == 0 {
		goto e
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ab != 7 {
		goto e
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if ac == 7 {
		goto o
	}
e:
	ad = *(*int32)(unsafe.Add(a, _consts[62]))
	ae = Fn9987(m, ad, 8998159, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
c:
	f = n
	goto g
k:
	O = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(e) < uint32(O) {
		goto p
	}
q:
	f = 0
	goto g
p:
	P = *(*int32)(unsafe.Add(a, uint32(d)+16))
	s = P + 0
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if Q != 0 {
		n = s
		goto c
	}
	goto q
r:
	n = e
	goto c
f:
	w = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if w != -1 {
		v = w
		goto l
	}
	goto r
d:
	h = p
	goto i
m:
	V = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(o) < uint32(V) {
		goto s
	}
t:
	h = 0
	goto i
s:
	W = *(*int32)(unsafe.Add(a, uint32(g)+16))
	y = W + 16
	X = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if X != 0 {
		p = y
		goto d
	}
	goto t
u:
	p = x
	goto d
h:
	C = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if C != -1 {
		B = C
		goto n
	}
	goto u
o:
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l)+24)))
	if ag&1 != 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if D != 0 {
		goto w
	}
x:
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn9573(m, r, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
v:
	ah = *(*int32)(unsafe.Add(a, _consts[62]))
	ai = Fn9987(m, ah, 8505085, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
w:
	ak = *(*int32)(unsafe.Add(a, uint32(l)+8))
	al = *(*int32)(unsafe.Add(a, uint32(l)+16))
	c = al
	i = 0
	E = D
y:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if F == 0 {
		q = i
		goto j
	}
	if i == 0 {
		q = c
		goto j
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if am != 8 {
		goto z
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if F == 10 {
		goto A
	}
	G = c
B:
	as = Fn7069(m, r+-64, aq, G)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto b
	}
	q = 0
j:
	H = E - 1
	if H != 0 {
		c = c + (ak<<1&8 ^ 24)
		i = q
		E = H
		goto y
	}
	goto x
z:
	an = *(*int32)(unsafe.Add(a, _consts[62]))
	ao = Fn9987(m, an, 8407929, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
A:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	G = ar + 8
	goto B
}
func Fn7165(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, p, q, r, c, s, g, t, u, v, d, w, x, y int32
	var z, A, B, C, D, E, e, h, i, j, F, G, H, I, f, k int32
	var l int32
	var J, K, L, N int64
	_, _ = q, y
	n = m.G0
	b = n - 48
	m.G0 = b
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int64)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, _consts[63])) = 2
	*(*int32)(unsafe.Add(a, _consts[64])) = b
	*(*int32)(unsafe.Add(a, _consts[65])) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	q = Fn10037(m, 25554256, 25554304)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if c&254 != 2 {
		j = c
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if s == 0 {
		goto c
	}
	d = c
d:
	if d&255 != 2 {
		j = d
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	N = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	y = Fn10037(m, 25554256, 25554304)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if A == 4 {
		goto e
	}
	C = Fn11642(m, b, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn11805(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = C
f:
	if 0 <= e {
		goto g
	}
	h = 1
h:
	if e != 0 {
		goto i
	}
	i = 0
j:
	l = i
k:
	m.G0 = b + 48
	return l
a:
	return 0
b:
	if j&255 == 4 {
		goto l
	}
	G = Fn11642(m, b, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn11805(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	f = G
m:
	k = 0
	l = base.B2i32(k < f) - base.B2i32(f < k)
	goto k
c:
	g = 0
	Fn8929(m, g, 8192, 8633501, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = 1
	*(*uint8)(unsafe.Add(a, _consts[66])) = uint8(u)
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	d = v
	goto d
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	e = B
	goto f
g:
	h = -1
	goto h
i:
	i = h
	goto j
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	f = F
	goto m
}
func Fn7217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var v, S, T, U, V, W, b, w, X, Y, Z, aa, x, y, ab, ac int32
	var ad, ae, z, A, af, ag, i, ah, ai, aj, d, ak, B, al, c, C int32
	var am, D, an, e, E, ao, ap, n, o, aq, F, p, G, j, k, ar int32
	var H, as, at, I, q, J, r, s, K, au, av, aw, L, ax, N, ay int32
	var O, P, l, az, aA, Q, t, u, g, aB, aC, h, aD, R, aE, f int32
	_ = ao
	v = 0
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch S - 7 {
	case 0:
		goto k
	case 1:
		goto l
	default:
		f = v
	}
a:
	return f
k:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l3 != 0 {
		goto m
	}
	K = 0
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if au&4 != 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+12))
	O = *(*int32)(unsafe.Add(a, uint32(N+(ay|l2)<<2)))
	if O == -1 {
		t = K
		goto d
	}
	P = O
o:
	l = P + N
	az = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if az != l2 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if aA != 0 {
		goto f
	}
	u = l
g:
	g = u
p:
	if g == 0 {
		f = v
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aB != 10 {
		goto q
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	h = aC + 8
r:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if aD == 0 {
		f = h
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	aE = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aE + 1
	f = h
	goto a
l:
	if l1 == 0 {
		goto s
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if V&64 != 0 {
		b = l1
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = W + 1
	b = l1
h:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(w)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+40))
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32, int32) int32)(m, w, b, 2, l4)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if Z == 0 {
		goto t
	}
u:
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = *(*int32)(unsafe.Add(a, uint32(A)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+20))
	i = m.T0[ag].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, A, b, z, l4, l5)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if i == 0 {
		c = z
		goto c
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if ai != 10 {
		goto v
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	d = aj + 8
w:
	if d == l5 {
		c = d
		goto c
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if ak == 0 {
		c = d
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	al = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = al + 1
	c = d
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if C&64 != 0 {
		f = c
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	D = am - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		f = c
		goto a
	}
	if C&128 != 0 {
		goto x
	}
	Fn9443(m, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	return c
s:
	T = Fn11648(m, l2)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		b = T
		goto h
	}
b:
	return 0
t:
	x = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = *(*int32)(unsafe.Add(a, uint32(y)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+40))
	ad = m.T0[ac].(func(*base.Module, int32, int32, int32, int32) int32)(m, y, b, x, l4)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if ad == 0 {
		c = x
		goto c
	}
	goto u
v:
	d = i
	goto w
x:
	Fn28045(m, b)
	a = m.M
	return c
m:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if E == 0 {
		goto y
	}
	n = E
z:
	o = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = *(*int32)(unsafe.Add(a, uint32(o+(aq|n)<<2)))
	if F == -1 {
		goto A
	}
	p = F + o
	G = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if G == l1 {
		r = p
		goto i
	}
	j = p
	k = G
B:
	ar = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if ar != n {
		goto e
	}
	if k == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)+12))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if H != as {
		goto e
	}
	at = Fn28009(m, k+16, l1+16, H)
	a = m.M
	if at == 0 {
		r = j
		goto i
	}
e:
	I = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if I == -1 {
		goto C
	}
	q = I + o
	J = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if J != l1 {
		j = q
		k = J
		goto B
	}
	r = q
i:
	s = r
j:
	g = s
	goto p
y:
	ao = Fn11774(m, l1)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = ap
	goto z
A:
	s = 0
	goto j
C:
	s = 0
	goto j
d:
	u = t
	goto g
n:
	av = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(l2) < uint32(av) {
		goto D
	}
E:
	u = 0
	goto g
D:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+16))
	L = aw + l2<<4
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	if ax != 0 {
		t = L
		goto d
	}
	goto E
F:
	t = K
	goto d
f:
	Q = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if Q != -1 {
		P = Q
		goto o
	}
	goto F
q:
	h = g
	goto r
}
func Fn7306(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, t, b, u, f, v, c, w, x, g, y, z, d, A, B, h int32
	var C, D, i, j, k, l, n, o, E, p, F, q, G, r, s, H int32
	var I, J, K, L, N, O, P int32
	e = 0
	t = m.G0
	b = t - 48
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 2 {
		goto d
	}
	c = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 4 {
		goto e
	}
	g = 1
	y = Fn9553(m, c, b+44, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		i = c
		j = g
		goto f
	}
g:
	d = l0 - -64
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if A == 4 {
		goto h
	}
	h = 2
	C = Fn9553(m, d, b+40, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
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
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if p < 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if q < 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(p)
	r = Fn27774(m, b+24)
	a = m.M
	if r != 0 {
		goto l
	}
	s = 0
m:
	if s == 0 {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, _consts[28]))
	switch H - 27 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	f = 2
	Fn9529(m, f, f)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		k = e
		l = e
		n = 1
		goto i
	}
a:
	return
e:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	goto g
h:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	goto c
j:
	Fn9538(m, 1, 9212670, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
k:
	Fn9538(m, 2, 9212670, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(a, _consts[28])) = r
	s = -1
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
p:
	Fn11882(m, 8777927, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
o:
	I = Fn11261(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9577(m, l1, 8553963, 7, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9577(m, l1, 8553733, 11, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7359(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, q, b, f, r, i, s, t, u, v, w, x, y, j, g, z int32
	var A, B, C, D, k, l, n, E, F, G, c, o, H, p, I, J int32
	var K, e int32
	var d int64
	_ = F
	h = 0
	q = m.G0
	b = q - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = d
	f = -1
	if l0 == h {
		e = f
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if r == 0 {
		e = f
		goto c
	}
	i = Fn27962(m, l0, 8623239)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if i == 0 {
		goto d
	}
	Fn11762(m, b+72, i, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if l2 != 0 {
		goto e
	}
	x = Fn9467(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = 6222
	g = x
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	Fn11260(m, g, 0, j, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 70368744177664
	if l2 != 0 {
		goto g
	}
	C = Fn9482(m, 131072)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = C
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	l = 0
	n = b + 28
	Fn11260(m, n, 8, l, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn11396(m, b+72, l2, 1, 6223, b+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o&64 != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	p = H - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	if o&128 != 0 {
		goto i
	}
	Fn9443(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	Fn11320(m, n)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn11770(m, b+72)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = l
c:
	m.G0 = b + 112
	return e
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	Fn11872(m, 32, 8765241, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = f
	goto c
e:
	v = Fn9441(m, 44)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 6221
	g = v
	goto f
g:
	A = Fn9441(m, 131072)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = A
	goto h
i:
	Fn28045(m, c)
	a = m.M
	goto b
}
func Fn7440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, d, p, q, r, i, s, t, u, v, j, w, e, x, g int32
	var y, z, A, B, C, f, D, h, E, F, G, H, I, J, K, L int32
	var N, k, c int32
	var l, n, O, P int64
	_, _ = F, J
	o = m.G0
	b = o - 288
	m.G0 = b
	d = -1
	p = Fn9266(m, l0, int32(uint32(l2)>>8)&4, b+144, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	switch p + 1 {
	case 0:
		goto c
	case 1:
		goto e
	default:
		c = d
	}
b:
	m.G0 = b + 288
	return c
c:
	f = Fn9269(m, l0, 8992232, l2|8, 0, l3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if f == 0 {
		c = d
		goto b
	}
	h = Fn9269(m, l1, 8990974, 8, 0, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if h == 0 {
		goto f
	}
	H = Fn9258(m, f, h, -1, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = Fn9235(m, f, 3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn9235(m, h, 3)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto g
	}
	k = H
h:
	c = k
	goto b
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if r&61440 == 16384 {
		goto i
	}
	t = Fn9266(m, l1, 2, b, l3)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	switch t + 1 {
	case 0:
		goto c
	case 1:
		goto j
	default:
		c = d
		goto b
	}
a:
	return 0
i:
	i = 0
	Fn8929(m, i, 2, 8396474, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = d
	goto b
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if v&61440 == 16384 {
		goto k
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if l == 0 {
		goto d
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if n == 0 {
		goto d
	}
	if l != n {
		goto c
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+144))
	P = *(*int64)(unsafe.Add(a, uint32(b)))
	if O != P {
		goto c
	}
	c = d
	goto b
k:
	j = 0
	Fn8929(m, j, 2, 8396534, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = d
	goto b
d:
	e = Fn8910(m, l0, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if e == 0 {
		c = d
		goto b
	}
	g = Fn8910(m, l1, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if g == 0 {
		goto l
	}
	A = Fn28015(m, e, g)
	a = m.M
	Fn9443(m, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn9443(m, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A == 0 {
		c = d
		goto b
	}
	goto c
l:
	Fn9443(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto c
f:
	F = Fn9235(m, f, 3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = d
	goto b
g:
	k = -1
	goto h
}
func Fn7625(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p, c, q, r, s, t, u, v int32
	var w, x, d, y, z, A, B, C, D, E, F, e, G, H, I, J int32
	var K, L, N, O, f, P, Q, R, S, T, U, V, W, g, X, Y int32
	var Z, aa, ab int32
	_, _, _, _, _ = t, B, J, S, aa
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto d
	}
	k = Fn11261(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	n = Fn9130(m, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto e
	}
f:
	v = Fn9130(m, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto g
	}
h:
	D = Fn9130(m, 2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto i
	}
j:
	L = Fn9130(m, 3)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto k
	}
b:
	U = Fn9130(m, 4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, _consts[67]))
	g = Fn9977(m, W, 8711392)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Y + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = Fn11308(m, Z, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return
d:
	Fn9528(m)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto c
	}
a:
	return
e:
	p = *(*int32)(unsafe.Add(a, _consts[67]))
	c = Fn9977(m, p, 8711395)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = Fn11308(m, s, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto f
g:
	x = *(*int32)(unsafe.Add(a, _consts[67]))
	d = Fn9977(m, x, 8711282)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = z + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = Fn11308(m, A, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto h
i:
	F = *(*int32)(unsafe.Add(a, _consts[67]))
	e = Fn9977(m, F, 8785221)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = H + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = Fn11308(m, I, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto j
k:
	O = *(*int32)(unsafe.Add(a, _consts[67]))
	f = Fn9977(m, O, 8501540)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = Q + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = Fn11308(m, R, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7664(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, w, b, i, x, o, y, j, e, k, c, l, z, A, B, p int32
	var f, q, r, C, D, n, s, E, F, G, t, d, u, v, g int32
	h = 0
	w = m.G0
	b = w - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 6277
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 6276
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	i = Fn7665(m, h, b, -1, b+24, b+28)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if i == 0 {
		goto g
	}
	if uint32(i) < 3 {
		g = 1
		goto c
	}
	d = i
b:
	u = 3
	if d == u {
		goto h
	}
	v = u
i:
	g = v
c:
	m.G0 = b + 48
	return g
a:
	return 0
g:
	o = 4
	y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if y != 1887007846 {
		d = o
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(j) < 8 {
		d = o
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = h
j:
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, e, 4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	if c == 4 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if A != 1718187617 {
		goto k
	}
l:
	p = j - 4
	if p == c {
		goto d
	}
	f = p - c
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q != 0 {
		goto m
	}
	if 65 <= uint32(f) {
		goto n
	}
	s = f
o:
	E = m.T0[k].(func(*base.Module, int32, int32) int32)(m, e, s)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto d
	}
e:
	g = 1
	goto c
p:
	d = t
	goto b
f:
	t = 4
	if uint32(c+8) <= uint32(j) {
		c = c + t
		goto j
	}
	goto p
d:
	g = 0
	goto c
m:
	m.T0[q].(func(*base.Module, int32, int32))(m, e, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto d
q:
	if uint32(c) <= 128 {
		goto f
	}
	d = 3
	goto b
k:
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	if B != 1936291425 {
		goto q
	}
	goto l
n:
	r = f
r:
	C = m.T0[k].(func(*base.Module, int32, int32) int32)(m, e, 64)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto e
	}
	n = r + -64
	if 64 < uint32(n) {
		r = n
		goto r
	}
	s = n
	goto o
h:
	v = 2
	goto i
}
func Fn7833(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, c, h, v, i, w, f, x, j, k, y, z, l, n, o, p int32
	var A, B, b, C, q, r, s, g, d, e, D, t, E int32
	u = m.G0
	c = u - 16
	m.G0 = c
	h = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != h {
		goto e
	}
	f = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 4 {
		goto f
	}
	k = 1
	y = Fn9553(m, f, c+12, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 0 {
		goto g
	}
	l = k
	n = f
	o = 9
h:
	p = 0
	Fn9530(m, o, l, p, p, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
c:
	m.G0 = c + 16
	return
d:
	if uint32(b-131072) < 45 {
		goto a
	}
	if b <= 262158 {
		goto i
	}
	if uint32(b-327680) < 4 {
		goto a
	}
	if b == 262159 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	Fn8929(m, 0, 2, 8892965, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
g:
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = B
	goto d
e:
	i = 1
	Fn9529(m, i, i)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		l = 0
		n = 0
		o = h
		goto h
	}
b:
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	b = j
	goto d
a:
	q = *(*int32)(unsafe.Add(a, _consts[59]))
	if q != 0 {
		goto k
	}
	r = 25711880
	*(*int32)(unsafe.Add(a, _consts[59])) = r
	s = r
l:
	g = Fn27881(m, b, s)
	a = m.M
	if g == 0 {
		goto m
	}
	d = Fn28022(m, g)
	a = m.M
	e = Fn9490(m, d&-8+24)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	t = e + 16
	if d != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(d+t))) = uint8(E)
	goto c
i:
	if uint32(b-131118) < 4 {
		goto a
	}
	if uint32(b-65536) < 2 {
		goto a
	}
	if b != 14 {
		goto j
	}
	goto a
k:
	s = q
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
n:
	base.MemoryCopy(m, t, g, d)
	goto o
}
func Fn8293(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var e, i, a, d, j, k, l, f, g, h, b int32
	if l0 == 0 {
		goto d
	}
	if l1 == 0 {
		goto e
	}
	e = 1
	if l2 != e {
		goto b
	}
	if uint32(l1) <= uint32(l0) {
		goto f
	}
	i = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if i == 47 {
		goto b
	}
	return 0
d:
	return 0
e:
	return 0
b:
	if uint32(l1) <= uint32(l0) {
		b = e
		goto a
	}
	a = l0
g:
	d = 0
	j = int32(*(*uint8)(unsafe.Add(c, uint32(a))))
	switch j - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		f = a
		goto c
	default:
		b = d
	case 4:
		goto h
	}
a:
	return b
f:
	return 0
i:
	b = g
	goto a
c:
	g = 1
	h = f + g
	if uint32(h) < uint32(l1) {
		a = h
		goto g
	}
	goto i
h:
	if l1-a < 3 {
		goto j
	}
	k = int32(*(*uint8)(unsafe.Add(c, uint32(a)+1)))
	switch k - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		goto k
	default:
		b = d
		goto a
	}
j:
	return 0
k:
	l = int32(*(*uint8)(unsafe.Add(c, uint32(a)+2)))
	switch l - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		f = a + 2
		goto c
	default:
		b = d
		goto a
	}
}
func Fn8353(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, K, L, N, O, c, P, Q, R, S, T, U, d, e, V, k int32
	var s, t, u, W, v, w, x, X, l, b, Y, Z, aa, ab, ac, y int32
	var z, ad, A, ae, f, n, af, o, B, C, D, E, ag, ah, ai, aj int32
	var F, ak, al, g, am, G, an, h, p, H, I, J, i, j, ao, ap int32
	var aq, ar, as, at, au, q, av int32
	r = 0
	K = m.G0
	m.G0 = K - 32
	L = m.G0
	if L < r {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = *(*int32)(unsafe.Add(a, uint32(N)+216))
	if O != 0 {
		h = r
		goto b
	}
	c = 0
	if l1 == c {
		d = c
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch P - 97 {
	case 0:
		goto o
	default:
		d = c
	case 6:
		goto p
	case 11:
		goto q
	case 16:
		goto r
	}
a:
	e = d
d:
	if e == 0 {
		goto s
	}
	b = e
t:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+172))
	if Z != 7 {
		h = b
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+48))
	switch aa - 1 {
	case 0, 3, 5:
		goto u
	case 1:
		goto v
	default:
		h = b
	}
b:
	q = h
g:
	av = m.G0
	m.G0 = av + 32
	return q
n:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if l1 == 0 {
		goto w
	}
	H = Fn28022(m, l1)
	a = m.M
	I = 0
	if I < H {
		goto x
	}
	J = I
y:
	i = J
z:
	j = Fn9490(m, i+3)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	ap = 38
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(ap)
	if i != 0 {
		goto A
	}
B:
	aq = 59
	*(*uint16)(unsafe.Add(a, uint32(i+j+1))) = uint16(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.T0[as].(func(*base.Module, int32, int32, int32))(m, ar, j, i+2)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	Fn9443(m, j)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto c
	}
	q = p
	goto g
v:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if F == 0 {
		goto h
	}
	ak = m.T0[F].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, ah, 9357320, ai, aj)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	if ak != 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(g)+212)) = 2
	am = *(*int32)(unsafe.Add(a, uint32(g)+84))
	if am != 0 {
		goto i
	}
	G = 111
	*(*int32)(unsafe.Add(a, uint32(g)+388)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
i:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(an)+84)) = 21
h:
	h = b
	goto b
j:
	if f == 0 {
		h = f
		goto b
	}
	if n == 0 {
		h = f
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if o == 0 {
		goto C
	}
	B = Fn28022(m, o)
	a = m.M
	C = 0
	if C < B {
		goto D
	}
	D = C
E:
	E = D
F:
	m.T0[n].(func(*base.Module, int32, int32, int32))(m, af, o, E)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	q = f
	goto g
k:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	f = A
	n = ae
	goto j
G:
	z = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if ad != 0 {
		p = z
		goto f
	}
	A = z
	goto k
r:
	U = Fn12692(m, l1, 8454078)
	a = m.M
	if U == 0 {
		d = c
		goto a
	}
	d = 25498320
	goto a
o:
	S = Fn12692(m, l1, 8628297)
	a = m.M
	if S != 0 {
		goto H
	}
	T = Fn12692(m, l1, 8523330)
	a = m.M
	if T == 0 {
		d = c
		goto a
	}
	e = 25498240
	goto d
p:
	R = Fn12692(m, l1, 8479061)
	a = m.M
	if R == 0 {
		d = c
		goto a
	}
	e = 25498080
	goto d
q:
	Q = Fn12692(m, l1, 8473308)
	a = m.M
	if Q == 0 {
		d = c
		goto a
	}
	e = 25498000
	goto d
H:
	e = 25498160
	goto d
s:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if k == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+44))
	if s == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)+48))
	if t == 0 {
		goto l
	}
	u = Fn12297(m, t, l1)
	a = m.M
	if u != 0 {
		l = u
		goto m
	}
l:
	W = *(*int32)(unsafe.Add(a, uint32(k)+40))
	if W == 1 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)+48))
	if v == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+48))
	if w == 0 {
		goto e
	}
	x = Fn12297(m, w, l1)
	a = m.M
	if x != 0 {
		l = x
		goto m
	}
e:
	X = Fn12234(m, l1)
	a = m.M
	l = X
m:
	if l == 0 {
		goto G
	}
	b = l
	goto t
u:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if ab == 0 {
		A = b
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ac != 6 {
		p = b
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if y != 0 {
		f = b
		n = y
		goto j
	}
	p = b
	goto f
C:
	E = 0
	goto F
D:
	D = B
	goto E
c:
	return 0
w:
	i = 0
	goto z
x:
	J = H
	goto y
A:
	base.MemoryCopy(m, j+1, l1, i)
	goto B
}
func Fn8418(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, y, z, A, l, B, C, D, E, e, n, F, i, o, p int32
	var j, G, k, q, r, H, I, f, s, J, t, K, u, L, N, g int32
	var O, h, P, v, Q, w, R, d, x int32
	c = m.G0
	b = c + -64
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	A = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(c+-32))) = c + -8
	*(*int32)(unsafe.Add(a, uint32(c+-28))) = c + -16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c + -4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c + -12
	if z == 8 {
		goto e
	}
	l = 0
f:
	B = Fn9566(m, y, l, 8514542, c+-48)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B == -1 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+44))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	e = *(*int32)(unsafe.Add(a, uint32(E-8)))
	if e == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if i == 0 {
		goto h
	}
	o = 1
	p = 0
	j = Fn12324(m, i, -1, p)
	a = m.M
	if j == p {
		k = o
		goto d
	}
	if i == j {
		k = o
		goto d
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	k = base.B2i32(G&255 != 0)
d:
	q = k
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if q != 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f = -1
	s = Fn13201(m, e, r)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if s < 0 {
		d = f
		goto a
	}
	t = Fn13202(m, e, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if e == 0 {
		d = f
		goto a
	}
	if t < 0 {
		d = f
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if u == 0 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	g = N
l:
	if g == 0 {
		d = f
		goto a
	}
	if g == 0 {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	h = O
n:
	if h == 0 {
		d = f
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if P != 2 {
		d = f
		goto a
	}
	v = 1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = v
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	w = Fn12653(m, Q, v, e+28)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if w < 0 {
		d = f
		goto a
	}
	d = t + s + w
a:
	if d == -1 {
		goto o
	}
	x = 3
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
c:
	m.G0 = b - -64
	return
e:
	l = l0 + 16
	goto f
b:
	return
g:
	n = 0
	Fn11878(m, n, 8490611, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto c
h:
	q = -1
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = 8827387
	Fn9538(m, 2, 8684177, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	goto c
k:
	g = 0
	goto l
m:
	h = 0
	goto n
o:
	x = 2
	goto p
}
func Fn8424(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, c, b, y, z, A, n, B, C, D, E, d, o, F, f, p int32
	var q, g, G, h, r, H, I, s, i, J, K, L, N, j, k, O int32
	var t, P, u, v, Q, e, w, x int32
	l = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	A = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(c+-32))) = c + -8
	*(*int32)(unsafe.Add(a, uint32(c+-28))) = c + -16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c + -4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c + -12
	if z == 8 {
		goto e
	}
	n = l
f:
	B = Fn9566(m, y, n, 9288461, c+-48)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == -1 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+44))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	d = *(*int32)(unsafe.Add(a, uint32(E-8)))
	if d == 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if f == 0 {
		goto h
	}
	p = 1
	q = 0
	g = Fn12324(m, f, -1, q)
	a = m.M
	if g == q {
		h = p
		goto d
	}
	if f == g {
		h = p
		goto d
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	h = base.B2i32(G&255 != 0)
d:
	r = h
i:
	if r != 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if i == 0 {
		goto k
	}
	j = -1
	k = Fn13204(m, d, s)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if k == -1 {
		e = j
		goto c
	}
	if i != 0 {
		goto l
	}
	u = k
m:
	v = Fn13192(m, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if v == -1 {
		e = j
		goto c
	}
	e = v + u
c:
	w = e
n:
	if w == -1 {
		goto o
	}
	x = 3
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
b:
	m.G0 = b - -64
	return
e:
	n = l0 + 16
	goto f
a:
	return
g:
	o = 0
	Fn11878(m, o, 8490611, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
h:
	r = -1
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8826148
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	Fn9538(m, 2, 8684177, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
k:
	J = Fn13204(m, d, s)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == -1 {
		goto q
	}
	L = Fn13192(m, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	w = L
	goto n
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	t = Fn13202(m, d, i)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if t == -1 {
		e = j
		goto c
	}
	u = t + k
	goto m
o:
	x = 2
	goto p
}
func Fn8468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, G, b, k, w, H, I, l, n, J, x, o, y, f, g, K int32
	var z, L, N, A, p, B, q, h, C, r, s, D, O, P, E, Q int32
	var R, t, i, S, c, d, T, F, U, V, e, W, X, u, Y, Z int32
	var aa, v int32
	_ = H
	j = 0
	G = m.G0
	b = G - 32
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0-28)))
	if k == j {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w == 0 {
		goto j
	}
	l = w
k:
	n = *(*int32)(unsafe.Add(a, uint32(k)+16))
	J = *(*int32)(unsafe.Add(a, uint32(k)+12))
	x = *(*int32)(unsafe.Add(a, uint32(n+(J|l)<<2)))
	if x == -1 {
		goto l
	}
	o = x + n
	y = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if y == l1 {
		q = o
		goto e
	}
	f = o
	g = y
m:
	K = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if K != l {
		goto b
	}
	if g == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if z != L {
		goto b
	}
	N = Fn28009(m, g+16, l1+16, z)
	a = m.M
	if N == 0 {
		q = f
		goto e
	}
b:
	A = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if A == -1 {
		goto n
	}
	p = A + n
	B = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if B != l1 {
		f = p
		g = B
		goto m
	}
	q = p
e:
	h = q
f:
	if h == 0 {
		goto d
	}
	if l2 == 2 {
		v = 1
		goto g
	}
	C = l0 - 32
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	D = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if D != 0 {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if E == 0 {
		goto p
	}
	Q = m.T0[E].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	t = Q
	i = j
h:
	S = *(*int32)(unsafe.Add(a, uint32(r)+8))
	switch S - 4 {
	case 0:
		goto q
	default:
		e = 1
	case 2:
		goto r
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	switch l2 {
	case 0:
		goto s
	case 1:
		goto t
	default:
		u = 0
	}
i:
	Fn11805(m, b+8)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	v = u
g:
	m.G0 = b + 32
	return v
d:
	Z = Fn11592(m, l0, l1, l2, l3)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	v = base.B2i32(Z != 0)
	goto g
j:
	H = Fn11774(m, l1)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = I
	goto k
l:
	h = 0
	goto f
n:
	h = 0
	goto f
o:
	O = m.T0[D].(func(*base.Module, int32, int32) int32)(m, C, b+28)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		t = s
		i = O
		goto h
	}
a:
	return 0
p:
	t = s
	i = j
	goto h
q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	e = 4
	goto c
r:
	if i == 0 {
		V = *(*int32)(unsafe.Add(a, _consts[44]))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
		e = 6
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = Fn9490(m, c&-8+24)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	F = d + 16
	if c != 0 {
		goto u
	}
v:
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(c+F))) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	e = 262
	goto c
u:
	base.MemoryCopy(m, F, i, c)
	goto v
s:
	u = base.B2i32(e&7 != 1)
	goto i
t:
	W = Fn11668(m, b+8)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	u = W
	goto i
}
func Fn8655(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, l, n, c, o, p, q, r, e, s, t, f, u, v, b, g int32
	var h, i, w, x, y, z, A, B, C, D, E, F, G, j, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, k, U int32
	var V, W, X int64
	d = 0
	l = m.G0
	m.G0 = l - 32
	n = m.G0
	if n < d {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+80))
	q = m.T0[p].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = l0 + 692
	s = *(*int32)(unsafe.Add(a, uint32(l0)+696))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	f = m.T0[t].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	b = *(*int32)(unsafe.Add(a, _consts[70]))
	g = 0
	h = v & base.B2i32(b != g)
	if h == g {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 55 {
		goto f
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+860)))
	if x != 1 {
		goto c
	}
g:
	W = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = W - 1
c:
	switch f - 1 {
	case 0:
		goto h
	case 1, 2, 3, 4:
		goto i
	case 5:
		goto d
	default:
	}
j:
	k = d
k:
	U = m.G0
	m.G0 = U + 32
	return k
e:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+68))
	m.T0[S].(func(*base.Module, int32, int32, int32))(m, c, P, Q)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto j
b:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+696))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	m.T0[N].(func(*base.Module, int32, int32))(m, e, 6)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto d
f:
	V = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = V - 1
	if i == 56 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+860)))
	if w&1 != 0 {
		goto g
	}
	goto c
i:
	if h == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if K == 60 {
		goto b
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = X + 1
	goto b
h:
	if q == 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+852))
	z = *(*int32)(unsafe.Add(a, uint32(y)+28))
	A = m.T0[z].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+68))
	m.T0[F].(func(*base.Module, int32, int32, int32))(m, c, C, D)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = A
m:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+696))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	m.T0[I].(func(*base.Module, int32, int32))(m, e, 6)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	k = j
	goto k
l:
	j = d
	goto m
}
func Fn8767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, v, w, d, b, j, x, k, y, z, A, f, l, B, C, D int32
	var E, F, n, G, H, I, o, p, J, g, K, q, L, r, N, e int32
	var O, s, t, P, u, Q, R, S, c, h, T int32
	var U int64
	i = l3
	v = m.G0
	m.G0 = v - 32
	w = m.G0
	if w < 0 {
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
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if x == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	l = *(*int32)(unsafe.Add(a, uint32(f)+556))
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(B) <= uint32(l1) {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	m.T0[E].(func(*base.Module, int32))(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(j)+128))
	G = *(*int32)(unsafe.Add(a, uint32(n)+556))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.T0[H].(func(*base.Module, int32))(m, n)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if o != 0 {
		goto g
	}
h:
	c = 0
b:
	h = c
c:
	T = m.G0
	m.G0 = T + 32
	return h
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	y = *(*int32)(unsafe.Add(a, uint32(k)+556))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	m.T0[z].(func(*base.Module, int32, int32, int32, int32))(m, k, 2030, 9210829, 8919842)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		h = 1
		goto c
	}
a:
	return 0
f:
	C = *(*int32)(unsafe.Add(a, uint32(l)+4))
	m.T0[C].(func(*base.Module, int32, int32, int32, int32))(m, f, 2034, 9210829, 8617929)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = 1
	goto c
g:
	p = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if p == 0 {
		goto i
	}
	q = p
j:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	if L != 0 {
		goto k
	}
l:
	e = l1 * 24
	Fn11805(m, q+e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if i == 251 {
		goto m
	}
n:
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	u = s + e
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(u))) = U
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(R)
	S = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*uint8)(unsafe.Add(a, uint32(S+e)+16)) = uint8(i)
	goto h
i:
	J = *(*int32)(unsafe.Add(a, _consts[71]))
	g = m.T0[J].(func(*base.Module, int32, int32) int32)(m, o, 24)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	if g == 0 {
		c = d
		goto b
	}
	q = g
	goto j
k:
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = N + 1
	goto l
m:
	t = s + e
	P = *(*int32)(unsafe.Add(a, uint32(t)+20))
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = P & -2
	goto n
}
func Fn8917(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, r, d, h, e, i, j, b, s, L, N, t, f, g, k int32
	var u, l, v, w, x, y, z, A, B, C, D, E, n, F, o, G int32
	var H, I, J, O, K, c int32
	p = 0
	if l0 == p {
		goto c
	}
	q = -4
	r = q - l0
	d = p
	h = l0 + 3
	e = l0 + 4
	i = q
	j = r
d:
	b = l0 + d
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if s != 58 {
		goto e
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if L != 47 {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	if N != 47 {
		goto a
	}
	t = b + 3
	f = h
	g = 0
f:
	k = b + g
	u = int32(*(*uint8)(unsafe.Add(a, uint32(k+3))))
	if u == 0 {
		goto b
	}
	if u == 64 {
		goto g
	}
	K = 1
	f = f + K
	g = g + K
	goto f
c:
	return 9357320
a:
	c = 1
	d = d + c
	h = h + c
	e = e + c
	i = i - c
	j = j - c
	goto d
b:
	return l0
e:
	if s == 0 {
		goto b
	}
	goto a
g:
	if 4 <= uint32(g+3) {
		goto h
	}
	D = 64
	E = t
i:
	n = k + 4
	F = D
	o = E
j:
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(F)
	G = 1
	H = o + G
	I = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if I != 0 {
		n = n + G
		F = I
		o = H
		goto j
	}
	J = H
k:
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(O)
	goto b
h:
	if uint32(f) < uint32(e) {
		goto l
	}
	l = f
m:
	v = l + r - d
	if 2 <= uint32(v) {
		goto n
	}
	w = v
o:
	x = w + 1
	if x != 0 {
		goto p
	}
q:
	y = 2
	z = l + j
	if uint32(y) <= uint32(z) {
		goto r
	}
	A = z
s:
	B = l0 + A - i
	C = int32(*(*uint8)(unsafe.Add(a, uint32(k+3))))
	if C == 0 {
		J = B
		goto k
	}
	D = C
	E = B
	goto i
l:
	l = e
	goto m
n:
	w = 2
	goto o
p:
	base.MemoryFill(m, t, int32(46), x)
	goto q
r:
	A = y
	goto s
}
func Fn9459(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, z, n, o, c, d, g, p, h, q, r, A, i, s, t, u int32
	var e, j, B, v, C, k, w, D, E, F, G, H, I, f, x, l int32
	var J, K, L, y, N, O int32
	b = *(*int32)(unsafe.Add(a, _consts[72]))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+232)))
	n = z << 1
	if uint32(l0) <= uint32(n^-1) {
		goto d
	}
	Fn9440(m, 8663818)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn9440(m, 8904480)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	o = 8
	c = l0 + n
	if uint32(c) <= uint32(o) {
		goto f
	}
	d = c
g:
	if uint32(c) <= 3072 {
		goto h
	}
	if uint32(c) <= 2093056 {
		goto i
	}
	H = Fn9454(m, b, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	f = H
b:
	x = 0
	if f == x {
		y = x
		goto j
	}
	l = f
k:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+228)))
	if J != 1 {
		goto c
	}
	if c == 0 {
		goto c
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+229)))
	base.MemoryFill(m, l, K, c)
c:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+232)))
	y = l + L
j:
	return y
f:
	d = o
	goto g
h:
	g = d - 1
	if uint32(c) <= 64 {
		goto l
	}
	p = base.I32_clz(g)
	h = int32(uint32(g)>>(uint(29-p)%32)) - p<<2 + 104
m:
	q = h << 2
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[73])))
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = r + A
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(i) < uint32(s) {
		goto n
	}
	t = i
o:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	u = b + q + 20
	e = *(*int32)(unsafe.Add(a, uint32(u)))
	if e != 0 {
		goto p
	}
	D = Fn9452(m, b, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = D
	goto b
l:
	h = int32(uint32(g) >> 3)
	goto m
n:
	t = s
	goto o
p:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if j != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(u))) = j
	l = e
	goto k
q:
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	v = e + r - 4
	C = *(*int32)(unsafe.Add(a, uint32(v)))
	k = B ^ (C ^ v)
	w = 8
	if j != int32(uint32((k^base.I32_rotr(k, int32(16)))&-16711936)>>(uint(w)%32))^base.I32_rotr(k, w) {
		goto e
	}
	goto r
a:
	return 0
i:
	F = Fn9453(m, b, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = F
	goto b
}
func Fn9552(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, g, f, n, i, o, p, q, h, r, s, t, u, j, v int32
	var w, k, b int32
	var d, c float64
	e = 0
	l = m.G0
	g = l - 16
	m.G0 = g
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if f != 5 {
		goto d
	}
	c = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.F64_ne(c, c) != 0 {
		b = e
		goto a
	}
	if base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		b = e
		goto a
	}
	if base.F64_lt(c, float64(-2.147483648e+09)) != 0 {
		b = e
		goto a
	}
	if base.F64_ne(base.F64_trunc(c), c) != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = base.I32_trunc_sat_f64_s(c)
	b = 1
a:
	m.G0 = g + 16
	return b
g:
	if uint32(f) <= 2 {
		goto h
	}
	if f != 3 {
		b = e
		goto a
	}
	k = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	b = k
	goto a
b:
	b = 0
	goto a
d:
	if f != 6 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = Fn11703(m, n, l1, g+8)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if i != 4 {
		goto i
	}
j:
	b = 1
	goto a
c:
	return 0
i:
	if i == 0 {
		goto b
	}
	d = *(*float64)(unsafe.Add(a, uint32(g)+8))
	if base.F64_ne(d, d) != 0 {
		goto b
	}
	if base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto b
	}
	if base.F64_lt(d, float64(-2.147483648e+09)) != 0 {
		goto b
	}
	if base.F64_ne(base.F64_trunc(d), d) != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = base.I32_trunc_sat_f64_s(d)
	goto j
k:
	if l2 != -1 {
		goto m
	}
n:
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	if s != 0 {
		goto b
	}
	goto l
m:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = m.G0
	h = q - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	Fn11872(m, 8192, 8673252, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	m.G0 = h + 16
	goto n
e:
	if l2 != -1 {
		goto o
	}
p:
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	if u != 0 {
		b = e
		goto a
	}
	goto f
o:
	Fn11652(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	goto p
h:
	j = 1
	if f != j {
		goto q
	}
	v = Fn9549(m, 8459864, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	if v == 0 {
		b = 0
		goto a
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	b = j
	goto a
}
func Fn9677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, e, h, f, i, j, g, d, l, c, n, o, p, q, r, b int32
	var s int32
	k = l0
	e = *(*int32)(unsafe.Add(a, _consts[74]))
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 24 <= uint32(h-f) {
		goto b
	}
	i = 40
	j = h - e
	if uint32(j) <= uint32(i) {
		goto c
	}
	g = j
d:
	d = Fn9490(m, g)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, _consts[74])) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + g
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 40
	c = d + 16
f:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	n = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	if l1 != 0 {
		goto g
	}
	if l2 != 0 {
		goto h
	}
	if l3 != 0 {
		goto i
	}
	if l4 == 0 {
		b = 25637640
		goto a
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l4))))
	switch r + -64 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	b = l4 + 4
a:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 24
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
		goto l
	case 1:
		goto m
	default:
	}
	b = l1 + 4
	goto a
m:
	b = l1 + 20
	goto a
l:
	b = l1 + 20
	goto a
h:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	switch p + -64 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	b = l2 + 4
	goto a
o:
	b = l2 + 20
	goto a
n:
	b = l2 + 20
	goto a
i:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	switch q + -64 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	b = l3 + 4
	goto a
q:
	b = l3 + 20
	goto a
p:
	b = l3 + 20
	goto a
k:
	b = l4 + 20
	goto a
j:
	b = l4 + 20
	goto a
}
func Fn9721(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, C, b, g, D, k, h, l, n, o, E, F, c, p, i, q int32
	var r, s, G, t, u, v, w, x, y, H, I, d, J, z, e, j int32
	var K, L, N, O, P, Q, R, A, B, S, T, U, V, W int32
	f = 0
	C = m.G0
	b = C - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(g) {
		goto f
	}
	k = 1
	if g == 0 {
		goto g
	}
	h = l0 + 48
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if l != 6 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	c = F
d:
	p = 0
	if g != 2 {
		d = p
		goto b
	}
	i = l0 - -64
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if q == 6 {
		goto i
	}
	if q == 1 {
		d = p
		goto b
	}
	r = 2
	s = Fn9547(m, i, r)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if s != 0 {
		d = s
		goto b
	}
	t = i
	u = r
j:
	v = 5
	w = t
	x = u
	y = 9
k:
	Fn9530(m, y, x, 0, v, w)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	m.G0 = b + 16
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	K = *(*int32)(unsafe.Add(a, _consts[75]))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	N = *(*int32)(unsafe.Add(a, _consts[76]))
	O = *(*int32)(unsafe.Add(a, uint32(N)+112))
	Fn9650(m, K, L, O, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, _consts[3]))
	if Q != 0 {
		goto e
	}
	if e != 0 {
		goto l
	}
	B = 1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	S = *(*int32)(unsafe.Add(a, _consts[75]))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = *(*int32)(unsafe.Add(a, _consts[76]))
	V = *(*int32)(unsafe.Add(a, uint32(U)+340))
	Fn9650(m, S, T, V, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto e
b:
	if c == 0 {
		e = d
		j = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if J&64 != 0 {
		goto n
	}
	z = 262
o:
	e = d
	j = z
	goto c
i:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	d = I
	goto b
f:
	Fn9529(m, 0, 2)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		v = 0
		w = f
		x = f
		y = 1
		goto k
	}
a:
	return
g:
	e = 0
	j = k
	goto c
h:
	n = 1
	if l == n {
		c = f
		goto d
	}
	o = Fn9547(m, h, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if o != 0 {
		c = o
		goto d
	}
	t = h
	u = n
	goto j
n:
	z = 6
	goto o
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if R&64 != 0 {
		goto p
	}
	A = 262
q:
	B = A
	goto m
p:
	A = 6
	goto q
}
func Fn9817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var y, b, c, z, A, g, h, B, p, i, j, k, q, r, s, l int32
	var t, n, C, u, D, E, d, F, G, H, v, I, J, K, L, N int32
	var o, O, P, w, e, Q, R, S, f, T, U, x, V, W, X int32
	y = m.G0
	b = y - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l3 != 0 {
		goto f
	}
	if l4 == 0 {
		d = 0
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[76]))
	g = *(*int32)(unsafe.Add(a, uint32(A)+84))
	if g != l4 {
		goto g
	}
h:
	C = *(*int32)(unsafe.Add(a, uint32(c)+60))
	d = C
c:
	F = Fn9813(m, c, l2, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto b
	}
	if l2 != 0 {
		goto i
	}
	v = d
j:
	I = *(*int32)(unsafe.Add(a, uint32(c)+52))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn9814(m, l0, c+48, d, v, l2, int32(uint32(I&8388608)>>23), J&805306368)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if L&16 == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(N)+120))
	if o&1 != 0 {
		goto k
	}
	w = o
l:
	e = *(*int32)(unsafe.Add(a, uint32(w)+16))
	Fn9817(m, b+16, e, l2, l3, l4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = R
	S = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = S
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	T = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	x = U - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x == 0 {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if W&-1008 != 0 {
		goto b
	}
	Fn11215(m, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
f:
	z = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	d = z
	goto c
d:
	u = Fn10044(m, l4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if u != 0 {
		d = u
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	Fn11872(m, 2, 8881823, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto b
g:
	h = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	B = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h != B {
		goto d
	}
	p = 16
	i = 0
	if h == i {
		n = i
		goto e
	}
	j = l4 + p
	k = g + p
	q = h
n:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if r == s {
		goto o
	}
	n = r - s
e:
	if n != 0 {
		goto d
	}
	goto h
o:
	l = 1
	t = q - l
	if t != 0 {
		j = j + l
		k = k + l
		q = t
		goto n
	}
	n = i
	goto e
a:
	return
i:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	v = H
	goto j
k:
	O = *(*int32)(unsafe.Add(a, _consts[7]))
	P = *(*int32)(unsafe.Add(a, uint32(O+o)))
	w = P
	goto l
m:
	Fn11600(m, f)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10203(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, f, g, b, h, s, t, i, j, k, u, v, w, x, y, z int32
	var A, B, C, D, E, l, F, c, G, H, d, I, n, J, o, K int32
	var L, N, p int32
	var e, O, q float64
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + r
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g == 3 {
		l = 2
		goto d
	}
	if uint32(g) < 4 {
		l = 3
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = f
h:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if h != 10 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	b = C + 8
	goto h
e:
	return p + 28
c:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+G)+8)) = c
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + H
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if I == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	o = J - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn11804(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto g
	}
f:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = N
	goto e
b:
	c = 3
	goto c
d:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+F)+8)) = l
	p = l1
	goto e
a:
	c = 2
	goto c
j:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+24))
	if E == 0 {
		goto b
	}
	goto a
i:
	switch h - 3 {
	case 0:
		goto a
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
	case 5:
		goto n
	case 6:
		goto o
	default:
		goto b
	}
	goto j
o:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if B == 0 {
		goto b
	}
	goto a
n:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)+72))
	if x == 3283 {
		goto a
	}
	y = Fn11669(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto g
	}
	if y == 0 {
		goto b
	}
	goto a
m:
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
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if u != 48 {
		goto a
	}
	c = k
	goto c
l:
	e = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(e, e) != 0 {
		goto p
	}
	q = e
q:
	if base.F64_eq(q, float64(0)) != 0 {
		goto b
	}
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if s != 0 {
		goto a
	}
	goto b
p:
	Fn11645(m, 18)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		O = *(*float64)(unsafe.Add(a, uint32(b)))
		q = O
		goto q
	}
g:
	return 0
}
func Fn10218(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, h, i, t, u, v, w, d, b, e, x, j, y, k, z int32
	var A, B, C, l, D, n, E, F, o, p, G, H, I, q, r, J int32
	var s, K, L, f int32
	_, _ = E, H
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + c
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if h != t {
		goto f
	}
	if uint32(h) < 4 {
		goto g
	}
	u = Fn11691(m, g, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = w
	b = u ^ 1
b:
	e = l0 + d
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if x == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	k = y - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn11804(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	if B != 0 {
		goto h
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if l != 18 {
		goto i
	}
	if b != 0 {
		goto j
	}
	E = 25493620
	F = *(*int32)(unsafe.Add(a, _consts[77]))
	o = F - 1
	*(*int32)(unsafe.Add(a, _consts[77])) = o
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if o == 0 {
		goto k
	}
l:
	G = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if G == 1 {
		s = p
		goto d
	}
	f = p
e:
	return f
f:
	d = c
	b = 1
	goto b
g:
	d = c
	b = 0
	goto b
a:
	return 0
h:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	return C
d:
	K = Fn10127(m, l0, s)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = K
	goto e
m:
	if b == 0 {
		goto n
	}
	H = 25493620
	I = *(*int32)(unsafe.Add(a, _consts[77]))
	q = I - 1
	*(*int32)(unsafe.Add(a, _consts[77])) = q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if q == 0 {
		goto o
	}
p:
	J = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if J != 1 {
		f = r
		goto e
	}
	s = r
	goto d
i:
	if l == 34 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b != 0 {
		goto q
	}
	n = 2
r:
	*(*int32)(unsafe.Add(a, uint32(l0+D)+8)) = n
	return l1 + 28
q:
	n = 3
	goto r
j:
	return l1 + 56
k:
	*(*int32)(unsafe.Add(a, _consts[77])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto l
n:
	return l1 + 56
o:
	*(*int32)(unsafe.Add(a, _consts[77])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto p
}
func Fn10225(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, z, b, p, q, A, B, C, r, D, E, d, e, F, G, g int32
	var H, s, h, i, j, t, u, v, k, w, l, I, J, f, K, x int32
	var L, y, N, O, P, Q, R, S int32
	var T, U, V, W, n, o float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + z
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if p != 4 {
		goto i
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if q != 4 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if B != C {
		goto b
	}
f:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+S)+8)) = 3
	return l1 + 28
a:
	Q = Fn10224(m, l0, l1, b, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	return Q
b:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+P)+8)) = 2
	return l1 + 28
k:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if E != 6 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == e {
		f = 1
		goto d
	}
	F = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if F <= 57 {
		goto l
	}
m:
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if g != H {
		f = 0
		goto d
	}
	s = 16
	h = 0
	if g == h {
		l = h
		goto g
	}
	i = d + s
	j = e + s
	t = g
n:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if u == v {
		goto o
	}
	l = u - v
g:
	f = base.B2i32(l == 0)
d:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if K == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	y = L - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
h:
	if f != 0 {
		goto f
	}
	goto b
e:
	if base.F64_eq(o, n) != 0 {
		goto f
	}
	goto b
p:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if r != 5 {
		goto q
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)))
	W = *(*float64)(unsafe.Add(a, uint32(c)))
	n = V
	o = W
	goto e
i:
	switch p - 5 {
	case 0:
		goto p
	case 1:
		goto k
	default:
		goto a
	}
j:
	if q != 5 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	T = *(*float64)(unsafe.Add(a, uint32(c)))
	n = base.F64_convert_i32_s(A)
	o = T
	goto e
q:
	if r != 4 {
		goto a
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)))
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	n = U
	o = base.F64_convert_i32_s(D)
	goto e
r:
	I = Fn11716(m, d, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	f = I
	goto d
l:
	G = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if G < 58 {
		goto r
	}
	goto m
o:
	k = 1
	w = t - k
	if w != 0 {
		i = i + k
		j = j + k
		t = w
		goto n
	}
	l = h
	goto g
c:
	return 0
}
func Fn10238(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, b, A, c, o, p, B, C, D, q, E, F, d, e, G, H int32
	var f, I, r, g, h, i, s, t, u, j, v, k, J, K, L, N int32
	var O, P, w, x, Q, R, S, y int32
	var T, U, V, W, l, n float64
	_ = O
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + A
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o != 4 {
		goto h
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if p != 4 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if C != D {
		goto a
	}
b:
	return l1 + 56
f:
	return y
a:
	O = 25493620
	P = *(*int32)(unsafe.Add(a, _consts[77]))
	w = P - 1
	*(*int32)(unsafe.Add(a, _consts[77])) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if w == 0 {
		goto j
	}
k:
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if Q != 1 {
		y = x
		goto f
	}
	R = Fn10127(m, l0, x)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto d
	}
	return R
l:
	L = Fn11716(m, d, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	if L != 0 {
		goto b
	}
	goto a
c:
	J = Fn10224(m, l0, l1, c, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	y = J
	goto f
m:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if F != 6 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == e {
		goto b
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if G <= 57 {
		goto n
	}
o:
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f != I {
		goto a
	}
	r = 16
	g = 0
	if f == g {
		k = g
		goto g
	}
	h = d + r
	i = e + r
	s = f
p:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if t == u {
		goto q
	}
	k = t - u
g:
	if k == 0 {
		goto b
	}
	goto a
e:
	if base.F64_eq(n, l) != 0 {
		goto b
	}
	goto a
r:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if q != 5 {
		goto s
	}
	V = *(*float64)(unsafe.Add(a, uint32(c)))
	W = *(*float64)(unsafe.Add(a, uint32(b)))
	l = V
	n = W
	goto e
h:
	switch o - 5 {
	case 0:
		goto r
	case 1:
		goto m
	default:
		goto c
	}
i:
	if p != 5 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*float64)(unsafe.Add(a, uint32(b)))
	l = base.F64_convert_i32_s(B)
	n = T
	goto e
s:
	if q != 4 {
		goto c
	}
	U = *(*float64)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	l = U
	n = base.F64_convert_i32_s(E)
	goto e
n:
	H = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if H < 58 {
		goto l
	}
	goto o
q:
	j = 1
	v = s - j
	if v != 0 {
		h = h + j
		i = i + j
		s = v
		goto p
	}
	k = g
	goto g
d:
	return 0
j:
	*(*int32)(unsafe.Add(a, _consts[77])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto k
}
func Fn10242(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, z, b, p, q, A, B, C, r, D, E, d, e, F, G, g int32
	var H, s, h, i, j, t, u, v, k, w, l, I, J, f, K, x int32
	var L, y, N, O, P, Q, R, S int32
	var T, U, V, W, n, o float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + z
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if p != 4 {
		goto i
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if q != 4 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if B == C {
		goto b
	}
f:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+S)+8)) = 3
	return l1 + 28
a:
	Q = Fn10241(m, l0, l1, b, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	return Q
b:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+P)+8)) = 2
	return l1 + 28
k:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if E != 6 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == e {
		f = 1
		goto d
	}
	F = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if F <= 57 {
		goto l
	}
m:
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if g != H {
		f = 0
		goto d
	}
	s = 16
	h = 0
	if g == h {
		l = h
		goto g
	}
	i = d + s
	j = e + s
	t = g
n:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if u == v {
		goto o
	}
	l = u - v
g:
	f = base.B2i32(l == 0)
d:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if K == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	y = L - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
h:
	if f == 0 {
		goto f
	}
	goto b
e:
	if base.F64_ne(o, n) != 0 {
		goto f
	}
	goto b
p:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if r != 5 {
		goto q
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)))
	W = *(*float64)(unsafe.Add(a, uint32(c)))
	n = V
	o = W
	goto e
i:
	switch p - 5 {
	case 0:
		goto p
	case 1:
		goto k
	default:
		goto a
	}
j:
	if q != 5 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	T = *(*float64)(unsafe.Add(a, uint32(c)))
	n = base.F64_convert_i32_s(A)
	o = T
	goto e
q:
	if r != 4 {
		goto a
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)))
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	n = U
	o = base.F64_convert_i32_s(D)
	goto e
r:
	I = Fn11716(m, d, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	f = I
	goto d
l:
	G = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if G < 58 {
		goto r
	}
	goto m
o:
	k = 1
	w = t - k
	if w != 0 {
		i = i + k
		j = j + k
		t = w
		goto n
	}
	l = h
	goto g
c:
	return 0
}
func Fn10279(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, s, g, t, u, c, v, w, h, x, y, z, A, l, B, d int32
	var i, C, n, e, D, E, o, F, G, H, f, j, I, p, J, K int32
	var k, L, q, N, r, O, P, Q int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + s
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if t == 12 {
		goto e
	}
	c = g
f:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if v == 0 {
		f = c
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if w == 10 {
		goto g
	}
	d = c
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = C
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if n&65280 != 0 {
		goto i
	}
j:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	o = E - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	if o == 0 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if G&-1008 != 0 {
		goto a
	}
	Fn11215(m, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
a:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if L == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	r = N - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn11804(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
d:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	return Q + 28
e:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	c = u
	goto f
c:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	if p&65280 == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = J + 1
	goto a
g:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if x != 0 {
		goto l
	}
	l = h + 8
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if B == 0 {
		f = l
		goto c
	}
	d = l
	goto h
l:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Fn10108(m, c, b, 1, int32(uint32(z)>>31))
	a = m.M
	A = m.ExcPending
	if A == 0 {
		goto a
	}
b:
	return 0
i:
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = D + 1
	goto j
k:
	Fn11804(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10429(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, e, k, l, v, b, n, w, x, o, p, q, y, f, z, A int32
	var d, B, g, C, c, h, D, E, i, r, F, G, H, I, J, j int32
	var K, s, L, t, N, O, P int32
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + u
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if k == 12 {
		goto c
	}
	b = e
	n = k
d:
	if n&255 == 4 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + y
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if z == 12 {
		goto f
	}
	d = f
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if B == 10 {
		goto h
	}
	c = d
i:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + E
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	if r&65280 != 0 {
		goto j
	}
k:
	Fn11702(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
l:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if K == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	t = L - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn11804(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	return P + 28
c:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	b = l
	n = v
	goto d
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + x
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(o))) = w
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	q = p + 1
	if q < p {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = q
n:
	return l1 + 28
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(b))) = 4746794007248502784
	goto n
f:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	d = A
	goto g
o:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn11182(m, g, l0+H, l1, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto l
h:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if C != 0 {
		goto o
	}
	c = g + 8
	goto i
j:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = F + 1
	goto k
a:
	return 0
}
func Fn10431(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, e, k, l, v, b, n, w, x, o, p, q, y, f, z, A int32
	var d, B, g, C, c, h, D, E, i, r, F, G, H, I, J, j int32
	var K, s, L, t, N, O, P int32
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + u
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if k == 12 {
		goto c
	}
	b = e
	n = k
d:
	if n&255 == 4 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + y
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if z == 12 {
		goto f
	}
	d = f
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if B == 10 {
		goto h
	}
	c = d
i:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + E
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	if r&65280 != 0 {
		goto j
	}
k:
	Fn11704(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
l:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if K == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	t = L - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn11804(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	return P + 28
c:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	b = l
	n = v
	goto d
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + x
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(o))) = w
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	q = p - 1
	if p <= q {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = q
n:
	return l1 + 28
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(b))) = -4476578029604175872
	goto n
f:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	d = A
	goto g
o:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn11182(m, g, l0+H, l1, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto l
h:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if C != 0 {
		goto o
	}
	c = g + 8
	goto i
j:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = F + 1
	goto k
a:
	return 0
}
func Fn10433(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, j, r, s, t, k, u, l, e, d, v, w, x, y, z int32
	var A, B, C, D, n, E, F, c, f, G, o, H, g, I, J, K int32
	var L, N, h, O, P, Q, R, S, p, T, U, V, W, X, i int32
	_ = A
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if r != 1 {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch s {
	case 0:
		goto i
	case 1:
		goto c
	default:
	}
b:
	n = Fn10103(m, b+20, j, 2, l1, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if n == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = F
	f = n
e:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if G&28 == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, _consts[79]))
	if o == 0 {
		goto j
	}
	g = o
k:
	I = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if g == I {
		goto l
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if J&8 == 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+32))
	L = *(*int32)(unsafe.Add(a, uint32(K)+20))
	N = Fn11551(m, L, g)
	a = m.M
	h = N
g:
	if h != 0 {
		goto f
	}
	Fn10071(m, c, 8405036)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if P&6 != 0 {
		goto n
	}
o:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = R
h:
	m.G0 = b + 32
	return i
d:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if V&6 != 0 {
		goto p
	}
q:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = X
	goto h
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	l = u + j
	e = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if e == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l+8)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if v != 0 {
		c = d
		f = e
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if w&33554431 == 0 {
		c = d
		f = e
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = Fn9858(m, z, b+28, b+24, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	Fn11878(m, 0, 8656905, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto d
i:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = 1
	if uint32(k) < uint32(t&15-k) {
		goto b
	}
	goto c
a:
	return 0
f:
	S = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if S&33554431 != 0 {
		goto r
	}
	p = 0
s:
	Fn10434(m, f, p, l1, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = U + 28
	goto h
j:
	H = Fn10033(m)
	a = m.M
	g = H
	goto k
l:
	h = 1
	goto g
m:
	h = 0
	goto g
n:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Q)+8)) = 0
	goto o
r:
	p = c
	goto s
p:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+W)+8)) = 0
	goto q
}
func Fn10435(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, j, r, s, t, k, u, l, e, d, v, w, x, y, z int32
	var A, B, C, D, n, E, F, c, f, G, o, H, g, I, J, K int32
	var L, N, h, O, P, Q, R, S, p, T, U, V, W, X, i int32
	_ = A
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if r != 1 {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch s {
	case 0:
		goto i
	case 1:
		goto c
	default:
	}
b:
	n = Fn10103(m, b+20, j, 2, l1, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if n == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = F
	f = n
e:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if G&28 == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, _consts[79]))
	if o == 0 {
		goto j
	}
	g = o
k:
	I = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if g == I {
		goto l
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if J&8 == 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+32))
	L = *(*int32)(unsafe.Add(a, uint32(K)+20))
	N = Fn11551(m, L, g)
	a = m.M
	h = N
g:
	if h != 0 {
		goto f
	}
	Fn10071(m, c, 8405036)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if P&6 != 0 {
		goto n
	}
o:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = R
h:
	m.G0 = b + 32
	return i
d:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if V&6 != 0 {
		goto p
	}
q:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = X
	goto h
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	l = u + j
	e = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if e == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l+8)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if v != 0 {
		c = d
		f = e
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if w&33554431 == 0 {
		c = d
		f = e
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = Fn9858(m, z, b+28, b+24, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	Fn11878(m, 0, 8656905, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto d
i:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = 1
	if uint32(k) < uint32(t&15-k) {
		goto b
	}
	goto c
a:
	return 0
f:
	S = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if S&33554431 != 0 {
		goto r
	}
	p = 0
s:
	Fn10436(m, f, p, l1, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = U + 28
	goto h
j:
	H = Fn10033(m)
	a = m.M
	g = H
	goto k
l:
	h = 1
	goto g
m:
	h = 0
	goto g
n:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Q)+8)) = 0
	goto o
r:
	p = c
	goto s
p:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+W)+8)) = 0
	goto q
}
func Fn10436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, e, o, b, p, c, q, r, s, h, d, t, i, j, u, v int32
	var f, w, k, x, y, z, A, l, B, C, D, E int32
	var n float64
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if g != 4 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	h = l3 + s
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	if t&1 == 0 {
		goto e
	}
	j = d - 1
	if j < d {
		l = j
		goto c
	}
	n = float64(-2.147483649e+09)
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = n
g:
	if l1 == 0 {
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if C&32 != 0 {
		goto b
	}
	D = Fn11183(m, l1, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
b:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if B == 4 {
		goto b
	}
	goto g
h:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if k&65280 != 0 {
		goto i
	}
j:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	if y&1 == 0 {
		goto k
	}
	Fn11704(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
l:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn11182(m, e, l3+u, l2, l3)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return
d:
	if g == 10 {
		goto m
	}
	b = l0
n:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	c = l3 + p
	if l1 == 0 {
		goto h
	}
	Fn11184(m, l1, b, c, l2, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return
m:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if o != 0 {
		goto l
	}
	b = e + 8
	goto n
a:
	return
e:
	i = d + 1
	if d <= i {
		l = i
		goto c
	}
	n = float64(2.147483648e+09)
	goto f
i:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = x + 1
	goto j
k:
	Fn11702(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return
}
func Fn10462(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, s, g, h, b, i, t, u, j, k, l, v, w, x, y, z int32
	var A, B, C, D, E, F, n, G, c, H, I, d, J, o, K, p int32
	var L, N, O, q int32
	var e, P, r float64
	f = 3
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + s
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if h == f {
		n = f
		goto d
	}
	if uint32(h) < 4 {
		n = 2
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = g
h:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if i != 10 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	b = D + 8
	goto h
e:
	return q + 28
c:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+H)+8)) = c
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if J == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	p = K - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn11804(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto g
	}
f:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = O
	goto e
b:
	c = 2
	goto c
d:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+G)+8)) = n
	q = l1
	goto e
a:
	c = 3
	goto c
j:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+24))
	if F == 0 {
		goto b
	}
	goto a
i:
	switch i - 3 {
	case 0:
		goto a
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
	case 5:
		goto n
	case 6:
		goto o
	default:
		goto b
	}
	goto j
o:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if C == 0 {
		goto b
	}
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+72))
	if y == 3283 {
		goto a
	}
	z = Fn11669(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto g
	}
	if z == 0 {
		goto b
	}
	goto a
m:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if 1 < uint32(k) {
		goto a
	}
	l = 2
	if k == 0 {
		c = l
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if v != 48 {
		goto a
	}
	c = l
	goto c
l:
	e = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(e, e) != 0 {
		goto p
	}
	r = e
q:
	if base.F64_eq(r, float64(0)) != 0 {
		goto b
	}
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if t != 0 {
		goto a
	}
	goto b
p:
	Fn11645(m, 18)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		P = *(*float64)(unsafe.Add(a, uint32(b)))
		r = P
		goto q
	}
g:
	return 0
}
func Fn10853(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, b, af, h, v, e, ag, j, k, g, ah, ai, w, aj, ak, x int32
	var o, y, al, z, A, B, C, f, D, E, l, F, G, H, I, p int32
	var J, K, L, N, q, O, P, Q, i, R, S, T, am, an, n, U int32
	var V, r, s, W, X, Y, Z, aa, c, ab, d, ac, ad, t, ao, ap int32
	var ae, aq int32
	var ar, as, at int64
	u = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = *(*int32)(unsafe.Add(a, uint32(h)+68))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(ag) < uint32(e) {
		goto d
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if an&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = v + e*28
a:
	n = *(*int32)(unsafe.Add(a, uint32(h)+60))
	if uint32(n) <= uint32(e) {
		goto b
	}
	U = b + e<<4 + 48
	V = n - e
	r = V & 7
	if r != 0 {
		goto e
	}
	Z = U
	aa = V
f:
	if 4294967288 < uint32(e-n) {
		goto b
	}
	c = Z
	ab = aa
g:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(c+120))) = d
	*(*int32)(unsafe.Add(a, uint32(c+104))) = d
	*(*int32)(unsafe.Add(a, uint32(c+88))) = d
	*(*int32)(unsafe.Add(a, uint32(c+72))) = d
	*(*int32)(unsafe.Add(a, uint32(c+56))) = d
	*(*int32)(unsafe.Add(a, uint32(c+40))) = d
	*(*int32)(unsafe.Add(a, uint32(c+24))) = d
	ac = 8
	*(*int32)(unsafe.Add(a, uint32(c+ac))) = d
	ad = ab - ac
	if ad != 0 {
		c = c + 128
		ab = ad
		goto g
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if t&1 != 0 {
		goto h
	}
	ae = t
i:
	*(*int32)(unsafe.Add(a, _consts[80])) = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ae
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	return aq | 1
d:
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = *(*int32)(unsafe.Add(a, uint32(k)+20))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(k)+5)))
	if ah&1 == 0 {
		goto j
	}
k:
	w = j << 4
	aj = *(*int32)(unsafe.Add(a, uint32(k)+44))
	ak = *(*int32)(unsafe.Add(a, uint32(k)+60))
	x = aj + ak
	if g == x {
		goto l
	}
	A = b + w
	B = (x - g) << 4
	if g+1 == j {
		goto m
	}
	C = j - g
	f = A
	D = 0
	E = C & -2
n:
	l = f + B
	F = 40
	G = f + F
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(l+F))) = H
	I = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = I
	p = 32
	ar = *(*int64)(unsafe.Add(a, uint32(f+p)))
	*(*int64)(unsafe.Add(a, uint32(l+p))) = ar
	J = 24
	K = f + J
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(l+J))) = L
	N = 16
	as = *(*int64)(unsafe.Add(a, uint32(f+N)))
	*(*int64)(unsafe.Add(a, uint32(l+N))) = as
	*(*int32)(unsafe.Add(a, uint32(K))) = I
	q = L | (D | H)
	O = f - p
	P = E - 2
	if P != 0 {
		f = O
		D = q
		E = P
		goto n
	}
	if C&1 == 0 {
		T = q
		goto o
	}
	Q = q
	i = O + 32
p:
	R = B + i
	S = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = S
	at = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(R))) = at
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	T = Q | S
o:
	if T&65280 == 0 {
		goto c
	}
q:
	am = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = am | 524288
c:
	goto a
j:
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ai + g*28
	goto k
l:
	o = b + w + 41
	y = g - j
r:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if al != 0 {
		goto q
	}
	z = y + 1
	if z != 0 {
		o = o - 16
		y = z
		goto r
	}
	goto c
m:
	Q = 0
	i = A + 32
	goto p
e:
	s = U
	W = r
s:
	*(*int32)(unsafe.Add(a, uint32(s+8))) = 0
	X = s + 16
	Y = W - 1
	if Y != 0 {
		s = X
		W = Y
		goto s
	}
	Z = X
	aa = n - e - r
	goto f
h:
	ao = *(*int32)(unsafe.Add(a, _consts[7]))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+t)))
	ae = ap
	goto i
}
func Fn10883(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, d, o, E, F, b, G, e, H, p, I, i, j, q, r, s int32
	var f, t, g, u, J, c, h, k, K, v, L, w, N, O, P, Q int32
	var x, R, y, S, T, z, A, U, V, W, B, C, X, D, Y, Z int32
	var l int32
	_, _ = S, V
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + d
	E = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if E != 8 {
		c = n
		h = d
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = *(*int32)(unsafe.Add(a, uint32(l0+F)))
	if b == 0 {
		c = n
		h = d
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	e = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if b == e {
		goto g
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if H&1 != 0 {
		goto h
	}
	s = e
i:
	f = *(*int32)(unsafe.Add(a, uint32(s)+8))
	t = base.B2i32(f == b)
	if f == b {
		g = t
		goto b
	}
	if f != 0 {
		s = f
		goto i
	}
	g = t
b:
	u = g
j:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = u
	h = J
a:
	k = l0 + h
	K = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if K == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	w = L - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn11804(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto d
	}
c:
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	if P != 0 {
		goto k
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if x != 18 {
		goto l
	}
	if c != 0 {
		goto m
	}
	S = 25493620
	T = *(*int32)(unsafe.Add(a, _consts[77]))
	z = T - 1
	*(*int32)(unsafe.Add(a, _consts[77])) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if z == 0 {
		goto n
	}
o:
	U = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if U == 1 {
		D = A
		goto e
	}
	l = A
f:
	return l
g:
	c = 1
	h = d
	goto a
h:
	p = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if p == 0 {
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+288))
	i = I
	j = p - 1
q:
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	r = base.B2i32(q == b)
	if q == b {
		g = r
		goto b
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto q
	}
	g = r
	goto b
p:
	u = 0
	goto j
d:
	return 0
k:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	return Q
e:
	Y = Fn10127(m, l0, D)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto d
	}
	l = Y
	goto f
r:
	if c == 0 {
		goto s
	}
	V = 25493620
	W = *(*int32)(unsafe.Add(a, _consts[77]))
	B = W - 1
	*(*int32)(unsafe.Add(a, _consts[77])) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if B == 0 {
		goto t
	}
u:
	X = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if X != 1 {
		l = C
		goto f
	}
	D = C
	goto e
l:
	if x == 34 {
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto v
	}
	y = 2
w:
	*(*int32)(unsafe.Add(a, uint32(l0+R)+8)) = y
	return l1 + 28
v:
	y = 3
	goto w
m:
	return l1 + 56
n:
	*(*int32)(unsafe.Add(a, _consts[77])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto o
s:
	return l1 + 56
t:
	*(*int32)(unsafe.Add(a, _consts[77])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto u
}
func Fn10887(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, d, z, A, b, B, C, e, D, k, E, h, i, l, n, o int32
	var f, p, g, q, F, G, H, I, c, J, K, r, L, s, N, O int32
	var t, u, P, Q, R, v, w, S, x, T, U, j int32
	_, _ = N, Q
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + y
f:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch z {
	case 0:
		goto g
	default:
	case 8:
		goto h
	case 10:
		goto i
	}
j:
	c = 0
c:
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	if J != 0 {
		goto k
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if r != 18 {
		goto l
	}
	if c != 0 {
		goto m
	}
	N = 25493620
	O = *(*int32)(unsafe.Add(a, _consts[77]))
	t = O - 1
	*(*int32)(unsafe.Add(a, _consts[77])) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if t == 0 {
		goto n
	}
o:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if P == 1 {
		x = u
		goto d
	}
	j = u
e:
	return j
g:
	Fn10099(m, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto j
i:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	d = H + 8
	goto f
h:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = Fn10051(m, 0, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if b != 0 {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+F)+8)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	return G
a:
	return 0
p:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	e = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if b == e {
		c = 1
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if D&1 != 0 {
		goto q
	}
	o = e
r:
	f = *(*int32)(unsafe.Add(a, uint32(o)+8))
	p = base.B2i32(f == b)
	if f == b {
		g = p
		goto b
	}
	if f != 0 {
		o = f
		goto r
	}
	g = p
b:
	q = g
s:
	c = q
	goto c
q:
	k = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if k == 0 {
		goto t
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+288))
	h = E
	i = k - 1
u:
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	n = base.B2i32(l == b)
	if l == b {
		g = n
		goto b
	}
	if i != 0 {
		h = h + 4
		i = i - 1
		goto u
	}
	g = n
	goto b
t:
	q = 0
	goto s
k:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	return K
d:
	T = Fn10127(m, l0, x)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	j = T
	goto e
v:
	if c == 0 {
		goto w
	}
	Q = 25493620
	R = *(*int32)(unsafe.Add(a, _consts[77]))
	v = R - 1
	*(*int32)(unsafe.Add(a, _consts[77])) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if v == 0 {
		goto x
	}
y:
	S = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if S != 1 {
		j = w
		goto e
	}
	x = w
	goto d
l:
	if r == 34 {
		goto v
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto z
	}
	s = 2
A:
	*(*int32)(unsafe.Add(a, uint32(l0+L)+8)) = s
	return l1 + 28
z:
	s = 3
	goto A
m:
	return l1 + 56
n:
	*(*int32)(unsafe.Add(a, _consts[77])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto o
w:
	return l1 + 56
x:
	*(*int32)(unsafe.Add(a, _consts[77])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto y
}
func Fn10926(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, b, f, x, g, q, r, y, z, A, B, h, i, C, s, t int32
	var D, E, F, G, j, k, H, u, I, l, J, K, v, L, n, N int32
	var c, o, O, d, e, p int32
	w = m.G0
	b = w - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if g == 0 {
		goto e
	}
	switch f - 2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + B
	i = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if C&64 == 0 {
		c = i
		o = h
		goto a
	}
	d = h
	e = 6
b:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	p = l1 + 28
c:
	m.G0 = b + 16
	return p
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	if f == 2 {
		goto h
	}
	q = 8969803
i:
	if f == 1 {
		goto j
	}
	r = q
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	Fn11878(m, 0, 8816905, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+z)+8)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = A
	goto c
h:
	q = 8463135
	goto i
j:
	r = 8771016
	goto k
d:
	return 0
a:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 1
	d = o
	e = 262
	goto b
g:
	u = l0 + 16
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if J == 8 {
		goto l
	}
	v = u
m:
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	n = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	N = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if N&64 == 0 {
		c = n
		o = l
		goto a
	}
	d = l
	e = 6
	goto b
f:
	s = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if s == 0 {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + G
	k = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	H = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if H&64 == 0 {
		c = k
		o = j
		goto a
	}
	d = j
	e = 6
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	t = 0
	Fn11878(m, t, 8462955, t)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+E)+8)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = F
	goto c
l:
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	v = K + 16
	goto m
}
func Fn10999(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, s, b, t, f, g, u, j, v, c, k, l, w, x, d, y int32
	var z, n, A, h, B, o, C, p, D, E, e, F, G, q, H, I int32
	var r, J int32
	var K, L, N int64
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = i + s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + t
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	u = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if u < 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	if g&255 == 10 {
		goto d
	}
	N = *(*int64)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(b))) = e
a:
	return l1 + 28
c:
	if g&255 == 12 {
		goto e
	}
	c = f
	k = g
f:
	if k&255 == 10 {
		goto g
	}
	d = Fn9465(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
	K = *(*int64)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	n = d
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if B == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	p = C - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn11804(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	goto a
e:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	c = j
	k = v
	goto f
g:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	n = x
	goto h
b:
	return 0
d:
	L = *(*int64)(unsafe.Add(a, uint32(e)+8))
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	q = G - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q == 0 {
		goto i
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if I == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = J + 1
	goto a
i:
	Fn9486(m, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn11033(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, g, h, c, i, u, v, w, x, d, b, e, y, j, z, k int32
	var A, B, C, D, l, E, n, F, G, o, p, H, I, J, q, r int32
	var K, s, L, N, f int32
	_, _ = F, I
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + t
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + c
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if h != u {
		goto f
	}
	if uint32(h) < 4 {
		goto g
	}
	v = Fn11691(m, g, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = x
	b = v
b:
	e = l0 + d
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if y == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	k = z - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn11804(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	if C != 0 {
		goto h
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if l != 18 {
		goto i
	}
	if b != 0 {
		goto j
	}
	F = 25493620
	G = *(*int32)(unsafe.Add(a, _consts[77]))
	o = G - 1
	*(*int32)(unsafe.Add(a, _consts[77])) = o
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if o == 0 {
		goto k
	}
l:
	H = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if H == 1 {
		s = p
		goto d
	}
	f = p
e:
	return f
f:
	d = c
	b = 0
	goto b
g:
	d = c
	b = 1
	goto b
a:
	return 0
h:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	return D
d:
	L = Fn10127(m, l0, s)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = L
	goto e
m:
	if b == 0 {
		goto n
	}
	I = 25493620
	J = *(*int32)(unsafe.Add(a, _consts[77]))
	q = J - 1
	*(*int32)(unsafe.Add(a, _consts[77])) = q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if q == 0 {
		goto o
	}
p:
	K = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if K != 1 {
		f = r
		goto e
	}
	s = r
	goto d
i:
	if l == 34 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b != 0 {
		goto q
	}
	n = 2
r:
	*(*int32)(unsafe.Add(a, uint32(l0+E)+8)) = n
	return l1 + 28
q:
	n = 3
	goto r
j:
	return l1 + 56
k:
	*(*int32)(unsafe.Add(a, _consts[77])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto l
n:
	return l1 + 56
o:
	*(*int32)(unsafe.Add(a, _consts[77])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto p
}
func Fn11501(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, g, f, h, o, c, p, d, q, r, i, s, t, u, v, j int32
	var w, x, b, y, z, k, A, B, C, l, D, E, F, n, G, H int32
	var I, J int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if g != 0 {
		goto f
	}
g:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l2 != 0 {
		goto h
	}
	if b == 0 {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if E&64 != 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	n = F - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto e
	}
	Fn11322(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
b:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = H | -2147483648
	return
f:
	if 0 < g {
		goto i
	}
j:
	Fn9443(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto g
i:
	f = 0
	h = 0
k:
	o = *(*int32)(unsafe.Add(a, uint32(e)+184))
	c = *(*int32)(unsafe.Add(a, uint32(o+f)))
	if c == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	d = l0 + 32 + (p-32)&-16
	Fn11603(m, l0, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	i = l1 + (r-32)&-16
	I = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(d))) = J
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if s != 10 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if t&33554431 == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn10111(m, u+24, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	j = h + 1
	w = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if j < w {
		f = f + 4
		h = j
		goto k
	}
	goto j
a:
	return
h:
	if l2 != b {
		goto l
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if B&64 != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = C - 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	if l != 0 {
		goto b
	}
	Fn11322(m, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
l:
	if b == 0 {
		goto d
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if y&64 != 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	k = z - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto d
	}
	Fn11322(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l2
	goto b
}
func Fn11796(m *base.Module, l0 int32, l1 int32) float64 {
	f := m.M
	var u, h, v, i, j, a, C, k, c, D, l, d, E, n, e, F int32
	var o, p, w, b, x, G, y, z, H, g, q, r, A, I, B, s int32
	var t int32
	_, _, _, _ = C, D, E, F
	u = 0
	h = l0 + 20
	v = *(*int32)(unsafe.Add(f, uint32(l0)+16))
	i = h + v<<2
	j = i - 4
	a = *(*int32)(unsafe.Add(f, uint32(j)))
	C = base.B2i32(uint32(a) < 65536)
	if uint32(a) < 65536 {
		k = 16
	} else {
		k = u
	}
	if uint32(a) < 65536 {
		c = a << 16
	} else {
		c = a
	}
	D = base.B2i32(uint32(c) < 16777216)
	if uint32(c) < 16777216 {
		l = k | 8
	} else {
		l = k
	}
	if uint32(c) < 16777216 {
		d = c << 8
	} else {
		d = c
	}
	E = base.B2i32(uint32(d) < 268435456)
	if uint32(d) < 268435456 {
		n = l | 4
	} else {
		n = l
	}
	if uint32(d) < 268435456 {
		e = d << 4
	} else {
		e = d
	}
	F = base.B2i32(uint32(e) < 1073741824)
	if uint32(e) < 1073741824 {
		o = n | 2
	} else {
		o = n
	}
	if uint32(e) < 1073741824 {
		p = e << 2
	} else {
		p = e
	}
	if uint32(p) < 1073741824 {
		w = 32
	} else {
		w = o + 1
	}
	if p < 0 {
		b = o
	} else {
		b = w
	}
	*(*int32)(unsafe.Add(f, uint32(l1))) = 32 - b
	if uint32(b) <= 10 {
		x = 11 - b
		if uint32(h) < uint32(j) {
			G = *(*int32)(unsafe.Add(f, uint32(i-8)))
			y = G
		} else {
			y = 0
		}
		s = int32(int64(a<<(uint(b+21)%32)) | int64(int32(uint32(y)>>(uint(x)%32))))
		t = int32(uint32(a) >> (uint(x) % 32))
	} else {
		if 2 <= v {
			z = i - 8
			H = *(*int32)(unsafe.Add(f, uint32(z)))
			g = H
			q = z
		} else {
			g = u
			q = j
		}
		r = b - 11
		if r == 0 {
			s = g
			t = a
		} else {
			A = 43 - b
			if uint32(h) < uint32(q) {
				I = *(*int32)(unsafe.Add(f, uint32(q-4)))
				B = I
			} else {
				B = 0
			}
			s = int32(int64(g<<(uint(r)%32)) | int64(int32(uint32(B)>>(uint(A)%32))))
			t = int32(int64(a<<(uint(r)%32)) | int64(int32(uint32(g)>>(uint(A)%32))))
		}
	}
	return base.F64_reinterpret_i64(base.I64_extend_i32_u(s) | base.I64_extend_i32_u(t|1072693248)<<32)
}
func Fn11842(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, c, g, I, J, K, t, L, d, u, N, O, P, Q, j, R int32
	var S, b, v, k, T, U, l, n, f, w, h, o, x, p, y, z int32
	var A, q, V, B, r, C, D, i, W, e, X, Y, Z, aa, ab, ac int32
	var E, ad, ae, af, ag, F, G, s int32
	_, _, _, _ = U, Y, aa, af
	H = m.G0
	c = H - 16
	m.G0 = c
	if l1 != 0 {
		s = 0
		goto d
	}
	g = Fn9467(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0-24)))
	Fn11260(m, g, J, 1104, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0-28)))
	if t == 0 {
		s = g
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0-32)))
	d = L
	u = t * 24
e:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if N != 0 {
		goto f
	}
g:
	F = 24
	G = u - F
	if G != 0 {
		d = d + F
		u = G
		goto e
	}
	s = g
d:
	m.G0 = c + 16
	return s
a:
	return 0
f:
	O = *(*int32)(unsafe.Add(a, uint32(d+16)))
	P = Fn11261(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	j = O << 3
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = R + 1
	S = m.G0
	b = S - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	k = int32(*(*int8)(unsafe.Add(a, _consts[81])))
	if 57 < k {
		goto c
	}
	if k <= 47 {
		goto h
	}
i:
	U = 8410798
	l = 3
	n = b + 28
	f = 0
	w = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	h = base.B2i32(w == 45)
	o = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[81]))))
	if base.B2i32(o == 48)&1 != 0 {
		e = f
		goto b
	}
	x = l - h
	if 10 < x {
		e = f
		goto b
	}
	if base.B2i32(x == 10)&base.B2i32(51 <= o) != 0 {
		e = f
		goto b
	}
	p = o - 48
	*(*int32)(unsafe.Add(a, uint32(n))) = p
	if w == 45 {
		goto j
	}
	y = 1
k:
	if l != y {
		goto l
	}
	i = p
m:
	W = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if W == 45 {
		goto n
	}
	if i < 0 {
		e = f
		goto b
	}
o:
	e = 1
b:
	if e == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Y = Fn11310(m, v, X, b+8)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
p:
	m.G0 = b + 32
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	if ac != 0 {
		goto q
	}
r:
	Fn9584(m, c, 8784536, 5, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn11309(m, g, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto g
c:
	aa = Fn11300(m, v, 8410798, 3, b+8)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto p
h:
	if k != 45 {
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if uint32((T-58)&255) < 246 {
		goto c
	}
	goto i
j:
	y = 2
	goto k
l:
	z = h ^ -1 + l
	A = p
	q = h + 8410799
s:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	B = (V - 48) & 255
	if 9 < uint32(B) {
		e = f
		goto b
	}
	r = A*10 + B
	*(*int32)(unsafe.Add(a, uint32(n))) = r
	C = 1
	D = z - C
	if D != 0 {
		z = D
		A = r
		q = q + C
		goto s
	}
	i = r
	goto m
n:
	if i-1 < 0 {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 0 - i
	goto o
q:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ad + 1
	goto r
}
func Fn12019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var fV, b, bU, k, aI, bV, bW, aJ, bX, aK, bY, bZ, aL, b0, aM, b1 int32
	var aN, aO, b2, aP, b3, b4, o, p, s, z, fW, aQ, R, S, aR, b5 int32
	var aS, b6, b7, aT, T, U, aU, b8, b9, ca, aV, V, aW, cb, aX, cc int32
	var cd, aY, q, t, fX, fY, aZ, fZ, W, A, a0, ce, cf, cg, f0, ch int32
	var ci, cj, ck, cl, a1, cm, cn, co, cp, f1, cq, a2, cr, a3, a4, cs int32
	var X, f2, f3, f4, f5, f6, ct, cu, cv, f7, cw, r, c, f8, i, cx int32
	var a5, cy, f9, cz, Y, B, cA, ga, a6, cB, cC, cD, Z, gb, cE, cF int32
	var a7, cG, gc, cH, aa, C, cI, gd, a8, cJ, cK, cL, ab, ge, cM, cN int32
	var a9, cO, gf, cP, ac, D, cQ, gg, ba, cR, cS, cT, ad, gh, cU, bb int32
	var cV, gi, cW, cX, bc, cY, bd, cZ, c0, gj, c1, g, l, be, u, c2 int32
	var c3, c4, c5, bf, c6, c7, c8, bg, c9, da, db, dc, dd, de, df, dg int32
	var dh, di, dj, dk, dl, dm, dn, ae, af, bh, ag, do, dp, gk, bi, dq int32
	var dr, E, ah, ai, bj, ds, bk, dt, du, dv, dw, dx, v, aj, dy, d int32
	var gl, dz, gm, dA, gn, dB, gp, dC, gq, dD, gr, dE, gs, dF, gt, gu int32
	var dG, dH, dI, dJ, bl, dK, gv, dL, ak, F, dM, gw, bm, dN, dO, dP int32
	var al, gx, dQ, dR, bn, dS, gy, dT, am, G, dU, gz, bo, dV, dW, dX int32
	var an, gA, dY, dZ, bp, d0, gB, d1, ao, H, d2, gC, bq, d3, d4, d5 int32
	var ap, gD, d6, br, d7, gE, d8, d9, bs, ea, bt, eb, gF, ec, ed, ee int32
	var gG, e, gH, j, ef, bu, eg, gI, eh, aq, I, ei, gJ, bv, ej, ek int32
	var el, ar, gK, em, en, bw, eo, gL, ep, as, J, eq, gM, bx, er, es int32
	var et, at, gN, eu, ev, by, ew, gO, ex, au, K, ey, gP, bz, ez, eA int32
	var eB, av, gQ, eC, bA, eD, gR, eE, eF, bB, eG, bC, eH, eI, gS, eJ int32
	var h, n, bD, w, eK, eL, eM, eN, bE, eO, eP, eQ, bF, eR, eS, eT int32
	var eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, aw, ax, bG, ay int32
	var e6, e7, gT, bH, e8, e9, L, az, aA, bI, fa, bJ, fb, fc, fd, fe int32
	var ff, x, aB, fg, f, gU, fh, gV, fi, gW, fj, gX, fk, gY, fl, gZ int32
	var fm, g0, fn, g1, g2, fo, fp, fq, fr, bK, fs, g3, ft, aC, N, fu int32
	var g4, bL, fv, fw, fx, aD, g5, fy, fz, bM, fA, g6, fB, aE, O, fC int32
	var g7, bN, fD, fE, fF, aF, g8, fG, fH, bO, fI, g9, fJ, aG, P, fK int32
	var ha, bP, fL, fM, fN, aH, hb, fO, bQ, fP, hc, fQ, fR, bR, fS, bS int32
	var fT, Q, fU, bT int32
	var y int64
	_, _, _, _, _, _, _, _, _, _, _, _ = ga, gd, gg, gw, gz, gC, gJ, gM, gP, g4, g7, ha
	fV = m.G0
	b = fV - 96
	m.G0 = b
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	if l1 == 3 {
		goto y
	}
	fY = Fn28022(m, l0)
	a = m.M
	aZ = Fn28010(m, l0, 58, fY+1)
	a = m.M
	if aZ == 0 {
		goto z
	}
	W = aZ + 1
k:
	A = W + 1
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(W))))
	ce = a0 & 255
	if ce == 32 {
		W = A
		goto k
	}
	if 4294967290 < uint32(a0-14) {
		W = A
		goto k
	}
	cf = 1
	switch ce - 43 {
	case 0:
		cg = cf
		goto l
	default:
	case 2:
		goto A
	}
	ch = A - 1
	ci = a0
	cj = cf
B:
	ck = 0
	cl = ci - 48
	if uint32(cl) <= 9 {
		goto C
	}
	a2 = ck
D:
	if cj != 0 {
		goto E
	}
	cr = a2
F:
	a3 = aZ - l0
	a4 = cr
G:
	cs = 47
	if uint32(cs) <= uint32(a3) {
		goto H
	}
	X = a3
I:
	if X != 0 {
		goto J
	}
K:
	f2 = 0
	*(*uint8)(unsafe.Add(a, uint32(X+b))) = uint8(f2)
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if f3 == 91 {
		goto L
	}
	gF = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(gF)
	ec = 65535
	ed = a4 & ec
	ee = 8
	gG = (ed<<(uint(ee)%32) | int32(uint32(ed)>>(uint(ee)%32))) & ec
	*(*uint16)(unsafe.Add(a, uint32(b)+50)) = uint16(gG)
	e = b + 48 | 4
	gH = m.G0
	j = gH - 16
	switch int32(0) {
	case 0:
		goto M
	case 1:
		goto N
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = 5
c:
	Q = 16
m:
	if l2 == 0 {
		goto n
	}
	if l3 == 0 {
		goto n
	}
	fU = *(*int32)(unsafe.Add(a, uint32(l3)))
	if uint32(Q) < uint32(fU) {
		goto O
	}
	bT = fU
P:
	if bT != 0 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(l3))) = Q
n:
	m.G0 = b + 96
	return
y:
	bU = 3
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(bU)
	k = b + 48 | 2
	aI = 107
	if (k^l0)&bU != 0 {
		goto S
	}
	if l0&3 == 0 {
		goto T
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(bV)
	if bV == 0 {
		goto U
	}
	bW = 1
	aJ = k + bW
	bX = 106
	aK = l0 + bW
	if aK&3 == 0 {
		goto V
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(bY)
	if bY == 0 {
		q = bX
		t = aJ
		goto d
	}
	bZ = 2
	aL = k + bZ
	b0 = 105
	aM = l0 + bZ
	if aM&3 == 0 {
		goto W
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(b1)
	if b1 == 0 {
		q = b0
		t = aL
		goto d
	}
	aN = 3
	aO = k + aN
	b2 = 104
	aP = l0 + aN
	if aP&aN == 0 {
		goto X
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(b3)
	if b3 == 0 {
		q = b2
		t = aO
		goto d
	}
	b4 = 4
	o = 103
	p = k + b4
	s = l0 + b4
	z = 1
f:
	if z == 0 {
		aY = p
		goto o
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if fW == 0 {
		goto Y
	}
	if uint32(o) < 4 {
		T = o
		U = p
		aU = s
		goto p
	}
	aQ = o
	R = p
	S = s
Z:
	aR = *(*int32)(unsafe.Add(a, uint32(S)))
	b5 = -2139062144
	if (16843008-aR|aR)&b5 != b5 {
		b8 = aQ
		b9 = R
		ca = S
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aR
	aS = 4
	b6 = R + aS
	b7 = S + aS
	aT = aQ - aS
	if 3 < uint32(aT) {
		aQ = aT
		R = b6
		S = b7
		goto Z
	}
	T = aT
	U = b6
	aU = b7
p:
	if T == 0 {
		aY = U
		goto o
	}
	b8 = T
	b9 = U
	ca = aU
aa:
	aV = b8
	V = b9
	aW = ca
ab:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(cb)
	if cb == 0 {
		goto ac
	}
	aX = 1
	cc = V + aX
	cd = aV - aX
	if cd != 0 {
		aV = cd
		V = cc
		aW = aW + aX
		goto ab
	}
	aY = cc
o:
	q = 0
	t = aY
d:
	if q != 0 {
		goto ad
	}
ae:
	fX = Fn28022(m, k)
	a = m.M
	Q = fX + 3
	goto m
S:
	T = aI
	U = k
	aU = l0
	goto p
T:
	o = aI
	p = k
	s = l0
	z = 1
	goto f
U:
	q = aI
	t = k
	goto d
V:
	o = bX
	p = aJ
	s = aK
	z = 1
	goto f
W:
	o = b0
	p = aL
	s = aM
	z = 1
	goto f
X:
	o = b2
	p = aO
	s = aP
	z = 1
	goto f
Y:
	q = o
	t = p
	goto d
ac:
	q = aV
	t = V
	goto d
ad:
	base.MemoryFill(m, t, int32(0), q)
	goto ae
z:
	fZ = Fn28022(m, l0)
	a = m.M
	a3 = fZ
	a4 = 0
	goto G
l:
	f0 = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	ch = A
	ci = f0
	cj = cg
	goto B
A:
	cg = 0
	goto l
C:
	a1 = ch + 1
	cm = cl
	cn = ck
af:
	co = 10
	cp = cn*co - cm
	f1 = int32(*(*int8)(unsafe.Add(a, uint32(a1))))
	cq = f1 - 48
	if uint32(cq) < uint32(co) {
		a1 = a1 + 1
		cm = cq
		cn = cp
		goto af
	}
	a2 = cp
	goto D
E:
	cr = 0 - a2
	goto F
H:
	X = cs
	goto I
J:
	base.MemoryCopy(m, b, l0, X)
	goto K
L:
	f4 = Fn28022(m, b)
	a = m.M
	f5 = 0
	*(*uint8)(unsafe.Add(a, uint32(f4+b-1))) = uint8(f5)
	f6 = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(f6)
	ct = 65535
	cu = a4 & ct
	cv = 8
	f7 = (cu<<(uint(cv)%32) | int32(uint32(cu)>>(uint(cv)%32))) & ct
	*(*uint16)(unsafe.Add(a, uint32(b)+50)) = uint16(f7)
	cw = 1
	r = b | cw
	c = b + 48 | 8
	f8 = m.G0
	i = f8 - 16
	switch cw {
	case 0:
		goto ag
	case 1:
		goto ah
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = 5
e:
	Q = 32
	goto m
a:
	goto e
ah:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if c0 == 58 {
		goto ai
	}
	c1 = r
aj:
	g = 0
	l = c1
	be = c0
	u = -1
ak:
	c2 = 0
	if base.B2i32(be&255 == 58)&base.B2i32(u < c2) == c2 {
		goto al
	}
	bg = 1
	c9 = 0
	*(*uint16)(unsafe.Add(a, uint32(i|g&7<<(uint(bg)%32)))) = uint16(c9)
	da = l + bg
	db = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if db == c9 {
		goto am
	}
	if g != 7 {
		dG = db
		dH = da
		dI = g
		goto q
	}
an:
	goto e
ag:
	cx = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	a5 = cx - 48
	if 9 < uint32(a5) {
		goto a
	}
	cy = int32(*(*int8)(unsafe.Add(a, uint32(r)+1)))
	if 9 < uint32(cy-48) {
		goto ao
	}
	if cx == 48 {
		goto a
	}
	f9 = int32(*(*int8)(unsafe.Add(a, uint32(r)+2)))
	cz = 48
	Y = f9 - cz
	B = 10
	cA = a5*B + cy - cz
	ga = base.B2i32(uint32(Y) < uint32(B))
	if uint32(Y) < uint32(B) {
		goto ap
	}
	a6 = cA
aq:
	if 255 < uint32(a6) {
		goto a
	}
	if uint32(Y) < uint32(B) {
		goto ar
	}
	cB = 2
as:
	cC = a6
	cD = cB
at:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cC)
	Z = r + cD
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if gb != 46 {
		goto a
	}
	cE = Z + 1
	cF = int32(*(*int8)(unsafe.Add(a, uint32(cE))))
	a7 = cF - 48
	if 9 < uint32(a7) {
		goto a
	}
	cG = int32(*(*int8)(unsafe.Add(a, uint32(Z)+2)))
	if 9 < uint32(cG-48) {
		goto au
	}
	if cF == 48 {
		goto a
	}
	gc = int32(*(*int8)(unsafe.Add(a, uint32(Z)+3)))
	cH = 48
	aa = gc - cH
	C = 10
	cI = a7*C + cG - cH
	gd = base.B2i32(uint32(aa) < uint32(C))
	if uint32(aa) < uint32(C) {
		goto av
	}
	a8 = cI
aw:
	if 255 < uint32(a8) {
		goto a
	}
	if uint32(aa) < uint32(C) {
		goto ax
	}
	cJ = 2
ay:
	cK = a8
	cL = cJ
az:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(cK)
	ab = cL + cE
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if ge != 46 {
		goto a
	}
	cM = ab + 1
	cN = int32(*(*int8)(unsafe.Add(a, uint32(cM))))
	a9 = cN - 48
	if 9 < uint32(a9) {
		goto a
	}
	cO = int32(*(*int8)(unsafe.Add(a, uint32(ab)+2)))
	if 9 < uint32(cO-48) {
		goto aA
	}
	if cN == 48 {
		goto a
	}
	gf = int32(*(*int8)(unsafe.Add(a, uint32(ab)+3)))
	cP = 48
	ac = gf - cP
	D = 10
	cQ = a9*D + cO - cP
	gg = base.B2i32(uint32(ac) < uint32(D))
	if uint32(ac) < uint32(D) {
		goto aB
	}
	ba = cQ
aC:
	if 255 < uint32(ba) {
		goto a
	}
	if uint32(ac) < uint32(D) {
		goto aD
	}
	cR = 2
aE:
	cS = ba
	cT = cR
aF:
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(cS)
	ad = cT + cM
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if gh != 46 {
		goto a
	}
	cU = int32(*(*int8)(unsafe.Add(a, uint32(ad+1))))
	bb = cU - 48
	if 9 < uint32(bb) {
		goto a
	}
	cV = int32(*(*int8)(unsafe.Add(a, uint32(ad)+2)))
	if uint32(cV-48) <= 9 {
		goto aG
	}
	cZ = bb
aH:
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(cZ)
	goto e
ao:
	cC = a5
	cD = 1
	goto at
ap:
	a6 = Y + cA*B
	goto aq
ar:
	cB = 3
	goto as
au:
	cK = a7
	cL = 1
	goto az
av:
	a8 = aa + cI*C
	goto aw
ax:
	cJ = 3
	goto ay
aA:
	cS = a9
	cT = 1
	goto aF
aB:
	ba = ac + cQ*D
	goto aC
aD:
	cR = 3
	goto aE
aG:
	if cU == 48 {
		goto a
	}
	gi = int32(*(*int8)(unsafe.Add(a, uint32(ad)+3)))
	cW = 48
	cX = gi - cW
	bc = 10
	cY = bb*bc + cV - cW
	if uint32(cX) < uint32(bc) {
		goto aI
	}
	bd = cY
aJ:
	if 255 < uint32(bd) {
		goto a
	}
	cZ = bd
	goto aH
aI:
	bd = cX + cY*bc
	goto aJ
ai:
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if gj != 58 {
		goto e
	}
	c1 = r + 1
	goto aj
aK:
	dJ = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	bl = dJ - 48
	if 9 < uint32(bl) {
		goto a
	}
	dK = int32(*(*int8)(unsafe.Add(a, uint32(v)+1)))
	if 9 < uint32(dK-48) {
		goto aL
	}
	if dJ == 48 {
		goto a
	}
	gv = int32(*(*int8)(unsafe.Add(a, uint32(v)+2)))
	dL = 48
	ak = gv - dL
	F = 10
	dM = bl*F + dK - dL
	gw = base.B2i32(uint32(ak) < uint32(F))
	if uint32(ak) < uint32(F) {
		goto aM
	}
	bm = dM
aN:
	if 255 < uint32(bm) {
		goto a
	}
	if uint32(ak) < uint32(F) {
		goto aO
	}
	dN = 2
aP:
	dO = bm
	dP = dN
aQ:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(dO)
	al = v + dP
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if gx != 46 {
		goto a
	}
	dQ = al + 1
	dR = int32(*(*int8)(unsafe.Add(a, uint32(dQ))))
	bn = dR - 48
	if 9 < uint32(bn) {
		goto a
	}
	dS = int32(*(*int8)(unsafe.Add(a, uint32(al)+2)))
	if 9 < uint32(dS-48) {
		goto aR
	}
	if dR == 48 {
		goto a
	}
	gy = int32(*(*int8)(unsafe.Add(a, uint32(al)+3)))
	dT = 48
	am = gy - dT
	G = 10
	dU = bn*G + dS - dT
	gz = base.B2i32(uint32(am) < uint32(G))
	if uint32(am) < uint32(G) {
		goto aS
	}
	bo = dU
aT:
	if 255 < uint32(bo) {
		goto a
	}
	if uint32(am) < uint32(G) {
		goto aU
	}
	dV = 2
aV:
	dW = bo
	dX = dV
aW:
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(dW)
	an = dX + dQ
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if gA != 46 {
		goto a
	}
	dY = an + 1
	dZ = int32(*(*int8)(unsafe.Add(a, uint32(dY))))
	bp = dZ - 48
	if 9 < uint32(bp) {
		goto a
	}
	d0 = int32(*(*int8)(unsafe.Add(a, uint32(an)+2)))
	if 9 < uint32(d0-48) {
		goto aX
	}
	if dZ == 48 {
		goto a
	}
	gB = int32(*(*int8)(unsafe.Add(a, uint32(an)+3)))
	d1 = 48
	ao = gB - d1
	H = 10
	d2 = bp*H + d0 - d1
	gC = base.B2i32(uint32(ao) < uint32(H))
	if uint32(ao) < uint32(H) {
		goto aY
	}
	bq = d2
aZ:
	if 255 < uint32(bq) {
		goto a
	}
	if uint32(ao) < uint32(H) {
		goto a0
	}
	d3 = 2
a1:
	d4 = bq
	d5 = d3
a2:
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(d4)
	ap = d5 + dY
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if gD != 46 {
		goto a
	}
	d6 = int32(*(*int8)(unsafe.Add(a, uint32(ap+1))))
	br = d6 - 48
	if 9 < uint32(br) {
		goto a
	}
	d7 = int32(*(*int8)(unsafe.Add(a, uint32(ap)+2)))
	if uint32(d7-48) <= 9 {
		goto a3
	}
	eb = br
a4:
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(eb)
	goto a
q:
	g = g + 1
	l = dH
	be = dG
	u = dI
	goto ak
a5:
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+1)))
	dG = gu
	dH = bh + 1
	dI = u
	goto q
g:
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	d = 8
	gl = dy<<(uint(d)%32) | int32(uint32(dy)>>(uint(d)%32))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(gl)
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	gm = dz<<(uint(d)%32) | int32(uint32(dz)>>(uint(d)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(gm)
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	gn = dA<<(uint(d)%32) | int32(uint32(dA)>>(uint(d)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(gn)
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	gp = dB<<(uint(d)%32) | int32(uint32(dB)>>(uint(d)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(gp)
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(i)+8)))
	gq = dC<<(uint(d)%32) | int32(uint32(dC)>>(uint(d)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(gq)
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(i)+10)))
	gr = dD<<(uint(d)%32) | int32(uint32(dD)>>(uint(d)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(gr)
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(i)+12)))
	gs = dE<<(uint(d)%32) | int32(uint32(dE)>>(uint(d)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(gs)
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(i)+14)))
	gt = dF<<(uint(d)%32) | int32(uint32(dF)>>(uint(d)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(gt)
	if aj == 0 {
		goto aK
	}
	goto e
r:
	ds = 1
	bk = i + bj<<(uint(ds)%32)
	dt = (E-bj)<<(uint(ds)%32) + 2
	if dt != 0 {
		goto a6
	}
a7:
	if 6 < E {
		v = ah
		aj = ai
		goto g
	}
	du = 1
	dv = 7 - E
	if dv <= du {
		goto a8
	}
	dw = dv
a9:
	dx = dw << 1
	if dx == 0 {
		v = ah
		aj = ai
		goto g
	}
	base.MemoryFill(m, bk, int32(0), dx)
	v = ah
	aj = ai
	goto g
h:
	*(*uint16)(unsafe.Add(a, uint32(i|g&7<<1))) = uint16(ae)
	bh = l + af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if ag == 0 {
		goto ba
	}
	if g == 7 {
		goto a
	}
	if ag == 58 {
		goto a5
	}
	if ag != 46 {
		goto a
	}
	if base.B2i32(u < 0)&base.B2i32(uint32(g) <= 5) != 0 {
		goto a
	}
	do = 1
	dp = g + do
	gk = 0
	*(*uint16)(unsafe.Add(a, uint32(i|dp&7<<(uint(do)%32)))) = uint16(gk)
	bi = dp
s:
	dq = 0
	dr = base.B2i32(ag == dq)
	if u < dq {
		v = l
		aj = dr
		goto g
	}
	E = bi
	ah = l
	ai = dr
	bj = u
	goto r
t:
	dd = 4
	de = dc + bf<<(uint(dd)%32)
	df = int32(*(*int8)(unsafe.Add(a, uint32(l)+2)))
	dg = df - 48
	if 10 <= uint32(dg) {
		goto bb
	}
	di = dg
bc:
	dj = de<<(uint(dd)%32) + di
	dk = int32(*(*int8)(unsafe.Add(a, uint32(l)+3)))
	dl = dk - 48
	if 10 <= uint32(dl) {
		goto bd
	}
	dn = dl
be:
	ae = dj<<4 + dn
	af = 4
	goto h
bf:
	dc = c8 - 87
	goto t
al:
	c3 = base.I32_extend8_s(be)
	c4 = c3 - 48
	if 10 <= uint32(c4) {
		goto bg
	}
	bf = c4
bh:
	c6 = int32(*(*int8)(unsafe.Add(a, uint32(l)+1)))
	c7 = c6 - 48
	if uint32(c7) < 10 {
		dc = c7
		goto t
	}
	c8 = c6 | 32
	if uint32(c8-97) <= 5 {
		goto bf
	}
	ae = bf
	af = 1
	goto h
bg:
	c5 = c3 | 32
	if 5 < uint32(c5-97) {
		goto an
	}
	bf = c5 - 87
	goto bh
am:
	E = g
	ah = da
	ai = bg
	bj = g
	goto r
bi:
	ae = dj
	af = 3
	goto h
bj:
	ae = de
	af = 2
	goto h
bb:
	dh = df | 32
	if 5 < uint32(dh-97) {
		goto bj
	}
	di = dh - 87
	goto bc
bd:
	dm = dk | 32
	if 5 < uint32(dm-97) {
		goto bi
	}
	dn = dm - 87
	goto be
ba:
	if 0 <= u {
		bi = g
		goto s
	}
	if g == 7 {
		bi = g
		goto s
	}
	goto e
a6:
	base.MemoryCopy(m, bk-E<<1+14, bk, dt)
	goto a7
a8:
	dw = du
	goto a9
aL:
	dO = bl
	dP = 1
	goto aQ
aM:
	bm = ak + dM*F
	goto aN
aO:
	dN = 3
	goto aP
aR:
	dW = bn
	dX = 1
	goto aW
aS:
	bo = am + dU*G
	goto aT
aU:
	dV = 3
	goto aV
aX:
	d4 = bp
	d5 = 1
	goto a2
aY:
	bq = ao + d2*H
	goto aZ
a0:
	d3 = 3
	goto a1
a3:
	if d6 == 48 {
		goto a
	}
	gE = int32(*(*int8)(unsafe.Add(a, uint32(ap)+3)))
	d8 = 48
	d9 = gE - d8
	bs = 10
	ea = br*bs + d7 - d8
	if uint32(d9) < uint32(bs) {
		goto bk
	}
	bt = ea
bl:
	if 255 < uint32(bt) {
		goto a
	}
	eb = bt
	goto a4
bk:
	bt = d9 + ea*bs
	goto bl
b:
	goto c
N:
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if eI == 58 {
		goto bm
	}
	eJ = b
bn:
	h = 0
	n = eJ
	bD = eI
	w = -1
bo:
	eK = 0
	if base.B2i32(bD&255 == 58)&base.B2i32(w < eK) == eK {
		goto bp
	}
	bF = 1
	eR = 0
	*(*uint16)(unsafe.Add(a, uint32(j|h&7<<(uint(bF)%32)))) = uint16(eR)
	eS = n + bF
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if eT == eR {
		goto bq
	}
	if h != 7 {
		fo = eT
		fp = eS
		fq = h
		goto u
	}
br:
	goto c
M:
	ef = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	bu = ef - 48
	if 9 < uint32(bu) {
		goto b
	}
	eg = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	if 9 < uint32(eg-48) {
		goto bs
	}
	if ef == 48 {
		goto b
	}
	gI = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	eh = 48
	aq = gI - eh
	I = 10
	ei = bu*I + eg - eh
	gJ = base.B2i32(uint32(aq) < uint32(I))
	if uint32(aq) < uint32(I) {
		goto bt
	}
	bv = ei
bu:
	if 255 < uint32(bv) {
		goto b
	}
	if uint32(aq) < uint32(I) {
		goto bv
	}
	ej = 2
bw:
	ek = bv
	el = ej
bx:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(ek)
	ar = b + el
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if gK != 46 {
		goto b
	}
	em = ar + 1
	en = int32(*(*int8)(unsafe.Add(a, uint32(em))))
	bw = en - 48
	if 9 < uint32(bw) {
		goto b
	}
	eo = int32(*(*int8)(unsafe.Add(a, uint32(ar)+2)))
	if 9 < uint32(eo-48) {
		goto by
	}
	if en == 48 {
		goto b
	}
	gL = int32(*(*int8)(unsafe.Add(a, uint32(ar)+3)))
	ep = 48
	as = gL - ep
	J = 10
	eq = bw*J + eo - ep
	gM = base.B2i32(uint32(as) < uint32(J))
	if uint32(as) < uint32(J) {
		goto bz
	}
	bx = eq
bA:
	if 255 < uint32(bx) {
		goto b
	}
	if uint32(as) < uint32(J) {
		goto bB
	}
	er = 2
bC:
	es = bx
	et = er
bD:
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(es)
	at = et + em
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if gN != 46 {
		goto b
	}
	eu = at + 1
	ev = int32(*(*int8)(unsafe.Add(a, uint32(eu))))
	by = ev - 48
	if 9 < uint32(by) {
		goto b
	}
	ew = int32(*(*int8)(unsafe.Add(a, uint32(at)+2)))
	if 9 < uint32(ew-48) {
		goto bE
	}
	if ev == 48 {
		goto b
	}
	gO = int32(*(*int8)(unsafe.Add(a, uint32(at)+3)))
	ex = 48
	au = gO - ex
	K = 10
	ey = by*K + ew - ex
	gP = base.B2i32(uint32(au) < uint32(K))
	if uint32(au) < uint32(K) {
		goto bF
	}
	bz = ey
bG:
	if 255 < uint32(bz) {
		goto b
	}
	if uint32(au) < uint32(K) {
		goto bH
	}
	ez = 2
bI:
	eA = bz
	eB = ez
bJ:
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(eA)
	av = eB + eu
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if gQ != 46 {
		goto b
	}
	eC = int32(*(*int8)(unsafe.Add(a, uint32(av+1))))
	bA = eC - 48
	if 9 < uint32(bA) {
		goto b
	}
	eD = int32(*(*int8)(unsafe.Add(a, uint32(av)+2)))
	if uint32(eD-48) <= 9 {
		goto bK
	}
	eH = bA
bL:
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(eH)
	goto c
bs:
	ek = bu
	el = 1
	goto bx
bt:
	bv = aq + ei*I
	goto bu
bv:
	ej = 3
	goto bw
by:
	es = bw
	et = 1
	goto bD
bz:
	bx = as + eq*J
	goto bA
bB:
	er = 3
	goto bC
bE:
	eA = by
	eB = 1
	goto bJ
bF:
	bz = au + ey*K
	goto bG
bH:
	ez = 3
	goto bI
bK:
	if eC == 48 {
		goto b
	}
	gR = int32(*(*int8)(unsafe.Add(a, uint32(av)+3)))
	eE = 48
	eF = gR - eE
	bB = 10
	eG = bA*bB + eD - eE
	if uint32(eF) < uint32(bB) {
		goto bM
	}
	bC = eG
bN:
	if 255 < uint32(bC) {
		goto b
	}
	eH = bC
	goto bL
bM:
	bC = eF + eG*bB
	goto bN
bm:
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if gS != 58 {
		goto c
	}
	eJ = b + 1
	goto bn
bO:
	fr = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	bK = fr - 48
	if 9 < uint32(bK) {
		goto b
	}
	fs = int32(*(*int8)(unsafe.Add(a, uint32(x)+1)))
	if 9 < uint32(fs-48) {
		goto bP
	}
	if fr == 48 {
		goto b
	}
	g3 = int32(*(*int8)(unsafe.Add(a, uint32(x)+2)))
	ft = 48
	aC = g3 - ft
	N = 10
	fu = bK*N + fs - ft
	g4 = base.B2i32(uint32(aC) < uint32(N))
	if uint32(aC) < uint32(N) {
		goto bQ
	}
	bL = fu
bR:
	if 255 < uint32(bL) {
		goto b
	}
	if uint32(aC) < uint32(N) {
		goto bS
	}
	fv = 2
bT:
	fw = bL
	fx = fv
bU:
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(fw)
	aD = x + fx
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if g5 != 46 {
		goto b
	}
	fy = aD + 1
	fz = int32(*(*int8)(unsafe.Add(a, uint32(fy))))
	bM = fz - 48
	if 9 < uint32(bM) {
		goto b
	}
	fA = int32(*(*int8)(unsafe.Add(a, uint32(aD)+2)))
	if 9 < uint32(fA-48) {
		goto bV
	}
	if fz == 48 {
		goto b
	}
	g6 = int32(*(*int8)(unsafe.Add(a, uint32(aD)+3)))
	fB = 48
	aE = g6 - fB
	O = 10
	fC = bM*O + fA - fB
	g7 = base.B2i32(uint32(aE) < uint32(O))
	if uint32(aE) < uint32(O) {
		goto bW
	}
	bN = fC
bX:
	if 255 < uint32(bN) {
		goto b
	}
	if uint32(aE) < uint32(O) {
		goto bY
	}
	fD = 2
bZ:
	fE = bN
	fF = fD
b0:
	*(*uint8)(unsafe.Add(a, uint32(e)+13)) = uint8(fE)
	aF = fF + fy
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if g8 != 46 {
		goto b
	}
	fG = aF + 1
	fH = int32(*(*int8)(unsafe.Add(a, uint32(fG))))
	bO = fH - 48
	if 9 < uint32(bO) {
		goto b
	}
	fI = int32(*(*int8)(unsafe.Add(a, uint32(aF)+2)))
	if 9 < uint32(fI-48) {
		goto b1
	}
	if fH == 48 {
		goto b
	}
	g9 = int32(*(*int8)(unsafe.Add(a, uint32(aF)+3)))
	fJ = 48
	aG = g9 - fJ
	P = 10
	fK = bO*P + fI - fJ
	ha = base.B2i32(uint32(aG) < uint32(P))
	if uint32(aG) < uint32(P) {
		goto b2
	}
	bP = fK
b3:
	if 255 < uint32(bP) {
		goto b
	}
	if uint32(aG) < uint32(P) {
		goto b4
	}
	fL = 2
b5:
	fM = bP
	fN = fL
b6:
	*(*uint8)(unsafe.Add(a, uint32(e)+14)) = uint8(fM)
	aH = fN + fG
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if hb != 46 {
		goto b
	}
	fO = int32(*(*int8)(unsafe.Add(a, uint32(aH+1))))
	bQ = fO - 48
	if 9 < uint32(bQ) {
		goto b
	}
	fP = int32(*(*int8)(unsafe.Add(a, uint32(aH)+2)))
	if uint32(fP-48) <= 9 {
		goto b7
	}
	fT = bQ
b8:
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(fT)
	goto b
u:
	h = h + 1
	n = fp
	bD = fo
	w = fq
	goto bo
b9:
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+1)))
	fo = g2
	fp = bG + 1
	fq = w
	goto u
i:
	fg = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	f = 8
	gU = fg<<(uint(f)%32) | int32(uint32(fg)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(gU)
	fh = int32(*(*uint16)(unsafe.Add(a, uint32(j)+2)))
	gV = fh<<(uint(f)%32) | int32(uint32(fh)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(gV)
	fi = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	gW = fi<<(uint(f)%32) | int32(uint32(fi)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(gW)
	fj = int32(*(*uint16)(unsafe.Add(a, uint32(j)+6)))
	gX = fj<<(uint(f)%32) | int32(uint32(fj)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(gX)
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(j)+8)))
	gY = fk<<(uint(f)%32) | int32(uint32(fk)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(gY)
	fl = int32(*(*uint16)(unsafe.Add(a, uint32(j)+10)))
	gZ = fl<<(uint(f)%32) | int32(uint32(fl)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(e)+10)) = uint16(gZ)
	fm = int32(*(*uint16)(unsafe.Add(a, uint32(j)+12)))
	g0 = fm<<(uint(f)%32) | int32(uint32(fm)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(g0)
	fn = int32(*(*uint16)(unsafe.Add(a, uint32(j)+14)))
	g1 = fn<<(uint(f)%32) | int32(uint32(fn)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(g1)
	if aB == 0 {
		goto bO
	}
	goto c
v:
	fa = 1
	bJ = j + bI<<(uint(fa)%32)
	fb = (L-bI)<<(uint(fa)%32) + 2
	if fb != 0 {
		goto ca
	}
cb:
	if 6 < L {
		x = az
		aB = aA
		goto i
	}
	fc = 1
	fd = 7 - L
	if fd <= fc {
		goto cc
	}
	fe = fd
cd:
	ff = fe << 1
	if ff == 0 {
		x = az
		aB = aA
		goto i
	}
	base.MemoryFill(m, bJ, int32(0), ff)
	x = az
	aB = aA
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(j|h&7<<1))) = uint16(aw)
	bG = n + ax
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if ay == 0 {
		goto ce
	}
	if h == 7 {
		goto b
	}
	if ay == 58 {
		goto b9
	}
	if ay != 46 {
		goto b
	}
	if base.B2i32(w < 0)&base.B2i32(uint32(h) <= 5) != 0 {
		goto b
	}
	e6 = 1
	e7 = h + e6
	gT = 0
	*(*uint16)(unsafe.Add(a, uint32(j|e7&7<<(uint(e6)%32)))) = uint16(gT)
	bH = e7
w:
	e8 = 0
	e9 = base.B2i32(ay == e8)
	if w < e8 {
		x = n
		aB = e9
		goto i
	}
	L = bH
	az = n
	aA = e9
	bI = w
	goto v
x:
	eV = 4
	eW = eU + bE<<(uint(eV)%32)
	eX = int32(*(*int8)(unsafe.Add(a, uint32(n)+2)))
	eY = eX - 48
	if 10 <= uint32(eY) {
		goto cf
	}
	e0 = eY
cg:
	e1 = eW<<(uint(eV)%32) + e0
	e2 = int32(*(*int8)(unsafe.Add(a, uint32(n)+3)))
	e3 = e2 - 48
	if 10 <= uint32(e3) {
		goto ch
	}
	e5 = e3
ci:
	aw = e1<<4 + e5
	ax = 4
	goto j
cj:
	eU = eQ - 87
	goto x
bp:
	eL = base.I32_extend8_s(bD)
	eM = eL - 48
	if 10 <= uint32(eM) {
		goto ck
	}
	bE = eM
cl:
	eO = int32(*(*int8)(unsafe.Add(a, uint32(n)+1)))
	eP = eO - 48
	if uint32(eP) < 10 {
		eU = eP
		goto x
	}
	eQ = eO | 32
	if uint32(eQ-97) <= 5 {
		goto cj
	}
	aw = bE
	ax = 1
	goto j
ck:
	eN = eL | 32
	if 5 < uint32(eN-97) {
		goto br
	}
	bE = eN - 87
	goto cl
bq:
	L = h
	az = eS
	aA = bF
	bI = h
	goto v
cm:
	aw = e1
	ax = 3
	goto j
cn:
	aw = eW
	ax = 2
	goto j
cf:
	eZ = eX | 32
	if 5 < uint32(eZ-97) {
		goto cn
	}
	e0 = eZ - 87
	goto cg
ch:
	e4 = e2 | 32
	if 5 < uint32(e4-97) {
		goto cm
	}
	e5 = e4 - 87
	goto ci
ce:
	if 0 <= w {
		bH = h
		goto w
	}
	if h == 7 {
		bH = h
		goto w
	}
	goto c
ca:
	base.MemoryCopy(m, bJ-L<<1+14, bJ, fb)
	goto cb
cc:
	fe = fc
	goto cd
bP:
	fw = bK
	fx = 1
	goto bU
bQ:
	bL = aC + fu*N
	goto bR
bS:
	fv = 3
	goto bT
bV:
	fE = bM
	fF = 1
	goto b0
bW:
	bN = aE + fC*O
	goto bX
bY:
	fD = 3
	goto bZ
b1:
	fM = bO
	fN = 1
	goto b6
b2:
	bP = aG + fK*P
	goto b3
b4:
	fL = 3
	goto b5
b7:
	if fO == 48 {
		goto b
	}
	hc = int32(*(*int8)(unsafe.Add(a, uint32(aH)+3)))
	fQ = 48
	fR = hc - fQ
	bR = 10
	fS = bQ*bR + fP - fQ
	if uint32(fR) < uint32(bR) {
		goto co
	}
	bS = fS
cp:
	if 255 < uint32(bS) {
		goto b
	}
	fT = bS
	goto b8
co:
	bS = fR + fS*bR
	goto cp
O:
	bT = Q
	goto P
Q:
	base.MemoryCopy(m, l2, b+48, bT)
	goto R
}
func Fn12573(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, c, i, j, e, d, f, k, l, t, u, b, n, o, p, q int32
	var v, w, g, r, x, y, z, A, B, h int32
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = s
f:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	j = 0
	if l0 == j {
		goto g
	}
	e = 1
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32((d-48)&255) < 10 {
		b = e
		goto a
	}
	if uint32((d&223-65)&255) < 26 {
		b = e
		goto a
	}
	if uint32(d-45) < 2 {
		b = e
		goto a
	}
	if d == 95 {
		b = e
		goto a
	}
	if d == 126 {
		b = e
		goto a
	}
	f = base.I32_extend8_s(d)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if k&1 != 0 {
		goto h
	}
	if k&4 == 0 {
		goto i
	}
	if f < 33 {
		b = 1
		goto a
	}
	if f == 33 {
		b = 0
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[84]))))
	b = u
a:
	if b&255 != 0 {
		goto b
	}
	switch i - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 14, 25, 26, 28, 30, 31, 58, 60:
		goto b
	default:
	case 4:
		goto j
	}
c:
	if l0 == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if q != 0 {
		goto k
	}
l:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = c - g
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if x&2 != 0 {
		goto m
	}
	A = Fn12571(m, g, r)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto e
	}
	h = A
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
	if h != 0 {
		goto d
	}
	return -1
b:
	if i == 37 {
		goto o
	}
	p = 1
p:
	c = c + p
	goto f
g:
	b = j
	goto a
h:
	l = (f - 91) & 255
	if 35 <= uint32(l) {
		b = 0
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[83]))))
	b = t
	goto a
i:
	b = 0
	goto a
j:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((n-48)&255) < 10 {
		goto q
	}
	switch n&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		goto c
	}
q:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32((o-48)&255) < 10 {
		goto b
	}
	switch o&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto b
	default:
		goto c
	}
o:
	p = 3
	goto p
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	return 0
k:
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	m.T0[v].(func(*base.Module, int32))(m, q)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto l
	}
e:
	return 0
m:
	y = Fn12688(m, g, r)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto e
	}
	h = y
	goto n
}
func Fn12910(m *base.Module, l0 int32) {
	a := m.M
	var e, x, y, f, z, g, A, h, c, i, B, j, b, k, l, C int32
	var D, n, E, o, F, G, H, p, I, J, q, K, L, r, N, s int32
	var d, t, O, P, Q, u, R, S, v, T, U, w, V, W, X, Y int32
	if l0 != 0 {
		goto c
	}
d:
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if e != 0 {
		goto e
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if f != 0 {
		goto g
	}
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if g != 0 {
		goto i
	}
j:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if h != 0 {
		goto k
	}
l:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j != 0 {
		goto m
	}
n:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if p != 0 {
		goto o
	}
p:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if q != 0 {
		goto q
	}
r:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if r != 0 {
		goto s
	}
t:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if w == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if V == 0 {
		goto b
	}
	Fn12484(m, w)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	X = *(*int32)(unsafe.Add(a, _consts[5]))
	m.T0[X].(func(*base.Module, int32))(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto d
e:
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	m.T0[x].(func(*base.Module, int32))(m, e)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		goto f
	}
a:
	return
g:
	Fn12895(m, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto h
i:
	Fn12287(m, g, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto j
k:
	c = h
u:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn12895(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if i != 0 {
		c = i
		goto u
	}
	goto l
m:
	b = j
v:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l != 0 {
		goto w
	}
x:
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n != 0 {
		goto y
	}
z:
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if o != 0 {
		goto A
	}
B:
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	m.T0[G].(func(*base.Module, int32))(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if k != 0 {
		b = k
		goto v
	}
	goto n
w:
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	m.T0[C].(func(*base.Module, int32))(m, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto x
y:
	Fn12484(m, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto z
A:
	Fn12893(m, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto B
o:
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	m.T0[I].(func(*base.Module, int32))(m, p)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto p
q:
	K = *(*int32)(unsafe.Add(a, _consts[5]))
	m.T0[K].(func(*base.Module, int32))(m, q)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto r
s:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if 0 < N {
		goto C
	}
	v = r
D:
	T = *(*int32)(unsafe.Add(a, _consts[5]))
	m.T0[T].(func(*base.Module, int32))(m, v)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto t
C:
	s = 0
	d = s
	t = s
E:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	P = *(*int32)(unsafe.Add(a, uint32(O+d)))
	Fn12896(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	u = t + 1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if u < R {
		d = d + 4
		t = u
		goto E
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	v = S
	goto D
}
func Fn12917(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, q, f, r, g, s, h, t, u, v, w, x, i, y, j int32
	var k, z, l, A, B, C, D, b, E, n, F, o, G, H, I, J int32
	var p, K int32
	var c int64
	d = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if e == d {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if w < e {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	i = Fn12687(m, x, 4, l0+80, 16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if i == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = i
b:
	D = *(*int32)(unsafe.Add(a, _consts[85]))
	b = m.T0[D].(func(*base.Module, int32) int32)(m, 56)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	J = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(J)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = p + 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(K+p<<2))) = b
	return b
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+76)) = 68719476736
	q = *(*int32)(unsafe.Add(a, _consts[85]))
	f = m.T0[q].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = f
	if f != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g == 0 {
		goto f
	}
	h = d
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = t + 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12269(m, g, h, u, 18, 0)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		return 0
	}
a:
	return 0
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = s
	goto g
d:
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if k == j {
		goto h
	}
	l = j
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = A + 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12269(m, k, l, B, 18, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return 0
h:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = z
	goto i
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n == 0 {
		goto j
	}
	o = d
k:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = G + 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12269(m, n, o, H, 18, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return 0
j:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = F
	goto k
}
func Fn13168(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, s, t, u, i, v, j, k, l, w, x, f, n, o int32
	var p, q, g, r, y, h, c int32
	d = 1
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch e - 43 {
	case 0, 2:
		goto c
	case 1:
		c = d
		goto a
	default:
	}
	if e != 90 {
		goto d
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	i = 1
	v = u&57344 | i
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(v)
	h = b + i
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	c = 0
a:
	return c
c:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32((j-58)&255) < 246 {
		c = d
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if uint32((k-58)&255) < 246 {
		c = d
		goto a
	}
	l = j*10 + k
	if 551 < uint32(l) {
		goto e
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if w != 58 {
		c = d
		goto a
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	f = l*120 + 2176 | x&-8191
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(f)
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if uint32((n-58)&255) < 246 {
		c = d
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if uint32((o-58)&255) < 246 {
		c = d
		goto a
	}
	p = n*10 + o
	if 587 < uint32(p) {
		goto f
	}
	q = f + p<<1 - 1056
	if e == 45 {
		goto g
	}
	g = q
h:
	r = g&8190 | f&-8191
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(r)
	if 1680 < uint32(base.I32_extend16_s(g<<3)>>4+840) {
		c = 2
		goto a
	}
	y = r | 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(y)
	h = b + 6
	goto b
d:
	if e != 0 {
		c = d
		goto a
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	t = s & 57344
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(t)
	h = b
	goto b
e:
	return 2
f:
	return 2
g:
	g = 0 - q&8190
	goto h
}
func Fn13180(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, o, p, q, h, i, d, e, r, f, E, s, t, u, v int32
	var w, c, x, y, z, j, k, l, A, F, B, n, C, D int32
	b = l1
c:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	o = g - 9
	if int32(1)<<(uint(o)%32)&8388627 != 0 {
		goto d
	}
	p = 0
e:
	if p != 0 {
		goto f
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if q != 0 {
		goto g
	}
	z = b
	j = g
h:
	k = 0
	if j == k {
		n = k
		goto a
	}
	l = z + 1
	A = j
i:
	switch A {
	case 0:
		n = k
		goto a
	default:
	case 9, 10, 13, 32:
		goto j
	}
	if l2 != 0 {
		goto k
	}
	B = -1
l:
	n = B
a:
	return n
m:
	if l2 != 0 {
		goto n
	}
	D = 1
o:
	return D
p:
	if l2 != 0 {
		goto q
	}
	C = 1
r:
	return C
d:
	p = base.B2i32(uint32(o) <= 23)
	goto e
f:
	b = b + 1
	goto c
g:
	h = l0
	i = b
	d = q
	e = g
s:
	switch e {
	case 0:
		goto p
	default:
	case 9, 10, 13, 32:
		goto t
	}
	v = d & 255
	if uint32(v) < uint32(e) {
		goto u
	}
	if v != e {
		goto m
	}
	c = i + 1
b:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if y != 0 {
		h = h + 1
		i = c
		d = y
		e = x
		goto s
	}
	z = c
	j = x
	goto h
t:
	if d&255 == 32 {
		goto v
	}
	if uint32(d&255) <= 31 {
		goto w
	}
	if l2 != 0 {
		goto x
	}
	u = 1
y:
	return u
v:
	r = i
z:
	f = r + 1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	s = E - 9
	if 23 < uint32(s) {
		c = f
		goto b
	}
	if int32(1)<<(uint(s)%32)&8388627 != 0 {
		r = f
		goto z
	}
	c = f
	goto b
w:
	if l2 != 0 {
		goto A
	}
	t = -1
B:
	return t
A:
	t = 1
	goto B
x:
	u = -1
	goto y
u:
	if l2 != 0 {
		goto C
	}
	w = -1
D:
	return w
C:
	w = 1
	goto D
j:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	l = l + 1
	A = F
	goto i
k:
	B = 1
	goto l
q:
	C = -1
	goto r
n:
	D = -1
	goto o
}
func Fn13220(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, c, P, p, x, y, z, Q, A, B, C, R, b, S, T, U int32
	var V, W, X, h, Y, Z, D, aa, E, F, ab, ac, G, ad, i, j int32
	var q, r, H, ae, I, d, k, l, s, t, J, af, K, e, n, o int32
	var u, v, L, ag, N, f, ah, w, O, ai, aj int32
	_ = Y
	if l0 == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if g == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(P-4) < 3 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if x == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)+48))
	if y == 0 {
		goto h
	}
	z = Fn12297(m, y, p)
	a = m.M
	if z != 0 {
		b = z
		goto i
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if Q == 1 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if A == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)+48))
	if B == 0 {
		goto b
	}
	C = Fn12297(m, B, p)
	a = m.M
	if C != 0 {
		b = C
		goto i
	}
b:
	R = Fn12234(m, p)
	a = m.M
	b = R
i:
	if b == 0 {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if G == ad {
		goto m
	}
	w = G
n:
	if int32(1)<<(uint(w)%32)&118 != 0 {
		goto o
	}
	O = 0
p:
	if O != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn13216(m, g, l0, 1602, 9310398, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
a:
	return
l:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	X = m.G0
	h = X - 16
	m.G0 = h
	Y = Fn12233(m, c, 0, S, T, U, V, W, h+12)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.G0 = h + 16
	if D == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if E == 0 {
		goto a
	}
	F = Fn12689(m, E)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(D)+64)) = F
	if F != 0 {
		goto a
	}
	Fn13219(m, g)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		return
	}
c:
	return
q:
	Fn13219(m, g)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	return
m:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i == 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if j == 0 {
		goto j
	}
	if i == j {
		goto r
	}
	if i == 0 {
		goto s
	}
	if j == 0 {
		goto t
	}
	q = i
	r = j
u:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if H != ae {
		goto v
	}
	I = 1
	if H != 0 {
		q = q + I
		r = r + I
		goto u
	}
	d = 1
d:
	if d != 0 {
		goto a
	}
e:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	w = ah
	goto n
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if k == 0 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if l == 0 {
		goto k
	}
	if k == l {
		goto w
	}
	if k == 0 {
		goto x
	}
	if l == 0 {
		goto y
	}
	s = k
	t = l
z:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if J != af {
		goto A
	}
	K = 1
	if J != 0 {
		s = s + K
		t = t + K
		goto z
	}
	e = 1
f:
	if e == 0 {
		goto e
	}
	goto a
r:
	d = 1
	goto d
s:
	d = 0
	goto d
t:
	d = 0
	goto d
v:
	d = 0
	goto d
k:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if n == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if o == 0 {
		goto e
	}
	if n == o {
		goto B
	}
	if n == 0 {
		goto C
	}
	if o == 0 {
		goto D
	}
	u = n
	v = o
E:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if L != ag {
		goto F
	}
	N = 1
	if L != 0 {
		u = u + N
		v = v + N
		goto E
	}
	f = 1
g:
	if f != 0 {
		goto a
	}
	goto e
w:
	e = 1
	goto f
x:
	e = 0
	goto f
y:
	e = 0
	goto f
A:
	e = 0
	goto f
B:
	f = 1
	goto g
C:
	f = 0
	goto g
D:
	f = 0
	goto g
F:
	f = 0
	goto g
o:
	O = base.B2i32(uint32(w) <= 6)
	goto p
}
func Fn13278(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, A, B, b, k, C, l, D, E, n, F, g, o, p, G, H int32
	var e, I, J, K, q, h, r, s, t, L, i, u, v, N, j, w int32
	var x, O, P, Q, R, y, z, c, f, S int32
	d = 0
	A = m.G0
	m.G0 = A - 32
	B = m.G0
	if B < d {
		goto d
	}
	if l0 == 0 {
		c = d
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
		c = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if C != 1 {
		c = d
		goto a
	}
	if l1 == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+120))
	w = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if 0 < w {
		goto f
	}
	if j != 0 {
		goto g
	}
	y = b
h:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(y)+120)) = z
	c = z
a:
	f = c
b:
	S = m.G0
	m.G0 = S + 32
	return f
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if l != 0 {
		goto i
	}
	g = b
	o = k
j:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(g)+124)) = p
	G = Fn12544(m, o, g+120)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	if G < 0 {
		goto k
	}
	q = 23301360
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(h)+120))
	if r == 0 {
		c = q
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)+124))
	t = r + s<<2
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	if L == 0 {
		c = q
		goto a
	}
	i = t + 4
	u = s
l:
	v = u + 1
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if N != 0 {
		i = i + 4
		u = v
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(h)+124)) = v
	f = 23301360
	goto b
i:
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	m.T0[D].(func(*base.Module, int32))(m, l)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		F = *(*int32)(unsafe.Add(a, uint32(n)+4))
		g = n
		o = F
		goto j
	}
c:
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		c = p
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+132))
	J = *(*int32)(unsafe.Add(a, uint32(e)+128))
	Fn12269(m, I, 0, J, 12, e+136)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	f = 0
	goto b
f:
	x = w - 1
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = x
	O = *(*int32)(unsafe.Add(a, uint32(j+x<<2)))
	f = O
	goto b
g:
	P = *(*int32)(unsafe.Add(a, _consts[5]))
	m.T0[P].(func(*base.Module, int32))(m, j)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = R
	goto h
}
func Fn13660(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, q, r, s, e, t, u, v, w, x, y, f, g, z, A, h int32
	var B, C, D, c, E, F, i, G, H, I, J, K, L, j, k int32
	var l, N, d, n, o, p int64
	b = Fn13654(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+2596))
	l = *(*int64)(unsafe.Add(a, uint32(u)+48))
	if l == 0 {
		goto f
	}
	d = l
g:
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	n = *(*int64)(unsafe.Add(a, uint32(b)+696))
	o = n + d
	if uint64(o) < uint64(n) {
		goto h
	}
	p = o
i:
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = p
	x = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	Fn13655(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1896)) = f
	if l1 == f {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(g)+116))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z)+40)))
	if A&8 != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h < 772 {
		goto c
	}
	if h != 65536 {
		goto b
	}
c:
	B = Fn13658(m, l0, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto d
	}
	Fn13655(m, b)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		return 0
	}
a:
	return 0
e:
	Fn15026(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn15027(m, 8978366, 440, 8665853)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = 0
	Fn13998(m, l0, 80, 524308, e, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return 0
f:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(v)+112))
	N = m.T0[w].(func(*base.Module) int64)(m)
	a = m.M
	d = N
	goto g
h:
	p = -1
	goto i
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+1860))
	if 33 <= uint32(c) {
		goto j
	}
	if c != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	J = *(*int32)(unsafe.Add(a, uint32(l0)+1860))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+1896)) = b
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+225)))
	if K&2 != 0 {
		goto m
	}
	k = 1
n:
	return k
b:
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 0
	goto d
j:
	Fn15026(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn15027(m, 8978366, 472, 8665853)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	i = 0
	Fn13998(m, l0, 80, 786691, i, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn13655(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return 0
k:
	base.MemoryCopy(m, b+624, l0+1864, c)
	goto l
m:
	L = *(*int32)(unsafe.Add(a, uint32(b)+784))
	j = 1
	*(*int32)(unsafe.Add(a, uint32(b)+784)) = L | j
	k = j
	goto n
}
func Fn13734(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, v, b, i, w, x, g, y, j, z, A, k, B, l, n, o int32
	var e, p, q, C, D, E, c, r, F, s, G, t, H, f, I, J int32
	var K, L, N, O, P, u, d int32
	h = 0
	v = m.G0
	b = v - 16
	m.G0 = b
	i = 1
	if l2 == -1 {
		d = i
		goto b
	}
	w = Fn16972(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	if w != 0 {
		d = i
		goto b
	}
	g = Fn17101(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	if l2 != 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(j)+116))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z)+40)))
	if A&8 != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k < 772 {
		goto c
	}
	if k == 65536 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+728))
	if B == 0 {
		goto c
	}
	l = h
	n = 736
g:
	o = *(*int32)(unsafe.Add(a, uint32(n+l0)))
	if o != 0 {
		goto h
	}
i:
	d = 0
b:
	m.G0 = b + 16
	return d
d:
	return 0
f:
	d = base.B2i32(l2 == g)
	goto b
c:
	l = 1
	n = 4156
	goto g
h:
	e = h
j:
	if l == 0 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[86])))
	t = *(*int32)(unsafe.Add(a, uint32(G+e<<2)))
	if t == 0 {
		goto a
	}
	f = t
l:
	I = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if I != g {
		goto m
	}
e:
	d = 1
	goto b
a:
	u = e + 1
	if u != o {
		e = u
		goto j
	}
	goto i
n:
	H = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if H == 0 {
		goto a
	}
	f = c
	goto l
k:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+960))
	if q == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(p)+968))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+728))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D+e<<1))))
	c = C
	r = q
o:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(c+8))))
	if F == E {
		goto n
	}
	s = r - 1
	if s != 0 {
		c = c + 60
		r = s
		goto o
	}
	goto a
m:
	J = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if J != 912 {
		goto a
	}
	K = Fn16153(m, g, b+12, b+8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	if K == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if N != 6 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	P = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if O != P {
		goto a
	}
	goto e
	goto e
}
func Fn13890(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, l, n, o, d, p, e, q, r, s, t, u, v, f, w, x int32
	var y, z, A, g, B, C, D, E, F, G, h, H, I, J, K, i int32
	var L, N, O, P, Q, j, R, S, T, U, V, W, X, c, Y, b int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+2608))
	if k == 0 {
		goto i
	}
	if l2 != 128 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if I != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+2284))
	if J == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+2436))
	if K != 0 {
		goto c
	}
	i = Fn13848(m, l0, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	switch i {
	case 0:
		b = i
		goto b
	case 1:
		goto g
	default:
	}
c:
	N = Fn15949(m, l1, 65281, 2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto e
	}
	P = Fn15938(m, l1, 2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto e
	}
	j = 1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+828))
	S = Fn15952(m, l1, l0+764, R, j)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto e
	}
	U = Fn15939(m, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		b = j
		goto b
	}
e:
	Fn15026(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn15027(m, 8976935, 75, 8791792)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	c = 0
	Fn13998(m, l0, 80, 786691, c, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	b = c
b:
	return b
g:
	return 1
i:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l)+116))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+40)))
	if o&8 != 0 {
		goto h
	}
	d = 2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+2020))
	if 771 < p {
		b = d
		goto b
	}
	e = 0
	q = Fn13489(m, l0, 9, e, 769, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+2020))
	if s < 770 {
		b = d
		goto b
	}
h:
	if l2 != 128 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if t != 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+2284))
	if u == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+2436))
	if v != 0 {
		goto d
	}
	f = Fn13848(m, l0, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	switch f {
	case 0:
		b = f
		goto b
	case 1:
		goto g
	default:
	}
d:
	x = Fn15949(m, l1, 65281, 2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto f
	}
	z = Fn15938(m, l1, 2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto f
	}
	g = 1
	B = Fn15949(m, l1, 0, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto f
	}
	D = Fn15939(m, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		b = g
		goto b
	}
f:
	Fn15026(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn15027(m, 8976935, 58, 8791792)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = 0
	Fn13998(m, l0, 80, 786691, h, h)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		return 0
	}
a:
	return 0
}
func Fn14098(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, e, t, f, u, v, g, w, x, y, h, z, b, A, B int32
	var i, C, c int32
	var j, D, k, E, l, F, n, G, o, H, p, I, q, J, d int64
	if l1 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f&-257 != 2 {
		goto d
	}
	if 256 <= uint32(f) {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 9 <= uint32(b) {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c == 0 {
		goto g
	}
	if b == 0 {
		d = 0
		goto b
	}
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c))))
	if b == 1 {
		d = j
		goto b
	}
	D = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	k = D | j<<8
	if b == 2 {
		d = k
		goto b
	}
	E = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	l = E | k<<8
	if b == 3 {
		d = l
		goto b
	}
	F = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	n = F | l<<8
	if b == 4 {
		d = n
		goto b
	}
	G = int64(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	o = G | n<<8
	if b == 5 {
		d = o
		goto b
	}
	H = int64(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	p = H | o<<8
	if b == 6 {
		d = p
		goto b
	}
	I = int64(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	q = I | p<<8
	if b == 7 {
		d = q
		goto b
	}
	J = int64(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	d = J | q<<8
b:
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	return 1
c:
	Fn15026(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn15027(m, 8977032, 381, 9182015)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 13, 786690, e, e)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return 0
	}
a:
	return 0
d:
	Fn15026(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15027(m, 8977032, 385, 9182015)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 13, 225, g, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return 0
e:
	Fn15026(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15027(m, 8977032, 389, 9182015)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 13, 226, h, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return 0
f:
	Fn15026(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15027(m, 8977032, 228, 9182060)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 13, 223, i, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return 0
g:
	return 0
}
func Fn14378(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, j, u, k, l, c, n, O, v, o, g, w, P, x, b, y int32
	var Q, R, S, z, p, T, A, B, q, C, D, E, U, F, G, V int32
	var W, H, X, Y, I, J, r, K, h, Z, i, s, aa, L, t, N int32
	var ab, d, ac, ad, e int32
	f = 0
	if l1 == f {
		goto e
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if j == 0 {
		e = j
		goto c
	}
	if j == 45 {
		goto f
	}
	k = l1
	l = f
g:
	c = f
	n = 28
h:
	O = int32(*(*int8)(unsafe.Add(a, uint32(k+c))))
	if uint32(O-48) < 10 {
		goto i
	}
	if c == 0 {
		goto d
	}
	o = c + l
	if l0 == 0 {
		e = o
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
		goto j
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = x
	b = g
k:
	if 536870904 < uint32(c) {
		d = b
		goto a
	}
	y = int32(uint32(n) >> 5)
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Q < y {
		goto l
	}
m:
	z = 0
	p = 9
	T = base.I32_div_u_s(c, p)
	A = T * p
	if c != A {
		goto n
	}
	B = z
o:
	q = k
	C = B
	D = z
	E = c + 1
p:
	U = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	F = U + D*10 - 48
	G = C + 1
	if G != 9 {
		goto q
	}
	V = Fn14498(m, b, 1000000000)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V == 0 {
		d = b
		goto a
	}
	H = 0
	X = Fn14496(m, b, F)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if X == 0 {
		d = b
		goto a
	}
	I = H
	J = H
r:
	r = 1
	K = E - r
	if uint32(r) < uint32(K) {
		q = q + r
		C = I
		D = J
		E = K
		goto p
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 0 < h {
		goto s
	}
	N = h
t:
	if N == 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ab == 0 {
		e = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	e = o
c:
	return e
e:
	return 0
f:
	u = 1
	k = l1 + u
	l = u
	goto g
a:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ac != 0 {
		e = 0
		goto c
	}
	Fn14406(m, d)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	return 0
d:
	d = f
	goto a
i:
	v = c + 1
	if v != 536870912 {
		c = v
		n = n + 4
		goto h
	}
	goto d
j:
	w = Fn14407(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if w != 0 {
		b = w
		goto k
	}
	return 0
b:
	return 0
l:
	R = Fn14409(m, b, y)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if R == 0 {
		d = b
		goto a
	}
	goto m
n:
	B = A - c + p
	goto o
q:
	I = G
	J = F
	goto r
s:
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	i = h
	s = Z + h<<2 - 4
w:
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	if aa != 0 {
		t = i
		goto x
	}
	L = 1
	if L < i {
		i = i - L
		s = s - 4
		goto w
	}
	t = 0
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	N = t
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto v
}
func Fn14575(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, c, b, q, r, s, g, t, h, u, f, v, w, x, d, n int32
	var y, z, i, A, B, C, D, E, F, G, H, I, j, J, k, K int32
	var L, l, N, o, e int32
	p = m.G0
	c = p - 4112
	m.G0 = c
	b = Fn14567(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8809573
	h = Fn16522(m, b, c+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = 0
	if b == f {
		d = f
		goto c
	}
	if h < 0 {
		d = f
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if v <= h {
		d = f
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w+h<<2)))
	d = x
c:
	if d != 0 {
		goto g
	}
h:
	Fn15026(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15027(m, 8986562, 609, 8435747)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 13, 206, i, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if b != 0 {
		goto i
	}
j:
	Fn16527(m, b, 9559)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = i
b:
	m.G0 = c + 4112
	return e
a:
	return 0
f:
	Fn15026(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn15027(m, 8986562, 604, 8435747)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 13, 207, g, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = g
	goto b
k:
	C = Fn28015(m, n, 8676287)
	a = m.M
	if C != 0 {
		goto l
	}
	if b != 0 {
		goto m
	}
n:
	Fn16527(m, b, 9559)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	j = Fn14306(m, l0, c+16, 4096)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if 0 < j {
		goto o
	}
	o = j
p:
	e = base.B2i32(o == 0)
	goto b
g:
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if n != 0 {
		goto k
	}
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9558
	goto j
l:
	Fn15026(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15027(m, 8986562, 614, 8435747)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	Fn15028(m, 13, 205, 8574401, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if b != 0 {
		goto q
	}
r:
	Fn16527(m, b, 9559)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = 0
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9558
	goto r
m:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9558
	goto n
o:
	k = j
s:
	if l1 == 0 {
		goto d
	}
	K = Fn14309(m, l1, c+16, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == k {
		goto d
	}
	e = 0
	goto b
e:
	o = l
	goto p
d:
	l = Fn14306(m, l0, c+16, 4096)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 < l {
		k = l
		goto s
	}
	goto e
	goto e
}
func Fn14594(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, b, q, r, s, e, t, f, g, u, h, i, j, c, v, k int32
	var l, w, x, y, z, A, B, C, D, d int32
	var E, n, F, G, o, H int64
	p = m.G0
	b = p - 176
	m.G0 = b
	q = Fn14589(m, b+128, l1)
	a = m.M
	if q == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if t != 24 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f < 16 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g)+14)))
	if u != 46 {
		goto a
	}
	h = 15
	i = f - h
	j = g + h
	c = 0
e:
	v = int32(*(*int8)(unsafe.Add(a, uint32(c+j))))
	if base.B2i32(uint32(v-48) < 10) == 0 {
		goto f
	}
	k = c + 1
	if i != k {
		c = k
		goto e
	}
	l = i
g:
	*(*int32)(unsafe.Add(a, uint32(b+116))) = l
	*(*int32)(unsafe.Add(a, uint32(b+120))) = j
	w = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b+124))) = w + 1900
	E = *(*int64)(unsafe.Add(a, uint32(b)+136))
	n = 32
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = base.I64_rotl(E, n)
	F = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = base.I64_rotl(F, n)
	x = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x<<2 + 23350832
	y = Fn14335(m, l0, 9026434, b+96)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	d = base.B2i32(0 < y)
c:
	m.G0 = b + 176
	return d
d:
	r = Fn14309(m, l0, 8783916, 14)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		goto h
	}
	e = 0
i:
	d = e
	goto c
b:
	return 0
h:
	e = -1
	goto i
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b+52))) = A + 1900
	G = *(*int64)(unsafe.Add(a, uint32(b)+136))
	o = 32
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = base.I64_rotl(G, o)
	H = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = base.I64_rotl(H, o)
	B = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B<<2 + 23350832
	C = Fn14335(m, l0, 9026468, b+32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	d = base.B2i32(0 < C)
	goto c
f:
	if c == 0 {
		goto a
	}
	l = c
	goto g
}
func Fn15225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var a4, g, a5, W, p, h, a6, e, X, Y, Z, a7, a8, q, r, aa int32
	var ab, ac, ad, ae, i, j, a9, ba, bb, af, ag, ah, bc, bd, be, ai int32
	var aj, ak, bf, bg, bh, al, s, t, u, bi, am, bj, v, k, an, ao int32
	var ap, w, aq, ar, x, y, as, at, z, A, au, B, C, av, D, E int32
	var aw, ax, ay, az, aA, aB, aC, aD, bk, F, aE, aF, G, aG, H, I int32
	var aH, J, K, aI, L, N, aJ, aK, d, aL, l, O, aM, f, c, aN int32
	var aO, n, aP, aQ, aR, aS, aT, o, aU, bl, bm, bn, P, aV, aW, bo int32
	var aX, bp, bq, br, bs, bt, Q, bu, aY, R, bv, bw, bx, S, T, by int32
	var b int32
	var aZ, U, a0, bz, bA, a1, bB, V, a2, bC, bD, a3 int64
	_ = a5
	a4 = m.G0
	g = a4 - 16
	m.G0 = g
	a5 = 23346280
	if l0 == 0 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p != 0 {
		goto n
	}
	h = 1
o:
	a6 = *(*int32)(unsafe.Add(a, _consts[87]))
	if p != a6 {
		i = h
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = *(*int32)(unsafe.Add(a, _consts[88]))
	if X < e {
		i = h
		goto c
	}
	if p != 0 {
		goto p
	}
	Y = -1
q:
	if e < X {
		goto g
	}
	if e <= 0 {
		goto r
	}
	Z = e<<2 - 4
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a8 = *(*int32)(unsafe.Add(a, _consts[89]))
	q = Z + a7
	r = a8 + Z
	aa = e + 1
s:
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(ac) < uint32(ab) {
		i = h
		goto c
	}
	if uint32(ab) < uint32(ac) {
		goto g
	}
	ad = 4
	ae = aa - 1
	if 2 <= ae {
		q = q - ad
		r = r - ad
		aa = ae
		goto s
	}
	j = 0
e:
	if j <= 0 {
		goto t
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if a9 <= 0 {
		goto u
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	af = bb & 1
v:
	if af != 0 {
		goto w
	}
	aj = 2
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ak == 1 {
		goto x
	}
y:
	al = base.B2i32(aj|ak == 0)
z:
	b = al
a:
	m.G0 = g + 16
	return b
m:
	if l0 != 0 {
		goto A
	}
	W = 1
B:
	j = W
	goto e
A:
	W = -1
	goto B
n:
	h = -1
	goto o
c:
	j = i
	goto e
p:
	Y = 1
	goto q
g:
	i = Y
	goto c
r:
	j = 0
	goto e
t:
	b = 0
	goto a
C:
	if l3 == 0 {
		goto b
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = t - 1
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if bi&4 != 0 {
		goto D
	}
	if t == 0 {
		goto E
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(bk+u<<2)))
	aE = 0
	aF = 16
	G = int32(uint32(F) >> (uint(aF) % 32))
	if G != 0 {
		goto F
	}
	aG = aE
G:
	if G != 0 {
		goto H
	}
	H = F
I:
	I = int32(uint32(H) >> 8)
	if I != 0 {
		goto J
	}
	aH = 0
K:
	if I != 0 {
		goto L
	}
	J = H
M:
	K = int32(uint32(J) >> 4)
	if K != 0 {
		goto N
	}
	aI = 0
O:
	if K != 0 {
		goto P
	}
	L = J
Q:
	N = int32(uint32(L) >> 2)
	if N != 0 {
		goto R
	}
	aJ = 0
S:
	if N != 0 {
		goto T
	}
	aK = L
U:
	d = u<<5 | base.B2i32(F != aE) | aG | aH | aI | aJ + base.B2i32(1 < uint32(aK))
h:
	if d < 513 {
		l = 64
		goto f
	}
	if uint32(d) < 1025 {
		l = 128
		goto f
	}
	if uint32(d) < 2049 {
		l = 384
		goto f
	}
	if uint32(d) < 4097 {
		goto V
	}
	aL = 2048
W:
	l = aL
f:
	O = 23378978
	aM = l - 1
X:
	f = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	aZ = 0
	if f == 0 {
		goto Y
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c <= 0 {
		goto Z
	}
	U = base.I64_extend_i32_u(f)
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 1 {
		goto aa
	}
	aT = c
	a2 = aZ
ab:
	bC = int64(*(*uint32)(unsafe.Add(a, uint32(aN+aT<<2-4))))
	bD = base.I64_rem_u_s(bC|a2<<32, U)
	a3 = bD
ac:
	o = base.I32_wrap_i64(a3)
i:
	switch o + 1 {
	case 0:
		b = o
		goto a
	case 1:
		goto ad
	default:
	}
	aV = aM - 1
	if aV != 0 {
		O = O + 2
		aM = aV
		goto X
	}
	if l4 == 0 {
		goto b
	}
	aW = -1
	bo = *(*int32)(unsafe.Add(a, uint32(l4)))
	switch bo - 1 {
	case 0:
		goto ae
	case 1:
		goto af
	default:
		b = aW
		goto a
	}
u:
	af = 0
	goto v
w:
	ag = 3
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ah == 1 {
		goto ag
	}
ah:
	ai = base.B2i32(ag|ah == 0)
ai:
	if ai == 0 {
		goto C
	}
	b = 1
	goto a
aj:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ai = base.B2i32(be == 0)
	goto ai
ag:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if bd == ag {
		goto aj
	}
	goto ah
ak:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	al = base.B2i32(bh == 0)
	goto z
x:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if bg == aj {
		goto ak
	}
	goto y
b:
	if l2 != 0 {
		aY = l2
		R = 0
		goto j
	}
	Q = Fn14380(m)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto d
	}
	if Q != 0 {
		aY = Q
		R = Q
		goto j
	}
	S = 0
	T = -1
k:
	Fn14383(m, S)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto d
	}
	b = T
	goto a
D:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 0 < am {
		goto al
	}
	aC = s
am:
	if t != 0 {
		goto an
	}
	aD = 0
ao:
	d = aD
	goto h
al:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = bj
	k = u
	an = s
	ao = am
	ap = s
ap:
	if k != 0 {
		goto aq
	}
	w = -1
ar:
	aq = 0
	ar = 16
	x = *(*int32)(unsafe.Add(a, uint32(v)))
	y = int32(uint32(x) >> (uint(ar) % 32))
	if y != 0 {
		goto as
	}
	as = aq
at:
	at = 0
	if y != 0 {
		goto au
	}
	z = x
av:
	A = int32(uint32(z) >> 8)
	if A != 0 {
		goto aw
	}
	au = at
ax:
	if A != 0 {
		goto ay
	}
	B = z
az:
	C = int32(uint32(B) >> 4)
	if C != 0 {
		goto aA
	}
	av = 0
aB:
	if C != 0 {
		goto aC
	}
	D = B
aD:
	E = int32(uint32(D) >> 2)
	if E != 0 {
		goto aE
	}
	aw = 0
aF:
	if E != 0 {
		goto aG
	}
	ax = D
aH:
	if k != 0 {
		goto aI
	}
	ay = as | base.B2i32(x != at) | au | av | aw + base.B2i32(1 < uint32(ax))
aJ:
	az = (w^-1)&32 + an + ay
	aA = 1
	aB = ao - aA
	if aB != 0 {
		v = v + 4
		k = k - aA
		an = az
		ao = aB
		ap = w
		goto ap
	}
	aC = az
	goto am
aq:
	w = ap
	goto ar
as:
	as = ar
	goto at
au:
	z = y
	goto av
aw:
	au = 8
	goto ax
ay:
	B = A
	goto az
aA:
	av = 4
	goto aB
aC:
	D = C
	goto aD
aE:
	aw = 2
	goto aF
aG:
	ax = E
	goto aH
aI:
	ay = aq
	goto aJ
an:
	aD = aC
	goto ao
E:
	d = 0
	goto h
F:
	aG = aF
	goto G
H:
	H = G
	goto I
J:
	aH = 8
	goto K
L:
	J = I
	goto M
N:
	aI = 4
	goto O
P:
	L = K
	goto Q
R:
	aJ = 2
	goto S
T:
	aK = N
	goto U
V:
	aL = 1024
	goto W
ad:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aU == 1 {
		goto aK
	}
aL:
	P = base.B2i32(f|aU == 0)
l:
	b = P
	goto a
Y:
	o = -1
	goto i
Z:
	o = 0
	goto i
aa:
	aO = c & 2147483646
	n = c<<2 + aN - 8
	aP = c
	a0 = aZ
aM:
	bz = int64(*(*uint32)(unsafe.Add(a, uint32(n))))
	bA = int64(*(*uint32)(unsafe.Add(a, uint32(n+4))))
	a1 = 32
	bB = base.I64_rem_u_s(bA|a0<<(uint(a1)%64), U)
	V = base.I64_rem_u_s(bz|bB<<(uint(a1)%64), U)
	aQ = 2
	aR = aP - aQ
	aS = aO - aQ
	if aS != 0 {
		aO = aS
		n = n - 8
		aP = aR
		a0 = V
		goto aM
	}
	if c&1 == 0 {
		a3 = V
		goto ac
	}
	aT = aR
	a2 = V
	goto ab
aN:
	if f == 0 {
		goto aO
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	P = base.B2i32(bn == 0)
	goto l
aK:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if bm == f {
		goto aN
	}
	goto aL
aO:
	P = 1
	goto l
af:
	br = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	bs = m.T0[br].(func(*base.Module, int32, int32, int32) int32)(m, 1, -1, l4)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto d
	}
	if bs == 0 {
		b = aW
		goto a
	}
	goto b
ae:
	aX = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if aX == 0 {
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	m.T0[aX].(func(*base.Module, int32, int32, int32))(m, 1, -1, bp)
	a = m.M
	bq = m.ExcPending
	if bq == 0 {
		goto b
	}
d:
	return 0
j:
	bv = Fn15226(m, l0, l1, aY, l4, 0, g+12)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto d
	}
	if bv == 0 {
		S = R
		T = -1
		goto k
	}
	bx = *(*int32)(unsafe.Add(a, uint32(g)+12))
	S = R
	T = base.B2i32(bx == 3)
	goto k
}
func Fn15742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, b, p, q, g, r, s, t, u, h, v, i, w, x, j, y int32
	var d, k, e, l, z, A, B, C, D, n, f, E, F, G, H, I int32
	var c int32
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s != 64 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if i == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if k != 0 {
		goto f
	}
	e = 9357320
g:
	l = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if l == 0 {
		goto h
	}
	if l1 != 0 {
		goto i
	}
	n = 0
j:
	f = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, i, l1, l2, n, l3, l4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if 0 < f {
		c = f
		goto b
	}
	Fn15026(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn15027(m, 8986183, 1207, 8597079)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	Fn15028(m, 6, 234, 8561167, b+16)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = f
b:
	m.G0 = b + 32
	return c
c:
	Fn15026(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn15027(m, 8986183, 1182, 8597079)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 6, 786690, g, g)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = -1
		goto b
	}
a:
	return 0
d:
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15027(m, 8986183, 1187, 8597079)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 6, 151, h, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = -1
	goto b
e:
	Fn15026(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15027(m, 8986183, 1192, 8597079)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 6, 150, j, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = -2
	goto b
f:
	e = k
	goto g
h:
	Fn15026(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn15027(m, 8986183, 1199, 8597079)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	Fn15028(m, 6, 237, 8561167, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = -2
	goto b
i:
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = D
	goto j
}
func Fn15873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, h, u, v, w, j, x, k, y, l, c, z, d, A, B, C int32
	var D, n, E, F, G, o, H, p, b, I, i, J, K, L, N, O int32
	var q, P, Q, r, R, s, S, t, T, U, e, f int32
	_ = T
	g = -1
	h = Fn15830(m, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if h == 0 {
		f = g
		goto b
	}
	if 18 <= uint32(l0) {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	if k == 0 {
		f = g
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if base.B2i32(y == 1) == 0 {
		f = g
		goto b
	}
	l = h + l0<<2
	c = l + 4
	z = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if z != 0 {
		goto d
	}
	d = Fn16511(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if d != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if d != 0 {
		goto h
	}
	n = 0
i:
	Fn16515(m, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	Fn15026(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn15027(m, 8989130, 175, 8419099)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = 0
	Fn15028(m, 15, 524303, o, o)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = -1
c:
	f = e
b:
	return f
a:
	return 0
e:
	Fn15026(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15027(m, 8989130, 37, 8723797)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 15, 524550, j, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return -1
d:
	p = -1
	b = Fn15905(m, 24, 8989130, 180)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if b == 0 {
		e = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	K = Fn16524(m, J, i)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r == 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	s = R
l:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	t = s - 1
	T = Fn16530(m, S, t, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	e = t
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 10108
	goto g
h:
	B = Fn16524(m, d, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	n = D
	goto i
j:
	Fn15026(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn15027(m, 8989130, 191, 8419099)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	q = 0
	Fn15028(m, 15, 524303, q, q)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn15908(m, b, 8989130, 192)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	e = p
	goto c
k:
	s = -1
	goto l
}
func Fn16845(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, D, ae, E, af, d, ag, ah, r, F, ai, G, aj, e, ak, al int32
	var s, H, am, I, an, f, ao, ap, t, J, aq, K, ar, g, as, at int32
	var u, L, au, N, av, h, aw, ax, v, O, ay, P, az, i, aA, aB int32
	var w, Q, aC, R, aD, j, aE, aF, x, S, aG, T, aH, k, aI, aJ int32
	var y, U, aK, V, aL, l, aM, aN, z, W, aO, X, aP, n, aQ, aR int32
	var A, Y, aS, Z, aT, o, aU, aV, B, aa, aW, ab, aX, p, aY, aZ int32
	var C, ac, a0, ad, a1, q, a2, a3, c int32
	b = 0
	if l1 == 0 {
		d = b
		goto c
	}
	D = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ae <= D {
		d = b
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if E == 0 {
		d = b
		goto c
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(E+D))))
	d = base.B2i32(af&128 != 0)
c:
	if d != 0 {
		goto z
	}
	s = 0
	if l1 == 0 {
		f = s
		goto d
	}
	H = 0
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	if am <= H {
		f = s
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if I == 0 {
		f = s
		goto d
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(I+H))))
	f = base.B2i32(an&64 != 0)
d:
	if f == 0 {
		goto A
	}
B:
	ao = Fn14312(m, l0, 9070404)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		c = b
		goto b
	}
C:
	t = 0
	if l1 == 0 {
		g = t
		goto e
	}
	J = 0
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aq <= J {
		g = t
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if K == 0 {
		g = t
		goto e
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(K+J))))
	g = base.B2i32(ar&32 != 0)
e:
	if g == 0 {
		goto q
	}
	as = Fn14312(m, l0, 9299655)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto r
	}
	c = b
b:
	return c
f:
	c = 1
	goto b
s:
	a2 = Fn14312(m, l0, 9030870)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		c = b
		goto b
	}
	goto f
D:
	C = 0
	if l1 == 0 {
		q = C
		goto g
	}
	ac = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a0 <= ac {
		q = C
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ad == 0 {
		q = C
		goto g
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ad+ac))))
	q = base.B2i32(a1&2 != 0)
g:
	if q == 0 {
		goto f
	}
	goto s
t:
	B = 0
	if l1 == 0 {
		p = B
		goto h
	}
	aa = 0
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aW <= aa {
		p = B
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ab == 0 {
		p = B
		goto h
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(ab+aa))))
	p = base.B2i32(aX&2 != 0)
h:
	if p == 0 {
		goto f
	}
	aY = Fn14312(m, l0, 9299655)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY != 0 {
		goto s
	}
	c = b
	goto b
u:
	aU = Fn14312(m, l0, 9089458)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		c = b
		goto b
	}
	goto t
E:
	A = 0
	if l1 == 0 {
		o = A
		goto i
	}
	Y = 0
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aS <= Y {
		o = A
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Z == 0 {
		o = A
		goto i
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(Z+Y))))
	o = base.B2i32(aT&4 != 0)
i:
	if o == 0 {
		goto D
	}
	goto u
v:
	z = 0
	if l1 == 0 {
		n = z
		goto j
	}
	W = 0
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aO <= W {
		n = z
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if X == 0 {
		n = z
		goto j
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(X+W))))
	n = base.B2i32(aP&4 != 0)
j:
	if n == 0 {
		goto t
	}
	aQ = Fn14312(m, l0, 9299655)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != 0 {
		goto u
	}
	c = b
	goto b
w:
	aM = Fn14312(m, l0, 9018848)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		c = b
		goto b
	}
	goto v
F:
	y = 0
	if l1 == 0 {
		l = y
		goto k
	}
	U = 0
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aK <= U {
		l = y
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if V == 0 {
		l = y
		goto k
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(V+U))))
	l = base.B2i32(aL&8 != 0)
k:
	if l == 0 {
		goto E
	}
	goto w
x:
	x = 0
	if l1 == 0 {
		k = x
		goto l
	}
	S = 0
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aG <= S {
		k = x
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if T == 0 {
		k = x
		goto l
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(T+S))))
	k = base.B2i32(aH&8 != 0)
l:
	if k == 0 {
		goto v
	}
	aI = Fn14312(m, l0, 9299655)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != 0 {
		goto w
	}
	c = b
	goto b
y:
	aE = Fn14312(m, l0, 9123147)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		c = b
		goto b
	}
	goto x
G:
	w = 0
	if l1 == 0 {
		j = w
		goto m
	}
	Q = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aC <= Q {
		j = w
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if R == 0 {
		j = w
		goto m
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(R+Q))))
	j = base.B2i32(aD&16 != 0)
m:
	if j == 0 {
		goto F
	}
	goto y
q:
	v = 0
	if l1 == 0 {
		i = v
		goto n
	}
	O = 0
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ay <= O {
		i = v
		goto n
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if P == 0 {
		i = v
		goto n
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(P+O))))
	i = base.B2i32(az&16 != 0)
n:
	if i == 0 {
		goto x
	}
	aA = Fn14312(m, l0, 9299655)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		goto y
	}
	c = b
	goto b
r:
	aw = Fn14312(m, l0, 9104362)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		c = b
		goto b
	}
	goto q
A:
	u = 0
	if l1 == 0 {
		h = u
		goto o
	}
	L = 0
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	if au <= L {
		h = u
		goto o
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if N == 0 {
		h = u
		goto o
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(N+L))))
	h = base.B2i32(av&32 != 0)
o:
	if h == 0 {
		goto G
	}
	goto r
z:
	ag = Fn14312(m, l0, 9069681)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		c = b
		goto b
	}
	r = 0
	if l1 == 0 {
		e = r
		goto p
	}
	F = 0
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ai <= F {
		e = r
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if G == 0 {
		e = r
		goto p
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(G+F))))
	e = base.B2i32(aj&64 != 0)
p:
	if e == 0 {
		goto C
	}
	ak = Fn14312(m, l0, 9299655)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto B
	}
	c = b
	goto b
a:
	return 0
}
func Fn16989(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, D, E, F, k, G, l, H, I, n, g, J, c, K, L, N int32
	var o, O, p, P, Q, q, r, s, R, h, t, d, u, S, e, v int32
	var w, T, U, x, V, y, i, W, X, j, Y, z, A, f, Z, B int32
	var aa, C int32
	if l1 != 0 {
		goto f
	}
	h = l2
g:
	if h != 0 {
		d = h
		goto b
	}
	t = 0
	z = t
	A = t
h:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l1 == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if Z != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = l1
c:
	B = 1
	aa = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if aa|(A^B) != 0 {
		C = B
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = z
	return 1
d:
	return C
b:
	u = 1
	S = m.G0
	e = S - 32
	m.G0 = e
	v = d - u
	if uint32(v) < 8 {
		i = v
		goto e
	}
	w = *(*int32)(unsafe.Add(a, _consts[90]))
	if w == 0 {
		i = -1
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	Fn16531(m, w)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[90]))
	x = Fn16522(m, U, e+8)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if x < 0 {
		goto i
	}
	y = x + 8
j:
	i = y
e:
	m.G0 = e + 32
	if i != -1 {
		z = d
		A = u
		goto h
	}
	Fn15026(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn15027(m, 8974116, 2900, 8473457)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 11, 120, j, j)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	C = j
	goto d
f:
	b = Fn16791(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if b == -1 {
		goto k
	}
	l = 0
	if l <= b {
		goto l
	}
	n = l
m:
	g = n
n:
	J = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if J == 0 {
		goto o
	}
	s = g
p:
	if l2 != 0 {
		d = l2
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(s)+4))
	h = R
	goto g
a:
	return 0
k:
	Fn15026(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn15027(m, 8974116, 2881, 8473457)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 11, 121, k, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return 0
l:
	if !(uint32(b) <= 9) {
		H = *(*int32)(unsafe.Add(a, _consts[91]))
		I = Fn16529(m, H, b-10)
		a = m.M
		n = I
		goto m
	}
	g = b*28 + 25511280
	goto n
o:
	c = Fn16791(m, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if c == -1 {
		goto q
	}
	p = 0
	if p <= c {
		goto r
	}
	q = p
s:
	r = q
t:
	s = r
	goto p
q:
	Fn15026(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn15027(m, 8974116, 2888, 8473457)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	o = 0
	Fn15028(m, 11, 121, o, o)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return 0
r:
	if !(uint32(c) <= 9) {
		P = *(*int32)(unsafe.Add(a, _consts[91]))
		Q = Fn16529(m, P, c-10)
		a = m.M
		q = Q
		goto s
	}
	r = c*28 + 25511280
	goto t
i:
	y = -1
	goto j
}
func Fn17074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, q, b, r, c, s, t, u, h, i, v, w, x, j, d, y int32
	var e, z, A, k, B, l, C, D, n, E, F, o, G, H, f, I int32
	var J, p int32
	g = 0
	q = m.G0
	b = q - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	if l2 != 0 {
		goto c
	}
	if l3 != 0 {
		goto c
	}
	if l4 == 0 {
		j = g
		goto e
	}
c:
	c = Fn15906(m, 24, 8974342, 496)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if c == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn15908(m, t, 8974342, 51)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	if l3 != 0 {
		goto g
	}
h:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	x = w&254 | l4
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(x)
	j = b + 12
e:
	d = Fn14179(m, j, b+8, l1, 23567048)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if d == 0 {
		goto i
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l + 1
	if 0 < l {
		goto k
	}
	Fn15026(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15027(m, 8974342, 466, 8486222)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 11, 786691, n, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	Fn14193(m, d, 23567048)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	f = o
b:
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn14193(m, I, 23567048)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	p = f
l:
	m.G0 = b + 16
	return p
a:
	return 0
f:
	p = 0
	goto l
g:
	i = Fn15919(m, l3, 8974342, 54)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	if i == 0 {
		f = h
		goto b
	}
	goto h
i:
	f = 0
	goto b
k:
	Fn14193(m, d, 23567048)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = e
	goto b
j:
	Fn15026(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn15027(m, 8974342, 454, 9207757)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 6, 114, k, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn17589(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, v, h, r, i, s, j, t, u, f, k, w, l, d, e int32
	var b, n, o, p, q int32
	c = l1 + 28
	g = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	v = 128
	*(*uint8)(unsafe.Add(a, uint32(c+g))) = uint8(v)
	h = g + 1
	if uint32(h) < 57 {
		i = h
	} else {
		r = 63 - g
		if r != 0 {
			base.MemoryFill(m, c+h, int32(0), r)
		} else {
		}
		Fn17587(m, l1, c, 1)
		a = m.M
		i = 0
	}
	s = 56 - i
	if s != 0 {
		base.MemoryFill(m, c+i, int32(0), s)
	} else {
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	t = 16
	u = -16711936
	f = 8
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = int32(uint32((j^base.I32_rotr(j, t))&u)>>(uint(f)%32)) ^ base.I32_rotr(j, f)
	k = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = int32(uint32((k^base.I32_rotr(k, t))&u)>>(uint(f)%32)) ^ base.I32_rotr(k, f)
	Fn17587(m, l1, c, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+92)) = 0
	Fn15911(m, c, 64)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		return 0
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = 16
	e = -16711936
	b = 8
	*(*int32)(unsafe.Add(a, uint32(l0))) = int32(uint32((l^base.I32_rotr(l, d))&e)>>(uint(b)%32)) ^ base.I32_rotr(l, b)
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = int32(uint32((n^base.I32_rotr(n, d))&e)>>(uint(b)%32)) ^ base.I32_rotr(n, b)
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = int32(uint32((o^base.I32_rotr(o, d))&e)>>(uint(b)%32)) ^ base.I32_rotr(o, b)
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = int32(uint32((p^base.I32_rotr(p, d))&e)>>(uint(b)%32)) ^ base.I32_rotr(p, b)
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = int32(uint32((q^base.I32_rotr(q, d))&e)>>(uint(b)%32)) ^ base.I32_rotr(q, b)
	return 1
}
func Fn17684(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, v, k, r, l, h, d, e, w, x, y, s, z, A, B, f int32
	var g, t, u, i, j, n, C, D, E, F, G, o, H, I, J, K int32
	var p, L, N, O, P, Q, q, R, c int32
	b = 0
	v = m.G0
	k = v - 16
	m.G0 = k
	if l0 == b {
		goto g
	}
	if l1 == 0 {
		i = b
		j = b
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r == 0 {
		i = b
		j = b
		goto d
	}
	l = l1
	h = r
	d = b
	e = b
h:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch w - 115 {
	case 0:
		goto i
	default:
		f = d
		g = e
	case 5:
		goto j
	}
c:
	t = l + 20
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u != 0 {
		l = t
		h = u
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
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if C == 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = Fn15180(m, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = F
l:
	if i == 0 {
		goto e
	}
	H = Fn15981(m, i, o)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto e
	}
	Fn15026(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn15027(m, 8975451, 465, 8530598)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	p = 0
	Fn15028(m, 57, 103, p, p)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = p
b:
	m.G0 = k + 16
	return c
g:
	c = 0
	goto b
f:
	Fn15026(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn15027(m, 8965196, s, 8614067)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = h
	Fn15028(m, 57, 252, 8909657, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = 0
	goto b
j:
	y = Fn28015(m, 8686697, h+1)
	a = m.M
	if y != 0 {
		f = d
		g = e
		goto c
	}
	if e == 0 {
		f = d
		g = l
		goto c
	}
	s = 159
	goto f
i:
	x = Fn28015(m, 8775263, h+1)
	a = m.M
	if x != 0 {
		f = d
		g = e
		goto c
	}
	if d == 0 {
		f = l
		g = e
		goto c
	}
	s = 148
	goto f
a:
	return 0
k:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+548))
	o = D
	goto l
e:
	if j == 0 {
		c = n
		goto b
	}
	N = Fn15981(m, j, o)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		c = n
		goto b
	}
	Fn15026(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn15027(m, 8975451, 469, 8530598)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	q = 0
	Fn15028(m, 57, 103, q, q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	c = q
	goto b
}
func Fn17730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, A, b, n, B, C, o, p, e, f, g, h, D, E, F, G int32
	var H, I, q, d, c, r, J, K, s, i, L, N, t, u, v, O int32
	var w, j, x, y, z, k int32
	var P, Q, R, S int64
	l = 0
	A = m.G0
	b = A - 224
	m.G0 = b
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	n = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if n == l {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)))
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	o = C
	p = n
	e = B
	f = l
g:
	if o == 0 {
		goto h
	}
	g = e
	h = 0
i:
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(f)
	D = Fn15085(m, l0, l1, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 1 {
		goto b
	}
	F = Fn15090(m, l0, b, 34)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 1 {
		goto b
	}
	H = Fn15095(m, l0, b+48, 168)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 1 {
		goto b
	}
	q = 0
	d = q
	c = q
c:
	r = b + 48 + d
	J = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	s = J&127<<16 | K
	*(*int32)(unsafe.Add(a, uint32(g+c<<2))) = s
	if uint32(s) <= 8380416 {
		goto j
	}
	i = c
k:
	if uint32(d) < 165 {
		d = d + 3
		c = i
		goto c
	}
	L = Fn15095(m, l0, b+48, 168)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		d = 0
		c = i
		goto c
	}
b:
	k = 0
d:
	m.G0 = b + 224
	return k
f:
	k = 1
	goto d
l:
	k = y
	goto d
e:
	y = 1
	z = f + y
	if uint32(z) < uint32(j) {
		o = w
		p = j
		e = x
		f = z
		goto g
	}
	goto l
h:
	w = 0
	j = p
	x = e
	goto e
m:
	O = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	w = v
	j = O
	x = t
	goto e
n:
	t = g + 1024
	u = h + 1
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(u) < uint32(v) {
		g = t
		h = u
		goto i
	}
	goto m
a:
	return 0
j:
	if 254 < c {
		goto n
	}
	i = c + 1
	goto k
}
func Fn17974(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, g, j, k, f, l, n, e, o, p, q, r, s, t, u int32
	var v, w, x, y, z, h, A, i, B, C, D, E, F, G, H, I int32
	var J, c int32
	d = m.G0
	b = d + -64
	m.G0 = b
	if l1 != 0 {
		goto d
	}
	g = 0
e:
	if g == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	if o == 0 {
		goto g
	}
	if l2&1 != 0 {
		goto h
	}
	if l2&2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	y = Fn14335(m, l0, 9338104, d+-48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if 0 < y {
		goto c
	}
	c = 0
b:
	m.G0 = b - -64
	return c
d:
	g = l0
	goto e
f:
	Fn15026(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn15027(m, 8974506, 492, 8435638)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 57, 786690, f, f)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		c = f
		goto b
	}
a:
	return 0
g:
	Fn15026(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn15027(m, 8974506, 498, 8435638)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn15028(m, 57, 128, 8840041, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = 0
	goto b
c:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	I = Fn15200(m, l0, 9159475, F, H<<1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	c = base.B2i32(I != 0)
	goto b
i:
	h = 0
	A = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if A != 0 {
		goto j
	}
	i = h
k:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	D = Fn15200(m, l0, 9158318, i, C<<2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		c = h
		goto b
	}
	goto c
h:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if s == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	w = Fn14335(m, l0, 9338084, d+-16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if 0 < w {
		goto i
	}
	c = 0
	goto b
l:
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15027(m, 8974506, 505, 8435638)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	Fn15028(m, 57, 128, 8840041, d+-32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = 0
	goto b
j:
	i = l1
	goto k
}
func Fn18168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var l, b, n, o, e, p, q, r, f, s, t, u, d, v, w, x int32
	var y, z, A, B, C, g, j, D, E, k, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, h, S, T, U, i, V, c int32
	_, _, _ = w, G, O
	l = m.G0
	b = l - 16
	m.G0 = b
	if l3 != 0 {
		goto c
	}
	if l4&132 != 0 {
		goto d
	}
	Fn15026(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1504, 8856550)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 57, 524550, i, i)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	c = i
b:
	m.G0 = b + 16
	return c
c:
	Fn15026(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1504, 8856550)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 57, 524550, e, e)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		c = e
		goto b
	}
a:
	return 0
d:
	if l2 == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	if t&4096 == 0 {
		goto f
	}
	Fn15026(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1259, 8855668)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 57, 524550, h, h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = h
	goto b
e:
	Fn15026(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1247, 8855668)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 57, 786690, f, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = f
	goto b
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = Fn17133(m, u, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	if y&4096 != 0 {
		goto h
	}
	B = Fn15271(m, l2, b+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = B
i:
	j = 0
	if g <= j {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = Fn14309(m, d, I, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15908(m, L, 8974017, 396)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn14297(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = base.B2i32(0 < J)
	goto b
g:
	w = Fn14297(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = 0
	goto b
h:
	z = Fn15273(m, l2, b+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = z
	goto i
j:
	Fn15026(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15027(m, 8974017, 391, 8635351)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 57, 524345, k, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn14297(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = j
	goto b
}
func Fn18171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var l, b, n, o, e, p, q, r, f, s, t, u, d, v, w, x int32
	var y, z, A, B, C, g, j, D, E, k, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, h, S, T, U, i, V, c int32
	_, _, _ = w, G, O
	l = m.G0
	b = l - 16
	m.G0 = b
	if l3 != 0 {
		goto c
	}
	if l4&132 != 0 {
		goto d
	}
	Fn15026(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1505, 8856511)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 57, 524550, i, i)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	c = i
b:
	m.G0 = b + 16
	return c
c:
	Fn15026(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1505, 8856511)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 57, 524550, e, e)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		c = e
		goto b
	}
a:
	return 0
d:
	if l2 == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	if t&4096 != 0 {
		goto f
	}
	Fn15026(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1259, 8855668)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 57, 524550, h, h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = h
	goto b
e:
	Fn15026(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1247, 8855668)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 57, 786690, f, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = f
	goto b
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = Fn17133(m, u, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	if y&4096 != 0 {
		goto h
	}
	B = Fn15271(m, l2, b+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = B
i:
	j = 0
	if g <= j {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = Fn14309(m, d, I, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15908(m, L, 8974017, 396)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn14297(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = base.B2i32(0 < J)
	goto b
g:
	w = Fn14297(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = 0
	goto b
h:
	z = Fn15273(m, l2, b+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = z
	goto i
j:
	Fn15026(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15027(m, 8974017, 391, 8635351)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 57, 524345, k, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn14297(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = j
	goto b
}
func Fn18413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var l, b, n, o, e, p, q, r, f, s, t, u, d, v, w, x int32
	var y, z, A, B, C, g, j, D, E, k, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, h, S, T, U, i, V, c int32
	_, _, _ = w, G, O
	l = m.G0
	b = l - 16
	m.G0 = b
	if l3 != 0 {
		goto c
	}
	if l4&132 != 0 {
		goto d
	}
	Fn15026(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1729, 8860740)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 57, 524550, i, i)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	c = i
b:
	m.G0 = b + 16
	return c
c:
	Fn15026(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1729, 8860740)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 57, 524550, e, e)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		c = e
		goto b
	}
a:
	return 0
d:
	if l2 == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	if t&4096 == 0 {
		goto f
	}
	Fn15026(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1259, 8855668)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 57, 524550, h, h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = h
	goto b
e:
	Fn15026(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1247, 8855668)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 57, 786690, f, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = f
	goto b
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = Fn17133(m, u, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	if y&4096 != 0 {
		goto h
	}
	B = Fn15271(m, l2, b+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = B
i:
	j = 0
	if g <= j {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = Fn14309(m, d, I, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15908(m, L, 8974017, 396)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn14297(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = base.B2i32(0 < J)
	goto b
g:
	w = Fn14297(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = 0
	goto b
h:
	z = Fn15273(m, l2, b+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = z
	goto i
j:
	Fn15026(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15027(m, 8974017, 391, 8635351)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 57, 524345, k, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn14297(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = j
	goto b
}
func Fn18415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var l, b, n, o, e, p, q, r, f, s, t, u, d, v, w, x int32
	var y, z, A, B, C, g, j, D, E, k, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, h, S, T, U, i, V, c int32
	_, _, _ = w, G, O
	l = m.G0
	b = l - 16
	m.G0 = b
	if l3 != 0 {
		goto c
	}
	if l4&132 != 0 {
		goto d
	}
	Fn15026(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1731, 8860718)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 57, 524550, i, i)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	c = i
b:
	m.G0 = b + 16
	return c
c:
	Fn15026(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1731, 8860718)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 57, 524550, e, e)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		c = e
		goto b
	}
a:
	return 0
d:
	if l2 == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	if t&4096 != 0 {
		goto f
	}
	Fn15026(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1259, 8855668)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 57, 524550, h, h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = h
	goto b
e:
	Fn15026(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1247, 8855668)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 57, 786690, f, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = f
	goto b
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = Fn17133(m, u, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	if y&4096 != 0 {
		goto h
	}
	B = Fn15271(m, l2, b+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = B
i:
	j = 0
	if g <= j {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = Fn14309(m, d, I, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15908(m, L, 8974017, 396)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn14297(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = base.B2i32(0 < J)
	goto b
g:
	w = Fn14297(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = 0
	goto b
h:
	z = Fn15273(m, l2, b+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = z
	goto i
j:
	Fn15026(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15027(m, 8974017, 391, 8635351)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 57, 524345, k, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn14297(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = j
	goto b
}
func Fn18425(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var l, b, n, o, e, p, q, r, f, s, t, u, d, v, w, x int32
	var y, z, A, B, C, g, j, D, E, k, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, h, S, T, U, i, V, c int32
	_, _, _ = w, G, O
	l = m.G0
	b = l - 16
	m.G0 = b
	if l3 != 0 {
		goto c
	}
	if l4&132 != 0 {
		goto d
	}
	Fn15026(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1753, 8860824)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 57, 524550, i, i)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	c = i
b:
	m.G0 = b + 16
	return c
c:
	Fn15026(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1753, 8860824)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 57, 524550, e, e)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		c = e
		goto b
	}
a:
	return 0
d:
	if l2 == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	if t&4096 == 0 {
		goto f
	}
	Fn15026(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1259, 8855668)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 57, 524550, h, h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = h
	goto b
e:
	Fn15026(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1247, 8855668)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 57, 786690, f, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = f
	goto b
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = Fn17133(m, u, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	if y&4096 != 0 {
		goto h
	}
	B = Fn15271(m, l2, b+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = B
i:
	j = 0
	if g <= j {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = Fn14309(m, d, I, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15908(m, L, 8974017, 396)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn14297(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = base.B2i32(0 < J)
	goto b
g:
	w = Fn14297(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = 0
	goto b
h:
	z = Fn15273(m, l2, b+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = z
	goto i
j:
	Fn15026(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15027(m, 8974017, 391, 8635351)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 57, 524345, k, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn14297(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = j
	goto b
}
func Fn18427(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var l, b, n, o, e, p, q, r, f, s, t, u, d, v, w, x int32
	var y, z, A, B, C, g, j, D, E, k, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, h, S, T, U, i, V, c int32
	_, _, _ = w, G, O
	l = m.G0
	b = l - 16
	m.G0 = b
	if l3 != 0 {
		goto c
	}
	if l4&132 != 0 {
		goto d
	}
	Fn15026(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1755, 8860870)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 57, 524550, i, i)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	c = i
b:
	m.G0 = b + 16
	return c
c:
	Fn15026(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1755, 8860870)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 57, 524550, e, e)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		c = e
		goto b
	}
a:
	return 0
d:
	if l2 == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	if t&4096 != 0 {
		goto f
	}
	Fn15026(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1259, 8855668)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 57, 524550, h, h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = h
	goto b
e:
	Fn15026(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1247, 8855668)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 57, 786690, f, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = f
	goto b
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = Fn17133(m, u, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	if y&4096 != 0 {
		goto h
	}
	B = Fn15271(m, l2, b+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = B
i:
	j = 0
	if g <= j {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = Fn14309(m, d, I, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15908(m, L, 8974017, 396)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn14297(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = base.B2i32(0 < J)
	goto b
g:
	w = Fn14297(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = 0
	goto b
h:
	z = Fn15273(m, l2, b+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = z
	goto i
j:
	Fn15026(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15027(m, 8974017, 391, 8635351)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 57, 524345, k, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn14297(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = j
	goto b
}
func Fn18549(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, u, c, v, h, j, w, d, i, k, x, l, e, y, z int32
	var A, n, o, p, q, B, r, s, C, t, f, D, E, F, G, H int32
	var I, J, K, L, N int32
	var O, P, Q, R int64
	g = 0
	b = Fn15906(m, 40, 8984431, 306)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
	t = g
f:
	return t
b:
	Fn15908(m, 0, 8984431, 289)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15243(m, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn15243(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn15079(m, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn15910(m, J, K, 8984431, 293)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn15908(m, b, 8984431, 295)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		return 0
	}
a:
	return 0
e:
	O = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	c = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h != 0 {
		goto g
	}
	d = g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i != 0 {
		goto i
	}
	l = 0
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e != 0 {
		goto k
	}
	n = 0
l:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p == 0 {
		goto c
	}
	q = Fn15922(m, o, p, 8984431, 335)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	if q == 0 {
		f = d
		goto b
	}
c:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if r != 0 {
		goto m
	}
d:
	t = b
	goto f
g:
	j = *(*int32)(unsafe.Add(a, uint32(h)+84))
	*(*int32)(unsafe.Add(a, uint32(h)+84)) = j + 1
	if base.B2i32(0 < j) == 0 {
		f = g
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = w
	goto h
i:
	k = *(*int32)(unsafe.Add(a, uint32(i)+84))
	*(*int32)(unsafe.Add(a, uint32(i)+84)) = k + 1
	if base.B2i32(0 < k) == 0 {
		f = d
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = x
	goto j
k:
	y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if y == 0 {
		goto n
	}
o:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = A
	goto l
n:
	z = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = z + 1
	goto o
m:
	s = Fn15919(m, r, 8984431, 341)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	if s == 0 {
		f = d
		goto b
	}
	goto d
	goto d
}
func Fn18634(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, A, j, s, c, b, h, i, k, l, B, C, t, u, D, p int32
	var v, E, F, G, n, o, d, e, w, x, q, y, H, I, J, K int32
	var r, z, L, N, O, P, f int32
	g = 0
	A = m.G0
	j = A - 16
	m.G0 = j
	if l0 == g {
		goto e
	}
	if l1 == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s == 0 {
		goto c
	}
	c = l1
	b = s
	h = g
	i = g
	k = g
	l = g
j:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch B - 100 {
	case 0:
		goto k
	default:
		n = h
		o = i
		d = k
		e = l
	case 9:
		goto l
	}
d:
	w = c + 20
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x != 0 {
		c = w
		b = x
		h = n
		i = o
		k = d
		l = e
		goto j
	}
	if e != 0 {
		goto m
	}
f:
	if d == 0 {
		goto c
	}
	r = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if z == r {
		f = r
		goto b
	}
	L = Fn15176(m, z)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn15994(m, d, L)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		f = r
		goto b
	}
c:
	f = 1
b:
	m.G0 = j + 16
	return f
e:
	f = 0
	goto b
g:
	n = h
	o = i
	d = k
	e = l
	goto d
h:
	Fn15026(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn15027(m, 8968196, v, 8613939)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = b
	Fn15028(m, 57, 252, 8909657, j)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto e
l:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if t != 97 {
		goto n
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if u != 99 {
		goto o
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	p = D
i:
	if p != 0 {
		goto g
	}
	if i == 0 {
		n = h
		o = c
		d = k
		e = c
		goto d
	}
	v = 55
	goto h
k:
	C = Fn28015(m, 8445725, b+1)
	a = m.M
	if C != 0 {
		goto g
	}
	if h == 0 {
		n = c
		o = i
		d = c
		e = l
		goto d
	}
	v = 44
	goto h
n:
	p = 97 - t
	goto i
o:
	p = 99 - u
	goto i
a:
	return 0
m:
	q = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y == q {
		f = q
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(y)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+8))
	J = Fn15994(m, e, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		f = q
		goto b
	}
	goto f
	goto f
}
func Fn19678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var p, b, q, d, r, g, c, s, t, u, v, w, h, x, y, z int32
	var A, B, C, D, E, F, G, H, I, J, K, L, N, O, e, P int32
	var Q, R, S, i, T, f, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, j, aj, k, l, n, ak, al, o int32
	_, _, _, _, _, _, _, _, _ = y, D, F, K, U, X, Z, ae, ag
	p = m.G0
	b = p - 16
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = Fn17133(m, q, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	g = 0
	if d == g {
		f = g
		goto b
	}
	c = Fn14499(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
g:
	Fn15026(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15027(m, 8983353, 248, 8866123)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 9, 524295, h, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = c
b:
	U = Fn14297(m, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn14500(m, f)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	o = 0
h:
	m.G0 = b + 16
	return o
a:
	return 0
c:
	ak = Fn19674(m, l0, 2, 8720238, n, l, l3, l4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	o = ak
	goto h
i:
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if aj != 0 {
		goto j
	}
	k = 9134332
k:
	l = c
	n = k
	goto c
d:
	Fn14500(m, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	j = 0
	l = j
	n = j
	goto c
l:
	Z = Fn15030(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = Fn14306(m, d, ab+24, e)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn15031(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn14297(m, d)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if e == ac {
		goto i
	}
	goto d
e:
	X = Fn14297(m, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto d
m:
	y = Fn15030(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = Fn14306(m, d, A, 24)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn15031(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if B != 24 {
		goto e
	}
	F = Fn15030(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	I = Fn18122(m, b+12, b, b+8, b+4)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn15031(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if I <= 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = N + O
	P = Fn14501(m, c, e+24)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto l
	}
	Fn15026(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn15027(m, 8983353, 269, 8866123)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 9, 524295, i, i)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = c
	goto b
f:
	t = Fn14501(m, c, 24)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto m
	}
	goto g
j:
	k = 9134417
	goto k
}
func Fn19785(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, s, t, b, f, o, h, c, u, p, I, J, i, j, v, w int32
	var d, K, L, x, e, y, g, z, k, A, B, q, C, l, n, N int32
	var D, O, E, P, F, Q, G, H int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = 16
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = int32(uint32(r) >> (uint(s) % 32))
	f = r
	o = t
	h = int32(uint32(t) >> (uint(s) % 32))
	c = l1
	u = 3
	p = 5
	for {
		I = *(*int32)(unsafe.Add(a, uint32(c+12)))
		J = *(*int32)(unsafe.Add(a, uint32(c)))
		i = -1
		j = 65535
		v = (J + (h&(b^i) + o + b&f)) & j
		w = 1
		d = v<<(uint(w)%32) | int32(uint32(v)>>15)
		K = *(*int32)(unsafe.Add(a, uint32(c+8)))
		L = *(*int32)(unsafe.Add(a, uint32(c+4)))
		x = (L + h + f&(d^i) + b&d) & j
		e = x<<2 | int32(uint32(x)>>14)
		y = (K + f + b&(e^i) + d&e) & j
		g = y<<3 | int32(uint32(y)>>13)
		z = (I + b + d&(g^i) + g&e) & j
		k = z<<5 | int32(uint32(z)>>11)
		A = c + 16
		B = p - w
		if B != 0 {
			b = k
			f = g
			o = d
			h = e
			c = A
			p = B
			continue
		}
		q = u - 1
		if q != 0 {
			if q == 2 {
				C = 6
			} else {
				C = 5
			}
			l = 63
			n = 2
			N = *(*int32)(unsafe.Add(a, uint32(l1+k&l<<(uint(n)%32))))
			D = N + d
			O = *(*int32)(unsafe.Add(a, uint32(l1+D&l<<(uint(n)%32))))
			E = O + e
			P = *(*int32)(unsafe.Add(a, uint32(l1+E&l<<(uint(n)%32))))
			F = P + g
			Q = *(*int32)(unsafe.Add(a, uint32(l1+F&l<<(uint(n)%32))))
			b = Q + k
			f = F
			o = D
			h = E
			c = A
			u = q
			p = C
			continue
		}
		break
		break
	}
	G = 65535
	H = 16
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g&G | k<<(uint(H)%32)
	*(*int32)(unsafe.Add(a, uint32(l0))) = d&G | e<<(uint(H)%32)
	return
}
func Fn19999(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, p, q, r, s, j, t, u, v, d, w, x, y, z, A, e int32
	var B, C, D, f, E, F, G, H, g, h, b, I int32
	var k, l, n, o, c int64
	_ = C
	i = 0
	if l0 != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, _consts[92]))
	if r != 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, _consts[94]))
	G = m.T0[F].(func(*base.Module, int32) int32)(m, 40)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = G
g:
	if g != 0 {
		b = g
		goto c
	}
	h = 0
d:
	return h
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	I = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(I)
	return b
e:
	p = Fn19943(m, l0, 40)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		g = p
		goto g
	}
a:
	return 0
f:
	s = *(*int32)(unsafe.Add(a, _consts[93]))
	j = m.T0[s].(func(*base.Module, int32) int32)(m, 40)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[95]))
	if uint32(u) <= 39 {
		goto h
	}
i:
	k = *(*int64)(unsafe.Add(a, _consts[96]))
	if k <= 0 {
		goto b
	}
	l = base.I64_extend_i32_s(j)
	n = int64(*(*uint32)(unsafe.Add(a, _consts[97])))
	if k-l <= n {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = 0
b:
	v = *(*int32)(unsafe.Add(a, _consts[94]))
	d = m.T0[v].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if d == 0 {
		h = i
		goto d
	}
	x = *(*int32)(unsafe.Add(a, _consts[99]))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[97]))
	e = y + A
	*(*int32)(unsafe.Add(a, _consts[97])) = e
	B = *(*int32)(unsafe.Add(a, _consts[100]))
	if uint32(B) < uint32(e) {
		goto k
	}
l:
	C = 25704452
	D = *(*int32)(unsafe.Add(a, _consts[101]))
	f = D + 1
	*(*int32)(unsafe.Add(a, _consts[101])) = f
	E = *(*int32)(unsafe.Add(a, _consts[102]))
	if uint32(E) < uint32(f) {
		goto m
	}
n:
	b = d
	goto c
h:
	*(*int32)(unsafe.Add(a, _consts[95])) = 40
	goto i
j:
	*(*int32)(unsafe.Add(a, _consts[98])) = 1
	o = *(*int64)(unsafe.Add(a, _consts[103]))
	if o == 0 {
		goto b
	}
	if n < o-l {
		goto b
	}
	h = i
	goto d
k:
	*(*int32)(unsafe.Add(a, _consts[100])) = e
	goto l
m:
	*(*int32)(unsafe.Add(a, _consts[102])) = f
	goto n
}
func Fn20377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, d, o, p, q, g, b, e, h, r, C, D, i, E, F, ai int32
	var aj, G, H, ak, f, I, J, j, al, s, t, u, K, am, an, L int32
	var k, v, N, ao, ap, O, P, w, Q, R, S, x, T, aq, ar, U int32
	var V, W, X, Y, Z, aa, l, as, at, y, z, A, ab, au, av, ac int32
	var ad, B, ae, af, n, aw, ag, c, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG, aH, aI int32
	ah = m.G0
	d = ah - 80
	m.G0 = d
	if l2 == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = Fn20122(m, q, o, g)
	a = m.M
	if b == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if e == 0 {
		goto b
	}
	h = 0
h:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h+o))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h+e))))
	if r == C {
		goto i
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[104]))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[104]))))
	if ai != aj {
		goto j
	}
k:
	h = h + 1
	goto h
a:
	m.G0 = d + 80
	return 0
b:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(b)+40)))
	*(*uint16)(unsafe.Add(a, uint32(d)+56)) = uint16(aG)
	Fn20406(m, p, 1, b+38, d+8)
	a = m.M
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(d)+56)))
	*(*uint16)(unsafe.Add(a, uint32(b)+40)) = uint16(aH)
	aI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aI | 16
	goto a
f:
	ax = ag & 65531
	*(*uint16)(unsafe.Add(a, uint32(c)+55)) = uint16(ax)
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(c)+50)))
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn20406(m, p, ay+1, az, c)
	a = m.M
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(c)+55)))
	aB = aA | 128
	*(*uint16)(unsafe.Add(a, uint32(c)+55)) = uint16(aB)
	aC = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	*(*uint16)(unsafe.Add(a, uint32(b)+38)) = uint16(aE)
	aF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aF | 16
	goto a
j:
	G = 0
	H = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if G < H {
		goto l
	}
m:
	n = 0
n:
	if n == 0 {
		goto b
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(n)+55)))
	ag = aw
	c = n
	goto f
i:
	if r != 0 {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if D == 0 {
		goto b
	}
	i = D
o:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(i)+55)))
	if E&3 == 2 {
		ag = E
		c = i
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if F != 0 {
		i = F
		goto o
	}
	goto b
l:
	ak = *(*int32)(unsafe.Add(a, uint32(q)+16))
	f = G
p:
	I = base.B2i32(uint32(f) < 2)
	J = ak + (f^I)<<4
	j = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if g == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(J)))
	s = al
	t = g
q:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if u == K {
		goto r
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[104]))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[104]))))
	if am != an {
		goto s
	}
t:
	L = 1
	s = s + L
	t = t + L
	goto q
d:
	af = f + 1
	if af != H {
		f = af
		goto p
	}
	goto m
c:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if O == 0 {
		goto u
	}
	P = O
	w = e + 1
	Q = 0
v:
	R = (Q + P&223) * -1640531535
	S = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if S != 0 {
		P = S
		w = w + 1
		Q = R
		goto v
	}
	x = R
w:
	T = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if T != 0 {
		goto x
	}
	V = j + 28
	W = j + 32
y:
	X = 25704900
	Y = *(*int32)(unsafe.Add(a, uint32(V)))
	if Y == 0 {
		B = X
		goto e
	}
	Z = W
	aa = Y
z:
	l = *(*int32)(unsafe.Add(a, uint32(Z)))
	as = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if x != as {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(l)+12))
	y = at
	z = e
A:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if A == ab {
		goto B
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[104]))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[104]))))
	if au != av {
		goto g
	}
C:
	ac = 1
	y = y + ac
	z = z + ac
	goto A
s:
	if I != f {
		goto d
	}
	k = 0
D:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[105]))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k+g))))
	if v == N {
		goto E
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[104]))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[104]))))
	if ao != ap {
		goto d
	}
F:
	k = k + 1
	goto D
r:
	if u != 0 {
		goto t
	}
	goto c
E:
	if v != 0 {
		goto F
	}
	goto c
u:
	x = 0
	goto w
x:
	aq = *(*int32)(unsafe.Add(a, uint32(j)+24))
	ar = base.I32_rem_u_s(x, aq)
	U = T + ar<<3
	V = U
	W = U + 4
	goto y
e:
	ae = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if ae != 0 {
		n = ae
		goto n
	}
	goto d
G:
	B = X
	goto e
g:
	ad = aa - 1
	if ad != 0 {
		Z = l
		aa = ad
		goto z
	}
	goto G
B:
	if A != 0 {
		goto C
	}
	B = l
	goto e
}
func Fn20426(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, d, r, s, t, u, i, v, w, x, e, y, z, A, B int32
	var C, f, D, E, F, g, G, H, j, I, b, c, J int32
	var k, l, n, o, h int64
	_ = E
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < 0 {
		goto e
	}
	d = 7
	r = Fn19928(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		c = d
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[92]))
	if t != 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, _consts[94]))
	j = m.T0[H].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if j == 0 {
		c = d
		goto b
	}
	b = j
d:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	c = 0
b:
	J = m.G0
	m.G0 = J + 32
	return c
e:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
f:
	u = *(*int32)(unsafe.Add(a, _consts[93]))
	i = m.T0[u].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[95]))
	if uint32(w) <= 23 {
		goto g
	}
h:
	k = *(*int64)(unsafe.Add(a, _consts[96]))
	if k <= 0 {
		goto c
	}
	l = base.I64_extend_i32_s(i)
	n = int64(*(*uint32)(unsafe.Add(a, _consts[97])))
	if k-l <= n {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = 0
c:
	x = *(*int32)(unsafe.Add(a, _consts[94]))
	e = m.T0[x].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if e == 0 {
		c = d
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[99]))
	A = m.T0[z].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[97]))
	f = A + C
	*(*int32)(unsafe.Add(a, _consts[97])) = f
	D = *(*int32)(unsafe.Add(a, _consts[100]))
	if uint32(D) < uint32(f) {
		goto j
	}
k:
	E = 25704452
	F = *(*int32)(unsafe.Add(a, _consts[101]))
	g = F + 1
	*(*int32)(unsafe.Add(a, _consts[101])) = g
	G = *(*int32)(unsafe.Add(a, _consts[102]))
	if uint32(g) <= uint32(G) {
		b = e
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[102])) = g
	b = e
	goto d
g:
	*(*int32)(unsafe.Add(a, _consts[95])) = 24
	goto h
i:
	*(*int32)(unsafe.Add(a, _consts[98])) = 1
	o = *(*int64)(unsafe.Add(a, _consts[103]))
	if o == 0 {
		goto c
	}
	if n < o-l {
		goto c
	}
	c = d
	goto b
j:
	*(*int32)(unsafe.Add(a, _consts[100])) = f
	goto k
}
func Fn20474(m *base.Module, l0 int32) {
	a := m.M
	var f, b, g, h, i, j, k, l, c, n, d, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J int32
	var e, K int64
	_, _, _ = k, z, B
	f = m.G0
	b = f + -64
	m.G0 = b
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	K = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(K)
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	k = Fn20440(m, f+-56, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
	if n != 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn20062(m, H, c, I, 0, 14054)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
f:
	m.G0 = b - -64
	return
a:
	return
e:
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if d == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if uint32(o) <= uint32(c) {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+348))
	if uint32(p) <= uint32(c) {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+352))
	if uint32(c) < uint32(r) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	*(*int32)(unsafe.Add(a, uint32(d)+336)) = c
b:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn20064(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto f
c:
	v = *(*int32)(unsafe.Add(a, _consts[92]))
	if v != 0 {
		goto h
	}
i:
	D = *(*int32)(unsafe.Add(a, _consts[106]))
	m.T0[D].(func(*base.Module, int32))(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
d:
	t = *(*int32)(unsafe.Add(a, uint32(d)+528))
	if t == 0 {
		goto c
	}
	Fn19923(m, d, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = c
	goto b
h:
	w = *(*int32)(unsafe.Add(a, _consts[99]))
	x = m.T0[w].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 25704416
	A = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[97])) = A - x
	B = 25704452
	C = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = C - 1
	goto i
}
func Fn20593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, k, b, c, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, h, D, i, E, e, F, d, G, j, H, I int32
	var J, K, f int32
	_, _ = x, z
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	if g&1 != 0 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(l) <= uint32(b) {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+348))
	if uint32(n) <= uint32(b) {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+352))
	if uint32(b) < uint32(p) {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = b
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = 0
c:
	if l3 != 0 {
		goto i
	}
	e = l2
j:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = Fn19943(m, F, 16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = d
	if d == 0 {
		goto k
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+13)))
	K = J | 4
	*(*uint16)(unsafe.Add(a, uint32(l1)+13)) = uint16(K)
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	f = 1
f:
	return f
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = 0
	k = g & 254
	*(*uint8)(unsafe.Add(a, uint32(l1)+15)) = uint8(k)
	goto c
d:
	t = *(*int32)(unsafe.Add(a, _consts[92]))
	if t != 0 {
		goto l
	}
m:
	B = *(*int32)(unsafe.Add(a, _consts[106]))
	m.T0[B].(func(*base.Module, int32))(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
e:
	r = *(*int32)(unsafe.Add(a, uint32(c)+528))
	if r == 0 {
		goto d
	}
	Fn19923(m, c, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
h:
	o = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = b
	goto b
a:
	return 0
l:
	u = *(*int32)(unsafe.Add(a, _consts[99]))
	v = m.T0[u].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 25704416
	y = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[97])) = y - v
	z = 25704452
	A = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = A - 1
	goto m
i:
	h = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = Fn20579(m, D, l2, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if i == 0 {
		f = h
		goto f
	}
	e = i
	goto j
k:
	j = 0
	if e == j {
		f = j
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn20387(m, H, e, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return 0
}
func Fn20647(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, G, g, H, I, h, i, j, J, k, K, L, N, O, b, P int32
	var f, Q, t, l, u, n, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, v, ah, o, ai, aj, p, q, ak, w, x int32
	var r, y, s, al, am, z, A, an, ao, ap, aq, ar, as, B, at, C int32
	var au, D, E, e, av, F, d int32
	var aw int64
	c = 0
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aw = int64(*(*uint16)(unsafe.Add(a, uint32(l1)+52)))
	g = Fn19930(m, aw+1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = g
	if g != 0 {
		goto j
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if ap != 0 {
		d = c
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aq != 0 {
		d = c
		goto a
	}
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+87)) = uint8(ar)
	as = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if 0 < as {
		goto k
	}
l:
	B = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+308)) = uint16(B)
	at = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = at + 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if C == B {
		d = c
		goto a
	}
	Fn19984(m, C, 8397351, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 7
	E = *(*int32)(unsafe.Add(a, uint32(D)+168))
	if E == 0 {
		d = c
		goto a
	}
	e = E
m:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 7
	av = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = av + 1
	F = *(*int32)(unsafe.Add(a, uint32(e)+168))
	if F != 0 {
		e = F
		goto m
	}
	d = c
a:
	return d
d:
	return 0
j:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+52)))
	if I != 0 {
		goto n
	}
	z = c
	A = g
o:
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(A+z))) = uint8(an)
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d = ao
	goto a
n:
	h = 8
	i = c
	j = 0
p:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = int32(*(*int16)(unsafe.Add(a, uint32(J+j))))
	if 0 <= k {
		goto q
	}
	if k == -1 {
		q = 68
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	O = *(*int32)(unsafe.Add(a, uint32(N+h)))
	b = O
b:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	f = P
r:
	switch f - 139 {
	case 0:
		goto s
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 32, 34, 35, 36, 37:
		goto c
	case 29:
		goto t
	case 31:
		goto u
	case 33:
		goto v
	case 38:
		goto f
	case 39:
		goto w
	default:
	}
	if f == 36 {
		goto x
	}
c:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(b)+5)))
	if af&1056 != 0 {
		goto y
	}
	if f == 176 {
		goto z
	}
A:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	o = ah
g:
	p = base.I32_extend8_s(o)
h:
	q = p
e:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	w = 65
	x = base.I32_extend8_s(q)
	if x <= w {
		goto B
	}
	r = x
C:
	if 67 <= r {
		goto D
	}
	y = r
E:
	*(*uint8)(unsafe.Add(a, uint32(ak+i))) = uint8(y)
	s = i + 1
	al = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+52)))
	if uint32(s) < uint32(al) {
		h = h + 16
		i = s
		j = j + 2
		goto p
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	z = s
	A = am
	goto o
q:
	K = *(*int32)(unsafe.Add(a, uint32(G)+4))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K+k*12)+5)))
	q = L
	goto e
x:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aj = Fn20481(m, ai, 0)
	a = m.M
	p = base.I32_extend8_s(aj)
	goto h
f:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	b = ae
	goto b
v:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ac != 88 {
		goto c
	}
	goto f
w:
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	aa = int32(*(*int16)(unsafe.Add(a, uint32(b)+32)))
	ab = *(*int32)(unsafe.Add(a, uint32(Z+aa<<4+8)))
	b = ab
	goto b
s:
	U = *(*int32)(unsafe.Add(a, uint32(b)+20))
	V = *(*int32)(unsafe.Add(a, uint32(U)+20))
	W = *(*int32)(unsafe.Add(a, uint32(V+8)))
	b = W
	goto b
i:
	u = 68
	n = int32(*(*int16)(unsafe.Add(a, uint32(b)+32)))
	if n < 0 {
		o = u
		goto g
	}
	R = int32(*(*int16)(unsafe.Add(a, uint32(l)+34)))
	if R <= n {
		o = u
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)+4))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S+n*12)+5)))
	p = base.I32_extend8_s(T)
	goto h
u:
	t = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if t == 0 {
		goto c
	}
	l = t
	goto i
t:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	l = Q
	goto i
y:
	ag = *(*int32)(unsafe.Add(a, uint32(b+12)))
	b = ag
	goto b
z:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if v != 176 {
		f = v
		goto r
	}
	goto A
B:
	r = w
	goto C
D:
	y = 67
	goto E
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+296)) = 1
	goto l
}
func Fn20936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, b, u, v, g, w, c, d, e, l, n, x, o, p, q, y int32
	var h, i, j, r, z, A, s, t, k, B, C, D, E, F, G, H int32
	var I, J, K int32
	_, _ = F, H
	if l1 == 186 {
		goto c
	}
	f = l3 + 1
	b = Fn19930(m, base.I64_extend_i32_s(f))
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	if f != 0 {
		goto e
	}
f:
	if l3 != 0 {
		goto g
	}
h:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	w = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[107]))))
	if w < 0 {
		goto i
	}
j:
	if l4 == 0 {
		goto k
	}
	h = b
	i = l4
l:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if j == r {
		goto m
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[104]))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[104]))))
	s = z - A
	if s != 0 {
		k = s
		goto b
	}
n:
	t = 1
	h = h + t
	i = i + t
	goto l
c:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	return 0
a:
	return 0
d:
	Fn20064(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return 7
e:
	base.MemoryFill(m, b, int32(0), f)
	goto f
g:
	base.MemoryCopy(m, b, l2, l3)
	goto h
i:
	if g == 91 {
		goto o
	}
	c = g
p:
	d = 1
	e = b
q:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d+b))))
	if c == l {
		goto r
	}
	o = l
	p = d
s:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(o)
	q = 1
	d = p + q
	e = e + q
	goto q
o:
	c = 93
	goto p
t:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(y)
	goto j
r:
	n = d + 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b+n))))
	if x != c {
		goto t
	}
	o = c
	p = n
	goto s
b:
	*(*int32)(unsafe.Add(a, uint32(l5))) = k
	B = *(*int32)(unsafe.Add(a, _consts[92]))
	if B != 0 {
		goto u
	}
v:
	J = *(*int32)(unsafe.Add(a, _consts[106]))
	m.T0[J].(func(*base.Module, int32))(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return 0
k:
	k = 1
	goto b
m:
	if j != 0 {
		goto n
	}
	k = 0
	goto b
u:
	C = *(*int32)(unsafe.Add(a, _consts[99]))
	D = m.T0[C].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 25704416
	G = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[97])) = G - D
	H = 25704452
	I = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = I - 1
	goto v
}
func Fn21030(m *base.Module, l0 int32) {
	a := m.M
	var j, k, d, b, e, f, l, n, o, p, q, r, s, t, u, v int32
	var w, x, g, c, h, i, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V int32
	_, _, _, _, _, _ = s, u, E, G, P, R
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if d != 0 {
		goto c
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g != 0 {
		goto e
	}
f:
	K = *(*int32)(unsafe.Add(a, _consts[92]))
	if K != 0 {
		goto g
	}
h:
	T = *(*int32)(unsafe.Add(a, _consts[106]))
	m.T0[T].(func(*base.Module, int32))(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
i:
	V = m.G0
	m.G0 = V + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = d
j:
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if f != 0 {
		goto k
	}
l:
	o = *(*int32)(unsafe.Add(a, _consts[92]))
	if o != 0 {
		goto m
	}
n:
	w = *(*int32)(unsafe.Add(a, _consts[106]))
	m.T0[w].(func(*base.Module, int32))(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if e != 0 {
		b = e
		goto j
	}
	goto d
k:
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.T0[f].(func(*base.Module, int32))(m, l)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto l
	}
a:
	return
m:
	p = *(*int32)(unsafe.Add(a, _consts[99]))
	q = m.T0[p].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 25704416
	t = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[97])) = t - q
	u = 25704452
	v = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = v - 1
	goto n
e:
	c = g
o:
	h = *(*int32)(unsafe.Add(a, uint32(c)+44))
	i = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if i != 0 {
		goto p
	}
q:
	A = *(*int32)(unsafe.Add(a, _consts[92]))
	if A != 0 {
		goto r
	}
s:
	I = *(*int32)(unsafe.Add(a, _consts[106]))
	m.T0[I].(func(*base.Module, int32))(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if h != 0 {
		c = h
		goto o
	}
	if l0 == 0 {
		goto i
	}
	goto f
p:
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.T0[i].(func(*base.Module, int32))(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto q
r:
	B = *(*int32)(unsafe.Add(a, _consts[99]))
	C = m.T0[B].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 25704416
	F = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[97])) = F - C
	G = 25704452
	H = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = H - 1
	goto s
g:
	L = *(*int32)(unsafe.Add(a, _consts[99]))
	N = m.T0[L].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 25704416
	Q = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[97])) = Q - N
	R = 25704452
	S = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = S - 1
	goto h
}
func Fn21090(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var u, v, n, E, g, o, w, p, F, x, y, z, d, q, G, A int32
	var i, e, H, r, f, j, s, t, I, k, J, B, h, C, K, L int32
	var N, O, b, c, D, l int32
	var P, Q int64
	u = 0
	v = 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if l1&v == u {
		goto e
	}
	if n != 0 {
		w = n
		goto f
	}
	o = v
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	w = o
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	F = *(*int32)(unsafe.Add(a, uint32(g)+12))
	P = *(*int64)(unsafe.Add(a, uint32(g)+24))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = w - 1
	z = 32768
	if z <= l3 {
		goto h
	}
	d = l3
i:
	q = Fn21244(m, F, P, x, y, 48, l2, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(p)+28))
	if A <= 0 {
		l = q
		goto b
	}
	if q != 0 {
		l = q
		goto b
	}
	i = u
	e = A
j:
	H = *(*int32)(unsafe.Add(a, uint32(p)+32))
	r = *(*int32)(unsafe.Add(a, uint32(H+i<<2)))
	if r <= 0 {
		goto k
	}
	f = 0
	j = f
	s = f
l:
	if d <= j {
		b = f
		c = e
		goto a
	}
	t = j + 1
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l2+j))))
	if uint32(I) < 192 {
		goto m
	}
	if d <= t {
		b = f
		c = e
		goto a
	}
	k = t
n:
	J = int32(*(*int8)(unsafe.Add(a, uint32(k+l2))))
	if -65 < J {
		goto o
	}
	B = k + 1
	if d != B {
		k = B
		goto n
	}
	if s+1 != r {
		b = f
		c = e
		goto a
	}
	h = d
d:
	C = s + 1
	if C != r {
		j = h
		s = C
		goto l
	}
	if h == 0 {
		b = f
		c = e
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Q = *(*int64)(unsafe.Add(a, uint32(g)+24))
	L = Fn21244(m, K, Q, x, y, base.I32_extend8_s(i+49), l2, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)+28))
	b = L
	c = O
a:
	D = i + 1
	if c <= D {
		l = b
		goto b
	}
	if b == 0 {
		i = D
		e = c
		goto j
	}
	l = b
b:
	return l
e:
	o = n + 1
	goto g
h:
	d = z
	goto i
c:
	return 0
k:
	b = 0
	c = e
	goto a
m:
	h = t
	goto d
o:
	h = k
	goto d
}
func Fn21136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	a := m.M
	var o, y, z, p, q, A, k, r, e, g, B, C, D, s, E, F int32
	var b, t, u, c, l, v, h, G, H, I, J, d, w, f, K, L int32
	var x, N int32
	var O, n, i, j, P int64
	o = 0
	y = m.G0
	m.G0 = y - 32
	z = m.G0
	if z < o {
		goto f
	}
	p = l1 + 40
	q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if q <= 0 {
		goto g
	}
	O = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	k = p
	r = o
	e = q
h:
	g = *(*int32)(unsafe.Add(a, uint32(k)))
	B = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if B != 0 {
		b = e
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(g)+24))
	if n == O {
		goto d
	}
	if l2 == 0 {
		b = e
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if C == 0 {
		goto i
	}
	if n <= l3 {
		b = e
		goto a
	}
d:
	D = *(*int32)(unsafe.Add(a, uint32(g)+16))
	s = m.T0[D].(func(*base.Module, int32, int32, int32, int64) int32)(m, l0, g, l2, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto j
	}
	if s != 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	b = F
a:
	t = r + 1
	if t < b {
		k = k + 4
		r = t
		e = b
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if b < 2 {
		f = u
		goto e
	}
	c = u
	l = l1 + 44
	v = b - 1
l:
	h = *(*int32)(unsafe.Add(a, uint32(l)))
	G = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if G != 0 {
		d = c
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if H != 0 {
		goto c
	}
	i = *(*int64)(unsafe.Add(a, uint32(h)+24))
	j = *(*int64)(unsafe.Add(a, uint32(c)+24))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if I == 0 {
		goto m
	}
	if i < j {
		d = c
		goto b
	}
	if j < i {
		goto c
	}
n:
	J = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if J != 0 {
		d = c
		goto b
	}
c:
	d = h
b:
	w = v - 1
	if w != 0 {
		c = d
		l = l + 4
		v = w
		goto l
	}
	f = d
e:
	K = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = K
	P = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = P
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = L
	x = 0
o:
	N = m.G0
	m.G0 = N + 32
	return x
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	f = A
	goto e
i:
	if n < l3 {
		goto d
	}
	b = e
	goto a
j:
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	x = s
	goto o
m:
	if j < i {
		d = c
		goto b
	}
	if j <= i {
		goto n
	}
	goto c
	goto c
}
func Fn21328(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, d, r, s, t, u, h, v, w, x, e, y, z, A, B int32
	var C, f, D, E, F, g, G, H, i, I, b, j, J, c, K int32
	var k, l, n, o int64
	_ = E
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < 0 {
		goto e
	}
	d = 7
	r = Fn19928(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		c = d
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[92]))
	if t != 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, _consts[94]))
	i = m.T0[H].(func(*base.Module, int32) int32)(m, 1360)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if i == 0 {
		c = d
		goto b
	}
	b = i
d:
	j = 0
	base.MemoryFill(m, b, j, int32(1360))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J
	c = j
b:
	K = m.G0
	m.G0 = K + 32
	return c
e:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
f:
	u = *(*int32)(unsafe.Add(a, _consts[93]))
	h = m.T0[u].(func(*base.Module, int32) int32)(m, 1360)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[95]))
	if uint32(w) <= 1359 {
		goto g
	}
h:
	k = *(*int64)(unsafe.Add(a, _consts[96]))
	if k <= 0 {
		goto c
	}
	l = base.I64_extend_i32_s(h)
	n = int64(*(*uint32)(unsafe.Add(a, _consts[97])))
	if k-l <= n {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = 0
c:
	x = *(*int32)(unsafe.Add(a, _consts[94]))
	e = m.T0[x].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if e == 0 {
		c = d
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[99]))
	A = m.T0[z].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[97]))
	f = A + C
	*(*int32)(unsafe.Add(a, _consts[97])) = f
	D = *(*int32)(unsafe.Add(a, _consts[100]))
	if uint32(D) < uint32(f) {
		goto j
	}
k:
	E = 25704452
	F = *(*int32)(unsafe.Add(a, _consts[101]))
	g = F + 1
	*(*int32)(unsafe.Add(a, _consts[101])) = g
	G = *(*int32)(unsafe.Add(a, _consts[102]))
	if uint32(g) <= uint32(G) {
		b = e
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[102])) = g
	b = e
	goto d
g:
	*(*int32)(unsafe.Add(a, _consts[95])) = 1360
	goto h
i:
	*(*int32)(unsafe.Add(a, _consts[98])) = 1
	o = *(*int64)(unsafe.Add(a, _consts[103]))
	if o == 0 {
		goto c
	}
	if n < o-l {
		goto c
	}
	c = d
	goto b
j:
	*(*int32)(unsafe.Add(a, _consts[100])) = f
	goto k
}
func Fn21452(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, S, f, i, T, z, A, b, j, U, V, W, X, B, c, C int32
	var D, E, k, l, F, n, o, p, G, H, q, I, Y, d, J, K int32
	var L, r, s, N, t, u, v, O, P, w, Z, h, Q, aa, g, ab int32
	var ac, x, ad, ae, e, af int32
	var R, ag int64
	y = 0
	R = *(*int64)(unsafe.Add(a, uint32(l0)+1528))
	if R != -1 {
		goto j
	}
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
b:
	return -1
j:
	S = m.G0
	f = S - 16
	m.G0 = f
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if T&32 == 0 {
		goto c
	}
	b = i + 56
d:
	j = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if j == 0 {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if U&32 == 0 {
		goto e
	}
	Fn21497(m, j, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto f
	}
e:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	X = W | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(X)
	B = f + 4
	*(*int64)(unsafe.Add(a, uint32(B)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = b
	c = f + 4
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if E != 0 {
		goto k
	}
l:
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if uint32(F) <= uint32(l) {
		goto g
	}
	n = D + l<<2
	o = l
m:
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if p != 0 {
		goto n
	}
	G = o + 1
	if F != G {
		n = n + 4
		o = G
		goto m
	}
g:
	H = 0
o:
	q = H
p:
	if q == 0 {
		g = y
		goto h
	}
	I = q
q:
	Y = *(*int32)(unsafe.Add(a, uint32(I)+4))
	d = f + 4
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K == 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if L != 0 {
		goto r
	}
s:
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if uint32(N) <= uint32(s) {
		goto i
	}
	t = K + s<<2
	u = s
t:
	v = *(*int32)(unsafe.Add(a, uint32(t)))
	if v != 0 {
		goto u
	}
	O = u + 1
	if N != O {
		t = t + 4
		u = O
		goto t
	}
i:
	P = 0
v:
	w = P
w:
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	h = Z
x:
	if h != 0 {
		goto y
	}
	if w != 0 {
		I = w
		goto q
	}
	g = 0
h:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	ac = ab & 254
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(ac)
	x = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if x == 0 {
		e = g
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if ad&32 == 0 {
		e = g
		goto a
	}
	Fn21499(m, x, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto f
	}
	e = g
a:
	m.G0 = f + 16
	if e == 0 {
		goto z
	}
	if l1 != 0 {
		goto A
	}
B:
	af = *(*int32)(unsafe.Add(a, uint32(e)+216))
	return af
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if z != 0 {
		goto C
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if A == 0 {
		e = y
		goto a
	}
	b = A + 368
	goto d
C:
	b = z + 368
	goto d
f:
	return 0
k:
	k = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	if k != 0 {
		H = k
		goto o
	}
	goto l
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o + 1
	q = p
	goto p
r:
	r = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	if r != 0 {
		P = r
		goto v
	}
	goto s
u:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = u + 1
	w = v
	goto w
y:
	Q = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ag = *(*int64)(unsafe.Add(a, uint32(Q)))
	if ag != R {
		h = aa
		goto x
	}
	g = Q
	goto h
z:
	*(*int64)(unsafe.Add(a, uint32(l0)+1528)) = -1
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	return -1
A:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	goto B
}
func Fn21460(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, h, x, i, y, c, j, z, k, A, B, C, D, E, F int32
	var l, n, G, H, I, d, o, e, J, p, K, L, N, q, O, P int32
	var Q, r, s, R, t, S, T, U, u, V, W, X, f, g, Y, v int32
	var Z int32
	var aa int64
	_ = G
	w = m.G0
	b = w - 16
	m.G0 = b
	h = l1 + 224
	aa = *(*int64)(unsafe.Add(a, uint32(h)))
	if aa <= 0 {
		goto f
	}
	i = 1
g:
	if i == 0 {
		goto h
	}
i:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	if c&2097152 == 0 {
		goto j
	}
	e = c
k:
	if e&4194304 != 0 {
		goto l
	}
	if e&1 != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1+0)+192))
	if p != 0 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L)+24)))
	q = int32(uint32(N&16) >> 4)
n:
	if q == 0 {
		goto b
	}
	O = Fn21363(m, l0, 0, b+15)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	r = base.B2i32(O != 0)
o:
	s = 0
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+440)))
	if R&1 != 0 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1+4)+192))
	if t != 0 {
		goto q
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T)+24)))
	u = int32(uint32(U&16) >> 4)
r:
	if u == 0 {
		f = s
		g = 1
		goto c
	}
	V = Fn21363(m, l0, 1, b+14)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	f = base.B2i32(V != 0)
	g = X
c:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	v = (Y&g | (f | r)) & 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(v)
	if v == 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	*(*int32)(unsafe.Add(a, uint32(l1)+440)) = Z | 4194304
d:
	m.G0 = b + 16
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i = base.B2i32(0 < x)
	goto g
h:
	Fn21449(m, l0, 0)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		goto i
	}
a:
	return
j:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if j == 0 {
		d = c
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = *(*int32)(unsafe.Add(a, uint32(z)+44))
	if k == 0 {
		d = c
		goto e
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2078)))
	if A&2 != 0 {
		goto s
	}
	l = k
	n = c
t:
	G = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, int32(uint32(n&524288)>>19))
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	d = I
e:
	o = d | 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+440)) = o
	e = o
	goto k
s:
	*(*int64)(unsafe.Add(a, uint32(l0)+920)) = 2000
	Fn21769(m, l0, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+44))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	l = E
	n = F
	goto t
l:
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(J)
	goto d
b:
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(Q)
	r = 0
	goto o
m:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(p)+17)))
	q = K & 1
	goto n
p:
	f = s
	g = 1
	goto c
q:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(t)+17)))
	u = S & 1
	goto r
}
func Fn21799(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, l, c, n, o, p, q, d, e, r, s, t, f, u, v int32
	var w, x, y, z, A, g, B, C, D, h, E, i, F, G, H, I int32
	var J, K int32
	var j, L int64
	k = m.G0
	b = k - 16
	m.G0 = b
	if l0 == 0 {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if l&8 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if c != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, _consts[108]))
	if p <= 0 {
		goto b
	}
f:
	Fn21526(m, l0, 9255343, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
b:
	d = 1
	e = Fn21457(m, l0, d, d, b+15)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if e != 0 {
		goto d
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if s&1 == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	f = t & 65536
	if f != 0 {
		goto g
	}
	L = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	Fn21963(m, l0, -1, 1, L)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
h:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	if f != 0 {
		goto i
	}
	g = 8
j:
	B = A&231 | g
	*(*uint8)(unsafe.Add(a, uint32(l0)+279)) = uint8(B)
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+80)))
	D = C | 2
	*(*uint8)(unsafe.Add(a, uint32(l1)+80)) = uint8(D)
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+152)))
	if h == 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if E&8 == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if i != 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, _consts[108]))
	if H <= 0 {
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9065370
	I = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	Fn21526(m, l0, 9006936, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
a:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+152)) = uint8(K)
d:
	m.G0 = b + 16
	return e
e:
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if n <= 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[108]))
	if 0 < o {
		goto f
	}
	goto b
c:
	return 0
g:
	j = *(*int64)(unsafe.Add(a, uint32(l0)+1888))
	if 0 <= j {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+1088)) = 0
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	x = w & -3
	*(*uint8)(unsafe.Add(a, uint32(l0)+1524)) = uint8(x)
n:
	Fn21963(m, l0, 1, -1, -1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	goto h
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+1088)) = j
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	v = u | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1524)) = uint8(v)
	goto n
i:
	g = 24
	goto j
k:
	F = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if F <= 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[108]))
	if 0 < G {
		goto l
	}
	goto a
	goto a
}
func Fn21825(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, d, b, j, k, l, f, u, g, h, n, c, o, v, p, w int32
	var q, x, y, z, A, B, C, r, D, s, E, t, F, G, H, I int32
	var J, K, i int32
	e = 0
	d = m.G0
	b = d + -64
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == e {
		c = e
		goto c
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(j+k)+192))
	if l == k {
		c = e
		goto c
	}
	f = l
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(u)+4))
	h = base.B2i32(g&10 == 2)
	if g&10 == 2 {
		c = h
		goto c
	}
	if g&1 != 0 {
		c = h
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if n != 0 {
		f = n
		goto f
	}
	c = h
c:
	if c != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 9119517
	r = Fn21784(m, l0, l1, 8580673, d+-16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	if r != 0 {
		i = r
		goto e
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+152)))
	if s == 9 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if E&8 == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if t != 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, _consts[108]))
	if H <= 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 9119517
	I = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	Fn21526(m, l0, 9006936, d+-32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto d
	}
a:
	K = 9
	*(*uint8)(unsafe.Add(a, uint32(l1)+152)) = uint8(K)
j:
	i = 0
e:
	m.G0 = b - -64
	return i
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	o = Fn21784(m, l0, l1, 8960103, d+-48)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto d
	}
	if o != 0 {
		i = o
		goto e
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+152)))
	if p == 6 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if w&8 == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if q != 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, _consts[108]))
	if z <= 0 {
		goto b
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9008109
	A = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	Fn21526(m, l0, 9006936, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto d
	}
b:
	C = 6
	*(*uint8)(unsafe.Add(a, uint32(l1)+152)) = uint8(C)
	goto j
d:
	return 0
k:
	x = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if x <= 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[108]))
	if 0 < y {
		goto l
	}
	goto b
h:
	F = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if F <= 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[108]))
	if 0 < G {
		goto i
	}
	goto a
	goto a
}
func Fn22099(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, q, b, f, g, c, d, k, j, r, s, t, u, e, v, l int32
	var w, x, y, z, A, B, C, n, D, E, F, G, o, H, I, J int32
	var K, L, p, h int32
	i = 0
	q = m.G0
	b = q - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l1 == i {
		h = i
		goto b
	}
	if l2 < 0 {
		h = i
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c = *(*int32)(unsafe.Add(a, uint32(g)+32))
	d = *(*int32)(unsafe.Add(a, uint32(g)+36))
	k = b + 12
	j = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if j != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	e = 56
f:
	if d == 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1032)))
	if v&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+2024))
	if l != 0 {
		goto g
	}
h:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y <= 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	Fn21519(m, d, f, 8428661, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
a:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = B & -16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	if e != 0 {
		goto i
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g)+124)))
	D = n | 4
	*(*uint8)(unsafe.Add(a, uint32(g)+124)) = uint8(D)
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if E != 0 {
		goto c
	}
	F = n | 5
	*(*uint8)(unsafe.Add(a, uint32(g)+124)) = uint8(F)
c:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if G&1 == 0 {
		goto j
	}
k:
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e != 0 {
		goto l
	}
	p = L
m:
	h = p
b:
	m.G0 = b + 16
	return h
e:
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+36))
	t = m.T0[s].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, j, d, l1, l2, k)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		e = t
		goto f
	}
d:
	return 0
g:
	w = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if w <= 0 {
		goto a
	}
	goto h
i:
	if e != 81 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = C | 9
	goto c
j:
	o = Fn22079(m, f, d, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto d
	}
	if o == 0 {
		J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
		K = J | 1
		*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(K)
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = I & -16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	h = -1
	goto b
l:
	p = -1
	goto m
}
func Fn22282(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, p, q, c, r, b, s, g, h, t, i, u, v, j, w int32
	var x, e, k, l, y, z, f, A, B, C, D, E, n, F, G, H int32
	_ = F
	o = *(*int32)(unsafe.Add(a, uint32(l0)+792))
	if uint32(o) < uint32(l2) {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+820))
	if d != 0 {
		goto f
	}
g:
	c = Fn22250(m, l0, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	if l2 != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+824)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+820)) = c
	b = c
j:
	Fn22254(m, l0, b, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if l2 == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	h = 768
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if t&32 != 0 {
		goto k
	}
	i = base.B2i32(g&2048 == 0)
l:
	if i == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	v = Fn13342(m, u, b, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = v
d:
	j = 0
	w = Fn22261(m, l0, j, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto m
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	k = 8
	l = int32(uint32((e^base.I32_rotr(e, int32(16)))&-16711936)>>(uint(k)%32)) ^ base.I32_rotr(e, k)
	if l == 1229531648 {
		goto e
	}
	if l == 1296891946 {
		goto e
	}
	Fn22242(m, l0, 8892582)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return 0
c:
	F = Fn22261(m, l0, l2, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn22242(m, l0, 8397351)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return 0
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+824))
	if uint32(l2) <= uint32(p) {
		b = d
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+820)) = 0
	Fn22247(m, l0, d)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		goto g
	}
a:
	return 0
h:
	base.MemoryFill(m, c, int32(0), l2)
	goto i
k:
	i = base.B2i32(g&h != h)
	goto l
m:
	n = 0
n:
	return n
e:
	if l0 == 0 {
		goto b
	}
	if l1 == 0 {
		goto b
	}
	if b == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if z&16384 != 0 {
		goto b
	}
	f = Fn22252(m, l0, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if f == 0 {
		goto o
	}
	if l2 != 0 {
		goto p
	}
q:
	Fn22217(m, l0, l1, 32768, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+168)) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+164)) = l2
	D = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	*(*int32)(unsafe.Add(a, uint32(l1)+200)) = D | 32768
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E | 65536
b:
	n = 3
	goto n
o:
	Fn22234(m, l0, 8998441)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
p:
	base.MemoryCopy(m, f, b, l2)
	goto q
}
func Fn22436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var C, D, E, c, o, p, d, q, k, l, F, G, r, e, s, t int32
	var u, v, f, b, w, g, x, H, h, I, i, j, J, K, y, L int32
	var N, O, P, z, Q, A, n, R, B, S, T, U int32
	C = int32(*(*int16)(unsafe.Add(a, uint32(l2))))
	D = int32(*(*int16)(unsafe.Add(a, uint32(l3))))
	*(*int32)(unsafe.Add(a, uint32(l4))) = C - D
	E = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	c = l5 - 1
	if c == 0 {
	} else {
		o = c & 3
		if o != 0 {
			p = l4
			d = 0
			q = c
			for {
				k = p + 4
				l = 2
				F = int32(*(*int16)(unsafe.Add(a, uint32(l2+d+l))))
				G = int32(*(*int16)(unsafe.Add(a, uint32(l3+d+l))))
				*(*int32)(unsafe.Add(a, uint32(k))) = F - G
				r = q - 1
				e = d + l
				if o<<1 != e {
					p = k
					d = e
					q = r
					continue
				}
				break
				break
			}
			s = l2 + e
			t = l3 + e
			u = k
			v = r
		} else {
			s = l2
			t = l3
			u = l4
			v = c
		}
		if uint32(l5-2) < 3 {
		} else {
			f = 0
			b = u + 16
			w = v
			for {
				g = s + f
				x = 2
				H = int32(*(*int16)(unsafe.Add(a, uint32(g+x))))
				h = t + f
				I = int32(*(*int16)(unsafe.Add(a, uint32(h+x))))
				*(*int32)(unsafe.Add(a, uint32(b-12))) = H - I
				i = 8
				j = 4
				J = int32(*(*int16)(unsafe.Add(a, uint32(g+j))))
				K = int32(*(*int16)(unsafe.Add(a, uint32(h+j))))
				*(*int32)(unsafe.Add(a, uint32(b-i))) = J - K
				y = 6
				L = int32(*(*int16)(unsafe.Add(a, uint32(g+y))))
				N = int32(*(*int16)(unsafe.Add(a, uint32(h+y))))
				*(*int32)(unsafe.Add(a, uint32(b-j))) = L - N
				O = int32(*(*int16)(unsafe.Add(a, uint32(g+i))))
				P = int32(*(*int16)(unsafe.Add(a, uint32(h+i))))
				*(*int32)(unsafe.Add(a, uint32(b))) = O - P
				z = w - j
				if z != 0 {
					f = f + i
					b = b + 16
					w = z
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
		A = E + l1<<2
		n = A + 52
		R = *(*int32)(unsafe.Add(a, uint32(n)))
		B = R - 1
		*(*int32)(unsafe.Add(a, uint32(n))) = B
		if B != 0 {
		} else {
			S = *(*int32)(unsafe.Add(a, uint32(l0)+200))
			T = *(*int32)(unsafe.Add(a, uint32(l0)+264))
			U = base.I32_div_u_s(S, T)
			*(*int32)(unsafe.Add(a, uint32(n))) = U
			*(*int32)(unsafe.Add(a, uint32(A+12))) = 15044
		}
	}
	return
}
func Fn22446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var C, D, E, c, o, p, d, q, k, l, F, G, r, e, s, t int32
	var u, v, f, b, w, g, x, H, h, I, i, j, J, K, y, L int32
	var N, O, P, z, Q, A, n, R, B, S, T, U int32
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	*(*int32)(unsafe.Add(a, uint32(l4))) = C - D
	E = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	c = l5 - 1
	if c == 0 {
	} else {
		o = c & 3
		if o != 0 {
			p = l4
			d = 0
			q = c
			for {
				k = p + 4
				l = 2
				F = int32(*(*uint16)(unsafe.Add(a, uint32(l2+d+l))))
				G = int32(*(*uint16)(unsafe.Add(a, uint32(l3+d+l))))
				*(*int32)(unsafe.Add(a, uint32(k))) = F - G
				r = q - 1
				e = d + l
				if o<<1 != e {
					p = k
					d = e
					q = r
					continue
				}
				break
				break
			}
			s = l2 + e
			t = l3 + e
			u = k
			v = r
		} else {
			s = l2
			t = l3
			u = l4
			v = c
		}
		if uint32(l5-2) < 3 {
		} else {
			f = 0
			b = u + 16
			w = v
			for {
				g = s + f
				x = 2
				H = int32(*(*uint16)(unsafe.Add(a, uint32(g+x))))
				h = t + f
				I = int32(*(*uint16)(unsafe.Add(a, uint32(h+x))))
				*(*int32)(unsafe.Add(a, uint32(b-12))) = H - I
				i = 8
				j = 4
				J = int32(*(*uint16)(unsafe.Add(a, uint32(g+j))))
				K = int32(*(*uint16)(unsafe.Add(a, uint32(h+j))))
				*(*int32)(unsafe.Add(a, uint32(b-i))) = J - K
				y = 6
				L = int32(*(*uint16)(unsafe.Add(a, uint32(g+y))))
				N = int32(*(*uint16)(unsafe.Add(a, uint32(h+y))))
				*(*int32)(unsafe.Add(a, uint32(b-j))) = L - N
				O = int32(*(*uint16)(unsafe.Add(a, uint32(g+i))))
				P = int32(*(*uint16)(unsafe.Add(a, uint32(h+i))))
				*(*int32)(unsafe.Add(a, uint32(b))) = O - P
				z = w - j
				if z != 0 {
					f = f + i
					b = b + 16
					w = z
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
		A = E + l1<<2
		n = A + 52
		R = *(*int32)(unsafe.Add(a, uint32(n)))
		B = R - 1
		*(*int32)(unsafe.Add(a, uint32(n))) = B
		if B != 0 {
		} else {
			S = *(*int32)(unsafe.Add(a, uint32(l0)+200))
			T = *(*int32)(unsafe.Add(a, uint32(l0)+264))
			U = base.I32_div_u_s(S, T)
			*(*int32)(unsafe.Add(a, uint32(n))) = U
			*(*int32)(unsafe.Add(a, uint32(A+12))) = 15055
		}
	}
	return
}
func Fn22488(m *base.Module, l0 int32) {
	a := m.M
	var H, b, l, I, d, n, o, p, q, r, s, e, t, J, K, f int32
	var u, L, v, w, x, N, y, O, P, Q, g, z, R, h, i, j int32
	var A, S, T, k, B, U, C, D, E, V, F, W, X, Y, c, Z int32
	var G int64
	H = m.G0
	b = H - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	Fn22491(m, l)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	d = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if d <= 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	if n != 0 {
		goto d
	}
	o = 88
e:
	p = l0 + o
	q = l + 108
	r = l0 + 248
	if n != 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if R != 0 {
		goto b
	}
	h = d
	i = r
	j = 1
	A = 0
g:
	if A != 0 {
		c = h
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+20))
	k = T << 2
	B = b + k
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if U != 0 {
		c = h
		goto c
	}
	C = k + p
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D == 0 {
		goto h
	}
	F = D
i:
	W = *(*int32)(unsafe.Add(a, uint32(k+q)))
	Fn22402(m, l0, F, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	c = Y
c:
	if c <= j {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	h = c
	i = i + 4
	j = j + 1
	A = Z
	goto g
a:
	return
b:
	m.G0 = b + 16
	return
d:
	o = 104
	goto e
f:
	s = d
	e = r
	t = 0
j:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+24))
	f = K << 2
	u = b + f
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	if L == 0 {
		goto k
	}
	g = s
l:
	z = t + 1
	if z < g {
		s = g
		e = e + 4
		t = z
		goto j
	}
	goto b
k:
	v = f + p
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w == 0 {
		goto m
	}
	y = w
n:
	O = *(*int32)(unsafe.Add(a, uint32(f+q)))
	Fn22402(m, l0, y, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	g = Q
	goto l
m:
	x = Fn22476(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = x
	y = x
	goto n
h:
	E = Fn22476(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = E
	F = E
	goto i
}
func Fn22547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, f, d, w, x, y, z, g, h, i, e, A, B, C, D, E int32
	var F, G, H, I, j, b, k, l, n, r, J, K, o, L, p, s int32
	var N, O, c, P, t, Q, R, S, T, U, u, v int32
	if l4 <= 0 {
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		if q == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l0)+324))
			d = *(*int32)(unsafe.Add(a, uint32(l0)+456))
			w = *(*int32)(unsafe.Add(a, uint32(d)+32))
			x = *(*int32)(unsafe.Add(a, uint32(d)+28))
			y = *(*int32)(unsafe.Add(a, uint32(d)+24))
			z = *(*int32)(unsafe.Add(a, uint32(d)+20))
			g = l2
			h = l3
			i = l4
			for {
				e = g << 2
				A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
				B = *(*int32)(unsafe.Add(a, uint32(e+A)))
				C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
				D = *(*int32)(unsafe.Add(a, uint32(C+e)))
				E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				F = *(*int32)(unsafe.Add(a, uint32(E+e)))
				G = *(*int32)(unsafe.Add(a, uint32(l1)))
				H = *(*int32)(unsafe.Add(a, uint32(G+e)))
				I = *(*int32)(unsafe.Add(a, uint32(h)))
				j = B
				b = I
				k = D
				l = F
				n = H
				r = q
				for {
					J = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
					K = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
					o = K ^ 255
					L = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
					p = 2
					s = L << (uint(p) % 32)
					N = *(*int32)(unsafe.Add(a, uint32(z+s)))
					O = int32(*(*uint8)(unsafe.Add(a, uint32(f+(o-N)))))
					*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(O)
					c = 1
					P = *(*int32)(unsafe.Add(a, uint32(x+s)))
					t = J << (uint(p) % 32)
					Q = *(*int32)(unsafe.Add(a, uint32(w+t)))
					R = int32(*(*uint8)(unsafe.Add(a, uint32(f+(o-(P+Q)>>16)))))
					*(*uint8)(unsafe.Add(a, uint32(b+c))) = uint8(R)
					S = *(*int32)(unsafe.Add(a, uint32(t+y)))
					T = int32(*(*uint8)(unsafe.Add(a, uint32(f+(o-S)))))
					*(*uint8)(unsafe.Add(a, uint32(b+p))) = uint8(T)
					U = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
					*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(U)
					u = r - c
					if u != 0 {
						j = j + c
						b = b + 4
						k = k + c
						l = l + c
						n = n + c
						r = u
						continue
					}
					break
					break
				}
				v = 1
				if 2 <= i {
					g = g + v
					h = h + 4
					i = i - v
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22550(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, h, i, j, k, z, n, A, o, B, p, q, r, c, b, s int32
	var C, f, t, D, u, E, v, w, F, G, H, x, l, g, d, I int32
	var J, K, L, y int32
	if l4 <= 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if e == 0 {
		goto a
	}
	h = l2
	i = l3
	j = l4
b:
	k = h << 2
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*int32)(unsafe.Add(a, uint32(k+z)))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(A+k)))
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(B+k)))
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	r = 0
	if e != 1 {
		goto c
	}
	g = r
	d = q
d:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g+p))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(I)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g+o))))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(J)
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g+n))))
	L = 255
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(K)
e:
	y = 1
	if 2 <= j {
		h = h + y
		i = i + 4
		j = j - y
		goto b
	}
a:
	return
c:
	c = r
	b = q
f:
	s = c + p
	C = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(C)
	f = 1
	t = c + o
	D = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint8)(unsafe.Add(a, uint32(b+f))) = uint8(D)
	u = c + n
	E = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	v = 255
	*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(v)
	w = 2
	*(*uint8)(unsafe.Add(a, uint32(b+w))) = uint8(E)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(s+f))))
	*(*uint8)(unsafe.Add(a, uint32(b+4))) = uint8(F)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(t+f))))
	*(*uint8)(unsafe.Add(a, uint32(b+5))) = uint8(G)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(u+f))))
	*(*uint8)(unsafe.Add(a, uint32(b+7))) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(b+6))) = uint8(H)
	x = b + 8
	l = c + w
	if e&-2 != l {
		c = l
		b = x
		goto f
	}
	if e&1 == 0 {
		goto e
	}
	g = l
	d = x
	goto d
}
func Fn22552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, h, i, j, k, z, n, A, o, B, p, q, r, c, b, s int32
	var t, C, f, u, D, v, E, w, F, G, H, x, l, g, d, I int32
	var J, K, L, y int32
	if l4 <= 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if e == 0 {
		goto a
	}
	h = l2
	i = l3
	j = l4
b:
	k = h << 2
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*int32)(unsafe.Add(a, uint32(k+z)))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(A+k)))
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(B+k)))
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	r = 0
	if e != 1 {
		goto c
	}
	g = r
	d = q
d:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g+p))))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(I)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g+o))))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(J)
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g+n))))
	L = 255
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(K)
e:
	y = 1
	if 2 <= j {
		h = h + y
		i = i + 4
		j = j - y
		goto b
	}
a:
	return
c:
	c = r
	b = q
f:
	s = 2
	t = c + p
	C = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint8)(unsafe.Add(a, uint32(b+s))) = uint8(C)
	f = 1
	u = c + o
	D = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(b+f))) = uint8(D)
	v = c + n
	E = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	w = 255
	*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(E)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(t+f))))
	*(*uint8)(unsafe.Add(a, uint32(b+6))) = uint8(F)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(u+f))))
	*(*uint8)(unsafe.Add(a, uint32(b+5))) = uint8(G)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(v+f))))
	*(*uint8)(unsafe.Add(a, uint32(b+7))) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b+4))) = uint8(H)
	x = b + 8
	l = c + s
	if e&-2 != l {
		c = l
		b = x
		goto f
	}
	if e&1 == 0 {
		goto e
	}
	g = l
	d = x
	goto d
}
func Fn22553(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, h, i, j, k, z, n, A, o, B, p, q, r, c, b, s int32
	var C, t, u, D, v, E, w, f, F, G, H, x, l, g, d, I int32
	var J, K, L, y int32
	if l4 <= 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if e == 0 {
		goto a
	}
	h = l2
	i = l3
	j = l4
b:
	k = h << 2
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*int32)(unsafe.Add(a, uint32(k+z)))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(A+k)))
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(B+k)))
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	r = 0
	if e != 1 {
		goto c
	}
	g = r
	d = q
d:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g+p))))
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(I)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g+o))))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(J)
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g+n))))
	L = 255
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(K)
e:
	y = 1
	if 2 <= j {
		h = h + y
		i = i + 4
		j = j - y
		goto b
	}
a:
	return
c:
	c = r
	b = q
f:
	s = c + p
	C = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(C)
	t = 2
	u = c + o
	D = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(b+t))) = uint8(D)
	v = c + n
	E = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	w = 255
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(w)
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(b+f))) = uint8(E)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(s+f))))
	*(*uint8)(unsafe.Add(a, uint32(b+7))) = uint8(F)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(u+f))))
	*(*uint8)(unsafe.Add(a, uint32(b+6))) = uint8(G)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(v+f))))
	*(*uint8)(unsafe.Add(a, uint32(b+4))) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b+5))) = uint8(H)
	x = b + 8
	l = c + t
	if e&-2 != l {
		c = l
		b = x
		goto f
	}
	if e&1 == 0 {
		goto e
	}
	g = l
	d = x
	goto d
}
func Fn22554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, h, i, j, k, z, n, A, o, B, p, q, r, c, b, f int32
	var s, C, t, u, D, v, E, w, F, G, H, x, l, g, d, I int32
	var J, K, L, y int32
	if l4 <= 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if e == 0 {
		goto a
	}
	h = l2
	i = l3
	j = l4
b:
	k = h << 2
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*int32)(unsafe.Add(a, uint32(k+z)))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(A+k)))
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(B+k)))
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	r = 0
	if e != 1 {
		goto c
	}
	g = r
	d = q
d:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g+p))))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(I)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g+o))))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(J)
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g+n))))
	L = 255
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(K)
e:
	y = 1
	if 2 <= j {
		h = h + y
		i = i + 4
		j = j - y
		goto b
	}
a:
	return
c:
	c = r
	b = q
f:
	f = 1
	s = c + p
	C = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*uint8)(unsafe.Add(a, uint32(b+f))) = uint8(C)
	t = 2
	u = c + o
	D = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(b+t))) = uint8(D)
	v = c + n
	E = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	w = 255
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(E)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(s+f))))
	*(*uint8)(unsafe.Add(a, uint32(b+5))) = uint8(F)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(u+f))))
	*(*uint8)(unsafe.Add(a, uint32(b+6))) = uint8(G)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(v+f))))
	*(*uint8)(unsafe.Add(a, uint32(b+4))) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b+7))) = uint8(H)
	x = b + 8
	l = c + t
	if e&-2 != l {
		c = l
		b = x
		goto f
	}
	if e&1 == 0 {
		goto e
	}
	g = l
	d = x
	goto d
}
func Fn22585(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, f, e, v, w, x, y, z, A, B, g, h, i, j, C, D int32
	var E, F, k, l, b, n, q, G, H, d, o, I, c, r, J, K int32
	var L, s, N, O, P, Q, R, t, u int32
	if l4 <= 0 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		if p == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l0)+324))
			e = *(*int32)(unsafe.Add(a, uint32(l0)+456))
			v = *(*int32)(unsafe.Add(a, uint32(e)+32))
			w = *(*int32)(unsafe.Add(a, uint32(e)+28))
			x = *(*int32)(unsafe.Add(a, uint32(e)+24))
			y = *(*int32)(unsafe.Add(a, uint32(e)+20))
			z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
			A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
			B = *(*int32)(unsafe.Add(a, uint32(l1)))
			g = l2
			h = l3
			i = l4
			for {
				j = g << 2
				C = *(*int32)(unsafe.Add(a, uint32(z+j)))
				D = *(*int32)(unsafe.Add(a, uint32(j+A)))
				E = *(*int32)(unsafe.Add(a, uint32(j+B)))
				F = *(*int32)(unsafe.Add(a, uint32(h)))
				k = C
				l = D
				b = F
				n = E
				q = p
				for {
					G = int32(*(*int16)(unsafe.Add(a, uint32(l))))
					H = int32(*(*int16)(unsafe.Add(a, uint32(n))))
					d = 1
					o = H << (uint(d) % 32)
					I = int32(*(*int16)(unsafe.Add(a, uint32(k))))
					c = 2
					r = I << (uint(c) % 32)
					J = *(*int32)(unsafe.Add(a, uint32(y+r)))
					K = int32(*(*uint16)(unsafe.Add(a, uint32(o+(f+J<<(uint(d)%32))))))
					*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(K)
					L = *(*int32)(unsafe.Add(a, uint32(w+r)))
					s = G << (uint(c) % 32)
					N = *(*int32)(unsafe.Add(a, uint32(v+s)))
					O = int32(*(*uint16)(unsafe.Add(a, uint32(f+(L+N)>>16<<(uint(d)%32)+o))))
					*(*uint16)(unsafe.Add(a, uint32(b+c))) = uint16(O)
					P = *(*int32)(unsafe.Add(a, uint32(s+x)))
					Q = int32(*(*uint16)(unsafe.Add(a, uint32(f+P<<(uint(d)%32)+o))))
					*(*uint16)(unsafe.Add(a, uint32(b+4))) = uint16(Q)
					R = 4095
					*(*uint16)(unsafe.Add(a, uint32(b+6))) = uint16(R)
					t = q - d
					if t != 0 {
						k = k + c
						l = l + c
						b = b + 8
						n = n + c
						q = t
						continue
					}
					break
					break
				}
				u = 1
				if 2 <= i {
					g = g + u
					h = h + 4
					i = i - u
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, f, e, v, w, x, y, z, A, B, g, h, i, j, C, D int32
	var E, F, k, l, b, n, q, G, H, d, o, I, c, r, J, K int32
	var L, s, N, O, P, Q, R, t, u int32
	if l4 <= 0 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		if p == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l0)+324))
			e = *(*int32)(unsafe.Add(a, uint32(l0)+456))
			v = *(*int32)(unsafe.Add(a, uint32(e)+32))
			w = *(*int32)(unsafe.Add(a, uint32(e)+28))
			x = *(*int32)(unsafe.Add(a, uint32(e)+24))
			y = *(*int32)(unsafe.Add(a, uint32(e)+20))
			z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
			A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
			B = *(*int32)(unsafe.Add(a, uint32(l1)))
			g = l2
			h = l3
			i = l4
			for {
				j = g << 2
				C = *(*int32)(unsafe.Add(a, uint32(z+j)))
				D = *(*int32)(unsafe.Add(a, uint32(j+A)))
				E = *(*int32)(unsafe.Add(a, uint32(j+B)))
				F = *(*int32)(unsafe.Add(a, uint32(h)))
				k = C
				l = D
				b = F
				n = E
				q = p
				for {
					G = int32(*(*int16)(unsafe.Add(a, uint32(l))))
					H = int32(*(*int16)(unsafe.Add(a, uint32(n))))
					d = 1
					o = H << (uint(d) % 32)
					I = int32(*(*int16)(unsafe.Add(a, uint32(k))))
					c = 2
					r = I << (uint(c) % 32)
					J = *(*int32)(unsafe.Add(a, uint32(y+r)))
					K = int32(*(*uint16)(unsafe.Add(a, uint32(o+(f+J<<(uint(d)%32))))))
					*(*uint16)(unsafe.Add(a, uint32(b+4))) = uint16(K)
					L = *(*int32)(unsafe.Add(a, uint32(w+r)))
					s = G << (uint(c) % 32)
					N = *(*int32)(unsafe.Add(a, uint32(v+s)))
					O = int32(*(*uint16)(unsafe.Add(a, uint32(f+(L+N)>>16<<(uint(d)%32)+o))))
					*(*uint16)(unsafe.Add(a, uint32(b+c))) = uint16(O)
					P = *(*int32)(unsafe.Add(a, uint32(s+x)))
					Q = int32(*(*uint16)(unsafe.Add(a, uint32(f+P<<(uint(d)%32)+o))))
					*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(Q)
					R = 4095
					*(*uint16)(unsafe.Add(a, uint32(b+6))) = uint16(R)
					t = q - d
					if t != 0 {
						k = k + c
						l = l + c
						b = b + 8
						n = n + c
						q = t
						continue
					}
					break
					break
				}
				u = 1
				if 2 <= i {
					g = g + u
					h = h + 4
					i = i - u
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, f, e, v, w, x, y, z, A, B, g, h, i, j, C, D int32
	var E, F, k, l, b, n, q, G, H, d, o, I, c, r, J, K int32
	var L, s, N, O, P, Q, R, t, u int32
	if l4 <= 0 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		if p == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l0)+324))
			e = *(*int32)(unsafe.Add(a, uint32(l0)+456))
			v = *(*int32)(unsafe.Add(a, uint32(e)+32))
			w = *(*int32)(unsafe.Add(a, uint32(e)+28))
			x = *(*int32)(unsafe.Add(a, uint32(e)+24))
			y = *(*int32)(unsafe.Add(a, uint32(e)+20))
			z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
			A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
			B = *(*int32)(unsafe.Add(a, uint32(l1)))
			g = l2
			h = l3
			i = l4
			for {
				j = g << 2
				C = *(*int32)(unsafe.Add(a, uint32(z+j)))
				D = *(*int32)(unsafe.Add(a, uint32(j+A)))
				E = *(*int32)(unsafe.Add(a, uint32(j+B)))
				F = *(*int32)(unsafe.Add(a, uint32(h)))
				k = C
				l = D
				b = F
				n = E
				q = p
				for {
					G = int32(*(*int16)(unsafe.Add(a, uint32(l))))
					H = int32(*(*int16)(unsafe.Add(a, uint32(n))))
					d = 1
					o = H << (uint(d) % 32)
					I = int32(*(*int16)(unsafe.Add(a, uint32(k))))
					c = 2
					r = I << (uint(c) % 32)
					J = *(*int32)(unsafe.Add(a, uint32(y+r)))
					K = int32(*(*uint16)(unsafe.Add(a, uint32(o+(f+J<<(uint(d)%32))))))
					*(*uint16)(unsafe.Add(a, uint32(b+6))) = uint16(K)
					L = *(*int32)(unsafe.Add(a, uint32(w+r)))
					s = G << (uint(c) % 32)
					N = *(*int32)(unsafe.Add(a, uint32(v+s)))
					O = int32(*(*uint16)(unsafe.Add(a, uint32(f+(L+N)>>16<<(uint(d)%32)+o))))
					*(*uint16)(unsafe.Add(a, uint32(b+4))) = uint16(O)
					P = *(*int32)(unsafe.Add(a, uint32(s+x)))
					Q = int32(*(*uint16)(unsafe.Add(a, uint32(f+P<<(uint(d)%32)+o))))
					*(*uint16)(unsafe.Add(a, uint32(b+c))) = uint16(Q)
					R = 4095
					*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(R)
					t = q - d
					if t != 0 {
						k = k + c
						l = l + c
						b = b + 8
						n = n + c
						q = t
						continue
					}
					break
					break
				}
				u = 1
				if 2 <= i {
					g = g + u
					h = h + 4
					i = i - u
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, f, e, v, w, x, y, z, A, B, g, h, i, j, C, D int32
	var E, F, k, l, b, n, q, G, c, H, d, o, I, r, J, K int32
	var L, s, N, O, P, Q, R, t, u int32
	if l4 <= 0 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		if p == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l0)+324))
			e = *(*int32)(unsafe.Add(a, uint32(l0)+456))
			v = *(*int32)(unsafe.Add(a, uint32(e)+32))
			w = *(*int32)(unsafe.Add(a, uint32(e)+28))
			x = *(*int32)(unsafe.Add(a, uint32(e)+24))
			y = *(*int32)(unsafe.Add(a, uint32(e)+20))
			z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
			A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
			B = *(*int32)(unsafe.Add(a, uint32(l1)))
			g = l2
			h = l3
			i = l4
			for {
				j = g << 2
				C = *(*int32)(unsafe.Add(a, uint32(z+j)))
				D = *(*int32)(unsafe.Add(a, uint32(j+A)))
				E = *(*int32)(unsafe.Add(a, uint32(j+B)))
				F = *(*int32)(unsafe.Add(a, uint32(h)))
				k = C
				l = D
				b = F
				n = E
				q = p
				for {
					G = int32(*(*int16)(unsafe.Add(a, uint32(l))))
					c = 2
					H = int32(*(*int16)(unsafe.Add(a, uint32(n))))
					d = 1
					o = H << (uint(d) % 32)
					I = int32(*(*int16)(unsafe.Add(a, uint32(k))))
					r = I << (uint(c) % 32)
					J = *(*int32)(unsafe.Add(a, uint32(y+r)))
					K = int32(*(*uint16)(unsafe.Add(a, uint32(o+(f+J<<(uint(d)%32))))))
					*(*uint16)(unsafe.Add(a, uint32(b+c))) = uint16(K)
					L = *(*int32)(unsafe.Add(a, uint32(w+r)))
					s = G << (uint(c) % 32)
					N = *(*int32)(unsafe.Add(a, uint32(v+s)))
					O = int32(*(*uint16)(unsafe.Add(a, uint32(f+(L+N)>>16<<(uint(d)%32)+o))))
					*(*uint16)(unsafe.Add(a, uint32(b+4))) = uint16(O)
					P = *(*int32)(unsafe.Add(a, uint32(s+x)))
					Q = int32(*(*uint16)(unsafe.Add(a, uint32(f+P<<(uint(d)%32)+o))))
					*(*uint16)(unsafe.Add(a, uint32(b+6))) = uint16(Q)
					R = 4095
					*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(R)
					t = q - d
					if t != 0 {
						k = k + c
						l = l + c
						b = b + 8
						n = n + c
						q = t
						continue
					}
					break
					break
				}
				u = 1
				if 2 <= i {
					g = g + u
					h = h + 4
					i = i - u
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22892(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, d, D, E, F, G, o, H, p, c, b, f, q, g, h, i int32
	var j, r, k, s, l, t, u, v, w, e, x, y, z, A, I, B int32
	var n, J, K, L int32
	C = m.G0
	d = C - 16
	m.G0 = d
	if uint32(l1) <= 23 {
		goto a
	}
b:
	m.G0 = d + 16
	return
a:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if D&8 != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0+l1<<2)+4)) = l2
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	if o == 127 {
		goto e
	}
	n = o
f:
	J = n + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(J)
	*(*uint8)(unsafe.Add(a, uint32(l0+l1)+100)) = uint8(n)
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	L = K & 244
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(L)
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+128))
	m.T0[F].(func(*base.Module, int32, int32))(m, l0, d+12)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		goto d
	}
	return
e:
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(H)
	p = 0
g:
	c = int32(*(*int8)(unsafe.Add(a, uint32(l0)+124)))
	b = 0
	f = 127
	q = -1
h:
	g = l0 + b
	h = int32(*(*int8)(unsafe.Add(a, uint32(g+102))))
	i = int32(*(*int8)(unsafe.Add(a, uint32(g+101))))
	j = int32(*(*int8)(unsafe.Add(a, uint32(g+100))))
	r = base.B2i32(c < j) & base.B2i32(j < f)
	if r != 0 {
		goto i
	}
	k = f
j:
	s = base.B2i32(c < i) & base.B2i32(i < k)
	if s != 0 {
		goto k
	}
	l = k
l:
	t = base.B2i32(c < h) & base.B2i32(h < l)
	if t != 0 {
		goto m
	}
	u = l
n:
	if r != 0 {
		goto o
	}
	v = q
p:
	if s != 0 {
		goto q
	}
	w = v
r:
	if t != 0 {
		goto s
	}
	e = w
t:
	x = b + 3
	if x != 24 {
		b = x
		f = u
		q = e
		goto h
	}
	if e < 0 {
		B = c
		goto u
	}
	y = 1
	z = c + y
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(e+(l0+100)))) = uint8(z)
	A = p + y
	if A != 24 {
		p = A
		goto g
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	B = I
u:
	n = B + 1
	goto f
i:
	k = j
	goto j
k:
	l = i
	goto l
m:
	u = h
	goto n
o:
	v = b
	goto p
q:
	w = b + 1
	goto r
s:
	e = b + 2
	goto t
}
func Fn23125(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, r, s, t, u, v int64
	var w, d, x, y, z, b, A, B, C, c, D, E, F, e, f, G int32
	var H, g, I, J, h, K, L, i, N, O, j, P, Q, R, k, S int32
	var T, l, U, V, n, W, X, o, Y, Z int32
	_, _, _, _, _, _, _, _, _, _ = x, G, I, K, N, P, S, U, W, Y
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(w)
	d = 12
	x = Fn23033(m, l0+d, l1+d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if z != 0 {
		goto c
	}
d:
	e = 36
	base.MemoryCopy(m, l0+e, l1+e, int32(72))
	f = 108
	G = Fn26707(m, l0+f, l1+f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = 172
	I = Fn26707(m, l0+g, l1+g)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	h = 236
	K = Fn26707(m, l0+h, l1+h)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	i = 300
	N = Fn26707(m, l0+i, l1+i)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(l1)+364))
	*(*int64)(unsafe.Add(a, uint32(l0)+364)) = q
	j = 372
	P = Fn26707(m, l0+j, l1+j)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+452))
	*(*int32)(unsafe.Add(a, uint32(l0)+452)) = R
	r = *(*int64)(unsafe.Add(a, uint32(l1)+444))
	*(*int64)(unsafe.Add(a, uint32(l0)+444)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)+436))
	*(*int64)(unsafe.Add(a, uint32(l0)+436)) = s
	k = 456
	S = Fn26707(m, l0+k, l1+k)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	l = 520
	U = Fn26707(m, l0+l, l1+l)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	n = 584
	W = Fn26707(m, l0+n, l1+n)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	o = 648
	Y = Fn26707(m, l0+o, l1+o)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		t = *(*int64)(unsafe.Add(a, uint32(l1)+725))
		*(*int64)(unsafe.Add(a, uint32(l0)+725)) = t
		u = *(*int64)(unsafe.Add(a, uint32(l1)+720))
		*(*int64)(unsafe.Add(a, uint32(l0)+720)) = u
		v = *(*int64)(unsafe.Add(a, uint32(l1)+712))
		*(*int64)(unsafe.Add(a, uint32(l0)+712)) = v
		return l0
	}
a:
	return 0
c:
	b = Fn25472(m, 20)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if c != 0 {
		goto g
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b
	goto d
e:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn23103(m, b, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto f
g:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	m.T0[E].(func(*base.Module, int32))(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23131(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var u, b, v, l, w, x, y, z, A, i, c, j, h, B, n, C int32
	var D, E, F, o, G, H, I, d, e, p, f, J, q, K, L, N int32
	var O, P int32
	var r, g int64
	var s, k, t float64
	_, _, _ = A, L, O
	u = m.G0
	b = u - 384
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < v {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if l == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if x != -1 {
		goto a
	}
	if base.F64_ne(l1, l1) != 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[110]))))
	if y&1 == 0 {
		goto a
	}
	r = base.I64_reinterpret_f64(l1)
	if 9218868437227405312 < uint64(r&9223372036854775807) {
		k = math.Float64frombits(uint64(0x7ff8000000000000))
		goto e
	}
	s = math.Float64frombits(uint64(0x7ff0000000000000))
	if base.F64_eq(base.F64_abs(l1), s) != 0 {
		k = s
		goto e
	}
	if r < 0 {
		goto g
	}
	k = base.F64_floor(l1)
e:
	t = k
h:
	if base.F64_gt(l1, float64(2.147483647e+09)) != 0 {
		goto a
	}
	if base.F64_le(l1, float64(-2.147483648e+09)) != 0 {
		goto a
	}
	if base.F64_ne(l1, t) != 0 {
		goto a
	}
	Fn23130(m, l0, base.I32_trunc_sat_f64_s(l1), base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l1))>>63)), l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
d:
	m.G0 = b + 384
	return l2
f:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	Fn26696(m, l2)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto d
	}
b:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(b))) = 23897712
	A = Fn23272(m, b+4)
	a = m.M
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+148)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b + 152
	*(*uint8)(unsafe.Add(a, uint32(b)+136)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b))) = 23913396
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 23910404
	h = b + 352
	B = 17
	*(*uint8)(unsafe.Add(a, uint32(h)+10)) = uint8(B)
	n = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+8)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(h))) = 23905156
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = 9357320
	Fn23633(m, c, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Fn23654(m, D+752, b, l4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < F {
		goto c
	}
	o = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 0
	H = Fn23298(m, b, l3, l4)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if o < 0 {
		goto i
	}
	d = o >> 5
j:
	if d == 0 {
		goto c
	}
	if H == 0 {
		goto c
	}
	e = b + 368
	p = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(e))) = 23897860
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
	if d == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if J == -1 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if q == -1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d + q
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = K + d
c:
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = 24309368
	L = Fn23295(m, b, b+368, l4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	O = Fn23827(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto d
g:
	t = base.F64_ceil(l1)
	goto h
i:
	d = G
	goto j
}
func Fn23219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, p, d, q, r, s, t, u, v, w, x, y, z, A, B, j int32
	var b, C, D, E, F, k, c, e, g, G, H, I, J, K, f, h int32
	var l, L, N, n, O, P, o, Q, R, S, T, U, V int32
	_, _, _ = Q, S, U
	i = 0
	p = m.G0
	d = p - 80
	m.G0 = d
	q = Fn28015(m, 9002326, l1)
	a = m.M
	if q == i {
		b = i
		goto a
	}
	r = Fn28015(m, 8622034, l1)
	a = m.M
	if r == 0 {
		b = 1
		goto a
	}
	s = Fn28015(m, 8599041, l1)
	a = m.M
	if s == 0 {
		b = 2
		goto a
	}
	t = Fn28015(m, 8735385, l1)
	a = m.M
	if t == 0 {
		b = 3
		goto a
	}
	u = Fn28015(m, 8723467, l1)
	a = m.M
	if u == 0 {
		b = 4
		goto a
	}
	v = Fn28015(m, 9227881, l1)
	a = m.M
	if v == 0 {
		b = 5
		goto a
	}
	w = Fn28015(m, 8723460, l1)
	a = m.M
	if w == 0 {
		b = 6
		goto a
	}
	x = Fn28015(m, 8415397, l1)
	a = m.M
	if x == 0 {
		b = 9
		goto a
	}
	y = Fn28015(m, 8580882, l1)
	a = m.M
	if y == 0 {
		b = 11
		goto a
	}
	z = Fn28015(m, 8785562, l1)
	a = m.M
	if z == 0 {
		b = 12
		goto a
	}
	A = Fn28015(m, 8884260, l1)
	a = m.M
	if A == 0 {
		b = 13
		goto a
	}
	B = Fn28015(m, 8817654, l1)
	a = m.M
	if B != 0 {
		goto g
	}
	j = 15
h:
	b = j
a:
	if b != 16 {
		goto i
	}
j:
	m.G0 = d + 80
	return
g:
	j = 16
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+16))
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, l2, d+76, l4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = E
	k = 8
	c = d + k
	e = *(*int32)(unsafe.Add(a, uint32(d)+76))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24309316
	g = *(*int32)(unsafe.Add(a, uint32(d+72)))
	if g == 0 {
		goto k
	}
	if e < -1 {
		goto c
	}
	if 0&base.B2i32(e == -1) != 0 {
		goto c
	}
	if e == -1 {
		goto l
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(g+e<<1))))
	if H != 0 {
		goto c
	}
	f = e
	h = 8
d:
	if f <= 1023 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	l = h | -32
n:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f + 1
e:
	L = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = N + b<<6
	O = int32(*(*uint16)(unsafe.Add(a, uint32(n)+60)))
	if 31 < uint32(O) {
		goto f
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if uint32(P) < 32 {
		goto f
	}
	o = n + 56
	Q = Fn26720(m, o, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	S = Fn26747(m, o)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
f:
	U = Fn26714(m, c)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		goto j
	}
b:
	return
k:
	G = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(G)
	goto e
l:
	if e != -1 {
		f = e
		h = 8
		goto d
	}
	J = Fn26959(m, g)
	a = m.M
	K = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	f = J
	h = K
	goto d
c:
	I = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(I)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto e
m:
	l = h&31 | f<<5
	goto n
}
func Fn23284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, g, b, x, h, y, z, A, B, k, C, l, D, E, F, d int32
	var i, n, o, e, f, G, p, q, r, H, s, t, I, J, u, K int32
	var v, L, w, j int32
	c = 0
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	if c < g {
		j = c
		goto a
	}
	if l0 == l2 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	if b == 0 {
		j = c
		goto a
	}
	if l1 != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	h = x - b
	if h < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = h
	y = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = y + b
	d = h
	i = g
c:
	if 0 < i {
		goto d
	}
	if b <= 0 {
		goto d
	}
	n = 84
	o = 4
	e = 0
	f = c
f:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if p != 0 {
		goto g
	}
	q = l0 + o
h:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	H = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if s != 0 {
		goto i
	}
	t = l2 + o
j:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1+t+e))))
	*(*uint16)(unsafe.Add(a, uint32(q+d<<1+e))) = uint16(I)
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if p != 0 {
		goto k
	}
	u = l0 + n
l:
	K = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	if s != 0 {
		goto m
	}
	v = l2 + n
n:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(r+v+f))))
	*(*uint8)(unsafe.Add(a, uint32(u+d+f))) = uint8(L)
	w = f + 1
	if b != w {
		e = e + 2
		f = w
		goto f
	}
d:
	j = b
a:
	return j
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	return 0
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if l1 != z {
		goto o
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if B != 0 {
		goto p
	}
	k = 40
q:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	l = C + l1
	if !(k-l < b) {
		*(*int32)(unsafe.Add(a, uint32(l0)+128)) = l1 + b
		d = l
		i = g
		goto c
	}
o:
	D = Fn23280(m, l0, l1, b, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)))
	d = D
	i = F
	goto c
p:
	k = A
	goto q
r:
	return 0
g:
	q = G
	goto h
i:
	t = H
	goto j
k:
	u = J
	goto l
m:
	v = K
	goto n
}
func Fn23584(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, d, e, t, b, I, u, J, i, K, aI, L, v, w, c, N int32
	var j, O, aJ, P, aK, k, aL, aM, Q, R, S, aN, T, U, f, x int32
	var y, l, V, W, g, n, X, Y, Z, aa, aO, aP, ab, ac, aQ, aR int32
	var ad, z, ae, af, A, ag, ah, ai, aj, ak, al, aS, aT, am, an, B int32
	var o, aU, ao, C, p, aV, ap, aq, aW, ar, aX, aY, as, D, at, q int32
	var au, E, av, aZ, aw, ax, ay, az, aA, aB, F, h, G, r, aC, a0 int32
	var aD, aE, s, a1, aF, aG, a2 int32
	var a3, aH int64
	if l2 <= 2 {
		goto f
	}
	aX = int32(*(*int16)(unsafe.Add(a, uint32(l1)+2)))
	aY = int32(*(*int16)(unsafe.Add(a, uint32(l0)+2)))
	as = aX - aY
	D = int32(*(*int16)(unsafe.Add(a, uint32(l1))))
	if D <= 0 {
		goto g
	}
	at = 4
	q = l0 + as<<2 + at
	au = 0
	E = l1 + at
	av = D
h:
	aZ = *(*int32)(unsafe.Add(a, uint32(q)))
	a3 = int64(*(*uint32)(unsafe.Add(a, uint32(E))))
	aH = base.I64_extend_i32_u(au) + a3*base.I64_extend_i32_u(l2)
	aw = 268435455
	ax = aZ - base.I32_wrap_i64(aH)&aw
	*(*int32)(unsafe.Add(a, uint32(q))) = ax & aw
	ay = base.I32_wrap_i64(int64(uint64(aH)>>28)) + int32(uint32(ax)>>31)
	az = 4
	aA = av - 1
	if aA != 0 {
		q = q + az
		au = ay
		E = E + az
		av = aA
		goto h
	}
	aB = ay
i:
	F = as + D
	h = int32(*(*int16)(unsafe.Add(a, uint32(l0))))
	if F < h {
		goto j
	}
k:
	if 0 < h {
		goto l
	}
	if h != 0 {
		goto a
	}
b:
	a2 = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(a2)
a:
	return
f:
	if l2 <= 0 {
		goto a
	}
	H = l2
m:
	d = int32(*(*int16)(unsafe.Add(a, uint32(l0)+2)))
	e = int32(*(*int16)(unsafe.Add(a, uint32(l1)+2)))
	if e < d {
		goto n
	}
	T = e
	U = d
o:
	f = int32(*(*int16)(unsafe.Add(a, uint32(l1))))
	if f <= 0 {
		goto c
	}
	x = base.I32_extend16_s(U)
	y = base.I32_extend16_s(T)
	l = 0
	if f != 1 {
		goto p
	}
	ag = l
	ah = l
q:
	ai = 2
	aj = ah << (uint(ai) % 32)
	ak = 4
	al = aj + (l0 + (y-x)<<(uint(ai)%32) + ak)
	aS = *(*int32)(unsafe.Add(a, uint32(al)))
	aT = *(*int32)(unsafe.Add(a, uint32(l1+ak+aj)))
	am = aS - (ag + aT)
	*(*int32)(unsafe.Add(a, uint32(al))) = am & 268435455
	an = am
r:
	if 0 <= an {
		goto c
	}
	B = 2
	o = y<<(uint(B)%32) + f<<(uint(B)%32) - x<<(uint(B)%32) + l0 + 4
s:
	aU = *(*int32)(unsafe.Add(a, uint32(o)))
	ao = aU - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao & 268435455
	if ao < 0 {
		o = o + 4
		goto s
	}
c:
	C = int32(*(*int16)(unsafe.Add(a, uint32(l0))))
	if 0 < C {
		goto t
	}
	if C != 0 {
		goto d
	}
u:
	aW = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(aW)
d:
	ar = H - 1
	if ar != 0 {
		H = ar
		goto m
	}
	goto a
v:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	t = d - e
	b = int32(*(*int16)(unsafe.Add(a, uint32(l0))))
	I = t + b
	if 128 < I {
		goto v
	}
	if b <= 0 {
		goto e
	}
	if b&3 == 0 {
		goto w
	}
	u = 2
	J = b & 3
	i = l0 + b<<(uint(u)%32)
	K = J
x:
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i+(d<<(uint(u)%32)-e<<(uint(u)%32))))) = aI
	L = K - 1
	if L != 0 {
		i = i - 4
		K = L
		goto x
	}
	v = b - J
y:
	if uint32(b) < 4 {
		goto e
	}
	w = 2
	c = v<<(uint(w)%32) + l0 - 12
	N = v + 4
z:
	j = c + (d<<(uint(w)%32) - e<<(uint(w)%32))
	O = 12
	aJ = *(*int32)(unsafe.Add(a, uint32(c+O)))
	*(*int32)(unsafe.Add(a, uint32(j+O))) = aJ
	P = 8
	aK = *(*int32)(unsafe.Add(a, uint32(c+P)))
	*(*int32)(unsafe.Add(a, uint32(j+P))) = aK
	k = 4
	aL = *(*int32)(unsafe.Add(a, uint32(c+k)))
	*(*int32)(unsafe.Add(a, uint32(j+k))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aM
	Q = N - k
	if k < Q {
		c = c - 16
		N = Q
		goto z
	}
e:
	R = t << 2
	if R != 0 {
		goto A
	}
B:
	S = d - t
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(S)
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(I)
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	T = aN
	U = S
	goto o
w:
	v = b
	goto y
A:
	base.MemoryFill(m, l0+4, int32(0), R)
	goto B
p:
	V = 2
	W = 8
	g = y<<(uint(V)%32) - x<<(uint(V)%32) + l0 + W
	n = l1 + W
	X = l
	Y = l
C:
	Z = 4
	aa = g - Z
	aO = *(*int32)(unsafe.Add(a, uint32(aa)))
	aP = *(*int32)(unsafe.Add(a, uint32(n-Z)))
	ab = aO - (X + aP)
	ac = 268435455
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab & ac
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	ad = 31
	z = aQ - (aR + int32(uint32(ab)>>(uint(ad)%32)))
	*(*int32)(unsafe.Add(a, uint32(g))) = z & ac
	ae = int32(uint32(z) >> (uint(ad) % 32))
	af = 8
	A = Y + 2
	if f&32766 != A {
		g = g + af
		n = n + af
		X = ae
		Y = A
		goto C
	}
	if f&1 == 0 {
		an = z
		goto r
	}
	ag = ae
	ah = A
	goto q
t:
	p = C
D:
	aV = *(*int32)(unsafe.Add(a, uint32(l0+p&65535<<2)))
	if aV != 0 {
		goto d
	}
	ap = 1
	aq = p - ap
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(aq)
	if ap < base.I32_extend16_s(p) {
		p = aq
		goto D
	}
	goto u
g:
	aB = 0
	goto i
j:
	G = aB
	r = F<<2 + l0 + 4
	aC = F
E:
	if G == 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	aD = a0 - G
	*(*int32)(unsafe.Add(a, uint32(r))) = aD & 268435455
	aE = aC + 1
	if aE < h {
		G = int32(uint32(aD) >> 31)
		r = r + 4
		aC = aE
		goto E
	}
	goto k
l:
	s = h
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+s&65535<<2)))
	if a1 != 0 {
		goto a
	}
	aF = 1
	aG = s - aF
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(aG)
	if aF < base.I32_extend16_s(s) {
		s = aG
		goto F
	}
	goto b
	goto b
}
func Fn23671(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, t, u, e, g, h, c, v, i, j, w, k, x, l, d int32
	var n, y, z, A, o, p, f, q, r, B int32
	s = m.G0
	b = s - 48
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(h)
	c = l0 + 16
	if c != e {
		goto e
	}
	i = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	j = g << 2
	if j != 0 {
		goto f
	}
g:
	if h&255 == 0 {
		goto b
	}
	Fn25474(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(x)
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l1 + 16
	if l != d {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	n = k << 2
	if n != 0 {
		goto i
	}
j:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if y == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn25474(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(p)
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = b + 16
	if f != q {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = d
	r = o << 2
	if r != 0 {
		goto l
	}
m:
	if p&255 == 0 {
		goto d
	}
	Fn25474(m, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	m.G0 = b + 48
	return
e:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	goto b
f:
	base.MemoryCopy(m, i, c, j)
	goto g
a:
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	goto c
i:
	base.MemoryCopy(m, c, d, n)
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = f
	goto d
l:
	base.MemoryCopy(m, d, q, r)
	goto m
}
func Fn23945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bS, c, bT, bU, t, bV, bW, bX, bY, bZ, F, b0, G, b1, d, l int32
	var b, i, H, aj, I, J, ak, b2, K, al, am, an, ao, ap, aq, e int32
	var f, ar, b3, as, b4, at, b5, au, b6, av, b7, aw, b8, ax, b9, ay int32
	var ca, u, az, cb, cc, cd, ce, aA, v, w, aB, aC, aD, L, aE, cf int32
	var N, aF, cg, ch, j, aG, aH, ci, aI, aJ, cj, aK, aL, ck, aM, aN int32
	var cl, aO, x, aP, aQ, aR, aS, aT, aU, O, aV, cm, aW, P, aX, aY int32
	var aZ, a0, n, Q, a1, o, p, R, a2, a3, a4, k, a5, a6, a7, S int32
	var a8, T, U, cn, a9, ba, bb, bc, bd, be, y, g, h, bf, co, bg int32
	var cp, bh, cq, bi, cr, bj, cs, bk, ct, bl, cu, z, cv, bm, bn, cw int32
	var V, cx, bo, W, cy, A, bp, bq, br, cz, bs, cA, cB, X, Y, Z int32
	var bt, bu, aa, cC, ab, bv, bw, cD, cE, cF, cG, bx, cH, q, by, bz int32
	var B, cI, cJ, cK, cL, ac, r, ad, C, bA, bB, bC, D, cM, ae, cN int32
	var bD, bE, cO, bF, bG, bH, cP, cQ, E, bI, bJ, bK, bL, cR, bM, af int32
	var bN, bO, ag, s, bP, ah, cS, bQ, cT, cU, cV, cW, cX, ai int32
	var cY, bR, cZ int64
	bS = m.G0
	c = bS - 32
	m.G0 = c
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = bT - bU + 1
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if bV != 0 {
		goto e
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bW != 1 {
		goto e
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if bX&112 != 0 {
		goto e
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if t <= bY {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	bZ = *(*int32)(unsafe.Add(a, uint32(l3)))
	ai = bZ | 1024
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = ai
a:
	m.G0 = c + 32
	return
e:
	F = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = F | 4096
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = t - b0
	if G <= 0 {
		goto l
	}
	cY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c))) = cY
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bR
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b1
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cZ
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = d - G
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_wrap_i64(bR) - G
	b = l0 + 9
	i = d - l
	if i <= 0 {
		goto m
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cd + i
	ce = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = ce | 2048
	aA = 1
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if v <= aA {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	if l < 0 {
		goto c
	}
	w = aA
o:
	if i == 1 {
		n = b
		Q = w
		a1 = 0
		goto p
	}
	aB = d + (l ^ -1)
	aC = 3
	aD = aB & aC
	if uint32(aC) <= uint32(i-2) {
		goto q
	}
	aS = b
	aT = w
r:
	aU = aD
	O = aS
	aV = aT
s:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if cm != 0 {
		goto t
	}
	P = aV
u:
	aX = 1
	aY = aU - aX
	if aY != 0 {
		aU = aY
		O = O + aX
		aV = P
		goto s
	}
	aZ = P
v:
	a0 = i - 1
	n = b + a0
	Q = aZ
	a1 = a0
p:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	p = i - a1
	R = p - 1
	if R == 0 {
		goto w
	}
	bn = R << 2
	cw = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[111])))
	V = int32(uint32(cw*int32(uint32(o)>>(uint(R)%32))) >> 17)
	cx = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[112])))
	if V*cx != o {
		goto x
	}
	bo = Q
y:
	W = int32(uint32(V*6554) >> 16)
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(W*-10+V)+uint32(_consts[113]))))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bo + cy
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if A <= 0 {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	bp = 1 - p
	if A-bp <= 0 {
		goto b
	}
	bq = 1
	br = 2
	cz = *(*int32)(unsafe.Add(a, uint32(bp<<(uint(br)%32))+uint32(_consts[112])))
	bs = p << (uint(br) % 32)
	cA = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[112])))
	cB = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[111])))
	X = n + bq
	Y = l0 + 9
	Z = A - bq
	bt = W
z:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	aa = int32(uint32(int32(uint32(bu)>>(uint(p)%32))*cB) >> 17)
	cC = (bu-aa*cA)*cz + bt
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(cC)
	if Z <= 0 {
		goto b
	}
	ab = 1
	bv = Y + ab
	*(*uint8)(unsafe.Add(a, uint32(bv))) = uint8(aa)
	bw = Z - ab
	if 0 < p+bw {
		X = X + ab
		Y = bv
		Z = bw
		bt = aa
		goto z
	}
b:
	cE = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cE == 0 {
		goto d
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = cF | 32
d:
	cG = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn23946(m, l0, c, cG, l3)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bx&32 != 0 {
		goto A
	}
B:
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if t < cH {
		goto C
	}
D:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if cU != 0 {
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cV != 1 {
		goto a
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if cW&112 != 0 {
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l3)))
	ai = cX | 1024
	goto g
l:
	if F&32 == 0 {
		goto a
	}
	ai = F | 12288
	goto g
m:
	H = l0 + 9
	if b != H {
		goto E
	}
F:
	cb = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cb == 0 {
		goto d
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = cc | 2080
	goto d
E:
	if d <= 0 {
		goto i
	}
	aj = d & 7
	if aj == 0 {
		goto G
	}
	I = b
	J = H
	ak = aj
H:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(b2)
	K = 1
	al = I + K
	am = J + K
	an = ak - K
	if an != 0 {
		I = al
		J = am
		ak = an
		goto H
	}
	ao = al
	ap = am
	aq = d & -8
I:
	if uint32(d) < 8 {
		goto i
	}
	e = ao
	f = ap
	ar = aq + 8
J:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(b3)
	as = 1
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(e+as))))
	*(*uint8)(unsafe.Add(a, uint32(f+as))) = uint8(b4)
	at = 2
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(e+at))))
	*(*uint8)(unsafe.Add(a, uint32(f+at))) = uint8(b5)
	au = 3
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(e+au))))
	*(*uint8)(unsafe.Add(a, uint32(f+au))) = uint8(b6)
	av = 4
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(e+av))))
	*(*uint8)(unsafe.Add(a, uint32(f+av))) = uint8(b7)
	aw = 5
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(e+aw))))
	*(*uint8)(unsafe.Add(a, uint32(f+aw))) = uint8(b8)
	ax = 6
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(e+ax))))
	*(*uint8)(unsafe.Add(a, uint32(f+ax))) = uint8(b9)
	ay = 7
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(e+ay))))
	*(*uint8)(unsafe.Add(a, uint32(f+ay))) = uint8(ca)
	u = 8
	az = ar - u
	if u < az {
		e = e + u
		f = f + u
		ar = az
		goto J
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	goto F
G:
	ao = b
	ap = H
	aq = d
	goto I
q:
	j = b
	aG = w
	aH = aB & -4
K:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ci != 0 {
		goto L
	}
	aJ = aG
M:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	if cj != 0 {
		goto N
	}
	aL = aJ
O:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(j+2))))
	if ck != 0 {
		goto P
	}
	aN = aL
Q:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(j+3))))
	if cl != 0 {
		goto R
	}
	x = aN
S:
	aP = 4
	aQ = j + aP
	aR = aH - aP
	if aR != 0 {
		j = aQ
		aG = x
		aH = aR
		goto K
	}
	if aD == 0 {
		aZ = x
		goto v
	}
	aS = aQ
	aT = x
	goto r
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ch = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(ch)
	goto d
c:
	cg = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = cg | 32
	goto j
T:
	if v == 1 {
		goto c
	}
	if 0 < d {
		goto U
	}
V:
	if v == 0 {
		goto j
	}
	goto c
n:
	if l < 0 {
		goto T
	}
	w = v
	goto o
U:
	L = b
	aE = d + 1
W:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if cf != 0 {
		goto X
	}
	N = 1
	aF = aE - N
	if N < aF {
		L = L + N
		aE = aF
		goto W
	}
	goto V
X:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto c
L:
	aI = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = aI
	aJ = aI
	goto M
N:
	aK = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = aK
	aL = aK
	goto O
P:
	aM = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = aM
	aN = aM
	goto Q
R:
	aO = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = aO
	x = aO
	goto S
t:
	aW = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = aW
	P = aW
	goto u
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	cD = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(cD)
	goto b
w:
	if 5 <= uint32(o) {
		goto Y
	}
	if o == 0 {
		goto Z
	}
	a4 = 3
aa:
	*(*int32)(unsafe.Add(a, uint32(l2))) = a4
Z:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k <= 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	a5 = l0 + 9
	a6 = k & 7
	if a6 == 0 {
		goto ab
	}
	a7 = n
	S = a5
	a8 = a6
ac:
	T = 1
	U = a7 + T
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(cn)
	a9 = S + T
	ba = a8 - T
	if ba != 0 {
		a7 = U
		S = a9
		a8 = ba
		goto ac
	}
	bb = U
	bc = a9
	bd = k & -8
ad:
	if uint32(k) < 8 {
		goto b
	}
	be = bd + 8
	y = 0
ae:
	g = bc + y
	h = bb + y
	bf = 1
	co = int32(*(*uint8)(unsafe.Add(a, uint32(h+bf))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(co)
	bg = 2
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(h+bg))))
	*(*uint8)(unsafe.Add(a, uint32(g+bf))) = uint8(cp)
	bh = 3
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(h+bh))))
	*(*uint8)(unsafe.Add(a, uint32(g+bg))) = uint8(cq)
	bi = 4
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(h+bi))))
	*(*uint8)(unsafe.Add(a, uint32(g+bh))) = uint8(cr)
	bj = 5
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(h+bj))))
	*(*uint8)(unsafe.Add(a, uint32(g+bi))) = uint8(cs)
	bk = 6
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(h+bk))))
	*(*uint8)(unsafe.Add(a, uint32(g+bj))) = uint8(ct)
	bl = 7
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(h+bl))))
	*(*uint8)(unsafe.Add(a, uint32(g+bk))) = uint8(cu)
	z = 8
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(h+z))))
	*(*uint8)(unsafe.Add(a, uint32(g+bl))) = uint8(cv)
	bm = be - z
	if z < bm {
		be = bm
		y = y + z
		goto ae
	}
	goto b
Y:
	a2 = 5
	if o != a2 {
		goto af
	}
	a3 = Q + a2
ag:
	a4 = a3
	goto aa
af:
	a3 = 7
	goto ag
ab:
	bb = n
	bc = a5
	bd = k
	goto ad
x:
	bo = 1
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(l3))) = bx | 8192
	goto B
C:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	by = 1
	bz = 0
	B = q + by
	if B <= 1 {
		goto ah
	}
	if q <= 49 {
		goto ai
	}
	ac = q
aj:
	r = int32(*(*uint8)(unsafe.Add(a, _consts[114])))
	ad = 1
	C = b + ac - ad
	bA = r + C
	bB = by - r
	bC = bB + ad
	if bC == ad {
		goto ak
	}
	if uint32(B) <= 49 {
		goto al
	}
	bD = B
am:
	if ac == 0 {
		goto an
	}
	bE = 2
	cO = *(*int32)(unsafe.Add(a, uint32(bC<<(uint(bE)%32))+uint32(_consts[112])))
	bF = 0
	bG = bF - bB
	bH = bG << (uint(bE) % 32)
	cP = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[112])))
	cQ = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[111])))
	E = C
	bI = bF
ao:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	bK = int32(uint32(int32(uint32(bJ)>>(uint(bG)%32))*cQ) >> 17)
	bL = E + r
	if uint32(bL) <= uint32(b+bD-1) {
		goto ap
	}
aq:
	bM = (bJ - bK*cP) * cO
	af = E - 1
	if uint32(b) <= uint32(af) {
		E = af
		bI = bM
		goto ao
	}
	bN = af
	bO = bM
ar:
	ag = bO
	s = bN + r
k:
	if uint32(s) < uint32(b) {
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(ag)
	bP = s - 1
	if uint32(bP) < uint32(b) {
		goto f
	}
	ah = bP
as:
	cS = 0
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(cS)
	bQ = ah - 1
	if uint32(b) <= uint32(bQ) {
		ah = bQ
		goto as
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cT - 1
	goto D
ah:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	cJ = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	cK = cI * cJ
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cK)
	goto f
ai:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[116]))))
	ac = cL
	goto aj
ak:
	if uint32(C) < uint32(b) {
		ag = bz
		s = bA
		goto k
	}
	D = C
at:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*uint8)(unsafe.Add(a, uint32(D+r))) = uint8(cM)
	ae = D - 1
	if uint32(b) <= uint32(ae) {
		D = ae
		goto at
	}
	bN = ae
	bO = bz
	goto ar
al:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[114]))))
	bD = cN
	goto am
an:
	ag = 0
	s = bA
	goto k
ap:
	cR = bK + bI
	*(*uint8)(unsafe.Add(a, uint32(bL))) = uint8(cR)
	goto aq
}
func Fn24147(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, A, B, C, D, p, E, F, G, H, I, q, b, J, i, e int32
	var c, r, s, K, g, t, L, N, O, j, k, u, v, l, w, x int32
	var P, y, z, d, n, Q, R, S, T, h, o, U int32
	f = 0
	A = m.G0
	m.G0 = A - 32
	B = m.G0
	if B < f {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < C {
		h = f
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if D == 2 {
		goto d
	}
	p = l0 + 148
	E = Fn26563(m, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto d
	}
	Fn24144(m, l0, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = H
	Fn26564(m, p)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
g:
	b = 0
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b < J {
		h = b
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if i == 0 {
		d = b
		goto c
	}
	e = int32(*(*int16)(unsafe.Add(a, uint32(l0)+140)))
	if e <= 0 {
		d = b
		goto c
	}
	if 4 <= uint32(e) {
		goto h
	}
	u = b
	v = f
i:
	l = i + v<<2
	w = u
	x = e & 3
j:
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	y = w + base.B2i32(P != 0)
	z = x - 1
	if z != 0 {
		l = l + 4
		w = y
		x = z
		goto j
	}
	d = y
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if n == 0 {
		h = d
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+36))
	S = m.T0[R].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto k
	}
	h = d + 1
b:
	o = h
e:
	U = m.G0
	m.G0 = U + 32
	return o
f:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if q <= 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	o = 0
	goto e
a:
	return 0
h:
	c = i
	r = b
	s = f
l:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	g = 0
	t = 4
	L = *(*int32)(unsafe.Add(a, uint32(c+t)))
	N = *(*int32)(unsafe.Add(a, uint32(c+8)))
	O = *(*int32)(unsafe.Add(a, uint32(c+12)))
	j = r + base.B2i32(K != g) + base.B2i32(L != g) + base.B2i32(N != g) + base.B2i32(O != g)
	k = s + t
	if e&32764 != k {
		c = c + 16
		r = j
		s = k
		goto l
	}
	if e&3 == 0 {
		d = j
		goto c
	}
	u = j
	v = k
	goto i
k:
	o = d + 2
	goto e
}
func Fn24246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, v, b, w, h, x, y, i, j, k, z, A, e, B, p, C int32
	var q, D, l, d, f, n, g, E, F, G, H, I, J, c, r, s int32
	var t, u, K, L, N, O, P int32
	_ = O
	o = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = w + int32(uint32(l2)>>12)&1048574
	x = int32(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	i = h + 4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	j = o
	k = x | y<<16
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+28))
	e = m.T0[A].(func(*base.Module, int32, int32) int32)(m, l0, l3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if 0 <= e {
		goto d
	}
	t = j
	u = k
e:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+48))
	m.T0[L].(func(*base.Module, int32, int32, int32))(m, l0, t, l3)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	O = Fn23438(m, b+16)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		m.G0 = b + 32
		return u
	}
b:
	return 0
d:
	p = b + 16
	if 65536 <= e {
		goto f
	}
	q = e
g:
	D = Fn26132(m, p, q)
	a = m.M
	l = D
h:
	if l < 2 {
		c = k
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = int32(*(*int16)(unsafe.Add(a, uint32(d))))
	n = f & 65535
	if f < 0 {
		goto i
	}
	if uint32(f) <= 16447 {
		goto j
	}
	if uint32(f) <= 32703 {
		goto k
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	c = I | J<<16
a:
	r = 1
	s = j + r
	if l&r != 0 {
		j = s
		k = c
		goto c
	}
	t = s
	u = c
	goto e
f:
	C = Fn26132(m, p, (int32(uint32(e)>>10)+55232)&65535)
	a = m.M
	if C&1 == 0 {
		l = 0
		goto h
	}
	q = e&1023 | 56320
	goto g
i:
	g = n & 32767
	if uint32(g) < 16384 {
		c = g
		goto a
	}
	if g == 32767 {
		F = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
		G = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
		c = F | G<<16
		goto a
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	c = E | g<<16 - 1073741824
	goto a
j:
	c = int32(uint32(n)>>6) - 1
	goto a
k:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	c = H | n<<10&33488896 - 16842752
	goto a
}
func Fn24529(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, z, k, A, u, B, C, D, E, F, v, G, H, I, J, K int32
	var d, e, l, L, b, n, N, O, P, i, o, Q, R, S, p, T int32
	var U, w, V, f, g, q, W, c, r, X, Y, Z, j, s, aa, ab int32
	var ac, t, ad, ae, x, af, h, ag int32
	y = m.G0
	m.G0 = y - 32
	z = m.G0
	if z < 0 {
		goto j
	}
	k = 1
	if l0 == l1 {
		h = k
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = 4
	B = *(*int32)(unsafe.Add(a, uint32(A-u)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(D-u)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if C != F {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+20))
	J = m.T0[I].(func(*base.Module, int32, int32) int32)(m, v, G)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	if J != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if d|e == 0 {
		goto d
	}
	if d == 0 {
		goto a
	}
	if e == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	L = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if l != L {
		goto a
	}
	if l <= 0 {
		goto d
	}
	b = 0
k:
	n = 0
	if b < n {
		i = n
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if N <= b {
		i = n
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = *(*int32)(unsafe.Add(a, uint32(O+b<<2)))
	i = P
e:
	o = 0
	if b < o {
		p = o
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if Q <= b {
		p = o
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	S = *(*int32)(unsafe.Add(a, uint32(R+b<<2)))
	p = S
f:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+20))
	w = m.T0[U].(func(*base.Module, int32, int32) int32)(m, i, p)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	if w == 0 {
		goto l
	}
m:
	if w != 0 {
		goto a
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if f|g == 0 {
		h = k
		goto b
	}
	if f == 0 {
		goto a
	}
	if g == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	W = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if q != W {
		goto a
	}
	if q <= 0 {
		h = k
		goto b
	}
	c = 0
n:
	r = 0
	if c < r {
		j = r
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if X <= c {
		j = r
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+c<<2)))
	j = Z
g:
	s = 0
	if c < s {
		t = s
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aa <= c {
		t = s
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+c<<2)))
	t = ac
h:
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	x = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, j, t)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	if x == 0 {
		goto o
	}
i:
	if x == 0 {
		h = 1
		goto b
	}
a:
	h = 0
b:
	ag = m.G0
	m.G0 = ag + 32
	return h
j:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
l:
	if b != l-1 {
		b = b + 1
		goto k
	}
	goto m
o:
	if c != q-1 {
		c = c + 1
		goto n
	}
	goto i
	goto i
}
func Fn24614(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, h, f, g, o, z, d, e, i, c, p, A, q, r, B, s int32
	var j, C, t, u, v, w, k, l, x, D, y, b int32
	n = -1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == f {
		b = n
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = g + h
	if f < 0 {
		goto b
	}
c:
	d = h + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	e = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	i = e & 255
	if 0 <= e {
		goto d
	}
	c = 65533
	if d == f {
		b = c
		goto a
	}
	if 4294967264 <= uint32(e) {
		goto e
	}
	if uint32(e) < 4294967234 {
		b = c
		goto a
	}
	l = d
	x = i & 31
f:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l+g))))
	y = (D ^ -128) & 255
	if 63 < uint32(y) {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l + 1
	b = x<<6 | y
a:
	return b
b:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if z == 0 {
		b = n
		goto a
	}
	goto c
d:
	return i
e:
	if uint32(e) <= 4294967279 {
		goto g
	}
	if 4294967284 < uint32(e) {
		b = c
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d+g))))
	B = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(r)>>4))+uint32(_consts[117]))))
	s = i - 240
	if int32(uint32(B)>>(uint(s)%32))&1 == 0 {
		b = c
		goto a
	}
	j = h + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = j
	if j == f {
		b = c
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j+g))))
	t = C ^ -128
	if 63 < uint32(t&255) {
		b = c
		goto a
	}
	u = r&63 | s<<6
	v = j
	w = t
h:
	k = v + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = k
	if k == f {
		b = c
		goto a
	}
	l = k
	x = w&255 | u<<6
	goto f
g:
	p = i & 15
	A = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[118]))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d+g))))
	if int32(uint32(A)>>(uint(int32(uint32(q)>>5))%32))&1 == 0 {
		b = c
		goto a
	}
	u = p
	v = d
	w = q & 63
	goto h
}
func Fn24701(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, c, u, v, k, w, x, y, d, z, A, B, C, D, E int32
	var F, G, H, I, e, J, K, L, f, g, l, n, N, o, O, h int32
	var p, q, i, P, Q, R, r, S, j, T, U, s int32
	t = m.G0
	b = t - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if c != 0 {
		goto c
	}
d:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+348)) = k
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+104))
	m.T0[x].(func(*base.Module, int32, int32))(m, l1, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = Fn12170(m, l1, 23917656, 23894368, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if d != 0 {
		goto e
	}
f:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+92))
	m.T0[E].(func(*base.Module, int32, int32))(m, l1, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+120))
	m.T0[H].(func(*base.Module, int32, int32))(m, l1, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if e != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if f != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	q = l1
j:
	i = Fn12170(m, q, 23917656, 23894368, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+156))
	r = m.T0[R].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	j = Fn25472(m, 16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if j == 0 {
		goto k
	}
	Fn24675(m, j, l0+284, r, b+12)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	s = j
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+348)) = s
b:
	m.G0 = b + 16
	return
c:
	Fn24674(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn24939(m, c)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		goto d
	}
a:
	return
e:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+264))
	m.T0[B].(func(*base.Module, int32, int32))(m, d, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto f
g:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	m.T0[K].(func(*base.Module, int32))(m, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto h
i:
	g = 0
m:
	l = g + f
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		goto n
	}
o:
	o = g + 4
	if o != 152 {
		g = o
		goto m
	}
	Fn25474(m, f)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = h
	p = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	if p == h {
		goto b
	}
	q = p
	goto j
n:
	Fn26018(m, n)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	goto o
k:
	s = 0
	goto l
}
func Fn25235(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, e, l, n, o, d, f, p, g, q, r, h, s, t, u int32
	var v, w, x, i, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, j, R, S, T, U, c int32
	_, _, _, _ = v, J, P, T
	k = m.G0
	b = k - 16
	m.G0 = b
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if e&1 != 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = base.I32_extend16_s(e)
	if d < 0 {
		goto g
	}
	f = d >> 5
h:
	if f == 0 {
		goto c
	}
	p = d & 30
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(p)
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	h = m.T0[r].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, h, l1, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch x {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
d:
	I = 123
	*(*uint16)(unsafe.Add(a, uint32(b)+10)) = uint16(I)
	J = Fn26695(m, l1, b+10, 0, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn27026(m, l1, L, 10, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = 44
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(O)
	P = Fn26695(m, l1, b+12, 0, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j != 2147483647 {
		goto k
	}
e:
	S = 125
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(S)
	T = Fn26695(m, l1, b+14, 0, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	c = l1
b:
	m.G0 = b + 16
	return c
f:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if l&1 != 0 {
		goto l
	}
m:
	goto c
l:
	n = 2
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(n)
	goto m
g:
	f = o
	goto h
a:
	return 0
j:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if E != 2147483647 {
		goto d
	}
	F = 43
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(F)
	G = Fn26695(m, l1, b+8, 0, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = G
	goto b
i:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i != 2147483647 {
		goto n
	}
	B = 42
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(B)
	C = Fn26695(m, l1, b+6, 0, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = C
	goto b
n:
	if i != 1 {
		goto d
	}
	y = 63
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(y)
	z = Fn26695(m, l1, b+4, 0, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = z
	goto b
k:
	Fn27026(m, l1, j, 10, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn25378(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var I, c, q, J, K, L, j, r, N, O, P, Q, R, d, S, T int32
	var s, t, g, U, k, l, V, n, u, e, v, w, x, f, h, W int32
	var y, X, Y, z, A, Z, B, C, aa, ab, ac, ad, ae, af, ag, ah int32
	var o, b, ai, p, aj, i, D, E, F, ak, G, H, al, am, an, ao int32
	var ap, aq, ar, as int32
	_, _, _, _, _, _ = X, aa, ag, al, an, ar
	I = m.G0
	c = I - 80
	m.G0 = c
	if l2 != 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+52))
	ae = m.T0[ad].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn26720(m, l1, ae)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 23949764
	o = 0
	b = c + 16
	ai = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(ai)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309316
	p = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if p == o {
		goto f
	}
	i = Fn26959(m, p)
	a = m.M
	D = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if i <= 1023 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	E = D | -32
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 1
i:
	F = 0
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if G < F {
		goto j
	}
	H = G >> 5
k:
	al = Fn26751(m, l1, o, o, b, F, H)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = Fn26714(m, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ap
	aq = 59
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(aq)
	ar = Fn26695(m, l1, c+16, 0, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.G0 = c + 80
	return l1
d:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if q&1 != 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = base.I32_extend16_s(q)
	if j < 0 {
		goto m
	}
	r = j >> 5
n:
	if r == 0 {
		goto c
	}
	N = j & 30
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(N)
c:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+52))
	Q = m.T0[P].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = Fn26707(m, c+16, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	s = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if s < 0 {
		goto o
	}
	t = s >> 5
p:
	if 0 < t {
		goto q
	}
r:
	aa = Fn26714(m, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto e
l:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if J&1 != 0 {
		goto s
	}
t:
	goto c
s:
	K = 2
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(K)
	goto t
m:
	r = L
	goto n
a:
	return 0
o:
	t = T
	goto p
q:
	g = 0
u:
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	k = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if k < 0 {
		goto v
	}
	l = k >> 5
w:
	if uint32(l) <= uint32(g) {
		f = 65535
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if k&2 != 0 {
		goto x
	}
	n = V
y:
	u = n + g<<1
	e = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if e&63488 != 55296 {
		f = e
		goto b
	}
	if e&1024 == 0 {
		goto z
	}
	if g <= 0 {
		f = e
		goto b
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(u-2))))
	if x&64512 != 55296 {
		f = e
		goto b
	}
	f = e + x<<10 - 56613888
b:
	h = f
A:
	if 95 <= uint32(h-32) {
		goto B
	}
	y = 0
C:
	if y == 0 {
		goto D
	}
E:
	if uint32(h) < 65536 {
		goto F
	}
	z = 2
G:
	A = z + g
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	B = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if B < 0 {
		goto H
	}
	C = B >> 5
I:
	if A < C {
		g = A
		goto u
	}
	goto r
v:
	l = U
	goto w
x:
	n = d + 6
	goto y
z:
	v = g + 1
	if v == l {
		f = e
		goto b
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(n+v<<1))))
	if w&64512 != 56320 {
		f = e
		goto b
	}
	h = e<<10 + w - 56613888
	goto A
B:
	Fn27029(m, l1, h)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	y = 1
	goto C
D:
	X = Fn26725(m, l1, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto E
F:
	z = 1
	goto G
H:
	C = Z
	goto I
f:
	aj = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(aj)
	goto i
g:
	E = D&31 | i<<5
	goto h
j:
	H = ak
	goto k
}
func Fn25655(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ag, b, ah, ai, o, c, F, aj, G, g, f, p, ak, H, q, al int32
	var I, h, J, K, r, L, am, s, N, O, P, t, Q, i, an, R int32
	var S, j, k, u, ao, d, ap, T, v, l, U, V, w, W, X, Y int32
	var x, Z, y, z, aq, ar, as, at, au, av, aw, ax, ay, aa, az, e int32
	var aA, ab, A, n, ac, ad, B, ae, C, af, D, E, aB, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	_, _, _, _, _, _, _, _, _ = aq, as, au, aw, aB, aD, aF, aL, aN
	ag = m.G0
	b = ag - 128
	m.G0 = b
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if ah&1 != 0 {
		goto f
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 40
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 81
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	c = 0
g:
	F = 64
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if G < 0 {
		goto h
	}
	g = G >> 5
i:
	if c < g {
		goto j
	}
	f = g
k:
	p = g - f
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if H&2 != 0 {
		goto l
	}
	q = ak
m:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = base.I32_extend16_s(H)
	if I < 0 {
		goto n
	}
	h = I >> 5
o:
	if f < h {
		goto p
	}
	J = h
q:
	K = 0
	if K <= f {
		goto r
	}
	r = K
s:
	L = 0
	am = m.G0
	s = am - 16
	m.G0 = s
	*(*uint16)(unsafe.Add(a, uint32(s)+14)) = uint16(F)
	N = h - r
	if p < N {
		goto t
	}
	O = N
u:
	P = 0
	if P <= p {
		goto v
	}
	t = P
w:
	if t <= 0 {
		j = L
		goto b
	}
	Q = t << 1
	i = q + r<<1
x:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if F == an {
		goto y
	}
	R = 2
	S = Q - R
	if S != 0 {
		Q = S
		i = i + R
		goto x
	}
	j = L
b:
	m.G0 = s + 16
	if j != 0 {
		goto z
	}
	k = -1
A:
	if 0 <= k {
		goto B
	}
	aa = 2147483647
	az = m.G0
	e = az - 16
	m.G0 = e
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	A = base.I32_extend16_s(ab)
	if A < 0 {
		goto C
	}
	n = A >> 5
D:
	if c < n {
		goto E
	}
	ac = n
F:
	ad = 0
	if ad <= c {
		goto G
	}
	B = ad
H:
	if ab&17 == 0 {
		goto I
	}
J:
	D = -2
	E = l0 + 6
c:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = E + B<<1
	aB = Fn26703(m, b+4, 0, e+12, D)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aC
	m.G0 = e + 16
	aD = Fn25470(m, b+72, b+4, b+68)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = Fn26714(m, b+4)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aH <= 0 {
		goto K
	}
L:
	Fn25602(m, l1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
M:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if aP == 0 {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn25474(m, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
d:
	m.G0 = b + 128
	return l1
f:
	Fn25602(m, l1)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		goto d
	}
a:
	return 0
K:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn25605(m, b+4, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = Fn25598(m, l1, b+4)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = Fn25590(m, b+4)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto M
h:
	g = aj
	goto i
j:
	f = c
	goto k
l:
	q = l0 + 6
	goto m
n:
	h = al
	goto o
p:
	J = f
	goto q
r:
	r = J
	goto s
t:
	O = p
	goto u
v:
	t = O
	goto w
y:
	j = i
	goto b
z:
	k = (j - q) >> 1
	goto A
B:
	u = k - c
	ao = m.G0
	d = ao - 16
	m.G0 = d
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	v = base.I32_extend16_s(T)
	if v < 0 {
		goto N
	}
	l = v >> 5
O:
	if c < l {
		goto P
	}
	U = l
Q:
	V = 0
	if V <= c {
		goto R
	}
	w = V
S:
	if T&17 == 0 {
		goto T
	}
U:
	y = -2
	z = l0 + 6
e:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z + w<<1
	aq = Fn26703(m, b+4, 0, d+12, y)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ar
	m.G0 = d + 16
	as = Fn25470(m, b+72, b+4, b+68)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = Fn26714(m, b+4)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = Fn25467(m, b+72, 64, b+68)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ay <= 0 {
		c = k + 1
		goto g
	}
	goto L
N:
	l = ap
	goto O
P:
	U = c
	goto Q
R:
	w = U
	goto S
T:
	W = l - w
	if u < W {
		goto V
	}
	X = W
W:
	Y = 0
	if Y <= u {
		goto X
	}
	x = Y
Y:
	if v&2 != 0 {
		goto Z
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Z != 0 {
		y = x
		z = Z
		goto e
	}
	goto U
V:
	X = u
	goto W
X:
	x = X
	goto Y
Z:
	y = x
	z = l0 + 6
	goto e
C:
	n = aA
	goto D
E:
	ac = c
	goto F
G:
	B = ac
	goto H
I:
	ae = n - B
	if aa < ae {
		goto aa
	}
	C = ae
ab:
	if A&2 != 0 {
		goto ac
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if af != 0 {
		D = C
		E = af
		goto c
	}
	goto J
aa:
	C = aa
	goto ab
ac:
	D = C
	E = l0 + 6
	goto c
}
func Fn25739(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, v, w, k, l, p, c, b, q, r, n, x, s, t, e, f int32
	var g, h, y, z, u, A, B, o, C, D, i, j int32
	d = l2 - l1
	v = base.I32_div_s(d, int32(3))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = (w - k) >> 1
	if d < l {
		goto a
	}
	if l < v {
		goto a
	}
	p = 0
	c = p
	b = p
c:
	if l <= c {
		goto d
	}
	if d <= b {
		goto a
	}
	q = 1
	r = c + q
	n = int32(*(*uint16)(unsafe.Add(a, uint32(k+c<<(uint(q)%32)))))
	if n&64512 != 55296 {
		goto e
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(k+r<<1))))
	s = x + n<<10 - 56613888
	t = c + 2
f:
	e = b + 1
	f = l1 + b
	g = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	h = g & 255
	if 0 <= g {
		i = h
		j = e
		goto b
	}
	if uint32(g) <= 4294967263 {
		goto g
	}
	if uint32(g) <= 4294967279 {
		goto h
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	o = 63
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1+e))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	i = B&o | (h<<18&1835008 | C&o<<12 | D&o<<6)
	j = b + 4
b:
	if i == s {
		c = t
		b = j
		goto c
	}
a:
	return 0
d:
	return base.B2i32(d <= b)
e:
	s = n
	t = r
	goto f
g:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1+e))))
	i = h<<6&1984 | y&63
	j = b + 2
	goto b
h:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	u = 63
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1+e))))
	i = z&u | (h<<12&61440 | A&u<<6)
	j = b + 3
	goto b
}
func Fn25903(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, p, q, f, g, r, h, c, i, j, s, k, l, n, o, t int32
	var u, v, w, x, y, z, E, d, A, F, G, H, I, B, C, J int32
	var e, D int32
	var K, L int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+712))
	p = l0 + b<<2
	q = p + 308
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if g != 0 {
		goto d
	}
e:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	J = *(*int32)(unsafe.Add(a, uint32(C)))
	if 0 < J {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = 66048
	e = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e == 0 {
		goto a
	}
	D = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+40)) = uint16(D)
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(D)
	L = *(*int64)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(e))) = L
a:
	return
d:
	r = 3
	if l1 <= r {
		goto f
	}
	h = l1
g:
	if g < h {
		goto h
	}
	c = b<<2 + l0 + 304
	i = b
	j = f
i:
	s = *(*int32)(unsafe.Add(a, uint32(c+8)))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = s
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if l == 0 {
		goto j
	}
	n = i - 1
	o = c - 4
	if h <= l {
		c = o
		i = n
		j = k
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+712)) = n
	t = l
	u = n
	v = k
	w = o + 4
	x = o + 8
k:
	if 2 < l1 {
		goto a
	}
	if l1 == t {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	E = *(*int32)(unsafe.Add(a, uint32(z)))
	if 0 < E {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = 66055
	d = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if d == 0 {
		goto b
	}
	A = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+40)) = uint16(A)
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(A)
	K = *(*int64)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(d))) = K
b:
	F = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+712)) = u - 1
	G = Fn25893(m, v)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	Fn24939(m, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+712)) = i - 1
	goto e
f:
	h = r
	goto g
h:
	t = g
	u = b
	v = f
	w = q
	x = p + 312
	goto k
c:
	return
}
func Fn25906(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, U, f, V, w, x, W, p, q, X, r, y, b, z, A, B int32
	var e, c, s, C, Y, k, D, l, t, Z, E, F, g, G, H, I int32
	var aa, n, d, J, ab, K, L, i, ac, N, o, O, P, u, ad, ae int32
	var Q, af, R, ag, S, T, ah, j, v, ai int32
	var aj int64
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(U)+16))
	V = *(*int32)(unsafe.Add(a, uint32(f)+8))
	w = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if w < 0 {
		goto g
	}
	x = w >> 5
h:
	if x <= h {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	p = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if p < 0 {
		goto j
	}
	q = p >> 5
k:
	if uint32(q) <= uint32(h) {
		e = 65535
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if p&2 != 0 {
		goto l
	}
	r = X
m:
	y = r + h<<1
	b = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if b&63488 != 55296 {
		e = b
		goto a
	}
	if b&1024 == 0 {
		goto n
	}
	if h <= 0 {
		e = b
		goto a
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(y-2))))
	if B&64512 != 55296 {
		e = b
		goto a
	}
	e = b + B<<10 - 56613888
a:
	c = e
o:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c&-2048 == 55296 {
		goto p
	}
	l = *(*int32)(unsafe.Add(a, uint32(s)+16))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(l)+8))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	F = base.I32_extend16_s(E)
	if F < 0 {
		goto q
	}
	g = F >> 5
r:
	if t < g {
		goto s
	}
	G = g
t:
	H = 0
	if H <= t {
		goto u
	}
	I = H
v:
	aa = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if E&2 != 0 {
		goto w
	}
	n = aa
x:
	d = I
	J = 2
y:
	if d < g {
		goto z
	}
	if 0 <= g {
		u = d
		goto d
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(n+d<<1))))
	if K == 0 {
		u = d
		goto d
	}
	L = K
A:
	i = d + 1
	if L&64512 != 55296 {
		o = i
		goto e
	}
	if i == g {
		o = i
		goto e
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(n+i<<1))))
	if ac&64512 == 56320 {
		goto B
	}
	N = i
C:
	o = N
e:
	O = 1
	P = J - O
	if O < P {
		d = o
		J = P
		goto y
	}
	u = o
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u
	switch c - 10 {
	case 0:
		goto D
	case 1, 2:
		goto E
	case 3:
		goto b
	default:
	}
	if c == 133 {
		goto b
	}
	if c == 8232 {
		goto b
	}
E:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ad + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	return c
g:
	x = V
	goto h
i:
	return -1
j:
	q = W
	goto k
l:
	r = f + 6
	goto m
n:
	z = h + 1
	if z == q {
		e = b
		goto a
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(r+z<<1))))
	if A&64512 != 56320 {
		e = b
		goto a
	}
	c = b<<10 + A - 56613888
	goto o
p:
	C = *(*int32)(unsafe.Add(a, uint32(s)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	if 0 < Y {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = 12
	k = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if k == 0 {
		goto G
	}
	D = 0
	*(*uint16)(unsafe.Add(a, uint32(k)+40)) = uint16(D)
	*(*uint16)(unsafe.Add(a, uint32(k)+8)) = uint16(D)
	aj = *(*int64)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(k))) = aj
	return -1
F:
	return -1
G:
	return -1
q:
	g = Z
	goto r
s:
	G = t
	goto t
u:
	I = G
	goto v
w:
	n = l + 6
	goto x
z:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(n+d<<1))))
	L = ab
	goto A
B:
	N = d + 2
	goto C
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	return c
b:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = Q
	af = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	R = af + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = R
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if ag == Q {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(T)))
	if 0 < ah {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = 66056
	j = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if j == 0 {
		goto f
	}
	v = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+40)) = uint16(v)
	*(*uint16)(unsafe.Add(a, uint32(j)+8)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(j))) = R
f:
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(ai)
	goto c
D:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ae == 13 {
		goto c
	}
	goto b
	goto b
}
func Fn25982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, q, ag, c, ah, ai, aj, ak, b, x, al, y, am, an, ao, r int32
	var z, ap, aq, ar, A, B, C, D, as, at, E, F, G, H, au, av int32
	var I, J, aw, K, ax, d, j, ay, L, e, az, f, k, aA, s, t int32
	var N, l, O, aB, aC, P, aD, Q, aE, aF, aG, u, R, aH, aI, aJ int32
	var S, T, U, V, aK, aL, W, X, Y, Z, aM, aN, aa, aO, aP, ab int32
	var aQ, g, n, aR, ac, h, aS, i, o, aT, v, w, ad, p, ae, aU int32
	var aV, aW, aX int32
	_, _ = ai, aV
	af = m.G0
	q = af - 48
	m.G0 = q
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if ag&1 == 0 {
		goto o
	}
	Fn26696(m, l3)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
p:
	m.G0 = q + 48
	return l3
o:
	c = Fn25592(m, q+12)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn25655(m, l1, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = m.G0
	b = ak - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	x = Fn26718(m, l3, 157)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if x == 0 {
		goto q
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	switch aq {
	case 0:
		C = 9357320
		goto c
	case 1:
		goto r
	case 2:
		goto s
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	m.G0 = b + 16
	aV = Fn25590(m, c)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto p
q:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+4)))
	if y&1 != 0 {
		goto t
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	r = base.I32_extend16_s(y)
	if r < 0 {
		goto u
	}
	z = r >> 5
v:
	if z == 0 {
		goto b
	}
	ap = r & 30
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(ap)
	goto b
t:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if am&1 != 0 {
		goto w
	}
x:
	goto b
w:
	an = 2
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(an)
	goto x
u:
	z = ao
	goto v
d:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	switch as {
	case 0:
		G = 9357320
		goto e
	case 1:
		goto y
	case 2:
		goto z
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	D = C
	goto d
r:
	C = c + 19
	goto c
s:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+28))
	A = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if A != 0 {
		goto A
	}
	B = 9357320
B:
	D = B
	goto d
A:
	B = A
	goto B
f:
	au = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+4)))
	if av&2 != 0 {
		goto C
	}
	I = au
D:
	J = Fn25557(m, D, H, x, I, b+12)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	K = 0
	ax = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ax <= K {
		goto E
	}
	d = K
F:
	if d < -1 {
		goto g
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+4)))
	if j&16 == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	L = j & 2
	if L != 0 {
		goto G
	}
	e = ay
H:
	if d == -1 {
		goto I
	}
	if d < e {
		goto J
	}
	N = e
K:
	l = N
L:
	if l <= 1023 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = l
	O = j | -32
N:
	aB = O & 65519
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(aB)
g:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aC != 15 {
		goto b
	}
	P = Fn26718(m, l3, J)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if P == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	switch aI {
	case 0:
		U = 9357320
		goto h
	case 1:
		goto P
	case 2:
		goto Q
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	H = G
	goto f
y:
	G = l2 + 19
	goto e
z:
	at = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	E = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if E != 0 {
		goto R
	}
	F = 9357320
S:
	H = F
	goto f
R:
	F = E
	goto S
C:
	I = 29
	goto D
E:
	d = J
	goto F
G:
	e = 29
	goto H
I:
	az = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if L != 0 {
		goto T
	}
	f = az
U:
	if e <= 0 {
		t = f
		goto i
	}
	k = f
V:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if aA == 0 {
		t = k
		goto i
	}
	s = k + 2
	if uint32(s) < uint32(f+e<<1) {
		k = s
		goto V
	}
	t = s
i:
	l = (t - f) >> 1
	goto L
T:
	f = l3 + 6
	goto U
J:
	N = d
	goto K
M:
	O = j&31 | l<<5
	goto N
O:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+4)))
	if Q&1 != 0 {
		goto W
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	u = base.I32_extend16_s(Q)
	if u < 0 {
		goto X
	}
	R = u >> 5
Y:
	if R == 0 {
		goto b
	}
	aH = u & 30
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(aH)
	goto b
W:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if aE&1 != 0 {
		goto Z
	}
aa:
	goto b
Z:
	aF = 2
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(aF)
	goto aa
X:
	R = aG
	goto Y
j:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	switch aK {
	case 0:
		Y = 9357320
		goto k
	case 1:
		goto ab
	case 2:
		goto ac
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	V = U
	goto j
P:
	U = c + 19
	goto h
Q:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	S = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if S != 0 {
		goto ad
	}
	T = 9357320
ae:
	V = T
	goto j
ad:
	T = S
	goto ae
l:
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+4)))
	if aN&2 != 0 {
		goto af
	}
	aa = aM
ag:
	aO = Fn25557(m, V, Z, P, aa, b+12)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	ab = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aQ <= ab {
		goto ah
	}
	g = ab
ai:
	if g < -1 {
		goto m
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+4)))
	if n&16 == 0 {
		goto m
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	ac = n & 2
	if ac != 0 {
		goto aj
	}
	h = aR
ak:
	if g == -1 {
		goto al
	}
	if g < h {
		goto am
	}
	ad = h
an:
	p = ad
ao:
	if p <= 1023 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = p
	ae = n | -32
aq:
	aU = ae & 65519
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(aU)
m:
	goto b
k:
	Z = Y
	goto l
ab:
	Y = l2 + 19
	goto k
ac:
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	W = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if W != 0 {
		goto ar
	}
	X = 9357320
as:
	Z = X
	goto l
ar:
	X = W
	goto as
af:
	aa = 29
	goto ag
ah:
	g = aO
	goto ai
aj:
	h = 29
	goto ak
al:
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if ac != 0 {
		goto at
	}
	i = aS
au:
	if h <= 0 {
		w = i
		goto n
	}
	o = i
av:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if aT == 0 {
		w = o
		goto n
	}
	v = o + 2
	if uint32(v) < uint32(i+h<<1) {
		o = v
		goto av
	}
	w = v
n:
	p = (w - i) >> 1
	goto ao
at:
	i = l3 + 6
	goto au
am:
	ad = g
	goto an
ap:
	ae = n&31 | p<<5
	goto aq
}
func Fn26393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, C, b, D, r, E, F, d, G, H, I, e, J, s, f, g int32
	var t, h, K, u, i, L, v, o, w, x, N, y, O, z, P, j int32
	var Q, R, S, A, T, U, B, V, W, p, k, X, c, Y, l, Z int32
	var aa, ab, q int32
	var ac int64
	n = 0
	C = m.G0
	b = C - 80
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l4)))
	if n < D {
		q = n
		goto c
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	if l1 == r {
		goto g
	}
	d = l1
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	G = Fn28022(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	ac = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	Fn26508(m, b+20, b, b+76)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if 0 < I {
		goto i
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if uint32(e) <= 127 {
		goto j
	}
k:
	s = 0
l:
	*(*uint8)(unsafe.Add(a, uint32(b+8))) = uint8(s)
	f = l0 + 2
	g = b + 9
	t = 4
m:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if uint32(h) <= 127 {
		goto n
	}
o:
	u = 0
p:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(u)
	i = int32(*(*uint16)(unsafe.Add(a, uint32(f+2))))
	if uint32(i) <= 127 {
		goto q
	}
r:
	v = 0
s:
	*(*uint8)(unsafe.Add(a, uint32(g+1))) = uint8(v)
	o = 2
	w = t - o
	if o < w {
		f = f + 4
		g = g + o
		t = w
		goto m
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(x)
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = Fn26851(m, 8582081, N, b+76)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	z = Fn26859(m, y, 24299520, y, b+76)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	j = Fn26853(m, z, b+8, z, b+76)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn26852(m, j, l2, l3, b+76)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A <= 0 {
		p = A
		k = R
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	T = Fn26852(m, j, 8607459, l3, b+76)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B <= 0 {
		p = B
		k = T
		goto d
	}
	V = Fn26392(m, l0, d, 1, l3, l4)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = V
b:
	if j == 0 {
		l = c
		goto e
	}
	Fn26834(m, j)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	l = c
e:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if Z == 0 {
		q = l
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn25474(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	q = l
c:
	m.G0 = b + 80
	return q
g:
	E = Fn25585(m)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		d = E
		goto h
	}
a:
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	l = n
	goto e
j:
	J = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e)>>3)&8188)+uint32(_consts[119])))
	if int32(uint32(J)>>(uint(e)%32))&1 != 0 {
		s = e
		goto l
	}
	goto k
n:
	K = *(*int32)(unsafe.Add(a, uint32(int32(uint32(h)>>3)&8188)+uint32(_consts[119])))
	if int32(uint32(K)>>(uint(h)%32))&1 != 0 {
		u = h
		goto p
	}
	goto o
q:
	L = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>3)&8188)+uint32(_consts[119])))
	if int32(uint32(L)>>(uint(i)%32))&1 != 0 {
		v = i
		goto s
	}
	goto r
d:
	switch p + 128 {
	case 0:
		goto t
	case 1:
	default:
		c = k
		goto b
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l4))) = p
	c = k
	goto b
t:
	X = *(*int32)(unsafe.Add(a, uint32(l4)))
	if X == -127 {
		c = k
		goto b
	}
	goto f
	goto f
}
func Fn26757(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, p, F, G, H, g, c, q, d, h, i, r, I, j, s, t int32
	var e, f, u, v, k, w, x, y, z, A, l, J, K, L, B, C int32
	var b, D, E, n int32
	if l1 < 2 {
		goto a
	}
	o = -1
	p = 0
	F = Fn26702(m, l0, o, o, 1, p, p)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	if F == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if g < 0 {
		goto d
	}
	c = g >> 5
e:
	q = 0
	if c <= q {
		goto f
	}
	d = q
g:
	h = c - d
	if h < l1 {
		goto h
	}
	i = l1
i:
	r = l0 + 6
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g&2 != 0 {
		goto j
	}
	j = I
k:
	s = 1
	t = d << (uint(s) % 32)
	e = t + j
	f = j + (t + i<<(uint(s)%32)) - 4
	u = 0
l:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	k = 2
	w = f + k
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(x)
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(v)
	y = 64512
	z = 55296
	A = u | base.B2i32(v&y == z) | base.B2i32(x&y == z)
	l = e + k
	if uint32(l) < uint32(f) {
		e = l
		f = f - k
		u = A
		goto l
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if A|base.B2i32(J&64512 == 55296) == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if L&2 != 0 {
		goto m
	}
	B = K
n:
	C = d<<1 + B
	b = C
o:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if D&64512 != 56320 {
		goto b
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if E&64512 != 55296 {
		goto b
	}
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(D)
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(E)
	n = b + 4
p:
	if uint32(n) < uint32(C+i<<1-2) {
		b = n
		goto o
	}
a:
	return
c:
	return
d:
	c = H
	goto e
f:
	d = c
	goto g
h:
	if h < 2 {
		goto a
	}
	i = h
	goto i
j:
	j = r
	goto k
m:
	B = r
	goto n
b:
	n = b + 2
	goto p
}
func Fn27187(m *base.Module, l0 int32) int32 {
	a := m.M
	var bl, u, b, an, ao, O, c, P, l, ap, Q, aq, ar, v, w, as int32
	var at, bm, x, au, av, aw, R, d, S, n, ax, T, ay, az, y, z int32
	var aA, aB, bn, aC, aD, U, e, V, o, aE, W, aF, aG, A, B, aH int32
	var aI, bo, aJ, aK, X, f, Y, p, aL, Z, aM, aN, C, D, aO, aP int32
	var bp, aQ, aR, aa, g, ab, q, aS, ac, aT, aU, E, F, aV, aW, bq int32
	var aX, aY, ad, h, ae, r, aZ, af, a0, a1, G, H, a2, a3, br, a4 int32
	var a5, ag, i, ah, s, a6, ai, a7, a8, I, J, a9, ba, bs, bb, bc int32
	var aj, j, ak, t, bd, al, be, bf, K, L, bg, bh, bt, k, bi, bj int32
	var am, bk, bu, N int32
	bl = m.G0
	u = bl - 16
	m.G0 = u
	if l0 == 0 {
		goto n
	}
	b = l0 + 32
	an = 9295318
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ao == 0 {
		goto o
	}
	O = l0 + 33
	c = an
	P = 6
	l = ao
p:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if l != ap {
		v = c
		w = l
		goto a
	}
	if ap == 0 {
		v = c
		w = l
		goto a
	}
	if P == 0 {
		v = c
		w = l
		goto a
	}
	Q = 1
	aq = c + Q
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if ar != 0 {
		O = O + Q
		c = aq
		P = P - Q
		l = ar
		goto p
	}
	v = aq
	w = 0
a:
	as = v
	at = w
q:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if at-bm == 0 {
		goto r
	}
	av = 9295381
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aw == 0 {
		goto s
	}
	R = l0 + 33
	d = av
	S = 6
	n = aw
t:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if n != ax {
		y = d
		z = n
		goto b
	}
	if ax == 0 {
		y = d
		z = n
		goto b
	}
	if S == 0 {
		y = d
		z = n
		goto b
	}
	T = 1
	ay = d + T
	az = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if az != 0 {
		R = R + T
		d = ay
		S = S - T
		n = az
		goto t
	}
	y = ay
	z = 0
b:
	aA = y
	aB = z
u:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if aB-bn == 0 {
		goto l
	}
	aC = 9296152
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aD == 0 {
		goto v
	}
	U = l0 + 33
	e = aC
	V = 6
	o = aD
w:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if o != aE {
		A = e
		B = o
		goto c
	}
	if aE == 0 {
		A = e
		B = o
		goto c
	}
	if V == 0 {
		A = e
		B = o
		goto c
	}
	W = 1
	aF = e + W
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aG != 0 {
		U = U + W
		e = aF
		V = V - W
		o = aG
		goto w
	}
	A = aF
	B = 0
c:
	aH = A
	aI = B
x:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if aI-bo == 0 {
		goto l
	}
	aJ = 9296168
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aK == 0 {
		goto y
	}
	X = l0 + 33
	f = aJ
	Y = 6
	p = aK
z:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if p != aL {
		C = f
		D = p
		goto d
	}
	if aL == 0 {
		C = f
		D = p
		goto d
	}
	if Y == 0 {
		C = f
		D = p
		goto d
	}
	Z = 1
	aM = f + Z
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if aN != 0 {
		X = X + Z
		f = aM
		Y = Y - Z
		p = aN
		goto z
	}
	C = aM
	D = 0
d:
	aO = C
	aP = D
A:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if aP-bp != 0 {
		goto B
	}
l:
	k = l0 + 39
e:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if bi == 0 {
		goto f
	}
	bj = bi
	am = k + 1
C:
	if 9 < uint32((bj-48)&255) {
		goto f
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if bk != 0 {
		bj = bk
		am = am + 1
		goto C
	}
	N = k
g:
	m.G0 = u + 16
	return N
n:
	N = 9357320
	goto g
f:
	*(*int32)(unsafe.Add(a, uint32(u))) = b
	Fn27145(m, l0+100, 8572124, u)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto D
	}
	N = 9357320
	goto g
o:
	as = an
	at = 0
	goto q
r:
	x = l0 + 40
E:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(x-1))))
	if au == 0 {
		goto f
	}
	if au == 32 {
		k = x
		goto e
	}
	x = x + 1
	goto E
B:
	aQ = 9296117
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aR == 0 {
		goto F
	}
	aa = l0 + 33
	g = aQ
	ab = 5
	q = aR
G:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if q != aS {
		E = g
		F = q
		goto h
	}
	if aS == 0 {
		E = g
		F = q
		goto h
	}
	if ab == 0 {
		E = g
		F = q
		goto h
	}
	ac = 1
	aT = g + ac
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if aU != 0 {
		aa = aa + ac
		g = aT
		ab = ab - ac
		q = aU
		goto G
	}
	E = aT
	F = 0
h:
	aV = E
	aW = F
H:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if aW-bq != 0 {
		goto I
	}
J:
	k = l0 + 38
	goto e
s:
	aA = av
	aB = 0
	goto u
v:
	aH = aC
	aI = 0
	goto x
y:
	aO = aJ
	aP = 0
	goto A
K:
	a4 = 9296146
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if a5 == 0 {
		goto L
	}
	ag = l0 + 33
	i = a4
	ah = 4
	s = a5
M:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if s != a6 {
		I = i
		J = s
		goto i
	}
	if a6 == 0 {
		I = i
		J = s
		goto i
	}
	if ah == 0 {
		I = i
		J = s
		goto i
	}
	ai = 1
	a7 = i + ai
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if a8 != 0 {
		ag = ag + ai
		i = a7
		ah = ah - ai
		s = a8
		goto M
	}
	I = a7
	J = 0
i:
	a9 = I
	ba = J
N:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if ba-bs == 0 {
		goto m
	}
	bb = 9295238
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bc == 0 {
		goto O
	}
	aj = l0 + 33
	j = bb
	ak = 4
	t = bc
P:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if t != bd {
		K = j
		L = t
		goto j
	}
	if bd == 0 {
		K = j
		L = t
		goto j
	}
	if ak == 0 {
		K = j
		L = t
		goto j
	}
	al = 1
	be = j + al
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if bf != 0 {
		aj = aj + al
		j = be
		ak = ak - al
		t = bf
		goto P
	}
	K = be
	L = 0
j:
	bg = K
	bh = L
Q:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if bh-bt == 0 {
		goto m
	}
	N = 9357320
	goto g
F:
	aV = aQ
	aW = 0
	goto H
I:
	aX = 9296521
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aY == 0 {
		goto R
	}
	ad = l0 + 33
	h = aX
	ae = 5
	r = aY
S:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if r != aZ {
		G = h
		H = r
		goto k
	}
	if aZ == 0 {
		G = h
		H = r
		goto k
	}
	if ae == 0 {
		G = h
		H = r
		goto k
	}
	af = 1
	a0 = h + af
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if a1 != 0 {
		ad = ad + af
		h = a0
		ae = ae - af
		r = a1
		goto S
	}
	G = a0
	H = 0
k:
	a2 = G
	a3 = H
T:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if a3-br != 0 {
		goto K
	}
	goto J
R:
	a2 = aX
	a3 = 0
	goto T
m:
	k = l0 + 37
	goto e
L:
	a9 = a4
	ba = 0
	goto N
O:
	bg = bb
	bh = 0
	goto Q
D:
	return 0
}
func Fn27309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, b, c, d, z, h, i, j, k, l, A, n, o, p, B, C int32
	var q, r, e, D, f, s, E, F, G, t, H, u, v, g, w, I int32
	var J, x int32
	y = m.G0
	b = y - 16
	m.G0 = b
	c = l0 - 44032
	if uint32(c) <= 11171 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	e = Fn27996(m, b+12, 24339120, 6843, 8, 18315)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	s = f & 31
	if s == 0 {
		goto b
	}
	if l1 != 0 {
		goto c
	}
	if f&32 == 0 {
		goto c
	}
b:
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	F = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(E+F<<2))) = l0
f:
	G = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = G + 1
d:
	m.G0 = b + 16
	return
c:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if f&64 != 0 {
		goto g
	}
	u = t<<2 + 24393872
	v = s
h:
	g = u
	w = v
i:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn27309(m, I, l1, l2, l3)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	x = w - 1
	if x != 0 {
		g = g + 4
		w = x
		goto i
	}
	goto d
e:
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	z = *(*int32)(unsafe.Add(a, uint32(l3)))
	h = 2
	i = 65535
	j = c & i
	k = 588
	l = base.I32_div_u_s(j, k)
	*(*int32)(unsafe.Add(a, uint32(d+z<<(uint(h)%32)))) = l | 4352
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	n = 1
	o = A + n
	*(*int32)(unsafe.Add(a, uint32(l3))) = o
	p = 28
	B = base.I32_div_u_s((c-l*k)&i, p)
	*(*int32)(unsafe.Add(a, uint32(d+o<<(uint(h)%32)))) = B + 4449
	C = *(*int32)(unsafe.Add(a, uint32(l3)))
	q = C + n
	*(*int32)(unsafe.Add(a, uint32(l3))) = q
	r = base.I32_rem_u_s(j, p)
	if r == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d+q<<2))) = r + 4519
	goto f
a:
	return
g:
	H = 25711472
	*(*int32)(unsafe.Add(a, _consts[120])) = t
	u = H
	v = 1
	goto h
}
func Fn27379(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, y, b, c, l, n, g, d, z, o, p, A, B, h, q, r int32
	var C, D, E, s, i, t, e, u, v, F, G, j, w, x, H, I int32
	var J, K, f int32
	k = l0
	if l1 != 1 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if u == 0 {
		f = e
		goto c
	}
	if uint32(e) < uint32(u) {
		f = e
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if v == 0 {
		goto f
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+20)))
	if G != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if e == j {
		goto a
	}
	w = e - j
	x = Fn27978(m, j, 1, w, v)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = x + I
	if w == x {
		goto a
	}
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+20)) = uint8(J)
a:
	K = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f = K
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(k)
	return
e:
	if 0 < l1 {
		goto g
	}
h:
	return
g:
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	b = l1
	c = y
i:
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l != 0 {
		goto j
	}
	g = b
k:
	if uint32(g) < uint32(b) {
		goto l
	}
	d = b
m:
	if d != 0 {
		goto n
	}
o:
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = z + d
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	i = b - d
	t = o
p:
	if 0 < i {
		b = i
		c = t
		goto i
	}
	goto h
q:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if p == 0 {
		goto r
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+20)))
	if B != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if c == h {
		goto b
	}
	q = c - h
	r = Fn27978(m, h, 1, q, p)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = r + D
	if r == q {
		goto b
	}
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+20)) = uint8(E)
b:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	i = b
	t = s
	goto p
j:
	n = l - c
	if n <= 0 {
		goto q
	}
	g = n
	goto k
l:
	d = g
	goto m
n:
	base.MemoryFill(m, c, k, d)
	goto o
r:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = A + b
	return
d:
	return
f:
	F = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = F + 1
	return
}
func Fn27400(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, c, j, f, L, k, N, O, q, r, P, Q, R, s, t, S int32
	var T, U, u, v, V, W, X, w, x, b, l, g, Y, n, Z, aa int32
	var y, z, ab, ac, ad, A, B, ae, af, ag, C, D, ah, ai, aj, E int32
	var F, ak, h, d, al, o, am, an, ao, G, ap, i, e, aq, p, ar int32
	var as, at, H, au int32
	var I, av, aw, ax, ay, az, aA, aB, aC, J, aD, aE, aF, aG, aH, aI int64
	var aJ, aK int64
	K = m.G0
	c = K - 192
	m.G0 = c
	if l1 != 0 {
		I = 0
		*(*int64)(unsafe.Add(a, uint32(l0+72))) = I
		*(*int64)(unsafe.Add(a, uint32(l0 - -64))) = I
		av = *(*int64)(unsafe.Add(a, _consts[121]))
		*(*int64)(unsafe.Add(a, uint32(l0))) = av
		aw = *(*int64)(unsafe.Add(a, _consts[122]))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
		ax = *(*int64)(unsafe.Add(a, _consts[123]))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ax
		ay = *(*int64)(unsafe.Add(a, _consts[124]))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ay
		az = *(*int64)(unsafe.Add(a, _consts[125]))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = az
		aA = *(*int64)(unsafe.Add(a, _consts[126]))
		*(*int64)(unsafe.Add(a, uint32(l0)+40)) = aA
		aB = *(*int64)(unsafe.Add(a, _consts[127]))
		*(*int64)(unsafe.Add(a, uint32(l0)+48)) = aB
		aC = *(*int64)(unsafe.Add(a, _consts[128]))
		*(*int64)(unsafe.Add(a, uint32(l0)+56)) = aC
		base.MemoryFill(m, c - -64, int32(54), int32(128))
		j = 0
		for {
			f = c - -64 + j
			L = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
			k = l1 + j
			N = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
			O = L ^ N
			*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(O)
			q = 1
			r = f + q
			P = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
			Q = int32(*(*uint8)(unsafe.Add(a, uint32(k+q))))
			R = P ^ Q
			*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(R)
			s = 2
			t = f + s
			S = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
			T = int32(*(*uint8)(unsafe.Add(a, uint32(k+s))))
			U = S ^ T
			*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(U)
			u = 3
			v = f + u
			V = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
			W = int32(*(*uint8)(unsafe.Add(a, uint32(k+u))))
			X = V ^ W
			*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(X)
			w = j + 4
			if w != 32 {
				j = w
				continue
			}
			break
			break
		}
		x = -64
		Fn27422(m, l0, c-x, 128)
		a = m.M
		b = l0 + 208
		J = 0
		*(*int64)(unsafe.Add(a, uint32(l0+280))) = J
		*(*int64)(unsafe.Add(a, uint32(b-x))) = J
		aD = *(*int64)(unsafe.Add(a, _consts[121]))
		*(*int64)(unsafe.Add(a, uint32(b))) = aD
		aE = *(*int64)(unsafe.Add(a, _consts[122]))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
		aF = *(*int64)(unsafe.Add(a, _consts[123]))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
		aG = *(*int64)(unsafe.Add(a, _consts[124]))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG
		aH = *(*int64)(unsafe.Add(a, _consts[125]))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = aH
		aI = *(*int64)(unsafe.Add(a, _consts[126]))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = aI
		aJ = *(*int64)(unsafe.Add(a, _consts[127]))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = aJ
		aK = *(*int64)(unsafe.Add(a, _consts[128]))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
		base.MemoryFill(m, c - -64, int32(92), int32(128))
		l = 0
		for {
			g = c - -64 + l
			Y = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
			n = l1 + l
			Z = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
			aa = Y ^ Z
			*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(aa)
			y = 1
			z = g + y
			ab = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
			ac = int32(*(*uint8)(unsafe.Add(a, uint32(n+y))))
			ad = ab ^ ac
			*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(ad)
			A = 2
			B = g + A
			ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
			af = int32(*(*uint8)(unsafe.Add(a, uint32(n+A))))
			ag = ae ^ af
			*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(ag)
			C = 3
			D = g + C
			ah = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
			ai = int32(*(*uint8)(unsafe.Add(a, uint32(n+C))))
			aj = ah ^ ai
			*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(aj)
			E = l + 4
			if E != 32 {
				l = E
				continue
			}
			break
			break
		}
		F = c - -64
		Fn27422(m, b, F, 128)
		a = m.M
		ak = m.G0
		h = ak - 16
		*(*int32)(unsafe.Add(a, uint32(h)+12)) = F
		d = 0
		for {
			al = *(*int32)(unsafe.Add(a, uint32(h)+12))
			o = 0
			*(*uint8)(unsafe.Add(a, uint32(al+d))) = uint8(o)
			am = *(*int32)(unsafe.Add(a, uint32(h)+12))
			*(*uint8)(unsafe.Add(a, uint32(am+d+1))) = uint8(o)
			an = *(*int32)(unsafe.Add(a, uint32(h)+12))
			*(*uint8)(unsafe.Add(a, uint32(an+d+2))) = uint8(o)
			ao = *(*int32)(unsafe.Add(a, uint32(h)+12))
			*(*uint8)(unsafe.Add(a, uint32(ao+d+3))) = uint8(o)
			G = d + 4
			if 128 != G {
				d = G
				continue
			}
			break
			break
		}
		ap = m.G0
		i = ap - 16
		*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
		e = 0
		for {
			aq = *(*int32)(unsafe.Add(a, uint32(i)+12))
			p = 0
			*(*uint8)(unsafe.Add(a, uint32(aq+e))) = uint8(p)
			ar = *(*int32)(unsafe.Add(a, uint32(i)+12))
			*(*uint8)(unsafe.Add(a, uint32(ar+e+1))) = uint8(p)
			as = *(*int32)(unsafe.Add(a, uint32(i)+12))
			*(*uint8)(unsafe.Add(a, uint32(as+e+2))) = uint8(p)
			at = *(*int32)(unsafe.Add(a, uint32(i)+12))
			*(*uint8)(unsafe.Add(a, uint32(at+e+3))) = uint8(p)
			H = e + 4
			if 64 != H {
				e = H
				continue
			}
			break
			break
		}
		m.G0 = c + 192
		return
	}
	Fn27549(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn27473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, r, b, d, j, k, l, f, s, B, C, D, E, F, G, H int32
	var I, J, K, t, u, L, N, O, g, P, h, Q, c, i, R, S int32
	var v, T, U, w, V, W, X, x, Y, Z, aa, n, o, ab, ac, ad int32
	var ae, af, ag, ah, y, z, A, ai, p int32
	var e int64
	q = 0
	r = m.G0
	b = r + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = e
	d = Fn28022(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	j = Fn28044(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	k = Fn28044(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	l = Fn28044(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	if j == q {
		goto a
	}
	if k == 0 {
		goto a
	}
	if l == 0 {
		goto a
	}
	f = Fn28044(m, d)
	a = m.M
	if f == 0 {
		goto a
	}
	s = Fn27470(m, r+-60, l0, l3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if s != 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+44))
	G = *(*int32)(unsafe.Add(a, uint32(b)+48))
	H = *(*int32)(unsafe.Add(a, uint32(b)+56))
	I = *(*int32)(unsafe.Add(a, uint32(b)+20))
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = 0
	u = Fn27472(m, F, G, H, l1, l2, I, J, f, K, t, t, l3)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn28045(m, N)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn28045(m, O)
	a = m.M
	if u == 0 {
		goto f
	}
	A = u
g:
	Fn28045(m, f)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn28045(m, ai)
	a = m.M
	p = A
c:
	m.G0 = b - -64
	return p
a:
	Fn28045(m, j)
	a = m.M
	Fn28045(m, k)
	a = m.M
	Fn28045(m, l)
	a = m.M
	p = -22
	goto c
b:
	return 0
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn28045(m, C)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn28045(m, D)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn28045(m, E)
	a = m.M
	Fn28045(m, f)
	a = m.M
	p = s
	goto c
f:
	g = 0
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Q = m.G0
	c = Q - 16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(g)
	if h == g {
		goto d
	}
	if h != 1 {
		goto h
	}
	o = g
i:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac+o))))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+o))))
	ag = ab | (ad ^ af)
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(ag)
d:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	y = 1
	if int32(uint32(ah-y)>>31)-y != 0 {
		goto j
	}
	z = g
k:
	A = z
	goto g
h:
	i = g
l:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = S + i
	T = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = U + i
	V = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	W = R | (T ^ V)
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(W)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	x = 1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(v+x))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(w+x))))
	aa = X | (Y ^ Z)
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(aa)
	n = i + 2
	if h&-2 != n {
		i = n
		goto l
	}
	if h&1 == 0 {
		goto d
	}
	o = n
	goto i
j:
	z = -35
	goto k
}
func Fn27927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, e, f, g, l, n, o, B, p, q, r, h, i, s, t, u int32
	var v, c, w, j, x, d, y, z, k, A int32
	if l3 != 0 {
		goto d
	}
	b = 25712352
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if l1 == 0 {
		goto f
	}
	if l2 == 0 {
		k = -2
		goto b
	}
	if e != 0 {
		goto g
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	g = base.I32_extend8_s(f)
	if 0 <= g {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, _consts[59]))
	if l != 0 {
		goto i
	}
	n = 25711880
	*(*int32)(unsafe.Add(a, _consts[59])) = n
	o = n
j:
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if B == 0 {
		goto k
	}
	p = f - 194
	if 50 < uint32(p) {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[129])))
	r = l2 - 1
	if r == 0 {
		A = q
		goto c
	}
	h = l1 + 1
	i = q
	s = r
l:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	u = int32(uint32(t) >> 3)
	if 7 < uint32(u-16|(i>>26+u)) {
		goto a
	}
	v = 1
	c = s - v
	w = i
	j = h + v
	x = t
m:
	d = x&255 - 128 | w<<6
	if 0 <= d {
		goto n
	}
	if c == 0 {
		A = d
		goto c
	}
	y = 1
	z = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if z < -64 {
		c = c - y
		w = d
		j = j + y
		x = z
		goto m
	}
a:
	*(*int32)(unsafe.Add(a, _consts[28])) = 25
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	k = -1
b:
	return k
d:
	b = l3
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	return -2
f:
	if e != 0 {
		goto a
	}
	return 0
g:
	h = l1
	i = e
	s = l2
	goto l
h:
	if l0 != 0 {
		goto o
	}
p:
	return base.B2i32(g != 0)
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	goto p
i:
	o = l
	goto j
k:
	if l0 == 0 {
		k = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g & 57343
	return 1
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	if l0 != 0 {
		goto q
	}
r:
	return l2 - c
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	goto r
}
func Fn27984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, a, d, e int32
	c = m.G0
	a = c - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l3
	d = Fn27990(m, l0, l1, l2, l3)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	m.G0 = a + 16
	return d
}
func Fn28016(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, q, r, s, h, t, u, v, i, w, j, x, k, y, z, b int32
	var c, d, A, B, C, l, D, E, n, e, F, o, f, g, p, G int32
	var H, I, J int32
	if (l1^l0)&3 != 0 {
		goto d
	}
	if l1&3 == 0 {
		b = l1
		c = l0
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(q)
	if q == 0 {
		goto a
	}
	r = 1
	s = l0 + r
	h = l1 + r
	if h&3 == 0 {
		goto e
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(t)
	if t == 0 {
		goto a
	}
	u = 2
	v = l0 + u
	i = l1 + u
	if i&3 == 0 {
		goto f
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(w)
	if w == 0 {
		goto a
	}
	j = 3
	x = l0 + j
	k = l1 + j
	if k&j == 0 {
		goto g
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(y)
	if y == 0 {
		goto a
	}
	z = 4
	b = l1 + z
	c = l0 + z
b:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	A = -2139062144
	if (16843008-d|d)&A != A {
		o = b
		f = d
		g = c
		goto c
	}
	B = b
	C = d
	l = c
h:
	*(*int32)(unsafe.Add(a, uint32(l))) = C
	D = 4
	E = l + D
	n = B + D
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	F = -2139062144
	if (16843008-e|e)&F == F {
		B = n
		C = e
		l = E
		goto h
	}
	o = n
	f = e
	g = E
c:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(f)
	if f&255 == 0 {
		goto a
	}
	p = o + 1
	G = g
i:
	H = 1
	I = G + H
	J = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(J)
	if J != 0 {
		p = p + H
		G = I
		goto i
	}
a:
	return l0
d:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	o = l1
	f = K
	g = l0
	goto c
e:
	b = h
	c = s
	goto b
f:
	b = i
	c = v
	goto b
g:
	b = k
	c = x
	goto b
}
