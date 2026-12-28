//go:build !arm64 && !amd64

package p159

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p158"
	"unsafe"
)

func Fn98(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, h, b, i, j, k, l, n, o, p, q, r, s, t, u int32
	var v, w, x, y int32
	var z, A, B, C, D, E, F, G, H, c, d int64
	var e float64
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0-8))))
	if f == 0 {
		goto d
	}
	b = l0 - 16
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	switch i - 1 {
	case 0:
		goto e
	default:
	case 3:
		goto f
	case 5:
		goto g
	}
b:
	v = Fn11550(m, l0, l1, l2, l3, l4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto h
	}
	return v
d:
	g = Fn11550(m, l0, l1, l2, l3, l4)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return g
	}
h:
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 2
	return l4
c:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l4))) = uint32(d)
	return l4
a:
	if c == -9999999 {
		goto i
	}
	d = c
	goto c
j:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	H = *(*int64)(unsafe.Add(a, uint32(y)))
	c = H
	goto a
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int64)(unsafe.Add(a, uint32(x)+48))
	e = base.F64_div(base.F64_convert_i64_s(G), float64(1e+06))
	if base.F64_eq(e, float64(-1)) != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l4))) = e
	return l4
f:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if t != 1937334628 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	F = *(*int64)(unsafe.Add(a, uint32(u)+72))
	c = F
	goto a
g:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l1+20))))
	if q^1702260329|(r^29810) != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	E = int64(*(*int32)(unsafe.Add(a, uint32(s)+68)))
	c = E
	goto a
e:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	switch j - 100 {
	case 0:
		goto m
	default:
		goto b
	case 2:
		goto k
	case 4:
		goto n
	case 5:
		goto o
	case 9:
		goto p
	case 15:
	case 21:
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	D = *(*int64)(unsafe.Add(a, uint32(p)+40))
	c = D
	goto a
o:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	C = *(*int64)(unsafe.Add(a, uint32(o)+32))
	c = C
	goto a
n:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	B = *(*int64)(unsafe.Add(a, uint32(n)+24))
	c = B
	goto a
m:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	A = *(*int64)(unsafe.Add(a, uint32(l)+16))
	c = A
	goto a
p:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	z = *(*int64)(unsafe.Add(a, uint32(k)+8))
	c = z
	goto a
l:
	d = -1
	goto c
}
func Fn507(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, p, e, q, c, r, s, t, u, v, w, h, x int32
	var y, z, A, d, B, i, j, f, C, D, E, k, g, F, G, H int32
	_ = z
	l = m.G0
	b = l - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	o = Fn9560(m, n, 8389280, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e <= 0 {
		goto e
	}
	c = Fn9485(m, e&2147483640+24)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	s = Fn16295(m, c+16, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if 0 < s {
		d = c
		goto c
	}
	Fn441(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if v&64 != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	h = w - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto d
	}
	Fn9438(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	z = Fn9980(m, y, 8872687, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = 0
c:
	if d != 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(k)))
	F = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if F != 0 {
		goto g
	}
	Fn11797(m, g+8)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
e:
	Fn9533(m, 1, 9211844, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = 0
	goto c
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(d+B+16))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j == i {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	C = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if C != 0 {
		goto h
	}
	Fn11797(m, f+8)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 3
	goto b
h:
	Fn9633(m, f, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
g:
	Fn9633(m, g, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn935(m *base.Module, l0 int32, l1 int32) int32 {
	var e, f, a, g, h, i, j, k, l, n, o, p, q, r, s, b int32
	var t, u, v, w, c, x, y, z, A, B, C, D, E, F, G, H int32
	var I, d, J, K, L, M, N, O, P, Q, R, S, T, U int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e, g, i, k, n, p, r, t, v, x, z, B, D, F, H, J
	_, _, _, _, _ = L, N, P, R, T
	e = Fn9949(m, 9074869, 13, 0, 1, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	a = 1
	g = Fn9949(m, 9074996, 10, a, a, l1)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn9949(m, 9090768, 10, 2, 1, l1)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn9949(m, 9092910, 10, 3, 1, l1)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn9949(m, 9043931, 12, 4, 1, l1)
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = Fn9949(m, 9066417, 13, 0, 1, l1)
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn9949(m, 9020478, 13, 2, 1, l1)
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	b = 1
	t = Fn9949(m, 9094069, 12, b, b, l1)
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn9949(m, 9020514, 25, 0, 1, l1)
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = 1
	x = Fn9949(m, 9094179, 24, c, c, l1)
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn9949(m, 9020540, 22, 2, 1, l1)
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn9949(m, 9094204, 21, 3, 1, l1)
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn9949(m, 9090779, 16, 4, 1, l1)
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn9949(m, 9092921, 16, 5, 1, l1)
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn9949(m, 9025387, 18, 0, 1, l1)
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	d = 1
	J = Fn9949(m, 9074720, 16, d, d, l1)
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn9949(m, 9074841, 27, 2, 1, l1)
	M = m.ExcPending
	if M != 0 {
		goto a
	}
	N = Fn9949(m, 9074971, 24, 3, 1, l1)
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn9949(m, 9090972, 28, 2, 1, l1)
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn9949(m, 9076596, 21, 4, 1, l1)
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = Fn9949(m, 9076540, 25, 8, 1, l1)
	U = m.ExcPending
	if U == 0 {
		return 0
	}
a:
	return 0
}
func Fn1028(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, q, B, e, C, j, b, D, E, f, F, r, G, k, l, s int32
	var t, u, g, v, h, w, H, n, I, J, K, o, L, N, x, O int32
	var P, p, y, i, Q, c, d, R, z, S, T int32
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if A != 2 {
		goto e
	}
	j = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[1]))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D == 8 {
		goto f
	}
	n = b
g:
	if n == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Fn9525(m, 3, 1, J+16, 0, j)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return
e:
	q = 2
	Fn9524(m, q, q)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = 0
	Fn9525(m, 1, e, e, e, e)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		return
	}
a:
	return
b:
	o = l0 - -64
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if L == 6 {
		goto i
	}
	x = Fn9542(m, o, 2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if x != 0 {
		p = x
		goto d
	}
	Fn9525(m, 9, 2, 0, 4, o)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return
f:
	if b == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	f = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if f == b {
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if F&1 != 0 {
		goto j
	}
	u = f
k:
	g = *(*int32)(unsafe.Add(a, uint32(u)+8))
	v = base.B2i32(g == b)
	if g == b {
		h = v
		goto c
	}
	if g != 0 {
		u = g
		goto k
	}
	h = v
c:
	w = h
l:
	if w != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	n = H
	goto g
j:
	r = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if r == 0 {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+288))
	k = G
	l = r - 1
n:
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	t = base.B2i32(s == b)
	if s == b {
		h = t
		goto c
	}
	if l != 0 {
		k = k + 4
		l = l - 1
		goto n
	}
	h = t
	goto c
m:
	w = 0
	goto l
h:
	Fn9525(m, 9, 1, 0, 18, j)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return
d:
	y = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if y < 0 {
		goto o
	}
	i = Fn21475(m, p+16, y)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if i != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
i:
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	p = N
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
p:
	c = Fn27955(m, i)
	a = m.M
	d = Fn9485(m, c&-8+24)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	z = d + 16
	if c != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(c+z))) = uint8(S)
	Fn21401(m, i)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	return
q:
	base.MemoryCopy(m, z, i, c)
	goto r
}
func Fn1095(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	S = Fn9560(m, R, 8712409, b+16)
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
	c = 9355702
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
	J = 9908232
u:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(J)+9)))
	Fn1201(m, 1, ad)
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
	Fn11869(m, 0, 9034556, b)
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
	H = 9908232
x:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(H)+9)))
	Fn1201(m, 1, aa)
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
	af = Fn12641(m, c, 0, k)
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
	O = Fn12641(m, c, N+p, q)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	P = Fn12636(m, L, O)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn12473(m, s, P)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[al].(func(*base.Module, int32))(m, O)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, _consts[2]))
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
func Fn1135(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, x, b, y, k, z, A, e, l, n, B, C, D, E, f, o int32
	var p, g, F, h, q, r, s, t, G, H, c, u, v, d, i, I int32
	var J, K, w, L, N, O int32
	j = 0
	x = m.G0
	b = x - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 44
	if l2 != 0 {
		goto e
	}
	k = 8495951
f:
	z = Fn9560(m, y, k, b+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = e - 16
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	f = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if f == 0 {
		goto h
	}
	o = 1
	p = 0
	g = Fn12257(m, f, -1, p)
	a = m.M
	if g == p {
		h = o
		goto d
	}
	if f == g {
		h = o
		goto d
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	h = base.B2i32(F&255 != 0)
d:
	q = h
i:
	if q != 0 {
		goto j
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if l2 == 0 {
		goto c
	}
	if c == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(u) < 2 {
		goto c
	}
	v = u + c
	d = c
k:
	if uint32(v-2) < uint32(d) {
		goto c
	}
	i = Fn27941(m, d, 63, v-1-d)
	a = m.M
	if i == 0 {
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if I != 62 {
		d = i + 1
		goto k
	}
	Fn1200(m, 5, 8651081, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
e:
	k = 8514385
	goto f
a:
	return
g:
	B = *(*int32)(unsafe.Add(a, uint32(e)+16))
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
	q = -1
	goto i
j:
	r = *(*int32)(unsafe.Add(a, uint32(e-12)))
	if r != 0 {
		goto l
	}
m:
	t = 9908232
n:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	Fn1201(m, 5, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if s != 0 {
		t = s
		goto n
	}
	goto m
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+36))
	w = Fn12428(m, E, K, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if w == 0 {
		goto o
	}
	Fn1506(m, w, l1, l)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
o:
	Fn1201(m, 11, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1137(m *base.Module, l0 int32, l1 int32) {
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
	o = Fn12257(m, b, -1, B)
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
	q = Fn11702(m, b, Z)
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
	ab = Fn12426(m, n, H)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn9438(m, q)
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
	Fn1506(m, r, l1, y)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
d:
	Fn9525(m, h, k, 0, j, i)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
g:
	t = 1
	Fn9524(m, t, t)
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
	P = Fn27955(m, e+x)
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
	v = Fn9542(m, d, u)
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
	Fn11869(m, 0, 9034556, c)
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
	F = 9908232
t:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(F)+9)))
	Fn1201(m, 5, V)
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
	ae = Fn12426(m, n, b)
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
	Fn1201(m, 11, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1251(m *base.Module, l0 int32, l1 int32) {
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
	t = 25533608
n:
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	u = O
o:
	P = Fn1492(m, e, b, u)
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
	W = Fn1486(m, j, n, e, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = Fn1488(m, Y, W, n, C)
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
	Fn9525(m, 10, b, k, k, k)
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
	Fn11869(m, 0, 9034556, d)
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
	L = *(*int32)(unsafe.Add(a, _consts[3]))
	u = L
	goto o
m:
	t = 25533656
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
func Fn1582(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, I, h, d, v, i, l, j, J, n, o, g, w, p, x, q int32
	var y, r, z, A, B, s, K, C, t, D, E, k, L, e, N, O int32
	var P, Q, f, R, S, T, U, V, W, c int32
	var b, F, u, G float64
	H = 0
	I = m.G0
	h = I - 16
	m.G0 = h
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(H)
	d = l0
f:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if v != 10 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	d = T + 8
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
j:
	Fn10087(m, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+8))
	c = W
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
	case 7:
		goto j
	}
c:
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(O)
	c = 0
	goto a
k:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	c = S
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
	Fn11643(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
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
	Fn11644(m, b)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		f = 0
		goto e
	}
d:
	return 0
o:
	Fn11644(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	F = float64(4.294967296e+09)
	u = base.F64_copysign(base.F64_sub(b, base.F64_mul(base.F64_trunc(base.F64_mul(b, float64(2.3283064365386963e-10))), F)), b)
	if base.F64_lt(u, float64(0)) != 0 {
		goto y
	}
	G = u
z:
	f = base.I32_trunc_sat_f64_u(G)
	goto e
y:
	G = base.F64_add(base.F64_ceil(u), F)
	goto z
}
func Fn1753(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, d, q, e, r, g, s, t, u, h, v, f, b, w, i, j int32
	var k, x, c, y, z, A, l, B, n, C, D, E, F, G, H, o int32
	var I, J int32
	p = m.G0
	d = p - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	q = Fn27955(m, l1)
	a = m.M
	e = Fn1715(m, l1, q, 1024)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = Fn640(m, e, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if t&64 != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	h = u - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	if h != 0 {
		goto c
	}
	Fn9438(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	if g == 0 {
		goto e
	}
	f = Fn27955(m, 9298037)
	a = m.M
	b = Fn9485(m, f&-8+24)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	i = b + 16
	if f != 0 {
		goto f
	}
g:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(f+i))) = uint8(j)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = Fn27955(m, k)
	a = m.M
	c = Fn654(m, g, j, k, x, b, -1, d+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if z&64 != 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	l = A - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		goto d
	}
	Fn9438(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	if c == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n != 0 {
		goto i
	}
j:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(D+E))) = uint8(F)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if G&64 != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	o = H - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto b
	}
	Fn9438(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.G0 = d + 16
	return J
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = -1
	goto b
f:
	base.MemoryCopy(m, i, int32(9298037), f)
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = -1
	goto b
i:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	base.MemoryCopy(m, C, c+16, n)
	goto j
}
func Fn2339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, b, o, g, h, D, p, i, E, q, e, c, F, r, d, j int32
	var G, s, t, u, v, k, l, w, x, y, H, z, n, I, A, f int32
	var B int32
	_, _ = G, H
	C = m.G0
	b = C - 32
	m.G0 = b
	o = -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	g = Fn27810(m, 20812000)
	a = m.M
	if g == o {
		goto c
	}
	h = Fn27810(m, l3)
	a = m.M
	if h == -1 {
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[4]))))
	if uint32(D) < 216 {
		goto f
	}
c:
	*(*int32)(unsafe.Add(a, _consts[5])) = 28
	c = -1
a:
	if c == -1 {
		goto g
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, _consts[5])) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	if l2 == d {
		A = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	j = 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	G = Fn27811(m, c, b+20, b+16, b+12, b+j)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if s == j {
		n = d
		goto e
	}
	t = 0
	u = s
	v = d
h:
	k = int32(uint32(8-u)>>2) + v
	if t&1 != 0 {
		n = k
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8
	if l != 0 {
		goto i
	}
	w = 0
j:
	if l != 0 {
		goto k
	}
	x = 0
l:
	y = 8
	H = Fn27811(m, c, w, x, b+12, b+y)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if z != y {
		t = base.B2i32(l == 0)
		u = z
		v = k
		goto h
	}
	n = k
e:
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	switch I {
	case 0, 1:
		A = n
		goto d
	default:
	case 25:
		goto m
	case 28:
		f = 5
		goto b
	}
	f = 6
b:
	if c&1 == 0 {
		goto n
	}
o:
	B = f
p:
	m.G0 = b + 32
	return B
f:
	p = 1
	i = g<<(uint(p)%32) | h<<16 | p
	E = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[4]))))
	q = E - 202
	if 8 < uint32(q) {
		goto q
	}
	if int32(1)<<(uint(q)%32)&263 == 0 {
		goto r
	}
	e = Fn27977(m, 8)
	a = m.M
	if e == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	c = e
	goto a
q:
	c = i
	goto a
r:
	c = i
	goto a
s:
	c = -1
	goto a
g:
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	if F == 28 {
		goto t
	}
	r = 1
u:
	B = r
	goto p
t:
	r = 2
	goto u
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	f = 0
	goto b
i:
	w = b + 20
	goto j
k:
	x = b + 16
	goto l
m:
	f = 4
	goto b
n:
	Fn27978(m, c)
	a = m.M
	goto o
}
func Fn2476(m *base.Module, l0 int32) int32 {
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
	b = Fn9485(m, (Y-int32(uint32(Z^-1)>>30)&1)<<4+104)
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
	Fn11593(m, h, f)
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
	ad = *(*int32)(unsafe.Add(a, _consts[6]))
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
	T = 25536356
k:
	*(*int64)(unsafe.Add(a, uint32(T))) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ak = Fn11249(m, aj+44, 8725329, 11)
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
	am = Fn11249(m, U+44, 8725341, 13)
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
	aq = Fn2368(m, ap, e+12)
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
	Fn11869(m, W, 8598419, W)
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
	az = Fn2463(m, b, ay)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = Fn2463(m, b, aB)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn11599(m, h, l0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto m
l:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0-52)))
	au = Fn2368(m, at, e+12)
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
func Fn2514(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn2371(m, c)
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
	Fn2371(m, r)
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
	R = Fn2382(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	t = R
k:
	Fn25538(m, b+12, t)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	u = 12
	v = i - u
	U = Fn23123(m, b+u, v)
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
	Fn2376(m, w, 8587189)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	x = -1
m:
	X = Fn25523(m, b+12)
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
	Fn9525(m, y, B, 0, z, A)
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
	Fn9524(m, l, k)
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
	p = Fn9542(m, g, 1)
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
	Fn2377(m, r, 1, 8872095)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = -1
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = 156
	K = Fn11843(m, b+12, 0, 8517996, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn2376(m, 1, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9438(m, P)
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
func Fn2613(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, s, b, t, u, v, w, i, x, y, z, c, j, A, k, B int32
	var l, C, D, E, n, F, d, e, o, G, H, I, p, J, q, f int32
	var r, K, g, L, N, O, P, Q, R int32
	h = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	Fn2371(m, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	w = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 28
	if v == 8 {
		goto d
	}
	i = 0
e:
	x = Fn9561(m, u, i, 8389712, b)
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
	Fn2371(m, j)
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
	Fn8924(m, p, 8192, 8942547, p)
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
	*(*int32)(unsafe.Add(a, _consts[8])) = P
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
	Fn11869(m, l, 8621991, l)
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
	Fn9533(m, n, 8888814, 0)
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
	H = Fn11633(m, d, 0)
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
	Fn2379(m, j, 8710285)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2623(m *base.Module, l0 int32, l1 int32) {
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
	Fn2371(m, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	y = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(b))) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c + -4
	if x == 8 {
		goto f
	}
	j = 0
g:
	z = Fn9561(m, w, j, 8719011, b)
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
	Fn2371(m, l)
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
	Fn22872(m, c+-44, n, H, g)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, _consts[8])) = J
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 < K {
		goto j
	}
	p = c + -44
	N = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	switch N {
	case 0:
		s = 9355702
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
	Fn9533(m, k, 9113280, 0)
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
	Fn11869(m, o, 8621991, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	R = Fn25523(m, c+-44)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
j:
	Fn2379(m, l, 8923226)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	u = 2
	goto d
e:
	d = Fn27955(m, h)
	a = m.M
	e = Fn9485(m, d&-8+24)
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
	r = 9355702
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
func Fn2757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b = Fn25341(m, l1+g, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(b))) = 20840920
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	if l0 == b {
		e = b
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	E = Fn26925(m, 0, D, d+12)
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
	h = Fn25405(m, 124)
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
	c = Fn25341(m, h, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(c))) = 20840920
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	if l0 != c {
		goto n
	}
o:
	p = -126
	goto m
n:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	w = Fn26925(m, 0, v, d+8)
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
func Fn3051(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, n, o, p, e, f, q, r, s, t, u, v, c, w, x int32
	var y, z, A, B, C, D, d, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, g, h, R, S, T, U, b, V, W, i, j int32
	k = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	switch k - 4 {
	case 0:
		goto e
	default:
	case 8:
		goto f
	case 14:
		goto g
	case 17:
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = R
	S = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = S
	return 1
d:
	return j
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 12
	W = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(W)+51)) = uint8(i)
	j = i
	goto d
b:
	switch b {
	case 0:
		j = 1
		goto d
	default:
		goto c
	case 2:
		goto i
	}
e:
	T = Fn3059(m, l0, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	b = T
	goto b
g:
	Fn3067(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = Fn3066(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if c == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+56))
	switch A - 1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
		goto c
	case 17:
		goto m
	}
h:
	Fn3067(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn3053(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	b = t
	goto b
f:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l != 46 {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		q = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = q
		r = *(*int32)(unsafe.Add(a, uint32(f)+4))
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
		return 1
	}
	Fn3067(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn3052(m, l0)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		b = o
		goto b
	}
a:
	return 0
j:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+52))
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = y
	return 1
l:
	P = Fn3058(m, l0, c, 2140)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	b = P
	goto b
m:
	Fn3067(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = Fn3066(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if d == 0 {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+56))
	switch I - 1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
		goto c
	}
k:
	B = Fn3054(m, l0, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	b = B
	goto b
n:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+52))
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = G
	return 1
p:
	N = Fn3057(m, l0, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	b = N
	goto b
o:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = 2141
	K = Fn3056(m, l0, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	b = K
	goto b
i:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	return 1
}
func Fn3215(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, s, l, g, b, n, o, d, e, p, h, i, q, c, j, r int32
	var f int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if k != 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = l + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if uint32(b) < 129 {
		goto f
	}
	if uint32((b+95)&255) <= 62 {
		goto g
	}
	if uint32(b&255) < 160 {
		goto b
	}
	n = b & 255
	if n == 252 {
		goto b
	}
	if n != 224 {
		f = 2097151
		goto a
	}
b:
	if uint32(g) < uint32(l2) {
		o = b
		d = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	return 3145727
a:
	return f
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	p = o & 255
	if uint32(p) < 160 {
		goto h
	}
	h = 193
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h
	if uint32(e) < 127 {
		goto j
	}
	i = 65
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = i
	q = base.I32_extend8_s(e)
	if -3 <= q {
		goto l
	}
m:
	c = e - i + (p-h)*188
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	if 11103 < uint32(c) {
		goto d
	}
	if uint32(c-8836) <= 1879 {
		goto n
	}
	j = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
	if j != 2097151 {
		f = j
		goto a
	}
d:
	r = 2097151
	if q < 0 {
		f = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	f = r
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = k
	d = s
	goto c
f:
	return b
g:
	return b + 65216
h:
	h = 129
	goto i
j:
	i = 64
	goto k
l:
	if 62 < uint32((e+-64)&255) {
		goto d
	}
	goto m
n:
	return c + 48508
}
func Fn3453(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, i, j, k, e, l, n, o, f, p, q, b, r, s, t int32
	var u, v, w, x, y, z, c, A int32
	var d int64
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch i {
	case 0:
		goto d
	default:
	case 9, 10, 12, 13, 32:
		goto e
	case 47:
		goto f
	case 62:
		goto g
	}
h:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, y, l1, 32)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2547
	c = l1
a:
	A = m.G0
	m.G0 = A + 32
	return c
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if u != 1 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn3114(m, v, w, 16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	c = l2
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2511
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if j&16 == 0 {
		goto i
	}
j:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+44)))
	if l&1 != 0 {
		goto k
	}
	f = e
l:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, l0, f, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b
	if b == 0 {
		goto m
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	t = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = t
	c = l1 + 1
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2548
	c = l1 + 1
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2547
	c = l1 + 1
	goto a
i:
	Fn3365(m, l0)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto j
	}
b:
	return 0
k:
	Fn3366(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = o
	goto l
m:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if s == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		c = l2
		goto a
	}
	c = l2
	goto a
}
func Fn3456(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	w = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[10])))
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
	e = Fn3530(m, h, o+b+4096)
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
	Fn3114(m, z, d, 48)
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
	f = Fn3530(m, k, s)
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
func Fn3702(m *base.Module, l0 int32, l1 int32) int32 {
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
	w = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>18)&63)+uint32(_consts[11]))))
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
	B = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>12)&63)+uint32(_consts[11]))))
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
	G = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>6)&63)+uint32(_consts[11]))))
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
	L = int32(*(*uint8)(unsafe.Add(a, uint32(i&63)+uint32(_consts[11]))))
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
func Fn3812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, n, f, b, c, o, p, q, h, g, r, s, t, u, v, w int32
	var k, d, e, i, l int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = j + n
	if n == 0 {
		goto c
	}
	if uint32(l3) < 3 {
		goto c
	}
	b = l2
	c = j
