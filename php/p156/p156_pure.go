//go:build !arm64 && !amd64

package p156

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p155"
	"unsafe"
)

func Fn246(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, c, k, l, n, o, p, q, r, s, d, t, u, v, w int32
	var x, y, z, A, e, B, C, D, E, F, G, H, I, f, J, K int32
	var L, g, N, O, P, Q, R, S, T, U, V, h, W, X, Y, i int32
	var Z, aa int32
	_, _, _, _, _, _, _, _, _, _, _ = l, r, u, z, C, H, K, Q, T, W, Z
	j = m.G0
	b = j - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
c:
	r = Fn11300(m, l1, 8450529, 5, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
e:
	z = Fn11300(m, l1, 8462621, 7, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
g:
	H = Fn11300(m, l1, 8885283, 3, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
i:
	Q = Fn11300(m, l1, 8716105, 8, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	T = Fn11300(m, l1, 8552234, 11, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	if V != 0 {
		goto j
	}
	h = 2
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	W = Fn11300(m, l1, 8793717, 18, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if Y != 0 {
		goto l
	}
	i = 2
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	Z = Fn11300(m, l1, 8793761, 16, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.G0 = b + 16
	return
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = Fn9574(m, b, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	p = Fn327(m, c)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		*(*int32)(unsafe.Add(a, uint32(o-8))) = p
		goto c
	}
a:
	return
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = Fn9574(m, b, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	x = Fn327(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w-8))) = x
	goto e
f:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = Fn9574(m, b, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	F = Fn327(m, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(E-8))) = F
	goto g
h:
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	K = Fn9574(m, b, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	N = Fn330(m, f)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(g-8))) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(g-16))) = N
	goto i
j:
	h = 3
	goto k
l:
	i = 3
	goto m
}
func Fn406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, t, c, g, u, v, w, x, h, y, z, l, A, n, B, C int32
	var D, E, k, F, o, b, e, G, H, I, i, J, K, f, L, p int32
	var q, r, s, N, O, P, d int32
	_, _ = B, D
	j = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	g = Fn12673(m, 181, j, c+8, j)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if g == 0 {
		d = j
		goto b
	}
	Fn12787(m, g, l0, l1, l2, l3)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn12664(m, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w < 0 {
		goto e
	}
	D = Fn12663(m, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k != 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	d = P
b:
	m.G0 = c + 16
	return d
a:
	return 0
e:
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h != 0 {
		goto g
	}
h:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	B = Fn12663(m, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = n
	goto b
g:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if y&64 != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	l = z - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	if l != 0 {
		goto c
	}
	Fn9443(m, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto h
f:
	F = *(*int32)(unsafe.Add(a, uint32(k)+12))
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(k+F)+16)) = uint8(o)
	b = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b == o {
		d = j
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(G) <= uint32(e) {
		goto i
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if H&64 != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I != 1 {
		goto d
	}
	i = Fn9495(m, b, 1, e, 24)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	K = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = K & -513
	d = i
	goto b
i:
	d = b
	goto b
d:
	f = Fn9490(m, e&-8+24)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(e) < uint32(p) {
		goto j
	}
	q = p
k:
	r = q + 1
	if r != 0 {
		goto l
	}
m:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if N&64 != 0 {
		d = f
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = O - 1
	d = f
	goto b
j:
	q = e
	goto k
l:
	s = 16
	base.MemoryCopy(m, f+s, b+s, r)
	goto m
}
func Fn420(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, y, b, h, i, z, e, A, B, j, k, C, d, l, f, n int32
	var o, p, D, q, r, s, t, u, v, w, E, F, c, x, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W int32
	g = 0
	y = m.G0
	b = y - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(h-3) <= 4294967293 {
		goto e
	}
	e = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 6 {
		goto f
	}
	j = 1
	k = Fn9547(m, e, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if k != 0 {
		d = k
		goto d
	}
	q = e
	r = j
	s = 4
g:
	t = 9
	u = s
	v = q
	w = r
h:
	Fn9530(m, t, w, 0, u, v)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
c:
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if x == 0 {
		goto i
	}
	if 257 <= uint32(x) {
		goto j
	}
	if c != 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn9656(m, R, S, 8720550, 3, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn9652(m, U, V, 8392544, 8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
l:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	c = F
	goto c
e:
	i = 1
	Fn9529(m, i, 2)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		t = i
		u = 0
		v = g
		w = g
		goto h
	}
a:
	return
d:
	l = 0
	if h == 1 {
		c = l
		goto c
	}
	f = l0 - -64
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if n == 6 {
		goto l
	}
	if n == 1 {
		c = l
		goto c
	}
	o = 2
	p = Fn9547(m, f, o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if p != 0 {
		c = p
		goto c
	}
	q = f
	r = o
	s = 5
	goto g
f:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	d = B
	goto d
i:
	Fn9543(m, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = 256
	Fn9538(m, 1, 8541838, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
k:
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 129 <= uint32(I) {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, _consts[2]))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn9656(m, K, L, 8720550, 3, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[2]))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn9656(m, O, P, 8392544, 8, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128
	Fn9538(m, 2, 8541838, b+16)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn427(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, i, f, j, k, l, n, b, o, p, q, r, c, s, t int32
	var u, v, d, w, x, y, z, e, A, B, C, D int32
	_ = k
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(i-8)))
	if f == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	switch n - 769 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return
b:
	Fn9528(m)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return
	}
a:
	return
c:
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	k = Fn9987(m, j, 8892710, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return
d:
	e = Fn9464(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 30064771072
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+23)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	C = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = C
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(e)+19)) = D
	return
e:
	d = Fn9464(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 30064771072
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+23)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = y
	z = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(d)+19)) = z
	return
f:
	c = Fn9464(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 30064771072
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	u = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	v = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(c)+19)) = v
	return
g:
	b = Fn9464(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 30064771072
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	q = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(b)+19)) = r
	return
}
func Fn542(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, v, f, g, w, x, h, y, k, l, z, A, B, i, C, n int32
	var o, D, E, c, F, G, H, b, I, J, K, L, N, p, O, P int32
	var Q, R, q, r, s, S, T, U, t, u, d, e, V, W, X, Y int32
	_ = T
	j = 0
	v = m.G0
	f = v - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	g = Fn15956(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	if g == 0 {
		d = j
		e = j
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	h = Fn11258(m, x, 8406815, 8)
	a = m.M
	if h == 0 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if y != 6 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if l == 0 {
		goto c
	}
	z = Fn15965(m, g, 8426841, k+16, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto e
	}
c:
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = Fn11258(m, B, 8407657, 7)
	a = m.M
	if i == 0 {
		goto d
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if C != 6 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if o == 0 {
		goto d
	}
	D = Fn15965(m, g, 8991905, n+16, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto e
	}
d:
	c = Fn15966(m, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[12]))
	H = *(*int32)(unsafe.Add(a, _consts[13]))
	b = Fn15710(m, G, l1, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if c == 0 {
		d = b
		e = c
		goto b
	}
	if b == 0 {
		d = b
		e = c
		goto b
	}
	if i|h != 0 {
		goto f
	}
	O = Fn15701(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O <= 0 {
		d = b
		e = c
		goto b
	}
	Q = Fn15705(m, b, f+12)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q <= 0 {
		d = b
		e = c
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if q == 0 {
		d = b
		e = c
		goto b
	}
	r = q
	s = 1
g:
	S = *(*int32)(unsafe.Add(a, _consts[14]))
	T = Fn9574(m, l0, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(t-4))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(t-8))) = r
	d = b
	e = c
b:
	Fn446(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn15712(m, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn16014(m, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn15957(m, g)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		m.G0 = f + 16
		return
	}
a:
	return
e:
	u = 0
	d = u
	e = u
	goto b
f:
	J = Fn15706(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J <= 0 {
		d = b
		e = c
		goto b
	}
	L = Fn15707(m, b, f+12, 135, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L <= 0 {
		d = b
		e = c
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if p == 0 {
		d = b
		e = c
		goto b
	}
	r = p
	s = base.B2i32(h != 0)
	goto g
}
func Fn582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, v, b, f, w, h, d, i, x, j, y, z, k, A, l, B int32
	var e, C, D, E, p, F, G, n, H, I, q, J, K, L, r, s int32
	var N, O, o, t, u, P, Q, c int32
	g = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	*(*int32)(unsafe.Add(a, uint32(l4))) = g
	f = 1
	w = *(*int32)(unsafe.Add(a, _consts[15]))
	h = Fn15875(m, l0+24, w)
	a = m.M
	if h == 0 {
		c = f
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if d == 0 {
		c = f
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if i == 0 {
		c = f
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if x == 0 {
		c = f
		goto b
	}
	j = 0
	y = Fn590(m, h, i+4, j, j, b+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		c = j
		goto b
	}
	k = 1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if A == k {
		c = k
		goto b
	}
	l = Fn418(m, b+16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = Fn419(m, b+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if l == 0 {
		goto c
	}
	if e == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = Fn591(m, l0, l+16, G, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if n == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 129 <= uint32(q) {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if r == 0 {
		goto g
	}
	o = q
	t = r
h:
	if o != 0 {
		goto i
	}
j:
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = u
	*(*int32)(unsafe.Add(a, uint32(l4))) = n
	P = *(*int32)(unsafe.Add(a, uint32(d)+104))
	*(*int32)(unsafe.Add(a, uint32(l2))) = P
	*(*int32)(unsafe.Add(a, uint32(l3))) = u
	Fn11805(m, b+16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	c = k
b:
	m.G0 = b + 32
	return c
a:
	return 0
c:
	Fn11805(m, b+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = 0
	goto b
d:
	Fn11805(m, b+16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	p = 0
	Fn11882(m, 8392413, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = p
	goto b
e:
	Fn11805(m, b+16)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = base.B2i32(l1 != 0)
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = 128
	Fn11882(m, 8541825, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn13655(m, n)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn11805(m, b+16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = 0
	goto b
g:
	s = Fn9473(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = s
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	o = O
	t = s
	goto h
i:
	base.MemoryCopy(m, t, e+16, o)
	goto j
}
func Fn602(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, d, l, n, o, p, f, q, g, h, r, i, s, e, t, u int32
	var c, j, v, k int32
	a = l0
a:
	d = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	switch d {
	case 0:
		goto d
	default:
	case 85, 86, 87, 88, 89, 90, 94, 95, 96:
		goto e
	case 91, 92, 93, 97:
		goto f
	case 112:
		goto g
	case 117:
		k = a
		goto c
	case 119:
		goto h
	case 154, 156, 158, 160, 162:
		goto i
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[16]))))
	c = a + u
	if l1 == 0 {
		a = c
		goto a
	}
	if 55 < uint32((d-29)&255) {
		a = c
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c-1))))
	if uint32(j) < 192 {
		a = c
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(j&63)+uint32(_consts[17]))))
	a = c + v
	goto a
c:
	return k
d:
	k = 0
	goto c
b:
	t = int32(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[16]))))
	a = t + (a + e)
	goto a
i:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	e = s
	goto b
f:
	h = 2
	r = int32(*(*uint8)(unsafe.Add(b, uint32(a)+3)))
	if uint32((r-15)&255) < uint32(h) {
		goto j
	}
	i = 0
k:
	e = i
	goto b
e:
	f = 2
	q = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	if uint32((q-15)&255) < uint32(f) {
		goto l
	}
	g = 0
m:
	e = g
	goto b
h:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(a)+6)))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(a)+5)))
	a = o + (a + p<<8)
	goto a
g:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	a = l + (a + n<<8)
	goto a
l:
	g = f
	goto m
j:
	i = h
	goto k
}
func Fn670(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, D, b, e, E, f, F, G, j, k, H, l, g, I, J, n int32
	var o, K, p, h, L, N, q, O, P, i, Q, R, r, S, T, s int32
	var t, c, U, V, W, X, Y, Z, u, v, w, x, y, z, A, B int32
	var C, aa int32
	d = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(e-5) <= 4294967292 {
		goto e
	}
	f = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if F == 6 {
		goto f
	}
	j = 1
	k = Fn9547(m, f, j)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if k == 0 {
		u = f
		v = j
		goto c
	}
	l = k
g:
	g = l0 - -64
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if I == 6 {
		goto h
	}
	n = 2
	o = Fn9547(m, g, n)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if o == 0 {
		u = g
		v = n
		goto c
	}
	p = o
i:
	if e == 2 {
		goto b
	}
	h = l0 + 80
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if L == 4 {
		goto j
	}
	q = 3
	O = Fn9553(m, h, b+12, q)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		s = h
		t = q
		goto k
	}
l:
	if e != 4 {
		goto b
	}
	i = l0 + 96
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if Q == 4 {
		goto m
	}
	r = 4
	S = Fn9553(m, i, b+8, r)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto b
	}
	s = i
	t = r
k:
	w = s
	x = t
	y = 0
n:
	z = w
	A = x
	B = y
	C = 9
o:
	Fn9530(m, C, A, 0, B, z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
d:
	m.G0 = b + 16
	return
e:
	Fn9529(m, 2, 4)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		z = d
		A = d
		B = 0
		C = 1
		goto o
	}
a:
	return
c:
	w = u
	x = v
	y = 4
	goto n
f:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	l = G
	goto g
h:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	p = J
	goto i
b:
	c = Fn645(m, l, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if c == 0 {
		goto p
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = V + 1
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn671(m, c, p, l1, W, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Z - 1
	goto d
j:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	goto l
m:
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
}
func Fn951(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ap, bU, b, bV, bW, bX, f, R, d, h, aq, bY, e, ar, G, as int32
	var S, at, au, av, aw, ax, ay, T, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, U, p, H, aI, aJ, aK, aL, V, W, bZ, aM, aN, aO, v, j int32
	var k, X, aP, b0, Y, Z, aa, ab, l, w, aQ, n, i, o, aR, aS int32
	var aT, aU, q, x, aV, c, aW, b1, aX, aY, b2, aZ, a0, a1, y, r int32
	var ac, a2, I, a3, a4, a5, a6, z, s, a7, a8, a9, ba, bb, bc, bd int32
	var ad, be, b3, b4, bf, bg, b5, bh, b6, bi, A, J, B, bj, bk, b7 int32
	var bl, bm, bn, bo, bp, bq, C, K, br, bs, bt, bu, bv, bw, bx, by int32
	var bz, ae, L, bA, af, bB, ag, ah, bC, bD, b8, bE, bF, bG, ai, aj int32
	var N, ak, al, am, O, D, t, an, bH, bI, bJ, bK, E, u, bL, ao int32
	var P, F, Q, bM, bN, bO, g, b9, ca, cb, cc, cd, ce, cf, cg, ch int32
	var ci, cj, ck, cl, bP, cm, cn, co, bQ, cp, cq, bR, cr, cs, ct, bS int32
	var cu, bT, cv int32
	_ = b1
	ap = 0
	bU = m.G0
	b = bU - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	*(*uint8)(unsafe.Add(a, uint32(b)+71)) = uint8(ap)
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 71
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 76
	bW = Fn9565(m, bV, 8715937, b+32)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto b
	}
	if bW == -1 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	R = b - -64
	d = b + 60
	h = b + 56
	aq = 0
	bY = m.G0
	e = bY - 16
	m.G0 = e
	if uint32(f-324542847) <= 3970772446 {
		goto q
	}
	G = base.I32_div_u_s(f-347687, int32(6940))
	as = G*45971 + 31524
	S = 16
	at = int32(uint32(as)>>(uint(S)%32)) + G*2744
	au = 25920
	av = base.I32_div_u_s(at, au)
	aw = (av*39616+at)<<(uint(S)%32) | as&65535
	ax = base.I32_div_u_s(aw, au)
	ay = ax*-25920 + aw
	T = ax | av<<(uint(S)%32)
	az = f - 354627
	if T < az {
		goto r
	}
	p = T
	H = ay
	aI = G
s:
	aJ = f - 348071
	if p <= aJ {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	b0 = base.I32_rem_u_s(p, int32(7))
	Y = p
	Z = H
	aa = b0
	ab = aq
i:
	l = Y
	w = Z
	aQ = 1
	n = aa
	i = ab
u:
	o = f - 347997
	if w <= 19439 {
		goto v
	}
	aS = 1
	aT = l + aS
	aU = n + aS
	if aU == 7 {
		aV = aT
		goto w
	}
	q = aT
	x = aU
e:
	if 5 < uint32(x) {
		c = q
		goto j
	}
	if int32(1)<<(uint(x)%32)&41 == 0 {
		c = q
		goto j
	}
	aV = q
w:
	c = aV + 1
j:
	aW = aI * 19
	if c <= o {
		goto x
	}
	a8 = aW + i
	*(*int32)(unsafe.Add(a, uint32(R))) = a8
	if uint32(c) <= uint32(f-347820) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	ad = o - c
	*(*int32)(unsafe.Add(a, uint32(h))) = ad + 207
	be = 1
	b3 = base.I32_rem_s(a8-be, int32(19))
	if be<<(uint(b3)%32)&337060 != 0 {
		goto z
	}
	if -207 < ad {
		goto c
	}
	bg = -2
A:
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = b5 + bg
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bh + 30
	if -30 < bh {
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = b6 - 1
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bi + 29
	if -29 < bi {
		goto c
	}
	A = 0
	J = l - 365
	B = base.I32_div_s(J+310, int32(6940))
	if 324194849 < J {
		C = A
		K = A
		goto k
	}
	bj = B*45971 + 31524
	bk = int32(uint32(bj) >> 16)
	b7 = base.I32_div_u_s(bk^2147483640, int32(2744))
	if uint32(b7) < uint32(B) {
		C = A
		K = A
		goto k
	}
	bl = bk + B*2744
	bm = 25920
	bn = base.I32_div_u_s(bl, bm)
	bo = 16
	bp = bj&65535 | (bn*39616+bl)<<(uint(bo)%32)
	bq = base.I32_div_u_s(bp, bm)
	C = bq | bn<<(uint(bo)%32)
	K = bq*-25920 + bp
k:
	br = J - 6630
	if C < br {
		goto B
	}
	L = C
	bA = B
	af = K
C:
	bB = J - 74
	if bB < L {
		ak = A
		al = L
		am = af
		goto l
	}
	ag = 0
	ah = 9903344
	bC = L
	bD = af
D:
	b8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	bE = b8*765433 + bD
	bF = 25920
	bG = base.I32_div_s(bE, bF)
	ai = bE - bG*bF
	aj = ag + 1
	N = bC + bG
	if 16 < uint32(ag) {
		ak = aj
		al = N
		am = ai
		goto l
	}
	if N <= bB {
		ag = aj
		ah = ah + 4
		bC = N
		bD = ai
		goto D
	}
	ak = aj
	al = N
	am = ai
l:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = bA
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	*(*int32)(unsafe.Add(a, uint32(e+12))) = al
	*(*int32)(unsafe.Add(a, uint32(e+8))) = am
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	t = base.I32_rem_s(D, int32(7))
	an = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if an <= 19439 {
		goto E
	}
	bI = 1
	bJ = D + bI
	bK = t + bI
	if bK == 7 {
		bL = bJ
		goto F
	}
	E = bK
	u = bJ
f:
	if 5 < uint32(E) {
		ao = u
		goto m
	}
	if int32(1)<<(uint(E)%32)&41 == 0 {
		ao = u
		goto m
	}
	bL = u
F:
	ao = bL + 1
m:
	P = c
	F = ao
g:
	Q = o - F
	bM = Q - 29
	bN = P - F
	if base.B2i32(bN != 385)&base.B2i32(bN != 355) == 0 {
		goto G
	}
	if Q <= 58 {
		goto H
	}
	bO = -58
I:
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	g = bO + Q
a:
	*(*int32)(unsafe.Add(a, uint32(h))) = g
c:
	m.G0 = e + 16
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+71)))
	if b9 == 0 {
		goto J
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if uint32(cf-10000) <= 4294957296 {
		goto K
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ci = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cj = Fn952(m, ch, ci, b+52)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cm = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cn = Fn952(m, bP, cm, b+48)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cn
	*(*int32)(unsafe.Add(a, uint32(b))) = cj
	bQ = 2
	cp = base.I32_rem_s(bP-1, int32(19))
	cq = *(*int32)(unsafe.Add(a, uint32(cp<<(uint(bQ)%32))+uint32(_consts[18])))
	if cq == 13 {
		goto L
	}
	bR = 9903616
M:
	cr = *(*int32)(unsafe.Add(a, uint32(cl<<(uint(bQ)%32)+bR)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cr
	cs = Fn11854(m, 0, 8564389, b)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = cs
	bS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bS != 0 {
		goto N
	}
n:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bT == 0 {
		goto d
	}
	Fn9443(m, bT)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto b
	}
d:
	m.G0 = b + 80
	return
b:
	return
q:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = ar
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	g = aq
	goto a
r:
	aA = T
	aB = ay
	aC = G
O:
	aD = aB + 179876755
	aE = 25920
	aF = base.I32_div_s(aD, aE)
	aG = aD - aF*aE
	aH = aC + 1
	U = aA + aF
	if U < az {
		aA = U
		aB = aG
		aC = aH
		goto O
	}
	p = U
	H = aG
	aI = aH
	goto s
t:
	aK = p
	aL = H
	V = 0
	W = 9903344
P:
	bZ = *(*int32)(unsafe.Add(a, uint32(W)))
	aM = bZ*765433 + aL
	aN = 25920
	aO = base.I32_div_s(aM, aN)
	v = aM - aO*aN
	j = V + 1
	k = aK + aO
	if 16 < uint32(V) {
		goto Q
	}
	if k <= aJ {
		aK = k
		aL = v
		V = j
		W = W + 4
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	X = base.I32_rem_s(k, int32(7))
	if 18 < uint32(j) {
		Y = k
		Z = v
		aa = X
		ab = j
		goto i
	}
	aP = 0
	if int32(1)<<(uint(j)%32)&337060 == aP {
		Y = k
		Z = v
		aa = X
		ab = j
		goto i
	}
	l = k
	w = v
	aQ = aP
	n = X
	i = j
	goto u
v:
	if base.B2i32(n == 2)&aQ&base.B2i32(9924 <= w) != 0 {
		goto R
	}
	if w < 16789 {
		goto S
	}
	if int32(base.Ui32(int32(149833))>>(uint(i)%32))&base.B2i32(uint32(i) < 18)&base.B2i32(n == 1) == 0 {
		q = l
		x = n
		goto e
	}
R:
	aR = 1
	q = l + aR
	x = n + aR
	goto e
S:
	q = l
	x = n
	goto e
x:
	*(*int32)(unsafe.Add(a, uint32(R))) = aW + i + 1
	if o < c+59 {
		goto T
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[18])))
	aZ = b2*765433 + w
	a0 = 25920
	a1 = base.I32_div_s(aZ, a0)
	y = a1 + l
	r = base.I32_rem_s(y, int32(7))
	ac = aZ - a1*a0
	if ac <= 19439 {
		goto U
	}
	a4 = 1
	a5 = y + a4
	a6 = r + a4
	if a6 == 7 {
		a7 = a5
		goto V
	}
	z = a6
	s = a5
h:
	if 5 < uint32(z) {
		P = s
		F = c
		goto g
	}
	if int32(1)<<(uint(z)%32)&41 == 0 {
		P = s
		F = c
		goto g
	}
	a7 = s
V:
	P = a7 + 1
	F = c
	goto g
T:
	b1 = base.B2i32(o < c+30)
	if o < c+30 {
		goto W
	}
	aX = 2
X:
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if o < c+30 {
		goto Y
	}
	aY = -348026
Z:
	g = f + aY - c
	goto a
W:
	aX = 1
	goto X
Y:
	aY = -347996
	goto Z
U:
	if uint32(i) < 18 {
		goto aa
	}
	a2 = -18
ab:
	I = a2 + i
	if ac < 9924 {
		goto o
	}
	if r != 2 {
		goto o
	}
	if (int32(base.Ui32(int32(187227))>>(uint(I)%32))|base.B2i32(18 < uint32(I)))&1 != 0 {
		goto ac
	}
o:
	if ac < 16789 {
		z = r
		s = y
		goto h
	}
	if int32(base.Ui32(int32(149833))>>(uint(I)%32))&base.B2i32(uint32(I) < 18)&base.B2i32(r == 1) == 0 {
		z = r
		s = y
		goto h
	}
ac:
	a3 = 1
	z = r + a3
	s = y + a3
	goto h
aa:
	a2 = 1
	goto ab
y:
	a9 = f - 347967
	if uint32(c) < uint32(a9) {
		goto ad
	}
	ba = f - 347937
	if uint32(c) < uint32(ba) {
		goto ae
	}
	bb = f - 347908
	if uint32(c) < uint32(bb) {
		goto af
	}
	bc = f - 347878
	if uint32(c) < uint32(bc) {
		goto ag
	}
	bd = f - 347849
	if uint32(c) < uint32(bd) {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 8
	g = f - c - 347819
	goto a
ad:
	*(*int32)(unsafe.Add(a, uint32(d))) = 13
	g = a9 - c
	goto a
ae:
	*(*int32)(unsafe.Add(a, uint32(d))) = 12
	g = ba - c
	goto a
af:
	*(*int32)(unsafe.Add(a, uint32(d))) = 11
	g = bb - c
	goto a
ag:
	*(*int32)(unsafe.Add(a, uint32(d))) = 10
	g = bc - c
	goto a
ah:
	*(*int32)(unsafe.Add(a, uint32(d))) = 9
	g = bd - c
	goto a
z:
	if -207 < ad {
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = b4 - 1
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bf + 30
	if bf <= -30 {
		bg = -1
		goto A
	}
	goto c
B:
	bs = C
	bt = B
	bu = K
ai:
	bv = bu + 179876755
	bw = 25920
	bx = base.I32_div_s(bv, bw)
	by = bv - bx*bw
	bz = bt + 1
	ae = bx + bs
	if ae < br {
		bs = ae
		bt = bz
		bu = by
		goto ai
	}
	L = ae
	bA = bz
	af = by
	goto C
E:
	if an < 9924 {
		goto p
	}
	if t != 2 {
		goto p
	}
	if (int32(base.Ui32(int32(187227))>>(uint(O)%32))|base.B2i32(18 < uint32(O)))&1 != 0 {
		goto aj
	}
p:
	if an < 16789 {
		E = t
		u = D
		goto f
	}
	if int32(base.Ui32(int32(149833))>>(uint(O)%32))&base.B2i32(uint32(O) < 18)&base.B2i32(t == 1) == 0 {
		E = t
		u = D
		goto f
	}
aj:
	bH = 1
	E = t + bH
	u = D + bH
	goto f
H:
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	g = bM
	goto a
G:
	if 59 < Q {
		bO = -59
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	g = bM
	goto a
J:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cc
	cd = Fn11854(m, 0, 8734224, b+16)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = cd
	goto d
K:
	Fn11882(m, 9248602, 0)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto b
	}
	goto d
L:
	bR = 9903552
	goto M
N:
	Fn9443(m, bS)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto b
	}
	goto n
	goto n
}
func Fn1257(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, e, b, K, l, L, s, c, N, O, P, Q, f, t, R, S int32
	var u, T, v, U, V, n, w, W, g, h, d, x, y, i, j, z int32
	var A, X, Y, B, o, C, Z, p, D, E, q, r, F, G, k, aa int32
	var H, ab, ac, ad, I, ae, af, ag int32
	_ = af
	J = m.G0
	e = J - 16
	m.G0 = e
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if K&8 != 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = s - 16
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if N == 0 {
		goto h
	}
	if b != 0 {
		goto i
	}
	f = 0
j:
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if t == 0 {
		goto k
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(t)+24)))
	if S&65535 == 2 {
		goto l
	}
	u = 25535640
m:
	T = *(*int32)(unsafe.Add(a, uint32(u)))
	v = T
n:
	U = Fn1497(m, f, b, v)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto b
	}
	n = 0
	if c == n {
		g = n
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if w == 0 {
		g = n
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	g = W
c:
	h = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if h == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)+28))
	x = 0
	y = base.B2i32(d == x)
	if b == x {
		q = d
		r = y
		goto d
	}
	if d == 0 {
		q = d
		r = y
		goto d
	}
	i = d
o:
	j = f
	z = b
p:
	A = 8
	X = int32(*(*uint8)(unsafe.Add(a, uint32(j+A))))
	if X == A {
		goto q
	}
r:
	D = z - 1
	if D != 0 {
		j = j + 16
		z = D
		goto p
	}
	q = i
	r = 0
d:
	F = r
	G = q
s:
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)+8))
	H = aa + 1
	if H == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = H
e:
	ab = Fn1491(m, k, h, f, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if F != 0 {
		goto t
	}
	I = G + 24
u:
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	af = Fn1493(m, ad, ab, h, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	return
g:
	l = 0
	Fn9530(m, 10, b, l, l, l)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		goto b
	}
a:
	return
h:
	O = *(*int32)(unsafe.Add(a, uint32(s)+16))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	Fn11878(m, 0, 9036108, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
i:
	f = l0 + 48
	goto j
k:
	R = *(*int32)(unsafe.Add(a, _consts[19]))
	v = R
	goto n
l:
	u = 25535688
	goto m
v:
	F = 1
	G = 0
	goto s
w:
	E = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if E != 0 {
		i = E
		goto o
	}
	goto v
q:
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	B = Y - 16
	o = 0
	if B == o {
		p = o
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C == 0 {
		p = o
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	p = Z
f:
	if p == i {
		goto w
	}
	goto r
t:
	I = h + 12
	goto u
}
func Fn1369(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, g, i, v, c, w, e, x, j, f, y, k, z, A, B int32
	var C, b, D, l, n, o, E, F, G, H, I, J, p, q, K, L int32
	var N, O, P, h, Q, r, s, R int32
	var d int64
	_ = K
	t = m.G0
	m.G0 = t - 32
	u = m.G0
	if u < 0 {
		goto h
	}
	g = 0
	if l0 == g {
		c = g
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
		c = g
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	c = v
d:
	if c == 0 {
		goto i
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 8 < uint32(e) {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if x == 1 {
		goto j
	}
	j = l1
k:
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	if int32(1)<<(uint(e)%32)&408 == 0 {
		goto l
	}
m:
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn12541(m, c, f+16, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h == 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	r = Q + 1
	if r == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = r
e:
	s = 0
n:
	R = m.G0
	m.G0 = R + 32
	return s
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn1206(m, 11, 1)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		s = -1
		goto n
	}
a:
	return 0
j:
	j = 25643204
	goto k
l:
	if e == 1 {
		goto c
	}
	if e != 2 {
		goto b
	}
	Fn1083(m, l0, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k == 0 {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(k)+24)))
	if z != 2 {
		goto c
	}
	Fn1560(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	C = *(*int32)(unsafe.Add(a, _consts[20]))
	b = m.T0[C].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if b != 0 {
		goto o
	}
	p = 0
p:
	q = p
q:
	K = Fn12514(m, c, q)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
c:
	Fn1560(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto m
o:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23249744
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 3
	n = f + 16
	if n == l {
		goto f
	}
	o = Fn12688(m, n, B)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	if o != 0 {
		goto f
	}
	Fn12477(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = 0
	goto q
f:
	G = *(*int32)(unsafe.Add(a, _consts[21]))
	if G == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, _consts[22]))
	if H == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, _consts[22]))
	m.T0[I].(func(*base.Module, int32))(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
g:
	p = b
	goto p
}
func Fn1407(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, r, b, s, t, u, f, g, l, v, w, x, e, h, i, j int32
	var y, z, A, B, c, n, C, D, d, E, F, G, o, H, I, J int32
	var K, L, k, N, O, P, p, Q, R int32
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(q)
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 31
	t = Fn9565(m, s, 8990918, b+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = f - 16
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if l == 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = 0
	j = *(*int32)(unsafe.Add(a, uint32(f-12)))
	if j == i {
		c = i
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(j)+24)))
	if y != 2 {
		c = i
		goto c
	}
	switch h - 9 {
	case 0, 4:
		goto g
	default:
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+12))
	c = B
c:
	if c != 0 {
		goto h
	}
	n = 0
i:
	C = *(*int32)(unsafe.Add(a, uint32(e)+32))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
	d = Fn1541(m, n, e, C, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if d == 0 {
		goto j
	}
	switch h - 9 {
	case 0, 4:
		goto k
	default:
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if P != 2 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if p == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if Q != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = p
d:
	Fn1511(m, d, l1, g)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
f:
	v = *(*int32)(unsafe.Add(a, uint32(f)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	Fn11878(m, 0, 9036108, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
g:
	z = Fn1571(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = z
	goto c
h:
	n = c + 8
	goto i
j:
	if h&-5 != 9 {
		goto e
	}
	if c == 0 {
		goto e
	}
	Fn1574(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	if c != 0 {
		goto l
	}
	Fn1511(m, d, l1, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = L - 16
m:
	Fn1513(m, g, k)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = c
	goto b
l:
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if G == 9 {
		goto n
	}
	o = 25535980
o:
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	I = Fn1545(m, l1, H, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	k = I
	goto m
n:
	o = 25535984
	goto o
}
func Fn1518(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, c, p, q, r, s, e, t, u, f, v, w, b, x, h, i int32
	var y, d, j, z, A, B, C, D, E, F, G, H, I, J, K, k int32
	var l, L, N, n, O, P, g int32
	var Q, R, S int64
	_ = J
	o = m.G0
	c = o - 16
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+228))
	if q != 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	t = Fn11544(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = Fn11286(m, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if e == 0 {
		g = f
		goto b
	}
	w = 1
	*(*uint8)(unsafe.Add(a, _consts[23])) = uint8(w)
	b = Fn9466(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 94489280512
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+38)) = uint8(h)
	Q = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(b)+30)) = Q
	R = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	i = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if i == h {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d = y
	j = i * 24
h:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if z == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(d+20)))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, l0-16, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == -1 {
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if F != 8 {
		goto d
	}
	Fn11805(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if H&64 != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 1
d:
	J = Fn11293(m, f, A, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	k = 24
	l = j - k
	if l != 0 {
		d = d + k
		j = l
		goto h
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if L&64 != 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	n = N - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto e
	}
i:
	Fn9443(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
e:
	P = 0
	*(*uint8)(unsafe.Add(a, _consts[23])) = uint8(P)
	g = f
b:
	m.G0 = c + 16
	return g
f:
	r = Fn11547(m, l0, l1)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		g = r
		goto b
	}
a:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto i
}
func Fn1824(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, b, u, c, v, f, w, x, y, z, k, A, B, e, C, D int32
	var E, h, l, n, o, d, g, p, F, G, H, I, J, K, i, q int32
	var j, L, N, r, s int32
	t = m.G0
	b = t - 256
	m.G0 = b
	Fn1822(m, l0, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.MemoryFill(m, b, int32(1), int32(256))
	c = -65
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))))
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(b+v))) = uint8(f)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))))
	*(*uint8)(unsafe.Add(a, uint32(b+w))) = uint8(f)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))))
	*(*uint8)(unsafe.Add(a, uint32(b+x))) = uint8(f)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))))
	*(*uint8)(unsafe.Add(a, uint32(b+y))) = uint8(f)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))))
	*(*uint8)(unsafe.Add(a, uint32(b+z))) = uint8(f)
	k = c + 5
	if k != 0 {
		c = k
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	e = Fn9504(m, B, 3, 24)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	h = e + 16
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if n != 0 {
		goto d
	}
	j = h
e:
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j - h
	Fn11805(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	r = e
	s = 262
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	m.G0 = b + 256
	return 0
a:
	return 0
c:
	Fn11805(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	r = E
	s = 6
	goto f
d:
	o = l + 16
	d = h
	g = o
g:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b+p))))
	if F != 0 {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(p)
	i = d + 1
i:
	q = g + 1
	if uint32(q) < uint32(o+n) {
		d = i
		g = q
		goto g
	}
	j = i
	goto e
h:
	G = 37
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(G)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(H)>>4))+uint32(_consts[32]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(I)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J&15)+uint32(_consts[32]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(K)
	i = d + 3
	goto i
}
func Fn2444(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, t, b, u, v, i, w, x, y, z, A, d, j, B, k, l int32
	var n, C, D, E, F, o, G, f, H, e, g, p, I, c, J, K int32
	var L, N, O, P, Q, q, R, S, T, U, V, W, X, Y, Z, r int32
	var aa, ab, s int32
	var ac int64
	_, _ = R, aa
	h = 0
	t = m.G0
	b = t - 112
	m.G0 = b
	u = int32(*(*uint16)(unsafe.Add(a, _consts[33])))
	*(*uint16)(unsafe.Add(a, uint32(b)+104)) = uint16(u)
	ac = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	switch l0 - 1 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
		e = h
		g = h
	}
b:
	p = Fn26705(m, b+28, e, g)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = Fn24764(m, p)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn24758(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	P = m.T0[O].(func(*base.Module, int32, int32) int32)(m, c, K)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	q = 0
	R = Fn11852(m, b+92, q, 8894872, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn2382(m, l3, 1, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn9443(m, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	m.T0[Y].(func(*base.Module, int32))(m, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	r = q
h:
	aa = Fn26714(m, p)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	s = r
i:
	m.G0 = b + 112
	return s
c:
	H = Fn28022(m, f)
	a = m.M
	e = f
	g = H
	goto b
e:
	if l2 != 0 {
		goto j
	}
	o = l1 + 16
k:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	f = G
	goto c
d:
	if l2 != 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = A
m:
	if uint32(d+86399) <= 172798 {
		goto n
	}
	Fn2382(m, l3, 1, 8844778)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	s = 0
	goto i
f:
	if l2 != 0 {
		goto o
	}
	i = l1 + 8
p:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto c
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = v - -64
	goto p
l:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+56))
	d = z
	goto m
n:
	j = base.I32_div_s(d, int32(3600))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	B = base.I32_div_s(d, int32(60))
	k = j*-60 + B
	l = k >> 31
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k ^ l - l
	n = b + 96
	C = Fn9114(m, n, 10, 8950749, b+16)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		e = n
		g = C
		goto b
	}
a:
	return 0
j:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = F + 60
	goto k
g:
	r = c
	goto h
}
func Fn2469(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, K, d, q, L, r, N, l, n, O, P, s, t, Q, u, v int32
	var w, x, R, o, y, S, z, g, h, A, i, B, T, U, C, V int32
	var W, X, Y, b, Z, aa, ab, ac, ad, ae, af, ag, D, e, ah, ai int32
	var E, j, F, k, G, aj, ak, H, al, am, an, ao, c, ap, aq, ar int32
	var as, at, au, av, aw, I, f, ax, ay, J int32
	p = 0
	K = m.G0
	d = K - 32
	m.G0 = d
	q = 1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if L != q {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = l0 + 48
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if O == 6 {
		goto i
	}
	s = 1
	t = Fn9547(m, n, s)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if t != 0 {
		o = t
		goto d
	}
	u = n
	v = 9
	w = s
	x = 4
j:
	Fn9530(m, v, w, 0, x, u)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
k:
	m.G0 = d + 32
	return
d:
	y = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn2385(m, l-8)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	z = o + 16
	g = l - 56
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h != 0 {
		goto l
	}
	Fn2456(m, g, 27, 8479510, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	E = 1
m:
	j = *(*int32)(unsafe.Add(a, uint32(l-52)))
	if j != 0 {
		goto n
	}
	Fn2456(m, g, 27, 8479459, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
e:
	J = 2
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = J
	goto k
h:
	r = 1
	Fn9529(m, r, r)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		u = p
		v = q
		w = p
		x = 0
		goto j
	}
a:
	return
i:
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	o = P
	goto d
l:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = A
	i = base.I32_extend8_s(y)
	B = d + 28
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if T <= A {
		goto p
	}
f:
	b = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if 0 < b {
		goto q
	}
r:
	E = base.B2i32(0 < b)
	goto m
p:
	U = *(*int32)(unsafe.Add(a, uint32(h)+24))
	C = *(*int32)(unsafe.Add(a, uint32(U)+12))
	V = int32(*(*int8)(unsafe.Add(a, uint32(C)+71)))
	if i <= V {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(B))) = 1
	goto f
u:
	if i != 0 {
		goto v
	}
w:
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+66)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(h)+61)) = uint8(i)
	goto f
s:
	W = int32(*(*int8)(unsafe.Add(a, uint32(C)+70)))
	if W <= i {
		goto u
	}
	goto t
v:
	X = *(*int32)(unsafe.Add(a, uint32(h)+20))
	base.MemoryCopy(m, X, z, i)
	goto w
q:
	if uint32(b) <= 31 {
		goto x
	}
	if uint32(b+128) <= 8 {
		goto y
	}
	if uint32(b-65536) <= 34 {
		goto z
	}
	if uint32(b-65792) <= 32 {
		goto A
	}
	if uint32(b-66048) <= 13 {
		goto B
	}
	if uint32(b-66304) <= 21 {
		goto C
	}
	if uint32(b-66560) <= 8 {
		goto D
	}
	if b&-2 == 66816 {
		goto E
	}
	D = 9007263
F:
	e = D
b:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	Fn2456(m, g, b, 8577432, d+16)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto r
x:
	Z = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[35])))
	e = Z
	goto b
y:
	aa = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[36])))
	e = aa
	goto b
z:
	ab = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[37])))
	e = ab
	goto b
A:
	ac = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[38])))
	e = ac
	goto b
B:
	ad = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[39])))
	e = ad
	goto b
C:
	ae = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[40])))
	e = ae
	goto b
D:
	af = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[41])))
	e = af
	goto b
E:
	ag = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[42])))
	D = ag
	goto F
n:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = F
	k = base.I32_extend8_s(y)
	G = d + 28
	aj = *(*int32)(unsafe.Add(a, uint32(G)))
	if aj <= F {
		goto G
	}
g:
	c = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if 0 < c {
		goto H
	}
	if E != 0 {
		goto e
	}
	J = 3
	goto o
G:
	ak = *(*int32)(unsafe.Add(a, uint32(j)+24))
	H = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	al = int32(*(*int8)(unsafe.Add(a, uint32(H)+71)))
	if k <= al {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(G))) = 1
	goto g
K:
	if k != 0 {
		goto L
	}
M:
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+66)) = uint8(ao)
	*(*uint8)(unsafe.Add(a, uint32(j)+61)) = uint8(k)
	goto g
I:
	am = int32(*(*int8)(unsafe.Add(a, uint32(H)+70)))
	if am <= k {
		goto K
	}
	goto J
L:
	an = *(*int32)(unsafe.Add(a, uint32(j)+20))
	base.MemoryCopy(m, an, z, k)
	goto M
H:
	if uint32(c) <= 31 {
		goto N
	}
	if uint32(c+128) <= 8 {
		goto O
	}
	if uint32(c-65536) <= 34 {
		goto P
	}
	if uint32(c-65792) <= 32 {
		goto Q
	}
	if uint32(c-66048) <= 13 {
		goto R
	}
	if uint32(c-66304) <= 21 {
		goto S
	}
	if uint32(c-66560) <= 8 {
		goto T
	}
	if c&-2 == 66816 {
		goto U
	}
	I = 9007263
V:
	f = I
c:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	Fn2456(m, g, c, 8577432, d)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto e
N:
	ap = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[35])))
	f = ap
	goto c
O:
	aq = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[36])))
	f = aq
	goto c
P:
	ar = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[37])))
	f = ar
	goto c
Q:
	as = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[38])))
	f = as
	goto c
R:
	at = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[39])))
	f = at
	goto c
S:
	au = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[40])))
	f = au
	goto c
T:
	av = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[41])))
	f = av
	goto c
U:
	aw = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[42])))
	I = aw
	goto V
}
func Fn2569(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, o, b, p, c, q, e, r, s, t, u, v, w, i, f, x int32
	var g, y, j, k, z, A, B, C, l, d, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R int32
	var S, T, n, U int64
	_, _, _, _, _, _, _, _ = r, t, v, A, D, J, O, Q
	h = 0
	o = m.G0
	b = o - 96
	m.G0 = b
	p = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = Fn11261(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	t = Fn11300(m, c, 8893144, 5, b+80)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn26720(m, b+16, e+4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(b)+20)))
	f = base.I32_extend16_s(i)
	if i&17 != 0 {
		g = h
		goto c
	}
	if f&2 != 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+32))
	g = x
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if f < 0 {
		goto f
	}
	j = f >> 5
g:
	k = Fn2370(m, g, j, b+12)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	A = Fn11300(m, c, 8894451, 2, b+80)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = m.G0
	l = 16
	d = C - l
	m.G0 = d
	D = Fn27771(m, d)
	a = m.M
	S = *(*int64)(unsafe.Add(a, uint32(d)))
	T = *(*int64)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + l
	n = 1000
	U = base.I64_div_s(T, n)
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+24))
	m.T0[F].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, e, base.F64_convert_i64_s(S*n+U), 0, b+8, b+4, b+12)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < H {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 4
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	J = Fn11300(m, c, 8480900, 9, b+80)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 4
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L + N
	O = Fn11300(m, c, 8480964, 13, b+80)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	Q = Fn26714(m, b+16)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		m.G0 = b + 96
		return c
	}
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	r = Fn11300(m, c, 8893144, 5, b+80)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
e:
	g = b + 22
	goto c
f:
	j = y
	goto g
}
func Fn2587(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, c, b, n, o, p, q, j, r, s, t, f, k, u, g, l int32
	var v, w, h, x, y, z, A, B, C, D, d, E, F, G, H, I int32
	var J, e, K, L, N, O, P int32
	var Q float64
	i = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	Fn2376(m, i)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	q = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(c+-48))) = c + -16
	*(*int32)(unsafe.Add(a, uint32(c+-44))) = c + -20
	*(*int32)(unsafe.Add(a, uint32(b))) = c + -32
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -9
	if p == 8 {
		goto d
	}
	j = 0
e:
	r = Fn9566(m, o, j, 8389322, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+32))
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	k = f - 16
	Fn2376(m, k)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if g == 0 {
		goto f
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+56))
	w = int32(*(*int8)(unsafe.Add(a, uint32(b)+55)))
	h = f - 12
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+24))
	m.T0[y].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, g, Q, w, c+-24, c+-28, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, _consts[44])) = A
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < B {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+48))
	d = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if E != 0 {
		goto h
	}
	Fn11806(m, d+8)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 4
	I = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if K != 0 {
		goto j
	}
	Fn11806(m, e+8)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 4
	P = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = P
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b - -64
	return
a:
	return
d:
	j = l0 + 16
	goto e
f:
	l = 0
	Fn11878(m, l, 8818437, l)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
g:
	Fn2384(m, k, 8480756)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	F = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9640(m, d, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto i
j:
	L = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn9640(m, e, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2776(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, r, e, f, s, c, t, u, v, w, g, d, x int32
	var y, z, A, B, C, h, i, D, E, j, F, k, G, l, H, I int32
	var n, J, K, L, N, O, P, Q int32
	var R, S, T int64
	o = m.G0
	b = o - 16
	m.G0 = b
	Fn2376(m, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto e
	}
	e = 0
	f = b + 8
	if f == e {
		d = e
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if s <= 0 {
		goto f
	}
	g = e
g:
	d = g
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[44])) = x
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < y {
		goto h
	}
	A = Fn26427(m, d, b+8)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < C {
		goto i
	}
	i = A
j:
	D = Fn11264(m, i)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	j = Fn26430(m, d, b+12, b+8)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	k = j
k:
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = Fn2370(m, k, G, b+8)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if l == 0 {
		goto d
	}
	Fn9596(m, l1, l)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	n = Fn26430(m, d, b+12, b+8)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if n != 0 {
		k = n
		goto k
	}
d:
	Fn26426(m, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[44])) = L
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if N <= 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11322(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	Fn2377(m, 0, 8515038)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
e:
	Fn9528(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
f:
	c = Fn25472(m, 36)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	u = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = u
	R = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = R
	S = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = S
	T = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(c))) = T
	v = Fn25383(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v
	g = c
	goto g
l:
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	d = 0
	goto c
h:
	Fn2377(m, 0, 8514994)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	i = h
	goto j
}
func Fn2824(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, w, b, x, g, y, h, z, e, A, B, i, j, C, k, l int32
	var n, o, D, f, p, E, q, c, F, G, H, I, J, K, L, N int32
	var O, P, Q, r, s, R, S, t, T, u, U, V, v, W, X int32
	d = 0
	w = m.G0
	b = w - 16
	m.G0 = b
	Fn2376(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	g = 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != g {
		goto e
	}
	e = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 6 {
		goto f
	}
	i = 1
	j = Fn9547(m, e, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if j != 0 {
		f = j
		goto c
	}
	k = e
	l = i
	n = 9
	o = 4
g:
	Fn9530(m, n, l, 0, o, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
c:
	p = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if 4096 <= uint32(p) {
		goto h
	}
	if p != 0 {
		goto i
	}
	q = 0
j:
	c = Fn26874(m, q, b+8)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[44])) = G
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < H {
		goto k
	}
	Fn26432(m, c, b+8)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[44])) = K
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < L {
		goto l
	}
	O = Fn26427(m, c, b+8)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < Q {
		goto m
	}
	s = O
n:
	R = Fn11264(m, s)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = R
	t = Fn26431(m, c, b+12, b+8)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if t != 0 {
		goto o
	}
d:
	Fn26426(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
e:
	h = 1
	Fn9529(m, h, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = d
	l = d
	n = g
	o = 0
	goto g
f:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	f = B
	goto c
h:
	Fn9538(m, 1, 8751287, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
i:
	q = f + 16
	goto j
k:
	Fn2377(m, 0, 8442712)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	Fn2377(m, 0, 8442738)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	s = r
	goto n
o:
	u = t
p:
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9598(m, l1, u, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	v = Fn26431(m, c, b+12, b+8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if v != 0 {
		u = v
		goto p
	}
	goto d
	goto d
}
func Fn2869(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, w, b, x, l, n, y, f, z, A, o, B, C, g, D, E int32
	var p, F, G, h, H, I, q, J, K, i, j, r, s, t, u, L int32
	var N, O, P, k, c, d, Q, v, R, S int32
	e = 0
	w = m.G0
	b = w - 16
	m.G0 = b
	Fn2376(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n&-2 != 2 {
		goto e
	}
	f = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 4 {
		goto f
	}
	o = 1
	B = Fn9553(m, f, b+12, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		i = f
		j = o
		goto c
	}
g:
	g = l0 - -64
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if D == 4 {
		goto h
	}
	p = 2
	F = Fn9553(m, g, b+8, p)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		i = g
		j = p
		goto c
	}
i:
	if n == 2 {
		goto b
	}
	h = l0 + 80
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if H == 4 {
		goto j
	}
	q = 3
	J = Fn9553(m, h, b+4, q)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto b
	}
	i = h
	j = q
c:
	r = i
	s = j
	t = 9
k:
	u = 0
	Fn9530(m, t, s, u, u, r)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
d:
	m.G0 = b + 16
	return
a:
	return
b:
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = Fn25778(m, N, O, P)
	a = m.M
	if k != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = 1
	Fn2377(m, 0, 8826015)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
e:
	Fn9529(m, 2, 3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	r = e
	s = e
	t = l
	goto k
f:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	goto g
h:
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	goto i
j:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	goto b
l:
	c = Fn28022(m, k)
	a = m.M
	d = Fn9490(m, c&-8+24)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	v = d + 16
	if c != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(c+v))) = uint8(R)
	goto d
m:
	base.MemoryCopy(m, v, k, c)
	goto n
}
func Fn3300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, i, e, n, f, g, h, j, o, k, p, q, r, s, w, t int32
	var u, c, d, v, b int32
	if uint32(l3) <= 128 {
		goto e
	}
	if uint32(l3-65377) <= 62 {
		goto f
	}
	l = 1
	if l3 == 165 {
		goto g
	}
	if l3 == 8722 {
		goto h
	}
	if l3 == 8254 {
		goto i
	}
	i = 255
	if 65510 < uint32(l3) {
		b = i
		goto a
	}
	if uint32(l3) <= 13261 {
		goto j
	}
	if uint32(l3) < 19968 {
		b = i
		goto a
	}
	if 40865 <= uint32(l3) {
		e = l3
		goto d
	}
	f = l3
	g = 25434208
	h = -39936
c:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(h+(g+f<<1)))))
	if 8835 < uint32(j) {
		goto k
	}
	o = 2
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(k+o) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = k + 1
	p = j & 65535
	if uint32(p) < 5828 {
		goto m
	}
	q = 193
n:
	r = 188
	s = base.I32_div_u_s(p, r)
	w = q + s
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(w)
	t = j - s*r
	if uint32(t&65535) < 63 {
		goto o
	}
	u = 65
p:
	c = o
	d = u + t
b:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(d)
	b = c
a:
	return base.I32_extend8_s(b)
e:
	c = 1
	d = l3
	goto b
f:
	c = 1
	d = l3 - -64
	goto b
g:
	c = l
	d = 92
	goto b
d:
	n = 255
	if uint32(e) < 63785 {
		b = n
		goto a
	}
	if e == 65510 {
		b = n
		goto a
	}
	f = e
	g = 25476016
	h = -127570
	goto c
h:
	e = 65293
	goto d
i:
	c = l
	d = 126
	goto b
j:
	if uint32(l3-167) < 939 {
		goto q
	}
	if uint32(l3) <= 8207 {
		b = i
		goto a
	}
	f = l3
	g = 25424096
	h = -16416
	goto c
q:
	f = l3
	g = 25422208
	h = -334
	goto c
k:
	return -1
l:
	return -2
m:
	q = 129
	goto n
o:
	u = 64
	goto p
}
func Fn3448(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, y, k, d, z, e, f, g, A, l, B, n, h, C, b, i int32
	var o, j, p, q, D, r, s, E, c, F, t, u, G, H, I, v int32
	var w, J, K int32
	var L, N int64
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if x == 0 {
		goto e
	}
f:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch d - 91 {
	case 0:
		goto g
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto a
	case 9:
		goto c
	default:
	}
	if d == 68 {
		goto c
	}
	if d != 45 {
		goto a
	}
	if l2-l1 <= 1 {
		goto h
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if z != 45 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2595
	return l1 + 2
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = y
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(k))) = l1
	L = *(*int64)(unsafe.Add(a, uint32(l0)+84))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = L
	goto f
a:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if I == 1 {
		goto i
	}
j:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3119(m, J, l1, 18)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2577
	return l1
g:
	if l2-l1 <= 6 {
		goto k
	}
	C = Fn28009(m, 9007799, l1, 7)
	a = m.M
	if base.B2i32(C == 0) == 0 {
		goto a
	}
	b = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if i == b {
		c = b
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)+16))
	j = *(*int32)(unsafe.Add(a, uint32(o)+8))
	p = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if j == 1 {
		goto l
	}
	q = 0
m:
	if q == 0 {
		goto n
	}
	s = p
o:
	E = *(*int32)(unsafe.Add(a, uint32(s)+12))
	c = E
b:
	if c&-3 != 0 {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3119(m, G, l1, 4)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2577
	return l1
c:
	if l2-l1 <= 6 {
		goto q
	}
	e = 8808462
	f = l1
	g = 6
r:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[49]))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[49]))))
	if l != n {
		goto s
	}
	h = 1
	if g != 0 {
		e = e + h
		f = f + h
		g = g - h
		goto r
	}
s:
	if base.B2i32(l == n) == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2597
	return l1 + 7
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2594
	return l1 + 1
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2596
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 8808462
	return l1
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2598
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 9007799
	return l1
l:
	q = p
	goto m
n:
	if j == 0 {
		c = b
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	r = *(*int32)(unsafe.Add(a, uint32(D+j<<2-4)))
	if r == 0 {
		c = b
		goto b
	}
	s = r
	goto o
p:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = F
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	u = l1 + 7
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	N = *(*int64)(unsafe.Add(a, uint32(l0)+84))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2599
	return u
d:
	return 0
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	goto j
}
func Fn3734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, h, t, u, i, v, o, e, j, f, p, I, w, x, J, K int32
	var y, z, A, B, C, b, k, g, D, c, d, l, q, E, F, G int32
	var H, r, n int32
	s = base.B2i32(l3 != 0)
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = h + t
	i = u - 1
	if t < 2 {
		goto d
	}
	if l3 == 0 {
		goto e
	}
	v = l2 + l3<<2
	o = l2
	e = h
f:
	j = e + 1
	f = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	p = f & 255
	if 0 <= f {
		goto g
	}
	if uint32((f+95)&255) <= 62 {
		goto h
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	w = e + 2
	x = 1
	J = int32(*(*uint16)(unsafe.Add(a, uint32(I<<(uint(x)%32))+uint32(_consts[50]))))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(p<<(uint(x)%32))+uint32(_consts[51]))))
	y = J + K
	if uint32(y) <= 7807 {
		goto i
	}
	if f&-33 == -128 {
		goto j
	}
	B = w
k:
	if 4294967279 < uint32(f) {
		goto l
	}
	C = B
m:
	b = C
	k = -1
a:
	*(*int32)(unsafe.Add(a, uint32(o))) = k
	g = o + 4
	D = base.B2i32(uint32(g) < uint32(v))
	if uint32(i) <= uint32(b) {
		c = g
		d = b
		l = D
		goto b
	}
	if uint32(g) < uint32(v) {
		o = g
		e = b
		goto f
	}
	c = g
	d = b
	l = D
b:
	if d != i {
		goto n
	}
	if l == 0 {
		goto o
	}
	q = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	E = 255
	F = q & E
	if 63 <= uint32((q+95)&E) {
		goto p
	}
	G = F + 65216
q:
	if q < 0 {
		goto r
	}
	H = F
s:
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	r = c + 4
	n = u
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	*(*int32)(unsafe.Add(a, uint32(l1))) = i - n + 1
	return (r - l2) >> 2
d:
	c = l2
	d = h
	l = s
	goto b
e:
	c = l2
	d = h
	l = s
	goto b
g:
	b = j
	k = p
	goto a
h:
	b = j
	k = p + 65216
	goto a
i:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[52]))))
	if z != 0 {
		goto t
	}
	A = -1
u:
	b = w
	k = A
	goto a
t:
	A = z
	goto u
j:
	B = j
	goto k
l:
	C = j
	goto m
n:
	r = c
	n = d
	goto c
o:
	r = c
	n = d
	goto c
p:
	G = -1
	goto q
r:
	H = G
	goto s
}
func Fn3810(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, d, k, l, z, A, c, B, C, n, D, e, o, E, g, p int32
	var q, h, F, G, H, I, r, J, K, L, N, f, i, s, t, u int32
	var v, j, w, O, P, Q, R, x, S, T, U, V, b int32
	y = m.G0
	d = y - 256
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(l0) <= 127 {
		goto e
	}
	c = -1
	B = m.T0[l].(func(*base.Module, int32, int32) int32)(m, 38, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B < 0 {
		b = c
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[53]))
	if n == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[54]))
	if D != l0 {
		goto f
	}
	g = n
g:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if p == 0 {
		goto d
	}
	q = p
	h = g + 1
h:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, base.I32_extend8_s(q), F)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H < 0 {
		b = c
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if r != 0 {
		q = r
		h = h + 1
		goto h
	}
d:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	U = m.T0[T].(func(*base.Module, int32, int32) int32)(m, 59, S)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U < 0 {
		b = c
		goto b
	}
i:
	b = 0
b:
	m.G0 = d + 256
	return b
e:
	z = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if 0 <= z {
		goto i
	}
	b = -1
	goto b
a:
	return 0
c:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	L = m.T0[K].(func(*base.Module, int32, int32) int32)(m, 35, J)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L < 0 {
		b = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+252)) = 0
	f = l0
	i = d + 256
j:
	s = 10
	t = base.I32_div_u_s(f, s)
	u = int32(*(*int8)(unsafe.Add(a, uint32(f-t*s)+uint32(_consts[55]))))
	*(*int32)(unsafe.Add(a, uint32(i-8))) = u
	v = i - 4
	if 9 < uint32(f) {
		f = t
		i = v
		goto j
	}
	j = v
	w = u
k:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Q = m.T0[P].(func(*base.Module, int32, int32) int32)(m, w, O)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q < 0 {
		b = c
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if x != 0 {
		j = j + 4
		w = x
		goto k
	}
	goto d
f:
	e = 22054460
l:
	o = *(*int32)(unsafe.Add(a, uint32(e-4)))
	if o == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if l0 != E {
		e = e + 8
		goto l
	}
	g = o
	goto g
}
func Fn3879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, h, n, p, j, q, d, b, r, y, s, t, u, z, v, w int32
	var e, g, x, f, c, k, i, l int32
	o = base.B2i32(1 < uint32(l3))
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = n & -2
	j = h + p
	if p == 0 {
		goto e
	}
	if uint32(l3) < 2 {
		f = h
		c = l2
		k = o
		goto a
	}
	q = l2 + l3<<2 - 4
	d = h
	b = l2
f:
	r = d + 2
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	t = y | s<<8
	switch s&252 - 216 {
	case 0:
		goto g
	default:
	case 4:
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = t
h:
	e = b + 4
	g = r
d:
	x = base.B2i32(uint32(e) < uint32(q))
	if uint32(j) <= uint32(g) {
		f = g
		c = e
		k = x
		goto a
	}
	if uint32(e) < uint32(q) {
		d = g
		b = e
		goto f
	}
	f = g
	c = e
	k = x
a:
	if f != j {
		i = f
		l = c
		goto c
	}
	if n&1 == 0 {
		i = f
		l = c
		goto c
	}
	if k == 0 {
		i = f
		l = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	i = j + 1
	l = c + 4
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + n - i
	return (l - l2) >> 2
e:
	f = h
	c = l2
	k = o
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	goto h
g:
	if uint32(j) <= uint32(r) {
		goto b
	}
	u = d + 4
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	w = z | v<<8
	switch v&252 - 216 {
	case 0:
		goto b
	default:
	case 4:
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	e = b + 8
	g = u
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = t<<10&1047552 | w&1023 + 65536
	e = b + 4
	g = u
	goto d
}
func Fn3880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, h, n, p, j, q, d, b, r, y, s, t, u, z, v, w int32
	var e, g, x, f, c, k, i, l int32
	o = base.B2i32(1 < uint32(l3))
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = n & -2
	j = h + p
	if p == 0 {
		goto e
	}
	if uint32(l3) < 2 {
		f = h
		c = l2
		k = o
		goto a
	}
	q = l2 + l3<<2 - 4
	d = h
	b = l2
f:
	r = d + 2
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	t = y | s<<8
	switch s&252 - 216 {
	case 0:
		goto g
	default:
	case 4:
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = t
h:
	e = b + 4
	g = r
d:
	x = base.B2i32(uint32(e) < uint32(q))
	if uint32(j) <= uint32(g) {
		f = g
		c = e
		k = x
		goto a
	}
	if uint32(e) < uint32(q) {
		d = g
		b = e
		goto f
	}
	f = g
	c = e
	k = x
a:
	if f != j {
		i = f
		l = c
		goto c
	}
	if n&1 == 0 {
		i = f
		l = c
		goto c
	}
	if k == 0 {
		i = f
		l = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	i = j + 1
	l = c + 4
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + n - i
	return (l - l2) >> 2
e:
	f = h
	c = l2
	k = o
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	goto h
g:
	if uint32(j) <= uint32(r) {
		goto b
	}
	u = d + 4
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	w = z | v<<8
	switch v&252 - 216 {
	case 0:
		goto b
	default:
	case 4:
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	e = b + 8
	g = u
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = t<<10&1047552 | w&1023 + 65536
	e = b + 4
	g = u
	goto d
}
func Fn4147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, H, r, e, I, c, s, J, t, u, K, L, f, v, N, w int32
	var g, b, O, h, i, P, j, k, l, x, y, z, n, A, o, Q int32
	var R, B, S, C, p, D, T, d, U, E, F, G int32
	q = 0
	if l2 == q {
		c = q
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if H != 1 {
		c = l3
		goto b
	}
	r = l3
d:
	e = *(*int32)(unsafe.Add(a, uint32(r)+12))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if I != 0 {
		r = e
		goto d
	}
	c = e
b:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if s == 0 {
		goto e
	}
	u = s
f:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, _consts[56]))
	f = L ^ u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = base.I32_rem_u_s(f, v)
	w = K + N<<2
	g = *(*int32)(unsafe.Add(a, uint32(w)))
	if g != 0 {
		goto g
	}
h:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if v != p {
		goto i
	}
	G = 0
j:
	return G
e:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = Fn11775(m, l1+16, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	u = t
	goto f
g:
	b = g
k:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if O != f {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l1 != h {
		goto l
	}
m:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if Q == 1 {
		goto n
	}
	if c != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	return b
a:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if C != 0 {
		b = C
		goto k
	}
	goto h
l:
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i != P {
		goto a
	}
	j = 0
	if i == j {
		o = j
		goto c
	}
	k = h + 16
	l = l1 + 16
	x = i
p:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if y == z {
		goto q
	}
	o = y - z
c:
	if o != 0 {
		goto a
	}
	goto m
q:
	n = 1
	A = x - n
	if A != 0 {
		k = k + n
		l = l + n
		x = A
		goto p
	}
	o = j
	goto c
n:
	if c == 0 {
		R = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(R)+12)) = l3
		return b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	return b
o:
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = S - B
	return b
i:
	D = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p + D
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = T + p*20
	if l2 == 0 {
		goto r
	}
	E = c
	F = D
s:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(w))) = d
	G = d
	goto j
r:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = U + 1
	E = l3
	F = 0
	goto s
}
func Fn4575(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, D, d, E, e, p, k, b, f, F, q, G, l, n, r, s int32
	var t, g, u, h, v, H, i, w, I, x, J, K, y, z, L, N int32
	var O, P, A, Q, B, R, c, S, C, T, U, V, j, W, X int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(o) {
		goto g
	}
	if o == 0 {
		goto d
	}
	e = l0 + 48
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if p == 8 {
		goto h
	}
	y = p
i:
	if y&255 == 1 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, _consts[57]))
	if z == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(z)+4))
	Fn9530(m, 4, 1, N+16, 0, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return
g:
	Fn9529(m, 0, 1)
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
		return
	}
a:
	return
k:
	j = *(*int32)(unsafe.Add(a, _consts[58]))
	if j == 0 {
		goto e
	}
	if j != i {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = W - 1
	*(*int32)(unsafe.Add(a, _consts[58])) = 0
e:
	Fn4568(m, w)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
d:
	P = *(*int32)(unsafe.Add(a, _consts[58]))
	A = 0
	Fn8929(m, A, 8192, 8911708, A)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto l
	}
	c = *(*int32)(unsafe.Add(a, _consts[58]))
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	C = S - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C == 0 {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if U&-1008 != 0 {
		goto b
	}
	Fn11215(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[58])) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
h:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	b = *(*int32)(unsafe.Add(a, _consts[57]))
	if b == 0 {
		i = k
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if f == b {
		i = k
		goto f
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if F&1 != 0 {
		goto n
	}
	t = f
o:
	g = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = base.B2i32(g == b)
	if g == b {
		h = u
		goto c
	}
	if g != 0 {
		t = g
		goto o
	}
	h = u
c:
	v = h
p:
	if v == 0 {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	i = H
f:
	w = i - 16
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if I != 0 {
		goto k
	}
	x = 0
	Fn11878(m, x, 8916859, x)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return
q:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	y = K
	goto i
n:
	q = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if q == 0 {
		goto r
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+288))
	l = G
	n = q - 1
s:
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	s = base.B2i32(r == b)
	if r == b {
		h = s
		goto c
	}
	if n != 0 {
		l = l + 4
		n = n - 1
		goto s
	}
	h = s
	goto c
r:
	v = 0
	goto p
j:
	Fn9530(m, 9, 1, 0, 19, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return
l:
	B = 0
	Fn11878(m, B, 8479709, B)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return
m:
	Fn11600(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4652(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, c, F, t, G, g, H, h, b, I, J, i, K, u, L, n int32
	var o, v, w, x, j, y, k, z, N, p, O, P, Q, q, R, S int32
	var T, U, A, V, W, r, B, s, C, l, X, d, e, f, Y, D int32
	var Z int32
	E = m.G0
	c = E - 16
	m.G0 = c
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F != 2 {
		goto g
	}
	h = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[59]))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 8 {
		goto h
	}
	p = b
i:
	if p == 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Fn9530(m, 3, 1, P+16, 0, h)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	return
g:
	t = 2
	Fn9529(m, t, t)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	g = 0
	Fn9530(m, 1, g, g, g, g)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		goto a
	}
b:
	return
c:
	q = l0 - -64
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if R == 4 {
		goto k
	}
	T = Fn9553(m, q, c+12, 2)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T != 0 {
		goto e
	}
	A = 0
	Fn9530(m, 9, 2, A, A, q)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	goto a
h:
	if b == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if i == b {
		goto c
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if K&1 != 0 {
		goto l
	}
	x = i
m:
	j = *(*int32)(unsafe.Add(a, uint32(x)+8))
	y = base.B2i32(j == b)
	if j == b {
		k = y
		goto d
	}
	if j != 0 {
		x = j
		goto m
	}
	k = y
d:
	z = k
n:
	if z != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, _consts[59]))
	p = N
	goto i
l:
	u = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if u == 0 {
		goto o
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)+288))
	n = L
	o = u - 1
p:
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	w = base.B2i32(v == b)
	if v == b {
		k = w
		goto d
	}
	if o != 0 {
		n = n + 4
		o = o - 1
		goto p
	}
	k = w
	goto d
o:
	z = 0
	goto n
j:
	Fn9530(m, 9, 1, 0, 18, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	goto a
e:
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	r = *(*int32)(unsafe.Add(a, uint32(W-12)))
	if r == 0 {
		goto q
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if B&127 != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
k:
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S
	goto e
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
r:
	s = 0
	if r == s {
		d = s
		goto f
	}
	C = r + 132
s:
	l = *(*int32)(unsafe.Add(a, uint32(C)))
	if l == 0 {
		d = s
		goto f
	}
	X = int32(*(*int8)(unsafe.Add(a, uint32(l)+4)))
	if B != X {
		C = l
		goto s
	}
	d = l + 5
f:
	if d == 0 {
		goto t
	}
	e = Fn28022(m, d)
	a = m.M
	f = Fn9490(m, e&-8+24)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	D = f + 16
	if e != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(e+D))) = uint8(Z)
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
u:
	base.MemoryCopy(m, D, d, e)
	goto v
}
func Fn4657(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, d, F, p, G, e, H, f, b, I, j, g, J, q, K, k int32
	var l, r, s, t, h, u, i, v, L, n, c, w, N, O, o, P int32
	var Q, R, S, T, x, U, V, W, X, Y, y, z, Z, A, aa, B int32
	var ab, C, ac, ad, ae, af, D, ag int32
	_ = V
	E = m.G0
	d = E - 272
	m.G0 = d
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F != 1 {
		goto f
	}
	f = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[57]))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 8 {
		goto g
	}
	o = b
h:
	if o == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Fn9530(m, 3, 1, Q+16, 0, f)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	m.G0 = d + 272
	return
f:
	p = 1
	Fn9529(m, p, p)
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
		goto b
	}
a:
	return
j:
	S = Fn27191(m, c, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto k
	}
	if l2 == 1 {
		goto l
	}
	z = Fn27103(m, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	A = Fn27104(m, z, d+16)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if A != 0 {
		goto m
	}
	B = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
	if A == 0 {
		goto o
	}
c:
	C = Fn27163(m, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if C != 0 {
		goto p
	}
	Fn28045(m, z)
	a = m.M
q:
	ae = Fn27191(m, c, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto b
	}
	D = 0
	Fn8929(m, D, 8, 8854391, D)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
g:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if b == 0 {
		n = j
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if g == b {
		n = j
		goto e
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if J&1 != 0 {
		goto r
	}
	t = g
s:
	h = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = base.B2i32(h == b)
	if h == b {
		i = u
		goto d
	}
	if h != 0 {
		t = h
		goto s
	}
	i = u
d:
	v = i
t:
	if v == 0 {
		goto u
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	n = L
e:
	c = *(*int32)(unsafe.Add(a, uint32(n-16)))
	if c != 0 {
		goto j
	}
	w = 0
	Fn11878(m, w, 8916859, w)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
u:
	O = *(*int32)(unsafe.Add(a, _consts[57]))
	o = O
	goto h
r:
	q = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if q == 0 {
		goto v
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)+288))
	k = K
	l = q - 1
w:
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	s = base.B2i32(r == b)
	if r == b {
		i = s
		goto d
	}
	if l != 0 {
		k = k + 4
		l = l - 1
		goto w
	}
	i = s
	goto d
v:
	v = 0
	goto t
i:
	Fn9530(m, 9, 1, 0, 18, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
k:
	x = 0
	Fn8929(m, x, 8, 8854349, x)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	V = Fn27161(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn27162(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto x
	}
	y = 2
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	goto q
x:
	y = 3
	goto y
m:
	B = 3
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 16
	Fn11872(m, 2, 8569828, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto c
p:
	Fn27143(m, C)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5431(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, v, b, w, h, x, f, y, z, i, j, A, k, l, B, d int32
	var C, D, g, E, F, G, c, n, H, I, J, K, o, L, p, N int32
	var O, P, q, r, s, t, Q, u int32
	e = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != 3 {
		goto e
	}
	f = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == 6 {
		goto f
	}
	i = 1
	j = Fn9547(m, f, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if j != 0 {
		k = j
		goto d
	}
	q = 9
	r = 4
	s = f
	t = i
g:
	Fn9530(m, q, t, 0, r, s)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	u = -1
h:
	m.G0 = b + 32
	return u
e:
	h = 3
	Fn9529(m, h, h)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		q = 1
		r = 0
		s = e
		t = e
		goto g
	}
a:
	return 0
d:
	l = l0 + 80
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch B - 6 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	g = 0
	Fn8929(m, g, 2, 8413914, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = g
b:
	n = 8
	Fn5445(m, b+n, 3, 9053835, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn5486(m, b+8, k, l1, l4)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn5483(m, b+8, l0 - -64, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn5484(m, b+8, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o&64 != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	p = L - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto c
	}
	if o&128 != 0 {
		goto k
	}
	Fn9443(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = O
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = P
	u = 0
	goto h
f:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	k = z
	goto d
j:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn2934(m, b+24, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c = G
	goto b
i:
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if C&64 != 0 {
		c = d
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = D + 1
	c = d
	goto b
k:
	Fn28045(m, c)
	a = m.M
	goto c
}
func Fn5592(m *base.Module, l0 int32) {
	a := m.M
	var g, h, v, w, x, y, z, d, e, i, A, f, B, j, C, k int32
	var D, E, F, c, l, G, n, H, o, I, J, K, L, N, O, p int32
	var P, q, Q, R, S, r, T, s, U, V, b, t, W, u, X, Y int32
	var Z, aa, ab, ac int32
	g = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if h != 0 {
		goto g
	}
h:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < z {
		goto i
	}
j:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn9443(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn9443(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if O == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	q = P - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn11804(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
d:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+49)))
	if S == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	s = T - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn11804(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
e:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if b == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t&64 != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	u = W - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		goto b
	}
	if t&128 != 0 {
		goto k
	}
	Fn9443(m, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	Fn11320(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	Fn9487(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn9443(m, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	return
g:
	v = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Fn9443(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn9443(m, x)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		goto h
	}
a:
	return
i:
	d = 0
	e = g
	i = g
l:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = A + d
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f+9))))
	if B == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	k = C - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn11804(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
f:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(F+e)))
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l&64 != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	n = G - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		goto c
	}
	if l&128 != 0 {
		goto m
	}
	Fn9443(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	o = i + 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o < I {
		d = d + 16
		e = e + 4
		i = o
		goto l
	}
	goto j
m:
	Fn28045(m, c)
	a = m.M
	goto c
k:
	Fn28045(m, b)
	a = m.M
	goto b
}
func Fn5979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, c, i, r, s, t, j, f, u, v, w, x, y, z, A int32
	var B, k, C, D, l, E, F, G, d, e, H, g, I, n, J, K int32
	var L, N, O, P, Q, R, S int32
	var h, o, p, T int64
	_, _ = y, O
	q = m.G0
	b = q - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[60])))
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = *(*int32)(unsafe.Add(a, uint32(i)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = r
	s = *(*int32)(unsafe.Add(a, uint32(i)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[61])))
	if t != 42 {
		goto c
	}
	h = *(*int64)(unsafe.Add(a, uint32(l2)+uint32(_consts[62])))
	if h == -1 {
		goto c
	}
	if h == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)))
	o = h
e:
	f = Fn5463(m, c, b+28)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if f != 0 {
		goto f
	}
	Fn9593(m, j, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
g:
	p = o - 1
	if p != 0 {
		o = p
		goto e
	}
b:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+8)))
	if E != 0 {
		goto h
	}
i:
	Fn9443(m, l3)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.G0 = b + 32
	return
c:
	k = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = k - 1
	if k == 0 {
		goto b
	}
j:
	C = *(*int32)(unsafe.Add(a, uint32(l3)))
	Fn9593(m, C, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = l - 1
	if l != 0 {
		goto j
	}
	goto b
a:
	return
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn5464(m, c, f, v, b+8)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	y = Fn11308(m, x, b+8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn9443(m, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto g
h:
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F)+120)))
	if G != 1 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[63])))
	N = *(*int32)(unsafe.Add(a, uint32(l3)))
	O = Fn11308(m, L, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
d:
	Q = *(*int32)(unsafe.Add(a, uint32(l3)))
	Fn9443(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto i
k:
	d = *(*int32)(unsafe.Add(a, uint32(l3)))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if H != 10 {
		goto l
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 != 0 {
		goto m
	}
n:
	Fn11805(m, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto d
l:
	T = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	goto d
m:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
	goto n
}
func Fn6012(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, c, s, t, u, i, j, v, w, k, x, y, h, z, A, b int32
	var d, B, C, D, e, E, F, f, G, l, n, o, p, H, I, J int32
	var g, K, q int32
	r = m.G0
	c = r - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(u-16)))
	if i == 0 {
		goto f
	}
	Fn6013(m, c+8, i, 0, 9357320)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h != 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	g = J
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	K = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if K&64 != 0 {
		goto h
	}
	q = 262
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
c:
	m.G0 = c + 16
	return
e:
	Fn9528(m)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto c
	}
a:
	return
f:
	j = *(*int32)(unsafe.Add(a, _consts[64]))
	if j != 0 {
		goto j
	}
k:
	k = 0
	Fn11878(m, k, 8491231, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
j:
	v = *(*int32)(unsafe.Add(a, uint32(j)+16))
	w = *(*int32)(unsafe.Add(a, _consts[65]))
	if v == w {
		goto c
	}
	goto k
g:
	z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(h+z)+16)) = uint8(A)
	b = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(B) <= uint32(d) {
		goto l
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if C&64 != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if D != 1 {
		goto d
	}
	e = Fn9495(m, b, 1, d, 24)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = F & -513
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	g = e
	goto b
l:
	g = b
	goto b
d:
	f = Fn9490(m, d&-8+24)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(d) < uint32(l) {
		goto m
	}
	n = l
n:
	o = n + 1
	if o != 0 {
		goto o
	}
p:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if H&64 == 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	g = f
	goto b
m:
	n = d
	goto n
o:
	p = 16
	base.MemoryCopy(m, f+p, b+p, o)
	goto p
q:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = I - 1
	goto r
h:
	q = 6
	goto i
}
func Fn6156(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, s, b, K, d, t, L, N, u, O, P, Q, R, S, v, T int32
	var w, x, U, V, e, c, y, W, X, k, l, Y, z, n, A, f int32
	var g, Z, B, aa, ab, C, o, D, p, h, q, i, ac, ad, ae, r int32
	var af, E, F, ag, ah, G, H, ai, j, aj, ak, I int32
	_, _ = W, ad
	J = m.G0
	s = 16
	b = J - s
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(K-s)))
	if d == 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	Q = Fn9565(m, P, 9053415, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == -1 {
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if S&1 == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+176))
	if v == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, _consts[66]))
	w = *(*int32)(unsafe.Add(a, uint32(T+v)))
	if w != 0 {
		goto i
	}
j:
	U = Fn9568(m, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	e = U
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y == 0 {
		goto k
	}
	k = y
l:
	l = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l+(Y|k)<<2)))
	if z == -1 {
		goto m
	}
	n = z + l
	A = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if A == c {
		p = n
		goto f
	}
	f = n
	g = A
n:
	Z = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if Z != k {
		goto c
	}
	if g == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if B != aa {
		goto c
	}
	ab = Fn28009(m, g+16, c+16, B)
	a = m.M
	if ab == 0 {
		p = f
		goto f
	}
c:
	C = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if C == -1 {
		goto o
	}
	o = C + l
	D = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if D != c {
		f = o
		g = D
		goto n
	}
	p = o
f:
	h = p
g:
	if h == 0 {
		goto p
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ac = *(*int32)(unsafe.Add(a, _consts[67]))
	ad = Fn9574(m, l1, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(r-8))) = 7
	*(*int32)(unsafe.Add(a, uint32(r-16))) = q
	af = *(*int32)(unsafe.Add(a, uint32(q)+24))
	*(*int32)(unsafe.Add(a, uint32(r-12))) = af
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = i
	F = 6
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ag&64 != 0 {
		goto q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ah + 1
	G = 262
r:
	*(*int32)(unsafe.Add(a, uint32(E)+40)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(q)+24))
	j = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	*(*int32)(unsafe.Add(a, uint32(H)+48)) = j
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aj&64 != 0 {
		goto s
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ak + 1
	I = 262
t:
	*(*int32)(unsafe.Add(a, uint32(H)+56)) = I
b:
	m.G0 = b + 16
	return
h:
	t = *(*int32)(unsafe.Add(a, _consts[64]))
	if t != 0 {
		goto u
	}
v:
	u = 0
	Fn11878(m, u, 8491231, u)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
u:
	L = *(*int32)(unsafe.Add(a, uint32(t)+16))
	N = *(*int32)(unsafe.Add(a, _consts[65]))
	if L == N {
		goto b
	}
	goto v
a:
	return
d:
	e = d + 132
	goto e
i:
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if x != 0 {
		e = x
		goto e
	}
	goto j
k:
	W = Fn11774(m, c)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = X
	goto l
m:
	h = 0
	goto g
o:
	h = 0
	goto g
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
q:
	G = F
	goto r
s:
	I = F
	goto t
}
func Fn6300(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, u, b, c, h, i, v, w, x, y, j, z, A, k, B, C int32
	var D, l, n, d, o, E, F, G, H, I, J, K, p, L, N, q int32
	var r, e, s, t, O, f, P, Q int32
	var R int64
	_ = C
	g = 0
	u = m.G0
	b = u - 192
	m.G0 = b
	c = g
	h = -1
	i = g
d:
	if h != 1 {
		goto e
	}
	d = c
	o = i
f:
	if o == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[68])) = 1
	*(*int32)(unsafe.Add(a, _consts[69])) = d
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d
	Fn11862(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 192
	return
a:
	N = int32(m.ExcTag)
	R = int64(m.ExcVals[0])
	m.ExcPending = 0
	if N == 0 {
		goto h
	}
	m.ExcPending = 1
i:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 180
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 184
	w = Fn9565(m, v, 9041110, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[68]))
	if y != 2 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, _consts[70]))
	if A == 0 {
		goto k
	}
	C = 25638312
	D = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, _consts[69])) = b + 16
	l = b + 16
	n = b + 12
	if n == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	d = D
	o = 0
	goto f
j:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	j = 0
	Fn11878(m, j, 8776714, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	k = 0
	Fn11878(m, k, 8604912, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
l:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d
	E = *(*int32)(unsafe.Add(a, uint32(b)+184))
	F = *(*int32)(unsafe.Add(a, uint32(b)+180))
	G = *(*int32)(unsafe.Add(a, _consts[70]))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, 25551652, E, F)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[69])) = d
	if I != 0 {
		goto m
	}
	K = 1
	*(*uint8)(unsafe.Add(a, _consts[71])) = uint8(K)
	p = 3
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	goto b
m:
	p = 2
	goto n
h:
	q = int32(R)
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(q+4)))
	e = *(*int32)(unsafe.Add(a, uint32(q)))
	s = b + 12
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if t == 0 {
		goto c
	}
	if s == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if O == s {
		goto o
	}
	f = 0
p:
	if f != 0 {
		goto q
	}
	Fn12165(m, e, r)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	f = t
	goto p
q:
	P = *(*int32)(unsafe.Add(a, uint32(b)+188))
	c = P
	h = f
	i = r
	goto d
}
func Fn6504(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, d, s, t, u, v, w, x, y, z, c, A, h, i, B, g int32
	var e, C, k, b, D, E, l, F, G, H, n, f, j, o, p, I int32
	var J, K, L int32
	var q, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int64
	var ac int64
	r = m.G0
	d = r - 16
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	t = Fn9565(m, s, 8580701, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if x != 32 {
		goto d
	}
	c = Fn9473(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 412316860416
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	h = c + 80
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = m.G0
	g = B - 160
	m.G0 = g
	e = c + 16
	C = m.G0
	k = 208
	b = C - k
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	N = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	O = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	P = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	R = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	S = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	T = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	U = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	Fn27422(m, b, i, 32)
	a = m.M
	Fn27424(m, b, e)
	a = m.M
	m.G0 = b + k
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	E = D & 248
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(E)
	l = c + 47
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	G = F&63 | 64
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(G)
	Fn27495(m, g, e)
	a = m.M
	H = m.G0
	n = 176
	f = H - n
	m.G0 = f
	j = f + 96
	Fn27481(m, j, g+80)
	a = m.M
	o = f + 48
	Fn27483(m, o, g, j)
	a = m.M
	Fn27483(m, f, g+40, j)
	a = m.M
	Fn27480(m, h, f)
	a = m.M
	Fn27480(m, f+144, o)
	a = m.M
	p = c + 111
	I = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f)+144)))
	K = I ^ J<<7
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(K)
	m.G0 = f + n
	V = *(*int64)(unsafe.Add(a, uint32(i)))
	W = *(*int64)(unsafe.Add(a, uint32(i)+8))
	X = *(*int64)(unsafe.Add(a, uint32(i)+16))
	Y = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = X
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(e))) = V
	Z = *(*int64)(unsafe.Add(a, uint32(h)))
	aa = *(*int64)(unsafe.Add(a, uint32(h)+8))
	ab = *(*int64)(unsafe.Add(a, uint32(h)+16))
	ac = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(c+72))) = ac
	*(*int64)(unsafe.Add(a, uint32(c+64))) = ab
	*(*int64)(unsafe.Add(a, uint32(c+56))) = aa
	*(*int64)(unsafe.Add(a, uint32(c+48))) = Z
	m.G0 = g + 160
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(L)
b:
	m.G0 = d + 16
	return
a:
	return
c:
	v = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn6481(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
d:
	y = *(*int32)(unsafe.Add(a, _consts[80]))
	Fn9541(m, y, 1, 8750050, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6514(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aw, b, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, z, i, aI int32
	var T, U, aJ, k, d, aK, c, V, aL, W, aM, X, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, aW, A, B, n, o, p, q, Y, C, Z, aa int32
	var ab, ac, D, ad, ae, af, ag, e, r, f, E, g, ah, s, F, ai int32
	var h, G, t, H, u, I, J, aj, ak, K, al, L, N, v, O, am int32
	var an, P, w, x, ao, ap, Q, R, S, aq, ar, as, at, au, aX, aY int32
	var l, j, aZ, y, a0, a1, a2, av, a3, a4, a5, a6, a7 int32
	var a8 int64
	_ = a5
	aw = m.G0
	b = aw - 48
	m.G0 = b
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 40
	ay = Fn9565(m, ax, 8509706, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == -1 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aC != 24 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aF != 32 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	i = Fn9490(m, z&-8+24)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	T = 16
	U = i + T
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a8 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	k = *(*int32)(unsafe.Add(a, uint32(b)+36))
	d = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aK = m.G0
	c = aK - 32
	m.G0 = c
	V = 12
	aL = *(*int32)(unsafe.Add(a, uint32(k+V)))
	W = 8
	aM = *(*int32)(unsafe.Add(a, uint32(k+W)))
	X = 4
	aN = *(*int32)(unsafe.Add(a, uint32(k+X)))
	aO = *(*int32)(unsafe.Add(a, uint32(d+28)))
	aP = *(*int32)(unsafe.Add(a, uint32(d+24)))
	aQ = *(*int32)(unsafe.Add(a, uint32(d+20)))
	aR = *(*int32)(unsafe.Add(a, uint32(d+T)))
	aS = *(*int32)(unsafe.Add(a, uint32(d+V)))
	aT = *(*int32)(unsafe.Add(a, uint32(d+W)))
	aU = *(*int32)(unsafe.Add(a, uint32(d+X)))
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	A = aV
	B = aW
	n = 1797285236
	o = 2036477234
	p = 857760878
	q = 1634760805
	Y = aN
	C = aR
	Z = aM
	aa = aS
	ab = aT
	ac = aU
	D = aQ
	ad = aL
	ae = aP
	af = aO
	ag = 22
f:
	e = 7
	r = base.I32_rotl(q+D, e) ^ aa
	f = 9
	E = base.I32_rotl(r+q, f) ^ Z
	g = 13
	ah = base.I32_rotl(E+r, g) ^ D
	s = base.I32_rotl(n+C, e) ^ ab
	F = base.I32_rotl(s+n, f) ^ Y
	ai = base.I32_rotl(F+s, g) ^ C
	h = 18
	G = base.I32_rotl(ai+F, h) ^ n
	t = af ^ base.I32_rotl(A+o, e)
	H = ah ^ base.I32_rotl(G+t, e)
	u = ad ^ base.I32_rotl(B+p, e)
	I = ae ^ base.I32_rotl(u+p, f)
	J = base.I32_rotl(H+G, f) ^ I
	aj = base.I32_rotl(J+H, g) ^ t
	ak = base.I32_rotl(aj+J, h) ^ G
	K = base.I32_rotl(o+t, f) ^ ac
	al = base.I32_rotl(t+K, g) ^ A
	L = base.I32_rotl(al+K, h) ^ o
	N = base.I32_rotl(L+u, e) ^ ai
	v = base.I32_rotl(N+L, f) ^ E
	O = base.I32_rotl(v+N, g) ^ u
	am = base.I32_rotl(O+v, h) ^ L
	an = base.I32_rotl(u+I, g) ^ B
	P = base.I32_rotl(I+an, h) ^ p
	w = base.I32_rotl(P+r, e) ^ al
	x = base.I32_rotl(w+P, f) ^ F
	ao = base.I32_rotl(x+w, g) ^ r
	ap = base.I32_rotl(ao+x, h) ^ P
	Q = base.I32_rotl(E+ah, h) ^ q
	R = base.I32_rotl(Q+s, e) ^ an
	S = base.I32_rotl(R+Q, f) ^ K
	aq = base.I32_rotl(S+R, g) ^ s
	ar = base.I32_rotl(aq+S, h) ^ Q
	as = 2
	at = ag - as
	if uint32(as) < uint32(at) {
		A = w
		B = R
		n = ak
		o = am
		p = ap
		q = ar
		Y = x
		C = N
		Z = v
		aa = ao
		ab = aq
		ac = S
		D = H
		ad = O
		ae = J
		af = aj
		ag = at
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	*(*int32)(unsafe.Add(a, uint32(c+28))) = O
	*(*int32)(unsafe.Add(a, uint32(c+24))) = v
	*(*int32)(unsafe.Add(a, uint32(c+20))) = x
	*(*int32)(unsafe.Add(a, uint32(c+16))) = w
	*(*int32)(unsafe.Add(a, uint32(c+12))) = ak
	*(*int32)(unsafe.Add(a, uint32(c+8))) = am
	*(*int32)(unsafe.Add(a, uint32(c+4))) = ap
	au = 16
	aX = Fn27527(m, U, aJ, a8, k+au, 0, c)
	a = m.M
	aY = m.G0
	l = aY - au
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c
	j = 0
g:
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(aZ+j))) = uint8(y)
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*uint8)(unsafe.Add(a, uint32(a0+j+1))) = uint8(y)
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*uint8)(unsafe.Add(a, uint32(a1+j+2))) = uint8(y)
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*uint8)(unsafe.Add(a, uint32(a2+j+3))) = uint8(y)
	av = j + 4
	if 32 != av {
		j = av
		goto g
	}
	m.G0 = c + 32
	if aX != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(z+U))) = uint8(a7)
b:
	m.G0 = b + 48
	return
a:
	return
c:
	aA = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn6481(m, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
d:
	aD = *(*int32)(unsafe.Add(a, _consts[80]))
	Fn9541(m, aD, 2, 8749845, 0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
e:
	aG = *(*int32)(unsafe.Add(a, _consts[80]))
	Fn9541(m, aG, 3, 8747618, 0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
h:
	Fn9443(m, i)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[80]))
	a5 = Fn9987(m, a4, 8591181, 0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6538(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, i, b, j, k, l, n, o, p, q, r, s, g, d, c, t int32
	var h, u, v, w, x, y, z, A, B, C, D, E, F, e, G, H int32
	var I, J, K int32
	_ = I
	f = 0
	i = m.G0
	b = i - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 36
	k = Fn9565(m, j, 8496118, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if p&-7 != 1 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g = 2
	d = int32(uint32(s)>>(uint(g)%32))*3 + g
	c = Fn9490(m, d&-8+24)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	h = c + 16
	u = *(*int32)(unsafe.Add(a, uint32(b)+44))
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	w = *(*int32)(unsafe.Add(a, uint32(b)+36))
	x = *(*int32)(unsafe.Add(a, uint32(b)+32))
	y = Fn27545(m, h, d, u, v, w, b+28, b+40, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto e
	}
f:
	Fn9443(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[80]))
	Fn9541(m, E, 1, 8758443, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
c:
	n = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn6481(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
d:
	q = *(*int32)(unsafe.Add(a, _consts[80]))
	Fn9541(m, q, 2, 8605833, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
g:
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if base.B2i32(uint32(e) <= 4294967270)&base.B2i32(uint32(e) <= uint32(d)) == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(e+h))) = uint8(K)
	goto b
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+40))
	B = *(*int32)(unsafe.Add(a, uint32(b)+44))
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if A == B+C {
		goto g
	}
	goto f
h:
	Fn9443(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[80]))
	I = Fn9987(m, H, 8424513, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6549(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, b, F, G, H, I, J, K, L, N, O, P, Q, l, R, S int32
	var T, c, U, n, V, o, g, p, W, h, f, X, i, Y, Z, aa int32
	var q, r, ab, d, j, ac, ad, s, ae, af, t, ag, ah, ai, u, aj int32
	var ak, al, v, am, an, w, ao, ap, aq, ar, as, x, at, e, k, au int32
	var av, y, aw, ax, z, ay, az, aA, A, aB, aC, aD, B, aE, C, D int32
	var aF, aG, aH, aI, aJ int64
	E = m.G0
	b = E - 48
	m.G0 = b
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	G = Fn9565(m, F, 8509706, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == -1 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if K != 32 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if O != 32 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+44))
	R = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aF = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	S = *(*int32)(unsafe.Add(a, uint32(b)+40))
	T = m.G0
	c = T - 512
	m.G0 = c
	Fn27400(m, c+32, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	n = c + 32
	Fn27422(m, n, R, aF)
	a = m.M
	V = m.G0
	o = -64
	g = V + o
	m.G0 = g
	Fn27424(m, n, g)
	a = m.M
	p = c + 240
	Fn27422(m, p, g, 64)
	a = m.M
	Fn27424(m, p, c+448)
	a = m.M
	Fn27550(m, g, 64)
	a = m.M
	m.G0 = g - o
	aG = *(*int64)(unsafe.Add(a, uint32(c)+472))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(c)+464))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(c)+456))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(c)+448))
	*(*int64)(unsafe.Add(a, uint32(c))) = aJ
	W = m.G0
	h = W - 16
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c + 448
	f = 0
f:
	X = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(X+f))) = uint8(i)
	Y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*uint8)(unsafe.Add(a, uint32(Y+f+1))) = uint8(i)
	Z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*uint8)(unsafe.Add(a, uint32(Z+f+2))) = uint8(i)
	aa = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*uint8)(unsafe.Add(a, uint32(aa+f+3))) = uint8(i)
	q = f + 4
	if 64 != q {
		f = q
		goto f
	}
	r = 0
	ab = m.G0
	d = ab - 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(r)
	j = r
g:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	s = ad + j
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t = af + j
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ah = ac | (ae ^ ag)
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(ah)
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	u = 1
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(s+u))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(t+u))))
	al = ai | (aj ^ ak)
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(al)
	v = j + 2
	if v != 32 {
		j = v
		goto g
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(am)
	an = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	w = 1
	ao = an - w
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(ao)
	ap = int32(*(*uint16)(unsafe.Add(a, _consts[81])))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	ar = int32(uint32(ap)>>2) ^ int32(uint32(aq)>>15)
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(ar)
	as = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	x = 0
	at = m.G0
	e = at - 16
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(x)
	k = x
h:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	av = *(*int32)(unsafe.Add(a, uint32(e)+8))
	y = av + k
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+12))
	z = ax + k
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	az = au | (aw ^ ay)
	*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(az)
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	A = 1
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(y+A))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(z+A))))
	aD = aA | (aB ^ aC)
	*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(aD)
	B = k + 2
	if 32 != B {
		k = B
		goto h
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	C = 1
	m.G0 = c + 512
	if c == l {
		goto i
	}
	D = as - w
j:
	if int32(uint32(aE-C)>>31)-C|D != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 48
	return
a:
	return
c:
	I = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn6481(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
d:
	L = *(*int32)(unsafe.Add(a, _consts[80]))
	Fn9541(m, L, 3, 8747724, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
e:
	P = *(*int32)(unsafe.Add(a, _consts[80]))
	Fn9541(m, P, 1, 8747244, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
i:
	D = -1
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn6563(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, c, l, n, o, p, q, r, s, t, u, v, w, d, x, y int32
	var z, A, b, g, B, C, e, h, i, j, f, D, E, F, G, H int32
	_ = F
	k = m.G0
	c = k - 32
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	n = Fn9565(m, l, 8514543, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if r != 32 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if u != 32 {
		goto f
	}
	d = Fn9468(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 137438953472
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	A = m.G0
	b = A - 800
	m.G0 = b
	g = -1
	B = Fn27502(m, b+640, y)
	a = m.M
	if B != 0 {
		f = g
		goto c
	}
	C = Fn27502(m, b+480, z)
	a = m.M
	if C != 0 {
		f = g
		goto c
	}
	Fn27488(m, b, b+480)
	a = m.M
	e = b + 160
	Fn27484(m, e, b+640, b)
	a = m.M
	h = b + 280
	Fn27483(m, b+320, e, h)
	a = m.M
	i = b + 200
	j = b + 240
	Fn27483(m, b+360, i, j)
	a = m.M
	Fn27483(m, b+400, j, h)
	a = m.M
	Fn27483(m, b+440, e, i)
	a = m.M
	Fn27504(m, d+16, b+320)
	a = m.M
	f = 0
c:
	m.G0 = b + 800
	if f != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(H)
b:
	m.G0 = c + 32
	return
a:
	return
d:
	p = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn6481(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
e:
	s = *(*int32)(unsafe.Add(a, _consts[80]))
	Fn9541(m, s, 1, 8747351, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
f:
	v = *(*int32)(unsafe.Add(a, _consts[80]))
	Fn9541(m, v, 2, 8747351, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
g:
	Fn9443(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[80]))
	F = Fn9987(m, E, 8591181, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6575(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, c, l, n, o, p, q, r, s, t, u, v, w, d, x, y int32
	var z, A, b, g, B, C, e, h, i, j, f, D, E, F, G, H int32
	_ = F
	k = m.G0
	c = k - 32
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	n = Fn9565(m, l, 8514543, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if r != 32 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if u != 32 {
		goto f
	}
	d = Fn9468(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 137438953472
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	A = m.G0
	b = A - 800
	m.G0 = b
	g = -1
	B = Fn27502(m, b+640, y)
	a = m.M
	if B != 0 {
		f = g
		goto c
	}
	C = Fn27502(m, b+480, z)
	a = m.M
	if C != 0 {
		f = g
		goto c
	}
	Fn27488(m, b, b+480)
	a = m.M
	e = b + 160
	Fn27490(m, e, b+640, b)
	a = m.M
	h = b + 280
	Fn27483(m, b+320, e, h)
	a = m.M
	i = b + 200
	j = b + 240
	Fn27483(m, b+360, i, j)
	a = m.M
	Fn27483(m, b+400, j, h)
	a = m.M
	Fn27483(m, b+440, e, i)
	a = m.M
	Fn27504(m, d+16, b+320)
	a = m.M
	f = 0
c:
	m.G0 = b + 800
	if f != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(H)
b:
	m.G0 = c + 32
	return
a:
	return
d:
	p = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn6481(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
e:
	s = *(*int32)(unsafe.Add(a, _consts[80]))
	Fn9541(m, s, 1, 8747351, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
f:
	v = *(*int32)(unsafe.Add(a, _consts[80]))
	Fn9541(m, v, 2, 8747351, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
g:
	Fn9443(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[80]))
	F = Fn9987(m, E, 8591181, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, g, q, h, r, s, t, u, i, v, w, j, x, e, y int32
	var z, A, k, B, C, D, E, F, G, H, I, J, K, L, f, N int32
	var O, c, P, Q, l, R, n, S, T, d, U, V, o, W, X, Y int32
	var Z int32
	_, _, _ = s, C, Y
	p = m.G0
	b = p - 16
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	g = l1 - 20
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if q == 0 {
		goto c
	}
	if l2 == 0 {
		goto d
	}
	h = l2
e:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	s = Fn11440(m, l1, r, g, 8486705, 9, 0, 2, h, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return
c:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1-28))))
	if u != 0 {
		goto f
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+9)))
	if w != 0 {
		goto g
	}
h:
	e = l1 - 56
	if l2 != 0 {
		goto i
	}
j:
	z = Fn6640(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(l1-40)))
	if k == B {
		goto a
	}
	C = Fn11308(m, k, l3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = b
	goto e
b:
	return
f:
	i = 0
	Fn11878(m, i, 8905544, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l3)))
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = x + 1
	goto h
k:
	E = Fn6641(m, b, e, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E == -1 {
		goto l
	}
	K = Fn6640(m, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(l1-40)))
	if f == N {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n != 0 {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Y = Fn11310(m, f, X, l3)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	goto a
i:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if y != 1 {
		goto k
	}
	goto j
l:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	Fn11879(m, H, l2, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	Fn11805(m, l3)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto a
m:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if O != 1 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if P&64 != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	l = Q - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto a
	}
	Fn9443(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	goto a
n:
	Fn11294(m, f, n, l3)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if T != 1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if U&64 != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	o = V - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto a
	}
	Fn9443(m, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6710(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, o, p, q, r, s, t, g, u, v, w, f, x, h, y int32
	var i, z, A, j, d, B, C, D, k, E, F, e, l, G, n, H int32
	var I int32
	var J, K int64
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1 & 8190
	if l1&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1 | 16
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -4
	s = Fn9565(m, r, 9067644, c+-48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = s
f:
	if g == -1 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if v == 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(f-4160)))
	if x != 0 {
		goto h
	}
	i = f - 4168
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(f-4144))) = z
	A = *(*int32)(unsafe.Add(a, _consts[82]))
	j = c + -16
	if j != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, _consts[83])) = A
	*(*int32)(unsafe.Add(a, _consts[84])) = 1
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if l1&2 == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 7 <= uint32(B) {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	k = Fn11854(m, 0, 9032320, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	Fn6711(m, i, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if l&64 != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	n = G - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	if n != 0 {
		goto b
	}
	if l&128 != 0 {
		goto m
	}
	Fn9443(m, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	K = *(*int64)(unsafe.Add(a, uint32(c+-16)))
	*(*int64)(unsafe.Add(a, _consts[83])) = base.I64_rotl(K, int64(32))
c:
	m.G0 = b - -64
	return
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c + -4
	p = Fn9565(m, o, 8702592, c+-32)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		g = p
		goto f
	}
a:
	return
g:
	Fn9543(m, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
h:
	h = 0
	Fn11878(m, h, 8895253, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
i:
	J = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(j))) = base.I64_rotl(J, int64(32))
	goto j
d:
	Fn6711(m, i, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
k:
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	D = *(*int32)(unsafe.Add(a, uint32(d+19)))
	if C^1651469415|(D^791624290) == 0 {
		goto d
	}
	goto l
m:
	Fn28045(m, e)
	a = m.M
	goto b
}
func Fn7160(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, b, r, g, s, c, h, t, u, K, i, L, N, d, v, j int32
	var w, x, O, k, y, l, z, n, e, A, B, P, o, Q, R, C int32
	var f, p, D, E, S, q, T, F, G, H, I int32
	J = m.G0
	b = J - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if r != 0 {
		k = r + 16
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if g < 0 {
			s = 0
			*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(s)
			c = s - g
			h = b + 30
			for {
				t = 10
				u = base.I32_div_u_s(c, t)
				K = c - u*t | 48
				*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(K)
				i = h - 1
				if 9 < uint32(c) {
					c = u
					h = i
					continue
				}
				break
				break
			}
			L = 45
			*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(L)
			k = i
		} else {
			N = 0
			*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(N)
			d = g
			v = b + 31
			for {
				j = v - 1
				w = 10
				x = base.I32_div_u_s(d, w)
				O = d - x*w | 48
				*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(O)
				if 9 < uint32(d) {
					d = x
					v = j
					continue
				}
				break
				break
			}
			k = j
		}
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if y != 0 {
		q = y + 16
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if l < 0 {
			z = 0
			*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(z)
			n = b + 18
			e = z - l
			for {
				A = 10
				B = base.I32_div_u_s(e, A)
				P = e - B*A | 48
				*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(P)
				o = n - 1
				if 9 < uint32(e) {
					n = o
					e = B
					continue
				}
				break
				break
			}
			Q = 45
			*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(Q)
			q = o
		} else {
			R = 0
			*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(R)
			C = b + 19
			f = l
			for {
				p = C - 1
				D = 10
				E = base.I32_div_u_s(f, D)
				S = f - E*D | 48
				*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(S)
				if 9 < uint32(f) {
					C = p
					f = E
					continue
				}
				break
				break
			}
			q = p
		}
	}
	T = *(*int32)(unsafe.Add(a, _consts[85]))
	if T == 0 {
		*(*int32)(unsafe.Add(a, _consts[85])) = 25711880
	} else {
	}
	F = Fn28015(m, k, q)
	a = m.M
	if F == 0 {
		G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		I = base.B2i32(uint32(H) < uint32(G)) - base.B2i32(uint32(G) < uint32(H))
	} else {
		I = F
	}
	m.G0 = b + 32
	return I
}
func Fn7309(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, t, i, u, f, v, w, j, k, x, l, n, o, p, y int32
	var q, e, z, A, B, C, D, b, r, c, E, F, G, H, d, I int32
	var s, J int32
	g = 0
	h = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != h {
		goto c
	}
	f = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 6 {
		goto d
	}
	j = 1
	k = Fn9547(m, f, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if k != 0 {
		q = k
		goto b
	}
	l = f
	n = 9
	o = j
	p = 4
e:
	Fn9530(m, n, o, 0, p, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return
b:
	e = Fn11331(m, 25636068, q)
	a = m.M
	if e != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
c:
	i = 1
	Fn9529(m, i, i)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		l = g
		n = h
		o = g
		p = 0
		goto e
	}
a:
	return
d:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	q = w
	goto b
f:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if z == 7 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if r&64 != 0 {
		goto h
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch c {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	if r&128 == 0 {
		goto k
	}
	d = Fn9490(m, c&-8+24)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	s = d + 16
	if c != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(c+s))) = uint8(J)
	return
g:
	A = Fn11261(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn7310(m, C, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return
j:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	G = *(*int32)(unsafe.Add(a, uint32(F<<2)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	return
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	return
k:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return
l:
	base.MemoryCopy(m, s, b+16, c)
	goto m
}
func Fn7312(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, o, f, p, q, r, s, t, u, c, g, v, w int32
	var h, x, y, z, A, B, d, C, D, i, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, j, R, e, S, T, U, V, W, X int32
	_, _, _, _, _ = t, A, H, O, W
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[87]))
	if o == 0 {
		goto b
	}
	f = Fn11261(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	q = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	r = *(*int32)(unsafe.Add(a, _consts[89]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+20))
	t = Fn11292(m, f, s, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	g = 6
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if v&64 != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 1
	h = 262
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, _consts[89]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+112))
	A = Fn11292(m, x, z, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if C&64 != 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = D + 1
	i = 262
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, _consts[89]))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = Fn11292(m, E, G, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	J = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, _consts[89]))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	O = Fn11292(m, K, N, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if Q == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	R = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	e = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if j&65280 != 0 {
		goto h
	}
i:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, _consts[89]))
	V = *(*int32)(unsafe.Add(a, uint32(U)+124))
	W = Fn11292(m, T, V, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	Fn9528(m)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto b
	}
a:
	return
d:
	h = g
	goto e
f:
	i = g
	goto g
h:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = S + 1
	goto i
}
func Fn7586(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, A, b, B, C, l, D, c, E, n, F, G, H, I, J, K int32
	var e, o, p, L, N, f, q, r, O, P, Q, R, s, t, u, g int32
	var S, T, U, h, v, i, w, V, W, X, Y, Z, aa, x, j, y int32
	var ab, z, ac, k int32
	_, _, _, _ = F, H, X, Z
	d = 0
	A = m.G0
	b = A - 16
	m.G0 = b
	B = Fn9246(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B&255 != 81 {
		goto d
	}
	c = Fn9498(m, 1, 24)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = 2
	F = Fn9240(m, l0, b+n, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn9240(m, l0, b+4, 2)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = Fn9240(m, l0, b+6, 4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 4 {
		goto e
	}
	p = d
f:
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	L = Fn9240(m, l0, b+10, 4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 4 {
		goto g
	}
	r = d
h:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	O = Fn9253(m, l0, 24, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto b
	}
	Q = Fn9240(m, l0, b+14, 2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(b)+14)))
	t = 8
	if 2 <= uint32(Q) {
		goto i
	}
	u = 0
j:
	g = u & 65535
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	if g == 0 {
		goto k
	}
	h = g
l:
	if 256 < uint32(h) {
		goto b
	}
	if h == 0 {
		goto m
	}
	v = 0
	i = v
	w = v
n:
	V = Fn9246(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn9246(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = Fn9246(m, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	x = V + 1
	if x < i {
		goto o
	}
	j = x
p:
	y = w + 1
	ab = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(y) < uint32(ab) {
		i = j
		w = y
		goto n
	}
	z = j
q:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z
	k = c
c:
	m.G0 = b + 16
	return k
a:
	return 0
d:
	l = 0
	Fn8929(m, l, 2, 9247717, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = d
	goto c
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)+6))
	o = 8
	p = int32(uint32((e^base.I32_rotr(e, int32(16)))&-16711936)>>(uint(o)%32)) ^ base.I32_rotr(e, o)
	goto f
g:
	f = *(*int32)(unsafe.Add(a, uint32(b)+10))
	q = 8
	r = int32(uint32((f^base.I32_rotr(f, int32(16)))&-16711936)>>(uint(q)%32)) ^ base.I32_rotr(f, q)
	goto h
b:
	Fn9443(m, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	k = 0
	goto c
i:
	u = s<<(uint(t)%32) | int32(uint32(s)>>(uint(t)%32))
	goto j
k:
	S = Fn9242(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+20))
	h = U
	goto l
m:
	z = 0
	goto q
o:
	j = i
	goto p
}
func Fn7606(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = d, f, h, k, n, p, r, t, v, x, z, B, D, F, H, J
	_, _, _, _, _, _, _, _, _, _, _, _, _ = L, O, Q, S, U, W, Y, aa, ac, ae, ai, ak, am
	c = m.G0
	b = c - 16
	m.G0 = b
	d = Fn8990(m, 9337907, 94)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn8990(m, 9156329, 43)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn8990(m, 9331364, 7)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn7600(m, 9337854, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn8990(m, 9300579, 69)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn8990(m, 9300760, 41)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = Fn8990(m, 9300397, 20)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn8990(m, 9300649, 33)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn8990(m, 9301056, 104)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn8990(m, 9300548, 30)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn8990(m, 9300495, 52)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn8990(m, 9300352, 44)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn8990(m, 9300190, 93)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn8990(m, 9300418, 52)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn8990(m, 9301184, 22)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn8990(m, 9301161, 22)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = Fn8990(m, 9300683, 32)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn8990(m, 9300716, 43)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn8990(m, 9300471, 23)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn8990(m, 9300891, 62)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn8990(m, 9300954, 48)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn8990(m, 9300802, 88)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn8990(m, 9301003, 20)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = Fn8990(m, 9301024, 31)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = Fn8990(m, 9300284, 67)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn8990(m, 8388860, 140)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn8990(m, 9301221, 341)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn7600(m, 9331295, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = 9211881
	Fn7600(m, 9141211, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn8990(m, 9156139, 59)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = Fn8990(m, 9331372, 8)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = Fn8990(m, 9337879, 27)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn7767(m *base.Module, l0 int32) {
	a := m.M
	var i, z, c, b, o, A, e, p, j, q, f, B, C, r, D, k int32
	var s, t, E, F, G, H, I, u, g, J, l, K, L, d, v, n int32
	var w, x, N, O, P, Q, h, R, S, y, T, U int32
	i = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if i < o {
		goto g
	}
h:
	E = *(*int32)(unsafe.Add(a, _consts[95]))
i:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if F == 1 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	u = Fn12054(m, I, c+12, base.B2i32(E == 0))
	a = m.M
	if u <= 0 {
		l = u
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g&127 != 0 {
		d = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(J)
	d = g
c:
	if d&127 != 0 {
		n = d
		goto d
	}
	v = int32(uint32(d)>>8) & 255
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	n = v
d:
	*(*int32)(unsafe.Add(a, _consts[96])) = n
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if x != 0 {
		goto k
	}
l:
	if w != 0 {
		goto m
	}
e:
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9443(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if R&64 != 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	y = S - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	if y != 0 {
		goto f
	}
	Fn9443(m, h)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
f:
	Fn9443(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.G0 = c + 16
	return
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = i
	p = o
	j = A
	q = i
n:
	f = *(*int32)(unsafe.Add(a, uint32(e+j)))
	if f != 0 {
		goto o
	}
	k = p
	s = j
p:
	t = q + 1
	if t < k {
		e = e + 4
		p = k
		j = s
		q = t
		goto n
	}
	goto h
o:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = B - 1
	Fn11507(m, f)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		r = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(r+e))) = 0
		D = *(*int32)(unsafe.Add(a, uint32(b)+4))
		k = D
		s = r
		goto p
	}
a:
	return
q:
	if l <= 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = L
	goto c
b:
	if l == -1 {
		goto s
	}
t:
	goto q
j:
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	l = H
	goto b
s:
	K = *(*int32)(unsafe.Add(a, _consts[97]))
	if K == 27 {
		goto i
	}
	goto t
r:
	n = -1
	goto d
k:
	Fn9443(m, x)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto l
m:
	Fn9443(m, w)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn7865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, o, p, q, r, c, s, t, G, d, u, v, g, h, w, x int32
	var y, z, A, H, I, b, i, j, B, k, J, K, L, N, C, O int32
	var e, P, f, D, E, l, F int32
	if l3 != 0 {
		goto c
	}
	F = l0
d:
	return F
c:
	if uint32(l2) < uint32(l3) {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[98]))))
	p = base.I32_extend8_s(o)
	q = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[99]))))
	r = base.I32_extend8_s(q)
	c = Fn28008(m, l0, r, l2)
	a = m.M
	if q != o {
		goto e
	}
	d = 0
f:
	if uint32(c) < uint32(d) {
		goto g
	}
	u = d
h:
	if c != 0 {
		goto i
	}
	v = d
j:
	if d != 0 {
		goto k
	}
	g = c
l:
	if l3 == 1 {
		goto m
	}
	if g == 0 {
		goto a
	}
	h = l0 + l2 - l3
	if uint32(h) < uint32(g) {
		goto a
	}
	w = 1
	x = l1 + w
	y = x + l3 - 2
	z = l3 - w
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1+z))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[99]))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[98]))))
	b = g
	i = d
	j = c
n:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b+z))))
	if base.B2i32(B != H)&base.B2i32(B != I) != 0 {
		goto b
	}
	if uint32(y) <= uint32(x) {
		goto o
	}
	k = 1
p:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1+k))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[99]))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k+b))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[99]))))
	if K != N {
		goto b
	}
	C = k + 1
	if uint32(l1+C) < uint32(y) {
		k = C
		goto p
	}
	return b
a:
	F = 0
	goto d
e:
	if c != 0 {
		goto q
	}
	s = l2
r:
	if l3 == 1 {
		goto s
	}
	t = l2
t:
	G = Fn28008(m, l0, p, t)
	a = m.M
	d = G
	goto f
q:
	s = c - l0
	goto r
s:
	t = s
	goto t
g:
	u = c
	goto h
i:
	v = u
	goto j
k:
	g = v
	goto l
m:
	return g
b:
	if b == j {
		goto u
	}
	e = j
v:
	if b == i {
		goto w
	}
	f = i
x:
	if uint32(e) < uint32(f) {
		goto y
	}
	D = f
z:
	if e != 0 {
		goto A
	}
	E = f
B:
	if f != 0 {
		goto C
	}
	l = e
D:
	if l == 0 {
		goto a
	}
	if uint32(l) <= uint32(h) {
		b = l
		i = f
		j = e
		goto n
	}
	goto a
o:
	return b
u:
	O = Fn28008(m, j+1, r, h-b)
	a = m.M
	e = O
	goto v
w:
	P = Fn28008(m, i+1, p, h-b)
	a = m.M
	f = P
	goto x
y:
	D = e
	goto z
A:
	E = D
	goto B
C:
	l = E
	goto D
}
func Fn7875(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var I, b, c, J, i, K, L, N, t, O, u, v, P, Q, d, e int32
	var f, R, j, S, T, U, w, V, x, W, X, k, g, y, h, z int32
	var l, n, o, A, B, C, p, D, q, E, F, r, G, H, Y, s int32
	var Z int32
	I = m.G0
	b = I - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if J == 6 {
		d = l1
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K
	if i&65280 != 0 {
		goto f
	}
	t = i
g:
	if t&255 == 6 {
		goto h
	}
	u = b + 16
	v = Fn9559(m, u, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if v != 0 {
		d = u
		e = v
		goto b
	}
	Fn9535(m, 1, 4, b+16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	G = b + 16
	H = l2
i:
	Fn11805(m, G)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	s = H
j:
	if s == b {
		goto k
	}
d:
	m.G0 = b + 32
	return
b:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if R == 6 {
		k = l2
		g = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	S = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	if j&65280 != 0 {
		goto l
	}
	w = j
m:
	if w&255 == 6 {
		goto n
	}
	x = Fn9559(m, b, 2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if x != 0 {
		k = b
		g = x
		goto c
	}
	Fn9535(m, 2, 4, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	r = b
o:
	if d != b+16 {
		s = r
		goto j
	}
	G = d
	H = r
	goto i
f:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	t = N
	goto g
h:
	O = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = b + 16
	e = O
	goto b
a:
	return
c:
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(h) <= uint32(y) {
		goto p
	}
	F = 2
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = F
	r = k
	goto o
l:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = T + 1
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	w = U
	goto m
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	k = b
	g = V
	goto c
p:
	z = 16
	l = 0
	if h == l {
		q = l
		goto e
	}
	n = y + e - h + z
	o = g + z
	A = h
r:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if B == C {
		goto s
	}
	q = B - C
e:
	if q != 0 {
		goto t
	}
	E = 3
u:
	F = E
	goto q
s:
	p = 1
	D = A - p
	if D != 0 {
		n = n + p
		o = o + p
		A = D
		goto r
	}
	q = l
	goto e
t:
	E = 2
	goto u
k:
	Fn11805(m, s)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7904(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, B, ap, C, aq, ar, K, L, as, q, D, at, au, N, O, av int32
	var r, i, s, j, aw, ax, ay, P, Q, R, S, az, aA, k, t, l int32
	var u, f, E, F, v, T, U, V, n, w, W, x, y, G, H, z int32
	var g, X, aB, aC, Y, A, b, c, d, o, Z, aa, ab, aD, h, ac int32
	var ad, ae, af, ag, I, ah, ai, e, aE, p, aF, aG, aH, aI, aJ, aj int32
	var ak, al, am, an, ao, aK int32
	J = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B&-2 != 2 {
		goto j
	}
	C = l0 + 48
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aq == 6 {
		goto k
	}
	K = 1
	L = Fn9547(m, C, K)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if L == 0 {
		aj = C
		ak = K
		goto e
	}
	q = L
l:
	D = l0 - -64
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if at == 6 {
		goto m
	}
	N = 2
	O = Fn9547(m, D, N)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if O == 0 {
		aj = D
		ak = N
		goto e
	}
	r = O
n:
	i = *(*int32)(unsafe.Add(a, uint32(q)+12))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if i == 0-s {
		goto o
	}
	P = 16
	Q = q + P
	R = r + P
	S = 0
	az = m.G0
	m.G0 = az - 32
	aA = m.G0
	if aA < S {
		goto p
	}
	if i == 0 {
		goto q
	}
	k = Q
	t = i
	l = R
	u = s
	f = S
	E = Q + i
	F = R + s
r:
	if u == 0 {
		goto s
	}
	v = 0
	T = v
	U = v
	V = v
	n = k
	w = t
	W = v
t:
	x = T
	y = l
	G = U
	H = V
	z = W
u:
	if uint32(E) <= uint32(n) {
		b = x
		c = G
		d = H
		o = z
		goto f
	}
	g = 0
v:
	X = g + y
	if uint32(F) <= uint32(X) {
		A = g
		goto g
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(g+n))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if aB != aC {
		A = g
		goto g
	}
	Y = g + 1
	if w != Y {
		g = Y
		goto v
	}
	A = w
g:
	if uint32(A) <= uint32(x) {
		b = x
		c = G
		d = H
		o = z
		goto f
	}
	b = A
	c = n - k
	d = y - l
	o = z + 1
f:
	Z = y + 1
	if uint32(Z) < uint32(F) {
		x = b
		y = Z
		G = c
		H = d
		z = o
		goto u
	}
	aa = 1
	ab = n + aa
	if uint32(ab) < uint32(E) {
		T = b
		U = c
		V = d
		n = ab
		w = w - aa
		W = o
		goto t
	}
	if b != 0 {
		goto w
	}
	ai = f
x:
	e = ai
b:
	aE = m.G0
	m.G0 = aE + 32
	if uint32(B) < 3 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aF = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if aF != 0 {
		goto y
	}
	Fn11806(m, p+8)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 5
	*(*float64)(unsafe.Add(a, uint32(p)+8)) = base.F64_div(base.F64_mul(base.F64_convert_i32_u(e), float64(200)), base.F64_convert_i32_u(aI+aJ))
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	return
h:
	Fn9530(m, al, an, 0, ao, am)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	return
j:
	Fn9529(m, 2, 3)
	a = m.M
	ap = m.ExcPending
	if ap == 0 {
		al = 1
		am = J
		an = J
		ao = 0
		goto h
	}
a:
	return
e:
	al = 9
	am = aj
	an = ak
	ao = 4
	goto h
k:
	ar = *(*int32)(unsafe.Add(a, uint32(C)))
	q = ar
	goto l
m:
	au = *(*int32)(unsafe.Add(a, uint32(D)))
	r = au
	goto n
o:
	if uint32(B) < 3 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aw = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if aw != 0 {
		goto z
	}
	Fn11806(m, j+8)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 5
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	return
z:
	Fn9641(m, j, float64(0))
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto i
p:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	e = 0
	goto b
s:
	e = f
	goto b
w:
	if c == 0 {
		h = b
		goto d
	}
	if d == 0 {
		h = b
		goto d
	}
	if uint32(o) < 2 {
		h = b
		goto d
	}
	aD = Fn7905(m, k, c, l, d)
	a = m.M
	h = aD + b
d:
	ac = b + c
	if uint32(t) <= uint32(ac) {
		goto A
	}
	ad = b + d
	if uint32(u) <= uint32(ad) {
		goto B
	}
	ae = l + d + b
	af = u - ad
	ag = k + c + b
	I = t - ac
	ah = h + f
	if I != 0 {
		k = ag
		t = I
		l = ae
		u = af
		f = ah
		E = ag + I
		F = ae + af
		goto r
	}
	ai = ah
	goto x
A:
	e = h + f
	goto b
B:
	e = h + f
	goto b
y:
	Fn9641(m, p, base.F64_div(base.F64_mul(base.F64_convert_i32_u(e), float64(200)), base.F64_convert_i32_u(i+s)))
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	x := m.M
	var Z, aH, aI, g, y, h, z, i, P, Q, A, aa, ab, ac, p, B int32
	var ad, C, D, R, S, E, j, ae, aJ, aK, af, F, a, c, d, q int32
	var ag, ah, ai, aj, aL, aM, r, G, s, H, k, T, U, I, ak, al int32
	var am, t, J, an, K, L, V, W, N, l, ao, aN, aO, ap, O, b int32
	var e, f, u, aq, ar, as, aP, n, at, au, av, aw, ax, X, ay, az int32
	var v, aQ, o, aA, aB, aC, aD, aE, Y, aF, aG, w, aR int32
	Z = 0
	aH = m.G0
	m.G0 = aH - 32
	aI = m.G0
	if aI < Z {
		goto i
	}
	if l1 == 0 {
		goto j
	}
	g = l0
	y = l1
	h = l2
	z = l3
	i = Z
	P = l0 + l1
	Q = l2 + l3
k:
	if z == 0 {
		goto l
	}
	A = 0
	aa = A
	ab = A
	ac = A
	p = g
	B = y
	ad = A
m:
	C = aa
	D = h
	R = ab
	S = ac
	E = ad
n:
	if uint32(P) <= uint32(p) {
		a = C
		c = R
		d = S
		q = E
		goto e
	}
	j = 0
o:
	ae = j + D
	if uint32(Q) <= uint32(ae) {
		F = j
		goto f
	}
	aJ = int32(*(*uint8)(unsafe.Add(x, uint32(j+p))))
	aK = int32(*(*uint8)(unsafe.Add(x, uint32(ae))))
	if aJ != aK {
		F = j
		goto f
	}
	af = j + 1
	if B != af {
		j = af
		goto o
	}
	F = B
f:
	if uint32(F) <= uint32(C) {
		a = C
		c = R
		d = S
		q = E
		goto e
	}
	a = F
	c = p - g
	d = D - h
	q = E + 1
e:
	ag = D + 1
	if uint32(ag) < uint32(Q) {
		C = a
		D = ag
		R = c
		S = d
		E = q
		goto n
	}
	ah = 1
	ai = p + ah
	if uint32(ai) < uint32(P) {
		aa = a
		ab = c
		ac = d
		p = ai
		B = B - ah
		ad = q
		goto m
	}
	if a != 0 {
		goto p
	}
	aG = i
q:
	w = aG
a:
	aR = m.G0
	m.G0 = aR + 32
	return w
i:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	w = 0
	goto a
l:
	w = i
	goto a
p:
	if c == 0 {
		o = a
		goto c
	}
	if d == 0 {
		o = a
		goto c
	}
	if uint32(q) < 2 {
		o = a
		goto c
	}
	aj = 0
	aL = m.G0
	m.G0 = aL - 32
	aM = m.G0
	if aM < aj {
		goto r
	}
	if c == 0 {
		goto s
	}
	r = g
	G = c
	s = h
	H = d
	k = aj
	T = g + c
	U = h + d
t:
	if H == 0 {
		goto u
	}
	I = 0
	ak = I
	al = I
	am = I
	t = r
	J = G
	an = I
v:
	K = ak
	L = s
	V = al
	W = am
	N = an
w:
	if uint32(T) <= uint32(t) {
		b = K
		e = V
		f = W
		u = N
		goto g
	}
	l = 0
x:
	ao = l + L
	if uint32(U) <= uint32(ao) {
		O = l
		goto h
	}
	aN = int32(*(*uint8)(unsafe.Add(x, uint32(l+t))))
	aO = int32(*(*uint8)(unsafe.Add(x, uint32(ao))))
	if aN != aO {
		O = l
		goto h
	}
	ap = l + 1
	if J != ap {
		l = ap
		goto x
	}
	O = J
h:
	if uint32(O) <= uint32(K) {
		b = K
		e = V
		f = W
		u = N
		goto g
	}
	b = O
	e = t - r
	f = L - s
	u = N + 1
g:
	aq = L + 1
	if uint32(aq) < uint32(U) {
		K = b
		L = aq
		V = e
		W = f
		N = u
		goto w
	}
	ar = 1
	as = t + ar
	if uint32(as) < uint32(T) {
		ak = b
		al = e
		am = f
		t = as
		J = J - ar
		an = u
		goto v
	}
	if b != 0 {
		goto y
	}
	az = k
z:
	v = az
b:
	aQ = m.G0
	m.G0 = aQ + 32
	o = v + a
c:
	aA = a + c
	if uint32(y) <= uint32(aA) {
		goto A
	}
	aB = a + d
	if uint32(z) <= uint32(aB) {
		goto B
	}
	aC = h + d + a
	aD = z - aB
	aE = g + c + a
	Y = y - aA
	aF = o + i
	if Y != 0 {
		g = aE
		y = Y
		h = aC
		z = aD
		i = aF
		P = aE + Y
		Q = aC + aD
		goto k
	}
	aG = aF
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	v = 0
	goto b
u:
	v = k
	goto b
y:
	if e == 0 {
		n = b
		goto d
	}
	if f == 0 {
		n = b
		goto d
	}
	if uint32(u) < 2 {
		n = b
		goto d
	}
	aP = Fn7905(m, r, e, s, f)
	x = m.M
	n = aP + b
d:
	at = b + e
	if uint32(G) <= uint32(at) {
		goto C
	}
	au = b + f
	if uint32(H) <= uint32(au) {
		goto D
	}
	av = s + f + b
	aw = H - au
	ax = r + e + b
	X = G - at
	ay = n + k
	if X != 0 {
		r = ax
		G = X
		s = av
		H = aw
		k = ay
		T = ax + X
		U = av + aw
		goto t
	}
	az = ay
	goto z
C:
	v = n + k
	goto b
D:
	v = n + k
	goto b
A:
	w = o + i
	goto a
B:
	w = o + i
	goto a
}
func Fn8908(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, w, b, k, l, x, n, y, h, o, z, A, p, d, i, B int32
	var q, c, C, D, E, F, G, H, I, J, K, L, N, O, P, Q int32
	var r, s, t, e, R, S, T, U, V, W, u, v, X, j, f int32
	_, _ = D, G
	g = 0
	w = m.G0
	b = w - 4112
	m.G0 = b
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if k == g {
		f = g
		goto c
	}
	l = Fn28022(m, l0)
	a = m.M
	if k == 47 {
		goto g
	}
	if l2 != 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, _consts[102]))
	h = *(*int32)(unsafe.Add(a, _consts[103]))
	if b == 0 {
		goto i
	}
	z = Fn28022(m, h)
	a = m.M
	if 4096 < uint32(z+1) {
		goto j
	}
	A = Fn28016(m, b, h)
	a = m.M
	p = A
k:
	d = p
d:
	if d != 0 {
		goto e
	}
	if l0 == y {
		goto e
	}
	i = Fn12042(m, l0, 67108864, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if i != -1 {
		goto l
	}
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(H)
b:
	J = Fn9499(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = J
	L = Fn28022(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = L
	N = Fn11814(m, b+4104, l0, l4)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto m
	}
	if l1 != 0 {
		goto n
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	T = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	U = Fn9500(m, S, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	u = W
	v = U
o:
	Fn9443(m, u)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	j = v
f:
	f = j
c:
	m.G0 = b + 4112
	return f
g:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(x)
	goto b
h:
	if 4095 < uint32(l3) {
		f = g
		goto c
	}
	n = l3 + 1
	if n == 0 {
		goto b
	}
	base.MemoryCopy(m, b, l2, n)
	goto b
e:
	if d != 0 {
		goto b
	}
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(I)
	goto b
i:
	o = Fn28018(m, h)
	a = m.M
	if o != 0 {
		p = o
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[97])) = 48
	d = 0
	goto d
j:
	*(*int32)(unsafe.Add(a, _consts[97])) = 68
	d = 0
	goto d
a:
	return 0
l:
	q = 4095
	if uint32(q) <= uint32(l) {
		goto p
	}
	c = l
q:
	if l1 != 0 {
		goto r
	}
	E = Fn9500(m, l0, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn12030(m, i)
	a = m.M
	j = E
	goto f
p:
	c = q
	goto q
r:
	if c != 0 {
		goto s
	}
t:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+c))) = uint8(C)
	D = Fn12030(m, i)
	a = m.M
	j = l1
	goto f
s:
	base.MemoryCopy(m, l1, l0, c)
	goto t
m:
	P = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	Fn9443(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = 0
	goto c
n:
	r = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	s = 4095
	t = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	if uint32(s) <= uint32(t) {
		goto u
	}
	e = t
v:
	if e != 0 {
		goto w
	}
x:
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+e))) = uint8(R)
	u = r
	v = l1
	goto o
u:
	e = s
	goto v
w:
	base.MemoryCopy(m, l1, r, e)
	goto x
}
func Fn8943(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bq, b, c, br, W, X, Y, n, A, o, B, C, f, Z, bs, bt int32
	var aa, p, q, D, ab, E, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var F, am, G, an, ao, ap, aq, bu, ar, g, as, at, au, bv, bw, d int32
	var bx, av, aw, ax, r, H, s, I, J, h, ay, by, bz, az, t, u int32
	var K, aA, L, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, N, aL, O int32
	var aM, aN, aO, aP, bA, aQ, i, aR, aS, aT, bB, bC, e, bD, aU, aV int32
	var aW, v, P, w, Q, R, j, aX, bE, bF, aY, x, y, S, aZ, T int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, U, ba, V, bb, bc, bd int32
	var be, bG, bf, k, bg, bH, bI, bJ, l, bK, bh, bi, bL, bj, z, bM int32
	var bN, bO, bk, bl, bP, bQ, bm, bn, bR, bS, bT, bU, bV int32
	var bo, bW, bX, bp, bY int64
	_, _, _, _ = bK, bP, bR, bU
	bq = m.G0
	b = bq - 4288
	m.G0 = b
	switch l0 - 1 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
	case 5:
		goto o
	}
b:
	m.G0 = b + 4288
	return
o:
	bJ = m.G0
	l = bJ - 16
	m.G0 = l
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	bo = 1000000000
	bK = Fn27780(m, 0, bo, l+8)
	a = m.M
	bW = *(*int64)(unsafe.Add(a, uint32(l)+8))
	bX = base.I64_div_u_s(bW, bo)
	if b+4232 != 0 {
		goto p
	}
q:
	m.G0 = l + 16
	bh = b + 4240
	bp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	if 18310926899920143615 <= uint64(bp-67908586878892801) {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, _consts[97])) = 61
	bj = 0
t:
	z = Fn27848(m, bj, b+4176)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if z != 0 {
		goto u
	}
	bm = *(*int32)(unsafe.Add(a, _consts[102]))
	if bm != 0 {
		goto v
	}
	bn = 9227324
w:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bn
	bR = Fn9116(m, b+80, 4096, 9347348, b+48)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
x:
	bT = *(*int32)(unsafe.Add(a, _consts[105]))
	bU = Fn27971(m, b+80, bT)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto b
n:
	e = Fn9499(m, l1)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aU = 0
	if e == aU {
		goto y
	}
	aV = -4
	aW = aV - e
	v = aU
	P = e + 3
	w = e + 4
	Q = aV
	R = aW
z:
	j = e + v
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aX != 58 {
		goto A
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	if bE != 47 {
		goto c
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(j+2))))
	if bF != 47 {
		goto c
	}
	aY = j + 3
	x = P
	y = 0
B:
	S = j + y
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(S+3))))
	if aZ == 0 {
		goto d
	}
	if aZ == 64 {
		goto C
	}
	bf = 1
	x = x + bf
	y = y + bf
	goto B
m:
	d = Fn9499(m, l1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	av = 0
	if d == av {
		goto D
	}
	aw = -4
	ax = aw - d
	r = av
	H = d + 3
	s = d + 4
	I = aw
	J = ax
E:
	h = d + r
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ay != 58 {
		goto F
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	if by != 47 {
		goto e
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	if bz != 47 {
		goto e
	}
	az = h + 3
	t = H
	u = 0
G:
	K = h + u
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(K+3))))
	if aA == 0 {
		goto f
	}
	if aA == 64 {
		goto H
	}
	aQ = 1
	t = t + aQ
	u = u + aQ
	goto G
l:
	c = Fn9499(m, l1)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	W = 0
	if c == W {
		goto I
	}
	X = -4
	Y = X - c
	n = W
	A = c + 3
	o = c + 4
	B = X
	C = Y
J:
	f = c + n
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if Z != 58 {
		goto K
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	if bs != 47 {
		goto g
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	if bt != 47 {
		goto g
	}
	aa = f + 3
	p = A
	q = 0
L:
	D = f + q
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(D+3))))
	if ab == 0 {
		goto h
	}
	if ab == 64 {
		goto M
	}
	ar = 1
	p = p + ar
	q = q + ar
	goto L
a:
	return
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	at = *(*int32)(unsafe.Add(a, _consts[106]))
	if at != 0 {
		goto N
	}
	au = 9357320
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
	Fn8929(m, 8851681, 2, 9258204, b)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Fn9443(m, c)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto b
I:
	as = 9357320
	goto i
g:
	g = 1
	n = n + g
	A = A + g
	o = o + g
	B = B - g
	C = C - g
	goto J
h:
	as = c
	goto i
K:
	if Z == 0 {
		goto h
	}
	goto g
M:
	if 4 <= uint32(q+3) {
		goto P
	}
	ak = 64
	al = aa
Q:
	F = D + 4
	am = ak
	G = al
R:
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(am)
	an = 1
	ao = G + an
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ap != 0 {
		F = F + an
		am = ap
		G = ao
		goto R
	}
	aq = ao
S:
	bu = 0
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(bu)
	goto h
P:
	if uint32(p) < uint32(o) {
		goto T
	}
	E = p
U:
	ac = E + Y - n
	if 2 <= uint32(ac) {
		goto V
	}
	ad = ac
W:
	ae = ad + 1
	if ae != 0 {
		goto X
	}
Y:
	af = 2
	ag = E + C
	if uint32(af) <= uint32(ag) {
		goto Z
	}
	ah = ag
aa:
	ai = c + ah - B
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(D+3))))
	if aj == 0 {
		aq = ai
		goto S
	}
	ak = aj
	al = ai
	goto Q
T:
	E = o
	goto U
V:
	ad = 2
	goto W
X:
	base.MemoryFill(m, aa, int32(46), ae)
	goto Y
Z:
	ah = af
	goto aa
N:
	au = at
	goto O
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aR
	aS = *(*int32)(unsafe.Add(a, _consts[106]))
	if aS != 0 {
		goto ab
	}
	aT = 9357320
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aT
	Fn11878(m, 0, 9258258, b+16)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	Fn9443(m, d)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto b
D:
	aR = 9357320
	goto j
e:
	i = 1
	r = r + i
	H = H + i
	s = s + i
	I = I - i
	J = J - i
	goto E
f:
	aR = d
	goto j
F:
	if ay == 0 {
		goto f
	}
	goto e
H:
	if 4 <= uint32(u+3) {
		goto ad
	}
	aJ = 64
	aK = az
ae:
	N = K + 4
	aL = aJ
	O = aK
af:
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(aL)
	aM = 1
	aN = O + aM
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if aO != 0 {
		N = N + aM
		aL = aO
		O = aN
		goto af
	}
	aP = aN
ag:
	bA = 0
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(bA)
	goto f
ad:
	if uint32(t) < uint32(s) {
		goto ah
	}
	L = t
ai:
	aB = L + ax - r
	if 2 <= uint32(aB) {
		goto aj
	}
	aC = aB
ak:
	aD = aC + 1
	if aD != 0 {
		goto al
	}
am:
	aE = 2
	aF = L + J
	if uint32(aE) <= uint32(aF) {
		goto an
	}
	aG = aF
ao:
	aH = d + aG - I
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(K+3))))
	if aI == 0 {
		aP = aH
		goto ag
	}
	aJ = aI
	aK = aH
	goto ae
ah:
	L = s
	goto ai
aj:
	aC = 2
	goto ak
al:
	base.MemoryFill(m, az, int32(46), aD)
	goto am
an:
	aG = aE
	goto ao
ab:
	aT = aS
	goto ac
k:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bg
	Fn8929(m, 0, 2, 8753186, b+32)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	Fn9443(m, e)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto b
y:
	bg = 9357320
	goto k
c:
	k = 1
	v = v + k
	P = P + k
	w = w + k
	Q = Q - k
	R = R - k
	goto z
d:
	bg = e
	goto k
A:
	if aX == 0 {
		goto d
	}
	goto c
C:
	if 4 <= uint32(y+3) {
		goto ap
	}
	a8 = 64
	a9 = aY
aq:
	U = S + 4
	ba = a8
	V = a9
ar:
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(ba)
	bb = 1
	bc = V + bb
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if bd != 0 {
		U = U + bb
		ba = bd
		V = bc
		goto ar
	}
	be = bc
as:
	bG = 0
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(bG)
	goto d
ap:
	if uint32(x) < uint32(w) {
		goto at
	}
	T = x
au:
	a0 = T + aW - v
	if 2 <= uint32(a0) {
		goto av
	}
	a1 = a0
aw:
	a2 = a1 + 1
	if a2 != 0 {
		goto ax
	}
ay:
	a3 = 2
	a4 = T + R
	if uint32(a3) <= uint32(a4) {
		goto az
	}
	a5 = a4
aA:
	a6 = e + a5 - Q
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(S+3))))
	if a7 == 0 {
		be = a6
		goto as
	}
	a8 = a7
	a9 = a6
	goto aq
at:
	T = w
	goto au
av:
	a1 = 2
	goto aw
ax:
	base.MemoryFill(m, aY, int32(46), a2)
	goto ay
az:
	a5 = a3
	goto aA
p:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = bX
	goto q
r:
	bi = 0
	Fn27852(m, b+4272, b+4276, bi, b+4280)
	a = m.M
	bY = int64(*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))))
	bL = Fn27849(m, bp+bY, bh)
	a = m.M
	if bi <= bL {
		bj = bh
		goto t
	}
	goto s
u:
	bN = Fn28022(m, z)
	a = m.M
	bO = 0
	*(*uint8)(unsafe.Add(a, uint32(bN+z-1))) = uint8(bO)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	bk = *(*int32)(unsafe.Add(a, _consts[102]))
	if bk != 0 {
		goto aB
	}
	bl = 9227324
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bl
	bP = Fn9116(m, b+80, 4096, 9347327, b - -64)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto x
aB:
	bl = bk
	goto aC
v:
	bn = bm
	goto w
}
func Fn8991(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, q, b, r, f, s, t, g, u, v, d, h, w, x, y, i int32
	var j, z, A, B, C, D, E, F, G, H, I, k, J, K, l, L int32
	var n, N, O, o, P int32
	var c, p int64
	_, _, _, _ = t, x, G, I
	e = 0
	q = m.G0
	b = q - 48
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, _consts[108]))
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if r == e {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, _consts[109]))
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	if 2 <= f {
		goto h
	}
	t = 25635888
	g = *(*int32)(unsafe.Add(a, _consts[109]))
	if g <= 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, _consts[110]))
	v = *(*int32)(unsafe.Add(a, _consts[111]))
	d = u + v*(g-1)
j:
	if d == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if w&32 != 0 {
		goto e
	}
	x = Fn8993(m, h, b+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if z == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if A == 0 {
		goto c
	}
	Fn8985(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if C&2 != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+32))
	E = *(*int32)(unsafe.Add(a, uint32(b)+40))
	F = *(*int32)(unsafe.Add(a, _consts[113]))
	G = m.T0[F].(func(*base.Module, int32, int32) int32)(m, D, E)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = 25635920
	k = *(*int32)(unsafe.Add(a, _consts[112]))
	if k&1 != 0 {
		goto k
	}
	l = k
l:
	*(*int32)(unsafe.Add(a, _consts[112])) = l | 8
c:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if L&1 == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if n == 0 {
		goto f
	}
	Fn9443(m, n)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
f:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if O&1 == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if o == 0 {
		goto g
	}
	Fn9443(m, o)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
g:
	m.G0 = b + 48
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	goto b
h:
	Fn11760(m, 0, 7146, b+12)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto b
	}
a:
	return
e:
	i = b + 16
	p = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = p
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	goto b
i:
	d = 0
	goto j
k:
	Fn9106(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[112]))
	l = K
	goto l
}
func Fn9120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, V, b, A, e, k, W, X, r, Y, f, s, l, n, B, C int32
	var D, h, o, E, F, G, Z, H, aa, t, u, I, ab, J, K, ac int32
	var p, ad, q, ae, L, N, af, i, ag, O, v, w, x, ah, j, ai int32
	var y, P, z, Q, R, c, d int32
	var S, T, aj, ak, U int64
	g = 0
	V = m.G0
	b = V - 65552
	m.G0 = b
	if l2 == g {
		goto i
	}
	A = g
	e = g
	k = l2
j:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if W != 2 {
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if X&1 == 0 {
		goto b
	}
	S = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if S == -1 {
		goto k
	}
	T = 1000
	aj = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	ak = base.I64_div_s(aj, T)
	r = base.I32_wrap_i64(S*T + ak)
c:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = Y
	s = b + 65544
	l = s
	n = 1
l:
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	if 0 <= B {
		goto m
	}
	if uint32(n) < uint32(f) {
		goto d
	}
n:
	ac = Fn12033(m, s, f, r)
	a = m.M
	p = ac
e:
	ad = int32(*(*int16)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))))
	if 0 < p {
		goto o
	}
	q = p
p:
	if q != -1 {
		goto q
	}
	ae = *(*int32)(unsafe.Add(a, _consts[97]))
	if ae == 27 {
		goto c
	}
q:
	if q == 0 {
		goto r
	}
	if 0 <= q {
		goto b
	}
	c = -1
	d = e
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	m.G0 = b + 65552
	return c
i:
	c = g
	d = g
	goto a
s:
	c = z
	d = y
	goto a
b:
	L = 65536
	if uint32(L) <= uint32(k) {
		goto t
	}
	N = k
f:
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = Fn12026(m, af, b, N)
	a = m.M
	if i < 0 {
		goto u
	}
v:
	O = -1
	if i < 0 {
		c = O
		d = e
		goto a
	}
	if i == 0 {
		goto w
	}
	v = b
	w = e
	x = i
g:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn12027(m, ah, v, x)
	a = m.M
	if j < 0 {
		goto x
	}
y:
	if j <= 0 {
		c = O
		d = w
		goto a
	}
	y = j + w
	P = x - j
	if P != 0 {
		v = j + v
		w = y
		x = P
		goto g
	}
	z = 0
	if l2 != -1 {
		goto z
	}
	Q = z
A:
	R = k - Q
	if R != 0 {
		A = z
		e = y
		k = R
		goto j
	}
	goto s
k:
	r = -1
	goto c
d:
	l = l + 8
	n = n + 1
	goto l
h:
	if C == D {
		goto n
	}
	h = Fn28044(m, 8)
	a = m.M
	if h != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[97])) = 48
	p = -1
	goto e
m:
	C = Fn12040(m, B)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(f) <= uint32(n) {
		goto h
	}
	if C != D {
		goto h
	}
	goto d
B:
	o = 0
	E = f
C:
	F = o + h
	U = *(*int64)(unsafe.Add(a, uint32(s+o)))
	*(*int64)(unsafe.Add(a, uint32(F))) = U
	G = base.I32_wrap_i64(U)
	if 0 <= G {
		goto D
	}
E:
	H = E - 1
	if H != 0 {
		o = o + 8
		E = H
		goto C
	}
	aa = Fn12033(m, h, f, r)
	a = m.M
	t = h + 6
	u = b + 65550
	I = 1
F:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(ab)
	J = 8
	K = I - 1
	if K != 0 {
		t = t + J
		u = u + J
		I = K
		goto F
	}
	Fn28045(m, h)
	a = m.M
	p = aa
	goto e
D:
	Z = Fn12040(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F))) = Z
	goto E
o:
	q = ad
	goto p
r:
	c = A
	d = e
	goto a
t:
	N = L
	goto f
u:
	ag = *(*int32)(unsafe.Add(a, _consts[97]))
	if ag == 27 {
		goto f
	}
	goto v
w:
	c = 0
	d = e
	goto a
x:
	ai = *(*int32)(unsafe.Add(a, _consts[97]))
	if ai == 27 {
		goto g
	}
	goto y
z:
	Q = i
	goto A
}
func Fn9304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, b, h, o, p, d, e, q, i, r, c, s, t, u, v, w int32
	var x, y, j, z, g, A, B, C, D, E, k, F, G, l, H, f int32
	n = m.G0
	b = n - 80
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn9302(m, h, l4, b+16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if p == 0 {
		goto d
	}
	d = Fn28022(m, l1)
	a = m.M
	e = Fn9490(m, d&-8+24)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	i = e + 16
	if d != 0 {
		goto e
	}
f:
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(d+i))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	c = Fn9465(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(t)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 8386112020011577973
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	v = Fn10041(m, u, c, b - -64, 2, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if x&64 != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	j = y - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto c
	}
	Fn9443(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	g = -1
	Fn11805(m, b+32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn11805(m, b+16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if v == -1 {
		goto g
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if k != 7 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn9296(m, F, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = 0
i:
	Fn11805(m, b - -64)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = l
b:
	m.G0 = b + 80
	return f
a:
	return 0
d:
	f = -1
	goto b
e:
	base.MemoryCopy(m, i, l1, d)
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 16
	Fn9220(m, l0, l4, 8, 2, 1, 39, 9290486, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = g
	goto b
h:
	if k != 0 {
		l = g
		goto i
	}
	f = g
	goto b
}
func Fn9309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, g, n, o, d, e, p, h, q, c, r, s, t, u, v int32
	var w, x, y, z, i, A, B, C, D, E, F, j, f, G, k int32
	l = m.G0
	b = l - 80
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn9302(m, g, l3, b+16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if o == 0 {
		goto d
	}
	d = Fn28022(m, l1)
	a = m.M
	e = Fn9490(m, d&-8+24)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	h = e + 16
	if d != 0 {
		goto e
	}
f:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(d+h))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	c = Fn9464(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 21474836480
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(s)
	t = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	u = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(u)
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	w = Fn10041(m, v, c, b - -64, 2, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if y&64 != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	i = z - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto b
	}
	Fn9443(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	Fn11805(m, b+32)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn11805(m, b+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if w == -1 {
		goto g
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if j&254 != 2 {
		f = 0
		goto c
	}
	f = base.B2i32(j == 3)
c:
	Fn11805(m, b - -64)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = f
h:
	m.G0 = b + 80
	return k
a:
	return 0
d:
	k = 0
	goto h
e:
	base.MemoryCopy(m, h, l1, d)
	goto f
g:
	D = *(*int32)(unsafe.Add(a, uint32(g)+12))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 16
	Fn9220(m, l0, l3, 8, 2, 1, 39, 9290519, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = 0
	goto c
}
func Fn9436(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cG, r, cH, cI, aL, b, q, cJ, D, aM, i, cK, cL, cM, E, cN int32
	var F, aN, cO, aO, cP, cQ, cR, cS, t, G, aP, aQ, u, aR, aS, cT int32
	var cU, cV, cW, ag, aT, aU, cX, cY, aV, aW, cZ, aX, e, c0, c1, aY int32
	var c2, aZ, c3, ah, c4, a0, c5, a1, ai, a2, c6, c7, a3, c8, a4, a5 int32
	var a6, a7, aj, H, c9, da, a8, db, dc, I, a9, dd, ba, de, df, J int32
	var bb, bc, K, bd, v, dg, be, bf, dh, ak, bg, bh, di, bi, dj, dk int32
	var L, N, bj, O, P, bk, dl, bl, dm, bm, al, am, an, bn, bo, dn int32
	var bp, s, bq, br, bs, Q, R, bt, do, dp, dq, ao, ap, j, dr, S int32
	var bu, k, ds, dt, du, T, dv, U, bv, dw, bw, dx, dy, dz, dA, w int32
	var V, bx, by, x, bz, bA, dB, dC, dD, dE, aq, bB, bC, dF, dG, bD int32
	var bE, dH, bF, f, dI, dJ, bG, dK, bH, dL, ar, dM, bI, dN, bJ, dO int32
	var bK, dP, as, l, dQ, W, bL, n, dR, dS, dT, X, dU, Y, bM, dV int32
	var bN, dW, dX, dY, dZ, y, Z, bO, bP, z, bQ, bR, d0, d1, d2, d3 int32
	var at, bS, bT, d4, d5, bU, bV, d6, bW, g, d7, d8, bX, d9, bY, ea int32
	var au, eb, bZ, ec, b0, ed, b1, ee, av, o, ef, aa, b2, p, eg, eh int32
	var ei, ab, ej, ac, b3, ek, b4, el, em, en, eo, A, ad, b5, b6, B int32
	var b7, b8, ep, eq, er, es, aw, b9, ca, et, eu, cb, cc, ev, cd, h int32
	var ew, ex, ce, ey, cf, ez, ax, eA, cg, eB, ch, eC, ci, eD, eE, ay int32
	var eF, c, cj, eG, eH, ck, az, eI, eJ, eK, eL, cl, cm, eM, eN, cn int32
	var eO, eP, aA, aB, co, aC, eQ, d, eR, aD, cp, eS, eT, cq, eU, cr int32
	var eV, eW, aE, aF, cs, eX, ae, ct, C, aG, eY, aH, eZ, cu, e0, cv int32
	var cw, cx, aI, cy, e1, af, cz, cA, cB, cC, aJ, e2, cD, cE, aK, e3 int32
	var cF int32
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = cG + l2*56
	cH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = cH & 2147483647
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aL = *(*int32)(unsafe.Add(a, uint32(cI+l2<<2)))
	if aL != 0 {
		goto q
	}
r:
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if uint32(s) < uint32(s+bq) {
		goto s
	}
t:
	aC = 0
	eQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = eQ + l2*56
	eR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if eR != 0 {
		goto u
	}
v:
	cr = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if cr != 0 {
		goto w
	}
x:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	cA = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if cA < 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cC = cB + cA*56
	aJ = *(*int32)(unsafe.Add(a, uint32(cC)+40))
	if l2 == aJ {
		goto y
	}
	if aJ < 0 {
		goto a
	}
	cD = aJ
z:
	cE = cB + cD*56
	aK = *(*int32)(unsafe.Add(a, uint32(cE)+44))
	if aK < 0 {
		goto a
	}
	if l2 != aK {
		cD = aK
		goto z
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(cE)+44)) = e3
a:
	cF = -1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = cF
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = cF
	return
q:
	b = aL
A:
	q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	D = cJ + q<<5
	aM = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if aM == 0 {
		goto d
	}
	i = aM
B:
	cK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if cK < 0 {
		goto C
	}
	cR = *(*int32)(unsafe.Add(a, uint32(i)+56))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	t = 1
	G = cS
e:
	aP = *(*int32)(unsafe.Add(a, uint32(i)+64))
	aQ = 0
	if t != 1 {
		goto D
	}
	aT = aQ
E:
	aU = aT << 2
	cX = *(*int32)(unsafe.Add(a, uint32(aP+aU)))
	if cX != q {
		goto f
	}
	cY = *(*int32)(unsafe.Add(a, uint32(i)+56))
	*(*int32)(unsafe.Add(a, uint32(cY+aU))) = 0
f:
	if G != 0 {
		i = G
		goto B
	}
d:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if aV <= aW {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = -1
	ai = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a3 = base.B2i32(ai <= c7)
	if a3 == ai {
		goto H
	}
	a6 = 1
I:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aj = ai
J:
	H = *(*int32)(unsafe.Add(a, uint32(a7+aj<<2)))
	if a3 == 0 {
		goto K
	}
	db = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	J = dc
b:
	bb = a2 + H<<5
	bc = bb + 20
	K = *(*int32)(unsafe.Add(a, uint32(bb)+20))
	bd = base.B2i32(K == 0)
	if K == 0 {
		O = bc
		P = bd
		goto c
	}
	if b == K {
		O = bc
		P = bd
		goto c
	}
	v = K
L:
	dg = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if dg < 0 {
		goto M
	}
	dk = *(*int32)(unsafe.Add(a, uint32(v)+56))
	L = dk
N:
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	bj = base.B2i32(N == 0)
	if N == 0 {
		O = L
		P = bj
		goto c
	}
	if b != N {
		v = N
		goto L
	}
	O = L
	P = bj
c:
	if P == 0 {
		goto O
	}
P:
	bk = aj + 1
	if bk != a6 {
		aj = bk
		goto J
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bl = dl
Q:
	dm = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bm = dm + bl<<2
	al = *(*int32)(unsafe.Add(a, uint32(bm)))
	if b != al {
		goto R
	}
	bn = al
	bo = bm
S:
	dn = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = -1
	*(*int32)(unsafe.Add(a, uint32(a2+c6<<5)+16)) = 0
	bp = *(*int32)(unsafe.Add(a, uint32(b)))
	if bp != 0 {
		b = bp
		goto A
	}
	goto r
C:
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(i)+48))
	E = *(*int32)(unsafe.Add(a, uint32(cL+cM*56)+20))
	if E == 0 {
		goto d
	}
	cN = *(*int32)(unsafe.Add(a, uint32(i)+64))
	F = 0
	aN = E
T:
	cO = *(*int32)(unsafe.Add(a, uint32(F+cN)))
	if cO == q {
		goto U
	}
	aO = aN - 1
	if aO != 0 {
		F = F + 4
		aN = aO
		goto T
	}
	t = E
	G = 0
	goto e
U:
	cP = *(*int32)(unsafe.Add(a, uint32(i)+56))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP+F)))
	t = E
	G = cQ
	goto e
D:
	u = 0
	aR = aQ
V:
	aS = u + aP
	cT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if q == cT {
		goto W
	}
X:
	cV = *(*int32)(unsafe.Add(a, uint32(aS+4)))
	if q == cV {
		goto Y
	}
Z:
	ag = aR + 2
	if t&-2 != ag {
		u = u + 8
		aR = ag
		goto V
	}
	if t&1 == 0 {
		goto f
	}
	aT = ag
	goto E
W:
	cU = *(*int32)(unsafe.Add(a, uint32(i)+56))
	*(*int32)(unsafe.Add(a, uint32(cU+u))) = 0
	goto X
Y:
	cW = *(*int32)(unsafe.Add(a, uint32(i)+56))
	*(*int32)(unsafe.Add(a, uint32(cW+u+4))) = 0
	goto Z
F:
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aX = aW
aa:
	e = cZ + aX*36
	c0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if q != c0 {
		goto ab
	}
	aZ = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aZ
	ah = c3
ac:
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if q == c4 {
		goto ad
	}
ae:
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if q == c5 {
		goto af
	}
ag:
	if 0 <= ah {
		aX = ah
		goto aa
	}
	goto G
ab:
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if c1 == q {
		goto ah
	}
	aY = 32
ai:
	c2 = *(*int32)(unsafe.Add(a, uint32(e+aY)))
	ah = c2
	goto ac
ah:
	aY = 28
	goto ai
ad:
	a0 = -1
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = a0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a0
	goto ae
af:
	a1 = -1
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = a1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a1
	goto ag
H:
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	a5 = *(*int32)(unsafe.Add(a, uint32(c8+a4*56)+20))
	if a5 == 0 {
		bl = a4
		goto Q
	}
	a6 = a5
	goto I
aj:
	I = 0
	a9 = a8
ak:
	dd = *(*int32)(unsafe.Add(a, uint32(I+a7)))
	if dd == H {
		goto al
	}
	ba = a9 - 1
	if ba != 0 {
		I = I + 4
		a9 = ba
		goto ak
	}
	J = 0
	goto b
K:
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	da = *(*int32)(unsafe.Add(a, uint32(b)+48))
	a8 = *(*int32)(unsafe.Add(a, uint32(c9+da*56)+20))
	if a8 != 0 {
		goto aj
	}
	J = 0
	goto b
al:
	de = *(*int32)(unsafe.Add(a, uint32(b)+56))
	df = *(*int32)(unsafe.Add(a, uint32(de+I)))
	J = df
	goto b
M:
	be = 0
	bf = *(*int32)(unsafe.Add(a, uint32(v)+64))
	dh = *(*int32)(unsafe.Add(a, uint32(bf)))
	if H != dh {
		goto am
	}
	bi = be
an:
	dj = *(*int32)(unsafe.Add(a, uint32(v)+56))
	L = dj + bi<<2
	goto N
am:
	ak = bf + 4
	bg = be
ao:
	bh = bg + 1
	di = *(*int32)(unsafe.Add(a, uint32(ak)))
	if H != di {
		ak = ak + 4
		bg = bh
		goto ao
	}
	bi = bh
	goto an
O:
	*(*int32)(unsafe.Add(a, uint32(O))) = J
	goto P
R:
	am = al
ap:
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if an != b {
		am = an
		goto ap
	}
	bn = an
	bo = am
	goto S
s:
	br = s
	bs = bq
	Q = s * 28
	R = s * 36
	bt = s
aq:
	do = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(do+Q+24))))
	if dp != 0 {
		goto ar
	}
	aA = br
	aB = bs
as:
	co = bt + 1
	if uint32(co) < uint32(aA+aB) {
		br = aA
		bs = aB
		Q = Q + 28
		R = R + 36
		bt = co
		goto aq
	}
	goto t
ar:
	dq = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ao = dq + R
	ap = ao + 12
	j = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 0 <= j {
		goto at
	}
au:
	as = ao + 16
	l = *(*int32)(unsafe.Add(a, uint32(as)))
	if 0 <= l {
		goto av
	}
aw:
	av = ao + 20
	o = *(*int32)(unsafe.Add(a, uint32(av)))
	if 0 <= o {
		goto ax
	}
ay:
	eE = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ay = eE + Q
	eF = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	c = eF + R
	cj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 <= cj {
		goto az
	}
aA:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 <= az {
		goto aB
	}
aC:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 0 <= cm {
		goto aD
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(ay)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = -1
	eO = *(*int32)(unsafe.Add(a, uint32(r)+12))
	eP = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aA = eP
	aB = eO
	goto as
at:
	dr = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	S = dr + j<<5
	bu = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if bu == 0 {
		goto g
	}
	k = bu
aF:
	ds = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ds < 0 {
		goto aG
	}
	dz = *(*int32)(unsafe.Add(a, uint32(k)+56))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	w = 1
	V = dA
h:
	bx = *(*int32)(unsafe.Add(a, uint32(k)+64))
	by = 0
	if w != 1 {
		goto aH
	}
	bB = by
aI:
	bC = bB << 2
	dF = *(*int32)(unsafe.Add(a, uint32(bx+bC)))
	if dF != j {
		goto i
	}
	dG = *(*int32)(unsafe.Add(a, uint32(k)+56))
	*(*int32)(unsafe.Add(a, uint32(dG+bC))) = 0
i:
	if V != 0 {
		k = V
		goto aF
	}
g:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if bD <= bE {
		goto aJ
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = -1
	dO = *(*int32)(unsafe.Add(a, uint32(ap)))
	bK = -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bK
	dP = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(dP+dO<<5)+8)) = bK
	goto au
aG:
	dt = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	du = *(*int32)(unsafe.Add(a, uint32(k)+48))
	T = *(*int32)(unsafe.Add(a, uint32(dt+du*56)+20))
	if T == 0 {
		goto g
	}
	dv = *(*int32)(unsafe.Add(a, uint32(k)+64))
	U = 0
	bv = T
aL:
	dw = *(*int32)(unsafe.Add(a, uint32(U+dv)))
	if dw == j {
		goto aM
	}
	bw = bv - 1
	if bw != 0 {
		U = U + 4
		bv = bw
		goto aL
	}
	w = T
	V = 0
	goto h
aM:
	dx = *(*int32)(unsafe.Add(a, uint32(k)+56))
	dy = *(*int32)(unsafe.Add(a, uint32(dx+U)))
	w = T
	V = dy
	goto h
aH:
	x = 0
	bz = by
aN:
	bA = x + bx
	dB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if j == dB {
		goto aO
	}
aP:
	dD = *(*int32)(unsafe.Add(a, uint32(bA+4)))
	if j == dD {
		goto aQ
	}
aR:
	aq = bz + 2
	if w&-2 != aq {
		x = x + 8
		bz = aq
		goto aN
	}
	if w&1 == 0 {
		goto i
	}
	bB = aq
	goto aI
aO:
	dC = *(*int32)(unsafe.Add(a, uint32(k)+56))
	*(*int32)(unsafe.Add(a, uint32(dC+x))) = 0
	goto aP
aQ:
	dE = *(*int32)(unsafe.Add(a, uint32(k)+56))
	*(*int32)(unsafe.Add(a, uint32(dE+x+4))) = 0
	goto aR
aJ:
	dH = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bF = bE
aS:
	f = dH + bF*36
	dI = *(*int32)(unsafe.Add(a, uint32(f)))
	if j != dI {
		goto aT
	}
	bH = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bH
	dL = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bH
	ar = dL
aU:
	dM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if j == dM {
		goto aV
	}
aW:
	dN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if j == dN {
		goto aX
	}
aY:
	if 0 <= ar {
		bF = ar
		goto aS
	}
	goto aK
aT:
	dJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if dJ == j {
		goto aZ
	}
	bG = 32
a0:
	dK = *(*int32)(unsafe.Add(a, uint32(f+bG)))
	ar = dK
	goto aU
aZ:
	bG = 28
	goto a0
aV:
	bI = -1
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = bI
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bI
	goto aW
aX:
	bJ = -1
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = bJ
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bJ
	goto aY
av:
	dQ = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	W = dQ + l<<5
	bL = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if bL == 0 {
		goto j
	}
	n = bL
a1:
	dR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if dR < 0 {
		goto a2
	}
	dY = *(*int32)(unsafe.Add(a, uint32(n)+56))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	y = 1
	Z = dZ
k:
	bO = *(*int32)(unsafe.Add(a, uint32(n)+64))
	bP = 0
	if y != 1 {
		goto a3
	}
	bS = bP
a4:
	bT = bS << 2
	d4 = *(*int32)(unsafe.Add(a, uint32(bO+bT)))
	if d4 != l {
		goto l
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(n)+56))
	*(*int32)(unsafe.Add(a, uint32(d5+bT))) = 0
l:
	if Z != 0 {
		n = Z
		goto a1
	}
j:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if bU <= bV {
		goto a5
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = -1
	ed = *(*int32)(unsafe.Add(a, uint32(as)))
	b1 = -1
	*(*int32)(unsafe.Add(a, uint32(as))) = b1
	ee = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(ee+ed<<5)+8)) = b1
	goto aw
a2:
	dS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(n)+48))
	X = *(*int32)(unsafe.Add(a, uint32(dS+dT*56)+20))
	if X == 0 {
		goto j
	}
	dU = *(*int32)(unsafe.Add(a, uint32(n)+64))
	Y = 0
	bM = X
a7:
	dV = *(*int32)(unsafe.Add(a, uint32(Y+dU)))
	if dV == l {
		goto a8
	}
	bN = bM - 1
	if bN != 0 {
		Y = Y + 4
		bM = bN
		goto a7
	}
	y = X
	Z = 0
	goto k
a8:
	dW = *(*int32)(unsafe.Add(a, uint32(n)+56))
	dX = *(*int32)(unsafe.Add(a, uint32(dW+Y)))
	y = X
	Z = dX
	goto k
a3:
	z = 0
	bQ = bP
a9:
	bR = z + bO
	d0 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if l == d0 {
		goto ba
	}
bb:
	d2 = *(*int32)(unsafe.Add(a, uint32(bR+4)))
	if l == d2 {
		goto bc
	}
bd:
	at = bQ + 2
	if y&-2 != at {
		z = z + 8
		bQ = at
		goto a9
	}
	if y&1 == 0 {
		goto l
	}
	bS = at
	goto a4
ba:
	d1 = *(*int32)(unsafe.Add(a, uint32(n)+56))
	*(*int32)(unsafe.Add(a, uint32(d1+z))) = 0
	goto bb
bc:
	d3 = *(*int32)(unsafe.Add(a, uint32(n)+56))
	*(*int32)(unsafe.Add(a, uint32(d3+z+4))) = 0
	goto bd
a5:
	d6 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bW = bV
be:
	g = d6 + bW*36
	d7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if l != d7 {
		goto bf
	}
	bY = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bY
	ea = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bY
	au = ea
bg:
	eb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if l == eb {
		goto bh
	}
bi:
	ec = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if l == ec {
		goto bj
	}
bk:
	if 0 <= au {
		bW = au
		goto be
	}
	goto a6
bf:
	d8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if d8 == l {
		goto bl
	}
	bX = 32
bm:
	d9 = *(*int32)(unsafe.Add(a, uint32(g+bX)))
	au = d9
	goto bg
bl:
	bX = 28
	goto bm
bh:
	bZ = -1
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = bZ
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bZ
	goto bi
bj:
	b0 = -1
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = b0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b0
	goto bk
ax:
	ef = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aa = ef + o<<5
	b2 = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	if b2 == 0 {
		goto m
	}
	p = b2
bn:
	eg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if eg < 0 {
		goto bo
	}
	en = *(*int32)(unsafe.Add(a, uint32(p)+56))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	A = 1
	ad = eo
n:
	b5 = *(*int32)(unsafe.Add(a, uint32(p)+64))
	b6 = 0
	if A != 1 {
		goto bp
	}
	b9 = b6
bq:
	ca = b9 << 2
	et = *(*int32)(unsafe.Add(a, uint32(b5+ca)))
	if et != o {
		goto o
	}
	eu = *(*int32)(unsafe.Add(a, uint32(p)+56))
	*(*int32)(unsafe.Add(a, uint32(eu+ca))) = 0
o:
	if ad != 0 {
		p = ad
		goto bn
	}
m:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if cb <= cc {
		goto br
	}
bs:
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = -1
	eC = *(*int32)(unsafe.Add(a, uint32(av)))
	ci = -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ci
	eD = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(eD+eC<<5)+8)) = ci
	goto ay
bo:
	eh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(p)+48))
	ab = *(*int32)(unsafe.Add(a, uint32(eh+ei*56)+20))
	if ab == 0 {
		goto m
	}
	ej = *(*int32)(unsafe.Add(a, uint32(p)+64))
	ac = 0
	b3 = ab
bt:
	ek = *(*int32)(unsafe.Add(a, uint32(ac+ej)))
	if ek == o {
		goto bu
	}
	b4 = b3 - 1
	if b4 != 0 {
		ac = ac + 4
		b3 = b4
		goto bt
	}
	A = ab
	ad = 0
	goto n
bu:
	el = *(*int32)(unsafe.Add(a, uint32(p)+56))
	em = *(*int32)(unsafe.Add(a, uint32(el+ac)))
	A = ab
	ad = em
	goto n
bp:
	B = 0
	b7 = b6
bv:
	b8 = B + b5
	ep = *(*int32)(unsafe.Add(a, uint32(b8)))
	if o == ep {
		goto bw
	}
bx:
	er = *(*int32)(unsafe.Add(a, uint32(b8+4)))
	if o == er {
		goto by
	}
bz:
	aw = b7 + 2
	if A&-2 != aw {
		B = B + 8
		b7 = aw
		goto bv
	}
	if A&1 == 0 {
		goto o
	}
	b9 = aw
	goto bq
bw:
	eq = *(*int32)(unsafe.Add(a, uint32(p)+56))
	*(*int32)(unsafe.Add(a, uint32(eq+B))) = 0
	goto bx
by:
	es = *(*int32)(unsafe.Add(a, uint32(p)+56))
	*(*int32)(unsafe.Add(a, uint32(es+B+4))) = 0
	goto bz
br:
	ev = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	cd = cc
bA:
	h = ev + cd*36
	ew = *(*int32)(unsafe.Add(a, uint32(h)))
	if o != ew {
		goto bB
	}
	cf = -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cf
	ez = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = cf
	ax = ez
bC:
	eA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if o == eA {
		goto bD
	}
bE:
	eB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if o == eB {
		goto bF
	}
bG:
	if 0 <= ax {
		cd = ax
		goto bA
	}
	goto bs
bB:
	ex = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ex == o {
		goto bH
	}
	ce = 32
bI:
	ey = *(*int32)(unsafe.Add(a, uint32(h+ce)))
	ax = ey
	goto bC
bH:
	ce = 28
	goto bI
bD:
	cg = -1
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = cg
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = cg
	goto bE
bF:
	ch = -1
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = ch
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ch
	goto bG
az:
	eG = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	eH = base.I32_div_s(c-eG, int32(36))
	Fn9429(m, l1, eH, cj)
	a = m.M
	ck = -1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ck
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ck
	goto aA
aB:
	eI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if eI != az {
		goto bJ
	}
	eL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = eL
bK:
	cl = -1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cl
	*(*int32)(unsafe.Add(a, uint32(c))) = cl
	goto aC
bJ:
	eJ = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	eK = base.I32_div_s(c-eJ, int32(36))
	Fn9429(m, l1, eK, az)
	a = m.M
	goto bK
aD:
	eM = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	eN = base.I32_div_s(c-eM, int32(36))
	Fn9429(m, l1, eN, cm)
	a = m.M
	cn = -1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cn
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cn
	goto aE
u:
	aD = aC
	cp = aC
bL:
	eS = *(*int32)(unsafe.Add(a, uint32(d)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS+aD)))
	Fn9433(m, l1, l2, eT)
	a = m.M
	cq = cp + 1
	eU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if uint32(cq) < uint32(eU) {
		aD = aD + 4
		cp = cq
		goto bL
	}
	goto v
w:
	eV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aE = cr
	aF = aC
bM:
	cs = *(*int32)(unsafe.Add(a, uint32(eV+eW<<2+aF<<2)))
	if cs < 0 {
		af = aE
		goto p
	}
	eX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = eX + cs*56
	ct = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	if ct == 0 {
		af = aE
		goto p
	}
	C = 0
	aG = ct
bN:
	eY = *(*int32)(unsafe.Add(a, uint32(ae)))
	aH = eY + C<<2
	eZ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if l2 == eZ {
		goto bO
	}
	cx = C
	aI = aG
bP:
	cy = cx + 1
	if uint32(cy) < uint32(aI) {
		C = cy
		aG = aI
		goto bN
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	af = e1
p:
	cz = aF + 1
	if uint32(cz) < uint32(af) {
		aE = af
		aF = cz
		goto bM
	}
	goto x
bO:
	cu = (aG + (C ^ -1)) << 2
	if cu != 0 {
		goto bQ
	}
bR:
	e0 = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	cv = 1
	cw = e0 - cv
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = cw
	cx = C - cv
	aI = cw
	goto bP
bQ:
	base.MemoryCopy(m, aH, aH+4, cu)
	goto bR
y:
	e2 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(cC)+40)) = e2
	goto a
}
func Fn9739(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, K, d, v, w, L, x, y, N, e, z, O, f, g, h, i int32
	var P, Q, j, A, k, l, n, R, B, b, o, S, T, U, V, c int32
	var C, W, D, E, p, q, F, r, G, H, s, X, Y, I, Z, J int32
	var aa, ab, ac, ad, ae, af, ag, t int32
	u = 0
	K = m.G0
	d = K - 32
	m.G0 = d
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(v-3) <= 4294967293 {
		goto h
	}
	x = l0 + 48
	y = 9
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N != 8 {
		goto i
	}
	e = *(*int32)(unsafe.Add(a, uint32(x)))
	if v == 1 {
		j = 23161624
		goto d
	}
	z = l0 - -64
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if O == 7 {
		goto j
	}
	f = z
	g = 6
	h = y
	i = 2
e:
	Fn9530(m, h, i, 0, g, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	m.G0 = d + 32
	return
d:
	A = *(*int32)(unsafe.Add(a, _consts[119]))
	if A != 0 {
		goto k
	}
l:
	b = 0
f:
	o = *(*int32)(unsafe.Add(a, uint32(e)+16))
	S = *(*int32)(unsafe.Add(a, uint32(e)+20))
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if T == 0 {
		goto m
	}
	c = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if c == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if C&1 != 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if W == b {
		goto c
	}
	if C&4 == 0 {
		goto n
	}
o:
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn11581(m, c, X, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
j:
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	j = Q
	goto d
h:
	w = 1
	Fn9529(m, w, 2)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		f = u
		g = u
		h = w
		i = 0
		goto e
	}
a:
	return
i:
	f = x
	g = 18
	h = y
	i = 1
	goto e
k:
	k = A
p:
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if l != 0 {
		goto q
	}
r:
	B = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if B != 0 {
		k = B
		goto p
	}
	goto l
q:
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if R != 1 {
		b = n
		goto f
	}
	if n != 0 {
		b = n
		goto f
	}
	goto r
m:
	U = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	Fn11878(m, 0, 9034659, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
c:
	I = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if Z != 0 {
		goto s
	}
	ae = *(*int32)(unsafe.Add(a, uint32(I)+12))
	af = m.T0[ae].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	t = af
t:
	if t == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	goto b
n:
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if D != 0 {
		goto u
	}
	E = c
v:
	p = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if p != 0 {
		goto w
	}
x:
	if b == 0 {
		goto y
	}
	r = b
z:
	G = base.B2i32(p == r)
	if G == 0 {
		goto A
	}
B:
	s = G
g:
	if s != 0 {
		goto c
	}
	goto o
u:
	E = D
	goto v
w:
	q = p
C:
	if b == q {
		goto D
	}
	F = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if F != 0 {
		q = F
		goto C
	}
	goto x
D:
	s = 1
	goto g
y:
	s = 0
	goto g
A:
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if H != 0 {
		r = H
		goto z
	}
	goto B
s:
	J = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if J == 0 {
		goto E
	}
	ac = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, e, b, j)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	t = ac
	goto t
E:
	aa = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aa
	Fn11878(m, 0, 8900809, d+16)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, n, o, F, f, G, H, p, q, I, b, g, r, s, t, u int32
	var J, h, i, j, k, K, c, L, N, v, O, w, x, y, z, A int32
	var B, P, Q, R, S, T, U, V, W, d, C, D, E, l int32
	e = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(n-3) <= 4294967293 {
		goto h
	}
	f = l0 + 48
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G == 6 {
		goto i
	}
	p = 1
	q = Fn9547(m, f, p)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if q != 0 {
		b = q
		goto d
	}
	h = 9
	i = f
	j = 4
	k = p
e:
	Fn9530(m, h, k, 0, j, i)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return
b:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if L&32 == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, _consts[120]))
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(N) <= uint32(int32(uint32(v-1)>>2)) {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, _consts[66]))
	w = *(*int32)(unsafe.Add(a, uint32(O+v)))
	if w == 0 {
		goto c
	}
	x = 2
	y = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if y&l3 != 0 {
		goto j
	}
	z = 3
k:
	if y&l2 != l2 {
		goto l
	}
	A = z
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
	return
n:
	c = base.B2i32(u != 0)
	goto b
o:
	c = 0
	goto b
h:
	o = 1
	Fn9529(m, o, 2)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		h = o
		i = e
		j = e
		k = e
		goto e
	}
a:
	return
d:
	g = 1
	if n == g {
		c = g
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if r == 3 {
		c = g
		goto b
	}
	s = 2
	if r == s {
		goto o
	}
	t = l0 - -64
	u = Fn9550(m, t, 2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if u != 2 {
		goto n
	}
	h = 9
	i = t
	j = s
	k = 2
	goto e
i:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	b = H
	goto d
c:
	if c == 0 {
		goto p
	}
	V = Fn10044(m, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	d = V
f:
	C = 2
	if d == 0 {
		l = C
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if D&l2 != l2 {
		l = C
		goto g
	}
	if D&l3 != 0 {
		goto q
	}
	E = 3
r:
	l = E
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	return
j:
	z = x
	goto k
l:
	A = x
	goto m
p:
	B = *(*int32)(unsafe.Add(a, _consts[121]))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if P == 92 {
		goto s
	}
	T = Fn11259(m, B, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	d = T
	goto f
s:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = Fn11257(m, B, b+17, Q-1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	d = R
	goto f
q:
	E = 2
	goto r
}
func Fn9891(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, e, i, j, k, f, p, l, q, r, n, o, s, t, d int32
	var u, v, w, g, h int32
	var x int64
	b = *(*int32)(unsafe.Add(a, _consts[122]))
	c = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c + 1
	e = *(*int32)(unsafe.Add(a, _consts[123]))
	if uint32(e) <= uint32(c) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+124))
	n = r
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if s != 6 {
		g = o
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[124]))
	d = m.T0[t].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if v&64 == 0 {
		g = d
		goto a
	}
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(w)
	g = d
a:
	x = *(*int64)(unsafe.Add(a, uint32(l0)+4))
	h = n + c<<4
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	return c
b:
	i = e
	j = e << 4
e:
	k = j + 256
	f = i + 16
	if uint32(f) <= uint32(c) {
		i = f
		j = k
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[123])) = f
	p = *(*int32)(unsafe.Add(a, uint32(b)+124))
	l = Fn9491(m, p, k)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+124)) = l
		n = l
		goto c
	}
d:
	return 0
}
func Fn9904(m *base.Module) {
	a := m.M
	var ac, b, e, ad, h, ae, y, z, A, af, B, C, g, ag, d, D int32
	var ah, E, c, F, G, H, i, j, I, ai, J, aj, K, k, L, l int32
	var ak, n, N, O, o, p, P, al, Q, am, R, q, S, r, an, T int32
	var U, V, s, t, W, ao, X, ap, Y, u, Z, v, aa, aq, ar, as int32
	var ab, at, w, x, au int32
	var f int64
	ac = m.G0
	b = ac - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[122]))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ad != 0 {
		goto i
	}
	Fn11874(m, 64, 8653152, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if h&8192 == 0 {
		w = e
		x = h
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+28))
	f = *(*int64)(unsafe.Add(a, uint32(ae-16)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	y = base.I32_wrap_i64(int64(uint64(f) >> 32))
	if y&256 != 0 {
		w = e
		x = h
		goto b
	}
	if y&4194304 != 0 {
		goto j
	}
	B = b + 16
	C = b + 24
k:
	g = B
l:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(g+7))))
	if ag&1 == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = *(*int32)(unsafe.Add(a, _consts[89]))
	E = *(*int32)(unsafe.Add(a, uint32(ah)+256))
	c = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if D == c {
		goto m
	}
	n = D
n:
	if n == 8 {
		goto o
	}
	T = n
p:
	if T != 9 {
		goto d
	}
	U = d + 16
	V = 8587897
	if U == V {
		goto q
	}
	s = U
	t = V
	W = 9
r:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[99]))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[99]))))
	if X == Y {
		goto s
	}
	v = X - Y
e:
	if v == 0 {
		goto c
	}
d:
	aa = g + 8
	if uint32(aa) < uint32(C) {
		g = aa
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	aq = Fn9853(m, b+8, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	Fn11874(m, 64, 8683667, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = x | 16777216
	m.G0 = b + 32
	return
j:
	z = base.I32_wrap_i64(f)
	A = z + 4
	af = *(*int32)(unsafe.Add(a, uint32(z)))
	B = A
	C = A + af<<3
	goto k
c:
	ab = *(*int32)(unsafe.Add(a, _consts[122]))
	at = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	w = ab
	x = at
	goto b
m:
	F = 16
	G = d + F
	H = E + F
	if G == H {
		goto t
	}
	if c == 0 {
		goto f
	}
	i = G
	j = H
	I = c
u:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[99]))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[99]))))
	if J == K {
		goto v
	}
	l = J - K
g:
	if l == 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = ak
	goto n
t:
	l = 0
	goto g
f:
	l = base.B2i32(uint32(c) < uint32(c)) - base.B2i32(uint32(c) < uint32(c))
	goto g
v:
	k = 1
	L = I - k
	if L != 0 {
		i = i + k
		j = j + k
		I = L
		goto u
	}
	goto f
o:
	N = d + 16
	O = 8587062
	if N == O {
		goto w
	}
	o = N
	p = O
	P = 8
x:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[99]))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[99]))))
	if Q == R {
		goto y
	}
	r = Q - R
h:
	if r == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+12))
	T = an
	goto p
w:
	r = 0
	goto h
z:
	r = 0
	goto h
y:
	q = 1
	S = P - q
	if S != 0 {
		o = o + q
		p = p + q
		P = S
		goto x
	}
	goto z
q:
	v = 0
	goto e
A:
	v = 0
	goto e
s:
	u = 1
	Z = W - u
	if Z != 0 {
		s = s + u
		t = t + u
		W = Z
		goto r
	}
	goto A
a:
	return
}
func Fn9925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, c, i, g, j, k, l, n, d, o, p, q, r, s, t, e int32
	var u, v, w, x, y, f, z, A, B, C, D, E, F, b, G int32
	var H, I, J, K, L, N int64
	_, _ = v, A
	h = m.G0
	c = h - 32
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, _consts[125]))
	if uint32(i) < uint32(c) {
		goto d
	}
	Fn9882(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	switch g - 512 {
	case 0:
		goto e
	case 1, 2:
		goto f
	case 3:
		goto g
	case 4:
		goto c
	case 5:
		goto h
	default:
	}
	switch g - 256 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
c:
	C = *(*int32)(unsafe.Add(a, _consts[126]))
	D = Fn9919(m, l0, l1, l2, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	Fn9911(m, C, l0, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	b = D
a:
	m.G0 = c + 32
	return b
h:
	x = int32(*(*int16)(unsafe.Add(a, uint32(l1)+2)))
	if 0 <= x {
		goto c
	}
	Fn9932(m, l0, l1, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	f = 0
	switch l2 {
	case 0, 3:
		b = f
		goto a
	default:
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if z != 1 {
		b = f
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = N
	A = Fn9866(m, l0, 31, c+8, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	b = f
	goto a
j:
	s = int32(*(*int16)(unsafe.Add(a, uint32(l1)+2)))
	if 0 <= s {
		goto c
	}
	Fn9931(m, l0, l1, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	e = 0
	switch l2 {
	case 0, 3:
		b = e
		goto a
	default:
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if u != 1 {
		b = e
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = J
	v = Fn9866(m, l0, 31, c+8, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	b = e
	goto a
g:
	q = Fn9918(m, l0, l1, l2, l3, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	b = q
	goto a
f:
	d = Fn9917(m, l0, l1, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if l3 == 0 {
		b = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p | 1
	b = d
	goto a
e:
	l = Fn9915(m, l0, l1, l2, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	b = l
	goto a
i:
	j = Fn9930(m, l0, l1, l2, 1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		b = j
		goto a
	}
b:
	return 0
}
func Fn10041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var r, b, s, f, g, t, u, h, v, d, w, x, e, y, z, c int32
	var A, i, j, B, C, D, k, l, E, n, o, F, p, G, H, I int32
	var q int32
	r = m.G0
	b = r - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if s&64 != 0 {
		goto f
	}
	f = 262
g:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	g = 0
	t = Fn9632(m, b+40, l0, 2, g, b+20, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	if v&4 == 0 {
		c = h
		goto b
	}
	d = Fn9474(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	base.MemoryCopy(m, d, x, int32(156))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if y&64 != 0 {
		c = d
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
	c = d
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	i = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 48
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l3
	if l2 != 0 {
		goto i
	}
	j = b + 128
j:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	B = Fn10037(m, b+80, b+60)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != -1 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[64]))
	if D != 0 {
		goto c
	}
	k = 9357320
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l != 0 {
		goto k
	}
	n = k
	o = k
l:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	p = 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F + p
	Fn11874(m, p, 8558864, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = 6
	goto g
d:
	m.G0 = b + 144
	return q
a:
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	q = -1
	goto d
i:
	j = l2
	goto j
c:
	if l2 == 0 {
		goto m
	}
e:
	Fn9628(m, b+20)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	q = 0
	goto d
k:
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = E + 16
	o = 9159636
	goto l
m:
	Fn11805(m, b+128)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn10224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, s, b, t, u, c, d, v, w, x, f, y, g, z, A, B int32
	var C, h, D, i, E, F, G, H, j, I, k, J, K, l, n, L int32
	var N, O, o, p, P, q, Q, R, e int32
	_, _ = J, N
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto f
	}
	b = l2
g:
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t == 0 {
		goto h
	}
	c = l3
i:
	d = Fn11685(m, b, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if w&6 == 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if x == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	g = y - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11804(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if B&6 == 0 {
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if C == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	i = D - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11804(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	G = *(*int32)(unsafe.Add(a, _consts[64]))
	if G != 0 {
		goto j
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if j != 18 {
		goto k
	}
	if d == 0 {
		goto l
	}
	J = 25493620
	K = *(*int32)(unsafe.Add(a, _consts[127]))
	l = K - 1
	*(*int32)(unsafe.Add(a, _consts[127])) = l
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if l == 0 {
		goto m
	}
n:
	L = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	if L == 1 {
		q = n
		goto d
	}
	e = n
e:
	return e
f:
	Fn10099(m, l0)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		b = 25638056
		goto g
	}
a:
	return 0
h:
	Fn10101(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = 25638056
	goto i
j:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	return H
d:
	Q = Fn10127(m, l0, q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	e = Q
	goto e
o:
	if d != 0 {
		goto p
	}
	N = 25493620
	O = *(*int32)(unsafe.Add(a, _consts[127]))
	o = O - 1
	*(*int32)(unsafe.Add(a, _consts[127])) = o
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if o == 0 {
		goto q
	}
r:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	if P != 1 {
		e = p
		goto e
	}
	q = p
	goto d
k:
	if j == 34 {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto s
	}
	k = 3
t:
	*(*int32)(unsafe.Add(a, uint32(l0+I)+8)) = k
	return l1 + 28
s:
	k = 2
	goto t
l:
	return l1 + 56
m:
	*(*int32)(unsafe.Add(a, _consts[127])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto n
p:
	return l1 + 56
q:
	*(*int32)(unsafe.Add(a, _consts[127])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto r
}
func Fn10241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, s, b, t, u, c, d, v, w, x, f, y, g, z, A, B int32
	var C, h, D, i, E, F, G, H, j, I, k, J, K, l, n, L int32
	var N, O, o, p, P, q, Q, R, e int32
	_, _ = J, N
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto f
	}
	b = l2
g:
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t == 0 {
		goto h
	}
	c = l3
i:
	d = Fn11685(m, b, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if w&6 == 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if x == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	g = y - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11804(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if B&6 == 0 {
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if C == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	i = D - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11804(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	G = *(*int32)(unsafe.Add(a, _consts[64]))
	if G != 0 {
		goto j
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if j != 18 {
		goto k
	}
	if d != 0 {
		goto l
	}
	J = 25493620
	K = *(*int32)(unsafe.Add(a, _consts[127]))
	l = K - 1
	*(*int32)(unsafe.Add(a, _consts[127])) = l
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if l == 0 {
		goto m
	}
n:
	L = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	if L == 1 {
		q = n
		goto d
	}
	e = n
e:
	return e
f:
	Fn10099(m, l0)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		b = 25638056
		goto g
	}
a:
	return 0
h:
	Fn10101(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = 25638056
	goto i
j:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	return H
d:
	Q = Fn10127(m, l0, q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	e = Q
	goto e
o:
	if d == 0 {
		goto p
	}
	N = 25493620
	O = *(*int32)(unsafe.Add(a, _consts[127]))
	o = O - 1
	*(*int32)(unsafe.Add(a, _consts[127])) = o
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if o == 0 {
		goto q
	}
r:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	if P != 1 {
		e = p
		goto e
	}
	q = p
	goto d
k:
	if j == 34 {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto s
	}
	k = 2
t:
	*(*int32)(unsafe.Add(a, uint32(l0+I)+8)) = k
	return l1 + 28
s:
	k = 3
	goto t
l:
	return l1 + 56
m:
	*(*int32)(unsafe.Add(a, _consts[127])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto n
p:
	return l1 + 56
q:
	*(*int32)(unsafe.Add(a, _consts[127])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto r
}
func Fn10761(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, d, I, h, o, p, q, r, J, e, K, L, N, O, P, s int32
	var t, Q, u, v, R, S, T, w, b, U, V, x, i, y, W, z int32
	var X, Y, Z, aa, c, A, ab, f, ac, B, C, j, k, D, l, E int32
	var F, n, ad, ae, af, ag, ah, ai, aj, G, ak, g int32
	H = m.G0
	d = H - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + I
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if o == 8 {
		x = h
		goto e
	}
	if o == 10 {
		goto i
	}
	e = h
j:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+K)+8)) = 0
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if L != 0 {
		goto f
	}
	Fn10099(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[64]))
	if O == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = P
c:
	m.G0 = d + 32
	return g
e:
	i = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(i)+16))
	W = *(*int32)(unsafe.Add(a, uint32(i)+20))
	z = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if z == 0 {
		goto k
	}
	c = *(*int32)(unsafe.Add(a, uint32(y)+196))
	if c == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if A&1 != 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f == ac {
		goto d
	}
	if A&4 == 0 {
		goto l
	}
m:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn11581(m, c, ad, f)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+af)+8)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = ag
	goto c
i:
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	q = 8
	r = p + q
	J = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if J == q {
		x = r
		goto e
	}
	e = r
	goto j
f:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if s == 10 {
		goto n
	}
	u = e
	v = s
o:
	switch v&255 - 2 {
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
		w = 8710982
	}
E:
	b = w
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	Fn11880(m, 8679860, d)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		V = *(*int32)(unsafe.Add(a, uint32(l0)))
		g = V
		goto c
	}
b:
	return 0
C:
	w = 8705109
	goto E
q:
	b = 8780740
	goto a
p:
	b = 8800673
	goto a
x:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	b = 8493992
	goto a
B:
	b = 8896023
	goto a
A:
	b = 8891287
	goto a
u:
	b = 8414685
	goto a
z:
	b = 8839066
	goto a
y:
	b = 8839331
	goto a
w:
	b = 8869551
	goto a
t:
	b = 8758555
	goto a
s:
	b = 8494133
	goto a
r:
	b = 8459864
	goto a
v:
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+16))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	b = T + 16
	goto a
n:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	u = t + 8
	v = Q
	goto o
k:
	X = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = X
	Fn11878(m, 0, 9034659, d+16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Z)+8)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = aa
	goto c
d:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ai = m.T0[z].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	G = l0 + ah
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(G))) = ai
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = ak + 28
	goto c
l:
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if B != 0 {
		goto F
	}
	C = c
G:
	j = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if j != 0 {
		goto H
	}
I:
	if f == 0 {
		goto J
	}
	l = f
K:
	E = base.B2i32(j == l)
	if E == 0 {
		goto L
	}
g:
	n = E
h:
	if n != 0 {
		goto d
	}
	goto m
F:
	C = B
	goto G
H:
	k = j
M:
	if f == k {
		goto N
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if D != 0 {
		k = D
		goto M
	}
	goto I
N:
	n = 1
	goto h
J:
	n = 0
	goto h
L:
	F = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if F != 0 {
		l = F
		goto K
	}
	goto g
	goto g
}
func Fn10829(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, E, f, F, G, g, o, H, b, h, p, I, q, i, r, c int32
	var d, J, s, K, L, t, j, u, k, e, v, N, O, l, P, Q int32
	var R, S, w, x, T, U, y, z, V, W, X, Y, A, Z, aa, B int32
	var C, ab, ac, ad, ae, n int32
	_, _ = T, Z
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = *(*int32)(unsafe.Add(a, uint32(D+E)))
	if f != 0 {
		goto h
	}
i:
	g = -1
	o = *(*int32)(unsafe.Add(a, _consts[129]))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = *(*int32)(unsafe.Add(a, uint32(H)))
	h = *(*int32)(unsafe.Add(a, uint32(o)+16))
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	I = *(*int32)(unsafe.Add(a, uint32(o)+12))
	q = *(*int32)(unsafe.Add(a, uint32(h+(p|I)<<2)))
	if q == g {
		goto j
	}
	i = q + h
	r = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if r == b {
		k = i
		goto c
	}
	c = i
	d = r
k:
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if J != p {
		goto a
	}
	if d == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if s != K {
		goto a
	}
	L = Fn28009(m, d+16, b+16, s)
	a = m.M
	if L == 0 {
		k = c
		goto c
	}
a:
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if t == -1 {
		goto l
	}
	j = t + h
	u = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if u != b {
		c = j
		d = u
		goto k
	}
	k = j
c:
	e = k
d:
	if e == 0 {
		l = g
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if v == 0 {
		l = g
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(N+O))) = v
	l = 0
e:
	if l == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	R = *(*int32)(unsafe.Add(a, _consts[129]))
	S = *(*int32)(unsafe.Add(a, uint32(R)+24))
	w = 1
	*(*int32)(unsafe.Add(a, uint32(P+Q))) = S<<(uint(w)%32) | w
m:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if x != 34 {
		goto n
	}
	return l1 + 56
b:
	return n
f:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if A != 34 {
		goto o
	}
	Z = 25493620
	aa = *(*int32)(unsafe.Add(a, _consts[127]))
	B = aa - 1
	*(*int32)(unsafe.Add(a, _consts[127])) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if B == 0 {
		goto p
	}
q:
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	if ab != 1 {
		n = C
		goto b
	}
	ac = Fn10127(m, l0, C)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto g
	}
	return ac
h:
	if f&1 == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, _consts[129]))
	G = *(*int32)(unsafe.Add(a, uint32(F)+24))
	if G == int32(uint32(f)>>1) {
		goto m
	}
	goto i
j:
	e = 0
	goto d
l:
	e = 0
	goto d
n:
	if x != 18 {
		Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+Y)+8)) = 2
		return l1 + 28
	}
	T = 25493620
	U = *(*int32)(unsafe.Add(a, _consts[127]))
	y = U - 1
	*(*int32)(unsafe.Add(a, _consts[127])) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if y == 0 {
		goto r
	}
s:
	V = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	if V != 1 {
		n = z
		goto b
	}
	W = Fn10127(m, l0, z)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto g
	}
	return W
r:
	*(*int32)(unsafe.Add(a, _consts[127])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto s
g:
	return 0
t:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ae)+8)) = 3
	n = l1 + 28
	goto b
o:
	if A != 18 {
		goto t
	}
	return l1 + 56
p:
	*(*int32)(unsafe.Add(a, _consts[127])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto q
}
func Fn10885(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, d, C, D, E, l, n, F, G, h, H, I, J, b, K, e int32
	var L, o, N, i, j, p, q, r, f, s, g, t, O, P, c, Q int32
	var R, u, S, v, T, U, w, x, V, W, X, y, z, Y, A, Z int32
	var aa, k int32
	_, _ = T, W
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + B
g:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch C {
	case 0:
		goto h
	default:
	case 8:
		goto i
	case 10:
		goto j
	}
c:
	c = 0
d:
	Q = *(*int32)(unsafe.Add(a, _consts[64]))
	if Q != 0 {
		goto k
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if u != 18 {
		goto l
	}
	if c != 0 {
		goto m
	}
	T = 25493620
	U = *(*int32)(unsafe.Add(a, _consts[127]))
	w = U - 1
	*(*int32)(unsafe.Add(a, _consts[127])) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if w == 0 {
		goto n
	}
o:
	V = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	if V == 1 {
		A = x
		goto e
	}
	k = x
f:
	return k
h:
	Fn10099(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto c
j:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	d = O + 8
	goto g
i:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = *(*int32)(unsafe.Add(a, uint32(D+E)))
	if l == 0 {
		goto p
	}
	b = l
q:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	e = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if b == e {
		c = 1
		goto d
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if L&1 != 0 {
		goto r
	}
	r = e
s:
	f = *(*int32)(unsafe.Add(a, uint32(r)+8))
	s = base.B2i32(f == b)
	if f == b {
		g = s
		goto b
	}
	if f != 0 {
		r = f
		goto s
	}
	g = s
b:
	t = g
t:
	c = t
	goto d
p:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	G = *(*int32)(unsafe.Add(a, uint32(n)+16))
	h = Fn10043(m, F, G, 128)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(I+J))) = h
	b = h
	goto q
a:
	return 0
r:
	o = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if o == 0 {
		goto u
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+288))
	i = N
	j = o - 1
v:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	q = base.B2i32(p == b)
	if p == b {
		g = q
		goto b
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto v
	}
	g = q
	goto b
u:
	t = 0
	goto t
k:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	return R
e:
	Z = Fn10127(m, l0, A)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	k = Z
	goto f
w:
	if c == 0 {
		goto x
	}
	W = 25493620
	X = *(*int32)(unsafe.Add(a, _consts[127]))
	y = X - 1
	*(*int32)(unsafe.Add(a, _consts[127])) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if y == 0 {
		goto y
	}
z:
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	if Y != 1 {
		k = z
		goto f
	}
	A = z
	goto e
l:
	if u == 34 {
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto A
	}
	v = 2
B:
	*(*int32)(unsafe.Add(a, uint32(l0+S)+8)) = v
	return l1 + 28
A:
	v = 3
	goto B
m:
	return l1 + 56
n:
	*(*int32)(unsafe.Add(a, _consts[127])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto o
x:
	return l1 + 56
y:
	*(*int32)(unsafe.Add(a, _consts[127])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto z
}
func Fn10982(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, e, j, k, C, D, E, l, F, n, o, p, q, G, b, r int32
	var c, s, H, I, J, t, K, f, L, N, O, P, Q, g, R, S int32
	var h, T, U, u, v, w, V, i, x, W, d, X, y, z, A, Y int32
	var Z int64
	B = m.G0
	e = B - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	k = j & -4
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if C != 1 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch D {
	case 0:
		goto h
	case 1:
		goto c
	default:
	}
a:
	p = e + 12
	q = Fn10103(m, p, k, 1, l1, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if q == 0 {
		goto i
	}
	b = q
	r = p
j:
	c = *(*int32)(unsafe.Add(a, uint32(r)))
	s = j & 3
	if s == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if H&33554431 == 0 {
		goto d
	}
	Fn10104(m, 0, b, c, s)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
d:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if J&28 == 0 {
		h = b
		goto e
	}
	t = *(*int32)(unsafe.Add(a, _consts[130]))
	if t == 0 {
		goto k
	}
	f = t
l:
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if f == L {
		goto m
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if N&8 == 0 {
		goto n
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+32))
	P = *(*int32)(unsafe.Add(a, uint32(O)+20))
	Q = Fn11551(m, P, f)
	a = m.M
	g = Q
f:
	if g != 0 {
		h = b
		goto e
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if R == 8 {
		goto o
	}
	Fn10071(m, c, 8405036)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
i:
	h = 25638056
e:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+T))) = h
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = U
	A = 12
p:
	*(*int32)(unsafe.Add(a, uint32(l0+z)+8)) = A
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = e + 16
	return Y + 28
o:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if u&65280 == 0 {
		d = b
		goto g
	}
	if u&255 == 10 {
		goto q
	}
	i = b
r:
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = W + 1
	d = i
g:
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l0+y))) = Z
	z = y
	A = X
	goto p
c:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	n = F + k
	o = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if o == 0 {
		goto a
	}
	b = o
	r = n + 8
	goto j
h:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = 1
	if uint32(l) < uint32(E&15-l) {
		goto a
	}
	goto c
b:
	return 0
k:
	K = Fn10033(m)
	a = m.M
	f = K
	goto l
m:
	g = 1
	goto f
n:
	g = 0
	goto f
q:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	w = v + 8
	V = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if V == 0 {
		d = w
		goto g
	}
	i = w
	goto r
}
func Fn11269(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, q, r, s, t, u, v, w, i, x, y, z, A, d, B, C int32
	var j, e, D, k, E, F, G, H, I, b, J, l, K, L, N, O int32
	var g, n, o, h, p int32
	var c int64
	if l1 != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if D&128 != 0 {
		goto e
	}
	if e == 8 {
		goto f
	}
	l = e << 5
	if l2 != 0 {
		goto g
	}
	N = Fn9490(m, l)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = N
h:
	if g != 0 {
		n = g
		goto c
	}
	return -1
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if q&128 != 0 {
		goto i
	}
	if f == 8 {
		goto j
	}
	i = f<<4 | 8
	if l2 != 0 {
		goto k
	}
	z = Fn9490(m, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = z
b:
	if d == 0 {
		goto l
	}
	B = 20
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(B)
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = d - C<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(j-8))) = -1
	return 0
i:
	r = Fn9441(m, f<<4|8)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		d = r
		goto b
	}
a:
	return 0
j:
	if l2 != 0 {
		goto m
	}
	v = Fn9474(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = v
	goto b
m:
	t = Fn9502(m, 136)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = t
	goto b
k:
	x = Fn9502(m, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = x
	goto b
l:
	return -1
c:
	o = 0 - e<<1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16
	h = e << 3
	p = n + h
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	if h != 0 {
		goto n
	}
o:
	return 0
e:
	k = Fn9441(m, e<<5)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if k != 0 {
		n = k
		goto c
	}
	return -1
f:
	if l2 != 0 {
		goto p
	}
	H = Fn9477(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	b = H
q:
	if b == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -16
	J = 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(J)
	c = -1
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b - -64
	return 0
p:
	F = Fn9502(m, 256)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	b = F
	goto q
r:
	return -1
g:
	K = Fn9502(m, l)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = K
	goto h
n:
	base.MemoryFill(m, p+o<<2, int32(255), h)
	goto o
}
func Fn11283(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, b, f, E, F, j, ac, G, ad, H, ae, af, ag, I, J, K int32
	var c, k, L, N, ah, l, n, O, ai, aj, ak, o, al, p, q, am int32
	var P, r, an, ao, Q, ap, aq, R, S, T, d, s, U, V, ar, t int32
	var u, W, as, at, au, v, av, w, x, aw, X, y, ax, ay, i, Y int32
	var az, Z, aA, g, e, aB, aC, z, A, aD, aa, aE, B, C, aF, ab int32
	var h, aG int32
	var aH int64
	D = *(*int32)(unsafe.Add(a, _consts[131]))
	b = D + l0*12
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if l1 != f {
		goto i
	}
j:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	return aG
i:
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l0 != E {
		goto k
	}
	i = f
l:
	if 4294967293 < uint32(i-1) {
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(i)+10)))
	if Y == 255 {
		goto b
	}
	az = Y - 1
	*(*uint8)(unsafe.Add(a, uint32(i)+10)) = uint8(az)
b:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if Z != 255 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aB&4 != 0 {
		goto o
	}
	if uint32(g) <= uint32(e) {
		h = e
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	B = e
	C = aE + e*24 + 8
p:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aF != 0 {
		h = B
		goto a
	}
	ab = B + 1
	if g != ab {
		B = ab
		C = C + 24
		goto p
	}
c:
	h = g
a:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	goto j
k:
	F = E
q:
	j = D + F*12
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if l1 == ac {
		goto r
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if Q != l0 {
		F = Q
		goto q
	}
	ap = m.G0
	m.G0 = ap - 32
	aq = m.G0
	if aq < 0 {
		goto s
	}
	R = *(*int32)(unsafe.Add(a, _consts[131]))
	S = R + l0*12
	T = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if l0 != T {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = l0
	ax = m.G0
	m.G0 = ax + 32
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	i = ay
	goto l
r:
	if 4294967293 < uint32(f-1) {
		goto d
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	if G == 255 {
		goto d
	}
	ad = G - 1
	*(*uint8)(unsafe.Add(a, uint32(f)+10)) = uint8(ad)
d:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if H != 255 {
		goto v
	}
w:
	aH = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	af = m.G0
	m.G0 = af - 32
	ag = m.G0
	if ag < 0 {
		goto x
	}
	I = *(*int32)(unsafe.Add(a, _consts[131]))
	J = I + l0*12
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if l0 != K {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = l0
	an = m.G0
	m.G0 = an + 32
	ao = *(*int32)(unsafe.Add(a, uint32(b)+4))
	return ao
v:
	ae = H + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+10)) = uint8(ae)
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	c = K
A:
	k = c * 12
	L = I + k
	N = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = c
	ah = *(*int32)(unsafe.Add(a, _consts[131]))
	l = ah + k
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if 4294967293 < uint32(n-1) {
		goto e
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(n)+10)))
	if O == 255 {
		goto e
	}
	ai = O - 1
	*(*uint8)(unsafe.Add(a, uint32(n)+10)) = uint8(ai)
e:
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if c != aj {
		goto B
	}
C:
	ak = *(*int32)(unsafe.Add(a, _consts[132]))
	if ak-1 == c {
		goto D
	}
E:
	if N != l0 {
		c = N
		goto A
	}
	goto z
B:
	Fn11284(m, c)
	a = m.M
	goto C
D:
	o = 0
	if c == o {
		r = o
		goto f
	}
	al = *(*int32)(unsafe.Add(a, _consts[131]))
	p = c
	q = al + k - 12
F:
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if am != 0 {
		goto G
	}
	P = p - 1
	if P != 0 {
		p = P
		q = q - 12
		goto F
	}
	r = o
f:
	*(*int32)(unsafe.Add(a, _consts[132])) = r
	goto E
G:
	r = p
	goto f
s:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	d = T
H:
	s = d * 12
	U = R + s
	V = *(*int32)(unsafe.Add(a, uint32(U)+8))
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = d
	ar = *(*int32)(unsafe.Add(a, _consts[131]))
	t = ar + s
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if 4294967293 < uint32(u-1) {
		goto g
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(u)+10)))
	if W == 255 {
		goto g
	}
	as = W - 1
	*(*uint8)(unsafe.Add(a, uint32(u)+10)) = uint8(as)
g:
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	at = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if d != at {
		goto I
	}
J:
	au = *(*int32)(unsafe.Add(a, _consts[132]))
	if au-1 == d {
		goto K
	}
L:
	if V != l0 {
		d = V
		goto H
	}
	goto u
I:
	Fn11284(m, d)
	a = m.M
	goto J
K:
	v = 0
	if d == v {
		y = v
		goto h
	}
	av = *(*int32)(unsafe.Add(a, _consts[131]))
	w = d
	x = av + s - 12
M:
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	if aw != 0 {
		goto N
	}
	X = w - 1
	if X != 0 {
		w = X
		x = x - 12
		goto M
	}
	y = v
h:
	*(*int32)(unsafe.Add(a, _consts[132])) = y
	goto L
N:
	y = w
	goto h
m:
	aA = Z + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+10)) = uint8(aA)
	goto n
o:
	if uint32(g) <= uint32(e) {
		h = e
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	z = e
	A = aC + e<<4 + 8
O:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aD != 0 {
		h = z
		goto a
	}
	aa = z + 1
	if g != aa {
		z = aa
		A = A + 16
		goto O
	}
	goto c
	goto c
}
func Fn11370(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, c, f, o, p, A, B, C, D, E, q, r, F, g, s int32
	var G, h, i, H, t, u, I, J, v, j, k, w, K, L, l, x int32
	var N, O, P, d, y, n, e, Q, R, S int32
	z = m.G0
	b = z - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	o = (c + f) << 2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if A == 1 {
		goto e
	}
	D = Fn9491(m, p, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	q = D
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = q
	if f != 0 {
		goto g
	}
h:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = J | 262144
	v = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if uint32(c) < uint32(v) {
		goto i
	}
j:
	m.G0 = b + 16
	return
e:
	B = Fn9497(m, p, o)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		q = B
		goto f
	}
a:
	return
g:
	r = f
k:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	g = r - 1
	s = *(*int32)(unsafe.Add(a, uint32(F+g<<2)))
	if c == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	h = G
	i = c
l:
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if s != H {
		goto m
	}
	if i != 0 {
		goto n
	}
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	*(*int32)(unsafe.Add(a, uint32(l0)+272)) = u + 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	*(*int32)(unsafe.Add(a, uint32(I+u<<2))) = s
n:
	if g != 0 {
		r = g
		goto k
	}
	goto h
m:
	t = i - 1
	if t != 0 {
		h = h + 4
		i = t
		goto l
	}
	goto c
o:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n&2 != 0 {
		goto p
	}
	if n&1 != 0 {
		goto q
	}
	if n&268435456 != 0 {
		goto r
	}
	e = 8514493
b:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn11874(m, 16, 9037655, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	j = c << 2
	k = v
	w = c
s:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if K&1 != 0 {
		d = k
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	l = *(*int32)(unsafe.Add(a, uint32(L+j)))
	x = *(*int32)(unsafe.Add(a, uint32(l)+252))
	if x == 0 {
		d = k
		goto d
	}
	N = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == -1 {
		goto o
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	d = P
d:
	y = w + 1
	if uint32(y) < uint32(d) {
		j = j + 4
		k = d
		w = y
		goto s
	}
	goto j
p:
	e = 8477682
	goto b
q:
	e = 8876335
	goto b
r:
	e = 8693426
	goto b
}
func Fn11568(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, b, i, f, j, q, d, r, s, k, t, u, v, l, c, n int32
	var w, x, g, h, o, y, z, A, B, C, D, E, e int32
	var F, G int64
	p = m.G0
	b = p - 32
	m.G0 = b
	i = -1
	switch l2 - 6 {
	case 0:
		goto g
	default:
		e = i
	case 12:
		goto h
	}
b:
	m.G0 = b + 32
	return e
d:
	e = 0
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto d
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(f)+224))
	if j == 0 {
		e = i
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = q + 1
	d = 0
	Fn10039(m, j, l0, f, b+16, d, d, d, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = s - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	if k == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if u&-1008 != 0 {
		goto e
	}
	Fn11215(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
e:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if l == 6 {
		goto c
	}
	if l != 10 {
		goto j
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n == 1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n - 1
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	o = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	if o&65280 == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = z + 1
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
	G = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l1))) = G
	goto d
a:
	return 0
i:
	Fn11600(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto e
j:
	Fn11805(m, b+16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[64]))
	if C == 0 {
		goto l
	}
f:
	e = -1
	goto b
k:
	F = *(*int64)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	Fn9486(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
l:
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	Fn11878(m, 0, 8783517, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn11938(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, P, b, f, r, s, t, u, i, Q, R, S, T, U, V, W int32
	var X, v, c, w, j, x, Y, y, Z, aa, z, ab, g, ac, ad, A int32
	var ae, d, B, af, ag, ah, k, l, h, ai, aj, C, D, E, ak, F int32
	var al, G, H, n, I, J, e, am, an, ao, ap, aq, ar, as, at, au int32
	var K, L, o, N, O, av, p, aw, ax int32
	var ay int64
	_, _, _, _, _ = S, W, Y, ap, aq
	q = 0
	P = m.G0
	b = P - 4336
	m.G0 = b
	f = q
	r = q
	s = -1
g:
	if s != 1 {
		goto h
	}
	c = f
	w = r
i:
	j = 0
	if w != 0 {
		g = j
		goto c
	}
	x = 1
	*(*uint8)(unsafe.Add(a, _consts[133])) = uint8(x)
	Y = 25636476
	y = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, _consts[134])) = y | x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = c
	Z = Fn8948(m, b+4292, b+4112)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[134])) = y
	if Z == 0 {
		g = j
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))))
	if z == 0 {
		g = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = c
	Fn11805(m, b+4112)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	g = base.B2i32(z == 2)
c:
	*(*int32)(unsafe.Add(a, _consts[69])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = c
	Fn11770(m, b+4292)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if ad == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = c
	A = 0
	ae = m.G0
	d = ae - 160
	m.G0 = d
	B = Fn27799(m, b+16, d+156, 25711528, 25711532, 1)
	a = m.M
	if B == -1 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, _consts[137]))
	ag = Fn27797(m, B, af, d+8, 0)
	a = m.M
	if ag == -1 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if ah&61440 != 16384 {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+156))
	l = Fn28022(m, k)
	a = m.M
	h = *(*int32)(unsafe.Add(a, _consts[137]))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ai != 46 {
		goto e
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if aj != 0 {
		goto e
	}
	C = 1
	D = l + C
	G = D
	H = D
	n = A
	I = C
	J = 0
l:
	e = Fn28044(m, G+J+1)
	a = m.M
	if e == 0 {
		goto m
	}
	am = 47
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(am)
	an = Fn28016(m, e+1, k)
	a = m.M
	if n != 0 {
		goto n
	}
o:
	if I == 0 {
		goto p
	}
q:
	aq = 25527212
	ar = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, _consts[103])) = e
	as = int32(*(*uint8)(unsafe.Add(a, _consts[138])))
	if as != 0 {
		goto r
	}
s:
	at = 1
	*(*uint8)(unsafe.Add(a, _consts[138])) = uint8(at)
b:
	m.G0 = d + 160
j:
	m.G0 = b + 4336
	return g
a:
	au = int32(m.ExcTag)
	ay = int64(m.ExcVals[0])
	m.ExcPending = 0
	if au == 0 {
		goto t
	}
	m.ExcPending = 1
u:
	return 0
h:
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = f
	u = b + 16
	i = *(*int32)(unsafe.Add(a, _consts[103]))
	if u == t {
		goto v
	}
	R = Fn28022(m, i)
	a = m.M
	if 4095 < uint32(R+1) {
		goto w
	}
	S = Fn28016(m, u, i)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = f
	T = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[139])))
	Fn11763(m, b+4292, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = uint8(V)
	W = 25638312
	X = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, _consts[69])) = b + 4128
	v = b + 12
	if v == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = v
	c = X
	w = 0
	goto i
v:
	Q = Fn28018(m, i)
	a = m.M
	if Q != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[97])) = 48
	goto d
w:
	*(*int32)(unsafe.Add(a, _consts[97])) = 68
	goto d
x:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, _consts[97])) = 54
	goto b
e:
	E = l + 1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	F = base.B2i32(ak != 0)
	al = Fn28022(m, h)
	a = m.M
	G = E + F
	H = E
	n = F
	I = A
	J = al
	goto l
m:
	*(*int32)(unsafe.Add(a, _consts[97])) = 48
	goto b
n:
	ao = 47
	*(*uint8)(unsafe.Add(a, uint32(e+H))) = uint8(ao)
	goto o
p:
	ap = Fn28016(m, an+l+n, h)
	a = m.M
	goto q
r:
	Fn28045(m, ar)
	a = m.M
	goto s
t:
	K = int32(ay)
	m.G0 = b
	L = *(*int32)(unsafe.Add(a, uint32(K+4)))
	o = *(*int32)(unsafe.Add(a, uint32(K)))
	N = b + 12
	O = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if O == 0 {
		goto f
	}
	if N == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if av == N {
		goto y
	}
	p = 0
z:
	if p != 0 {
		goto A
	}
	Fn12165(m, o, L)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	p = O
	goto z
A:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	f = aw
	r = L
	s = p
	goto g
}
func Fn12092(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, e, h, b, i, j, k, l, f, w, x, g, n, y int64
	var c, o, p, z, A, q, r, s, B, C, d, t, u, D, E, F int32
	_ = D
	if l2 == 0 {
		goto b
	}
	v = *(*int64)(unsafe.Add(a, _consts[143]))
	base.MemoryFill(m, l2, int32(0), int32(128))
	e = 1
	c = 8
c:
	h = int64(uint64(v) >> (uint(e) % 64))
	if base.I32_wrap_i64(h&1) != 0 {
		goto d
	}
e:
	if e == 63 {
		goto b
	}
	if h&2 != 0 {
		goto f
	}
g:
	e = e + 2
	c = c + 2
	goto c
b:
	if l1 == 0 {
		goto h
	}
	b = 1
	d = 9
	i = 0
i:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1+int32(uint32(d-8)>>3)))))
	u = 1
	if int32(uint32(t)>>(uint((d-u)&7)%32))&u != 0 {
		goto j
	}
	j = 0
k:
	k = j | i
	if base.B2i32(b == 63) == 0 {
		goto l
	}
	f = k & -524801
	switch l0 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		g = f
		goto a
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[97])) = 28
	return -1
d:
	o = 7
	p = l2 + int32(uint32(c-o)>>3)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	A = int32(int64(z) | int64(int32(1)<<(uint(c&o)%32)))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(A)
	goto e
f:
	q = 7
	r = c - q
	s = l2 + int32(uint32(r)>>3)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	C = int32(int64(B) | int64(int32(1)<<(uint(r&q)%32)))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(C)
	goto g
h:
	return 0
j:
	j = int64(1) << (uint(b) % 64)
	goto k
l:
	if int32(uint32(t)>>(uint(d&7)%32))&1 != 0 {
		goto o
	}
	l = 0
p:
	b = b + 2
	d = d + 2
	i = l | k
	goto i
o:
	l = int64(2) << (uint(b) % 64)
	goto p
a:
	*(*int64)(unsafe.Add(a, _consts[143])) = g
	n = m.Gophper.Sig_take(m)
	a = m.M
	if n != 0 {
		goto q
	}
r:
	Fn12086(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto s
	}
	return 0
n:
	x = *(*int64)(unsafe.Add(a, _consts[143]))
	g = x & (f ^ -1)
	goto a
m:
	w = *(*int64)(unsafe.Add(a, _consts[143]))
	g = w | f
	goto a
q:
	D = 25688072
	y = *(*int64)(unsafe.Add(a, _consts[144]))
	*(*int64)(unsafe.Add(a, _consts[144])) = y | n
	Fn12086(m)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		goto r
	}
s:
	return 0
}
func Fn12297(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, q, r, s, t, u, v, e, w, x, f, y, z, g, A, B int32
	var C, D, h, i, j, k, E, F, l, G, H, I, b, J, n, K int32
	var O, P, Q, R, S, T, L, o, p, N, U, d int32
	c = 0
	if l0 == c {
		d = c
		goto a
	}
	if l1 == 0 {
		d = c
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if q == 0 {
		d = c
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = base.I32_rotl(r, int32(15))
	t = r ^ 15104
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if u != 0 {
		goto e
	}
	g = t
	A = s
f:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = g * 81
	D = 7
	h = 5
	i = base.I32_rotl(C+base.I32_rotl(A+g*9, D)*h, D) * h
	j = i ^ C + base.I32_rotl(i, int32(14))
	k = j ^ i + base.I32_rotl(j, int32(26))
	E = k ^ j + base.I32_rotl(k, h)
	F = E ^ k + base.I32_rotl(E, int32(24))
	l = q - 1
	G = F & l
	H = B + G*20
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I == 0 {
		d = c
		goto a
	}
	b = H
	J = I
	n = 0
g:
	if J != F|-2147483648 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if O == 0 {
		goto c
	}
	if l1 != K {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if P != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Q == 0 {
		goto d
	}
c:
	R = Fn28015(m, K, l1)
	a = m.M
	if R != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if S != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if T == 0 {
		goto d
	}
b:
	L = n + (G + 1)
	if L&l != 0 {
		goto h
	}
	o = B
i:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		d = c
		goto a
	}
	N = n + 1
	if uint32(N) <= uint32((L-p)&l) {
		b = o
		J = p
		n = N
		goto g
	}
	d = c
a:
	return d
e:
	v = u
	e = l1 + 1
	w = t
	x = s
j:
	f = (w + v&255) * 9
	y = base.I32_rotl(f+x, int32(7)) * 5
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if z != 0 {
		v = z
		e = e + 1
		w = f
		x = y
		goto j
	}
	g = f
	A = y
	goto f
k:
	U = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = U
	goto a
d:
	goto k
h:
	o = b + 20
	goto i
}
func Fn12326(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var b, f, g, x, d, h, y, i, j, k, v, z, A, l, n, o int32
	var B, p, q, r, w, C, D, s, t, e, u, a int32
	_ = x
	if l1 == 0 {
		goto e
	}
	switch l0 - 47 {
	case 0, 15:
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto f
	default:
	}
	if l0 == 32 {
		goto b
	}
f:
	if l0 <= 255 {
		goto g
	}
	g = 1
	x = 23248868
	d = 0
	if uint32(l0) <= 65535 {
		goto h
	}
	o = *(*int32)(unsafe.Add(c, _consts[145]))
	if o == 0 {
		e = d
		goto c
	}
	if o <= 0 {
		e = d
		goto c
	}
	B = *(*int32)(unsafe.Add(c, _consts[146]))
	p = o - 1
	q = d
i:
	r = int32(uint32(p+q) >> 1)
	w = B + r<<3
	C = *(*int32)(unsafe.Add(c, uint32(w)))
	if uint32(l0) < uint32(C) {
		goto j
	}
	D = *(*int32)(unsafe.Add(c, uint32(w)+4))
	if uint32(l0) <= uint32(D) {
		goto k
	}
	s = p
	t = r + 1
l:
	if t <= s {
		p = s
		q = t
		goto i
	}
m:
	e = 0
c:
	u = e
d:
	if u != 0 {
		a = g
		goto a
	}
	if l0 == 12295 {
		a = g
		goto a
	}
	if uint32(l0-19968) < 20902 {
		a = g
		goto a
	}
	if uint32(l0-12321) < 9 {
		a = g
		goto a
	}
b:
	a = 0
a:
	return a
e:
	switch l0 - 47 {
	case 0, 15:
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto n
	default:
	}
	if l0 == 32 {
		goto b
	}
n:
	b = 1
	if uint32(l0&-33-65) < 26 {
		a = b
		goto a
	}
	if l0 == 58 {
		a = b
		goto a
	}
	if l0 == 95 {
		a = b
		goto a
	}
	if uint32(l0-65536) < 917504 {
		a = b
		goto a
	}
	if uint32(l0-65008) < 526 {
		a = b
		goto a
	}
	if uint32(l0-63744) < 1232 {
		a = b
		goto a
	}
	if uint32(l0-12289) < 43007 {
		a = b
		goto a
	}
	if uint32(l0-11264) < 1008 {
		a = b
		goto a
	}
	if uint32(l0-8304) < 288 {
		a = b
		goto a
	}
	if l0&-2 == 8204 {
		a = b
		goto a
	}
	if uint32(l0-895) < 7297 {
		a = b
		goto a
	}
	if uint32(l0-880) < 14 {
		a = b
		goto a
	}
	if uint32(l0-248) < 520 {
		a = b
		goto a
	}
	if uint32(l0-192) < 23 {
		a = b
		goto a
	}
	if 31 <= uint32(l0-216) {
		goto b
	}
	a = b
	goto a
g:
	f = 1
	if uint32(l0-192) < 23 {
		a = f
		goto a
	}
	if uint32(l0&-33-65) < 26 {
		a = f
		goto a
	}
	if 247 < l0 {
		a = f
		goto a
	}
	if uint32(l0-216) < 31 {
		a = f
		goto a
	}
	return base.B2i32(l0 == 95) | base.B2i32(l0 == 58)
h:
	h = *(*int32)(unsafe.Add(c, _consts[147]))
	if h == 0 {
		e = d
		goto c
	}
	if h <= 0 {
		e = d
		goto c
	}
	y = *(*int32)(unsafe.Add(c, _consts[148]))
	i = h - 1
	j = d
o:
	k = int32(uint32(i+j) >> 1)
	v = y + k<<2
	z = int32(*(*uint16)(unsafe.Add(c, uint32(v))))
	if l0 < z {
		goto p
	}
	A = int32(*(*uint16)(unsafe.Add(c, uint32(v)+2)))
	if uint32(l0&65535) <= uint32(A) {
		goto q
	}
	l = i
	n = k + 1
r:
	if n <= l {
		i = l
		j = n
		goto o
	}
	goto m
p:
	l = k - 1
	n = j
	goto r
q:
	u = 1
	goto d
j:
	s = r - 1
	t = q
	goto l
k:
	u = 1
	goto d
}
func Fn12653(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, I, J, K, u, L, N, O, v, P, w, Q, x, R, e, l int32
	var S, T, n, y, U, z, V, W, A, b, f, X, Y, g, h, B int32
	var C, Z, aa, o, ab, ac, p, c, ad, D, ae, E, af, ag, F, q int32
	var G, r, s, ah, ai, i, H, j, d, k, aj int32
	t = 0
	I = m.G0
	m.G0 = I - 32
	J = m.G0
	if J < t {
		goto k
	}
	if l0 == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if K != 0 {
		goto b
	}
	if l1 < 0 {
		goto l
	}
	u = 2
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	N = Fn12212(m, L, l2, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	if N != 0 {
		d = u
		goto a
	}
	v = l0 + 16
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if P != 0 {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if W == 0 {
		j = l1
		goto e
	}
	A = v
n:
	b = *(*int32)(unsafe.Add(a, uint32(A)))
	if b == 0 {
		goto o
	}
	f = 0
	if b == f {
		g = f
		goto g
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if X&3 != 0 {
		g = f
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = Y
g:
	if uint32(g) < 4000 {
		j = f
		goto e
	}
	h = g
	B = t
p:
	C = 1
	if 2147483646 < uint32(h) {
		d = C
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = 0
	if b == o {
		p = o
		goto h
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if ab&3 != 0 {
		p = o
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	p = ac
h:
	c = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, aa, p, h)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	if c < 0 {
		goto q
	}
	if uint32(h) <= uint32(c-1) {
		d = C
		goto a
	}
	if b == 0 {
		goto d
	}
	if c == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ae&3 != 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(E) < uint32(c) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E - c
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = af + c
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ag - c
d:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = c + F
	if base.B2i32(F < 0)^base.B2i32(q < c) != 0 {
		goto r
	}
	G = q
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = G
	r = c + B
	s = 0
	if b == s {
		i = s
		goto i
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if ah&3 != 0 {
		i = s
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = ai
i:
	if 3999 < uint32(i) {
		h = i
		B = r
		goto p
	}
	if r < 0 {
		goto t
	}
	H = r
u:
	j = H
e:
	k = j
f:
	aj = m.G0
	m.G0 = aj + 32
	return k
k:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	k = -1
	goto f
l:
	k = 0
	goto f
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	goto b
c:
	return 0
m:
	w = l0 + 20
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if Q == 0 {
		goto v
	}
w:
	e = 0
	l = *(*int32)(unsafe.Add(a, uint32(v)))
	if l == e {
		n = e
		goto j
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l)+20)))
	if S&3 != 0 {
		n = e
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)+8))
	n = T
j:
	if 256 <= uint32(n) {
		goto x
	}
	z = e
y:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if V != 0 {
		A = w
		goto n
	}
	j = z
	goto e
v:
	x = Fn12199(m, 4000)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x == 0 {
		d = u
		goto a
	}
	goto w
x:
	y = Fn12250(m, l0, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	if y < 0 {
		goto b
	}
	z = y
	goto y
o:
	k = 0
	goto f
q:
	if c == -1 {
		goto z
	}
	D = 0 - c
A:
	d = D
	goto a
z:
	D = 1546
	goto A
r:
	G = q>>31 ^ -2147483648
	goto s
t:
	H = 2147483647
	goto u
}
func Fn12715(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, G, e, f, H, v, c, w, g, x, y, j, z, A, I, k int32
	var B, l, J, n, C, h, i, o, p, q, D, K, E, r, s, t int32
	var F, L, u, N, b int32
	d = 0
	G = m.G0
	e = G - 16
	m.G0 = e
	if l0 == d {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v != 0 {
		goto h
	}
	c = 9357320
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if w != 0 {
		goto j
	}
	g = 9357320
k:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if x == 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z != 0 {
		A = z
		goto b
	}
	b = d
a:
	m.G0 = e + 16
	return b
g:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	Fn12711(m, f, f, 115, f, 9305571, e)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		b = d
		goto a
	}
	return 0
h:
	c = v
	goto i
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = J
m:
	if n <= k {
		b = l
		goto a
	}
	C = n
n:
	h = C - 1
	i = *(*int32)(unsafe.Add(a, uint32(B+h<<2)))
	if i == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if g == o {
		goto e
	}
	if o == 0 {
		goto d
	}
	p = o
	q = g
o:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if D != K {
		goto p
	}
	E = 1
	if D != 0 {
		p = p + E
		q = q + E
		goto o
	}
e:
	r = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if r == c {
		goto q
	}
	if r == 0 {
		goto f
	}
	s = r
	t = c
r:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if F != L {
		goto s
	}
	u = 1
	if F != 0 {
		s = s + u
		t = t + u
		goto r
	}
	b = u
	goto a
b:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = I
	B = A
	l = 0
	goto c
t:
	if y != 0 {
		A = j
		goto b
	}
	k = d
	B = j
	l = 1
	goto c
j:
	g = w
	goto k
l:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j != 0 {
		goto t
	}
	b = base.B2i32(y == 0)
	goto a
u:
	b = l
	goto a
p:
	if k < h {
		C = h
		goto n
	}
	goto u
f:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	b = base.B2i32(N == 0)
	goto a
d:
	if x != 0 {
		n = h
		goto m
	}
	if i == 0 {
		goto f
	}
	goto e
q:
	b = 1
	goto a
s:
	b = 0
	goto a
}
func Fn12928(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, n, b, o, p, g, h, e, q, r, s, i, t, u, v, w int32
	var x, y, z, j, k, f, A, B, C, l, D, E, c int32
	d = 0
	n = m.G0
	b = n - 208
	m.G0 = b
	base.MemoryFill(m, b+8, d, int32(116))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 9
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch o - 2 {
	case 0:
		goto f
	case 1:
		goto g
	case 2, 7:
		goto h
	default:
		c = d
	}
a:
	m.G0 = b + 208
	return c
c:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch z - 4 {
	case 0, 5:
		goto i
	default:
		c = d
		goto a
	}
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	x = Fn12928(m, w, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x != 0 {
		c = d
		goto a
	}
	goto c
g:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = base.B2i32(v != 3)
	goto a
h:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if p == 3 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g != 0 {
		goto k
	}
	h = 9357319
l:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = h
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
d:
	r = Fn12966(m, b+8, l1, b+148)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
		c = d
		goto a
	}
	t = Fn12928(m, i, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t != 0 {
		goto c
	}
	c = d
	goto a
j:
	c = 1
	goto a
k:
	h = g
	goto l
m:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if q != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+132)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+184)) = b + 124
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	goto d
b:
	return 0
i:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j != 0 {
		goto n
	}
	k = 9357319
o:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b + 124
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if f != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 9357319
e:
	B = Fn12966(m, b+8, l0, b+148)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B == 0 {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if l == 0 {
		c = d
		goto a
	}
	D = Fn12928(m, l, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	c = D
	goto a
n:
	k = j
	goto o
p:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if A != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+132)) = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	goto e
q:
	c = 1
	goto a
}
func Fn12952(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Y, aS, aT, b, c, Z, aa, aU, u, ab, v, w, ac, aV, ad, j int32
	var aW, x, ae, y, z, af, aX, ag, k, aY, aZ, a0, A, ah, B, C int32
	var ai, a1, aj, l, a2, D, ak, E, F, al, a3, am, n, d, a4, an int32
	var o, ao, a5, ap, f, aq, ar, G, as, a6, g, p, H, I, J, at int32
	var a7, au, av, aw, K, a8, L, N, ax, a9, ay, h, ba, bb, az, bc int32
	var bd, be, bf, O, aA, P, Q, aB, bg, aC, q, bh, R, aD, S, T int32
	var aE, bi, aF, r, U, aG, aH, V, aI, W, X, aJ, bj, aK, s, aL int32
	var aM, t, bk, aN, aO, bl, bm, bn, aP, i, bo, bp, bq, aQ, e, aR int32
	var br int32
	Y = 0
	aS = m.G0
	m.G0 = aS - 32
	aT = m.G0
	if aT < Y {
		goto s
	}
	if l0 == 0 {
		goto t
	}
	b = l0
	c = Y
u:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if l1 == 0 {
		goto v
	}
	if Z == 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if a0 != 1 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ah = 8819635
	if A == ah {
		goto w
	}
	if A == 0 {
		goto x
	}
	B = A
	C = ah
y:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ai != a1 {
		goto z
	}
	aj = 1
	if ai != 0 {
		B = B + aj
		C = C + aj
		goto y
	}
	l = 1
f:
	if l == 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	D = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	ak = 9212014
	if D == ak {
		goto A
	}
	if D == 0 {
		goto B
	}
	E = D
	F = ak
C:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if al != a3 {
		goto D
	}
	am = 1
	if al != 0 {
		E = E + am
		F = F + am
		goto C
	}
	n = 1
g:
	if n == 0 {
		goto a
	}
	d = Fn12551(m, b, 8827883)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	an = 0
	if d == an {
		goto h
	}
	o = an
E:
	ao = d + o
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	ap = a5 - 9
	if 23 < uint32(ap) {
		goto o
	}
	if int32(1)<<(uint(ap)%32)&8388627 == 0 {
		goto o
	}
	o = o + 1
	goto E
s:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	br = m.G0
	m.G0 = br + 32
	return aR
t:
	aR = 0
	goto p
F:
	aR = e
	goto p
c:
	if aa != 0 {
		b = aa
		c = e
		goto u
	}
	goto F
a:
	be = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if be == 0 {
		e = c
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bf != 1 {
		e = c
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aA = 8851718
	if O == aA {
		goto G
	}
	if O == 0 {
		goto H
	}
	P = O
	Q = aA
I:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if aB != bg {
		goto J
	}
	aC = 1
	if aB != 0 {
		P = P + aC
		Q = Q + aC
		goto I
	}
	q = 1
i:
	if q == 0 {
		e = c
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+36))
	R = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	aD = 9212014
	if R == aD {
		goto K
	}
	if R == 0 {
		goto L
	}
	S = R
	T = aD
M:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if aE != bi {
		goto N
	}
	aF = 1
	if aE != 0 {
		S = S + aF
		T = T + aF
		goto M
	}
	r = 1
j:
	if r == 0 {
		e = c
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if U == 0 {
		i = c
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if aG == 0 {
		i = c
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	if aH == 0 {
		i = c
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	aI = 8620760
	if V == aI {
		goto O
	}
	if V == 0 {
		goto P
	}
	W = V
	X = aI
Q:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if aJ != bj {
		goto R
	}
	aK = 1
	if aJ != 0 {
		W = W + aK
		X = X + aK
		goto Q
	}
	s = 1
k:
	if s == 0 {
		i = c
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if aL == 0 {
		goto q
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	if aM == 0 {
		goto q
	}
	t = aM
S:
	bk = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if bk == 1 {
		goto T
	}
	aN = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if aN != 0 {
		t = aN
		goto S
	}
q:
	aO = 0
U:
	bl = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	bm = Fn12952(m, bl, l1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	if bm != 0 {
		goto V
	}
	aP = c
W:
	i = aP
d:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bp = Fn12952(m, bo, l1)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	if bp != 0 {
		goto X
	}
	aQ = i
Y:
	e = aQ
	goto c
v:
	if Z == 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aU != 1 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ab = 8450529
	if u == ab {
		goto Z
	}
	if u == 0 {
		goto aa
	}
	v = u
	w = ab
ab:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if ac != aV {
		goto ac
	}
	ad = 1
	if ac != 0 {
		v = v + ad
		w = w + ad
		goto ab
	}
	j = 1
l:
	if j == 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+36))
	x = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	ae = 9212014
	if x == ae {
		goto ad
	}
	if x == 0 {
		goto ae
	}
	y = x
	z = ae
af:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if af != aX {
		goto ag
	}
	ag = 1
	if af != 0 {
		y = y + ag
		z = z + ag
		goto af
	}
	k = 1
m:
	if k == 0 {
		goto a
	}
	Fn12516(m, b)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	Fn12477(m, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	e = 1
	goto c
Z:
	j = 1
	goto l
aa:
	j = 0
	goto l
ac:
	j = 0
	goto l
ad:
	k = 1
	goto m
ae:
	k = 0
	goto m
ag:
	k = 0
	goto m
b:
	return 0
w:
	l = 1
	goto f
x:
	l = 0
	goto f
z:
	l = 0
	goto f
A:
	n = 1
	goto g
B:
	n = 0
	goto g
D:
	n = 0
	goto g
ah:
	if d == 0 {
		e = c
		goto c
	}
	if l1 == d {
		goto ai
	}
	if l1 == 0 {
		goto aj
	}
	if d == 0 {
		goto ak
	}
	L = l1
	N = d
al:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if ax != a9 {
		goto am
	}
	ay = 1
	if ax != 0 {
		L = L + ay
		N = N + ay
		goto al
	}
	h = 1
e:
	if h != 0 {
		goto an
	}
	az = c
ao:
	bc = *(*int32)(unsafe.Add(a, _consts[149]))
	m.T0[bc].(func(*base.Module, int32))(m, d)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	e = az
	goto c
h:
	goto ah
ap:
	if o == 0 {
		goto aq
	}
	g = d
	p = ao
ar:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	switch H {
	case 0:
		K = g
		goto n
	default:
		au = H
		av = p
	case 9, 10, 13, 32:
		goto as
	}
at:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(au)
	aw = 1
	g = g + aw
	p = av + aw
	goto ar
o:
	goto ap
n:
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(a8)
	goto h
aq:
	f = d
r:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch aq {
	case 0:
		goto h
	default:
	case 9, 10, 13, 32:
		goto au
	}
	f = f + 1
	goto r
au:
	ar = aq
	G = f
av:
	switch ar & 255 {
	case 0:
		K = f
		goto n
	default:
	case 9, 10, 13, 32:
		goto aw
	}
	f = G
	goto r
aw:
	as = G + 1
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	ar = a6
	G = as
	goto av
as:
	I = H
	J = p
ax:
	switch I & 255 {
	case 0:
		K = g
		goto n
	default:
		au = I
		av = J
		goto at
	case 9, 10, 13, 32:
	}
	at = J + 1
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	I = a7
	J = at
	goto ax
ai:
	h = 1
	goto e
aj:
	h = 0
	goto e
ak:
	h = 0
	goto e
am:
	h = 0
	goto e
an:
	Fn12516(m, b)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	Fn12477(m, b)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	az = 1
	goto ao
G:
	q = 1
	goto i
H:
	q = 0
	goto i
J:
	q = 0
	goto i
K:
	r = 1
	goto j
L:
	r = 0
	goto j
N:
	r = 0
	goto j
O:
	s = 1
	goto k
P:
	s = 0
	goto k
R:
	s = 0
	goto k
T:
	aO = t
	goto U
V:
	aP = 1
	goto W
X:
	aQ = 1
	goto Y
}
func Fn12982(m *base.Module, l0 int32) {
	a := m.M
	var y, z, c, j, A, B, d, k, C, D, l, b, n, o, E, p int32
	var F, e, q, G, H, f, r, I, J, K, L, g, s, N, O, P int32
	var Q, t, h, u, R, S, v, i, w, T, U, x, V, W, X, Y int32
	y = m.G0
	m.G0 = y - 32
	z = m.G0
	if z < 0 {
		goto e
	}
	if l0 != 0 {
		goto f
	}
g:
	Y = m.G0
	m.G0 = Y + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, _consts[149]))
	m.T0[A].(func(*base.Module, int32))(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	d = j
h:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, _consts[149]))
	m.T0[C].(func(*base.Module, int32))(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if k != 0 {
		d = k
		goto h
	}
b:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if l != 0 {
		goto i
	}
j:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if g != 0 {
		goto k
	}
l:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if t != 0 {
		goto m
	}
n:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if v != 0 {
		goto o
	}
p:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if x != 0 {
		goto q
	}
c:
	W = *(*int32)(unsafe.Add(a, _consts[149]))
	m.T0[W].(func(*base.Module, int32))(m, l0)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		goto g
	}
a:
	return
i:
	b = l
r:
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if o != 0 {
		goto s
	}
t:
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if p != 0 {
		goto u
	}
v:
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, _consts[149]))
	m.T0[G].(func(*base.Module, int32))(m, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if q == 0 {
		goto d
	}
	f = q
w:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	I = *(*int32)(unsafe.Add(a, _consts[149]))
	m.T0[I].(func(*base.Module, int32))(m, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if r != 0 {
		f = r
		goto w
	}
d:
	K = *(*int32)(unsafe.Add(a, _consts[149]))
	m.T0[K].(func(*base.Module, int32))(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if n != 0 {
		b = n
		goto r
	}
	goto j
s:
	Fn13161(m, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto t
u:
	Fn12868(m, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto v
k:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if s != 0 {
		goto x
	}
y:
	P = *(*int32)(unsafe.Add(a, _consts[149]))
	m.T0[P].(func(*base.Module, int32))(m, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto l
x:
	N = *(*int32)(unsafe.Add(a, _consts[149]))
	m.T0[N].(func(*base.Module, int32))(m, s)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto y
m:
	h = t
z:
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	R = *(*int32)(unsafe.Add(a, _consts[149]))
	m.T0[R].(func(*base.Module, int32))(m, h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if u != 0 {
		h = u
		goto z
	}
	goto n
o:
	i = v
A:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	T = *(*int32)(unsafe.Add(a, _consts[149]))
	m.T0[T].(func(*base.Module, int32))(m, i)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if w != 0 {
		i = w
		goto A
	}
	goto p
q:
	Fn12868(m, x)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn13287(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, t, b, u, v, w, x, y, z, d, A, i, B, C, j, k int32
	var l, D, n, o, p, q, e, f, E, F, g, G, r, H, s, I int32
	var c, J, K, L, N, O int32
	h = 0
	t = m.G0
	b = t - 48
	m.G0 = b
	if l0 == h {
		goto b
	}
	switch l1 {
	case 0:
		goto e
	case 1:
		goto d
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 8503873
	Fn13230(m, l0, 12, 9315432, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d <= 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	switch B - 1 {
	case 0, 8:
		goto h
	default:
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8814681
	Fn13230(m, l0, 11, 9315432, b+32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	x = Fn13281(m, l0, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn13234(m, l0, x)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto d
	}
a:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8592135
	Fn13230(m, l0, 23, 9315432, b+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
h:
	j = 1
	k = d - j
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != j {
		goto i
	}
	n = h
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	o = l + k<<2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = q
	e = 9357320
	f = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if f == q {
		c = e
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if E == 0 {
		c = e
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(g)+4))
	switch G - 1 {
	case 0, 1, 6:
		goto k
	default:
		c = e
	case 17:
		goto l
	}
c:
	J = Fn13261(m, l0, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn13234(m, l0, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13235(m, N, p)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
i:
	D = *(*int32)(unsafe.Add(a, uint32(l+d<<2-8)))
	n = D
	goto j
l:
	I = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c = I
	goto c
k:
	r = *(*int32)(unsafe.Add(a, uint32(g)+8))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if H == 32 {
		goto m
	}
	s = r
n:
	c = s
	goto c
m:
	s = 9357320
	goto n
}
func Fn13555(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, c, d, p, h, q, r, s, t, i, u, v, w, x, y, e int32
	var z, A, B, C, D, E, F, G, H, I, J, K, L, N, f, O int32
	var P, Q, g, R, j, k, l, n, b int32
	o = m.G0
	c = o - 32
	m.G0 = c
	d = -1
	if l0 == 0 {
		b = d
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p != 0 {
		b = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	q = base.B2i32(h == 1)
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = q
	if h == 1 {
		b = d
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if r == 0 {
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if v&2 != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	switch w - 1 {
	case 0, 7:
		goto f
	default:
	}
	A = Fn14002(m, l0, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		b = d
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2017)))
	if C&1 == 0 {
		goto c
	}
	D = Fn14275(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(a, uint32(F)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = G
	H = Fn13552(m, l0, c+12, 9086)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(l3))) = J
	Fn13557(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	b = H
b:
	m.G0 = c + 32
	return b
d:
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15027(m, 8988676, 2429, 8717646)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 20, 276, i, i)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		b = d
		goto b
	}
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 1
	b = 0
	goto b
f:
	Fn15026(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15027(m, 8988676, 2441, 8717646)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 20, 786689, e, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	b = e
	goto b
c:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = *(*int32)(unsafe.Add(a, uint32(L)+48))
	f = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if P != 1 {
		b = f
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if Q != 0 {
		b = f
		goto b
	}
	g = Fn15018(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if g != 0 {
		goto g
	}
	n = 2
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = n
	b = f
	goto b
g:
	j = 2
	if g&-8388608 == 16777216 {
		goto i
	}
	k = 1
j:
	if g < 0 {
		goto k
	}
	l = k
l:
	n = l
	goto h
i:
	k = j
	goto j
k:
	l = j
	goto l
}
func Fn13579(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, t, d, u, v, g, w, x, b, e, h, y, i, z, A, j int32
	var k, B, C, l, D, E, F, G, H, I, f, J, n, o, K, L int32
	var N, O, P, Q, R, S, p, q, T, U, c, V, W, X int32
	var r, Y, Z int64
	_ = V
	s = m.G0
	m.G0 = s - 32
	t = m.G0
	if t < 0 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	u = *(*int32)(unsafe.Add(a, uint32(d)+584))
	if u == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+664))
	if v != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if g == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+620))
	if w != 0 {
		goto e
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1952)))
	if x&1 != 0 {
		goto b
	}
e:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+2596))
	e = *(*int32)(unsafe.Add(a, uint32(b)+40))
	h = e & l1
	if h == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if y != 0 {
		goto h
	}
i:
	if e&512 != 0 {
		f = b
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = *(*int32)(unsafe.Add(a, uint32(k)+116))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+40)))
	if C&8 != 0 {
		goto c
	}
	if g == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l < 772 {
		goto c
	}
	if l == 65536 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[100])))
	if D != 0 {
		goto j
	}
k:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F != 0 {
		goto c
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2009)))
	if G&64 == 0 {
		f = b
		goto f
	}
c:
	Fn13662(m, b, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+2596))
	f = I
f:
	J = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if J == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	o = *(*int32)(unsafe.Add(a, uint32(n)+800))
	*(*int32)(unsafe.Add(a, uint32(n)+800)) = o + 1
	if base.B2i32(0 < o) == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+2596))
	O = *(*int32)(unsafe.Add(a, uint32(N)+56))
	P = m.T0[O].(func(*base.Module, int32, int32) int32)(m, K, L)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	if P != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	Fn13655(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto d
	}
a:
	if e&128 != 0 {
		goto b
	}
	if l1 != h {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+2596))
	if l1&1 != 0 {
		goto l
	}
	q = 88
m:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(p+q))))
	if T != 255 {
		goto b
	}
	U = m.G0
	c = U - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	r = 1000000000
	V = Fn27780(m, 0, r, c+8)
	a = m.M
	Y = *(*int64)(unsafe.Add(a, uint32(c)+8))
	Z = base.I64_div_u_s(Y, r)
	m.G0 = c + 16
	Fn13674(m, p, Z)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto d
	}
b:
	X = m.G0
	m.G0 = X + 32
	return
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(i)+116))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z)+40)))
	if A&8 != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j < 772 {
		goto a
	}
	if j == 65536 {
		goto a
	}
	goto i
j:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2011)))
	if E&1 == 0 {
		goto c
	}
	goto k
d:
	return
l:
	q = 76
	goto m
}
func Fn13707(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, y, z, b, k, A, B, l, i, C, D, E, n, F, G, H int32
	var I, o, J, K, p, q, L, N, O, g, P, Q, R, r, d, S int32
	var T, U, j, s, V, W, c, t, X, u, Y, Z, aa, v, ab, w int32
	var h, ac, ad, x, e int32
	f = 0
	if l1 != -1 {
		g = l1
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if y != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	N = *(*int32)(unsafe.Add(a, uint32(q)+20))
	O = base.I32_div_s(L-N, int32(20))
	g = O
c:
	if uint32(g) <= 8 {
		d = g
		goto a
	}
	return 0
a:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	T = *(*int32)(unsafe.Add(a, uint32(S)+116))
	U = *(*int32)(unsafe.Add(a, uint32(T)+40))
	if U&2|d == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(j)+960))
	if s == 0 {
		e = f
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)+968))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[151]))))
	c = V
	t = s
g:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(c+8))))
	if W != X {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if Y == 0 {
		e = f
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if Z == 0 {
		h = c
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+16)))
	v = aa & 255
	if uint32(v) <= 14 {
		goto i
	}
	w = 0
j:
	if w == 0 {
		e = f
		goto b
	}
	h = c
d:
	ac = Fn13708(m, l0, 327691, h)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto k
	}
	if ac != 0 {
		goto l
	}
	x = 0
m:
	e = x
b:
	return e
n:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+20))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+124))
	if R != 0 {
		goto o
	}
	r = 5
p:
	d = r
	goto a
e:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if z == 0 {
		goto q
	}
	b = 0
r:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = *(*int32)(unsafe.Add(a, uint32(k)+992))
	if uint32(b) < uint32(A+9) {
		goto s
	}
	l = 0
t:
	i = l
u:
	if i != 0 {
		goto v
	}
w:
	n = b + 1
	F = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if uint32(n) < uint32(F) {
		b = n
		goto r
	}
	return 0
q:
	return 0
x:
	switch b - 4 {
	case 0:
		goto y
	case 1:
		goto n
	default:
		g = b
		goto c
	}
s:
	if !(9 <= uint32(b)) {
		l = b<<3 + 23314704
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(k)+220))
	i = B + b<<3 - 72
	goto u
v:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	D = *(*int32)(unsafe.Add(a, uint32(C)+20))
	E = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if D&E != 0 {
		goto x
	}
	goto w
y:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	H = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if H == 32 {
		goto z
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	o = *(*int32)(unsafe.Add(a, uint32(I)+20))
	J = *(*int32)(unsafe.Add(a, uint32(o)+124))
	if J != 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(o)+104))
	if K != 0 {
		goto B
	}
	p = 4
C:
	d = p
	goto a
z:
	d = 4
	goto a
A:
	d = 6
	goto a
B:
	p = 5
	goto C
o:
	r = 6
	goto p
f:
	h = 23326052
	goto d
h:
	u = t - 1
	if u != 0 {
		c = c + 60
		t = u
		goto g
	}
	e = f
	goto b
i:
	ab = *(*int32)(unsafe.Add(a, uint32(j+v<<2)+840))
	w = ab
	goto j
k:
	return 0
l:
	x = h
	goto m
}
func Fn13795(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, f, k, l, g, c, u, h, b, v, n, w, x, y, z int32
	var d, o, p, A, B, C, q, D, E, F, G, r, i, H, I, J int32
	var K, e, L, N, O, j, P int32
	s = m.G0
	m.G0 = s - 32
	t = m.G0
	if t < 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k != 21 {
		goto g
	}
	n = f
h:
	if 16385 <= uint32(n) {
		goto i
	}
	z = m.G0
	d = z - 16
	m.G0 = d
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = o - 21
	if 3 <= uint32(p) {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+2668))
	if q != 0 {
		goto k
	}
	r = p
l:
	i = 1
	if uint32(i) < uint32(r) {
		e = i
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if H != 0 {
		e = i
		goto b
	}
	Fn15026(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn15027(m, 8980751, 1060, 8878633)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn13798(m, l0, 10, 271)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = 0
b:
	m.G0 = d + 16
	j = base.B2i32(e != 0)
c:
	P = m.G0
	m.G0 = P + 32
	return j
f:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn15026(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn15027(m, 8984097, 289, 8878666)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn13798(m, l0, 10, 443)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	j = 0
	goto c
g:
	if k != 23 {
		goto d
	}
	if f == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	g = f - 1
	if g == 0 {
		b = g
		goto e
	}
	c = g
m:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c+l))))
	if u != 0 {
		b = c
		goto e
	}
	h = c - 1
	if h != 0 {
		c = h
		goto m
	}
	b = h
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = b
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b+l))))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = v
	n = b
	goto h
i:
	Fn15026(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15027(m, 8984097, 302, 8878666)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn13798(m, l0, 22, 146)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		j = 0
		goto c
	}
a:
	return 0
j:
	Fn15026(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15027(m, 8980751, 1043, 8878633)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn13798(m, l0, 10, 443)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = 0
	goto b
k:
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(o)
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+2660))
	m.T0[q].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, 0, D, 257, d+15, 1, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = G - 21
	goto l
}
func Fn14023(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, c, d, k, l, n, t, u, v, o, w, p, x, y, e, z int32
	var A, B, C, f, D, E, F, G, g, H, q, I, J, r, K, L int32
	var N, O, P, Q, h, R, i, S, T, j, U, b int32
	s = m.G0
	c = s - 16
	m.G0 = c
	d = 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	l = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if l&171 == 0 {
		b = d
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(k)+16))
	t = Fn14044(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = Fn13491(m, t, c+12, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if o != 0 {
		goto f
	}
g:
	Fn15026(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15027(m, 8976964, 4410, 8696617)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = 0
	Fn13998(m, l0, 40, 221, e, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	b = e
b:
	m.G0 = c + 16
	return b
h:
	if n&65 == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if A == 0 {
		goto c
	}
	Fn15026(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15027(m, 8976964, 4416, 8696617)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = 0
	Fn13998(m, l0, 40, 169, f, f)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		b = f
		goto b
	}
a:
	return 0
f:
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if p&l != 0 {
		goto h
	}
	goto g
c:
	if n&2 == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+932))
	if E != 0 {
		goto d
	}
	Fn15026(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn15027(m, 8976964, 4421, 8696617)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = 0
	Fn13998(m, l0, 80, 786691, g, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	b = g
	goto b
d:
	if p&8 == 0 {
		b = d
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	I = *(*int32)(unsafe.Add(a, uint32(q)+668))
	if I != 0 {
		b = d
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(q)+672))
	r = 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K)+20)))
	if L&8 == 0 {
		i = r
		goto e
	}
	N = Fn16798(m, J)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N&128 != 0 {
		i = r
		goto e
	}
	Fn15026(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn15027(m, 8988676, 4898, 8765719)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 20, 318, h, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	i = h
e:
	if i != 0 {
		b = d
		goto b
	}
	Fn15026(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn15027(m, 8976964, 4432, 8696617)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	j = 0
	Fn13998(m, l0, 40, 304, j, j)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	b = j
	goto b
}
func Fn14756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, o, p, au, O, av, q, i, P, Q, R, r, S, T, s, t int32
	var U, V, u, v, W, w, x, X, y, z, Y, Z, aa, ab, ac, ad int32
	var ae, af, aw, A, ag, ah, B, ai, C, D, aj, E, F, ak, G, H int32
	var al, am, c, b, ax, ay, az, aA, an, I, aB, J, K, j, ao, L int32
	var e, k, l, f, N, ap, aq, g, aC, d, ar, n, aD, aE, as, aF int32
	var aG, aH, at, aI int32
	h = 0
	o = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	p = o - 1
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if au&4 != 0 {
		goto e
	}
	if o == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l3)))
	A = *(*int32)(unsafe.Add(a, uint32(aw+p<<2)))
	ag = 0
	ah = 16
	B = int32(uint32(A) >> (uint(ah) % 32))
	if B != 0 {
		goto g
	}
	ai = ag
h:
	if B != 0 {
		goto i
	}
	C = A
j:
	D = int32(uint32(C) >> 8)
	if D != 0 {
		goto k
	}
	aj = 0
l:
	if D != 0 {
		goto m
	}
	E = C
n:
	F = int32(uint32(E) >> 4)
	if F != 0 {
		goto o
	}
	ak = 0
p:
	if F != 0 {
		goto q
	}
	G = E
r:
	H = int32(uint32(G) >> 2)
	if H != 0 {
		goto s
	}
	al = 0
t:
	if H != 0 {
		goto u
	}
	am = G
v:
	c = p<<5 | base.B2i32(A != ag) | ai | aj | ak | al + base.B2i32(1 < uint32(am))
c:
	b = Fn15810(m, c+1, 4, 8982210, 467)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if b == 0 {
		goto w
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if ay <= 0 {
		goto x
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	an = aA & 1
y:
	if an == 0 {
		n = h
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if I <= 0 {
		goto z
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l3)))
	J = 0
	K = I
	j = I << 5
A:
	ao = K - 1
	L = *(*int32)(unsafe.Add(a, uint32(aB+ao<<2)))
	if L != 0 {
		goto B
	}
	g = J
C:
	if 1 < K {
		J = g
		K = ao
		j = j - 32
		goto A
	}
	if g <= 0 {
		d = g
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	if 661 < aC {
		n = 0
		goto b
	}
	d = g
d:
	if c < d {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b+d<<2))) = -1
	ar = d + 1
	if ar != 0 {
		goto E
	}
	n = ar
b:
	Fn15026(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn15027(m, 8982210, 472, 8702813)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	as = 0
	Fn15028(m, 3, 106, as, as)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	at = n
F:
	Fn15908(m, b, 8982210, 478)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	return at
e:
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 0 < O {
		goto G
	}
	ae = h
H:
	if o != 0 {
		goto I
	}
	af = 0
J:
	c = af
	goto c
G:
	av = *(*int32)(unsafe.Add(a, uint32(l3)))
	q = av
	i = p
	P = h
	Q = O
	R = h
K:
	if i != 0 {
		goto L
	}
	r = -1
M:
	S = 0
	T = 16
	s = *(*int32)(unsafe.Add(a, uint32(q)))
	t = int32(uint32(s) >> (uint(T) % 32))
	if t != 0 {
		goto N
	}
	U = S
O:
	V = 0
	if t != 0 {
		goto P
	}
	u = s
Q:
	v = int32(uint32(u) >> 8)
	if v != 0 {
		goto R
	}
	W = V
S:
	if v != 0 {
		goto T
	}
	w = u
U:
	x = int32(uint32(w) >> 4)
	if x != 0 {
		goto V
	}
	X = 0
W:
	if x != 0 {
		goto X
	}
	y = w
Y:
	z = int32(uint32(y) >> 2)
	if z != 0 {
		goto Z
	}
	Y = 0
aa:
	if z != 0 {
		goto ab
	}
	Z = y
ac:
	if i != 0 {
		goto ad
	}
	aa = U | base.B2i32(s != V) | W | X | Y + base.B2i32(1 < uint32(Z))
ae:
	ab = (r^-1)&32 + P + aa
	ac = 1
	ad = Q - ac
	if ad != 0 {
		q = q + 4
		i = i - ac
		P = ab
		Q = ad
		R = r
		goto K
	}
	ae = ab
	goto H
L:
	r = R
	goto M
N:
	U = T
	goto O
P:
	u = t
	goto Q
R:
	W = 8
	goto S
T:
	w = v
	goto U
V:
	X = 4
	goto W
X:
	y = x
	goto Y
Z:
	Y = 2
	goto aa
ab:
	Z = z
	goto ac
ad:
	aa = S
	goto ae
I:
	af = ae
	goto J
f:
	c = 0
	goto c
g:
	ai = ah
	goto h
i:
	C = B
	goto j
k:
	aj = 8
	goto l
m:
	E = D
	goto n
o:
	ak = 4
	goto p
q:
	G = F
	goto r
s:
	al = 2
	goto t
u:
	am = H
	goto v
a:
	return 0
w:
	return 0
E:
	aG = Fn14753(m, l0, l1, l2, b, l4)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	at = aG
	goto F
x:
	an = 0
	goto y
z:
	d = 0
	goto d
B:
	e = J
	k = -2147483648
	l = 32
af:
	if k&L != 0 {
		goto ag
	}
	f = e
ah:
	if L&int32(uint32(k)>>1) != 0 {
		goto ai
	}
	N = f
aj:
	ap = 2
	aq = l - ap
	if aq != 0 {
		e = N
		k = int32(uint32(k) >> (uint(ap) % 32))
		l = aq
		goto af
	}
	g = N
	goto C
ag:
	if e <= c {
		goto ak
	}
al:
	f = e + 1
	goto ah
ak:
	*(*int32)(unsafe.Add(a, uint32(b+e<<2))) = j + l - 33
	goto al
ai:
	if f <= c {
		goto am
	}
an:
	N = f + 1
	goto aj
am:
	*(*int32)(unsafe.Add(a, uint32(b+f<<2))) = j + l - 34
	goto an
D:
	n = d + 1
	goto b
}
func Fn14869(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var al, am, bm, bn, bo, an, ao, bp, K, bq, b, ap, br, L, e, bs int32
	var f, bt, g, bu, h, bv, i, bw, d, bx, by, bz, bA, bB, bC, bD int32
	var bE, bF, aq, ar, N, t, bG, o, as, at, au, bH, bI, O, P, av int32
	var aw, ax, ay, az, u, v, aA, aB, Q, w, bJ, p, aC, aD, aE, bK int32
	var bL, R, S, aF, aG, aH, aI, aJ, x, y, aK, aL, T, z, bM, q int32
	var aM, aN, aO, bN, bO, U, V, aP, aQ, aR, aS, aT, A, B, bP, bQ int32
	var bR, bS, j, k, aU, aV, W, C, bT, r, aW, aX, aY, bU, bV, X int32
	var Y, aZ, a0, a1, a2, a3, D, E, l, Z, n, bW, bX, a4, a5, aa int32
	var F, bY, s, a6, a7, a8, bZ, b0, ab, ac, a9, ba, bb, bc, bd, G int32
	var H, c, be, b1, bf, ad, b2, I, bg, J, ae, af, bh, bi, b3, b4 int32
	var ag, ah, ai, bj, b5, b6, aj, b7, b8, bk, bl, b9, ak int32
	al = 1
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	bm = *(*int32)(unsafe.Add(a, uint32(am)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	if bm != bo {
		ak = al
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if an == 0 {
		goto n
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ao == 0 {
		goto n
	}
	if an != ao {
		ak = al
		goto h
	}
n:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if bp&2 != 0 {
		goto x
	}
	if l2 != 0 {
		b = l2
		ap = 0
		goto o
	}
	K = Fn14380(m)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	if K != 0 {
		b = K
		ap = K
		goto o
	}
	return -1
h:
	return ak
x:
	return 0
o:
	Fn14384(m, b)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	L = -1
	e = Fn14386(m, b)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	f = Fn14386(m, b)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	g = Fn14386(m, b)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
	h = Fn14386(m, b)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	i = Fn14386(m, b)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	d = Fn14386(m, b)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	if d == 0 {
		c = L
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+28))
	bA = m.T0[bz].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, e, f, g, b)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	if bA == 0 {
		goto y
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+28))
	bE = m.T0[bD].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, h, i, d, b)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	if bE == 0 {
		goto z
	}
	if h != 0 {
		goto A
	}
	aq = 0
B:
	if aq == 0 {
		goto C
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if N != 0 {
		goto D
	}
	t = 1
E:
	bG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if N != bG {
		u = t
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	as = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if as < o {
		u = t
		goto c
	}
	if N != 0 {
		goto F
	}
	at = -1
G:
	if o < as {
		goto p
	}
	if o <= 0 {
		goto H
	}
	au = o<<2 - 4
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	O = au + bH
	P = bI + au
	av = o + 1
I:
	aw = *(*int32)(unsafe.Add(a, uint32(O)))
	ax = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(ax) < uint32(aw) {
		u = t
		goto c
	}
	if uint32(aw) < uint32(ax) {
		goto p
	}
	ay = 4
	az = av - 1
	if 2 <= az {
		O = O - ay
		P = P - ay
		av = az
		goto I
	}
	v = 0
i:
	if v != 0 {
		goto J
	}
	if i != 0 {
		goto K
	}
	aA = 0
L:
	if aA == 0 {
		goto M
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if Q != 0 {
		goto N
	}
	w = 1
O:
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if Q != bJ {
		x = w
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aC < p {
		x = w
		goto d
	}
	if Q != 0 {
		goto P
	}
	aD = -1
Q:
	if p < aC {
		goto q
	}
	if p <= 0 {
		goto R
	}
	aE = p<<2 - 4
	bK = *(*int32)(unsafe.Add(a, uint32(f)))
	bL = *(*int32)(unsafe.Add(a, uint32(i)))
	R = aE + bK
	S = bL + aE
	aF = p + 1
S:
	aG = *(*int32)(unsafe.Add(a, uint32(R)))
	aH = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(aH) < uint32(aG) {
		x = w
		goto d
	}
	if uint32(aG) < uint32(aH) {
		goto q
	}
	aI = 4
	aJ = aF - 1
	if 2 <= aJ {
		R = R - aI
		S = S - aI
		aF = aJ
		goto S
	}
	y = 0
j:
	if y != 0 {
		goto T
	}
	if d != 0 {
		goto U
	}
	aK = 0
V:
	if aK == 0 {
		goto W
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if T != 0 {
		goto X
	}
	z = 1
Y:
	bM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if T != bM {
		A = z
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aM < q {
		A = z
		goto e
	}
	if T != 0 {
		goto Z
	}
	aN = -1
aa:
	if q < aM {
		goto r
	}
	if q <= 0 {
		goto ab
	}
	aO = q<<2 - 4
	bN = *(*int32)(unsafe.Add(a, uint32(g)))
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	U = aO + bN
	V = bO + aO
	aP = q + 1
ac:
	aQ = *(*int32)(unsafe.Add(a, uint32(U)))
	aR = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(aR) < uint32(aQ) {
		A = z
		goto e
	}
	if uint32(aQ) < uint32(aR) {
		goto r
	}
	aS = 4
	aT = aP - 1
	if 2 <= aT {
		U = U - aS
		V = V - aS
		aP = aT
		goto ac
	}
	B = 0
k:
	if B != 0 {
		goto ad
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bR = Fn14870(m, l0, bP, bQ, b)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	if bR != 0 {
		goto ae
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j == 0 {
		c = L
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k == 0 {
		c = L
		goto a
	}
	if k != 0 {
		goto af
	}
	aU = 0
ag:
	if aU == 0 {
		goto ah
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if W != 0 {
		goto ai
	}
	C = 1
aj:
	bT = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if W != bT {
		D = C
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aW < r {
		D = C
		goto f
	}
	if W != 0 {
		goto ak
	}
	aX = -1
al:
	if r < aW {
		goto s
	}
	if r <= 0 {
		goto am
	}
	aY = r<<2 - 4
	bU = *(*int32)(unsafe.Add(a, uint32(j)))
	bV = *(*int32)(unsafe.Add(a, uint32(k)))
	X = aY + bU
	Y = bV + aY
	aZ = r + 1
an:
	a0 = *(*int32)(unsafe.Add(a, uint32(X)))
	a1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(a1) < uint32(a0) {
		D = C
		goto f
	}
	if uint32(a0) < uint32(a1) {
		goto s
	}
	a2 = 4
	a3 = aZ - 1
	if 2 <= a3 {
		X = X - a2
		Y = Y - a2
		aZ = a3
		goto an
	}
	E = 0
l:
	if E != 0 {
		c = 1
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bW == Z {
		c = Z
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bX == 0 {
		c = Z
		goto a
	}
	if l != 0 {
		goto ao
	}
	a4 = 0
ap:
	if a4 == 0 {
		goto aq
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if aa != 0 {
		goto ar
	}
	F = 1
as:
	bY = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if aa != bY {
		G = F
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if a6 < s {
		G = F
		goto g
	}
	if aa != 0 {
		goto at
	}
	a7 = -1
au:
	if s < a6 {
		goto t
	}
	if s <= 0 {
		goto av
	}
	a8 = s<<2 - 4
	bZ = *(*int32)(unsafe.Add(a, uint32(n)))
	b0 = *(*int32)(unsafe.Add(a, uint32(l)))
	ab = a8 + bZ
	ac = b0 + a8
	a9 = s + 1
aw:
	ba = *(*int32)(unsafe.Add(a, uint32(ab)))
	bb = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(bb) < uint32(ba) {
		G = F
		goto g
	}
	if uint32(ba) < uint32(bb) {
		goto t
	}
	bc = 4
	bd = a9 - 1
	if 2 <= bd {
		ab = ab - bc
		ac = ac - bc
		a9 = bd
		goto aw
	}
	H = 0
m:
	c = base.B2i32(H != 0)
a:
	if b != 0 {
		goto ax
	}
u:
	Fn14383(m, ap)
	a = m.M
	b9 = m.ExcPending
	if b9 == 0 {
		ak = c
		goto h
	}
b:
	return 0
y:
	c = 1
	goto a
z:
	c = 1
	goto a
A:
	aq = e
	goto B
C:
	if e != 0 {
		goto ay
	}
	ar = base.B2i32(h != 0)
az:
	v = ar
	goto i
ay:
	ar = -1
	goto az
D:
	t = -1
	goto E
c:
	v = u
	goto i
F:
	at = 1
	goto G
p:
	u = at
	goto c
H:
	v = 0
	goto i
J:
	c = 1
	goto a
K:
	aA = f
	goto L
M:
	if f != 0 {
		goto aA
	}
	aB = base.B2i32(i != 0)
aB:
	y = aB
	goto j
aA:
	aB = -1
	goto aB
N:
	w = -1
	goto O
d:
	y = x
	goto j
P:
	aD = 1
	goto Q
q:
	x = aD
	goto d
R:
	y = 0
	goto j
T:
	c = 1
	goto a
U:
	aK = g
	goto V
W:
	if g != 0 {
		goto aC
	}
	aL = base.B2i32(d != 0)
aD:
	B = aL
	goto k
aC:
	aL = -1
	goto aD
X:
	z = -1
	goto Y
e:
	B = A
	goto k
Z:
	aN = 1
	goto aa
r:
	A = aN
	goto e
ab:
	B = 0
	goto k
ad:
	c = 1
	goto a
ae:
	c = 1
	goto a
af:
	aU = j
	goto ag
ah:
	if j != 0 {
		goto aE
	}
	aV = base.B2i32(k != 0)
aF:
	E = aV
	goto l
aE:
	aV = -1
	goto aF
ai:
	C = -1
	goto aj
f:
	E = D
	goto l
ak:
	aX = 1
	goto al
s:
	D = aX
	goto f
am:
	E = 0
	goto l
ao:
	a4 = n
	goto ap
aq:
	if n != 0 {
		goto aG
	}
	a5 = base.B2i32(l != 0)
aH:
	H = a5
	goto m
aG:
	a5 = -1
	goto aH
ar:
	F = -1
	goto as
g:
	H = G
	goto m
at:
	a7 = 1
	goto au
t:
	G = a7
	goto g
av:
	H = 0
	goto m
ax:
	be = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if be != 0 {
		goto aI
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bf = b1 - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bf
	ad = *(*int32)(unsafe.Add(a, uint32(b)+32))
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	I = *(*int32)(unsafe.Add(a, uint32(b2+bf<<2)))
	if uint32(ad) <= uint32(I) {
		goto v
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = ad - I
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bg - J
	ae = 1
	af = (bg - ae) & 15
	if J&ae == 0 {
		ag = J
		ah = af
		goto w
	}
	bh = 1
	bi = J - bh
	if af != 0 {
		ag = bi
		ah = af - bh
		goto w
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b4
	ag = bi
	ah = 15
w:
	if ad == I+ae {
		goto v
	}
	ai = ah
	bj = ag
aJ:
	if ai == 0 {
		goto aK
	}
	aj = ai - 1
aL:
	if aj != 0 {
		goto aM
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b8
	bk = 15
aN:
	bl = bj - 2
	if bl != 0 {
		ai = bk
		bj = bl
		goto aJ
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	goto u
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = be - 1
	goto u
aK:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b6
	aj = 15
	goto aL
aM:
	bk = aj - 1
	goto aN
}
func Fn15004(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var af, ag, ah, g, J, ai, aj, t, K, ak, al, am, an, ao, u, e int32
	var i, ap, aq, ar, j, as, at, au, v, av, aw, d, ax, ay, az, aA int32
	var aB, L, N, k, w, aC, x, aD, O, P, aE, Q, aF, l, y, aG int32
	var z, aH, R, S, aI, T, aJ, aK, n, A, aL, B, aM, U, V, aN int32
	var W, C, aO, D, o, p, X, Y, q, E, F, c, b, h, r, Z int32
	var aP, aa, ab, aQ, aR, ac, aS, aT, aU, aV, aW, aX, s, ad, ae, G int32
	var H, I, f, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	var a7, a8 int64
	af = m.G0
	m.G0 = af - 32
	ag = m.G0
	if ag < 0 {
		goto o
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if ah != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	J = Fn14982(m, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if J == 0 {
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(J)+108))
	t = aj
q:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if K != 0 {
		goto r
	}
s:
	if g == 0 {
		goto t
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	u = ao
u:
	if u <= 0 {
		goto b
	}
	e = 0
v:
	i = 0
	if g == i {
		j = i
		goto e
	}
	if e < 0 {
		j = i
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if ap <= e {
		j = i
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+e<<2)))
	j = ar
e:
	as = *(*int32)(unsafe.Add(a, uint32(j)+4))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if as == at {
		goto w
	}
x:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if a5 != 0 {
		goto b
	}
	if e != u-1 {
		e = e + 1
		goto v
	}
b:
	a6 = m.G0
	m.G0 = a6 + 32
	return
o:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
p:
	t = 0
	goto q
r:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	am = m.T0[K].(func(*base.Module, int32, int32) int32)(m, t, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto b
	}
	goto s
t:
	u = -1
	goto u
w:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	v = m.T0[au].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if v == 0 {
		goto y
	}
	d = Fn14967(m, l0, v)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if d == 0 {
		goto z
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aB)))
	if L == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if N == 0 {
		goto f
	}
	k = N
	w = L
A:
	aC = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	x = Fn15868(m, aC)
	a = m.M
	aD = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	O = Fn15868(m, aD)
	a = m.M
	if x != O {
		Q = O
		goto B
	}
	P = 1
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aE != 0 {
		k = k + P
		w = w + P
		goto A
	}
	Q = x
B:
	if x-Q == 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l = aF
	y = 9062501
C:
	aG = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	z = Fn15868(m, aG)
	a = m.M
	aH = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	R = Fn15868(m, aH)
	a = m.M
	if z != R {
		T = R
		goto D
	}
	S = 1
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aI != 0 {
		l = l + S
		y = y + S
		goto C
	}
	T = z
D:
	if z-T != 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	n = aK
	A = 9078472
E:
	aL = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	B = Fn15868(m, aL)
	a = m.M
	aM = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	U = Fn15868(m, aM)
	a = m.M
	if B != U {
		W = U
		goto F
	}
	V = 1
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aN != 0 {
		n = n + V
		A = A + V
		goto E
	}
	W = B
F:
	if B-W != 0 {
		goto g
	}
f:
	C = Fn14983(m, l0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if D == 0 {
		goto j
	}
	if C == 0 {
		goto j
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, uint32(D)))
	if p <= o {
		goto G
	}
	X = o
	Y = o
	q = o
H:
	E = C + 8 + q*24
	F = X
	c = Y
I:
	b = D + F*24
	h = F
J:
	r = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if r == 2 {
		goto K
	}
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	if aP <= q {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b+8)))
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if ab < aa {
		G = h
		H = c
		goto l
	}
	if aa != ab {
		goto k
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aR = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if aQ == aR {
		goto L
	}
	ac = 1
M:
	if ac == r {
		goto N
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b+20))))
	if aS&1 != 0 {
		ae = c
		goto m
	}
	f = -1
c:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = f
	if f < 0 {
		goto g
	}
j:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aZ = Fn14970(m, aY, d)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		goto O
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = a3 + 1
	goto b
y:
	aw = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(aw)
	goto b
z:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.T0[ay].(func(*base.Module, int32))(m, v)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(aA)
	goto b
g:
	Fn14968(m, d)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto x
G:
	f = 0
	goto c
P:
	f = I
	goto c
h:
	goto P
l:
	if G < p {
		X = G
		Y = H
		q = q + 1
		goto H
	}
	I = H
	goto h
Q:
	G = h + 1
	H = ae
	goto l
K:
	Z = h + 1
	if Z < p {
		b = b + 24
		h = Z
		goto J
	}
	I = c
	goto h
m:
	goto Q
k:
	aT = *(*int32)(unsafe.Add(a, uint32(b+12)))
	switch aT {
	case 0:
		goto R
	default:
	case 2:
		goto S
	}
n:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b+20))))
	if aX&1 != 0 {
		s = c
		goto i
	}
	f = -1
	goto c
L:
	a7 = *(*int64)(unsafe.Add(a, uint32(b+24)))
	a8 = *(*int64)(unsafe.Add(a, uint32(E)+16))
	ac = base.B2i32(a7 != a8)
	goto M
N:
	ae = c + 1
	goto m
i:
	ad = h + 1
	if ad < p {
		F = ad
		c = s
		goto I
	}
	I = s
	goto h
d:
	s = c + 1
	goto i
R:
	switch r {
	case 0:
		goto T
	case 1:
		goto U
	default:
		goto d
	}
S:
	if r == 1 {
		goto d
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b+20))))
	if aU&1 != 0 {
		s = c
		goto i
	}
	f = -1
	goto c
T:
	aW = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if aW != 2 {
		goto n
	}
	goto d
U:
	aV = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if aV != 2 {
		goto d
	}
	goto n
O:
	Fn14968(m, d)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(a2)
	goto b
}
func Fn15336(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, F, c, t, u, G, H, I, J, K, r, v, L, s, N, O int32
	var n, o, P, p, Q, R, S, w, T, U, e, V, x, y, d, W int32
	var X, Y, z, l, Z, q, aa, ab, ac, ad, ae, af, ag, ah, A, B int32
	var f, g, h, i, j, k, ai, aj, C, ak, al, am, an, D, E, ao int32
	var ap int32
	b = 0
	F = m.G0
	c = F - 32
	m.G0 = c
	t = c + 28
	u = c + 8
	if t != 0 {
		goto d
	}
e:
	if u != 0 {
		goto f
	}
g:
	r = c + 16
	v = c + 12
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if s == 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = N
	if v == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(v))) = O
c:
	n = 104
	o = 184
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	p = Fn14209(m, c+28, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if p == 0 {
		f = b
		g = n
		h = o
		i = b
		j = b
		k = b
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if R == 258 {
		f = b
		g = n
		h = o
		i = b
		j = b
		k = b
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if S != 16 {
		f = b
		g = n
		h = o
		i = b
		j = b
		k = b
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = T
	U = *(*int32)(unsafe.Add(a, uint32(w)))
	e = Fn15330(m, 0, c+24, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if e == 0 {
		goto i
	}
	x = 109
	y = 156
	d = Fn14408(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if d == 0 {
		f = e
		g = x
		h = y
		i = d
		j = b
		k = b
		goto b
	}
	X = Fn14102(m, p, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		f = e
		g = x
		h = y
		i = d
		j = b
		k = b
		goto b
	}
	z = 524291
	l = Fn14407(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if l == 0 {
		goto j
	}
	q = Fn14380(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if q == 0 {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ad | 4
	ae = Fn14397(m, l, ac, d, ab, q)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto l
	}
	ag = Fn15325(m, e, l, d)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto m
	}
	A = 786691
	B = 177
n:
	f = e
	g = A
	h = B
	i = d
	j = l
	k = q
b:
	Fn15026(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn15027(m, 8987243, h, 9162062)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	C = 0
	Fn15028(m, 10, g, C, C)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn14406(m, i)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn14406(m, j)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn15322(m, f)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	D = k
	E = b
o:
	Fn14383(m, D)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn14154(m, p)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.G0 = c + 32
	return E
d:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(t))) = H
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = J
	goto e
f:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(u))) = K
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(r))) = -1
	goto c
a:
	return 0
i:
	f = 0
	g = n
	h = o
	i = b
	j = b
	k = b
	goto b
j:
	f = e
	g = z
	h = 161
	i = d
	j = 0
	k = b
	goto b
k:
	f = e
	g = z
	h = 165
	i = d
	j = l
	k = b
	goto b
l:
	A = 109
	B = 173
	goto n
m:
	D = q
	E = e
	goto o
}
func Fn15551(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, b, k, s, t, l, u, c, v, w, d, x, y, f, z, n int32
	var g, A, B, C, D, E, o, h, F, p, q, i, G, H, I, J int32
	var j, K, L, N, O, P, Q, R, S, T, U, V, e int32
	_, _ = G, S
	r = m.G0
	b = r - 32
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k&2048 != 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if v != 256 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if w == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if d != 0 {
		goto f
	}
c:
	Fn15026(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15027(m, 8979676, 511, 8718550)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 6, 134, f, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = f
b:
	m.G0 = b + 32
	return e
e:
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15027(m, 8979676, 503, 8718550)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 6, 188, l, l)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		e = 0
		goto b
	}
a:
	return 0
f:
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if n != 0 {
		goto g
	}
	g = 9357320
h:
	A = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if A == 0 {
		goto i
	}
	o = 0
	if k&512 == o {
		goto j
	}
	q = c
	i = o
k:
	G = Fn15030(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)+24))
	J = *(*int32)(unsafe.Add(a, uint32(d)+96))
	j = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, I, l1, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if j != 0 {
		goto d
	}
	L = Fn15032(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto d
	}
	Fn15026(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn15027(m, 8979676, 533, 8718550)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	Fn15028(m, 6, 234, 8561415, b+16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
d:
	S = Fn15033(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if i == 0 {
		goto l
	}
	Fn15712(m, i)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	e = j
	goto b
g:
	g = n
	goto h
i:
	Fn15026(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15027(m, 8979676, 518, 8718550)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	Fn15028(m, 6, 237, 8561415, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = 0
	goto b
j:
	h = Fn15716(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if h != 0 {
		goto m
	}
	p = c
n:
	q = p
	i = h
	goto k
m:
	p = h
	goto n
l:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = U | 2048
	e = j
	goto b
}
func Fn15596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, D, E, F, p, q, G, H, r, I, J, s, t, u, K, g int32
	var v, h, L, w, i, N, d, c, O, P, Q, j, x, y, e, R int32
	var f, k, S, l, T, z, A, U, B, V, C, n, b int32
	o = Fn15591(m, l0, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if o <= 0 {
		b = o
		goto a
	}
	if l0 == 1 {
		goto f
	}
	r = Fn15591(m, l0, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if r <= 0 {
		b = r
		goto a
	}
	if l0 != 8 {
		d = l3
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if J != 1 {
		d = l3
		goto c
	}
g:
	s = -2
	t = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if t == 0 {
		b = s
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	K = *(*int32)(unsafe.Add(a, uint32(l3)))
	if u != K {
		goto h
	}
	w = l3
	i = t
i:
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = i
	N = Fn28022(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = N
	d = w
c:
	c = Fn15590(m, l0, l1, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if c <= 0 {
		b = c
		goto a
	}
	switch l0 - 2 {
	case 0:
		goto j
	default:
		b = c
	case 5:
		goto k
	}
a:
	return b
b:
	return 0
f:
	E = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if E != 0 {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if F == -2 {
		goto m
	}
	p = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = p
	q = Fn15591(m, 1, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if q <= 0 {
		b = q
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if H == 2 {
		goto g
	}
	d = l3
	goto c
l:
	return 0
m:
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = 50
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = l2 + 40
	p = 1
	goto n
h:
	g = l3
o:
	v = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if v == 0 {
		b = s
		goto a
	}
	h = g + 8
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if u != L {
		g = h
		goto o
	}
	w = h
	i = v
	goto i
p:
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = -2
	b = c
	goto a
d:
	j = -1
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = j
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if x == 0 {
		n = j
		goto e
	}
	y = x
	e = d
q:
	R = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	f = R
	k = y
r:
	S = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	l = Fn15868(m, S)
	a = m.M
	T = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	z = Fn15868(m, T)
	a = m.M
	if l != z {
		B = z
		goto s
	}
	A = 1
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if U != 0 {
		f = f + A
		k = k + A
		goto r
	}
	B = l
s:
	if l-B == 0 {
		goto t
	}
	C = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if C != 0 {
		y = C
		e = e + 8
		goto q
	}
	n = j
e:
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = 0
	return n
j:
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if Q != 1 {
		b = c
		goto a
	}
	goto d
k:
	P = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	switch P - 1 {
	case 0:
		goto p
	case 1:
		goto d
	default:
		b = c
		goto a
	}
t:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = V
	n = 1
	goto e
}
func Fn15607(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aD, n, T, aE, v, aF, w, aG, aH, h, aI, U, b, x, V, y int32
	var W, z, X, A, Y, B, Z, aa, C, ab, D, ac, c, d, f, i int32
	var aJ, E, o, p, F, ad, G, ae, af, H, q, r, I, ag, ah, ai int32
	var J, s, K, aj, L, ak, al, N, e, g, aK, am, aL, j, aM, an int32
	var ao, t, aN, aO, aP, O, aQ, u, k, P, ap, aq, ar, aR, as, at int32
	var au, av, aw, Q, ax, ay, az, aA, aS, aB, R, aC, S, aT, l int32
	_ = aG
	aD = m.G0
	n = aD - 16
	m.G0 = n
	T = Fn15591(m, l0, l1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto e
	}
	if T <= 0 {
		l = T
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if l0 == 1 {
		goto k
	}
	if l0 != 8 {
		goto c
	}
	if v != 1 {
		goto c
	}
l:
	w = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(w) <= 4294967292 {
		goto m
	}
	h = l2 + 40
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[152]))))
	U = 3
	b = *(*int32)(unsafe.Add(a, uint32(aI<<(uint(U)%32))+uint32(_consts[153])))
	x = 49
	if (h^b)&U != 0 {
		goto n
	}
	if b&3 == 0 {
		goto o
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(V)
	if V == 0 {
		goto p
	}
	y = l2 + 41
	W = 48
	z = b + 1
	if z&3 == 0 {
		goto q
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(X)
	if X == 0 {
		e = W
		g = y
		goto a
	}
	A = l2 + 42
	Y = 47
	B = b + 2
	if B&3 == 0 {
		goto r
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(Z)
	if Z == 0 {
		e = Y
		g = A
		goto a
	}
	aa = 3
	C = l2 + 43
	ab = 46
	D = b + aa
	if D&aa == 0 {
		goto s
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(ac)
	if ac == 0 {
		e = ab
		g = C
		goto a
	}
	c = 45
	d = l2 + 44
	f = b + 4
	i = 1
d:
	if i == 0 {
		N = d
		goto f
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aJ == 0 {
		goto t
	}
	if uint32(c) < 4 {
		q = c
		r = d
		I = f
		goto g
	}
	E = c
	o = d
	p = f
u:
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	ad = -2139062144
	if (16843008-F|F)&ad != ad {
		ag = E
		ah = o
		ai = p
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = F
	G = 4
	ae = o + G
	af = p + G
	H = E - G
	if 3 < uint32(H) {
		E = H
		o = ae
		p = af
		goto u
	}
	q = H
	r = ae
	I = af
g:
	if q == 0 {
		N = r
		goto f
	}
	ag = q
	ah = r
	ai = I
v:
	J = ag
	s = ah
	K = ai
w:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(aj)
	if aj == 0 {
		goto x
	}
	L = 1
	ak = s + L
	al = J - L
	if al != 0 {
		J = al
		s = ak
		K = K + L
		goto w
	}
	N = ak
f:
	e = 0
	g = N
a:
	if e != 0 {
		goto y
	}
z:
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(l2)+89)) = uint8(aK)
A:
	am = l2 + 40
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = am
	aL = Fn28022(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = aL
c:
	j = Fn15590(m, l0, l1, l2)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto e
	}
	if j <= 0 {
		l = j
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if base.B2i32(l0 == 7)&base.B2i32(an == 2) == 0 {
		goto B
	}
C:
	ao = 0
	t = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aN = Fn28015(m, t, 8445663)
	a = m.M
	if aN == ao {
		O = ao
		goto h
	}
	aO = Fn28015(m, t, 8421346)
	a = m.M
	if aO == 0 {
		O = 1
		goto h
	}
	aP = Fn28015(m, t, 8632298)
	a = m.M
	if aP != 0 {
		goto D
	}
	O = 2
h:
	aQ = *(*int32)(unsafe.Add(a, uint32(O<<3)+uint32(_consts[154])))
	S = aQ
E:
	if l0 == 2 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = S
G:
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = 0
	l = j
b:
	m.G0 = n + 16
	return l
e:
	return 0
k:
	if v == 1 {
		goto H
	}
	if v == 2 {
		goto l
	}
	goto c
H:
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = 50
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = aF
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = l2 + 40
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(n))) = w
	aG = Fn14337(m, l2+40, 50, 8963206, n)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto e
	}
	goto A
n:
	q = x
	r = h
	I = b
	goto g
o:
	c = x
	d = h
	f = b
	i = 1
	goto d
p:
	e = x
	g = h
	goto a
q:
	c = W
	d = y
	f = z
	i = 1
	goto d
r:
	c = Y
	d = A
	f = B
	i = 1
	goto d
s:
	c = ab
	d = C
	f = D
	i = 1
	goto d
t:
	e = c
	g = d
	goto a
x:
	e = J
	g = s
	goto a
y:
	base.MemoryFill(m, g, int32(0), e)
	goto z
B:
	if l0 != 2 {
		l = j
		goto b
	}
	if an != 1 {
		l = j
		goto b
	}
	goto C
D:
	u = t
i:
	k = u + 1
	P = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	ap = P & 255
	if ap == 32 {
		u = k
		goto i
	}
	if 4294967290 < uint32(P-14) {
		u = k
		goto i
	}
	aq = 1
	switch ap - 43 {
	case 0:
		ar = aq
		goto j
	default:
	case 2:
		goto I
	}
	as = k - 1
	at = P
	au = aq
J:
	av = 0
	aw = at - 48
	if uint32(aw) <= 9 {
		goto K
	}
	R = av
L:
	if au != 0 {
		goto M
	}
	aC = R
N:
	S = aC
	goto E
j:
	aR = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	as = k
	at = aR
	au = ar
	goto J
I:
	ar = 0
	goto j
K:
	Q = as + 1
	ax = aw
	ay = av
O:
	az = 10
	aA = ay*az - ax
	aS = int32(*(*int8)(unsafe.Add(a, uint32(Q))))
	aB = aS - 48
	if uint32(aB) < uint32(az) {
		Q = Q + 1
		ax = aB
		ay = aA
		goto O
	}
	R = aA
	goto L
M:
	aC = 0 - R
	goto N
F:
	aT = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	*(*int32)(unsafe.Add(a, uint32(aT))) = S
	goto G
}
func Fn15670(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, r, g, h, i, j, k, c, e, l, s, t, b, u, n, v int32
	var w, x, o, y, z, A, p, B, C, D, q, E, F, G, H, f int32
	d = Fn15488(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if l2 == 0 {
		c = l1
		goto b
	}
	if d == 1172 {
		goto d
	}
	if d == 408 {
		goto d
	}
	c = l1
b:
	e = 0
	if l0 == e {
		f = e
		goto e
	}
	l = 0
	s = Fn15656(m, l0, c, l, -1, l)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	if s == 0 {
		f = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b <= 407 {
		goto h
	}
	if b == 408 {
		goto i
	}
	if b == 1172 {
		goto a
	}
	if b != 912 {
		goto f
	}
j:
	if l2 != 0 {
		goto k
	}
	n = 0
l:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	w = n | v&254
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(w)
a:
	f = base.B2i32(l2 != 0)
e:
	return f
c:
	return 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if g == 0 {
		c = l1
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if d == 408 {
		goto m
	}
n:
	if h != 1172 {
		goto o
	}
	j = l1
p:
	if d == 1172 {
		goto q
	}
	k = l1
r:
	c = k
	goto b
m:
	i = 1172
	if h == i {
		c = i
		goto b
	}
	goto n
o:
	j = 408
	goto p
q:
	k = j
	goto r
f:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	H = G & 254
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(H)
	goto a
s:
	if l2 != 0 {
		goto t
	}
	q = 0
u:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	F = q | E&254
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(F)
	goto a
g:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	C = p | B&254
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(C)
	goto a
v:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+92))
	p = base.B2i32(A != 23383808)
	goto g
i:
	if l2 != 0 {
		goto w
	}
	o = 0
x:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	z = o | y&254
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(z)
	goto a
h:
	if b == 6 {
		goto j
	}
	if b == 28 {
		goto s
	}
	if b != 116 {
		goto f
	}
	if l2 != 0 {
		goto v
	}
	p = 0
	goto g
k:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	n = base.B2i32(u != 23547576)
	goto l
w:
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = base.B2i32(x != 23372168)
	goto x
t:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+100))
	q = base.B2i32(D != 25510280)
	goto u
}
func Fn16158(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, o, d, p, q, r, c, s, t, u, v, w, i, x, y, z int32
	var A, B, C, j, h, D, k, E, l, F, G, n, H, I, J, K int32
	var L, N, O, P, Q, f, g, R, e int32
	b = 0
	o = m.G0
	d = o - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b
	if l0 == b {
		e = b
		goto b
	}
	if l2 == 0 {
		e = b
		goto b
	}
	p = Fn16111(m, 25701684, 10237)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		e = b
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[155]))
	if r == 0 {
		e = b
		goto b
	}
	c = Fn15905(m, 12, 8985446, 158)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 0 {
		e = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	t = *(*int32)(unsafe.Add(a, _consts[156]))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if base.B2i32(u == 1) == 0 {
		goto d
	}
	z = Fn16154(m, l0, d+12, d+8, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, _consts[157]))
	if j == 0 {
		goto f
	}
	k = j
g:
	E = *(*int32)(unsafe.Add(a, _consts[158]))
	if E != 0 {
		goto h
	}
	l = Fn16159(m, 10240)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[158])) = l
	if l == 0 {
		f = b
		g = c
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[157]))
	n = G
i:
	H = Fn16524(m, n, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, _consts[158]))
	K = Fn16524(m, J, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, _consts[157]))
	Fn16531(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, _consts[158]))
	Fn16531(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = 1
	g = 0
c:
	Fn15908(m, g, 8985446, 204)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	e = f
b:
	m.G0 = d + 16
	return e
a:
	return 0
d:
	Fn15026(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15027(m, 8985446, 165, 8893270)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 8, 786704, i, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15908(m, c, 8985446, 166)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = b
	goto b
e:
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = base.B2i32(B == l1) & base.B2i32(C == l2)
	g = c
	goto c
f:
	h = Fn16159(m, 10239)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[157])) = h
	if h == 0 {
		f = b
		g = c
		goto c
	}
	k = h
	goto g
h:
	n = k
	goto i
j:
	f = b
	g = c
	goto c
k:
	f = b
	g = 0
	goto c
}
func Fn16344(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var k, y, z, A, l, B, C, D, E, b, n, o, F, G, H, I int32
	var J, i, p, q, K, c, L, N, O, P, r, j, d, Q, s, e int32
	var R, S, T, U, t, f, g, V, W, u, X, h, Y, v, Z, aa int32
	var w, ab int32
	var x int64
	k = 0
	y = m.G0
	m.G0 = y - 32
	z = m.G0
	if z < k {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(A)+56))
	if l == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = m.T0[l].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto d
	}
	w = 0
g:
	ab = m.G0
	m.G0 = ab + 32
	return w
f:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	E = m.G0
	b = E - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(b))) = 8443833
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = x
	n = 215
	o = 562
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+80))
	I = m.T0[H].(func(*base.Module, int32, int32) int32)(m, F, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		f = n
		g = o
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if i == 0 {
		f = n
		g = o
		goto b
	}
	if l2 == 0 {
		goto h
	}
	p = 214
	q = 569
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(l2) < uint32(i) {
		goto i
	}
	c = i
j:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+40))
	O = m.T0[N].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, K, l1, c, l3, 0, l4, l5)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		f = p
		g = q
		goto b
	}
	r = l2 - c
	if r == 0 {
		goto k
	}
	j = l1 + c
	d = r
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(d) < uint32(s) {
		goto m
	}
	e = s
n:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+40))
	T = m.T0[S].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, Q, j, e, l3, 0, l4, l5)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		f = p
		g = q
		goto b
	}
	t = d - e
	if t != 0 {
		j = j + e
		d = t
		goto l
	}
	h = 1
c:
	m.G0 = b + 48
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(Y)+60))
	if v != 0 {
		goto o
	}
e:
	w = h
	goto g
a:
	return 0
b:
	Fn15026(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn15027(m, 8987268, g, 8930704)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	u = 0
	Fn15028(m, 6, f, u, u)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	h = k
	goto c
h:
	h = 1
	goto c
i:
	c = l2
	goto j
k:
	h = 1
	goto c
m:
	e = d
	goto n
o:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[v].(func(*base.Module, int32))(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn17964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var f, e, c, k, d, t, u, v, w, x, b, g, h, y, l, i int32
	var n, z, A, B, C, D, E, F, G, H, I, J, K, o, L, p int32
	var q, r, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var j, ab, ac, s int32
	f = 0
	e = m.G0
	c = e + -64
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(k)+148))
	if l3 == f {
		goto c
	}
	p = 1
	q = l2 << (uint(p) % 32)
	r = l3 - p
	N = Fn17964(m, l0, l1, q, r, l4, l5, e+-32, 32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		j = f
		goto b
	}
	P = Fn17964(m, l0, l1, q|1, r, l4, l5, c, 32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		j = f
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.T0[R].(func(*base.Module, int32, int32))(m, l5, 2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.T0[T].(func(*base.Module, int32, int32))(m, l5, l3)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.T0[V].(func(*base.Module, int32, int32))(m, l5, l2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)+152))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+24))
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l4, l5, e+-32, c, l6, l7)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	j = Z
b:
	Fn15911(m, e+-32, 32)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn15911(m, c, 32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	s = j
d:
	m.G0 = c - -64
	return s
c:
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.T0[t].(func(*base.Module, int32, int32))(m, l5, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.T0[v].(func(*base.Module, int32, int32))(m, l5, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = m.G0
	b = x - 2176
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+148))
	y = *(*int32)(unsafe.Add(a, uint32(g)+144))
	l = *(*int32)(unsafe.Add(a, uint32(y)+12))
	i = (l<<1 + 3) * l
	n = *(*int32)(unsafe.Add(a, uint32(g)+152))
	z = *(*int32)(unsafe.Add(a, uint32(n)+32))
	A = m.T0[z].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, l4, l5, b+32, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto e
	}
	o = 0
f:
	Fn15911(m, b+32, i)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		m.G0 = b + 2176
		s = base.B2i32(o != 0)
		goto d
	}
a:
	return 0
e:
	C = *(*int32)(unsafe.Add(a, uint32(h)+40))
	m.T0[C].(func(*base.Module, int32, int32))(m, b, l5)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.T0[E].(func(*base.Module, int32, int32))(m, b, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)+16))
	m.T0[G].(func(*base.Module, int32, int32))(m, b, l5)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)+28))
	J = m.T0[I].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l4, b, b+32, i, l6, l7)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	o = J
	goto f
}
func Fn17989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var q, B, r, g, C, D, h, i, a, j, k, d, n, o, e, b int32
	var s, t, u, l, E, v, w, F, f, x, p, y, G, z, H, A int32
	var I int32
	q = 0
	B = m.G0
	r = 192
	g = B - r
	m.G0 = g
	C = Fn18000(m, g, r, l1, l2, l3)
	c = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto b
	}
	h = g
	i = q
c:
	a = 1
	j = l0 + i
	k = 2
	d = int32(*(*uint8)(unsafe.Add(c, uint32(h))))
	n = 6
	o = 7
	e = int32(*(*uint8)(unsafe.Add(c, uint32(h+a))))
	b = 31
	s = 30
	t = 28
	u = int32(uint32(d)>>(uint(n)%32))&a + int32(uint32(d)>>(uint(o)%32)) + e&a + e<<29>>(uint(b)%32) + e<<(uint(s)%32)>>(uint(b)%32) + e<<(uint(t)%32)>>(uint(b)%32)
	l = 3329
	E = u>>(uint(b)%32)&l + u
	*(*uint16)(unsafe.Add(c, uint32(j+k))) = uint16(E)
	v = 26
	w = d&a + d<<27>>(uint(b)%32) + d<<(uint(t)%32)>>(uint(b)%32) + d<<(uint(v)%32)>>(uint(b)%32) + int32(uint32(d)>>(uint(a)%32))&a + int32(uint32(d)>>(uint(k)%32))&a
	F = w>>(uint(b)%32)&l + w
	*(*uint16)(unsafe.Add(c, uint32(j))) = uint16(F)
	f = int32(*(*uint8)(unsafe.Add(c, uint32(h+k))))
	x = 3
	p = 4
	y = int32(uint32(f)>>(uint(x)%32))&a - int32(uint32(f)>>(uint(o)%32)) + int32(uint32(f)>>(uint(k)%32))&a + int32(uint32(f)>>(uint(p)%32))&a + f<<25>>(uint(b)%32) + f<<(uint(v)%32)>>(uint(b)%32)
	G = y>>(uint(b)%32)&l + y
	*(*uint16)(unsafe.Add(c, uint32(j+n))) = uint16(G)
	z = int32(uint32(e)>>5)&a - int32(uint32(e)>>(uint(o)%32)) + int32(uint32(e)>>(uint(p)%32))&a + int32(uint32(e)>>(uint(n)%32))&a - f&a + f<<(uint(s)%32)>>(uint(b)%32)
	H = z>>(uint(b)%32)&l + z
	*(*uint16)(unsafe.Add(c, uint32(j+p))) = uint16(H)
	if uint32(i) < 504 {
		h = h + x
		i = i + 8
		goto c
	}
	A = a
d:
	Fn15911(m, g, 192)
	c = m.M
	I = m.ExcPending
	if I == 0 {
		m.G0 = g + 192
		return A
	}
a:
	return 0
b:
	A = q
	goto d
}
func Fn18714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var b, n, e, g, o, d, p, h, q, r, s, t, u, i, k, f int32
	var v, w, x, y, z, A, B, C, D, E, F, G, H, I, l, J int32
	var K, c, L, N, O, j int32
	b = 0
	n = m.G0
	e = n - 80
	m.G0 = e
	if 1073741824 < uint32(l2) {
		j = b
		goto c
	}
	if 1073741824 < uint32(l4) {
		j = b
		goto c
	}
	if uint32(l7-1073741825) < 3221225472 {
		j = b
		goto c
	}
	g = Fn15178(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if g <= 0 {
		j = b
		goto c
	}
	d = Fn15082(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = Fn15082(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	if h == 0 {
		goto f
	}
	r = Fn15088(m, h, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = 16777216
	t = Fn15097(m, d, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto h
	}
	i = 2
	k = l6
	f = l7
i:
	if l5 == 0 {
		goto j
	}
	z = Fn15090(m, d, l1, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto k
	}
	B = Fn15090(m, d, e+76, 4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto d
	}
	c = b
b:
	Fn15083(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn15083(m, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn15911(m, e, 64)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	j = c
c:
	m.G0 = e + 80
	return j
a:
	return 0
e:
	c = b
	goto b
f:
	c = b
	goto b
g:
	c = b
	goto b
h:
	c = b
	goto b
l:
	c = b
	goto b
d:
	D = Fn15090(m, d, l3, l4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto m
	}
	if uint32(g) <= uint32(f) {
		goto n
	}
	H = Fn15092(m, d, e, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		c = b
		goto b
	}
	if f != 0 {
		goto o
	}
p:
	c = 1
	goto b
j:
	v = Fn15090(m, d, e+76, 4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto q
	}
	x = Fn15090(m, d, l1, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto d
	}
	c = b
	goto b
q:
	c = b
	goto b
k:
	c = b
	goto b
m:
	c = b
	goto b
r:
	l = 8
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = int32(uint32((i^base.I32_rotr(i, int32(16)))&-16711936)>>(uint(l)%32)) ^ base.I32_rotr(i, l)
	J = Fn15097(m, d, h)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		i = i + 1
		k = k + g
		f = f - g
		goto i
	}
	goto l
n:
	F = Fn15092(m, d, k, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		c = b
		goto b
	}
	if f != g {
		goto r
	}
	c = 1
	goto b
o:
	base.MemoryCopy(m, k, e, f)
	goto p
}
func Fn18755(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, z, b, r, s, f, g, h, k, l, i, A, B, C, t, D int32
	var E, F, n, c, e, o, u, v, p, G, H, w, I, J, K, L int32
	var N, O, P, x, Q, y, R, q, d int32
	j = 0
	z = m.G0
	b = z - 16
	m.G0 = b
	if l0 == j {
		goto d
	}
	r = 1
	if l1 == 0 {
		d = r
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s == 0 {
		d = r
		goto a
	}
	f = l1
	g = 0
	h = s
	k = j
	l = j
	i = j
h:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch A - 105 {
	case 0:
		goto i
	default:
		n = g
		c = k
		e = l
		o = i
	case 6:
		goto j
	}
c:
	u = f + 20
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v != 0 {
		f = u
		g = n
		h = v
		k = c
		l = e
		i = o
		goto h
	}
	if c != 0 {
		goto k
	}
l:
	if e == 0 {
		d = 1
		goto a
	}
	x = 0
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if Q != 4 {
		d = x
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if y == 0 {
		goto m
	}
	R = Fn15931(m, y, 9078549)
	a = m.M
	q = base.B2i32(R == 0)
n:
	if q == 0 {
		d = x
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = q
	d = 1
a:
	m.G0 = b + 16
	return d
d:
	d = 0
	goto a
e:
	n = g
	c = k
	e = l
	o = i
	goto c
f:
	Fn15026(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	Fn15027(m, 8966899, t, 8611799)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	Fn15028(m, 57, 252, 8909657, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto d
j:
	C = Fn28015(m, 8660792, h+1)
	a = m.M
	if C != 0 {
		goto e
	}
	if i == 0 {
		n = g
		c = k
		e = f
		o = f
		goto c
	}
	t = 55
	goto f
i:
	B = Fn28015(m, 8820098, h+1)
	a = m.M
	if B != 0 {
		goto e
	}
	if g == 0 {
		n = f
		c = f
		e = l
		o = i
		goto c
	}
	t = 44
	goto f
b:
	return 0
k:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if G == p {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if H == 0 {
		goto g
	}
	w = 0
	I = Fn15993(m, c, b+12, w, b+8)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if I == 0 {
		d = w
		goto a
	}
g:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn15910(m, K, L, 8981671, 306)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = O
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = P
	goto l
m:
	q = 0
	goto n
}
func Fn18769(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, z, b, r, s, f, g, h, k, l, i, A, B, C, t, D int32
	var E, F, n, c, e, o, u, v, p, G, H, w, I, J, K, L int32
	var N, O, P, x, Q, y, R, q, d int32
	j = 0
	z = m.G0
	b = z - 16
	m.G0 = b
	if l0 == j {
		goto d
	}
	r = 1
	if l1 == 0 {
		d = r
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s == 0 {
		d = r
		goto a
	}
	f = l1
	g = 0
	h = s
	k = j
	l = j
	i = j
h:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch A - 105 {
	case 0:
		goto i
	default:
		n = g
		c = k
		e = l
		o = i
	case 6:
		goto j
	}
c:
	u = f + 20
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v != 0 {
		f = u
		g = n
		h = v
		k = c
		l = e
		i = o
		goto h
	}
	if c != 0 {
		goto k
	}
l:
	if e == 0 {
		d = 1
		goto a
	}
	x = 0
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if Q != 4 {
		d = x
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if y == 0 {
		goto m
	}
	R = Fn15931(m, y, 9078549)
	a = m.M
	q = base.B2i32(R == 0)
n:
	if q == 0 {
		d = x
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = q
	d = 1
a:
	m.G0 = b + 16
	return d
d:
	d = 0
	goto a
e:
	n = g
	c = k
	e = l
	o = i
	goto c
f:
	Fn15026(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	Fn15027(m, 8966812, t, 8611769)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	Fn15028(m, 57, 252, 8909657, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto d
j:
	C = Fn28015(m, 8660792, h+1)
	a = m.M
	if C != 0 {
		goto e
	}
	if i == 0 {
		n = g
		c = k
		e = f
		o = f
		goto c
	}
	t = 55
	goto f
i:
	B = Fn28015(m, 8820098, h+1)
	a = m.M
	if B != 0 {
		goto e
	}
	if g == 0 {
		n = f
		c = f
		e = l
		o = i
		goto c
	}
	t = 44
	goto f
b:
	return 0
k:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if G == p {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if H == 0 {
		goto g
	}
	w = 0
	I = Fn15993(m, c, b+12, w, b+8)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if I == 0 {
		d = w
		goto a
	}
g:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn15910(m, K, L, 8981544, 262)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = O
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = P
	goto l
m:
	q = 0
	goto n
}
func Fn19028(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, p, b, f, q, k, r, l, s, t, u, v, w, n, x, y int32
	var o, z, A, B, e, g, C, D, h, E, F, G, i, H, I, J int32
	var j, K, L, N, O, P, c int32
	d = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	if l1&3 == d {
		c = d
		goto b
	}
	if l0 == 0 {
		c = d
		goto b
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if q != 0 {
		c = d
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = *(*int32)(unsafe.Add(a, uint32(l)+12))
	t = *(*int32)(unsafe.Add(a, uint32(k)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l)+8))
	v = Fn19029(m, l2, b+24)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		c = d
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if n != 0 {
		goto f
	}
g:
	if l1&1 == 0 {
		e = d
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if o == 0 {
		e = d
		goto c
	}
	z = Fn16010(m, o, b+16, b+8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 1 {
		c = d
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = B
c:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g|e == 0 {
		goto h
	}
	if g == 0 {
		goto d
	}
	if g == t+u {
		goto d
	}
	Fn15026(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn15027(m, 8977280, 453, 8995883)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 57, 105, i, i)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = i
b:
	m.G0 = b + 32
	return c
a:
	return 0
f:
	x = Fn16010(m, n, b+20, b+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 1 {
		c = d
		goto b
	}
	goto g
h:
	Fn15026(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15027(m, 8977280, 443, 8995883)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 57, 128, h, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = h
	goto b
d:
	if e == 0 {
		goto e
	}
	if e == r+s {
		goto e
	}
	Fn15026(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn15027(m, 8977280, 457, 8995883)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 57, 105, j, j)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = j
	goto b
e:
	L = *(*int32)(unsafe.Add(a, uint32(b)+20))
	N = *(*int32)(unsafe.Add(a, uint32(b)+16))
	O = Fn19018(m, l0, L, g, N, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = O
	goto b
}
func Fn19047(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, R, o, d, p, S, q, r, e, s, T, U, V, W, X, t int32
	var Y, u, f, v, Z, w, x, g, aa, ab, y, h, z, ac, A, B int32
	var i, ad, ae, C, j, D, af, E, F, k, G, ag, ah, H, ai, aj int32
	var I, ak, J, l, K, al, L, N, n, O, am, an, P, ao, ap, Q int32
	var aq, ar, as, at, au, b int32
	c = 1
	if l1 == 0 {
		b = c
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	if R == 0 {
		b = c
		goto b
	}
	if l1 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if o == 0 {
		goto e
	}
	d = l1
	p = o
m:
	S = Fn28015(m, 8507953, p)
	a = m.M
	if S == 0 {
		goto n
	}
	q = d + 20
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r != 0 {
		d = q
		p = r
		goto m
	}
e:
	e = 0
o:
	if e == 0 {
		goto f
	}
	s = l0 + 12
	T = Fn15979(m, e, s)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto p
	}
	V = *(*int32)(unsafe.Add(a, uint32(s)))
	if 511 < uint32(V) {
		goto f
	}
	Fn15026(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn15027(m, 8977511, 576, 8530994)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	t = 0
	Fn15028(m, 57, 171, t, t)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return 0
b:
	return b
f:
	if l1 == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if u == 0 {
		goto g
	}
	f = l1
	v = u
q:
	Z = Fn28015(m, 8546712, v)
	a = m.M
	if Z == 0 {
		goto r
	}
	w = f + 20
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x != 0 {
		f = w
		v = x
		goto q
	}
g:
	g = 0
s:
	if g == 0 {
		goto h
	}
	aa = Fn15979(m, g, l0+20)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto h
	}
	return 0
n:
	e = d
	goto o
a:
	return 0
p:
	return 0
h:
	if l1 == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if y == 0 {
		goto i
	}
	h = l1
	z = y
t:
	ac = Fn28015(m, 8876762, z)
	a = m.M
	if ac == 0 {
		goto u
	}
	A = h + 20
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B != 0 {
		h = A
		z = B
		goto t
	}
i:
	i = 0
v:
	if i == 0 {
		goto j
	}
	ad = Fn15988(m, i, l0+16)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto j
	}
	return 0
r:
	g = f
	goto s
j:
	if l1 == 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if C == 0 {
		goto k
	}
	j = l1
	D = C
w:
	af = Fn28015(m, 9005933, D)
	a = m.M
	if af == 0 {
		goto x
	}
	E = j + 20
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F != 0 {
		j = E
		D = F
		goto w
	}
k:
	k = 0
y:
	if k == 0 {
		goto c
	}
	G = l0 + 56
	ag = Fn15979(m, k, G)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto z
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H == 0 {
		goto c
	}
	if H&-7 == 1 {
		goto c
	}
	Fn15026(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn15027(m, 8977511, 591, 8530994)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	I = 0
	Fn15028(m, 57, 115, I, I)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	return 0
u:
	i = h
	goto v
c:
	if l1 == 0 {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	if J == 0 {
		goto l
	}
	l = l1
	K = J
A:
	al = Fn28015(m, 8994852, K)
	a = m.M
	if al == 0 {
		goto B
	}
	L = l + 20
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N != 0 {
		l = L
		K = N
		goto A
	}
l:
	n = 0
C:
	if n == 0 {
		goto d
	}
	O = l0 + 60
	am = Fn15979(m, n, O)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto D
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P == 0 {
		goto d
	}
	if P&-7 == 1 {
		goto d
	}
	Fn15026(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn15027(m, 8977511, 600, 8530994)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Q = 0
	Fn15028(m, 57, 115, Q, Q)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	return 0
x:
	k = j
	goto y
z:
	return 0
d:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ar != 4096 {
		b = c
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	at = Fn16426(m, l0+24, l0+44, l1, as)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	b = base.B2i32(at != 0)
	goto b
B:
	n = l
	goto C
D:
	return 0
}
func Fn19204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var x, c, y, j, k, z, l, n, o, p, A, B, q, C, D, E int32
	var d, F, G, H, I, J, K, L, e, N, r, f, s, O, P, Q int32
	var g, R, S, t, h, T, u, v, w, U, V, W, i, X, b int32
	x = m.G0
	c = x - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if y == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if C == 0 {
		goto e
	}
	G = Fn19206(m, l0, c+8)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(J) < uint32(I) {
		goto g
	}
	r = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == r {
		g = r
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if s == 0 {
		g = f
		goto c
	}
	O = m.T0[s].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	g = Q
c:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l2 <= 0 {
		goto i
	}
	t = l2
j:
	h = m.T0[R].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, l1, t, l3, l4, l5, c+12, 4)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if v == 0 {
		b = h
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(u)+36))
	if w == 0 {
		b = h
		goto b
	}
	m.T0[w].(func(*base.Module, int32))(m, v)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	b = h
b:
	m.G0 = c + 16
	return b
d:
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k == j {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	l = z
l:
	n = *(*int32)(unsafe.Add(a, _consts[159]))
	if n == 0 {
		goto m
	}
	p = n
n:
	A = m.T0[p].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l, l1, l2, l3, l4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	q = A
o:
	b = q
	goto b
k:
	l = 0
	goto l
m:
	o = *(*int32)(unsafe.Add(a, _consts[160]))
	if o == 0 {
		q = j
		goto o
	}
	p = o
	goto n
a:
	return 0
e:
	Fn15026(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15027(m, 8985154, 208, 8400472)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 57, 187, d, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	b = d
	goto b
f:
	b = 0
	goto b
g:
	Fn15026(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn15027(m, 8985154, 218, 8400472)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 57, 194, e, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	b = e
	goto b
h:
	Fn15026(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn15027(m, 8985154, 70, 8462733)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 57, 182, i, i)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	b = i
	goto b
i:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	t = S
	goto j
}
func Fn19316(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, A, s, u, b, g, h, i, j, l, n, o, B, C, D, E int32
	var t, F, G, H, p, q, r, d, e, f, v, w, x, y, z, I int32
	var J, K, L, N, O, P, k int32
	c = 0
	A = m.G0
	s = A - 16
	m.G0 = s
	if l0 == c {
		goto h
	}
	if l1 == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if u == 0 {
		goto c
	}
	b = l1
	g = u
	h = c
	i = c
	j = c
	l = c
	n = c
	o = c
i:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch B - 97 {
	case 0:
		goto j
	default:
		p = h
		q = i
		r = j
		d = l
		e = n
		f = o
	case 3:
		goto k
	case 13:
		goto l
	}
d:
	v = b + 20
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w != 0 {
		b = v
		g = w
		h = p
		i = q
		j = r
		l = d
		n = e
		o = f
		goto i
	}
	if d != 0 {
		goto m
	}
n:
	if e == 0 {
		goto g
	}
	K = Fn15994(m, e, l0+284)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto g
	}
	k = 0
b:
	m.G0 = s + 16
	return k
h:
	k = 0
	goto b
c:
	k = 1
	goto b
e:
	Fn15026(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn15027(m, 8967764, t, 8614406)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = g
	Fn15028(m, 57, 252, 8909657, s)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = 0
	goto b
o:
	if h == 0 {
		p = b
		q = i
		r = j
		d = l
		e = n
		f = b
		goto d
	}
	t = 87
	goto e
f:
	p = h
	q = i
	r = j
	d = l
	e = n
	f = o
	goto d
l:
	E = Fn28015(m, 8809671, g+1)
	a = m.M
	if E == 0 {
		goto o
	}
	goto f
k:
	D = Fn28015(m, 8445725, g+1)
	a = m.M
	if D != 0 {
		goto f
	}
	if i == 0 {
		p = h
		q = b
		r = j
		d = l
		e = b
		f = o
		goto d
	}
	t = 63
	goto e
j:
	C = Fn28015(m, 8894238, g+1)
	a = m.M
	if C != 0 {
		goto f
	}
	if j == 0 {
		p = h
		q = i
		r = b
		d = b
		e = n
		f = o
		goto d
	}
	t = 52
	goto e
a:
	return 0
m:
	x = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	if y != 0 {
		goto p
	}
	z = x
q:
	I = Fn15996(m, d, z, y)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		k = x
		goto b
	}
	goto n
p:
	z = l0 + 24
	goto q
g:
	if f == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	O = Fn15981(m, f, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto c
	}
	k = 0
	goto b
}
func Fn19373(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, z, j, q, r, c, g, h, i, k, l, A, B, C, s, D int32
	var E, F, n, o, d, e, t, u, G, H, v, I, J, K, w, p int32
	var x, L, N, O, P, Q, y, b int32
	f = 0
	z = m.G0
	j = z - 16
	m.G0 = j
	if l0 == f {
		b = f
		goto a
	}
	q = 1
	if l1 == 0 {
		b = q
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r == 0 {
		b = q
		goto a
	}
	c = l1
	g = 0
	h = r
	i = f
	k = f
	l = f
g:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch A - 110 {
	case 0:
		goto h
	default:
		n = g
		o = i
		d = k
		e = l
	case 5:
		goto i
	}
c:
	t = c + 20
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u != 0 {
		c = t
		g = n
		h = u
		i = o
		k = d
		l = e
		goto g
	}
	if d == 0 {
		goto d
	}
	G = Fn15979(m, d, l0+360)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G != 0 {
		goto d
	}
	b = 0
a:
	m.G0 = j + 16
	return b
e:
	Fn15026(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	Fn15027(m, 8967611, s, 8612292)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = h
	Fn15028(m, 57, 252, 8909657, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	b = 0
	goto a
j:
	if g == 0 {
		n = c
		o = i
		d = k
		e = c
		goto c
	}
	s = 441
	goto e
f:
	n = g
	o = i
	d = k
	e = l
	goto c
i:
	C = Fn28015(m, 8804352, h+1)
	a = m.M
	if C == 0 {
		goto j
	}
	goto f
h:
	B = Fn28015(m, 8809671, h+1)
	a = m.M
	if B != 0 {
		goto f
	}
	if i == 0 {
		n = g
		o = c
		d = c
		e = l
		goto c
	}
	s = 430
	goto e
b:
	return 0
d:
	v = 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if I != 32768 {
		b = v
		goto a
	}
	if e == 0 {
		b = v
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	Fn15908(m, J, 8984915, 966)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+344)) = 0
	w = 0
	p = l0 + 344
	x = l0 + 348
	L = Fn15993(m, e, p, w, x)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L == 0 {
		b = w
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if O != 0 {
		b = 1
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn15908(m, P, 8984915, 974)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = y
	b = y
	goto a
}
func Fn19677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var t, b, u, e, v, h, i, c, w, x, y, z, A, j, B, C int32
	var D, E, F, G, H, I, J, K, L, k, N, O, P, Q, l, R int32
	var n, f, o, d, S, T, U, V, p, W, g, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, q, am, r, an, ao, s int32
	_, _, _, _, _, _, _, _, _ = C, H, J, P, X, aa, af, ah, aj
	t = m.G0
	b = t - 32
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = Fn17133(m, u, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = -1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = 0
	if e == i {
		g = i
		goto d
	}
	c = Fn14499(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if c != 0 {
		goto g
	}
h:
	Fn15026(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn15027(m, 8983353, 176, 8866138)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 9, 524295, j, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = c
d:
	X = Fn14297(m, e)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn14500(m, g)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	s = 0
i:
	m.G0 = b + 32
	return s
a:
	return 0
e:
	am = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if am != 0 {
		goto j
	}
	r = 9134332
k:
	an = Fn19674(m, l0, 2, 8992414, r, q, l3, l4)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	s = an
	goto i
f:
	Fn14500(m, c)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	q = 0
	goto e
b:
	aj = Fn14297(m, e)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto f
l:
	aa = Fn15030(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = Fn14306(m, e, ac+16, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn15031(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = Fn14297(m, e)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if d != ad {
		goto f
	}
	q = c
	goto e
m:
	C = Fn15030(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = Fn14306(m, e, E, 16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn15031(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if F != 16 {
		goto b
	}
	J = Fn15030(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	k = 16
	N = Fn18115(m, b+28, k, b+20, b+24, b+k, b+12)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn15031(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if N <= 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+24))
	R = *(*int32)(unsafe.Add(a, uint32(b)+16))
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = int32(uint32(l+7) >> 3)
	if R != 0 {
		goto n
	}
	if n != 0 {
		goto o
	}
	o = 4
	d = int32(uint32(l+15)>>(uint(o)%32))*5 + f<<1 + o
c:
	if 102400 < uint32(d) {
		goto b
	}
	S = Fn14501(m, c, d+16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto l
	}
	Fn15026(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn15027(m, 8983353, 201, 8866138)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	p = 0
	Fn15028(m, 9, 524295, p, p)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = c
	goto d
g:
	x = Fn14501(m, c, 16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto m
	}
	goto h
n:
	if n == 0 {
		d = f<<1 - -64
		goto c
	}
	d = f*3 + 44
	goto c
o:
	d = f + 4
	goto c
j:
	r = 9134417
	goto k
}
func Fn20150(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, d, j, k, e, l, n, f, o, p, q, r, s, t, u, v int32
	var g, w, c, h, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, i, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch l1 - 206 {
	case 0, 35, 36, 48, 50:
		goto c
	default:
	case 12, 13, 42, 44, 64, 75, 77, 80, 87, 91, 108:
		goto d
	case 17, 27, 28, 40, 43, 45, 49, 51, 58, 65, 74, 76, 107:
		goto e
	case 34, 41, 53, 54, 59:
		goto f
	case 37:
		goto g
	case 47, 103:
		goto h
	case 60, 67:
		goto i
	case 70, 104, 105, 106, 109:
		goto j
	case 83, 88:
		goto k
	case 85:
		goto l
	case 111, 112, 113:
		goto m
	}
b:
	return
m:
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if i == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn19924(m, K, i)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
l:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	I = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn19925(m, H, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return
k:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn19922(m, E, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn20388(m, B, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn19925(m, y, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return
h:
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	c = g
n:
	h = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Fn20388(m, w, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if h != 0 {
		c = h
		goto n
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn20390(m, t, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn20386(m, q, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return
e:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if f == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn20133(m, o, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return
d:
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn19924(m, l, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn20387(m, j, d, 1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return
	}
a:
	return
}
func Fn20155(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, p, q, r, i, s, t, u, j, v, k, w, x, y, z, l int32
	var A, B, C, h, d, b, D, g, E, e, F, G, H, n, I, J int32
	var K, L, N, c, o, O int32
	var P int64
	f = 0
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < f {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if r != 0 {
		c = f
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if i != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = t + 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	if u != 0 {
		goto i
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if y&8 == 0 {
		goto j
	}
k:
	l = Fn20027(m, l0, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if l != 0 {
		e = l
		goto c
	}
l:
	B = Fn20028(m, l0, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	h = B
m:
	if h != 0 {
		e = h
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l1 == D {
		goto n
	}
o:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if g == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = d
	if d != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g
e:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+28)))
	H = G&65520 | 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+28)) = uint16(H)
	n = 0
	P = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	if P != 0 {
		c = n
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if I == 0 {
		c = n
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+52))
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, _consts[161]))
	m.T0[L].(func(*base.Module, int32, int32, int32))(m, J, K, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	o = 0
q:
	O = m.G0
	m.G0 = O + 32
	return o
f:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = c
	goto q
g:
	if i&3 != 0 {
		c = f
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if s&8 != 0 {
		c = f
		goto a
	}
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = g
	goto e
c:
	switch e&255 - 10 {
	case 0, 3:
		goto r
	default:
		c = e
		goto a
	}
i:
	j = Fn20013(m, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if j != 0 {
		e = j
		goto c
	}
	k = 0
	w = Fn20025(m, l0, l1, k, k)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		h = w
		goto m
	}
b:
	return 0
j:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if z != 3 {
		goto l
	}
	goto k
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	goto o
s:
	E = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+41)) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto e
p:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	if d == 0 {
		goto s
	}
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = 14060
	F = 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = e
	c = e
	goto a
}
func Fn20264(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, b, g, h, i, j, k, l, n, o, p, q, r, s, t, u int32
	var v, w, C, d, c, x, D, y, z, e, E, F, G, H, A, I int32
	var f, J, K int32
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	b = l1 + B
	g = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	h = g & 255
	if 0 <= g {
		d = b
		c = h
	} else {
		i = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
		j = h<<7&16256 | i&127
		if 0 <= i {
			d = b + 1
			c = j
		} else {
			k = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
			l = k&127 | j<<7
			if 0 <= k {
				d = b + 2
				c = l
			} else {
				n = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
				o = n&127 | l<<7
				if 0 <= n {
					d = b + 3
					c = o
				} else {
					p = int32(*(*int8)(unsafe.Add(a, uint32(b)+4)))
					q = p&127 | o<<7
					if 0 <= p {
						d = b + 4
						c = q
					} else {
						r = int32(*(*int8)(unsafe.Add(a, uint32(b)+5)))
						s = r&127 | q<<7
						if 0 <= r {
							d = b + 5
							c = s
						} else {
							t = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
							u = t&127 | s<<7
							if 0 <= t {
								d = b + 6
								c = u
							} else {
								v = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
								w = v&127 | u<<7
								if 0 <= v {
									d = b + 7
									c = w
								} else {
									C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
									d = b + 8
									c = C&127 | w<<7
								}
							}
						}
					}
				}
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(c)
	x = d + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = x
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if uint32(c) <= uint32(D) {
		*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(c)
		y = x - l1 + c
		if y&65532 != 0 {
			z = y
		} else {
			z = 4
		}
		*(*uint16)(unsafe.Add(a, uint32(l2)+18)) = uint16(z)
		return
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	E = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	G = *(*int32)(unsafe.Add(a, uint32(F)+40))
	H = base.I32_rem_u_s(E-e, G-4)
	A = e + H
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if I < A {
		f = e
	} else {
		f = A
	}
	*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(f)
	J = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	K = J + f - l1 + 4
	*(*uint16)(unsafe.Add(a, uint32(l2)+18)) = uint16(K)
	return
}
func Fn20341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, e, c, s, F, G, i, b, H, t, u, v, j, k, I, d int32
	var w, J, x, K, y, z, f, L, A, g, l, n, o, N, B int32
	var p, C, O, P, Q, q, h, r, D int64
	E = m.G0
	e = E - 16
	m.G0 = e
	p = *(*int64)(unsafe.Add(a, uint32(l2)))
	c = 2
d:
	if c < l1 {
		c = c << 1
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[162]))
	if s != 0 {
		goto e
	}
f:
	i = c*60 + 16
	b = Fn19930(m, base.I64_extend_i32_u(i))
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if b != 0 {
		goto g
	}
h:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = t
	n = 7
	o = t
	r = p
c:
	Fn20298(m, o)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	B = n
	D = r
i:
	*(*int64)(unsafe.Add(a, uint32(l2))) = D
	m.G0 = e + 16
	return B
g:
	if i != 0 {
		goto j
	}
k:
	u = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u + c*56
	if l1 <= v {
		g = 0
		l = 1
		h = p
		goto b
	}
	j = 0
	C = p
	k = 1
l:
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = I + j
	w = Fn20403(m, l0, d, l0+48, C)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if w == 0 {
		goto m
	}
	z = w
n:
	Q = *(*int64)(unsafe.Add(a, uint32(d+8)))
	n = z
	o = b
	r = Q
	goto c
e:
	F = m.T0[s].(func(*base.Module, int32) int32)(m, 100)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto h
	}
	goto f
a:
	return 0
j:
	base.MemoryFill(m, b, int32(0), i)
	goto k
b:
	if l != 0 {
		B = g
		D = h
		goto i
	}
	n = g
	o = b
	r = h
	goto c
o:
	g = f
	l = A
	h = q
	goto b
p:
	f = Fn20402(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(y)))
	A = base.B2i32(f == 0)
	if l1 <= k {
		g = f
		l = A
		h = q
		goto b
	}
	if f == 0 {
		j = j + 56
		C = q
		k = k + 1
		goto l
	}
	goto o
m:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	x = Fn20404(m, d, e+8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	y = d + 8
	O = *(*int64)(unsafe.Add(a, uint32(e)+8))
	P = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(y))) = O + P
	if x == 0 {
		goto p
	}
	z = x
	goto n
}
func Fn20361(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var W, d, b, x, y, e, z, A, B, c, o, C, p, D, E, f int32
	var F, i, G, q, H, I, r, j, J, K, L, N, O, X, P, k int32
	var g, Q, Y, Z, aa, l, s, t, u, v, R, S, T, w, U, n int32
	var ab, ac, ad, ae, af, ag, ah, h int32
	var V int64
	W = m.G0
	d = W - 32
	m.G0 = d
	b = l1 + 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	y = x & 127
	e = base.I32_extend8_s(x)
g:
	if e <= 11 {
		goto h
	}
	if e&1 == 0 {
		goto d
	}
	g = int32(uint32(e-12) >> 1)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if l0 < g+Q {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if l < g {
		goto j
	}
	s = g
k:
	t = 0
	if s == t {
		n = t
		goto e
	}
	u = l1 + Q
	v = aa
	R = s
l:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if S == T {
		goto m
	}
	n = S - T
e:
	if 0 < n {
		goto d
	}
	if n < 0 {
		goto b
	}
	if g == l {
		goto n
	}
	if g <= l {
		goto b
	}
d:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(l2)+25)))
	h = ag
c:
	m.G0 = d + 32
	return h
b:
	ah = int32(*(*int8)(unsafe.Add(a, uint32(l2)+24)))
	h = ah
	goto c
h:
	if 0 <= e {
		goto b
	}
	z = int32(*(*int8)(unsafe.Add(a, uint32(l1)+2)))
	A = z & 255
	if 0 <= z {
		k = A | y<<7
		goto f
	}
	B = int32(*(*int8)(unsafe.Add(a, uint32(l1)+3)))
	if 0 <= B {
		goto o
	}
	c = d + 24
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	C = base.I32_extend8_s(o)
	if 0 <= C {
		goto p
	}
	p = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	if 0 <= p {
		goto q
	}
	D = p & 255
	E = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	f = (E&127 | o<<14) & 2080895
	if 0 <= E {
		goto r
	}
	F = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	i = (F&127 | D<<14) & 2080895
	if 0 <= F {
		goto s
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	q = G | f<<14
	H = base.I32_extend8_s(G)
	if 0 <= H {
		goto t
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(b)+5)))
	r = I&255 | i<<14
	j = i | f<<7
	if 0 <= I {
		goto u
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
	K = J&255 | q<<14
	if 0 <= J {
		goto v
	}
	L = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
	N = L&255 | r<<14
	O = K & 2080895
	if 0 <= L {
		goto w
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	P = 15
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(N<<8&532709120|(X|O<<(uint(P)%32))) | base.I64_extend_i32_u(int32(uint32(H)>>3)&P|j<<4)<<32
a:
	V = *(*int64)(unsafe.Add(a, uint32(d)+24))
	if 4294967296 <= uint64(V) {
		goto b
	}
	k = base.I32_wrap_i64(V)
f:
	if 11 < k {
		e = k
		goto g
	}
	goto b
o:
	k = A<<7&16256 | y<<14 | B
	goto f
p:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(o)
	goto a
q:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(p)&255 | base.I64_extend_i32_u(C)&127<<7
	goto a
r:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(f | D<<7&16256)
	goto a
s:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(i | f<<7)
	goto a
t:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(q|i<<7) | base.I64_extend_i32_u(int32(uint32(f)>>18))<<32
	goto a
u:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(r|q<<7&266354560) | base.I64_extend_i32_u(int32(uint32(j)>>18))<<32
	goto a
v:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(K&-266354561|r<<7&266354560) | base.I64_extend_i32_u(int32(uint32(j)>>11))<<32
	goto a
w:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(N&-266354561|O<<7) | base.I64_extend_i32_u(int32(uint32(j)>>4))<<32
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 92971
	*(*int32)(unsafe.Add(a, uint32(d))) = 8646157
	Fn19918(m, 11, 9006668, d)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		Z = 11
		*(*uint8)(unsafe.Add(a, uint32(l2)+23)) = uint8(Z)
		h = 0
		goto c
	}
x:
	return 0
j:
	s = l
	goto k
m:
	w = 1
	U = R - w
	if U != 0 {
		u = u + w
		v = v + w
		R = U
		goto l
	}
	n = t
	goto e
n:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+20)))
	if !(2 <= uint32(ab)) {
		ae = 1
		*(*uint8)(unsafe.Add(a, uint32(l2)+26)) = uint8(ae)
		af = int32(*(*int8)(unsafe.Add(a, uint32(l2)+22)))
		h = af
		goto c
	}
	ac = Fn20332(m, l0, l1, l2, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto x
	}
	h = ac
	goto c
}
func Fn20578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, c, d, k, l, n, o, e, p, q, r, s, f int32
	var t, u, v, w, g, x, y, z, A int32
	h = m.G0
	b = h - 160
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+16))
	c = *(*int32)(unsafe.Add(a, uint32(j+l1<<4)))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 1
	d = Fn19949(m, 24, b+128, 8951001, b+112)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = Fn20122(m, l, d, c)
	a = m.M
	if n != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	e = Fn19949(m, 24, d, 8951001, b+80)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = Fn20122(m, q, e, c)
	a = m.M
	if r != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 3
	f = Fn19949(m, 24, e, 8951001, b+48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = Fn20122(m, u, f, c)
	a = m.M
	if v != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4
	g = Fn19949(m, 24, f, 8951001, b+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = Fn20122(m, y, g, c)
	a = m.M
	if z != 0 {
		goto i
	}
b:
	m.G0 = b + 160
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	Fn20562(m, l0, 9064120, b+96)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Fn20562(m, l0, 9064120, b - -64)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	Fn20562(m, l0, 9064120, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	Fn20562(m, l0, 9064120, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn20642(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, d, b, h, i, t, l, j, u, n, v, w, x, y, z, A int32
	var B, o, g, C, D, E, p, F, G, H, I, J, c, k, q, K int32
	var L, e, N, O, f int32
	var r int64
	s = m.G0
	d = s - 32
	m.G0 = d
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if b == 1 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if o&4097 == 0 {
		c = b
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int64)(unsafe.Add(a, uint32(g)+32))
	if o&1 != 0 {
		goto g
	}
	if r&268435456 == 0 {
		c = b
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)+404))
	if D != 0 {
		c = b
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+200))
	if E != 0 {
		c = b
		goto a
	}
	p = 8931506
	F = *(*int32)(unsafe.Add(a, uint32(g)+384))
	if F <= 0 {
		e = p
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)+408))
	if G == 0 {
		c = b
		goto a
	}
	e = p
b:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	Fn19984(m, l0, e, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	f = 1
c:
	m.G0 = d + 32
	return f
a:
	k = 0
	if c&255 != 2 {
		f = k
		goto c
	}
	q = 8425469
	if l2 == 0 {
		e = q
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+10)))
	if K == 0 {
		f = k
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if L != 0 {
		f = k
		goto c
	}
	e = q
	goto b
h:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = H
	Fn19984(m, l0, 9282326, d+16)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto d
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	c = J
	goto a
f:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if i != t {
		goto i
	}
	n = h
j:
	v = *(*int32)(unsafe.Add(a, uint32(n)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+52))
	if x == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if y != 0 {
		goto e
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if z&32 != 0 {
		goto e
	}
	f = 0
	goto c
i:
	l = h
l:
	j = *(*int32)(unsafe.Add(a, uint32(l)+24))
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if u != i {
		l = j
		goto l
	}
	n = j
	goto j
k:
	e = 8931506
	goto b
e:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(h)+18)))
	B = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if uint32(int32(uint32(B)>>7)&1) < uint32(A) {
		goto h
	}
	f = 0
	goto c
g:
	if r&268435457 == 1 {
		c = b
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if C != 0 {
		c = b
		goto a
	}
	e = 8931506
	goto b
d:
	return 0
}
func Fn20863(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, f, n, o, p, q, b, g, r, s, t, u, v, w, x, h int32
	var y, i, j, z, A, d, k, B, C, D, E, F, G, H, e, l int32
	var I, J, K, L int32
	var N, O, P, Q, R int64
	_, _ = D, K
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = int32(*(*int16)(unsafe.Add(a, uint32(f)+16)))
	if 0 <= n {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b = q
e:
	if b == 0 {
		goto a
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	N = int64(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if int64(1)<<(uint(N)%64)&-6148914691236517206 != 0 {
		goto f
	}
	if g&65535 != 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	Q = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	R = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	l = e & -4097
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(l)
	if e&18 == 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if I&32 != 0 {
		goto a
	}
	J = l | 16384
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(J)
	K = Fn20060(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
a:
	return
d:
	o = Fn20083(m, l0, 40)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		b = o
		goto e
	}
b:
	return
f:
	if g&65535 == 0 {
		goto a
	}
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = -1
	return
g:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(u)+104))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(v+w*20-4)))
	h = Fn20314(m, b, c, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	i = 0
	if t != 0 {
		goto h
	}
	j = base.B2i32(h <= i)
i:
	if j == 0 {
		goto j
	}
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = -1
	return
h:
	j = base.B2i32(i <= h)
	goto i
j:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if z&144 != 0 {
		goto k
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	O = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	k = d & -4097
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(k)
	if d&18 == 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if B&32 != 0 {
		goto a
	}
	C = k | 16384
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(C)
	D = Fn20060(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	return
k:
	Fn19989(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn20965(m *base.Module, l0 int32) {
	a := m.M
	var s, t, d, e, u, v, f, g, c, h, w, x, y, i, j, z int32
	var k, l, A, n, B, C, D, E, F, o, p, G int32
	var b, q, r int64
	var H float64
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if t == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(e-10000) < 4294952583 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = e
	g = u
	c = v
d:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if h&1 == 0 {
		goto e
	}
c:
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	w = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(w)
	return
a:
	return
e:
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(x)
	y = base.B2i32(c < 3)
	if c < 3 {
		goto f
	}
	i = c
g:
	j = 306001
	z = base.I32_div_s(i*j+j, int32(10000))
	k = f - y
	l = 100
	A = base.I32_div_u_s(k*36525+172251900, l)
	n = (k + 4800) & 65535
	B = base.I32_div_u_s(n, l)
	C = base.I32_div_u_s(n, int32(400))
	q = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(g+z+A-B+C+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+42)))
	if D == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	H = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	r = base.I64_extend_i32_s(E*60000+F*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(H, float64(1000)), float64(0.5))) + q)
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == 0 {
		goto a
	}
	p = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+41)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = p
	G = h&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(G)
	*(*int64)(unsafe.Add(a, uint32(l0))) = r - base.I64_extend_i32_s(o*60000)
	goto a
b:
	d = 1
	f = 2000
	g = d
	c = d
	goto d
f:
	i = c + 12
	goto g
}
func Fn21067(m *base.Module, l0 int32) {
	a := m.M
	var f, k, l, n, c, g, o, p, h, q, b, r, d, i, s, t int32
	var j, u, e, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa int32
	_, _, _, _, _, _ = z, B, J, L, U, W
	f = 0
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < f {
		goto b
	}
	if l0 != 0 {
		goto c
	}
d:
	aa = m.G0
	m.G0 = aa + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if 0 < n {
		goto e
	}
f:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if b != 0 {
		goto g
	}
h:
	Q = *(*int32)(unsafe.Add(a, _consts[163]))
	if Q != 0 {
		goto i
	}
j:
	Y = *(*int32)(unsafe.Add(a, _consts[164]))
	m.T0[Y].(func(*base.Module, int32))(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto d
e:
	c = l0 + 40
	g = f
k:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn21067(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = g + 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h < q {
		c = c + 4
		g = h
		goto k
	}
	goto f
a:
	return
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < r {
		goto l
	}
m:
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e != 0 {
		goto n
	}
o:
	F = *(*int32)(unsafe.Add(a, _consts[163]))
	if F != 0 {
		goto p
	}
q:
	O = *(*int32)(unsafe.Add(a, _consts[164]))
	m.T0[O].(func(*base.Module, int32))(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto h
l:
	d = b + 12
	i = 0
r:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn21125(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = i + 1
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j < u {
		d = d + 4
		i = j
		goto r
	}
	goto m
n:
	v = *(*int32)(unsafe.Add(a, _consts[163]))
	if v != 0 {
		goto s
	}
t:
	D = *(*int32)(unsafe.Add(a, _consts[164]))
	m.T0[D].(func(*base.Module, int32))(m, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto o
s:
	w = *(*int32)(unsafe.Add(a, _consts[165]))
	x = m.T0[w].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 25704416
	A = *(*int32)(unsafe.Add(a, _consts[166]))
	*(*int32)(unsafe.Add(a, _consts[166])) = A - x
	B = 25704452
	C = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, _consts[167])) = C - 1
	goto t
p:
	G = *(*int32)(unsafe.Add(a, _consts[165]))
	H = m.T0[G].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = 25704416
	K = *(*int32)(unsafe.Add(a, _consts[166]))
	*(*int32)(unsafe.Add(a, _consts[166])) = K - H
	L = 25704452
	N = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, _consts[167])) = N - 1
	goto q
i:
	R = *(*int32)(unsafe.Add(a, _consts[165]))
	S = m.T0[R].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = 25704416
	V = *(*int32)(unsafe.Add(a, _consts[166]))
	*(*int32)(unsafe.Add(a, _consts[166])) = V - S
	W = 25704452
	X = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, _consts[167])) = X - 1
	goto j
}
func Fn21294(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	a := m.M
	var k, l, s, t, d, u, v, w, x, y, z, b, A, f, B, c int32
	var g, C, n, D, h, E, F, G, H, I, i, J, o, K, j, L int32
	var N, O, P, Q, e int32
	var p, R, q, S, r int64
	_ = H
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	s = Fn20092(m, l, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l)+100))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if u&144 != 0 {
		goto e
	}
	w = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(w)
	*(*int64)(unsafe.Add(a, uint32(d))) = l1
c:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	y = Fn19972(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if y == 100 {
		goto f
	}
	if b == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	S = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if 0 < S {
		goto h
	}
i:
	o = Fn19982(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+151)) = uint8(L)
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	N = 65282
	*(*uint16)(unsafe.Add(a, uint32(b)+148)) = uint16(N)
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	if o == j {
		goto j
	}
d:
	P = Fn19983(m, i, o)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	e = P
b:
	return e
a:
	return 0
e:
	Fn19987(m, d, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
f:
	p = Fn19973(m, b, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if l3 != 0 {
		goto k
	}
l:
	f = Fn21296(m, l0, p, 0, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if c == 0 {
		e = f
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int64)(unsafe.Add(a, uint32(c)+136))
	if 0 < R {
		goto m
	}
n:
	n = Fn19982(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+151)) = uint8(E)
	q = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = q
	F = 65282
	*(*uint16)(unsafe.Add(a, uint32(c)+148)) = uint16(F)
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = h
	if n == h {
		goto o
	}
p:
	H = Fn19983(m, g, n)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return f
k:
	*(*int64)(unsafe.Add(a, uint32(l3))) = p
	goto l
m:
	Fn19981(m, g, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto n
o:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if G == 0 {
		e = f
		goto b
	}
	goto p
g:
	return 0
h:
	Fn19981(m, i, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto i
j:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if O == 0 {
		e = 0
		goto b
	}
	goto d
	goto d
}
func Fn21334(m *base.Module, l0 int32) {
	a := m.M
	var h, q, i, j, c, k, l, r, d, s, t, u, v, w, x, y int32
	var z, A, B, C, e, n, o, f, D, E, F, G, H, I, J, K int32
	var L, N, p, g, O, P, Q, R, S, T, U, V, W, X int32
	var b int64
	_, _, _, _, _, _ = w, y, H, J, S, U
	h = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == h {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 0 < j {
		goto c
	}
	f = i
d:
	D = *(*int32)(unsafe.Add(a, _consts[163]))
	if D != 0 {
		goto e
	}
f:
	L = *(*int32)(unsafe.Add(a, _consts[164]))
	m.T0[L].(func(*base.Module, int32))(m, f)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g != 0 {
		goto g
	}
h:
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	return
c:
	c = 12
	k = h
	l = j
i:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(r+c)))
	if d != 0 {
		goto j
	}
	e = l
k:
	n = k + 1
	if n < e {
		c = c + 24
		k = n
		l = e
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == 0 {
		goto b
	}
	f = o
	goto d
j:
	s = *(*int32)(unsafe.Add(a, _consts[163]))
	if s != 0 {
		goto l
	}
m:
	A = *(*int32)(unsafe.Add(a, _consts[164]))
	m.T0[A].(func(*base.Module, int32))(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = C
	goto k
l:
	t = *(*int32)(unsafe.Add(a, _consts[165]))
	u = m.T0[t].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		w = 25704416
		x = *(*int32)(unsafe.Add(a, _consts[166]))
		*(*int32)(unsafe.Add(a, _consts[166])) = x - u
		y = 25704452
		z = *(*int32)(unsafe.Add(a, _consts[167]))
		*(*int32)(unsafe.Add(a, _consts[167])) = z - 1
		goto m
	}
a:
	return
e:
	E = *(*int32)(unsafe.Add(a, _consts[165]))
	F = m.T0[E].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = 25704416
	I = *(*int32)(unsafe.Add(a, _consts[166]))
	*(*int32)(unsafe.Add(a, _consts[166])) = I - F
	J = 25704452
	K = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, _consts[167])) = K - 1
	goto f
g:
	O = *(*int32)(unsafe.Add(a, _consts[163]))
	if O != 0 {
		goto n
	}
o:
	W = *(*int32)(unsafe.Add(a, _consts[164]))
	m.T0[W].(func(*base.Module, int32))(m, g)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto h
n:
	P = *(*int32)(unsafe.Add(a, _consts[165]))
	Q = m.T0[P].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = 25704416
	T = *(*int32)(unsafe.Add(a, _consts[166]))
	*(*int32)(unsafe.Add(a, _consts[166])) = T - Q
	U = 25704452
	V = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, _consts[167])) = V - 1
	goto o
}
func Fn21580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, C, f, D, g, E, F, G, b, H, h, r, s, t, i, c int32
	var j, I, J, K, k, l, u, L, N, n, o, v, p, O, d, P int32
	var w, Q, x, R, S, T, y, z, A, B, U, V, W, e int32
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q != 0 {
		goto d
	}
e:
	f = 27
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = l2 + l4
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(D) < uint32(g+E) {
		e = f
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	G = *(*int32)(unsafe.Add(a, _consts[168]))
	b = m.T0[G].(func(*base.Module, int32, int32) int32)(m, 1, g+18)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if b == 0 {
		e = f
		goto a
	}
	h = b + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if l2 != 0 {
		goto f
	}
g:
	r = l2 + h + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	if l4 != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	if F&1 != 0 {
		goto j
	}
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = l + 1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(u) < uint32(L) {
		goto l
	}
	n = l + 16
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(n) < uint32(o) {
		goto m
	}
	v = o
n:
	if o != 0 {
		goto o
	}
	p = n
p:
	O = *(*int32)(unsafe.Add(a, _consts[168]))
	d = m.T0[O].(func(*base.Module, int32, int32) int32)(m, p, 4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if d == 0 {
		goto q
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = y
	A = y + 1
	B = d
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(B+z<<2))) = b
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g + U
	return 0
a:
	return e
d:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(q) <= uint32(C) {
		e = 27
		goto a
	}
	goto e
b:
	return 0
f:
	base.MemoryCopy(m, h, l1, l2)
	goto g
h:
	base.MemoryCopy(m, r, l3, l4)
	goto i
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if t == 0 {
		goto c
	}
	i = s
	c = s
	j = t - 1
u:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[169]))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(J)
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if K == 0 {
		goto c
	}
	k = 1
	if j != 0 {
		i = i + k
		c = c + k
		j = j - k
		goto u
	}
c:
	goto k
q:
	V = *(*int32)(unsafe.Add(a, _consts[170]))
	m.T0[V].(func(*base.Module, int32))(m, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	e = f
	goto a
l:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = l
	A = u
	B = N
	goto t
m:
	v = n
	goto n
o:
	p = v
	goto p
r:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = Q << 2
	if x != 0 {
		goto v
	}
w:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, _consts[170]))
	m.T0[S].(func(*base.Module, int32))(m, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	goto s
v:
	base.MemoryCopy(m, d, w, x)
	goto w
}
func Fn22148(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var at, b, bm, au, c, bn, bo, bp, bq, br, bs, bt, h, i, j, av int32
	var bu, bv, bw, bx, d, k, l, n, aw, by, bz, bA, bB, e, o, p int32
	var q, ax, bC, bD, bE, bF, f, r, s, t, ay, bG, bH, bI, bJ, g int32
	var G, H, bK, az, I, J, bL, aA, K, L, bM, aB, N, O, bN, aC int32
	var u, v, aD, P, Q, aE, bO, bP, bQ, aF, aG, aH, aI, bR, R, w int32
	var x, aJ, S, T, aK, bS, bT, bU, aL, aM, aN, aO, bV, U, y, z int32
	var aP, V, W, aQ, bW, bX, bY, aR, aS, aT, aU, bZ, X, A, B, aV int32
	var Y, Z, aW, b0, b1, b2, aX, aY, aZ, a0, b3, aa, ab, ac, b4, a1 int32
	var ad, ae, b5, a2, C, D, a3, af, ag, a4, b6, b7, b8, a5, a6, a7 int32
	var a8, b9, ah, ai, aj, ca, a9, E, F, ba, ak, al, bb, cb, cc, cd int32
	var bc, bd, be, bf, ce, am, an, ao, bg, ap, aq, bh, bi, bj, ar, bk int32
	var as, bl int32
	if l2 != 0 {
		goto A
	}
	at = 520
B:
	b = l0 + at
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+77)))
	if l2 != 0 {
		goto C
	}
	au = 272
D:
	c = l1 + au
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+77)))
	if bm != bn {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if bo != bp {
		goto a
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	if bq != br {
		goto a
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+78)))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+78)))
	if (bs^bt)&15 != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	i = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if h|i == 0 {
		d = 1
		goto b
	}
	j = 0
	if h == j {
		d = j
		goto b
	}
	if i == 0 {
		d = j
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if av != bu {
		d = j
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	bx = Fn28009(m, bv, bw, av)
	a = m.M
	d = base.B2i32(bx == 0)
b:
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	l = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if k|l == 0 {
		e = 1
		goto c
	}
	n = 0
	if k == n {
		e = n
		goto c
	}
	if l == 0 {
		e = n
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	by = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aw != by {
		e = n
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(k)))
	bA = *(*int32)(unsafe.Add(a, uint32(l)))
	bB = Fn28009(m, bz, bA, aw)
	a = m.M
	e = base.B2i32(bB == 0)
c:
	if e == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	p = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if o|p == 0 {
		f = 1
		goto d
	}
	q = 0
	if o == q {
		f = q
		goto d
	}
	if p == 0 {
		f = q
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if ax != bC {
		f = q
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(o)))
	bE = *(*int32)(unsafe.Add(a, uint32(p)))
	bF = Fn28009(m, bD, bE, ax)
	a = m.M
	f = base.B2i32(bF == 0)
d:
	if f == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+64))
	s = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if r|s == 0 {
		g = 1
		goto e
	}
	t = 0
	if r == t {
		g = t
		goto e
	}
	if s == 0 {
		g = t
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if ay != bG {
		g = t
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(r)))
	bI = *(*int32)(unsafe.Add(a, uint32(s)))
	bJ = Fn28009(m, bH, bI, ay)
	a = m.M
	g = base.B2i32(bJ == 0)
e:
	if g == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if G == 0 {
		goto f
	}
	if H == 0 {
		goto f
	}
	bK = Fn28015(m, G, H)
	a = m.M
	az = base.B2i32(bK == 0)
E:
	if az == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if I == 0 {
		goto g
	}
	if J == 0 {
		goto g
	}
	bL = Fn28015(m, I, J)
	a = m.M
	aA = base.B2i32(bL == 0)
F:
	if aA == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if K == 0 {
		goto h
	}
	if L == 0 {
		goto h
	}
	bM = Fn28015(m, K, L)
	a = m.M
	aB = base.B2i32(bM == 0)
G:
	if aB == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if N == 0 {
		goto i
	}
	if O == 0 {
		goto i
	}
	bN = Fn28015(m, N, O)
	a = m.M
	aC = base.B2i32(bN == 0)
H:
	if aC == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if u == 0 {
		goto j
	}
	if v == 0 {
		goto j
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aD != 0 {
		goto I
	}
	aI = v
J:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	R = base.B2i32(bR == 0)
k:
	if R == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+20))
	x = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if w == 0 {
		goto l
	}
	if x == 0 {
		goto l
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aJ != 0 {
		goto K
	}
	aO = x
L:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	U = base.B2i32(bV == 0)
m:
	if U == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	z = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if y == 0 {
		goto n
	}
	if z == 0 {
		goto n
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aP != 0 {
		goto M
	}
	aU = z
N:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	X = base.B2i32(bZ == 0)
o:
	if X == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	B = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if A == 0 {
		goto p
	}
	if B == 0 {
		goto p
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aV != 0 {
		goto O
	}
	a0 = B
P:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	aa = base.B2i32(b3 == 0)
q:
	if aa == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if ab == 0 {
		goto r
	}
	if ac == 0 {
		goto r
	}
	b4 = Fn28015(m, ab, ac)
	a = m.M
	a1 = base.B2i32(b4 == 0)
Q:
	if a1 == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ad == 0 {
		goto s
	}
	if ae == 0 {
		goto s
	}
	b5 = Fn28015(m, ad, ae)
	a = m.M
	a2 = base.B2i32(b5 == 0)
R:
	if a2 == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+36))
	D = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if C == 0 {
		goto t
	}
	if D == 0 {
		goto t
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if a3 != 0 {
		goto S
	}
	a8 = D
T:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	ah = base.B2i32(b9 == 0)
u:
	if ah == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ai == 0 {
		goto v
	}
	if aj == 0 {
		goto v
	}
	ca = Fn28015(m, ai, aj)
	a = m.M
	a9 = base.B2i32(ca == 0)
U:
	if a9 == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+44))
	F = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if E == 0 {
		goto w
	}
	if F == 0 {
		goto w
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ba != 0 {
		goto V
	}
	bf = F
W:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	am = base.B2i32(ce == 0)
x:
	if am == 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bg = 0
	if an == bg {
		goto y
	}
	if ao == 0 {
		goto y
	}
	ap = an
	aq = ao
	bh = bg
X:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	ar = bh | base.I32_extend8_s(bi^bj)
	if bj == 0 {
		as = ar
		goto z
	}
	bk = 1
	if bi != 0 {
		ap = ap + bk
		aq = aq + bk
		bh = ar
		goto X
	}
	as = ar
z:
	if as != 0 {
		goto a
	}
	bl = 1
Y:
	return bl
a:
	bl = 0
	goto Y
A:
	at = 616
	goto B
C:
	au = 352
	goto D
f:
	az = base.B2i32(G|H == 0)
	goto E
g:
	aA = base.B2i32(I|J == 0)
	goto F
h:
	aB = base.B2i32(K|L == 0)
	goto G
i:
	aC = base.B2i32(N|O == 0)
	goto H
j:
	R = base.B2i32(u|v == 0)
	goto k
I:
	P = u + 1
	Q = v
	aE = aD
Z:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+uint32(_consts[171]))))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+uint32(_consts[171]))))
	if bO != bQ {
		goto aa
	}
	aF = 1
	aG = Q + aF
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aH != 0 {
		P = P + aF
		Q = aG
		aE = aH
		goto Z
	}
	aI = aG
	goto J
aa:
	R = 0
	goto k
l:
	U = base.B2i32(w|x == 0)
	goto m
K:
	S = w + 1
	T = x
	aK = aJ
ab:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+uint32(_consts[171]))))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+uint32(_consts[171]))))
	if bS != bU {
		goto ac
	}
	aL = 1
	aM = T + aL
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aN != 0 {
		S = S + aL
		T = aM
		aK = aN
		goto ab
	}
	aO = aM
	goto L
ac:
	U = 0
	goto m
n:
	X = base.B2i32(y|z == 0)
	goto o
M:
	V = y + 1
	W = z
	aQ = aP
ad:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[171]))))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+uint32(_consts[171]))))
	if bW != bY {
		goto ae
	}
	aR = 1
	aS = W + aR
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if aT != 0 {
		V = V + aR
		W = aS
		aQ = aT
		goto ad
	}
	aU = aS
	goto N
ae:
	X = 0
	goto o
p:
	aa = base.B2i32(A|B == 0)
	goto q
O:
	Y = A + 1
	Z = B
	aW = aV
af:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[171]))))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+uint32(_consts[171]))))
	if b0 != b2 {
		goto ag
	}
	aX = 1
	aY = Z + aX
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if aZ != 0 {
		Y = Y + aX
		Z = aY
		aW = aZ
		goto af
	}
	a0 = aY
	goto P
ag:
	aa = 0
	goto q
r:
	a1 = base.B2i32(ab|ac == 0)
	goto Q
s:
	a2 = base.B2i32(ad|ae == 0)
	goto R
t:
	ah = base.B2i32(C|D == 0)
	goto u
S:
	af = C + 1
	ag = D
	a4 = a3
ah:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+uint32(_consts[171]))))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+uint32(_consts[171]))))
	if b6 != b8 {
		goto ai
	}
	a5 = 1
	a6 = ag + a5
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if a7 != 0 {
		af = af + a5
		ag = a6
		a4 = a7
		goto ah
	}
	a8 = a6
	goto T
ai:
	ah = 0
	goto u
v:
	a9 = base.B2i32(ai|aj == 0)
	goto U
w:
	am = base.B2i32(E|F == 0)
	goto x
V:
	ak = E + 1
	al = F
	bb = ba
aj:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+uint32(_consts[171]))))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+uint32(_consts[171]))))
	if cb != cd {
		goto ak
	}
	bc = 1
	bd = al + bc
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if be != 0 {
		ak = ak + bc
		al = bd
		bb = be
		goto aj
	}
	bf = bd
	goto W
ak:
	am = 0
	goto x
y:
	as = base.B2i32(an|ao != 0)
	goto z
}
func Fn22230(m *base.Module, l0 int32) {
	a := m.M
	var D, E, h, i, b, j, k, c, l, F, G, H, n, I, o, J int32
	var K, L, N, O, p, q, d, r, s, e, t, P, Q, R, u, S int32
	var v, T, w, x, f, y, z, g, A, U, V, W, B, X, C, Y int32
	D = *(*int32)(unsafe.Add(a, uint32(l0)+544))
	Fn22247(m, l0, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+544)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+548))
	if h != 0 {
		goto b
	}
c:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+552))
	Fn22247(m, l0, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+552)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(l0)+556))
	Fn22247(m, l0, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+556)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	if p != 0 {
		goto d
	}
e:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+564))
	if w != 0 {
		goto f
	}
g:
	return
a:
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+524))
	if i != -23 {
		goto h
	}
	o = h
i:
	Fn22247(m, l0, o)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+548)) = 0
	goto c
h:
	b = 1
	j = b << (uint(8-i) % 32)
	if j <= b {
		goto j
	}
	k = j
k:
	c = 0
	l = k
l:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+548))
	G = *(*int32)(unsafe.Add(a, uint32(F+c)))
	Fn22247(m, l0, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = l - 1
	if n != 0 {
		c = c + 4
		l = n
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+548))
	o = I
	goto i
j:
	k = b
	goto k
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+524))
	if q != -23 {
		goto m
	}
	v = p
n:
	Fn22247(m, l0, v)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+560)) = 0
	goto e
m:
	d = 1
	r = d << (uint(8-q) % 32)
	if r <= d {
		goto o
	}
	s = r
p:
	e = 0
	t = s
q:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	Q = *(*int32)(unsafe.Add(a, uint32(P+e)))
	Fn22247(m, l0, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	u = t - 1
	if u != 0 {
		e = e + 4
		t = u
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	v = S
	goto n
o:
	s = d
	goto p
f:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+524))
	if x != -23 {
		goto r
	}
	C = w
s:
	Fn22247(m, l0, C)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+564)) = 0
	goto g
r:
	f = 1
	y = f << (uint(8-x) % 32)
	if y <= f {
		goto t
	}
	z = y
u:
	g = 0
	A = z
v:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+564))
	V = *(*int32)(unsafe.Add(a, uint32(U+g)))
	Fn22247(m, l0, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	B = A - 1
	if B != 0 {
		g = g + 4
		A = B
		goto v
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+564))
	C = X
	goto s
t:
	z = f
	goto u
}
func Fn22297(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, b, i, j, w, x, k, l, n, y, z, A, d, B, h, C int32
	var D, f, E, c, F, o, p, G, q, H, I, g, J, K, r, s int32
	var t, L, N, O, P, u, Q, R, S, e int32
	_, _, _ = w, y, Q
	v = m.G0
	b = v - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+788))
	switch i {
	case 0:
		goto c
	case 1:
		goto f
	default:
	}
	k = 1
	l = i - k
	*(*int32)(unsafe.Add(a, uint32(l0)+788)) = l
	if l != k {
		goto c
	}
	n = 0
	y = Fn22261(m, l0, l2, n)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn22242(m, l0, 8844093)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = n
b:
	m.G0 = b + 32
	return e
c:
	d = l2 + 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+792))
	if uint32(B) < uint32(d) {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+820))
	if h != 0 {
		goto g
	}
h:
	f = Fn22250(m, l0, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	if d != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+824)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+820)) = f
	c = f
k:
	Fn22254(m, l0, c, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if l2 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	p = 768
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if G&32 != 0 {
		goto l
	}
	q = base.B2i32(o&2048 == 0)
m:
	if q == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	I = Fn13342(m, H, c, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = I
e:
	g = 0
	J = Fn22261(m, l0, g, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		e = g
		goto b
	}
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+c))) = uint8(r)
	s = Fn28022(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	t = c + s + base.B2i32(l2 != s)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	L = Fn28022(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	N = Fn22305(m, l0, l1, b+4)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto n
	}
	Fn22242(m, l0, 8397351)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	e = g
	goto b
f:
	j = 0
	w = Fn22261(m, l0, l2, j)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		e = j
		goto b
	}
a:
	return 0
d:
	u = 0
	Q = Fn22261(m, l0, l2, u)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn22242(m, l0, 8397351)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	e = u
	goto b
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+824))
	if uint32(d) <= uint32(C) {
		c = h
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+820)) = 0
	Fn22247(m, l0, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto h
i:
	base.MemoryFill(m, f, int32(0), d)
	goto j
l:
	q = base.B2i32(o&p != p)
	goto m
n:
	e = 3
	goto b
}
func Fn22380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, x, e, y, z, A, B, f, g, h, d, C, D, E, F, G int32
	var i, j, c, k, l, u, H, b, I, J, K, n, o, p, L, q int32
	var N, r, O, s, P, Q, R, S, T, U, V, W, X, v, w int32
	if l4 <= 0 {
	} else {
		t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if t == 0 {
		} else {
			x = *(*int32)(unsafe.Add(a, uint32(l0)+352))
			e = *(*int32)(unsafe.Add(a, uint32(x)+20))
			y = *(*int32)(unsafe.Add(a, uint32(l2)+12))
			z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
			A = *(*int32)(unsafe.Add(a, uint32(l2)+4))
			B = *(*int32)(unsafe.Add(a, uint32(l2)))
			f = l1
			g = l3
			h = l4
			for {
				d = g << 2
				C = *(*int32)(unsafe.Add(a, uint32(y+d)))
				D = *(*int32)(unsafe.Add(a, uint32(d+z)))
				E = *(*int32)(unsafe.Add(a, uint32(d+A)))
				F = *(*int32)(unsafe.Add(a, uint32(d+B)))
				G = *(*int32)(unsafe.Add(a, uint32(f)))
				i = D
				j = C
				c = G
				k = E
				l = F
				u = t
				for {
					H = int32(*(*uint16)(unsafe.Add(a, uint32(c+4))))
					b = 2
					I = int32(*(*uint16)(unsafe.Add(a, uint32(c+b))))
					J = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
					K = int32(*(*uint16)(unsafe.Add(a, uint32(c+6))))
					*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(K)
					n = -1
					o = 4095
					p = e + (H^n)&o<<(uint(b)%32)
					L = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[172])))
					q = e + (I^n)&o<<(uint(b)%32)
					N = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[173])))
					r = e + (J^n)&o<<(uint(b)%32)
					O = *(*int32)(unsafe.Add(a, uint32(r)))
					s = 16
					P = int32(uint32(L+(N+O)) >> (uint(s) % 32))
					*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(P)
					Q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[174])))
					R = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[175])))
					S = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[176])))
					T = int32(uint32(Q+(R+S)) >> (uint(s) % 32))
					*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(T)
					U = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[177])))
					V = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[178])))
					W = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[174])))
					X = int32(uint32(U+(V+W)) >> (uint(s) % 32))
					*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(X)
					v = u - 1
					if v != 0 {
						i = i + b
						j = j + b
						c = c + 8
						k = k + b
						l = l + b
						u = v
						continue
					}
					break
					break
				}
				w = 1
				if 2 <= h {
					f = f + 4
					g = g + w
					h = h - w
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Q, R, S, T, j, k, l, n, o, p, q, r, b, U, z, V int32
	var W, X, c, s, t, u, v, d, A, e, f, g, w, B, Y, h int32
	var C, Z, D, E, aa, i, ab, ac, ad, x, F, G, H, I, J, K int32
	var L, N, O, ae, P, af, ag, ah, y int32
	if 0 < l4 {
		Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		S = *(*int32)(unsafe.Add(a, uint32(l1)))
		T = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		j = l2
		k = l3
		l = l4
		n = T
		for {
			o = j << 2
			p = *(*int32)(unsafe.Add(a, uint32(Q+o)))
			q = *(*int32)(unsafe.Add(a, uint32(o+R)))
			r = *(*int32)(unsafe.Add(a, uint32(o+S)))
			b = *(*int32)(unsafe.Add(a, uint32(k)))
			if b&3 != 0 {
				U = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
				z = 3
				V = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
				W = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
				X = U<<(uint(z)%32)&2016 | V<<8&63488 | int32(uint32(W)>>(uint(z)%32))
				*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(X)
				c = 1
				s = q + c
				t = p + c
				u = r + c
				v = b + 2
				d = n - c
			} else {
				s = q
				t = p
				u = r
				v = b
				d = n
			}
			A = int32(uint32(d) >> 1)
			if A != 0 {
				e = s
				f = t
				g = u
				w = v
				B = A
				for {
					Y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
					h = 3
					C = 2016
					Z = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
					D = 8
					E = 63488
					aa = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
					i = 1
					ab = int32(*(*uint8)(unsafe.Add(a, uint32(g+i))))
					ac = int32(*(*uint8)(unsafe.Add(a, uint32(e+i))))
					ad = int32(*(*uint8)(unsafe.Add(a, uint32(f+i))))
					*(*int32)(unsafe.Add(a, uint32(w))) = Y<<(uint(h)%32)&C | Z<<(uint(D)%32)&E | int32(uint32(aa)>>(uint(h)%32)) | (ab<<(uint(D)%32)&E|ac<<(uint(h)%32)&C|int32(uint32(ad)>>(uint(h)%32)))<<16
					x = 2
					F = f + x
					G = e + x
					H = g + x
					I = w + 4
					J = B - i
					if J != 0 {
						e = G
						f = F
						g = H
						w = I
						B = J
						continue
					}
					break
					break
				}
				K = G
				L = F
				N = H
				O = I
			} else {
				K = s
				L = t
				N = u
				O = v
			}
			if d&1 != 0 {
				ae = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
				P = 3
				af = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
				ag = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
				ah = ae<<(uint(P)%32)&2016 | af<<8&63488 | int32(uint32(ag)>>(uint(P)%32))
				*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(ah)
			} else {
			}
			y = 1
			if uint32(y) < uint32(l) {
				j = j + y
				k = k + 4
				l = l - y
				n = d
				continue
			}
			break
			break
		}
	} else {
	}
	return
}
func Fn22545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, P, Q, R, S, i, j, k, c, l, n, d, T, o, y, U int32
	var z, p, q, e, A, f, r, g, B, V, C, s, h, D, t, E int32
	var F, W, u, G, H, I, J, K, L, N, v, X, w, O, Y, x int32
	if 0 < l4 {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+324))
		P = *(*int32)(unsafe.Add(a, uint32(l0)+140))
		Q = *(*int32)(unsafe.Add(a, uint32(P&3<<2)+uint32(_consts[179])))
		R = *(*int32)(unsafe.Add(a, uint32(l1)))
		S = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		i = l2
		j = l3
		k = l4
		c = Q
		l = S
		for {
			n = *(*int32)(unsafe.Add(a, uint32(R+i<<2)))
			d = *(*int32)(unsafe.Add(a, uint32(j)))
			if d&3 != 0 {
				T = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
				o = int32(*(*uint8)(unsafe.Add(a, uint32(T+(b+c&255)))))
				y = 3
				U = o<<(uint(y)%32)&2016 | int32(uint32(o)>>(uint(y)%32)) | o<<8&63488
				*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(U)
				z = 1
				p = n + z
				q = d + 2
				e = l - z
			} else {
				p = n
				q = d
				e = l
			}
			A = int32(uint32(e) >> 1)
			if A != 0 {
				f = p
				r = q
				g = c
				B = A
				for {
					V = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
					C = 255
					s = int32(*(*uint8)(unsafe.Add(a, uint32(V+(b+g&C)))))
					h = 3
					D = 2016
					t = 8
					E = 63488
					F = 1
					W = int32(*(*uint8)(unsafe.Add(a, uint32(f+F))))
					u = int32(*(*uint8)(unsafe.Add(a, uint32(W+(b+int32(uint32(g)>>(uint(t)%32))&C)))))
					G = 16
					*(*int32)(unsafe.Add(a, uint32(r))) = s<<(uint(h)%32)&D | int32(uint32(s)>>(uint(h)%32)) | s<<(uint(t)%32)&E | (u<<(uint(t)%32)&E|u<<(uint(h)%32)&D|int32(uint32(u)>>(uint(h)%32)))<<(uint(G)%32)
					H = f + 2
					I = r + 4
					J = base.I32_rotl(g, G)
					K = B - F
					if K != 0 {
						f = H
						r = I
						g = J
						B = K
						continue
					}
					break
					break
				}
				L = H
				N = I
				v = J
			} else {
				L = p
				N = q
				v = c
			}
			if e&1 != 0 {
				X = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
				w = int32(*(*uint8)(unsafe.Add(a, uint32(X+(b+v&255)))))
				O = 3
				Y = w<<(uint(O)%32)&2016 | int32(uint32(w)>>(uint(O)%32)) | w<<8&63488
				*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(Y)
			} else {
			}
			x = 1
			if uint32(x) < uint32(k) {
				i = i + x
				j = j + 4
				k = k - x
				c = v
				l = e
				continue
			}
			break
			break
		}
	} else {
	}
	return
}
func Fn22572(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Q, R, S, T, h, i, j, k, l, n, o, p, b, U, A, V int32
	var W, X, q, r, s, t, u, c, B, d, e, f, v, C, Y, g int32
	var D, Z, w, E, aa, x, ab, ac, ad, y, F, G, H, I, J, K int32
	var L, N, O, ae, P, af, ag, ah, z int32
	if 0 < l4 {
		Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		S = *(*int32)(unsafe.Add(a, uint32(l1)))
		T = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		h = l2
		i = l3
		j = l4
		k = T
		for {
			l = h << 2
			n = *(*int32)(unsafe.Add(a, uint32(Q+l)))
			o = *(*int32)(unsafe.Add(a, uint32(l+R)))
			p = *(*int32)(unsafe.Add(a, uint32(l+S)))
			b = *(*int32)(unsafe.Add(a, uint32(i)))
			if b&3 != 0 {
				U = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
				A = 3
				V = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
				W = int32(*(*int16)(unsafe.Add(a, uint32(n))))
				X = U<<(uint(A)%32)&2016 | V<<8&63488 | int32(uint32(W)>>(uint(A)%32))
				*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(X)
				q = 2
				r = o + q
				s = n + q
				t = p + q
				u = b + 4
				c = k - 1
			} else {
				r = o
				s = n
				t = p
				u = b
				c = k
			}
			B = int32(uint32(c) >> 1)
			if B != 0 {
				d = r
				e = s
				f = t
				v = u
				C = B
				for {
					Y = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
					g = 3
					D = 2016
					Z = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
					w = 8
					E = 63488
					aa = int32(*(*int16)(unsafe.Add(a, uint32(e))))
					x = 2
					ab = int32(*(*uint16)(unsafe.Add(a, uint32(d+x))))
					ac = int32(*(*uint16)(unsafe.Add(a, uint32(f+x))))
					ad = int32(*(*int16)(unsafe.Add(a, uint32(e+x))))
					*(*int32)(unsafe.Add(a, uint32(v))) = Y<<(uint(g)%32)&D | Z<<(uint(w)%32)&E | int32(uint32(aa)>>(uint(g)%32)) | (ab<<(uint(g)%32)&D|ac<<(uint(w)%32)&E|int32(uint32(ad)>>(uint(g)%32)))<<16
					y = 4
					F = e + y
					G = d + y
					H = f + y
					I = v + w
					J = C - 1
					if J != 0 {
						d = G
						e = F
						f = H
						v = I
						C = J
						continue
					}
					break
					break
				}
				K = G
				L = F
				N = H
				O = I
			} else {
				K = r
				L = s
				N = t
				O = u
			}
			if c&1 != 0 {
				ae = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
				P = 3
				af = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
				ag = int32(*(*int16)(unsafe.Add(a, uint32(L))))
				ah = ae<<(uint(P)%32)&2016 | af<<8&63488 | int32(uint32(ag)>>(uint(P)%32))
				*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(ah)
			} else {
			}
			z = 1
			if uint32(z) < uint32(j) {
				h = h + z
				i = i + 4
				j = j - z
				k = c
				continue
			}
			break
			break
		}
	} else {
	}
	return
}
func Fn22595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Q, R, S, T, h, i, j, k, l, n, o, p, b, U, A, V int32
	var W, X, q, r, s, t, u, c, B, d, e, f, v, C, Y, g int32
	var D, Z, w, E, aa, x, ab, ac, ad, y, F, G, H, I, J, K int32
	var L, N, O, ae, P, af, ag, ah, z int32
	if 0 < l4 {
		Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		S = *(*int32)(unsafe.Add(a, uint32(l1)))
		T = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		h = l2
		i = l3
		j = l4
		k = T
		for {
			l = h << 2
			n = *(*int32)(unsafe.Add(a, uint32(Q+l)))
			o = *(*int32)(unsafe.Add(a, uint32(l+R)))
			p = *(*int32)(unsafe.Add(a, uint32(l+S)))
			b = *(*int32)(unsafe.Add(a, uint32(i)))
			if b&3 != 0 {
				U = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
				A = 3
				V = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
				W = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
				X = U<<(uint(A)%32)&2016 | V<<8&63488 | int32(uint32(W)>>(uint(A)%32))
				*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(X)
				q = 2
				r = o + q
				s = n + q
				t = p + q
				u = b + 4
				c = k - 1
			} else {
				r = o
				s = n
				t = p
				u = b
				c = k
			}
			B = int32(uint32(c) >> 1)
			if B != 0 {
				d = r
				e = s
				f = t
				v = u
				C = B
				for {
					Y = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
					g = 3
					D = 2016
					Z = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
					w = 8
					E = 63488
					aa = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
					x = 2
					ab = int32(*(*uint16)(unsafe.Add(a, uint32(d+x))))
					ac = int32(*(*uint16)(unsafe.Add(a, uint32(f+x))))
					ad = int32(*(*uint16)(unsafe.Add(a, uint32(e+x))))
					*(*int32)(unsafe.Add(a, uint32(v))) = Y<<(uint(g)%32)&D | Z<<(uint(w)%32)&E | int32(uint32(aa)>>(uint(g)%32)) | (ab<<(uint(g)%32)&D|ac<<(uint(w)%32)&E|int32(uint32(ad)>>(uint(g)%32)))<<16
					y = 4
					F = e + y
					G = d + y
					H = f + y
					I = v + w
					J = C - 1
					if J != 0 {
						d = G
						e = F
						f = H
						v = I
						C = J
						continue
					}
					break
					break
				}
				K = G
				L = F
				N = H
				O = I
			} else {
				K = r
				L = s
				N = t
				O = u
			}
			if c&1 != 0 {
				ae = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
				P = 3
				af = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
				ag = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
				ah = ae<<(uint(P)%32)&2016 | af<<8&63488 | int32(uint32(ag)>>(uint(P)%32))
				*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(ah)
			} else {
			}
			z = 1
			if uint32(z) < uint32(j) {
				h = h + z
				i = i + 4
				j = j - z
				k = c
				continue
			}
			break
			break
		}
	} else {
	}
	return
}
func Fn22786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, K, g, r, L, s, N, O, h, i, P, e, c, j, t, b int32
	var u, Q, k, v, l, n, w, x, y, z, A, o, B, d, p, C int32
	var D, q, E, F, G, H, I, f, R int32
	J = m.G0
	m.G0 = J - 32
	K = m.G0
	if K < 0 {
		goto c
	}
	g = l2 << 7
	r = base.I32_div_u_s(int32(999999988), g)
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 999999989 <= uint32(g) {
		goto d
	}
e:
	if r < l3 {
		goto f
	}
	h = l3
g:
	*(*int32)(unsafe.Add(a, uint32(L)+80)) = h
	i = Fn22789(m, l0, l1, l3<<2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if l3 != 0 {
		goto h
	}
i:
	R = m.G0
	m.G0 = R + 32
	return i
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = 70
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	m.T0[N].(func(*base.Module, int32))(m, l0)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		goto e
	}
a:
	return 0
f:
	h = r
	goto g
h:
	e = l2 << 7
	c = 0
	j = h
j:
	t = l3 - c
	if uint32(j) < uint32(t) {
		goto k
	}
	b = t
l:
	u = Fn22788(m, l0, l1, g*b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if b == 0 {
		f = c
		goto b
	}
	k = b & 3
	if k == 0 {
		goto m
	}
	v = c + k
	l = i + c<<2
	n = u
	w = k
n:
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	x = n + e
	y = w - 1
	if y != 0 {
		l = l + 4
		n = x
		w = y
		goto n
	}
	z = v
	A = x
	o = v
	B = b & -4
o:
	if uint32(b) < 4 {
		f = z
		goto b
	}
	d = i + o<<2
	p = A
	C = 0 - o
	D = B
p:
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	q = 4
	E = p + e
	*(*int32)(unsafe.Add(a, uint32(d+q))) = E
	F = E + e
	*(*int32)(unsafe.Add(a, uint32(d+8))) = F
	G = F + e
	*(*int32)(unsafe.Add(a, uint32(d+12))) = G
	H = C - q
	I = D - q
	if I != 0 {
		d = d + 16
		p = G + e
		C = H
		D = I
		goto p
	}
	f = 0 - H
b:
	if uint32(f) < uint32(l3) {
		c = f
		j = b
		goto j
	}
	goto i
k:
	b = j
	goto l
m:
	z = c
	A = u
	o = c
	B = b
	goto o
}
func Fn22797(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, b, e, p, f, J, K, L, g, h, i, N, O, P, q, Q int32
	var R, c, j, k, r, d, S, s, l, T, U, V, W, X, Y, Z int32
	var aa, ab, t, u, v, w, x, y, z, A, n, B, C, D, E, F int32
	var G, H, I int32
	o = 0
	if l3 <= o {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if p != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
a:
	return
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+28))
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	K = *(*int32)(unsafe.Add(a, uint32(f)+4))
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	g = e
	h = o
g:
	i = g << 6
	N = *(*int32)(unsafe.Add(a, uint32(b)+64))
	O = *(*int32)(unsafe.Add(a, uint32(b)+60))
	P = *(*int32)(unsafe.Add(a, uint32(b)+56))
	q = h << 2
	Q = *(*int32)(unsafe.Add(a, uint32(l2+q)))
	R = *(*int32)(unsafe.Add(a, uint32(q+l1)))
	c = R
	j = Q
	k = 0
	r = p
h:
	d = 1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c+d))))
	s = 2
	l = k << (uint(s) % 32)
	T = *(*int32)(unsafe.Add(a, uint32(O+i+l)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(S+(K+T)))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	W = *(*int32)(unsafe.Add(a, uint32(l+(P+i))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(V+(L+W)))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c+s))))
	Z = *(*int32)(unsafe.Add(a, uint32(l+(i+N))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Y+(J+Z)))))
	ab = U + X + aa
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(ab)
	t = r - d
	if t != 0 {
		c = c + 3
		j = j + d
		k = (k + d) & 15
		r = t
		goto h
	}
	u = 1
	v = (g + u) & 15
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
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
	n = y ^ A
	B = z - A
	if B != 0 {
		y = n
		z = B
		goto i
	}
	if x == 0 {
		I = n
		goto f
	}
	C = n
	goto d
}
func Fn22897(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, F, b, G, H, I, J, p, q, K, L, N, O, P, r, Q int32
	var s, d, c, f, t, g, h, i, j, u, k, v, l, w, x, y int32
	var z, e, A, B, C, D, R, E, n, S, T, U int32
	o = 0
	F = m.G0
	b = F - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+136))
	I = m.T0[H].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	p = o - I
	q = l1 + p
	*(*int32)(unsafe.Add(a, uint32(b+8))) = q
	if base.B2i32(p < 0)^base.B2i32(q < l1) == 0 {
		goto b
	}
c:
	m.G0 = b + 16
	return
a:
	return
b:
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if L&8 != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = K
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	if r == 127 {
		goto f
	}
	n = r
g:
	*(*uint8)(unsafe.Add(a, uint32(l0)+119)) = uint8(n)
	S = n + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(S)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	U = T & 244
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(U)
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+128))
	m.T0[O].(func(*base.Module, int32, int32))(m, l0, b+12)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto e
f:
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(Q)
	s = o
h:
	d = int32(*(*int8)(unsafe.Add(a, uint32(l0)+124)))
	c = 0
	f = 127
	t = -1
i:
	g = l0 + c
	h = int32(*(*int8)(unsafe.Add(a, uint32(g+102))))
	i = int32(*(*int8)(unsafe.Add(a, uint32(g+101))))
	j = int32(*(*int8)(unsafe.Add(a, uint32(g+100))))
	u = base.B2i32(d < j) & base.B2i32(j < f)
	if u != 0 {
		goto j
	}
	k = f
k:
	v = base.B2i32(d < i) & base.B2i32(i < k)
	if v != 0 {
		goto l
	}
	l = k
m:
	w = base.B2i32(d < h) & base.B2i32(h < l)
	if w != 0 {
		goto n
	}
	x = l
o:
	if u != 0 {
		goto p
	}
	y = t
q:
	if v != 0 {
		goto r
	}
	z = y
s:
	if w != 0 {
		goto t
	}
	e = z
u:
	A = c + 3
	if A != 24 {
		c = A
		f = x
		t = e
		goto i
	}
	if e < 0 {
		E = d
		goto v
	}
	B = 1
	C = d + B
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(e+(l0+100)))) = uint8(C)
	D = s + B
	if D != 24 {
		s = D
		goto h
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	E = R
v:
	n = E + 1
	goto g
j:
	k = j
	goto k
l:
	l = i
	goto m
n:
	x = h
	goto o
p:
	y = c
	goto q
r:
	z = c + 1
	goto s
t:
	e = c + 2
	goto u
}
func Fn23201(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, q, r, j, e, D, k, l, E, s, F, G, H, f, t, d int32
	var u, b, I, n, g, J, v, K, w, c, L, o, x, N, y, O int32
	var P, Q, z, R, A, B, S, T, U, V, W, X, i, C, p int32
	_, _, _, _, _ = G, P, S, U, W
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if q&1 != 0 {
		goto f
	}
	r = q & 30
g:
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(r)
	j = l0 + 4
	e = j + h<<6
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	k = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if k < 0 {
		goto h
	}
	l = k >> 5
i:
	if l == 0 {
		f = h
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if k&2 != 0 {
		goto j
	}
	s = E
k:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if F != 39 {
		f = h
		goto c
	}
	G = Fn26753(m, l1, e, 0, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = h + 1
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+3204))
	if t <= f {
		p = f
		goto d
	}
	d = f
	u = t
l:
	b = j + d<<6
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if n < 0 {
		goto m
	}
	g = n >> 5
n:
	if g == 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if n&2 != 0 {
		goto o
	}
	v = J
p:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if K != 39 {
		goto e
	}
	w = d + 1
	if u <= w {
		goto b
	}
	c = j + w<<6
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if o < 0 {
		goto q
	}
	x = o >> 5
r:
	if x == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if o&2 != 0 {
		goto s
	}
	y = N
t:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if O != 39 {
		goto b
	}
	P = Fn26753(m, l1, b, 0, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	z = 0
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if A < z {
		goto u
	}
	B = A >> 5
v:
	S = Fn26753(m, l1, c, z, B)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	i = d + 2
w:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+3204))
	if i < C {
		d = i
		u = C
		goto l
	}
	p = i
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
	return
f:
	r = 2
	goto g
h:
	l = D
	goto i
j:
	s = e + 6
	goto k
a:
	return
b:
	W = Fn26753(m, l1, b, 0, g)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	p = d
	goto d
e:
	U = Fn26753(m, l1, b, 0, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	i = d + 1
	goto w
m:
	g = I
	goto n
o:
	v = b + 6
	goto p
q:
	x = L
	goto r
s:
	y = c + 6
	goto t
u:
	B = R
	goto v
}
func Fn23437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var p, b, q, i, r, j, c, d, e, k, s, f, g, h, t, l int32
	var n, u, o, v int32
	p = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < p {
		o = -1
		goto e
	}
	if base.B2i32(4294967264 < uint32(l3-32))&base.B2i32(4294967284 <= uint32(l2-13)) == 0 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q < 2 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(i+b<<2-4)))
	if r != -2147483391 {
		goto a
	}
	if b <= 0 {
		goto a
	}
	j = 0
	c = i
	d = j
h:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == 0 {
		goto f
	}
	if base.B2i32(-32769 < l1) == 0 {
		goto i
	}
	if 32767 < l1 {
		goto b
	}
	if e <= l2<<8|l1<<16|l3 {
		goto b
	}
f:
	k = d - 1
	if j-b != k {
		c = c + 4
		d = k
		goto h
	}
a:
	if 0 < b {
		goto j
	}
k:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	return u
b:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	return v - d
e:
	return o
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	return -1
i:
	if e != -2147483391 {
		goto f
	}
	goto b
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = s + b<<2 - 4
	g = b + 1
l:
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	if h == 0 {
		goto c
	}
	if base.B2i32(-32769 < l1) == 0 {
		goto m
	}
	if 32767 < l1 {
		goto d
	}
	if l2<<8|l1<<16|l3 < h {
		goto c
	}
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = t + g - 2
	goto e
c:
	l = 1
	n = g - l
	if uint32(l) < uint32(n) {
		f = f - 4
		g = n
		goto l
	}
	goto k
m:
	if h != -2147483391 {
		goto c
	}
	goto d
	goto d
}
func Fn23651(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, d, o, e, p, f, g, q, h, r, i, s, j, t, u, k int32
	var v, w, l, x, y, z, A, B, b, c, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R int32
	var S, T, U, V int64
	_, _, _, _, _, _ = v, F, H, J, L, O
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n
	S = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = S
	d = 16
	Fn23496(m, l0+d, l1+d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 28
	Fn23496(m, l0+e, l1+e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 40
	base.MemoryCopy(m, l0+f, l1+f, int32(69))
	g = 112
	Fn23920(m, l0+g, l1+g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(l1)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = U
	h = 136
	Fn23810(m, l0+h, l1+h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 148
	Fn23927(m, l0+i, l1+i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = 160
	Fn23927(m, l0+j, l1+j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = u
	V = *(*int64)(unsafe.Add(a, uint32(l1)+172))
	*(*int64)(unsafe.Add(a, uint32(l0)+172)) = V
	k = 184
	v = Fn25598(m, l0+k, l1+k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if l != 0 {
		goto c
	}
d:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+224))
	if A != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+224)) = 0
f:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if b != 0 {
		goto g
	}
h:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+236))
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = R
	*(*int32)(unsafe.Add(a, uint32(l1)+236)) = 0
	return
a:
	return
c:
	x = Fn23650(m, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn24939(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = -2147483648
	B = *(*int32)(unsafe.Add(a, uint32(l1)+224))
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = B
	*(*int64)(unsafe.Add(a, uint32(l1)+224)) = 0
	goto f
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+2388))
	if c != 0 {
		goto i
	}
b:
	F = Fn23117(m, b+268)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 23912400
	H = Fn26714(m, b+200)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = Fn26714(m, b+136)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn26714(m, b+72)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn26714(m, b+8)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn24939(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto h
i:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	m.T0[D].(func(*base.Module, int32))(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23667(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, F, G, h, l, n, o, H, i, c, p, e, q, r, s, t int32
	var I, J, f, u, g, v, w, x, y, z, b, A, K, L, B, N int32
	var C, O, P, D, E, j, Q, R, d int32
	k = 0
	F = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Fn24939(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h == -1 {
		d = k
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l <= 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, _consts[180]))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = H
	c = k
	p = l
f:
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	r = 0
	if base.B2i32(q < r)&base.B2i32(r < o) != 0 {
		b = c
		goto b
	}
	s = 0
	if base.B2i32(o < s)&base.B2i32(s < q) != 0 {
		b = c
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if t != h {
		b = c
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(n+t<<2)))
	J = *(*int32)(unsafe.Add(a, uint32(n+h<<2)))
	if I != J {
		b = c
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	u = base.B2i32(uint32(f+51) < 4294967288)
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = base.B2i32(uint32(g+59) < 8)
	if u|v != 0 {
		goto g
	}
	w = c
h:
	if uint32(f+51) < 4294967288 {
		goto i
	}
	x = f*3 + 180
j:
	if uint32(g+59) < 8 {
		goto k
	}
	y = g - 30
l:
	if u&v|base.B2i32(x != y) != 0 {
		goto m
	}
	z = w
n:
	b = z
b:
	A = p - 1
	if A != 0 {
		i = i + 4
		c = b
		p = A
		goto f
	}
	if b == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K + L
	return 0
c:
	return 0
a:
	return d
d:
	B = 0
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	if B < N {
		d = B
		goto a
	}
	C = l0 + 4
	O = Fn23500(m, C, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	if O != 0 {
		goto e
	}
	if 0 < D {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	return 0
g:
	w = e
	goto h
i:
	x = f - 30
	goto j
k:
	y = g*3 + 180
	goto l
m:
	z = c
	goto n
e:
	E = 0
	if E < D {
		d = E
		goto a
	}
	j = 1
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if Q < 2 {
		d = j
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if R != 0 {
		d = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	d = j
	goto a
}
func Fn24142(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, I, F, b, J, K, L, v, w, N, O, P, Q, R, S, T int32
	var G, U, x, V, y, W, e, z, X, f, g, A, Y, h, i, j int32
	var B, Z, k, l, n, C, aa, o, p, q, D, ab, r, s, t, E int32
	var ac, u, d, c, ad int32
	var ae, af float64
	H = m.G0
	m.G0 = H - 32
	I = m.G0
	if I < 0 {
		goto j
	}
	F = 1
	if l0 == l1 {
		d = F
		goto b
	}
	b = Fn12170(m, l1, 23940660, 23921916, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto i
	}
	if b == 0 {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	L = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if K == L {
		d = F
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+100))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if w == 0 {
		goto l
	}
	if v == 0 {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	P = m.T0[O].(func(*base.Module, int32, int32) int32)(m, w, v)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto i
	}
	if P == 0 {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if R == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	T = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if S != T {
		goto o
	}
	ae = *(*float64)(unsafe.Add(a, uint32(l0)+104))
	af = *(*float64)(unsafe.Add(a, uint32(b)+104))
	if base.F64_eq(ae, af) != 0 {
		goto c
	}
	c = 0
a:
	ad = m.G0
	m.G0 = ad + 32
	return c
j:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = d
	goto a
i:
	return 0
k:
	c = 0
	goto a
c:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+88)))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(b)+88)))
	if G != U {
		goto p
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+68)))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(b)+68)))
	if x != V {
		goto q
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+70)))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(b)+70)))
	if y != W {
		goto r
	}
	e = 0
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+72)))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(b)+72)))
	if z != X {
		d = e
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f|g == 0 {
		h = 1
		goto d
	}
	A = 0
	if base.B2i32(f != A)^base.B2i32(g != A) != 0 {
		h = A
		goto d
	}
	if f == g {
		h = 1
		goto d
	}
	Y = Fn28009(m, f, g, base.I32_extend16_s(x)<<3)
	a = m.M
	h = base.B2i32(Y == 0)
d:
	if h == 0 {
		d = e
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	j = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i|j == 0 {
		k = 1
		goto e
	}
	B = 0
	if base.B2i32(i != B)^base.B2i32(j != B) != 0 {
		k = B
		goto e
	}
	if i == j {
		k = 1
		goto e
	}
	Z = Fn28009(m, i, j, base.I32_extend16_s(y)<<2)
	a = m.M
	k = base.B2i32(Z == 0)
e:
	if k == 0 {
		d = e
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	n = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if l|n == 0 {
		o = 1
		goto f
	}
	C = 0
	if base.B2i32(l != C)^base.B2i32(n != C) != 0 {
		o = C
		goto f
	}
	if l == n {
		o = 1
		goto f
	}
	aa = Fn28009(m, l, n, base.I32_extend16_s(z)<<3)
	a = m.M
	o = base.B2i32(aa == 0)
f:
	if o == 0 {
		d = e
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	q = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if p|q == 0 {
		r = 1
		goto g
	}
	D = 0
	if base.B2i32(p != D)^base.B2i32(q != D) != 0 {
		r = D
		goto g
	}
	if p == q {
		r = 1
		goto g
	}
	ab = Fn28009(m, p, q, base.I32_extend16_s(G)<<3)
	a = m.M
	r = base.B2i32(ab == 0)
g:
	if r == 0 {
		d = e
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if s|t == 0 {
		u = 1
		goto h
	}
	E = 0
	if base.B2i32(s != E)^base.B2i32(t != E) != 0 {
		u = E
		goto h
	}
	if s == t {
		u = 1
		goto h
	}
	ac = Fn28009(m, s, t, base.I32_extend16_s(x+y+z))
	a = m.M
	u = base.B2i32(ac == 0)
h:
	d = u
	goto b
l:
	if v == 0 {
		goto c
	}
	c = 0
	goto a
m:
	c = 0
	goto a
n:
	c = 0
	goto a
o:
	c = 0
	goto a
p:
	c = 0
	goto a
q:
	c = 0
	goto a
r:
	c = 0
	goto a
}
func Fn24403(m *base.Module, l0 int32) int32 {
	a := m.M
	var I, b, c, J, h, K, e, o, p, q, L, r, N, s, i, O int32
	var j, t, P, u, Q, R, v, S, w, T, U, V, W, X, Y, d int32
	var Z, k, aa, f, x, y, z, ab, A, B, ac, C, l, ad, n, D int32
	var ae, E, af, ag, F, ah, g, ai, aj, ak, G, H int32
	_, _, _ = T, W, ai
	I = m.G0
	b = I - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 23934310
	c = b + 32
	J = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(J)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24309316
	h = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if h == 0 {
		goto e
	}
	e = Fn26959(m, h)
	a = m.M
	o = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if e <= 1023 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	p = o | -32
g:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e + 1
h:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if q&1 != 0 {
		goto i
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if r&1 != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = base.I32_extend16_s(q)
	if s < 0 {
		goto j
	}
	i = s >> 5
k:
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = base.I32_extend16_s(r)
	if j < 0 {
		goto l
	}
	t = j >> 5
m:
	if i != t {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if j&2 != 0 {
		goto n
	}
	u = P
o:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if R&2 != 0 {
		goto p
	}
	v = Q
q:
	S = Fn28009(m, v, u, i<<1)
	a = m.M
	w = base.B2i32(base.B2i32(S == 0) != 0)
r:
	T = Fn26714(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	if w&1 == 0 {
		goto d
	}
	H = 17
s:
	m.G0 = b + 96
	return H
e:
	K = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(K)
	goto h
f:
	p = o&31 | e<<5
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 23934104
	d = b + 32
	Z = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(Z)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24309316
	k = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if k == 0 {
		goto t
	}
	f = Fn26959(m, k)
	a = m.M
	x = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if f <= 1023 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	y = x | -32
v:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = k
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f + 1
w:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if z&1 != 0 {
		goto x
	}
	A = 0
	B = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if B&1 != 0 {
		g = A
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = base.I32_extend16_s(z)
	if C < 0 {
		goto y
	}
	l = C >> 5
z:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = base.I32_extend16_s(B)
	if n < 0 {
		goto A
	}
	D = n >> 5
B:
	if l != D {
		g = A
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if n&2 != 0 {
		goto C
	}
	E = ae
D:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if ag&2 != 0 {
		goto E
	}
	F = af
F:
	ah = Fn28009(m, F, E, l<<1)
	a = m.M
	g = base.B2i32(base.B2i32(ah == 0) != 0)
b:
	ai = Fn26714(m, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak
	if g&1 != 0 {
		goto G
	}
	G = -1
H:
	H = G
	goto s
c:
	W = Fn26714(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Y
	goto d
i:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	w = L
	goto r
j:
	i = N
	goto k
l:
	t = O
	goto m
n:
	u = b + 38
	goto o
p:
	v = l0 + 6
	goto q
a:
	return 0
t:
	aa = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(aa)
	goto w
u:
	y = x&31 | f<<5
	goto v
x:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	g = ab
	goto b
y:
	l = ac
	goto z
A:
	D = ad
	goto B
C:
	E = b + 38
	goto D
E:
	F = l0 + 6
	goto F
G:
	G = 16
	goto H
}
func Fn24638(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) int32 {
	a := m.M
	var d, s, b, t, u, v, w, x, y, z, A, B, C, g, h, i int32
	var j, D, E, F, G, H, I, k, l, J, K, L, N, n, O, o int32
	var p, P, Q, R, S, c int32
	var q, e, f, T, r float64
	d = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
	if t == d {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn26561(m, 25706724)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+116)))
	if v != 0 {
		goto g
	}
	Fn24639(m, l0, b+28)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	z = *(*int32)(unsafe.Add(a, _consts[181]))
	Fn27846(m, z)
	a = m.M
	if 0 < y {
		c = d
		goto b
	}
h:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	q = *(*float64)(unsafe.Add(a, uint32(A)+8))
	if base.F64_lt(l1, q) == 0 {
		goto i
	}
j:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	Fn24984(m, l3, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	g = l0 + 132
	h = l0 + 128
	i = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	D = *(*int32)(unsafe.Add(a, uint32(j)+68))
	E = *(*int32)(unsafe.Add(a, uint32(j)+72))
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+36))
	H = m.T0[G].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, i, l1, D, E, l2, b+16)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	J = *(*int32)(unsafe.Add(a, uint32(l)+68))
	K = *(*int32)(unsafe.Add(a, uint32(l)+72))
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+36))
	n = m.T0[N].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, k, l1, J, K, l2, b+8)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if H != 0 {
		goto k
	}
	if n != 0 {
		goto l
	}
	c = 0
b:
	m.G0 = b + 32
	return c
a:
	return 0
g:
	w = *(*int32)(unsafe.Add(a, _consts[181]))
	Fn27846(m, w)
	a = m.M
	goto h
i:
	if l2 == 0 {
		goto c
	}
	if base.F64_ne(l1, q) != 0 {
		goto c
	}
	goto j
d:
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn24985(m, l3, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn24986(m, l3, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = 1
	goto b
e:
	*(*float64)(unsafe.Add(a, uint32(l3)+8)) = r
	o = h
	p = g
	goto d
l:
	T = *(*float64)(unsafe.Add(a, uint32(b)+8))
	r = T
	goto e
m:
	if base.F64_gt(e, f) != 0 {
		r = f
		goto e
	}
	c = 0
	goto b
k:
	e = *(*float64)(unsafe.Add(a, uint32(b)+16))
	if n != 0 {
		goto n
	}
f:
	*(*float64)(unsafe.Add(a, uint32(l3)+8)) = e
	o = g
	p = h
	goto d
n:
	f = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if base.F64_lt(e, f) == 0 {
		goto m
	}
	goto f
	goto f
}
func Fn24714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, Y, g, Z, z, A, aa, q, B, C, D, r, s, E, ab, F int32
	var c, t, ac, G, H, h, e, ad, u, ae, I, i, af, J, v, ag int32
	var K, j, w, L, N, ah, k, O, P, Q, l, ai, R, n, aj, S int32
	var T, f, o, ak, x, U, al, V, am, b, d, an, ao, W, ap, y int32
	var X int32
	_ = an
	p = 0
	Y = m.G0
	g = Y - 16
	m.G0 = g
	Z = *(*int32)(unsafe.Add(a, uint32(l4)))
	if p < Z {
		goto b
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if z&1 != 0 {
		goto d
	}
	A = z & 30
e:
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(A)
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if q < 0 {
		goto f
	}
	B = q >> 5
g:
	if B <= 0 {
		goto b
	}
	C = 6
	D = q
	r = 1
	s = p
	E = p
h:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if D&2 != 0 {
		goto i
	}
	F = ab
j:
	c = int32(*(*uint16)(unsafe.Add(a, uint32(F+s))))
	if r&1 != 0 {
		goto k
	}
	t = c
l:
	ac = base.B2i32(c == 39)
	G = r ^ 1
	H = ac & G
	if c == 39 {
		b = H
		d = t
		goto a
	}
	if G&1 != 0 {
		b = H
		d = t
		goto a
	}
	h = 1
	e = c & 65535
	if 127 < uint32(e) {
		goto m
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[182]))))
	if ad == 0 {
		goto n
	}
	u = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	I = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if I < u {
		goto o
	}
	i = I >> 5
p:
	af = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if J&2 != 0 {
		goto q
	}
	v = af
r:
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	K = base.I32_extend16_s(J)
	if K < 0 {
		goto s
	}
	j = K >> 5
t:
	if u < j {
		goto u
	}
	w = j
v:
	L = v + w<<1
	N = 0
	ah = m.G0
	k = ah - 16
	m.G0 = k
	*(*uint16)(unsafe.Add(a, uint32(k)+14)) = uint16(e)
	O = j - w
	if i < O {
		goto w
	}
	P = O
x:
	Q = 0
	if Q <= i {
		goto y
	}
	l = Q
z:
	if l <= 0 {
		f = N
		goto c
	}
	if e&63488 == 55296 {
		goto A
	}
	R = l << 1
	n = L
B:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if e == aj {
		goto C
	}
	S = 2
	T = R - S
	if T != 0 {
		R = T
		n = n + S
		goto B
	}
	f = N
c:
	m.G0 = k + 16
	if f != 0 {
		goto D
	}
	o = -1
E:
	if o == -1 {
		goto F
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	x = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if x < 0 {
		goto G
	}
	U = x >> 5
H:
	if uint32(U) <= uint32(o) {
		b = h
		d = 65535
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if x&2 != 0 {
		goto I
	}
	V = al
J:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(o<<1+V))))
	b = h
	d = am
a:
	*(*uint16)(unsafe.Add(a, uint32(g)+14)) = uint16(d)
	an = Fn26695(m, l1, g+14, 0, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto K
	}
	W = E + 1
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if y < 0 {
		goto L
	}
	X = y >> 5
M:
	if W < X {
		D = y
		r = b
		s = s + 2
		E = W
		goto h
	}
	if b != 0 {
		goto b
	}
F:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
b:
	m.G0 = g + 16
	return
d:
	A = 2
	goto e
f:
	B = aa
	goto g
i:
	F = l0 + C
	goto j
k:
	t = 39
	goto l
m:
	b = h
	d = c
	goto a
n:
	b = h
	d = c
	goto a
o:
	i = ae
	goto p
q:
	v = l2 + 6
	goto r
s:
	j = ag
	goto t
u:
	w = u
	goto v
w:
	P = i
	goto x
y:
	l = P
	goto z
A:
	ai = Fn26957(m, L, l, k+14, 1)
	a = m.M
	f = ai
	goto c
C:
	f = n
	goto c
D:
	o = (f - v) >> 1
	goto E
G:
	U = ak
	goto H
I:
	V = l3 + C
	goto J
K:
	return
L:
	X = ap
	goto M
}
func Fn25148(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, e, h, c, d, f, i, n, z, o, p, A, q, j, B, r int32
	var s, t, u, v, w, g, C, x, b, y, D, k int32
	l = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(e+h))))
	if uint32(c) < 204 {
		k = l
		goto b
	}
	if c != 234 {
		goto c
	}
d:
	d = 65533
	f = h + 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if f == i {
		b = d
		goto a
	}
	if 224 <= uint32(c) {
		goto e
	}
	w = f
	g = c & 31
f:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(w+e))))
	x = C ^ -128
	if 63 < uint32(x&255) {
		b = d
		goto a
	}
	if 1023 < uint32(g) {
		goto g
	}
	if uint32(g) < 12 {
		goto h
	}
	b = x&255 | g<<6
a:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b)>>5))+uint32(_consts[183]))))
	if y == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(y<<2)+uint32(_consts[184])))
	k = int32(uint32(D)>>(uint(b)%32)) & 1
b:
	return k
c:
	if uint32((c+28)&255) < 10 {
		k = l
		goto b
	}
	goto d
e:
	if uint32(c) <= 239 {
		goto j
	}
	if 244 < uint32(c) {
		b = d
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f+e))))
	A = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(p)>>4))+uint32(_consts[185]))))
	q = c - 240
	if int32(uint32(A)>>(uint(q)%32))&1 == 0 {
		b = d
		goto a
	}
	j = h + 2
	if j == i {
		b = d
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j+e))))
	r = B ^ -128
	if 63 < uint32(r&255) {
		b = d
		goto a
	}
	s = r
	t = j
	u = p&63 | q<<6
k:
	v = t + 1
	if v == i {
		b = d
		goto a
	}
	w = v
	g = s&255 | u<<6
	goto f
j:
	n = c & 15
	z = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[186]))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f+e))))
	if int32(uint32(z)>>(uint(int32(uint32(o)>>5))%32))&1 == 0 {
		b = d
		goto a
	}
	s = o & 63
	t = f
	u = n
	goto k
g:
	b = int32(uint32(g)>>4) + 55232
	goto a
h:
	return 0
i:
	return 0
}
func Fn25216(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, u, b, i, v, w, x, c, j, y, k, l, z, A, B, C int32
	var D, d, n, o, e, p, E, F, q, r, f, G, H, I, J, K int32
	var L, N, s, O, g, t, P, Q, R, S, T, U, V, W, X int32
	_, _, _, _ = B, R, U, W
	h = 0
	u = m.G0
	b = u - 144
	m.G0 = b
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if i&1 != 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = base.I32_extend16_s(i)
	if c < 0 {
		goto e
	}
	j = c >> 5
f:
	if j == 0 {
		goto b
	}
	y = c & 30
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(y)
b:
	k = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(k)
	l = 24309316
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	z = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if 0 < z {
		goto g
	}
h:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = int32(*(*int16)(unsafe.Add(a, uint32(l0)+16)))
	if d < 0 {
		goto i
	}
	n = d >> 5
j:
	if 0 < n {
		goto k
	}
l:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if 0 < P {
		goto m
	}
c:
	Fn27033(m, l1, -1, 1, l2, b+12)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn26714(m, b+12)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn26714(m, b+76)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.G0 = b + 144
	return l1
d:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if v&1 != 0 {
		goto n
	}
o:
	goto b
n:
	w = 2
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(w)
	goto o
e:
	j = x
	goto f
g:
	A = 40
	*(*uint16)(unsafe.Add(a, uint32(b)+142)) = uint16(A)
	B = Fn26695(m, l1, b+142, 0, 1)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto h
	}
a:
	return 0
i:
	n = D
	goto j
k:
	o = d
	e = h
	p = h
p:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o&2 != 0 {
		goto q
	}
	q = F
r:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(q+e))))
	f = Fn25190(m, E, r)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if f == 0 {
		goto s
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	K = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, f, b+76, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn27034(m, l1, K, l2, b+12)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
t:
	s = p + 1
	O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = int32(*(*int16)(unsafe.Add(a, uint32(l0)+16)))
	if g < 0 {
		goto u
	}
	t = g >> 5
v:
	if s < t {
		o = g
		e = e + 2
		p = s
		goto p
	}
	goto l
q:
	q = l0 + 18
	goto r
s:
	Fn27033(m, l1, r, 0, l2, b+12)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto t
u:
	t = O
	goto v
m:
	Q = 41
	*(*uint16)(unsafe.Add(a, uint32(b)+142)) = uint16(Q)
	R = Fn26695(m, l1, b+142, 0, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn25386(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, K, c, L, N, d, O, o, p, P, Q, R, i, S, e, T int32
	var U, q, r, s, t, u, v, w, V, x, f, j, W, y, g, z int32
	var A, X, Y, Z, B, C, D, E, h, aa, ab, F, k, G, ac, ad int32
	var l, b, ae, af, H, I, J, ag int32
	_ = aa
	n = 0
	if l2 == n {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < K {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if c < L {
		goto g
	}
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
a:
	return 0
f:
	return 0
g:
	N = m.G0
	d = N - 16
	m.G0 = d
	Fn26561(m, 25707988)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	p = *(*int32)(unsafe.Add(a, _consts[187]))
	if p == o {
		goto h
	}
	i = p
i:
	S = m.G0
	e = S - 16
	m.G0 = e
	if 0 <= c {
		goto j
	}
k:
	q = 0
l:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = -1
	r = q + 1
m:
	s = *(*int32)(unsafe.Add(a, uint32(i)+140))
	t = e + 12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = u + 1
	w = *(*int32)(unsafe.Add(a, uint32(s)+28))
	if w <= v {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(s)))
	x = 12
	f = V + u*x + x
	j = v
o:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 <= W {
		goto p
	}
	y = j + 1
	if y < w {
		f = f + 12
		j = y
		goto o
	}
	g = 0
c:
	if g != 0 {
		goto q
	}
	A = 25707904
	X = int32(*(*uint8)(unsafe.Add(a, _consts[188])))
	if X != 0 {
		l = A
		goto d
	}
	Y = 2
	*(*uint16)(unsafe.Add(a, _consts[189])) = uint16(Y)
	*(*int32)(unsafe.Add(a, _consts[190])) = 24309316
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[191])))
	if Z != 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, _consts[192]))
	if B == 0 {
		goto r
	}
	D = B
s:
	E = *(*int32)(unsafe.Add(a, _consts[193]))
	if E == 32 {
		goto t
	}
	F = D
	k = E
u:
	*(*int32)(unsafe.Add(a, _consts[193])) = k + 1
	G = F + k<<2
	*(*int32)(unsafe.Add(a, uint32(G+132))) = 0
	*(*int32)(unsafe.Add(a, uint32(G+4))) = 17325
e:
	ac = 1
	*(*uint8)(unsafe.Add(a, _consts[188])) = uint8(ac)
	l = A
d:
	m.G0 = e + 16
	b = l
v:
	ae = *(*int32)(unsafe.Add(a, _consts[194]))
	Fn27846(m, ae)
	a = m.M
	m.G0 = d + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c + 1
	if l1 != 0 {
		goto w
	}
x:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if J&17 != 0 {
		goto a
	}
	if J&2 != 0 {
		goto y
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+16))
	return ag
b:
	return 0
h:
	P = Fn25376(m, d+12)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P == 0 {
		b = n
		goto v
	}
	R = *(*int32)(unsafe.Add(a, _consts[187]))
	i = R
	goto i
j:
	T = *(*int32)(unsafe.Add(a, uint32(i)+140))
	U = *(*int32)(unsafe.Add(a, uint32(T)+24))
	if c < U {
		q = c
		goto l
	}
	goto k
z:
	ad = *(*int32)(unsafe.Add(a, uint32(g)+8))
	l = ad
	goto d
n:
	g = 0
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(t))) = j
	g = f
	goto c
q:
	z = r - 1
	if 0 < z {
		r = z
		goto m
	}
	goto z
r:
	C = 25711612
	*(*int32)(unsafe.Add(a, _consts[192])) = C
	D = C
	goto s
t:
	h = Fn28046(m, 260, 1)
	a = m.M
	if h == 0 {
		goto e
	}
	aa = 25711600
	ab = *(*int32)(unsafe.Add(a, _consts[192]))
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	*(*int32)(unsafe.Add(a, _consts[192])) = h
	F = h
	k = 0
	goto u
w:
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if H < 0 {
		goto A
	}
	I = H >> 5
B:
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	goto x
A:
	I = af
	goto B
y:
	return b + 6
}
func Fn25402(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, u, h, v, w, x, y, z, i, A, B, c, b, C, j, D int32
	var E, F, G, k, H, I, J, K, e, L, p, f, N, O, P, Q int32
	var R, S, T, U, l, d, V, W, g, X, Y, Z, aa, q, r, s int32
	var t, ab, ac, ad, ae, af, ag, ah, n int32
	_, _, _ = I, Q, ae
	o = 0
	u = m.G0
	h = u - 48
	m.G0 = h
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o < v {
		n = o
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[195]))
	if w == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, _consts[195]))
	if x == 2 {
		goto e
	}
	y = Fn26563(m, 25708112)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto e
	}
	i = Fn25472(m, 192)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if i != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, _consts[196])) = i
	Fn26192(m, 2, 17423)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn26564(m, 25708112)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
e:
	U = *(*int32)(unsafe.Add(a, _consts[196]))
	if U == 0 {
		goto d
	}
	l = 0
	d = Fn25594(m, h+12, 9357320, l, l, l)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, _consts[196]))
	g = Fn25986(m, W, l0, l1, d, l2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < Y {
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	switch Z {
	case 0:
		s = 9357320
		goto f
	case 1:
		goto k
	case 2:
		goto l
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = h + 48
	return n
d:
	ag = Fn25404(m, l0, l1, l2)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		n = ag
		goto c
	}
a:
	return 0
i:
	B = m.G0
	c = B - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 23950556
	b = c + 16
	C = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309316
	j = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if j == 0 {
		goto m
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(j+28))))
	if E != 0 {
		goto n
	}
	G = 456
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(G)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 15
g:
	k = Fn25984(m, i, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = Fn26714(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(k))) = 23950412
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	e = Fn25472(m, 136)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if e != 0 {
		goto o
	}
p:
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+36))
	Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, k, e, c+16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.G0 = c + 80
	goto j
m:
	D = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(D)
	goto g
n:
	F = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(F)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	goto g
o:
	p = 0
	base.MemoryFill(m, e, p, int32(136))
	f = Fn25976(m, e, p)
	a = m.M
	N = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+76)) = uint16(N)
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(f))) = 24043680
	*(*int32)(unsafe.Add(a, uint32(f))) = 23950320
	goto p
b:
	ae = Fn25590(m, d)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	n = g
	goto c
h:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ab == 0 {
		goto b
	}
	Fn25597(m, g+4, d)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn25597(m, g+40, d)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
f:
	t = s
	goto h
k:
	s = d + 19
	goto f
l:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+28))
	q = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if q != 0 {
		goto q
	}
	r = 9357320
r:
	t = r
	goto h
q:
	r = q
	goto r
}
func Fn25468(m *base.Module, l0 int32, l1 int64, l2 int32) {
	a := m.M
	var v, w, x, f, y, z, A, B, C, D, c, E, F, G, g, H int32
	var h, i, I, J, K, L, N, O, P, Q, j, R, S, T, U, V int32
	var k, l, n, d, e, o, p, W, q, X, r, s, t int32
	var b, u int64
	if l1 < 0 {
		goto c
	}
	if l1 == 0 {
		goto d
	}
e:
	b = l1
	c = 0
f:
	if b == 0 {
		goto g
	}
	u = base.I64_div_s(b, int64(10))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	F = Fn25463(m, l0, E+2, 0, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F != 0 {
		goto h
	}
i:
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	if N <= 0 {
		b = u
		c = c - 1
		goto f
	}
a:
	return
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	l = k + c
	n = k - 1
	if n <= l {
		goto a
	}
	d = l
	e = n
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = o + d
	W = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	q = o + e
	X = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(W)
	r = 1
	s = d + r
	t = e - r
	if s < t {
		d = s
		e = t
		goto j
	}
	goto a
d:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	P = Fn25463(m, l0, O+2, 0, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = j + 1
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = 48
	*(*uint8)(unsafe.Add(a, uint32(j+R))) = uint8(S)
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(T+U))) = uint8(V)
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	w = Fn25463(m, l0, v+2, 0, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w != 0 {
		goto k
	}
l:
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	if D <= 0 {
		goto e
	}
	goto a
b:
	return
k:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f + 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = 45
	*(*uint8)(unsafe.Add(a, uint32(f+y))) = uint8(z)
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(A+B))) = uint8(C)
	goto l
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = g + 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = base.I32_wrap_i64(b - u*10)
	i = base.I32_extend8_s(h) >> 7
	I = h ^ i - i + 48
	*(*uint8)(unsafe.Add(a, uint32(g+H))) = uint8(I)
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(J+K))) = uint8(L)
	goto i
}
func Fn25527(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, q, b, r, f, s, t, u, g, v, w, c, x, h, y, z int32
	var A, i, B, j, C, d, D, k, E, F, G, e, H int32
	var l, n, o int64
	p = Fn28015(m, l0, 8969432)
	a = m.M
	if p == 0 {
		goto d
	}
	v = Fn28015(m, l0, 8772328)
	a = m.M
	if v == 0 {
		goto e
	}
	B = Fn28015(m, l0, 8772296)
	a = m.M
	if B != 0 {
		goto f
	}
	j = 0
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j < C {
		e = j
		goto c
	}
	d = Fn25472(m, 64)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = o
	k = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = o
	*(*int32)(unsafe.Add(a, uint32(d))) = 23951572
	Fn25526(m, d, 8772296, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn25687(m, d, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = F
c:
	*(*int32)(unsafe.Add(a, _consts[198])) = e
b:
	Fn26192(m, 14, 17503)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return
f:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q <= 0 {
		goto h
	}
	g = 0
i:
	*(*int32)(unsafe.Add(a, _consts[197])) = g
	goto b
h:
	b = Fn25472(m, 64)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if b == 0 {
		goto j
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = l
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = 23951572
	Fn25526(m, b, 8969432, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn25687(m, b, l1)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		g = t
		goto i
	}
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	*(*int32)(unsafe.Add(a, _consts[197])) = 0
	goto b
e:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w <= 0 {
		goto k
	}
	i = 0
l:
	*(*int32)(unsafe.Add(a, _consts[199])) = i
	goto b
k:
	c = Fn25472(m, 64)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c == 0 {
		goto m
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = n
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = 23951572
	Fn25526(m, c, 8772328, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn25687(m, c, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = z
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	*(*int32)(unsafe.Add(a, _consts[199])) = 0
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	e = 0
	goto c
}
func Fn25698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var C, b, D, E, q, F, k, f, G, r, H, I, s, J, t, l int32
	var K, L, N, u, v, O, P, Q, w, c, R, g, h, S, x, d int32
	var T, e, i, U, n, o, y, j, z, V, W, X, A, p, Y, Z int32
	var aa, ab int32
	var B int64
	_, _ = Y, aa
	C = m.G0
	b = C - 112
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < D {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if E&1 != 0 {
		goto f
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if q&17 != 0 {
		goto c
	}
	if l1 == l2 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	k = base.I32_extend16_s(q)
	if k&2 != 0 {
		goto g
	}
	f = F
h:
	if f != 0 {
		goto i
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
b:
	m.G0 = b + 112
	return l1
f:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto b
i:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	H = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+52)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 24309316
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = B
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(s)
	J = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k < s {
		goto j
	}
	t = k >> 5
k:
	if r < 0 {
		goto l
	}
	l = r >> 5
m:
	K = Fn25737(m, b+12, t+l, l4)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto n
	}
o:
	w = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if w != 0 {
		goto p
	}
q:
	W = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < W {
		goto r
	}
s:
	aa = Fn26714(m, b+48)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
g:
	f = l2 + 6
	goto h
j:
	t = J
	goto k
l:
	l = G
	goto m
a:
	return 0
n:
	N = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	u = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if u < 0 {
		goto t
	}
	v = u >> 5
u:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+76))
	m.T0[P].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, l0, f, f+v<<1, l3, b+48, b+12, l4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto o
t:
	v = N
	goto u
p:
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	R = *(*int32)(unsafe.Add(a, uint32(b)+28))
	g = (R - w) >> 1
	if g < -1 {
		goto d
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if h&16 == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = h & 2
	if x != 0 {
		goto v
	}
	d = S
w:
	if g == -1 {
		goto x
	}
	if g < d {
		goto y
	}
	y = d
z:
	j = y
A:
	if j <= 1023 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	z = h | -32
C:
	V = z & 65519
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(V)
d:
	goto q
v:
	d = 29
	goto w
x:
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if x != 0 {
		goto D
	}
	e = T
E:
	if d <= 0 {
		o = e
		goto e
	}
	i = e
F:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if U == 0 {
		o = i
		goto e
	}
	n = i + 2
	if uint32(n) < uint32(e+d<<1) {
		i = n
		goto F
	}
	o = n
e:
	j = (o - e) >> 1
	goto A
D:
	e = c + 6
	goto E
y:
	y = g
	goto z
B:
	z = h&31 | j<<5
	goto C
r:
	X = *(*int32)(unsafe.Add(a, uint32(b)+56))
	A = int32(*(*int16)(unsafe.Add(a, uint32(b)+52)))
	if A < 0 {
		goto G
	}
	p = A >> 5
H:
	Y = Fn26751(m, l1, l-p, 2147483647, b+48, 0, p)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto s
G:
	p = X
	goto H
}
func Fn25925(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, l, E, F, G, r, s, t, d, u, n, H, I, J, b, K int32
	var e, f, v, o, L, N, O, c, P, Q, R, S, T, U, w, V int32
	var x, W, y, g, h, z, X, Y, i, Z, aa, j, A, ab, ac, B int32
	var C, ad, p, ae, k, q int32
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = *(*int32)(unsafe.Add(a, uint32(D)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+112))
	G = *(*int32)(unsafe.Add(a, uint32(F)+24))
	r = G + 3
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = l - 1
	if s < t {
		goto g
	}
h:
	q = 0
b:
	return q
g:
	d = s
i:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = 0
	if d < n {
		b = n
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if H <= d {
		b = n
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(u)+12))
	J = *(*int32)(unsafe.Add(a, uint32(I+d<<2)))
	b = J
c:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = K + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = e
	if e < l {
		goto j
	}
	k = e
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	if k < t {
		d = k
		goto i
	}
	goto h
j:
	f = e
l:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = 0
	if f < o {
		c = o
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if L <= f {
		c = o
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(v)+12))
	O = *(*int32)(unsafe.Add(a, uint32(N+f<<2)))
	c = O
d:
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if P != Q {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if R != S {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+16))
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if T != U {
		goto a
	}
	if r <= 0 {
		q = 1
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+24))
	V = *(*int32)(unsafe.Add(a, uint32(w)+4))
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	W = *(*int32)(unsafe.Add(a, uint32(x)+4))
	y = 0
	g = y
	h = y
m:
	z = 0
	if g < W {
		goto n
	}
	i = z
o:
	if g < V {
		goto p
	}
	j = z
q:
	if i == j {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	if A != i {
		goto r
	}
f:
	if j == A {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if j != ac {
		goto a
	}
e:
	B = 1
	C = g + B
	if r != C {
		g = C
		h = h + 4
		goto m
	}
	q = B
	goto b
s:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = ae + 1
	goto k
a:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = ad + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = p
	if p < l {
		f = p
		goto l
	}
	goto s
n:
	X = *(*int32)(unsafe.Add(a, uint32(x)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(X+h)))
	i = Y
	goto o
p:
	Z = *(*int32)(unsafe.Add(a, uint32(w)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+h)))
	j = aa
	goto q
r:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i != ab {
		goto a
	}
	goto f
	goto f
}
func Fn25926(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, K, j, v, d, w, k, L, N, O, b, P, e, f, x, l int32
	var Q, R, S, c, T, n, o, y, U, z, A, B, V, C, g, p int32
	var q, W, D, X, E, r, s, F, G, H, t, I, J, h, i int32
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(K)+4))
	v = j - 1
	if v <= u {
		i = 0
		goto a
	}
	d = u
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = 0
	if d < k {
		b = k
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if L <= d {
		b = k
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(w)+12))
	O = *(*int32)(unsafe.Add(a, uint32(N+d<<2)))
	b = O
c:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = P + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = e
	if j <= e {
		h = e
		goto g
	}
	f = e
h:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = 0
	if f < l {
		c = l
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if Q <= f {
		c = l
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(x)+12))
	S = *(*int32)(unsafe.Add(a, uint32(R+f<<2)))
	c = S
d:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if n < 0 {
		goto i
	}
	o = n >> 5
j:
	if o <= 0 {
		i = 1
		goto a
	}
	y = 0
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	A = base.I32_extend16_s(z)
	if A < y {
		goto k
	}
	B = A >> 5
l:
	V = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if n&2 != 0 {
		goto m
	}
	C = V
n:
	g = y
	p = 0
o:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(g+C))))
	if uint32(p) < uint32(B) {
		goto p
	}
	E = 65535
q:
	r = E & 65535
	if q == r {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q != s {
		goto r
	}
e:
	if r == s {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if G == r {
		goto b
	}
	H = G
s:
	t = H + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = t
	if t < j {
		f = t
		goto h
	}
	h = s + 1
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	if h < v {
		d = h
		goto f
	}
	i = 0
a:
	return i
t:
	i = I
	goto a
i:
	o = T
	goto j
k:
	B = U
	goto l
m:
	C = b + 6
	goto n
b:
	I = 1
	J = p + I
	if o != J {
		g = g + 2
		p = J
		goto o
	}
	goto t
p:
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if z&2 != 0 {
		goto u
	}
	D = W
v:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(D+g))))
	E = X
	goto q
u:
	D = c + 6
	goto v
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if q != F {
		H = F
		goto s
	}
	goto e
	goto e
}
func Fn25927(m *base.Module, l0 int32) int32 {
	a := m.M
	var P, aC, d, b, aD, C, aE, aF, Q, R, S, T, aG, i, aH, j int32
	var U, aI, k, aJ, aK, aL, aM, aN, aO, V, aP, W, aQ, X, l, n int32
	var Y, aR, aS, o, aT, aU, p, Z, aV, aW, aa, ab, aX, D, aY, q int32
	var E, ac, r, ad, aZ, ae, f, a0, a1, a2, e, a3, a4, F, a5, a6 int32
	var a7, G, a8, a9, ba, H, bb, bc, bd, be, bf, af, bg, bh, bi, ag int32
	var h, ah, I, bj, bk, bl, J, ai, g, K, s, bm, bn, bo, t, aj int32
	var bp, bq, ak, al, am, an, c, br, L, bs, bt, ao, ap, aq, ar, bu int32
	var u, bv, v, as, bw, w, bx, by, bz, bA, bB, bC, at, bD, au, bE int32
	var av, x, y, aw, bF, bG, z, bH, bI, A, ax, bJ, bK, ay, az, bL int32
	var N, bM, B, O, aA int32
	var aB int64
	P = 0
	aC = m.G0
	d = aC - 32
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 3
	b = d + 24
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+112))
	Q = Fn25910(m, aF)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	S = C - 1
	if R < S {
		goto l
	}
m:
	E = 0
d:
	if E != 0 {
		goto n
	}
	aA = P
o:
	m.G0 = d + 32
	return aA
l:
	T = R
p:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = Fn27076(m, aG, T)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	j = aH + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if j < C {
		goto q
	}
	q = j
r:
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q < S {
		T = q
		goto p
	}
	goto m
q:
	U = j
s:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = Fn27076(m, aI, U)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aJ != aK {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aL != aM {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if aN != aO {
		goto a
	}
	if Q <= 0 {
		E = 1
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(V)+4))
	W = *(*int32)(unsafe.Add(a, uint32(i)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(W)+4))
	X = 0
	l = X
	n = X
t:
	Y = 0
	if l < aQ {
		goto u
	}
	o = Y
v:
	if l < aP {
		goto w
	}
	p = Y
x:
	if o == p {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if Z != o {
		goto y
	}
z:
	if p == Z {
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if p != aW {
		goto a
	}
e:
	aa = 1
	ab = l + aa
	if Q != ab {
		l = ab
		n = n + 4
		goto t
	}
	E = aa
	goto d
A:
	aY = *(*int32)(unsafe.Add(a, uint32(b)))
	q = aY + 1
	goto r
a:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	D = aX + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	if D < C {
		U = D
		goto s
	}
	goto A
u:
	aR = *(*int32)(unsafe.Add(a, uint32(W)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+n)))
	o = aS
	goto v
w:
	aT = *(*int32)(unsafe.Add(a, uint32(V)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+n)))
	p = aU
	goto x
y:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if o != aV {
		goto a
	}
	goto z
n:
	ac = P
B:
	aB = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aB
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aB
	r = 0
	ad = d + 8
	aZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if f < r {
		e = r
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if a0 <= f {
		e = r
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+f<<2)))
	e = a2
f:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn27077(m, a3, f)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	if e != 0 {
		goto C
	}
D:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	af = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+112))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+24))
	ag = bi + 3
	if 0 < af {
		goto E
	}
F:
	am = 1
	an = ac + am
	c = d + 24
	br = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = *(*int32)(unsafe.Add(a, uint32(br)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+112))
	ao = Fn25910(m, bt)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = L - am
	if ap < aq {
		goto G
	}
H:
	O = 0
g:
	if O != 0 {
		ac = an
		goto B
	}
	aA = an
	goto o
b:
	return 0
C:
	F = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if F != 0 {
		goto I
	}
J:
	G = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if G != 0 {
		goto K
	}
L:
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if H != 0 {
		goto M
	}
N:
	Fn24939(m, e)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	goto D
I:
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	m.T0[a6].(func(*base.Module, int32))(m, F)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	goto J
K:
	a8 = *(*int32)(unsafe.Add(a, uint32(G)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	m.T0[a9].(func(*base.Module, int32))(m, G)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	goto L
M:
	bb = *(*int32)(unsafe.Add(a, uint32(H)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	m.T0[bc].(func(*base.Module, int32))(m, H)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	goto N
E:
	h = r
O:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = 0
	if h < I {
		J = I
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if bj <= h {
		J = I
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+h<<2)))
	J = bl
h:
	if base.B2i32(ag <= 0) == 0 {
		goto P
	}
Q:
	al = h + 1
	if al != af {
		h = al
		goto O
	}
	goto F
P:
	ai = 0
	g = ai
	K = ai
R:
	s = *(*int32)(unsafe.Add(a, uint32(J)+24))
	bm = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if g < bm {
		goto S
	}
	t = 0
T:
	if t == f {
		goto U
	}
	aj = t - base.B2i32(f < t)
V:
	if g < 0 {
		goto i
	}
	bp = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if bp <= g {
		goto i
	}
	bq = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(bq+g<<2))) = aj
i:
	ak = g + 1
	if ag != ak {
		g = ak
		K = K + 4
		goto R
	}
	goto Q
S:
	bn = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+K)))
	t = bo
	goto T
U:
	aj = aZ
	goto V
G:
	ar = ap
W:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = Fn27076(m, bu, ar)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	v = bv + 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	if v < L {
		goto X
	}
	B = v
Y:
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B < aq {
		ar = B
		goto W
	}
	goto H
X:
	as = v
Z:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = Fn27076(m, bw, as)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(u)+4))
	by = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if bx != by {
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if bz != bA {
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if bB != bC {
		goto c
	}
	if ao <= 0 {
		O = 1
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(w)+24))
	bD = *(*int32)(unsafe.Add(a, uint32(at)+4))
	au = *(*int32)(unsafe.Add(a, uint32(u)+24))
	bE = *(*int32)(unsafe.Add(a, uint32(au)+4))
	av = 0
	x = av
	y = av
aa:
	aw = 0
	if x < bE {
		goto ab
	}
	z = aw
ac:
	if x < bD {
		goto ad
	}
	A = aw
ae:
	if z == A {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if ax != z {
		goto af
	}
k:
	if A == ax {
		goto j
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if A != bK {
		goto c
	}
j:
	ay = 1
	az = x + ay
	if ao != az {
		x = az
		y = y + 4
		goto aa
	}
	O = ay
	goto g
ag:
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	B = bM + 1
	goto Y
c:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = bL + 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = N
	if N < L {
		as = N
		goto Z
	}
	goto ag
ab:
	bF = *(*int32)(unsafe.Add(a, uint32(au)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(bF+y)))
	z = bG
	goto ac
ad:
	bH = *(*int32)(unsafe.Add(a, uint32(at)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(bH+y)))
	A = bI
	goto ae
af:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if z != bJ {
		goto c
	}
	goto k
	goto k
}
func Fn26069(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, o, g, B, C, c, h, i, D, p, d, q, r, E, s, j int32
	var F, G, e, k, l, H, t, f, u, v, I, w, n, x, J, K int32
	var y, z, A, L int32
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+500)) = b
	*(*int32)(unsafe.Add(a, uint32(l1)+492)) = b
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+94)))
	if o != 0 {
		goto c
	}
d:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	s = C
e:
	*(*uint8)(unsafe.Add(a, uint32(l1)+504)) = uint8(s)
	if o != 0 {
		goto f
	}
g:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	w = G
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+496)) = 0
	n = w & 1
	*(*int32)(unsafe.Add(a, uint32(l1)+508)) = n
	*(*uint8)(unsafe.Add(a, uint32(l1)+505)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(l1)+506)) = uint8(n)
	x = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if x != 0 {
		goto i
	}
	y = l1 + 4
	z = 20
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+488)) = z
	*(*int32)(unsafe.Add(a, uint32(l1)+484)) = y
	A = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	L = base.B2i32(A == 1) | base.B2i32(A == 6)
	*(*uint8)(unsafe.Add(a, uint32(l1)+2528)) = uint8(L)
	return
k:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if c <= 0 {
		goto l
	}
	h = g
	i = b
m:
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < D {
		d = i
		goto a
	}
	p = i + 1
	if c != p {
		h = h + 8
		i = p
		goto m
	}
	d = c
a:
	q = c - 1
	if d < q {
		goto n
	}
	r = q
o:
	E = *(*int32)(unsafe.Add(a, uint32(g+r<<3)+4))
	s = E
	goto e
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if B <= 0 {
		goto k
	}
	goto d
l:
	d = b
	goto a
n:
	r = d
	goto o
p:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if e <= 0 {
		goto q
	}
	k = j
	l = 0
r:
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if 0 < H {
		f = l
		goto b
	}
	t = l + 1
	if e != t {
		k = k + 8
		l = t
		goto r
	}
	f = e
b:
	u = e - 1
	if f < u {
		goto s
	}
	v = u
t:
	I = *(*int32)(unsafe.Add(a, uint32(j+v<<3)+4))
	w = I
	goto h
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if F <= 0 {
		goto p
	}
	goto g
q:
	f = 0
	goto b
s:
	v = f
	goto t
i:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	K = base.I32_div_u_s(J, int32(24))
	y = x
	z = K
	goto j
}
func Fn26096(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, h, o, p, q, c, d, e, i, b, j, r, s, t, u, k int32
	var v, w, f, l, g int32
	if uint32(l0) <= 55295 {
		goto d
	}
	if uint32(l0) <= 65535 {
		goto e
	}
	if 1114111 < uint32(l0) {
		c = 3596
		goto a
	}
	if 919551 < uint32(l0) {
		c = 13540
		goto a
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[201]))))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+p<<1)+uint32(_consts[200]))))
	c = l0&31 + q<<2
a:
	d = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[200]))))
	if d&8 == 0 {
		goto f
	}
	e = int32(uint32(d)>>3) & 8190
	i = e + 24077218
	b = int32(*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[202]))))
	if d&2 == 0 {
		goto b
	}
	if b&16 == 0 {
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b&15)+uint32(_consts[203]))))
	if b&256 != 0 {
		goto g
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(i+j<<1))))
	f = r
h:
	if b&1024 != 0 {
		goto i
	}
	l = f
j:
	g = l + l0
c:
	return g
d:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[200]))))
	c = l0&31 + n<<2
	goto a
e:
	if uint32(l0) < 56320 {
		goto k
	}
	h = 0
l:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+h)+uint32(_consts[200]))))
	c = l0&31 + o<<2
	goto a
k:
	h = 640
	goto l
f:
	if d&2 == 0 {
		g = l0
		goto c
	}
	return l0 + base.I32_extend16_s(d)>>7
g:
	k = i + j<<2
	v = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(k)+2)))
	f = v<<16 | w
	goto h
b:
	if b&1 == 0 {
		g = l0
		goto c
	}
	if b&256 != 0 {
		t = int32(*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[204]))))
		u = int32(*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[205]))))
		return t<<16 | u
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[204]))))
	return s
i:
	l = 0 - f
	goto j
}
func Fn26137(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, c, w, x, b, y, z, d, i, e, A, j, k, B, l, C int32
	var n, D, f, E, o, g, F, p, q, r, G, H, s, I, t, u int32
	var J, K, L, N, h int32
	_, _ = G, J
	v = m.G0
	c = v - 16
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < w {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if 0 < x {
		h = 30
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if b != y {
		goto e
	}
	if b != 0 {
		goto f
	}
	d = 1024
g:
	if 536870911 < uint32(d) {
		goto h
	}
	i = d << 3
i:
	e = Fn25472(m, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if e == 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if j <= 0 {
		goto d
	}
	k = j << 3
	if k == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	base.MemoryCopy(m, e, B, k)
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if l != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = e
	n = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = n + 1
	D = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < D {
		goto a
	}
	f = e + n<<3
m:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if o < 0 {
		goto n
	}
	g = o >> 5
o:
	if 65535 < g {
		h = 8
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if p < 0 {
		goto p
	}
	q = p >> 5
q:
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(g)
	r = l0 + 8
	G = Fn26695(m, r, c+14, 0, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l2
	s = 0
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if t < s {
		goto r
	}
	u = t >> 5
s:
	J = Fn26753(m, r, l1, s, u)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < L {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if N&1 == 0 {
		goto a
	}
j:
	h = 7
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
a:
	m.G0 = c + 16
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = b + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	f = z + b<<3
	goto m
f:
	d = b << 2
	goto g
h:
	i = -1
	goto i
b:
	return
k:
	Fn24939(m, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto l
n:
	g = E
	goto o
p:
	q = F
	goto q
r:
	u = I
	goto s
}
func Fn26661(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, N, d, r, s, O, P, Q, f, t, R, S, u, T, U, v int32
	var V, g, w, b, n, W, X, x, Y, y, e, Z, aa, z, h, o int32
	var ab, ac, A, ad, B, i, p, C, ae, af, ag, q, D, E, F, ah int32
	var ai, aj, ak, al, am, an, ao, ap, aq, G, ar, j, H, as, at, I int32
	var au, av, J, aw, k, K, c, ax, ay, L int32
	_, _ = af, ai
	l = 0
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	if N <= l {
		goto h
	}
	L = 0
i:
	return L
h:
	if uint32(l0-4096) <= 26 {
		goto j
	}
	j = 0
	if l0 < j {
		k = j
		goto d
	}
	if uint32(l0) <= 75 {
		goto k
	}
	if uint32(l0) < 4096 {
		k = j
		goto d
	}
	if uint32(l0) <= 4122 {
		goto l
	}
	if uint32(l0) <= 16383 {
		goto m
	}
	if 16397 < uint32(l0) {
		goto n
	}
	J = l0 - 16384
	if 13 <= uint32(J) {
		k = j
		goto d
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[206]))))
	k = aw
d:
	c = k
b:
	ax = Fn26662(m, c, l1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	L = ax
	goto i
j:
	d = l0 * 12
	r = d + 25710208
	s = d + 25661300
	O = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[207])))
	if O == 2 {
		goto g
	}
	P = Fn26563(m, s)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto g
	}
	f = 0
	if l0 < f {
		g = f
		goto e
	}
	if uint32(l0) <= 75 {
		goto o
	}
	if uint32(l0) < 4096 {
		g = f
		goto e
	}
	if uint32(l0) <= 4122 {
		goto p
	}
	if uint32(l0) <= 16383 {
		goto q
	}
	if 16397 < uint32(l0) {
		goto r
	}
	v = l0 - 16384
	if 13 <= uint32(v) {
		g = f
		goto e
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[206]))))
	g = V
e:
	b = g
c:
	n = Fn26662(m, b, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < X {
		goto f
	}
	x = Fn25472(m, 152)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if x == 0 {
		goto s
	}
	y = 0
	e = Fn26596(m, x, y, y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)+16))
	z = base.I32_div_s(aa, int32(2))
	if 0 < z {
		goto t
	}
u:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	if ah&1 == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	al = Fn26607(m, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn24939(m, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
f:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(r-48904))) = ao
	Fn26564(m, s)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[208])))
	return aq
g:
	G = *(*int32)(unsafe.Add(a, uint32(r-48904)))
	if 0 < G {
		goto w
	}
x:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[208])))
	return ar
a:
	return 0
r:
	if l0&2147483646 == 28672 {
		goto y
	}
	w = 0
z:
	b = w
	goto c
o:
	t = l0 * 12
	R = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[209])))
	if R == 0 {
		S = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[210])))
		b = S
		goto c
	}
	b = 2
	goto c
p:
	u = l0 * 20
	T = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[211])))
	if T == 0 {
		U = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[212])))
		b = U
		goto c
	}
	b = 2
	goto c
q:
	b = base.B2i32(l0&12287 == 8192)
	goto c
y:
	w = 2
	goto z
s:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto f
t:
	h = l
	o = l
A:
	ab = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+h<<3+4)))
	A = ac - 1
	ad = *(*int32)(unsafe.Add(a, uint32(n)+8))
	B = *(*int32)(unsafe.Add(a, uint32(ad+h<<3)))
	if B <= A {
		goto B
	}
	E = o
C:
	F = h + 1
	if F != z {
		h = F
		o = E
		goto A
	}
	goto u
B:
	i = B
	p = o
D:
	C = Fn26779(m, i, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if p != C {
		goto E
	}
	q = p
F:
	D = i + 1
	if A+1 != D {
		i = D
		p = q
		goto D
	}
	E = q
	goto C
E:
	af = Fn26600(m, e, i)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	q = C
	goto F
v:
	ai = Fn26642(m, e)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[208]))) = e
	Fn26192(m, 16, 18100)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto f
w:
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	goto x
n:
	if l0&2147483646 == 28672 {
		goto G
	}
	K = 0
H:
	c = K
	goto b
k:
	H = l0 * 12
	as = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[209])))
	if as == 0 {
		at = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[210])))
		c = at
		goto b
	}
	c = 2
	goto b
l:
	I = l0 * 20
	au = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[211])))
	if au == 0 {
		av = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[212])))
		c = av
		goto b
	}
	c = 2
	goto b
m:
	c = base.B2i32(l0&12287 == 8192)
	goto b
G:
	K = 2
	goto H
}
func Fn26856(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, u, b, v, w, n, c, x, g, y, z, A, B, C, D, h int32
	var E, o, i, d, F, G, H, I, J, K, p, e, L, N, q, f int32
	var O, r, P, s, t, j, Q, R, S, T, k, U, V, W int32
	l = 0
	u = m.G0
	b = u - 240
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l3)))
	if l < v {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = n + 20
	c = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if c != 0 {
		goto g
	}
	g = l
h:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	m.T0[B].(func(*base.Module, int32, int32, int32, int32, int32))(m, l2, z, l1, g^1, l3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	base.MemoryFill(m, b+128, int32(0), int32(112))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = D
	h = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	*(*uint8)(unsafe.Add(a, uint32(b)+220)) = uint8(base.B2i32(E == 0))
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+221)) = uint8(o)
	i = c + 20
	d = h & 268435455
	switch int32(uint32(h) >> 28) {
	case 0, 1, 3, 6, 7, 14:
		p = o
		goto i
	case 2:
		goto j
	case 4, 8:
		goto k
	case 5, 9:
		goto l
	default:
	}
d:
	p = 0
i:
	e = p
b:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	Fn26561(m, 25711268)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = N + 1
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q != 0 {
		goto m
	}
e:
	P = *(*int32)(unsafe.Add(a, _consts[213]))
	Fn27846(m, P)
	a = m.M
	base.MemoryFill(m, b+16, int32(0), int32(112))
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	t = b + 128
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == s {
		k = t
		goto f
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if Q == 0 {
		k = t
		goto f
	}
	R = Fn26853(m, b+128, j, b+16, b+12)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < T {
		goto n
	}
	k = R
f:
	Fn26856(m, k, l1, l2, l3)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
n:
	Fn26834(m, b+16)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn26834(m, b+128)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
c:
	m.G0 = b + 240
	return
g:
	x = *(*int32)(unsafe.Add(a, uint32(c)+68))
	g = base.B2i32(x <= 0)
	goto h
a:
	return
l:
	J = *(*int32)(unsafe.Add(a, uint32(i)+8))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J+d<<1))))
	e = K
	goto b
j:
	if d == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)+4))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H+d<<2))))
	e = I
	goto b
k:
	if d == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F+d<<2)))
	e = G
	goto b
m:
	f = q
o:
	O = *(*int32)(unsafe.Add(a, uint32(f)+64))
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = O + 1
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if r != 0 {
		f = r
		goto o
	}
	goto e
	goto e
}
func Fn27338(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, c, b, h, k, g, e, f, s, t, u, v, w, x, y int32
	var z, A, B, C, D, E, F, G, H, d, l, n, o, p, q, r int32
	var I int32
	i = 0
	if l2 <= i {
		goto c
	}
	c = l0
	b = l1
	h = i
	k = l2 + 1
d:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g != 0 {
		goto e
	}
	q = b
	r = h
f:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(I)
	return r
c:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(j)
	return j
e:
	e = int32(uint32(g) >> 16)
	f = e & 255
	if uint32(f-129) <= 12 {
		goto g
	}
	if uint32(f-144) <= 9 {
		goto h
	}
	if uint32(f-160) <= 63 {
		goto i
	}
	if g&15728640 == 14680064 {
		goto j
	}
	if uint32(f-240) <= 4 {
		goto k
	}
	if uint32(f) < 245 {
		goto b
	}
	if f == 255 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(e)
	E = 157
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(E)
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = int32(uint32(F) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(H)
	d = 4
a:
	l = d + b
	n = d + h
	o = 1
	p = k - o
	if o < p {
		c = c + 4
		b = l
		h = n
		k = p
		goto d
	}
	q = l
	r = n
	goto f
g:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(e)
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(s)
	d = 2
	goto a
h:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(e)
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = int32(uint32(t) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(u)
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(v)
	d = 3
	goto a
i:
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(e)
	w = 154
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(w)
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(x)
	d = 3
	goto a
j:
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(e)
	y = 155
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(y)
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(z)
	d = 3
	goto a
k:
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(e)
	A = 156
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(A)
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = int32(uint32(B) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(C)
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(D)
	d = 4
	goto a
b:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(g)
	d = 1
	goto a
}
func Fn27446(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ak, D, al, b, am, u, v, E, an, F, k, ao, w, l, G, x int32
	var H, I, n, ap, J, K, f, L, aq, o, ar, N, O, as, P, Q int32
	var R, S, p, at, y, q, T, z, U, V, r, au, W, X, A, B int32
	var e, Y, Z, aa, c, d, av, ab, aw, ac, ax, ad, ae, ay, af, az int32
	var C, aA, ag, aB, aC, ah, aD, i, g, aE, s, aF, aG, aH, ai, aI int32
	var j, h, aJ, t, aK, aL, aM, aj int32
	var aN, aO, aP, aQ int64
	ak = l2
	D = 0
	al = m.G0
	b = al - 432
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(ak)
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aQ
	Fn2148(m, b+48)
	a = m.M
	am = 7936
	*(*uint16)(unsafe.Add(a, uint32(b+276))) = uint16(am)
	*(*int32)(unsafe.Add(a, uint32(b+272))) = D
	u = b + 48
	v = base.I32_wrap_i64(int64(33))
	E = b + 276
	an = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if an != 0 {
		goto a
	}
b:
	if v != 0 {
		goto c
	}
d:
	f = b + 48
	L = 128
	aq = m.G0
	o = aq - 16
	m.G0 = o
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b+276))))
	if ar == 0 {
		goto e
	}
f:
	p = b + 272
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	y = at
	q = 0
g:
	if y == 136 {
		goto h
	}
	z = y
i:
	U = 136 - z
	V = L - q
	if uint32(U) < uint32(V) {
		goto j
	}
	r = V
k:
	Fn27437(m, f, b+304+q, z, r)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	W = au + r
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	X = q + r
	if uint32(X) < uint32(L) {
		y = W
		q = X
		goto g
	}
	m.G0 = o + 16
	A = b + 304
	B = D
l:
	e = l0 + B
	Y = 14
	Z = *(*int32)(unsafe.Add(a, uint32(A)))
	aa = 1431655765
	c = int32(uint32(Z)>>1)&aa + Z&aa
	d = 3
	av = int32(uint32(c)>>28)&d - int32(uint32(c)>>30)
	*(*uint16)(unsafe.Add(a, uint32(e+Y))) = uint16(av)
	ab = 12
	aw = int32(uint32(c)>>24)&d - int32(uint32(c)>>26)&d
	*(*uint16)(unsafe.Add(a, uint32(e+ab))) = uint16(aw)
	ac = 10
	ax = int32(uint32(c)>>20)&d - int32(uint32(c)>>22)&d
	*(*uint16)(unsafe.Add(a, uint32(e+ac))) = uint16(ax)
	ad = 8
	ae = 16
	ay = int32(uint32(c)>>(uint(ae)%32))&d - int32(uint32(c)>>18)&d
	*(*uint16)(unsafe.Add(a, uint32(e+ad))) = uint16(ay)
	af = 6
	az = int32(uint32(c)>>(uint(ab)%32))&d - int32(uint32(c)>>(uint(Y)%32))&d
	*(*uint16)(unsafe.Add(a, uint32(e+af))) = uint16(az)
	C = 4
	aA = int32(uint32(c)>>(uint(ad)%32))&d - int32(uint32(c)>>(uint(ac)%32))&d
	*(*uint16)(unsafe.Add(a, uint32(e+C))) = uint16(aA)
	ag = 2
	aB = int32(uint32(c)>>(uint(C)%32))&d - int32(uint32(c)>>(uint(af)%32))&d
	*(*uint16)(unsafe.Add(a, uint32(e+ag))) = uint16(aB)
	aC = c&d - int32(uint32(c)>>(uint(ag)%32))&d
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(aC)
	ah = B + ae
	if ah != 512 {
		A = A + C
		B = ah
		goto l
	}
	aD = m.G0
	i = aD - 16
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b + 48
	g = 0
m:
	aE = *(*int32)(unsafe.Add(a, uint32(i)+12))
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(aE+g))) = uint8(s)
	aF = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*uint8)(unsafe.Add(a, uint32(aF+g+1))) = uint8(s)
	aG = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*uint8)(unsafe.Add(a, uint32(aG+g+2))) = uint8(s)
	aH = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*uint8)(unsafe.Add(a, uint32(aH+g+3))) = uint8(s)
	ai = g + 4
	if 256 != ai {
		g = ai
		goto m
	}
	aI = m.G0
	j = aI - 16
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b + 304
	h = 0
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(aJ+h))) = uint8(t)
	aK = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*uint8)(unsafe.Add(a, uint32(aK+h+1))) = uint8(t)
	aL = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*uint8)(unsafe.Add(a, uint32(aL+h+2))) = uint8(t)
	aM = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*uint8)(unsafe.Add(a, uint32(aM+h+3))) = uint8(t)
	aj = h + 4
	if 128 != aj {
		h = aj
		goto n
	}
	m.G0 = b + 432
	return
a:
	Fn27435(m, u)
	a = m.M
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b+272))) = F
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(F)
	goto b
c:
	k = b + 272
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	w = ao
	l = 0
o:
	if w == 136 {
		goto p
	}
	x = w
q:
	H = 136 - x
	I = v - l
	if uint32(H) < uint32(I) {
		goto r
	}
	n = I
s:
	Fn27436(m, u, b+l, x, n)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	J = ap + n
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = n + l
	if uint32(K) < uint32(v) {
		w = J
		l = K
		goto o
	}
	goto d
p:
	Fn27435(m, u)
	a = m.M
	G = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	x = G
	goto q
r:
	n = H
	goto s
e:
	N = b + 272
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	switch O - 135 {
	case 0:
		goto t
	case 1:
		goto u
	default:
		Q = O
	}
v:
	Fn27436(m, f, b+277, Q, 1)
	a = m.M
	R = 128
w:
	*(*uint8)(unsafe.Add(a, uint32(o)+15)) = uint8(R)
	S = 1
	Fn27436(m, f, o+15, 135, S)
	a = m.M
	Fn27435(m, f)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b+276))) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(b+272))) = 0
	goto f
u:
	Fn27435(m, f)
	a = m.M
	P = 0
	*(*int32)(unsafe.Add(a, uint32(N))) = P
	Q = P
	goto v
t:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b+277))))
	R = as ^ -128
	goto w
h:
	Fn27435(m, f)
	a = m.M
	T = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = T
	z = T
	goto i
j:
	r = U
	goto k
}
func Fn27716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var I, e, t, o, b, u, c, J, p, h, v, w, i, j, K, L int32
	var N, O, x, P, Q, y, R, k, S, T, U, V, f, W, q, r int32
	var d, z, X, A, B, C, Y, D, Z, aa, ab, ac, ad, ae, s, af int32
	var l, ag, ah, E, ai, F, aj, ak, n, al, am, an, g int32
	var ao, G, ap, aq, H int64
	_ = W
	I = m.G0
	e = I + -64
	m.G0 = e
	if l2 != 1 {
		goto c
	}
	if l1 == 0 {
		goto c
	}
	if l4 != 0 {
		goto j
	}
c:
	t = 0
	o = l0 + 8
	if o != 0 {
		goto k
	}
l:
	g = t
a:
	m.G0 = e - -64
	return g
j:
	b = l0 + 8
	if l3&1 == 0 {
		goto m
	}
	c = Fn28044(m, 40)
	a = m.M
	if c == 0 {
		goto n
	}
	J = Fn28022(m, l4)
	a = m.M
	p = J + 1
	h = Fn28044(m, p)
	a = m.M
	if h == 0 {
		goto d
	}
	if p == 0 {
		goto d
	}
	base.MemoryCopy(m, h, l4, p)
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto o
	}
	if b != 0 {
		goto p
	}
q:
	Fn28045(m, c)
	a = m.M
r:
	v = 0
	if b != 0 {
		goto s
	}
t:
	g = v
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(o))) = 18
	goto l
m:
	u = 0
	if b != 0 {
		goto u
	}
v:
	g = u
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(b))) = 24
	goto v
o:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w
	i = c + 28
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	j = c + 22
	K = Fn27704(m, l1, j)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if 0 < K {
		goto e
	}
	N = Fn27723(m, l1, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N < 0 {
		goto w
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if U&16 != 0 {
		goto x
	}
	V = m.G0
	f = V - 16
	m.G0 = f
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	G = 1000000000
	W = Fn27780(m, 0, G, f+8)
	a = m.M
	ap = *(*int64)(unsafe.Add(a, uint32(f)+8))
	aq = base.I64_div_u_s(ap, G)
	m.G0 = f + 16
	H = aq
y:
	q = m.G0
	r = q + -64
	m.G0 = r
	*(*int64)(unsafe.Add(a, uint32(r)+56)) = H
	d = Fn27853(m, q+-8, q+-56)
	a = m.M
	if d == 0 {
		goto z
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if A <= 79 {
		goto A
	}
	C = A
B:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	D = 5
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = Y<<(uint(D)%32) + Z<<11 + int32(uint32(aa)>>1)
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(ab)
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ae = ac + (C<<9 + ad<<(uint(D)%32)) + 24608
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(ae)
	s = 0
f:
	m.G0 = r - -64
	if 0 <= s {
		goto e
	}
	if c != 0 {
		goto C
	}
g:
	g = 0
	goto a
n:
	if b != 0 {
		goto D
	}
E:
	goto r
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 14
	goto E
p:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 14
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(b))) = 14
	goto t
h:
	an = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Fn28045(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	Fn28045(m, c)
	a = m.M
	goto g
e:
	F = Fn27707(m, l0, l1, 18438, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if F != 0 {
		g = F
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn28045(m, ak)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if n != 0 {
		goto F
	}
G:
	goto h
b:
	return 0
w:
	if l1 == 0 {
		goto H
	}
	x = Fn27692(m, l1)
	a = m.M
	if b == 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	Q = *(*int32)(unsafe.Add(a, uint32(x)+4))
	y = Q
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
i:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn28045(m, R)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if k != 0 {
		goto J
	}
K:
	goto h
H:
	if b == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 18
	y = 0
	goto I
J:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if S == 1 {
		goto L
	}
M:
	Fn28045(m, k)
	a = m.M
	goto K
L:
	T = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Fn28045(m, T)
	a = m.M
	goto M
x:
	ao = *(*int64)(unsafe.Add(a, uint32(e)+40))
	H = ao
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(j))) = 2162688
	z = -1
	if b == 0 {
		s = z
		goto f
	}
	X = *(*int32)(unsafe.Add(a, _consts[97]))
	Fn27619(m, b, 18, X)
	a = m.M
	s = z
	goto f
A:
	B = 80
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = B
	C = B
	goto B
C:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn28045(m, af)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if l != 0 {
		goto N
	}
O:
	E = c + 28
	ai = *(*int32)(unsafe.Add(a, uint32(E)+8))
	Fn28045(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 0
	Fn28045(m, c)
	a = m.M
	goto g
N:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if ag == 1 {
		goto P
	}
Q:
	Fn28045(m, l)
	a = m.M
	goto O
P:
	ah = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fn28045(m, ah)
	a = m.M
	goto Q
F:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if al == 1 {
		goto R
	}
S:
	Fn28045(m, n)
	a = m.M
	goto G
R:
	am = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Fn28045(m, am)
	a = m.M
	goto S
}
func Fn27760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, C, d, o, i, p, j, D, E, f, q, F, G, r, H, s int32
	var k, e, b, t, I, l, h, u, v, w, x, J, y, z, K, A int32
	var L, N, O, c int32
	var B, n, P, Q int64
	g = l2
	C = m.G0
	d = C + -64
	m.G0 = d
	if l1 == 0 {
		goto c
	}
	if uint32((g-260)&65535) < 65533 {
		goto c
	}
	if l4 != 0 {
		goto g
	}
c:
	o = 0
	i = l0 + 8
	if i != 0 {
		goto h
	}
i:
	c = o
a:
	m.G0 = d - -64
	return c
g:
	if l3&1 != 0 {
		goto j
	}
	D = Fn27723(m, l1, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D != 0 {
		goto k
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if H&8 != 0 {
		goto l
	}
m:
	s = 0
	k = l0 + 8
	if k != 0 {
		goto n
	}
o:
	c = s
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(i))) = 18
	goto i
j:
	p = 0
	j = l0 + 8
	if j != 0 {
		goto p
	}
q:
	c = p
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(j))) = 24
	goto q
d:
	c = 0
	goto a
b:
	return 0
k:
	f = l0 + 8
	if l1 == 0 {
		goto r
	}
	q = Fn27692(m, l1)
	a = m.M
	if f == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	G = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = G
s:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
e:
	goto d
r:
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 18
	r = 0
	goto s
t:
	e = l0 + 8
	b = Fn28044(m, 40)
	a = m.M
	if b == 0 {
		goto u
	}
	I = Fn28022(m, l4)
	a = m.M
	l = I + 1
	h = Fn28044(m, l)
	a = m.M
	if h == 0 {
		goto f
	}
	if l == 0 {
		goto f
	}
	base.MemoryCopy(m, h, l4, l)
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if h == 0 {
		goto v
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(g)
	w = b + 28
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(w))) = 0
	Q = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q - n
	x = Fn27707(m, l0, l1, 18447, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if x != 0 {
		c = x
		goto a
	}
	if b != 0 {
		goto w
	}
x:
	goto d
l:
	if g == 258 {
		goto y
	}
	B = 28
z:
	if g == 257 {
		goto A
	}
	n = B
B:
	P = *(*int64)(unsafe.Add(a, uint32(d)+32))
	if uint64(n) <= uint64(P) {
		goto t
	}
	goto m
y:
	B = 24
	goto z
A:
	n = 20
	goto B
n:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(k))) = 28
	goto o
u:
	t = 0
	if e != 0 {
		goto C
	}
D:
	c = t
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(e))) = 14
	goto D
v:
	u = 0
	if e != 0 {
		goto E
	}
F:
	Fn28045(m, b)
	a = m.M
	c = u
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(e))) = 14
	goto F
w:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	z = Fn28022(m, y)
	a = m.M
	if z != 0 {
		goto G
	}
H:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn28045(m, K)
	a = m.M
	A = b + 28
	L = *(*int32)(unsafe.Add(a, uint32(A)+8))
	Fn28045(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn27759(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	Fn28045(m, b)
	a = m.M
	goto x
G:
	base.MemoryFill(m, y, int32(0), z)
	goto H
}
func Fn27892(m *base.Module, l0 float64, l1 float64) float64 {
	j := m.M
	var A, B, r, C int64
	var s, D, h, k, E, F, p, l, q, i, n, G int32
	var e, a, t, b, H, I, Q, R, J, K, u, v, S, f, g, c float64
	var w, d, L, N, T, U, O, P, x, y, o, V, z float64
	if base.F64_eq(l1, l1)&base.F64_eq(l0, l0) == 0 {
		goto h
	}
	A = base.I64_reinterpret_f64(l1)
	s = base.I32_wrap_i64(int64(uint64(A) >> 32))
	D = base.I32_wrap_i64(A)
	if s-1072693248|D == 0 {
		goto i
	}
	F = int32(uint32(s)>>30) & 2
	r = base.I64_reinterpret_f64(l0)
	p = F | base.I32_wrap_i64(int64(uint64(r)>>63))
	l = base.I32_wrap_i64(int64(uint64(r)>>32)) & 2147483647
	if l|base.I32_wrap_i64(r) == 0 {
		goto j
	}
	q = s & 2147483647
	if q|D == 0 {
		goto k
	}
	if q != 2146435072 {
		goto l
	}
	if l != 2146435072 {
		goto m
	}
	S = *(*float64)(unsafe.Add(j, uint32(p<<3)+uint32(_consts[216])))
	return S
h:
	return base.F64_add(l0, l1)
i:
	B = base.I64_reinterpret_f64(l0)
	h = base.I32_wrap_i64(int64(uint64(B)>>32)) & 2147483647
	if 1141899264 <= uint32(h) {
		goto n
	}
	if uint32(h) <= 1071382527 {
		goto o
	}
	e = base.F64_abs(l0)
	if uint32(h) <= 1072889855 {
		goto p
	}
	if uint32(h) <= 1073971199 {
		goto q
	}
	a = base.F64_div(float64(-1), e)
	k = 3
a:
	t = base.F64_mul(a, a)
	b = base.F64_mul(t, t)
	H = base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	I = base.F64_mul(t, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if uint32(h) <= 1071382527 {
		goto r
	}
	E = k << 3
	Q = *(*float64)(unsafe.Add(j, uint32(E)+uint32(_consts[214])))
	R = *(*float64)(unsafe.Add(j, uint32(E)+uint32(_consts[215])))
	J = base.F64_sub(Q, base.F64_sub(base.F64_sub(base.F64_mul(a, base.F64_add(H, I)), R), a))
	if B < 0 {
		goto s
	}
	K = J
t:
	u = K
d:
	v = u
e:
	return v
n:
	if base.F64_ne(l0, l0) != 0 {
		u = l0
		goto d
	}
	v = base.F64_copysign(float64(1.5707963267948966), l0)
	goto e
o:
	if 1044381696 <= uint32(h) {
		a = l0
		k = -1
		goto a
	}
	u = l0
	goto d
p:
	if !(uint32(h) <= 1072037887) {
		a = base.F64_div(base.F64_add(e, float64(-1)), base.F64_add(e, float64(1)))
		k = 1
		goto a
	}
	a = base.F64_div(base.F64_add(base.F64_add(e, e), float64(-1)), base.F64_add(e, float64(2)))
	k = 0
	goto a
q:
	a = base.F64_div(base.F64_add(e, float64(-1.5)), base.F64_add(base.F64_mul(e, float64(1.5)), float64(1)))
	k = 2
	goto a
r:
	v = base.F64_sub(a, base.F64_mul(a, base.F64_add(H, I)))
	goto e
s:
	K = base.F64_neg(J)
	goto t
c:
	return z
m:
	V = *(*float64)(unsafe.Add(j, uint32(p<<3)+uint32(_consts[217])))
	z = V
	goto c
l:
	if base.B2i32(l != 2146435072)&base.B2i32(uint32(l) <= uint32(q+67108864)) == 0 {
		goto u
	}
	if F != 0 {
		goto v
	}
w:
	f = base.F64_abs(base.F64_div(l0, l1))
	C = base.I64_reinterpret_f64(f)
	i = base.I32_wrap_i64(int64(uint64(C)>>32)) & 2147483647
	if 1141899264 <= uint32(i) {
		goto x
	}
	if uint32(i) <= 1071382527 {
		goto y
	}
	g = base.F64_abs(f)
	if uint32(i) <= 1072889855 {
		goto z
	}
	if uint32(i) <= 1073971199 {
		goto A
	}
	c = base.F64_div(float64(-1), g)
	n = 3
b:
	w = base.F64_mul(c, c)
	d = base.F64_mul(w, w)
	L = base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	N = base.F64_mul(w, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if uint32(i) <= 1071382527 {
		goto B
	}
	G = n << 3
	T = *(*float64)(unsafe.Add(j, uint32(G)+uint32(_consts[214])))
	U = *(*float64)(unsafe.Add(j, uint32(G)+uint32(_consts[215])))
	O = base.F64_sub(T, base.F64_sub(base.F64_sub(base.F64_mul(c, base.F64_add(L, N)), U), c))
	if C < 0 {
		goto C
	}
	P = O
D:
	x = P
f:
	y = x
g:
	o = y
E:
	switch p - 1 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	default:
		z = o
		goto c
	}
I:
	return float64(-3.141592653589793)
J:
	return float64(3.141592653589793)
j:
	switch p - 2 {
	case 0:
		goto J
	case 1:
		goto I
	default:
		z = l0
		goto c
	}
k:
	return base.F64_copysign(float64(1.5707963267948966), l0)
u:
	return base.F64_copysign(float64(1.5707963267948966), l0)
v:
	if uint32(l+67108864) < uint32(q) {
		o = float64(0)
		goto E
	}
	goto w
x:
	if base.F64_ne(f, f) != 0 {
		x = f
		goto f
	}
	y = base.F64_copysign(float64(1.5707963267948966), f)
	goto g
y:
	if 1044381696 <= uint32(i) {
		c = f
		n = -1
		goto b
	}
	x = f
	goto f
z:
	if !(uint32(i) <= 1072037887) {
		c = base.F64_div(base.F64_add(g, float64(-1)), base.F64_add(g, float64(1)))
		n = 1
		goto b
	}
	c = base.F64_div(base.F64_add(base.F64_add(g, g), float64(-1)), base.F64_add(g, float64(2)))
	n = 0
	goto b
A:
	c = base.F64_div(base.F64_add(g, float64(-1.5)), base.F64_add(base.F64_mul(g, float64(1.5)), float64(1)))
	n = 2
	goto b
B:
	y = base.F64_sub(c, base.F64_mul(c, base.F64_add(L, N)))
	goto g
C:
	P = base.F64_neg(O)
	goto D
H:
	return base.F64_add(base.F64_add(o, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
G:
	return base.F64_sub(float64(3.141592653589793), base.F64_add(o, float64(-1.2246467991473532e-16)))
F:
	return base.F64_neg(o)
}
