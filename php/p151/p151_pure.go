//go:build !arm64 && !amd64

package p151

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p150"
	"unsafe"
)

func Fn222(m *base.Module, l0 int32, l1 int32) {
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
	l = Fn9547(m, g, k)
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
	Fn9530(m, p, o, 0, q, n)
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
	s = 9749860
j:
	d = Fn293(m, c+16, D, b+28, s)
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
	Fn8929(m, 0, 2, 8505166, b+16)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
d:
	Fn325(m, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn334(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto h
e:
	j = 1
	Fn9529(m, j, j)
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
	Fn8929(m, 0, 2, 8578304, b)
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
	P = Fn9574(m, l1, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = Fn330(m, d+72)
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
func Fn223(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, w, b, i, x, j, y, g, z, A, k, l, B, n, o, p int32
	var q, C, c, D, r, s, d, E, t, F, h, u, G, H, v, I int32
	var J, K, L, N, O, P, Q, R, S, e, T, U, V, W, X, Y int32
	var Z, aa int32
	_ = R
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
	l = Fn9547(m, g, k)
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
	Fn9530(m, p, o, 0, q, n)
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
	s = 9749860
j:
	d = Fn293(m, c+16, D, b+28, s)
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
	K = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if K != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if L != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if N == 0 {
		goto l
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	O = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn11878(m, O, 8505166, b+16)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
d:
	Fn325(m, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn334(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto h
e:
	j = 1
	Fn9529(m, j, j)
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
	G = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	if u != 0 {
		goto m
	}
	v = 32
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = base.I32_extend8_s(v)
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn11878(m, I, 8578304, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto d
m:
	v = u
	goto n
l:
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	R = Fn9574(m, l1, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = Fn330(m, d+72)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e-16))) = T
	V = 257
	*(*uint16)(unsafe.Add(a, uint32(e-8))) = uint16(V)
	*(*int32)(unsafe.Add(a, uint32(e-12))) = 1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if W&64 == 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(e-4))) = c
	goto d
o:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 1
	goto p
}
func Fn853(m *base.Module, l0 int32, l1 int32) {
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
	k = Fn9547(m, d, j)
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
	Fn9530(m, t, v, 0, w, u)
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
	*(*int32)(unsafe.Add(a, _consts[3])) = b + z
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	B = e + z
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	C = 0
	P = Fn910(m, b+280, B, B+O, C, C, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto k
	}
	S = Fn909(m, b+280, A)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto l
	}
	Fn9538(m, 1, 9212670, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
e:
	Fn895(m, b+280)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[3])) = 0
	goto d
f:
	if 0 <= y {
		g = b + 284
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2147483647
	Fn9538(m, 2, 8959838, b)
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
	Fn9529(m, i, 2)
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
	l = 25533812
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
	I = Fn9553(m, f, b+284, p)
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
	Fn9538(m, 1, 8923640, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto e
l:
	U = *(*int32)(unsafe.Add(a, uint32(b)+280))
	V = Fn901(m, U, A)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = V
	goto e
}
func Fn1006(m *base.Module, l0 int32) {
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
	q = Fn21927(m, p, 43, b+176)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	t = Fn21927(m, s, 41, b+160)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l0 + 192
	w = Fn21927(m, v, 10010, b+144)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 639
	z = Fn21927(m, y, 20011, b+128)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l0
	C = Fn21927(m, B, 10001, b+112)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 640
	F = Fn21927(m, E, 20012, b+96)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l0
	I = Fn21927(m, H, 10009, b+80)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 641
	L = Fn21927(m, K, 20079, b - -64)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	P = Fn21927(m, O, 10029, b+48)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 120
	S = Fn21927(m, R, 92, b+32)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 20
	V = Fn21927(m, U, 68, b+16)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, _consts[4]))
	g = Fn11258(m, X, 8831126, 14)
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
	ab = *(*int32)(unsafe.Add(a, _consts[4]))
	j = Fn11258(m, ab, 8636157, 11)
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
	ag = Fn21927(m, af, 10065, b)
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
	Z = *(*int32)(unsafe.Add(a, _consts[5]))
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
	ad = *(*int32)(unsafe.Add(a, _consts[5]))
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
func Fn1008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, b, d, t, u, v, w, x, y, g, h, k, i, z, f, l int32
	var A, B, n, C, o, p, q, D, E, e, F, r, G, H, I, J int32
	var K, L, N, O, P, j, Q, R, c int32
	_ = u
	s = m.G0
	b = s - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	t = *(*int32)(unsafe.Add(a, uint32(d)+32))
	switch t {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
		c = l2
	case 4:
		goto g
	}
b:
	m.G0 = b + 48
	return c
f:
	E = *(*int32)(unsafe.Add(a, uint32(l3)+504))
	*(*int32)(unsafe.Add(a, uint32(l3)+504)) = E + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3 + 504
	e = Fn9490(m, l2&-8+24)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	r = e + 16
	if l2 != 0 {
		goto h
	}
i:
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+r))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	Fn1041(m, l3, d, b, 2, b+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if I == 0 {
		goto j
	}
	Fn986(m, l3, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if K == 4 {
		goto k
	}
	N = Fn11642(m, b, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn11805(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	j = N
c:
	Fn11805(m, b+16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn11805(m, b+32)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	c = j
	goto b
g:
	if l2 == 0 {
		goto l
	}
	g = d + 24
	h = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if h != 0 {
		goto m
	}
	f = l2
n:
	l = -1
	A = Fn11745(m, g, f, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if f == -1 {
		c = l
		goto b
	}
	if A == 0 {
		c = l
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	C = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = n
	p = f
	q = C
o:
	if l2 != 0 {
		goto p
	}
q:
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = p
	c = l2
	goto b
e:
	w = *(*int32)(unsafe.Add(a, uint32(d)+20))
	x = Fn27978(m, l0, 1, l2, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = x
	goto b
d:
	u = Fn8990(m, l0, l2)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		c = l2
		goto b
	}
a:
	return 0
l:
	c = 0
	goto b
m:
	k = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = k + l2
	z = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if uint32(i) < uint32(z) {
		o = h
		p = i
		q = k
		goto o
	}
	f = i
	goto n
p:
	base.MemoryCopy(m, o+q+16, l0, l2)
	goto q
h:
	base.MemoryCopy(m, r, l0, l2)
	goto i
j:
	j = -1
	goto c
k:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	j = L
	goto c
}
func Fn1224(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, b, x, y, f, k, z, A, B, l, e, C, D, n, E, o int32
	var g, h, d, F, G, H, I, i, c, J, K, p, q, L, N, r int32
	var s, j, t, O, P, u, Q, R, v int32
	_, _ = L, Q
	w = m.G0
	b = w - 32
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(f-16)))
	if k == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	e = Fn11261(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	Fn11270(m, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(f-12)))
	if n != 0 {
		goto f
	}
g:
	o = *(*int32)(unsafe.Add(a, uint32(l)+48))
	if o == 0 {
		goto c
	}
	g = o
h:
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h == 0 {
		goto i
	}
	i = Fn28022(m, h)
	a = m.M
	c = Fn9493(m, 1, i, 24)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i + 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	base.MemoryCopy(m, c+16, int32(8527647), int32(5))
	K = 58
	*(*uint8)(unsafe.Add(a, uint32(c+21))) = uint8(K)
	p = i + 1
	if p != 0 {
		goto j
	}
k:
	q = c
l:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	L = Fn11308(m, e, b+16)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if r != 0 {
		g = r
		goto h
	}
c:
	s = *(*int32)(unsafe.Add(a, uint32(l)+44))
	if s == 0 {
		goto b
	}
	j = s
m:
	t = Fn1366(m, j, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	P = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if P&64 != 0 {
		goto n
	}
	u = 262
o:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	Q = Fn11308(m, e, b+16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if v != 0 {
		j = v
		goto m
	}
b:
	m.G0 = b + 32
	return
d:
	Fn9528(m)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		goto b
	}
a:
	return
e:
	z = *(*int32)(unsafe.Add(a, uint32(f)+16))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	Fn11878(m, 0, 9036108, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
f:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(n)+24)))
	if E == 2 {
		goto c
	}
	goto g
i:
	d = Fn9464(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 21474836480
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = H
	I = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(I)
	q = d
	goto l
j:
	base.MemoryCopy(m, c+22, h, p)
	goto k
n:
	u = 6
	goto o
}
func Fn1239(m *base.Module, l0 int32, l1 int32) {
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
	N = Fn9565(m, L, 8580686, b+16)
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
	p = Fn12553(m, g, h, x)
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
	y = 9213899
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
	Fn11878(m, 0, 9036108, b)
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
	e = Fn28022(m, l)
	a = m.M
	f = Fn9490(m, e&-8+24)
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
	ad = *(*int32)(unsafe.Add(a, _consts[8]))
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
	Z = Fn12692(m, h, E)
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
	ab = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab
	goto b
y:
	base.MemoryCopy(m, I, l, e)
	goto z
}
func Fn1618(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, z, d, n, A, p, B, k, C, h, q, D, l, E, F, r int32
	var G, H, I, J, K, L, N, s, O, P, i, Q, R, t, S, o int32
	var T, u, b, e, U, V, W, j, X, Y, f, Z, v, w, x, y int32
	var aa, ab, ac, c int32
	g = 0
	z = m.G0
	d = z - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	n = Fn12771(m, 1111, d+8, l3, l1|32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if n != 0 {
		goto e
	}
f:
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i == 0 {
		c = g
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if Q&64 != 0 {
		c = g
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	t = R - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	if t != 0 {
		c = g
		goto b
	}
	Fn9443(m, i)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = g
b:
	m.G0 = d + 16
	return c
g:
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if o != 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, _consts[5]))
	c = ac
	goto b
a:
	return 0
e:
	p = Fn12247(m, l3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = Fn12673(m, 1111, 0, d+8, p)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if k != 0 {
		goto i
	}
	Fn12251(m, p)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	s = -1
j:
	O = Fn12786(m, n)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if 0 <= O|s {
		goto g
	}
	goto f
i:
	h = 0
	if l0 == h {
		l = h
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q == 0 {
		l = h
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(q)+8))
	l = D
c:
	if l != 0 {
		goto k
	}
	r = h
l:
	G = Fn1621(m, n, k, l0, l2, h, r)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = Fn12664(m, k)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn12663(m, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	s = G | I | K
	goto j
k:
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	r = F
	goto l
h:
	T = *(*int32)(unsafe.Add(a, uint32(o)+12))
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(o+T)+16)) = uint8(u)
	b = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b == u {
		c = g
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(U) <= uint32(e) {
		goto m
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if V&64 != 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	if W != 1 {
		goto d
	}
	j = Fn9495(m, b, 1, e, 24)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	Y = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = Y & -513
	c = j
	goto b
m:
	c = b
	goto b
d:
	f = Fn9490(m, e&-8+24)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(e) < uint32(v) {
		goto n
	}
	w = v
o:
	x = w + 1
	if x != 0 {
		goto p
	}
q:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aa&64 != 0 {
		c = f
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ab - 1
	c = f
	goto b
n:
	w = e
	goto o
p:
	y = 16
	base.MemoryCopy(m, f+y, b+y, x)
	goto q
}
func Fn1716(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, u, b, v, w, x, i, j, y, z, A, B, c, k, C, D int32
	var E, F, l, G, n, H, I, J, o, p, K, g, q, L, r, s int32
	var N, h, O, P, d, e, Q, t, R int32
	f = 0
	u = m.G0
	b = u - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	i = 16
	*(*int32)(unsafe.Add(a, uint32(b+i))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 36
	if w == 8 {
		goto c
	}
	j = f
d:
	y = Fn9566(m, v, j, 9289021, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == -1 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+44))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	c = *(*int32)(unsafe.Add(a, uint32(B-8)))
	if c == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+40))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if E == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if n != 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, _consts[10]))
	if o != 0 {
		q = o
		goto h
	}
	p = Fn9271(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = p
	g = p
i:
	if g == 0 {
		goto b
	}
	q = g
h:
	if c == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+40))
	r = L
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if s != 0 {
		goto l
	}
m:
	N = *(*int32)(unsafe.Add(a, uint32(b)+40))
	h = Fn1717(m, c, N, q)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if P != 0 {
		goto n
	}
o:
	if h == 0 {
		goto p
	}
	d = Fn28022(m, h)
	a = m.M
	e = Fn9490(m, d&-8+24)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	t = e + 16
	if d != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(d+t))) = uint8(R)
b:
	m.G0 = b + 48
	return
c:
	j = l0 + i
	goto d
a:
	return
e:
	k = 0
	Fn11878(m, k, 8491083, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
f:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if F == 8 {
		goto s
	}
	l = 2
t:
	Fn9543(m, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
s:
	l = 1
	goto t
g:
	H = *(*int32)(unsafe.Add(a, _consts[11]))
	I = Fn11511(m, n, 8435396, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	g = I
	goto i
j:
	r = -1
	goto k
l:
	if c == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = s
u:
	goto m
n:
	if c == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = r
v:
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
q:
	base.MemoryCopy(m, t, h, d)
	goto r
}
func Fn1963(m *base.Module, l0 int32, l1 int32) {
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
	c = *(*int32)(unsafe.Add(a, _consts[12]))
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
	Fn9530(m, i, g, h, e, f)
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
	ag = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	ac = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac
	ah = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	H = base.F32_demote_f64(G)
	*(*float32)(unsafe.Add(a, uint32(b)+16)) = H
	ad = Fn1985(m, aa, b, base.F32_add(H, float32(8)), float32(0))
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
	Fn9529(m, v, v)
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
	U = Fn9553(m, s, j+12, D)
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
	Q = *(*int32)(unsafe.Add(a, _consts[12]))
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
	u = Fn9556(m, t, E)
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
func Fn1993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var q, b, g, r, h, s, i, t, j, u, v, w, x, y, k, z int32
	var A, B, C, D, E, F, G, H, I, J, K, L, N, O, P, Q int32
	var R, S, T, U, d, V, W, l, e, X, n, c, Y, Z, o, aa int32
	var ab, ac, ad, p, ae, f int32
	q = m.G0
	b = q - 16
	m.G0 = b
	g = Fn2051(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if g == -1 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(g)
	h = Fn2051(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if h == -1 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(h)
	i = Fn2051(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if i == -1 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(i)
	j = Fn2051(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if j == -1 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(j)
	v = *(*int32)(unsafe.Add(a, uint32(b)+11))
	if v != 3302503 {
		goto a
	}
	w = Fn2053(m, l4, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w != 1 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l4)))
	k = 1
	if uint32(k) < uint32(y-k) {
		goto a
	}
	z = Fn2053(m, l1, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z == 0 {
		goto a
	}
	B = Fn2053(m, l2, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B == 0 {
		goto a
	}
	D = Fn2053(m, l3, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D != 1 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)))
	if uint32(F-4097) < 4294963263 {
		goto a
	}
	G = Fn2053(m, l5, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G != 1 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 3 < uint32(I-1) {
		goto a
	}
	J = Fn2053(m, l6, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J != 1 {
		goto a
	}
	L = Fn2053(m, l7, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L != 1 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l5)))
	switch O - 2 {
	case 0, 2:
		goto f
	default:
		f = 1
	}
d:
	m.G0 = b + 16
	return f
e:
	*(*int32)(unsafe.Add(a, uint32(l8))) = e
	f = 1
	goto d
a:
	f = 0
	goto d
b:
	return 0
f:
	P = *(*int32)(unsafe.Add(a, uint32(l6)))
	Q = *(*int32)(unsafe.Add(a, uint32(l7)))
	R = Fn2089(m, P, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if R != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l7)))
	U = *(*int32)(unsafe.Add(a, uint32(l6)))
	d = T * U
	V = Fn2089(m, 8, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V != 0 {
		goto a
	}
	l = d << 3
	if l <= 0 {
		goto a
	}
	e = Fn9503(m, l, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if e == 0 {
		f = 0
		goto d
	}
	if d <= 0 {
		goto e
	}
	n = d
	c = e
g:
	Y = Fn2055(m, c, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y != 1 {
		goto c
	}
	o = c + 4
	aa = Fn2055(m, o, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if aa != 1 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if ac < 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 2147483646 < uint32(ad) {
		goto c
	}
	p = n - 1
	if p != 0 {
		n = p
		c = c + 8
		goto g
	}
	goto e
h:
	Fn9443(m, e)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	goto a
c:
	goto h
}
func Fn2279(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn2280(m, l0)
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
	Fn2280(m, l0)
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
func Fn2349(m *base.Module, l0 int32, l1 int32) {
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
	U = Fn9565(m, T, 9288687, d+-48)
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
	Fn8929(m, 0, 2, 8518263, b)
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
	f = Fn27876(m, 20813664, v)
	a = m.M
	if f == A {
		goto k
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, _consts[18])) = e
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = y + 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z
	if z == e {
		K = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 24
	n = 8
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	ad = Fn27878(m, f, c+20, c+16, c+12, c+n)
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
	ae = Fn27878(m, f, G, H, c+12, c+I)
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
	af = *(*int32)(unsafe.Add(a, _consts[18]))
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
	Fn27880(m, f)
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
	Fn9538(m, 3, 9237430, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
j:
	h = *(*int32)(unsafe.Add(a, _consts[19]))
	if h != 0 {
		goto t
	}
u:
	i = *(*int32)(unsafe.Add(a, _consts[20]))
	if i != 0 {
		goto v
	}
w:
	j = *(*int32)(unsafe.Add(a, _consts[21]))
	if j != 0 {
		goto x
	}
y:
	k = 9165880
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
	R = Fn2350(m, d+-28, P+Q, al, N+Q, O, L, am, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn2345(m, R, 20813664, ao)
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
	ac = *(*int32)(unsafe.Add(a, _consts[18]))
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
	Fn2345(m, r, 20813664, ag)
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
func Fn2408(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = Fn2414(m, g+16, int32(uint32(x)>>1), b+12, b)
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
	Fn11805(m, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	k = 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = Fn2370(m, l+16, int32(uint32(E)>>(uint(k)%32)), b)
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
	e = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn2376(m, e)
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
	c = Fn9469(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(q)
	K = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = K
	L = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = L
	N = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = N
	O = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = O
	P = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = P
	I = *(*int32)(unsafe.Add(a, _consts[28]))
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
func Fn2665(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, y, b, z, A, B, C, p, q, D, E, h, F, G, i, j int32
	var H, r, s, t, I, c, e, J, k, l, u, v, n, K, L, w int32
	var N, x, O, P, f, g, d, Q, R, S, T, U, V, W, X int32
	o = 0
	y = m.G0
	b = y - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	Fn2376(m, o)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	C = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	p = 16
	*(*int32)(unsafe.Add(a, uint32(b))) = b + p
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	if B == 8 {
		goto d
	}
	q = 0
e:
	D = Fn9566(m, A, q, 8719932, b)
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
	Fn2376(m, j)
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
	e = Fn25063(m, s, h, b+20, 4, c)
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
	n = Fn9493(m, v, 2, u)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	w = Fn25063(m, L, h, n, v, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if x <= 0 {
		goto h
	}
	Fn9443(m, n)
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
	*(*int32)(unsafe.Add(a, _consts[30])) = g
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < Q {
		goto i
	}
	S = Fn2370(m, d, f, c)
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
	*(*int32)(unsafe.Add(a, _consts[30])) = V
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
	Fn2381(m, 1, 8782737)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	t = 0
	Fn11878(m, t, 8598123, t)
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
	Fn2384(m, j, 8782710)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	Fn9443(m, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto k
l:
	Fn2384(m, j, 9165533)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn3063(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, I, b, J, K, i, g, j, L, p, N, q, O, P, r, Q int32
	var R, k, d, S, T, U, s, V, W, t, u, h, v, w, X, Y int32
	var x, y, l, Z, e, z, aa, ab, n, A, B, f, ac, ad, ae, af int32
	var ag, C, ah, ai, D, E, F, o, G, aj, ak, al, am, an, ao, H int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b = Fn3033(m, I)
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
	r = Fn3116(m, l1, q, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if r != 0 {
		goto i
	}
	R = 20857808
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(k+d-1))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[31]))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[31]))))
	V = *(*int32)(unsafe.Add(a, _consts[32]))
	W = base.I32_rem_u_s(T*(s*s)+d, V)
	t = W << 4
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[33])))
	if u == 0 {
		goto d
	}
	h = t + 20857824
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
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[34])))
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
	af = Fn3013(m, ad, ae)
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
	X = Fn3006(m, v, k, d)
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
	ak = Fn3112(m, l0, l1, e+20, l2, aj)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto e
	}
	Fn3072(m, l0)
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
func Fn3241(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = 25334144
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
	c = 25253520
	d = -16426
	goto b
p:
	c = 25251616
	d = -322
	goto b
i:
	c = 25263664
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
func Fn3609(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, g, k, l, A, n, h, o, p, q, B, r, s, t, u, C int32
	var v, c, D, E, F, G, H, I, J, K, L, N, O, P, Q, R int32
	var S, T, U, V, W, X, Y, Z, aa, d, ab, i, e, f, ac, w int32
	var ad, j, b, ae, af, ag, ah, ai, aj, ak, al, x, am, an, y, ao int32
	var ap, aq int64
	z = m.G0
	g = z - 16
	m.G0 = g
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(k) {
		goto f
	}
	if k == 0 {
		goto d
	}
	h = l0 + 48
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if o == 6 {
		goto g
	}
	p = 1
	if o == p {
		goto d
	}
	q = Fn9547(m, h, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if q != 0 {
		j = q
		goto e
	}
	r = 9
	s = h
	t = p
	u = 5
h:
	Fn9530(m, r, t, 0, u, s)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
c:
	m.G0 = g + 16
	return
e:
	b = Fn9466(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 73014444032
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(af)
	ap = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(ag)
	ah = Fn11415(m, b, j)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if ah == -1 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if am&64 != 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	y = an - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		goto c
	}
j:
	Fn9443(m, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	goto c
d:
	c = *(*int32)(unsafe.Add(a, _consts[38]))
	D = 22738924
	E = *(*int32)(unsafe.Add(a, _consts[39]))
	if c == E {
		d = D
		goto a
	}
	F = 22738812
	G = *(*int32)(unsafe.Add(a, _consts[40]))
	if c == G {
		d = F
		goto a
	}
	H = 22738840
	I = *(*int32)(unsafe.Add(a, _consts[41]))
	if c == I {
		d = H
		goto a
	}
	J = 22738952
	K = *(*int32)(unsafe.Add(a, _consts[42]))
	if c == K {
		d = J
		goto a
	}
	L = 22738980
	N = *(*int32)(unsafe.Add(a, _consts[43]))
	if c == N {
		d = L
		goto a
	}
	O = 22738784
	P = *(*int32)(unsafe.Add(a, _consts[44]))
	if c == P {
		d = O
		goto a
	}
	Q = 22738756
	R = *(*int32)(unsafe.Add(a, _consts[45]))
	if c == R {
		d = Q
		goto a
	}
	S = 22738896
	T = *(*int32)(unsafe.Add(a, _consts[46]))
	if c == T {
		d = S
		goto a
	}
	U = 22739064
	V = *(*int32)(unsafe.Add(a, _consts[47]))
	if c == V {
		d = U
		goto a
	}
	W = 22739008
	X = *(*int32)(unsafe.Add(a, _consts[48]))
	if c == X {
		d = W
		goto a
	}
	Y = 22739036
	Z = *(*int32)(unsafe.Add(a, _consts[49]))
	if c == Z {
		d = Y
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, _consts[50]))
	if aa != c {
		i = 9357320
		goto k
	}
	d = 22738868
a:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = ab
k:
	e = Fn28022(m, i)
	a = m.M
	f = Fn9490(m, e&-8+24)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	w = f + 16
	if e != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(e+w))) = uint8(ad)
	goto c
g:
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if v != 0 {
		j = v
		goto e
	}
	goto d
f:
	l = 1
	Fn9529(m, 0, l)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		n = 0
		r = l
		s = n
		t = 0
		u = n
		goto h
	}
b:
	return
l:
	base.MemoryCopy(m, w, i, e)
	goto m
i:
	*(*int32)(unsafe.Add(a, uint32(g))) = j + 16
	Fn9538(m, 1, 8684360, g)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ak&64 != 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	x = al - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x == 0 {
		goto j
	}
	goto c
	goto c
}
func Fn3985(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, q, r, s, f, t, u, g, v, h, w, x, d, e, y int32
	var z, A, B, C, D, E, c, i, F, G, H, j, I, J, K, L int32
	var N, O, k, P, Q, R, S, T, l, U, V, W, X, Y, n, Z int32
	var aa, ab, ac, ad, o, ae, af, ag, ah, ai int32
	p = m.G0
	b = p - 80
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	s = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 72
	if r == 8 {
		goto d
	}
	f = 0
e:
	t = Fn9566(m, q, f, 8719932, b+48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if g <= 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(x)))
	e = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if e == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(B) <= 1 {
		goto h
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i == 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	I = *(*int32)(unsafe.Add(a, uint32(j)+856))
	J = *(*int32)(unsafe.Add(a, uint32(I)+52))
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, j, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 80
	return
d:
	f = l0 + 16
	goto e
a:
	return
f:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if v == 8 {
		goto k
	}
	h = 2
l:
	Fn9538(m, h, 9213396, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
k:
	h = 1
	goto l
g:
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	Fn11878(m, 0, 8916315, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
h:
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	Fn11878(m, 0, 8895217, b+16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
i:
	F = *(*int32)(unsafe.Add(a, uint32(d)+16))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	Fn11878(m, 0, 8895217, b+32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
j:
	N = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if N&1 == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(k)+856))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+68))
	R = m.T0[Q].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(l)+856))
	V = *(*int32)(unsafe.Add(a, uint32(U)+76))
	W = m.T0[V].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(n)+856))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+68))
	ab = m.T0[aa].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(o)+856))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+72))
	ag = m.T0[af].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn4099(m, W, ab, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn4276(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	w = Fn10043(m, P, 0, 128)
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
	af = Fn10043(m, ae, E, E)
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
	Fn11868(m, S, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, _consts[53]))
	C = *(*int32)(unsafe.Add(a, uint32(V)+44))
	W = *(*int32)(unsafe.Add(a, _consts[54]))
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
	aa = *(*int32)(unsafe.Add(a, _consts[55]))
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
	Fn11887(m, C)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	goto f
	goto f
}
func Fn4375(m *base.Module, l0 int32, l1 int32) {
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
	B = Fn9546(m, s, b+12, g, g)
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
	Fn9530(m, k, j, 0, h, i)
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
	K = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	L = int32(*(*uint16)(unsafe.Add(a, _consts[57])))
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
	Fn9538(m, 2, 8584486, 0)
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
	Fn9529(m, r, 2)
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
	Fn11878(m, 0, 8895041, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
l:
	x = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	p = x
	goto m
d:
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	y = c - 88
	q = 0
	S = Fn4371(m, y, l1, 8, q, q, q)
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
	U = Fn28015(m, l, 9211274)
	a = m.M
	if U != 0 {
		goto p
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto o
p:
	V = *(*int32)(unsafe.Add(a, uint32(v)))
	Fn4332(m, V, y)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn4497(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, c, b, t, u, v, w, i, x, y, z, j, A, B, C, D int32
	var f, E, g, F, d, G, H, I, k, J, K, L, l, N, O, P int32
	var n, Q, o, R, h, S, T, p, U, V, e, W, X, Y, q, Z int32
	var r, aa, ab, ac, ad, ae int32
	_, _ = y, ab
	s = m.G0
	c = s - 256
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+51)))
	if t != 1 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u != l0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if v == 0 {
		goto b
	}
	if uint32(l1) < 4 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	i = Fn27103(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn27104(m, i, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn28045(m, i)
	a = m.M
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j != 0 {
		goto j
	}
k:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+51)))
	if B != 1 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C != l0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	f = Fn27163(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	if f == 0 {
		goto c
	}
	g = f
l:
	if g == 0 {
		goto m
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)+28))
	d = F
n:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn27143(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	switch d - 3 {
	case 0:
		goto f
	case 1, 5:
		goto o
	default:
	}
g:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	h = Fn27163(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	if h != 0 {
		g = h
		goto l
	}
c:
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+51)) = uint8(T)
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 0 {
		goto d
	}
	if l1&2 == 0 {
		goto d
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	if U&1 == 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	e = Fn27171(m, V, p)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if e != 0 {
		goto p
	}
q:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+48)) = uint8(ae)
d:
	m.G0 = c + 256
	return
a:
	return
j:
	Fn27143(m, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto k
m:
	d = 7
	goto n
f:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	l = Fn27175(m, L, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 < l {
		goto h
	}
	o = l
r:
	if o < -1 {
		goto c
	}
	goto g
o:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == 4 {
		goto s
	}
	k = 0
t:
	J = Fn27166(m, I, k)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J < 0 {
		goto c
	}
	if d != 8 {
		goto g
	}
	goto f
s:
	k = 9069087
	goto t
h:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn28045(m, O)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	n = Fn27175(m, P, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if 0 < n {
		goto h
	}
	o = n
	goto r
p:
	X = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if X == 0 {
		goto i
	}
	if e == 0 {
		goto u
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+28))
	q = Y
v:
	if q != 1 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aa = Fn28022(m, r)
	a = m.M
	ab = Fn11318(m, Z, r, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
i:
	Fn27143(m, e)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto q
u:
	q = 7
	goto v
}
func Fn4510(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, i, j, p, q, r, s, t, u, v, w, k, x, y int32
	var z, A, l, B, C, D, E, F, c, G, d, e, H, I, J, g int32
	var n, f, K, L, N, O int32
	var P int64
	h = 0
	o = m.G0
	b = o - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 8676233
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(i-8)))
	p = *(*int32)(unsafe.Add(a, uint32(j)+60))
	if p == h {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+60))) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b+56))) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b+52))) = b + 100
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b + 84
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 108
	v = Fn9565(m, u, 8704568, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == -1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(t)))
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	P = int64(*(*int32)(unsafe.Add(a, uint32(b)+84)))
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	l = A & 2
	B = Fn20111(m, k, x, y, z, P, int32(uint32(l)>>1), b+76)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto e
	}
	c = Fn9463(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	H = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	if e == d {
		g = d
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if I == 0 {
		g = d
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	g = J
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	if l != 0 {
		goto f
	}
	n = 8992232
g:
	f = Fn9233(m, 22763352, c, 0, n)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if f != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 112
	return
d:
	q = *(*int32)(unsafe.Add(a, uint32(i)+16))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 16
	Fn11878(m, 0, 8895041, b)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto b
	}
a:
	return
e:
	D = Fn19995(m, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	Fn11872(m, 2, 8577646, b+16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	n = 8994880
	goto g
h:
	L = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = L
	N = int32(*(*uint16)(unsafe.Add(a, uint32(f)+64)))
	O = N | 16
	*(*uint16)(unsafe.Add(a, uint32(f)+64)) = uint16(O)
	goto b
}
func Fn4585(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, D, b, E, F, G, H, l, I, n, J, o, h, K, L, p int32
	var q, N, r, s, t, u, O, P, Q, v, w, R, i, S, x, y int32
	var T, U, j, z, f, A, g, V, W, X, c, d, e, Y, B, Z int32
	var C, aa int32
	k = 0
	D = m.G0
	b = D - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	F = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 20
	G = Fn9561(m, E, 8556841, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == -1 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	v = *(*int32)(unsafe.Add(a, uint32(Q-16)))
	if v != 0 {
		j = v
		goto d
	}
	w = 0
	Fn11878(m, w, 8916859, w)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	C = 0
	Fn11878(m, C, 8479709, C)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = 0
	if j == f {
		c = f
		goto c
	}
	if z == 0 {
		c = f
		goto c
	}
	A = j + 580
i:
	g = *(*int32)(unsafe.Add(a, uint32(A)))
	if g == 0 {
		c = f
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)+4))
	W = Fn28015(m, V, z)
	a = m.M
	if W != 0 {
		A = g
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c = X
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto g
	}
	d = Fn28022(m, c)
	a = m.M
	e = Fn9490(m, d&-8+24)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	B = e + 16
	if d != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(d+B))) = uint8(Z)
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i + 16
	S = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = S
	x = *(*int32)(unsafe.Add(a, _consts[60]))
	y = 0
	Fn8929(m, y, 8192, 8911708, y)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if x == 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(x-16)))
	j = U
	goto d
a:
	return
f:
	l = 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if I != l {
		goto l
	}
	h = l0 + 48
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if K == 6 {
		goto m
	}
	p = 1
	q = Fn9547(m, h, p)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if q != 0 {
		i = q
		goto e
	}
	r = h
	s = 9
	t = p
	u = 4
n:
	Fn9530(m, s, t, 0, u, r)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
l:
	n = 1
	Fn9529(m, n, n)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	o = 0
	r = o
	s = l
	t = k
	u = o
	goto n
m:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	i = L
	goto e
j:
	base.MemoryCopy(m, B, c, d)
	goto k
}
func Fn4606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var A, e, o, B, p, C, g, b, h, D, E, q, F, r, G, i int32
	var j, k, H, s, I, l, J, K, L, n, t, u, c, N, O, P int32
	var v, Q, R, S, f, T, w, U, x, V, W, X, y, z, d int32
	A = m.G0
	e = A - 16
	m.G0 = e
	if 0 <= l2 {
		goto d
	}
	if l3 != 0 {
		goto d
	}
	o = 0
	Fn9538(m, 2, 9212670, o)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = o
b:
	m.G0 = e + 16
	return d
d:
	if l4&3 == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(g-12)))
	if b == 0 {
		goto g
	}
	if l3 == 0 {
		goto h
	}
	i = 0
	j = g - 8
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k < i {
		d = i
		goto b
	}
	if b == 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	s = H
j:
	if s <= k {
		d = i
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = I + 1
	l = k
k:
	J = Fn11261(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = J
	if b == 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = L
m:
	if n <= 0 {
		d = 1
		goto b
	}
	t = l4 & 1
	u = l4 & 2
	c = 0
n:
	N = Fn27190(m, b, l, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto o
	}
	f = Fn27188(m, b, l, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	w = Fn28022(m, f)
	a = m.M
	if u != 0 {
		goto p
	}
e:
	if t == 0 {
		goto c
	}
	x = Fn27181(m, b, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn28022(m, x)
	a = m.M
	Fn9583(m, l0, x, W, f, w)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
c:
	y = 1
	z = c + y
	if n != z {
		c = z
		goto n
	}
	d = y
	goto b
a:
	return 0
f:
	p = 0
	Fn9538(m, 3, 9090969, p)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = p
	goto b
g:
	h = 0
	Fn11878(m, h, 8916769, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = h
	goto b
h:
	if b == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	q = E
r:
	if q <= l2 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(g-8))) = l2
	l = l2
	goto k
q:
	q = 0
	goto r
s:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(e))) = l2
	r = 0
	Fn8929(m, r, 2, 8954785, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = r
	goto b
i:
	s = 0
	goto j
l:
	n = 0
	goto m
o:
	if u != 0 {
		goto t
	}
u:
	if t == 0 {
		goto c
	}
	v = Fn27181(m, b, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn28022(m, v)
	a = m.M
	Fn9578(m, l0, v, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
t:
	Fn9586(m, l0, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto u
p:
	Fn9590(m, l0, c, f, w)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn4706(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, p, b, q, r, s, t, u, v, w, e, h, x, y, c, z int32
	var i, A, B, C, j, k, D, f, E, d, F, G, H, l, I, J int32
	var K, L, n, o, N, O, P int32
	g = 0
	p = m.G0
	b = p - 48
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+35)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	q = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	if q != 1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[63]))
	s = *(*int32)(unsafe.Add(a, _consts[64]))
	if r|s&8 == 0 {
		goto f
	}
g:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 35
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	v = Fn9561(m, u, 9289028, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+44))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+35)))
	if h == 0 {
		goto h
	}
i:
	c = Fn4704(m, e, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, _consts[10]))
	if j != 0 {
		f = j
		goto d
	}
	k = Fn9271(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = k
	f = k
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d = Fn9269(m, c+16, E, 8, 0, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if G&64 != 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	l = H - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto e
	}
	Fn9443(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
e:
	if d == 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	K = int32(*(*uint16)(unsafe.Add(a, uint32(d)+64)))
	L = K | 16
	*(*uint16)(unsafe.Add(a, uint32(d)+64)) = uint16(L)
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if n == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = N + 1
c:
	m.G0 = b + 48
	return
b:
	O = *(*int32)(unsafe.Add(a, _consts[62]))
	m.T0[O].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto c
f:
	t = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if t&8 != 0 {
		goto b
	}
	goto g
a:
	return
h:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if x == 47 {
		goto b
	}
	y = Fn28030(m, e+16, 9215678)
	a = m.M
	if y != 0 {
		goto b
	}
	goto i
j:
	A = *(*int32)(unsafe.Add(a, _consts[11]))
	B = Fn11511(m, i, 8435396, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = B
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
}
func Fn4765(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, b, r, s, t, h, u, v, d, e, w, i, x, y, z int32
	var A, B, j, C, D, f, E, F, G, k, H, l, n, o, I, J int32
	var K, L, N, O, P, p, Q, R, S, T, U, V, q, W, X, Y int32
	var Z, aa, ab int32
	_, _, _, _, _, _ = x, C, O, R, W, aa
	g = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c + -4
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c + -12
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c + -16
	s = Fn9565(m, r, 9288467, c+-32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(a, uint32(h)+20))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = h - v
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto e
	}
	z = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if z != 1 {
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+228)))
	if A&128 != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[68]))
	j = 0
	C = Fn10008(m, B, j, 8402172, j)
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
e:
	w = *(*int32)(unsafe.Add(a, _consts[66]))
	i = 0
	x = Fn10008(m, w, i, 8490653, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
c:
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if 18 < uint32(f) {
		goto d
	}
	if int32(1)<<(uint(f)%32)&458782 == 0 {
		goto d
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e)+229)))
	if E&1 != 0 {
		goto f
	}
	l = e
	n = f
g:
	*(*int32)(unsafe.Add(a, uint32(l)+188)) = n
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(o)+228)))
	J = I | 2
	*(*uint16)(unsafe.Add(a, uint32(o)+228)) = uint16(J)
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, _consts[69])) = K
	L = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, _consts[70])) = L
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	O = Fn4823(m, N, c+-8)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	Q = *(*int32)(unsafe.Add(a, _consts[71]))
	R = Fn10008(m, Q, 0, 8580673, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn9443(m, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
h:
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int32)(unsafe.Add(a, _consts[71]))
	aa = Fn10008(m, Z, 0, 8787984, c+-48)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
d:
	V = *(*int32)(unsafe.Add(a, _consts[68]))
	q = 0
	W = Fn10008(m, V, q, 8932242, q)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
f:
	F = Fn4885(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if F == -1 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	l = k
	n = H
	goto g
}
func Fn4804(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var I, b, J, K, p, L, N, c, e, O, q, P, Q, R, S, T int32
	var U, r, V, W, X, Y, s, Z, aa, t, ab, ac, u, h, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, v, an, d, w, ao, ap, i, j int32
	var aq, x, k, y, f, g, ar, z, as, at, A, l, B, n, o, C int32
	var D, au, E, av, F, aw, ax, G, ay, az, aA, aB, aC, aD, H, aE int32
	var aF, aG, aH, aI int32
	_, _, _, _, _, _, _ = P, V, Z, ak, ao, aC, aF
	I = m.G0
	b = I - 32
	m.G0 = b
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if J != 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = *(*int32)(unsafe.Add(a, uint32(p)+20))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	c = p - N
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == 0 {
		goto h
	}
	R = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if R != 1 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+88))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+228)))
	if T&128 != 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, _consts[66]))
	r = 0
	V = Fn10008(m, U, r, 8401626, r)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
g:
	Fn9528(m)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		goto b
	}
a:
	return
h:
	O = *(*int32)(unsafe.Add(a, _consts[66]))
	q = 0
	P = Fn10008(m, O, q, 8491104, q)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
d:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(e)+106)))
	if X&32 != 0 {
		goto i
	}
	t = e + 24
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if ab != 0 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(t)+16))
	u = base.B2i32(ac != 0)
k:
	if u != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
i:
	Y = *(*int32)(unsafe.Add(a, _consts[66]))
	s = 0
	Z = Fn10008(m, Y, s, 8996340, s)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
j:
	u = 1
	goto k
l:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(h)+107)))
	if ad&1 != 0 {
		goto m
	}
	D = h
n:
	Fn4817(m, D+24)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(E)+106)))
	F = 2
	aw = av | F
	*(*uint16)(unsafe.Add(a, uint32(E)+106)) = uint16(aw)
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(ax)+88))
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(G)+228)))
	az = ay | F
	*(*uint16)(unsafe.Add(a, uint32(G)+228)) = uint16(az)
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+88))
	aC = Fn4823(m, aB, b+28)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if H != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
m:
	ae = *(*int32)(unsafe.Add(a, uint32(h)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
	af = Fn4885(m, b+28)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == -1 {
		goto p
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+28))
	v = am + 36
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	d = *(*int32)(unsafe.Add(a, uint32(an)+48))
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if w == 0 {
		goto q
	}
	i = w
r:
	j = *(*int32)(unsafe.Add(a, uint32(v)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = *(*int32)(unsafe.Add(a, uint32(j+(aq|i)<<2)))
	if x == -1 {
		goto s
	}
	k = x + j
	y = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if y == d {
		n = k
		goto e
	}
	f = k
	g = y
t:
	ar = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if ar != i {
		goto c
	}
	if g == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	as = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if z != as {
		goto c
	}
	at = Fn28009(m, g+16, d+16, z)
	a = m.M
	if at == 0 {
		n = f
		goto e
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if A == -1 {
		goto u
	}
	l = A + j
	B = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if B != d {
		f = l
		g = B
		goto t
	}
	n = l
e:
	o = n
f:
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	D = C
	goto n
p:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ai
	aj = *(*int32)(unsafe.Add(a, _consts[71]))
	ak = Fn10008(m, aj, 0, 8787984, b+16)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
q:
	ao = Fn11774(m, d)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = ap
	goto r
s:
	o = 0
	goto f
u:
	o = 0
	goto f
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	aE = *(*int32)(unsafe.Add(a, _consts[71]))
	aF = Fn10008(m, aE, 0, 8580673, b)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn9443(m, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4893(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, c, w, x, d, y, k, z, l, A, n, B, o, p, q, C int32
	var r, D, E, F, G, H, I, s, t, g, f, J, K, e, L, N int32
	var u, O, b, h, P, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, i, ac, ad, j int32
	_, _, _ = G, W, ac
	v = m.G0
	c = v - 16
	m.G0 = c
	w = Fn4887(m, l0, l2, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		j = -1
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	if d == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k&64 != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	l = z - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto c
	}
	if k&128 != 0 {
		goto f
	}
	Fn9443(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+92)) = 0
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+106)))
	B = n << 25 >> 31 & 48
	*(*uint8)(unsafe.Add(a, uint32(l1)+96)) = uint8(B)
	o = n
g:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = p
	q = 2
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = q
	C = o | q
	*(*uint16)(unsafe.Add(a, uint32(l1)+106)) = uint16(C)
	r = Fn9188(m, p)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = r
	if r == 0 {
		goto h
	}
	G = Fn4878(m, l0, 0, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if I == 0 {
		b = l0
		goto b
	}
	s = l0
	t = l0
i:
	g = 0
	f = Fn4875(m, s)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if f == 0 {
		b = g
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)+92))
	if K == 0 {
		goto j
	}
	e = Fn4875(m, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if e == 0 {
		b = g
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if N == 0 {
		goto k
	}
	u = Fn4875(m, t)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if u != e {
		s = e
		t = u
		goto i
	}
	b = g
b:
	if b != 0 {
		goto l
	}
	h = l0
m:
	P = Fn4876(m, h, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	T = Fn9258(m, P, R, S, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		j = 0
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	W = Fn9235(m, V, 3)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	i = 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab + i
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z + i
	ac = Fn11852(m, l2, 4096, 9280827, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
n:
	j = -1
d:
	m.G0 = c + 16
	return j
a:
	return 0
e:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+106)))
	o = y
	goto g
f:
	Fn28045(m, d)
	a = m.M
	goto c
h:
	E = Fn9499(m, 8832312)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = E
	goto n
j:
	b = f
	goto b
k:
	b = e
	goto b
l:
	h = b
	goto m
}
func Fn5005(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, y, e, k, z, l, A, B, h, C, D, n, o, E, p, q int32
	var r, s, F, c, b, G, H, d, I, f, J, t, K, L, g, N int32
	var u, O, P, v, Q, w, R int32
	var S, i, x int64
	j = 0
	y = m.G0
	e = y - 16
	m.G0 = e
	k = 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != k {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C == 6 {
		goto f
	}
	n = 1
	o = Fn9547(m, h, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if o != 0 {
		c = o
		goto c
	}
	p = h
	q = 9
	r = n
	s = 4
g:
	Fn9530(m, q, r, 0, s, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	return
c:
	b = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(b) <= 1 {
		goto h
	}
	d = Fn9490(m, b&-8+24)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	f = d + 16
	if b != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(b+f))) = uint8(J)
	S = *(*int64)(unsafe.Add(a, uint32(B-16)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = S
	t = e + 8
	if b < 2 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+4))
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	g = b - 1
	i = base.I64_extend_i32_u(b) - 1
k:
	N = *(*int32)(unsafe.Add(a, uint32(L)+8))
	u = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, K, 0, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, _consts[72]))
	if P != 0 {
		goto d
	}
	if base.I64_extend_i32_s(u) != i {
		goto l
	}
m:
	x = i - 1
	if x != 0 {
		g = g - 1
		i = x
		goto k
	}
d:
	goto b
e:
	l = 1
	Fn9529(m, l, l)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		p = j
		q = k
		r = j
		s = 0
		goto g
	}
a:
	return
f:
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	c = D
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if G&64 == 0 {
		H = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto b
i:
	base.MemoryCopy(m, f, c+16, b)
	goto j
l:
	v = g + f
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	w = u + f
	R = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(R)
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(Q)
	goto m
}
func Fn5400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	q = Fn9547(m, i, p)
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
	Fn9530(m, n, l, 0, j, k)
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
	c = Fn5361(m, t)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if c == 0 {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Fn5445(m, b, R+3, 9084113, 7)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn5486(m, b, r, l1, l4)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn5446(m, b, 9052334, 6)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Fn5481(m, b, V)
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
	Fn9529(m, o, o)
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
	Fn8929(m, u, 2, 8889047, u)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = -1
	goto b
j:
	v = 0
	Fn8929(m, v, 2, 8838109, v)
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
	Fn5481(m, b, A)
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
	Fn5484(m, b, f)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5422(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	r = Fn9547(m, g, q)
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
	u = Fn9547(m, h, t)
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
	S = Fn9553(m, i, b+12, w)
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
	Fn9530(m, k, n, 0, o, l)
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
	Fn5445(m, b+16, D, l2, l3)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn5486(m, b+16, s, l1, l7)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn5484(m, b+16, v)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5481(m, b+16, Z)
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
	Fn9529(m, 3, f)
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
	C = Fn9547(m, j, B)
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
	Fn5484(m, b+16, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn5432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, c, k, g, l, n, o, p, q, r, s, h, f, d, e, t int32
	var i, u, v, w, x, y, z, A, B, C, D, E, F, b int32
	var G float64
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	g = 2
	l = Fn9565(m, k, 8720096, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if l == -1 {
		b = g
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch o - 1 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	case 6:
		goto j
	case 7:
		goto k
	case 8:
		goto l
	case 9:
		goto m
	case 10:
		goto n
	case 11:
		goto o
	case 12:
		goto p
	case 13:
		goto q
	case 14:
		goto r
	default:
		b = g
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = b
	m.G0 = c + 16
	return
c:
	return
a:
	b = 4
	goto b
q:
	E = *(*int32)(unsafe.Add(a, uint32(l2)+56))
	F = base.I32_div_u_s(E, int32(1000))
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	goto a
p:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	D = base.I32_div_u_s(C, int32(1000))
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	goto a
o:
	B = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	goto a
n:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	goto a
h:
	z = int32(*(*int16)(unsafe.Add(a, uint32(l3)+10)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	goto a
m:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+158)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	goto a
k:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+157)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	goto a
g:
	w = *(*int32)(unsafe.Add(a, uint32(l2)+152))
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	goto a
i:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+159)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	goto a
f:
	G = *(*float64)(unsafe.Add(a, uint32(l2)+32))
	*(*float64)(unsafe.Add(a, uint32(l1))) = G
	b = 5
	goto b
e:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+108))
	if f == 0 {
		goto s
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)+12))
	e = Fn9490(m, d&-8+24)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	i = e + 16
	if d != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(i+d))) = uint8(u)
	b = 262
	goto b
r:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+92)))
	if s != 0 {
		goto v
	}
	h = 2
w:
	b = h
	goto b
l:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+100))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	goto a
j:
	q = *(*int32)(unsafe.Add(a, uint32(l2)+96))
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	goto a
d:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	goto a
v:
	h = 3
	goto w
s:
	b = 1
	goto b
t:
	base.MemoryCopy(m, i, f+16, d)
	goto u
}
func Fn6034(m *base.Module, l0 int32, l1 int32) {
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
	v = Fn9565(m, u, 8745616, b)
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
	d = Fn9474(m)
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
	Fn10039(m, i, N, O, b+8, j, j, G, j)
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
	n = *(*int32)(unsafe.Add(a, _consts[72]))
	if n != 0 {
		goto i
	}
j:
	o = 0
	Fn11878(m, o, 8491231, o)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto c
i:
	x = *(*int32)(unsafe.Add(a, uint32(n)+16))
	y = *(*int32)(unsafe.Add(a, _consts[73]))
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
	Fn9486(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6070(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, u, v, w, e, o, x, y, p, z, h, A, B, C, D int32
	var E, F, G, H, c, i, I, f, j, J, g, K, k, l, L, n int32
	var d, N, q, O, r, P, Q, R, s, S, T int32
	_ = S
	t = m.G0
	b = t - 16
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(w-16)))
	if e == 0 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if A == 1 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(h)+68))
	c = H
j:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c+24))))
	if base.B2i32(2 <= uint32(i-63))&base.B2i32(i != 164) == 0 {
		goto k
	}
f:
	c = c + 28
	goto j
a:
	m.G0 = b + 16
	return
g:
	Fn9528(m)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		goto a
	}
b:
	return
h:
	o = *(*int32)(unsafe.Add(a, _consts[72]))
	if o != 0 {
		goto l
	}
m:
	p = 0
	Fn11878(m, p, 8491231, p)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto a
l:
	x = *(*int32)(unsafe.Add(a, uint32(o)+16))
	y = *(*int32)(unsafe.Add(a, _consts[73]))
	if x == y {
		goto a
	}
	goto m
c:
	R = *(*int32)(unsafe.Add(a, _consts[73]))
	s = 0
	S = Fn10008(m, R, s, 8781752, s)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	goto a
e:
	if k&255 != 11 {
		d = 2
		goto d
	}
	l = 3
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(L)+8)))
	if n == 2 {
		d = l
		goto d
	}
	if n == 65 {
		d = l
		goto d
	}
	if n == 517 {
		d = l
		goto d
	}
	d = 2
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if N == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	r = O - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11804(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	goto a
i:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h)+7)))
	if B&4 != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = Fn9666(m, b, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D == -1 {
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	k = F
	goto e
n:
	if i != 64 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if f == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if g&65280 == 0 {
		k = g
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = K + 1
	k = g
	goto e
k:
	I = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if I == G+1 {
		goto n
	}
	goto f
	goto f
}
func Fn6186(m *base.Module, l0 int32, l1 int32) {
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
	C = Fn9547(m, e, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if C != 0 {
		k = C
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[74]))
	if D == 0 {
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(D)+4))
	Fn9530(m, 5, 1, ad+16, 0, e)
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
	Fn9529(m, s, s)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = 0
	Fn9530(m, 1, g, g, g, g)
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
	I = Fn10044(m, k)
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
	ah = *(*int32)(unsafe.Add(a, _consts[73]))
	ai = Fn10008(m, ah, 0, 8440758, d)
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
	Fn11878(m, H, 8491163, H)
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
	c = *(*int32)(unsafe.Add(a, _consts[74]))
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
	Fn9530(m, 9, 1, 0, 34, e)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
n:
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = al
	am = *(*int32)(unsafe.Add(a, _consts[73]))
	an = Fn10008(m, am, 0, 8876029, d+16)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
o:
	J = *(*int32)(unsafe.Add(a, _consts[72]))
	if J != 0 {
		goto x
	}
y:
	K = 0
	Fn11878(m, K, 8491231, K)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
x:
	aq = *(*int32)(unsafe.Add(a, uint32(J)+16))
	ar = *(*int32)(unsafe.Add(a, _consts[73]))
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
func Fn6298(m *base.Module, l0 int32) {
	a := m.M
	var i, b, r, e, s, f, t, u, j, v, w, x, y, d, k, z int32
	var l, A, B, C, D, g, E, F, n, G, H, h, I, J, o, K int32
	var L, c, p, N, q, O, P, Q, R, S int32
	i = l0 - 16
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if b == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	switch r - 1 {
	case 0:
		goto i
	default:
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 7:
		goto m
	}
b:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	Fn11805(m, l0-32)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn11604(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return
m:
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if p&64 != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	q = N - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto c
	}
	if p&128 != 0 {
		goto n
	}
	Fn9443(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn9443(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
l:
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if I&64 != 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	o = J - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	if o != 0 {
		goto e
	}
	Fn9443(m, h)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
e:
	Fn9443(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
i:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if D&4 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if E&64 != 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	n = F - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	if n != 0 {
		goto f
	}
	Fn9443(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
f:
	Fn11577(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
k:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if y&1 == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k&64 != 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	l = z - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto d
	}
	if k&128 != 0 {
		goto o
	}
	Fn9443(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	Fn9443(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
j:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e == 0 {
		goto g
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if s&4 == 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if t&64 != 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	j = u - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	if j != 0 {
		goto h
	}
	Fn9443(m, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
h:
	Fn11577(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
g:
	Fn9443(m, b)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto b
	}
a:
	return
o:
	Fn28045(m, d)
	a = m.M
	Fn9443(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
n:
	Fn28045(m, c)
	a = m.M
	goto c
}
func Fn6388(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, b, t, e, f, d, u, c, N, v, k, g, h, w, i, l int32
	var x, y, O, z, P, A, n, B, C, o, D, E, Q, F, R, p int32
	var q, G, S, T, H, U, I, V, r, W, s, J, X, Y, K, Z int32
	var aa, j int32
	_ = V
	L = m.G0
	b = L - 4096
	m.G0 = b
	t = -1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(e) <= uint32(d) {
		j = t
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if uint32(c+(e+d<<1)-4086) < 4294963199 {
		j = t
		goto a
	}
	if c != 0 {
		goto d
	}
e:
	N = 47
	*(*uint8)(unsafe.Add(a, uint32(c+b))) = uint8(N)
	v = c + 1
	k = l1 + 16
	if d <= 0 {
		p = c
		q = v
		goto c
	}
	if d == 1 {
		goto f
	}
	g = c
	h = k
	w = d & 2147483646
g:
	i = g + b
	l = 2
	x = 47
	*(*uint8)(unsafe.Add(a, uint32(i+l))) = uint8(x)
	y = 1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(i+y))) = uint8(O)
	z = 4
	*(*uint8)(unsafe.Add(a, uint32(i+z))) = uint8(x)
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h+y))))
	*(*uint8)(unsafe.Add(a, uint32(i+3))) = uint8(P)
	A = h + l
	n = g + z
	B = w - l
	if B != 0 {
		g = n
		h = A
		w = B
		goto g
	}
	C = g + 5
	if d&1 == 0 {
		p = n
		q = C
		goto c
	}
	o = n
	D = A
	E = C
h:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*uint8)(unsafe.Add(a, uint32(E+b))) = uint8(Q)
	F = o + 2
	R = 47
	*(*uint8)(unsafe.Add(a, uint32(b+F))) = uint8(R)
	p = F
	q = o + 3
c:
	G = q + b
	S = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	*(*uint8)(unsafe.Add(a, uint32(G)+4)) = uint8(S)
	T = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(G))) = T
	H = p + b + 6
	if e != 0 {
		goto i
	}
j:
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(H+e))) = uint8(U)
	I = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if I == -1 {
		goto b
	}
	V = Fn12030(m, I)
	a = m.M
	r = -1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = r
	W = m.G0
	s = W - 16
	m.G0 = s
	J = Fn27799(m, b, s+12, 25711556, 25711560, 1)
	a = m.M
	if J == r {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, _consts[77]))
	Y = Fn27795(m, J, X)
	a = m.M
	K = Y
l:
	m.G0 = s + 16
	if K != -1 {
		goto b
	}
	Z = Fn12075(m, b, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto m
	}
	if Z != 0 {
		goto b
	}
	j = -1
a:
	m.G0 = b + 4096
	return j
d:
	base.MemoryCopy(m, b, u+16, c)
	goto e
f:
	o = c
	D = k
	E = v
	goto h
i:
	base.MemoryCopy(m, H, k, e)
	goto j
b:
	j = 0
	goto a
k:
	*(*int32)(unsafe.Add(a, _consts[18])) = 44
	K = r
	goto l
m:
	return 0
}
func Fn6392(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, b, q, r, e, d, s, c, K, t, i, f, g, u, h, j int32
	var v, w, L, x, N, y, k, z, A, B, l, C, D, O, E, P int32
	var n, o, F, Q, R, G, H, S, T, I, p int32
	J = m.G0
	b = J - 4240
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryFill(m, b, int32(0), int32(144))
	r = -1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(e) <= uint32(d) {
		p = r
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if uint32(c+(e+d<<1)-4086) < 4294963199 {
		p = r
		goto a
	}
	if c != 0 {
		goto c
	}
d:
	K = 47
	*(*uint8)(unsafe.Add(a, uint32(b+144+c))) = uint8(K)
	t = c + 1
	i = l1 + 16
	if d <= 0 {
		n = c
		o = t
		goto b
	}
	if d == 1 {
		goto e
	}
	f = i
	g = c
	u = d & 2147483646
f:
	h = b + 144 + g
	j = 2
	v = 47
	*(*uint8)(unsafe.Add(a, uint32(h+j))) = uint8(v)
	w = 1
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(h+w))) = uint8(L)
	x = 4
	*(*uint8)(unsafe.Add(a, uint32(h+x))) = uint8(v)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f+w))))
	*(*uint8)(unsafe.Add(a, uint32(h+3))) = uint8(N)
	y = f + j
	k = g + x
	z = u - j
	if z != 0 {
		f = y
		g = k
		u = z
		goto f
	}
	A = g + 5
	if d&1 == 0 {
		n = k
		o = A
		goto b
	}
	B = y
	l = k
	C = A
g:
	D = b + 144
	O = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint8)(unsafe.Add(a, uint32(D+C))) = uint8(O)
	E = l + 2
	P = 47
	*(*uint8)(unsafe.Add(a, uint32(E+D))) = uint8(P)
	n = E
	o = l + 3
b:
	F = b + 144 + o
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	*(*uint8)(unsafe.Add(a, uint32(F)+4)) = uint8(Q)
	R = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(F))) = R
	G = n + b + 150
	if e != 0 {
		goto h
	}
i:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(G+e))) = uint8(H)
	S = Fn12073(m, b+144, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto j
	}
	if S != 0 {
		goto k
	}
	I = H
l:
	p = I
a:
	m.G0 = b + 4240
	return p
c:
	base.MemoryCopy(m, b+144, s+16, c)
	goto d
e:
	B = i
	l = c
	C = t
	goto g
h:
	base.MemoryCopy(m, G, i, e)
	goto i
j:
	return 0
k:
	I = -1
	goto l
}
func Fn6440(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aw, b, ax, ay, az, aA, aB, h, aC, aD, aE, F, aF, G, H, k int32
	var aG, I, l, aH, t, J, u, aI, aJ, K, aK, f, L, aL, aM, v int32
	var w, aN, N, x, O, n, o, aO, P, aP, aQ, Q, y, R, z, A int32
	var S, aR, aS, B, aT, T, aU, aV, e, aW, aX, g, aY, U, C, aZ int32
	var V, p, D, a0, W, a1, a2, X, q, Y, a3, i, j, Z, a4, E int32
	var aa, ab, a5, ac, a6, ad, ae, af, r, ag, s, ah, ai, aj, ak, al int32
	var am, c, d, an, ao, ap, aq, ar, as, at, au, a7, a8, a9, ba, av int32
	var bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl int64
	_ = aL
	aw = m.G0
	b = aw - 16
	m.G0 = b
	ax = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	az = Fn9565(m, ay, 9291314, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == -1 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = Fn396(m, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if h == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if aE == 0 {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)+4))
	switch G - 9 {
	case 0, 4:
		goto m
	default:
		t = h
		J = G
	}
n:
	if J != 1 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if u == 0 {
		goto o
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aJ == 2 {
		goto p
	}
q:
	B = 0
f:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(T)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+16))
	g = Fn9490(m, (aW-int32(uint32(aX^-1)>>30)&1)<<4+120)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	U = 72
	base.MemoryFill(m, g, int32(0), U)
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = B
	C = g + U
	Fn11602(m, C, e)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	V = 0
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = V
	p = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if p == V {
		goto c
	}
	D = g + 104
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	if a0&2 == 0 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+176))
	if W == 0 {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[55]))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+W)))
	X = a2
r:
	q = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = q + p<<4
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if a3 != 1 {
		goto s
	}
	af = p & 3
	if af != 0 {
		goto t
	}
	al = D
	am = q
u:
	if uint32((p-1)&268435455) < 3 {
		goto c
	}
	c = al
	d = am
v:
	be = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = bf
	an = 24
	bg = *(*int64)(unsafe.Add(a, uint32(d+an)))
	*(*int64)(unsafe.Add(a, uint32(c+an))) = bg
	ao = 16
	bh = *(*int64)(unsafe.Add(a, uint32(d+ao)))
	*(*int64)(unsafe.Add(a, uint32(c+ao))) = bh
	ap = 40
	bi = *(*int64)(unsafe.Add(a, uint32(d+ap)))
	*(*int64)(unsafe.Add(a, uint32(c+ap))) = bi
	aq = 32
	bj = *(*int64)(unsafe.Add(a, uint32(d+aq)))
	*(*int64)(unsafe.Add(a, uint32(c+aq))) = bj
	ar = 48
	bk = *(*int64)(unsafe.Add(a, uint32(d+ar)))
	*(*int64)(unsafe.Add(a, uint32(c+ar))) = bk
	as = 56
	bl = *(*int64)(unsafe.Add(a, uint32(d+as)))
	*(*int64)(unsafe.Add(a, uint32(c+as))) = bl
	at = -64
	au = d - at
	if au != Y {
		c = c - at
		d = au
		goto v
	}
c:
	a7 = *(*int32)(unsafe.Add(a, uint32(T-aV)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(t)+32))
	Fn399(m, g, a8)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Fn397(m, g, t, 0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
b:
	m.G0 = b + 16
	return
a:
	return
k:
	Fn9537(m, 1, 8852459, 0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
l:
	F = 0
	Fn8929(m, F, 2, 8465425, F)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
e:
	av = 0
	Fn8929(m, av, 2, 8447969, av)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
m:
	if h == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if H == 0 {
		goto h
	}
	k = H
w:
	aG = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aG == 1 {
		goto x
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if I != 0 {
		k = I
		goto w
	}
h:
	l = 0
y:
	if l == 0 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	t = l
	J = aH
	goto n
x:
	l = k
	goto y
o:
	aI = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aI
	B = 0
	goto f
p:
	K = u + 44
	aK = *(*int32)(unsafe.Add(a, _consts[79]))
	f = *(*int32)(unsafe.Add(a, uint32(aK)+304))
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if L == 0 {
		goto z
	}
	v = L
A:
	w = *(*int32)(unsafe.Add(a, uint32(K)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = *(*int32)(unsafe.Add(a, uint32(w+(aN|v)<<2)))
	if N == -1 {
		goto B
	}
	x = N + w
	O = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if O == f {
		z = x
		goto i
	}
	n = x
	o = O
C:
	aO = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aO != v {
		goto d
	}
	if o == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if P != aP {
		goto d
	}
	aQ = Fn28009(m, o+16, f+16, P)
	a = m.M
	if aQ == 0 {
		z = n
		goto i
	}
d:
	Q = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if Q == -1 {
		goto D
	}
	y = Q + w
	R = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if R != f {
		n = y
		o = R
		goto C
	}
	z = y
i:
	A = z
j:
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	aR = *(*int32)(unsafe.Add(a, uint32(S)+12))
	aS = *(*int32)(unsafe.Add(a, _consts[78]))
	if aR != aS {
		B = S
		goto f
	}
	goto q
z:
	aL = Fn11774(m, f)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	v = aM
	goto A
B:
	A = 0
	goto j
D:
	A = 0
	goto j
g:
	X = e + 32
	goto r
s:
	i = D
	j = q
E:
	Z = 4
	a4 = *(*int32)(unsafe.Add(a, uint32(j+Z)))
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	aa = 8
	ab = *(*int32)(unsafe.Add(a, uint32(j+aa)))
	*(*int32)(unsafe.Add(a, uint32(i+aa))) = ab
	*(*int32)(unsafe.Add(a, uint32(i+Z))) = a4
	*(*int32)(unsafe.Add(a, uint32(i))) = E
	if ab&65280 != 0 {
		goto F
	}
G:
	ac = 12
	a6 = *(*int32)(unsafe.Add(a, uint32(j+ac)))
	*(*int32)(unsafe.Add(a, uint32(i+ac))) = a6
	ad = 16
	ae = j + ad
	if ae != Y {
		i = i + ad
		j = ae
		goto E
	}
	goto c
F:
	a5 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = a5 + 1
	goto G
t:
	r = D
	ag = af
	s = q
H:
	bc = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(r))) = bd
	ah = 16
	ai = r + ah
	aj = s + ah
	ak = ag - 1
	if ak != 0 {
		r = ai
		ag = ak
		s = aj
		goto H
	}
	al = ai
	am = aj
	goto u
}
func Fn6615(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, d, y, l, z, A, B, b, C, n, e, o, g, D, E, F int32
	var G, h, p, H, q, r, I, J, s, j, t, f, K, u, L, v int32
	var N, w, O, c int32
	var k, i int64
	x = m.G0
	d = x - 16
	m.G0 = d
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if y == -1 {
		goto e
	}
	A = Fn6618(m, l1, d+8, d+12)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == -1 {
		goto f
	}
	b = Fn9474(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 545460846592
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	n = 16
	e = b + n
	o = l0 + n
	k = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+12)))
	i = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch l2 - 1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	Fn27549(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = d + 16
	return c
e:
	l = 0
	Fn11882(m, 8751163, l)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		c = l
		goto b
	}
a:
	return 0
f:
	c = 0
	goto b
c:
	if t != 0 {
		goto i
	}
	w = Fn28022(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(w+e))) = uint8(O)
	c = b
	goto b
g:
	G = m.G0
	h = G - 16
	m.G0 = h
	p = 0
	base.MemoryFill(m, e, p, int32(128))
	if base.B2i32(uint32(g) < 2147483649)&base.B2i32(uint64(i|k) <= 4294967295) == p {
		goto j
	}
	if base.B2i32(8191 < uint32(g))&base.B2i32(3 <= uint64(i)) == 0 {
		goto k
	}
	Fn27541(m, h, 16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	q = 0
	r = 1
	I = Fn27472(m, base.I32_wrap_i64(i), int32(uint32(g)>>10), r, o, base.I32_wrap_i64(k), h, 16, q, 32, e, 128, r)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto l
	}
	s = q
m:
	j = s
d:
	m.G0 = h + 16
	t = j
	goto c
h:
	D = Fn27475(m, e, o, k, i, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	t = D
	goto c
j:
	*(*int32)(unsafe.Add(a, _consts[18])) = 22
	j = -1
	goto d
k:
	*(*int32)(unsafe.Add(a, _consts[18])) = 28
	j = -1
	goto d
l:
	s = -1
	goto m
i:
	f = 0
	Fn11882(m, 8878147, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if u&64 != 0 {
		c = f
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	v = L - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v != 0 {
		c = f
		goto b
	}
	if u&128 != 0 {
		goto n
	}
	Fn9443(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	c = f
	goto b
n:
	Fn28045(m, b)
	a = m.M
	c = f
	goto b
}
func Fn6845(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var X, c, q, Y, Z, aa, d, e, ab, ac, ad, z, ae, A, af, B int32
	var C, n, ag, ah, D, r, f, g, s, E, ai, aj, ak, F, al, G int32
	var am, H, I, o, an, ao, J, t, h, i, u, K, ap, aq, ar, L int32
	var as, N, at, O, P, p, au, av, Q, v, j, aw, ax, ay, az, aA int32
	var aB, aC, w, R, S, aD, aE, k, T, U, aF, l, b, aG, x, aH int32
	var y, V, aI, aJ, W, aK, aL int32
	_ = aA
	X = m.G0
	c = X - 16
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	Z = Fn9565(m, Y, 8745616, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if Z == -1 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = 0
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ab&4 != 0 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = *(*int32)(unsafe.Add(a, uint32(A+(af|e)<<2)))
	if B == -1 {
		r = e
		goto c
	}
	C = B
n:
	n = C + A
	ag = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ag != e {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if ah != 0 {
		goto g
	}
	f = n
h:
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = 1
	E = 0
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ai&4 != 0 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)+16))
	am = *(*int32)(unsafe.Add(a, uint32(g)+12))
	H = *(*int32)(unsafe.Add(a, uint32(G+(am|s)<<2)))
	if H == -1 {
		t = E
		goto d
	}
	I = H
p:
	o = I + G
	an = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if an != s {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if ao != 0 {
		goto i
	}
	h = o
j:
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = 2
	K = 0
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if ap&4 != 0 {
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)+16))
	at = *(*int32)(unsafe.Add(a, uint32(i)+12))
	O = *(*int32)(unsafe.Add(a, uint32(N+(at|u)<<2)))
	if O == -1 {
		v = K
		goto e
	}
	P = O
r:
	p = P + N
	au = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if au != u {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if av != 0 {
		goto k
	}
	j = p
l:
	if f == 0 {
		goto a
	}
	if h == 0 {
		goto a
	}
	if j == 0 {
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aw != 4 {
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if ax != 7 {
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if ay == 7 {
		goto s
	}
a:
	az = *(*int32)(unsafe.Add(a, _consts[68]))
	aA = Fn9987(m, az, 8998159, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
f:
	m.G0 = c + 16
	return
b:
	return
c:
	f = r
	goto h
m:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(e) < uint32(ac) {
		goto t
	}
u:
	f = 0
	goto h
t:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	z = ad + 0
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if ae != 0 {
		r = z
		goto c
	}
	goto u
v:
	r = e
	goto c
g:
	D = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if D != -1 {
		C = D
		goto n
	}
	goto v
d:
	h = t
	goto j
o:
	aj = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(s) < uint32(aj) {
		goto w
	}
x:
	h = 0
	goto j
w:
	ak = *(*int32)(unsafe.Add(a, uint32(g)+16))
	F = ak + 16
	al = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if al != 0 {
		t = F
		goto d
	}
	goto x
y:
	t = E
	goto d
i:
	J = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if J != -1 {
		I = J
		goto p
	}
	goto y
e:
	j = v
	goto l
q:
	aq = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(u) < uint32(aq) {
		goto z
	}
A:
	j = 0
	goto l
z:
	ar = *(*int32)(unsafe.Add(a, uint32(i)+16))
	L = ar + 32
	as = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	if as != 0 {
		v = L
		goto e
	}
	goto A
B:
	v = K
	goto e
k:
	Q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if Q != -1 {
		P = Q
		goto r
	}
	goto B
s:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(q-12))) = aC
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	R = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if R != 0 {
		goto C
	}
D:
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn9573(m, q, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	goto f
C:
	S = 24
	aD = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(w)+16))
	k = aE
	T = R
E:
	U = k + 8
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aF != 0 {
		goto F
	}
G:
	W = T - 1
	if W != 0 {
		k = k + (aD<<1&8 ^ S)
		T = W
		goto E
	}
	goto D
F:
	l = *(*int32)(unsafe.Add(a, uint32(q-S)))
	b = Fn9464(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	aH = *(*int32)(unsafe.Add(a, uint32(k+4)))
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	if V&65280 != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	if x != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = b
K:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = b
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aJ + 1
	goto G
H:
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aI + 1
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = b
	goto K
}
func Fn6920(m *base.Module, l0 int32, l1 int32) int32 {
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
	w = Fn11542(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = w
b:
	y = *(*int32)(unsafe.Add(a, uint32(f)+24))
	d = Fn11264(m, y+3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn11328(m, d, f, 1894)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	B = *(*int32)(unsafe.Add(a, uint32(l1-12)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	Fn6891(m, l0, 8537559, 5, d, b+32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E&1 | 2
	Fn6891(m, l0, 8904543, 11, d, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = Fn11261(m)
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
	Fn6891(m, l0, 8631353, 4, d, b+16)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.G0 = b + 48
	return d
d:
	u = Fn11503(m, l1)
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
	K = *(*int32)(unsafe.Add(a, _consts[80]))
	if K == l0 {
		goto h
	}
	W = Fn11310(m, h, e, c)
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
	L = Fn11261(m)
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
	Fn9584(m, b, 8999763, 4, c)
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
	Fn9584(m, b, 8393060, 8, n)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn11310(m, h, e, b)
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
func Fn7156(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Y, b, j, Z, C, k, D, e, l, E, F, aa, n, ab, ac, f int32
	var G, o, H, I, ad, p, q, c, r, ae, J, s, K, t, g, L int32
	var N, af, u, ag, ah, O, h, v, P, Q, ai, w, x, d, aj, y int32
	var z, A, R, ak, S, al, T, B, U, i, V, W, X int32
	Y = m.G0
	b = Y - 32
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j != 0 {
		goto c
	}
	C = b + 31
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k < 0 {
		goto d
	}
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(ac)
	f = k
	G = C
e:
	o = G - 1
	H = 10
	I = base.I32_div_u_s(f, H)
	ad = f - I*H | 48
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(ad)
	if 9 < uint32(f) {
		f = I
		G = o
		goto e
	}
	p = o
f:
	q = p
	c = C - p
g:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if r != 0 {
		goto h
	}
	J = b + 19
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if s < 0 {
		goto i
	}
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(ah)
	O = J
	h = s
j:
	v = O - 1
	P = 10
	Q = base.I32_div_u_s(h, P)
	ai = h - Q*P | 48
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(ai)
	if 9 < uint32(h) {
		O = v
		h = Q
		goto j
	}
	w = v
k:
	x = w
	d = J - w
l:
	if q == x {
		goto m
	}
	aj = base.B2i32(uint32(c) < uint32(d))
	if uint32(c) < uint32(d) {
		goto n
	}
	y = d
o:
	if y == 0 {
		goto a
	}
	z = q
	A = x
	R = y
p:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[81]))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[81]))))
	if S == T {
		goto q
	}
	i = S - T
b:
	if i == 0 {
		goto r
	}
	X = i
s:
	m.G0 = b + 32
	return X
c:
	Z = *(*int32)(unsafe.Add(a, uint32(j)+12))
	q = j + 16
	c = Z
	goto g
d:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(D)
	e = D - k
	l = b + 30
t:
	E = 10
	F = base.I32_div_u_s(e, E)
	aa = e - F*E | 48
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(aa)
	n = l - 1
	if 9 < uint32(e) {
		e = F
		l = n
		goto t
	}
	ab = 45
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(ab)
	p = n
	goto f
h:
	ae = *(*int32)(unsafe.Add(a, uint32(r)+12))
	x = r + 16
	d = ae
	goto l
i:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(K)
	t = b + 18
	g = K - s
u:
	L = 10
	N = base.I32_div_u_s(g, L)
	af = g - N*L | 48
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(af)
	u = t - 1
	if 9 < uint32(g) {
		t = u
		g = N
		goto u
	}
	ag = 45
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(ag)
	w = u
	goto k
m:
	i = 0
	goto b
a:
	i = base.B2i32(uint32(d) < uint32(c)) - aj
	goto b
n:
	y = c
	goto o
q:
	B = 1
	U = R - B
	if U != 0 {
		z = z + B
		A = A + B
		R = U
		goto p
	}
	goto a
r:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = base.B2i32(uint32(W) < uint32(V)) - base.B2i32(uint32(V) < uint32(W))
	goto s
}
func Fn7157(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var T, b, i, U, y, j, z, e, k, A, B, V, l, W, X, f int32
	var C, n, D, E, Y, o, p, c, q, Z, F, r, G, s, g, H int32
	var I, aa, t, ab, ac, J, h, u, K, L, ad, v, w, d, ae, N int32
	var O, P, x, Q, R, S int32
	T = m.G0
	b = T - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i != 0 {
		U = *(*int32)(unsafe.Add(a, uint32(i)+12))
		p = i + 16
		c = U
	} else {
		y = b + 31
		j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if j < 0 {
			z = 0
			*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(z)
			e = z - j
			k = b + 30
			for {
				A = 10
				B = base.I32_div_u_s(e, A)
				V = e - B*A | 48
				*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(V)
				l = k - 1
				if 9 < uint32(e) {
					e = B
					k = l
					continue
				}
				break
				break
			}
			W = 45
			*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(W)
			o = l
		} else {
			X = 0
			*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(X)
			f = j
			C = y
			for {
				n = C - 1
				D = 10
				E = base.I32_div_u_s(f, D)
				Y = f - E*D | 48
				*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(Y)
				if 9 < uint32(f) {
					f = E
					C = n
					continue
				}
				break
				break
			}
			o = n
		}
		p = o
		c = y - o
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if q != 0 {
		Z = *(*int32)(unsafe.Add(a, uint32(q)+12))
		w = q + 16
		d = Z
	} else {
		F = b + 19
		r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if r < 0 {
			G = 0
			*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(G)
			s = b + 18
			g = G - r
			for {
				H = 10
				I = base.I32_div_u_s(g, H)
				aa = g - I*H | 48
				*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(aa)
				t = s - 1
				if 9 < uint32(g) {
					s = t
					g = I
					continue
				}
				break
				break
			}
			ab = 45
			*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(ab)
			v = t
		} else {
			ac = 0
			*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(ac)
			J = F
			h = r
			for {
				u = J - 1
				K = 10
				L = base.I32_div_u_s(h, K)
				ad = h - L*K | 48
				*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(ad)
				if 9 < uint32(h) {
					J = u
					h = L
					continue
				}
				break
				break
			}
			v = u
		}
		w = v
		d = F - v
	}
	if p == w {
		x = 0
	} else {
		ae = base.B2i32(uint32(c) < uint32(d))
		if uint32(c) < uint32(d) {
			N = c
		} else {
			N = d
		}
		O = Fn28009(m, p, w, N)
		a = m.M
		if O != 0 {
			P = O
		} else {
			P = base.B2i32(uint32(d) < uint32(c)) - ae
		}
		x = P
	}
	if x == 0 {
		Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		S = base.B2i32(uint32(R) < uint32(Q)) - base.B2i32(uint32(Q) < uint32(R))
	} else {
		S = x
	}
	m.G0 = b + 32
	return S
}
func Fn7551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn7563(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, h, c, i, P, u, j, k, v, Q, w, R, x, l, y int32
	var n, d, z, A, o, B, p, S, q, T, U, C, V, e, D, E int32
	var F, r, W, X, Y, G, Z, H, I, aa, ab, f, s, J, K, L int32
	var t, N, O, ac int32
	_, _ = T, X
	b = l0
a:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if g == 9 {
		goto b
	}
	if g == 32 {
		goto b
	}
	h = g
	c = 1
g:
	i = h & 255
	if 13 < uint32(i) {
		goto c
	}
	if int32(1)<<(uint(i)%32)&9217 == 0 {
		goto c
	}
	K = h
	L = b + c - 1
h:
	t = L
	N = K
i:
	switch N & 255 {
	case 0:
		goto j
	default:
		b = t
		goto a
	case 10, 13:
		goto k
	}
b:
	b = b + 1
	goto a
l:
	if c != 20 {
		goto d
	}
	u = 9158855
	if b == u {
		goto m
	}
	j = b
	k = u
	v = 20
n:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[81]))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[81]))))
	if w == x {
		goto o
	}
	n = w - x
e:
	if n != 0 {
		goto d
	}
	d = c
p:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b+d))))
	if int32(1)<<(uint(z)%32)&9217 != 0 {
		goto q
	}
	A = 0
r:
	if A == 0 {
		goto s
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if o != 0 {
		goto t
	}
	q = d
u:
	T = Fn11745(m, l1, q, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(C)+12))
	e = q
	D = C
	E = V
v:
	if d != 0 {
		goto w
	}
x:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = e
	r = e + 2
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(W) <= uint32(r) {
		goto y
	}
	H = F
	I = e
z:
	aa = 2573
	*(*uint16)(unsafe.Add(a, uint32(H+I)+16)) = uint16(aa)
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = r
	return 0
c:
	if i == 58 {
		goto l
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b+c))))
	h = P
	c = c + 1
	goto g
d:
	f = b + c
A:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if int32(1)<<(uint(s)%32)&9217 != 0 {
		goto B
	}
	J = 0
C:
	if J == 0 {
		goto D
	}
	K = s
	L = f
	goto h
m:
	n = 0
	goto e
E:
	n = 0
	goto e
o:
	l = 1
	y = v - l
	if y != 0 {
		j = j + l
		k = k + l
		v = y
		goto n
	}
	goto E
q:
	A = base.B2i32(uint32(z) <= 13)
	goto r
s:
	d = d + 1
	goto p
t:
	B = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = B + d
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(p) < uint32(S) {
		e = p
		D = o
		E = B
		goto v
	}
	q = p
	goto u
f:
	return 0
w:
	base.MemoryCopy(m, D+E+16, b, d)
	goto x
y:
	X = Fn11745(m, l1, r, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = G
	I = Z
	goto z
B:
	J = base.B2i32(uint32(s) <= 13)
	goto C
D:
	f = f + 1
	goto A
j:
	return -1
k:
	O = t + 1
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	t = O
	N = ac
	goto i
}
func Fn7739(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, B, b, j, k, C, g, D, l, n, E, F, o, p, q, r int32
	var G, H, s, t, u, v, c, I, w, d, J, K, L, N, h, O int32
	var P, Q, R, S, T, U, V, W, X int32
	var e, Y, Z, x, y, z, A, f int64
	_ = J
	i = 0
	B = m.G0
	b = B - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(j) {
		goto f
	}
	if j == 0 {
		v = 1
		goto b
	}
	g = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D == 4 {
		goto g
	}
	n = 1
	E = Fn9553(m, g, b+12, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto h
	}
	o = n
	p = 9
	q = g
i:
	r = 0
	Fn9530(m, p, o, r, r, q)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	m.G0 = b + 48
	return
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	c = b + 16
	switch v - 1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 28
	h = -1
d:
	if h == -1 {
		goto l
	}
	O = Fn11261(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = O
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn9577(m, l1, 8971747, 16, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9577(m, l1, 8971843, 15, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9577(m, l1, 8971764, 16, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9577(m, l1, 8971859, 15, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto c
e:
	t = 1
	if s == t {
		goto m
	}
	u = t
n:
	v = u
	goto b
h:
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = H
	goto e
f:
	k = 1
	Fn9529(m, 0, k)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		o = 0
		p = k
		q = i
		goto i
	}
a:
	return
g:
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	s = l
	goto e
m:
	u = 2
	goto n
k:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	h = 0
	goto d
j:
	I = m.G0
	w = 16
	d = I - w
	m.G0 = d
	J = Fn27772(m, 24459136, d)
	a = m.M
	Y = *(*int64)(unsafe.Add(a, _consts[82]))
	Z = *(*int64)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, _consts[83]))
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + w
	x = base.I64_trunc_sat_f64_s(base.F64_add(base.F64_sub(base.F64_mul(base.F64_convert_i64_s(Z-Y), float64(1e+09)), base.F64_convert_i32_s(K)), base.F64_convert_i32_s(L)))
	y = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = y
	z = 1000000000
	A = base.I64_div_u_s(x, z)
	*(*int64)(unsafe.Add(a, uint32(c))) = A
	N = base.I32_div_u_s(base.I32_wrap_i64(x-A*z), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(N)
	h = 0
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
}
func Fn7790(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, t, e, u, f, g, v, w, c, x, y, z, A, h, i, j int32
	var k, l, n, o, B, b, C, D, E, F, G, H, I, J, K, L int32
	var N, p, O, P, q, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, r, ad, s, ae, af int32
	d = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != d {
		goto d
	}
	g = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 9 {
		goto e
	}
f:
	h = *(*int32)(unsafe.Add(a, _consts[72]))
	if h != 0 {
		goto g
	}
	i = 9
h:
	if h != 0 {
		goto i
	}
	j = 14
j:
	k = j
	l = g
	n = i
	o = 1
k:
	Fn9530(m, n, o, 0, k, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(c)+16))
	C = Fn11261(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	Fn9213(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn9243(m, b, 11, 0, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto l
	}
m:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if N != 0 {
		goto n
	}
o:
	q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if q != 0 {
		goto p
	}
q:
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+16))
	Fn9582(m, l1, 8809145, 11, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn9582(m, l1, 8855566, 4, b+66)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn9577(m, l1, 8539802, 12, X-Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	if ab != 0 {
		goto r
	}
	r = 1
s:
	Fn9579(m, l1, 8840449, 8, base.B2i32(r == 0))
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if s != 0 {
		goto t
	}
c:
	Fn9216(m, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	return
d:
	e = 1
	Fn9529(m, e, e)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		f = 0
		k = f
		l = 0
		n = d
		o = f
		goto k
	}
a:
	return
e:
	w = *(*int32)(unsafe.Add(a, _consts[84]))
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w == x {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[85]))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if y == z {
		goto b
	}
	Fn9537(m, 1, 8869335, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto f
g:
	i = 1
	goto h
i:
	j = 0
	goto j
l:
	Fn9579(m, l1, 8437919, 9, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn9579(m, l1, 8930665, 7, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = Fn9242(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn9579(m, l1, 8769666, 3, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto m
n:
	p = *(*int32)(unsafe.Add(a, uint32(b)+48))
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = O + 1
	Fn9584(m, l1, 8996991, 12, b+48)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto o
p:
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	Fn9582(m, l1, 8809026, 12, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto q
r:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	r = ac & 1
	goto s
t:
	Fn9582(m, l1, 8727582, 3, s)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7829(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, H, l, I, n, e, J, K, o, p, L, q, r, s, t, N int32
	var f, g, u, O, c, b, P, v, d, h, i, w, x, y, z, j int32
	var A, B, C, D, Q, E, R, S, F, T, G, U int32
	k = 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if H != k {
		goto d
	}
	e = l0 + 48
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J == 6 {
		goto e
	}
	o = 1
	p = Fn9547(m, e, o)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if p != 0 {
		f = p
		goto b
	}
	q = o
	r = 9
	s = e
	t = 4
f:
	Fn9530(m, r, q, 0, t, s)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	return
b:
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g&1 != 0 {
		goto g
	}
	c = int32(uint32(g) >> 1)
	b = Fn9490(m, c&2147483640+24)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	if g != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(b+16+c))) = uint8(R)
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if S&64 != 0 {
		goto j
	}
	F = 262
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = F
	return
d:
	l = 1
	Fn9529(m, l, l)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		n = 0
		q = n
		r = k
		s = 0
		t = n
		goto f
	}
a:
	return
e:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	f = K
	goto b
g:
	u = 0
	Fn8929(m, u, 2, 8737073, u)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
c:
	Fn9443(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	G = 0
	Fn8929(m, G, 2, 8757001, G)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
h:
	d = f + 17
	h = v
l:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d-1))))
	w = i & 223
	x = w - 65 ^ (w - 71)
	y = 31
	if int32(uint32(x)>>(uint(y)%32))|(i^48-10)>>(uint(y)%32) == 0 {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	j = z & 223
	A = j - 65 ^ (j - 71)
	B = 31
	if int32(uint32(A)>>(uint(B)%32))|(z^48-10)>>(uint(B)%32) == 0 {
		goto c
	}
	C = 16
	D = 31
	Q = j + A>>(uint(D)%32)&217 - C | (x>>(uint(D)%32)&9+i)<<4
	*(*uint8)(unsafe.Add(a, uint32(h+b+C))) = uint8(Q)
	E = h + 1
	if c != E {
		d = d + 2
		h = E
		goto l
	}
	goto i
j:
	F = 6
	goto k
}
func Fn8009(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, y, b, z, k, A, f, B, C, l, n, D, e, o, p, E int32
	var F, g, h, i, j, G, H, I, J, K, L, N, d, q, r, O int32
	var P, s, Q, R, S, T, t, U, V, u, v, W, w, X, Y, x int32
	var Z, aa, ab int32
	_ = aa
	c = 0
	y = m.G0
	b = y - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != 2 {
		goto e
	}
	f = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 6 {
		goto f
	}
	l = 1
	n = Fn9547(m, f, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if n != 0 {
		e = n
		goto c
	}
	g = f
	h = l
	i = 4
	j = 9
d:
	Fn9530(m, j, h, 0, i, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
g:
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if H == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if K&268435539 != 0 {
		goto i
	}
	N = m.G0
	d = N - 16
	m.G0 = d
	q = *(*int32)(unsafe.Add(a, _consts[86]))
	if q == 0 {
		goto j
	}
	t = q
k:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = 23083940
	U = Fn11291(m, t, e, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.G0 = d + 16
	if U == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, _consts[87]))
	if u == 0 {
		goto m
	}
	x = u
n:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = Fn11292(m, x, e, b+16)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
e:
	k = 2
	Fn9529(m, k, k)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		g = c
		h = c
		i = c
		j = 1
		goto d
	}
a:
	return
c:
	o = 2
	p = l0 - -64
	E = Fn9546(m, p, b+12, o, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto g
	}
	g = p
	h = o
	i = c
	j = 1
	goto d
f:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	e = C
	goto c
h:
	Fn9538(m, 1, 8755936, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
i:
	Fn9538(m, 2, 8513708, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
j:
	r = Fn9467(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = r
	P = *(*int32)(unsafe.Add(a, _consts[88]))
	s = 0
	Fn11260(m, r, P+1, s, s)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, _consts[86]))
	Fn11328(m, R, 25636912, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, _consts[86]))
	t = T
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	v = Fn9467(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = v
	w = 0
	Fn11260(m, v, 8, w, w)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, _consts[87]))
	x = Y
	goto n
}
func Fn8052(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aN, aO, ab, d, ac, q, aP, ad, aQ, aR, C, D, aS, aT, cf, aU int32
	var aV, ae, e, af, r, aW, ag, aX, aY, E, F, aZ, a0, cg, ch, a1 int32
	var a2, ah, f, ai, s, a3, aj, a4, a5, G, H, a6, a7, ci, cj, a8 int32
	var a9, ba, ak, g, al, t, bb, am, bc, bd, I, J, be, bf, ck, bg int32
	var bh, bi, an, h, ao, u, bj, ap, bk, bl, K, L, bm, bn, cl, cm int32
	var bo, bp, bq, aq, i, ar, v, br, as, bs, bt, N, O, bu, bv, cn int32
	var co, b, cp, at, bw, bx, au, j, av, w, by, aw, bz, bA, P, Q int32
	var bB, bC, cq, bD, bE, ax, k, ay, x, bF, az, bG, bH, R, S, bI int32
	var bJ, cr, cs, bK, bL, aA, l, aB, y, bM, aC, bN, bO, T, U, bP int32
	var bQ, ct, cu, bR, bS, bT, aD, n, aE, z, bU, aF, bV, bW, V, W int32
	var bX, bY, cv, bZ, b0, b1, aG, o, aH, A, b2, aI, b3, b4, X, Y int32
	var b5, b6, cw, cx, b7, b8, b9, aJ, p, aK, B, ca, aL, cb, cc, Z int32
	var aa, cd, ce, cy, cz, c, cA, aM int32
	aN = 8427124
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aO == 0 {
		goto o
	}
	ab = l0 + 1
	d = aN
	ac = 2
	q = aO
p:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if q != aP {
		C = d
		D = q
		goto c
	}
	if aP == 0 {
		C = d
		D = q
		goto c
	}
	if ac == 0 {
		C = d
		D = q
		goto c
	}
	ad = 1
	aQ = d + ad
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if aR != 0 {
		ab = ab + ad
		d = aQ
		ac = ac - ad
		q = aR
		goto p
	}
	C = aQ
	D = 0
c:
	aS = C
	aT = D
q:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if aT-cf == 0 {
		b = 23084400
		goto a
	}
	aU = 9004786
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aV == 0 {
		goto r
	}
	ae = l0 + 1
	e = aU
	af = 4
	r = aV
s:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if r != aW {
		E = e
		F = r
		goto d
	}
	if aW == 0 {
		E = e
		F = r
		goto d
	}
	if af == 0 {
		E = e
		F = r
		goto d
	}
	ag = 1
	aX = e + ag
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if aY != 0 {
		ae = ae + ag
		e = aX
		af = af - ag
		r = aY
		goto s
	}
	E = aX
	F = 0
d:
	aZ = E
	a0 = F
t:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if a0-cg == 0 {
		b = 23084412
		goto a
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ch == 97 {
		b = 23084424
		goto a
	}
	a1 = 8995635
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if a2 == 0 {
		goto u
	}
	ah = l0 + 1
	f = a1
	ai = 3
	s = a2
v:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if s != a3 {
		G = f
		H = s
		goto e
	}
	if a3 == 0 {
		G = f
		H = s
		goto e
	}
	if ai == 0 {
		G = f
		H = s
		goto e
	}
	aj = 1
	a4 = f + aj
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if a5 != 0 {
		ah = ah + aj
		f = a4
		ai = ai - aj
		s = a5
		goto v
	}
	G = a4
	H = 0
e:
	a6 = G
	a7 = H
w:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if a7-ci == 0 {
		b = 23084436
		goto a
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cj == 98 {
		b = 23084448
		goto a
	}
	a8 = 9127605
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if a9 == 0 {
		goto x
	}
	ba = 1
	ak = l0 + ba
	g = a8
	al = ba
	t = a9
y:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if t != bb {
		I = g
		J = t
		goto f
	}
	if bb == 0 {
		I = g
		J = t
		goto f
	}
	if al == 0 {
		I = g
		J = t
		goto f
	}
	am = 1
	bc = g + am
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if bd != 0 {
		ak = ak + am
		g = bc
		al = al - am
		t = bd
		goto y
	}
	I = bc
	J = 0
f:
	be = I
	bf = J
z:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if bf-ck == 0 {
		b = 23084460
		goto a
	}
	bg = 8964061
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bh == 0 {
		goto A
	}
	bi = 1
	an = l0 + bi
	h = bg
	ao = bi
	u = bh
B:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if u != bj {
		K = h
		L = u
		goto g
	}
	if bj == 0 {
		K = h
		L = u
		goto g
	}
	if ao == 0 {
		K = h
		L = u
		goto g
	}
	ap = 1
	bk = h + ap
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if bl != 0 {
		an = an + ap
		h = bk
		ao = ao - ap
		u = bl
		goto B
	}
	K = bk
	L = 0
g:
	bm = K
	bn = L
C:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if bn-cl == 0 {
		b = 23084472
		goto a
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cm == 35 {
		b = 23084484
		goto a
	}
	bo = 8704667
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bp == 0 {
		goto D
	}
	bq = 1
	aq = l0 + bq
	i = bo
	ar = bq
	v = bp
E:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if v != br {
		N = i
		O = v
		goto h
	}
	if br == 0 {
		N = i
		O = v
		goto h
	}
	if ar == 0 {
		N = i
		O = v
		goto h
	}
	as = 1
	bs = i + as
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if bt != 0 {
		aq = aq + as
		i = bs
		ar = ar - as
		v = bt
		goto E
	}
	N = bs
	O = 0
h:
	bu = N
	bv = O
F:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if bv-cn == 0 {
		b = 23084496
		goto a
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if co != 112 {
		at = -1
		goto G
	}
	b = 23084508
a:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	at = cp
G:
	bw = 8427124
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bx == 0 {
		goto H
	}
	au = l1 + 1
	j = bw
	av = 2
	w = bx
I:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if w != by {
		P = j
		Q = w
		goto i
	}
	if by == 0 {
		P = j
		Q = w
		goto i
	}
	if av == 0 {
		P = j
		Q = w
		goto i
	}
	aw = 1
	bz = j + aw
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if bA != 0 {
		au = au + aw
		j = bz
		av = av - aw
		w = bA
		goto I
	}
	P = bz
	Q = 0
i:
	bB = P
	bC = Q
J:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if bC-cq == 0 {
		c = 23084400
		goto b
	}
	bD = 9004786
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bE == 0 {
		goto K
	}
	ax = l1 + 1
	k = bD
	ay = 4
	x = bE
L:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if x != bF {
		R = k
		S = x
		goto j
	}
	if bF == 0 {
		R = k
		S = x
		goto j
	}
	if ay == 0 {
		R = k
		S = x
		goto j
	}
	az = 1
	bG = k + az
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if bH != 0 {
		ax = ax + az
		k = bG
		ay = ay - az
		x = bH
		goto L
	}
	R = bG
	S = 0
j:
	bI = R
	bJ = S
M:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	if bJ-cr == 0 {
		c = 23084412
		goto b
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if cs == 97 {
		c = 23084424
		goto b
	}
	bK = 8995635
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bL == 0 {
		goto N
	}
	aA = l1 + 1
	l = bK
	aB = 3
	y = bL
O:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if y != bM {
		T = l
		U = y
		goto k
	}
	if bM == 0 {
		T = l
		U = y
		goto k
	}
	if aB == 0 {
		T = l
		U = y
		goto k
	}
	aC = 1
	bN = l + aC
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if bO != 0 {
		aA = aA + aC
		l = bN
		aB = aB - aC
		y = bO
		goto O
	}
	T = bN
	U = 0
k:
	bP = T
	bQ = U
P:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	if bQ-ct == 0 {
		c = 23084436
		goto b
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if cu == 98 {
		c = 23084448
		goto b
	}
	bR = 9127605
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bS == 0 {
		goto Q
	}
	bT = 1
	aD = l1 + bT
	n = bR
	aE = bT
	z = bS
R:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if z != bU {
		V = n
		W = z
		goto l
	}
	if bU == 0 {
		V = n
		W = z
		goto l
	}
	if aE == 0 {
		V = n
		W = z
		goto l
	}
	aF = 1
	bV = n + aF
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if bW != 0 {
		aD = aD + aF
		n = bV
		aE = aE - aF
		z = bW
		goto R
	}
	V = bV
	W = 0
l:
	bX = V
	bY = W
S:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	if bY-cv == 0 {
		c = 23084460
		goto b
	}
	bZ = 8964061
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if b0 == 0 {
		goto T
	}
	b1 = 1
	aG = l1 + b1
	o = bZ
	aH = b1
	A = b0
U:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if A != b2 {
		X = o
		Y = A
		goto m
	}
	if b2 == 0 {
		X = o
		Y = A
		goto m
	}
	if aH == 0 {
		X = o
		Y = A
		goto m
	}
	aI = 1
	b3 = o + aI
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if b4 != 0 {
		aG = aG + aI
		o = b3
		aH = aH - aI
		A = b4
		goto U
	}
	X = b3
	Y = 0
m:
	b5 = X
	b6 = Y
V:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	if b6-cw == 0 {
		c = 23084472
		goto b
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if cx == 35 {
		c = 23084484
		goto b
	}
	b7 = 8704667
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if b8 == 0 {
		goto W
	}
	b9 = 1
	aJ = l1 + b9
	p = b7
	aK = b9
	B = b8
X:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if B != ca {
		Z = p
		aa = B
		goto n
	}
	if ca == 0 {
		Z = p
		aa = B
		goto n
	}
	if aK == 0 {
		Z = p
		aa = B
		goto n
	}
	aL = 1
	cb = p + aL
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if cc != 0 {
		aJ = aJ + aL
		p = cb
		aK = aK - aL
		B = cc
		goto X
	}
	Z = cb
	aa = 0
n:
	cd = Z
	ce = aa
Y:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	if ce-cy == 0 {
		c = 23084496
		goto b
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if cz != 112 {
		aM = -1
		goto Z
	}
	c = 23084508
b:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aM = cA
Z:
	return base.B2i32(aM < at) - base.B2i32(at < aM)
o:
	aS = aN
	aT = 0
	goto q
r:
	aZ = aU
	a0 = 0
	goto t
u:
	a6 = a1
	a7 = 0
	goto w
x:
	be = a8
	bf = 0
	goto z
A:
	bm = bg
	bn = 0
	goto C
D:
	bu = bo
	bv = 0
	goto F
H:
	bB = bw
	bC = 0
	goto J
K:
	bI = bD
	bJ = 0
	goto M
N:
	bP = bK
	bQ = 0
	goto P
Q:
	bX = bR
	bY = 0
	goto S
T:
	b5 = bZ
	b6 = 0
	goto V
W:
	cd = b7
	ce = 0
	goto Y
}
func Fn8070(m *base.Module, l0 int32, l1 int32) {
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
	F = Fn9553(m, f, b+12, o)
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
	q = Fn9547(m, g, p)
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
	Fn9530(m, v, x, 0, y, w)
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
	Fn11805(m, c+48)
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
	Fn9529(m, 2, 4)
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
	N = Fn9553(m, h, b+8, r)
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
	R = Fn9553(m, i, b+j, j)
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
func Fn8139(m *base.Module, l0 int32, l1 int32) {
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
	y = Fn9547(m, k, 1)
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
	Fn9530(m, z, B, 0, C, A)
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
	aa = Fn8246(m, p+12, c, d)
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
	*(*int32)(unsafe.Add(a, uint32(i))) = 8439155
	ae = *(*int32)(unsafe.Add(a, _consts[89]))
	af = Fn10008(m, ae, 0, 8923221, i)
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
	Fn9656(m, ah, I, 8439155, 4, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto i
g:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = *(*int32)(unsafe.Add(a, uint32(E)+16))
	Fn9652(m, P, E, 8439155, 4)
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
	Fn9529(m, v, v)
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
	V = Fn8291(m, b+17, n, 23096680)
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
	X = Fn8290(m, b+17, n, 23096680)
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
func Fn8517(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var au, g, av, aw, ax, ay, C, c, az, aA, K, aB, h, aC, L, N int32
	var O, D, E, F, P, q, Q, R, S, T, d, U, w, V, aD, aE int32
	var aF, b, x, W, G, aG, r, y, e, z, i, X, s, H, aH, I int32
	var J, A, aI, aJ, Y, aK, t, l, n, Z, aa, ab, j, k, o, ac int32
	var ad, ae, af, ag, ah, ai, p, aj, ak, aL, aM, f, B, aN, aO, v int32
	var al, am, an, aP, aQ, aR, aS, ao, ap, aT, aq, aU, aV, ar, aW, as int32
	var u, at int32
	_ = aH
	au = m.G0
	g = au - 16
	m.G0 = g
	av = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = g + 12
	*(*int32)(unsafe.Add(a, uint32(g))) = g + 8
	aw = Fn9565(m, av, 8580701, g)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto f
	}
	if aw == -1 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = *(*int32)(unsafe.Add(a, uint32(ay-32)))
	if C != 0 {
		goto n
	}
o:
	Fn11882(m, 8491047, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto f
	}
g:
	m.G0 = g + 16
	return
f:
	return
p:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(C)+14)))
	if aA == 1 {
		goto q
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if 65536 <= uint32(h) {
		goto r
	}
	L = 2
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	O = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if O&L != 0 {
		goto s
	}
	if O&8 != 0 {
		goto t
	}
	if N != 0 {
		goto h
	}
	if h == 0 {
		goto h
	}
	F = c + 8
	if F != 0 {
		goto u
	}
v:
	u = -1
a:
	if u != 0 {
		goto w
	}
	at = 3
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = at
	goto g
n:
	c = *(*int32)(unsafe.Add(a, uint32(C)))
	if c != 0 {
		goto p
	}
	goto o
q:
	K = 0
	Fn11878(m, K, 8917025, K)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto f
	}
	goto g
r:
	Fn9538(m, 1, 8542017, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto f
	}
	goto g
s:
	D = c + 8
	if D != 0 {
		goto y
	}
z:
	u = -1
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = 25
	goto z
t:
	E = c + 8
	if E != 0 {
		goto A
	}
B:
	u = -1
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = 34
	goto B
h:
	P = 0
	if h == P {
		f = P
		goto i
	}
	q = c + 8
	if h != 0 {
		goto C
	}
D:
	b = 0
b:
	if b == 0 {
		as = -1
		goto j
	}
	x = 0
	if b == x {
		goto E
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if W == 0 {
		goto F
	}
	aj = W
G:
	ak = aj
H:
	if ak != 4 {
		f = b
		goto i
	}
	if b != 0 {
		goto I
	}
J:
	if q != 0 {
		goto K
	}
L:
	u = -1
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = 18
	goto v
j:
	u = as
	goto a
i:
	B = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if B != 0 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if v != 0 {
		goto O
	}
	aq = 1
P:
	if f != 0 {
		goto k
	}
	if aq == 0 {
		goto k
	}
Q:
	if f != 0 {
		goto R
	}
S:
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(ar)
	u = ar
	goto a
C:
	switch int32(-1) {
	case 0:
		goto T
	case 1:
		goto U
	case 2:
		goto V
	default:
		S = 1
		T = 0
	}
W:
	d = Fn28044(m, 20)
	a = m.M
	if d == 0 {
		goto X
	}
	w = Fn28044(m, h+1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w == 0 {
		goto Y
	}
	if h != 0 {
		goto Z
	}
aa:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(h)
	*(*uint8)(unsafe.Add(a, uint32(h+w))) = uint8(V)
	if S != 0 {
		goto ab
	}
	aD = Fn27746(m, d, T)
	a = m.M
	if aD != 5 {
		goto ac
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn28045(m, aE)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn28045(m, aF)
	a = m.M
	Fn28045(m, d)
	a = m.M
	Fn27619(m, q, 18, 0)
	a = m.M
	goto D
l:
	S = 0
	T = R
	goto W
T:
	R = 2
	goto l
V:
	Q = 0
	Fn27619(m, q, 18, Q)
	a = m.M
	b = Q
	goto b
U:
	R = 4
	goto l
X:
	U = 0
	Fn27619(m, q, 14, U)
	a = m.M
	b = U
	goto b
Y:
	Fn28045(m, d)
	a = m.M
	b = 0
	goto b
Z:
	base.MemoryCopy(m, w, N, h)
	goto aa
ab:
	b = d
	goto b
ac:
	b = d
	goto b
E:
	ak = 1
	goto H
F:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if G == 0 {
		goto ad
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	r = 0
	y = 1
	e = x
ae:
	z = r + aG
	i = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if 0 <= base.I32_extend8_s(i) {
		goto af
	}
	s = 1
	H = 0
	aH = base.B2i32(i&224 == 192)
	if i&224 == 192 {
		I = H
		J = s
		goto m
	}
	if i&240 == 224 {
		goto ag
	}
	if i&248 != 240 {
		goto ah
	}
	I = H
	J = 3
m:
	A = J + r
	if uint32(G) <= uint32(A) {
		goto ai
	}
	aI = int32(*(*int8)(unsafe.Add(a, uint32(z)+1)))
	if -64 <= aI {
		goto aj
	}
	if i&224 == 192 {
		goto ak
	}
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(z)+2)))
	if -65 < aJ {
		goto al
	}
	if I != 0 {
		goto am
	}
	Y = 0
	aK = int32(*(*int8)(unsafe.Add(a, uint32(z)+3)))
	if -64 <= aK {
		j = Y
		k = e
		o = s
		goto c
	}
	t = A
	l = Y
	n = e
d:
	Z = t + 1
	if uint32(Z) < uint32(G) {
		r = Z
		y = l
		e = n
		goto ae
	}
	aa = l
	ab = n
an:
	j = aa
	k = ab
	o = 0
c:
	switch x {
	case 0:
		goto ao
	case 1:
		goto ap
	case 2, 3:
		goto aq
	default:
		p = 4
	case 5:
		goto ar
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	aj = p
	goto G
ad:
	aa = 1
	ab = x
	goto an
af:
	if 31 < uint32(i) {
		t = r
		l = y
		n = e
		goto d
	}
	if int32(1)<<(uint(i)%32)&9728 != 0 {
		goto as
	}
	X = 0
at:
	if X != 0 {
		t = r
		l = y
		n = e
		goto d
	}
	t = r
	l = y
	n = 1
	goto d
as:
	X = base.B2i32(uint32(i) <= 13)
	goto at
ag:
	I = 1
	J = 2
	goto m
ah:
	j = H
	k = e
	o = s
	goto c
ai:
	j = 0
	k = e
	o = s
	goto c
aj:
	j = 0
	k = e
	o = s
	goto c
ak:
	t = A
	l = 0
	n = e
	goto d
al:
	j = 0
	k = e
	o = s
	goto c
am:
	t = A
	l = 0
	n = e
	goto d
ar:
	p = 5
	goto e
ao:
	af = 1
	if (j^-1|k)&af == 0 {
		p = af
		goto e
	}
	ag = 4
	if j&k != 0 {
		goto au
	}
	ah = 3
av:
	if o != 0 {
		goto aw
	}
	ai = ah
ax:
	p = ai
	goto e
ap:
	if k != 0 {
		goto ay
	}
	ad = 1
az:
	if j != 0 {
		goto aA
	}
	ae = 5
aB:
	p = ae
	goto e
aq:
	if o != 0 {
		goto aC
	}
	ac = 2
aD:
	p = ac
	goto e
aC:
	ac = 5
	goto aD
ay:
	ad = 5
	goto az
aA:
	ae = ad
	goto aB
au:
	ah = ag
	goto av
aw:
	ai = ag
	goto ax
I:
	aL = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn28045(m, aL)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn28045(m, aM)
	a = m.M
	Fn28045(m, b)
	a = m.M
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = 18
	goto L
M:
	aN = *(*int32)(unsafe.Add(a, uint32(B)))
	Fn28045(m, aN)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(B)+12))
	Fn28045(m, aO)
	a = m.M
	Fn28045(m, B)
	a = m.M
	goto N
k:
	aW = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(aW)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f
	as = 0
	goto j
O:
	al = 0
	if f != 0 {
		goto aE
	}
	am = al
aF:
	if am == 0 {
		goto aG
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(v)+4)))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if an == aP {
		goto aH
	}
	ao = al
aI:
	ap = ao
aJ:
	if ap != 0 {
		goto Q
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aq = base.B2i32(aT == 0)
	goto P
aE:
	am = v
	goto aF
aG:
	ap = base.B2i32(v == f)
	goto aJ
aH:
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	aS = Fn28009(m, aQ, aR, an)
	a = m.M
	ao = base.B2i32(aS == 0)
	goto aI
R:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn28045(m, aU)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn28045(m, aV)
	a = m.M
	Fn28045(m, f)
	a = m.M
	goto S
w:
	at = L
	goto x
}
func Fn8746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, A, b, B, g, c, o, C, D, E, F, G, f, d, p, H int32
	var q, I, r, J, e, K, L, N, O, P, Q, s, h, i, j, k int32
	var l, t, R, S, u, v, T, U, w int32
	var x, y, z, V float64
	n = 0
	x = float64(0)
	A = m.G0
	b = A - 48
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l3)))
	g = -2
	if l2 == n {
		f = g
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l3)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(o) <= 250 {
		goto g
	}
	switch o - 251 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
	}
	if uint32(l2) < 9 {
		f = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = c + 9
	G = *(*int32)(unsafe.Add(a, uint32(c)+1))
	f = G
a:
	d = f
b:
	if d == 0 {
		goto k
	}
	if l2 == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)))
	if uint32(d) <= uint32(l2+(B-H)) {
		goto e
	}
	q = 0
	Fn8929(m, q, 2, 8485545, q)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
d:
	m.G0 = b + 48
	return
f:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if uint32(l-1) <= 5 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	v = Fn11854(m, 0, 8430209, b+32)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	U = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if U&64 != 0 {
		goto m
	}
	w = 262
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c + 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	d = C
	goto b
j:
	if uint32(l2) < 4 {
		f = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = c + 4
	E = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	d = E | F<<16
	goto b
i:
	if uint32(l2) < 3 {
		f = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = c + 3
	D = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	d = D
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c + 1
	d = -1
	goto b
k:
	p = 0
	h = 9357320
	i = p
	z = x
	j = n
	k = p
	goto f
e:
	if uint32(d) <= 7 {
		goto o
	}
	e = *(*int32)(unsafe.Add(a, uint32(l3)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	L = *(*int32)(unsafe.Add(a, uint32(e)+1))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if 12 <= uint32(d) {
		goto p
	}
	y = x
q:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = e + d
	if N != 0 {
		goto r
	}
	s = 9357320
s:
	h = s
	i = P
	z = y
	j = Q
	k = L*24 + K
	goto f
c:
	return
o:
	r = 0
	Fn8929(m, r, 2, 8814598, r)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	goto d
p:
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	y = base.F64_convert_i32_u(O)
	goto q
r:
	s = 9227324
	goto s
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l
	V = Fn27915(m, float64(10), base.F64_convert_i32_u(6-l))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+20))) = base.I32_trunc_sat_f64_u(base.F64_div(z, V))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	t = Fn11854(m, 0, 8430340, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	S = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if S&64 != 0 {
		goto t
	}
	u = 262
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	goto d
t:
	u = 6
	goto u
m:
	w = 6
	goto n
}
func Fn9085(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, F, G, v, j, k, l, H, e, f, n, o, g, p, q int32
	var w, x, y, r, I, c, z, J, s, K, h, i, t, A, L, B int32
	var C, D, E, u, N int32
	b = l1
f:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32(d-9) < 5 {
		goto b
	}
	switch d {
	case 0:
		goto g
	default:
	case 32:
		goto b
	case 34, 39:
		goto h
	}
	c = 1
	z = d
i:
	switch z & 255 {
	case 0, 9, 10, 11, 12, 13, 32:
		goto j
	default:
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b+c))))
	c = c + 1
	z = J
	goto i
h:
	v = 1
	j = b + v
	k = Fn28022(m, j)
	a = m.M
	l = Fn9490(m, k+v)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if k == 0 {
		r = l
		goto c
	}
	e = l
	f = 0
k:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f+j))))
	if n == d {
		r = e
		goto c
	}
	if n == 92 {
		goto l
	}
m:
	p = n
	q = f
d:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(p)
	w = 1
	x = e + w
	y = q + w
	if uint32(y) < uint32(k) {
		e = x
		f = y
		goto k
	}
	r = x
c:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(I)
	return l
g:
	F = Fn9499(m, 9357320)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return F
b:
	b = b + 1
	goto f
a:
	return 0
l:
	o = f + 1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(j+o))))
	if g == 92 {
		p = g
		q = o
		goto d
	}
	if d == g {
		p = g
		q = o
		goto d
	}
	goto m
j:
	s = Fn9490(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if c == 1 {
		u = s
		goto e
	}
	h = s
	i = 0
n:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b+i))))
	if t != 92 {
		goto o
	}
	A = i + 1
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b+A))))
	if L == 92 {
		B = A
		goto p
	}
q:
	B = i
p:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(t)
	C = 1
	D = h + C
	E = B + C
	if uint32(E) < uint32(c-1) {
		h = D
		i = E
		goto n
	}
	u = D
e:
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(N)
	return s
o:
	if t != 0 {
		goto q
	}
	u = h
	goto e
}
func Fn9312(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, T, c, b, z, h, U, A, V, B, W, C, X, s, e, i int32
	var j, k, D, E, F, f, l, G, H, I, Y, J, Z, t, u, K int32
	var aa, L, N, ab, n, ac, v, ad, ae, af, ag, o, p, q, ah, ai int32
	var aj, ak, al, O, w, g, am, an, P, x, ao, ap, d int32
	var r, aq, Q, R, ar, as, S int64
	_ = W
	y = 0
	T = m.G0
	c = T - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == y {
		d = -1
		goto a
	}
	z = -1
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == z {
		d = z
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if U != 1 {
		o = h
		p = y
		goto c
	}
	A = 64
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if V&128 != 0 {
		o = h
		p = A
		goto c
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if r == 0 {
		goto i
	}
j:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(B)
	W = base.B2i32(r == -1)
	if r == -1 {
		goto k
	}
	C = 64
d:
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 12289
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = X
	s = c + 8
	e = 1
	if r == -1 {
		i = -1
		goto e
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if 2147482 < uint64(Q) {
		i = -1
		goto e
	}
	R = 1000
	ar = *(*int64)(unsafe.Add(a, uint32(b)+16))
	as = base.I64_div_s(ar, R)
	i = base.I32_wrap_i64(Q*R + as)
e:
	j = s
	k = 1
l:
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 <= D {
		goto m
	}
	if uint32(k) < uint32(e) {
		goto f
	}
n:
	ab = Fn12033(m, s, e, i)
	a = m.M
	n = ab
g:
	ac = int32(*(*int16)(unsafe.Add(a, uint32(c)+14)))
	if 0 < n {
		goto o
	}
	v = n
p:
	if v == 0 {
		goto q
	}
	if v < 0 {
		goto r
	}
s:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if af != 0 {
		d = -1
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	o = ag
	p = C
c:
	q = Fn12024(m, o, l1, l2, p)
	a = m.M
	if q < 0 {
		goto t
	}
	if q == 0 {
		goto u
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if O == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if w == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(w)))
	if g == 0 {
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	if am&1 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)+16))
	P = an + q
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = P
	x = 0
	ao = *(*int32)(unsafe.Add(a, uint32(g)+20))
	Fn9239(m, w, 7, x, x, x, P, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto v
	}
b:
	d = q
a:
	m.G0 = c + 16
	return d
i:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if aq == 0 {
		o = h
		p = A
		goto c
	}
	goto j
k:
	C = B
	goto d
f:
	j = j + 8
	k = k + 1
	goto l
h:
	if E == F {
		goto n
	}
	f = Fn28044(m, 8)
	a = m.M
	if f != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 48
	n = -1
	goto g
m:
	E = Fn12040(m, D)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(e) <= uint32(k) {
		goto h
	}
	if E != F {
		goto h
	}
	goto f
w:
	l = 0
	G = e
x:
	H = l + f
	S = *(*int64)(unsafe.Add(a, uint32(s+l)))
	*(*int64)(unsafe.Add(a, uint32(H))) = S
	I = base.I32_wrap_i64(S)
	if 0 <= I {
		goto y
	}
z:
	J = G - 1
	if J != 0 {
		l = l + 8
		G = J
		goto x
	}
	Z = Fn12033(m, f, e, i)
	a = m.M
	t = f + 6
	u = c + 14
	K = 1
A:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(aa)
	L = 8
	N = K - 1
	if N != 0 {
		t = t + L
		u = u + L
		K = N
		goto A
	}
	Fn28045(m, f)
	a = m.M
	n = Z
	goto g
y:
	Y = Fn12040(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H))) = Y
	goto z
o:
	v = ac
	goto p
q:
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(ad)
	d = -1
	goto a
r:
	ae = *(*int32)(unsafe.Add(a, _consts[18]))
	if ae == 27 {
		goto d
	}
	goto s
t:
	ah = *(*int32)(unsafe.Add(a, _consts[18]))
	if ah == 6 {
		d = 0
		goto a
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	aj = ai | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(aj)
	goto b
u:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	al = ak | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(al)
	d = 0
	goto a
v:
	return 0
}
func Fn9418(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, k, C, c, l, D, E, F, n, o, p, q, d, G, b, r int32
	var H, s, e, I, f, J, K, L, N, t, u, v, O, w, g, P int32
	var x, Q, j, h, R, S, T, i, U, V, W, y, z, A int32
	Fn9419(m, l0+4, l1, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if k != 0 {
		goto g
	}
h:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if p != 0 {
		goto i
	}
j:
	return
b:
	return
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	c = C
	l = k * 24
k:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if D != 0 {
		goto l
	}
m:
	n = 24
	o = l - n
	if o != 0 {
		c = c + n
		l = o
		goto k
	}
	goto h
l:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn9419(m, E, l1, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto m
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	d = q
n:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch G {
	case 0, 14:
		goto e
	default:
	}
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if r != 0 {
		goto o
	}
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if v == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	w = v * 24
	g = O
p:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	if P == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if Q != b {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(x)+36))
	if j == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(j)))
	if h == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if R != b {
		goto d
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	if S&16 != 0 {
		goto d
	}
	Fn9419(m, h, l1, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if i == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if U != b {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(i)+6)))
	if V&16 != 0 {
		goto a
	}
	Fn9419(m, i, l1, l2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
a:
	y = 24
	z = w - y
	if z != 0 {
		w = z
		g = g + y
		goto p
	}
e:
	A = d + 24
	if A != q+p*24 {
		d = A
		goto n
	}
	goto j
o:
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	s = r * 24
	e = H
q:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if I == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if J != b {
		goto c
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if K != 2 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if L&1048640 != 0 {
		goto c
	}
	Fn9419(m, f, l1, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
c:
	t = 24
	u = s - t
	if u != 0 {
		s = u
		e = e + t
		goto q
	}
	goto f
	goto f
}
func Fn9572(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, f, j, N, n, O, P, o, g, p, Q, d, e, q, R, k int32
	var r, s, S, t, T, u, v, w, h, x, i, y, z, A, B, C int32
	var D, b, c, E, F, G, H, I, J, K, L int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad int64
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l
	f = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if f == l {
		goto a
	}
	j = l0 + 32
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	if N&2 == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+176))
	if n == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[55]))
	P = *(*int32)(unsafe.Add(a, uint32(O+n)))
	o = P
c:
	g = *(*int32)(unsafe.Add(a, uint32(o)))
	p = g + f<<4
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if Q != 1 {
		goto d
	}
	w = f & 3
	if w != 0 {
		goto e
	}
	C = j
	D = g
f:
	if uint32((f-1)&268435455) < 3 {
		goto a
	}
	b = C
	c = D
g:
	W = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	E = 24
	Y = *(*int64)(unsafe.Add(a, uint32(c+E)))
	*(*int64)(unsafe.Add(a, uint32(b+E))) = Y
	F = 16
	Z = *(*int64)(unsafe.Add(a, uint32(c+F)))
	*(*int64)(unsafe.Add(a, uint32(b+F))) = Z
	G = 40
	aa = *(*int64)(unsafe.Add(a, uint32(c+G)))
	*(*int64)(unsafe.Add(a, uint32(b+G))) = aa
	H = 32
	ab = *(*int64)(unsafe.Add(a, uint32(c+H)))
	*(*int64)(unsafe.Add(a, uint32(b+H))) = ab
	I = 48
	ac = *(*int64)(unsafe.Add(a, uint32(c+I)))
	*(*int64)(unsafe.Add(a, uint32(b+I))) = ac
	J = 56
	ad = *(*int64)(unsafe.Add(a, uint32(c+J)))
	*(*int64)(unsafe.Add(a, uint32(b+J))) = ad
	K = -64
	L = c - K
	if L != p {
		b = b - K
		c = L
		goto g
	}
a:
	return
b:
	o = l1 + 32
	goto c
d:
	d = j
	e = g
h:
	q = 4
	R = *(*int32)(unsafe.Add(a, uint32(e+q)))
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	r = 8
	s = *(*int32)(unsafe.Add(a, uint32(e+r)))
	*(*int32)(unsafe.Add(a, uint32(d+r))) = s
	*(*int32)(unsafe.Add(a, uint32(d+q))) = R
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if s&65280 != 0 {
		goto i
	}
j:
	t = 12
	T = *(*int32)(unsafe.Add(a, uint32(e+t)))
	*(*int32)(unsafe.Add(a, uint32(d+t))) = T
	u = 16
	v = e + u
	if v != p {
		d = d + u
		e = v
		goto h
	}
	goto a
i:
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = S + 1
	goto j
e:
	h = j
	x = w
	i = g
k:
	U = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(h))) = V
	y = 16
	z = h + y
	A = i + y
	B = x - 1
	if B != 0 {
		h = z
		x = B
		i = A
		goto k
	}
	C = z
	D = A
	goto f
}
func Fn9697(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, z, A, B, C, c, d, e, D, f, E, g, F, G, H, h int32
	var t, I, J, K, L, u, N, v, O, i, P, j, Q, k, R, S int32
	var T, l, w, U, V, W, X, n, o, p, Y, q, Z, r, aa, ab int32
	var ac, s, x, ad, ae, af, ag, y, ah, ai int32
	_, _, _ = F, R, aa
	b = 0
	z = m.G0
	m.G0 = z - 32
	A = m.G0
	if A < b {
		goto c
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	switch B - 144 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	v = 1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if O&v != 0 {
		goto f
	}
g:
	Fn9705(m, l0, l1, l2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	ai = m.G0
	m.G0 = ai + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if X == 0 {
		goto b
	}
	n = l1 + 12
	o = b
h:
	if o != 0 {
		goto i
	}
j:
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn9697(m, l0, af, l2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	y = o + 1
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(y) < uint32(ah) {
		n = n + 4
		o = y
		goto h
	}
	goto b
e:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C == 0 {
		goto b
	}
	c = l1 + 12
	d = b
k:
	if d != 0 {
		goto l
	}
m:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn9697(m, l0, K, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	u = d + 1
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(u) < uint32(N) {
		c = c + 4
		d = u
		goto k
	}
	goto b
l:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = D + 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(f) < uint32(E) {
		h = f
		t = e
		goto o
	}
	g = f
p:
	F = Fn11745(m, l0, g, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = g
	t = H
o:
	I = 38
	*(*uint8)(unsafe.Add(a, uint32(h+t+15))) = uint8(I)
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = h
	goto m
n:
	g = 1
	goto p
a:
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i != 0 {
		goto q
	}
	k = v
r:
	R = Fn11745(m, l0, k, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = k
	w = T
s:
	U = 63
	*(*uint8)(unsafe.Add(a, uint32(l+w+15))) = uint8(U)
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = l
	goto g
q:
	P = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = P + 1
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(j) < uint32(Q) {
		l = j
		w = i
		goto s
	}
	k = j
	goto r
i:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p == 0 {
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = Y + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(q) < uint32(Z) {
		s = q
		x = p
		goto u
	}
	r = q
v:
	aa = Fn11745(m, l0, r, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = r
	x = ac
u:
	ad = 124
	*(*uint8)(unsafe.Add(a, uint32(s+x+15))) = uint8(ad)
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = s
	goto j
t:
	r = 1
	goto v
}
func Fn9765(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, w, S, h, T, U, x, y, V, d, z, A, B, C, W, X int32
	var Y, D, Z, aa, E, ab, ac, ad, ae, c, i, j, af, F, k, l int32
	var n, G, H, I, o, J, p, b, ag, ah, K, ai, q, r, L, N int32
	var O, e, P, f, Q, R, s, t, u, v, aj int32
	g = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w&-2 != 2 {
		goto l
	}
	h = l0 - -64
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if T == 6 {
		goto m
	}
	x = 2
	y = Fn9547(m, h, x)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if y != 0 {
		d = y
		goto e
	}
	s = h
	t = 9
	u = 4
	v = x
f:
	Fn9530(m, t, v, 0, u, s)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	return
l:
	Fn9529(m, 2, 3)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		s = g
		t = 1
		u = g
		v = g
		goto f
	}
a:
	return
e:
	if w != 2 {
		goto n
	}
	if l2 == 0 {
		goto b
	}
g:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if X != 6 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	D = Fn10044(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if D != 0 {
		c = D
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
m:
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	d = U
	goto e
i:
	return
h:
	if l2 != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d != i {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
b:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch aa - 6 {
	case 0:
		goto q
	default:
	case 2:
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
n:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if z == 3 {
		goto g
	}
	if z == 2 {
		goto b
	}
	A = 3
	B = l0 + 80
	C = Fn9550(m, B, A)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	switch C {
	case 0:
		goto b
	default:
		goto g
	case 2:
		s = B
		t = 9
		u = C
		v = A
		goto f
	}
r:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	c = ae
	goto h
q:
	if l2 != 0 {
		goto s
	}
	E = 8800563
t:
	Fn11872(m, 8192, E, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, _consts[72]))
	if ac != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
s:
	E = 8800496
	goto t
c:
	b = Fn10043(m, d, 0, 128)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if b == 0 {
		goto u
	}
	if l2 == 0 {
		goto j
	}
	if c != b {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
o:
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if j != af {
		goto c
	}
	F = 16
	k = 0
	if j == k {
		p = k
		goto k
	}
	l = i + F
	n = d + F
	G = j
v:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if H == I {
		goto w
	}
	p = H - I
k:
	if p != 0 {
		goto c
	}
	goto p
w:
	o = 1
	J = G - o
	if J != 0 {
		l = l + o
		n = n + o
		G = J
		goto v
	}
	p = k
	goto k
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
j:
	if c != b {
		goto x
	}
y:
	R = 3
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = R
	goto i
x:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if ah&1 != 0 {
		goto A
	}
	O = c
B:
	e = *(*int32)(unsafe.Add(a, uint32(O)+8))
	P = base.B2i32(e == b)
	if e == b {
		f = P
		goto d
	}
	if e != 0 {
		O = e
		goto B
	}
	f = P
d:
	Q = f
C:
	if Q == 0 {
		R = 2
		goto z
	}
	goto y
A:
	K = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if K == 0 {
		goto D
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+288))
	q = ai
	r = K - 1
E:
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	N = base.B2i32(L == b)
	if L == b {
		f = N
		goto d
	}
	if r != 0 {
		q = q + 4
		r = r - 1
		goto E
	}
	f = N
	goto d
D:
	Q = 0
	goto C
}
func Fn9867(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, c, q, r, s, g, t, u, d, v, h, w, x, i, j int32
	var y, z, k, l, e, f, A, B, C, n, D, E, o, F, G int32
	_ = A
	p = m.G0
	b = p - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c&33554431 == 0 {
		goto b
	}
	if c&16384 != 0 {
		goto c
	}
	if c&131072 != 0 {
		goto d
	}
	if l0 == 0 {
		goto e
	}
	if c&114687 == 1022 {
		goto f
	}
	h = 0
g:
	if h != 0 {
		goto b
	}
	if l0 != 0 {
		goto h
	}
	f = 0
	A = Fn9866(m, f, 124, f, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	Fn11874(m, 64, 9248422, b+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	E = *(*int32)(unsafe.Add(a, _consts[90]))
	if E != 0 {
		goto j
	}
	o = 8653374
k:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	Fn11874(m, 64, 8642240, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	C = *(*int32)(unsafe.Add(a, _consts[90]))
	if C != 0 {
		goto m
	}
	n = 8653374
n:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n
	Fn11874(m, 64, 9248516, b+48)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if l0 == 0 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if q == 1 {
		goto o
	}
p:
	s = *(*int32)(unsafe.Add(a, _consts[90]))
	if s != 0 {
		goto q
	}
	g = 8653374
r:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	Fn11874(m, 64, 8784292, b - -64)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if r == 1 {
		goto l
	}
	goto p
q:
	g = 8880734
	goto r
a:
	return
e:
	u = *(*int32)(unsafe.Add(a, _consts[90]))
	if u != 0 {
		goto s
	}
	d = 8653374
t:
	if c&2 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	Fn11874(m, 64, 8784250, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	d = 8880734
	goto t
f:
	h = l0
	goto g
h:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if w == 1 {
		goto u
	}
v:
	i = 0
	j = Fn9866(m, i, 124, l0, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if z != 1 {
		goto b
	}
	k = 2
	*(*uint8)(unsafe.Add(a, uint32(j)+27)) = uint8(k)
	l = *(*int32)(unsafe.Add(a, _consts[91]))
	e = *(*int32)(unsafe.Add(a, uint32(l)+44))
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = e + 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	goto b
u:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if int32(uint32(c)>>(uint(x)%32))&1 != 0 {
		goto b
	}
	goto v
m:
	n = 8880734
	goto n
j:
	o = 8880734
	goto k
}
func Fn10625(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn11655(m, h)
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
	Fn9443(m, d)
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
	Fn11804(m, W)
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
	Fn10104(m, c, k, l, q)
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
	L = *(*int32)(unsafe.Add(a, _consts[72]))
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
	Fn9486(m, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10827(m *base.Module, l0 int32, l1 int32) int32 {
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
	W = *(*int32)(unsafe.Add(a, _consts[72]))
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
	Fn11804(m, ag)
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
	Fn9443(m, F)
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
	o = Fn9548(m, d+16, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if o != 0 {
		goto o
	}
	Fn11805(m, d+16)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	goto i
l:
	Fn11872(m, 8192, 8912652, 0)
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
	N = *(*int32)(unsafe.Add(a, _consts[72]))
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
	Fn11805(m, d+16)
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
		u = 8710982
	}
G:
	b = u
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	Fn11880(m, 8681463, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	goto k
E:
	u = 8705109
	goto G
s:
	b = 8780740
	goto a
r:
	b = 8800673
	goto a
z:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	b = 8493992
	goto a
D:
	b = 8896023
	goto a
C:
	b = 8891287
	goto a
w:
	b = 8414685
	goto a
B:
	b = 8839066
	goto a
A:
	b = 8839331
	goto a
y:
	b = 8869551
	goto a
v:
	b = 8758555
	goto a
u:
	b = 8494133
	goto a
t:
	b = 8459864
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
func Fn10915(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, i, r, j, k, e, s, t, u, v, w, x, y, z, A int32
	var B, C, D, c, E, F, G, f, H, I, g, l, J, K, L, n int32
	var o, N, O, P, p int32
	var h, Q, q float64
	_ = K
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = d
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if i != 10 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	b = C + 8
	goto d
a:
	E = *(*int32)(unsafe.Add(a, _consts[72]))
	if E != 0 {
		goto f
	}
	if c != 0 {
		goto g
	}
	p = l1 + 28
h:
	return p
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	c = base.B2i32(D != 0)
	goto a
e:
	switch i - 3 {
	case 0:
		goto b
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	default:
	}
o:
	c = 0
	goto a
n:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	c = base.B2i32(B != 0)
	goto a
p:
	y = Fn11669(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	c = y
	goto a
b:
	c = 1
	goto a
m:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)+72))
	if x != 3283 {
		goto p
	}
	goto b
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+24))
	c = base.B2i32(u != 0)
	goto a
k:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if 1 < uint32(k) {
		goto b
	}
	e = 0
	if k == e {
		c = e
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if s != 48 {
		goto b
	}
	c = e
	goto a
j:
	h = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(h, h) != 0 {
		goto q
	}
	q = h
r:
	if base.F64_ne(q, float64(0)) != 0 {
		goto b
	}
	goto o
q:
	Fn11645(m, 18)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		Q = *(*float64)(unsafe.Add(a, uint32(b)))
		q = Q
		goto r
	}
c:
	return 0
f:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+F)+8)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	return G
g:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + I
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	if l&65280 != 0 {
		goto s
	}
t:
	K = 25493620
	L = *(*int32)(unsafe.Add(a, _consts[92]))
	n = L - 1
	*(*int32)(unsafe.Add(a, _consts[92])) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if n == 0 {
		goto u
	}
v:
	N = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if N != 1 {
		p = o
		goto h
	}
	O = Fn10127(m, l0, o)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	return O
s:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
	goto t
u:
	*(*int32)(unsafe.Add(a, _consts[92])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto v
}
func Fn10935(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, v, w, x, y, z, A, B, C, d, j, D, k, e, l, E int32
	var n, f, F, o, p, q, G, H, g, r, I, c, h, J, i, K int32
	var L, s, t, N, O, P, u int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if v&2 != 0 {
		goto d
	}
	Fn11805(m, b+56)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn11805(m, b+72)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A)+5)))
	if B&16 != 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	if n&65280 == 0 {
		goto b
	}
	f = l
f:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = F + 1
b:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = l0 + o
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if q == 0 {
		goto g
	}
	g = p
	r = q
h:
	if r&255 == 10 {
		goto i
	}
	c = g
j:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	if i&65280 != 0 {
		goto k
	}
	s = i
l:
	if s&255 != 4 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t <= N {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
c:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if O != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	return 1
d:
	w = Fn10932(m, l0, l1)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		return w
	}
a:
	return 0
e:
	Fn11872(m, 8, 8871852, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	if k&65280 != 0 {
		f = j
		goto f
	}
	goto b
g:
	Fn10105(m, o, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	g = 25638056
	r = H
	goto h
i:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	c = I + 8
	goto j
k:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = K + 1
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	s = L
	goto l
m:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = l0 + P
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 1
	goto n
}
func Fn11047(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, _consts[72]))
	if z != 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, _consts[95]))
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
	Fn11804(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
c:
	S = 25493620
	T = *(*int32)(unsafe.Add(a, _consts[92]))
	p = T - 1
	*(*int32)(unsafe.Add(a, _consts[92])) = p
	if p == 0 {
		goto k
	}
l:
	U = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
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
	Fn10105(m, c, l0)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		b = 25638056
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
	Fn11804(m, E)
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
	*(*int32)(unsafe.Add(a, _consts[92])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto l
m:
	Fn10114(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn11247(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, s, t, b, u, e, v, w, x, y, f, z, A, l, c, B int32
	var C, D, E, g, F, G, n, d, H, I, J, K, h, L, N, o int32
	var i, O, P, Q, R, j, S, p, T, U, k, V, W, X, Y, q int32
	var Z int32
	var aa, ab, ac int64
	r = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if r == 0 {
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+196)))
	if U&1 != 0 {
		goto c
	}
	V = 25639280
	W = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[97])) = W
	X = Fn11230(m, V, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	Z = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (Z - q) >> 4
	return X
b:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s)+6)))
	if t&64 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = l0 + 56
		*(*int32)(unsafe.Add(a, uint32(l2))) = 3
		return 0
	}
	b = 25639280
	u = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[97])) = u
	e = *(*int32)(unsafe.Add(a, _consts[97]))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+65)))
	if v != 0 {
		goto d
	}
	c = e
e:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+81)))
	if B != 0 {
		goto f
	}
	d = c
g:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+97)))
	if H != 0 {
		goto h
	}
	i = d
i:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	P = *(*int32)(unsafe.Add(a, _consts[98]))
	if P == i {
		goto j
	}
	j = i
k:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(j))) = O - 48
	S = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[97])) = S + 16
	p = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	T = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (T - p) >> 4
	return 0
d:
	w = *(*int32)(unsafe.Add(a, _consts[98]))
	if w == e {
		goto l
	}
	f = e
m:
	aa = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(f))) = aa
	A = *(*int32)(unsafe.Add(a, _consts[97]))
	l = A + 16
	*(*int32)(unsafe.Add(a, _consts[97])) = l
	c = l
	goto e
l:
	Fn11225(m, b)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		y = *(*int32)(unsafe.Add(a, _consts[97]))
		f = y
		goto m
	}
a:
	return 0
f:
	C = *(*int32)(unsafe.Add(a, _consts[98]))
	if C == c {
		goto n
	}
	g = c
o:
	ab = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(g))) = ab
	G = *(*int32)(unsafe.Add(a, _consts[97]))
	n = G + 16
	*(*int32)(unsafe.Add(a, _consts[97])) = n
	d = n
	goto g
n:
	Fn11225(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[97]))
	g = E
	goto o
h:
	I = *(*int32)(unsafe.Add(a, _consts[98]))
	if I == d {
		goto p
	}
	h = d
q:
	ac = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(h))) = ac
	N = *(*int32)(unsafe.Add(a, _consts[97]))
	o = N + 16
	*(*int32)(unsafe.Add(a, _consts[97])) = o
	i = o
	goto i
p:
	Fn11225(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[97]))
	h = K
	goto q
j:
	Fn11225(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, _consts[97]))
	j = R
	goto k
c:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	return k
}
func Fn11298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, b, y, z, A, ad, ae, af, ag, ah, ai, aj, ak, e, B, C int32
	var D, i, c, E, d, al, j, F, am, k, G, an, l, H, ao, n int32
	var I, ap, o, J, aq, K, L, ar, N, h, O, as, at, au, P, av int32
	var Q, R, p, aw, q, ax, r, s, t, S, T, U, u, V, v, W int32
	var ay, az, aA, aB, w, X, aC, Y, Z, aD, aE, aa, aF, aG, aH, aI int32
	var f, g, ab, aJ, aK, aL, aM, ac, aN, aO, aP int32
	var aQ int64
	_, _ = at, aA
	x = 5381
	if 8 <= uint32(l2) {
		goto l
	}
	c = l1
	E = l2
	d = x
m:
	switch E - 1 {
	case 0:
		K = c
		L = d
		goto e
	case 1:
		o = c
		J = d
		goto f
	case 2:
		n = c
		I = d
		goto g
	case 3:
		l = c
		H = d
		goto h
	case 4:
		k = c
		G = d
		goto i
	case 5:
		j = c
		F = d
		goto j
	case 6:
		goto n
	default:
		N = d
	}
o:
	h = N | -2147483648
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if O&12 != 0 {
		goto p
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(P+(av|h)<<2)))
	if Q == -1 {
		goto c
	}
	R = Q
q:
	p = R + P
	aw = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aw != h {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if q == 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if ax != l2 {
		goto a
	}
	r = 0
	if l2 == r {
		v = r
		goto k
	}
	s = q + 16
	t = l1
	S = l2
r:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if T == U {
		goto s
	}
	v = T - U
k:
	if v != 0 {
		goto a
	}
	return 0
l:
	b = l1
	y = l2
	z = x
t:
	A = 7
	ad = int32(*(*int8)(unsafe.Add(a, uint32(b+A))))
	ae = int32(*(*int8)(unsafe.Add(a, uint32(b+6))))
	af = int32(*(*int8)(unsafe.Add(a, uint32(b+5))))
	ag = int32(*(*int8)(unsafe.Add(a, uint32(b+4))))
	ah = int32(*(*int8)(unsafe.Add(a, uint32(b+3))))
	ai = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	aj = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	ak = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	e = 33
	B = ad + (ae+(af+(ag+(ah+(ai+(aj+(ak+z*e)*e)*e)*e)*e)*e)*e)*e
	C = 8
	D = b + C
	i = y - C
	if uint32(A) < uint32(i) {
		b = D
		y = i
		z = B
		goto t
	}
	c = D
	E = i
	d = B
	goto m
e:
	ar = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	N = ar + L*33
	goto o
f:
	aq = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	K = o + 1
	L = aq + J*33
	goto e
g:
	ap = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	o = n + 1
	J = ap + I*33
	goto f
h:
	ao = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	n = l + 1
	I = ao + H*33
	goto g
i:
	an = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	l = k + 1
	H = an + G*33
	goto h
j:
	am = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	k = j + 1
	G = am + F*33
	goto i
n:
	al = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	j = c + 1
	F = al + d*33
	goto j
d:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	X = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w + X
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aC + X
	Y = 24
	Z = l2&-8 + Y
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = aE & 128
	if aa != 0 {
		goto u
	}
	aH = Fn9490(m, Z)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	f = aH
v:
	g = w*Y + aD
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aa | 22
	ab = f + 16
	if l2 != 0 {
		goto w
	}
x:
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+ab))) = uint8(aJ)
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = h
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aK & -17
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	aL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aL
	*(*int64)(unsafe.Add(a, uint32(g))) = aQ
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ac = (aM | h) << 2
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(ac+aN)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(aP+ac))) = w * 24
	return g
c:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(ay) < uint32(az) {
		goto d
	}
	aA = Fn11295(m, l0, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	goto d
p:
	if O&8 != 0 {
		goto y
	}
	at = Fn11274(m, l0, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	goto c
y:
	Fn11272(m, l0)
	a = m.M
	as = m.ExcPending
	if as == 0 {
		goto d
	}
b:
	return 0
a:
	W = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if W != -1 {
		R = W
		goto q
	}
	goto c
s:
	u = 1
	V = S - u
	if V != 0 {
		s = s + u
		t = t + u
		S = V
		goto r
	}
	v = r
	goto k
u:
	aF = Fn9441(m, Z)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	f = aF
	goto v
w:
	base.MemoryCopy(m, ab, l1, l2)
	goto x
}
func Fn11664(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, c, K, L, b, N, O, d, P, Q, q, r, i, s, R, j int32
	var t, u, S, v, o, g, T, U, V, w, W, X, Y, Z, aa, x int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, y, e, h, am, an int32
	var z, A, k, B, ao, l, C, D, ap, E, p, n, aq, ar, as, at int32
	var f int32
	var F, au, av, G, H, aw, ax, I float64
	var ay, az, aA int64
	J = m.G0
	c = J - 48
	m.G0 = c
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if K == 10 {
		goto m
	}
	b = l1
n:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if N == 10 {
		goto o
	}
	d = l2
p:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	q = P | Q<<4&240
	if q != 68 {
		goto q
	}
	r = 1
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	switch i + r {
	case 0:
		goto r
	case 1:
		o = r
		goto h
	default:
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	j = R
s:
	t = base.I32_div_s(j, i)
	if j == t*i {
		goto t
	}
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_div(base.F64_convert_i32_s(j), base.F64_convert_i32_s(i))
c:
	v = 5
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	o = 0
h:
	g = o
f:
	if g == 0 {
		f = g
		goto b
	}
	if g == 1 {
		goto i
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if T != 8 {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+20))
	w = *(*int32)(unsafe.Add(a, uint32(V)+92))
	if w == 0 {
		goto j
	}
	W = m.T0[w].(func(*base.Module, int32, int32, int32, int32) int32)(m, 4, l0, b, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto d
	}
	f = 0
b:
	m.G0 = c + 48
	return f
m:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = L + 8
	goto n
o:
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = O + 8
	goto p
v:
	G = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_eq(G, float64(0)) != 0 {
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_div(base.F64_convert_i32_s(S), G)
	goto c
x:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if u == 0 {
		goto y
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_div(av, base.F64_convert_i32_s(u))
	goto c
z:
	F = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_eq(F, float64(0)) != 0 {
		goto A
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_div(au, F)
	goto c
q:
	switch q - 69 {
	case 0:
		goto v
	default:
		o = 2
		goto h
	case 15:
		goto x
	case 16:
		goto z
	}
r:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if s != -2147483648 {
		j = s
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4746794007248502784
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	v = 4
	goto u
A:
	g = 1
	goto f
y:
	g = 1
	goto f
w:
	g = 1
	goto f
i:
	if l0 != b {
		goto B
	}
C:
	as = *(*int32)(unsafe.Add(a, _consts[99]))
	Fn11878(m, as, 8633463, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	f = -1
	goto b
d:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ad&254 == 4 {
		goto D
	}
	af = Fn11658(m, b, c+16)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == -1 {
		goto E
	}
F:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ah&254 == 4 {
		goto G
	}
	aj = Fn11658(m, d, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != -1 {
		goto k
	}
E:
	Fn11659(m, 9216739, b, d)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	y = -1
	if l0 == b {
		f = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	f = y
	goto b
j:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if Y != 8 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	x = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	if x == 0 {
		goto d
	}
	ab = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, 4, l0, b, d)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto d
	}
	f = 0
	goto b
a:
	return 0
k:
	e = c + 32
	h = c + 16
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	z = am | an<<4&240
	if z != 68 {
		goto H
	}
	A = 1
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	switch k + A {
	case 0:
		goto I
	case 1:
		p = A
		goto l
	default:
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	l = ao
J:
	C = base.I32_div_s(l, k)
	if l == C*k {
		goto K
	}
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_div(base.F64_convert_i32_s(l), base.F64_convert_i32_s(k))
e:
	E = 5
L:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = E
	p = 0
l:
	n = p
g:
	if n != 0 {
		goto i
	}
	if l0 == b {
		goto M
	}
N:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ar
	aA = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aA
	f = 0
	goto b
D:
	ay = *(*int64)(unsafe.Add(a, uint32(b)))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ae
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ay
	goto F
G:
	az = *(*int64)(unsafe.Add(a, uint32(d)))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(c))) = az
	goto k
O:
	I = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_eq(I, float64(0)) != 0 {
		goto P
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_div(base.F64_convert_i32_s(ap), I)
	goto e
Q:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if D == 0 {
		goto R
	}
	ax = *(*float64)(unsafe.Add(a, uint32(h)))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_div(ax, base.F64_convert_i32_s(D))
	goto e
S:
	H = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_eq(H, float64(0)) != 0 {
		goto T
	}
	aw = *(*float64)(unsafe.Add(a, uint32(h)))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_div(aw, H)
	goto e
H:
	switch z - 69 {
	case 0:
		goto O
	default:
		p = 2
		goto l
	case 15:
		goto Q
	case 16:
		goto S
	}
I:
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if B != -2147483648 {
		l = B
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 4746794007248502784
	goto e
K:
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	E = 4
	goto L
T:
	n = 1
	goto g
R:
	n = 1
	goto g
P:
	n = 1
	goto g
M:
	Fn11805(m, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto N
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto C
}
func Fn11669(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, c, f, g, h, i, j, k, l, n, d int32
	e = m.G0
	b = e - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g = *(*int32)(unsafe.Add(a, uint32(f)+72))
	h = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, c, b+16, 18)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	Fn11872(m, 4096, 8705050, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = 0
c:
	m.G0 = b + 32
	return d
a:
	return 0
b:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	d = base.B2i32(j == 3)
	goto c
}
func Fn11712(m *base.Module, l0 int32, l1 int32) int32 {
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
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[81]))))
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
	E = Fn9490(m, p)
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
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[81]))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(J)
	v = 1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f+v))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[81]))))
	*(*uint8)(unsafe.Add(a, uint32(e+v))) = uint8(L)
	w = 2
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f+w))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[81]))))
	*(*uint8)(unsafe.Add(a, uint32(e+w))) = uint8(O)
	x = 3
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f+x))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[81]))))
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
	C = Fn9441(m, p)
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
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[81]))))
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
func Fn12306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, h, i, aH, k, J, K, L, N, O, l, P, Q, n, R, S int32
	var T, U, j, o, V, W, p, X, Y, q, Z, aa, ab, ac, ad, ae int32
	var af, r, s, t, ag, ah, ai, u, aj, aI, v, ak, w, al, x, am int32
	var c, an, aJ, aK, aL, aM, y, aN, aO, ao, d, z, ap, A, B, b int32
	var aP, aq, aQ, aR, aS, ar, aT, aU, as, aV, aW, at, aX, aY, au, av int32
	var aw, C, ax, D, E, e, F, ay, az, G, aA, aB, aC, H, f, aZ int32
	var aD, I, aE, aF, a0, g int32
	var a1, a2 int64
	aG = m.G0
	h = aG - 16
	m.G0 = h
	i = -1
	if l0 == 0 {
		g = i
		goto a
	}
	if l1 == 0 {
		g = i
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aH == 0 {
		g = i
		goto a
	}
	k = 0
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = base.I32_rotl(J, int32(15))
	L = J ^ 15104
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if N == k {
		goto k
	}
	O = L
	l = 0
	P = K
	Q = N
l:
	n = (O + Q) * 9
	R = base.I32_rotl(n+P, int32(7)) * 5
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1+l))))
	if S != 0 {
		O = n
		l = l + 1
		P = R
		Q = S
		goto l
	}
	T = n
	U = R
m:
	j = T * 9
	o = base.I32_rotl(U+j, int32(7)) * 5
	if l2 == 0 {
		ad = j
		ae = o
		goto n
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if V == 0 {
		goto o
	}
	W = j
	p = 0
	X = o
	Y = V
p:
	q = (W + Y) * 9
	Z = base.I32_rotl(q+X, int32(7)) * 5
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l2+1+p))))
	if aa != 0 {
		W = q
		p = p + 1
		X = Z
		Y = aa
		goto p
	}
	ab = q
	ac = Z
q:
	ad = ab
	ae = ac
n:
	af = ad * 9
	r = base.I32_rotl(ae+af, int32(7)) * 5
	s = af ^ r + base.I32_rotl(r, int32(14))
	t = s ^ r + base.I32_rotl(s, int32(26))
	ag = t ^ s + base.I32_rotl(t, int32(5))
	ah = ag ^ t + base.I32_rotl(ag, int32(24))
	ai = h + 12
	u = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = aI - 1
	ak = v & ah
	w = aj + ak*20
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	if al == u {
		goto r
	}
	x = 0
	am = al
	c = w
s:
	if am != ah|-2147483648 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aJ == 0 {
		goto d
	}
	if l1 != an {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aK != l2 {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aL == k {
		goto e
	}
d:
	aM = Fn28015(m, an, l1)
	a = m.M
	if aM != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l2 == 0 {
		goto f
	}
	if y == 0 {
		goto f
	}
	aN = Fn28015(m, y, l2)
	a = m.M
	if aN == 0 {
		goto g
	}
b:
	ao = x + (ak + 1)
	if ao&v != 0 {
		goto t
	}
	d = aj
u:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if z == 0 {
		A = d
		B = u
		goto h
	}
	ap = x + 1
	if uint32(ap) <= uint32((ao-z)&v) {
		x = ap
		am = z
		c = d
		goto s
	}
	A = d
	B = u
h:
	*(*int32)(unsafe.Add(a, uint32(ai))) = B
	b = A
v:
	aP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aP == 0 {
		g = i
		goto a
	}
	if l3 == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aq == 0 {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.T0[l3].(func(*base.Module, int32, int32))(m, aq, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto c
	}
i:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aS != 0 {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ar != 0 {
		goto w
	}
x:
	as = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if as != 0 {
		goto y
	}
z:
	at = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if at == 0 {
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[aX].(func(*base.Module, int32))(m, at)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto c
	}
j:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = 1
	aw = au - av
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	ax = base.I32_div_s(b-C, int32(20))
	D = ax + av
	E = ax ^ -1
	e = b
A:
	if D&aw != 0 {
		goto B
	}
	F = C
C:
	ay = *(*int32)(unsafe.Add(a, uint32(F)))
	if ay != 0 {
		goto D
	}
E:
	G = b + 20
	if uint32(e) < uint32(b) {
		goto F
	}
	aD = G
	I = b
G:
	aE = e - I
	if aE != 0 {
		goto H
	}
I:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a0 - 1
	g = aF
a:
	m.G0 = h + 16
	return g
k:
	T = L
	U = K
	goto m
o:
	ab = j
	ac = o
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	b = w
	goto v
e:
	A = c
	B = 1
	goto h
g:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k|aO != 0 {
		goto b
	}
	goto e
f:
	if l2|y != 0 {
		goto b
	}
	goto g
t:
	d = c + 20
	goto u
c:
	return 0
w:
	aT = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[aT].(func(*base.Module, int32))(m, ar)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto c
	}
	goto x
y:
	aV = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[aV].(func(*base.Module, int32))(m, as)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto c
	}
	goto z
B:
	F = e + 20
	goto C
D:
	az = 1
	if aw&(ay+E) != 0 {
		D = D + az
		E = E - az
		e = F
		goto A
	}
	goto E
F:
	aA = C + au*20
	aB = aA - G
	if aB != 0 {
		goto J
	}
K:
	aC = 20
	H = aA - aC
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = aZ
	a1 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(H))) = a2
	aD = f + aC
	I = f
	goto G
J:
	base.MemoryCopy(m, b, G, aB)
	goto K
H:
	base.MemoryCopy(m, I, aD, aE)
	goto I
}
func Fn12384(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, v, w, j, x, y, k, c, l, z, n, o, A, B, C, d int32
	var D, E, F, G, p, H, q, r, e, I, s, J, f, g, h, K int32
	var L, t, u, N, O, i, P, Q, R, S int32
	b = Fn12423(m)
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
	Q = Fn12383(m, b, i)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn12422(m, b)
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
	Fn12222(m, k, 0)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = 0
o:
	goto i
p:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(y)+72)) = 8834
	goto q
b:
	N = Fn12411(m, b, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	i = N
	goto m
j:
	C = *(*int32)(unsafe.Add(a, uint32(b)+360))
	d = Fn12660(m, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	E = Fn12655(m, d, 0, int32(uint32(C)>>21)&8)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto r
	}
	p = Fn12414(m, d, l0)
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
	Fn12269(m, g, f, K, 1, b+384)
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
	Fn12661(m, d)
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
	Fn12422(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return 0
}
func Fn12612(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, B, C, j, D, b, E, k, e, g, l, n, F, d, G, o int32
	var H, I, J, f, p, K, L, N, O, P, h, q, r, s, Q, t int32
	var u, R, v, w, S, x, y, T, z, U, A, V int32
	var c, W int64
	i = 0
	B = m.G0
	m.G0 = B - 32
	C = m.G0
	if C < i {
		goto e
	}
	j = 0
	D = *(*int32)(unsafe.Add(a, _consts[100]))
	b = m.T0[D].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if b != 0 {
		goto f
	}
	z = j
g:
	A = z
h:
	V = m.G0
	m.G0 = V + 32
	return A
e:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn12610(m, b)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		A = 0
		goto h
	}
a:
	return 0
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16
	W = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	k = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if k != 0 {
		goto i
	}
j:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if r != 0 {
		goto k
	}
l:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if t != 0 {
		goto m
	}
n:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if v != 0 {
		goto o
	}
p:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if x != 0 {
		goto q
	}
c:
	z = b
	goto g
i:
	e = j
	g = k
	l = i
r:
	n = *(*int32)(unsafe.Add(a, uint32(g)+4))
	F = *(*int32)(unsafe.Add(a, _consts[100]))
	d = m.T0[F].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if d != 0 {
		goto s
	}
t:
	if e != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h
	goto j
d:
	if e != 0 {
		goto x
	}
	h = d
y:
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if q != 0 {
		e = h
		g = q
		l = d
		goto r
	}
	goto w
s:
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	if n == 0 {
		goto d
	}
	o = Fn12689(m, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	if o != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[I].(func(*base.Module, int32))(m, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto t
u:
	f = e
z:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	K = *(*int32)(unsafe.Add(a, uint32(f)+4))
	L = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[L].(func(*base.Module, int32))(m, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[O].(func(*base.Module, int32))(m, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if p != 0 {
		f = p
		goto z
	}
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	h = e
	goto y
k:
	s = Fn12689(m, r)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	if s == 0 {
		goto b
	}
	goto l
m:
	u = Fn12689(m, t)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	if u == 0 {
		goto b
	}
	goto n
o:
	w = Fn12689(m, v)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	if w == 0 {
		goto b
	}
	goto p
q:
	y = Fn12689(m, x)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	if y == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn12998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	S = Fn12689(m, 9299373)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn12703(m, S, 8434405)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	o = Fn12703(m, U, 9344683)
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
	Z = *(*int32)(unsafe.Add(a, _consts[8]))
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
	Fn12997(m, l0, 2, w, f, f, o, 8657721, f, f, f)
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
	d = Fn12465(m, l3, b+12)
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
	aF = Fn12692(m, K, aE)
	a = m.M
	if aF != 0 {
		goto w
	}
x:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	aI = Fn12304(m, aH)
	a = m.M
	if aI < 2 {
		goto y
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	N = Fn12297(m, aJ, 9274019)
	a = m.M
	if N == 0 {
		u = 0
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(N)+52))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+44))
	aM = Fn12297(m, aL, l3)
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
	i = Fn12324(m, g, -1, h)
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
	p = Fn12324(m, z, -1, y)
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
	aR = Fn12689(m, l3)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	O = Fn13159(m, aR, 0)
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
	aP = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[aP].(func(*base.Module, int32))(m, d)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto k
F:
	aN = *(*int32)(unsafe.Add(a, _consts[8]))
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
	D = Fn12546(m, l2, k)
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
	aj = *(*int32)(unsafe.Add(a, _consts[8]))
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
	am = Fn12692(m, e, al)
	a = m.M
	if am != 0 {
		goto M
	}
N:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	ap = Fn12304(m, ao)
	a = m.M
	if ap < 2 {
		goto O
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if e != 0 {
		goto P
	}
	F = 9274019
Q:
	G = Fn12297(m, aq, F)
	a = m.M
	if G == 0 {
		s = 0
		goto n
	}
	ar = *(*int32)(unsafe.Add(a, uint32(G)+52))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+44))
	at = Fn12297(m, as, d)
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
	au = Fn12689(m, d)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = Fn12689(m, e)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	I = Fn13159(m, au, aw)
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
	aA = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[aA].(func(*base.Module, int32))(m, az)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[aC].(func(*base.Module, int32))(m, d)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	c = t
	goto b
G:
	ae = Fn12999(m, l0, k)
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
	E = Fn12297(m, an, d)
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
	L = Fn12297(m, aG, l3)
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
func Fn13144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	B = *(*int32)(unsafe.Add(a, _consts[100]))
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
	G = *(*int32)(unsafe.Add(a, _consts[100]))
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
	Fn12269(m, g, g, g, 17, g)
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
	Fn12789(m, s)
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
	N = *(*int32)(unsafe.Add(a, _consts[8]))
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
	K = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[K].(func(*base.Module, int32))(m, y)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto s
o:
	Fn12994(m, l0, 8492508, 8434360)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return -1
}
func Fn13148(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var v, c, j, w, e, f, x, y, z, k, l, g, A, h, n, d int32
	var o, b, B, C, D, E, p, F, G, H, I, J, K, L, N, i int32
	var q, O, P, r, Q, R, s, S, t, u, T int32
	v = m.G0
	c = v - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	j = Fn12689(m, 9007856)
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
	u = Fn12703(m, t, 9007719)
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
	y = Fn12703(m, x, 9273729)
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
	D = Fn13139(m, l, 3, c+12, 1)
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
	Fn12994(m, l0, 8870670, 8783218)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = Fn12703(m, K, 9139163)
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
	q = 9273729
k:
	O = Fn12703(m, i, q)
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
	B = Fn13139(m, l, b, c+12, 0)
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
	H = Fn12703(m, F, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	i = H
	goto i
j:
	q = 9299650
	goto k
l:
	Q = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[Q].(func(*base.Module, int32))(m, r)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto m
}
func Fn13214(m *base.Module, l0 int32) {
	a := m.M
	var g, h, z, c, i, A, B, C, D, E, F, G, j, H, I, k int32
	var J, K, l, e, n, o, L, b, p, N, O, q, P, Q, r, R int32
	var S, T, U, V, f, s, t, W, X, u, Y, d, v, Z, aa, ab int32
	var ac, ad, ae, af, ag, w, ah, ai, x, aj, ak, y, al, am, an int32
	g = 0
	if l0 != 0 {
		goto c
	}
d:
	return
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h != 0 {
		goto e
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 < l {
		goto g
	}
h:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if t != 0 {
		goto i
	}
j:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if u != 0 {
		goto k
	}
l:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if y != 0 {
		goto m
	}
b:
	am = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[am].(func(*base.Module, int32))(m, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto d
e:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 0 < z {
		goto n
	}
	k = h
o:
	J = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[J].(func(*base.Module, int32))(m, k)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto f
n:
	c = 4
	i = g
p:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	B = *(*int32)(unsafe.Add(a, uint32(A+c-4)))
	Fn12484(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	E = *(*int32)(unsafe.Add(a, uint32(D+c)))
	F = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[F].(func(*base.Module, int32))(m, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = i + 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j < H {
		c = c + 12
		i = j
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	k = I
	goto o
a:
	return
g:
	e = 0
	n = l
	o = g
q:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = *(*int32)(unsafe.Add(a, uint32(L+e)))
	if b != 0 {
		goto r
	}
	f = n
s:
	s = o + 1
	if s < f {
		e = e + 4
		n = f
		o = s
		goto q
	}
	goto h
r:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p != 0 {
		goto t
	}
u:
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if q != 0 {
		goto v
	}
w:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if r != 0 {
		goto x
	}
y:
	T = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[T].(func(*base.Module, int32))(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = V
	goto s
t:
	N = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[N].(func(*base.Module, int32))(m, p)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto u
v:
	P = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[P].(func(*base.Module, int32))(m, q)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto w
x:
	R = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[R].(func(*base.Module, int32))(m, r)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto y
i:
	W = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[W].(func(*base.Module, int32))(m, t)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto j
k:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if 0 < Y {
		goto z
	}
	x = u
A:
	aj = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[aj].(func(*base.Module, int32))(m, x)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto l
z:
	d = 4
	v = 0
B:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+d-4)))
	ab = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[ab].(func(*base.Module, int32))(m, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+d)))
	af = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[af].(func(*base.Module, int32))(m, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	w = v + 1
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w < ah {
		d = d + 8
		v = w
		goto B
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	x = ai
	goto A
m:
	Fn13254(m, y)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13708(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, C, g, D, n, E, F, o, G, H, I, J, p, q, r, s int32
	var K, L, j, t, k, N, O, P, u, Q, R, S, T, v, w, x int32
	var d, l, U, h, e, i, V, W, X, f, Y, Z, aa, y, z, ab int32
	var ac, ad, A, B, ae, af, ag, ah, b int32
	c = 0
	C = m.G0
	g = C - 16
	m.G0 = g
	if l2 == c {
		b = c
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if D == 0 {
		b = c
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = *(*int32)(unsafe.Add(a, uint32(n)+116))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E)+40)))
	if F&8 != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o < 772 {
		goto g
	}
	if o == 65536 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if G == 116 {
		b = c
		goto a
	}
g:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if H != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if I < 772 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if J == 116 {
		b = c
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if 10 < uint32(p) {
		goto c
	}
	if int32(1)<<(uint(p)%32)&1027 != 0 {
		b = c
		goto a
	}
c:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if 8 < uint32(r) {
		goto l
	}
	s = Fn13492(m, r, q)
	a = m.M
	if s == 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(q)+1012))
	L = *(*int32)(unsafe.Add(a, uint32(s)+4))
	j = base.B2i32(K&L != 0)
h:
	if j != 0 {
		b = c
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if base.B2i32(2 <= uint32(t-979))&base.B2i32(t != 811) != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if N != 0 {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if Q != 65536 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	if R < 772 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if 771 < S {
		b = c
		goto a
	}
	if l0 == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	if T != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+1000))
	if v != 0 {
		d = v
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if w == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if x != 0 {
		d = x
		goto i
	}
d:
	d = 0
i:
	if d == 0 {
		b = c
		goto a
	}
	l = 0
	if d == l {
		goto o
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	h = U
p:
	if h <= 0 {
		z = l
		goto j
	}
	e = l
q:
	i = 0
	if d == i {
		f = i
		goto e
	}
	if e < 0 {
		f = i
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if V <= e {
		f = i
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W+e<<2)))
	f = X
e:
	Y = Fn13716(m, l0, f, 65537, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto f
	}
	if Y == 0 {
		goto r
	}
k:
	y = e + 1
	if h != y {
		e = y
		goto q
	}
	b = 0
a:
	m.G0 = g + 16
	return b
l:
	j = 0
	goto h
m:
	j = 1
	goto h
b:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = Fn13713(m, ab, l2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto f
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+8)))
	B = 8
	ae = A<<(uint(B)%32) | int32(uint32(A)>>(uint(B)%32))
	*(*uint16)(unsafe.Add(a, uint32(g)+14)) = uint16(ae)
	af = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	ag = Fn13489(m, l0, l1, ac, af, g+14)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto f
	}
	b = ag
	goto a
n:
	O = *(*int32)(unsafe.Add(a, uint32(k)+116))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+40)))
	if P&8 != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if u < 772 {
		goto b
	}
	if u == 65536 {
		goto b
	}
	b = c
	goto a
j:
	if z == h {
		b = 0
		goto a
	}
	goto b
o:
	h = -1
	goto p
f:
	return 0
r:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	if aa&528 != 0 {
		z = e
		goto j
	}
	goto k
	goto k
}
func Fn13922(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var v, b, l, w, x, n, y, z, e, o, A, p, q, f, g, r int32
	var d, B, C, h, D, E, F, G, H, I, J, K, i, L, N, O int32
	var P, j, Q, s, R, S, t, T, k, U, u, c int32
	v = m.G0
	b = v - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	if w != 0 {
		goto c
	}
d:
	n = *(*int32)(unsafe.Add(a, uint32(l)+444))
	if n == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = q
	g = p
f:
	if f == 0 {
		goto g
	}
	r = f - 1
	d = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32(d) <= uint32(r) {
		goto h
	}
i:
	Fn15026(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15027(m, 8976935, 1890, 8793527)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = 0
	Fn13998(m, l0, 50, 110, h, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = h
b:
	m.G0 = b + 16
	return c
c:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if x != 0 {
		c = 1
		goto b
	}
	goto d
e:
	Fn15026(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15027(m, 8976935, 1912, 8643185)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = 0
	o = 110
	Fn13998(m, l0, o, o, e, e)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		c = e
		goto b
	}
a:
	return 0
g:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	F = *(*int32)(unsafe.Add(a, uint32(l)+448))
	G = m.T0[n].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, E, b+12, b+11, p, q, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto j
	}
k:
	Fn15026(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn15027(m, 8976935, 1928, 8643185)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	i = 0
	Fn13998(m, l0, 40, 110, i, i)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = i
	goto b
h:
	if d != 0 {
		f = r - d
		g = d + g + 1
		goto f
	}
	goto i
l:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+2216))
	Fn15908(m, N, 8976935, 1936)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	j = Fn15905(m, P, 8976935, 1937)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2216)) = j
	if j == 0 {
		goto m
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	if k != 0 {
		goto n
	}
o:
	u = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+904)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+2220)) = k
	c = u
	goto b
j:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	if I != 0 {
		goto l
	}
	goto k
m:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+2220)) = s
	Fn15026(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn15027(m, 8976935, 1940, 8643185)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	t = 0
	Fn13998(m, l0, 80, 786691, t, t)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	c = s
	goto b
n:
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	base.MemoryCopy(m, j, U, k)
	goto o
}
func Fn13931(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, c, o, p, f, g, q, r, h, s, d, i, t, u, j, v int32
	var b, k, w, x, y, l, z, n, A, B, C, D, E int32
	var F, G, H, I, J, K, L, N int64
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 2 <= uint32(e) {
		goto d
	}
e:
	Fn15026(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15027(m, 8976935, 2401, 8720476)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 0
	Fn13998(m, l0, 50, 159, h, h)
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
	Fn15026(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15027(m, 8976935, 2424, 8720476)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = 0
	Fn13998(m, l0, 80, 786691, l, l)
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
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15027(m, 8976935, 2406, 8720476)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = 0
	Fn13998(m, l0, 47, 114, j, j)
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
	Fn13655(m, n)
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
	Fn13655(m, b)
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
func Fn14163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var h, z, b, o, p, A, f, B, C, d, D, E, F, G, H, I int32
	var J, K, i, L, N, q, O, P, r, s, Q, R, S, t, u, T int32
	var j, k, v, U, V, w, l, W, X, e, g, Y, Z, aa, x, ab int32
	var ac, n, y, ad, ae, c int32
	var af int64
	_, _ = B, E
	h = 0
	z = m.G0
	b = z - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l0 == h {
		f = h
		goto d
	}
	p = Fn15678(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if p != 0 {
		f = p
		goto d
	}
	c = 0
b:
	m.G0 = b + 80
	return c
d:
	B = Fn15030(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = Fn14168(m, l2, l3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn15031(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if d != 0 {
		goto e
	}
	j = f
	k = 8971261
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	if l1 == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w != 0 {
		goto h
	}
	l = b + 72
i:
	W = Fn15002(m, l, 9062501, k, j, 135, l4, l5)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	e = l
	g = W
j:
	if g == 0 {
		goto c
	}
	Y = Fn14964(m, g, l2, b+76)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn14989(m, g)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Y == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if x == 0 {
		goto c
	}
	ab = Fn15521(m, x, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if l1 == 0 {
		c = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	c = n
	goto b
a:
	return 0
e:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	H = Fn14096(m, b, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	Fn15026(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn15027(m, 8979433, 57, 8610988)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 13, 203, i, i)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn14170(m, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	c = i
	goto b
m:
	if f != 0 {
		u = f
		goto n
	}
	q = b + 12
	if q != 0 {
		goto o
	}
p:
	r = b + 16
	s = 0
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = Fn16143(m, r, 50, Q, s)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto q
	}
	t = s
r:
	u = t
n:
	Fn14170(m, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	j = u
	k = 8638262
	goto f
k:
	af = *(*int64)(unsafe.Add(a, uint32(b)))
	if uint64(af) < 2 {
		goto m
	}
	goto l
o:
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(q))) = P
	goto p
q:
	t = r
	goto r
g:
	v = b + 72
	U = Fn15002(m, v, 9062501, k, j, 135, l4, l5)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	e = v
	g = U
	goto j
h:
	l = l1
	goto i
c:
	y = 0
	if e == l1 {
		c = y
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn15665(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	c = y
	goto b
}
func Fn14487(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, t, O, P, Q, u, j, k, l, v, n, d, w, x, y, e int32
	var z, f, g, b, A, B, C, o, p, q, D, h, i, E, F, G int32
	var H, r, I, J, s, K, L, N, R, S int32
	c = base.I32_div_s(l2, int32(32))
	t = c + 1
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = Fn14412(m, l0, t+O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		return 0
	}
	if P == 0 {
		return 0
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if u != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(l0)))
		k = 2
		l = j + c<<(uint(k)%32)
		v = u << (uint(k) % 32)
		n = *(*int32)(unsafe.Add(a, uint32(l1)))
		d = *(*int32)(unsafe.Add(a, uint32(n+v-4)))
		w = 0
		x = w - l2
		y = 31
		e = x & y
		z = w - e
		f = int32(uint32(z)>>8) | z
		*(*int32)(unsafe.Add(a, uint32(l+v))) = int32(uint32(d)>>(uint(x)%32)) & f
		g = l2 & y
		b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		if b < k {
			s = d
		} else {
			if b&1 != 0 {
				o = b
				p = d
			} else {
				A = b - 1
				B = 2
				C = *(*int32)(unsafe.Add(a, uint32(n+b<<(uint(B)%32)-8)))
				*(*int32)(unsafe.Add(a, uint32(l+A<<(uint(B)%32)))) = int32(int64(d<<(uint(g)%32)) | int64(int32(uint32(C)>>(uint(e)%32))&f))
				o = A
				p = C
			}
			if b == 2 {
				s = p
			} else {
				q = 2
				D = o << (uint(q) % 32)
				h = D + c<<(uint(q)%32) + j - 8
				i = n + D - 12
				E = o + q
				F = p
				for {
					G = 4
					H = *(*int32)(unsafe.Add(a, uint32(i+G)))
					*(*int32)(unsafe.Add(a, uint32(h+G))) = int32(int64(int32(uint32(H)>>(uint(e)%32))&f) | int64(F<<(uint(g)%32)))
					r = *(*int32)(unsafe.Add(a, uint32(i)))
					*(*int32)(unsafe.Add(a, uint32(h))) = int32(int64(int32(uint32(r)>>(uint(e)%32))&f) | int64(H<<(uint(g)%32)))
					I = 8
					J = E - 2
					if 3 < J {
						h = h - I
						i = i - I
						E = J
						F = r
						continue
					}
					break
					break
				}
				s = r
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l))) = s << (uint(g) % 32)
		L = j
	} else {
		K = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(K+c<<2))) = 0
		L = K
	}
	if uint32(l2+31) < 63 {
	} else {
		N = c << 2
		if N == 0 {
		} else {
			base.MemoryFill(m, L, int32(0), N)
		}
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t + S
	return 1
}
func Fn14503(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, s, d, c, t, u, W, v, X, w, Y, i, j, Z, x, y int32
	var z, A, k, l, B, aa, n, C, o, D, E, b, e, F, G, H int32
	var ab, ac, I, J, ad, K, ae, L, N, af, O, ag, p, f, ah, P int32
	var ai, Q, R, S, T, g, h, U, aj, ak, q, V int32
	if l1 != 0 {
		goto b
	}
	o = int32(uint32(l2) >> 1)
	if o == 0 {
		goto a
	}
	D = o & 3
	E = l0 + l2
	if 8 <= uint32(l2) {
		goto c
	}
	S = l0
	T = E
d:
	g = S
	h = T - 1
	U = D
e:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(ak)
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(aj)
	q = 1
	V = U - q
	if V != 0 {
		g = g + q
		h = h - q
		U = V
		goto e
	}
a:
	return
b:
	if l2 == 0 {
		goto a
	}
	r = l2 & 3
	s = l0 + l2
	if 4 <= uint32(l2) {
		goto f
	}
	z = s
	A = l1
g:
	k = z - 1
	l = A
	B = r
h:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(aa)
	n = 1
	C = B - n
	if C != 0 {
		k = k - n
		l = l + n
		B = C
		goto h
	}
	goto a
f:
	d = s
	c = l1
	t = l2 & -4
i:
	u = 1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(d-u))) = uint8(W)
	v = 2
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c+u))))
	*(*uint8)(unsafe.Add(a, uint32(d-v))) = uint8(X)
	w = 3
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c+v))))
	*(*uint8)(unsafe.Add(a, uint32(d-w))) = uint8(Y)
	i = 4
	j = d - i
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c+w))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(Z)
	x = c + i
	y = t - i
	if y != 0 {
		d = j
		c = x
		t = y
		goto i
	}
	if r == 0 {
		goto a
	}
	z = j
	A = x
	goto g
c:
	b = l0
	e = E
	F = o & 2147483644
j:
	G = 1
	H = e - G
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(ac)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ab)
	I = 2
	J = e - I
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	K = b + G
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(ad)
	L = 3
	N = e - L
	af = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	O = b + I
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(af)
	p = 4
	f = e - p
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	P = b + L
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ai)
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(ah)
	Q = b + p
	R = F - p
	if R != 0 {
		b = Q
		e = f
		F = R
		goto j
	}
	if D == 0 {
		goto a
	}
	S = Q
	T = f
	goto d
}
func Fn14787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Q = Fn14751(m, N, O, P)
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
	aj = Fn14751(m, f, f, ai)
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
	aI = Fn14751(m, aF, aG, aH)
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
func Fn14820(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, s, t, g, u, v, w, b, x, h, y, z, A, d, B int32
	var C, D, E, i, F, j, e, G, H, I, J, K, L, f, N, O int32
	var P, Q, R, S, k, T, U, V, W, l, X, Y, n, o, p, Z int32
	var aa, ab, c, ac int32
	var ad int64
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < 0 {
		goto g
	}
	if l0 == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b = Fn14850(m, v, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if b != 0 {
		goto i
	}
j:
	c = 0
c:
	ac = m.G0
	m.G0 = ac + 32
	return c
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15027(m, 8987195, 609, 8625352)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 16, 786690, g, g)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		c = 0
		goto c
	}
a:
	return 0
i:
	if l1&4 == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	d = Fn14852(m, y, z, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	if d == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = Fn14856(m, d, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = i
d:
	if l1&2 == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if F == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j == 0 {
		goto b
	}
	e = Fn14857(m, j)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if e == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = Fn14858(m, e, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto b
	}
f:
	if l1&1 == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if K == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if L == 0 {
		goto b
	}
	f = Fn14407(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = Fn14411(m, f, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	k = *(*int32)(unsafe.Add(a, uint32(S)+180))
	if k == 0 {
		goto e
	}
	T = m.T0[k].(func(*base.Module, int32, int32) int32)(m, b, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto b
	}
e:
	if l1&128 != 0 {
		goto k
	}
l:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W
	l = 36
	X = Fn15877(m, 8, b+l, l0+l)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n == 0 {
		goto m
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if o == 0 {
		goto n
	}
	p = 3
	if l1&p != p {
		goto b
	}
	Z = m.T0[o].(func(*base.Module, int32, int32) int32)(m, b, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		c = b
		goto c
	}
b:
	Fn14824(m, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto j
k:
	ad = *(*int64)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = ad
	goto l
m:
	c = b
	goto c
n:
	c = b
	goto c
}
func Fn15549(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn15026(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15027(m, 8979676, 419, 8718580)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 6, 134, g, g)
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
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15027(m, 8979676, 411, 8718580)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 6, 188, n, n)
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
	h = 9357320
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
	i = Fn15716(m, c)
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
	H = Fn15030(m)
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
	O = Fn15032(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto e
	}
	Fn15026(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn15027(m, 8979676, 442, 8718580)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S
	Fn15028(m, 6, 234, 8561441, b+16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
e:
	U = Fn15033(m)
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
	Fn15026(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15027(m, 8979676, 426, 8718580)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	Fn15028(m, 6, 237, 8561441, b)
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
	Fn15712(m, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	e = k
	goto b
}
func Fn15879(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var F, f, G, o, H, I, J, u, K, v, L, w, x, N, b, y int32
	var O, c, d, g, p, h, P, Q, R, i, z, S, j, A, e, T int32
	var B, q, r, k, U, C, s, l, V, W, X, n, t, Y, Z, aa int32
	var ab, ac, D, E, ad, ae, af int32
	F = m.G0
	f = F - 80
	m.G0 = f
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = Fn15830(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	if 18 <= uint32(l0) {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	if v == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	if base.B2i32(L == 1) == 0 {
		goto b
	}
	w = o + l0<<2
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if x == 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	b = N
j:
	if b <= 0 {
		goto e
	}
	if 10 <= uint32(b) {
		goto k
	}
	c = f
l:
	d = 0
	g = c
m:
	p = *(*int32)(unsafe.Add(a, uint32(w+4)))
	h = 0
	if p == h {
		i = h
		goto c
	}
	if d < 0 {
		i = h
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	if P <= d {
		i = h
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q+d<<2)))
	i = R
c:
	*(*int32)(unsafe.Add(a, uint32(g+4))) = d
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	z = d + 1
	if b != z {
		d = z
		g = g + 8
		goto m
	}
	Fn27998(m, c, b, 8, 10111)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	j = c
	A = b
n:
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	if e == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if T == 0 {
		goto f
	}
	B = j + 4
	q = 0
	r = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if r == q {
		t = q
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(B)))
	if r == 0 {
		goto o
	}
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	C = U
p:
	if C <= k {
		t = q
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	l = 0
	if s == l {
		n = l
		goto d
	}
	if k < 0 {
		n = l
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(s)))
	if V <= k {
		n = l
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(s)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W+k<<2)))
	n = X
d:
	t = n
g:
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.T0[ab].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, l1, t, l2, Y, Z, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
f:
	D = A - 1
	if D != 0 {
		j = j + 8
		A = D
		goto n
	}
	if c == f {
		goto b
	}
	E = c
q:
	Fn15908(m, E, 8989130, 411)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
b:
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn16515(m, ae)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		*(*int64)(unsafe.Add(a, uint32(l2))) = 0
		m.G0 = f + 80
		return
	}
a:
	return
h:
	Fn15026(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn15027(m, 8989130, 37, 8723797)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	u = 0
	Fn15028(m, 15, 524550, u, u)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
e:
	E = 0
	goto q
i:
	b = -1
	goto j
k:
	y = Fn15810(m, b, 8, 8989130, 388)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if y == 0 {
		goto e
	}
	c = y
	goto l
o:
	C = -1
	goto p
}
func Fn16326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, I, c, g, q, d, r, J, s, i, t, u, e, v, w, f int32
	var j, k, x, y, K, z, L, l, N, O, A, h, B, b, P, Q int32
	var R, C, D, E, S, T, F, U, n, G, V, W, X, Y, Z, o int32
	var H, aa int32
	p = 0
	I = *(*int32)(unsafe.Add(a, uint32(l3)))
	c = Fn28022(m, l0)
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
	J = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[101]))))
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
func Fn16430(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, b, j, k, C, h, D, E, l, F, G, H, I, J, K, i int32
	var L, d, N, e, O, n, o, P, Q, R, S, T, U, p, f, q int32
	var V, W, X, Y, Z, aa, g, ab, r, s, t, u, v, w, ac, x int32
	var ad, y, z, A, ae, c int32
	var af, ag, ah, ai int64
	B = m.G0
	b = B - 48
	m.G0 = b
	j = b + 8
	k = b + 4
	if j != 0 {
		goto f
	}
g:
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if h == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if k == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(k))) = E
c:
	l = 1
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = Fn16144(m, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 912 {
		c = l
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	switch I + 1 {
	case 0:
		c = l
		goto b
	default:
	case 17:
		goto i
	}
	Fn15026(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn15027(m, 8987218, 665, 8866064)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 4, 149, i, i)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = i
b:
	m.G0 = b + 48
	return c
f:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	goto c
a:
	return 0
i:
	d = 0
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = Fn14139(m, 23546596, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if e != 0 {
		goto j
	}
	Fn16413(m, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	c = d
	goto b
k:
	if l0 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if p == 0 {
		goto d
	}
	f = l0 + 48
	if f == 0 {
		goto d
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	V = Fn16429(m, p, b+44, b+40, b+36, b+32)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		c = d
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	g = b + 12
	if g == 0 {
		goto l
	}
	ab = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ab
	af = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = af
	ag = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(g))) = ag
	r = 1
m:
	if r == 0 {
		c = d
		goto b
	}
	s = b + 12
	if s == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = Y
	t = 1
o:
	if t == 0 {
		c = d
		goto b
	}
	u = b + 12
	if u == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aa
	v = 1
q:
	if v == 0 {
		c = d
		goto b
	}
	w = b + 12
	ac = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if w == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ac
	x = 1
s:
	if x == 0 {
		c = d
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+32))
	y = 0
	z = b + 12
	if z == y {
		A = y
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = ad
	A = 1
t:
	if A == 0 {
		c = d
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ae
	ah = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(f))) = ai
d:
	c = 1
	goto b
j:
	n = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if n == 0 {
		goto e
	}
	o = Fn14248(m, n)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = o
	if o != 0 {
		goto e
	}
	Fn16413(m, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn16413(m, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	c = d
	goto b
e:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	Fn16413(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = e
	goto k
l:
	r = 0
	goto m
n:
	t = 0
	goto o
p:
	v = 0
	goto q
r:
	x = 0
	goto s
}
func Fn16583(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b = Fn14296(m, 23331332)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if b != 0 {
		goto f
	}
g:
	Fn15026(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn15027(m, 8986652, 188, 8831521)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 11, 524320, h, h)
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
	Fn17040(m, n)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn14297(m, p)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	return o
e:
	Fn15026(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15027(m, 8986652, 181, 8831521)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 11, 786690, g, g)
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
	Fn15026(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn15027(m, 8986652, 225, 8831521)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 11, 100, l, l)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	c = l
	d = b
	goto b
f:
	E = Fn14304(m, b, 108, 3, l1)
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
	k = Fn14547(m, 23566536, b, y)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if k == 0 {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ac = Fn16932(m, ab, k)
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
	s = Fn16188(m, b)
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
	w = Fn15019(m)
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
	Fn15013(m)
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
	L = Fn16932(m, K, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto q
	}
	Fn17040(m, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	u = t + 1
	v = Fn16188(m, b)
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
	Fn15026(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if f == 0 {
		goto r
	}
	Fn15027(m, 8986652, 203, 8831521)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 11, 524297, j, j)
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
	Fn15027(m, 8986652, 201, 8831521)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 11, 137, i, i)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	c = i
	d = b
	goto b
k:
	Fn15026(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn15027(m, 8986652, 220, 8831521)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	z = 0
	Fn15028(m, 11, 137, z, z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	c = y
	d = b
	goto b
}
func Fn16656(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, d, c, q, r, i, e, g, s, t, u, b, v, f, j, w int32
	var x, y, z, A, B, C, D, E, F, G, H, I, J, K, L, k int32
	var N, l, O, P, n, Q, R, S, o, T, U, V, W, X, h int32
	p = m.G0
	d = p - 16
	m.G0 = d
	c = Fn14198(m, 23554876)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
	Fn15026(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn15027(m, 8987310, 380, 8630463)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 34, 524301, n, n)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	Fn14193(m, c, 23554876)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	h = 0
e:
	m.G0 = d + 16
	return h
g:
	Fn15026(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn15027(m, 8987310, 408, 8630463)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	o = 0
	Fn15028(m, 34, 106, o, o)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 9156698
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(d))) = 9156747
	Fn15024(m, 4, d)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		goto b
	}
a:
	return 0
f:
	if l2 == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = r
i:
	if i <= 0 {
		h = c
		goto e
	}
	e = 0
j:
	g = 0
	if l2 == g {
		b = g
		goto d
	}
	if e < 0 {
		b = g
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if s <= e {
		b = g
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t+e<<2)))
	b = u
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = Fn16644(m, c, l1, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 < j {
		goto c
	}
	if j < 0 {
		goto b
	}
	x = Fn28015(m, f, 8602534)
	a = m.M
	if x == 0 {
		goto k
	}
	A = Fn28015(m, f, 9137382)
	a = m.M
	if A == 0 {
		goto l
	}
	D = Fn28015(m, f, 9137571)
	a = m.M
	if D == 0 {
		goto m
	}
	G = Fn28015(m, f, 9080681)
	a = m.M
	if G == 0 {
		goto n
	}
	J = Fn28015(m, f, 8523869)
	a = m.M
	if J != 0 {
		goto g
	}
	K = Fn16645(m, c+12, v)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto b
	}
c:
	k = e + 1
	if l2 == 0 {
		goto o
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = N
p:
	if k < l {
		e = k
		goto j
	}
	h = c
	goto e
h:
	i = -1
	goto i
k:
	y = Fn16861(m, b, c+4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto c
	}
	goto b
l:
	B = Fn16861(m, b, c+8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto c
	}
	goto b
m:
	E = Fn16861(m, b, c+20)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto c
	}
	goto b
n:
	H = Fn16861(m, b, c+16)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto c
	}
	goto b
o:
	l = -1
	goto p
}
func Fn16764(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, v, ab, ac, ad, ae, b, w, af, x, h, f, l, i, ag, ah int32
	var ai, c, y, aj, ak, z, al, A, n, am, B, an, ao, ap, C, D int32
	var aq, E, F, o, ar, as, G, at, H, au, p, av, e, I, J, aw int32
	var K, L, ax, N, g, q, j, ay, az, aA, d, O, aB, aC, P, aD int32
	var Q, r, aE, R, aF, aG, aH, S, T, aI, U, V, s, aJ, aK, W int32
	var aL, X, aM, t, aN, Y, Z, aO, aa, u int32
	k = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v == k {
		goto h
	}
	b = v
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w == 0 {
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(w)))
	x = af
k:
	if x <= 0 {
		goto g
	}
	h = k
	f = k
l:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = 0
	if l == i {
		c = i
		goto c
	}
	if f < 0 {
		c = i
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if ag <= f {
		c = i
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+f<<2)))
	c = ai
c:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = *(*int32)(unsafe.Add(a, uint32(y)))
	if b != aj {
		e = h
		goto b
	}
	if b == 0 {
		goto m
	}
n:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = base.B2i32(aq == 0)
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if F != 0 {
		goto o
	}
	H = E
p:
	if H == 0 {
		goto q
	}
	if h == 2 {
		goto r
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	p = Fn16765(m, b, l0, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if p == 0 {
		e = 2
		goto b
	}
	if p != 47 {
		u = p
		goto d
	}
	e = 1
b:
	I = f + 1
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	if J == 0 {
		goto s
	}
	aw = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aw
t:
	if I < K {
		h = e
		f = I
		goto l
	}
	if e != 1 {
		goto g
	}
	return 47
h:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = Fn16144(m, ac)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		b = base.B2i32(ad == 1208)
		goto i
	}
a:
	return 0
d:
	return u
g:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if L == 0 {
		goto u
	}
	ax = *(*int32)(unsafe.Add(a, uint32(L)))
	N = ax
v:
	if 0 < N {
		goto w
	}
x:
	u = 0
	goto d
j:
	x = -1
	goto k
m:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(y)+4))
	A = *(*int32)(unsafe.Add(a, uint32(al)))
	n = *(*int32)(unsafe.Add(a, uint32(z)+12))
	am = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = n - am
	if B != 0 {
		goto y
	}
	if n == 0 {
		goto z
	}
	an = *(*int32)(unsafe.Add(a, uint32(z)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ap = Fn28009(m, an, ao, n)
	a = m.M
	C = ap
A:
	D = C
B:
	if D != 0 {
		e = h
		goto b
	}
	goto n
y:
	C = B
	goto A
z:
	D = 0
	goto B
o:
	o = Fn14102(m, F, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if o != 0 {
		goto C
	}
D:
	G = 0
E:
	Fn14406(m, o)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	H = G
	goto p
C:
	as = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if as == 0 {
		G = E
		goto E
	}
	goto D
q:
	return 49
r:
	e = 2
	goto b
s:
	K = -1
	goto t
u:
	N = -1
	goto v
w:
	g = 0
F:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = 0
	if q == j {
		d = j
		goto e
	}
	if g < 0 {
		d = j
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if ay <= g {
		d = j
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az+g<<2)))
	d = aA
e:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	aB = *(*int32)(unsafe.Add(a, uint32(O)))
	if b != aB {
		goto f
	}
	if b == 0 {
		goto G
	}
H:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = base.B2i32(aI == 0)
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if V != 0 {
		goto I
	}
	X = U
J:
	if X == 0 {
		goto K
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	t = Fn16765(m, b, l0, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if t == 47 {
		goto f
	}
	if t != 0 {
		u = t
		goto d
	}
	return 48
f:
	Y = g + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if Z == 0 {
		goto L
	}
	aO = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = aO
M:
	if Y < aa {
		g = Y
		goto F
	}
	goto x
G:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(O)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aD)))
	r = *(*int32)(unsafe.Add(a, uint32(P)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	R = r - aE
	if R != 0 {
		goto N
	}
	if r == 0 {
		goto O
	}
	aF = *(*int32)(unsafe.Add(a, uint32(P)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	aH = Fn28009(m, aF, aG, r)
	a = m.M
	S = aH
P:
	T = S
Q:
	if T != 0 {
		goto f
	}
	goto H
N:
	S = R
	goto P
O:
	T = 0
	goto Q
I:
	s = Fn14102(m, V, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if s != 0 {
		goto R
	}
S:
	W = 0
T:
	Fn14406(m, s)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	X = W
	goto J
R:
	aK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if aK == 0 {
		W = U
		goto T
	}
	goto S
K:
	return 49
L:
	aa = -1
	goto M
}
func Fn16811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, k, b, g, f, l, i, n, o, j, p, q, h, r, s, t int32
	var e, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, d int32
	c = 0
	k = m.G0
	b = k - 80
	m.G0 = b
	g = l3 + 4
	f = c
f:
	if l1 == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = l
h:
	if i <= f {
		goto i
	}
	if f == 0 {
		goto d
	}
	n = Fn14312(m, l2, 9356698)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if 0 < n {
		goto d
	}
	d = c
b:
	m.G0 = b + 80
	return d
g:
	i = -1
	goto h
i:
	d = 1
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	j = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	p = Fn14335(m, l2, 9339015, b - -64)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p <= 0 {
		d = c
		goto b
	}
	h = 0
	if l1 == h {
		e = h
		goto c
	}
	if f < 0 {
		e = h
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r <= f {
		e = h
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s+f<<2)))
	e = t
c:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	u = Fn14335(m, l2, 9298438, b+48)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u <= 0 {
		d = c
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = Fn16818(m, l2, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x <= 0 {
		d = c
		goto b
	}
	z = Fn14312(m, l2, 9356698)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z <= 0 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	B = Fn14335(m, l2, 9297456, b+32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B <= 0 {
		d = c
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	E = Fn16818(m, l2, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E <= 0 {
		d = c
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if G != 0 {
		goto j
	}
k:
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if P != 0 {
		goto l
	}
e:
	X = Fn14312(m, l2, 9356698)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 1 {
		f = j
		goto f
	}
	d = c
	goto b
a:
	return 0
j:
	H = Fn14312(m, l2, 9356698)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H <= 0 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	J = Fn14335(m, l2, 9158669, b+16)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J <= 0 {
		d = c
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	N = Fn16597(m, l2, L, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		d = c
		goto b
	}
	goto k
l:
	Q = Fn14312(m, l2, 9356698)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q <= 0 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	S = Fn14335(m, l2, 9338696, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S <= 0 {
		d = c
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	V = Fn16876(m, l2, U, g)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V <= 0 {
		d = c
		goto b
	}
	goto e
	goto e
}
func Fn17275(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, b, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab int32
	var f, n, o, p, q, r, s, t, g, ac, ad, y, z, u, c, i int64
	var v, d, e, h, C, j, k, D, E, l, F, w, G, A, x, H int64
	var I, B, J int64
	K = m.G0
	b = K - 16
	m.G0 = b
	if l1&7 != 0 {
		L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(L)
		N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
		*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(N)
		O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
		*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(O)
		P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
		*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(P)
		Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
		*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(Q)
		R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
		*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(R)
		S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
		*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(S)
		T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
		*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(T)
		U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
		*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(U)
		V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
		*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(V)
		W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
		*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(W)
		X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
		*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(X)
		Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
		*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(Y)
		Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
		*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(Z)
		aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
		*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(aa)
		ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
		*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(ab)
		f = *(*int64)(unsafe.Add(a, uint32(b)))
		n = 56
		o = 65280
		p = 40
		q = 16711680
		r = 24
		s = 4278190080
		t = 8
		g = *(*int64)(unsafe.Add(a, uint32(b)+8))
		y = f<<(uint(n)%64) | f&o<<(uint(p)%64) | (f&q<<(uint(r)%64) | f&s<<(uint(t)%64)) | (int64(uint64(f)>>(uint(t)%64))&s | int64(uint64(f)>>(uint(r)%64))&q | (int64(uint64(f)>>(uint(p)%64))&o | int64(uint64(f)>>(uint(n)%64))))
		z = g<<(uint(n)%64) | g&o<<(uint(p)%64) | (g&q<<(uint(r)%64) | g&s<<(uint(t)%64)) | (int64(uint64(g)>>(uint(t)%64))&s | int64(uint64(g)>>(uint(r)%64))&q | (int64(uint64(g)>>(uint(p)%64))&o | int64(uint64(g)>>(uint(n)%64))))
	} else {
		ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		ad = *(*int64)(unsafe.Add(a, uint32(l1)))
		y = ac
		z = ad
	}
	u = 63
	c = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y<<(uint(u)%64) | int64(uint64(z)>>(uint(c)%64))
	i = 0
	v = -2233785415175766016
	*(*int64)(unsafe.Add(a, uint32(b))) = (i-z&c)&v ^ int64(uint64(y)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	d = *(*int64)(unsafe.Add(a, uint32(b)))
	e = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = d
	h = d<<(uint(u)%64) | int64(uint64(e)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+200)) = e ^ h
	C = int64(uint64(d) >> (uint(c) % 64))
	j = C ^ (i-e&c)&v
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = j
	k = C<<(uint(u)%64) | int64(uint64(h)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(l0)+192)) = d ^ j
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = e ^ k
	D = k ^ h
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = D
	E = int64(uint64(j) >> (uint(c) % 64))
	l = E ^ (i-h&c)&v
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(l0)+232)) = e ^ D
	*(*int64)(unsafe.Add(a, uint32(l0)+160)) = d ^ l
	F = j ^ l
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = F
	w = E<<(uint(u)%64) | int64(uint64(k)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(l0)+224)) = d ^ F
	*(*int64)(unsafe.Add(a, uint32(l0)+152)) = e ^ w
	G = w ^ h
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = G
	A = k ^ w
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = A
	x = (i-k&c)&v ^ int64(uint64(l)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(l0)+216)) = e ^ G
	*(*int64)(unsafe.Add(a, uint32(l0)+184)) = e ^ A
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = x ^ d
	H = A ^ h
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = H
	I = x ^ j
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = I
	B = x ^ l
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = B
	*(*int64)(unsafe.Add(a, uint32(l0)+248)) = e ^ H
	*(*int64)(unsafe.Add(a, uint32(l0)+208)) = d ^ I
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = d ^ B
	J = B ^ j
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = J
	*(*int64)(unsafe.Add(a, uint32(l0)+240)) = J ^ d
	m.G0 = b + 16
	return
}
func Fn17866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b int32
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int64
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	if l2 == 0 {
		goto b
	}
	if l3 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 424 <= uint32(b) {
		goto a
	}
	return 0
b:
	if l3 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = 424
		return 1
	}
	return 0
a:
	*(*int64)(unsafe.Add(a, uint32(l2))) = 3564118898783765835
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = base.I64_extend_i32_u(l1)
	c = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+372)))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = c
	d = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+368)))
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = d
	e = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+376)))
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = e
	f = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+380)))
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = f
	g = int64(*(*int32)(unsafe.Add(a, uint32(l0)+396)))
	*(*int64)(unsafe.Add(a, uint32(l2)+48)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l2)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+64)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+72)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(l2)+80)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l2)+88)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l2)+96)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l2)+104)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l2)+112)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, uint32(l2)+120)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(l2)+128)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(l2)+136)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	*(*int64)(unsafe.Add(a, uint32(l2)+144)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	*(*int64)(unsafe.Add(a, uint32(l2)+152)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	*(*int64)(unsafe.Add(a, uint32(l2)+160)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	*(*int64)(unsafe.Add(a, uint32(l2)+168)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	*(*int64)(unsafe.Add(a, uint32(l2)+176)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	*(*int64)(unsafe.Add(a, uint32(l2)+184)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	*(*int64)(unsafe.Add(a, uint32(l2)+192)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	*(*int64)(unsafe.Add(a, uint32(l2)+200)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l0)+152))
	*(*int64)(unsafe.Add(a, uint32(l2)+208)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l0)+160))
	*(*int64)(unsafe.Add(a, uint32(l2)+216)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	*(*int64)(unsafe.Add(a, uint32(l2)+224)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	*(*int64)(unsafe.Add(a, uint32(l2)+232)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l0)+184))
	*(*int64)(unsafe.Add(a, uint32(l2)+240)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l0)+192))
	*(*int64)(unsafe.Add(a, uint32(l2)+248)) = G
	if l3 != 0 {
		goto c
	}
d:
	base.MemoryCopy(m, l2+256, l0+200, int32(168))
	return 1
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 424
	goto d
}
func Fn18187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var p, q, f, r, s, t, g, u, v, h, w, b, x, y, z, A int32
	var B, C, c, D, E, F, G, i, H, I, J, j, K, L, k, N int32
	var d, O, P, Q, R, l, S, T, e, U, V, W, X, n, Y, Z int32
	var aa, o, ab int32
	_, _ = D, U
	if l3 != 0 {
		goto e
	}
	if l4&1 != 0 {
		goto f
	}
	if l4&2 != 0 {
		goto g
	}
	Fn15026(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1521, 8861049)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	o = 0
	Fn15028(m, 57, 524550, o, o)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	return 0
e:
	Fn15026(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1521, 8861049)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 57, 524550, f, f)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return 0
	}
a:
	return 0
f:
	if l2 == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	if v&61440 == 0 {
		goto i
	}
	Fn15026(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1259, 8855668)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 57, 524550, i, i)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return 0
h:
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1247, 8855668)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 57, 786690, g, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return 0
i:
	h = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn17133(m, w, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if b == 0 {
		c = h
		goto b
	}
	if l5 != 0 {
		goto j
	}
k:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Fn16201(m, 11834, l0, 9012196, b, l2, A, 10269, l0+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = base.B2i32(0 < B)
b:
	D = Fn14297(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return c
j:
	y = Fn16019(m, l0+16, l5, l6)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		c = h
		goto b
	}
	goto k
g:
	if l2 == 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	if L&61440 == 0 {
		goto m
	}
	Fn15026(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1259, 8855668)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 57, 524550, n, n)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return 0
l:
	Fn15026(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1247, 8855668)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 57, 786690, j, j)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return 0
m:
	k = 0
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = Fn17133(m, N, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if d == 0 {
		e = k
		goto c
	}
	if l5 != 0 {
		goto n
	}
d:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = 0
	S = Fn16201(m, 11835, l0, 9012861, d, l2, R, l, l)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = base.B2i32(0 < S)
c:
	U = Fn14297(m, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	return e
n:
	P = Fn16019(m, l0+16, l5, l6)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		e = k
		goto c
	}
	goto d
	goto d
}
func Fn18424(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var p, q, f, r, s, t, g, u, v, h, w, b, x, y, z, A int32
	var B, C, c, D, E, F, G, i, H, I, J, j, K, L, k, N int32
	var d, O, P, Q, R, l, S, T, e, U, V, W, X, n, Y, Z int32
	var aa, o, ab int32
	_, _ = D, U
	if l3 != 0 {
		goto e
	}
	if l4&1 != 0 {
		goto f
	}
	if l4&2 != 0 {
		goto g
	}
	Fn15026(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1751, 8865355)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	o = 0
	Fn15028(m, 57, 524550, o, o)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	return 0
e:
	Fn15026(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1751, 8865355)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 57, 524550, f, f)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return 0
	}
a:
	return 0
f:
	if l2 == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	if v&61440 == 4096 {
		goto i
	}
	Fn15026(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1259, 8855668)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 57, 524550, i, i)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return 0
h:
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1247, 8855668)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 57, 786690, g, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return 0
i:
	h = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn17133(m, w, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if b == 0 {
		c = h
		goto b
	}
	if l5 != 0 {
		goto j
	}
k:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Fn16201(m, 11834, l0, 9012118, b, l2, A, 10269, l0+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = base.B2i32(0 < B)
b:
	D = Fn14297(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return c
j:
	y = Fn16019(m, l0+16, l5, l6)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		c = h
		goto b
	}
	goto k
g:
	if l2 == 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	if L&61440 == 4096 {
		goto m
	}
	Fn15026(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1259, 8855668)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 57, 524550, n, n)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return 0
l:
	Fn15026(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1247, 8855668)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 57, 786690, j, j)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return 0
m:
	k = 0
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = Fn17133(m, N, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if d == 0 {
		e = k
		goto c
	}
	if l5 != 0 {
		goto n
	}
d:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = 0
	S = Fn16201(m, 11835, l0, 9012808, d, l2, R, l, l)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = base.B2i32(0 < S)
c:
	U = Fn14297(m, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	return e
n:
	P = Fn16019(m, l0+16, l5, l6)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		e = k
		goto c
	}
	goto d
	goto d
}
func Fn18783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, p, q, r, f, s, t, c, g, u, v, h, w, x, y, i int32
	var z, A, B, C, j, D, E, F, k, G, H, I, J, l, K, n int32
	var L, N, O, P, b, o, Q, e int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if p == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	c = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if l1 == 0 {
		goto e
	}
	if l3 == 0 {
		goto f
	}
	if l2 == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(A) < uint32(c) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	if l4 == 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(l4)))
	if uint32(H) <= 31 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if n != 0 {
		goto k
	}
	O = Fn17995(m, l1, c, l3, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	b = O
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if o == 0 {
		e = b
		goto c
	}
	Fn15911(m, o, 32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	e = b
c:
	return e
d:
	Fn15026(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15027(m, 8981605, 186, 8790494)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 57, 128, f, f)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		b = f
		goto b
	}
a:
	return 0
e:
	g = 0
	if l2|l4 == g {
		e = g
		goto c
	}
	if l2 != 0 {
		goto l
	}
m:
	if l4 == 0 {
		e = 1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 32
	return 1
l:
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	goto m
f:
	Fn15026(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15027(m, 8981605, 203, 8790494)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 57, 248, 8610009, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	b = h
	goto b
g:
	Fn15026(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15027(m, 8981605, 209, 8790494)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 57, 247, 8599357, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	b = i
	goto b
h:
	Fn15026(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15027(m, 8981605, 213, 8790494)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 57, 106, 8712052, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	b = j
	goto b
i:
	Fn15026(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn15027(m, 8981605, 221, 8790494)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 57, 247, 8599401, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	b = k
	goto b
j:
	Fn15026(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn15027(m, 8981605, 225, 8790494)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 57, 106, 8712104, l)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	b = l
	goto b
k:
	L = Fn17992(m, l1, c, l3, n, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	b = L
	goto b
}
func Fn18882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	b = Fn14379(m, ac)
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
	R = Fn14893(m, j, p, ah, l4, b)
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
	ak = Fn15969(m, l1, Q, 8991905, aj, R)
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
	ao = Fn14874(m, j, p, w, x, b)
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
	as = Fn15970(m, l1, i, 8400435, x)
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
	V = Fn14861(m, j)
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
	ax = Fn28015(m, 8426841, X)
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
	Fn14383(m, d)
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
	ae = Fn28015(m, 8991905, C)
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
	af = Fn28015(m, 8416188, G)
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
	ag = Fn28015(m, 8400435, K)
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
	T = Fn14386(m, b)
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
	U = Fn14386(m, b)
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
	aq = Fn15970(m, l1, h, 8416188, w)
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
	av = Fn15963(m, l1, o, k)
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
	aD = Fn15989(m, g, o)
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
	Fn15026(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn15027(m, 8977927, 82, 8938099)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aa = 0
	Fn15028(m, 15, 116, aa, aa)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	l = 0
	goto e
}
func Fn18902(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, y, e, p, q, f, h, i, k, l, j, z, A, B, r, C int32
	var D, E, n, c, d, o, s, t, F, G, H, I, J, K, L, N int32
	var O, u, P, v, Q, R, w, x, S, b int32
	g = 0
	y = m.G0
	e = y - 16
	m.G0 = e
	if l0 == g {
		b = g
		goto a
	}
	p = 1
	if l1 == 0 {
		b = p
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q == 0 {
		b = p
		goto a
	}
	f = l1
	h = 0
	i = q
	k = g
	l = g
	j = g
g:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	switch z - 101 {
	case 0:
		goto h
	default:
		n = h
		c = k
		d = l
		o = j
	case 11:
		goto i
	}
c:
	s = f + 20
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t != 0 {
		f = s
		h = n
		i = t
		k = c
		l = d
		j = o
		goto g
	}
	if c != 0 {
		goto j
	}
k:
	u = 1
	if d == 0 {
		b = u
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if P == 4 {
		goto l
	}
	b = 0
a:
	m.G0 = e + 16
	return b
l:
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15908(m, Q, 8977326, 427)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	if v == w {
		b = u
		goto a
	}
	x = Fn15919(m, v, 8977326, 430)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	b = base.B2i32(x != 0)
	goto a
d:
	b = 0
	goto a
e:
	Fn15026(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	Fn15027(m, 8965924, r, 8614712)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	Fn15028(m, 57, 252, 8909657, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	goto d
m:
	if j == 0 {
		n = h
		c = k
		d = f
		o = f
		goto c
	}
	r = 484
	goto e
f:
	n = h
	c = k
	d = l
	o = j
	goto c
i:
	B = Fn28015(m, 8549721, i+1)
	a = m.M
	if B == 0 {
		goto m
	}
	goto f
h:
	A = Fn28015(m, 8407725, i+1)
	a = m.M
	if A != 0 {
		goto f
	}
	if h == 0 {
		n = f
		c = f
		d = l
		o = j
		goto c
	}
	r = 473
	goto e
b:
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l0 + 9
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if F != G {
		goto d
	}
	H = Fn15993(m, c, e+12, 57, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if H == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	Fn15910(m, J, K, 8977326, 452)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	O = N | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(O)
	goto k
}
func Fn19002(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, c, b, l, e, d, i, f, g, j, r, s, h, t, u, v int32
	var w, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int32
	var N, O, P, Q, R, n, S, T, U, o, V, W, k, X, Y, p int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int64
	q = m.G0
	c = q - 80
	m.G0 = c
	if l1 != 4 {
		k = 0
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	e = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l
	if e != 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if v == 0 {
		goto d
	}
	w = Fn17987(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	Fn15915(m, e, P, 8977372, 537)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn15911(m, c+16, 64)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	p = b
j:
	m.G0 = c + 80
	return p
c:
	Fn15911(m, c+16, 64)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn17978(m, k)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	p = 0
	goto j
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if o == 0 {
		k = b
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Fn15915(m, e, V, 8977372, 544)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	k = b
	goto c
e:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	Fn15028(m, 57, 158, n, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if y == 0 {
		goto g
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	if z&4 == 0 {
		goto g
	}
	A = Fn17987(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto b
	}
	C = Fn19003(m, e, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto d
	}
	goto b
i:
	d = c + 16
	i = 0
	if b == i {
		j = i
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if f == 0 {
		j = i
		goto h
	}
	Z = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d))) = ac
	g = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ad = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ag
	j = 1
h:
	if j == 0 {
		goto f
	}
	ah = *(*int64)(unsafe.Add(a, uint32(c)+48))
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h = e + s - 32
	ai = *(*int64)(unsafe.Add(a, uint32(h)))
	aj = *(*int64)(unsafe.Add(a, uint32(c+56)))
	ak = *(*int64)(unsafe.Add(a, uint32(h+8)))
	al = *(*int64)(unsafe.Add(a, uint32(c - -64)))
	am = *(*int64)(unsafe.Add(a, uint32(h+16)))
	an = *(*int64)(unsafe.Add(a, uint32(c+72)))
	ao = *(*int64)(unsafe.Add(a, uint32(h+24)))
	if ah^ai|(aj^ak)|(al^am|(an^ao)) == 0 {
		goto f
	}
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15027(m, 8977372, 361, 8934303)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		n = 8934495
		goto e
	}
a:
	return 0
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	G = Fn17986(m, e, F, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	L = Fn18995(m, b, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto b
	}
	goto d
k:
	Fn15026(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn15027(m, 8977372, 529, 8938478)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	n = 8408492
	goto e
}
func Fn19167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, r, b, h, s, t, u, v, w, x, y, i, z, A, j, B int32
	var C, D, E, f, F, G, H, k, I, l, J, K, L, n, o, p int32
	var N, O, P, Q, q, R, S, e, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, g, ae, d int32
	var af, ag, ah, ai, aj int64
	_ = J
	c = 0
	r = m.G0
	b = r - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = Fn19168(m, l0, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		d = c
		goto b
	}
	if l1 != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if w != 0 {
		goto c
	}
	Fn15026(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15027(m, 8975547, 320, 8474787)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 57, 114, i, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = c
b:
	m.G0 = b + 48
	return d
a:
	return 0
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = l0 + 8
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	C = Fn15089(m, A, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		d = c
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	f = Fn15177(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if f <= 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l == 0 {
		goto g
	}
	n = l
h:
	o = 0
	p = l0 + 704
	N = Fn17673(m, o, o, b, 23706648, 6, p, n, f)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	e = Fn15905(m, S, 8975547, 348)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if e == 0 {
		d = c
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	W = Fn17673(m, e, U, 0, 23706648, 6, p, V, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		g = c
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = Fn15090(m, h, e, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		g = c
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ac = Fn15090(m, h, l0+32, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	g = base.B2i32(ac != 0)
d:
	Fn15908(m, e, 8975547, 355)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	d = g
	goto b
e:
	u = Fn19169(m, l0, l1, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		d = c
		goto b
	}
	goto c
f:
	Fn15026(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn15027(m, 8975547, 329, 8474787)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 57, 166, k, k)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	d = c
	goto b
g:
	af = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	ag = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, _consts[109]))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	J = Fn19168(m, l0, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	n = L
	goto h
i:
	Fn15026(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn15027(m, 8975547, 345, 8474787)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	q = 0
	Fn15028(m, 57, 786691, q, q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = c
	goto b
}
func Fn19649(m *base.Module, l0 int32, l1 int32) int32 {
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
	R = Fn15981(m, g, Q)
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
	Fn15026(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	Fn15027(m, 8967812, r, 8613790)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = b
	Fn15028(m, 57, 252, 8909657, q)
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
	D = Fn28015(m, 8894238, b+1)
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
	J = Fn28015(m, 8774738, b+7)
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
	O = Fn15996(m, f, y, x)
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
	V = Fn15994(m, e, A)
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
	T = Fn15176(m, z)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	A = T
	goto q
}
func Fn19697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
func Fn19712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
				aR = *(*int32)(unsafe.Add(a, uint32(n&d<<(uint(e)%32))+uint32(_consts[110])))
				f = 6
				b = 1020
				aS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(n)>>(uint(f)%32))&b)+uint32(_consts[111])))
				g = 22
				aT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(n)>>(uint(g)%32))&b)+uint32(_consts[112])))
				h = 14
				aU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(n)>>(uint(h)%32))&b)+uint32(_consts[113])))
				an = aO ^ (aR ^ aS - aT + aU)
				aV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
				aW = *(*int32)(unsafe.Add(a, uint32(l3)+12))
				o = base.I32_rotl(an^aV, aW)
				aX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(h)%32))&b)+uint32(_consts[113])))
				aY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(g)%32))&b)+uint32(_consts[112])))
				aZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(f)%32))&b)+uint32(_consts[111])))
				a0 = *(*int32)(unsafe.Add(a, uint32(o&d<<(uint(e)%32))+uint32(_consts[110])))
				ao = aX ^ (aY + (aZ - a0)) ^ am
				a1 = *(*int32)(unsafe.Add(a, uint32(l3)+20))
				p = base.I32_rotl(aN-ao, a1)
				a2 = *(*int32)(unsafe.Add(a, uint32(p&d<<(uint(e)%32))+uint32(_consts[110])))
				a3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(f)%32))&b)+uint32(_consts[111])))
				a4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(g)%32))&b)+uint32(_consts[112])))
				a5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(h)%32))&b)+uint32(_consts[113])))
				ap = a2 + a3 ^ a4 - a5 ^ an
				a6 = *(*int32)(unsafe.Add(a, uint32(l3)+24))
				a7 = *(*int32)(unsafe.Add(a, uint32(l3)+28))
				q = base.I32_rotl(ap+a6, a7)
				a8 = *(*int32)(unsafe.Add(a, uint32(q&d<<(uint(e)%32))+uint32(_consts[110])))
				a9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(f)%32))&b)+uint32(_consts[111])))
				ba = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(g)%32))&b)+uint32(_consts[112])))
				bb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(h)%32))&b)+uint32(_consts[113])))
				aq = a8 ^ a9 - ba + bb ^ ao
				bc = *(*int32)(unsafe.Add(a, uint32(l3)+32))
				bd = *(*int32)(unsafe.Add(a, uint32(l3)+36))
				r = base.I32_rotl(aq^bc, bd)
				be = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(h)%32))&b)+uint32(_consts[113])))
				bf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(g)%32))&b)+uint32(_consts[112])))
				bg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(f)%32))&b)+uint32(_consts[111])))
				bh = *(*int32)(unsafe.Add(a, uint32(r&d<<(uint(e)%32))+uint32(_consts[110])))
				ar = be ^ (bf + (bg - bh)) ^ ap
				bi = *(*int32)(unsafe.Add(a, uint32(l3)+44))
				s = base.I32_rotl(aM-ar, bi)
				bj = *(*int32)(unsafe.Add(a, uint32(s&d<<(uint(e)%32))+uint32(_consts[110])))
				bk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(f)%32))&b)+uint32(_consts[111])))
				bl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(g)%32))&b)+uint32(_consts[112])))
				bm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(h)%32))&b)+uint32(_consts[113])))
				as = bj + bk ^ bl - bm ^ aq
				bn = *(*int32)(unsafe.Add(a, uint32(l3)+48))
				bo = *(*int32)(unsafe.Add(a, uint32(l3)+52))
				t = base.I32_rotl(as+bn, bo)
				bp = *(*int32)(unsafe.Add(a, uint32(t&d<<(uint(e)%32))+uint32(_consts[110])))
				bq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(f)%32))&b)+uint32(_consts[111])))
				br = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(g)%32))&b)+uint32(_consts[112])))
				bs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(h)%32))&b)+uint32(_consts[113])))
				at = bp ^ bq - br + bs ^ ar
				bt = *(*int32)(unsafe.Add(a, uint32(l3)+56))
				bu = *(*int32)(unsafe.Add(a, uint32(l3)+60))
				u = base.I32_rotl(at^bt, bu)
				bv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(h)%32))&b)+uint32(_consts[113])))
				bw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(g)%32))&b)+uint32(_consts[112])))
				bx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(f)%32))&b)+uint32(_consts[111])))
				by = *(*int32)(unsafe.Add(a, uint32(u&d<<(uint(e)%32))+uint32(_consts[110])))
				au = bv ^ (bw + (bx - by)) ^ as
				bz = *(*int32)(unsafe.Add(a, uint32(l3)+68))
				v = base.I32_rotl(aL-au, bz)
				bA = *(*int32)(unsafe.Add(a, uint32(v&d<<(uint(e)%32))+uint32(_consts[110])))
				bB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(f)%32))&b)+uint32(_consts[111])))
				bC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(g)%32))&b)+uint32(_consts[112])))
				bD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(h)%32))&b)+uint32(_consts[113])))
				av = bA + bB ^ bC - bD ^ at
				bE = *(*int32)(unsafe.Add(a, uint32(l3)+72))
				bF = *(*int32)(unsafe.Add(a, uint32(l3)+76))
				w = base.I32_rotl(av+bE, bF)
				bG = *(*int32)(unsafe.Add(a, uint32(w&d<<(uint(e)%32))+uint32(_consts[110])))
				bH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(f)%32))&b)+uint32(_consts[111])))
				bI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(g)%32))&b)+uint32(_consts[112])))
				bJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(h)%32))&b)+uint32(_consts[113])))
				aw = bG ^ bH - bI + bJ ^ au
				bK = *(*int32)(unsafe.Add(a, uint32(l3)+80))
				bL = *(*int32)(unsafe.Add(a, uint32(l3)+84))
				x = base.I32_rotl(aw^bK, bL)
				bM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(h)%32))&b)+uint32(_consts[113])))
				bN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(g)%32))&b)+uint32(_consts[112])))
				bO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(f)%32))&b)+uint32(_consts[111])))
				bP = *(*int32)(unsafe.Add(a, uint32(x&d<<(uint(e)%32))+uint32(_consts[110])))
				R = bM ^ (bN + (bO - bP)) ^ av
				bQ = *(*int32)(unsafe.Add(a, uint32(l3)+92))
				y = base.I32_rotl(aK-R, bQ)
				bR = *(*int32)(unsafe.Add(a, uint32(y&d<<(uint(e)%32))+uint32(_consts[110])))
				bS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(f)%32))&b)+uint32(_consts[111])))
				bT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(g)%32))&b)+uint32(_consts[112])))
				bU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(h)%32))&b)+uint32(_consts[113])))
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
					bZ = *(*int32)(unsafe.Add(a, uint32(z&A<<(uint(B)%32))+uint32(_consts[110])))
					C = 6
					i = 1020
					b0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(C)%32))&i)+uint32(_consts[111])))
					D = 22
					b1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(D)%32))&i)+uint32(_consts[112])))
					E = 14
					b2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(E)%32))&i)+uint32(_consts[113])))
					ax = bZ ^ b0 - b1 + b2 ^ R
					b3 = *(*int32)(unsafe.Add(a, uint32(l3)+104))
					b4 = *(*int32)(unsafe.Add(a, uint32(l3)+108))
					F = base.I32_rotl(ax^b3, b4)
					b5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(E)%32))&i)+uint32(_consts[113])))
					b6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(D)%32))&i)+uint32(_consts[112])))
					b7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(C)%32))&i)+uint32(_consts[111])))
					b8 = *(*int32)(unsafe.Add(a, uint32(F&A<<(uint(B)%32))+uint32(_consts[110])))
					ay = b5 ^ (b6 + (b7 - b8)) ^ S
					b9 = *(*int32)(unsafe.Add(a, uint32(l3)+116))
					G = base.I32_rotl(bW-ay, b9)
					ca = *(*int32)(unsafe.Add(a, uint32(G&A<<(uint(B)%32))+uint32(_consts[110])))
					cb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(C)%32))&i)+uint32(_consts[111])))
					cc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(D)%32))&i)+uint32(_consts[112])))
					cd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(E)%32))&i)+uint32(_consts[113])))
					az = ca + cb ^ cc - cd ^ ax
					ce = *(*int32)(unsafe.Add(a, uint32(l3)+120))
					cf = *(*int32)(unsafe.Add(a, uint32(l3)+124))
					H = base.I32_rotl(az+ce, cf)
					cg = *(*int32)(unsafe.Add(a, uint32(H&A<<(uint(B)%32))+uint32(_consts[110])))
					ch = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(C)%32))&i)+uint32(_consts[111])))
					ci = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(D)%32))&i)+uint32(_consts[112])))
					cj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(E)%32))&i)+uint32(_consts[113])))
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
func Fn19742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, e, x, y, z, A, d, f, p, g, q, B, r, b, s, S int32
	var C, T, c, D, U, h, i, t, u, E, F, V, W, G, j, H int32
	var I, k, v, w, J, K, X, L, Y, l, N, O, n, o, P, Z int32
	var Q int32
	var aa, ab, ac, ad int64
	R = m.G0
	e = R - 16
	m.G0 = e
	x = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	if l3 != 0 {
		y = l0 + 128
		z = 1073741824
		if uint32(z) <= uint32(l3) {
			A = z
		} else {
			A = l3
		}
		d = l0 + 32
		p = l1
		q = l2
		r = l3
		s = A
		f = p
		g = q
		B = r
		b = s
		for {
			S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
			C = 1
			T = m.G0
			c = T - 16
			m.G0 = c
			D = e + 12
			U = *(*int32)(unsafe.Add(a, uint32(D)))
			h = U & 7
			if int32(uint32(S)>>(uint(C)%32))&C != 0 {
				if b == 0 {
					n = h
				} else {
					i = h
					t = g
					u = f
					E = b
					for {
						if i == 0 {
							aa = *(*int64)(unsafe.Add(a, uint32(d)))
							*(*int64)(unsafe.Add(a, uint32(c)+8)) = aa
							Fn17568(m, c+8, y, 1)
							a = m.M
							ab = *(*int64)(unsafe.Add(a, uint32(c)+8))
							*(*int64)(unsafe.Add(a, uint32(d))) = ab
						} else {
						}
						F = i + d
						V = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
						W = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
						G = V ^ W
						*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(G)
						*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(G)
						j = 1
						H = (i + j) & 7
						I = E - j
						if I != 0 {
							i = H
							t = t + j
							u = u + j
							E = I
							continue
						}
						break
						break
					}
					n = H
				}
			} else {
				if b == 0 {
					n = h
				} else {
					k = h
					v = g
					w = f
					J = b
					for {
						if k == 0 {
							ac = *(*int64)(unsafe.Add(a, uint32(d)))
							*(*int64)(unsafe.Add(a, uint32(c)+8)) = ac
							Fn17568(m, c+8, y, 1)
							a = m.M
							ad = *(*int64)(unsafe.Add(a, uint32(c)+8))
							*(*int64)(unsafe.Add(a, uint32(d))) = ad
						} else {
						}
						K = k + d
						X = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
						L = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
						*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(L)
						Y = L ^ X
						*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(Y)
						l = 1
						N = (k + l) & 7
						O = J - l
						if O != 0 {
							k = N
							v = v + l
							w = w + l
							J = O
							continue
						}
						break
						break
					}
					n = N
				}
			}
			*(*int32)(unsafe.Add(a, uint32(D))) = n
			m.G0 = c + 16
			o = B - b
			if uint32(o) < uint32(b) {
				P = o
			} else {
				P = b
			}
			if o != 0 {
				p = f + b
				q = g + b
				r = o
				s = P
				f = p
				g = q
				B = r
				b = s
				continue
			}
			break
			break
		}
		Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
		Q = Z
	} else {
		Q = x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = Q
	m.G0 = e + 16
	return 1
}
func Fn19792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a5, o, af, b, ag, ah, k, t, R, u, S, ai, T, c, U, a6 int32
	var aj, a7, d, ak, a8, v, w, V, W, al, x, am, an, ao, e, p int32
	var X, y, f, ap, Y, a9, ba, z, A, aq, ar, g, bb, bc, as, l int32
	var at, q, au, B, av, aw, Z, ax, C, D, bd, ay, be, az, bf, aA int32
	var bg, aB, aC, aD, bh, bi, aE, E, aF, aG, F, aa, ab, aH, G, aI int32
	var aJ, aK, h, r, ac, H, i, aL, ad, bj, bk, I, J, aM, aN, j int32
	var bl, bm, aO, n, aP, s, aQ, K, aR, aS, ae, aT, L, N, bn, aU int32
	var bo, aV, bp, aW, bq, aX, aY, aZ, br, a0, bs, O, a1, a2, P, Q int32
	var a3, bt, a4 int32
	var bu, bv, bw, bx int64
	a5 = m.G0
	o = a5 - 16
	m.G0 = o
	af = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = af
	if l3 != 0 {
		b = l0 + 128
		ag = 1073741824
		if uint32(ag) <= uint32(l3) {
			ah = ag
		} else {
			ah = l3
		}
		k = l0 + 32
		R = l1
		S = l2
		T = l3
		U = ah
		t = R
		u = S
		ai = T
		c = U
		for {
			a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
			aj = 1
			a7 = m.G0
			d = a7 - 16
			m.G0 = d
			ak = o + 12
			a8 = *(*int32)(unsafe.Add(a, uint32(ak)))
			v = a8 & 7
			if int32(uint32(a6)>>(uint(aj)%32))&aj != 0 {
				if c == 0 {
					P = v
				} else {
					w = v
					V = u
					W = t
					al = c
					for {
						if w == 0 {
							bu = *(*int64)(unsafe.Add(a, uint32(k)))
							*(*int64)(unsafe.Add(a, uint32(d)+8)) = bu
							x = d + 8
							am = *(*int32)(unsafe.Add(a, uint32(x)+4))
							an = 16
							ao = *(*int32)(unsafe.Add(a, uint32(x)))
							e = int32(uint32(am) >> (uint(an) % 32))
							p = am
							X = ao
							y = int32(uint32(ao) >> (uint(an) % 32))
							f = b
							ap = 3
							Y = 5
							for {
								a9 = *(*int32)(unsafe.Add(a, uint32(f+12)))
								ba = *(*int32)(unsafe.Add(a, uint32(f)))
								z = -1
								A = 65535
								aq = (ba + (y&(e^z) + X + e&p)) & A
								ar = 1
								g = aq<<(uint(ar)%32) | int32(uint32(aq)>>15)
								bb = *(*int32)(unsafe.Add(a, uint32(f+8)))
								bc = *(*int32)(unsafe.Add(a, uint32(f+4)))
								as = (bc + y + p&(g^z) + e&g) & A
								l = as<<2 | int32(uint32(as)>>14)
								at = (bb + p + e&(l^z) + g&l) & A
								q = at<<3 | int32(uint32(at)>>13)
								au = (a9 + e + g&(q^z) + q&l) & A
								B = au<<5 | int32(uint32(au)>>11)
								av = f + 16
								aw = Y - ar
								if aw != 0 {
									e = B
									p = q
									X = g
									y = l
									f = av
									Y = aw
									continue
								}
								Z = ap - 1
								if Z != 0 {
									if Z == 2 {
										ax = 6
									} else {
										ax = 5
									}
									C = 63
									D = 2
									bd = *(*int32)(unsafe.Add(a, uint32(b+B&C<<(uint(D)%32))))
									ay = bd + g
									be = *(*int32)(unsafe.Add(a, uint32(b+ay&C<<(uint(D)%32))))
									az = be + l
									bf = *(*int32)(unsafe.Add(a, uint32(b+az&C<<(uint(D)%32))))
									aA = bf + q
									bg = *(*int32)(unsafe.Add(a, uint32(b+aA&C<<(uint(D)%32))))
									e = bg + B
									p = aA
									X = ay
									y = az
									f = av
									ap = Z
									Y = ax
									continue
								}
								break
								break
							}
							aB = 65535
							aC = 16
							*(*int32)(unsafe.Add(a, uint32(x)+4)) = q&aB | B<<(uint(aC)%32)
							*(*int32)(unsafe.Add(a, uint32(x))) = g&aB | l<<(uint(aC)%32)
							bv = *(*int64)(unsafe.Add(a, uint32(d)+8))
							*(*int64)(unsafe.Add(a, uint32(k))) = bv
						} else {
						}
						aD = w + k
						bh = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
						bi = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
						aE = bh ^ bi
						*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(aE)
						*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(aE)
						E = 1
						aF = (w + E) & 7
						aG = al - E
						if aG != 0 {
							w = aF
							V = V + E
							W = W + E
							al = aG
							continue
						}
						break
						break
					}
					P = aF
				}
			} else {
				if c == 0 {
					P = v
				} else {
					F = v
					aa = u
					ab = t
					aH = c
					for {
						if F == 0 {
							bw = *(*int64)(unsafe.Add(a, uint32(k)))
							*(*int64)(unsafe.Add(a, uint32(d)+8)) = bw
							G = d + 8
							aI = *(*int32)(unsafe.Add(a, uint32(G)+4))
							aJ = 16
							aK = *(*int32)(unsafe.Add(a, uint32(G)))
							h = int32(uint32(aI) >> (uint(aJ) % 32))
							r = aI
							ac = aK
							H = int32(uint32(aK) >> (uint(aJ) % 32))
							i = b
							aL = 3
							ad = 5
							for {
								bj = *(*int32)(unsafe.Add(a, uint32(i+12)))
								bk = *(*int32)(unsafe.Add(a, uint32(i)))
								I = -1
								J = 65535
								aM = (bk + (H&(h^I) + ac + h&r)) & J
								aN = 1
								j = aM<<(uint(aN)%32) | int32(uint32(aM)>>15)
								bl = *(*int32)(unsafe.Add(a, uint32(i+8)))
								bm = *(*int32)(unsafe.Add(a, uint32(i+4)))
								aO = (bm + H + r&(j^I) + h&j) & J
								n = aO<<2 | int32(uint32(aO)>>14)
								aP = (bl + r + h&(n^I) + j&n) & J
								s = aP<<3 | int32(uint32(aP)>>13)
								aQ = (bj + h + j&(s^I) + s&n) & J
								K = aQ<<5 | int32(uint32(aQ)>>11)
								aR = i + 16
								aS = ad - aN
								if aS != 0 {
									h = K
									r = s
									ac = j
									H = n
									i = aR
									ad = aS
									continue
								}
								ae = aL - 1
								if ae != 0 {
									if ae == 2 {
										aT = 6
									} else {
										aT = 5
									}
									L = 63
									N = 2
									bn = *(*int32)(unsafe.Add(a, uint32(b+K&L<<(uint(N)%32))))
									aU = bn + j
									bo = *(*int32)(unsafe.Add(a, uint32(b+aU&L<<(uint(N)%32))))
									aV = bo + n
									bp = *(*int32)(unsafe.Add(a, uint32(b+aV&L<<(uint(N)%32))))
									aW = bp + s
									bq = *(*int32)(unsafe.Add(a, uint32(b+aW&L<<(uint(N)%32))))
									h = bq + K
									r = aW
									ac = aU
									H = aV
									i = aR
									aL = ae
									ad = aT
									continue
								}
								break
								break
							}
							aX = 65535
							aY = 16
							*(*int32)(unsafe.Add(a, uint32(G)+4)) = s&aX | K<<(uint(aY)%32)
							*(*int32)(unsafe.Add(a, uint32(G))) = j&aX | n<<(uint(aY)%32)
							bx = *(*int64)(unsafe.Add(a, uint32(d)+8))
							*(*int64)(unsafe.Add(a, uint32(k))) = bx
						} else {
						}
						aZ = F + k
						br = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
						a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
						*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(a0)
						bs = a0 ^ br
						*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(bs)
						O = 1
						a1 = (F + O) & 7
						a2 = aH - O
						if a2 != 0 {
							F = a1
							aa = aa + O
							ab = ab + O
							aH = a2
							continue
						}
						break
						break
					}
					P = a1
				}
			}
			*(*int32)(unsafe.Add(a, uint32(ak))) = P
			m.G0 = d + 16
			Q = ai - c
			if uint32(Q) < uint32(c) {
				a3 = Q
			} else {
				a3 = c
			}
			if Q != 0 {
				R = t + c
				S = u + c
				T = Q
				U = a3
				t = R
				u = S
				ai = T
				c = U
				continue
			}
			break
			break
		}
		bt = *(*int32)(unsafe.Add(a, uint32(o)+12))
		a4 = bt
	} else {
		a4 = af
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = a4
	m.G0 = o + 16
	return 1
}
func Fn20261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn20369(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 75019
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8646157
	Fn19918(m, 11, 9006668, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 75026
	*(*int32)(unsafe.Add(a, uint32(b))) = 8646157
	Fn19918(m, 11, 9006668, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 75004
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8646157
	Fn19918(m, 11, 9006668, b+16)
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
func Fn20397(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var h, F, b, G, i, s, j, t, u, H, v, w, I, k, d, e int32
	var f, g, l, n, J, c, K, L, x, N, y, o, p, O, q, P int32
	var z, A, Q, R, B, S, C, D, E, r int32
	h = 0
	F = m.G0
	b = F - 16
	m.G0 = b
	if l5 <= h {
		r = h
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	s = l6 + 40
	j = s
	t = -1
d:
	u = t + 1
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	v = j + 4
	if H <= l4 {
		j = v
		t = u
		goto d
	}
	w = 1
	I = *(*int32)(unsafe.Add(a, uint32(v-28)))
	k = l3
	d = l4 + w
	e = I
	f = u
	g = G
	l = l4 << (uint(w) % 32)
	n = l4 << 2
e:
	J = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	c = int32(*(*uint16)(unsafe.Add(a, uint32(J+l))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if K == 0 {
		goto f
	}
g:
	x = Fn20369(m, l0, c, b+12)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if x != 0 {
		o = x
		p = g
		goto h
	}
i:
	if g-l1 < c {
		goto j
	}
	y = g - c
	o = y
	p = y
h:
	O = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	q = *(*int32)(unsafe.Add(a, uint32(O+n)))
	if uint32(e) <= uint32(q) {
		goto c
	}
	if uint32(c+q) <= uint32(e) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 81002
	*(*int32)(unsafe.Add(a, uint32(b))) = 8646157
	Fn19918(m, 11, 9006668, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
j:
	r = 1
a:
	m.G0 = b + 16
	return r
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
	r = h
	goto a
c:
	if c != 0 {
		goto l
	}
m:
	z = o - i
	A = 8
	Q = z<<(uint(A)%32) | int32(uint32(z&65280)>>(uint(A)%32))
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(Q)
	if d < l4+l5 {
		goto n
	}
	goto k
f:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if L == 0 {
		goto i
	}
	goto g
b:
	return 0
l:
	base.MemoryCopy(m, o, q, c)
	goto m
n:
	R = *(*int32)(unsafe.Add(a, uint32(s+f<<2)))
	if R <= d {
		goto o
	}
	C = e
	D = f
p:
	E = 2
	k = k + E
	d = d + 1
	e = C
	f = D
	g = p
	l = l + E
	n = n + 4
	goto e
o:
	B = f + 1
	S = *(*int32)(unsafe.Add(a, uint32(l6+16+B<<2)))
	C = S
	D = B
	goto p
}
func Fn20568(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, c, B, C, k, l, n, f, o, D, p, q, r, E, F, b int32
	var G, d, s, H, I, t, J, K, L, N, O, u, v, e, P, g int32
	var h, i, w, Q, R, x, y, z, S, T, U, j int32
	A = m.G0
	c = A - 16
	m.G0 = c
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+23)))
	if B&1 != 0 {
		goto e
	}
	q = l1 + 52
f:
	r = 0
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	b = Fn20112(m, l0, r, E, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if d == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(s)+528))
	if H == 0 {
		goto g
	}
h:
	Fn19920(m, s, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = b
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+21)))
	L = K | 1024
	*(*uint16)(unsafe.Add(a, uint32(l1)+21)) = uint16(L)
	if b == 0 {
		j = r
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N + 1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+21)))
	if O&2 == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if v != 0 {
		goto i
	}
j:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	Fn19984(m, l0, 8569922, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	U = T | 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(U)
	j = z
c:
	m.G0 = c + 16
	return j
e:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(C)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if l == 0 {
		goto k
	}
	n = -1
	f = k + 12
l:
	o = n + 1
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if D != l {
		n = o
		f = f + 16
		goto l
	}
	p = o
m:
	q = k + p<<4
	goto f
k:
	p = -32768
	goto m
a:
	return 0
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+24))
	t = I - 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = t
	if t != 0 {
		goto b
	}
	goto h
d:
	j = b
	goto c
i:
	e = v
n:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	g = u
	h = P
o:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if i == w {
		goto p
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[114]))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[114]))))
	if Q != R {
		goto q
	}
r:
	x = 1
	g = g + x
	h = h + x
	goto o
q:
	y = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if y != 0 {
		e = y
		goto n
	}
	goto j
p:
	if i != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = e
	goto d
}
func Fn20600(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn20600(m, l0, l1, R)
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
	e = Fn20084(m, k, base.I64_extend_i32_u(z<<2+8))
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
	Fn20627(m, l0, c, -1, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	Fn19945(m, k, e)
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
	J = Fn20512(m, l0, H, I)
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
	P = Fn20582(m, l0, 14126, c)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		goto a
	}
b:
	return
h:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	N = Fn20487(m, l0, 44, L, j)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	goto i
}
func Fn20873(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, z, e, A, s, k, b, c, l, n, B, C, t, f, D, E int32
	var F, G, d, g, o, H, I, h, u, v, J, K, L, p, q, N int32
	var O, P, Q, i, w, r, R, S, T int32
	var U, V, j int64
	var x float64
	_ = G
	y = Fn19928(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto d
	}
	e = Fn19930(m, base.I64_extend_i32_s(l1<<2|1))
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
	Fn20071(m, l0, e, base.I64_extend_i32_s(r-e), 14052, 16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return
d:
	Fn20064(m, l0)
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
	G = Fn20109(m, D, f+8, E, F)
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
func Fn21315(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, b, u, v, d, w, x, y, l, z, A, n, o, e, B, f int32
	var C, D, E, F, G, H, I, J, K, g, h, L, p, N, i, O int32
	var P, Q, R, S, c, T, U, V, W, q, X, j int32
	var k, Y, Z, r, aa, s int64
	_, _, _, _ = F, H, J, T
	t = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if t != 0 {
		goto g
	}
h:
	j = 0
c:
	return j
g:
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	u = Fn20092(m, b, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	if u != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+100))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if w&144 != 0 {
		goto i
	}
	y = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(y)
	*(*int64)(unsafe.Add(a, uint32(d))) = k
b:
	Y = int64(*(*int32)(unsafe.Add(a, uint32(l0)+16)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	z = Fn20092(m, b, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto d
	}
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	o = 0
	e = Fn19988(m, n+40, l, Y, o, o)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f)+84)))
	*(*uint8)(unsafe.Add(a, uint32(n)+58)) = uint8(C)
	if e != 0 {
		goto j
	}
k:
	H = Fn19972(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 0
l:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if 0 < Z {
		goto m
	}
n:
	p = Fn19982(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+151)) = uint8(O)
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	P = 65282
	*(*uint16)(unsafe.Add(a, uint32(b)+148)) = uint16(P)
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	if p == i {
		goto o
	}
e:
	R = Fn19983(m, h, p)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = R
f:
	T = Fn20092(m, b, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aa != 0 {
		j = c
		goto c
	}
	if c != 0 {
		j = c
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = *(*int64)(unsafe.Add(a, uint32(V)+40))
	W = base.I32_rem_u_s(base.I32_wrap_i64(s), int32(97))
	q = l0 + W<<2
	X = *(*int32)(unsafe.Add(a, uint32(q)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = X
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+112)) = l1
	goto h
a:
	return 0
i:
	Fn19987(m, d, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
d:
	J = Fn19972(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = g
	if b == g {
		c = g
		goto f
	}
	goto l
j:
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = e
	Fn19992(m, f, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	F = Fn19983(m, E, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto k
m:
	Fn19981(m, h, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto n
o:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if Q == 0 {
		c = 0
		goto f
	}
	goto e
	goto e
}
func Fn21360(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	v = *(*int32)(unsafe.Add(a, _consts[115]))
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
	Fn21522(m, l0, 9007647, b)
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
	u = *(*int32)(unsafe.Add(a, _consts[115]))
	if 0 < u {
		goto e
	}
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	e = Fn21683(m, b - -64, 255, 9007472, b+48)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if e != 255 {
		goto h
	}
	p = 9226456
i:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if B&8 == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if q != 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, _consts[115]))
	if E <= 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b - -64
	Fn21522(m, l0, 8559703, b+16)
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
	k = 9291694
n:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	l = Fn21683(m, g, f, 9006739, b+32)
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
	o = 9226456
q:
	p = o
	goto i
m:
	k = 9357320
	goto n
p:
	o = 9357320
	goto q
j:
	C = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if C <= 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[115]))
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
func Fn21430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var a, b, o, p, t, u, v, z, w, d, q, x, f, e, y, g int32
	var h, i, j, k, l, r, s, n int32
	a = 0
	if l2 != 0 {
		goto h
	}
i:
	if l3 != 0 {
		goto j
	}
k:
	if l1 == 0 {
		g = a
		h = a
		i = a
		j = a
		goto a
	}
	b = a
l:
	o = l0 + b
	p = int32(*(*uint8)(unsafe.Add(c, uint32(o))))
	if p == 0 {
		goto m
	}
	if uint32((p-48)&255) < 10 {
		goto d
	}
	switch p - 37 {
	case 0:
		goto n
	default:
		g = b
		h = b
		i = a
		j = a
	case 9, 21, 28, 29, 30, 31, 32, 33, 60, 61, 62, 63, 64, 65:
		goto d
	}
a:
	if l1 != h {
		n = a
		goto c
	}
	k = g
	l = i
	r = j
e:
	if l2 == 0 {
		goto f
	}
	if k == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(c, uint32(l2)+4)) = k
	*(*int32)(unsafe.Add(c, uint32(l2))) = l0
f:
	s = 1
	if l3 == 0 {
		n = s
		goto c
	}
	if l == 0 {
		n = s
		goto c
	}
	*(*int32)(unsafe.Add(c, uint32(l3)+4)) = l
	*(*int32)(unsafe.Add(c, uint32(l3))) = r
	n = s
c:
	return n
h:
	*(*int64)(unsafe.Add(c, uint32(l2))) = 0
	goto i
j:
	*(*int64)(unsafe.Add(c, uint32(l3))) = 0
	goto k
n:
	u = 1
	v = int32(*(*uint8)(unsafe.Add(c, uint32(o+u))))
	if v != 50 {
		goto o
	}
	z = int32(*(*uint8)(unsafe.Add(c, uint32(o+2))))
	w = 53 - z
p:
	if w != 0 {
		goto q
	}
	d = b + 3
r:
	q = d + l0
	if uint32(l1) <= uint32(d) {
		g = b
		h = d
		i = a
		j = q
		goto a
	}
	x = l1 - d
	f = a
s:
	e = int32(*(*uint8)(unsafe.Add(c, uint32(f+(l0+d)))))
	if e == 0 {
		goto g
	}
	if uint32((e&223-65)&255) < 26 {
		goto b
	}
	if uint32((e-48)&255) < 10 {
		goto b
	}
	if uint32(e-45) < 2 {
		goto b
	}
	if e == 126 {
		goto b
	}
	if e != 95 {
		goto g
	}
b:
	y = f + 1
	if x != y {
		f = y
		goto s
	}
	k = b
	l = x
	r = q
	goto e
t:
	k = l1
	l = a
	r = a
	goto e
m:
	g = b
	h = b
	i = a
	j = a
	goto a
d:
	t = b + 1
	if l1 != t {
		b = t
		goto l
	}
	goto t
o:
	w = 50 - v
	goto p
q:
	d = b + u
	goto r
g:
	g = b
	h = d + f
	i = f
	j = q
	goto a
}
func Fn21947(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var o, s, g, c, t, u, v, k, d, l, e, w, x, h, y, f int32
	var z, A, i, B, b, C, D, E, F, n, p, G, H, j int32
	var q, I, J, r int64
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = m.G0
	g = s - 32
	c = l1 + 1728
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	v = u | 1
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(v)
	if o != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	j = c
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	return
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = C
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l))) = D
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	r = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if r == l2 {
		goto f
	}
	if l2 < r {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	j = c
	goto a
c:
	b = d
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	k = g
	d = o
	l = g
d:
	q = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if l2 < q {
		goto h
	}
	if l2 <= q {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if f == 0 {
		goto c
	}
	J = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if l2 <= J {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	A = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if A == 0 {
		b = f
		goto b
	}
	i = f
j:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = i
	B = *(*int32)(unsafe.Add(a, uint32(i+4)))
	k = i
	d = B
	goto d
h:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto c
	}
	I = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if I <= l2 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if x == 0 {
		b = e
		goto b
	}
	h = e
l:
	*(*int32)(unsafe.Add(a, uint32(l))) = h
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	d = y
	l = h
	goto d
k:
	h = d
	goto l
i:
	i = d
	goto j
f:
	n = b
m:
	p = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if p != 0 {
		n = p
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = c
	j = b
	goto a
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	j = c
	goto a
}
func Fn21982(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, e, P, u, v, w, Q, R, f, b, x, S, T, y, z, A int32
	var U, V, B, g, C, W, X, Y, Z, d, aa, ab, ac, D, ad, E int32
	var ae, af, h, F, i, j, c, k, G, l, H, n, I, o, ag, ah int32
	var p, q, J, ai, K, aj, L, ak, al, r, am, an, N, ao, ap, s int32
	var O int32
	t = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+62)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[116]))))
	v = u & l1
	w = *(*int32)(unsafe.Add(a, uint32(e+v<<2)))
	if w == t {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = t
	b = v
	x = w
b:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b+R))))
	if uint32(S) < uint32(f&255) {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b+Q))))
	if l1 != T {
		goto c
	}
	if l2 != 0 {
		goto d
	}
	B = e
e:
	g = b & 255
	C = g << 2
	W = *(*int32)(unsafe.Add(a, uint32(B+C)))
	X = *(*int32)(unsafe.Add(a, _consts[117]))
	m.T0[X].(func(*base.Module, int32))(m, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = 0
	*(*int32)(unsafe.Add(a, uint32(Z+C))) = d
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aa+g))) = uint8(d)
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(ab+g))) = uint8(d)
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+60)))
	D = 1
	ad = ac - D
	*(*uint16)(unsafe.Add(a, uint32(l0)+60)) = uint16(ad)
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+62)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[116]))))
	h = af & (b + D)
	F = *(*int32)(unsafe.Add(a, uint32(E+h<<2)))
	if F == d {
		goto a
	}
	j = h
	k = h
	l = E
	n = b
	o = F
	i = j
	c = k
	G = l
	H = n
	I = o
g:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag+c))))
	if ah == 0 {
		goto a
	}
	p = H & 255
	q = 2
	*(*int32)(unsafe.Add(a, uint32(G+p<<(uint(q)%32)))) = I
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c+J))))
	*(*uint8)(unsafe.Add(a, uint32(J+p))) = uint8(ai)
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c+K))))
	L = 1
	ak = aj - L
	*(*uint8)(unsafe.Add(a, uint32(K+p))) = uint8(ak)
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = 0
	*(*int32)(unsafe.Add(a, uint32(al+c<<(uint(q)%32)))) = r
	am = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(am+c))) = uint8(r)
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(an+c))) = uint8(r)
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+62)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[116]))))
	s = ap & (i + L)
	O = *(*int32)(unsafe.Add(a, uint32(N+s<<(uint(q)%32))))
	if O != 0 {
		j = s
		k = s
		l = N
		n = i
		o = O
		i = j
		c = k
		G = l
		H = n
		I = o
		goto g
	}
a:
	return
c:
	y = 1
	z = (b + y) & u
	A = *(*int32)(unsafe.Add(a, uint32(e+z<<2)))
	if A != 0 {
		f = f + y
		b = z
		x = A
		goto b
	}
	goto a
d:
	Fn22182(m, x)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		V = *(*int32)(unsafe.Add(a, uint32(l0)))
		B = V
		goto e
	}
f:
	return
}
func Fn21998(m *base.Module, l0 int32) {
	a := m.M
	var l, n, o, b, p, d, q, e, r, f, s, t, g, u, v, w int32
	var h, x, i, y, j, z, A, B, C int32
	var c, k int64
	l = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, uint32(l0)+296)) = l
	n = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(l0)+292)) = n
	o = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, uint32(l0)+280)) = o
	b = l0 + 780
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = c
	p = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+62)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 832
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 824
	*(*int32)(unsafe.Add(a, uint32(b))) = l0 + 792
	*(*int32)(unsafe.Add(a, uint32(l0)+348)) = 14646
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = 14780
	k = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+448)) = k
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+400)) = d
	*(*uint8)(unsafe.Add(a, uint32(l0)+1024)) = uint8(d)
	q = 30
	*(*uint16)(unsafe.Add(a, uint32(l0)+1004)) = uint16(q)
	*(*int64)(unsafe.Add(a, uint32(l0)+328)) = k
	e = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1018)) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(l0)+728)) = 60000
	*(*int32)(unsafe.Add(a, uint32(l0)+720)) = 86400
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = e
	r = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	*(*int32)(unsafe.Add(a, uint32(l0)+1029)) = r&-245769 | 180224
	f = l0 + 520
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+78)))
	t = s | 19
	*(*uint8)(unsafe.Add(a, uint32(f)+78)) = uint8(t)
	g = l0 + 616
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g)+78)))
	v = u | 19
	*(*uint8)(unsafe.Add(a, uint32(g)+78)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+716)) = 83886080
	*(*int64)(unsafe.Add(a, uint32(l0)+888)) = 15
	*(*int64)(unsafe.Add(a, uint32(l0)+880)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+876)) = 420
	w = *(*int32)(unsafe.Add(a, uint32(l0)+1033))
	*(*int32)(unsafe.Add(a, uint32(l0)+1033)) = w | 196608
	h = l0 + 520
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = 0
	x = 6
	*(*uint8)(unsafe.Add(a, uint32(h)+77)) = uint8(x)
	i = l0 + 616
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = 0
	y = 6
	*(*uint8)(unsafe.Add(a, uint32(i)+77)) = uint8(y)
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+904)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+896)) = 0
	z = 1000
	*(*uint16)(unsafe.Add(a, uint32(l0)+1006)) = uint16(z)
	*(*int64)(unsafe.Add(a, uint32(l0)+988)) = 257698037820
	A = 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+1027)) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(l0)+736)) = 281474976727040
	*(*int64)(unsafe.Add(a, uint32(l0)+996)) = 21474836489
	*(*int64)(unsafe.Add(a, uint32(l0)+968)) = 60000
	*(*int64)(unsafe.Add(a, uint32(l0)+936)) = 200
	*(*uint8)(unsafe.Add(a, uint32(l0)+1025)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(l0)+440)) = 86400000
	*(*int64)(unsafe.Add(a, uint32(l0)+432)) = 118000
	B = *(*int32)(unsafe.Add(a, uint32(l0)+1033))
	*(*int32)(unsafe.Add(a, uint32(l0)+1033)) = B&-3670241 | 128
	C = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	*(*int32)(unsafe.Add(a, uint32(l0)+1029)) = C&2147221359 | -2147483632
	return
}
func Fn22147(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+78)))
	if b&32 != 0 {
		goto b
	}
c:
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, _consts[117]))
	m.T0[d].(func(*base.Module, int32))(m, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, _consts[117]))
	m.T0[g].(func(*base.Module, int32))(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, _consts[117]))
	m.T0[j].(func(*base.Module, int32))(m, i)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, _consts[117]))
	m.T0[n].(func(*base.Module, int32))(m, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, _consts[117]))
	m.T0[q].(func(*base.Module, int32))(m, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = *(*int32)(unsafe.Add(a, _consts[117]))
	m.T0[t].(func(*base.Module, int32))(m, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	w = *(*int32)(unsafe.Add(a, _consts[117]))
	m.T0[w].(func(*base.Module, int32))(m, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	z = *(*int32)(unsafe.Add(a, _consts[117]))
	m.T0[z].(func(*base.Module, int32))(m, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	C = *(*int32)(unsafe.Add(a, _consts[117]))
	m.T0[C].(func(*base.Module, int32))(m, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	F = *(*int32)(unsafe.Add(a, _consts[117]))
	m.T0[F].(func(*base.Module, int32))(m, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	I = *(*int32)(unsafe.Add(a, _consts[117]))
	m.T0[I].(func(*base.Module, int32))(m, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	L = *(*int32)(unsafe.Add(a, _consts[117]))
	m.T0[L].(func(*base.Module, int32))(m, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	P = *(*int32)(unsafe.Add(a, _consts[117]))
	m.T0[P].(func(*base.Module, int32))(m, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	S = *(*int32)(unsafe.Add(a, _consts[117]))
	m.T0[S].(func(*base.Module, int32))(m, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	V = *(*int32)(unsafe.Add(a, _consts[117]))
	m.T0[V].(func(*base.Module, int32))(m, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Y = *(*int32)(unsafe.Add(a, _consts[117]))
	m.T0[Y].(func(*base.Module, int32))(m, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ab = *(*int32)(unsafe.Add(a, _consts[117]))
	m.T0[ab].(func(*base.Module, int32))(m, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ae = *(*int32)(unsafe.Add(a, _consts[117]))
	m.T0[ae].(func(*base.Module, int32))(m, ad)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+78)))
		ah = ag & 223
		*(*uint8)(unsafe.Add(a, uint32(l0)+78)) = uint8(ah)
		goto c
	}
a:
	return
}
func Fn22165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, o, A, B, e, C, c, p, d, D, f, E, q, F, j, r int32
	var G, H, I, s, J, K, k, L, N, t, l, h, g, u, b, O int32
	var P, Q, v, R, w, S, x, T, U, V, W, i, y, z int32
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	if l1 != 0 {
		goto b
	}
	z = 0
c:
	return z
b:
	if 16000000 < uint32(l1) {
		goto d
	}
	o = 2
	A = base.I32_div_u_s(l1+o, int32(3))
	B = *(*int32)(unsafe.Add(a, _consts[121]))
	e = m.T0[B].(func(*base.Module, int32) int32)(m, A<<(uint(o)%32)|1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto e
	}
	if e == 0 {
		goto f
	}
	if uint32(l1) < 3 {
		goto g
	}
	c = l0
	p = l1
	d = e
h:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	f = 2
	E = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(f)%32)))+uint32(_consts[122]))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(E)
	q = 1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	j = 4
	r = c + q
	G = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(F<<(uint(j)%32)&48|int32(uint32(G)>>(uint(j)%32)))+uint32(_consts[122]))))
	*(*uint8)(unsafe.Add(a, uint32(d+q))) = uint8(H)
	I = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	s = c + f
	J = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(I<<(uint(f)%32)&60|int32(uint32(J)>>6))+uint32(_consts[122]))))
	*(*uint8)(unsafe.Add(a, uint32(d+f))) = uint8(K)
	k = 3
	L = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L&63)+uint32(_consts[122]))))
	*(*uint8)(unsafe.Add(a, uint32(d+k))) = uint8(N)
	t = c + k
	l = d + j
	h = p - k
	if uint32(f) < uint32(h) {
		c = t
		p = h
		d = l
		goto h
	}
	if h == 0 {
		i = l
		goto a
	}
	g = t
	u = h
	b = l
i:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(O)>>2))+uint32(_consts[122]))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(P)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	v = Q << 4 & 48
	if u == 1 {
		goto j
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	x = 4
	T = int32(*(*uint8)(unsafe.Add(a, uint32(v|int32(uint32(S)>>(uint(x)%32)))+uint32(_consts[122]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(T)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U<<2&60)+uint32(_consts[122]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(V)
	W = 61
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(W)
	i = b + x
a:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(l3))) = i - e
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	z = y
	goto c
d:
	return 100
e:
	return 0
f:
	return 27
g:
	g = l0
	u = l1
	b = e
	goto i
j:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[122]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(R)
	w = 61
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(w)
	i = b + 4
	goto a
}
func Fn22288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn22247(m, l0, g)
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
	k = Fn22274(m, l0, E)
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
	s = Fn22301(m, l0, G, H+l2, e+12, 0, l3)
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
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = -4294967295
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
	g = Fn22250(m, l0, j)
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
	v = Fn22301(m, l0, P, Q+l2, e+12, u, l3)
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
	Fn22247(m, l0, x)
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
	Fn22242(m, l0, 8999358)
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
	X = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = X
	goto v
r:
	Z = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = Z
	goto s
m:
	z = -7
	goto n
h:
	ab = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = ab
	goto i
}
func Fn22306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, n, c, e, h, o, f, p, q, r, s, t, g, u, v, w int32
	var x, i, j, d, y, z, A, B, C, D, E, k, l, F, G int32
	var H int64
	b = l3
	n = m.G0
	c = n - 256
	m.G0 = c
	if l0 == 0 {
		goto d
	}
	if l1 == 0 {
		goto d
	}
	if l2 == 0 {
		goto e
	}
	if uint32(b-1) <= 255 {
		goto f
	}
	Fn22217(m, l0, l1, 8192, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	Fn22247(m, l0, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+580)) = 0
e:
	if l4 != 0 {
		goto g
	}
	*(*uint16)(unsafe.Add(a, uint32(l1)+22)) = uint16(b)
	if b == 0 {
		goto d
	}
h:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	*(*int32)(unsafe.Add(a, uint32(l1)+200)) = F | 8192
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = G | 16
d:
	m.G0 = c + 256
	return
f:
	e = 0
	h = base.B2i32(b == e)
	if h == e {
		goto i
	}
j:
	Fn22217(m, l0, l1, 8192, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = Fn22249(m, l0, 256)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+116)) = f
	base.MemoryFill(m, f, int32(255), int32(256))
	if h == 0 {
		goto k
	}
l:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	*(*int32)(unsafe.Add(a, uint32(l1)+200)) = q | 8192
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r | 16
	s = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	Fn22247(m, l0, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = Fn22249(m, l0, 256)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+580)) = g
	base.MemoryFill(m, g, int32(255), int32(256))
	if b == e {
		goto e
	}
	base.MemoryCopy(m, g, c, b)
	goto e
i:
	base.MemoryCopy(m, c, l2, b)
	goto j
a:
	return
k:
	base.MemoryCopy(m, f, c, b)
	goto l
g:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if 15 < uint32(i) {
		goto b
	}
	j = -1
	d = int32(int64(j<<(uint(i)%32)) ^ int64(j))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	switch y {
	case 0:
		goto m
	default:
	case 2:
		goto n
	}
b:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+8)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+128)) = uint16(E)
	H = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l1)+120)) = H
	k = 1
	if uint32(b) <= uint32(k) {
		goto o
	}
	l = b
p:
	*(*uint16)(unsafe.Add(a, uint32(l1)+22)) = uint16(l)
	goto h
c:
	Fn22234(m, l0, 8734864)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
n:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+2)))
	if uint32(d) < uint32(A) {
		goto c
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+4)))
	if uint32(d) < uint32(B) {
		goto c
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+6)))
	if uint32(C) <= uint32(d) {
		goto b
	}
	goto c
m:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+8)))
	if uint32(d) < uint32(z) {
		goto c
	}
	goto b
o:
	l = k
	goto p
}
func Fn22327(m *base.Module, l0 int32) int32 {
	e := m.M
	var u, v, b, R, a, w, d, c, g, x, y, h, z, i, A, B int32
	var j, k, C, D, E, l, F, n, G, H, o, p, I, J, K, q int32
	var r, L, N, s, t, O, P, Q, f int32
	u = -1
	v = *(*int32)(unsafe.Add(e, uint32(l0)+376))
	if 32767 < uint32(v) {
		f = u
		goto a
	}
	b = *(*int32)(unsafe.Add(e, uint32(l0)+364))
	if 32767 < uint32(b) {
		f = u
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+436)))
	if R != 0 {
		goto b
	}
	f = (v + 1) * b
a:
	return f
b:
	a = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+442)))
	w = 3
	d = int32(uint32(a) >> (uint(w) % 32))
	c = *(*int32)(unsafe.Add(e, uint32(l0)+360))
	g = int32(uint32(c+7) >> (uint(w) % 32))
	if g != 0 {
		goto c
	}
	h = 0
d:
	z = 3
	i = int32(uint32(c+z) >> (uint(z) % 32))
	if i != 0 {
		goto e
	}
	j = h
f:
	k = int32(uint32(c+3) >> 2)
	if k != 0 {
		goto g
	}
	l = j
h:
	F = c + 1
	n = int32(uint32(F) >> 2)
	if n != 0 {
		goto i
	}
	o = l
j:
	p = int32(uint32(F) >> 1)
	if p != 0 {
		goto k
	}
	q = o
l:
	r = int32(uint32(c) >> 1)
	if r != 0 {
		goto m
	}
	t = q
n:
	if c == 0 {
		f = t
		goto a
	}
	O = 7
	if uint32(O) < uint32(a) {
		goto o
	}
	P = int32(uint32(c*a+O) >> 3)
p:
	Q = 1
	return (P+Q)*int32(uint32(b)>>(uint(Q)%32)) + t
c:
	x = 7
	if uint32(x) < uint32(a) {
		goto q
	}
	y = int32(uint32(g*a+x) >> 3)
r:
	h = (y + 1) * int32(uint32(b+7)>>3)
	goto d
q:
	y = g * d
	goto r
e:
	A = 7
	if uint32(A) < uint32(a) {
		goto s
	}
	B = int32(uint32(a*i+A) >> 3)
t:
	j = (B+1)*int32(uint32(b+7)>>3) + h
	goto f
s:
	B = i * d
	goto t
g:
	C = 7
	if uint32(C) < uint32(a) {
		goto u
	}
	D = int32(uint32(a*k+C) >> 3)
v:
	E = 3
	l = (D+1)*int32(uint32(b+E)>>(uint(E)%32)) + j
	goto h
u:
	D = k * d
	goto v
i:
	G = 7
	if uint32(G) < uint32(a) {
		goto w
	}
	H = int32(uint32(a*n+G) >> 3)
x:
	o = (H+1)*int32(uint32(b+3)>>2) + l
	goto j
w:
	H = n * d
	goto x
k:
	I = 7
	if uint32(I) < uint32(a) {
		goto y
	}
	J = int32(uint32(a*p+I) >> 3)
z:
	K = 1
	q = (J+K)*int32(uint32(b+K)>>2) + o
	goto l
y:
	J = p * d
	goto z
m:
	L = 7
	if uint32(L) < uint32(a) {
		goto A
	}
	N = int32(uint32(a*r+L) >> 3)
B:
	s = 1
	t = (N+s)*int32(uint32(b+s)>>(uint(s)%32)) + q
	goto n
A:
	N = r * d
	goto B
o:
	P = c * d
	goto p
}
func Fn22537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, u, g, h, i, H, v, w, j, b, k, e, l, x, f, y int32
	var z, n, A, o, p, B, q, C, D, c, r, E, s, I, t, F int32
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
	c = C
	r = D + v
	E = u
e:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	I = 255
	*(*uint8)(unsafe.Add(a, uint32(c+3))) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c+2))) = uint8(s)
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(c+t))) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(s)
	F = E - t
	if F != 0 {
		c = c + 4
		r = r + t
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
	e = k + v
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	x = 3
	f = 255
	*(*uint8)(unsafe.Add(a, uint32(b+x))) = uint8(f)
	y = 2
	*(*uint8)(unsafe.Add(a, uint32(b+y))) = uint8(l)
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(b+z))) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(l)
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e+z))))
	*(*uint8)(unsafe.Add(a, uint32(b+7))) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(b+6))) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b+5))) = uint8(n)
	A = 4
	*(*uint8)(unsafe.Add(a, uint32(b+A))) = uint8(n)
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e+y))))
	*(*uint8)(unsafe.Add(a, uint32(b+11))) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(b+10))) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b+9))) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b+8))) = uint8(o)
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e+x))))
	*(*uint8)(unsafe.Add(a, uint32(b+15))) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(b+14))) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(b+13))) = uint8(p)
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
func Fn22564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	I = 4095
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
	f = 4095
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
func Fn22567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	I = 4095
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
	f = 4095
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
func Fn22568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	I = 4095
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
	f = 4095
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
func Fn22715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, O, P, o, f, w, c, d, x, Q, R, h, y, i, z, S int32
	var A, B, T, j, U, V, W, p, C, q, D, e, g, E, F, b int32
	var X, G, H, k, Y, Z, I, aa, ab, l, ac, J, ad, ae, r, af int32
	var ag, K, n, s, t, u, ah, L, ai, N, aj int32
	v = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if v < O {
		P = *(*int32)(unsafe.Add(a, uint32(l3)))
		o = v
		for {
			f = 2
			w = o << (uint(f) % 32)
			c = *(*int32)(unsafe.Add(a, uint32(P+w)))
			d = *(*int32)(unsafe.Add(a, uint32(l2+w)))
			x = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
			*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(x)
			Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
			R = int32(uint32(Q+x*3+f) >> (uint(f) % 32))
			*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(R)
			h = c + f
			y = d + 1
			i = *(*int32)(unsafe.Add(a, uint32(l1)+40))
			z = i - f
			if z == 0 {
				n = y
				s = c
				t = h
			} else {
				if i&1 == 0 {
					p = y
					C = c
					q = h
					D = z
				} else {
					S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
					A = 3
					B = S * A
					T = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
					j = 2
					U = int32(uint32(B+T+1) >> (uint(j) % 32))
					*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(U)
					V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
					W = int32(uint32(B+V+j) >> (uint(j) % 32))
					*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(W)
					p = d + j
					C = h
					q = c + 4
					D = i - A
				}
				if i == 3 {
					n = p
					s = h
					t = q
				} else {
					e = p
					g = q - 2
					E = C
					F = D
					for {
						b = 2
						X = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
						G = 3
						H = X * G
						k = 1
						Y = int32(*(*uint8)(unsafe.Add(a, uint32(e-k))))
						Z = int32(uint32(H+Y+k) >> (uint(b) % 32))
						*(*uint8)(unsafe.Add(a, uint32(g+b))) = uint8(Z)
						I = e + k
						aa = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
						ab = int32(uint32(H+aa+b) >> (uint(b) % 32))
						*(*uint8)(unsafe.Add(a, uint32(E)+3)) = uint8(ab)
						l = g + 4
						ac = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
						J = ac * G
						ad = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
						ae = int32(uint32(J+ad+k) >> (uint(b) % 32))
						*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(ae)
						r = e + b
						af = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
						ag = int32(uint32(J+af+b) >> (uint(b) % 32))
						*(*uint8)(unsafe.Add(a, uint32(g+5))) = uint8(ag)
						K = F - b
						if K != 0 {
							e = r
							g = l
							E = l
							F = K
							continue
						}
						break
						break
					}
					n = r
					s = l
					t = g + 6
				}
			}
			u = 1
			ah = int32(*(*uint8)(unsafe.Add(a, uint32(n-u))))
			L = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
			ai = int32(uint32(ah+L*3+u) >> 2)
			*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(ai)
			*(*uint8)(unsafe.Add(a, uint32(s)+3)) = uint8(L)
			N = o + u
			aj = *(*int32)(unsafe.Add(a, uint32(l0)+312))
			if N < aj {
				o = N
				continue
			}
			break
			break
		}
	} else {
	}
	return
}
func Fn23095(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = b, d, f, h, j, l, o, q, s, u, w, y, A, C, E, G
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = I, K, N, P, R, T, V, X, Z, ab, ad, af, ah, aj, al, an
	_, _, _, _, _, _, _ = ap, ar, at, av, ax, az, aB
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23893360
	b = Fn26714(m, l0+2360)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn26714(m, l0+2296)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn26714(m, l0+2232)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn26714(m, l0+2168)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = Fn26714(m, l0+2104)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn26714(m, l0+2040)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn25590(m, l0+2000)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn25590(m, l0+1964)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn25590(m, l0+1928)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = Fn26714(m, l0+1860)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn26714(m, l0+1796)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn26714(m, l0+1732)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn26714(m, l0+1668)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn26714(m, l0+1604)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn26714(m, l0+1540)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn26714(m, l0+1476)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = Fn26714(m, l0+1412)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn26714(m, l0+1348)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn26714(m, l0+1284)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn26714(m, l0+1220)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn26714(m, l0+1156)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = Fn26714(m, l0+1092)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = Fn26714(m, l0+1028)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn26714(m, l0+964)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = Fn26714(m, l0+900)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = Fn26714(m, l0+836)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = Fn26714(m, l0+772)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn26714(m, l0+708)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = Fn26714(m, l0+644)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = Fn26714(m, l0+580)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = Fn26714(m, l0+516)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = Fn26714(m, l0+452)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = Fn26714(m, l0+388)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = Fn26714(m, l0+324)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = Fn26714(m, l0+260)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = Fn26714(m, l0+196)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = Fn26714(m, l0+132)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = Fn26714(m, l0+68)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = Fn26714(m, l0+4)
	a = m.M
	aC = m.ExcPending
	if aC == 0 {
		return l0
	}
a:
	return 0
}
func Fn23100(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	ay = Fn26720(m, l0+l1<<6+4, l2)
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
	aw = Fn26720(m, l0+l1<<6+4, l2)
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
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[126]))))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&126+aE<<1)+uint32(_consts[127]))))
	x = b&31 + aF<<2
d:
	G = 1
	H = int32(*(*uint16)(unsafe.Add(a, uint32(x<<(uint(G)%32))+uint32(_consts[127]))))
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
	aI = Fn26968(m, N+C<<1, Q)
	a = m.M
	if aI != 1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1924)) = b
	o = b + 1
	aJ = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(aJ)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24309316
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
	aL = Fn26722(m, l0+1156, c)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	e = Fn26714(m, c)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	U = 2
	p = b + U
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(U)
	*(*int32)(unsafe.Add(a, uint32(e))) = 24309316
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
	aP = Fn26722(m, l0+1220, e)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	f = Fn26714(m, e)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	q = b + 3
	aS = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(aS)
	*(*int32)(unsafe.Add(a, uint32(f))) = 24309316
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
	aU = Fn26722(m, l0+1284, f)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	g = Fn26714(m, f)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	r = b + 4
	aX = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(aX)
	*(*int32)(unsafe.Add(a, uint32(g))) = 24309316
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
	aZ = Fn26722(m, l0+1348, g)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	h = Fn26714(m, g)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	s = b + 5
	a2 = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(a2)
	*(*int32)(unsafe.Add(a, uint32(h))) = 24309316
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
	a4 = Fn26722(m, l0+1412, h)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	i = Fn26714(m, h)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	t = b + 6
	a7 = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(a7)
	*(*int32)(unsafe.Add(a, uint32(i))) = 24309316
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
	a9 = Fn26722(m, l0+1476, i)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	j = Fn26714(m, i)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	u = b + 7
	bc = 2
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(bc)
	*(*int32)(unsafe.Add(a, uint32(j))) = 24309316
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
	be = Fn26722(m, l0+1540, j)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	k = Fn26714(m, j)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	v = b + 8
	bh = 2
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(bh)
	*(*int32)(unsafe.Add(a, uint32(k))) = 24309316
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
	bj = Fn26722(m, l0+1604, k)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	l = Fn26714(m, k)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	w = b + 9
	bm = 2
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(bm)
	*(*int32)(unsafe.Add(a, uint32(l))) = 24309316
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
	bo = Fn26722(m, l0+1668, l)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = Fn26714(m, l)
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
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[127]))))
	x = b&31 + aC<<2
	goto d
q:
	if uint32(b) < 56320 {
		goto ac
	}
	F = 0
ad:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454+F)+uint32(_consts[127]))))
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
func Fn23244(m *base.Module, l0 int32) {
	a := m.M
	var q, r, s, e, t, u, v, c, d, j, k, l, n, f, w, x int32
	var o, p, b, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, g, Q, R, S, h, T, U, V, i, W, X, Y int32
	var Z int32
	_, _, _, _, _, _, _, _, _ = w, y, A, C, E, G, I, K, N
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	switch s - 3 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	case 3:
		goto h
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 2
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i != 0 {
		goto k
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	Z = m.G0
	m.G0 = Z + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	m.T0[R].(func(*base.Module, int32))(m, g)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c-4)))
	if d == 0 {
		goto d
	}
	j = c + d*96
	k = d & 7
	if k != 0 {
		goto l
	}
	p = j
m:
	if uint32((d-1)&134217727) < 7 {
		goto d
	}
	b = p - 768
n:
	y = Fn23248(m, b+672)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn23248(m, b+576)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn23248(m, b+480)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn23248(m, b+384)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn23248(m, b+288)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = Fn23248(m, b+192)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn23248(m, b+96)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn23248(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if b != c {
		b = b - 768
		goto n
	}
d:
	Fn24939(m, c-8)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	m.T0[u].(func(*base.Module, int32))(m, e)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		goto b
	}
a:
	return
l:
	l = j
	n = k
o:
	f = l - 96
	w = Fn23248(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	o = n - 1
	if o != 0 {
		l = f
		n = o
		goto o
	}
	p = f
	goto m
i:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn24939(m, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn24939(m, h)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto j
k:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	m.T0[X].(func(*base.Module, int32))(m, i)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn23248(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d int32
	_ = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23897524
	Fn23244(m, l0)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = Fn26714(m, l0+28)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		return l0
	}
a:
	return 0
}
func Fn23311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, p, f, q, g, r, s, t, u, k, v, w, c, h, x, y int32
	var z, A, l, B, C, D, d, i, E, F, G, H, n, I, J, K int32
	var e, j, L, N, O, P, o, Q, R, S, T, U int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
		goto b
	}
	if l3 <= l2 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if 0 < p {
		goto b
	}
	f = l0 + 16
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if -1 <= g {
		goto d
	}
e:
	s = Fn27095(m, b, g+1, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = u
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(v+k<<2))) = q
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 1
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if -1 <= h {
		goto h
	}
i:
	y = Fn27095(m, c, h+1, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = A
k:
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(B+l<<2))) = l1
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C + 1
j:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if -1 <= i {
		goto l
	}
m:
	F = Fn27095(m, d, i+1, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = H
o:
	I = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(I+n<<2))) = l2 + D
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = J + 1
n:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if -1 <= j {
		goto p
	}
c:
	N = Fn27095(m, e, j+1, f)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	o = P
r:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(Q+o<<2))) = K + l3
	R = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = R + 1
q:
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if S <= 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn27091(m, T, g)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g < r {
		k = g
		goto g
	}
	goto e
a:
	return
h:
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h < x {
		l = h
		goto k
	}
	goto i
l:
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i < E {
		n = i
		goto o
	}
	goto m
p:
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if j < L {
		o = j
		goto r
	}
	goto c
	goto c
}
func Fn23854(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, E, b, r, F, u, G, H, I, v, e, k, J, K, L, N int32
	var O, h, l, w, P, Q, R, S, c, s, T, x, U, V, W, y int32
	var f, n, X, Y, Z, aa, ab, i, o, z, ac, ad, d, t, ae, A int32
	var af, ag, ah, B, g, p, ai, aj, ak, al, am, j, q, C, an, ao int32
	var ap int32
	_, _, _ = H, V, ag
	D = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	switch D {
	case 0:
		goto k
	case 1:
		goto l
	default:
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	}
	Fn23747(m, l0, l1+40, l2)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	return
p:
	ao = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ao)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
	return
o:
	ad = m.G0
	d = ad - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	t = l1 + 56
	ae = *(*int32)(unsafe.Add(a, uint32(l1+40)+24))
	A = Fn26392(m, t, ae, 4, d+12, l2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if A == t {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = A
	B = 8
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(B)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
	p = *(*int32)(unsafe.Add(a, uint32(d+B)))
	if p == 0 {
		goto r
	}
	if g < -1 {
		goto b
	}
	if 0&base.B2i32(g == -1) != 0 {
		goto b
	}
	if g == -1 {
		goto s
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(p+g<<1))))
	if aj != 0 {
		goto b
	}
	j = g
	q = 8
e:
	if j <= 1023 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	C = q | -32
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j + 1
f:
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = an
v:
	m.G0 = d + 16
	return
n:
	S = m.G0
	c = S - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	s = l1 + 56
	T = *(*int32)(unsafe.Add(a, uint32(l1+40)+24))
	x = Fn26392(m, s, T, 3, c+12, l2)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if x == s {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	y = 8
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
	n = *(*int32)(unsafe.Add(a, uint32(c+y)))
	if n == 0 {
		goto x
	}
	if f < -1 {
		goto c
	}
	if 0&base.B2i32(f == -1) != 0 {
		goto c
	}
	if f == -1 {
		goto y
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(n+f<<1))))
	if Y != 0 {
		goto c
	}
	i = f
	o = 8
g:
	if i <= 1023 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	z = o | -32
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + 1
h:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ac
B:
	m.G0 = c + 16
	return
m:
	Fn23748(m, l0, l1+40)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return
l:
	Fn23747(m, l0, l1+40, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return
k:
	E = m.G0
	b = E - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	r = l1 + 56
	F = *(*int32)(unsafe.Add(a, uint32(l1+40)+24))
	u = Fn26392(m, r, F, 2, b+12, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if u == r {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	v = 8
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
	k = *(*int32)(unsafe.Add(a, uint32(b+v)))
	if k == 0 {
		goto D
	}
	if e < -1 {
		goto d
	}
	if 0&base.B2i32(e == -1) != 0 {
		goto d
	}
	if e == -1 {
		goto E
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(k+e<<1))))
	if K != 0 {
		goto d
	}
	h = e
	l = 8
i:
	if h <= 1023 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	w = l | -32
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = k
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + 1
j:
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P
H:
	m.G0 = b + 16
	return
a:
	return
C:
	H = Fn26701(m, l0, r, 3)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto H
D:
	J = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(J)
	goto j
E:
	if e != -1 {
		h = e
		l = 8
		goto i
	}
	N = Fn26959(m, k)
	a = m.M
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	h = N
	l = O
	goto i
d:
	L = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(L)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto j
F:
	w = l&31 | h<<5
	goto G
w:
	V = Fn26701(m, l0, s, 3)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto B
x:
	X = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(X)
	goto h
y:
	if f != -1 {
		i = f
		o = 8
		goto g
	}
	aa = Fn26959(m, n)
	a = m.M
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	i = aa
	o = ab
	goto g
c:
	Z = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(Z)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto h
z:
	z = o&31 | i<<5
	goto A
q:
	ag = Fn26701(m, l0, t, 3)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto v
r:
	ai = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ai)
	goto f
s:
	if g != -1 {
		j = g
		q = 8
		goto e
	}
	al = Fn26959(m, p)
	a = m.M
	am = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	j = al
	q = am
	goto e
b:
	ak = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ak)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto f
t:
	C = q&31 | j<<5
	goto u
}
func Fn24653(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, e, k, l, i, v, f, n, g, o, w, p, q, r, b, c int32
	var d, s, h, t, x, y, z, u int32
	_ = y
	if l2 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = l3
	j = 1
	if uint32(l3) <= uint32(j) {
		goto e
	}
	e = l3
f:
	k = e << 6
	if 67108863 < uint32(l3) {
		goto g
	}
	l = k | 4
h:
	i = Fn25472(m, l)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	f = i + 4
	n = e & 7
	if n != 0 {
		goto i
	}
	r = f
j:
	if 7 <= uint32((e-1)&67108863) {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	if 0 < l3 {
		goto m
	}
c:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto b
e:
	e = j
	goto f
g:
	l = -1
	goto h
a:
	return
i:
	g = f
	o = n
n:
	w = 2
	*(*uint16)(unsafe.Add(a, uint32(g+4))) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(g))) = 24309316
	p = g - -64
	q = o - 1
	if q != 0 {
		g = p
		o = q
		goto n
	}
	r = p
	goto j
k:
	b = r
o:
	c = 2
	*(*uint16)(unsafe.Add(a, uint32(b+452))) = uint16(c)
	d = 24309316
	*(*int32)(unsafe.Add(a, uint32(b+448))) = d
	*(*uint16)(unsafe.Add(a, uint32(b+388))) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b+384))) = d
	*(*uint16)(unsafe.Add(a, uint32(b+324))) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b+320))) = d
	*(*uint16)(unsafe.Add(a, uint32(b+260))) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b+256))) = d
	*(*uint16)(unsafe.Add(a, uint32(b+196))) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b+192))) = d
	*(*uint16)(unsafe.Add(a, uint32(b+132))) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b+128))) = d
	*(*uint16)(unsafe.Add(a, uint32(b+68))) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = d
	*(*uint16)(unsafe.Add(a, uint32(b+4))) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	s = b + 512
	if s != f+k {
		b = s
		goto o
	}
	goto l
m:
	h = 0
	t = l3
p:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = Fn26721(m, x+h, h+l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	u = t - 1
	if u != 0 {
		h = h - -64
		t = u
		goto p
	}
	goto c
	goto c
}
func Fn24998(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, I, J, b, K, c, L, s, t, u, v, h, N, w, i, x int32
	var O, P, Q, y, R, S, e, T, j, z, U, V, W, X, Y, d int32
	var Z, k, A, aa, ab, ac, ad, ae, af, ag, l, B, ah, f, n, ai int32
	var aj, C, ak, al, D, E, o, am, an, F, G, p, ao, H, ap, aq int32
	var ar, as, at, au, av, aw, ax, q, ay, az, r, aA, aB, aC, aD, aE int32
	var aF, aG, aH int32
	var aI, aJ int64
	_, _, _ = ae, au, ay
	g = 0
	I = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if I == g {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	if aA == 0 {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	if aD == 0 {
		goto k
	}
	aG = Fn25001(m, l1, l2)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	return aG
i:
	J = m.G0
	b = J - 112
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < K {
		r = g
		goto c
	}
	c = l1 + 44
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	switch L {
	case 0:
		i = 9357320
		goto d
	case 1:
		goto l
	case 2:
		goto m
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 112
	return r
h:
	O = Fn26871(m, 8711367, x, l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+120)) = O
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if Q == 2 {
		goto n
	}
	e = Fn25595(m, b+20, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	z = 0
	if l2 == z {
		goto o
	}
	U = *(*int32)(unsafe.Add(a, uint32(l2)))
	if U <= 0 {
		goto p
	}
q:
	d = 0
b:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < Z {
		q = g
		goto e
	}
	k = 0
	A = Fn25594(m, b - -64, d, k, k, k)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = Fn25598(m, l1+8, A)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn25597(m, c, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn25590(m, A)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+80)))
	if ag != 0 {
		goto r
	}
s:
	C = 9357320
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	switch ak {
	case 0:
		o = C
		goto f
	case 1:
		goto t
	case 2:
		goto u
	default:
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	x = i
	goto h
l:
	i = l1 + 63
	goto d
m:
	s = *(*int32)(unsafe.Add(a, uint32(c)+28))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if t != 0 {
		i = t
		goto d
	}
	u = 9357320
	v = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if v != 0 {
		goto w
	}
	h = u
x:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if N == 64 {
		goto y
	}
	w = h
z:
	x = w
	goto h
w:
	h = v
	goto x
y:
	w = u
	goto z
a:
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = -127
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = R + 1
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = S
	goto c
o:
	d = 0
	goto b
p:
	if j == 0 {
		goto A
	}
	switch z {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto q
A:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	d = 0
	goto b
C:
	X = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	d = Y
	goto b
B:
	V = *(*int32)(unsafe.Add(a, uint32(j)+4))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	d = W
	goto b
e:
	ay = Fn25590(m, e)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	r = q
	goto c
r:
	l = b - -64
	B = 8662724
	*(*int32)(unsafe.Add(a, uint32(l))) = B
	ah = Fn28022(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ah
	f = b + 56
	n = l1 + 80
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n == 0 {
		goto D
	}
	ai = Fn28022(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ai
E:
	aI = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aJ
	Fn25615(m, c, b+8, b, l2)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto s
D:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	goto E
F:
	if base.B2i32(ao == 0) == 0 {
		goto G
	}
	aw = Fn24999(m, l1, l2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	q = aw
	goto e
g:
	ao = Fn28015(m, o, p)
	a = m.M
	goto F
H:
	p = l1 + 63
	goto g
f:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	switch am {
	case 0:
		p = C
		goto g
	case 1:
		goto H
	case 2:
		goto I
	default:
		goto v
	}
t:
	o = e + 19
	goto f
u:
	al = *(*int32)(unsafe.Add(a, uint32(e)+28))
	D = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if D != 0 {
		goto J
	}
	E = 9357320
K:
	o = E
	goto f
J:
	E = D
	goto K
I:
	an = *(*int32)(unsafe.Add(a, uint32(c)+28))
	F = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if F != 0 {
		goto L
	}
	G = 9357320
M:
	p = G
	goto g
L:
	G = F
	goto M
G:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 23943436
	ap = Fn25595(m, b+76, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn22875(m, ar, b - -64, l1, b+56, l2)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 23943436
	at = *(*int32)(unsafe.Add(a, uint32(b)+56))
	au = Fn25590(m, ap)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	q = at
	goto e
j:
	aB = Fn24999(m, l1, l2)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	return aB
k:
	aE = Fn25000(m, l1, l2)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	return aE
}
func Fn25660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d, e, b, f, h, i, j, u, k, l, v, n, w, c, o, x int32
	var p, y, z, A, B, C, D, E, F, G, H, I, J, g, K, L int32
	var N, O, P int32
	var q, r, s, t int64
	_, _, _ = A, F, I
	d = 0
	q = 0
	e = m.G0
	b = e + -64
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	h = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if uint32((h-48)&255) <= 9 {
		goto d
	}
	l = h - 65
	if 25 < uint32(l) {
		c = d
		goto a
	}
	v = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	n = v - 65
	if 25 < uint32(n) {
		c = d
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if w != 0 {
		c = d
		goto a
	}
	c = l*26 + n + 1001
a:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	x = *(*int32)(unsafe.Add(a, uint32(l5)))
	if o < x {
		goto c
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e + -47
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	y = Fn25464(m, e+-56, base.I32_wrap_i64(r), base.I32_wrap_i64(int64(uint64(r)>>32)), l5)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = Fn25467(m, y, 0, l5)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	D = Fn25464(m, e+-56, base.I32_wrap_i64(s), base.I32_wrap_i64(int64(uint64(s)>>32)), l5)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = Fn25467(m, D, 0, l5)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	I = Fn25464(m, e+-56, base.I32_wrap_i64(t), base.I32_wrap_i64(int64(uint64(t)>>32)), l5)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	g = Fn25460(m, e+-56, l5)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	L = *(*int32)(unsafe.Add(a, uint32(l5)))
	if L <= 0 {
		goto e
	}
f:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn25474(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
c:
	m.G0 = b - -64
	return
d:
	i = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	if uint32((i-58)&255) < 246 {
		c = d
		goto a
	}
	j = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	if uint32((j-58)&255) < 246 {
		c = d
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if u != 0 {
		c = d
		goto a
	}
	k = 10
	c = (h*k+i)*k + j - 5327
	goto a
b:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g + H
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g + C
	goto f
}
func Fn25709(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, K, L, r, s, N, O, P, e, l, Q, R, g, S, t int32
	var T, u, v, n, w, x, U, o, y, z, V, A, W, B, X, h int32
	var i, Y, c, C, Z, j, aa, D, E, ab, ac, F, G, p, ad, H int32
	var I, J, q, ae, d, f int32
	k = 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if l1 < K {
		d = k
		goto a
	}
	if uint32(l1) <= 65535 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+32))
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(l1) <= 1114111 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = X - 1
	i = l
c:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(i+h<<1))))
	c = Y
g:
	C = c & 65535
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	if uint32(C) <= uint32(Z) {
		f = 1
		goto b
	}
	j = 1
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	if C == aa|j {
		d = j
		goto a
	}
	D = c & 65535
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	if uint32(D) < uint32(E) {
		goto h
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(b)+30)))
	if uint32(ac) <= uint32(D) {
		goto i
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(b)+26)))
	if uint32(G) <= uint32(c&65535) {
		p = G
		goto d
	}
	f = base.B2i32(uint32(c&6) < 3)
b:
	return f
a:
	f = d
	goto b
e:
	L = *(*int32)(unsafe.Add(a, uint32(b)+40))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(L+int32(uint32(l1)>>8)))))
	if r == 0 {
		d = k
		goto a
	}
	if int32(1)<<(uint(int32(uint32(l1)>>5)&7)%32)&r == 0 {
		d = k
		goto a
	}
	if l1&64512 == 55296 {
		c = 1
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+32))
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(N+int32(uint32(l1)>>5)&134217726))))
	P = *(*int32)(unsafe.Add(a, uint32(s)+4))
	h = O + l1&63
	i = P
	goto c
f:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if Q <= l1 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+22)))
	if S != 0 {
		goto k
	}
	t = 2040
l:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(g+l1>>14<<1+t))))
	u = int32(*(*int16)(unsafe.Add(a, uint32(g+int32(uint32(l1)>>8)&62+T<<1))))
	v = u & 65535
	n = int32(uint32(l1) >> 4)
	w = n & 31
	if 0 <= u {
		goto m
	}
	o = 1
	y = 2
	z = g + v&32767<<(uint(o)%32) + n&24<<(uint(o)%32) + int32(uint32(w)>>(uint(y)%32))&6
	V = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	A = n & 7 << (uint(o) % 32)
	W = int32(*(*uint16)(unsafe.Add(a, uint32(z+A)+2)))
	B = V<<(uint(A+y)%32)&196608 | W
n:
	h = B + l1&15
	i = l
	goto c
j:
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = R - 2
	i = l
	goto c
k:
	t = 128
	goto l
m:
	x = 1
	U = int32(*(*uint16)(unsafe.Add(a, uint32(g+w<<(uint(x)%32)+v<<(uint(x)%32)))))
	B = U
	goto n
d:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+36))
	H = 65535
	if uint32(c&H) < uint32(p&H) {
		goto o
	}
	I = c + E - p
p:
	J = ad + I&65534
	q = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if 511 < uint32(q) {
		f = 0
		goto b
	}
	if uint32(q) < 256 {
		d = j
		goto a
	}
	if q&128 == 0 {
		d = j
		goto a
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(J-2))))
	d = base.B2i32(uint32(ae) < 256)
	goto a
h:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(b)+26)))
	p = ab
	goto d
i:
	F = c & 65535
	f = base.B2i32(uint32(F) < 64513) | base.B2i32(F == 65024)
	goto b
o:
	I = c
	goto p
}
func Fn25742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, c, aa, ab, d, ac, D, E, e, l, ad, F, g, ae, h, n int32
	var af, t, u, G, o, H, ag, v, I, J, ah, ai, w, x, K, p int32
	var aj, L, ak, al, N, i, am, O, P, y, an, ao, Q, ap, z, q int32
	var aq, A, j, ar, R, S, b, T, as, f, at, au, av, aw, ax, ay int32
	var az, r, U, V, W, s, X, aA, B, k, aB, Y, aC, Z int32
	C = l1
	c = l2
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aa == 0 {
		goto i
	}
j:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c != 0 {
		goto k
	}
l:
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(C)
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(c)
	O = 2
	P = i + O
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = P
	if uint32(c) < uint32(O) {
		Y = P
		goto e
	}
f:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aC - Z
	return Z
i:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = ac - D
	e = E >> 1
	if e < -1 {
		goto g
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if l&16 == 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	F = l & 2
	if F != 0 {
		goto m
	}
	g = ad
n:
	if e == -1 {
		goto o
	}
	if e < g {
		goto p
	}
	G = g
q:
	o = G
r:
	if o <= 1023 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	H = l | -32
t:
	ag = H & 65519
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(ag)
g:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = 1
	J = e + I
	ah = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(v)+4)))
	if ai&2 != 0 {
		goto u
	}
	w = ah << (uint(I) % 32)
v:
	if w < J {
		goto w
	}
	x = w
x:
	if x <= 256 {
		goto y
	}
	K = x
z:
	p = Fn26718(m, v, K)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	if p == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p + E
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p + (ab - D)
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(L)+12))
	al = int32(*(*uint16)(unsafe.Add(a, uint32(L)+4)))
	if al&2 != 0 {
		goto C
	}
	N = ak
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = N - e
	goto j
m:
	g = 29
	goto n
o:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if F != 0 {
		goto E
	}
	h = ae
F:
	if g <= 0 {
		u = h
		goto h
	}
	n = h
G:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if af == 0 {
		u = n
		goto h
	}
	t = n + 2
	if uint32(t) < uint32(h+g<<1) {
		n = t
		goto G
	}
	u = t
h:
	o = (u - h) >> 1
	goto r
E:
	h = d + 6
	goto F
p:
	G = e
	goto q
s:
	H = l&31 | o<<5
	goto t
u:
	w = 58
	goto v
w:
	x = J
	goto x
y:
	K = 256
	goto z
A:
	return 0
B:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	return 0
C:
	N = 29
	goto D
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Y
	goto f
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = i
	y = i - 2
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = y
	an = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if an&64512 != 56320 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) <= uint32(ao) {
		goto a
	}
	Q = i - 4
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if ap&64512 != 55296 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = Q
a:
	z = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = q
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(q) <= uint32(aq) {
		s = z
		goto b
	}
	A = q - 2
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = A
	j = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if j&64512 != 56320 {
		b = j
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(A) <= uint32(ar) {
		b = j
		goto c
	}
	R = q - 4
	S = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	if S&64512 != 55296 {
		b = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = R
	b = j + S<<10 - 56613888
c:
	if b&-1024 == 55296 {
		s = z
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(T)+6)))
	if uint32(b) < uint32(as) {
		s = z
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(T)+32))
	at = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(b) <= 65535 {
		goto I
	}
	if uint32(b) <= 1114111 {
		goto J
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)+12))
	r = az - 1
d:
	U = 1
	V = int32(*(*uint16)(unsafe.Add(a, uint32(at+r<<(uint(U)%32)))))
	if 64511 < uint32(V) {
		goto K
	}
	W = 0
L:
	s = W
b:
	if uint32(c) < uint32(s&255) {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = X + 2
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	B = X
M:
	k = B - 2
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(aB)
	if k != aA {
		B = k
		goto M
	}
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(C)
	if 1 < uint32(c) {
		goto f
	}
	Y = k + 2
	goto e
k:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if uint32(c) < uint32(am) {
		goto H
	}
	goto l
I:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(au+int32(uint32(b)>>5)&134217726))))
	r = av + b&63
	goto d
J:
	aw = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if !(aw <= b) {
		ay = Fn26383(m, f, b)
		a = m.M
		r = ay
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)+12))
	r = ax - 2
	goto d
K:
	W = int32(uint32(V) >> (uint(U) % 32))
	goto L
}
func Fn26835(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var R, aO, S, aP, aQ, aR, T, U, aS, l, aT, V, aU, W, aV, x int32
	var aW, X, b, y, z, c, A, aX, f, d, aY, aZ, Y, Z, B, aa int32
	var ab, C, ac, ad, ae, D, af, g, i, n, ag, ah, ai, E, aj, ak int32
	var F, o, al, G, p, q, H, am, an, ao, ap, e, a0, aq, ar, as int32
	var I, at, au, av, J, aw, K, ax, L, ay, az, h, j, r, aA, aB int32
	var aC, N, aD, aE, O, s, aF, P, t, u, Q, aG, aH, aI, aJ, aK int32
	var aL, v, a1, a2, aM, w, a3, aN, a4, k int32
	R = 0
	if l1 == R {
		k = l0
		goto d
	}
	if l0 == l1 {
		k = l0
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aO {
		k = l0
		goto d
	}
	if l0 == 0 {
		goto k
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if aQ == 19700503 {
		goto l
	}
	T = 1
m:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if U != 0 {
		goto n
	}
o:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if W != 0 {
		goto p
	}
q:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x == 0 {
		goto g
	}
	if x == l0+20 {
		goto g
	}
	Fn25474(m, x)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
g:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = X
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = X
	b = l0
	y = T
r:
	base.MemoryCopy(m, b, l1, int32(112))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if c == z {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(aX)
	f = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if 63 <= A {
		goto s
	}
	e = f
t:
	if (c^e)&3 != 0 {
		goto u
	}
	if c&3 == 0 {
		h = c
		j = e
		goto e
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aq)
	if aq == 0 {
		goto a
	}
	ar = 1
	as = e + ar
	I = c + ar
	if I&3 == 0 {
		goto v
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(at)
	if at == 0 {
		goto a
	}
	au = 2
	av = e + au
	J = c + au
	if J&3 == 0 {
		goto w
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(aw)
	if aw == 0 {
		goto a
	}
	K = 3
	ax = e + K
	L = c + K
	if L&K == 0 {
		goto x
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(ay)
	if ay == 0 {
		goto a
	}
	az = 4
	h = c + az
	j = e + az
e:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	aA = -2139062144
	if (16843008-r|r)&aA != aA {
		P = h
		t = r
		u = j
		goto h
	}
	aB = h
	aC = r
	N = j
y:
	*(*int32)(unsafe.Add(a, uint32(N))) = aC
	aD = 4
	aE = N + aD
	O = aB + aD
	s = *(*int32)(unsafe.Add(a, uint32(O)))
	aF = -2139062144
	if (16843008-s|s)&aF == aF {
		aB = O
		aC = s
		N = aE
		goto y
	}
	P = O
	t = s
	u = aE
h:
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(t)
	if t&255 == 0 {
		goto a
	}
	Q = P + 1
	aG = u
z:
	aH = 1
	aI = aG + aH
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(aJ)
	if aJ != 0 {
		Q = Q + aH
		aG = aI
		goto z
	}
a:
	if y != 0 {
		goto A
	}
	aK = 19641227
B:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aK
	if y != 0 {
		goto C
	}
	aL = 19700503
D:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aL
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if v == 0 {
		k = b
		goto d
	}
	Fn26561(m, 25711268)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(v)+64))
	*(*int32)(unsafe.Add(a, uint32(v)+64)) = a2 + 1
	aM = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if aM != 0 {
		goto E
	}
i:
	a4 = *(*int32)(unsafe.Add(a, _consts[128]))
	Fn27846(m, a4)
	a = m.M
	k = b
d:
	return k
k:
	S = Fn25472(m, 112)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	if S != 0 {
		b = S
		y = R
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	return 0
b:
	return 0
l:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	T = base.B2i32(aR != 19641227)
	goto m
n:
	Fn26561(m, 25711268)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	l = U
F:
	aT = *(*int32)(unsafe.Add(a, uint32(l)+64))
	*(*int32)(unsafe.Add(a, uint32(l)+64)) = aT - 1
	V = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if V != 0 {
		l = V
		goto F
	}
	aU = *(*int32)(unsafe.Add(a, _consts[128]))
	Fn27846(m, aU)
	a = m.M
	goto o
p:
	Fn25474(m, W)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	goto q
s:
	d = Fn25472(m, A+1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if d == 0 {
		goto G
	}
	if (f^d)&3 != 0 {
		goto H
	}
	if f&3 == 0 {
		g = f
		i = d
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(Y)
	if Y == 0 {
		goto c
	}
	Z = d + 1
	B = b + 21
	if B&3 == 0 {
		goto I
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(aa)
	if aa == 0 {
		goto c
	}
	ab = d + 2
	C = b + 22
	if C&3 == 0 {
		goto J
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(ac)
	if ac == 0 {
		goto c
	}
	ad = 3
	ae = d + ad
	D = b + 23
	if D&ad == 0 {
		goto K
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(af)
	if af == 0 {
		goto c
	}
	g = b + 24
	i = d + 4
f:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = -2139062144
	if (16843008-n|n)&ag != ag {
		G = g
		p = n
		q = i
		goto j
	}
	ah = g
	ai = n
	E = i
L:
	*(*int32)(unsafe.Add(a, uint32(E))) = ai
	aj = 4
	ak = E + aj
	F = ah + aj
	o = *(*int32)(unsafe.Add(a, uint32(F)))
	al = -2139062144
	if (16843008-o|o)&al == al {
		ah = F
		ai = o
		E = ak
		goto L
	}
	G = F
	p = o
	q = ak
j:
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(p)
	if p&255 == 0 {
		goto c
	}
	H = G + 1
	am = q
M:
	an = 1
	ao = am + an
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(ap)
	if ap != 0 {
		H = H + an
		am = ao
		goto M
	}
c:
	e = d
	goto t
G:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto a
H:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	G = f
	p = aZ
	q = d
	goto j
I:
	g = B
	i = Z
	goto f
J:
	g = C
	i = ab
	goto f
K:
	g = D
	i = ae
	goto f
u:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	P = c
	t = a0
	u = e
	goto h
v:
	h = I
	j = as
	goto e
w:
	h = J
	j = av
	goto e
x:
	h = L
	j = ax
	goto e
A:
	aK = 0
	goto B
C:
	aL = 0
	goto D
E:
	w = aM
N:
	a3 = *(*int32)(unsafe.Add(a, uint32(w)+64))
	*(*int32)(unsafe.Add(a, uint32(w)+64)) = a3 + 1
	aN = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if aN != 0 {
		w = aN
		goto N
	}
	goto i
	goto i
}
func Fn27149(m *base.Module, l0 int32) int32 {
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
	b = Fn28044(m, 160)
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
		Q = 9303208
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+724))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+736))
	d = aW + aX
	F = Fn28022(m, d)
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
	s = Fn28044(m, 2048)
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
		Q = 9303208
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
	Fn27228(m, l0, 8839611, 0)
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
	p = 25523552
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
	r = Fn28044(m, U)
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
	Z = Fn28018(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+X))) = Z
	if Z == B {
		goto C
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	aR = Fn28022(m, aQ)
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
	Fn28045(m, r)
	a = m.M
	E = 0
	goto D
F:
	C = h - 16
	aa = z + 1
H:
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	Fn28045(m, aP)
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
	Fn27143(m, b)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto A
	}
	p = 25523552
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
	i = Fn28044(m, ai)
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
func Fn27243(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, F, G, e, H, I, d, J, c, K, q, r, j, L, N, O int32
	var s, t, u, P, Q, v, k, R, S, T, w, x, y, U, V, z int32
	var W, X, Y, o, b, Z, aa, h, A, l, ab, ac, ad, ae, B, af int32
	var ag, i, ah, ai, aj, ak, al, p, am, an, C, D, ao, ap, E, f int32
	var g, aq, ar int32
	n = 0
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+707)))
	if F == 1 {
		goto i
	}
	aq = Fn27244(m, l0, l1, l2)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	return aq
i:
	G = m.G0
	e = G - 304
	m.G0 = e
j:
	*(*int32)(unsafe.Add(a, _consts[18])) = 0
	Fn15013(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+712))
	d = Fn13559(m, I, l1, l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+712))
	if c != 0 {
		goto k
	}
	b = base.B2i32(d <= 0)
b:
	if d < 0 {
		goto f
	}
	if b != 0 {
		goto f
	}
	f = d
	g = n
c:
	*(*int32)(unsafe.Add(a, _consts[18])) = g
	m.G0 = e + 304
	return f
l:
	switch b {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		f = 0
		g = n
		goto c
	default:
	case 5:
		goto o
	case 6:
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	Fn27228(m, l0, 8962675, e)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
q:
	E = -1
r:
	f = E
	g = 15
	goto c
a:
	return 0
k:
	if 0 < d {
		o = 0
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if K != 0 {
		goto s
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+124))
	switch q - 1 {
	case 0:
		o = q
		goto d
	case 1:
		goto e
	default:
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if r == 3 {
		goto t
	}
	v = r
u:
	if v == 2 {
		goto v
	}
w:
	V = *(*int32)(unsafe.Add(a, uint32(c)+52))
	z = V - 4
	if uint32(z) < 5 {
		goto x
	}
g:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if W&2 == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+304))
	if X != 0 {
		goto e
	}
	b = 6
	goto b
d:
	b = o
	goto b
s:
	b = 1
	goto b
x:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[129]))))
	o = Y
	goto d
e:
	b = 5
	goto b
t:
	j = *(*int32)(unsafe.Add(a, uint32(c)+40))
	L = Fn14302(m, j, 1)
	a = m.M
	if L != 0 {
		goto y
	}
	N = Fn14302(m, j, 2)
	a = m.M
	if N != 0 {
		goto z
	}
	O = Fn14302(m, j, 4)
	a = m.M
	if O != 0 {
		goto A
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if P != 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+52))
	v = Q
	goto u
y:
	b = 2
	goto b
z:
	b = 3
	goto b
A:
	s = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if s == 3 {
		goto B
	}
	t = 5
C:
	if s == 2 {
		goto D
	}
	u = t
E:
	b = u
	goto b
B:
	t = 8
	goto C
D:
	u = 7
	goto E
v:
	k = *(*int32)(unsafe.Add(a, uint32(c)+44))
	R = Fn14302(m, k, 2)
	a = m.M
	if R != 0 {
		goto F
	}
	S = Fn14302(m, k, 1)
	a = m.M
	if S != 0 {
		goto G
	}
	T = Fn14302(m, k, 4)
	a = m.M
	if T != 0 {
		goto H
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U != 0 {
		goto g
	}
	goto w
F:
	b = 3
	goto b
G:
	b = 2
	goto b
H:
	w = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if w == 3 {
		goto I
	}
	x = 5
J:
	if w == 2 {
		goto K
	}
	y = x
L:
	b = y
	goto b
I:
	x = 8
	goto J
K:
	y = 7
	goto L
f:
	Z = Fn15016(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if b == 3 {
		goto j
	}
	goto l
p:
	Fn27228(m, l0, 8403684, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto q
n:
	p = Fn27265(m, Z)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = p
	Fn27228(m, l0, 8571942, e+32)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	C = -1
	D = 15
	if p == 25523776 {
		f = C
		g = D
		goto c
	}
	Fn28045(m, p)
	a = m.M
	f = C
	g = D
	goto c
o:
	if 0 <= d {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, _consts[18]))
	if i == 0 {
		goto h
	}
	if base.B2i32(i != 64)&base.B2i32(i != 15) == 0 {
		goto M
	}
	ai = Fn27384(m, i, e+48, 256)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ai
	Fn27228(m, l0, 8571956, e+16)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	f = d
	g = i
	goto c
m:
	if 0 <= d {
		goto N
	}
	h = l0 + 724
	A = 9317195
	l = Fn28022(m, A)
	a = m.M
	ab = Fn27257(m, h, l)
	a = m.M
	if ab != 0 {
		goto O
	}
P:
	f = d
	g = 15
	goto c
N:
	f = d
	g = n
	goto c
O:
	if l != 0 {
		goto Q
	}
R:
	ae = *(*int32)(unsafe.Add(a, uint32(h)+4))
	B = ae + l
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = B
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(af+B))) = uint8(ag)
	goto P
Q:
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+4))
	base.MemoryCopy(m, ac+ad, A, l)
	goto R
h:
	Fn27228(m, l0, 8907344, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	E = -1
	goto r
M:
	Fn27228(m, l0, 9217363, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	f = d
	g = i
	goto c
}
func Fn27557(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	a := m.M
	var b3, b, c, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, r int32
	var ac, ad, s, ae, af, a2, t, a3, a4, a5, a6, u, a7, a8, a9, ba int32
	var d, v, e, ag, f, bb, w, ah, bc, g, ai, x, y, z, aj, A int32
	var ak, bd, al, be, am, B, C, an, bf, bg, ao, D, E, ap, bh, aq int32
	var F, G, ar, bi, bj, b4, bk, b5, l, bl, b6, bm, b7, bn, b8, bo int32
	var b9, bp, ca, bq, cb, cc, br, as, at, bs, bt, bu, bv, bw, bx, by int32
	var bz, bA, bB, bC, bD, H, au, av, I, aw, ax, bE, J, bF, bG, bH int32
	var bI, K, bJ, bK, bL, bM, h, L, i, ay, j, bN, N, az, bO, k int32
	var aA, O, P, Q, aB, R, aC, bP, aD, bQ, aE, S, T, aF, bR, bS int32
	var aG, U, V, aH, bT, aI, W, X, aJ, bU, bV, bW, bX, Y, cd, aK int32
	var aL, aM, bY, aN, ce, aO, bZ, cf, p, n, cg, Z, ch, ci, cj, b0 int32
	var ck, q, o, cl, aa, cm, cn, co, b1 int32
	var cp, cq, cr, cs, ct, b2, ab, aP int64
	b3 = m.G0
	b = b3 - 112
	m.G0 = b
	if l1 != 0 {
		goto b
	}
c:
	m.G0 = b + 112
	return 0
b:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	cp = *(*int64)(unsafe.Add(a, uint32(l3)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l3)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ct
	if 64 <= uint64(l1) {
		goto d
	}
	as = l0
	aP = l1
e:
	at = 0
	bs = *(*int32)(unsafe.Add(a, uint32(b)))
	bt = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bu = *(*int32)(unsafe.Add(a, uint32(b+8)))
	bv = *(*int32)(unsafe.Add(a, uint32(b+12)))
	bw = *(*int32)(unsafe.Add(a, uint32(b+96)))
	bx = *(*int32)(unsafe.Add(a, uint32(b+100)))
	by = *(*int32)(unsafe.Add(a, uint32(b+104)))
	bz = *(*int32)(unsafe.Add(a, uint32(b+108)))
	bA = *(*int32)(unsafe.Add(a, uint32(b+16)))
	bB = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bC = *(*int32)(unsafe.Add(a, uint32(b+24)))
	bD = *(*int32)(unsafe.Add(a, uint32(b+20)))
	H = 2036477234
	au = bD
	av = bA
	I = 1634760805
	aw = bs
	ax = bw
	bE = bx
	J = 1797285236
	bF = bt
	bG = bu
	bH = bv
	bI = by
	K = 857760878
	bJ = bC
	bK = bz
	bL = bB
	bM = at
f:
	h = 7
	L = base.I32_rotl(au+I, h) ^ bH
	i = 9
	ay = base.I32_rotl(L+I, i) ^ bI
	j = 13
	bN = base.I32_rotl(ay+L, j) ^ au
	N = bG ^ base.I32_rotl(av+J, h)
	az = base.I32_rotl(N+J, i) ^ bE
	bO = base.I32_rotl(az+N, j) ^ av
	k = 18
	aA = base.I32_rotl(bO+az, k) ^ J
	O = base.I32_rotl(H+ax, h) ^ bL
	P = bN ^ base.I32_rotl(aA+O, h)
	Q = base.I32_rotl(aw+K, h) ^ bK
	aB = base.I32_rotl(Q+K, i) ^ bJ
	R = base.I32_rotl(P+aA, i) ^ aB
	aC = base.I32_rotl(R+P, j) ^ O
	bP = base.I32_rotl(aC+R, k) ^ aA
	aD = base.I32_rotl(H+O, i) ^ bF
	bQ = base.I32_rotl(O+aD, j) ^ ax
	aE = base.I32_rotl(bQ+aD, k) ^ H
	S = base.I32_rotl(aE+Q, h) ^ bO
	T = base.I32_rotl(S+aE, i) ^ ay
	aF = base.I32_rotl(T+S, j) ^ Q
	bR = base.I32_rotl(aF+T, k) ^ aE
	bS = base.I32_rotl(Q+aB, j) ^ aw
	aG = base.I32_rotl(aB+bS, k) ^ K
	U = base.I32_rotl(aG+L, h) ^ bQ
	V = az ^ base.I32_rotl(U+aG, i)
	aH = base.I32_rotl(V+U, j) ^ L
	bT = base.I32_rotl(aH+V, k) ^ aG
	aI = base.I32_rotl(ay+bN, k) ^ I
	W = base.I32_rotl(aI+N, h) ^ bS
	X = base.I32_rotl(W+aI, i) ^ aD
	aJ = base.I32_rotl(X+W, j) ^ N
	bU = base.I32_rotl(aJ+X, k) ^ aI
	bV = bM + 2
	if uint32(bV) < 20 {
		H = bR
		au = P
		av = S
		I = bU
		aw = W
		ax = U
		bE = V
		J = bP
		bF = X
		bG = aJ
		bH = aH
		bI = T
		K = bT
		bJ = R
		bK = aF
		bL = aC
		bM = bV
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+92))) = bP + 1797285236
	*(*int32)(unsafe.Add(a, uint32(b+88))) = aC + bB
	*(*int32)(unsafe.Add(a, uint32(b+84))) = R + bC
	*(*int32)(unsafe.Add(a, uint32(b+80))) = P + bD
	*(*int32)(unsafe.Add(a, uint32(b+76))) = S + bA
	*(*int32)(unsafe.Add(a, uint32(b+72))) = bR + 2036477234
	*(*int32)(unsafe.Add(a, uint32(b+68))) = aF + bz
	*(*int32)(unsafe.Add(a, uint32(b+64))) = T + by
	*(*int32)(unsafe.Add(a, uint32(b+60))) = V + bx
	*(*int32)(unsafe.Add(a, uint32(b+56))) = U + bw
	*(*int32)(unsafe.Add(a, uint32(b+52))) = bT + 857760878
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aH + bv
	*(*int32)(unsafe.Add(a, uint32(b+44))) = aJ + bu
	*(*int32)(unsafe.Add(a, uint32(b+40))) = X + bt
	*(*int32)(unsafe.Add(a, uint32(b+36))) = W + bs
	*(*int32)(unsafe.Add(a, uint32(b+32))) = bU + 1634760805
	bW = base.I32_wrap_i64(aP)
	bX = bW & 3
	if 4 <= uint64(aP) {
		goto g
	}
	aL = at
h:
	aM = as + aL
	bY = bX
	aN = b + 32 + aL
i:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(ce)
	aO = 1
	bZ = bY - aO
	if bZ != 0 {
		aM = aM + aO
		bY = bZ
		aN = aN + aO
		goto i
	}
a:
	cf = m.G0
	p = cf - 16
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b + 32
	n = 0
j:
	cg = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(cg+n))) = uint8(Z)
	ch = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*uint8)(unsafe.Add(a, uint32(ch+n+1))) = uint8(Z)
	ci = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*uint8)(unsafe.Add(a, uint32(ci+n+2))) = uint8(Z)
	cj = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*uint8)(unsafe.Add(a, uint32(cj+n+3))) = uint8(Z)
	b0 = n + 4
	if 64 != b0 {
		n = b0
		goto j
	}
	ck = m.G0
	q = ck - 16
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = b
	o = 0
k:
	cl = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(cl+o))) = uint8(aa)
	cm = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*uint8)(unsafe.Add(a, uint32(cm+o+1))) = uint8(aa)
	cn = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*uint8)(unsafe.Add(a, uint32(cn+o+2))) = uint8(aa)
	co = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*uint8)(unsafe.Add(a, uint32(co+o+3))) = uint8(aa)
	b1 = o + 4
	if 32 != b1 {
		o = b1
		goto k
	}
	goto c
d:
	c = l0
	b2 = l1
l:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	aR = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aS = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aT = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aU = *(*int32)(unsafe.Add(a, uint32(b+96)))
	aV = *(*int32)(unsafe.Add(a, uint32(b+100)))
	aW = *(*int32)(unsafe.Add(a, uint32(b+104)))
	aX = *(*int32)(unsafe.Add(a, uint32(b+108)))
	aY = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aZ = *(*int32)(unsafe.Add(a, uint32(b+28)))
	a0 = *(*int32)(unsafe.Add(a, uint32(b+24)))
	a1 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	r = 2036477234
	ac = a1
	ad = aY
	s = 1634760805
	ae = aQ
	af = aU
	a2 = aV
	t = 1797285236
	a3 = aR
	a4 = aS
	a5 = aT
	a6 = aW
	u = 857760878
	a7 = a0
	a8 = aX
	a9 = aZ
	ba = 0
m:
	d = 7
	v = base.I32_rotl(ac+s, d) ^ a5
	e = 9
	ag = base.I32_rotl(v+s, e) ^ a6
	f = 13
	bb = base.I32_rotl(ag+v, f) ^ ac
	w = a4 ^ base.I32_rotl(ad+t, d)
	ah = base.I32_rotl(w+t, e) ^ a2
	bc = base.I32_rotl(ah+w, f) ^ ad
	g = 18
	ai = base.I32_rotl(bc+ah, g) ^ t
	x = base.I32_rotl(r+af, d) ^ a9
	y = bb ^ base.I32_rotl(ai+x, d)
	z = base.I32_rotl(ae+u, d) ^ a8
	aj = base.I32_rotl(z+u, e) ^ a7
	A = base.I32_rotl(y+ai, e) ^ aj
	ak = base.I32_rotl(A+y, f) ^ x
	bd = base.I32_rotl(ak+A, g) ^ ai
	al = base.I32_rotl(r+x, e) ^ a3
	be = base.I32_rotl(x+al, f) ^ af
	am = base.I32_rotl(be+al, g) ^ r
	B = base.I32_rotl(am+z, d) ^ bc
	C = base.I32_rotl(B+am, e) ^ ag
	an = base.I32_rotl(C+B, f) ^ z
	bf = base.I32_rotl(an+C, g) ^ am
	bg = base.I32_rotl(z+aj, f) ^ ae
	ao = base.I32_rotl(aj+bg, g) ^ u
	D = base.I32_rotl(ao+v, d) ^ be
	E = ah ^ base.I32_rotl(D+ao, e)
	ap = base.I32_rotl(E+D, f) ^ v
	bh = base.I32_rotl(ap+E, g) ^ ao
	aq = base.I32_rotl(ag+bb, g) ^ s
	F = base.I32_rotl(aq+w, d) ^ bg
	G = base.I32_rotl(F+aq, e) ^ al
	ar = base.I32_rotl(G+F, f) ^ w
	bi = base.I32_rotl(ar+G, g) ^ aq
	bj = ba + 2
	if uint32(bj) < 20 {
		r = bf
		ac = y
		ad = B
		s = bi
		ae = F
		af = D
		a2 = E
		t = bd
		a3 = G
		a4 = ar
		a5 = ap
		a6 = C
		u = bh
		a7 = A
		a8 = an
		a9 = ak
		ba = bj
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c+60))) = bd + 1797285236
	*(*int32)(unsafe.Add(a, uint32(c+56))) = ak + aZ
	*(*int32)(unsafe.Add(a, uint32(c+52))) = A + a0
	*(*int32)(unsafe.Add(a, uint32(c+48))) = y + a1
	*(*int32)(unsafe.Add(a, uint32(c+44))) = B + aY
	*(*int32)(unsafe.Add(a, uint32(c+40))) = bf + 2036477234
	*(*int32)(unsafe.Add(a, uint32(c+36))) = an + aX
	*(*int32)(unsafe.Add(a, uint32(c+32))) = C + aW
	*(*int32)(unsafe.Add(a, uint32(c+28))) = E + aV
	*(*int32)(unsafe.Add(a, uint32(c+24))) = D + aU
	*(*int32)(unsafe.Add(a, uint32(c+20))) = bh + 857760878
	*(*int32)(unsafe.Add(a, uint32(c+16))) = ap + aT
	*(*int32)(unsafe.Add(a, uint32(c+12))) = ar + aS
	*(*int32)(unsafe.Add(a, uint32(c+8))) = G + aR
	*(*int32)(unsafe.Add(a, uint32(c+4))) = F + aQ
	*(*int32)(unsafe.Add(a, uint32(c))) = bi + 1634760805
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	bk = b4 + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(bk)
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+105)))
	l = 8
	bl = b5 + int32(uint32(bk)>>(uint(l)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+105)) = uint8(bl)
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+106)))
	bm = b6 + int32(uint32(bl)>>(uint(l)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+106)) = uint8(bm)
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+107)))
	bn = b7 + int32(uint32(bm)>>(uint(l)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+107)) = uint8(bn)
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+108)))
	bo = b8 + int32(uint32(bn)>>(uint(l)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+108)) = uint8(bo)
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+109)))
	bp = b9 + int32(uint32(bo)>>(uint(l)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+109)) = uint8(bp)
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b)+110)))
	bq = ca + int32(uint32(bp)>>(uint(l)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+110)) = uint8(bq)
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+111)))
	cc = cb + int32(uint32(bq)>>(uint(l)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+111)) = uint8(cc)
	br = c - -64
	ab = b2 + -64
	if 63 < uint64(ab) {
		c = br
		b2 = ab
		goto l
	}
	if ab == 0 {
		goto a
	}
	as = br
	aP = ab
	goto e
g:
	Y = at
n:
	cd = *(*int32)(unsafe.Add(a, uint32(b+32+Y)))
	*(*int32)(unsafe.Add(a, uint32(as+Y))) = cd
	aK = Y + 4
	if bW&60 != aK {
		Y = aK
		goto n
	}
	if bX == 0 {
		goto a
	}
	aL = aK
	goto h
}
func Fn27727(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int64, l5 int32, l6 int32, l7 int32, l8 int64, l9 int32, l10 int32) int32 {
	a := m.M
	var y, e, l, n, c, o, p, b, g, z, A, q, r, s, B, t int32
	var j, u, C, D, E, F, G, h, H, I, f int32
	var v, i, J, K, L, N, k, w, x, d, O, P, Q, R, S int64
	y = m.G0
	e = y - 32
	m.G0 = e
	if l0 == 0 {
		goto b
	}
	if l2 < -1 {
		goto b
	}
	if l7 != 0 {
		goto c
	}
	if l8 == 0 {
		goto c
	}
b:
	l = 0
	if l10 != 0 {
		goto e
	}
f:
	f = l
a:
	m.G0 = e + 32
	return f
c:
	if l2 < 0 {
		goto d
	}
	if uint64(l2) <= uint64(l1^-1) {
		goto d
	}
	n = 0
	if l10 != 0 {
		goto g
	}
h:
	f = n
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l10)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l10))) = 18
	goto f
d:
	c = Fn28044(m, 176)
	a = m.M
	if c == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = l1
	if l2 == -1 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l1 + l2
	p = 1
k:
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(p)
	b = c + 40
	v = -1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = l4
	g = c + 112
	if l5 != 0 {
		goto l
	}
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
m:
	if l6 != 0 {
		goto n
	}
	q = 0
o:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l8
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l7
	*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(q)
	r = c + 144
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(r))) = 0
	N = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	s = 16
	*(*int32)(unsafe.Add(a, uint32(e+s))) = -1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 21474836487
	*(*int64)(unsafe.Add(a, uint32(e))) = 60129542165
	B = m.G0
	t = B - s
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = e
	j = e
	k = int64(1) << (uint(base.I64_extend_i32_u(int32(19))) % 64)
p:
	u = j + 4
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = u
	w = int64(*(*int32)(unsafe.Add(a, uint32(j))))
	if 0 <= w {
		j = u
		k = k | int64(1)<<(uint(w)%64)
		goto p
	}
	x = k | N&16639
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = x
	C = int32(uint32(base.I32_wrap_i64(x))>>6) & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+168)) = uint8(C)
	if l3 == 0 {
		goto q
	}
	d = *(*int64)(unsafe.Add(a, uint32(l3)))
	if d&2 != 0 {
		goto r
	}
s:
	if d&4 != 0 {
		goto t
	}
u:
	if d&8 != 0 {
		goto v
	}
w:
	if d&16 != 0 {
		goto x
	}
y:
	if d&32 != 0 {
		goto z
	}
A:
	if d&64 != 0 {
		goto B
	}
C:
	if d&128 != 0 {
		goto D
	}
E:
	if d&256 != 0 {
		goto F
	}
G:
	S = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = S | d
q:
	h = Fn27708(m, l0, 18439, c, l10)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto H
	}
	if l9 != 0 {
		f = h
		goto a
	}
	if h == 0 {
		f = h
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = I + 1
	f = h
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l10)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l10))) = 18
	goto h
i:
	o = 0
	if l10 != 0 {
		goto I
	}
J:
	f = o
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(l10)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l10))) = 14
	goto J
j:
	p = 0
	goto k
l:
	J = *(*int64)(unsafe.Add(a, uint32(l5)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(g))) = L
	goto m
n:
	A = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = A
	q = 1
	goto o
r:
	O = *(*int64)(unsafe.Add(a, uint32(l3)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	goto s
t:
	P = *(*int64)(unsafe.Add(a, uint32(l3)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	goto u
v:
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	goto w
x:
	R = *(*int64)(unsafe.Add(a, uint32(l3)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	goto y
z:
	D = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D
	goto A
B:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+52)))
	*(*uint16)(unsafe.Add(a, uint32(b)+52)) = uint16(E)
	goto C
D:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+54)))
	*(*uint16)(unsafe.Add(a, uint32(b)+54)) = uint16(F)
	goto E
F:
	G = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	goto G
H:
	return 0
}
func Fn27817(m *base.Module) {
	a := m.M
	var x, c, y, z, f, A, n, B, C, o, g, D, E, F, d, G int32
	var p, q, h, r, s, i, e, H, t, b, I, u, J, k, j, K int32
	var v, l int32
	var w int64
	x = m.G0
	c = x - 16
	m.G0 = c
	y = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	if y&1 != 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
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
	Fn27787(m, 70)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn27787(m, 71)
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
	*(*uint8)(unsafe.Add(a, _consts[130])) = uint8(B)
	goto a
j:
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = Fn28044(m, o+1)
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
	d = *(*int32)(unsafe.Add(a, _consts[131]))
	G = *(*int32)(unsafe.Add(a, _consts[132]))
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
	J = Fn28022(m, b)
	a = m.M
	k = J + 1
	j = Fn28044(m, k)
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
	*(*int32)(unsafe.Add(a, _consts[131])) = d + 1
	K = *(*int32)(unsafe.Add(a, _consts[133]))
	v = K + d<<3
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(v))) = j
	l = 0
g:
	Fn28045(m, g)
	a = m.M
	if l != 0 {
		goto d
	}
	goto k
m:
	p = *(*int32)(unsafe.Add(a, _consts[133]))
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
	e = Fn28044(m, i)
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
	*(*int32)(unsafe.Add(a, _consts[132])) = h
	*(*int32)(unsafe.Add(a, _consts[133])) = e
	Fn28045(m, p)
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
func Fn27956(m *base.Module) {
	a := m.M
	var aL, aM, R, f, aN, aO, aP, aQ, E, b, F, S, w, T, U, o int32
	var V, G, W, j, aR, p, X, aS, aT, aU, aV, Y, aW, aX, aY, x int32
	var Z, aZ, a0, aa, a1, a2, a3, ab, ac, a4, a5, ad, g, a6, a7, a8 int32
	var a9, H, c, I, ae, y, af, ag, q, ah, J, ai, k, ba, r, aj int32
	var bb, bc, bd, be, ak, bf, bg, bh, z, al, bi, bj, am, bk, bl, bm int32
	var an, ao, bn, bo, h, bp, bq, br, bs, K, d, L, ap, A, aq, ar int32
	var s, as, N, at, l, bt, t, au, bu, bv, bw, bx, av, by, bz, bA int32
	var B, aw, bB, bC, ax, bD, bE, bF, ay, az, bG, bH, i, bI, bJ, bK int32
	var bL, O, e, P, aA, C, aB, aC, u, aD, Q, aE, n, bM, v, aF int32
	var bN, bO, bP, bQ, aG, bR, bS, bT, D, aH, bU, bV, aI, bW, bX, bY int32
	var aJ, aK, bZ, b0, b1 int32
	var b2, b3, b4, b5 int64
	_, _, _, _, _, _, _, _, _, _, _, _ = aX, a2, bg, bl, bz, bE, bS, bX, b2, b3, b4, b5
	aL = m.G0
	m.G0 = aL - 32
	aM = m.G0
	if aM < 0 {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, _consts[134]))
	if R != 0 {
		goto o
	}
p:
	g = *(*int32)(unsafe.Add(a, _consts[135]))
	if g == 0 {
		goto j
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+68))
	if 0 <= a6 {
		goto q
	}
r:
	bi = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if bi != bj {
		goto s
	}
t:
	an = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if an == ao {
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(g)+36))
	b3 = m.T0[bn].(func(*base.Module, int32, int64, int32) int64)(m, g, base.I64_extend_i32_s(an-ao), 1)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
j:
	h = *(*int32)(unsafe.Add(a, _consts[136]))
	if h == 0 {
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(h)+68))
	if 0 <= bp {
		goto u
	}
v:
	bB = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if bB != bC {
		goto w
	}
x:
	ay = *(*int32)(unsafe.Add(a, uint32(h)+4))
	az = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ay == az {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(h)+36))
	b4 = m.T0[bG].(func(*base.Module, int32, int64, int32) int64)(m, h, base.I64_extend_i32_s(ay-az), 1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
k:
	i = *(*int32)(unsafe.Add(a, _consts[137]))
	if i == 0 {
		goto l
	}
	bI = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if 0 <= bI {
		goto y
	}
z:
	bU = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if bU != bV {
		goto A
	}
m:
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if aJ == aK {
		goto l
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+36))
	b5 = m.T0[bZ].(func(*base.Module, int32, int64, int32) int64)(m, i, base.I64_extend_i32_s(aJ-aK), 1)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
l:
	b1 = m.G0
	m.G0 = b1 + 32
	return
n:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	f = R
B:
	aN = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if 0 <= aN {
		goto C
	}
D:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if aZ != a0 {
		goto E
	}
F:
	ab = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ab != ac {
		goto G
	}
H:
	ad = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if ad != 0 {
		f = ad
		goto B
	}
	goto p
C:
	aO = *(*int32)(unsafe.Add(a, uint32(f)+68))
	aP = 25711912
	aQ = *(*int32)(unsafe.Add(a, _consts[138]))
	if aQ != aP {
		goto I
	}
J:
	E = *(*int32)(unsafe.Add(a, _consts[139]))
	if aO&-1073741825 == E {
		goto f
	}
	b = f + 68
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if F != 0 {
		goto K
	}
	S = E
L:
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	if F == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	T = E | 1073741824
	if w != 0 {
		goto M
	}
	U = T
N:
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	if w == 0 {
		goto f
	}
	o = w
O:
	if o&1073741824 == 0 {
		goto P
	}
	j = o
Q:
	aR = m.G0
	p = aR - 16
	m.G0 = p
	X = -100
R:
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	if aS != j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(b)))
	if aT != j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	if aU != j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(b)))
	if aV != j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	Y = X + 4
	if Y != 0 {
		X = Y
		goto R
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)))
	if aW != j {
		goto b
	}
S:
	aX = Fn28033(m, b, j, 0)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(b)))
	if aY == j {
		goto S
	}
b:
	m.G0 = p + 16
T:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if x != 0 {
		goto U
	}
	Z = T
V:
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	if x != 0 {
		o = x
		goto O
	}
f:
	goto D
I:
	Fn27835(m)
	a = m.M
	goto J
K:
	S = F
	goto L
M:
	U = w
	goto N
P:
	V = o | 1073741824
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if o == G {
		goto W
	}
	W = G
X:
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if o != G {
		goto T
	}
	j = V
	goto Q
W:
	W = V
	goto X
U:
	Z = x
	goto V
E:
	aa = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	a2 = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, f, aa, aa)
	a = m.M
	a3 = m.ExcPending
	if a3 == 0 {
		goto F
	}
a:
	return
G:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	b2 = m.T0[a4].(func(*base.Module, int32, int64, int32) int64)(m, f, base.I64_extend_i32_s(ab-ac), 1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto H
q:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+68))
	a8 = 25711912
	a9 = *(*int32)(unsafe.Add(a, _consts[138]))
	if a9 != a8 {
		goto Y
	}
Z:
	H = *(*int32)(unsafe.Add(a, _consts[139]))
	if a7&-1073741825 == H {
		goto g
	}
	c = g + 68
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if I != 0 {
		goto aa
	}
	ae = H
ab:
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if I == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	af = H | 1073741824
	if y != 0 {
		goto ac
	}
	ag = af
ad:
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if y == 0 {
		goto g
	}
	q = y
ae:
	if q&1073741824 == 0 {
		goto af
	}
	k = q
ag:
	ba = m.G0
	r = ba - 16
	m.G0 = r
	aj = -100
ah:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if bb != k {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 0
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if bc != k {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if bd != k {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 0
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if be != k {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 0
	ak = aj + 4
	if ak != 0 {
		aj = ak
		goto ah
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if bf != k {
		goto c
	}
ai:
	bg = Fn28033(m, c, k, 0)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if bh == k {
		goto ai
	}
c:
	m.G0 = r + 16
aj:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if z != 0 {
		goto ak
	}
	al = af
al:
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if z != 0 {
		q = z
		goto ae
	}
g:
	goto r
Y:
	Fn27835(m)
	a = m.M
	goto Z
aa:
	ae = I
	goto ab
ac:
	ag = y
	goto ad
af:
	ah = q | 1073741824
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if q == J {
		goto am
	}
	ai = J
an:
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if q != J {
		goto aj
	}
	k = ah
	goto ag
am:
	ai = ah
	goto an
ak:
	al = z
	goto al
s:
	am = 0
	bk = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bl = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, g, am, am)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto t
u:
	bq = *(*int32)(unsafe.Add(a, uint32(h)+68))
	br = 25711912
	bs = *(*int32)(unsafe.Add(a, _consts[138]))
	if bs != br {
		goto ao
	}
ap:
	K = *(*int32)(unsafe.Add(a, _consts[139]))
	if bq&-1073741825 == K {
		goto h
	}
	d = h + 68
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if L != 0 {
		goto aq
	}
	ap = K
ar:
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if L == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = K | 1073741824
	if A != 0 {
		goto as
	}
	ar = aq
at:
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if A == 0 {
		goto h
	}
	s = A
au:
	if s&1073741824 == 0 {
		goto av
	}
	l = s
aw:
	bt = m.G0
	t = bt - 16
	m.G0 = t
	au = -100
ax:
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	if bu != l {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 0
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	if bv != l {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 0
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	if bw != l {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 0
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	if bx != l {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 0
	av = au + 4
	if av != 0 {
		au = av
		goto ax
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	if by != l {
		goto d
	}
ay:
	bz = Fn28033(m, d, l, 0)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	if bA == l {
		goto ay
	}
d:
	m.G0 = t + 16
az:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if B != 0 {
		goto aA
	}
	aw = aq
aB:
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if B != 0 {
		s = B
		goto au
	}
h:
	goto v
ao:
	Fn27835(m)
	a = m.M
	goto ap
aq:
	ap = L
	goto ar
as:
	ar = A
	goto at
av:
	as = s | 1073741824
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if s == N {
		goto aC
	}
	at = N
aD:
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if s != N {
		goto az
	}
	l = as
	goto aw
aC:
	at = as
	goto aD
aA:
	aw = B
	goto aB
w:
	ax = 0
	bD = *(*int32)(unsafe.Add(a, uint32(h)+32))
	bE = m.T0[bD].(func(*base.Module, int32, int32, int32) int32)(m, h, ax, ax)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto x
y:
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+68))
	bK = 25711912
	bL = *(*int32)(unsafe.Add(a, _consts[138]))
	if bL != bK {
		goto aE
	}
aF:
	O = *(*int32)(unsafe.Add(a, _consts[139]))
	if bJ&-1073741825 == O {
		goto i
	}
	e = i + 68
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if P != 0 {
		goto aG
	}
	aA = O
aH:
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if P == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	aB = O | 1073741824
	if C != 0 {
		goto aI
	}
	aC = aB
aJ:
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if C == 0 {
		goto i
	}
	u = C
aK:
	if u&1073741824 == 0 {
		goto aL
	}
	n = u
aM:
	bM = m.G0
	v = bM - 16
	m.G0 = v
	aF = -100
aN:
	bN = *(*int32)(unsafe.Add(a, uint32(e)))
	if bN != n {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 0
	bO = *(*int32)(unsafe.Add(a, uint32(e)))
	if bO != n {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 0
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	if bP != n {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if bQ != n {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 0
	aG = aF + 4
	if aG != 0 {
		aF = aG
		goto aN
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	if bR != n {
		goto e
	}
aO:
	bS = Fn28033(m, e, n, 0)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(e)))
	if bT == n {
		goto aO
	}
e:
	m.G0 = v + 16
aP:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if D != 0 {
		goto aQ
	}
	aH = aB
aR:
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if D != 0 {
		u = D
		goto aK
	}
i:
	goto z
aE:
	Fn27835(m)
	a = m.M
	goto aF
aG:
	aA = P
	goto aH
aI:
	aC = C
	goto aJ
aL:
	aD = u | 1073741824
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if u == Q {
		goto aS
	}
	aE = Q
aT:
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	if u != Q {
		goto aP
	}
	n = aD
	goto aM
aS:
	aE = aD
	goto aT
aQ:
	aH = D
	goto aR
A:
	aI = 0
	bW = *(*int32)(unsafe.Add(a, uint32(i)+32))
	bX = m.T0[bW].(func(*base.Module, int32, int32, int32) int32)(m, i, aI, aI)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto m
	goto m
}