h:
	o = c + 1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if p != 61 {
		goto d
	}
	if uint32(f) <= uint32(o) {
		goto d
	}
	q = 2
	h = c + q
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	r = *(*int32)(unsafe.Add(a, uint32(g<<(uint(q)%32))+uint32(_consts[12])))
	if r < 0 {
		goto e
	}
	if uint32(f) <= uint32(h) {
		goto e
	}
	s = c + 3
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	u = *(*int32)(unsafe.Add(a, uint32(t<<2)+uint32(_consts[12])))
	if 0 <= u {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = 61
	d = s
	e = b + 12
a:
	if uint32(f) <= uint32(d) {
		i = d
		l = e
		goto f
	}
	if uint32(e) < uint32(l2+l3<<2-8) {
		b = e
		c = d
		goto h
	}
	i = d
	l = e
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l1))) = f - i
	return (l - l2) >> 2
c:
	i = j
	l = l2
	goto f
b:
	d = k
	e = b + 4
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	k = o
	goto b
e:
	if g != 13 {
		goto g
	}
	if uint32(f) <= uint32(h) {
		goto g
	}
	v = c + 3
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if w == 10 {
		d = v
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	k = v
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = u | r<<4
	k = s
	goto b
g:
	if g == 10 {
		d = h
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = 61
	d = h
	e = b + 8
	goto a
}
func Fn3882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn3932(m, d, 2913, l2)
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
	t = Fn9502(m, D, E, I, 17)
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
	o = Fn9502(m, u, v, z, 17)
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
func Fn3885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn3932(m, d, 2914, l2)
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
	t = Fn9502(m, D, E, I, 17)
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
	o = Fn9502(m, u, v, z, 17)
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
func Fn4282(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, R, c, w, S, T, j, k, U, l, V, W, x, y, z, A int32
	var h, B, X, Y, Z, aa, ab, C, D, b, ac, i, E, ad, ae, n int32
	var F, af, o, p, G, ag, ah, e, ai, f, H, aj, I, ak, al, q int32
	var J, am, K, r, d, an, s, L, ao, ap, aq, ar, N, t, as, g int32
	var at, au, O, u, av, aw, ax, P, ay, Q, az int32
	_ = W
	v = 0
	R = m.G0
	c = R - 32
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, _consts[13]))
	S = *(*int32)(unsafe.Add(a, uint32(w)+32))
	T = *(*int32)(unsafe.Add(a, uint32(w)+36))
	if S != T {
		goto f
	}
	P = 0
	Fn4141(m, P, 9219282, P)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Q = 0
	Fn4141(m, Q, 9219421, Q)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	j = *(*int32)(unsafe.Add(a, _consts[14]))
	k = Fn4206(m, l0, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	l = Fn4222(m, k)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = l
	if l == 0 {
		goto g
	}
	if k != 0 {
		goto h
	}
i:
	W = 25543944
	x = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = j
	if j != x {
		goto j
	}
k:
	b = Fn4221(m, l0, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i == 0 {
		n = v
		goto c
	}
	E = i + 16
	ad = Fn27963(m, E, 8620502)
	a = m.M
	if ad == 0 {
		n = v
		goto c
	}
	ae = Fn27963(m, E, 9214126)
	a = m.M
	n = base.B2i32(ae == 0)
c:
	*(*uint8)(unsafe.Add(a, uint32(b)+265)) = uint8(n)
	F = *(*int32)(unsafe.Add(a, uint32(b)+284))
	af = *(*int32)(unsafe.Add(a, uint32(b)+288))
	o = F + af
	p = *(*int32)(unsafe.Add(a, _consts[15]))
	if o != p {
		goto l
	}
	e = i
m:
	ai = *(*int32)(unsafe.Add(a, _consts[13]))
	f = ai + 24
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if H == 0 {
		goto n
	}
	I = H
o:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	al = *(*int32)(unsafe.Add(a, _consts[16]))
	q = al ^ I
	J = *(*int32)(unsafe.Add(a, uint32(f)+12))
	am = base.I32_rem_u_s(q, J)
	K = ak + am<<2
	r = *(*int32)(unsafe.Add(a, uint32(K)))
	if r != 0 {
		goto p
	}
q:
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if J != t {
		goto r
	}
	O = 0
s:
	u = O
d:
	if u != 0 {
		goto t
	}
e:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+288))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = (ax + 7) & -8
	m.G0 = c + 32
	return b
a:
	return 0
h:
	base.MemoryFill(m, l, int32(0), k)
	goto i
j:
	y = 24
	z = x * y
	A = *(*int32)(unsafe.Add(a, _consts[17]))
	h = z + A - 16
	B = j*y - z
u:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if X != 0 {
		goto v
	}
w:
	C = 24
	D = B + C
	if D != 0 {
		h = h - C
		B = D
		goto u
	}
	goto k
v:
	Y = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = Y - 1
	Z = *(*int32)(unsafe.Add(a, _consts[19]))
	aa = *(*int32)(unsafe.Add(a, uint32(h+8)))
	ab = *(*int32)(unsafe.Add(a, uint32(h+4)))
	*(*int32)(unsafe.Add(a, uint32(A+(Z|aa)<<2))) = ab
	goto w
l:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i + 16
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = p
	if uint32(o) < uint32(p) {
		goto x
	}
	G = 2
y:
	Fn4139(m, G, 9302020, c+16)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	e = ah
	goto m
x:
	G = 1
	goto y
n:
	aj = Fn11765(m, e)
	a = m.M
	I = aj
	goto o
p:
	d = r
z:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if an != q {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != s {
		goto A
	}
B:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aq == 1 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	u = d
	goto d
b:
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if N != 0 {
		d = N
		goto z
	}
	goto q
A:
	L = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if L != ao {
		goto b
	}
	ap = Fn27942(m, s+16, e+16, L)
	a = m.M
	if ap != 0 {
		goto b
	}
	goto B
C:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = b
	u = d
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t + 1
	as = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = as + t*20
	at = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = at + 1
	au = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = r
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	*(*int32)(unsafe.Add(a, uint32(K))) = g
	O = g
	goto s
t:
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(c))) = av + 16
	Fn4139(m, 3, 9261262, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn4342(m *base.Module, l0 int32, l1 int32) {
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
	k = Fn9542(m, e, j)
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
	Fn9525(m, l, o, 0, p, n)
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
	D = int32(*(*uint16)(unsafe.Add(a, _consts[20])))
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(D)
	E = *(*int32)(unsafe.Add(a, _consts[21]))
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
	Fn9524(m, i, i)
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
	Fn9538(m, 1)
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
	Fn11207(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto k
n:
	Fn11591(m, c)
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
	Fn11869(m, 0, 8893807, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
m:
	T = Fn27948(m, b+32, 9209722)
	a = m.M
	if T != 0 {
		goto o
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	Fn4327(m, b, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn4461(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, o, p, f, q, g, h, c, r, s, t, u, v int32
	var w, x, i, d, y, j, z, A, B, C, D, E, F, e, G, H int32
	var I int32
	k = m.G0
	b = k - 48
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 44
	n = Fn9560(m, l, 8580241, b+16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+44))
	f = Fn27939(m, p, b+40, 10)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, _consts[5]))
	if base.B2i32(g != 68)&base.B2i32(g != 28) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 48
	return
a:
	return
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(h-8)))
	r = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if r == 0 {
		goto f
	}
	v = int32(*(*uint16)(unsafe.Add(a, _consts[20])))
	*(*uint16)(unsafe.Add(a, uint32(c)+36)) = uint16(v)
	w = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = w
	x = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if x != 0 {
		goto g
	}
h:
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = Fn27143(m, D, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 1 {
		goto i
	}
	e = 0
	Fn4465(m, c, e, 7, e, e, 8978074, 1240)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn27948(m, c+32, 9209722)
	a = m.M
	if H != 0 {
		goto j
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	s = *(*int32)(unsafe.Add(a, uint32(h)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 16
	Fn11869(m, 0, 8893807, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
g:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = i
	d = *(*int32)(unsafe.Add(a, uint32(c)+92))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	j = y - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j == i {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if A&-1008 != 0 {
		goto e
	}
	Fn11207(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 0
	goto h
k:
	Fn11591(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto e
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
j:
	Fn4327(m, c, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4775(m *base.Module, l0 int32, l1 int32) {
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
	X = Fn9560(m, W, 9066092, b+32)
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
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if ae != 1 {
		goto e
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(k)+228)))
	if af&128 != 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, _consts[23]))
	z = 0
	ah = Fn10001(m, ag, z, 8401616, z)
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
	ab = *(*int32)(unsafe.Add(a, _consts[23]))
	y = 0
	ac = Fn10001(m, ab, y, 8490495, y)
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
	ao = Fn27942(m, g+16, c+16, E)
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
	aI = Fn4818(m, aH, b+44)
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
	aK = *(*int32)(unsafe.Add(a, _consts[24]))
	aL = Fn10001(m, aK, 0, 8580213, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn9438(m, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
k:
	aj = Fn11765(m, c)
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
	ar = Fn4880(m, e)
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
	aE = Fn27942(m, j+16, d+16, O)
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
	av = *(*int32)(unsafe.Add(a, _consts[24]))
	aw = Fn10001(m, av, 0, 8787063, b+16)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
s:
	az = Fn11765(m, d)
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
func Fn4921(m *base.Module, l0 int32, l1 int32) {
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
	F = Fn9548(m, g, b+12, s)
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
	Fn9525(m, t, v, 0, w, u)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	c = Fn8905(m, r+16, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if c == 0 {
		goto k
	}
	J = Fn8904(m, c, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = Fn12066(m, c, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn9438(m, c)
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
	Fn9524(m, l, 2)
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
	C = Fn27955(m, f+q)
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
	o = Fn9542(m, e, n)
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
	*(*int32)(unsafe.Add(a, _consts[25])) = 29
	goto b
l:
	Fn9438(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	*(*int32)(unsafe.Add(a, _consts[25])) = 63
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	R = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, _consts[25])) = R
	goto b
}
func Fn4934(m *base.Module, l0 int32, l1 int32) {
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
	C = Fn9548(m, f, b+28, i)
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
	Fn9525(m, l, k, n, n, j)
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
	I = Fn9548(m, d, b+24, 1)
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
		t = 8710061
	}
D:
	c = t
a:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	Fn9532(m, 1, 8681064, b+16)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto c
h:
	h = 2
	Fn9524(m, h, h)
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
	S = int32(*(*int16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[26]))))
	g = S
G:
	if 0 <= g {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	if w == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	*(*int32)(unsafe.Add(a, _consts[25])) = w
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
	G = Fn4916(m, d, b+24)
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
	t = 8704188
	goto D
p:
	c = 8779819
	goto a
o:
	c = 8799752
	goto a
w:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	c = 8493834
	goto a
A:
	c = 8894789
	goto a
z:
	c = 8890053
	goto a
t:
	c = 8414624
	goto a
y:
	c = 8837936
	goto a
x:
	c = 8838188
	goto a
v:
	c = 8868385
	goto a
s:
	c = 8757634
	goto a
r:
	c = 8493975
	goto a
q:
	c = 8459706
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
	Fn8924(m, 0, 2, 8958235, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	*(*int32)(unsafe.Add(a, _consts[25])) = 8
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	goto c
F:
	*(*int32)(unsafe.Add(a, _consts[5])) = 28
	g = -1
	goto G
}
func Fn4971(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	B = *(*int32)(unsafe.Add(a, _consts[27]))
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
	G = *(*int32)(unsafe.Add(a, _consts[27]))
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
	J = *(*int32)(unsafe.Add(a, _consts[28]))
	Fn11869(m, J, 8501776, b)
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
func Fn5203(m *base.Module, l0 int32, l1 int32) {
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
	q = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if p == 8 {
		goto d
	}
	g = 0
e:
	r = Fn9561(m, o, g, 9067766, b)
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
	v = *(*int32)(unsafe.Add(a, _consts[30]))
	w = Fn9980(m, v, 8413189, 0)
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
	y = Fn5545(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if 0 <= y {
		goto h
	}
	Fn5012(m, d)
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
	Fn8924(m, j, 1, 9288257, j)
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
func Fn5337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	s = Fn9560(m, r, 8509548, a+32)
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
	Fn8924(m, p, 2, 9270856, p)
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
	x = Fn5471(m, l1, l5, l3, l2, 8509586, a)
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
func Fn5653(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var g, n, h, o, p, q, r, d, s, i, t, j, u, v, w, f int32
	var k, c, x, y, z, A, B, C, D, E, F, G, H, b, I, l int32
	var J, K, L, N, e int32
	g = l3
	n = l6
	*(*int32)(unsafe.Add(a, uint32(l4)+16)) = 0
	h = l4 + 12
	o = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l4)))
	q = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	Fn5440(m, h, o, p, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	s = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	i = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if i != 0 {
		goto c
	}
d:
	Fn11741(m, h, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	f = w
	k = v
e:
	if d != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l4)+16)) = d + f
	c = Fn9458(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l5
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(n)
	y = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	A = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	B = Fn5927(m, l2, g, z, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if 0 <= B {
		goto h
	}
i:
	Fn9438(m, c)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		return -1
	}
a:
	return 0
c:
	t = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	j = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	if uint32(d) < uint32(t-j) {
		f = j
		k = i
		goto e
	}
	goto d
f:
	base.MemoryCopy(m, f+k, s, d)
	goto g
j:
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F)+120)))
	if G != 1 {
		goto k
	}
	b = Fn9459(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(b))) = l7
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+172)))
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(K)
	L = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[31])))
	if L == l {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[32]))) = b
b:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(l4)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = e
	return e
h:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[33])))
	if D == 0 {
		goto j
	}
	goto i
k:
	m.T0[l7].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, l2, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[32]))) = b
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[31]))) = b
	goto b
}
func Fn5930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, n, e, o, p, q, r, s, t, g, u, v, c int32
	var h, w, x, y, z, A, B, C, D, E, F, G, d, H, f, I int32
	var i, J, K, L, N, O int32
	var P int64
	_, _, _ = x, D, N
	j = m.G0
	b = j - 32
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[34])))
	if k == 36 {
		goto c
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l2)+uint32(_consts[36]))) = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
f:
	g = 16
	u = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[36])))
	v = m.G0
	c = v - g
	m.G0 = c
	h = Fn11253(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	x = Fn11300(m, h, b+g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn11253(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	Fn9572(m, c, 8737098, 6, u)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	D = Fn11300(m, C, c)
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
	L = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[37])))
	N = Fn11300(m, L, b)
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
	r = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[36])))
	Fn5459(m, q, e, r, b+16)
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
	goto f
c:
	l = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[35])))
	n = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[36])))
	e = Fn5452(m, l, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e != 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[34])))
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
	Fn11796(m, b)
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
func Fn5964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, f, c, l, n, o, p, q, r, s, t, u, v, g, w int32
	var d, x, y, h, z, i, A, B, C, D, E, e, F, j, G, H int32
	var I, J, K int32
	var L, N int64
	_ = J
	k = m.G0
	b = k - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[35])))
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = l
	n = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(f)+96)) = n
	L = *(*int64)(unsafe.Add(a, uint32(l2)+uint32(_consts[36])))
	if L != -1 {
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+158)))
	if o != 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = c
e:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(g)+120)))
	if w == 1 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if x == 10 {
		goto g
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
b:
	m.G0 = b + 16
	return
f:
	I = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[37])))
	J = Fn11300(m, I, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
g:
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	j = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if j&65280 != 0 {
		goto h
	}
i:
	Fn11796(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
j:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if y == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	i = z - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D != 1 {
		goto k
	}
	Fn9588(m, l2+81952, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
c:
	p = Fn11253(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	r = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[35])))
	s = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[36])))
	t = Fn5522(m, r, s, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t < 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = v
	goto e
a:
	return
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = G + 1
	goto i
}
func Fn6173(m *base.Module, l0 int32, l1 int32) {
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
	s = *(*int32)(unsafe.Add(a, _consts[27]))
	if s != 0 {
		goto n
	}
o:
	t = 0
	Fn11869(m, t, 8491073, t)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	return
n:
	S = *(*int32)(unsafe.Add(a, uint32(s)+16))
	T = *(*int32)(unsafe.Add(a, _consts[38]))
	if S == T {
		goto a
	}
	goto o
b:
	return
m:
	ae = 25636660
	g = *(*int32)(unsafe.Add(a, uint32(n)+8))
	I = 0
	af = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if af&4 != 0 {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, _consts[40]))
	aj = *(*int32)(unsafe.Add(a, _consts[41]))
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
	Fn9525(m, G, H, E, 0, F)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	return
j:
	v = 1
	Fn9524(m, v, v)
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
	ag = *(*int32)(unsafe.Add(a, _consts[42]))
	if uint32(g) < uint32(ag) {
		goto x
	}
y:
	p = 0
	goto g
x:
	ah = *(*int32)(unsafe.Add(a, _consts[40]))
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
func Fn6176(m *base.Module, l0 int32, l1 int32) {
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
	z = Fn11253(m)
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
	e = Fn10048(m, D, E, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if G&268435456 != 0 {
		goto g
	}
	n = 25549336
h:
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	I = Fn9569(m, b, H)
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
	Q = Fn11285(m, N, P, b)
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
	Fn9523(m)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto b
	}
a:
	return
d:
	h = *(*int32)(unsafe.Add(a, _consts[27]))
	if h != 0 {
		goto k
	}
l:
	i = 0
	Fn11869(m, i, 8491073, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
k:
	v = *(*int32)(unsafe.Add(a, uint32(h)+16))
	w = *(*int32)(unsafe.Add(a, _consts[38]))
	if v == w {
		goto b
	}
	goto l
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23159960
	goto b
g:
	n = 25549332
	goto h
i:
	p = k
	goto j
}
func Fn6209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	k = *(*int32)(unsafe.Add(a, _consts[43]))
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
	H = *(*int32)(unsafe.Add(a, _consts[38]))
	I = Fn10001(m, H, 0, 9032986, d+-48)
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
	o = *(*int32)(unsafe.Add(a, _consts[38]))
	p = Fn10001(m, o, 0, 9031939, b)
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
	t = *(*int32)(unsafe.Add(a, _consts[38]))
	u = Fn10001(m, t, 0, 9031847, d+-16)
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
	y = *(*int32)(unsafe.Add(a, _consts[38]))
	z = Fn10001(m, y, 0, 9031541, d+-32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6306(m *base.Module) int32 {
	a := m.M
	var q, c, r, s, t, j, u, v, w, k, x, y, z, A, h, i int32
	var B, b, d, C, D, E, g, F, G, e, H, l, n, o, p, I int32
	var J, K, f int32
	q = m.G0
	c = q - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	r = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if r != 10 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[46]))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if t != 7 {
		goto c
	}
	j = Fn8035(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	v = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if v == 1 {
		goto e
	}
f:
	k = 8
	x = *(*int32)(unsafe.Add(a, _consts[46]))
	Fn8030(m, c+k, x+k, c+4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn8037(m, z)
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
	g = Fn9490(m, b, 1, d, 24)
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
	K = *(*int32)(unsafe.Add(a, _consts[45]))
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
	e = Fn9485(m, d&-8+24)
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
func Fn6332(m *base.Module, l0 int32, l1 int32) {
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
	k = Fn9560(m, j, 9287642, c)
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
	n = *(*int32)(unsafe.Add(a, _consts[49]))
	if n != 2 {
		goto c
	}
	Fn6317(m, 2, 8776215)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[48]))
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
	q = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if q&1 == 0 {
		goto d
	}
	Fn6315(m, 8462308)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	s = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	if e != 0 {
		goto b
	}
	b = Fn9461(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 85899345920
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(u)
	G = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	v = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = Fn11639(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn11407(m, b, d)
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
	Fn9438(m, b)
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
	Fn9438(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6354(m *base.Module) {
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
	T = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	v = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(v)
	U = *(*int64)(unsafe.Add(a, uint32(b)+64))
	w = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U + base.I64_extend_i32_s(w*60)
	d = b + 608
	V = *(*int64)(unsafe.Add(a, uint32(b+56)))
	x = Fn27782(m, V, d)
	a = m.M
	if x < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 24458854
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
	D = *(*int32)(unsafe.Add(a, uint32(C<<(uint(i)%32))+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int32)(unsafe.Add(a, uint32(b)+624))
	F = *(*int32)(unsafe.Add(a, uint32(E<<(uint(i)%32))+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	f = Fn9109(m, b+656, 512, 9024848, b+16)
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
	I = Fn27955(m, j)
	a = m.M
	k = 1
	J = Fn9095(m, j, I, k, k)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(b))) = L * 60
	N = Fn9111(m, b+80, 513, 8950988, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	l = b + 80
	P = Fn27955(m, l)
	a = m.M
	n = 1
	Q = Fn9095(m, l, P, n, n)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn6355(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.G0 = b + 1168
	return
b:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	t = Fn27713(m, 0, 1000, c+8)
	a = m.M
	o = *(*int64)(unsafe.Add(a, uint32(c)+8))
	p = 1000000000
	q = base.I64_div_u_s(o, p)
	*(*int64)(unsafe.Add(a, uint32(e))) = q
	u = base.I32_div_u_s(base.I32_wrap_i64(o-q*p), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(u)
	goto c
d:
	*(*int32)(unsafe.Add(a, _consts[5])) = 61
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
func Fn6379(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn6380(m, d, l1)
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
	D = Fn12035(m, l, b+16)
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
	i = Fn9485(m, h&-8+24)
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
	I = *(*int32)(unsafe.Add(a, _consts[58]))
	if I <= c {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, _consts[59]))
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
	*(*int32)(unsafe.Add(a, _consts[5])) = 8
d:
	L = *(*int32)(unsafe.Add(a, uint32(d)+20))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = Fn12017(m, L, q+16, N)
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
	F = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = F
	g = 0
	goto b
c:
	K = Fn12000(m, f)
	a = m.M
	if K != 0 {
		goto j
	}
	aa = Fn27710(m, f, 0, e)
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
	*(*int32)(unsafe.Add(a, _consts[5])) = 70
	goto d
i:
	if r == -1 {
		goto k
	}
	x = 0
	Fn8924(m, x, 2, 8898355, x)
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
	Fn9438(m, j)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
f:
	X = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = X
	g = -1
	goto b
k:
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	t = *(*int32)(unsafe.Add(a, _consts[60]))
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
	O = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[61]))))
	P = *(*int32)(unsafe.Add(a, uint32(v)+20))
	Q = Fn27816(m, O+24457136, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	R = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	Fn8924(m, 0, 2, 9241520, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto l
m:
	u = 25709480
	*(*int32)(unsafe.Add(a, _consts[60])) = u
	v = u
	goto n
o:
	w = s
	goto p
}
func Fn6573(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, c, x, y int32
	var z, A, B, C, D, E int64
	d = m.G0
	b = d - 144
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 132
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 136
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 140
	f = Fn9560(m, e, 8514385, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == -1 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if j != 16 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+140))
	o = *(*int32)(unsafe.Add(a, uint32(b)+136))
	p = Fn27479(m, b+112, n, o)
	a = m.M
	if p != 0 {
		goto e
	}
	Fn27474(m, b+104, 8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+132))
	u = *(*int32)(unsafe.Add(a, _consts[62]))
	m.T0[u].(func(*base.Module, int32, int32, int32, int32))(m, b+80, b+112, b+104, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn27475(m, b+16, 49, b+80, 24)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = Fn9465(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 206158430208
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	z = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = E
b:
	m.G0 = b + 144
	return
a:
	return
c:
	h = *(*int32)(unsafe.Add(a, _consts[27]))
	Fn6476(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
d:
	k = *(*int32)(unsafe.Add(a, _consts[63]))
	Fn9536(m, k, 2, 8747087, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
e:
	q = *(*int32)(unsafe.Add(a, _consts[63]))
	Fn9536(m, q, 1, 8510771, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6605(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, c, n, o, p, q, r, s, t, u, v, b, w, x, y, z int32
	var A, f, i, j, e, g, B, C, h, k, D, E, F, d, G int32
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	o = Fn9560(m, n, 8580241, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s != 3584 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = *(*int32)(unsafe.Add(a, _consts[64]))
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if w != 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = A + 2560
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(f) < uint32(i) {
		goto h
	}
	j = f
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	e = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if e != 0 {
		goto j
	}
	D = Fn9447(m, b, 28)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = D
b:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 10307921510400
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	base.MemoryCopy(m, d+16, v, int32(2400))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+2416)) = uint8(G)
c:
	m.G0 = c + 16
	return
a:
	return
e:
	q = *(*int32)(unsafe.Add(a, _consts[27]))
	Fn6476(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
f:
	t = *(*int32)(unsafe.Add(a, _consts[63]))
	Fn9536(m, t, 1, 8748365, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+208))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, 2560)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = y
	goto b
h:
	j = i
	goto i
k:
	Fn9435(m, 8903246)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if g != 0 {
		goto l
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g
	d = e
	goto b
l:
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = *(*int32)(unsafe.Add(a, uint32(e)+2556))
	h = B ^ (C ^ (e + 2556))
	k = 8
	if g != int32(uint32((h^base.I32_rotr(h, int32(16)))&-16711936)>>(uint(k)%32))^base.I32_rotr(h, k) {
		goto k
	}
	goto d
	goto d
}
func Fn6863(m *base.Module, l0 int32) int32 {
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
	W = *(*int32)(unsafe.Add(a, _consts[65]))
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	Fn11870(m, X, d, F)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
	c = F
	goto a
j:
	Fn10087(m, d)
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
	Fn11643(m, b)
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
	Fn11644(m, b)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		f = 0
		goto e
	}
d:
	return 0
o:
	Fn11644(m, b)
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
func Fn6977(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, r, g, h, e, s, t, u, v, i, w, x, c, y, f int32
	var z, j, A, k, B, l, C, D, E, F, n, G, H, I, d, J int32
	var K, L, N, O, P, Q, R, o, S, T, U, V, p, W int32
	_ = J
	q = m.G0
	b = q - 16
	m.G0 = b
	Fn6971(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if g == 0 {
		goto c
	}
	h = l1 + 48
	e = g
e:
	s = *(*int32)(unsafe.Add(a, uint32(e)+64))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	u = m.T0[t].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	w = *(*int32)(unsafe.Add(a, uint32(i)+64))
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	c = m.T0[x].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = f
	if j&65280 == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = A + 1
d:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	B = *(*int32)(unsafe.Add(a, uint32(k)+64))
	l = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if l != 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = F
	n = 4
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = n
	G = *(*int32)(unsafe.Add(a, _consts[27]))
	if G != 0 {
		goto c
	}
h:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	d = 0
	J = Fn11432(m, H, I, d, 8453885, 6, b, d, d, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if L != 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, _consts[27]))
	if R != 0 {
		goto b
	}
j:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	S = *(*int32)(unsafe.Add(a, uint32(o)+64))
	T = *(*int32)(unsafe.Add(a, uint32(S)+16))
	m.T0[T].(func(*base.Module, int32))(m, o)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn6971(m, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if p != 0 {
		e = p
		goto e
	}
c:
	Fn6971(m, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
f:
	m.T0[l].(func(*base.Module, int32, int32))(m, k, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[27]))
	if D == 0 {
		goto h
	}
	Fn11796(m, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = 0
	goto g
i:
	N = Fn11659(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn11796(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if N != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[27]))
	if Q == 0 {
		goto j
	}
	goto b
	goto b
}
func Fn7089(m *base.Module, l0 int32, l1 int32) {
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
	K = Fn9560(m, J, 8744695, b)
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
	ad = *(*int32)(unsafe.Add(a, _consts[66]))
	ae = Fn9980(m, ad, 8996607, 0)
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
	Fn9568(m, r, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
v:
	ah = *(*int32)(unsafe.Add(a, _consts[66]))
	ai = Fn9980(m, ah, 8504927, 0)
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
	as = Fn7064(m, r+-64, aq, G)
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
	an = *(*int32)(unsafe.Add(a, _consts[66]))
	ao = Fn9980(m, an, 8407919, 0)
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
func Fn7192(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, j, l, x, n, o, p, q, y, z, b, A, d, B, C, D int32
	var E, F, G, k, H, r, c, s, I, t, J, K, L, N, u, O int32
	var v, P, w, Q, R, S, f, g, h, i, T int32
	e = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == e {
		goto e
	}
	n = l0 + 48
	o = 1
	p = 6
	q = 9
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == 10 {
		goto f
	}
	b = n
g:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if A != 7 {
		f = b
		g = q
		h = p
		i = o
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(B) < 2 {
		goto c
	}
	C = Fn11278(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if E&64 != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = F - 1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if G != 7 {
		f = b
		g = q
		h = p
		i = o
		goto a
	}
c:
	k = j - 1
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if H&8 != 0 {
		goto h
	}
	if k == 0 {
		goto d
	}
	c = l0 - -64
	s = k
i:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c+9))))
	if I != 0 {
		goto j
	}
k:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	L = Fn11300(m, K, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L != 0 {
		goto l
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c+9))))
	if O != 0 {
		goto m
	}
n:
	w = 0
	Fn11869(m, w, 8929435, w)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	return
a:
	Fn9525(m, g, i, 0, h, f)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	return
e:
	l = 1
	Fn9524(m, l, -1)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		f = e
		g = l
		h = e
		i = e
		goto a
	}
b:
	return
f:
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	b = z + 8
	goto g
h:
	if k != 0 {
		goto o
	}
	r = 1
p:
	f = b
	g = 10
	h = 0
	i = r
	goto a
o:
	r = j
	goto p
d:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = S
	return
j:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = J + 1
	goto k
l:
	u = s - 1
	if u == 0 {
		goto d
	}
	c = c + 16
	s = u
	goto i
m:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = P - 1
	goto n
}
func Fn7212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	Fn9438(m, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	return c
s:
	T = Fn11639(m, l2)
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
	Fn27978(m, b)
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
	at = Fn27942(m, k+16, l1+16, H)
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
	ao = Fn11765(m, l1)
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
func Fn7301(m *base.Module, l0 int32, l1 int32) {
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
	y = Fn9548(m, c, b+44, g)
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
	C = Fn9548(m, d, b+40, h)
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
	Fn9525(m, n, l, o, o, k)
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
	r = Fn27707(m, b+24)
	a = m.M
	if r != 0 {
		goto l
	}
	s = 0
m:
	if s == 0 {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, _consts[5]))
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
	Fn9524(m, f, f)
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
	Fn9533(m, 1, 9211118, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
k:
	Fn9533(m, 2, 9211118, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(a, _consts[5])) = r
	s = -1
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
p:
	Fn11873(m, 8777006, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
o:
	I = Fn11253(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9572(m, l1, 8553767, 7, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9572(m, l1, 8553537, 11, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7354(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = Fn27895(m, l0, 8622652)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if i == 0 {
		goto d
	}
	Fn11753(m, b+72, i, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if l2 != 0 {
		goto e
	}
	x = Fn9462(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = 6222
	g = x
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	Fn11252(m, g, 0, j, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 70368744177664
	if l2 != 0 {
		goto g
	}
	C = Fn9477(m, 131072)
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
	Fn11252(m, n, 8, l, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn11388(m, b+72, l2, 1, 6223, b+16)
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
	Fn9438(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	Fn11312(m, n)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn11761(m, b+72)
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
	Fn11863(m, 32, 8764320, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = f
	goto c
e:
	v = Fn9436(m, 44)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 6221
	g = v
	goto f
g:
	A = Fn9436(m, 131072)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = A
	goto h
i:
	Fn27978(m, c)
	a = m.M
	goto b
}
func Fn7423(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, D, E, n, o, F, d, G, p, q, H, r, e, s, I, J int32
	var t, u, v, w, f, g, h, i, K, L, N, O, x, y, P, j int32
	var Q, b, z, l, R, A, B, S, T, k, C, U, V int32
	c = 0
	D = m.G0
	m.G0 = D - 32
	E = m.G0
	if E < c {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(n-3) <= 4294967293 {
		goto h
	}
	d = l0 + 48
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G != 6 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if r != 0 {
		e = r
		goto e
	}
	t = 0
j:
	if n == 1 {
		goto f
	}
	u = l0 - -64
	v = 9
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if w == v {
		goto k
	}
	if w == 1 {
		goto f
	}
	f = v
	g = u
	h = 2
	i = 15
b:
	Fn9525(m, f, h, 0, i, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
l:
	V = m.G0
	m.G0 = V + 32
	return
g:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn9208(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	b = 0
	z = t + 16
	l = Fn9259(m, z, b, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if l == 0 {
		k = b
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if A == 0 {
		k = b
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)+36))
	if B == 0 {
		k = b
		goto d
	}
	S = m.T0[B].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, z, 8, j)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	k = S
d:
	if k != 0 {
		goto m
	}
	C = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = C
	Fn9209(m, j)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto l
f:
	x = *(*int32)(unsafe.Add(a, _consts[67]))
	if x != 0 {
		j = x
		goto c
	}
	y = Fn9266(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = y
	j = y
	goto c
k:
	L = *(*int32)(unsafe.Add(a, _consts[68]))
	N = Fn11503(m, u, 8435288, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	j = N
	goto c
h:
	o = 1
	Fn9524(m, o, 2)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		f = o
		g = c
		h = c
		i = c
		goto b
	}
a:
	return
e:
	s = 16
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	J = Fn27955(m, e+s)
	a = m.M
	if I == J {
		t = e
		goto j
	}
	f = 9
	g = d
	h = 1
	i = s
	goto b
i:
	p = 1
	q = Fn9542(m, d, p)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if q != 0 {
		e = q
		goto e
	}
	f = 9
	g = d
	h = p
	i = 16
	goto b
m:
	C = 3
	goto n
}
func Fn7435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	p = Fn9261(m, l0, int32(uint32(l2)>>8)&4, b+144, l3)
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
	f = Fn9264(m, l0, 8990680, l2|8, 0, l3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if f == 0 {
		c = d
		goto b
	}
	h = Fn9264(m, l1, 8989422, 8, 0, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if h == 0 {
		goto f
	}
	H = Fn9253(m, f, h, -1, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = Fn9230(m, f, 3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn9230(m, h, 3)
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
	t = Fn9261(m, l1, 2, b, l3)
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
	Fn8924(m, i, 2, 8396464, i)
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
	Fn8924(m, j, 2, 8396524, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = d
	goto b
d:
	e = Fn8905(m, l0, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if e == 0 {
		c = d
		goto b
	}
	g = Fn8905(m, l1, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if g == 0 {
		goto l
	}
	A = Fn27948(m, e, g)
	a = m.M
	Fn9438(m, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn9438(m, g)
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
	Fn9438(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto c
f:
	F = Fn9230(m, f, 3)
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
func Fn7828(m *base.Module, l0 int32, l1 int32) {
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
	y = Fn9548(m, f, c+12, k)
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
	Fn9525(m, o, l, p, p, n)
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
	Fn8924(m, 0, 2, 8891731, c)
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
	Fn9524(m, i, i)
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
	q = *(*int32)(unsafe.Add(a, _consts[60]))
	if q != 0 {
		goto k
	}
	r = 25709480
	*(*int32)(unsafe.Add(a, _consts[60])) = r
	s = r
l:
	g = Fn27814(m, b, s)
	a = m.M
	if g == 0 {
		goto m
	}
	d = Fn27955(m, g)
	a = m.M
	e = Fn9485(m, d&-8+24)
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
func Fn8063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var X, Y, y, z, i, A, B, Z, aa, ab, ac, j, ad, k, l, ae int32
	var af, b, C, c, d, ag, ah, ai, D, aj, E, ak, F, G, f, al int32
	var am, H, n, o, e, p, I, an, ao, ap, J, aq, K, ar, L, N int32
	var g, as, at, O, q, r, P, Q, h, R, au, s, t, u, S, T int32
	var U, v, V, w, x, W, av, aw, ax, ay, az int32
	_ = ay
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+8)))
	if X != 0 {
		goto a
	}
	switch l0 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
	}
a:
	return
n:
	x = *(*int32)(unsafe.Add(a, _consts[69]))
	W = *(*int32)(unsafe.Add(a, _consts[70]))
	if x == W {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l5)))
	aw = *(*int32)(unsafe.Add(a, _consts[71]))
	ax = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	ay = Fn8064(m, av, 267, x, W-x, aw, ax, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto e
	}
	goto a
m:
	j = *(*int32)(unsafe.Add(a, uint32(l5)))
	ad = *(*int32)(unsafe.Add(a, uint32(j)+8))
	k = ad << 1 & 8
	l = 24
	ae = *(*int32)(unsafe.Add(a, uint32(j)+20))
	af = *(*int32)(unsafe.Add(a, uint32(j)+16))
	b = (k^l)*ae + k + af - l
o:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if C == 0 {
		goto b
	}
	switch C - 7 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
b:
	b = k - l + b
	goto o
l:
	if l1 == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l5)))
	y = *(*int32)(unsafe.Add(a, _consts[72]))
	if y == 3 {
		goto r
	}
	z = l1
s:
	if l1 == 291 {
		goto t
	}
	i = l1
u:
	if 1 < uint32(y) {
		goto v
	}
	A = i
w:
	if l1 == 59 {
		goto x
	}
	B = i
y:
	Z = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	aa = Fn8064(m, Y, B, l3, l4, l2, Z, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto e
	}
	if aa != 0 {
		goto a
	}
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(l5)+8)) = uint8(ac)
	return
r:
	z = 395
	goto s
t:
	i = z
	goto u
v:
	A = 396
	goto w
x:
	B = A
	goto y
e:
	return
f:
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	au = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if au != l4 {
		goto b
	}
	s = 0
	if l4 == s {
		w = s
		goto g
	}
	t = R + 16
	u = l3
	S = l4
z:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if T == U {
		goto A
	}
	w = T - U
g:
	if w != 0 {
		goto b
	}
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(h))) = l1
	return
q:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = P + 48
	h = P + 32
	goto f
p:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	d = 0
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ag&4 != 0 {
		goto B
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = *(*int32)(unsafe.Add(a, uint32(E+(ak|d)<<2)))
	if F == -1 {
		n = d
		goto c
	}
	G = F
C:
	f = G + E
	al = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if al != d {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if am != 0 {
		goto h
	}
	o = f
i:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	p = 1
	I = 0
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if an&4 != 0 {
		goto D
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = *(*int32)(unsafe.Add(a, uint32(K+(ar|p)<<2)))
	if L == -1 {
		q = I
		goto d
	}
	N = L
E:
	g = N + K
	as = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if as != p {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if at != 0 {
		goto j
	}
	r = g
k:
	Q = r
	h = o
	goto f
c:
	o = n
	goto i
B:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(d) < uint32(ah) {
		goto F
	}
G:
	o = 0
	goto i
F:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = ai + 0
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if aj != 0 {
		n = D
		goto c
	}
	goto G
H:
	n = d
	goto c
h:
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if H != -1 {
		G = H
		goto C
	}
	goto H
d:
	r = q
	goto k
D:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(p) < uint32(ao) {
		goto I
	}
J:
	r = 0
	goto k
I:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+16))
	J = ap + 16
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if aq != 0 {
		q = J
		goto d
	}
	goto J
K:
	q = I
	goto d
j:
	O = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if O != -1 {
		N = O
		goto E
	}
	goto K
A:
	v = 1
	V = S - v
	if V != 0 {
		t = t + v
		u = u + v
		S = V
		goto z
	}
	w = s
	goto g
}
func Fn8288(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8348(m *base.Module, l0 int32, l1 int32) int32 {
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
	H = Fn27955(m, l1)
	a = m.M
	I = 0
	if I < H {
		goto x
	}
	J = I
y:
	i = J
z:
	j = Fn9485(m, i+3)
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
	Fn9438(m, j)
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
	ak = m.T0[F].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, ah, 9355702, ai, aj)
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
	B = Fn27955(m, o)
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
	U = Fn12625(m, l1, 8453920)
	a = m.M
	if U == 0 {
		d = c
		goto a
	}
	d = 25496288
	goto a
o:
	S = Fn12625(m, l1, 8627710)
	a = m.M
	if S != 0 {
		goto H
	}
	T = Fn12625(m, l1, 8523172)
	a = m.M
	if T == 0 {
		d = c
		goto a
	}
	e = 25496208
	goto d
p:
	R = Fn12625(m, l1, 8478903)
	a = m.M
	if R == 0 {
		d = c
		goto a
	}
	e = 25496048
	goto d
q:
	Q = Fn12625(m, l1, 8473150)
	a = m.M
	if Q == 0 {
		d = c
		goto a
	}
	e = 25495968
	goto d
H:
	e = 25496128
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
	u = Fn12230(m, t, l1)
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
	x = Fn12230(m, w, l1)
	a = m.M
	if x != 0 {
		l = x
		goto m
	}
e:
	X = Fn12167(m, l1)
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
func Fn8419(m *base.Module, l0 int32, l1 int32) {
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
	A = *(*int32)(unsafe.Add(a, _consts[73]))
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
	B = Fn9561(m, y, n, 9286843, c+-48)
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
	g = Fn12257(m, f, -1, q)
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
	k = Fn13137(m, d, s)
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
	v = Fn13125(m, d)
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
	Fn11869(m, o, 8490453, o)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 8825227
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	Fn9533(m, 2, 8683396, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
k:
	J = Fn13137(m, d, s)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == -1 {
		goto q
	}
	L = Fn13125(m, d)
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
	t = Fn13135(m, d, i)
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
func Fn8463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	N = Fn27942(m, g+16, l1+16, z)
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
	Fn11796(m, b+8)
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
	Z = Fn11584(m, l0, l1, l2, l3)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	v = base.B2i32(Z != 0)
	goto g
j:
	H = Fn11765(m, l1)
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
		V = *(*int32)(unsafe.Add(a, _consts[45]))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
		e = 6
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = Fn9485(m, c&-8+24)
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
	W = Fn11659(m, b+8)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	u = W
	goto i
}
func Fn8596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, c, b, s, t, u, e, g, v, w, x, y, h, z, A, B int32
	var C, i, D, E, F, G, H, I, J, j, K, L, N, d, O, k int32
	var P, Q, R, S, T, U, V, l, W, X, Y, Z, n, aa, o, p int32
	var q, ab, f int32
	_, _ = B, U
	r = l3
	c = m.G0
	b = c + -64
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	m.T0[t].(func(*base.Module, int32))(m, c+-52)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1073741824
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	e = 0
	if l1&2048 == e {
		d = e
		goto b
	}
	if l2&2048 == 0 {
		goto c
	}
	if l1&1073741824 != 0 {
		goto f
	}
	g = int32(uint32(l1)>>5) & 2
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	v = *(*int32)(unsafe.Add(a, uint32(b)+20))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, l0, c+-52)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+96))
	B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, h, 21, c+-56)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+104))
	F = m.T0[E].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 1 {
		d = e
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+696))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	m.T0[I].(func(*base.Module, int32, int32))(m, l0+692, 6)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	K = *(*int32)(unsafe.Add(a, uint32(j)+556))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	m.T0[L].(func(*base.Module, int32, int32, int32, int32))(m, j, 2002, 9209277, 9078440)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = 1
b:
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	k = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if k != 0 {
		p = k
		q = d
		goto d
	}
	f = d
e:
	m.G0 = b - -64
	return f
a:
	return 0
d:
	m.T0[p].(func(*base.Module, int32))(m, c+-52)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	f = q
	goto e
c:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+696))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	m.T0[Q].(func(*base.Module, int32, int32))(m, l0+692, 6)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	T = *(*int32)(unsafe.Add(a, uint32(S)+180))
	U = m.T0[T].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	W = *(*int32)(unsafe.Add(a, _consts[74]))
	X = *(*int32)(unsafe.Add(a, uint32(l)+556))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	m.T0[Y].(func(*base.Module, int32, int32, int32, int32))(m, l, 2006, 9209277, W)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	n = 1
	aa = *(*int32)(unsafe.Add(a, uint32(b)+20))
	o = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if o == 0 {
		f = n
		goto e
	}
	p = o
	q = n
	goto d
f:
	g = 1
	goto g
}
func Fn9093(m *base.Module) {
	a := m.M
	var l, d, n, o, p, q, e, c, r, s, t, f, u, g, v, h int32
	var w, i, x, b, y, z, j, A, k, B, C int32
	var D int64
	_, _ = s, B
	l = m.G0
	d = l - 16384
	m.G0 = d
	Fn11516(m, 25634384)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[75]))
	if o != 0 {
		goto e
	}
f:
	p = *(*int32)(unsafe.Add(a, _consts[76]))
	if p == 0 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if q&1 != 0 {
		goto b
	}
g:
	e = *(*int32)(unsafe.Add(a, _consts[78]))
	if e == 0 {
		goto b
	}
	c = m.T0[e].(func(*base.Module, int32, int32) int32)(m, d, 16384)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c != 0 {
		goto h
	}
i:
	t = 1
	*(*uint8)(unsafe.Add(a, _consts[77])) = uint8(t)
b:
	f = *(*int32)(unsafe.Add(a, _consts[79]))
	if f != 0 {
		goto j
	}
k:
	g = *(*int32)(unsafe.Add(a, _consts[80]))
	if g != 0 {
		goto l
	}
m:
	h = *(*int32)(unsafe.Add(a, _consts[81]))
	if h != 0 {
		goto n
	}
o:
	i = *(*int32)(unsafe.Add(a, _consts[82]))
	if i != 0 {
		goto p
	}
q:
	b = *(*int32)(unsafe.Add(a, _consts[83]))
	if b != 0 {
		goto r
	}
s:
	k = *(*int32)(unsafe.Add(a, _consts[84]))
	if k != 0 {
		goto t
	}
c:
	m.G0 = d + 16384
	return
a:
	return
e:
	*(*int32)(unsafe.Add(a, _consts[75])) = 0
	goto f
u:
	if c == 16384 {
		goto g
	}
	goto b
h:
	s = 25634432
	D = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, _consts[85])) = D + base.I64_extend_i32_u(c)
	if 16383 < uint32(c) {
		goto u
	}
	goto i
j:
	Fn9438(m, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = 0
	goto k
l:
	Fn9438(m, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[80])) = 0
	goto m
n:
	Fn9438(m, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = 0
	goto o
p:
	Fn9438(m, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[82])) = 0
	goto q
r:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if y&64 != 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	j = z - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		goto d
	}
	Fn9438(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, _consts[83])) = 0
	goto s
t:
	B = m.T0[k].(func(*base.Module) int32)(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn9217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, b, h, r, s, t, c, u, d, v, w, x, i, y, j, k int32
	var z, A, B, l, C, n, D, f, o, E, p, F, G, H, I, J int32
	var e, K, L, N, O, q, P int32
	var Q, R, S int64
	g = m.G0
	b = g + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5
	h = Fn11844(m, 0, l4, l5)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if l0 != 0 {
		goto b
	}
	c = 9001149
c:
	if l2&8 != 0 {
		goto d
	}
	d = Fn9493(m, 1, 28)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	if c != 0 {
		goto e
	}
	i = 0
f:
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	j = *(*int32)(unsafe.Add(a, _consts[86]))
	if j != 0 {
		goto g
	}
	k = Fn9462(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = k
	Fn11252(m, k, 8, 7239, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[86]))
	l = B
h:
	C = Fn27955(m, c)
	a = m.M
	n = Fn11250(m, l, c, C)
	a = m.M
	if n != 0 {
		goto i
	}
	f = g + -48
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 7240
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	E = Fn27955(m, c)
	a = m.M
	p = *(*int32)(unsafe.Add(a, _consts[86]))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if F&128 != 0 {
		goto j
	}
	I = Fn9460(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	e = I
k:
	K = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = K
	Q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	L = Fn11292(m, p, c, E, g+-16)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(L)))
	q = O
l:
	Fn11514(m, q, g+-20)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
m:
	m.G0 = b - -64
	return
a:
	return
b:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+20))
	c = t
	goto c
d:
	Fn9213(m, c, l1, 0, 2, 1, l3, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto m
e:
	w = Fn9494(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = w
	goto f
g:
	l = j
	goto h
i:
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	q = D
	goto l
j:
	G = Fn9436(m, 28)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = G
	goto k
}
func Fn9454(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, z, n, o, c, d, g, p, h, q, r, A, i, s, t, u int32
	var e, j, B, v, C, k, w, D, E, F, G, H, I, f, x, l int32
	var J, K, L, y, N, O int32
	b = *(*int32)(unsafe.Add(a, _consts[64]))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+232)))
	n = z << 1
	if uint32(l0) <= uint32(n^-1) {
		goto d
	}
	Fn9435(m, 8663063)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn9435(m, 8903246)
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
	H = Fn9449(m, b, d)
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
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[87])))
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
	D = Fn9447(m, b, h)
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
	F = Fn9448(m, b, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = F
	goto b
}
func Fn9671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, e, h, f, i, j, g, d, l, c, n, o, p, q, r, b int32
	var s int32
	k = l0
	e = *(*int32)(unsafe.Add(a, _consts[88]))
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
	d = Fn9485(m, g)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, _consts[88])) = d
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
		b = 25635608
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
func Fn9715(m *base.Module, l0 int32, l1 int32) {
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
	s = Fn9542(m, i, r)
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
	Fn9525(m, y, x, 0, v, w)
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
	K = *(*int32)(unsafe.Add(a, _consts[89]))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	N = *(*int32)(unsafe.Add(a, _consts[90]))
	O = *(*int32)(unsafe.Add(a, uint32(N)+112))
	Fn9644(m, K, L, O, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, _consts[27]))
	if Q != 0 {
		goto e
	}
	if e != 0 {
		goto l
	}
	B = 1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	S = *(*int32)(unsafe.Add(a, _consts[89]))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = *(*int32)(unsafe.Add(a, _consts[90]))
	V = *(*int32)(unsafe.Add(a, uint32(U)+340))
	Fn9644(m, S, T, V, b)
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
	Fn9524(m, 0, 2)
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
	o = Fn9542(m, h, 1)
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
func Fn9784(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, h, q, c, r, s, d, i, t, u, e, j, k, v int32
	var w, x, f, y, l, z, A, B, C, n, D, g, E int32
	_ = A
	o = m.G0
	b = o - 80
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	if p != 1 {
		goto e
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if s == 1 {
		goto f
	}
	i = l0 + 48
	t = Fn9627(m, i, b+32, b+12, b+8)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e != 0 {
		goto g
	}
	j = 9
h:
	if e != 0 {
		goto i
	}
	k = 13
j:
	Fn9525(m, j, 1, e, k, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
e:
	h = 1
	Fn9524(m, h, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = 0
	Fn9525(m, 1, c, c, c, c)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto b
	}
a:
	return
c:
	Fn9622(m, b+12)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if x == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, _consts[92]))
	y = *(*int32)(unsafe.Add(a, _consts[93]))
	l = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if l&65280 == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = z + 1
d:
	A = Fn11746(m, 25636600, 25636552)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if C == 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, _consts[91])) = n
	D = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, _consts[93])) = D
	g = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, _consts[92])) = g
	if n&65280 == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = E + 1
	goto b
f:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	goto c
g:
	j = 11
	goto h
i:
	k = 0
	goto j
k:
	*(*int32)(unsafe.Add(a, _consts[91])) = 0
	goto b
}
func Fn9810(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, C, d, D, c, b, E, F, G, H, e, I, q, J, j, k int32
	var r, s, t, f, u, g, v, K, l, L, N, O, w, x, P, Q int32
	var h, R, i, y, z, A, S, T, B, U, V, W, n, o, X int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p&-2 != 2 {
		goto e
	}
	c = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[94]))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if E == 8 {
		goto f
	}
	l = b
g:
	if l == 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fn9525(m, 3, 1, N+16, 0, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return
e:
	Fn9524(m, 2, 3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = 0
	Fn9525(m, 1, d, d, d, d)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		return
	}
a:
	return
b:
	w = l0 - -64
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if x != 8 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	h = Q
j:
	if p == 2 {
		goto k
	}
	i = l0 + 80
	y = 0
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if z != 8 {
		goto l
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	n = W
	o = y
d:
	Fn9811(m, l1, c, h, n, o)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	return
f:
	F = *(*int32)(unsafe.Add(a, _consts[90]))
	G = *(*int32)(unsafe.Add(a, uint32(F)+84))
	if b == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if e == b {
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if I&1 != 0 {
		goto m
	}
	t = e
n:
	f = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = base.B2i32(f == b)
	if f == b {
		g = u
		goto c
	}
	if f != 0 {
		t = f
		goto n
	}
	g = u
c:
	v = g
o:
	if v != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[94]))
	l = K
	goto g
m:
	q = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if q == 0 {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+288))
	j = J
	k = q - 1
q:
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	s = base.B2i32(r == b)
	if r == b {
		g = s
		goto c
	}
	if k != 0 {
		j = j + 4
		k = k - 1
		goto q
	}
	g = s
	goto c
p:
	v = 0
	goto o
h:
	Fn9525(m, 9, 1, 0, 18, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return
i:
	if x == 1 {
		h = 0
		goto j
	}
	Fn9525(m, 9, 2, 0, 19, w)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return
k:
	Fn9811(m, l1, c, h, 0, G)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return
l:
	A = 0
	switch z - 1 {
	case 0:
		n = A
		o = y
		goto d
	default:
	case 5:
		goto r
	}
	B = Fn9542(m, i, 3)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if B != 0 {
		n = A
		o = B
		goto d
	}
	Fn9525(m, 9, 3, 0, 35, i)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	return
r:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn9811(m, l1, c, h, 0, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	return
}
func Fn10195(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn11795(m, K)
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
	y = Fn11660(m, b)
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
	Fn11636(m, 18)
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
func Fn10204(m *base.Module, l0 int32, l1 int32) int32 {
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
	u = Fn11682(m, g, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = w
	b = u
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
	Fn11795(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	B = *(*int32)(unsafe.Add(a, _consts[27]))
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
	E = 25491588
	F = *(*int32)(unsafe.Add(a, _consts[95]))
	o = F - 1
	*(*int32)(unsafe.Add(a, _consts[95])) = o
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if o == 0 {
		goto k
	}
l:
	G = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if G == 1 {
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
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	return C
d:
	K = Fn10119(m, l0, s)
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
	H = 25491588
	I = *(*int32)(unsafe.Add(a, _consts[95]))
	q = I - 1
	*(*int32)(unsafe.Add(a, _consts[95])) = q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if q == 0 {
		goto o
	}
p:
	J = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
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
	*(*int32)(unsafe.Add(a, _consts[95])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto l
n:
	return l1 + 56
o:
	*(*int32)(unsafe.Add(a, _consts[95])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto p
}
func Fn10210(m *base.Module, l0 int32, l1 int32) int32 {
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
	u = Fn11682(m, g, i)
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
	Fn11795(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	B = *(*int32)(unsafe.Add(a, _consts[27]))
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
	E = 25491588
	F = *(*int32)(unsafe.Add(a, _consts[95]))
	o = F - 1
	*(*int32)(unsafe.Add(a, _consts[95])) = o
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if o == 0 {
		goto k
	}
l:
	G = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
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
	K = Fn10119(m, l0, s)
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
	H = 25491588
	I = *(*int32)(unsafe.Add(a, _consts[95]))
	q = I - 1
	*(*int32)(unsafe.Add(a, _consts[95])) = q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if q == 0 {
		goto o
	}
p:
	J = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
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
	*(*int32)(unsafe.Add(a, _consts[95])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto l
n:
	return l1 + 56
o:
	*(*int32)(unsafe.Add(a, _consts[95])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto p
}
func Fn10224(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, z, c, o, p, A, B, C, q, D, E, d, e, F, G, f int32
	var H, r, g, h, i, s, t, u, j, v, k, I, J, K, L, N int32
	var O, w, x, P, Q, R, y int32
	var S, T, U, V, l, n float64
	_ = N
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + z
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o != 4 {
		goto h
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if p != 4 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if B != C {
		goto a
	}
b:
	return l1 + 56
f:
	return y
a:
	N = 25491588
	O = *(*int32)(unsafe.Add(a, _consts[95]))
	w = O - 1
	*(*int32)(unsafe.Add(a, _consts[95])) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if w == 0 {
		goto j
	}
k:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if P != 1 {
		y = x
		goto f
	}
	Q = Fn10119(m, l0, x)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	return Q
l:
	K = Fn11707(m, d, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	if K != 0 {
		goto b
	}
	goto a
c:
	I = Fn10216(m, l0, l1, c, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto d
	}
	y = I
	goto f
m:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if E != 6 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == e {
		goto b
	}
	F = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if F <= 57 {
		goto n
	}
o:
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f != H {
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
	U = *(*float64)(unsafe.Add(a, uint32(c)))
	V = *(*float64)(unsafe.Add(a, uint32(b)))
	l = U
	n = V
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
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*float64)(unsafe.Add(a, uint32(b)))
	l = base.F64_convert_i32_s(A)
	n = S
	goto e
s:
	if q != 4 {
		goto c
	}
	T = *(*float64)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	l = T
	n = base.F64_convert_i32_s(D)
	goto e
n:
	G = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if G < 58 {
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
	*(*int32)(unsafe.Add(a, _consts[95])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto k
}
func Fn10225(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, z, c, o, p, A, B, C, q, D, E, d, e, F, G, f int32
	var H, r, g, h, i, s, t, u, j, v, k, I, J, K, L, N int32
	var O, w, x, P, Q, R, y int32
	var S, T, U, V, l, n float64
	_ = N
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + z
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o != 4 {
		goto h
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if p != 4 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if B != C {
		goto a
	}
b:
	N = 25491588
	O = *(*int32)(unsafe.Add(a, _consts[95]))
	w = O - 1
	*(*int32)(unsafe.Add(a, _consts[95])) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if w == 0 {
		goto j
	}
k:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if P != 1 {
		y = x
		goto f
	}
	Q = Fn10119(m, l0, x)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	return Q
f:
	return y
c:
	K = Fn10216(m, l0, l1, c, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	y = K
	goto f
a:
	return l1 + 56
l:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if E != 6 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == e {
		goto b
	}
	F = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if F <= 57 {
		goto m
	}
n:
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f != H {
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
o:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if t == u {
		goto p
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
q:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if q != 5 {
		goto r
	}
	U = *(*float64)(unsafe.Add(a, uint32(c)))
	V = *(*float64)(unsafe.Add(a, uint32(b)))
	l = U
	n = V
	goto e
h:
	switch o - 5 {
	case 0:
		goto q
	case 1:
		goto l
	default:
		goto c
	}
i:
	if p != 5 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*float64)(unsafe.Add(a, uint32(b)))
	l = base.F64_convert_i32_s(A)
	n = S
	goto e
r:
	if q != 4 {
		goto c
	}
	T = *(*float64)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	l = T
	n = base.F64_convert_i32_s(D)
	goto e
s:
	I = Fn11707(m, d, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto d
	}
	if I != 0 {
		goto b
	}
	goto a
m:
	G = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if G < 58 {
		goto s
	}
	goto n
p:
	j = 1
	v = s - j
	if v != 0 {
		h = h + j
		i = i + j
		s = v
		goto o
	}
	k = g
	goto g
d:
	return 0
j:
	*(*int32)(unsafe.Add(a, _consts[95])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto k
}
func Fn10230(m *base.Module, l0 int32, l1 int32) int32 {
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
	O = 25491588
	P = *(*int32)(unsafe.Add(a, _consts[95]))
	w = P - 1
	*(*int32)(unsafe.Add(a, _consts[95])) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if w == 0 {
		goto j
	}
k:
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if Q != 1 {
		y = x
		goto f
	}
	R = Fn10119(m, l0, x)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto d
	}
	return R
l:
	L = Fn11707(m, d, e)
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
	J = Fn10216(m, l0, l1, c, b)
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
	*(*int32)(unsafe.Add(a, _consts[95])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto k
}
func Fn10231(m *base.Module, l0 int32, l1 int32) int32 {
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
	O = 25491588
	P = *(*int32)(unsafe.Add(a, _consts[95]))
	w = P - 1
	*(*int32)(unsafe.Add(a, _consts[95])) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if w == 0 {
		goto j
	}
k:
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if Q != 1 {
		y = x
		goto f
	}
	R = Fn10119(m, l0, x)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto d
	}
	return R
f:
	return y
c:
	L = Fn10216(m, l0, l1, c, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	y = L
	goto f
a:
	return l1 + 56
l:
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
		goto m
	}
n:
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
o:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if t == u {
		goto p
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
q:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if q != 5 {
		goto r
	}
	V = *(*float64)(unsafe.Add(a, uint32(c)))
	W = *(*float64)(unsafe.Add(a, uint32(b)))
	l = V
	n = W
	goto e
h:
	switch o - 5 {
	case 0:
		goto q
	case 1:
		goto l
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
r:
	if q != 4 {
		goto c
	}
	U = *(*float64)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	l = U
	n = base.F64_convert_i32_s(E)
	goto e
s:
	J = Fn11707(m, d, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	if J != 0 {
		goto b
	}
	goto a
m:
	H = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if H < 58 {
		goto s
	}
	goto n
p:
	j = 1
	v = s - j
	if v != 0 {
		h = h + j
		i = i + j
		s = v
		goto o
	}
	k = g
	goto g
d:
	return 0
j:
	*(*int32)(unsafe.Add(a, _consts[95])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto k
}
func Fn10241(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, z, c, o, p, A, B, C, q, D, E, d, e, F, G, f int32
	var H, r, g, h, i, s, t, u, j, v, k, I, J, K, L, N int32
	var O, w, x, P, Q, R, y int32
	var S, T, U, V, l, n float64
	_ = N
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + z
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o != 4 {
		goto h
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if p != 4 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if B == C {
		goto a
	}
b:
	return l1 + 56
f:
	return y
a:
	N = 25491588
	O = *(*int32)(unsafe.Add(a, _consts[95]))
	w = O - 1
	*(*int32)(unsafe.Add(a, _consts[95])) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if w == 0 {
		goto j
	}
k:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if P != 1 {
		y = x
		goto f
	}
	Q = Fn10119(m, l0, x)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	return Q
l:
	K = Fn11707(m, d, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	if K == 0 {
		goto b
	}
	goto a
c:
	I = Fn10233(m, l0, l1, c, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto d
	}
	y = I
	goto f
m:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if E != 6 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == e {
		goto a
	}
	F = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if F <= 57 {
		goto n
	}
o:
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f != H {
		goto b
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
	if k != 0 {
		goto b
	}
	goto a
e:
	if base.F64_ne(n, l) != 0 {
		goto b
	}
	goto a
r:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if q != 5 {
		goto s
	}
	U = *(*float64)(unsafe.Add(a, uint32(c)))
	V = *(*float64)(unsafe.Add(a, uint32(b)))
	l = U
	n = V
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
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*float64)(unsafe.Add(a, uint32(b)))
	l = base.F64_convert_i32_s(A)
	n = S
	goto e
s:
	if q != 4 {
		goto c
	}
	T = *(*float64)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	l = T
	n = base.F64_convert_i32_s(D)
	goto e
n:
	G = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if G < 58 {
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
	*(*int32)(unsafe.Add(a, _consts[95])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto k
}
func Fn10247(m *base.Module, l0 int32, l1 int32) int32 {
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
	if C == D {
		goto a
	}
b:
	return l1 + 56
f:
	return y
a:
	O = 25491588
	P = *(*int32)(unsafe.Add(a, _consts[95]))
	w = P - 1
	*(*int32)(unsafe.Add(a, _consts[95])) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if w == 0 {
		goto j
	}
k:
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if Q != 1 {
		y = x
		goto f
	}
	R = Fn10119(m, l0, x)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto d
	}
	return R
l:
	L = Fn11707(m, d, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	if L == 0 {
		goto b
	}
	goto a
c:
	J = Fn10233(m, l0, l1, c, b)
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
		goto a
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if G <= 57 {
		goto n
	}
o:
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f != I {
		goto b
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
	if k != 0 {
		goto b
	}
	goto a
e:
	if base.F64_ne(n, l) != 0 {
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
	*(*int32)(unsafe.Add(a, _consts[95])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto k
}
func Fn10248(m *base.Module, l0 int32, l1 int32) int32 {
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
	if C == D {
		goto a
	}
b:
	O = 25491588
	P = *(*int32)(unsafe.Add(a, _consts[95]))
	w = P - 1
	*(*int32)(unsafe.Add(a, _consts[95])) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if w == 0 {
		goto j
	}
k:
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if Q != 1 {
		y = x
		goto f
	}
	R = Fn10119(m, l0, x)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto d
	}
	return R
f:
	return y
c:
	L = Fn10233(m, l0, l1, c, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	y = L
	goto f
a:
	return l1 + 56
l:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if F != 6 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == e {
		goto a
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if G <= 57 {
		goto m
	}
n:
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f != I {
		goto b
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
o:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if t == u {
		goto p
	}
	k = t - u
g:
	if k != 0 {
		goto b
	}
	goto a
e:
	if base.F64_ne(n, l) != 0 {
		goto b
	}
	goto a
q:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if q != 5 {
		goto r
	}
	V = *(*float64)(unsafe.Add(a, uint32(c)))
	W = *(*float64)(unsafe.Add(a, uint32(b)))
	l = V
	n = W
	goto e
h:
	switch o - 5 {
	case 0:
		goto q
	case 1:
		goto l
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
r:
	if q != 4 {
		goto c
	}
	U = *(*float64)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	l = U
	n = base.F64_convert_i32_s(E)
	goto e
s:
	J = Fn11707(m, d, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	if J == 0 {
		goto b
	}
	goto a
m:
	H = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if H < 58 {
		goto s
	}
	goto n
p:
	j = 1
	v = s - j
	if v != 0 {
		h = h + j
		i = i + j
		s = v
		goto o
	}
	k = g
	goto g
d:
	return 0
j:
	*(*int32)(unsafe.Add(a, _consts[95])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto k
}
func Fn10271(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn11207(m, e)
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
	Fn11795(m, O)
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
	Fn10100(m, c, b, 1, int32(uint32(z)>>31))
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
	Fn11795(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10281(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, s, t, b, u, c, v, w, i, x, y, z, A, o, B int32
	var d, e, C, D, f, j, E, p, F, G, q, H, I, J, g, K int32
	var L, h, k, N, r, O, P int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + l
	s = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if s == 0 {
		goto d
	}
	b = n
e:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if v == 0 {
		g = c
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if w == 10 {
		goto f
	}
	d = c
g:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if C == 10 {
		goto h
	}
	f = b
i:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	E = *(*int32)(unsafe.Add(a, uint32(f)+4))
	p = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if p&65280 != 0 {
		goto j
	}
k:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	q = G - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q == 0 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if I&-1008 != 0 {
		goto a
	}
	Fn11207(m, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
a:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	return P + 28
d:
	Fn10097(m, l, l0)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		b = 25636024
		goto e
	}
b:
	return 0
c:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if K == 10 {
		goto m
	}
	h = b
n:
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	r = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	if r&65280 == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = O + 1
	goto a
f:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if x != 0 {
		goto o
	}
	o = i + 8
	B = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if B == 0 {
		g = o
		goto c
	}
	d = o
	goto g
o:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Fn10100(m, c, b, 8, int32(uint32(z)>>31))
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto a
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	f = D + 8
	goto i
j:
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = F + 1
	goto k
l:
	Fn11795(m, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	goto a
m:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	h = L + 8
	goto n
}
func Fn10330(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, x, h, y, i, j, k, z, A, e, l, B, f, C, D, E int32
	var b, n, F, G, c, H, I, J, o, K, L, p, q, r, N, g int32
	var s, O, d, P, t, u, v, Q, R int32
	var S int64
	w = m.G0
	m.G0 = w - 32
	x = m.G0
	if x < 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + i
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if k == 0 {
		goto g
	}
	e = j
	l = k
h:
	if l&255 == 6 {
		goto i
	}
	f = Fn11641(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if f != 0 {
		b = f
		n = f
		goto d
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if D&6 == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = E
	v = 0
j:
	*(*int32)(unsafe.Add(a, uint32(l0+u)+8)) = v
b:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = m.G0
	m.G0 = R + 32
	return Q + 56
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10097(m, i, l0)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		A = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
		e = 25636024
		l = A
		goto h
	}
a:
	return 0
d:
	F = *(*int32)(unsafe.Add(a, uint32(h)+20))
	G = *(*int32)(unsafe.Add(a, uint32(F)+24))
	c = m.T0[G].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, n, y, 0)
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
	o = J - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto c
	}
	Fn9438(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if L == 0 {
		goto b
	}
	if c == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p&65280 == 0 {
		d = c
		goto e
	}
	if p&255 == 10 {
		goto k
	}
	g = c
l:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = O + 1
	d = g
e:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l0+t))) = S
	u = t
	v = P
	goto j
i:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	b = 0
	n = B
	goto d
k:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = q + 8
	N = int32(*(*uint8)(unsafe.Add(a, uint32(q)+17)))
	if N == 0 {
		d = r
		goto e
	}
	g = r
	goto l
}
func Fn10421(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn11693(m, c)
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
	Fn11795(m, N)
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
	Fn11174(m, g, l0+H, l1, l0)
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
func Fn10423(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn11695(m, c)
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
	Fn11795(m, N)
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
	Fn11174(m, g, l0+H, l1, l0)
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
func Fn10425(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = Fn10095(m, b+20, j, 2, l1, l0)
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
	o = *(*int32)(unsafe.Add(a, _consts[98]))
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
	N = Fn11543(m, L, g)
	a = m.M
	h = N
g:
	if h != 0 {
		goto f
	}
	Fn10064(m, c, 8405026)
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
	A = Fn9852(m, z, b+28, b+24, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	Fn11869(m, 0, 8656150, b)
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
	Fn10426(m, f, p, l1, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = U + 28
	goto h
j:
	H = Fn10026(m)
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
func Fn10427(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = Fn10095(m, b+20, j, 2, l1, l0)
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
	o = *(*int32)(unsafe.Add(a, _consts[98]))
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
	N = Fn11543(m, L, g)
	a = m.M
	h = N
g:
	if h != 0 {
		goto f
	}
	Fn10064(m, c, 8405026)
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
	A = Fn9852(m, z, b+28, b+24, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	Fn11869(m, 0, 8656150, b)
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
	Fn10428(m, f, p, l1, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = U + 28
	goto h
j:
	H = Fn10026(m)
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
func Fn10428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	D = Fn11175(m, l1, l2)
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
	Fn11695(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
l:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn11174(m, e, l3+u, l2, l3)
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
	Fn11176(m, l1, b, c, l2, l3)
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
	Fn11693(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return
}
func Fn10454(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn11795(m, L)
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
	z = Fn11660(m, b)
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
	Fn11636(m, 18)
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
func Fn10918(m *base.Module, l0 int32, l1 int32) int32 {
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
	q = 8968277
i:
	if f == 1 {
		goto j
	}
	r = q
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	Fn11869(m, 0, 8815984, b)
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
	q = 8462977
	goto i
j:
	r = 8770095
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
	Fn11869(m, t, 8462797, t)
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
func Fn11025(m *base.Module, l0 int32, l1 int32) int32 {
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
	v = Fn11682(m, g, i)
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
	Fn11795(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	C = *(*int32)(unsafe.Add(a, _consts[27]))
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
	F = 25491588
	G = *(*int32)(unsafe.Add(a, _consts[95]))
	o = G - 1
	*(*int32)(unsafe.Add(a, _consts[95])) = o
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if o == 0 {
		goto k
	}
l:
	H = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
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
	L = Fn10119(m, l0, s)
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
	I = 25491588
	J = *(*int32)(unsafe.Add(a, _consts[95]))
	q = J - 1
	*(*int32)(unsafe.Add(a, _consts[95])) = q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if q == 0 {
		goto o
	}
p:
	K = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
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
	*(*int32)(unsafe.Add(a, _consts[95])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto l
n:
	return l1 + 56
o:
	*(*int32)(unsafe.Add(a, _consts[95])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto p
}
func Fn11534(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, w, d, x, j, y, z, A, k, l, g, n, B, f, o, C int32
	var p, D, E, q, b, r, c, s, F, e, G, H, I, J, K, L int32
	var N, t, O, u, P, Q, R, S, T, h, v, U int32
	i = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if w != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(d)+24))
	j = Fn11256(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
	z = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if z == 0 {
		goto a
	}
	Fn11264(m, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if k <= 0 {
		goto a
	}
	l = k
	g = i
	n = i
c:
	B = *(*int32)(unsafe.Add(a, uint32(d)+184))
	f = *(*int32)(unsafe.Add(a, uint32(B+g)))
	if f != 0 {
		goto d
	}
	h = l
e:
	v = n + 1
	if v < h {
		l = h
		g = g + 4
		n = v
		goto c
	}
a:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	return U
b:
	return 0
d:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0+o)+8)))
	if C == 0 {
		goto f
	}
	q = o
g:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	r = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r + 1
	c = *(*int32)(unsafe.Add(a, uint32(f)+8))
	s = r * 24
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e = s + F
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + q
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if G&64 != 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H & -17
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if I&64 == 0 {
		goto i
	}
j:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if K == 0 {
		L = *(*int32)(unsafe.Add(a, uint32(c)+12))
		N = Fn11766(m, c+16, L)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	}
h:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = t
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = (t | O) << 2
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(u+P)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(R+u))) = s
	S = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = S + 1
	T = *(*int32)(unsafe.Add(a, uint32(d)+24))
	h = T
	goto e
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	D = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = D | 32
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	q = E
	goto g
i:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
	goto j
}
func Fn11833(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = Fn9462(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0-24)))
	Fn11252(m, g, J, 1104, 0)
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
	P = Fn11253(m)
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
	k = int32(*(*int8)(unsafe.Add(a, _consts[99])))
	if 57 < k {
		goto c
	}
	if k <= 47 {
		goto h
	}
i:
	U = 8410788
	l = 3
	n = b + 28
	f = 0
	w = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	h = base.B2i32(w == 45)
	o = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[99]))))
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
	W = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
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
	Y = Fn11302(m, v, X, b+8)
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
	Fn9579(m, c, 8783615, 5, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn11301(m, g, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto g
c:
	aa = Fn11292(m, v, 8410788, 3, b+8)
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
	T = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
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
	q = h + 8410789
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
func Fn12506(m *base.Module, l0 int32, l1 int32) int32 {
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
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[102]))))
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
	A = Fn12504(m, g, r)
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
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[101]))))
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
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[v].(func(*base.Module, int32))(m, q)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto l
	}
e:
	return 0
m:
	y = Fn12621(m, g, r)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto e
	}
	h = y
	goto n
}
func Fn12677(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, v, b, w, h, i, j, x, y, k, z, c, d, A, B, C int32
	var D, E, e, l, F, n, o, p, G, H, I, f, q, r, s, J int32
	var t, u int32
	g = 0
	v = m.G0
	b = v - 16
	m.G0 = b
	if l1 == g {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if w&67108864 != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if h == 0 {
		goto a
	}
	i = h
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = 8
	x = Fn27929(m, b+j, 23256064, 249, j, 8854)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if k == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if z == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+448))
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	A = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = A
	B = *(*int32)(unsafe.Add(a, uint32(d)+36))
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B + C - D
	Fn12359(m, l0, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	if e <= 0 {
		goto c
	}
	l = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+452)) = e - l
	F = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	if e != l {
		goto f
	}
	n = 0
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+448)) = n
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+60))
	if p == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	m.T0[p].(func(*base.Module, int32, int32))(m, G, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if 0 < f {
		goto h
	}
i:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if u != 0 {
		i = u
		goto e
	}
a:
	m.G0 = b + 16
	return
b:
	return
f:
	n = F + e*20 - 40
	goto g
h:
	q = 1
	r = f - q
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if f != q {
		goto j
	}
	t = g
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = t
	*(*int32)(unsafe.Add(a, uint32(s+r<<2))) = 0
	goto i
j:
	J = *(*int32)(unsafe.Add(a, uint32(s+f<<2-8)))
	t = J
	goto k
}
func Fn12779(m *base.Module, l0 int32) {
	a := m.M
	var j, c, b, k, d, s, t, f, u, l, v, g, w, e, x, y int32
	var z, A, h, n, B, i, C, D, E, F, G, o, p, q, H, I int32
	var r int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if 10000001 <= j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = j + 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if b <= c {
		goto c
	}
	g = c
d:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	e = w + g<<4
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if 0 < h {
		goto e
	}
	r = g
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = r + 1
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -6
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -5
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -5
	return
c:
	if 0 < b {
		goto i
	}
	d = 4
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	t = *(*int32)(unsafe.Add(a, _consts[103]))
	f = m.T0[t].(func(*base.Module, int32, int32) int32)(m, s, d<<4)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if f == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = f
	l = (d - c) << 4
	if l != 0 {
		goto l
	}
m:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	g = v
	goto d
i:
	if 134217727 < uint32(b) {
		goto h
	}
	k = 1
	d = int32(uint32(b+k)>>(uint(k)%32)) + b
	goto j
a:
	return
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -5
	return
l:
	base.MemoryFill(m, f+c<<4, int32(0), l)
	goto m
e:
	n = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if n != 0 {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, _consts[104]))
	i = m.T0[B].(func(*base.Module, int32) int32)(m, h<<2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(D+E<<4)+12)) = i
	if i == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)+20))
	o = i
	p = G
o:
	q = p << 2
	if q != 0 {
		goto p
	}
q:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	r = I
	goto f
n:
	o = n
	p = h
	goto o
p:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	base.MemoryCopy(m, o, H, q)
	goto q
}
func Fn12843(m *base.Module, l0 int32) {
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
	Fn12417(m, w)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	X = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[X].(func(*base.Module, int32))(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto d
e:
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[x].(func(*base.Module, int32))(m, e)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		goto f
	}
a:
	return
g:
	Fn12828(m, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto h
i:
	Fn12220(m, g, 0)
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
	Fn12828(m, c)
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
	G = *(*int32)(unsafe.Add(a, _consts[2]))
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
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[C].(func(*base.Module, int32))(m, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto x
y:
	Fn12417(m, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto z
A:
	Fn12826(m, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto B
o:
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[I].(func(*base.Module, int32))(m, p)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto p
q:
	K = *(*int32)(unsafe.Add(a, _consts[2]))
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
	T = *(*int32)(unsafe.Add(a, _consts[2]))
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
	Fn12829(m, P)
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
func Fn13101(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn13113(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn13153(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	z = Fn12230(m, y, p)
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
	C = Fn12230(m, B, p)
	a = m.M
	if C != 0 {
		b = C
		goto i
	}
b:
	R = Fn12167(m, p)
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
	Fn13149(m, g, l0, 1602, 9308780, ai)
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
	Y = Fn12166(m, c, 0, S, T, U, V, W, h+12)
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
	F = Fn12622(m, E)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(D)+64)) = F
	if F != 0 {
		goto a
	}
	Fn13152(m, g)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		return
	}
c:
	return
q:
	Fn13152(m, g)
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
func Fn13163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, y, g, z, k, d, b, A, B, h, l, n, C, D, o, E int32
	var i, j, p, F, q, r, G, s, t, u, v, w, H, c, x, I int32
	var J, K, e, L, N, O int32
	f = 0
	y = m.G0
	g = y - 16
	m.G0 = g
	if l0 == f {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if z != 0 {
		goto a
	}
	k = 27
	if uint32(k) <= uint32(l1) {
		goto d
	}
	d = l1
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if A == 2 {
		goto a
	}
	Fn12204(m, b+136)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 2
	h = d + 1200
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 12
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l != 0 {
		goto g
	}
	o = f
h:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = E - o
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(a, uint32(i)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = j
	p = *(*int32)(unsafe.Add(a, uint32(i)+132))
	if p == 0 {
		q = j
		r = h
		goto c
	}
	s = p
	t = j
	u = 0
	v = h
	w = i + 128
i:
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l3
	c = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = Fn12205(m, s, u, H, c, t, 12, v, 2, c, c, x, c, c, I-x, c, l2, l3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if 0 <= J {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+132))
	N = *(*int32)(unsafe.Add(a, uint32(e)+128))
	Fn12202(m, L, 0, N, 12, e+136)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
a:
	m.G0 = g + 16
	return
d:
	d = k
	goto e
c:
	G = *(*int32)(unsafe.Add(a, _consts[105]))
	s = 0
	t = q
	u = G
	v = r
	w = 25695192
	goto i
f:
	q = f
	r = d + 1200
	goto c
b:
	return
j:
	Fn13161(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto a
g:
	n = Fn12622(m, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = n
	if n == 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = D
	goto h
}
func Fn13211(m *base.Module, l0 int32, l1 int32) int32 {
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
	G = Fn12477(m, o, g+120)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	if G < 0 {
		goto k
	}
	q = 23299328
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
	f = 23299328
	goto b
i:
	D = *(*int32)(unsafe.Add(a, _consts[2]))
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
	Fn12202(m, I, 0, J, 12, e+136)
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
	P = *(*int32)(unsafe.Add(a, _consts[2]))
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
func Fn13305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, d, A, g, e, b, h, i, p, q, j, r, s, t, B, u int32
	var v, k, l, n, C, o, f, D, E, F, G, w, H, I, J, K int32
	var x, y, c, L int32
	_ = J
	z = m.G0
	d = z - 16
	m.G0 = d
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l3
	g = d + 12
	e = m.G0
	b = e + -64
	m.G0 = b
	h = -2
	i = d + 8
	if i == 0 {
		c = h
		goto a
	}
	if g == 0 {
		c = h
		goto a
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	if base.B2i32(l2 == p)&base.B2i32(q != p) != 0 {
		c = h
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	if j != 0 {
		goto c
	}
	r = 1
d:
	if r == 0 {
		c = h
		goto a
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	t = Fn13290(m, e+-56)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if t != 0 {
		c = t
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if l0|j != 0 {
		goto e
	}
	u = e + -4
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	v = 0
	k = q
	l = j
g:
	if v == 0 {
		goto h
	}
	n = l
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if C == 0 {
		goto j
	}
	o = k
k:
	f = Fn13291(m, e+-56, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if f == 0 {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = G + o
	*(*int32)(unsafe.Add(a, uint32(i))) = F - w
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(g))) = H - (I + n)
	J = Fn13293(m, e+-56)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	switch f - 1 {
	case 0:
		c = 0
		goto a
	case 1:
		goto m
	default:
	}
	if w != 0 {
		goto n
	}
	x = -3
o:
	if f == -5 {
		goto p
	}
	y = f
q:
	c = y
a:
	m.G0 = b - -64
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = L
	m.G0 = d + 16
	return c
c:
	r = l0
	goto d
b:
	return 0
e:
	u = l0
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	n = 0
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	o = 0
	goto k
l:
	E = *(*int32)(unsafe.Add(a, uint32(b)+24))
	v = E
	k = o
	l = n
	goto g
m:
	c = -3
	goto a
n:
	x = f
	goto o
p:
	y = x
	goto q
}
func Fn13593(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, q, r, s, e, t, u, v, w, x, y, f, g, z, A, h int32
	var B, C, D, c, E, F, i, G, H, I, J, K, L, j, k int32
	var l, N, d, n, o, p int64
	b = Fn13587(m)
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
	Fn13588(m, x)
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
	B = Fn13591(m, l0, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto d
	}
	Fn13588(m, b)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		return 0
	}
a:
	return 0
e:
	Fn14959(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn14960(m, 8976840, 440, 8665098)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = 0
	Fn13931(m, l0, 80, 524308, e, e)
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
	Fn14959(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn14960(m, 8976840, 472, 8665098)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	i = 0
	Fn13931(m, l0, 80, 786691, i, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn13588(m, b)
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
func Fn13667(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	w = Fn16905(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	if w != 0 {
		d = i
		goto b
	}
	g = Fn17034(m, l1)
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
	G = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[106])))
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
	K = Fn16086(m, g, b+12, b+8)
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
func Fn13730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, r, j, s, b, t, u, v, w, x, y, d, k, l, z, A int32
	var B, C, n, D, E, F, e, o, G, g, f, p, h, H, I, J int32
	var K, L, N, c, i, O int32
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < 0 {
		goto f
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+2604))
	if s != 0 {
		goto g
	}
h:
	b = 1
	t = Fn15882(m, l2, base.I64_extend_i32_u(j)&255, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	d = y + 1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = d
	k = *(*int32)(unsafe.Add(a, uint32(l0)+2500))
	if uint32(k) <= uint32(d) {
		c = b
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+2676))
	if l != 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+2512))
	if n == 0 {
		goto k
	}
l:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch E - 21 {
	case 0, 1:
		goto m
	case 2:
		e = n
		goto c
	default:
		c = b
	}
b:
	i = c
d:
	O = m.G0
	m.G0 = O + 32
	return i
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if j&255 != 21 {
		c = 1
		goto b
	}
	goto h
a:
	return 0
i:
	Fn14959(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn14960(m, 8982545, 340, 8764141)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn13731(m, l0, 80, 786691)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = 0
	goto d
e:
	if f == 0 {
		c = b
		goto b
	}
	p = k - d
	if uint32(f) < uint32(p) {
		goto n
	}
	h = p
o:
	H = Fn15883(m, l2, h)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = N + h
	c = b
	goto b
j:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+2660))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	B = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, z, A, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = B
	goto e
k:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+2516))
	if D == 0 {
		c = b
		goto b
	}
	goto l
c:
	if e == 0 {
		c = b
		goto b
	}
	o = e - 1
	if e&o == 0 {
		goto q
	}
	G = base.I32_rem_u_s(d, e)
	g = G
r:
	if g == 0 {
		c = b
		goto b
	}
	f = e - g
	goto e
m:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+2516))
	e = F
	goto c
q:
	g = o & d
	goto r
n:
	h = f
	goto o
p:
	Fn14959(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn14960(m, 8982545, 403, 8764141)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn13731(m, l0, 80, 786691)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	i = 0
	goto d
}
func Fn14422(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, k, b, s, d, I, J, e, t, u, v, l, n, w, f, x int32
	var o, g, h, i, y, z, A, B, j, C, p, D, E, F, G, q int32
	var r, K, H int32
	c = 0
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = base.I32_div_s(l2, int32(32))
	if k <= b {
		goto b
	}
	d = k - b
	if l0 != l1 {
		goto c
	}
d:
	e = l2 & 31
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = 2
	v = t + b<<(uint(u)%32)
	l = *(*int32)(unsafe.Add(a, uint32(v)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d < u {
		q = l
		r = c
		goto a
	}
	w = 0
	f = (w - l2) & 31
	x = w - f
	o = int32(uint32(x)>>8) | x
	g = d - 1
	if b != k-2 {
		goto e
	}
	D = l
	E = c
f:
	F = E << 2
	G = *(*int32)(unsafe.Add(a, uint32(F+v)+4))
	*(*int32)(unsafe.Add(a, uint32(n+F))) = int32(uint32(D)>>(uint(e)%32)) | G<<(uint(f)%32)&o
	q = G
	r = g
a:
	*(*int32)(unsafe.Add(a, uint32(n+r<<2))) = int32(uint32(q) >> (uint(e) % 32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = K
g:
	H = 1
h:
	return H
b:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s
	goto g
c:
	I = Fn14345(m, l0, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto i
	}
	if I == 0 {
		H = c
		goto h
	}
	goto d
i:
	return 0
e:
	h = b<<2 + t + 4
	i = n
	y = l
	z = c
j:
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(i))) = A<<(uint(f)%32)&o | int32(uint32(y)>>(uint(e)%32))
	B = 4
	j = *(*int32)(unsafe.Add(a, uint32(h+B)))
	*(*int32)(unsafe.Add(a, uint32(i+B))) = j<<(uint(f)%32)&o | int32(uint32(A)>>(uint(e)%32))
	C = 8
	p = z + 2
	if g&-2 != p {
		h = h + C
		i = i + C
		y = j
		z = p
		goto j
	}
	if g&1 == 0 {
		q = j
		r = g
		goto a
	}
	D = j
	E = p
	goto f
}
func Fn14508(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, c, b, q, r, s, g, t, h, u, f, v, w, x, d, n int32
	var y, z, i, A, B, C, D, E, F, G, H, I, j, J, k, K int32
	var L, l, N, o, e int32
	p = m.G0
	c = p - 4112
	m.G0 = c
	b = Fn14500(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8808652
	h = Fn16455(m, b, c+16)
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
	Fn14959(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn14960(m, 8985010, 609, 8435639)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 13, 206, i, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if b != 0 {
		goto i
	}
j:
	Fn16460(m, b, 9536)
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
	Fn14959(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn14960(m, 8985010, 604, 8435639)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 13, 207, g, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = g
	goto b
k:
	C = Fn27948(m, n, 8675506)
	a = m.M
	if C != 0 {
		goto l
	}
	if b != 0 {
		goto m
	}
n:
	Fn16460(m, b, 9536)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	j = Fn14239(m, l0, c+16, 4096)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9535
	goto j
l:
	Fn14959(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn14960(m, 8985010, 614, 8435639)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	Fn14961(m, 13, 205, 8573984, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if b != 0 {
		goto q
	}
r:
	Fn16460(m, b, 9536)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = 0
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9535
	goto r
m:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9535
	goto n
o:
	k = j
s:
	if l1 == 0 {
		goto d
	}
	K = Fn14242(m, l1, c+16, k)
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
	l = Fn14239(m, l0, c+16, 4096)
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
func Fn14527(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, b, q, r, s, e, t, f, g, u, h, i, j, c, v, k int32
	var l, w, x, y, z, A, B, C, D, d int32
	var E, n, F, G, o, H int64
	p = m.G0
	b = p - 176
	m.G0 = b
	q = Fn14522(m, b+128, l1)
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x<<2 + 23348800
	y = Fn14268(m, l0, 9024882, b+96)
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
	r = Fn14242(m, l0, 8782995, 14)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B<<2 + 23348800
	C = Fn14268(m, l0, 9024916, b+32)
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
func Fn15158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	a5 = 23344248
	if l0 == 0 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p != 0 {
		goto n
	}
	h = 1
o:
	a6 = *(*int32)(unsafe.Add(a, _consts[107]))
	if p != a6 {
		i = h
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = *(*int32)(unsafe.Add(a, _consts[108]))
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
	a8 = *(*int32)(unsafe.Add(a, _consts[109]))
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
	O = 23376946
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
	Q = Fn14313(m)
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
	Fn14316(m, S)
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
	bv = Fn15159(m, l0, l1, aY, l4, 0, g+12)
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
func Fn15417(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, u, b, v, n, c, w, x, y, z, A, o, B, C, D, d int32
	var E, F, G, h, H, p, q, r, I, J, K, L, s, N, O, P int32
	var i, Q, R, S, j, T, e, f, U, k, l, V, t int32
	g = 0
	u = m.G0
	b = u - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if v != 0 {
		goto d
	}
	d = Fn14131(m, 23327772)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if p != 0 {
		goto f
	}
	Fn14959(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn14960(m, 8972772, 170, 9161306)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 6, 118, j, j)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = j
	f = d
b:
	Fn14103(m, f)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	k = 0
	l = e
c:
	Fn15139(m, l)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	t = k
g:
	m.G0 = b + 16
	return t
d:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	c = Fn15147(m, l0, 135, 9060949, 8637626)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if c == 0 {
		e = c
		f = g
		goto b
	}
	x = Fn15129(m, c, b+12, b+8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		e = c
		f = g
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = Fn14101(m, b+4, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15841(m, C, 8972772, 149)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if o == 0 {
		e = c
		f = g
		goto b
	}
	k = o
	l = c
	goto c
a:
	return 0
e:
	Fn14959(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn14960(m, 8972772, 155, 9161306)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 6, 524301, h, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = h
	goto g
f:
	q = *(*int32)(unsafe.Add(a, uint32(p)+40))
	if q != 0 {
		goto h
	}
	Fn14959(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn14960(m, 8972772, 166, 9161306)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 6, 144, i, i)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	e = i
	f = d
	goto b
h:
	r = 0
	I = m.T0[q].(func(*base.Module, int32, int32) int32)(m, d, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto i
	}
	Fn14959(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn14960(m, 8972772, 162, 9161306)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	s = 0
	Fn14961(m, 6, 146, s, s)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	e = r
	f = d
	goto b
i:
	k = d
	l = r
	goto c
}
func Fn15483(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, b, c, o, p, f, q, h, r, s, g, t, u, v, d, w int32
	var i, x, y, z, A, B, j, C, D, k, E, F, G, H, I, J int32
	var l, K, L, N, O, P, Q, R, e int32
	_, _, _ = x, z, L
	n = m.G0
	b = n - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h&2048 != 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if u != 128 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if v == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if d == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if w == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l1 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h | 2048
	z = Fn14963(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = B
i:
	C = *(*int32)(unsafe.Add(a, uint32(c)+24))
	D = *(*int32)(unsafe.Add(a, uint32(d)+84))
	k = m.T0[D].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, C, l1, l2, j, l3, l4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if 0 < k {
		goto d
	}
	F = Fn14965(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto d
	}
	Fn14959(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn14960(m, 8978150, 482, 8676796)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i != 0 {
		goto j
	}
	l = 9355702
k:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	Fn14961(m, 6, 234, 8561190, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	L = Fn14966(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	e = k
c:
	m.G0 = b + 16
	return e
f:
	Fn14959(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn14960(m, 8978150, 459, 8676796)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 6, 134, f, f)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		e = f
		goto c
	}
a:
	return 0
g:
	Fn14959(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn14960(m, 8978150, 464, 8676796)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 6, 188, g, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = g
	goto c
b:
	if l1 == 0 {
		goto e
	}
	O = Fn15480(m, l0, l3, l4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if 0 < O {
		goto e
	}
	e = 0
	goto c
h:
	x = Fn14963(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = 0
	goto i
j:
	l = i
	goto k
e:
	Q = Fn15482(m, l0, l1, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	e = Q
	goto c
}
func Fn15675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	e = 9355702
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
	Fn14959(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn14960(m, 8984631, 1207, 8596492)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	Fn14961(m, 6, 234, 8560971, b+16)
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
	Fn14959(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn14960(m, 8984631, 1182, 8596492)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 6, 786690, g, g)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = -1
		goto b
	}
a:
	return 0
d:
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14960(m, 8984631, 1187, 8596492)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 6, 151, h, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = -1
	goto b
e:
	Fn14959(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn14960(m, 8984631, 1192, 8596492)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 6, 150, j, j)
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
	Fn14959(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn14960(m, 8984631, 1199, 8596492)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	Fn14961(m, 6, 237, 8560971, b)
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
func Fn16336(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var l, b, f, n, o, p, q, d, r, h, s, t, u, v, w, x int32
	var y, z, A, B, C, e, i, D, g, E, F, j, G, H, I, J int32
	var K, c int32
	var k, L, N int64
	l = m.G0
	b = l - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = l3
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = Fn16396(m, f, b+212)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n <= 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if p != 6 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q == 0 {
		goto h
	}
	e = b + 32
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 128
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(e))) = 8893003
	i = b + 12
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 0
	k = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(i))) = k
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	L = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = N
	g = 0
	E = Fn15652(m, f, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E <= 0 {
		c = g
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if j == 0 {
		c = g
		goto b
	}
	if l3 != 0 {
		goto i
	}
j:
	if l4 != 0 {
		goto k
	}
c:
	c = 3
b:
	m.G0 = b + 224
	return c
a:
	return 0
f:
	c = 0
	goto b
g:
	c = 2
	goto b
d:
	Fn14084(m, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = 0
	goto b
h:
	d = Fn16316(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d == 0 {
		c = 0
		goto b
	}
	if l4 == 0 {
		goto e
	}
	h = Fn14082(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	t = Fn16067(m, 912)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn14173(m, l4, t, 16, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto e
	}
	Fn14084(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn14084(m, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = 0
	goto b
e:
	z = Fn16067(m, 912)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn14173(m, l3, z, 16, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto d
	}
	c = 3
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 80
	G = Fn14170(m, b+220, b+12, j)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		c = g
		goto b
	}
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 80
	I = Fn14170(m, b+216, b+12, j)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		c = g
		goto b
	}
	goto c
	goto c
}
func Fn16778(m *base.Module, l0 int32, l1 int32) int32 {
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
	ao = Fn14245(m, l0, 9068852)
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
	as = Fn14245(m, l0, 9298037)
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
	a2 = Fn14245(m, l0, 9029318)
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
	aY = Fn14245(m, l0, 9298037)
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
	aU = Fn14245(m, l0, 9087906)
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
	aQ = Fn14245(m, l0, 9298037)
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
	aM = Fn14245(m, l0, 9017296)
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
	aI = Fn14245(m, l0, 9298037)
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
	aE = Fn14245(m, l0, 9121595)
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
	aA = Fn14245(m, l0, 9298037)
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
	aw = Fn14245(m, l0, 9102810)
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
	ag = Fn14245(m, l0, 9068129)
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
	ak = Fn14245(m, l0, 9298037)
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
func Fn16922(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	w = *(*int32)(unsafe.Add(a, _consts[110]))
	if w == 0 {
		i = -1
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	Fn16464(m, w)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[110]))
	x = Fn16455(m, U, e+8)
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
	Fn14959(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn14960(m, 8972590, 2900, 8473299)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 11, 120, j, j)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	C = j
	goto d
f:
	b = Fn16724(m, l1)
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
	Fn14959(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn14960(m, 8972590, 2881, 8473299)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 11, 121, k, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return 0
l:
	if !(uint32(b) <= 9) {
		H = *(*int32)(unsafe.Add(a, _consts[111]))
		I = Fn16462(m, H, b-10)
		a = m.M
		n = I
		goto m
	}
	g = b*28 + 25509248
	goto n
o:
	c = Fn16724(m, l1)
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
	Fn14959(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn14960(m, 8972590, 2888, 8473299)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	o = 0
	Fn14961(m, 11, 121, o, o)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return 0
r:
	if !(uint32(c) <= 9) {
		P = *(*int32)(unsafe.Add(a, _consts[111]))
		Q = Fn16462(m, P, c-10)
		a = m.M
		q = Q
		goto s
	}
	r = c*28 + 25509248
	goto t
i:
	y = -1
	goto j
}
func Fn17007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	c = Fn15839(m, 24, 8972816, 496)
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
	Fn15841(m, t, 8972816, 51)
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
	d = Fn14112(m, j, b+8, l1, 23565016)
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
	Fn14959(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn14960(m, 8972816, 466, 8486064)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 11, 786691, n, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	Fn14126(m, d, 23565016)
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
	Fn14126(m, I, 23565016)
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
	i = Fn15852(m, l3, 8972816, 54)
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
	Fn14126(m, d, 23565016)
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
	Fn14959(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn14960(m, 8972816, 454, 9206205)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 6, 114, k, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn17522(m *base.Module, l0 int32, l1 int32) int32 {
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
		Fn17520(m, l1, c, 1)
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
	Fn17520(m, l1, c, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+92)) = 0
	Fn15844(m, c, 64)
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
func Fn17663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	D = Fn15018(m, l0, l1, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 1 {
		goto b
	}
	F = Fn15023(m, l0, b, 34)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 1 {
		goto b
	}
	H = Fn15028(m, l0, b+48, 168)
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
	L = Fn15028(m, l0, b+48, 168)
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
func Fn17907(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	y = Fn14268(m, l0, 9336486, d+-48)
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
	Fn14959(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn14960(m, 8972980, 492, 8435530)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 57, 786690, f, f)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		c = f
		goto b
	}
a:
	return 0
g:
	Fn14959(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn14960(m, 8972980, 498, 8435530)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn14961(m, 57, 128, 8838898, b)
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
	I = Fn15133(m, l0, 9157923, F, H<<1)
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
	D = Fn15133(m, l0, 9156766, i, C<<2)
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
	w = Fn14268(m, l0, 9336466, d+-16)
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
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14960(m, 8972980, 505, 8435530)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	Fn14961(m, 57, 128, 8838898, d+-32)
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
func Fn18104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	Fn14959(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1505, 8855345)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 57, 524550, i, i)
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
	Fn14959(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1505, 8855345)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 57, 524550, e, e)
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
	Fn14959(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1259, 8854502)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 57, 524550, h, h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = h
	goto b
e:
	Fn14959(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1247, 8854502)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 57, 786690, f, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = f
	goto b
f:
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	if y&4096 != 0 {
		goto h
	}
	B = Fn15204(m, l2, b+12)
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
	J = Fn14242(m, d, I, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15841(m, L, 8972491, 396)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn14230(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = base.B2i32(0 < J)
	goto b
g:
	w = Fn14230(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = 0
	goto b
h:
	z = Fn15206(m, l2, b+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = z
	goto i
j:
	Fn14959(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn14960(m, 8972491, 391, 8634715)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 57, 524345, k, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn14230(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = j
	goto b
}
func Fn18348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	Fn14959(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1731, 8859552)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 57, 524550, i, i)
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
	Fn14959(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1731, 8859552)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 57, 524550, e, e)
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
	Fn14959(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1259, 8854502)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 57, 524550, h, h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = h
	goto b
e:
	Fn14959(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1247, 8854502)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 57, 786690, f, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = f
	goto b
f:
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	if y&4096 != 0 {
		goto h
	}
	B = Fn15204(m, l2, b+12)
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
	J = Fn14242(m, d, I, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15841(m, L, 8972491, 396)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn14230(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = base.B2i32(0 < J)
	goto b
g:
	w = Fn14230(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = 0
	goto b
h:
	z = Fn15206(m, l2, b+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = z
	goto i
j:
	Fn14959(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn14960(m, 8972491, 391, 8634715)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 57, 524345, k, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn14230(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = j
	goto b
}
func Fn18360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	Fn14959(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1755, 8859704)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 57, 524550, i, i)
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
	Fn14959(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1755, 8859704)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 57, 524550, e, e)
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
	Fn14959(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1259, 8854502)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 57, 524550, h, h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = h
	goto b
e:
	Fn14959(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1247, 8854502)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 57, 786690, f, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = f
	goto b
f:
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	if y&4096 != 0 {
		goto h
	}
	B = Fn15204(m, l2, b+12)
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
	J = Fn14242(m, d, I, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15841(m, L, 8972491, 396)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn14230(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = base.B2i32(0 < J)
	goto b
g:
	w = Fn14230(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = 0
	goto b
h:
	z = Fn15206(m, l2, b+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = z
	goto i
j:
	Fn14959(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn14960(m, 8972491, 391, 8634715)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 57, 524345, k, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn14230(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = j
	goto b
}
func Fn18567(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = Fn15109(m, z)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn15927(m, d, L)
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
	Fn14959(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn14960(m, 8966670, v, 8613352)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = b
	Fn14961(m, 57, 252, 8908320, j)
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
	C = Fn27948(m, 8445567, b+1)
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
	J = Fn15927(m, e, I)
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
func Fn18605(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, c, h, i, d, e, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D int32
	var E, F, G, H int64
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn15839(m, 64, 8975237, 68)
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
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 1074790400
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 8
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1048576
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if c != 0 {
		goto f
	}
g:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d != 0 {
		goto h
	}
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = Fn17078(m, k, l, b+16, b+20)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = Fn17078(m, p, q, b+8, b+12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		E = *(*int64)(unsafe.Add(a, uint32(l0)+24))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
		F = *(*int64)(unsafe.Add(a, uint32(l0)+32))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
		G = *(*int64)(unsafe.Add(a, uint32(l0)+40))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
		H = *(*int64)(unsafe.Add(a, uint32(l0)+48))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
		t = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
		return b
	}
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15841(m, u, 8975237, 86)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn15012(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn15841(m, y, 8975237, 97)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15843(m, A, B, 8975237, 99)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 1074790400
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 8
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1048576
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	Fn15841(m, b, 8975237, 89)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto e
f:
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if h == 0 {
		goto i
	}
j:
	goto g
i:
	i = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = i + 1
	goto j
h:
	e = Fn15852(m, d, 8975237, 114)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn18826(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, ad, d, ae, af, ag, ah, h, z, ai, aj, A, ak, al, e, B int32
	var C, b, D, am, an, E, ao, c, ap, aq, ar, as, F, q, i, at int32
	var f, G, H, I, au, av, r, s, J, K, L, N, O, j, k, P int32
	var Q, t, l, aw, g, R, S, T, ax, ay, u, v, U, V, W, X int32
	var Y, n, o, az, aA, aB, Z, aC, aD, w, x, aa, ab, aE, aF, p int32
	var aG, ac int32
	_ = as
	y = 0
	if l1&135 == y {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	d = Fn14312(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if d != 0 {
		goto o
	}
	ac = y
p:
	return ac
n:
	return 1
a:
	return 0
o:
	if l1&4 != 0 {
		goto q
	}
	h = 1
r:
	if l1&2 == 0 {
		e = h
		goto b
	}
	if l2 == 1 {
		goto s
	}
	A = 0
	if h == A {
		e = A
		goto b
	}
	ak = Fn14767(m, l0, d)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	e = base.B2i32(ak != 0)
b:
	if l1&1 != 0 {
		goto t
	}
	x = e
u:
	aa = 3
	if l1&aa != aa {
		p = x
		goto e
	}
	ab = 0
	if x == ab {
		p = ab
		goto e
	}
	aE = Fn14769(m, l0, d)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	p = base.B2i32(aE != 0)
e:
	Fn14316(m, d)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	ac = p
	goto p
q:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ag = Fn14665(m, af, d)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	h = base.B2i32(ag != 0)
	goto r
s:
	z = 0
	if h == z {
		e = z
		goto b
	}
	ai = Fn14766(m, l0, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	e = base.B2i32(ai != 0)
	goto b
t:
	B = 0
	if e == B {
		p = B
		goto e
	}
	if l0 == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if C == 0 {
		goto f
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if D != 0 {
		goto v
	}
f:
	Fn14959(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn14960(m, 8973009, 33, 8723427)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	E = 0
	Fn14961(m, 53, 786690, E, E)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	w = 0
j:
	x = base.B2i32(w != 0)
	goto u
v:
	c = Fn14343(m, D)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	aq = Fn14430(m, c, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto g
	}
	as = 23344248
	if b == 0 {
		goto w
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if q != 0 {
		goto x
	}
	i = 1
y:
	at = *(*int32)(unsafe.Add(a, _consts[107]))
	if q != at {
		j = i
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	G = *(*int32)(unsafe.Add(a, _consts[108]))
	if G < f {
		j = i
		goto c
	}
	if q != 0 {
		goto z
	}
	H = -1
A:
	if f < G {
		goto k
	}
	if f <= 0 {
		goto B
	}
	I = f<<2 - 4
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	av = *(*int32)(unsafe.Add(a, _consts[109]))
	r = I + au
	s = av + I
	J = f + 1
C:
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(L) < uint32(K) {
		j = i
		goto c
	}
	if uint32(K) < uint32(L) {
		goto k
	}
	N = 4
	O = J - 1
	if 2 <= O {
		r = r - N
		s = s - N
		J = O
		goto C
	}
	k = 0
h:
	if k < 0 {
		goto l
	}
	if c != 0 {
		goto D
	}
	P = 0
E:
	if P == 0 {
		goto F
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if t != 0 {
		goto G
	}
	l = 1
H:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if t != aw {
		n = l
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if R < g {
		n = l
		goto d
	}
	if t != 0 {
		goto I
	}
	S = -1
J:
	if g < R {
		goto m
	}
	if g <= 0 {
		goto K
	}
	T = g<<2 - 4
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	u = T + ax
	v = ay + T
	U = g + 1
L:
	V = *(*int32)(unsafe.Add(a, uint32(u)))
	W = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(W) < uint32(V) {
		n = l
		goto d
	}
	if uint32(V) < uint32(W) {
		goto m
	}
	X = 4
	Y = U - 1
	if 2 <= Y {
		u = u - X
		v = v - X
		U = Y
		goto L
	}
	o = 0
i:
	if 0 <= o {
		goto l
	}
	Fn14339(m, c)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	w = 1
	goto j
g:
	Fn14339(m, c)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	w = 0
	goto j
l:
	Fn14959(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn14960(m, 8973009, 43, 8723427)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Z = 0
	Fn14961(m, 53, 113, Z, Z)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto g
w:
	if b != 0 {
		goto M
	}
	F = 1
N:
	k = F
	goto h
M:
	F = -1
	goto N
x:
	i = -1
	goto y
c:
	k = j
	goto h
z:
	H = 1
	goto A
k:
	j = H
	goto c
B:
	k = 0
	goto h
D:
	P = b
	goto E
F:
	if b != 0 {
		goto O
	}
	Q = base.B2i32(c != 0)
P:
	o = Q
	goto i
O:
	Q = -1
	goto P
G:
	l = -1
	goto H
d:
	o = n
	goto i
I:
	S = 1
	goto J
m:
	n = S
	goto d
K:
	o = 0
	goto i
}
func Fn19607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var v, b, f, n, w, o, d, g, p, x, q, y, e, z, h, k int32
	var r, A, s, B, c, j, C, i, D, E, F, l, G, H, I, J int32
	var t int32
	var K, L, N, O, P, Q, R, S, u, T, U int64
	v = m.G0
	b = v - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l1
	if l4 == 0 {
		goto b
	}
	if l3 != 0 {
		goto c
	}
	d = b + 32
d:
	if l2 != 0 {
		goto e
	}
	e = d
f:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if z != 0 {
		goto g
	}
	c = e
h:
	j = b + 12
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b + 156
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = 8814154
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	P = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(c))) = Q
	i = b + 12
	D = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(i))) = 8998211
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = F
	R = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = S
	l = b + 12
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 0
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l))) = u
	G = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = G
	T = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = U
	H = m.T0[l5].(func(*base.Module, int32, int32) int32)(m, b+32, l6)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn14433(m, l4)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	t = H
i:
	m.G0 = b + 160
	return t
b:
	t = 1
	goto i
c:
	f = b + 32
	n = 0
	if l3 == n {
		o = n
		goto j
	}
	w = Fn27955(m, l3)
	a = m.M
	o = w
j:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(f))) = 8808780
	d = b + 52
	goto d
e:
	g = b + 12
	p = 0
	if l2 == p {
		q = p
		goto k
	}
	x = Fn27955(m, l2)
	a = m.M
	q = x
k:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(g))) = 8808633
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = y
	K = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(d))) = L
	e = d + 20
	goto f
g:
	h = b + 12
	k = l0 + 4
	r = 0
	if k == r {
		s = r
		goto l
	}
	A = Fn27955(m, k)
	a = m.M
	s = A
l:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(h))) = 8802118
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = B
	N = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(e))) = O
	c = e + 20
	goto h
a:
	return 0
}
func Fn19611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	d = Fn17066(m, q, l1)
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
	c = Fn14432(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
g:
	Fn14959(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn14960(m, 8981801, 248, 8864957)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 9, 524295, h, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = c
b:
	U = Fn14230(m, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn14433(m, f)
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
	ak = Fn19607(m, l0, 2, 8719317, n, l, l3, l4)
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
	k = 9132780
k:
	l = c
	n = k
	goto c
d:
	Fn14433(m, c)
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
	Z = Fn14963(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = Fn14239(m, d, ab+24, e)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn14964(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn14230(m, d)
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
	X = Fn14230(m, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto d
m:
	y = Fn14963(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = Fn14239(m, d, A, 24)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn14964(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if B != 24 {
		goto e
	}
	F = Fn14963(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	I = Fn18055(m, b+12, b, b+8, b+4)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn14964(m)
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
	P = Fn14434(m, c, e+24)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto l
	}
	Fn14959(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn14960(m, 8981801, 269, 8864957)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 9, 524295, i, i)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = c
	goto b
f:
	t = Fn14434(m, c, 24)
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
	k = 9132865
	goto k
}
func Fn19718(m *base.Module, l0 int32, l1 int32) {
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
func Fn19880(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, q, r, s, t, i, u, v, w, e, x, y, z, A, B, f int32
	var C, D, E, g, F, G, j, H, b, I, k, h, c int32
	var l, n, o, p int64
	_ = D
	d = 25510464
	q = Fn19861(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		c = d
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[112]))
	if s != 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[114]))
	j = m.T0[G].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if j == 0 {
		c = d
		goto b
	}
	b = j
d:
	if l0 != 0 {
		goto f
	}
	k = 1000000000
g:
	h = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	c = b
b:
	return c
a:
	return 0
e:
	t = *(*int32)(unsafe.Add(a, _consts[113]))
	i = m.T0[t].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[115]))
	if uint32(v) <= 23 {
		goto h
	}
i:
	l = *(*int64)(unsafe.Add(a, _consts[116]))
	if l <= 0 {
		goto c
	}
	n = base.I64_extend_i32_s(i)
	o = int64(*(*uint32)(unsafe.Add(a, _consts[117])))
	if l-n <= o {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[118])) = 0
c:
	w = *(*int32)(unsafe.Add(a, _consts[114]))
	e = m.T0[w].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if e == 0 {
		c = d
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[119]))
	z = m.T0[y].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[117]))
	f = z + B
	*(*int32)(unsafe.Add(a, _consts[117])) = f
	C = *(*int32)(unsafe.Add(a, _consts[120]))
	if uint32(C) < uint32(f) {
		goto k
	}
l:
	D = 25702052
	E = *(*int32)(unsafe.Add(a, _consts[121]))
	g = E + 1
	*(*int32)(unsafe.Add(a, _consts[121])) = g
	F = *(*int32)(unsafe.Add(a, _consts[122]))
	if uint32(g) <= uint32(F) {
		b = e
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[122])) = g
	b = e
	goto d
h:
	*(*int32)(unsafe.Add(a, _consts[115])) = 24
	goto i
j:
	*(*int32)(unsafe.Add(a, _consts[118])) = 1
	p = *(*int64)(unsafe.Add(a, _consts[123]))
	if p == 0 {
		goto c
	}
	if o < p-n {
		goto c
	}
	c = d
	goto b
k:
	*(*int32)(unsafe.Add(a, _consts[120])) = f
	goto l
f:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	k = I
	goto g
}
func Fn19892(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, z, b, A, B, C, d, i, j, k, l, D, E, F, n, o int32
	var G, H, I, J, K, L, f, p, q, r, s, N, O, P, t, u int32
	var Q, g, R, S, T, U, h, v, w, x, y, V, W, X, Y, c int32
	e = 0
	z = m.G0
	b = z - 96
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, _consts[124]))
	B = m.T0[A].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == -1 {
		goto c
	}
	if l2&1 == 0 {
		c = e
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[125]))
	I = m.T0[H].(func(*base.Module, int32, int32) int32)(m, l1, b+92)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		c = e
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+92))
	L = Fn12038(m, K)
	a = m.M
	if L != 0 {
		goto d
	}
	g = e
e:
	R = *(*int32)(unsafe.Add(a, uint32(b)+92))
	S = *(*int32)(unsafe.Add(a, _consts[126]))
	T = m.T0[S].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[5]))
	v = *(*int32)(unsafe.Add(a, _consts[60]))
	if v == 0 {
		goto f
	}
	x = v
g:
	if uint32(h) <= 76 {
		goto h
	}
	y = 0
i:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[61]))))
	W = *(*int32)(unsafe.Add(a, uint32(x)+20))
	X = Fn27816(m, V+24457136, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+48))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 8798107
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 47058
	Fn19851(m, 4106, 8578844, b+32)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	c = g
b:
	m.G0 = b + 96
	return c
a:
	return 0
c:
	d = *(*int32)(unsafe.Add(a, _consts[5]))
	if d == 44 {
		c = 5898
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[60]))
	if i == 0 {
		goto j
	}
	k = i
k:
	if uint32(d) <= 76 {
		goto l
	}
	l = 0
m:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[61]))))
	E = *(*int32)(unsafe.Add(a, uint32(k)+20))
	F = Fn27816(m, D+24457136, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+16))) = F
	if l1 != 0 {
		goto n
	}
	n = 9355702
o:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8721276
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = 47046
	o = 2570
	Fn19851(m, o, 8578844, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = o
	goto b
j:
	j = 25709480
	*(*int32)(unsafe.Add(a, _consts[60])) = j
	k = j
	goto k
l:
	l = d
	goto m
n:
	n = l1
	goto o
d:
	f = *(*int32)(unsafe.Add(a, _consts[5]))
	p = *(*int32)(unsafe.Add(a, _consts[60]))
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
	N = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[61]))))
	O = *(*int32)(unsafe.Add(a, uint32(r)+20))
	P = Fn27816(m, N+24457136, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+80))) = P
	if l1 != 0 {
		goto t
	}
	t = 9355702
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 8963142
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 47056
	u = 1290
	Fn19851(m, u, 8578844, b - -64)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	g = u
	goto e
p:
	q = 25709480
	*(*int32)(unsafe.Add(a, _consts[60])) = q
	r = q
	goto q
r:
	s = f
	goto s
t:
	t = l1
	goto u
f:
	w = 25709480
	*(*int32)(unsafe.Add(a, _consts[60])) = w
	x = w
	goto g
h:
	y = h
	goto i
}
func Fn20310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b = Fn20055(m, q, o, g)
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
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[127]))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[127]))))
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
	Fn20339(m, p, 1, b+38, d+8)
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
	Fn20339(m, p, ay+1, az, c)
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
	am = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[127]))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[127]))))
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
	X = 25702500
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
	au = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[127]))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[127]))))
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
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[128]))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k+g))))
	if v == N {
		goto E
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[127]))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[127]))))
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
func Fn20359(m *base.Module, l0 int32, l1 int32) int32 {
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
	r = Fn19861(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		c = d
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[112]))
	if t != 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, _consts[114]))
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
	u = *(*int32)(unsafe.Add(a, _consts[113]))
	i = m.T0[u].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[115]))
	if uint32(w) <= 23 {
		goto g
	}
h:
	k = *(*int64)(unsafe.Add(a, _consts[116]))
	if k <= 0 {
		goto c
	}
	l = base.I64_extend_i32_s(i)
	n = int64(*(*uint32)(unsafe.Add(a, _consts[117])))
	if k-l <= n {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[118])) = 0
c:
	x = *(*int32)(unsafe.Add(a, _consts[114]))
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
	z = *(*int32)(unsafe.Add(a, _consts[119]))
	A = m.T0[z].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[117]))
	f = A + C
	*(*int32)(unsafe.Add(a, _consts[117])) = f
	D = *(*int32)(unsafe.Add(a, _consts[120]))
	if uint32(D) < uint32(f) {
		goto j
	}
k:
	E = 25702052
	F = *(*int32)(unsafe.Add(a, _consts[121]))
	g = F + 1
	*(*int32)(unsafe.Add(a, _consts[121])) = g
	G = *(*int32)(unsafe.Add(a, _consts[122]))
	if uint32(g) <= uint32(G) {
		b = e
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[122])) = g
	b = e
	goto d
g:
	*(*int32)(unsafe.Add(a, _consts[115])) = 24
	goto h
i:
	*(*int32)(unsafe.Add(a, _consts[118])) = 1
	o = *(*int64)(unsafe.Add(a, _consts[123]))
	if o == 0 {
		goto c
	}
	if n < o-l {
		goto c
	}
	c = d
	goto b
j:
	*(*int32)(unsafe.Add(a, _consts[120])) = f
	goto k
}
func Fn20407(m *base.Module, l0 int32) {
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
	k = Fn20373(m, f+-56, 0)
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
	Fn19995(m, H, c, I, 0, 14031)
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
	Fn19997(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto f
c:
	v = *(*int32)(unsafe.Add(a, _consts[112]))
	if v != 0 {
		goto h
	}
i:
	D = *(*int32)(unsafe.Add(a, _consts[129]))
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
	Fn19856(m, d, c)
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
	w = *(*int32)(unsafe.Add(a, _consts[119]))
	x = m.T0[w].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 25702016
	A = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = A - x
	B = 25702052
	C = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = C - 1
	goto i
}
func Fn20580(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = Fn19863(m, aw+1)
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
	Fn19917(m, C, 8397341, 0)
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
	aj = Fn20414(m, ai, 0)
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
func Fn20637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, j, c, k, g, d, l, v, w, n, x, o, y, h, z, p int32
	var f, b, A, B, C, D, q, E, r, F, s, t, e, G, u int32
	i = l3
	j = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if j != 0 {
		goto c
	}
	c = l0
d:
	k = *(*int32)(unsafe.Add(a, uint32(c)+112))
	g = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if 0 < g {
		goto e
	}
f:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	h = Fn20237(m, y, k, base.I64_extend_i32_s(g<<4+16))
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = h
	if h != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = 0
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if A != 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if B != 0 {
		goto a
	}
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+87)) = uint8(C)
	D = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if 0 < D {
		goto h
	}
i:
	q = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+308)) = uint16(q)
	E = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = E + 1
	r = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if r == q {
		goto a
	}
	Fn19917(m, r, 8397341, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 7
	t = *(*int32)(unsafe.Add(a, uint32(s)+168))
	if t == 0 {
		goto a
	}
	e = t
j:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 7
	G = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = G + 1
	u = *(*int32)(unsafe.Add(a, uint32(e)+168))
	if u != 0 {
		e = u
		goto j
	}
a:
	return
c:
	c = j
	goto d
e:
	d = k
	l = g
k:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if v != l1 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if w == l2 {
		n = d + 8
		x = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
		*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(base.B2i32(x|i != 0))
		return
	}
l:
	o = l - 1
	if o != 0 {
		d = d + 16
		l = o
		goto k
	}
	goto f
b:
	return
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = p + 1
	f = h + p<<4
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l4
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(f))) = l1
	return
h:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 1
	goto i
}
func Fn20963(m *base.Module, l0 int32) {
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
	K = *(*int32)(unsafe.Add(a, _consts[112]))
	if K != 0 {
		goto g
	}
h:
	T = *(*int32)(unsafe.Add(a, _consts[129]))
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
	o = *(*int32)(unsafe.Add(a, _consts[112]))
	if o != 0 {
		goto m
	}
n:
	w = *(*int32)(unsafe.Add(a, _consts[129]))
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
	p = *(*int32)(unsafe.Add(a, _consts[119]))
	q = m.T0[p].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 25702016
	t = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = t - q
	u = 25702052
	v = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = v - 1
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
	A = *(*int32)(unsafe.Add(a, _consts[112]))
	if A != 0 {
		goto r
	}
s:
	I = *(*int32)(unsafe.Add(a, _consts[129]))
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
	B = *(*int32)(unsafe.Add(a, _consts[119]))
	C = m.T0[B].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 25702016
	F = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = F - C
	G = 25702052
	H = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = H - 1
	goto s
g:
	L = *(*int32)(unsafe.Add(a, _consts[119]))
	N = m.T0[L].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 25702016
	Q = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = Q - N
	R = 25702052
	S = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = S - 1
	goto h
}
func Fn21023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	q = Fn21177(m, F, P, x, y, 48, l2, d)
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
	L = Fn21177(m, K, Q, x, y, base.I32_extend8_s(i+49), l2, h)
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
func Fn21385(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn21430(m, j, l0)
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
	Fn21432(m, x, l0)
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
func Fn21732(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = *(*int32)(unsafe.Add(a, _consts[130]))
	if p <= 0 {
		goto b
	}
f:
	Fn21459(m, l0, 9253725, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
b:
	d = 1
	e = Fn21390(m, l0, d, d, b+15)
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
	Fn21896(m, l0, -1, 1, L)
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
	H = *(*int32)(unsafe.Add(a, _consts[130]))
	if H <= 0 {
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9063818
	I = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	Fn21459(m, l0, 9005384, b)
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
	o = *(*int32)(unsafe.Add(a, _consts[130]))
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
	Fn21896(m, l0, 1, -1, -1)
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
	G = *(*int32)(unsafe.Add(a, _consts[130]))
	if 0 < G {
		goto l
	}
	goto a
	goto a
}
func Fn21808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, w, b, x, j, y, z, A, k, e, l, B, n, o, p, C int32
	var q, f, r, D, s, t, u, E, g, F, G, c, H, h, I, v int32
	var J, K, i int32
	d = 0
	w = m.G0
	b = w - 16
	m.G0 = b
	if l1 == d {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if x&8 == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if j != 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, _consts[133]))
	if A <= 0 {
		goto a
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k != 0 {
		goto g
	}
	p = d
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 67108864
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	Fn21457(m, l1, 9240507, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
a:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q == 0 {
		goto i
	}
	f = q
	r = 0
j:
	D = *(*int32)(unsafe.Add(a, uint32(f+4)+4))
	s = r + D
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if t != 0 {
		f = t
		r = s
		goto j
	}
	u = s
k:
	if 67108865 <= uint32(l4+u) {
		goto l
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g == 0 {
		goto c
	}
	if l2 == 3 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if F == l2 {
		v = g
		goto m
	}
c:
	G = *(*int32)(unsafe.Add(a, _consts[132]))
	c = m.T0[G].(func(*base.Module, int32, int32) int32)(m, 1, 24)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if c == 0 {
		i = 27
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l2
	h = c + 4
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 67108864
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	v = c
m:
	J = Fn22102(m, v+4, l3, l4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	i = J
d:
	m.G0 = b + 16
	return i
e:
	y = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if y <= 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[133]))
	if 0 < z {
		goto f
	}
	goto a
g:
	e = k
	l = d
n:
	B = *(*int32)(unsafe.Add(a, uint32(e+4)+4))
	n = l + B
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if o != 0 {
		e = o
		l = n
		goto n
	}
	p = n
	goto h
b:
	return 0
i:
	u = 0
	goto k
l:
	Fn21447(m, l1, 9113775, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	i = 100
	goto d
}
func Fn22032(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn21452(m, d, f, 8428553, b)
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
	o = Fn22012(m, f, d, c)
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
func Fn22215(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn22183(m, l0, l2)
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
	Fn22187(m, l0, b, l2)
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
	v = Fn13275(m, u, b, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = v
d:
	j = 0
	w = Fn22194(m, l0, j, j)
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
	Fn22175(m, l0, 8891348)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return 0
c:
	F = Fn22194(m, l0, l2, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn22175(m, l0, 8397341)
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
	Fn22180(m, l0, d)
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
	f = Fn22185(m, l0, l2)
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
	Fn22150(m, l0, l1, 32768, 0)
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
	Fn22167(m, l0, 8996889)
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
func Fn22291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, x, f, g, h, i, d, y, z, A, B, C, D, E, F, G int32
	var j, b, k, l, n, u, e, H, c, I, J, K, o, p, L, q int32
	var N, r, O, s, P, Q, R, S, T, U, V, W, X, v, w int32
	if l4 <= 0 {
	} else {
		t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if t == 0 {
		} else {
			x = *(*int32)(unsafe.Add(a, uint32(l0)+352))
			f = *(*int32)(unsafe.Add(a, uint32(x)+20))
			g = l1
			h = l3
			i = l4
			for {
				d = h << 2
				y = *(*int32)(unsafe.Add(a, uint32(l2)+12))
				z = *(*int32)(unsafe.Add(a, uint32(d+y)))
				A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
				B = *(*int32)(unsafe.Add(a, uint32(A+d)))
				C = *(*int32)(unsafe.Add(a, uint32(l2)+4))
				D = *(*int32)(unsafe.Add(a, uint32(C+d)))
				E = *(*int32)(unsafe.Add(a, uint32(l2)))
				F = *(*int32)(unsafe.Add(a, uint32(E+d)))
				G = *(*int32)(unsafe.Add(a, uint32(g)))
				j = z
				b = G
				k = B
				l = D
				n = F
				u = t
				for {
					e = 2
					H = int32(*(*uint8)(unsafe.Add(a, uint32(b+e))))
					c = 1
					I = int32(*(*uint8)(unsafe.Add(a, uint32(b+c))))
					J = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
					K = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
					*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(K)
					o = 255
					p = f + (H^o)<<(uint(e)%32)
					L = *(*int32)(unsafe.Add(a, uint32(p)+2048))
					q = f + (I^o)<<(uint(e)%32)
					N = *(*int32)(unsafe.Add(a, uint32(q)+1024))
					r = f + (J^o)<<(uint(e)%32)
					O = *(*int32)(unsafe.Add(a, uint32(r)))
					s = 16
					P = int32(uint32(L+(N+O)) >> (uint(s) % 32))
					*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(P)
					Q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[134])))
					R = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[135])))
					S = *(*int32)(unsafe.Add(a, uint32(r)+3072))
					T = int32(uint32(Q+(R+S)) >> (uint(s) % 32))
					*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(T)
					U = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[136])))
					V = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[137])))
					W = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[134])))
					X = int32(uint32(U+(V+W)) >> (uint(s) % 32))
					*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(X)
					v = u - c
					if v != 0 {
						j = j + c
						b = b + 4
						k = k + c
						l = l + c
						n = n + c
						u = v
						continue
					}
					break
					break
				}
				w = 1
				if 2 <= i {
					g = g + 4
					h = h + w
					i = i - w
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, z, A, B, j, k, l, n, q, r, s, t, u, e, f, b int32
	var v, g, C, h, D, c, E, F, G, H, w, o, i, x, p, I int32
	var J, K, y int32
	if l4 <= 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = l1
	k = l3
	l = l4
b:
	n = k << 2
	q = *(*int32)(unsafe.Add(a, uint32(z+n)))
	r = *(*int32)(unsafe.Add(a, uint32(n+A)))
	s = *(*int32)(unsafe.Add(a, uint32(n+B)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	u = 0
	if d != 1 {
		goto c
	}
	i = t
	x = u
d:
	p = x << 1
	I = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	*(*uint16)(unsafe.Add(a, uint32(s+p))) = uint16(I)
	J = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	*(*uint16)(unsafe.Add(a, uint32(p+r))) = uint16(J)
	K = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	*(*uint16)(unsafe.Add(a, uint32(p+q))) = uint16(K)
e:
	y = 1
	if 2 <= l {
		j = j + 4
		k = k + y
		l = l - y
		goto b
	}
a:
	return
c:
	e = r
	f = q
	b = t
	v = u
	g = s
f:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(b+6))))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(C)
	h = 4
	D = int32(*(*uint16)(unsafe.Add(a, uint32(b+h))))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(D)
	c = 2
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b+c))))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(E)
	F = int32(*(*uint16)(unsafe.Add(a, uint32(b+14))))
	*(*uint16)(unsafe.Add(a, uint32(g+c))) = uint16(F)
	G = int32(*(*uint16)(unsafe.Add(a, uint32(b+12))))
	*(*uint16)(unsafe.Add(a, uint32(e+c))) = uint16(G)
	H = int32(*(*uint16)(unsafe.Add(a, uint32(b+10))))
	*(*uint16)(unsafe.Add(a, uint32(f+c))) = uint16(H)
	w = b + 16
	o = v + c
	if d&-2 != o {
		e = e + h
		f = f + h
		b = w
		v = o
		g = g + h
		goto f
	}
	if d&1 == 0 {
		goto e
	}
	i = w
	x = o
	goto d
}
func Fn22306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, z, A, B, j, k, l, n, q, r, s, t, u, e, f, b int32
	var v, g, c, C, h, D, E, F, G, H, w, o, i, x, p, I int32
	var J, K, y int32
	if l4 <= 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = l1
	k = l3
	l = l4
b:
	n = k << 2
	q = *(*int32)(unsafe.Add(a, uint32(z+n)))
	r = *(*int32)(unsafe.Add(a, uint32(n+A)))
	s = *(*int32)(unsafe.Add(a, uint32(n+B)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	u = 0
	if d != 1 {
		goto c
	}
	i = t
	x = u
d:
	p = x << 1
	I = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	*(*uint16)(unsafe.Add(a, uint32(s+p))) = uint16(I)
	J = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	*(*uint16)(unsafe.Add(a, uint32(p+r))) = uint16(J)
	K = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	*(*uint16)(unsafe.Add(a, uint32(p+q))) = uint16(K)
e:
	y = 1
	if 2 <= l {
		j = j + 4
		k = k + y
		l = l - y
		goto b
	}
a:
	return
c:
	e = r
	f = q
	b = t
	v = u
	g = s
f:
	c = 2
	C = int32(*(*uint16)(unsafe.Add(a, uint32(b+c))))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(C)
	h = 4
	D = int32(*(*uint16)(unsafe.Add(a, uint32(b+h))))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(D)
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b+6))))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(E)
	F = int32(*(*uint16)(unsafe.Add(a, uint32(b+10))))
	*(*uint16)(unsafe.Add(a, uint32(g+c))) = uint16(F)
	G = int32(*(*uint16)(unsafe.Add(a, uint32(b+12))))
	*(*uint16)(unsafe.Add(a, uint32(e+c))) = uint16(G)
	H = int32(*(*uint16)(unsafe.Add(a, uint32(b+14))))
	*(*uint16)(unsafe.Add(a, uint32(f+c))) = uint16(H)
	w = b + 16
	o = v + c
	if d&-2 != o {
		e = e + h
		f = f + h
		b = w
		v = o
		g = g + h
		goto f
	}
	if d&1 == 0 {
		goto e
	}
	i = w
	x = o
	goto d
}
func Fn22369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
			*(*int32)(unsafe.Add(a, uint32(A+12))) = 15021
		}
	}
	return
}
func Fn22379(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
			*(*int32)(unsafe.Add(a, uint32(A+12))) = 15032
		}
	}
	return
}
func Fn22421(m *base.Module, l0 int32) {
	a := m.M
	var H, b, l, I, d, n, o, p, q, r, s, e, t, J, K, f int32
	var u, L, v, w, x, N, y, O, P, Q, g, z, R, h, i, j int32
	var A, S, T, k, B, U, C, D, E, V, F, W, X, Y, c, Z int32
	var G int64
	H = m.G0
	b = H - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	Fn22424(m, l)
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
	Fn22335(m, l0, F, W)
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
	Fn22335(m, l0, y, O)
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
	x = Fn22409(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = x
	y = x
	goto n
h:
	E = Fn22409(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = E
	F = E
	goto i
}
func Fn22480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn22483(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn22485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn22486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn22487(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn22518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn22520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn22521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn22522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn22825(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn23058(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = Fn22966(m, l0+d, l1+d)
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
	G = Fn26640(m, l0+f, l1+f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = 172
	I = Fn26640(m, l0+g, l1+g)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	h = 236
	K = Fn26640(m, l0+h, l1+h)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	i = 300
	N = Fn26640(m, l0+i, l1+i)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(l1)+364))
	*(*int64)(unsafe.Add(a, uint32(l0)+364)) = q
	j = 372
	P = Fn26640(m, l0+j, l1+j)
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
	S = Fn26640(m, l0+k, l1+k)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	l = 520
	U = Fn26640(m, l0+l, l1+l)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	n = 584
	W = Fn26640(m, l0+n, l1+n)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	o = 648
	Y = Fn26640(m, l0+o, l1+o)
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
	b = Fn25405(m, 20)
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
	Fn23036(m, b, B)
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
func Fn23152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, p, d, q, r, s, t, u, v, w, x, y, z, A, B, j int32
	var b, C, D, E, F, k, c, e, g, G, H, I, J, K, f, h int32
	var l, L, N, n, O, P, o, Q, R, S, T, U, V int32
	_, _, _ = Q, S, U
	i = 0
	p = m.G0
	d = p - 80
	m.G0 = d
	q = Fn27948(m, 9000774, l1)
	a = m.M
	if q == i {
		b = i
		goto a
	}
	r = Fn27948(m, 8621447, l1)
	a = m.M
	if r == 0 {
		b = 1
		goto a
	}
	s = Fn27948(m, 8598454, l1)
	a = m.M
	if s == 0 {
		b = 2
		goto a
	}
	t = Fn27948(m, 8734464, l1)
	a = m.M
	if t == 0 {
		b = 3
		goto a
	}
	u = Fn27948(m, 8722546, l1)
	a = m.M
	if u == 0 {
		b = 4
		goto a
	}
	v = Fn27948(m, 9226329, l1)
	a = m.M
	if v == 0 {
		b = 5
		goto a
	}
	w = Fn27948(m, 8722539, l1)
	a = m.M
	if w == 0 {
		b = 6
		goto a
	}
	x = Fn27948(m, 8415336, l1)
	a = m.M
	if x == 0 {
		b = 9
		goto a
	}
	y = Fn27948(m, 8580422, l1)
	a = m.M
	if y == 0 {
		b = 11
		goto a
	}
	z = Fn27948(m, 8784641, l1)
	a = m.M
	if z == 0 {
		b = 12
		goto a
	}
	A = Fn27948(m, 8883073, l1)
	a = m.M
	if A == 0 {
		b = 13
		goto a
	}
	B = Fn27948(m, 8816733, l1)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 24307284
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
	Q = Fn26653(m, o, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	S = Fn26680(m, o)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
f:
	U = Fn26647(m, c)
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
	J = Fn26892(m, g)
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
func Fn23498(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, x, b, y, j, k, c, f, l, n, z, g, h, o, A, p int32
	var B, C, q, r, D, s, t, i, E, F, u, v, w, G, H, d int32
	var I, J int64
	e = 0
	x = m.G0
	b = x - 48
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if j < e {
		goto d
	}
	k = j >> 5
e:
	if k == 0 {
		goto c
	}
	c = 0
	f = e
	l = e
	n = e
f:
	if c != 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if s < 0 {
		goto h
	}
	t = s >> 5
i:
	if t <= 0 {
		d = 1
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	I = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	Fn23494(m, b+32, b, l0, l2)
	a = m.M
	i = 0
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	if i < E {
		d = i
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+40))
	u = *(*int32)(unsafe.Add(a, uint32(b)+36))
	v = *(*int32)(unsafe.Add(a, uint32(b)+32))
	w = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if w == 0 {
		goto j
	}
k:
	if 0 <= v {
		c = v
		f = F
		l = u
		n = w
		goto f
	}
c:
	d = 1
b:
	m.G0 = b + 48
	return d
d:
	k = y
	goto e
g:
	switch f {
	case 0:
	default:
		goto a
	case 2:
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if q < 0 {
		goto m
	}
	r = q >> 5
n:
	if c < r {
		goto a
	}
	goto c
l:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if g < 0 {
		goto o
	}
	h = g >> 5
p:
	if uint32(h) <= uint32(c) {
		goto a
	}
	if c != h-1 {
		goto a
	}
	o = 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g&2 != 0 {
		goto q
	}
	p = A
r:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c<<(uint(o)%32)+p))))
	if B != 39 {
		goto a
	}
	d = o
	goto b
o:
	h = z
	goto p
q:
	p = l0 + 6
	goto r
m:
	r = C
	goto n
h:
	t = D
	goto i
j:
	G = Fn26551(m, l1, u)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto s
	}
	if G == 0 {
		d = i
		goto b
	}
	goto k
s:
	return 0
}
func Fn23517(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn23604(m *base.Module, l0 int32, l1 int32) {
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
	Fn25407(m, e)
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
	Fn25407(m, z)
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
	Fn25407(m, f)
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
func Fn24080(m *base.Module, l0 int32, l1 int32) int32 {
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
	E = Fn26496(m, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto d
	}
	Fn24077(m, l0, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = H
	Fn26497(m, p)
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
func Fn24179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	O = Fn23371(m, b+16)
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
	D = Fn26065(m, p, q)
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
	C = Fn26065(m, p, (int32(uint32(e)>>10)+55232)&65535)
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
func Fn24547(m *base.Module, l0 int32) int32 {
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
	B = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(r)>>4))+uint32(_consts[138]))))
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
	A = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[139]))))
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
func Fn24634(m *base.Module, l0 int32, l1 int32) {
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
	d = Fn12103(m, l1, 23915624, 23892336, 0)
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
	i = Fn12103(m, q, 23915624, 23892336, 0)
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
	j = Fn25405(m, 16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if j == 0 {
		goto k
	}
	Fn24608(m, j, l0+284, r, b+12)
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
	Fn24607(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn24872(m, c)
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
	Fn25407(m, f)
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
	Fn25951(m, n)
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
func Fn25168(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	J = Fn26628(m, l1, b+10, 0, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn26959(m, l1, L, 10, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = 44
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(O)
	P = Fn26628(m, l1, b+12, 0, 1)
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
	T = Fn26628(m, l1, b+14, 0, 1)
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
	G = Fn26628(m, l1, b+8, 0, 1)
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
	C = Fn26628(m, l1, b+6, 0, 1)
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
	z = Fn26628(m, l1, b+4, 0, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = z
	goto b
k:
	Fn26959(m, l1, j, 10, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn25311(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ag = Fn26653(m, l1, ae)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 23947732
	o = 0
	b = c + 16
	ai = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(ai)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307284
	p = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if p == o {
		goto f
	}
	i = Fn26892(m, p)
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
	al = Fn26684(m, l1, o, o, b, F, H)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = Fn26647(m, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ap
	aq = 59
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(aq)
	ar = Fn26628(m, l1, c+16, 0, 1)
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
	d = Fn26640(m, c+16, Q)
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
	aa = Fn26647(m, d)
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
	Fn26962(m, l1, h)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	y = 1
	goto C
D:
	X = Fn26658(m, l1, h)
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
func Fn25487(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var o, al, b, am, A, p, an, ao, ap, aq, q, ar, B, C, r, e int32
	var s, g, D, t, E, F, i, j, G, H, as, I, at, au, J, av int32
	var u, aw, K, ax, ay, L, N, O, P, az, aA, aB, aC, v, aD, w int32
	var k, Q, l, R, x, f, S, y, z, T, aE, U, V, W, X, Y int32
	var Z, aa, c, d, ab, aF, ac, aG, ad, aH, ae, aI, n, aJ, aK, aL int32
	var aM, af, h, ag, ah, ai, aj, ak int32
	_ = aB
	o = 0
	al = m.G0
	b = al - 48
	m.G0 = b
	am = *(*int32)(unsafe.Add(a, uint32(l8)))
	if am <= o {
		goto l
	}
	ak = o
m:
	m.G0 = b + 48
	return ak
l:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
	if l4 == A {
		goto n
	}
	B = 23949811
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if C == 0 {
		goto o
	}
	r = l2 + 1
	e = B
	s = 8
	g = C
p:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != D {
		i = e
		j = g
		goto c
	}
	if D == 0 {
		i = e
		j = g
		goto c
	}
	if s == 0 {
		i = e
		j = g
		goto c
	}
	t = 1
	E = e + t
	F = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if F != 0 {
		r = r + t
		e = E
		s = s - t
		g = F
		goto p
	}
	i = E
	j = 0
c:
	G = i
	H = j
q:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	I = H - as
	if I != 0 {
		goto g
	}
	at = Fn27940(m, l4, 0, 10)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l8))) = 2
r:
	x = Fn27955(m, l5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	if x < l7 {
		goto s
	}
	f = l7
t:
	if f <= 0 {
		goto h
	}
	S = f & 7
	if S == 0 {
		goto u
	}
	y = l5
	z = l6
	T = S
v:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(aE)
	U = z + 2
	V = 1
	W = y + V
	X = T - V
	if X != 0 {
		y = W
		z = U
		T = X
		goto v
	}
	Y = W
	Z = U
	aa = f & -8
w:
	if uint32(f) < 8 {
		goto h
	}
	c = Y
	d = Z
	ab = aa + 8
x:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aF)
	ac = 2
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	*(*uint16)(unsafe.Add(a, uint32(d+ac))) = uint16(aG)
	ad = 4
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c+ac))))
	*(*uint16)(unsafe.Add(a, uint32(d+ad))) = uint16(aH)
	ae = 6
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	*(*uint16)(unsafe.Add(a, uint32(d+ae))) = uint16(aI)
	n = 8
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c+ad))))
	*(*uint16)(unsafe.Add(a, uint32(d+n))) = uint16(aJ)
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	*(*uint16)(unsafe.Add(a, uint32(d+10))) = uint16(aK)
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c+ae))))
	*(*uint16)(unsafe.Add(a, uint32(d+12))) = uint16(aL)
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	*(*uint16)(unsafe.Add(a, uint32(d+14))) = uint16(aM)
	af = ab - n
	if n < af {
		c = c + n
		d = d + 16
		ab = af
		goto x
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l8))) = -127
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if l8 == 0 {
		goto b
	}
	if h < 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 0 < ag {
		goto b
	}
	if h < l7 {
		goto y
	}
	if l7 == h {
		goto z
	}
	ai = 15
A:
	aj = ai
B:
	*(*int32)(unsafe.Add(a, uint32(l8))) = aj
b:
	ak = h
	goto m
e:
	if 0 < w {
		goto r
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if Q < l7 {
		goto C
	}
	l = l7
D:
	if l <= 0 {
		goto d
	}
	if k == 0 {
		goto d
	}
	if l <= 0 {
		goto i
	}
	R = l << 1
	if R == 0 {
		goto i
	}
	base.MemoryCopy(m, l6, k, R)
i:
	goto d
f:
	aD = *(*int32)(unsafe.Add(a, uint32(l8)))
	w = aD
	k = v
	goto e
n:
	p = Fn26784(m, l0, l1, l8)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l8)))
	if ao <= 0 {
		goto E
	}
	q = o
F:
	if p == 0 {
		v = q
		goto f
	}
	Fn26767(m, p)
	a = m.M
	ar = m.ExcPending
	if ar == 0 {
		v = q
		goto f
	}
a:
	return 0
E:
	ap = Fn26794(m, p, l2, b+44, l8)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	q = ap
	goto F
g:
	J = Fn25586(m, l0, l1, l2, l3, l4, b+44, l8)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l8)))
	if I != 0 {
		w = u
		k = J
		goto e
	}
	if u <= 0 {
		w = u
		k = J
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l8))) = 0
	Fn25539(m, b+8, l4)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	K = b + 8
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	switch ax {
	case 0:
		O = 9355702
		goto j
	case 1:
		goto G
	case 2:
		goto H
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	G = B
	H = 0
	goto q
k:
	az = Fn25586(m, l0, l1, l2, l3, P, b+44, l8)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = Fn25523(m, b+8)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	v = az
	goto f
j:
	P = O
	goto k
G:
	O = b + 27
	goto j
H:
	ay = *(*int32)(unsafe.Add(a, uint32(K)+28))
	L = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if L != 0 {
		goto I
	}
	N = 9355702
J:
	P = N
	goto k
I:
	N = L
	goto J
C:
	l = Q
	goto D
s:
	f = x
	goto t
u:
	Y = l5
	Z = l6
	aa = f
	goto w
y:
	ah = 0
	*(*uint16)(unsafe.Add(a, uint32(l6+h<<1))) = uint16(ah)
	if ag == -124 {
		aj = ah
		goto B
	}
	goto b
z:
	ai = -124
	goto A
}
func Fn25672(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn25836(m *base.Module, l0 int32, l1 int32) {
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
	G = Fn25826(m, v)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	Fn24872(m, G)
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
func Fn25839(m *base.Module, l0 int32) int32 {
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
func Fn25915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn26629(m, l3)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
p:
	m.G0 = q + 48
	return l3
o:
	c = Fn25525(m, q+12)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn25588(m, l1, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = m.G0
	b = ak - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	x = Fn26651(m, l3, 157)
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
		C = 9355702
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
	aV = Fn25523(m, c)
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
		G = 9355702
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
	B = 9355702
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
	J = Fn25490(m, D, H, x, I, b+12)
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
	P = Fn26651(m, l3, J)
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
		U = 9355702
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
	F = 9355702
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
		Y = 9355702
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
	T = 9355702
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
	aO = Fn25490(m, V, Z, P, aa, b+12)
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
	X = 9355702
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
func Fn26319(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, t, u, v, w, c, i, x, j, k, d, l, n, y, e int32
	var o, p, z, q, A, r, B, b, f, C, D, E, F, s int32
	if uint32(l1) < 128 {
		b = l1
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if g != 0 {
		goto b
	}
	h = 65535
c:
	if uint32(l1) <= uint32(h) {
		goto d
	}
	if uint32(l1) <= 1114111 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = B - 1
a:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+23)))
	switch C {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
		s = -1
	}
i:
	return s
b:
	h = 4095
	goto c
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t+int32(uint32(l1)>>5)&134217726))))
	b = u + l1&63
	goto a
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if v <= l1 {
		goto j
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != 0 {
		goto k
	}
	i = 2040
l:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(l1)>>13)&524286+i))))
	j = int32(*(*int16)(unsafe.Add(a, uint32(c+int32(uint32(l1)>>8)&62+x<<1))))
	k = j & 65535
	d = int32(uint32(l1) >> 4)
	l = d & 31
	if 0 <= j {
		goto m
	}
	e = 1
	o = 2
	p = c + k&32767<<(uint(e)%32) + d&24<<(uint(e)%32) + int32(uint32(l)>>(uint(o)%32))&6
	z = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	q = d & 7 << (uint(e) % 32)
	A = int32(*(*uint16)(unsafe.Add(a, uint32(p+q)+2)))
	r = z<<(uint(q+o)%32)&196608 | A
n:
	b = r + l1&15
	goto a
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = w - 2
	goto a
k:
	i = 128
	goto l
m:
	n = 1
	y = int32(*(*uint16)(unsafe.Add(a, uint32(c+l<<(uint(n)%32)+k<<(uint(n)%32)))))
	r = y
	goto n
h:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b+f))))
	s = F
	goto i
g:
	E = *(*int32)(unsafe.Add(a, uint32(f+b<<2)))
	return E
f:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(f+b<<1))))
	return D
}
func Fn27242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	e = Fn27929(m, b+12, 24337088, 6843, 8, 18292)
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
	u = t<<2 + 24391840
	v = s
h:
	g = u
	w = v
i:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn27242(m, I, l1, l2, l3)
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
	H = 25709072
	*(*int32)(unsafe.Add(a, _consts[140])) = t
	u = H
	v = 1
	goto h
}
func Fn27312(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	x = Fn27911(m, j, 1, w, v)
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
	r = Fn27911(m, h, 1, q, p)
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
func Fn27406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	d = Fn27955(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	j = Fn27977(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	k = Fn27977(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	l = Fn27977(m, d)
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
	f = Fn27977(m, d)
	a = m.M
	if f == 0 {
		goto a
	}
	s = Fn27403(m, r+-60, l0, l3)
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
	u = Fn27405(m, F, G, H, l1, l2, I, J, f, K, t, t, l3)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn27978(m, N)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn27978(m, O)
	a = m.M
	if u == 0 {
		goto f
	}
	A = u
g:
	Fn27978(m, f)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn27978(m, ai)
	a = m.M
	p = A
c:
	m.G0 = b - -64
	return p
a:
	Fn27978(m, j)
	a = m.M
	Fn27978(m, k)
	a = m.M
	Fn27978(m, l)
	a = m.M
	p = -22
	goto c
b:
	return 0
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn27978(m, C)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn27978(m, D)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn27978(m, E)
	a = m.M
	Fn27978(m, f)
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
func Fn27731(m *base.Module, l0 int32) int32 {
	a := m.M
	var R, aT, h, k, w, x, S, T, aU, aV, y, U, V, aW, aX, W int32
	var aY, X, aZ, c, z, b, a0, a1, Y, Z, aa, a2, ab, a3, ac, ad int32
	var A, ae, af, d, a4, l, a5, ag, ah, B, ai, aj, C, ak, al, am int32
	var D, an, f, i, o, ao, ap, aq, E, ar, as, F, p, at, G, q int32
	var r, H, au, av, aw, ax, a6, e, a7, ay, az, aA, I, aB, aC, aD int32
	var J, aE, K, aF, L, aG, aH, g, j, s, aI, aJ, aK, N, aL, aM int32
	var O, t, aN, P, u, v, Q, aO, aP, aQ, aR, a8, a9, ba, bb, n int32
	var aS int32
	_ = a8
	R = 0
	aT = m.G0
	h = aT - 160
	m.G0 = h
	k = -1
	w = Fn27732(m, l0, h+156, 25709128, 25709132, 1)
	a = m.M
	if w == k {
		n = k
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[141]))
	S = h + 8
	T = 0
	if w != -2 {
		goto i
	}
j:
	aV = m.G0
	y = aV - 16
	m.G0 = y
	U = Fn27732(m, x, y+12, 25709156, 25709160, 1)
	a = m.M
	V = -1
	if U == V {
		goto k
	}
	aW = *(*int32)(unsafe.Add(a, _consts[142]))
	aX = Fn27726(m, U, aW, S, T)
	a = m.M
	W = aX
l:
	m.G0 = y + 16
	X = W
m:
	if X == -1 {
		n = k
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if aZ&61440 != 16384 {
		goto n
	}
	c = *(*int32)(unsafe.Add(a, uint32(h)+156))
	z = Fn27955(m, c)
	a = m.M
	b = *(*int32)(unsafe.Add(a, _consts[141]))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if a0 != 46 {
		goto f
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if a1 != 0 {
		goto f
	}
	Y = 1
	Z = z + Y
	ac = Z
	ad = Z
	A = R
	ae = Y
	af = 0
o:
	d = Fn27977(m, ac+af+1)
	a = m.M
	if d == 0 {
		goto p
	}
	a4 = 47
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(a4)
	l = d + 1
	if (c^l)&3 != 0 {
		goto q
	}
	if c&3 == 0 {
		f = c
		i = l
		goto d
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(ag)
	if ag == 0 {
		goto a
	}
	ah = d + 2
	B = c + 1
	if B&3 == 0 {
		goto r
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(ai)
	if ai == 0 {
		goto a
	}
	aS = 3
	aj = d + aS
	C = c + 2
	if C&aS == 0 {
		goto s
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(ak)
	if ak == 0 {
		goto a
	}
	al = 3
	am = d + 4
	D = c + al
	if D&al == 0 {
		goto t
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(an)
	if an == 0 {
		goto a
	}
	f = c + 4
	i = d + 5
d:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	ao = -2139062144
	if (16843008-o|o)&ao != ao {
		G = f
		q = o
		r = i
		goto g
	}
	ap = f
	aq = o
	E = i
u:
	*(*int32)(unsafe.Add(a, uint32(E))) = aq
	ar = 4
	as = E + ar
	F = ap + ar
	p = *(*int32)(unsafe.Add(a, uint32(F)))
	at = -2139062144
	if (16843008-p|p)&at == at {
		ap = F
		aq = p
		E = as
		goto u
	}
	G = F
	q = p
	r = as
g:
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(q)
	if q&255 == 0 {
		goto a
	}
	H = G + 1
	au = r
v:
	av = 1
	aw = au + av
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(ax)
	if ax != 0 {
		H = H + av
		au = aw
		goto v
	}
a:
	if A != 0 {
		goto w
	}
x:
	if ae == 0 {
		goto y
	}
z:
	a8 = 25525180
	a9 = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*int32)(unsafe.Add(a, _consts[143])) = d
	ba = int32(*(*uint8)(unsafe.Add(a, _consts[144])))
	if ba != 0 {
		goto A
	}
B:
	bb = 1
	*(*uint8)(unsafe.Add(a, _consts[144])) = uint8(bb)
	n = 0
c:
	m.G0 = h + 160
	return n
C:
	aY = Fn27726(m, w, x, S, T)
	a = m.M
	X = aY
	goto m
i:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aU != 47 {
		goto C
	}
	goto j
k:
	*(*int32)(unsafe.Add(a, _consts[5])) = 44
	W = V
	goto l
n:
	*(*int32)(unsafe.Add(a, _consts[5])) = 54
	n = k
	goto c
f:
	aa = z + 1
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ab = base.B2i32(a2 != 0)
	a3 = Fn27955(m, b)
	a = m.M
	ac = aa + ab
	ad = aa
	A = ab
	ae = R
	af = a3
	goto o
p:
	*(*int32)(unsafe.Add(a, _consts[5])) = 48
	n = k
	goto c
q:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	G = c
	q = a5
	r = l
	goto g
r:
	f = B
	i = ah
	goto d
s:
	f = C
	i = aj
	goto d
t:
	f = D
	i = am
	goto d
w:
	a6 = 47
	*(*uint8)(unsafe.Add(a, uint32(d+ad))) = uint8(a6)
	goto x
y:
	e = l + z + A
	if (b^e)&3 != 0 {
		goto D
	}
	if b&3 == 0 {
		g = b
		j = e
		goto e
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(ay)
	if ay == 0 {
		goto b
	}
	az = 1
	aA = e + az
	I = b + az
	if I&3 == 0 {
		goto E
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(aB)
	if aB == 0 {
		goto b
	}
	aC = 2
	aD = e + aC
	J = b + aC
	if J&3 == 0 {
		goto F
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(aE)
	if aE == 0 {
		goto b
	}
	K = 3
	aF = e + K
	L = b + K
	if L&K == 0 {
		goto G
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(aG)
	if aG == 0 {
		goto b
	}
	aH = 4
	g = b + aH
	j = e + aH
e:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	aI = -2139062144
	if (16843008-s|s)&aI != aI {
		P = g
		u = s
		v = j
		goto h
	}
	aJ = g
	aK = s
	N = j
H:
	*(*int32)(unsafe.Add(a, uint32(N))) = aK
	aL = 4
	aM = N + aL
	O = aJ + aL
	t = *(*int32)(unsafe.Add(a, uint32(O)))
	aN = -2139062144
	if (16843008-t|t)&aN == aN {
		aJ = O
		aK = t
		N = aM
		goto H
	}
	P = O
	u = t
	v = aM
h:
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(u)
	if u&255 == 0 {
		goto b
	}
	Q = P + 1
	aO = v
I:
	aP = 1
	aQ = aO + aP
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(aR)
	if aR != 0 {
		Q = Q + aP
		aO = aQ
		goto I
	}
b:
	goto z
D:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	P = b
	u = a7
	v = e
	goto h
E:
	g = I
	j = aA
	goto e
F:
	g = J
	j = aD
	goto e
G:
	g = L
	j = aF
	goto e
A:
	Fn27978(m, a9)
	a = m.M
	goto B
}
func Fn27734(m *base.Module) {
	a := m.M
	var o, c, p, g, e, q, f, h, i, j, k, d, b, r, s, l int32
	var n int64
	o = m.G0
	c = o - 16
	m.G0 = c
	p = m.Wasi_snapshot_preview1.Environ_sizes_get(m, c+12, c+8)
	a = m.M
	if p&65535 == 0 {
		goto e
	}
f:
	Fn27720(m, 71)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, _consts[145])) = l
	m.G0 = c + 16
	return
e:
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g == 0 {
		goto g
	}
	e = g + 1
	if e == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = Fn27977(m, q)
	a = m.M
	if f == 0 {
		goto c
	}
	h = 4
	i = 0
	if e == i {
		d = i
		goto d
	}
	n = base.I64_extend_i32_u(e) * base.I64_extend_i32_u(h)
	j = base.I32_wrap_i64(n)
	if uint32(e|h) < 65536 {
		d = j
		goto d
	}
	if base.I32_wrap_i64(int64(uint64(n)>>32)) != 0 {
		goto h
	}
	k = j
i:
	d = k
d:
	b = Fn27977(m, d)
	a = m.M
	if b == 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b-4))))
	if r&3 == 0 {
		goto a
	}
	if d == 0 {
		goto a
	}
	base.MemoryFill(m, b, int32(0), d)
a:
	if b != 0 {
		goto j
	}
	Fn27978(m, f)
	a = m.M
c:
	Fn27720(m, 70)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	l = 25709148
	goto b
j:
	s = m.Wasi_snapshot_preview1.Environ_get(m, b, f)
	a = m.M
	if s&65535 == 0 {
		l = b
		goto b
	}
	Fn27978(m, f)
	a = m.M
	Fn27978(m, b)
	a = m.M
	goto f
h:
	k = -1
	goto i
}
func Fn27949(m *base.Module, l0 int32, l1 int32) int32 {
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
